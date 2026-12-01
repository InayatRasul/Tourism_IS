# SWOT

| Strengths | Weaknesses |
|---|---|
| - Real login with JWT and bcrypt; rate limiting; optional two-factor login (TOTP) with screens in the web app<br>- Clear PostgreSQL schema with checks (seat capacity, unique booking code, payment limits)<br>- One-command start with Docker Compose<br>- Automated unit and integration tests<br>- Interface in 3 languages (EN / RU / KZ) | - Excursions, bookings, reviews and the admin panel still work on an in-browser mock store, not on the database<br>- Only a mock payment; no security audit log yet <br>- Small team, limited time |

| Opportunities | Threats |
|---|---|
| - Growing interest in hiking and weekend tours in Kazakhstan<br>- Many small guides and agencies without a booking tool<br>- Real payment providers and more languages can be added later | - Large platforms (for example Trip.com) with more offers and reviews<br>- Users must trust the platform with personal data and payments<br>- Fixed course deadline before the final |
