package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func BenchmarkAdd(b *testing.B) {
	gin.SetMode(gin.TestMode)
	h := New()

	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/add?a=1&b=2", nil)

		h.Add(c)
	}
}

func BenchmarkItems(b *testing.B) {
	gin.SetMode(gin.TestMode)
	h := New()

	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/items", nil)

		h.Items(c)
	}
}

func BenchmarkHeavy(b *testing.B) {
	gin.SetMode(gin.TestMode)
	h := New()

	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/heavy", nil)

		h.Heavy(c)
	}
}
