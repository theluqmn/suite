package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Print("\033[H\033[2J")
	log.Println("gello world!")
}