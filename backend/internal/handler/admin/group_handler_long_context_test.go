package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupHandlerLongContextPricingFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := newStubAdminService()
	handler := NewGroupHandlerWithConfig(svc, nil, nil, nil)
	r := gin.New()
	r.POST("/groups", handler.Create)
	r.PUT("/groups/:id", handler.Update)

	send := func(method, url, body string) {
		t.Helper()
		req := httptest.NewRequest(method, url, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	send(http.MethodPost, "/groups", `{"name":"custom pricing","platform":"openai","rate_multiplier":1,"long_context_pricing_enabled":true,"long_context_threshold_tokens":256000,"long_context_rate_multiplier":2.5}`)
	require.Len(t, svc.createdGroups, 1)
	require.True(t, svc.createdGroups[0].LongContextPricingEnabled)
	require.Equal(t, 256000, *svc.createdGroups[0].LongContextThresholdTokens)
	require.Equal(t, 2.5, *svc.createdGroups[0].LongContextRateMultiplier)

	send(http.MethodPut, "/groups/2", `{"long_context_threshold_tokens":358000}`)
	send(http.MethodPut, "/groups/2", `{"long_context_threshold_tokens":0}`)
	require.Len(t, svc.updatedGroups, 2)
	require.Equal(t, 358000, *svc.updatedGroups[0].LongContextThresholdTokens)
	require.Equal(t, 0, *svc.updatedGroups[1].LongContextThresholdTokens)
	require.Nil(t, svc.updatedGroups[0].LongContextRateMultiplier)
	require.Nil(t, svc.updatedGroups[0].LongContextPricingEnabled)
}
