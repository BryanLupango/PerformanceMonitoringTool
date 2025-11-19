# Quick Reference Guide - Updated Performance Monitoring Service

## 🎯 What's New in This Update

### Three New Status Columns
- **Completed**: Applications that finished successfully (CurrentStatus = 1)
- **Exceptions**: Applications that encountered errors (CurrentStatus = 8)
- **Terminated**: Applications that were stopped (CurrentStatus = 9)

### NOLOCK Query Hints
- All queries now use `WITH (NOLOCK)` for better performance
- Reduces locking and improves concurrency

## 📊 New CSV Output Format

**17 columns total** (3 new columns added at the end):

| # | Column Name | Description |
|---|-------------|-------------|
| 1 | AnalysisDate | Date of analysis |
| 2 | SolutionSetID | Solution identifier |
| 3 | RecordCount | Total records processed |
| 4 | MinRuntimeSeconds | Minimum runtime |
| 5 | MaxRuntimeSeconds | Maximum runtime |
| 6 | MeanRuntimeSeconds | Average runtime |
| 7 | MedianRuntimeSeconds | Median runtime |
| 8 | Percentile90RuntimeSeconds | 90th percentile |
| 9 | Percentile95RuntimeSeconds | 95th percentile |
| 10 | Percentile99RuntimeSeconds | 99th percentile |
| 11 | StdDevRuntimeSeconds | Standard deviation |
| 12 | MA30DaysSeconds | 30-day moving average |
| 13 | MA60DaysSeconds | 60-day moving average |
| 14 | MA90DaysSeconds | 90-day moving average |
| 15 | **Completed** ⭐ NEW | Count of completed apps |
| 16 | **Exceptions** ⭐ NEW | Count of exceptions |
| 17 | **Terminated** ⭐ NEW | Count of terminated apps |

## 🔧 Installation & Usage

### Same as Before - No Changes!
```bash
# 1. Configure
copy config.json.example config.json
# Edit config.json with your settings

# 2. Build
build.bat

# 3. Test
performance-monitor.exe -once

# 4. Install as Service (optional)
powershell -ExecutionPolicy Bypass -File install-service.ps1
```

## 📁 Project Files

### Core Application Files
- `main.go` - Application entry point
- `config.go` - Configuration handling
- `database.go` - SQL execution ⭐ UPDATED
- `report.go` - CSV generation ⭐ UPDATED
- `scheduler.go` - Scheduling logic
- `go.mod` - Dependencies

### Configuration & Scripts
- `config.json.example` - Sample config
- `build.bat` - Build script
- `install-service.ps1` - Service installer

### Documentation
- `README.md` - Complete documentation ⭐ UPDATED
- `UPDATE_SUMMARY.md` - Detailed changes
- `CHANGELOG.md` - Version history
- `QUICK_REFERENCE.md` - This file

### SQL Reference
- `Performance_Monitoring_Updated.sql` - Complete SQL script ⭐ NEW

## 💡 Common Use Cases

### Analyzing Application Success Rate
```
Success Rate = (Completed / RecordCount) × 100%
Error Rate = (Exceptions / RecordCount) × 100%
Termination Rate = (Terminated / RecordCount) × 100%
```

### Example Interpretation
```csv
RecordCount: 1000
Completed: 950
Exceptions: 30
Terminated: 20

Results:
- 95.0% success rate
- 3.0% error rate
- 2.0% termination rate
```

## 🔍 Troubleshooting

### If New Columns Show Zero
**Possible Causes:**
1. No applications with those status codes on that date
2. CurrentStatus column might not be properly populated
3. Status code values might be different in your database

**Solution:** Run this query to check status distribution:
```sql
SELECT CurrentStatus, COUNT(*) as Count
FROM IDSRunTime WITH (NOLOCK)
WHERE CAST(CreateDate AS DATE) = '2024-01-15'
GROUP BY CurrentStatus
ORDER BY CurrentStatus
```

### If Query Fails
**Check for:**
1. ApplicationId column exists in IDSRunTime table
2. CurrentStatus column exists in IDSRunTime table
3. Database permissions allow NOLOCK queries

## 📋 Database Requirements

Your `IDSRunTime` table must have these columns:
- ✅ `SolutionSetId`
- ✅ `CreateDate`
- ✅ `CompletedDate`
- ✅ `ApplicationId` ⭐ REQUIRED NOW
- ✅ `CurrentStatus` ⭐ REQUIRED NOW

## 🚀 Performance Expectations

### NOLOCK Benefits
- Faster query execution
- Reduced blocking
- Better concurrency

### NOLOCK Trade-offs
- May read uncommitted data
- Acceptable for reporting
- Not suitable for transactional operations

## 📞 Support Checklist

Before reporting issues, verify:
- [ ] Database columns exist (ApplicationId, CurrentStatus)
- [ ] Config file is valid JSON
- [ ] Output directory exists and is writable
- [ ] Database connection works
- [ ] Test run (`-once`) completes successfully
- [ ] Check logs for error messages

## 🔄 Upgrading from Version 1.0

**Steps:**
1. Backup current executable and config
2. Stop the service (if running)
3. Replace executable with new version
4. Start the service
5. Verify new reports include all 17 columns

**No config changes needed!** 🎉

## 📈 Monitoring Tips

### Daily Review
- Check RecordCount trends
- Monitor Exception counts
- Watch for unusual Terminated counts
- Compare against moving averages

### Alerts to Consider
- Exceptions > X% of RecordCount
- Terminated > Y% of RecordCount
- RecordCount drops significantly
- Mean runtime increases above threshold

---

**Version:** 1.1  
**Last Updated:** November 2024  
**Compatibility:** Windows Server 2016+, SQL Server 2014+
