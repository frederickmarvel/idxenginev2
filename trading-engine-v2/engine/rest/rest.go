package main

import (
	"fmt"
	"os"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/engine/rest/server"
	_ "gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/app"
	_ "gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/config"
)

func main() {
	// Create and start the server
	server := server.NewServer()
	fmt.Println("Starting the server...")
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
