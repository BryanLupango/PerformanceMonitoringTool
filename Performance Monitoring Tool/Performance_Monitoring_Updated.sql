-- IDSRunTime Statistics Analysis
-- Configurable parameters - modify these values as needed
DECLARE @TargetDate DATE = '2024-01-15';           -- Specify the target date
DECLARE @SolutionSetId INT = NULL;                 -- NULL for all, or specify ID

-- Main query with statistics calculation
WITH RuntimeData AS (
    SELECT 
        SolutionSetId,
        SolutionSetVersion,
        ApplicationId,
        CreateDate,
        CompletedDate,
        CurrentStatus,
        -- Calculate runtime duration in seconds
        DATEDIFF(SECOND, CreateDate, CompletedDate) AS RuntimeSeconds,
        -- Calculate runtime duration in minutes (decimal)
        CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT) / 60.0 AS RuntimeMinutes
    FROM IDSRunTime WITH (NOLOCK)
    WHERE 
        -- Filter by target date (using CreateDate for the day filter)
        CAST(CreateDate AS DATE) = @TargetDate
        -- Optional SolutionSetId filter
        AND (@SolutionSetId IS NULL OR SolutionSetId = @SolutionSetId)
        -- Ensure both dates are not null and CompletedDate > CreateDate
        AND CreateDate IS NOT NULL 
        AND CompletedDate IS NOT NULL
        AND CompletedDate > CreateDate
),
-- Moving average data: Get daily means for the past 90 days
DailyMeans AS (
    SELECT 
        CAST(CreateDate AS DATE) AS RunDate,
        AVG(CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT)) AS DailyMeanSeconds,
        AVG(CAST(DATEDIFF(SECOND, CreateDate, CompletedDate) AS FLOAT) / 60.0) AS DailyMeanMinutes
    FROM IDSRunTime WITH (NOLOCK)
    WHERE 
        -- Get data for the past 90 days from target date
        CAST(CreateDate AS DATE) BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate
        -- Apply same filters
        AND (@SolutionSetId IS NULL OR SolutionSetId = @SolutionSetId)
        AND CreateDate IS NOT NULL 
        AND CompletedDate IS NOT NULL
        AND CompletedDate > CreateDate
    GROUP BY CAST(CreateDate AS DATE)
),
-- Calculate moving averages
MovingAverages AS (
    SELECT
        -- 30-day moving average (mean of daily means for past 30 days)
        (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -29, @TargetDate) AND @TargetDate) AS MA30DaysSeconds,
        
        (SELECT ROUND(AVG(DailyMeanMinutes), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -29, @TargetDate) AND @TargetDate) AS MA30DaysMinutes,
        
        -- 60-day moving average
        (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -59, @TargetDate) AND @TargetDate) AS MA60DaysSeconds,
        
        (SELECT ROUND(AVG(DailyMeanMinutes), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -59, @TargetDate) AND @TargetDate) AS MA60DaysMinutes,
        
        -- 90-day moving average
        (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate) AS MA90DaysSeconds,
        
        (SELECT ROUND(AVG(DailyMeanMinutes), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate) AS MA90DaysMinutes,
        
        -- Count of days with data for each period
        (SELECT COUNT(DISTINCT RunDate)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -29, @TargetDate) AND @TargetDate) AS DaysWithData30,
        
        (SELECT COUNT(DISTINCT RunDate)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -59, @TargetDate) AND @TargetDate) AS DaysWithData60,
        
        (SELECT COUNT(DISTINCT RunDate)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate) AS DaysWithData90
),
PercentileData AS (
    SELECT 
        RuntimeSeconds,
        RuntimeMinutes,
        -- Calculate percentile ranks for each record
        PERCENT_RANK() OVER (ORDER BY RuntimeSeconds) AS PercentileRank,
        -- Row numbers for median calculation
        ROW_NUMBER() OVER (ORDER BY RuntimeSeconds) AS RowNum,
        COUNT(*) OVER () AS TotalRows
    FROM RuntimeData
)
SELECT 
    -- Configuration summary
    @TargetDate AS AnalysisDate,
    @SolutionSetId AS FilteredSolutionSetId,
    
    -- Record count
    (SELECT COUNT(*) FROM RuntimeData) AS RecordCount,
    
    -- Basic statistics (in seconds)
    ROUND(CAST(MIN(rd.RuntimeSeconds) AS FLOAT), 2) AS MinRuntimeSeconds,
    ROUND(CAST(MAX(rd.RuntimeSeconds) AS FLOAT), 2) AS MaxRuntimeSeconds,
    ROUND(AVG(CAST(rd.RuntimeSeconds AS FLOAT)), 2) AS MeanRuntimeSeconds,
    
    -- Median calculation
    (SELECT ROUND(AVG(CAST(RuntimeSeconds AS FLOAT)), 2) 
     FROM PercentileData 
     WHERE RowNum IN ((TotalRows + 1) / 2, (TotalRows + 2) / 2)) AS MedianRuntimeSeconds,
    
    -- Percentiles (in seconds) - compatible with older SQL Server versions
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
    
    -- Standard deviation (in seconds)
    ROUND(STDEV(CAST(rd.RuntimeSeconds AS FLOAT)), 2) AS StdDevRuntimeSeconds,
    
    -- 30-day moving average (mean of daily means for past 30 days)
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -29, @TargetDate) AND @TargetDate) AS MA30DaysSeconds,
        
    -- 60-day moving average
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -59, @TargetDate) AND @TargetDate) AS MA60DaysSeconds,

    -- 90-day moving average
    (SELECT ROUND(AVG(DailyMeanSeconds), 2)
         FROM DailyMeans
         WHERE RunDate BETWEEN DATEADD(DAY, -89, @TargetDate) AND @TargetDate) AS MA90DaysSeconds,
    
    -- Completed Applications (CurrentStatus = 1)
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 1) AS Completed,
    
    -- Exceptions (CurrentStatus = 8)
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 8) AS Exceptions,
    
    -- Terminated Applications (CurrentStatus = 9)
    (SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 9) AS Terminated
    
FROM RuntimeData rd;
