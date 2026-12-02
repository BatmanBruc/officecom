[CmdletBinding()]
param(
    [string]$Email = 'admin@officecom.local',
    [string]$Password = 'Admin12345!',
    [string]$LastName = 'Администратор',
    [string]$FirstName = 'Системный',
    [string]$MiddleName = '',
    [switch]$Force,
    [switch]$Build
)

$ErrorActionPreference = 'Stop'

if ([string]::IsNullOrWhiteSpace($Email) -or
    [string]::IsNullOrWhiteSpace($Password) -or
    [string]::IsNullOrWhiteSpace($LastName) -or
    [string]::IsNullOrWhiteSpace($FirstName)) {
    throw 'Email, пароль, фамилия и имя обязательны.'
}

$repoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $repoRoot

try {
    if ($Build) {
        Write-Host 'Сборка образа API...' -ForegroundColor Cyan
        & docker compose build api
        if ($LASTEXITCODE -ne 0) {
            throw "Сборка API завершилась с кодом $LASTEXITCODE"
        }
    }

    $dockerArgs = @(
        'compose', 'run', '--rm',
        '--entrypoint', '/app/create-admin',
        'api',
        '-email', $Email,
        '-password', $Password,
        '-last-name', $LastName,
        '-first-name', $FirstName
    )

    if (-not [string]::IsNullOrWhiteSpace($MiddleName)) {
        $dockerArgs += @('-middle-name', $MiddleName)
    }
    if ($Force) {
        $dockerArgs += '-force'
    }

    Write-Host "Создание администратора $Email..." -ForegroundColor Cyan
    & docker @dockerArgs
    if ($LASTEXITCODE -ne 0) {
        throw "create-admin завершился с кодом $LASTEXITCODE"
    }

    Write-Host 'Администратор создан.' -ForegroundColor Green
}
finally {
    Pop-Location
}
