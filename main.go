package main

import (
	"log"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	// Vercel's Go runtime passes the port to listen on in PORT, but Laravel
	// reads SERVER_PORT. An explicit SERVER_PORT still wins.
	if port := os.Getenv("PORT"); port != "" && os.Getenv("SERVER_PORT") == "" {
		os.Setenv("SERVER_PORT", port)
	}

	// On Vercel only the binary is deployed, so unpack the embedded public/
	// directory (Vite build and static files) where Laravel can read it.
	if os.Getenv("VERCEL") != "" && os.Getenv("APP_BASE_PATH") == "" {
		if err := stagePublicFiles(); err != nil {
			log.Fatalf("unpacking public files: %v", err)
		}
	}

	laravel.Run(bootstrap.Options())
}
