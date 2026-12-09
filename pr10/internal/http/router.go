package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/core"
	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/http/middleware"
	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/platform/config"
	jplatform "github.com/69x420/mirea-magister-sem1-tip/pr10/internal/platform/jwt"
	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/repo"
)

func Build(cfg config.Config) http.Handler {
	r := chi.NewRouter()

	// DI
	userRepo := repo.NewUserMem() // заранее захэшированные пользователи (bcrypt)
	jwtSvc := jplatform.NewHS256(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)
	blacklist := repo.NewRefreshBlacklist()
	svc := core.NewService(userRepo, jwtSvc, blacklist)

	// Публичные маршруты
	r.Post("/api/v1/login", svc.LoginHandler)     // выдаёт пару access+refresh
	r.Post("/api/v1/refresh", svc.RefreshHandler) // по refresh выдаёт новую пару

	// Защищённые маршруты
	r.Group(func(priv chi.Router) {
		priv.Use(middleware.AuthN(jwtSvc))               // аутентификация JWT
		priv.Use(middleware.AuthZRoles("admin", "user")) // базовая RBAC
		priv.Get("/api/v1/me", svc.MeHandler)
		priv.Get("/api/v1/users/{id}", svc.UserByID) // + ABAC внутри обработчика
	})

	// Только для админов
	r.Group(func(admin chi.Router) {
		admin.Use(middleware.AuthN(jwtSvc))
		admin.Use(middleware.AuthZRoles("admin"))
		admin.Get("/api/v1/admin/stats", svc.AdminStats)
	})

	return r
}
