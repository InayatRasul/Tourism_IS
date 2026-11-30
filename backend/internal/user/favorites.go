package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tourism-is/backend/internal/platform/httpx"
)

type FavoriteHandler struct {
	pool   *pgxpool.Pool
	userID func(*http.Request) (int64, bool)
}

func NewFavoriteHandler(pool *pgxpool.Pool, userID func(*http.Request) (int64, bool)) *FavoriteHandler {
	return &FavoriteHandler{pool: pool, userID: userID}
}

func writeFavErr(w http.ResponseWriter, status int, msg string) {
	httpx.WriteJSON(w, status, map[string]string{"error": msg})
}

// Add serves POST /api/v1/favorites with {"excursion_id": 1}.
func (h *FavoriteHandler) Add(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		writeFavErr(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var in struct {
		ExcursionID int64 `json:"excursion_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.ExcursionID < 1 {
		writeFavErr(w, http.StatusBadRequest, "excursion_id is required")
		return
	}
	_, err := h.pool.Exec(r.Context(),
		`INSERT INTO favorites (tourist_id, excursion_id) VALUES ($1, $2)`, uid, in.ExcursionID)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		writeFavErr(w, http.StatusConflict, "Already in favorites")
	case errors.As(err, &pgErr) && pgErr.Code == "23503":
		writeFavErr(w, http.StatusNotFound, "Excursion not found")
	case err != nil:
		writeFavErr(w, http.StatusInternalServerError, "Could not save favorite")
	default:
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "added"})
	}
}

// Remove serves DELETE /api/v1/favorites/{excursionID}.
func (h *FavoriteHandler) Remove(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		writeFavErr(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "excursionID"), 10, 64)
	if err != nil {
		writeFavErr(w, http.StatusBadRequest, "Invalid excursion id")
		return
	}
	tag, err := h.pool.Exec(r.Context(),
		`DELETE FROM favorites WHERE tourist_id = $1 AND excursion_id = $2`, uid, id)
	if err != nil {
		writeFavErr(w, http.StatusInternalServerError, "Could not remove favorite")
		return
	}
	if tag.RowsAffected() == 0 {
		writeFavErr(w, http.StatusNotFound, "Not in favorites")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// List serves GET /api/v1/favorites: the tourist's saved excursions.
func (h *FavoriteHandler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		writeFavErr(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT e.id, e.title, e.city, e.base_price_minor, e.avg_rating::float8
		FROM favorites f
		JOIN excursions e ON e.id = f.excursion_id
		WHERE f.tourist_id = $1
		ORDER BY f.created_at DESC`, uid)
	if err != nil {
		writeFavErr(w, http.StatusInternalServerError, "Could not load favorites")
		return
	}
	defer rows.Close()

	type item struct {
		ID             int64   `json:"id"`
		Title          string  `json:"title"`
		City           string  `json:"city"`
		BasePriceMinor int64   `json:"base_price_minor"`
		AvgRating      float64 `json:"avg_rating"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Title, &it.City, &it.BasePriceMinor, &it.AvgRating); err != nil {
			writeFavErr(w, http.StatusInternalServerError, "Read error")
			return
		}
		out = append(out, it)
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}
// Catalog serves GET /api/v1/favorites/catalog: published excursions
// with a flag showing whether the current tourist saved each one.
func (h *FavoriteHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	uid, ok := h.userID(r)
	if !ok {
		writeFavErr(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT e.id, e.title, e.city, e.base_price_minor, e.avg_rating::float8,
		       (f.id IS NOT NULL) AS is_favorite
		FROM excursions e
		LEFT JOIN favorites f ON f.excursion_id = e.id AND f.tourist_id = $1
		WHERE e.status = 'published'
		ORDER BY e.id`, uid)
	if err != nil {
		writeFavErr(w, http.StatusInternalServerError, "Could not load catalog")
		return
	}
	defer rows.Close()

	type item struct {
		ID             int64   `json:"id"`
		Title          string  `json:"title"`
		City           string  `json:"city"`
		BasePriceMinor int64   `json:"base_price_minor"`
		AvgRating      float64 `json:"avg_rating"`
		IsFavorite     bool    `json:"is_favorite"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.ID, &it.Title, &it.City, &it.BasePriceMinor, &it.AvgRating, &it.IsFavorite); err != nil {
			writeFavErr(w, http.StatusInternalServerError, "Read error")
			return
		}
		out = append(out, it)
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}