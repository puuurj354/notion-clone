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

	body := `{"Name":"testUser","username":"testuser","email":"test@example.com","password":"pass123"}`
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", w.Code)
	}
}

func TestRegisterUser_Success(t *testing.T) {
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

	// Add: Check response body for user ID or email
	expected := `{"id":1,"email":"test@example.com"}` 
	if w.Body.String() != expected {
		t.Errorf("Expected body %s, got %s", expected, w.Body.String())
	}
}

func TestRegisterUser_InvalidJSON(t *testing.T) {
	r := gin.Default()
	r.POST("/auth/register", handler.RegisterUser)

	body := `{"email":"invalid","password":""}` // Invalid email, empty password
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestRegisterUser_MissingFields(t *testing.T) {
	r := gin.Default()
	r.POST("/auth/register", handler.RegisterUser)

	body := `{"email":"test@example.com"}` // Missing password
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

