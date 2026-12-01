# Architecture & Security

Scope: Tourism IS backend (Go REST API + PostgreSQL) and its React front end.

## 1. Architecture in one page

```mermaid
flowchart LR
  B[Browser<br/>React SPA] -->|HTTPS| N[nginx :3000<br/>static files + /api proxy<br/>security headers]
  N -->|/api/v1/*| A[Go API :8080]
  subgraph API layers
    direction TB
    M[Middleware<br/>RequestID · RealIP · Logger · Recoverer<br/>SecurityHeaders · CORS · Timeout · per-IP RateLimit]
    H[Handlers<br/>auth · favorites]
    S[Services<br/>auth.Service: login, 2FA, throttling]
    R[Repositories<br/>user.Repository - SQL via pgx]
    M --> H --> S --> R
  end
  A --- M
  R --> D[(PostgreSQL 17<br/>migrations 000001-000007)]
```

Rules that keep the design clean (and testable):

- **Handlers** only decode/encode HTTP. **Services** hold business rules. **Repositories** hold SQL.
- Services depend on small **interfaces** (`UserStore`, `MFAStore`), so unit tests use in-memory fakes and need no database.
- 2FA is **opt-in per account** and off for the whole API when no key is configured (`501 MFA_DISABLED`), so it cannot break existing flows.

## 2. Threat model and controls

| Threat | Control | Where |
|---|---|---|
| Password guessing / credential stuffing | Per-login throttle (10 tries / 15 min, reset on success) + per-IP limit (30 req/min on register, login, 2FA login) → `429` | `auth/service.go`, `httpx/security.go`, `platform/ratelimit` |
| Stolen / guessed password | **TOTP 2FA** (RFC 6238, 30 s, 6 digits, ±1 step drift) | `auth/totp.go`, `auth/mfa.go` |
| Intercepted 2FA code reused | Each time-step is accepted **once** (`totp_last_step`, atomic `UPDATE ... WHERE totp_last_step < $2`) | `user/mfa.go` |
| Brute-forcing the 6-digit code | 5 tries / 5 min **per user** (independent of IP, so a spoofed `X-Forwarded-For` does not help) | `auth/mfa.go` |
| Lost phone | 8 one-time **recovery codes**, stored only as SHA-256 hashes, consumed atomically | `auth/mfa.go`, `user/mfa.go` |
| Database dump leaks authenticator seeds | Seeds encrypted with **AES-256-GCM**, key from `TOTP_ENC_KEY` (not in DB), ciphertext bound to the user id (AAD) | `auth/secretbox.go` |
| Half-logged-in token abused as full session | 2FA challenge token has `purpose=mfa`, 5 min lifetime; `Parse` (used by `RequireAuth`) rejects it | `auth/jwt.go` |
| Attacker with a stolen session turns 2FA off | Disable needs **password + current code** | `auth/mfa.go` |
| User enumeration via login timing | Unknown email still runs a bcrypt compare | `auth/service.go` |
| Weak/sample secrets in production | API refuses to start if `APP_ENV != dev` and `JWT_SECRET` < 32 chars / is the sample value, or `TOTP_ENC_KEY` missing | `config/config.go` |
| Clickjacking, MIME sniffing, caching of API data | `X-Frame-Options`, `nosniff`, `CSP default-src 'none'`, `Referrer-Policy`, `Cache-Control: no-store`, HSTS outside dev; nginx adds the same for the SPA | `httpx/security.go`, `frontend/nginx.conf` |
| SQL injection | Parameterised queries only (pgx) | `user/*.go` |
| Password storage | bcrypt, unique case-insensitive email index | `auth/service.go` |

## 3. 2FA flow

```mermaid
sequenceDiagram
  participant U as User + authenticator app
  participant API
  U->>API: POST /auth/2fa/setup  (Bearer access token)
  API-->>U: secret + otpauth:// URL (QR)
  U->>API: POST /auth/2fa/enable {code}
  API-->>U: 8 recovery codes (shown once) - 2FA now ON
  Note over U,API: later logins
  U->>API: POST /auth/login {email, password}
  API-->>U: {mfa_required:true, mfa_token}  (no access token)
  U->>API: POST /auth/login/2fa {mfa_token, code | recovery code}
  API-->>U: {token, user}
```

Endpoints: `POST /api/v1/auth/2fa/setup`, `/2fa/enable`, `/2fa/disable` (authenticated) and `POST /api/v1/auth/login/2fa`.
`GET /auth/me` now includes `two_factor_enabled`.

### In the web app

- **Turn on:** Profile → *Two-factor authentication* → *Enable*. Add the setup key to your authenticator app, type the first 6-digit code, then save the 8 recovery codes (shown once).
- **Sign in:** after the password, the login page asks for the 6-digit code (or a recovery code).
- **Turn off:** Profile → *Turn off*, which needs your password and a current code.

### Try it with the API (needs the stack running: `docker compose up -d --build`)

```bash
API=http://localhost:8080/api/v1
TOKEN=$(curl -s $API/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"tourist@tis.kz","password":"Passw0rd!"}' | jq -r .token)

curl -s -X POST $API/auth/2fa/setup -H "Authorization: Bearer $TOKEN"        # -> secret, otpauth_url
# add the secret to Google Authenticator / Authy, then:
curl -s -X POST $API/auth/2fa/enable -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"code":"123456"}'                 # -> recovery_codes

curl -s $API/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"tourist@tis.kz","password":"Passw0rd!"}'                     # -> mfa_required, mfa_token
```

## 4. Configuration

| Variable | Dev | Production |
|---|---|---|
| `JWT_SECRET` | any | ≥ 32 random chars (`openssl rand -base64 48`) |
| `TOTP_ENC_KEY` | optional (derived from `JWT_SECRET`) | **required**, base64 of 32 bytes (`openssl rand -base64 32`) |
| `TOTP_ISSUER` | `Tourism IS` | name shown in the authenticator app |

Losing `TOTP_ENC_KEY` makes stored seeds unreadable; users would then have to use recovery codes and re-enrol.

## 5. Known limitations and next steps

- **QR code:** the profile page shows the setup key and an `otpauth://` link, but no QR image (that would need an extra front-end library). Authenticator apps accept the key typed in, or the link opened on the phone.
- Rate-limit state is **in memory**, per process. Fine for one API container; use Redis if the API is scaled out.
- `RealIP` trusts `X-Forwarded-For`; the per-IP limit is only reliable when the API is reachable **only** through nginx. The per-user limits do not depend on IP.
- Dev seed accounts (`admin/admin`) exist only when `APP_ENV=dev`. Production must also enforce 2FA for the `admin` role (not done).
- Access tokens live 24 h and are stored in the browser; there is no server-side revocation list. A short-lived access token + refresh token in an HttpOnly cookie is the next hardening step.
- No security **audit log** yet (login success/failure, 2FA enable/disable) - a small `auth_events` table would cover it.
- HTTPS is expected to be terminated in front of nginx; HSTS is sent only outside dev.
