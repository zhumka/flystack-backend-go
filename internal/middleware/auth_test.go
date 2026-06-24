package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/auth"
)

func init() { gin.SetMode(gin.TestMode) }

func TestBearerToken(t *testing.T) {
	cases := []struct {
		header   string
		wantOK   bool
		wantTok  string
	}{
		{"Bearer abc123", true, "abc123"},
		{"bearer abc123", true, "abc123"}, // регистр схемы не важен
		{"Token abc123", false, ""},
		{"", false, ""},
		{"Bearer ", false, ""},
	}
	for _, tc := range cases {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.header != "" {
			c.Request.Header.Set("Authorization", tc.header)
		}
		tok, ok := bearerToken(c)
		if ok != tc.wantOK || tok != tc.wantTok {
			t.Errorf("header %q: got (%q,%v), want (%q,%v)", tc.header, tok, ok, tc.wantTok, tc.wantOK)
		}
	}
}

func TestAuthRequired(t *testing.T) {
	jwt := auth.NewJWTManager("secret", time.Hour)
	token, _ := jwt.GenerateAccess("user-9", "admin")

	run := func(authHeader string) (int, string, string) {
		w := httptest.NewRecorder()
		c, engine := gin.CreateTestContext(w)
		var gotID, gotRole string
		engine.GET("/p", AuthRequired(jwt), func(c *gin.Context) {
			gotID, _ = UserID(c)
			role, _ := c.Get(ContextRole)
			gotRole, _ = role.(string)
			c.Status(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/p", nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		c.Request = req
		engine.ServeHTTP(w, req)
		return w.Code, gotID, gotRole
	}

	if code, id, role := run("Bearer " + token); code != http.StatusOK || id != "user-9" || role != "admin" {
		t.Errorf("valid token: code=%d id=%q role=%q", code, id, role)
	}
	if code, _, _ := run(""); code != http.StatusUnauthorized {
		t.Errorf("no token: code=%d, want 401", code)
	}
	if code, _, _ := run("Bearer garbage"); code != http.StatusUnauthorized {
		t.Errorf("bad token: code=%d, want 401", code)
	}
}

func TestAdminRequired(t *testing.T) {
	run := func(role any, setRole bool) int {
		w := httptest.NewRecorder()
		c, engine := gin.CreateTestContext(w)
		engine.GET("/a", func(c *gin.Context) {
			if setRole {
				c.Set(ContextRole, role)
			}
		}, AdminRequired(), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/a", nil)
		c.Request = req
		engine.ServeHTTP(w, req)
		return w.Code
	}

	if code := run("admin", true); code != http.StatusOK {
		t.Errorf("admin: code=%d, want 200", code)
	}
	if code := run("user", true); code != http.StatusForbidden {
		t.Errorf("user: code=%d, want 403", code)
	}
	if code := run(nil, false); code != http.StatusForbidden {
		t.Errorf("no role: code=%d, want 403", code)
	}
}
