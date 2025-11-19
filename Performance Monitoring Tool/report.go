package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ReportGenerator handles CSV report generation
type ReportGenerator struct {
	outputDir  string
	dateFormat string
}

// NewReportGenerator creates a new report generator
func NewReportGenerator(outputDir, dateFormat string) (*ReportGenerator, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	return &ReportGenerator{
		outputDir:  outputDir,
		dateFormat: dateFormat,
	}, nil
}

// GenerateReport creates a CSV report for a solution
func (rg *ReportGenerator) GenerateReport(solutionName string, result *PerformanceResult, reportDate time.Time) (string, error) {
	// Generate filename: SolutionName_Performance_YYYY-MM-DD.csv
	dateStr := reportDate.Format(rg.dateFormat)
	filename := fmt.Sprintf("%s_Performance_%s.csv", solutionName, dateStr)
	filepath := filepath.Join(rg.outputDir, filename)

	// Create the CSV file
	file, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"AnalysisDate",
		"SolutionSetID",
		"RecordCount",
		"MinRuntimeSeconds",
		"MaxRuntimeSeconds",
		"MeanRuntimeSeconds",
		"MedianRuntimeSeconds",
		"Percentile90RuntimeSeconds",
		"Percentile95RuntimeSeconds",
		"Percentile99RuntimeSeconds",
		"StdDevRuntimeSeconds",
		"MA30DaysSeconds",
		"MA60DaysSeconds",
		"MA90DaysSeconds",
		"Completed",
		"Exceptions",
		"Terminated",
	}

	if err := writer.Write(header); err != nil {
		return "", fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write data row
	row := []string{
		result.AnalysisDate.Format("2006-01-02"),
		fmt.Sprintf("%d", result.FilteredSolutionSetID),
		fmt.Sprintf("%d", result.RecordCount),
		fmt.Sprintf("%.2f", result.MinRuntimeSeconds),
		fmt.Sprintf("%.2f", result.MaxRuntimeSeconds),
		fmt.Sprintf("%.2f", result.MeanRuntimeSeconds),
		formatNullFloat64(result.MedianRuntimeSeconds),
		formatNullFloat64(result.Percentile90RuntimeSeconds),
		formatNullFloat64(result.Percentile95RuntimeSeconds),
		formatNullFloat64(result.Percentile99RuntimeSeconds),
		formatNullFloat64(result.StdDevRuntimeSeconds),
		formatNullFloat64(result.MA30DaysSeconds),
		formatNullFloat64(result.MA60DaysSeconds),
		formatNullFloat64(result.MA90DaysSeconds),
		fmt.Sprintf("%d", result.Completed),
		fmt.Sprintf("%d", result.Exceptions),
		fmt.Sprintf("%d", result.Terminated),
	}

	if err := writer.Write(row); err != nil {
		return "", fmt.Errorf("failed to write CSV data: %w", err)
	}

	return filepath, nil
}

// formatNullFloat64 formats a sql.NullFloat64 value
func formatNullFloat64(nf sql.NullFloat64) string {
	if !nf.Valid {
		return "NULL"
	}
	return fmt.Sprintf("%.2f", nf.Float64)
}

