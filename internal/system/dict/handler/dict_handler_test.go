package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterRoutes_NoWildcardConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(nil)

	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("RegisterRoutes panicked on wildcard conflict: %v", rec)
		}
	}()

	h.RegisterRoutes(r.Group("/api/v1"))

	routes := r.Routes()
	foundDeleteDict := false
	foundBatchDeleteItems := false
	for _, rt := range routes {
		if rt.Method == http.MethodDelete && rt.Path == "/api/v1/dicts/:id" {
			foundDeleteDict = true
		}
		if rt.Method == http.MethodDelete && rt.Path == "/api/v1/dicts/:id/items/:itemIds" {
			foundBatchDeleteItems = true
		}
	}
	if !foundDeleteDict {
		t.Fatalf("expected DELETE /api/v1/dicts/:id route to be registered")
	}
	if !foundBatchDeleteItems {
		t.Fatalf("expected DELETE /api/v1/dicts/:id/items/:itemIds route to be registered")
	}
}

func TestDelete_ReadsIdPathParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(nil)

	r.DELETE("/api/v1/dicts/:id", h.Delete)

	// Passing a non-numeric id exercises ParseIntList on the :id path parameter
	// without touching a nil service; if the handler read the wrong param name,
	// it would see an empty string instead of the invalid value.
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/dicts/not-a-number", nil)
	rec := httptest.NewRecorder()
	var capturedErr error
	r2 := gin.New()
	r2.Use(func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			capturedErr = c.Errors.Last().Err
		}
	})
	r2.DELETE("/api/v1/dicts/:id", h.Delete)
	r2.ServeHTTP(rec, req)

	if capturedErr == nil {
		t.Fatalf("expected parse error for non-numeric id param, got nil")
	}
	if got := capturedErr.Error(); got == "" || got == "字典ID不能为空" {
		t.Fatalf("expected invalid-format parse error from :id param, got %q", got)
	}
}
