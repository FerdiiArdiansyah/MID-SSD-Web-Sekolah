package main

import (
	"log"

	"github.com/FerdiiArdiansyah/mid-ssd-web-sekolah/backend/config"
	"github.com/FerdiiArdiansyah/mid-ssd-web-sekolah/backend/routes"
)

func main() {

	cfg := config.LoadConfig()

	config.ConnectDatabase(cfg)

	e := routes.New()

	log.Println("Server running on http://localhost:" + cfg.AppPort)

	e.Logger.Fatal(e.Start(":" + cfg.AppPort))
}