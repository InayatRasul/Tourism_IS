# Tourism IS — Plan Trips and Plan Excursions

- **Lecture Time:** Tuesday, 17:00–20:00
- **Group Number and Name:** 6 — Tourism IS
- **Team Number:** 6
- **Project Name:** Tourism IS — Plan Trips and Plan Excursions
- **Stack:** Go (`chi` + `pgx` + `golang-migrate` + `JWT`) · React 18 + TypeScript + Tailwind CSS · PostgreSQL 17 · Nginx · Docker Compose

## Team & Contributions

| Student ID | GitHub Username | Contribution |
| ---------- | --------------- | ------------ |
| `23B030363` | [`InayatRasul`](https://github.com/InayatRasul) | **Systems Analysis & Requirements:** Defined FR/BR/NFR requirements and built the initial full-stack project backbone (12-table PostgreSQL schema & migrations, Go REST API with JWT auth & RBAC, dev data seeding, React + TypeScript SPA for all 4 roles, Docker Compose & Nginx `BACKEND_URL` reverse-proxy fix); created backend unit tests, PostgreSQL 25-goroutine concurrent seat-reservation integration tests, and frontend Vitest suites. |
| `23B031616` | [`JstElnr`](https://github.com/JstElnr) | **Application & Development:** Implemented EN / RU / KZ multi-language support (`frontend/src/i18n/` + 7 unit tests), built the Streamlit prototype (`prototype/`), and authored analysis documents & system diagrams (`docs/aim-and-objectives.md`, `docs/competitor-analysis.md`, `docs/swot.md`, use-case, ER, and architecture diagrams). |
| `24B031737` | [`OlzhasDuisenbay`](https://github.com/OlzhasDuisenbay) | **Data & Database:** Relational database schema design, PostgreSQL integration & data persistence, integrity constraints, and backup planning. |
| `25B031965` | [`nazwwm`](https://github.com/nazwwm) | **Testing, Analytics & Integration:** Built the PostgreSQL-backed Favorites feature (`000006_favorites` migration, Go REST endpoints in `backend/internal/user/favorites.go`, frontend API & `Favorites.tsx` screen), updated navigation layout, and added backend JWT/validation unit tests, frontend auth tests, and test reports. |
| `25B031178` | [`notdvong`](https://github.com/notdvong) | **Architecture & Security:** Implemented TOTP two-factor authentication (`000007_two_factor` migration, AES-256-GCM secret encryption, single-use recovery codes, backend MFA endpoints & tests, `LoginPage.tsx` 2FA step, `TwoFactorPanel.tsx`), per-IP rate limiting, HTTP security headers, production config hardening, and threat-model documentation (`docs/SECURITY.md`). |

---

## What the System Does

**Tourism IS** is a web-based Tourism Information System for Kazakhstan that brings tourists, independent local guides, travel agencies, and platform administrators onto a single platform:

- **Tourists** can search and filter local excursions and multi-day trip packages by keyword, city, category, price, and rating; save favorites; book time slots with strict zero-overbooking enforcement (including Sold Out warnings and alternative slot suggestions); complete mock checkout; cancel bookings under the 24-hour refund rule (`>= 24h` refundable, `< 24h` non-refundable); and submit post-trip reviews.
- **Independent Guides** can create and publish excursions with itinerary stops, schedule/reschedule/cancel time slots with seat limits, and view participant rosters.
- **Agency Managers** can manage their agency profile (`Steppe Explorers`), publish excursions, and create and manage multi-day Trip Packages.
- **Platform Administrators** have a role-protected Admin Console (`/admin`) to view platform KPIs and database health, block/unblock users, verify or reject agencies, manage categories, and inspect all bookings and mock payments.

> **Persistence note:** Authentication (JWT + bcrypt + RBAC), TOTP two-factor authentication, and Saved Favorites run live against **PostgreSQL 17** via the Go REST API. The catalog, bookings, reviews, Provider Hub, and Admin Console currently run on an interactive in-browser `MockStore` for demo workflows while the full 13-table PostgreSQL schema (with `CHECK`/`UNIQUE`/`FK` constraints and concurrent seat-reservation tests) is already migrated and verified.

---

## How to Run It

### Prerequisites

- **Git** 2.40+
- **Docker Engine / Docker Desktop** 24+ with **Docker Compose v2**
- *Optional (for running tests or services outside Docker):* Go 1.26+, Node.js 22+ & npm

### Quick Start (Docker Compose)

Start the entire stack (**PostgreSQL 17 + Go REST API + React UI via Nginx**) with one command:

```bash
git clone https://github.com/InayatRasul/Tourism_IS.git
cd Tourism_IS
cp .env.example .env
docker compose up -d --build
```

- **Frontend UI:** [http://localhost:3000](http://localhost:3000)
- **Backend REST API Health:** [http://localhost:8000/api/v1/health](http://localhost:8000/api/v1/health)
- **PostgreSQL Database:** `localhost:5432` (database `tis`, user `tis`, password `tis`)

### Seeded Demo Accounts (Development Mode)

On first startup (`APP_ENV=dev`), the Go backend automatically applies all embedded SQL migrations (`backend/migrations/`) and seeds these accounts into PostgreSQL:

| Role | Login / Email | Password | Capabilities |
| ---- | ------------- | -------- | ------------ |
| **Admin** | `admin` | `admin` | Platform overview, block/unblock users, verify/reject agencies, manage categories, inspect all bookings & payments |
| **Tourist** | `tourist@tis.kz` | `Passw0rd!` | Search & filter excursions/trips, save favorites, book slots (with Sold Out + alternatives), cancel with 24h refund rule, leave reviews, configure 2FA |
| **Guide** | `guide@tis.kz` | `Passw0rd!` | Create/publish excursions & itinerary stops, add/reschedule/cancel time slots, view participant rosters |
| **Agency Manager** | `manager@tis.kz` | `Passw0rd!` | Manage agency profile (`Steppe Explorers`), publish excursions, create & manage multi-day Trip Packages |

### Useful Commands & Automated Tests

```bash
make up                   # Build and start all services
make down                 # Stop services
make reset-db             # Stop services and reset PostgreSQL volume (re-runs migrations + seed)
make be-test              # Run Go unit tests (82 tests across 6 packages)
make fe-test              # Run frontend Vitest suite in Docker (57 tests across 8 files)
make be-test-integration  # Run PostgreSQL integration & 25-goroutine concurrency tests
```

---

## Demo Components Status

| Demo Component | Status | Implementation Summary | Code Links |
| -------------- | ------ | ---------------------- | ---------- |
| **5+ Functions** | **Works** | 7 core user-facing functions implemented and tested:<br>1. Role-based JWT Registration, Login, 4-role RBAC & optional TOTP 2FA (PostgreSQL)<br>2. Excursion & Multi-day Trip catalog and detail pages<br>3. Seat-checked booking & mock checkout with Sold Out warnings + alternative slots<br>4. 24-hour refund cancellation policy & post-trip ratings/reviews<br>5. Saved Favorites backed by PostgreSQL REST API<br>6. Provider Hub (publish excursions/trip packages, manage time slots & participant rosters)<br>7. Admin Console (users, agencies, categories, bookings & payments oversight) | [`backend/internal/auth/`](backend/internal/auth/)<br>[`backend/internal/user/favorites.go`](backend/internal/user/favorites.go)<br>[`frontend/src/pages/`](frontend/src/pages/) |
| **Multi-language** | **Works** | Floating **EN / RU / KZ** language switcher translating navigation, search filters, forms, booking statuses, profile, and admin UI with `localStorage` persistence (7 passing unit tests). | [`frontend/src/i18n/`](frontend/src/i18n/) |
| **Search** | **Works** | Real-time search and filtering by keyword, city, category, maximum price slider, and minimum rating, plus sorting by rating, price (low/high), and earliest available slot. | [`frontend/src/pages/public/ExcursionsSearchPage.tsx`](frontend/src/pages/public/ExcursionsSearchPage.tsx) |
| **Admin Panel** | **Works** | Role-protected `/admin` dashboard with KPI summary cards, live DB health indicator, user block/unblock, agency verify/reject, category CRUD, and full bookings & mock payments table. | [`frontend/src/pages/admin/AdminConsolePage.tsx`](frontend/src/pages/admin/AdminConsolePage.tsx) |

---

## Security & Documentation

- **Security:** Per-IP rate limiting, HTTP security headers, production config hardening, and optional RFC 6238 TOTP two-factor authentication (Google Authenticator / Authy compatible with AES-256-GCM secret encryption and single-use recovery codes). See [`docs/SECURITY.md`](docs/SECURITY.md).
- **Analysis & Diagrams:** [`docs/aim-and-objectives.md`](docs/aim-and-objectives.md), [`docs/competitor-analysis.md`](docs/competitor-analysis.md), [`docs/swot.md`](docs/swot.md), [`docs/use-case-diagram.png`](docs/use-case-diagram.png), [`docs/er-diagram.png`](docs/er-diagram.png), and [`docs/architecture.png`](docs/architecture.png).
- **AI Usage Log:** [`AI_USAGE.md`](AI_USAGE.md).

---

## Project Structure

```text
Tourism_IS/
├── backend/                         # Go REST API + Embedded SQL Migrations
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── auth/                    # Register, Login, Me, JWT, RBAC & TOTP 2FA (MFA + secretbox)
│   │   ├── config/                  # Env loading & production security guards
│   │   ├── integration/             # PostgreSQL schema, concurrency, MFA, seed & API tests
│   │   ├── platform/                # pgxpool (2s timeout), migrate, httpx errors/security, ratelimit
│   │   ├── seed/                    # Dev seed (admin/admin, guide, manager, tourist, offers)
│   │   ├── server/                  # Chi HTTP router & middleware wiring
│   │   └── user/                    # User repository, MFA repository & Favorites REST endpoints
│   └── migrations/                  # Full 13-table PostgreSQL schema (init, categories, favorites, 2FA)
├── frontend/                        # React 18 + TypeScript + Tailwind SPA
│   ├── src/
│   │   ├── api/                     # Fetch wrapper (2.8s timeout -> 503), auth & favorites clients
│   │   ├── auth/                    # AuthContext & role route guards
│   │   ├── components/              # Role-aware Navbar & Layout
│   │   ├── i18n/                    # EN / RU / KZ translations, auto-translator & unit tests
│   │   ├── mocks/                   # Interactive MockStore for demo domain flows
│   │   └── pages/                   # Public, Tourist (2FA, Checkout, Bookings, Favorites), Provider, Admin
│   └── nginx.conf                   # Nginx reverse-proxy template (${BACKEND_URL}) + security headers
├── docs/                            # SECURITY.md, SWOT, competitor analysis, aim/objectives & PNG diagrams
├── prototype/                       # Early Streamlit + SQLite prototype
├── AI_USAGE.md                      # Team AI usage log
├── docker-compose.yml               # PostgreSQL 17 + Go API + Nginx/React orchestration
└── Makefile                         # Build, DB reset, and automated test targets
```
