# Demo data (seed)

The demo data is created by the backend itself, so the system starts with data and no manual import is needed.

| What | Where | When it runs |
|---|---|---|
| Categories (City tour, Nature & Hiking, History & Culture, Food & Drinks, Adventure, Multi-day trip) | [`categories.sql`](categories.sql) here (a copy of [`backend/migrations/000002_seed_categories.up.sql`](../backend/migrations/000002_seed_categories.up.sql)) | with the database migrations |
| Demo users (admin, guide, agency manager, tourist), the agency "Steppe Explorers", sample excursions with itinerary stops and time slots (including one sold-out slot), and one multi-day trip package | [`backend/internal/seed/seed.go`](../backend/internal/seed/seed.go) | on startup, **only when `APP_ENV=dev`**, and only once (skipped if the admin already exists) |
| Excursions, trips, bookings and users shown in the web pages (mock store) | [`frontend/src/mocks/data.ts`](../frontend/src/mocks/data.ts) | in the browser; "Reset Demo Store" restores it |

Source of truth for the categories is the migration in `backend/migrations/`; `categories.sql` is a readable copy. Demo logins are listed in the main [README](../README.md). They are for development only.

To start again from an empty database: `make reset-db`, then `docker compose up -d --build`.

## Why the seed code is not in this folder

`seed.go` is a Go package imported by the backend (`backend/cmd/api/main.go`). Moving it out of `backend/internal/` would break the build, so this folder holds the readable data and points to the code.
