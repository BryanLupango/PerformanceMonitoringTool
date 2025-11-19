package main

import (
	"fmt"
	"log"
	"time"
)

// Scheduler handles the scheduled execution of reports
type Scheduler struct {
	config    *Config
	dbClient  *DatabaseClient
	generator *ReportGenerator
	runTime   time.Time
}

// NewScheduler creates a new scheduler
func NewScheduler(config *Config, dbClient *DatabaseClient, generator *ReportGenerator) (*Scheduler, error) {
	// Parse the run time from config (format: "HH:MM")
	runTime, err := time.Parse("15:04", config.Schedule.RunTime)
	if err != nil {
		return nil, fmt.Errorf("invalid run_time format (expected HH:MM): %w", err)
	}

	return &Scheduler{
		config:    config,
		dbClient:  dbClient,
		generator: generator,
		runTime:   runTime,
	}, nil
}

// Start begins the scheduler
func (s *Scheduler) Start() {
	log.Println("Scheduler started")
	log.Printf("Reports will be generated daily at %s", s.config.Schedule.RunTime)

	// Run immediately on startup for testing (optional - can be removed)
	log.Println("Running initial report generation...")
	s.runReports()

	// Schedule daily execution
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 
			s.runTime.Hour(), s.runTime.Minute(), 0, 0, now.Location())

		// If the scheduled time has passed today, schedule for tomorrow
		if next.Before(now) {
			next = next.Add(24 * time.Hour)
		}

		duration := next.Sub(now)
		log.Printf("Next report generation scheduled for: %s (in %s)", 
			next.Format("2006-01-02 15:04:05"), duration.Round(time.Second))

		// Wait until the scheduled time
		time.Sleep(duration)

		// Run the reports
		s.runReports()
	}
}

// runReports executes report generation for all enabled solutions
func (s *Scheduler) runReports() {
	startTime := time.Now()
	log.Printf("=== Starting report generation at %s ===", startTime.Format("2006-01-02 15:04:05"))

	enabledSolutions := s.config.GetEnabledSolutions()
	if len(enabledSolutions) == 0 {
		log.Println("WARNING: No enabled solutions found in configuration")
		return
	}

	// Use yesterday's date for the analysis (or current date - 1)
	// This ensures we have complete data for the day
	targetDate := time.Now().AddDate(0, 0, -1)
	reportDate := time.Now()

	successCount := 0
	failCount := 0

	for _, solution := range enabledSolutions {
		log.Printf("Processing solution: %s (ID: %d)", solution.SolutionName, solution.SolutionSetID)

		// Execute query
		result, err := s.dbClient.ExecutePerformanceQuery(solution.SolutionSetID, targetDate)
		if err != nil {
			log.Printf("ERROR: Failed to execute query for %s: %v", solution.SolutionName, err)
			failCount++
			continue
		}

		log.Printf("Query successful for %s - Found %d records", solution.SolutionName, result.RecordCount)

		// Generate report
		filename, err := s.generator.GenerateReport(solution.SolutionName, result, reportDate)
		if err != nil {
			log.Printf("ERROR: Failed to generate report for %s: %v", solution.SolutionName, err)
			failCount++
			continue
		}

		log.Printf("SUCCESS: Report generated for %s: %s", solution.SolutionName, filename)
		successCount++
	}

	duration := time.Since(startTime)
	log.Printf("=== Report generation completed in %s ===", duration.Round(time.Millisecond))
	log.Printf("Summary: %d succeeded, %d failed out of %d solutions", 
		successCount, failCount, len(enabledSolutions))
}

// RunOnce runs the report generation once and exits (useful for testing)
func (s *Scheduler) RunOnce() {
	log.Println("Running report generation once (test mode)...")
	s.runReports()
}
