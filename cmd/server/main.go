package main

import (
	"log"

	"sanguosha/internal/server"
)

func main() {
	cfg, err := server.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	srv, err := server.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := srv.Run(cfg.Server.Addr); err != nil {
		log.Fatal(err)
	}
}
