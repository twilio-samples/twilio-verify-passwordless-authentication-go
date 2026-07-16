# twilio-verify-golang

A Go web application demonstrating phone number verification using Twilio Verify via SMS one-time passcode (OTP).

## Environment Variables

Copy `.env.example` to `.env`. Never commit `.env`.

```bash
cp .env.example .env
```

| Variable | Where to find | Format |
| -------- | ------------- | ------ |
| `TWILIO_ACCOUNT_SID` | Console homepage or Admin dropdown (top right) → Account Management → Keys & Credentials → API Keys & Tokens | Starts with `AC` |
| `TWILIO_AUTH_TOKEN` | Console homepage or Admin dropdown (top right) → Account Management → Keys & Credentials → API Keys & Tokens → click to reveal | 32-char string. Treat as a password. |
| `TWILIO_VERIFY_SERVICE_SID` | Console → Verify → Services | Starts with `VA` |

## Commands

```bash
# Install
go mod download

# Run
go run .
```

## Project Structure

- `main.go` — HTTP server, route handlers, and Twilio Verify integration
- `templates/` — HTML templates for sign-in form, OTP entry form, and verification status
- `assets/` — Static CSS assets
- `go.mod` — Go module dependencies

## Agent Boundaries

**Always:**
- Confirm `.env` is configured before running any command
- Use the Environment Variables section to guide the user to each credential — don't ask them to find values without direction
- Confirm the app is running before asking the user to test it

**Never:**
- Run the app with missing or placeholder credentials
- Hardcode credentials or phone numbers in source files
- Skip the `cp .env.example .env` step

## Verify It's Working

1. Run the app with `go run .` and open [http://localhost:8080](http://localhost:8080) in a browser.
2. Enter a phone number in E.164 format (e.g. `+15551234567`) and submit — you should receive an SMS with a verification code.
3. Enter the code in the verification form. You should see a "Verification was successful" message.

## Twilio Resources

- [Twilio Console](https://console.twilio.com) — credentials, phone numbers, Verify service configuration
- [Twilio Verify API](https://www.twilio.com/docs/verify/api) — API reference for the Verify service
- [Twilio Go SDK](https://www.twilio.com/docs/libraries/go) — SDK reference and usage examples
