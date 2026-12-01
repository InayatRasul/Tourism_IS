CREATE TABLE favorites (
    id           BIGSERIAL PRIMARY KEY,
    tourist_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    excursion_id BIGINT      NOT NULL REFERENCES excursions (id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tourist_id, excursion_id)
);
CREATE INDEX favorites_tourist_idx ON favorites (tourist_id);