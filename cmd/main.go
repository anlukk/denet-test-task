package main

import (
	"log"
	"os"
	"os/signal"

	"github.com/anlukk/denet-test-task/internal/app"
)

func main() {
	application := app.NewApp()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	go func() {
		log.Println("Server is starting...")
		if err := application.Run(); err != nil {
			log.Printf("Server error: %v", err)
			quit <- os.Interrupt
		}
	}()

	<-quit
	log.Println("Shutting down server...")

	if err := application.Shutdown(); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server exited")
}
