# Product Catalog Service Setup Script

Write-Host "=== Product Catalog Service Setup ===" -ForegroundColor Green

# Step 1: Start Spanner Emulator
Write-Host "`n1. Starting Spanner Emulator..." -ForegroundColor Yellow
docker-compose up -d
Start-Sleep -Seconds 3

# Step 2: Set environment variables
Write-Host "`n2. Setting environment variables..." -ForegroundColor Yellow
$env:SPANNER_EMULATOR_HOST = "localhost:9010"
$env:SPANNER_PROJECT_ID = "test-project"
$env:SPANNER_INSTANCE_ID = "test-instance"
$env:SPANNER_DATABASE_ID = "product-catalog"

Write-Host "   SPANNER_EMULATOR_HOST=localhost:9010" -ForegroundColor Cyan
Write-Host "   SPANNER_PROJECT_ID=test-project" -ForegroundColor Cyan
Write-Host "   SPANNER_INSTANCE_ID=test-instance" -ForegroundColor Cyan
Write-Host "   SPANNER_DATABASE_ID=product-catalog" -ForegroundColor Cyan

# Step 3: Download dependencies
Write-Host "`n3. Downloading Go dependencies..." -ForegroundColor Yellow
go mod download

Write-Host "`n=== Setup Complete! ===" -ForegroundColor Green
Write-Host "`nNext steps:" -ForegroundColor Yellow
Write-Host "1. Create Spanner instance and database (see README.md for gcloud commands)"
Write-Host "2. Run migrations: Apply migrations/001_initial_schema.sql"
Write-Host "3. Run tests: go test ./tests/e2e/... -v"
Write-Host "4. Run server: go run cmd/server/main.go"
