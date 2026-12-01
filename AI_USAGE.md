# AI usage (Team 6, Tourism IS)

This file lists the AI tools used in the project, what they were used for, and what was checked or changed. Every member writes their own rows. Do not leave a row in `[FILL IN]` state: either fill it in or write "I did not use AI".

## Team summary

| Member (student ID) | AI tool | Used for | What I checked or changed |
|---|---|---|---|
| 24B031616 | Claude (Anthropic) | EN / RU / KZ language module with dictionary and tests (`frontend/src/i18n/`); documents and diagrams in `docs/`, `seed/`, `src/`; draft text of the reports | Read the code; ran the 7 language tests, the type check and the build; clicked EN / RU / KZ on the site; compared documents with the migrations and the code |
| 24B031616 | Claude (Anthropic) | Prototype (`prototype/`): compatibility fixes between `backend.py` and `db.py`; integration errors in `tests/test_tourist.py` | Reviewed the suggested fixes, adjusted the database setup, ran the tests (8 pass) |
| 23B030363 | **[FILL IN]** | **[FILL IN, e.g. backend, frontend, Docker, tests]** | **[FILL IN]** |
| 24B031737 | **[FILL IN]** | **[FILL IN]** | **[FILL IN]** |
| 25B031965 | **[FILL IN]** | **[FILL IN]** | **[FILL IN]** |
| 25B031178 | **[FILL IN]** | **[FILL IN, e.g. security and 2FA]** | **[FILL IN]** |

## Known limits of the AI-written language module

- Texts that are not in the dictionary stay in English (mock data, names, API error messages).
- The dictionary matches exact English wording: if a text in a page changes, the same line in `translations.ts` must change.
- The Kazakh text should be reviewed by a native speaker.

## Rules we follow

- AI output is never committed without reading it and running it.
- No passwords or API keys are given to AI tools or committed to the repository.
- The reports must match this file.
