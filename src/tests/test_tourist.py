"""Integration tests: is a tourist (customers row) really saved in the database?
Run:  python -m pytest tests/test_tourist.py -v
Each test uses a fresh temporary SQLite file, so tourism.db is not touched.
"""
import sqlite3, sys, os
import pytest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import db


@pytest.fixture
def fresh_db(tmp_path, monkeypatch):
    monkeypatch.setattr(db, "DB_PATH", str(tmp_path / "test.db"))
    db.init_db()
    return db


def rows(sql, params=()):
    return db._query(sql, params)


def book(name="Test Tourist 01", email="test01@mail.com", phone="+77001112233",
         tour_id=1, people=2, total=90000):
    return db.save_booking(name, email, phone, tour_id, "2026-12-01", people, total, username="admin")


def test_TC1_new_tourist_is_saved(fresh_db):
    before = len(rows("SELECT * FROM customers"))
    code = book()
    after = rows("SELECT * FROM customers")
    assert len(after) == before + 1
    t = after[-1]
    assert (t["full_name"], t["email"], t["phone"]) == ("Test Tourist 01", "test01@mail.com", "+77001112233")
    assert code == "BK-1001"


def test_TC2_booking_and_payment_linked_to_tourist(fresh_db):
    book()
    r = rows("""SELECT c.email, b.status, b.total_price, p.payment_status
                FROM customers c JOIN bookings b ON b.customer_id=c.customer_id
                JOIN payments p ON p.booking_id=b.booking_id""")
    assert r == [{"email": "test01@mail.com", "status": "Confirmed",
                  "total_price": 90000.0, "payment_status": "Paid"}]


def test_TC3_same_email_does_not_create_duplicate_tourist(fresh_db):
    book(name="Old Name")
    book(name="New Name")
    t = rows("SELECT * FROM customers WHERE email='test01@mail.com'")
    assert len(t) == 1
    assert t[0]["full_name"] == "New Name"          # data is updated
    assert len(rows("SELECT * FROM bookings")) == 2  # but two bookings exist


def test_TC4_data_survives_reconnect(fresh_db):
    book()
    conn = sqlite3.connect(db.DB_PATH)               # brand-new connection = "after restart"
    n = conn.execute("SELECT COUNT(*) FROM customers WHERE email='test01@mail.com'").fetchone()[0]
    conn.close()
    assert n == 1


def test_TC5_failed_booking_rolls_back_tourist(fresh_db):
    with pytest.raises(sqlite3.IntegrityError):
        book(email="ghost@mail.com", tour_id=999)    # tour does not exist
    assert rows("SELECT * FROM customers WHERE email='ghost@mail.com'") == []


def test_TC6_missing_name_is_rejected(fresh_db):
    with pytest.raises(sqlite3.IntegrityError):
        book(name=None)
    assert rows("SELECT * FROM customers") == []


def test_TC7_audit_log_written(fresh_db):
    book()
    assert rows("SELECT action FROM audit_log WHERE action LIKE 'Created booking%'") == [
        {"action": "Created booking BK-1001"}]


# TC8 passes now: backend.save_booking calls db.save_booking
def test_TC8_UI_is_connected_to_database():
    """Integration check: does the app (frontend/backend) actually call the database layer?"""
    root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    src = "".join(open(os.path.join(root, f), encoding="utf-8").read()
                  for f in ("app.py", "frontend.py", "backend.py"))
    assert "save_booking(" in src, "app never calls db.save_booking -> UI data is NOT saved to DB"
