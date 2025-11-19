# Performance Monitoring Service

A Windows-based Golang service that executes SQL performance monitoring queries and generates CSV reports on a scheduled basis.

## Features

- **Scheduled Execution**: Runs daily at a configured time
- **Multiple Solutions**: Generates reports for multiple SolutionSetIDs
- **CSV Output**: Creates well-formatted CSV reports with performance metrics
- **Configurable**: JSON-based configuration for easy customization
- **Robust Error Handling**: Comprehensive logging and error management
- **Windows Service Compatible**: Designed to run as a Windows service

## Performance Metrics Included

Each report includes the following metrics:
- Analysis Date
- Solution Set ID
- Record Count
- Min/Max/Mean Runtime (seconds)
- Median Runtime
- Percentile measurements (90th, 95th, 99th)
- Standard Deviation
- Moving Averages (30, 60, 90 days)
- **Completed** - Count of applications with CurrentStatus = 1
- **Exceptions** - Count of applications with CurrentStatus = 8
- **Terminated** - Count of applications with CurrentStatus = 9

## Prerequisites

- Go 1.21 or higher
- Windows OS
- SQL Server database access
- Network connectivity to the database server

## Installation

### 1. Clone or Download the Project

```bash
git clone <repository-url>
cd performance-monitoring-service
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure the Application

Copy the example configuration file:

```bash
copy config.json.example config.json
```

Edit `config.json` with your settings:

```json
{
  "database": {
    "server": "your-sql-server.company.com",
    "port": 1433,
    "database": "YourDatabase",
    "username": "service_account",
    "password": "secure_password",
    "timeout": 30
  },
  "schedule": {
    "run_time": "02:00",
    "enabled": true
  },
  "output": {
    "directory": "C:\\Reports\\Performance",
    "date_format": "2006-01-02"
  },
  "solutions": [
    {
      "solution_set_id": 1,
      "solution_name": "MainApplication",
      "enabled": true
    }
  ]
}
```

### 4. Build the Application

```bash
go build -o performance-monitor.exe
```

## Configuration Reference

### Database Section
- `server`: SQL Server hostname or IP address
- `port`: SQL Server port (default: 1433)
- `database`: Database name containing the IDSRunTime table
- `username`: Database username
- `password`: Database password
- `timeout`: Connection timeout in seconds

### Schedule Section
- `run_time`: Time to run reports daily (24-hour format: "HH:MM")
- `enabled`: Enable/disable scheduling (true/false)

### Output Section
- `directory`: Directory path for CSV reports (will be created if it doesn't exist)
- `date_format`: Go time format string for report filenames (default: "2006-01-02")

### Solutions Section
Array of solutions to monitor. Each solution has:
- `solution_set_id`: The SolutionSetID from the database
- `solution_name`: Name used in the report filename
- `enabled`: Whether to generate reports for this solution

## Usage

### Run Once (Test Mode)

Test the service without scheduling:

```bash
performance-monitor.exe -once
```

### Run as Scheduled Service

Start the service with scheduling enabled:

```bash
performance-monitor.exe
```

The service will:
1. Run immediately on startup (initial test)
2. Schedule the next execution at the configured time
3. Continue running and executing daily

### Custom Configuration File

Specify a different configuration file:

```bash
performance-monitor.exe -config "C:\path\to\custom-config.json"
```

## Report File Naming

Reports are named using the pattern:
```
{SolutionName}_Performance_{Date}.csv
```

Example: `MainApplication_Performance_2024-01-15.csv`

## Output Example

```csv
AnalysisDate,SolutionSetID,RecordCount,MinRuntimeSeconds,MaxRuntimeSeconds,MeanRuntimeSeconds,MedianRuntimeSeconds,Percentile90RuntimeSeconds,Percentile95RuntimeSeconds,Percentile99RuntimeSeconds,StdDevRuntimeSeconds,MA30DaysSeconds,MA60DaysSeconds,MA90DaysSeconds,Completed,Exceptions,Terminated
2024-01-15,1,1250,12.50,456.30,89.45,75.20,145.67,189.23,298.45,45.67,85.30,87.45,88.90,1200,30,20
```

## Running as a Windows Service

To run this application as a Windows service, you can use a service wrapper like NSSM (Non-Sucking Service Manager):

### 1. Install NSSM

Download NSSM from: https://nssm.cc/download

### 2. Install the Service

```cmd
nssm install PerformanceMonitor "C:\path\to\performance-monitor.exe"
nssm set PerformanceMonitor AppDirectory "C:\path\to\application"
nssm set PerformanceMonitor Description "Performance Monitoring Report Service"
nssm set PerformanceMonitor Start SERVICE_AUTO_START
```

### 3. Start the Service

```cmd
nssm start PerformanceMonitor
```

### 4. View Logs

Check the Windows Event Viewer or configure NSSM to log to files:

```cmd
nssm set PerformanceMonitor AppStdout "C:\Logs\performance-monitor-out.log"
nssm set PerformanceMonitor AppStderr "C:\Logs\performance-monitor-err.log"
```

## Logging

The application logs to stdout/stderr with the following information:
- Service startup and shutdown
- Configuration loading
- Database connection status
- Report generation progress
- Success/failure for each solution
- Detailed error messages

Example log output:
```
2024/01/15 02:00:00 === Starting report generation at 2024-01-15 02:00:00 ===
2024/01/15 02:00:00 Processing solution: MainApplication (ID: 1)
2024/01/15 02:00:01 Query successful for MainApplication - Found 1250 records
2024/01/15 02:00:01 SUCCESS: Report generated for MainApplication: C:\Reports\Performance\MainApplication_Performance_2024-01-15.csv
2024/01/15 02:00:01 === Report generation completed in 1.234s ===
2024/01/15 02:00:01 Summary: 1 succeeded, 0 failed out of 1 solutions
```

## Troubleshooting

### Database Connection Issues

If you see connection errors:
1. Verify the server hostname and port
2. Check firewall rules allow SQL Server connections
3. Confirm credentials are correct
4. Test connectivity with SQL Server Management Studio

### No Data Found

If reports show "no data found":
1. Verify the target date has data in IDSRunTime table
2. Check the SolutionSetID exists in the database
3. Ensure CreateDate and CompletedDate are populated
4. The service analyzes the previous day's data by default

### Permission Issues

If file creation fails:
1. Ensure the output directory is writable
2. Run the service with appropriate permissions
3. Check Windows folder permissions

### Scheduling Not Working

If reports don't run at scheduled time:
1. Verify the `run_time` format is "HH:MM" (24-hour)
2. Check system time zone settings
3. Ensure the service is running continuously

## Development

### Project Structure

```
performance-monitoring-service/
├── main.go              # Application entry point
├── config.go            # Configuration handling
├── database.go          # Database operations
├── report.go            # CSV report generation
├── scheduler.go         # Scheduling logic
├── go.mod               # Go module dependencies
├── config.json.example  # Example configuration
└── README.md            # This file
```

### Testing

Run tests:
```bash
go test ./...
```

Build for Windows from another OS:
```bash
GOOS=windows GOARCH=amd64 go build -o performance-monitor.exe
```

## License

[Your License Here]

## Support

For issues or questions, please contact [Your Contact Information]
