package main

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"os"
	"log"
	"net/http"
	"database/sql"

	"main/handlers"
	"main/services"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

//go:embed web
var webFiles embed.FS

type Template struct { templates *template.Template }

func (t *Template) Render(w io.Writer, name string, data any, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

// register routes into echo before starting the server
func registerRoutes(e *echo.Echo, db *sql.DB, store *sessions.CookieStore) {
	route := e.Group("/suite")

	// redirects. theres two because apparently go echo treats 'suite' and 'suite/' as
	// two different URLs lol so this is very needed. sorry.
	route.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/suite/dash")
	})

	route.GET("", func(c echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/suite/dash")
	})

	// handlers
	webHandler := handlers.WebHandlerNew()
	userHandler := handlers.UserHandlerNew(db, store)

	// public routes
	route.GET("/login", webHandler.RenderLogin)
	route.POST("/login", userHandler.UserAuthenticate)

	// some static stuff
	route.Static("/api/static", "web/static")
}
 
// main server function
func main() {
	fmt.Print("\033[H\033[2J")
	log.Println("gello world!")
	
	var err error
	store := sessions.NewCookieStore([]byte("this-key-is-very-secret"))
	renderer := &Template{ templates: template.Must(template.ParseFS(os.DirFS("web"), "*.html", "*/*.html"))}

	// init db
	db, err := services.DatabaseNew("./database.sqlite")
	if err != nil {
		log.Fatalf("error initialising database: %v", err)
	}
	defer db.Close()
	
	// init echo server
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.IPExtractor = echo.ExtractIPFromXFFHeader()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	e.Renderer = renderer

	registerRoutes(e, db, store)

	// start server
	log.Printf("starting at port '6767'...")
	err = e.Start(":6767")
	if err != nil {
		log.Fatalf("unexpected shut down: %v", err)
	}
}