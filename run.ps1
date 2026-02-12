# Quick run script

$env:SPANNER_EMULATOR_HOST = "localhost:9010"
$env:SPANNER_PROJECT_ID = "test-project"
$env:SPANNER_INSTANCE_ID = "test-instance"
$env:SPANNER_DATABASE_ID = "product-catalog"

Write-Host "Starting Product Catalog Service..." -ForegroundColor Green
Write-Host "Environment:" -ForegroundColor Yellow
Write-Host "  SPANNER_EMULATOR_HOST=$env:SPANNER_EMULATOR_HOST" -ForegroundColor Cyan
Write-Host "  Database: $env:SPANNER_PROJECT_ID/$env:SPANNER_INSTANCE_ID/$env:SPANNER_DATABASE_ID" -ForegroundColor Cyan
Write-Host ""

go run cmd/server/main.go
