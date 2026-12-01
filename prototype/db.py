import sqlite3
import hashlib
import secrets
from datetime import datetime, date

DB_PATH = "tourism.db"

# ---------------------------------------------------------------
# Schema = ERD (customers, guides, tours, bookings, payments)
# + two helper tables for the app: users (login) and audit_log
# ---------------------------------------------------------------
SCHEMA = """
CREATE TABLE IF NOT EXISTS customers (
    customer_id       INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name         TEXT NOT NULL,
    email             TEXT NOT NULL UNIQUE,
    phone             TEXT,
    country           TEXT,
    registration_date TEXT NOT NULL DEFAULT (date('now'))
);
CREATE TABLE IF NOT EXISTS guides (
    guide_id  INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name TEXT NOT NULL,
    languages TEXT,
    phone     TEXT,
    email     TEXT
);
CREATE TABLE IF NOT EXISTS tours (
    tour_id          INTEGER PRIMARY KEY AUTOINCREMENT,
    guide_id         INTEGER NOT NULL REFERENCES guides(guide_id),
    tour_name        TEXT NOT NULL,
    destination      TEXT NOT NULL,
    duration_days    INTEGER NOT NULL CHECK (duration_days > 0),
    price_per_person REAL    NOT NULL CHECK (price_per_person > 0),
    max_seats        INTEGER NOT NULL CHECK (max_seats > 0)
);
CREATE TABLE IF NOT EXISTS bookings (
    booking_id       INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id      INTEGER NOT NULL REFERENCES customers(customer_id),
    tour_id          INTEGER NOT NULL REFERENCES tours(tour_id),
    booking_date     TEXT NOT NULL,
    travel_date      TEXT NOT NULL,
    number_of_people INTEGER NOT NULL CHECK (number_of_people > 0),
    total_price      REAL NOT NULL,
    status           TEXT NOT NULL CHECK (status IN ('Pending','Confirmed','Cancelled','Completed'))
);
CREATE TABLE IF NOT EXISTS payments (
    payment_id     INTEGER PRIMARY KEY AUTOINCREMENT,
    booking_id     INTEGER NOT NULL REFERENCES bookings(booking_id),
    amount         REAL NOT NULL,
    payment_method TEXT NOT NULL,
    payment_date   TEXT NOT NULL,
    payment_status TEXT NOT NULL CHECK (payment_status IN ('Paid','Failed','Refunded'))
);
CREATE TABLE IF NOT EXISTS users (
    user_id       INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    salt          TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('admin','manager','accountant','guide')),
    guide_id      INTEGER REFERENCES guides(guide_id)
);
CREATE TABLE IF NOT EXISTS audit_log (
    log_id   INTEGER PRIMARY KEY AUTOINCREMENT,
    ts       TEXT NOT NULL,
    username TEXT,
    action   TEXT NOT NULL
);
"""


# ---------- connection ----------

def get_conn():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA foreign_keys = ON")
    return conn


def _now():
    return datetime.now().strftime("%Y-%m-%d %H:%M:%S")


def _query(sql, params=()):
    """Runs a SELECT and returns a list of dicts."""
    conn = get_conn()
    try:
        return [dict(r) for r in conn.execute(sql, params).fetchall()]
    finally:
        conn.close()


# ---------- passwords / users ----------

def hash_password(password, salt):
    return hashlib.pbkdf2_hmac(
        "sha256", password.encode(), salt.encode(), 200_000
    ).hex()


def create_user(username, password, role, guide_id=None):
    salt = secrets.token_hex(16)
    with get_conn() as conn:
        conn.execute(
            "INSERT INTO users (username, password_hash, salt, role, guide_id) "
            "VALUES (?, ?, ?, ?, ?)",
            (username, hash_password(password, salt), salt, role, guide_id),
        )


def authenticate(username, password):
    """Returns {'username', 'role', 'guide_id'} or None."""
    rows = _query("SELECT * FROM users WHERE username = ?", (username,))
    if not rows:
        return None
    row = rows[0]
    if not secrets.compare_digest(
        row["password_hash"], hash_password(password, row["salt"])
    ):
        return None
    return {
        "username": row["username"],
        "role": row["role"].capitalize(),   # 'admin' -> 'Admin'
        "guide_id": row["guide_id"],
    }


# ---------- init ----------

def init_db():
    """Creates tables and fills demo data on first run."""
    with get_conn() as conn:
        conn.executescript(SCHEMA)
        if conn.execute("SELECT COUNT(*) FROM guides").fetchone()[0] == 0:
            conn.execute(
                "INSERT INTO guides (full_name, languages, phone, email) VALUES (?, ?, ?, ?)",
                ("Demo Guide", "Russian, English, Kazakh", "+7 700 000 0000", "guide@mail.com"),
            )
        if conn.execute("SELECT COUNT(*) FROM tours").fetchone()[0] == 0:
            conn.executemany(
                "INSERT INTO tours (guide_id, tour_name, destination, duration_days, "
                "price_per_person, max_seats) VALUES (?, ?, ?, ?, ?, ?)",
                [
                    (1, "Almaty and Kolsai Tour", "Almaty", 3, 45000, 10),
                    (1, "Charyn Canyon Day Trip", "Charyn", 1, 20000, 12),
                    (1, "Astana City Tour", "Astana", 2, 35000, 15),
                    (1, "Burabay Weekend", "Burabay", 2, 30000, 8),
                    (1, "Turkestan Heritage Tour", "Turkestan", 2, 38000, 10),
                    (1, "Mangystau Expedition", "Aktau", 4, 90000, 8),
                ],
            )
        existing = {r[0] for r in conn.execute("SELECT username FROM users")}
    if "admin" not in existing:
        create_user("admin", "123", "admin")
    if "manager" not in existing:
        create_user("manager", "123", "manager")
    if "guide" not in existing:
        create_user("guide", "123", "guide", guide_id=1)


# ---------- audit ----------

def log_action(username, action):
    with get_conn() as conn:
        conn.execute(
            "INSERT INTO audit_log (ts, username, action) VALUES (?, ?, ?)",
            (_now(), username, action),
        )


# ---------- guides ----------

def get_guides():
    return _query("SELECT guide_id, full_name, languages, phone, email FROM guides")


# ---------- tours ----------
# Column aliases (name, days, price, seats) keep the old app.py working.

def get_tours():
    return _query("""
        SELECT tour_id,
               tour_name        AS name,
               destination,
               duration_days    AS days,
               price_per_person AS price,
               max_seats        AS seats,
               guide_id
        FROM tours
        ORDER BY tour_id
    """)


def get_tours_by_guide(guide_id):
    return [t for t in get_tours() if t["guide_id"] == guide_id]


def add_tour(tour_name, destination, duration_days, price_per_person, max_seats, guide_id):
    with get_conn() as conn:
        conn.execute(
            "INSERT INTO tours (guide_id, tour_name, destination, duration_days, "
            "price_per_person, max_seats) VALUES (?, ?, ?, ?, ?, ?)",
            (guide_id, tour_name, destination, duration_days, price_per_person, max_seats),
        )


# ---------- bookings ----------
# The ERD has no booking_code column, so the code is derived from booking_id:
# booking_id 1 -> BK-1001, 2 -> BK-1002 ...

def _code_from_id(booking_id):
    return f"BK-{booking_id + 1000}"


def _id_from_code(code):
    return int(code.split("-")[1]) - 1000


def has_free_seats(tour_id, travel_date, people):
    tour = _query("SELECT max_seats FROM tours WHERE tour_id = ?", (tour_id,))
    if not tour:
        return False
    booked = _query(
        "SELECT COALESCE(SUM(number_of_people), 0) AS n FROM bookings "
        "WHERE tour_id = ? AND travel_date = ? AND status IN ('Pending','Confirmed')",
        (tour_id, str(travel_date)),
    )[0]["n"]
    return booked + people <= tour[0]["max_seats"]


def count_bookings():
    return _query("SELECT COUNT(*) AS n FROM bookings")[0]["n"]


def save_booking(name, email, phone, tour_id, travel_date, people, total,
                 method="Card", username=None, code=None):
    """Saves customer + booking + payment in ONE transaction. Returns booking code.
    (`code` is accepted for compatibility but ignored: code comes from booking_id.)"""
    conn = get_conn()
    try:
        with conn:  # commit on success, rollback on error
            row = conn.execute(
                "SELECT customer_id FROM customers WHERE email = ?", (email,)
            ).fetchone()
            if row:
                customer_id = row["customer_id"]
                conn.execute(
                    "UPDATE customers SET full_name = ?, phone = ? WHERE customer_id = ?",
                    (name, phone, customer_id),
                )
            else:
                customer_id = conn.execute(
                    "INSERT INTO customers (full_name, email, phone) VALUES (?, ?, ?)",
                    (name, email, phone),
                ).lastrowid

            booking_id = conn.execute(
                "INSERT INTO bookings (customer_id, tour_id, booking_date, travel_date, "
                "number_of_people, total_price, status) VALUES (?, ?, ?, ?, ?, ?, 'Confirmed')",
                (customer_id, tour_id, str(date.today()), str(travel_date),
                 int(people), float(total)),
            ).lastrowid

            conn.execute(
                "INSERT INTO payments (booking_id, amount, payment_method, payment_date, "
                "payment_status) VALUES (?, ?, ?, ?, 'Paid')",
                (booking_id, float(total), method, _now()),
            )
            result = _code_from_id(booking_id)
            conn.execute(
                "INSERT INTO audit_log (ts, username, action) VALUES (?, ?, ?)",
                (_now(), username, f"Created booking {result}"),
            )
        return result
    finally:
        conn.close()


def get_bookings():
    return _query("""
        SELECT 'BK-' || (b.booking_id + 1000) AS booking_code,
               c.full_name AS name, c.email, c.phone,
               t.tour_name AS tour, b.travel_date,
               b.number_of_people AS people, b.status,
               b.total_price AS total
        FROM bookings b
        JOIN customers c ON c.customer_id = b.customer_id
        JOIN tours t     ON t.tour_id     = b.tour_id
        ORDER BY b.booking_id DESC
    """)


def cancel_booking(booking_code, username=None):
    booking_id = _id_from_code(booking_code)
    with get_conn() as conn:
        conn.execute(
            "UPDATE bookings SET status = 'Cancelled' WHERE booking_id = ?",
            (booking_id,),
        )
        conn.execute(
            "UPDATE payments SET payment_status = 'Refunded' WHERE booking_id = ?",
            (booking_id,),
        )
        conn.execute(
            "INSERT INTO audit_log (ts, username, action) VALUES (?, ?, ?)",
            (_now(), username, f"Cancelled booking {booking_code}"),
        )


# ---------- reports ----------

def revenue_by_tour():
    return _query("""
        SELECT t.tour_name AS tour,
               COUNT(b.booking_id) AS bookings,
               COALESCE(SUM(b.number_of_people), 0) AS people,
               COALESCE(SUM(b.total_price), 0) AS revenue
        FROM tours t
        LEFT JOIN bookings b ON b.tour_id = t.tour_id AND b.status != 'Cancelled'
        GROUP BY t.tour_id
        ORDER BY revenue DESC
    """)


# ---------- self-test: python db.py ----------

if __name__ == "__main__":
    init_db()
    print("Tours:", get_tours())
    print("Login admin/123:", authenticate("admin", "123"))
    print("Login admin/wrong:", authenticate("admin", "wrong"))
    print("Free seats for 2 people:", has_free_seats(1, "2026-12-01", 2))
    code = save_booking("Test User", "test@mail.com", "+77001112233",
                        1, "2026-12-01", 2, 90000, username="admin")
    print("Saved booking:", code)
    print("Bookings:", get_bookings())
    print("Revenue:", revenue_by_tour())
