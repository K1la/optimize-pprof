package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/K1la/optimize-pprof/internal/handler"
	"github.com/gin-gonic/gin"
	_ "net/http/pprof"
)

func main() {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	h := handler.New()

	r.GET("/add", h.Add)     // ?a=1&b=2
	r.GET("/items", h.Items) // returns JSON list (simulates DB)
	r.GET("/heavy", h.Heavy) // CPU-heavy handler for profiling
	r.GET("/alloc", h.Alloc) // allocates memory to simulate high mem usage

	// pprof on default net/http mux at /debug/pprof (runs on same process)
	// Start a plain net/http server for pprof on :6060
	go func() {
		log.Println("pprof server: http://localhost:6060/debug/pprof/")
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			log.Printf("pprof server error: %v", err)
		}
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	s := &http.Server{
		Addr:           ":" + port,
		Handler:        r,
		ReadTimeout:    5 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	log.Printf("listening on :%s", port)
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
