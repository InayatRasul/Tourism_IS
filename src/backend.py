"""Business logic. Frontend calls only this module; this module calls db."""
import folium

import db

# Destinations of Kazakhstan with coordinates (used by the map and the "add tour" form)
DESTINATIONS = {
    "Almaty":     (43.238, 76.945),
    "Astana":     (51.169, 71.449),
    "Shymkent":   (42.317, 69.590),
    "Turkestan":  (43.297, 68.252),
    "Aktau":      (43.650, 51.150),
    "Burabay":    (53.080, 70.300),
    "Charyn":     (43.350, 79.080),
    "Oskemen":    (49.948, 82.628),
}


# ---------- auth ----------
def check_login(username, password):
    """Returns the user dict if login/password are correct, else None."""
    return db.authenticate(username, password)


def pages_for(user):
    """Menu pages that the user can see."""
    pages = ["Book a tour", "Tours", "Map"]
    if user:
        if user["role"] in ["Admin", "Manager"]:
            pages += ["Bookings", "Reports"]
        if user["role"] == "Guide":
            pages.append("My tours")
    return pages


# ---------- tours ----------
def get_tours():
    return db.get_tours()


def get_guide_tours(user):
    """Tours assigned to the logged-in guide."""
    return db.get_tours_by_guide(user["guide_id"])


def add_tour(name, destination, days, price, seats, guide_id=1):
    db.add_tour(name, destination, days, price, seats, guide_id)


# ---------- booking logic ----------
def calculate_total(price, people):
    return price * people


def is_valid_email(email):
    parts = email.split("@")
    return len(parts) == 2 and parts[0] != "" and "." in parts[1] and " " not in email


def has_free_seats(tour_id, travel_date, people):
    return db.has_free_seats(tour_id, travel_date, people)


def process_payment(total):
    return True            # TODO: real payment (demo: always OK)


def save_booking(name, email, phone, tour_id, travel_date, people, total, username=None):
    """Saves customer + booking + payment to the database. Returns booking code."""
    return db.save_booking(name, email, phone, tour_id, travel_date, people, total,
                           username=username)


def get_bookings():
    return db.get_bookings()


def revenue_by_tour():
    return db.revenue_by_tour()


# ---------- map ----------
def build_map():
    """Folium map of Kazakhstan: one marker per destination, popup lists its tours."""
    m = folium.Map(location=[48.0, 68.0], zoom_start=5, tiles="OpenStreetMap")
    tours = get_tours()
    for place, (lat, lon) in DESTINATIONS.items():
        here = [t for t in tours if t["destination"] == place]
        if here:
            lines = "".join(
                f"<li>{t['name']}<br>{t['days']} d, {t['price']:,.0f} KZT</li>" for t in here
            )
            popup = f"<b>{place}</b><ul style='padding-left:16px'>{lines}</ul>"
            color = "green"
        else:
            popup = f"<b>{place}</b><br>No tours yet"
            color = "gray"
        folium.Marker(
            [lat, lon],
            popup=folium.Popup(popup, max_width=260),
            tooltip=place,
            icon=folium.Icon(color=color, icon="info-sign"),
        ).add_to(m)
    return m
