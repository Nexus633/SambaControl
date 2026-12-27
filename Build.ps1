[CmdletBinding()]
param(
    [string]$Version = "",
    [switch]$SkipTests,
    [switch]$SkipInstaller
)

$ErrorActionPreference = "Stop"

function Find-InnoSetupCompiler {
    $cmd = Get-Command iscc -ErrorAction SilentlyContinue
    if ($cmd) {
        return $cmd.Source
    }
    $candidates = @(
        "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
        "$env:ProgramFiles\Inno Setup 6\ISCC.exe",
        "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe"
    )
    foreach ($candidate in $candidates) {
        if (Test-Path $candidate) {
            return $candidate
        }
    }
    throw "Inno Setup 6 (ISCC.exe) was not found. Install Inno Setup 6 or pass -SkipInstaller."
}

Push-Location $PSScriptRoot
$wailsConfigPath = Join-Path $PSScriptRoot "wails.json"
$originalWailsConfig = Get-Content $wailsConfigPath -Raw -Encoding UTF8
$wailsConfigModified = $false

try {
    if ([string]::IsNullOrWhiteSpace($Version)) {
        $Version = Read-Host "Version (Pflichtangabe, Format X.Y.Z, z. B. 1.0.0)"
    }
    if ([string]::IsNullOrWhiteSpace($Version)) {
        throw "Version ist eine Pflichtangabe (Format X.Y.Z, z. B. 1.0.0)."
    }
    $Version = $Version.Trim().TrimStart('v')
    if ($Version -notmatch '^\d+\.\d+\.\d+$') {
        throw "Version '$Version' must follow X.Y.Z format (for example 1.0.0)."
    }

    Write-Host "==> Building Samba Control v$Version" -ForegroundColor Cyan

    if (-not $SkipTests) {
        Write-Host "==> Running Go tests and go vet..." -ForegroundColor Cyan
        go test ./...
        if ($LASTEXITCODE -ne 0) { throw "go test ./... failed." }

        go vet ./...
        if ($LASTEXITCODE -ne 0) { throw "go vet ./... failed." }

        Write-Host "==> Running frontend tests and production build check..." -ForegroundColor Cyan
        npm --prefix frontend test
        if ($LASTEXITCODE -ne 0) { throw "npm --prefix frontend test failed." }

        npm --prefix frontend run build
        if ($LASTEXITCODE -ne 0) { throw "npm --prefix frontend run build failed." }

        npx --prefix frontend tsc -p frontend/tsconfig.json --noEmit --noUnusedLocals --noUnusedParameters
        if ($LASTEXITCODE -ne 0) { throw "TypeScript strict unused check failed." }
    }

    $wailsConfig = $originalWailsConfig | ConvertFrom-Json
    if ($wailsConfig.info -and $wailsConfig.info.productVersion -ne $Version) {
        $wailsConfig.info.productVersion = $Version
        $updatedJson = ($wailsConfig | ConvertTo-Json -Depth 6) + "`n"
        [System.IO.File]::WriteAllText($wailsConfigPath, $updatedJson, [System.Text.UTF8Encoding]::new($false))
        $wailsConfigModified = $true
    }

    Write-Host "==> Running Wails production build..." -ForegroundColor Cyan
    # Do not pass -clean: running SambaControl.exe from build\bin stores local profiles in build\bin\SambaControl.
    $ldflags = "-s -w -X SambaClient/internal/appversion.Version=$Version"
    wails build -trimpath -ldflags $ldflags
    if ($LASTEXITCODE -ne 0) { throw "wails build failed." }

    $exePath = Join-Path $PSScriptRoot "build\bin\SambaControl.exe"
    if (-not (Test-Path $exePath)) {
        throw "Expected binary not found at $exePath"
    }
    $exeInfo = Get-Item $exePath
    $exeHash = (Get-FileHash -Path $exePath -Algorithm SHA256).Hash.ToLowerInvariant()
    $exeSizeMB = [math]::Round($exeInfo.Length / 1MB, 2)
    Write-Host "    Binary: $exePath ($exeSizeMB MB, SHA-256: $exeHash)" -ForegroundColor Green

    if (-not $SkipInstaller) {
        $iscc = Find-InnoSetupCompiler
        Write-Host "==> Building Windows installer with $iscc..." -ForegroundColor Cyan
        & $iscc "/DAppVersion=$Version" "installer\SambaControl.iss"
        if ($LASTEXITCODE -ne 0) { throw "Inno Setup build failed." }

        $installerName = "SambaControl-$Version-setup.exe"
        $installerPath = Join-Path $PSScriptRoot "installer\dist\$installerName"
        if (-not (Test-Path $installerPath)) {
            throw "Expected installer not found at $installerPath"
        }

        $installerInfo = Get-Item $installerPath
        $installerHash = (Get-FileHash -Path $installerPath -Algorithm SHA256).Hash.ToLowerInvariant()
        $installerSizeMB = [math]::Round($installerInfo.Length / 1MB, 2)

        $checksumsPath = Join-Path $PSScriptRoot "installer\dist\checksums.txt"
        $checksumLine = "$installerHash  $installerName`n"
        [System.IO.File]::WriteAllText($checksumsPath, $checksumLine, [System.Text.UTF8Encoding]::new($false))

        Write-Host "    Installer: $installerPath ($installerSizeMB MB)" -ForegroundColor Green
        Write-Host "    Checksums: $checksumsPath ($installerHash)" -ForegroundColor Green
    }

    Write-Host "==> Build complete." -ForegroundColor Cyan
}
finally {
    if ($wailsConfigModified) {
        [System.IO.File]::WriteAllText($wailsConfigPath, $originalWailsConfig, [System.Text.UTF8Encoding]::new($false))
    }
    Pop-Location
}
