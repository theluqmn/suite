// user authentication service
package services

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

// create a new user
func UserCreate(db *sql.DB, username string, access int, password string) error {
	q := fmt.Sprintf("INSERT OR IGNORE INTO users (username, access, password) VALUES ('%v', %v, '%v')", username, access, Hash(password))
	err := DatabaseExec(db, q)
	if err != nil {
		return err
	}

	log.Printf("new user created: %v", username)
	return nil
}

// verify if user has the right credentials
func UserVerify(db *sql.DB, username string, password string) bool {
	var dbPassword string

	err := db.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&dbPassword)
	if err != nil {
		return false
	}

	return CheckHash(dbPassword, password)
}

// verify if user has admin access. 0 = auditor, 1 = admin
func UserAdminAccess(db *sql.DB, username string) bool {
	var dbAccess int

	err := db.QueryRow("SELECT access FROM users WHERE username = ?", username).Scan(&dbAccess)
	if err != nil {
		return false
	}

	if dbAccess != 1 {
		return false
	}

	return true
} 

// hash a string
func Hash(input string) (string) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(input), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("error hashing string: %v", err)
	}
	
	return string(bytes)
}

// compare hash and a string
func CheckHash(hash, input string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input))
	return err == nil
}

// session authentication
func SessionAuthMiddleware(store *sessions.CookieStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			session, _ := store.Get(c.Request(), "biscuit")

			if auth, ok := session.Values["authenticated"].(bool); !ok || !auth {
				return c.Redirect(http.StatusSeeOther, "/suite/login")
			}

			return next(c)
		}
	}
}