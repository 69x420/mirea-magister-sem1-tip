package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"

	"github.com/69x420/mirea-magister-sem1-tip/pr13/internal/work"
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		n := 38
		var res int
		if r.URL.Query().Get("fast") == "1" {
			defer work.TimeIt("FibFast(38)")()
			res = work.FibFast(n)
		} else {
			defer work.TimeIt("Fib(38)")()
			res = work.Fib(n)
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = fmt.Fprintf(w, "%d\n", res)
	})

	log.Printf("Server on :%s; pprof on /debug/pprof/", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
