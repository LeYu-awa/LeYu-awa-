package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAdminOnlyAllowsUintRoleID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Set("role_id", uint(1))

	called := false
	handler := AdminOnly()
	handler(context)
	if !context.IsAborted() {
		called = true
	}

	if !called {
		t.Fatalf("expected uint role_id=1 to pass admin middleware")
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestAdminOnlyRejectsNonAdminRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Set("role_id", uint(2))

	handler := AdminOnly()
	handler(context)

	if !context.IsAborted() {
		t.Fatalf("expected non-admin request to be aborted")
	}
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestNormalizeRoleIDSupportsCommonTypes(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  uint
		ok    bool
	}{
		{name: "uint", value: uint(1), want: 1, ok: true},
		{name: "int", value: int(1), want: 1, ok: true},
		{name: "float64", value: float64(1), want: 1, ok: true},
		{name: "string", value: "1", want: 1, ok: true},
		{name: "negative", value: -1, want: 0, ok: false},
		{name: "invalid string", value: "admin", want: 0, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := normalizeRoleID(tt.value)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}
