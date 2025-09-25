package main

import (
	"log"
	"zoom-scheduler/internal/mongodb"
	"zoom-scheduler/internal/ui"
)

func main() {
	// Try to connect to MongoDB
	mongoClient, err := mongodb.NewClient()
	if err != nil {
		log.Printf("MongoDB not available, using JSON config: %v", err)
		// Fall back to original behavior
		app := ui.NewApplication()
		app.Run()
		return
	}
	defer mongoClient.Close()

	log.Println("Using MongoDB for configuration")
	app := ui.NewApplicationWithMongoDB(mongoClient)
	app.Run()
}
