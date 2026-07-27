package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/twilio/twilio-go"
	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

var store = sessions.NewCookieStore([]byte("secret")) // Change "secret" to your desired secret key

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	app := Application{
		twilioRestClient: twilio.NewRestClientWithParams(twilio.ClientParams{
			Username: os.Getenv("TWILIO_ACCOUNT_SID"),
			Password: os.Getenv("TWILIO_AUTH_TOKEN"),
		}),
		verifyServiceSid: os.Getenv("TWILIO_VERIFY_SERVICE_SID"),
	}

	fileServer := http.FileServer(http.Dir("./assets/"))

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	// Render the "Sign In" form
	mux.HandleFunc("GET /", app.showSignInForm)
	// Process the "Sign In" form
	mux.HandleFunc("POST /", app.sendOtpCode)

	// Render the "Verify OTP code" form
	mux.HandleFunc("GET /verify", app.showVerifyOtpForm)
	// Process the "Verify OTP code" form
	mux.HandleFunc("POST /verify", app.verifyOtpCode)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Printf("Failed to start server: %v\n", err)
	}
}

// This struct provides/stores the application's state
type Application struct {
	twilioRestClient *twilio.RestClient
	verifyServiceSid string
}

// Handles requests to view the application's sign-in template
func (app *Application) showSignInForm(w http.ResponseWriter, r *http.Request) {
	signInTmpl, err := template.ParseFiles("./templates/sign-in.tmpl")
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = signInTmpl.Execute(w, nil)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Handles requests to view the verify OTP code form
func (app *Application) showVerifyOtpForm(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "session-name")
	phoneNumber := session.Values["phone"]

	verifyTmpl, err := template.ParseFiles("./templates/verify.tmpl")
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = verifyTmpl.Execute(w, phoneNumber)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Handles requests to send an OTP code to the user, then redirects the user to
// the "Verify OTP code" form
func (app *Application) sendOtpCode(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		log.Fatal(err)
	}

	phoneNumber := r.Form.Get("phone")

	session, _ := store.Get(r, "session-name")
	session.Values["phone"] = phoneNumber
	err = session.Save(r, w)
	if err != nil {
		log.Fatal(err)
	}

	params := &verify.CreateVerificationParams{}
	params.SetTo(phoneNumber)
	params.SetChannel("sms")

	_, err = app.twilioRestClient.VerifyV2.CreateVerification(app.verifyServiceSid, params)
	if err != nil {
		log.Printf("Failed to send OTP: %v\n", err)
		http.Error(w, "Failed to send OTP", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/verify", http.StatusSeeOther)
}

// Checks whether the provided OTP code is valid or not
func (app *Application) verifyOtpCode(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "session-name")
	phoneNumber := "+" + session.Values["phone"].(string)

	err := r.ParseForm()
	if err != nil {
		log.Printf("Unable to retrieve form data, because %v\n", err)
		http.Error(w, "An OTP code was not supplied", http.StatusBadRequest)
		return
	}

	code := r.Form.Get("code")
	if code == "" {
		log.Printf("Verification failed: No code provided.")
		http.Error(w, "An OTP code was not supplied", http.StatusBadRequest)
		return
	}

	params := &verify.CreateVerificationCheckParams{}
	params.SetTo(phoneNumber)
	params.SetCode(code)

	resp, err := app.twilioRestClient.VerifyV2.CreateVerificationCheck(app.verifyServiceSid, params)
	if err != nil {
		log.Printf("Verification failed: %v\n", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var TemplateData struct {
		Message string
		Success bool
	}

	data := TemplateData

	if resp != nil && resp.Status != nil && *resp.Status == "approved" {
		log.Print("Verification successful")
		data.Message = "Verification was successful"
		data.Success = true
	} else {
		log.Print("Verification failed")
		data.Message = "Verification failed"
		data.Success = false
	}

	verifyTmpl, err := template.ParseFiles("./templates/verification-status.tmpl")
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = verifyTmpl.Execute(w, data)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
