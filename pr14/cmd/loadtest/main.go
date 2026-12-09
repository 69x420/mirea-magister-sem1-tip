// loadtest — генератор нагрузки с фиксированным числом параллельных воркеров.
// Измеряет RPS, p50/p95/p99 латентности и долю ошибочных ответов.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"
)

type poolStats struct {
	MaxOpen   int   `json:"max_open"`
	Open      int   `json:"open"`
	InUse     int   `json:"in_use"`
	Idle      int   `json:"idle"`
	WaitCount int64 `json:"wait_count"`
	WaitNS    int64 `json:"wait_ns"`
}

type workerResult struct {
	latencies []time.Duration
	errors    int
	lastEnd   time.Time
}

func main() {
	target := flag.String("url", "", "URL запроса (обязательный)")
	concurrency := flag.Int("c", 50, "число параллельных воркеров")
	duration := flag.Duration("d", 15*time.Second, "длительность замера")
	warmup := flag.Duration("warmup", 2*time.Second, "длительность прогрева (в статистику не входит)")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут HTTP-запроса")
	statsURL := flag.String("stats", "", "URL эндпоинта /stats (необязательно)")
	flag.Parse()

	if *target == "" {
		log.Fatal("укажите -url")
	}
	if *concurrency <= 0 || *duration <= 0 || *warmup < 0 {
		log.Fatal("некорректные параметры -c/-d/-warmup")
	}
	parsed, err := url.Parse(*target)
	if err != nil {
		log.Fatalf("некорректный URL: %v", err)
	}

	client := &http.Client{
		Timeout: *timeout,
		Transport: &http.Transport{
			MaxIdleConns:        *concurrency,
			MaxIdleConnsPerHost: *concurrency,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	start := time.Now().Add(*warmup)
	deadline := start.Add(*duration)
	results := make([]workerResult, *concurrency)

	var wg sync.WaitGroup
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res := &results[i]
			for {
				if !time.Now().Before(deadline) {
					return
				}
				t0 := time.Now()
				resp, reqErr := client.Get(*target)
				status := 0
				if reqErr == nil {
					status = resp.StatusCode
					_, reqErr = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
				t1 := time.Now()
				if !t1.After(start) {
					continue // прогрев
				}
				res.latencies = append(res.latencies, t1.Sub(t0))
				if reqErr != nil || status < 200 || status >= 300 {
					res.errors++
				}
				res.lastEnd = t1
			}
		}(i)
	}
	wg.Wait()

	var (
		all     []time.Duration
		errors  int
		lastEnd time.Time
	)
	for _, res := range results {
		all = append(all, res.latencies...)
		errors += res.errors
		if res.lastEnd.After(lastEnd) {
			lastEnd = res.lastEnd
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })

	total := len(all)
	elapsed := lastEnd.Sub(start).Seconds()
	if total == 0 || elapsed <= 0 {
		log.Fatal("нет успешных ответов за время замера")
	}

	fmt.Printf("scenario : GET %s\n", parsed.RequestURI())
	fmt.Printf("load     : %d workers, %s (+%s warmup)\n", *concurrency, *duration, *warmup)
	fmt.Printf("requests : %d, errors %d (%.2f%%)\n", total, errors, 100*float64(errors)/float64(total))
	fmt.Printf("rps      : %.1f\n", float64(total)/elapsed)
	fmt.Printf("latency  : p50 %.2f ms | p95 %.2f ms | p99 %.2f ms | max %.2f ms\n",
		ms(percentile(all, 0.50)), ms(percentile(all, 0.95)), ms(percentile(all, 0.99)), ms(all[total-1]))

	if *statsURL != "" {
		if stats, err := fetchStats(client, *statsURL); err == nil {
			fmt.Printf("pool     : MaxOpen=%d Open=%d InUse=%d Idle=%d WaitCount=%d WaitDuration=%s\n",
				stats.MaxOpen, stats.Open, stats.InUse, stats.Idle, stats.WaitCount,
				time.Duration(stats.WaitNS).Round(time.Microsecond))
		} else {
			fmt.Printf("pool     : n/a (%v)\n", err)
		}
	}
}

func fetchStats(client *http.Client, statsURL string) (poolStats, error) {
	var stats poolStats
	resp, err := client.Get(statsURL)
	if err != nil {
		return stats, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return stats, fmt.Errorf("status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return stats, err
	}
	return stats, nil
}

// percentile — ближайший ранг: p × N, округлённый вверх.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
