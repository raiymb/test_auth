try {
    if (Test-Path ".env") {
        Get-Content ".env" | ForEach-Object {
            if ($_ -match "^([^#=]+)=(.*)$") {
                $name = $matches[1].Trim()
                $value = $matches[2].Trim()
                [Environment]::SetEnvironmentVariable($name, $value, "Process")
            }
        }
        Write-Host "Environment variables loaded from .env" -ForegroundColor Green
    }

    $dbPassword = [Environment]::GetEnvironmentVariable("DB_PASSWORD")
    $dbHost = [Environment]::GetEnvironmentVariable("DB_HOST")
    if (-not $dbHost) { $dbHost = "localhost" }
    $dbPort = [Environment]::GetEnvironmentVariable("DB_PORT")
    if (-not $dbPort) { $dbPort = "5432" }
    $dbUser = [Environment]::GetEnvironmentVariable("DB_USER")
    if (-not $dbUser) { $dbUser = "postgres" }

    if (-not $dbPassword) {
        Write-Host "DB_PASSWORD not found in environment variables!" -ForegroundColor Red
        Write-Host "Please set DB_PASSWORD in your .env file or environment variables." -ForegroundColor Red
        exit 1
    }
    $env:PGPASSWORD = $dbPassword
    Write-Host "Connecting to PostgreSQL at ${dbHost}:${dbPort} as user ${dbUser}..." -ForegroundColor Cyan
    psql -U $dbUser -h $dbHost -p $dbPort -c "CREATE DATABASE test_auth;"

    if ($LASTEXITCODE -eq 0) {
        Write-Host "Database 'test_auth' created successfully!" -ForegroundColor Green
        Write-Host "You can now run the application with: go run cmd/server/main.go" -ForegroundColor Green
    } else {
        Write-Host "Failed to create database. Error code: $LASTEXITCODE" -ForegroundColor Red
        Write-Host "Common issues:" -ForegroundColor Yellow
        Write-Host "1. PostgreSQL is not running" -ForegroundColor Yellow
        Write-Host "2. Incorrect credentials in .env file" -ForegroundColor Yellow
        Write-Host "3. User doesn't have permission to create databases" -ForegroundColor Yellow
    }
}
catch {
    Write-Host "Error: $_" -ForegroundColor Red
}
finally {
    Remove-Item env:PGPASSWORD -ErrorAction SilentlyContinue
}

Write-Host "Press any key to continue..." -ForegroundColor Gray
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
