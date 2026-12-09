package main

import (
	"log"
	"net/http"
	"os"

	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/core/service"
	httpx "github.com/69x420/mirea-magister-sem1-tip/pr11/internal/http"
	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/http/handlers"
	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/repo"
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
