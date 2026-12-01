# AI usage (Team 6, Tourism IS)

## Team summary

| Member (student ID) | AI tool | Used for | What I checked or changed |
|---|---|---|---|
| 24B031616 | Claude (Anthropic) | Prototype (`prototype/`): compatibility fixes between `backend.py` and `db.py`; integration errors in `tests/test_tourist.py`; EN / RU / KZ language module with dictionary and tests (`frontend/src/i18n/`); documents and diagrams in `docs/`, `seed/`, `src/`; draft text of the reports |Reviewed the suggested fixes, adjusted the database setup, ran the tests (8 pass);Read the code; ran the 7 language tests, the type check and the build; clicked EN / RU / KZ on the site; compared documents with the migrations and the code |
| 23B030363 | Gemini (Google) | backend and frontend code correction, Docker containerization and writing tests | Reviewed the suggestions and optimized the code |
| 24B031737 | Claude | Backend development and database integration: connected the backend to PostgreSQL, implemented database storage for user registrations, bookings and catalogue data, and worked on database backup | Reviewed and modified the backend and database code; checked database connectivity and data persistence; tested registration and booking operations; checked the backup procedure |
| 25B031965 | Claude | Test cases for excursion search, filtering, booking and rating features; edge-case scenarios such as invalid inputs, empty fields and incorrect data; analysis of possible bugs in frontend and database integration; suggestions for debugging and test documentation. | Reviewed the generated test cases, adapted them to the Tourism IS requirements, manually tested different inputs in the application, checked whether data was saved correctly in PostgreSQL, verified expected results and documented identified defects. |
| 25B031178 | **[FILL IN]** | **[FILL IN, e.g. security and 2FA]** | **[FILL IN]** |
