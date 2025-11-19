package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config represents the application configuration
type Config struct {
	Database DatabaseConfig   `json:"database"`
	Schedule ScheduleConfig   `json:"schedule"`
	Output   OutputConfig     `json:"output"`
	Solutions []SolutionConfig `json:"solutions"`
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Server   string `json:"server"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
	Timeout  int    `json:"timeout"` // Connection timeout in seconds
}

// ScheduleConfig contains scheduling settings
type ScheduleConfig struct {
	RunTime string `json:"run_time"` // Format: "HH:MM" (24-hour format)
	Enabled bool   `json:"enabled"`
}

// OutputConfig contains output file settings
type OutputConfig struct {
	Directory string `json:"directory"`
	DateFormat string `json:"date_format"` // Go time format string
}

// SolutionConfig represents each solution to monitor
type SolutionConfig struct {
	SolutionSetID int    `json:"solution_set_id"`
	SolutionName  string `json:"solution_name"`
	Enabled       bool   `json:"enabled"`
}

// LoadConfig loads the configuration from a JSON file
func LoadConfig(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Database.Server == "" {
		return fmt.Errorf("database server cannot be empty")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("database name cannot be empty")
	}
	if c.Schedule.RunTime == "" {
		return fmt.Errorf("schedule run_time cannot be empty")
	}
	if c.Output.Directory == "" {
		return fmt.Errorf("output directory cannot be empty")
	}
	if len(c.Solutions) == 0 {
		return fmt.Errorf("at least one solution must be configured")
	}
	return nil
}

// GetEnabledSolutions returns only the enabled solutions
func (c *Config) GetEnabledSolutions() []SolutionConfig {
	var enabled []SolutionConfig
	for _, solution := range c.Solutions {
		if solution.Enabled {
			enabled = append(enabled, solution)
		}
	}
	return enabled
}
