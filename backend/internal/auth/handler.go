package auth

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"tourism-is/backend/internal/platform/httpx"
)

// Handler exposes auth endpoints over HTTP.
type Handler struct {
	svc   *Service
	jwt   *JWTManager
	limit func(http.Handler) http.Handler // optional per-IP limiter for credential endpoints
}

// NewHandler creates an auth HTTP handler.
func NewHandler(svc *Service, jwt *JWTManager) *Handler { return &Handler{svc: svc, jwt: jwt} }

// WithLimiter wraps register/login/2FA-login with a per-IP rate limiter.
func (h *Handler) WithLimiter(mw func(http.Handler) http.Handler) *Handler {
	h.limit = mw
	return h
}

// Routes mounts /auth/* routes.
func (h *Handler) Routes(r chi.Router) {
	public := r
	if h.limit != nil {
		public = r.With(h.limit)
	}
	public.Post("/auth/register", h.register)
	public.Post("/auth/login", h.login)
	public.Post("/auth/login/2fa", h.loginMFA)

	authed := r.With(RequireAuth(h.jwt))
	authed.Get("/auth/me", h.me)
	authed.Post("/auth/2fa/setup", h.mfaSetup)
	authed.Post("/auth/2fa/enable", h.mfaEnable)
	authed.Post("/auth/2fa/disable", h.mfaDisable)
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in RegisterInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := h.svc.Register(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, res)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in LoginInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := h.svc.Login(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if res.MFARequired {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"mfa_required": true, "mfa_token": res.MFAToken})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p, _ := FromContext(r.Context())
	u, err := h.svc.Me(r.Context(), p.UserID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, u)
}

func (h *Handler) loginMFA(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MFAToken string `json:"mfa_token"`
		Code     string `json:"code"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := h.svc.LoginMFA(r.Context(), in.MFAToken, in.Code)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) mfaSetup(w http.ResponseWriter, r *http.Request) {
	p, _ := FromContext(r.Context())
	setup, err := h.svc.BeginMFASetup(r.Context(), p.UserID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, setup)
}

func (h *Handler) mfaEnable(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, _ := FromContext(r.Context())
	codes, err := h.svc.ConfirmMFASetup(r.Context(), p.UserID, in.Code)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (h *Handler) mfaDisable(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, _ := FromContext(r.Context())
	if err := h.svc.DisableMFA(r.Context(), p.UserID, in.Password, in.Code); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "disabled"})
}
