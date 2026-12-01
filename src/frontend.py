from datetime import date, timedelta

import pandas as pd
import streamlit as st
import streamlit.components.v1 as components

import backend
import db


def sidebar():
    """Draws sidebar (login + menu). Returns the selected page name."""
    user = st.session_state.get("user")

    st.sidebar.title("Tourism IS")
    if user:
        st.sidebar.success(f"User: {user['username']} ({user['role']})")
        if st.sidebar.button("Log out"):
            st.session_state.pop("user")
            st.rerun()
    else:
        with st.sidebar.form("login"):
            st.write("Demo login: admin / 123, manager / 123, guide / 123")
            u = st.text_input("Username")
            p = st.text_input("Password", type="password")
            if st.form_submit_button("Log in"):
                found = backend.check_login(u, p)
                if found:
                    st.session_state["user"] = found
                    st.rerun()
                else:
                    st.error("Wrong username or password")

    return st.sidebar.radio("Menu", backend.pages_for(user))


def page_book():
    st.header("Book a tour")
    tours = backend.get_tours()
    if not tours:
        st.info("No tours available yet.")
        return

    labels = {f"{t['name']} - {t['price']:,.0f} KZT": t for t in tours}

    with st.form("booking"):
        choice = st.selectbox("Tour", list(labels))
        travel = st.date_input("Travel date", min_value=date.today(),
                               value=date.today() + timedelta(days=7))
        people = st.number_input("Number of people", 1, 20, 1)
        name = st.text_input("Full name")
        email = st.text_input("E-mail")
        phone = st.text_input("Phone")
        go = st.form_submit_button("Book and pay")

    if go:
        tour = labels[choice]
        if not (name and email and phone):
            st.error("Please fill in all fields.")
        elif not backend.is_valid_email(email):
            st.error("Invalid e-mail. Example: name@mail.com")
        elif not backend.has_free_seats(tour["tour_id"], travel, people):
            st.error("Not enough free seats on this date. Choose another date or fewer people.")
        else:
            total = backend.calculate_total(tour["price"], people)
            if not backend.process_payment(total):
                st.error("Payment failed. Booking was not saved.")
            else:
                user = st.session_state.get("user")
                code = backend.save_booking(
                    name, email, phone, tour["tour_id"], travel, int(people), total,
                    username=user["username"] if user else None,
                )
                st.success(f"Booking {code} confirmed! Total: {total:,.0f} KZT")


def page_tours():
    st.header("Tours")
    tours = backend.get_tours()

    places = ["All"] + sorted({t["destination"] for t in tours})
    place = st.selectbox("Destination", places)
    if place != "All":
        tours = [t for t in tours if t["destination"] == place]

    if tours:
        df = pd.DataFrame(tours).drop(columns=["guide_id"])
        df.columns = ["ID", "Tour", "Destination", "Days", "Price (KZT)", "Seats"]
        st.dataframe(df, hide_index=True, width="stretch")
    else:
        st.info("No tours for this destination.")

    user = st.session_state.get("user")
    if user and user["role"] in ["Admin", "Manager"]:
        with st.expander("Add a tour"):
            with st.form("add_tour"):
                name = st.text_input("Tour name")
                dest = st.selectbox("Destination", list(backend.DESTINATIONS))
                days = st.number_input("Days", 1, 30, 3)
                price = st.number_input("Price per person (KZT)", 1000, 1_000_000, 40000, step=1000)
                seats = st.number_input("Max seats", 1, 100, 10)
                if st.form_submit_button("Add"):
                    if not name:
                        st.error("Enter tour name.")
                    else:
                        backend.add_tour(name, dest, int(days), float(price), int(seats))
                        st.rerun()


def page_map():
    st.header("Map of Kazakhstan")
    st.caption("Green markers - destinations with tours. Click a marker to see tours.")
    m = backend.build_map()
    html = m._repr_html_()
    if hasattr(st, "iframe"):          # new Streamlit
        st.iframe(html, height=550)
    else:                              # older Streamlit
        components.html(html, height=550)


def page_bookings():
    st.header("Bookings")
    data = backend.get_bookings()
    if not data:
        st.info("No bookings yet.")
    else:
        st.dataframe(pd.DataFrame(data), hide_index=True, width="stretch")


def page_reports():
    st.header("Reports")
    data = backend.revenue_by_tour()
    if not data:
        st.info("No data yet.")
        return
    df = pd.DataFrame(data)
    st.dataframe(df, hide_index=True, width="stretch")
    st.bar_chart(df.set_index("tour")["revenue"])


def page_my_tours():
    st.header("My tours")
    user = st.session_state.get("user")
    tours = backend.get_guide_tours(user)
    if not tours:
        st.info("No tours assigned to you.")
        return
    df = pd.DataFrame(tours).drop(columns=["guide_id"])
    df.columns = ["ID", "Tour", "Destination", "Days", "Price (KZT)", "Seats"]
    st.dataframe(df, hide_index=True, width="stretch")


PAGES = {
    "Book a tour": page_book,
    "Tours": page_tours,
    "Map": page_map,
    "Bookings": page_bookings,
    "Reports": page_reports,
    "My tours": page_my_tours,
}


def run():
    st.set_page_config(page_title="Tourism IS", layout="wide")
    db.init_db()
    page = sidebar()
    PAGES[page]()
