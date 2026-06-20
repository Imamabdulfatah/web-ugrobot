# Script to run all UG Robot microservices

Write-Host "Starting UG Robot Microservices..." -ForegroundColor Cyan

# Start Auth Service (Port 8081)
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run .\cmd\auth-service\main.go"
Write-Host "Auth Service started on port 8081" -ForegroundColor Green

# Start Information Service (Port 8082)
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run .\cmd\information-service\main.go"
Write-Host "Information Service started on port 8082" -ForegroundColor Green

# Start Penelitian Service (Port 8083)
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run .\cmd\penelitian-service\main.go"
Write-Host "Penelitian Service started on port 8083" -ForegroundColor Green

# Start Modul Service (Port 8084)
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run .\cmd\modul-service\main.go"
Write-Host "Modul Service started on port 8084" -ForegroundColor Green

# Start API Gateway (Port 8080)
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run .\cmd\api-gateway\main.go"
Write-Host "API Gateway started on port 8080" -ForegroundColor Green

Write-Host "All services started! Press Ctrl+C to exit." -ForegroundColor Yellow
