# Tourism IS — early prototype (Python / Streamlit / SQLite)
 
An early, separate prototype of the booking system. The main project is in [`../backend/`](../backend/) and [`../frontend/`](../frontend/); this folder is kept to show the first working version of the booking logic and the database design.
 
**Problem:** a tour company needs one place to sell tours, avoid overbooking, track payments and see which destinations earn the most.
**Users:** tourists (book a tour), manager, guide, admin.
 
## Files
 
- `app.py` - entry point
- `frontend.py` - Streamlit pages: book a tour, tours list with filter, map of Kazakhstan, bookings, reports, my tours
- `backend.py` - business logic (login, menu by role, booking checks, map)
- `db.py` - SQLite schema (customers, guides, tours, bookings, payments, users, audit_log), password hashing, demo data
- `tests/test_tourist.py` - 8 integration tests: is a tourist, booking and payment really saved in the database
- `tourism.db` - demo database
## Run
 
```bash
cd prototype
pip install -r requirements.txt
streamlit run app.py
python -m pytest tests/test_tourist.py -v
```
 
Demo logins (prototype only): `admin / 123`, `manager / 123`, `guide / 123`.
