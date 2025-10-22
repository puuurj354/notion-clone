
package test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"notion-clone/internal/handler"

	"github.com/gin-gonic/gin"
)

func TestRegisterUser(t *testing.T) {
    r := gin.Default()
    r.POST("/auth/register", handler.RegisterUser)

    body := `{"email":"test@example.com","password":"pass123"}`
    req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Errorf("Expected 201, got %d", w.Code)
    }
}