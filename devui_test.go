package devui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func app(t *testing.T, config Config) *gin.Engine {
	t.Helper()
	r := gin.New()
	config.Router = r
	if err := New(config).Init(); err != nil {
		t.Fatal(err)
	}
	r.GET("/", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte("<h1>Hi</h1>")) })
	r.GET("/sized", func(c *gin.Context) {
		c.Header("Content-Length", "11")
		c.Data(http.StatusOK, "text/html", []byte("<h1>Hi</h1>"))
	})
	r.GET("/json", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	return r
}

func get(r http.Handler, path, from, to string) *httptest.ResponseRecorder {
	q := httptest.NewRequest(http.MethodGet, "http://localhost:8080"+path, nil)
	q.RemoteAddr = from
	q.Header.Set("Sec-Fetch-Dest", to)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	return w
}

func TestButton(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const here, away = "127.0.0.1:5000", "192.0.2.1:5000"
	dev := app(t, Config{Dev: true})
	for _, one := range []struct {
		name, path, from, to string
		app                  http.Handler
		want                 bool
	}{
		{"page", "/", here, "document", dev, true},
		{"frame", "/", here, "iframe", dev, false},
		{"fetch", "/", here, "empty", dev, false},
		{"another computer", "/", away, "document", dev, false},
		{"fixed length", "/sized", here, "document", dev, true},
		{"json", "/json", here, "document", dev, false},
		{"not dev", "/", here, "document", app(t, Config{}), false},
	} {
		w := get(one.app, one.path, one.from, one.to)
		if got := strings.HasSuffix(w.Body.String(), `<script src="/dev-tools.js" defer></script>`); w.Code != http.StatusOK || got != one.want {
			t.Errorf("%s: %d, button = %v", one.name, w.Code, got)
		}
	}
	server := httptest.NewServer(dev)
	defer server.Close()
	answer, err := http.Get(server.URL + "/sized")
	if err != nil {
		t.Fatal(err)
	}
	defer answer.Body.Close()
	if body, err := io.ReadAll(answer.Body); err != nil || !strings.HasSuffix(string(body), "</script>") {
		t.Errorf("real server: %q %v", body, err)
	}
	if w := get(dev, "/dev-tools.js", here, "script"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "const tools = [];") {
		t.Errorf("script: %d %s", w.Code, w.Body)
	}
	if w := get(dev, "/dev-tools.js", away, "script"); w.Code != http.StatusForbidden {
		t.Errorf("script from another computer: %d", w.Code)
	}
	open := app(t, Config{Dev: true, Tools: []Tool{{Name: "Emails", URL: "/dev/emails"}}, Allow: func(*gin.Context) bool { return true }})
	if w := get(open, "/", away, "document"); !strings.Contains(w.Body.String(), "/dev-tools.js") {
		t.Error("Allow is not used")
	}
	if w := get(open, "/dev-tools.js", away, "script"); !strings.Contains(w.Body.String(), `{"name":"Emails","url":"/dev/emails"}`) {
		t.Errorf("own page: %s", w.Body)
	}
	gin.SetMode(gin.ReleaseMode)
	defer gin.SetMode(gin.TestMode)
	if w := get(app(t, Config{Dev: true}), "/dev-tools.js", here, "script"); w.Code != http.StatusNotFound {
		t.Errorf("script online: %d", w.Code)
	}
}

func TestRouterRequired(t *testing.T) {
	if New(Config{Dev: true}).Init() == nil {
		t.Error("no error without Router")
	}
}
