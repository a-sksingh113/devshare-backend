# DevShare CLI Installer for Windows
Write-Host "Installing DevShare CLI..." -ForegroundColor Cyan

$installDir = "$env:LOCALAPPDATA\DevShare"
$binPath = "$installDir\devshare.exe"

# Create install directory
if (!(Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
}

# Download the latest binary
$downloadUrl = "http://localhost:8080/downloads/devshare-windows.exe"
Write-Host "Downloading from $downloadUrl..." -ForegroundColor Yellow

try {
    Invoke-WebRequest -Uri $downloadUrl -OutFile $binPath -ErrorAction Stop
    Write-Host "✓ Downloaded successfully" -ForegroundColor Green
} catch {
    Write-Host "Error: Could not download the CLI. Please check your connection or download manually from http://localhost:8080/download" -ForegroundColor Red
    exit 1
}

# Add to PATH if not already there
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", "User")
    Write-Host "✓ Added to PATH (restart your terminal)" -ForegroundColor Green
} else {
    Write-Host "✓ Already in PATH" -ForegroundColor Green
}

Write-Host ""
Write-Host "DevShare CLI installed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Get started:" -ForegroundColor Cyan
Write-Host "  1. Restart your terminal (or run: `$env:Path += ';$installDir')" -ForegroundColor White
Write-Host "  2. devshare login" -ForegroundColor White
Write-Host "  3. devshare share --project YOUR_PROJECT_ID --ports '/:3000'" -ForegroundColor White
Write-Host ""
