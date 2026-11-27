package http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func TestValidCallbackToken(t *testing.T) {
	cases := []struct {
		name          string
		got, expected string
		want          bool
	}{
		{"matching token", "secret-token", "secret-token", true},
		{"wrong token", "guess", "secret-token", false},
		{"missing header", "", "secret-token", false},
		{"prefix of the token", "secret", "secret-token", false},
		{"no token configured", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ValidCallbackToken(c.got, c.expected); got != c.want {
				t.Errorf("ValidCallbackToken(%q, %q) = %v, want %v", c.got, c.expected, got, c.want)
			}
		})
	}
}

// The callback must be rejected before any payment logic runs; the controller has no use case here, so reaching it
// would panic and fail the test.
func TestXenditCallback_RejectsUnverifiedRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log := logrus.New()
	log.SetOutput(io.Discard)

	cases := []struct {
		name       string
		configured string
		header     string
		wantStatus int
	}{
		{"no token configured, no header", "", "", http.StatusInternalServerError},
		{"no token configured, any header", "", "anything", http.StatusInternalServerError},
		{"missing header", "secret-token", "", http.StatusUnauthorized},
		{"wrong header", "secret-token", "guess", http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := viper.New()
			v.Set("XENDIT_TOKEN", c.configured)
			pc := &PaymentController{Log: log, Viper: v}

			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/payment/xendit/callback", strings.NewReader(`{"status":"PAID"}`))
			if c.header != "" {
				ctx.Request.Header.Set("x-callback-token", c.header)
			}

			pc.XenditCallback(ctx)

			if rec.Code != c.wantStatus {
				t.Errorf("status = %d, want %d (body %s)", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}
