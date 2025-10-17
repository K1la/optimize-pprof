package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	q := flag.Int("q", 10, "concurrency (goroutines)")
	url := flag.String("url", "http://localhost:8080/heavy", "target url")
	dur := flag.Duration("d", 10*time.Second, "duration")
	flag.Parse()

	var wg sync.WaitGroup
	stop := time.After(*dur)
	for i := 0; i < *q; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := &http.Client{Timeout: 5 * time.Second}
			for {
				select {
				case <-stop:
					return
				default:
					resp, err := client.Get(*url)
					if err == nil {
						resp.Body.Close()
					}
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println("done")
}
