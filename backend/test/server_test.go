// filepath: /home/purnama/Documents/notion-clone/backend/test/server_test.go
package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"notion-clone/internal/config"

	"github.com/gin-gonic/gin"
)

func TestServerStartup(t *testing.T) {
  
    config.LoadConfig() 
    r := gin.Default()
  
    r.GET("/api/v1/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    req, _ := http.NewRequest("GET", "/api/v1/health", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", w.Code)
    }
}