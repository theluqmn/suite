package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"main/services"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	db    *sql.DB
	store *sessions.CookieStore
}

func UserHandlerNew(db *sql.DB, store *sessions.CookieStore) *UserHandler {
	return &UserHandler{
		db: db,
		store: store,
	}
}

func (h *UserHandler) UserAuthenticate(c echo.Context) error {
	log.Printf("login attempt by %s", c.RealIP())
	db := h.db
	store := h.store

	username := c.FormValue("username")
	password := c.FormValue("password")

	if services.UserVerify(db, username, password) {
		session, _ := store.Get(c.Request(), "biscuit")

		session.Values["authenticated"] = true
		session.Values["username"] = username
		_ = session.Save(c.Request(), c.Response())

		return c.Redirect(http.StatusSeeOther, "/suite")
	}

	html := `<!DOCTYPE html>
	<html>
	<head><meta charset="utf-8"></head>
	<body>
	<script>
		alert("Invalid credentials");
		window.history.back();
	</script>
	</body>
	</html>`

	return c.HTML(http.StatusUnauthorized, html)
}