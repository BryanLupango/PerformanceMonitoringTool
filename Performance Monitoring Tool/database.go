package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
)

// DatabaseClient handles database operations
type DatabaseClient struct {
	db     *sql.DB
	config DatabaseConfig
}

// NewDatabaseClient creates a new database client
func NewDatabaseClient(config DatabaseConfig) (*DatabaseClient, error) {
	connString := fmt.Sprintf(
		"server=%s;port=%d;database=%s;user id=%s;password=%s;connection timeout=%d",
		config.Server,
		config.Port,
		config.Database,
		config.Username,
		config.Password,
		config.Timeout,
	)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Timeout)*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DatabaseClient{
		db:     db,
		config: config,
	}, nil
}

// Close closes the database connection
func (dc *DatabaseClient) Close() error {
	if dc.db != nil {
		return dc.db.Close()
	}
	return nil
}

// ExecutePerformanceQuery executes the performance monitoring query for a specific solution
func (dc *DatabaseClient) ExecutePerformanceQuery(solutionSetID int, targetDate time.Time) (*PerformanceResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(dc.config.Timeout)*time.Second)
	defer cancel()

	query := `
-- IDSRunTime Statistics Analysis
DECLARE @TargetDate DATE = @p1;
DECLARE @SolutionSetId INT = @p2;

-- Main query with statistics calculation
WITH RuntimeData AS (
    SELECT 
        SolutionSetId,
        SolutionSetVersion,
        ApplicationId,
        CreateDate,
        CompletedDate,
        CurrentStatus,
        DATEDIFF(SECOND, CreateDate, CompletedDate) AS RuntimeSeconds,
        CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT) / 60.0 AS RuntimeMinutes
    FROM IDSRunTime WITH (NOLOCK)
    WHERE 
        CAST(CreateDate AS DATE) = @TargetDate
        AND (@SolutionSetId IS NULL OR SolutionSetId = @SolutionSetId)
        AND CreateDate IS NOT NULL 
        AND CompletedDate IS NOT NULL
        AND CompletedDate > CreateDate
),
DailyMeans AS (
    SELECT 
        CAST(CreateDate AS DATE) AS RunDate,
        AVG(CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT)) AS DailyMeanSeconds,
        AVG(CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT) / 60.0) AS DailyMeanMinutes
    FROM IDSRunTime WITH (NOLOCK)
    WHERE 
        CAST(CreateDate AS DATE) BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate
        AND (@SolutionSetId IS NULL OR SolutionSetId = @SolutionSetId)
        AND CreateDate IS NOT NULL 
        AND CompletedDate IS NOT NULL
        AND CompletedDate > CreateDate
    GROUP BY CAST(CreateDate AS DATE)
),
PercentileData AS (
    SELECT 
        RuntimeSeconds,
        RuntimeMinutes,
        PERCENT_RANK() OVER (ORDER BY RuntimeSeconds) AS PercentileRank,
        ROW_NUMBER() OVER (ORDER BY RuntimeSeconds) AS RowNum,
        COUNT(*) OVER () AS TotalRows
    FROM RuntimeData
)
SELECT 
    @TargetDate AS AnalysisDate,
    @SolutionSetId AS FilteredSolutionSetId,
    (SELECT COUNT(*) FROM RuntimeData) AS RecordCount,
    ROUND(CAST(MIN(rd.RuntimeSeconds) AS FLOAT), 2) AS MinRuntimeSeconds,
    ROUND(CAST(MAX(rd.RuntimeSeconds) AS FLOAT), 2) AS MaxRuntimeSeconds,
    ROUND(AVG(CAST(rd.RuntimeSeconds AS FLOAT)), 2) AS MeanRuntimeSeconds,
    (SELECT ROUND(AVG(CAST(RuntimeSeconds AS FLOAT)), 2) 
     FROM PercentileData 
     WHERE RowNum IN ((TotalRows + 1) / 2, (TotalRows + 2) / 2)) AS MedianRuntimeSeconds,
    (SELECT ROUND(CAST(RuntimeSeconds AS FLOAT), 2)
     FROM PercentileData 
     WHERE RowNum = CASE 
         WHEN CEILING(0.90 * TotalRows) = 0 THEN 1 
         ELSE CEILING(0.90 * TotalRows) 
     END) AS Percentile90RuntimeSeconds,
    (SELECT ROUND(CAST(RuntimeSeconds AS FLOAT), 2)
     FROM PercentileData 
     WHERE RowNum = CASE 
         WHEN CEILING(0.95 * TotalRows) = 0 THEN 1 
         ELSE CEILING(0.95 * TotalRows) 
     END) AS Percentile95RuntimeSeconds,
    (SELECT ROUND(CAST(RuntimeSeconds AS FLOAT), 2)
     FROM PercentileData 
     WHERE RowNum = CASE 
         WHEN CEILING(0.99 * TotalRows) = 0 THEN 1 
         WHEN CEILING(0.99 * TotalRows) > TotalRows THEN TotalRows
         ELSE CEILING(0.99 * TotalRows) 
     END) AS Percentile99RuntimeSeconds,
    ROUND(STDEV(CAST(rd.RuntimeSeconds AS FLOAT)), 2) AS StdDevRuntimeSeconds,
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -29, @TargetDate) AND @TargetDate) AS MA30DaysSeconds,
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -59, @TargetDate) AND @TargetDate) AS MA60DaysSeconds,
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate) AS MA90DaysSeconds,
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 1) AS Completed,
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 8) AS Exceptions,
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 9) AS Terminated
FROM RuntimeData rd;`

	row := dc.db.QueryRowContext(ctx, query, targetDate.Format("2006-01-02"), solutionSetID)

	var result PerformanceResult
	err := row.Scan(
		&result.AnalysisDate,
		&result.FilteredSolutionSetID,
		&result.RecordCount,
		&result.MinRuntimeSeconds,
		&result.MaxRuntimeSeconds,
		&result.MeanRuntimeSeconds,
		&result.MedianRuntimeSeconds,
		&result.Percentile90RuntimeSeconds,
		&result.Percentile95RuntimeSeconds,
		&result.Percentile99RuntimeSeconds,
		&result.StdDevRuntimeSeconds,
		&result.MA30DaysSeconds,
		&result.MA60DaysSeconds,
		&result.MA90DaysSeconds,
		&result.Completed,
		&result.Exceptions,
		&result.Terminated,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data found for SolutionSetID %d on date %s", solutionSetID, targetDate.Format("2006-01-02"))
		}
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &result, nil
}

// PerformanceResult represents the result of the performance query
type PerformanceResult struct {
	AnalysisDate               time.Time
	FilteredSolutionSetID      int
	RecordCount                int
	MinRuntimeSeconds          float64
	MaxRuntimeSeconds          float64
	MeanRuntimeSeconds         float64
	MedianRuntimeSeconds       sql.NullFloat64
	Percentile90RuntimeSeconds sql.NullFloat64
	Percentile95RuntimeSeconds sql.NullFloat64
	Percentile99RuntimeSeconds sql.NullFloat64
	StdDevRuntimeSeconds       sql.NullFloat64
	MA30DaysSeconds            sql.NullFloat64
	MA60DaysSeconds            sql.NullFloat64
	MA90DaysSeconds            sql.NullFloat64
	Completed                  int
	Exceptions                 int
	Terminated                 int
}
