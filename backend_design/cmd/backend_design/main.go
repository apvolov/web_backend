package main

import (
	"log"

	"backend_design/internal/api"
)

func main() {
	log.Println("Application start!")
	api.StartServer()
	log.Println("Application terminated")
}
