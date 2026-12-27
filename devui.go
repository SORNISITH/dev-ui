// Package devui:
//
//	err := devui.New(devui.Config{Router: r, Dev: true}).Init() // before the other modules
//
// Routes: GET /dev-tools.js, only with Dev
// Custom: Config{Prefix: "/my-tools.js"}
package devui

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/SORNISITH/kit"
	"github.com/gin-gonic/gin"
)

//go:embed web/dev.js
var script string

// Config [Public]: settings.
type Config struct {
	Router *gin.Engine               // required with Dev
	Dev    bool                      // true = the button on this computer; false (default) or GIN_MODE=release = nothing
	Prefix string                    // "/dev-tools.js" (default)
	Tools  []Tool                    // []devui.Tool{{Name: "Emails", URL: "/dev/emails"}}: your own pages, at the end of the list
	Allow  func(c *gin.Context) bool // who sees the button; this computer only (default)
}

// Module [Public]: shows a button with the developer pages of the app on every page.
type Module struct{ config Config }

// Tool [Public]: one developer page.
type Tool struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// known [Private]: modules with a developer page.
var known = []struct{ module, name string }{
	{"layout-module-app", "Layout dev"},
	{"settings-api", "Settings dev"},
	{"ui-studio", "UI studio"},
	{"monitor-api", "Monitor"},
}

// New [Public]: creates the module.
func New(config Config) *Module {
	config.Prefix = cmp.Or(config.Prefix, "/dev-tools.js")
	if config.Allow == nil {
		config.Allow = func(c *gin.Context) bool { return kit.Local(c.Request) }
	}
	return &Module{config: config}
}

// Init [Public]: adds the button to all routes that are mounted later.
func (m *Module) Init() error {
	c := m.config
	if !c.Dev || gin.Mode() == gin.ReleaseMode {
		return nil
	}
	if c.Router == nil {
		return errors.New("dev-ui: Router is required with Dev")
	}
	c.Router.Use(m.button)
	c.Router.GET(c.Prefix, m.handleScript)
	return nil
}

// Tools [Public]: the developer pages this app has.
func (m *Module) Tools() []Tool {
	tools := []Tool{}
	if m.config.Router == nil {
		return tools
	}
	routes := m.config.Router.Routes()
	for _, one := range known {
		url := ""
		for _, r := range routes {
			// the page of a module is its shortest address
			if r.Method == http.MethodGet && strings.HasPrefix(r.Handler, "github.com/SORNISITH/"+one.module+".") &&
				!strings.HasPrefix(r.Path, "/api/") && (url == "" || len(r.Path) < len(url)) {
				url = r.Path
			}
		}
		if url != "" {
			tools = append(tools, Tool{Name: one.name, URL: url})
		}
	}
	return append(tools, m.config.Tools...)
}

// button [Private]: adds the script after the HTML of a page.
func (m *Module) button(c *gin.Context) {
	// a browser says "document" for a page, other words for frames and scripts
	if to := c.GetHeader("Sec-Fetch-Dest"); c.Request.Method != http.MethodGet || to != "" && to != "document" || !m.config.Allow(c) {
		return
	}
	page := &pageWriter{ResponseWriter: c.Writer}
	c.Writer = page
	defer func() { c.Writer = page.ResponseWriter }()
	c.Next()
	if page.html {
		_, _ = page.ResponseWriter.WriteString(`<script src="` + m.config.Prefix + `" defer></script>`)
	}
}

// pageWriter [Private]: finds out if the answer is a page, and removes its length because the script comes after it.
type pageWriter struct {
	gin.ResponseWriter
	html bool
}

// check [Private]: looks at the header before it goes out.
func (w *pageWriter) check() {
	h := w.Header()
	if !w.Written() && strings.HasPrefix(h.Get("Content-Type"), "text/html") && h.Get("Content-Encoding") == "" && (w.Status() == http.StatusOK || w.Status() >= 400) {
		w.html = true
		h.Del("Content-Length")
	}
}

// Write [Public]: writes a part of the answer.
func (w *pageWriter) Write(data []byte) (int, error) {
	w.check()
	return w.ResponseWriter.Write(data)
}

// WriteString [Public]: like Write.
func (w *pageWriter) WriteString(text string) (int, error) {
	w.check()
	return w.ResponseWriter.WriteString(text)
}

// WriteHeaderNow [Public]: sends the header.
func (w *pageWriter) WriteHeaderNow() {
	w.check()
	w.ResponseWriter.WriteHeaderNow()
}

// Flush [Public]: sends everything now.
func (w *pageWriter) Flush() {
	w.check()
	w.ResponseWriter.Flush()
}

// handleScript [Route]: GET /dev-tools.js
func (m *Module) handleScript(c *gin.Context) {
	if !m.config.Allow(c) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	tools, err := json.Marshal(m.Tools())
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/javascript; charset=utf-8", []byte(strings.Replace(script, "[/*tools*/]", string(tools), 1)))
}
