# Starts everything needed for local development:
#   Postgres (Docker) -> API (Go) -> frontend (Vite), each in its own window.
# Used by `make dev`.

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

if (-not (Test-Path 'frontend\node_modules')) {
    Write-Host 'Installing frontend dependencies...'
    Push-Location frontend
    npm install
    Pop-Location
}

Write-Host 'Starting Postgres...'
docker compose up -d db

Write-Host 'Waiting for Postgres to accept connections...'
$ready = $false
for ($i = 0; $i -lt 30; $i++) {
    docker compose exec -T db pg_isready -U gamekey -d gamekey *> $null
    if ($LASTEXITCODE -eq 0) {
        $ready = $true
        break
    }
    Start-Sleep -Seconds 1
}
if (-not $ready) {
    throw 'Postgres did not become ready in time. Is Docker running?'
}

Write-Host 'Starting API and frontend in separate windows...'
Start-Process powershell -ArgumentList '-NoExit', '-Command', 'cd backend; go run ./cmd/api'
Start-Process powershell -ArgumentList '-NoExit', '-Command', 'cd frontend; npm run dev'

Write-Host ''
Write-Host 'API:      http://localhost:8080/health'
Write-Host 'Frontend: http://localhost:5173'
