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

	router "github.com/69x420/mirea-magister-sem1-tip/pr10/internal/http"
	"github.com/69x420/mirea-magister-sem1-tip/pr10/internal/platform/config"
)

func main() {
	cfg := config.Load()

	srv := &http.Server{Addr: cfg.Port, Handler: router.Build(cfg), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Println("listening on", cfg.Port)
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
