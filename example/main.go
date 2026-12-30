// Demo of dev-ui: go run ./example, then open http://127.0.0.1:8169
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"

	devui "github.com/SORNISITH/dev-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	check(devui.New(devui.Config{Router: r, Dev: true, Tools: []devui.Tool{
		{Name: "Home", URL: "/"},
		{Name: "Notes", URL: "/notes"},
	}}).Init())
	render := func(title, text string) gin.HandlerFunc {
		return func(c *gin.Context) {
			if name, set := c.GetQuery("theme"); set {
				if theme, ok := themeui.Find(name); ok {
					c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
				} else {
					c.SetCookie("theme", "", -1, "/", "", false, true)
				}
				c.Redirect(http.StatusSeeOther, c.Request.URL.Path)
				return
			}
			name, _ := c.Cookie("theme")
			theme, _ := themeui.Find(name)
			c.Header("Content-Type", "text/html; charset=utf-8")
			if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme, "Title": title, "Text": text}); err != nil {
				log.Print(err)
			}
		}
	}
	r.GET("/", render("dev-ui", "A bug button sits at the bottom right of this page. Click it to see the developer tools list."))
	r.GET("/notes", render("Notes", "This is the Notes page. The developer button is here too."))
	check(r.Run("127.0.0.1:8169"))
}
