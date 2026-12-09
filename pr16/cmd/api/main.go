package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/db"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/httpapi"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/repo"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/service"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	dbx, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer dbx.Close()

	if err := dbx.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	db.MustApplyMigrations(dbx)

	r := gin.Default()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
