# Tourism Information System (Tourism IS)

information system for online tour booking.

**Problem:** a tour company needs one place to sell tours, avoid overbooking, track payments and see which destinations earn the most.
**Users:** tourists (book a tour), manager, accountant, guide, admin.


## Structure
- `app.py` - Streamlit interface (pages by role)
- `db.py` - SQLite schema (CUSTOMERS, GUIDES, TOURS, BOOKINGS, PAYMENTS + users, audit_log) and demo data
- `tests/test_services.py` - unit tests
- `AI_USAGE.md` - AI disclosure