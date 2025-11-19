# Changelog

## Version 1.1 - Updated (November 2024)

### Added
- **New Status Columns**: Added three new columns to track application statuses:
  - `Completed`: Count of applications with CurrentStatus = 1
  - `Exceptions`: Count of applications with CurrentStatus = 8
  - `Terminated`: Count of applications with CurrentStatus = 9

- **NOLOCK Hints**: Added `WITH (NOLOCK)` hints to all SELECT statements from IDSRunTime table
  - Improves query performance by allowing dirty reads
  - Prevents blocking on the monitored table
  - Suitable for reporting scenarios where slight data inconsistency is acceptable

### Changed
- **SQL Query Updated**: Modified the embedded SQL query in `database.go` to:
  - Include ApplicationId and CurrentStatus fields in RuntimeData CTE
  - Add WITH (NOLOCK) table hints to both IDSRunTime queries
  - Include the three new status count columns in the final SELECT

- **Data Structure Updated**: Extended `PerformanceResult` struct in `database.go` to include:
  - `Completed int`
  - `Exceptions int`
  - `Terminated int`

- **CSV Report Enhanced**: Updated CSV generation in `report.go` to:
  - Include new status columns in the header
  - Output the new status counts in each data row

- **Documentation Updated**: Enhanced `README.md` to:
  - Document the new status metrics
  - Update the example CSV output to show all columns

### Files Modified
- `database.go` - Updated query and result structure
- `report.go` - Added new columns to CSV output
- `README.md` - Updated documentation

### Files Added
- `Performance_Monitoring_Updated.sql` - Reference SQL script with all updates
- `CHANGELOG.md` - This file

### Technical Details

#### NOLOCK Implementation
```sql
FROM IDSRunTime WITH (NOLOCK)
```

The NOLOCK hint:
- Allows the query to read uncommitted data
- Reduces locking overhead and improves concurrency
- Appropriate for performance monitoring where real-time accuracy is less critical
- May occasionally return duplicate rows or miss rows if data is being modified

#### Status Column Calculation
```sql
(SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 1) AS Completed
(SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 8) AS Exceptions
(SELECT COUNT(ApplicationId) FROM RuntimeData WHERE CurrentStatus = 9) AS Terminated
```

These columns provide insight into:
- **Completed (Status 1)**: Successfully processed applications
- **Exceptions (Status 8)**: Applications that encountered errors
- **Terminated (Status 9)**: Applications that were stopped or cancelled

The sum of these three statuses should equal or be less than the total RecordCount, as there may be applications in other intermediate statuses.

### Compatibility
- Backward compatible with existing configuration files
- Database schema must include CurrentStatus column in IDSRunTime table
- No changes required to deployment or service installation procedures

### Migration Notes
If upgrading from version 1.0:
1. Stop the service
2. Replace the executable with the new version
3. Restart the service
4. New columns will automatically appear in subsequent reports

---

## Version 1.0 - Initial Release

### Features
- Daily scheduled report generation
- Multiple solution monitoring
- Comprehensive performance metrics
- CSV output format
- Windows service support
- Configurable via JSON
