# Aim and objectives

## Problem and users

Tourists in Kazakhstan find excursions in many places: messengers, social networks and separate agency websites. It is hard to compare offers, see free seats and pay in one place. Small guides and agencies have no simple tool to publish excursions, control seats (to avoid overbooking) and receive bookings. The platform also needs an admin who can control users and agencies.

**Users:** tourist, independent guide, agency manager, admin.

## Aim

To build a web information system where tourists can find, book and pay for excursions and trips in Kazakhstan, and guides, agency managers and the admin can manage offers, seats and users.

## Objectives

Each objective can be checked.

| # | Objective | How we check it |
|---|---|---|
| 1 | Registration and login for 4 roles (tourist, guide, agency manager, admin) with JWT; pages are limited by role. | Role guards tests (`guards.test.tsx`), API tests, login with each demo account. |
| 2 | Search of excursions by text, category, city, maximum price and minimum rating, with sorting by rating, price and date. | Search page: change a filter and the list changes; "No excursions match" appears for nonsense text. |
| 3 | Booking of a time slot or a trip package with a seat-capacity check (sold-out message with alternatives) and a mock payment; booked seats never exceed the maximum. | Database constraint `slot_capacity_chk`, integration test `booking_capacity_test.go`, sold-out demo slot. |
| 4 | Cancellation by the tourist with a 24-hour refund rule, and a review with a rating after the excursion. | "My Bookings" page: cancel a booking departing in more than 24 h (100% refund) and one in less than 24 h (no refund). |
| 5 | Admin console: block / unblock users, verify agencies, manage categories, view all bookings and payments. | Admin page: status badge changes from `pending` to `verified`; a new category appears in the list. |
| 6 | The interface can be used in English, Russian and Kazakh. | Language switcher; 7 tests in `i18n.test.ts`. |
| 7 | Security basics: hashed passwords, rate limiting, optional two-factor login. | `docs/SECURITY.md`; auth and 2FA tests. |
