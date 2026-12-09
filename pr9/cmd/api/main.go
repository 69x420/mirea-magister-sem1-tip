package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/http/handlers"
	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/platform/config"
	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/repo"
)

func main() {
	cfg := config.Load()
	if cfg.DBDSN == "" {
		log.Fatal("DB_DSN is not set, e.g. postgres://postgres:postgres@localhost:5432/pz9?sslmode=disable")
	}

	db, err := repo.Open(cfg.DBDSN)
	if err != nil {
		log.Fatal("db connect: ", err)
	}

	if err := db.Exec("SET timezone TO 'UTC'").Error; err != nil {
		log.Printf("set timezone: %v", err)
	}

	users := repo.NewUserRepo(db)
	if err := users.AutoMigrate(); err != nil {
		log.Fatal("migrate: ", err)
	}
	log.Println("migrate: users table ready (GORM AutoMigrate)")

	auth := &handlers.AuthHandler{Users: users, BcryptCost: cfg.BcryptCost}

	r := chi.NewRouter()
	r.Post("/auth/register", auth.Register)
	r.Post("/auth/login", auth.Login)

	srv := &http.Server{Addr: cfg.Addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Println("listening on", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
