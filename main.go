package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type Result struct {
	StatusCode int
	Error      error
}

func worker(id int, url string, jobs <-chan int, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for range jobs {
		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			results <- Result{StatusCode: 0, Error: err}
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			results <- Result{StatusCode: 0, Error: err}
			continue
		}

		results <- Result{StatusCode: resp.StatusCode, Error: nil}
		resp.Body.Close()
	}
}

func main() {
	url := flag.String("url", "", "URL of the service to be tested.")
	totalRequests := flag.Int("requests", 0, "Total number of requests.")
	concurrency := flag.Int("concurrency", 1, "Number of concurrent calls.")
	flag.Parse()

	if *url == "" || *totalRequests <= 0 || *concurrency <= 0 {
		fmt.Println("Error: --url, --requests, and --concurrency are required and must be positive.")
		flag.Usage()
		os.Exit(1)
	}

	startTime := time.Now()

	jobs := make(chan int, *totalRequests)
	results := make(chan Result, *totalRequests)
	var wg sync.WaitGroup

	for w := 1; w <= *concurrency; w++ {
		wg.Add(1)
		go worker(w, *url, jobs, results, &wg)
	}

	for j := 1; j <= *totalRequests; j++ {
		jobs <- j
	}
	close(jobs)

	wg.Wait()
	close(results)

	totalTime := time.Since(startTime)

	statusCounts := make(map[int]int)
	errorCount := 0
	for r := range results {
		if r.Error != nil {
			errorCount++
		} else {
			statusCounts[r.StatusCode]++
		}
	}

	fmt.Println("--- Relatório do Teste ---")
	fmt.Printf("Tempo total gasto na execução: %s\n", totalTime)
	fmt.Printf("Quantidade total de requests realizados: %d\n", *totalRequests)

	http200OK, ok := statusCounts[http.StatusOK]
	if !ok {
		http200OK = 0
	}
	fmt.Printf("Quantidade de requests com status HTTP 200: %d\n", http200OK)

	fmt.Println("Quantidade de requests com status HTTP diferente de 200:")
	for code, count := range statusCounts {
		if code == http.StatusOK {
			continue
		}
		fmt.Printf("  HTTP %d: %d\n", code, count)
	}
	fmt.Println("------------------------")
}
