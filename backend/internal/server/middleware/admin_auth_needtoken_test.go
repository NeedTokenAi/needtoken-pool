package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestShouldSkipAdminOpsReadAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newCtx := func(method, path string, status int) *gin.Context {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(method, path, nil)
		c.Status(status)
		c.Writer.WriteHeaderNow()
		return c
	}

	t.Setenv("NEEDTOKEN_AUDIT_SKIP_OPS_GET", "")
	assert.False(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/ops/concurrency", http.StatusOK)))

	t.Setenv("NEEDTOKEN_AUDIT_SKIP_OPS_GET", "true")
	assert.True(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/ops/concurrency", http.StatusOK)))
	assert.True(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/ops/account-availability", http.StatusOK)))
	// Failures, writes, and non-ops admin endpoints must remain audited.
	assert.False(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/ops/concurrency", http.StatusForbidden)))
	assert.False(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/ops/concurrency", http.StatusUnauthorized)))
	assert.False(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodPost, "/api/v1/admin/ops/concurrency", http.StatusOK)))
	assert.False(t, shouldSkipAdminOpsReadAudit(newCtx(http.MethodGet, "/api/v1/admin/users", http.StatusOK)))
}
