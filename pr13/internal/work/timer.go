package work

import (
	"log"
	"time"
)

// TimeIt возвращает функцию для замера времени выполнения через defer.
func TimeIt(name string) func() {
	start := time.Now()
	return func() {
		log.Printf("%s took %s", name, time.Since(start))
	}
}
