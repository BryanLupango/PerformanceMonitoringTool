# PowerShell script to install Performance Monitoring Service as Windows Service
# Requires NSSM (Non-Sucking Service Manager)
# Download NSSM from: https://nssm.cc/download

param(
    [Parameter(Mandatory=$false)]
    [string]$ServiceName = "PerformanceMonitor",
    
    [Parameter(Mandatory=$false)]
    [string]$ExePath = ".\performance-monitor.exe",
    
    [Parameter(Mandatory=$false)]
    [string]$ConfigPath = ".\config.json",
    
    [Parameter(Mandatory=$false)]
    [string]$NssmPath = "nssm.exe",
    
    [Parameter(Mandatory=$false)]
    [string]$LogDirectory = "C:\Logs\PerformanceMonitor"
)

# Check if running as Administrator
$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Error "This script must be run as Administrator"
    exit 1
}

Write-Host "======================================" -ForegroundColor Cyan
Write-Host "Performance Monitor Service Installer" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan
Write-Host ""

# Check if NSSM is available
try {
    & $NssmPath version | Out-Null
    Write-Host "[OK] NSSM found" -ForegroundColor Green
} catch {
    Write-Error "NSSM not found. Please download from https://nssm.cc/download and add to PATH"
    exit 1
}

# Check if executable exists
if (-not (Test-Path $ExePath)) {
    Write-Error "Executable not found: $ExePath"
    Write-Host "Please build the application first using build.bat"
    exit 1
}
Write-Host "[OK] Executable found: $ExePath" -ForegroundColor Green

# Check if config exists
if (-not (Test-Path $ConfigPath)) {
    Write-Error "Config file not found: $ConfigPath"
    exit 1
}
Write-Host "[OK] Config file found: $ConfigPath" -ForegroundColor Green

# Get absolute paths
$ExeFullPath = (Resolve-Path $ExePath).Path
$WorkingDirectory = Split-Path $ExeFullPath -Parent
$ConfigFullPath = (Resolve-Path $ConfigPath).Path

# Create log directory
if (-not (Test-Path $LogDirectory)) {
    New-Item -ItemType Directory -Path $LogDirectory -Force | Out-Null
    Write-Host "[OK] Created log directory: $LogDirectory" -ForegroundColor Green
}

# Check if service already exists
$existingService = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existingService) {
    Write-Host ""
    Write-Host "Service '$ServiceName' already exists!" -ForegroundColor Yellow
    $response = Read-Host "Do you want to remove and reinstall? (y/n)"
    if ($response -eq 'y') {
        Write-Host "Stopping service..." -ForegroundColor Yellow
        & $NssmPath stop $ServiceName
        Start-Sleep -Seconds 2
        
        Write-Host "Removing service..." -ForegroundColor Yellow
        & $NssmPath remove $ServiceName confirm
        Start-Sleep -Seconds 2
    } else {
        Write-Host "Installation cancelled."
        exit 0
    }
}

Write-Host ""
Write-Host "Installing service..." -ForegroundColor Cyan

# Install service
& $NssmPath install $ServiceName $ExeFullPath -config $ConfigFullPath
if ($LASTEXITCODE -ne 0) {
    Write-Error "Failed to install service"
    exit 1
}

# Configure service
& $NssmPath set $ServiceName AppDirectory $WorkingDirectory
& $NssmPath set $ServiceName DisplayName "Performance Monitoring Report Service"
& $NssmPath set $ServiceName Description "Generates performance reports for SQL Server runtime statistics"
& $NssmPath set $ServiceName Start SERVICE_AUTO_START

# Configure logging
& $NssmPath set $ServiceName AppStdout "$LogDirectory\service-out.log"
& $NssmPath set $ServiceName AppStderr "$LogDirectory\service-err.log"
& $NssmPath set $ServiceName AppRotateFiles 1
& $NssmPath set $ServiceName AppRotateOnline 1
& $NssmPath set $ServiceName AppRotateBytes 10485760  # 10 MB

Write-Host "[OK] Service installed successfully" -ForegroundColor Green

# Ask to start service
Write-Host ""
$startNow = Read-Host "Do you want to start the service now? (y/n)"
if ($startNow -eq 'y') {
    Write-Host "Starting service..." -ForegroundColor Cyan
    & $NssmPath start $ServiceName
    Start-Sleep -Seconds 2
    
    $service = Get-Service -Name $ServiceName
    if ($service.Status -eq 'Running') {
        Write-Host "[OK] Service started successfully" -ForegroundColor Green
    } else {
        Write-Warning "Service status: $($service.Status)"
        Write-Host "Check logs at: $LogDirectory"
    }
}

Write-Host ""
Write-Host "======================================" -ForegroundColor Cyan
Write-Host "Installation Complete!" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Service Name: $ServiceName" -ForegroundColor White
Write-Host "Log Location: $LogDirectory" -ForegroundColor White
Write-Host ""
Write-Host "Useful commands:" -ForegroundColor Yellow
Write-Host "  Start service:   nssm start $ServiceName" -ForegroundColor Gray
Write-Host "  Stop service:    nssm stop $ServiceName" -ForegroundColor Gray
Write-Host "  Restart service: nssm restart $ServiceName" -ForegroundColor Gray
Write-Host "  Service status:  nssm status $ServiceName" -ForegroundColor Gray
Write-Host "  Remove service:  nssm remove $ServiceName confirm" -ForegroundColor Gray
Write-Host ""
