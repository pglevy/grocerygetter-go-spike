package main

import (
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

	laravel.Run(bootstrap.Options())
}
