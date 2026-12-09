package core

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/http/middleware"
	jplatform "github.com/69x420/mirea-magister-sem1-tip/pr10/internal/platform/jwt"
	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/repo"
)

type Service struct {
	repo      *repo.UserMem
	jwt       TokenSigner
	blacklist *repo.RefreshBlacklist
}

type TokenSigner interface {
	SignAccess(userID int64, email, role string) (string, error)
	SignRefresh(userID int64, email, role string) (string, error)
	Parse(tokenStr string, wantTyp string) (*jplatform.Claims, error)
}

func NewService(r *repo.UserMem, j TokenSigner, bl *repo.RefreshBlacklist) *Service {
	return &Service{repo: r, jwt: j, blacklist: bl}
}

type loginReq struct {
	Email    string `json:"Email"`
	Password string `json:"Password"`
}

type refreshReq struct {
	Refresh string `json:"refresh"`
}

// LoginHandler — POST /api/v1/login: пару access (15 мин) + refresh (7 дней).
func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in loginReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		httpError(w, http.StatusBadRequest, "invalid_credentials")
		return
	}
	u, err := s.repo.CheckPassword(in.Email, in.Password)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	access, err := s.jwt.SignAccess(u.ID, u.Email, u.Role)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	refresh, err := s.jwt.SignRefresh(u.ID, u.Email, u.Role)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": access, "refresh_token": refresh})
}

// RefreshHandler — POST /api/v1/refresh: по refresh выдаёт новую пару; старый refresh отзывается.
func (s *Service) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var in refreshReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Refresh == "" {
		httpError(w, http.StatusBadRequest, "refresh_required")
		return
	}
	claims, err := s.jwt.Parse(in.Refresh, "refresh")
	if err != nil {
		httpError(w, http.StatusUnauthorized, "invalid_refresh")
		return
	}
	if s.blacklist.IsRevoked(in.Refresh) {
		httpError(w, http.StatusUnauthorized, "refresh_revoked")
		return
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "invalid_refresh")
		return
	}
	// ротация: предъявленный refresh отзываем
	s.blacklist.Revoke(in.Refresh, claims.ExpiresAt.Time)

	access, err := s.jwt.SignAccess(userID, claims.Email, claims.Role)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	refresh, err := s.jwt.SignRefresh(userID, claims.Email, claims.Role)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "token_error")
		return
	}
	jsonOK(w, map[string]any{"token": access, "refresh_token": refresh})
}

// MeHandler — GET /api/v1/me: профиль из клеймов токена.
func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFrom(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	jsonOK(w, map[string]any{"id": claims.Subject, "email": claims.Email, "role": claims.Role})
}

// AdminStats — GET /api/v1/admin/stats: только роль admin.
func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

// UserByID — GET /api/v1/users/{id}: ABAC — user только свой id, admin — любой.
func (s *Service) UserByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFrom(r.Context())
	if !ok {
		httpError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpError(w, http.StatusBadRequest, "bad_id")
		return
	}
	self, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		httpError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if claims.Role != "admin" && self != id { // ABAC: user может только своё {id}
		httpError(w, http.StatusForbidden, "forbidden")
		return
	}
	u, err := s.repo.ByID(id)
	if err != nil {
		httpError(w, http.StatusNotFound, "user_not_found")
		return
	}
	jsonOK(w, map[string]any{"id": u.ID, "email": u.Email, "role": u.Role})
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
