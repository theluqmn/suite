package main

import (
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
)

func main() {
	fmt.Print("\033[H\033[2J")
	log.Println("gello world!")

	// init echo server
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.IPExtractor = echo.ExtractIPFromXFFHeader()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()

	
}