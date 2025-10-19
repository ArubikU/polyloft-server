package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ArubikU/polyloft/server/api"
)

func main() {
	addr := flag.String("addr", ":8080", "Server address")
	flag.Parse()

	fmt.Println("🚀 Starting Polyloft Package Registry Server...")
	fmt.Printf("📦 Server listening on %s\n", *addr)
	fmt.Println("📝 Endpoints:")
	fmt.Println("   GET  /health - Health check")
	fmt.Println("   POST /api/auth/register - Register user")
	fmt.Println("   POST /api/auth/login - Login")
	fmt.Println("   GET  /api/packages - List packages")
	fmt.Println("   POST /api/packages - Publish package (requires auth)")
	fmt.Println("   GET  /api/packages/{author}/{name} - Get package")
	fmt.Println("   GET  /api/search?q={query} - Search packages")

	server := api.NewServer(*addr)
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
