╔═══════════════════════════════════════════════════════════════════════╗
║                                                                       ║
║         PERFORMANCE MONITORING SERVICE - VERSION 1.1                  ║
║                                                                       ║
║                    ⭐ UPDATED WITH NEW FEATURES ⭐                    ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝

📦 WHAT'S INCLUDED
═══════════════════

✅ Complete Golang Windows service for SQL Server performance monitoring
✅ Daily scheduled CSV report generation
✅ NEW: Application status tracking (Completed/Exceptions/Terminated)
✅ NEW: NOLOCK hints for improved query performance
✅ Multi-solution support via JSON configuration
✅ Comprehensive documentation and examples

🎯 QUICK START (5 MINUTES)
═══════════════════════════

1️⃣  READ THIS FIRST
   → FILE_INDEX.md (navigation to all files)

2️⃣  UNDERSTAND THE UPDATES
   → QUICK_REFERENCE.md (what's new and how to use)
   → UPDATE_SUMMARY.md (detailed changes)

3️⃣  SET UP THE SERVICE
   → Copy config.json.example to config.json
   → Edit database connection settings
   → Run build.bat

4️⃣  TEST IT
   → performance-monitor.exe -once

5️⃣  INSTALL (OPTIONAL)
   → Run install-service.ps1 as Administrator

📊 NEW IN VERSION 1.1
═══════════════════════

Three new columns added to CSV reports:
  • Completed    - Count of successful applications (Status = 1)
  • Exceptions   - Count of error applications (Status = 8)  
  • Terminated   - Count of stopped applications (Status = 9)

Performance improvements:
  • WITH (NOLOCK) hints on all queries
  • Reduced blocking on operational tables
  • Faster report generation

📁 FILE STRUCTURE
═══════════════════

DOCUMENTATION (START HERE)
  📖 FILE_INDEX.md                   ← Navigation & overview
  📖 QUICK_REFERENCE.md              ← Quick start guide
  📖 UPDATE_SUMMARY.md               ← What's new in v1.1
  📖 BEFORE_AFTER_COMPARISON.md      ← Visual comparisons
  📖 README.md                       ← Complete documentation
  📖 CHANGELOG.md                    ← Version history

SOURCE CODE
  💻 main.go                         ← Entry point
  💻 config.go                       ← Configuration
  💻 database.go                     ← SQL operations (UPDATED)
  💻 report.go                       ← CSV generation (UPDATED)
  💻 scheduler.go                    ← Scheduling logic
  💻 go.mod                          ← Dependencies

SETUP & DEPLOYMENT
  ⚙️ config.json.example             ← Configuration template
  ⚙️ build.bat                       ← Windows build script
  ⚙️ install-service.ps1             ← Service installer

SQL REFERENCE
  📊 Performance_Monitoring_Updated.sql  ← Complete SQL with updates

📋 REQUIREMENTS
═══════════════════

✔ Go 1.21 or higher
✔ Windows OS (Server 2016+ recommended)
✔ SQL Server 2014+ database access
✔ IDSRunTime table with these columns:
  • SolutionSetId
  • CreateDate
  • CompletedDate
  • ApplicationId    ⭐ NEW REQUIREMENT
  • CurrentStatus    ⭐ NEW REQUIREMENT

🎯 RECOMMENDED READING ORDER
═══════════════════════════════

FOR NEW USERS:
  1. FILE_INDEX.md           (overview)
  2. QUICK_REFERENCE.md      (quick start)
  3. README.md               (full docs)
  4. config.json.example     (configuration)

FOR UPDATING FROM v1.0:
  1. UPDATE_SUMMARY.md              (what changed)
  2. BEFORE_AFTER_COMPARISON.md     (visual comparison)
  3. QUICK_REFERENCE.md             (updated features)

FOR DEVELOPERS:
  1. main.go                 (entry point)
  2. scheduler.go            (execution flow)
  3. database.go             (SQL queries)
  4. report.go               (output generation)

🔧 COMMON COMMANDS
═══════════════════

# Build the application
> build.bat

# Test run (generates report once)
> performance-monitor.exe -once

# Run with custom config
> performance-monitor.exe -config custom.json

# Install as Windows service
> powershell -ExecutionPolicy Bypass -File install-service.ps1

# Check service status
> nssm status PerformanceMonitor

📊 EXAMPLE OUTPUT
═══════════════════

CSV File: MainApplication_Performance_2024-01-15.csv

Headers (17 columns):
  AnalysisDate, SolutionSetID, RecordCount, 
  MinRuntimeSeconds, MaxRuntimeSeconds, MeanRuntimeSeconds,
  MedianRuntimeSeconds, Percentile90RuntimeSeconds,
  Percentile95RuntimeSeconds, Percentile99RuntimeSeconds,
  StdDevRuntimeSeconds, MA30DaysSeconds, MA60DaysSeconds,
  MA90DaysSeconds, Completed, Exceptions, Terminated
                   ^^^^^^^^^  ^^^^^^^^^^  ^^^^^^^^^^
                        NEW COLUMNS IN v1.1

Sample Data:
  2024-01-15,1,1250,12.50,456.30,89.45,75.20,145.67,
  189.23,298.45,45.67,85.30,87.45,88.90,1200,30,20

Interpretation:
  • 1,250 total applications processed
  • 1,200 completed successfully (96.0%)
  • 30 encountered exceptions (2.4%)
  • 20 were terminated (1.6%)

✨ KEY FEATURES
═══════════════════

✅ Scheduled daily execution at configured time
✅ Multiple solution monitoring from single config
✅ Comprehensive performance metrics (14 original)
✅ Application status tracking (3 new columns)
✅ CSV output with full data
✅ NOLOCK hints for performance
✅ Windows service compatible
✅ JSON-based configuration
✅ Detailed logging
✅ Graceful error handling
✅ Easy deployment

💡 TIPS
═══════════════════

• Run with -once flag first to test configuration
• Check logs if reports aren't generated
• Verify database table schema before running
• Use QUICK_REFERENCE.md for daily operations
• Service logs go to Windows Event Viewer (or configured location)
• CSV files are named: {SolutionName}_Performance_{Date}.csv

🆘 TROUBLESHOOTING
═══════════════════

Issue: Build fails
  → Ensure Go 1.21+ is installed and in PATH

Issue: Config errors
  → Validate JSON syntax at jsonlint.com
  → Check config.json.example for proper format

Issue: Database connection fails
  → Verify server, port, database name
  → Test credentials in SQL Server Management Studio
  → Check firewall rules

Issue: Query fails
  → Verify ApplicationId column exists (NEW)
  → Verify CurrentStatus column exists (NEW)
  → Run Performance_Monitoring_Updated.sql manually

Issue: No CSV files generated
  → Check output directory permissions
  → Verify directory path in config.json
  → Check logs for errors

Issue: New columns show zero
  → Verify CurrentStatus values in database
  → Check that data exists for the target date

📞 SUPPORT
═══════════════════

For issues or questions:
  1. Check QUICK_REFERENCE.md troubleshooting section
  2. Review logs for error messages
  3. Verify all requirements are met
  4. Test SQL query manually

🎉 YOU'RE READY!
═══════════════════

Next steps:
  1. Open FILE_INDEX.md for detailed navigation
  2. Read QUICK_REFERENCE.md for quick start
  3. Configure and build the application
  4. Test with -once flag
  5. Install as service if desired

Good luck with your performance monitoring! 🚀

═══════════════════════════════════════════════════════════════════════
Version: 1.1 | Updated: November 2024 | Language: Go | Platform: Windows
═══════════════════════════════════════════════════════════════════════
