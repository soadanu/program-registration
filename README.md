# Program Registration Website

A full-stack web application built in Go that allows users to register for a program, pay a fixed registration fee of ₦5,000 via Paystack, and receive a unique ticket and seat number upon successful payment.

---

## What i Built

A complete registration and payment system with the following flow:

1. User visits the site and fills out a registration form (name, email, phone).
2. Server saves the registration, generates a unique ticket and seat number, and initializes a Paystack transaction.
3. User is redirected to Paystack's hosted checkout page to complete payment.
4. After payment, Paystack redirects back to your server's callback URL.
5. Server independently verifies the payment with Paystack's API.
6. User sees a status page — green for success, red for failed, amber for pending.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.22 |
| Web Server | Go standard library (`net/http`) |
| Templating | Go `html/template` |
| Payment Gateway | Paystack API |
| Storage | In-memory map (thread-safe) |
| Styling | Plain CSS |
| Tunneling (testing) | ngrok |
| Deployment | Railway |

---

## Project Structure

```
program-registration/
├── go.mod                     # Go module definition
├── main.go                    # Entry point — wires routes, starts server
├── Procfile                   # Tells Railway how to start the app
├── railway.toml               # Railway build and deploy config
├── .gitignore                 # Excludes secrets and build output from git
├── functions/
│   ├── models.go              # Registration struct + PaymentStatus typed constants
│   ├── store.go               # Thread-safe in-memory storage (Save, Get, Update)
│   ├── ticket.go              # Atomic ticket and seat number generation
│   └── handlers.go            # HTTP handlers + Paystack API integration
├── templates/
│   ├── register.html          # Registration form
│   └── status.html            # Payment result page (paid/failed/pending)
└── static/
    └── style.css              # Styling for form and status pages
```

---

## Key Concepts i Learned

### Go Web Development
- **HTTP handlers** — functions that receive requests and write responses using `net/http`.
- **`html/template`** — rendering dynamic HTML with Go struct data, including `{{if}}`, `{{else if}}`, `{{else}}` conditionals for showing different payment statuses.
- **Form handling** — reading submitted form fields with `r.FormValue()` and validating them server-side.
- **Static file serving** — serving CSS with `http.FileServer` and `http.StripPrefix`.
- **Environment variables** — reading secrets at runtime with `os.Getenv()` so they're never hardcoded.

### Concurrency Safety
- **`sync.Mutex`** — locking shared data (the registration map) so concurrent requests can't corrupt it. Web servers handle each request in its own goroutine, making this essential.
- **`sync/atomic`** — atomic integer operations for the seat counter, guaranteeing no two users ever get the same seat number even under simultaneous registrations.
- **Pointer storage (`*Registration`)** — storing pointers in the map instead of values, so mutations (like updating payment status) affect the real record, not a copy.

### Typed Constants
- **`type PaymentStatus string`** — a custom type that restricts valid values to `pending`, `paid`, and `failed` only. The compiler rejects any other string, preventing silent status bugs.

### Outbound HTTP (new compared to earlier projects)
- **`http.NewRequest` + `client.Do`** — your server acting as an HTTP client, calling Paystack's API the same way a browser calls yours.
- **`encoding/json`** — marshaling Go structs to JSON for the request body and unmarshaling Paystack's JSON response back into Go structs.
- **Nested structs** — mirroring Paystack's nested JSON response shape (`data.authorization_url`, `data.status`) in Go struct definitions.

### Payment Integration (Paystack)
- **Init → Redirect → Callback → Verify** — the four-step payment flow.
- **Fixed server-side pricing** — `Amount` is always `500000` kobo (₦5,000), set by the server, never read from the form. Users cannot tamper with it.
- **Kobo conversion** — Paystack requires amounts in the smallest currency unit (kobo), so ₦5,000 = `500000`.
- **Why verification matters** — the callback URL alone proves nothing (anyone can fake a browser redirect). Your server independently calls Paystack's verify endpoint using your secret key, and only that response can mark a registration as paid.
- **Secret key security** — the Paystack secret key is read from an environment variable (`PAYSTACK_SECRET_KEY`), never hardcoded or committed to git.

---

## Paystack Flow Explained

```
User submits form
      │
      ▼
Your server → POST /transaction/initialize → Paystack
                                                │
                              Paystack returns authURL + reference
                                                │
      ◄─────────────── redirect to Paystack checkout page ──────────────
      │
User pays on Paystack's page
      │
      ▼
Paystack redirects browser back to:
/payment/callback?ticket=TICKET-0001&reference=xxxxx
      │
      ▼
Your server → GET /transaction/verify/xxxxx → Paystack
                                                │
                              Paystack returns real status
                                                │
      ▼
UpdateStatus(ticket, paid/failed)
      │
      ▼
Render status.html → User sees result
```

---

## Environment Variables

| Variable | Description |
|---|---|
| `PAYSTACK_SECRET_KEY` | Your Paystack secret key (`sk_test_...` for test, `sk_live_...` for production) |
| `APP_BASE_URL` | The public URL of your server (e.g. `http://localhost:8080` or your Railway URL) |

---

## Running Locally

```bash
# 1. Set environment variables
export PAYSTACK_SECRET_KEY=sk_test_your_key_here
export APP_BASE_URL=http://localhost:8080

# 2. Start the server
go run .

# 3. Open in browser
# http://localhost:8080
```

### Paystack Test Card

Use these details on the Paystack checkout page during testing:

| Field | Value |
|---|---|
| Card Number | `4084 0840 8408 4081` |
| Expiry | `12/29` |
| CVV | `408` |
| PIN | `0000` |
| OTP | `123456` |

---

## Sharing With Others (ngrok)

ngrok creates a temporary public URL that tunnels to your localhost. Useful for quick testing from other devices, but the URL changes every time ngrok restarts and the session can expire.

```bash
# Terminal 1 — start ngrok first, never touch again
~/ngrok http 8080

# Terminal 2 — start Go server with ngrok URL
export PAYSTACK_SECRET_KEY=sk_test_your_key_here
export APP_BASE_URL=https://your-ngrok-url.ngrok-free.app
go run .
```

**Important:** both terminals must stay running the entire time. If ngrok stops, Paystack's callback redirect will fail. For a permanent solution, use Railway instead.

---

## Deploying to Railway (Permanent Public URL)

Railway is a hosting platform that gives your app a permanent public HTTPS URL that works 24/7 from any browser, any device, even when your laptop is off.

### Step 1 — Push your code to GitHub

```bash
cd program-registration
git init
git add .
git commit -m "initial commit"
```

Go to **github.com** → New repository → name it `program-registration` → set to **Private** → click Create (don't add README or .gitignore, you already have both).

```bash
git remote add origin https://github.com/yourusername/program-registration.git
git branch -M main
git push -u origin main
```

### Step 2 — Create a Railway account and connect GitHub

1. Go to **railway.app** → sign up or log in with your GitHub account.
2. GitHub asks Railway permission to access your account → click **Authorize Railway**.

### Step 3 — Create a new project

1. Click **New Project** on the Railway dashboard.
2. Click **GitHub Repository**.
3. Click **Install GitHub App** — lets Railway read your repos.
4. On GitHub, select **Only select repositories** → choose `program-registration` → click **Install & Authorize**.
5. Back on Railway, select your `program-registration` repo.
6. Railway automatically detects Go, starts building, and shows `Building (00:xx)`.
7. Wait about 1-2 minutes — changes to a green **Online** dot when done.

### Step 4 — Generate your public domain

1. Click the **`program-registration`** service card.
2. Click the **Settings** tab.
3. Scroll to **Networking → Public Networking**.
4. Click **Generate Domain**.
5. Railway gives you a permanent URL like:
   ```
   https://program-registration-production.up.railway.app
   ```
   Copy this URL.

### Step 5 — Set environment variables

1. Click the **Variables** tab inside the service.
2. Click **New Variable** and add these two:

| Variable | Value |
|---|---|
| `PAYSTACK_SECRET_KEY` | `sk_test_your_full_key_here` |
| `APP_BASE_URL` | `https://program-registration-production.up.railway.app` |

3. Click the purple **Deploy** button at the top.
4. Wait for the service to show **Online** again.

### Step 6 — Open your live site

Open your Railway URL in any browser, any device, anywhere:

```
https://program-registration-production.up.railway.app
```

Fill the form, pay with the test card, and you get your ticket and seat number — permanently live with no ngrok needed.

### How Railway deployment works under the hood

When you push code to GitHub, Railway:
1. Reads `railway.toml` to know it should use Nixpacks as the builder.
2. Nixpacks detects Go from `go.mod` and runs `go build -o program-registration .`.
3. The `Procfile` tells Railway to start the binary with `./program-registration`.
4. Railway injects the `PORT` environment variable automatically — `main.go` reads this with `os.Getenv("PORT")` and falls back to `8080` locally.
5. Railway provides free HTTPS/TLS — your app gets `https://` automatically, which Paystack requires for live mode.

### Re-deploying after code changes

Every time you push new code to GitHub, Railway redeploys automatically:

```bash
git add .
git commit -m "describe your change"
git push
```

Railway detects the push, rebuilds, and redeploys within about 1-2 minutes. Zero manual steps needed.

---

## Known Limitations (Future Improvements)

| Limitation | Fix |
|---|---|
| Registrations lost on server restart | Replace in-memory map with SQLite or PostgreSQL |
| No duplicate email check | Check if email already has a pending/paid registration before creating a new one |
| No webhook handling | Add Paystack webhook endpoint to catch payments where user closes browser before redirect completes |
| No admin view | Build a `/admin` page to list all registrations and their statuses |

---

## Security Principles Applied

- **Never trust client input for price** — amount is hardcoded server-side as `500000` kobo.
- **Never trust the callback URL as proof of payment** — always verify independently with Paystack's API.
- **Never hardcode secrets** — all keys read from environment variables.
- **Never expose secrets in git** — `.gitignore` excludes `.env` files.
- **Typed constants for status** — compiler-enforced valid values prevent silent bugs.
- **Thread-safe storage** — mutex and atomic operations protect shared data under concurrent requests.

---

## Project Journey

This project was built step by step, in this order:

1. Designed the data model (`Registration` struct, `PaymentStatus` typed constants, fixed fee constant).
2. Built thread-safe in-memory storage (`store.go` — Save, Get, Update functions).
3. Implemented atomic ticket and seat number generation (`ticket.go`).
4. Built HTTP handlers — form display, form processing, Paystack init, callback verification (`handlers.go`).
5. Learned and implemented the full Paystack flow: init → redirect → callback → verify.
6. Built HTML templates — registration form and dynamic status page.
7. Styled the UI with plain CSS — green/red/amber for paid/failed/pending.
8. Configured Railway deployment files (`Procfile`, `railway.toml`).
9. Fixed PORT handling so the server works both locally and on Railway.
10. Tested the payment flow locally using Paystack test cards.
11. Set up ngrok for temporary public URL testing across devices.
12. Deployed permanently to Railway — connected GitHub, installed Railway GitHub App, generated domain, set environment variables, went live.

___________________________________________________________________________________

Author

Built by Solomon Adanu — self-taught software engineer and graphic designer based in Lagos, Nigeria.


GitHub: github.com/soadanu
Stack: Go, HTML/CSS, Figma,
Background: AI data annotation, Learn2Earn fellowship, independent software development


This project was built from scratch as part of a hands-on learning journey through Go web development — covering HTTP servers, payment integration, concurrency, deployment, and real-world security practices.
