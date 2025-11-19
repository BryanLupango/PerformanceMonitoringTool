# Performance Monitoring Service - Complete File Index

## 📦 Updated Version 1.1 - All Files

### 🎯 Start Here
1. **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** - Quick start and reference guide
2. **[UPDATE_SUMMARY.md](UPDATE_SUMMARY.md)** - Detailed summary of all changes
3. **[BEFORE_AFTER_COMPARISON.md](BEFORE_AFTER_COMPARISON.md)** - Visual before/after comparison

### 📚 Documentation Files
| File | Purpose | When to Read |
|------|---------|--------------|
| **README.md** | Complete documentation | First-time setup & reference |
| **QUICK_REFERENCE.md** | Quick reference guide | Daily use & troubleshooting |
| **UPDATE_SUMMARY.md** | Changes in v1.1 | Understanding updates |
| **BEFORE_AFTER_COMPARISON.md** | Visual comparisons | Seeing what changed |
| **CHANGELOG.md** | Version history | Release notes |

### 💻 Source Code Files (Go)
| File | Lines | Purpose |
|------|-------|---------|
| **main.go** | ~60 | Application entry point, command-line handling |
| **config.go** | ~80 | Configuration loading and validation |
| **database.go** | ~150 | SQL Server connection and query execution |
| **report.go** | ~100 | CSV report generation |
| **scheduler.go** | ~120 | Daily scheduling and execution logic |
| **go.mod** | ~10 | Go module dependencies |

### ⚙️ Configuration & Scripts
| File | Purpose |
|------|---------|
| **config.json.example** | Sample configuration template |
| **build.bat** | Windows build script |
| **install-service.ps1** | PowerShell service installer |

### 📊 SQL Reference
| File | Purpose |
|------|---------|
| **Performance_Monitoring_Updated.sql** | Complete SQL script with NOLOCK and new columns |

## 🚀 Quick Start Guide

### For First-Time Setup
```
1. Read: README.md (full documentation)
2. Copy: config.json.example → config.json
3. Edit: config.json with your database settings
4. Run: build.bat
5. Test: performance-monitor.exe -once
6. Install: install-service.ps1 (as admin)
```

### For Updating from v1.0
```
1. Read: UPDATE_SUMMARY.md (understand changes)
2. Review: BEFORE_AFTER_COMPARISON.md (see differences)
3. Stop the service
4. Replace the .exe file
5. Start the service
6. Verify: Check logs and new CSV columns
```

### For Daily Reference
```
1. Use: QUICK_REFERENCE.md
2. Check: CHANGELOG.md for version info
```

## 📋 File Sizes
```
Source Code:        ~15 KB (Go files)
Documentation:      ~32 KB (Markdown files)
Scripts:            ~7 KB (Batch & PowerShell)
SQL Reference:      ~7 KB
Config Template:    ~1 KB
Total:              ~62 KB
```

## 🔍 Finding What You Need

### I want to...
- **Build the application** → Use `build.bat`
- **Configure settings** → Edit `config.json` (copy from `config.json.example`)
- **Install as service** → Run `install-service.ps1` as admin
- **Understand the code** → Start with `main.go`, then `scheduler.go`
- **Modify the SQL query** → Edit `database.go` (ExecutePerformanceQuery function)
- **Change CSV format** → Edit `report.go` (GenerateReport function)
- **See what's new** → Read `UPDATE_SUMMARY.md`
- **Get quick help** → Use `QUICK_REFERENCE.md`
- **Full documentation** → Read `README.md`

### I need to troubleshoot...
- **Service won't start** → Check logs, verify config.json format
- **Database errors** → Verify connection string in config.json
- **Missing columns** → Check database has ApplicationId and CurrentStatus
- **Query fails** → Run Performance_Monitoring_Updated.sql manually
- **No reports generated** → Check output directory permissions

## 📊 What's New in v1.1

### ✨ Features Added
1. **Completed** column - Count of successful applications (CurrentStatus = 1)
2. **Exceptions** column - Count of error applications (CurrentStatus = 8)
3. **Terminated** column - Count of stopped applications (CurrentStatus = 9)
4. **NOLOCK hints** - Improved query performance

### 📁 Files Modified
- `database.go` - Updated query and struct
- `report.go` - Added new CSV columns
- `README.md` - Updated documentation

### 📄 Files Added
- `Performance_Monitoring_Updated.sql` - Reference SQL with updates
- `CHANGELOG.md` - Version history
- `UPDATE_SUMMARY.md` - Change details
- `BEFORE_AFTER_COMPARISON.md` - Visual comparison
- `QUICK_REFERENCE.md` - Quick guide
- `FILE_INDEX.md` - This file

## 🔧 Development Workflow

### Building
```bash
# Install dependencies
go mod download

# Build for Windows
go build -o performance-monitor.exe

# Or use the batch script
build.bat
```

### Testing
```bash
# Test configuration
performance-monitor.exe -config config.json

# Run once (test mode)
performance-monitor.exe -once

# Run with custom config
performance-monitor.exe -config custom-config.json -once
```

### Deployment
```bash
# Option 1: Manual
1. Copy performance-monitor.exe to target server
2. Copy config.json to same directory
3. Run: performance-monitor.exe

# Option 2: As Windows Service
1. Copy files to target server
2. Run PowerShell as Administrator
3. Execute: install-service.ps1
```

## 📈 CSV Output Format (v1.1)

**17 Columns Total:**

| # | Column | Type | Description |
|---|--------|------|-------------|
| 1 | AnalysisDate | Date | Analysis date |
| 2 | SolutionSetID | Int | Solution identifier |
| 3 | RecordCount | Int | Total records |
| 4-6 | Min/Max/Mean | Float | Runtime statistics |
| 7-10 | Percentiles | Float | Distribution metrics |
| 11 | StdDev | Float | Standard deviation |
| 12-14 | Moving Averages | Float | 30/60/90 day trends |
| 15 | **Completed** ⭐ | Int | Success count |
| 16 | **Exceptions** ⭐ | Int | Error count |
| 17 | **Terminated** ⭐ | Int | Stopped count |

## 🎯 Key Features

✅ Daily scheduled execution
✅ Multiple solution monitoring
✅ Comprehensive performance metrics
✅ Application status tracking (NEW)
✅ CSV report generation
✅ NOLOCK for better performance (NEW)
✅ Windows service support
✅ JSON configuration
✅ Detailed logging
✅ Error handling
✅ Graceful shutdown

## 📞 Support Information

### Prerequisites Check
- [ ] Go 1.21+ installed
- [ ] Windows OS
- [ ] SQL Server access
- [ ] Database has IDSRunTime table
- [ ] Table has ApplicationId column (NEW)
- [ ] Table has CurrentStatus column (NEW)
- [ ] Network access to SQL Server
- [ ] Write permissions to output directory

### Common Issues
1. **Build fails** → Check Go installation
2. **Config errors** → Validate JSON syntax
3. **DB connection fails** → Test connection string
4. **Query fails** → Verify table schema
5. **No output** → Check directory permissions

## 📖 Additional Resources

### Go Language
- [Official Go Documentation](https://golang.org/doc/)
- [Go SQL Database Tutorial](https://golang.org/doc/database/sql)

### SQL Server
- [NOLOCK Hint Documentation](https://docs.microsoft.com/sql/t-sql/queries/hints)
- [Common Table Expressions (CTE)](https://docs.microsoft.com/sql/t-sql/queries/with)

### Windows Services
- [NSSM - Non-Sucking Service Manager](https://nssm.cc/)
- [Windows Service Management](https://docs.microsoft.com/windows-server/administration/windows-commands/sc)

---

## 📦 Complete File Listing

```
performance-monitoring-service/
│
├── 📄 Source Code (Go)
│   ├── main.go                    Entry point
│   ├── config.go                  Configuration
│   ├── database.go                SQL operations
│   ├── report.go                  CSV generation
│   ├── scheduler.go               Scheduling
│   └── go.mod                     Dependencies
│
├── 📚 Documentation
│   ├── README.md                  Complete guide
│   ├── QUICK_REFERENCE.md         Quick start
│   ├── UPDATE_SUMMARY.md          Changes v1.1
│   ├── BEFORE_AFTER_COMPARISON.md Visual comparison
│   ├── CHANGELOG.md               Version history
│   └── FILE_INDEX.md              This file
│
├── ⚙️ Configuration & Scripts
│   ├── config.json.example        Config template
│   ├── build.bat                  Build script
│   └── install-service.ps1        Service installer
│
└── 📊 SQL Reference
    └── Performance_Monitoring_Updated.sql  Reference SQL

Total: 15 files
```

---

**Version:** 1.1  
**Last Updated:** November 19, 2024  
**Language:** Go 1.21+  
**Platform:** Windows  
**Database:** SQL Server 2014+
