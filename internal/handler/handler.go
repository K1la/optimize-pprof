package handler

import (
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

// Item represents a single item for optimization
type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

func New() *Handler { return &Handler{} }

// Add handler: /add?a=1&b=2
func (h *Handler) Add(c *gin.Context) {
	aStr := c.Query("a")
	bStr := c.Query("b")
	a, _ := strconv.ParseFloat(aStr, 64)
	b, _ := strconv.ParseFloat(bStr, 64)
	c.JSON(http.StatusOK, gin.H{"result": a + b})
}

// Items returns a slice of items (simulate DB) - OPTIMIZED VERSION
func (h *Handler) Items(c *gin.Context) {
	n := 1000
	items := make([]Item, n) // Pre-allocate slice with exact size
	for i := 0; i < n; i++ {
		items[i] = Item{
			ID:   i,
			Name: fmt.Sprintf("item-%d", i),
			Qty:  rand.Intn(1000),
		}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) ItemsOLD(c *gin.Context) {
	n := 1000
	items := make([]map[string]interface{}, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, map[string]interface{}{
			"id":   i,
			"name": fmt.Sprintf("item-%d", i),
			"qty":  rand.Intn(1000),
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// Heavy performs CPU-bound work
func (h *Handler) Heavy(c *gin.Context) {
	// simulate expensive computation
	work := 200000
	sum := 0.0
	for i := 0; i < work; i++ {
		x := math.Sin(float64(i)) * math.Sqrt(float64(i)+1)
		sum += x
	}
	c.JSON(http.StatusOK, gin.H{"res": sum})
}

// Alloc allocates memory and holds it briefly
func (h *Handler) Alloc(c *gin.Context) {
	size := 500000 // bytes
	buf := make([]byte, size)
	for i := range buf {
		buf[i] = byte(rand.Intn(256))
	}
	// keep for a short time to be visible in heap profile
	time.Sleep(500 * time.Millisecond)
	c.JSON(http.StatusOK, gin.H{"allocated": len(buf)})
	_ = buf
}
