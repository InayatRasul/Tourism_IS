param(
    [string]$DbHost = "127.0.0.1",
    [string]$DbPort = "5432",
    [string]$DbUser = "tis",
    [string]$DbName = "tis",
    [string]$OutDir = "backups"
)

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$outFile = Join-Path $OutDir "tis_backup_$timestamp.sql"

if (Get-Command pg_dump -ErrorAction SilentlyContinue) {
    pg_dump -h $DbHost -p $DbPort -U $DbUser -d $DbName -F p -f $outFile
    Write-Host "PostgreSQL dump saved to $outFile"
} else {
    $sqlFiles = @(
        "backend/migrations/000001_init_schema.up.sql",
        "backend/migrations/000002_seed_categories.up.sql",
        "backend/migrations/000006_favorites.up.sql",
        "backend/migrations/000007_two_factor.up.sql",
        "seed/categories.sql"
    )
    $body = ($sqlFiles | Where-Object { Test-Path $_ } | ForEach-Object { "-- SOURCE: $_`n" + (Get-Content $_ -Raw) }) -join "`n`n"
    Set-Content -Path $outFile -Encoding UTF8 -Value $body
    Write-Host "Schema & seed SQL backup saved to $outFile"
}
