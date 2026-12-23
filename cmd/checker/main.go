package main

import (
	"context"
	"fmt"
	"os/signal"
	"site-checker/internal/checker"
	"sync"
	"sync/atomic"
	"syscall"
)

const limit = 3

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	run(ctx)
}

func run(ctx context.Context) {

	var wg sync.WaitGroup
	var counter atomic.Int32

	sem := make(chan struct{}, limit)
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://go.dev",
		"https://stackoverflow.com",
		"https://wikipedia.org",
		"https://example.com",
		"https://pkg.go.dev",
		"https://httpbin.org/status/404",
		"https://httpbin.org/status/500",
		"https://example.invalid",
	}

loop:
	for _, url := range urls {
		select {
		case <-ctx.Done():
			break loop
		case sem <- struct{}{}:
			if ctx.Err() != nil {
				<-sem
				break loop
			}

			wg.Add(1)
			go func() {
				defer wg.Done()

				defer func() {
					<-sem
				}()

				statusCode, err := checker.CheckUrl(url)

				if err != nil {
					fmt.Printf("%s respond with error %v \n", url, err)
					return
				}

				if statusCode >= 200 && statusCode < 300 {
					counter.Add(1)
				}

				fmt.Printf("%s respond with status code %d \n", url, statusCode)
			}()
		}

	}

	wg.Wait()

	fmt.Printf("total available - %d", counter.Load())
}
