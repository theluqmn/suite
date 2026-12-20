package main

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

//go:embed web
var webFiles embed.FS

type Template struct { templates *template.Template }

func (t *Template) Render(w io.Writer, name string, data any, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func registerRoutes(e *echo.Echo) {
	route := e.Group("/suite")

	// redirects
	route.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/suite/dash")
	})

	route.GET("", func(c echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/suite/dash")
	})

	route.Static("/api/static", "web/static")
}
 
// main server function
func main() {
	fmt.Print("\033[H\033[2J")
	log.Println("gello world!")
	
	// init echo server
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.IPExtractor = echo.ExtractIPFromXFFHeader()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()

	// start server
	log.Printf("starting at port: 6767...")
	err := e.Start(":6767")
	if err != nil {
		log.Fatalf("unexpected shut down: %v", err)
	}
}