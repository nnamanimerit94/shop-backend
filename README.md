# Shop backend — setup, VS Code, and deployment guide

## 1. File structure (already set up for you in this project)

```
shop-backend/
├── main.go                  # entry point — starts the server
├── go.mod                   # dependency list
├── .env.example              # copy this to .env and fill in real values
├── Dockerfile                 # for building a production container
├── docker-compose.yml         # runs API + Postgres together locally
├── config/
│   └── database.go            # connects to Postgres, runs migrations
├── models/
│   └── models.go               # User, Product, Order, OrderItem, CreditLedger
├── middleware/
│   └── auth.go                  # JWT check + owner-only check
├── handlers/
│   ├── auth_handler.go            # signup, login
│   ├── product_handler.go          # list products, create/update stock
│   ├── order_handler.go             # checkout, my orders, my credit
│   └── admin_handler.go              # owner dashboard endpoints
├── routes/
│   └── routes.go                      # wires all endpoints together
└── static/
    └── index.html                      # the actual website (frontend)
```

You don't need to create these by hand — they're already in the zip. This section is just so you understand what each piece does when you open the project.

## 2. Install Go on your computer

Download and install Go from the official source, then confirm it worked:

```bash
go version
```

You should see something like `go version go1.22.x`.

## 3. Set up VS Code

1. Install the **Go extension** (publisher: Go Team at Google) from the VS Code Extensions panel.
2. Open the `shop-backend` folder in VS Code: `File → Open Folder`.
3. The first time you open a `.go` file, VS Code will prompt "Install Go tools missing" — click **Install All**. This installs `gopls` (the Go language server), a debugger, and linters.
4. That's it — no extra config file needed. Go's tooling auto-detects `go.mod` and gives you autocomplete, jump-to-definition, and inline errors immediately.

## 4. Install dependencies

From the project folder, in the VS Code terminal (`` Ctrl+` ``):

```bash
go mod tidy
```

This reads the imports in your code, downloads the exact versions needed, and writes a `go.sum` file (a checksum lockfile — don't edit it by hand).

## 5. Run it locally with Docker (easiest — no local Postgres install needed)

Install Docker Desktop if you don't have it, then:

```bash
docker compose up --build
```

This starts Postgres and your API together. Visit `http://localhost:8080` in your browser — the website will load.

## 6. Or run it locally without Docker

If you already have Postgres installed separately:

```bash
cp .env.example .env
# edit .env with your real Postgres credentials
go run main.go
```

Visit `http://localhost:8080`.

## 7. Create your owner (admin) account

There's no public "become admin" button — that's intentional, for security. Do this once, after signing up normally through the website:

1. Sign up on the website like a normal buyer.
2. Connect to your Postgres database (using `psql`, TablePlus, or any DB client) and run:

```sql
UPDATE users SET role = 'owner' WHERE phone = 'your-phone-number-here';
```

3. Log out and log back in on the website — your new token will carry the owner role.

The admin endpoints (`/api/admin/...`) aren't wired into the frontend yet — right now they're pure API routes. You can call them directly with a tool like Postman, curl, or Thunder Client (a VS Code extension), using your owner token in the `Authorization: Bearer <token>` header. If you want, I can build you an actual admin dashboard page next — just ask.

## 8. Deploying so people can access the website immediately

Since you're not using Paystack/Flutterwave, you don't need any payment-gateway approval process — you just need normal web hosting. Two solid free-tier-friendly options that support Docker + Postgres:

### Option A — Render (simplest)
1. Push this project to a GitHub repository.
2. On Render.com: **New → Web Service**, connect your repo, choose "Docker" as the environment.
3. **New → PostgreSQL** to create a managed database — Render gives you a connection string.
4. In your web service's environment variables, set `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_PORT`, `DB_SSLMODE=require`, and `JWT_SECRET` (a long random string) using the values Render gives you for the database.
5. Deploy. Render gives you a public URL immediately (e.g. `https://your-shop.onrender.com`) — that's the link you share with buyers.

### Option B — Railway
Same idea: connect your GitHub repo, add a Postgres plugin from their marketplace, set the same environment variables, deploy. Railway also gives you a public URL automatically.

### Option C — Fly.io
Good if you want the app physically hosted closer to Nigeria. `fly launch` detects the Dockerfile automatically, `fly postgres create` sets up a database, then `fly deploy`.

Whichever you pick, the steps are always the same shape: **push code → attach a Postgres database → set environment variables → deploy → get a public URL.**

## 9. What's built vs. what's next

Built and working: signup/login, product catalog, cart, checkout (cash/transfer/credit), stock decrementing safely under concurrent orders, credit ledger with partial repayment support, weekly buyer ranking, payment confirm/reject queue.

Not built yet, worth doing next: an actual admin dashboard page (right now those are API-only routes), receipt screenshot upload handling, email/SMS notifications, rate limiting on login.

Say the word and I'll build the admin dashboard page next, styled to match the buyer-facing site.

# shop-backend
