$ErrorActionPreference = "Stop"

Write-Host "Starting Automated Testing Suite..." -ForegroundColor Cyan

# Function to run tests in a directory
function Run-Tests {
    param (
        [string]$Path,
        [string]$Name
    )
    Write-Host "Testing $Name..." -NoNewline
    Push-Location $Path
    try {
        go test ./...
        Write-Host " [PASS]" -ForegroundColor Green
    } catch {
        Write-Host " [FAIL]" -ForegroundColor Red
        Write-Error "Tests failed for $Name"
    } finally {
        Pop-Location
    }
}

# Run Unit Tests
Run-Tests -Path "./client" -Name "Client Microservice"
Run-Tests -Path "./collector" -Name "Log Collector Microservice"
Run-Tests -Path "./server" -Name "Central Logging Server"

# Run Integration Tests
Write-Host "Running Integration Tests..." -ForegroundColor Cyan
# Ensure infrastructure is up
Write-Host "Ensuring Docker containers are up..."
docker-compose up -d
Start-Sleep -Seconds 5 # Wait for services to be ready

Run-Tests -Path "./integration_tests" -Name "End-to-End Integration Tests"

Write-Host "All Tests Passed Successfully!" -ForegroundColor Green
