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
	"bufio"
	"strings"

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

func setup() (username, password string) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("\033[H\033[2J")
	fmt.Println("Howdy! An admin needs to be set up first before Lattice can run.")
	fmt.Println("Please enter the required credentials below:")

	fmt.Print("\nUsername: ")
	username, _ = reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("\nPassword: ")
	password, _ = reader.ReadString('\n')
	password = strings.TrimSpace(password)

	// confirm credentials
	fmt.Println("\nConfirm your credentials?\nYou can change this later on the dashboard, dw :)")
	fmt.Printf("Username: %s", username)
	fmt.Printf("Password: %s", password)

	fmt.Println("\nSuite will run after your confirmation")

	fmt.Print("Confirm? (y/n): ")
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" {
		setup()
		return
	}

	return username, password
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

	// authentication required
	private := route.Group("")
	private.Use(services.SessionAuthMiddleware(store))

	private.GET("/dash", webHandler.RenderDash)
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

	// run setup if no admin user
	rows, err := db.Query("SELECT username FROM users WHERE access=1;")
	if err != nil {
		log.Fatalf("error checking for admins: %v", err)
	}

	hasAdmins := rows.Next()
	rows.Close()

	if !hasAdmins {
		username, password := setup()
		err := services.UserCreate(db, username, 1, password)
		if err != nil {
			log.Fatalf("error creating admin: %v", err)
		}

		log.Println("initial admin setup complete")
	}
	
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