package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/C3cis/tutorial-vpn/api/middleware"
)

func requisitarComNivel(t *testing.T, nivel string) int {
	t.Helper()

	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/admin/sistemas", func(c *gin.Context) {
		c.Set("level", nivel)
		c.Next()
	}, middleware.AdminOnly, func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/sistemas", nil)
	r.ServeHTTP(w, req)

	return w.Code
}

func TestAdminOnlyNegaSemOGrupo(t *testing.T) {
	t.Parallel()

	if status := requisitarComNivel(t, "Comum"); status != 403 {
		t.Fatalf("status = %d, queria 403", status)
	}
}

func TestAdminOnlyNegaSemNivel(t *testing.T) {
	t.Parallel()

	if status := requisitarComNivel(t, ""); status != 403 {
		t.Fatalf("status = %d, queria 403", status)
	}
}

func TestAdminOnlyDeixaAdministrador(t *testing.T) {
	t.Parallel()

	if status := requisitarComNivel(t, "Administrador"); status != 200 {
		t.Fatalf("status = %d, queria 200", status)
	}
}
