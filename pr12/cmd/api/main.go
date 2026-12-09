// Package main Notes API server.
//
// @title           Notes API
// @version         1.0
// @description     Учебный REST API для управления заметками (CRUD).
// @contact.name    Backend Course
// @contact.email   example@university.ru
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <token>
package main

import (
	"log"
	"net/http"
	"os"

	_ "github.com/69x420/mirea-magister-sem1-tip/pr12/docs"
	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/core/service"
	httpx "github.com/69x420/mirea-magister-sem1-tip/pr12/internal/http"
	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/http/handlers"
	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/repo"
)

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	r := repo.NewNoteRepoMem()
	svc := service.NewNoteService(r)
	h := &handlers.Handler{Service: svc}
	router := httpx.NewRouter(h)

	log.Printf("Server started at :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
