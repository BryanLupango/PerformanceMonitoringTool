package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const (
	defaultConfigFile = "config.json"
)

func main() {
	// Parse command-line flags
	configFile := flag.String("config", defaultConfigFile, "Path to configuration file")
	runOnce := flag.Bool("once", false, "Run report generation once and exit (test mode)")
	flag.Parse()

	// Setup logger
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Println("=== Performance Monitoring Service Starting ===")

	// Load configuration
	log.Printf("Loading configuration from: %s", *configFile)
	config, err := LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Println("Configuration loaded successfully")

	// Initialize database client
	log.Println("Connecting to database...")
	dbClient, err := NewDatabaseClient(config.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database client: %v", err)
	}
	defer func() {
		log.Println("Closing database connection...")
		if err := dbClient.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()
	log.Println("Database connection established")

	// Initialize report generator
	log.Printf("Initializing report generator (output directory: %s)", config.Output.Directory)
	generator, err := NewReportGenerator(config.Output.Directory, config.Output.DateFormat)
	if err != nil {
		log.Fatalf("Failed to initialize report generator: %v", err)
	}
	log.Println("Report generator initialized")

	// Initialize scheduler
	scheduler, err := NewScheduler(config, dbClient, generator)
	if err != nil {
		log.Fatalf("Failed to initialize scheduler: %v", err)
	}

	// Check if running in test mode
	if *runOnce {
		scheduler.RunOnce()
		log.Println("Test run completed. Exiting.")
		return
	}

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start scheduler in a goroutine
	go scheduler.Start()

	// Wait for shutdown signal
	sig := <-sigChan
	log.Printf("Received signal: %v. Shutting down gracefully...", sig)
	log.Println("=== Performance Monitoring Service Stopped ===")
}
