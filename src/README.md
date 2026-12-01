# Source code

The code of Tourism IS is split by technology. These folders are the project's `src/`:

| Folder | Content |
|---|---|
| [`../backend/`](../backend/) | Go REST API: `cmd/api` (start), `internal/auth` (login, JWT, 2FA), `internal/user` (favorites), `internal/server` (routes), `internal/platform` (database, errors, rate limit), `internal/seed` (demo data), `migrations/` (SQL) |
| [`../frontend/`](../frontend/) | React + TypeScript SPA: `src/pages` (screens by role), `src/auth` (login state, role guards), `src/api` (API client), `src/i18n` (EN / RU / KZ), `src/mocks` (in-browser demo data) |
| [`../prototype/`](../prototype/) | early Python / Streamlit / SQLite prototype |

They are kept at the top level because `docker-compose.yml`, the `Makefile` and the Dockerfiles refer to these paths. How to run: see the main [README](../README.md).
