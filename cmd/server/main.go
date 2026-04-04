package main

import (
	"log"

	"sanguosha/internal/server"
)

func main() {
	srv := server.NewServer()
	if err := srv.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
