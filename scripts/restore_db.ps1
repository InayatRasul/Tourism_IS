param(
    [Parameter(Mandatory = $true)]
    [string]$BackupFile,
    [string]$DbHost = "127.0.0.1",
    [string]$DbPort = "5432",
    [string]$DbUser = "tis",
    [string]$DbName = "tis",
    [switch]$Apply
)

if (-not (Test-Path -Path $BackupFile)) {
    throw "Backup file not found: $BackupFile"
}

$item = Get-Item -Path $BackupFile
if ($item.Length -le 0) {
    throw "Backup file is empty: $BackupFile"
}

$sample = Get-Content -Path $item.FullName -TotalCount 50 -ErrorAction SilentlyContinue
$joinedSample = ($sample -join "`n").Trim()
if ([string]::IsNullOrWhiteSpace($joinedSample)) {
    throw "Backup file contains only whitespace or unreadable lines: $BackupFile"
}

Write-Host "Verified backup file: $($item.FullName) ($($item.Length) bytes)"

if (-not $Apply) {
    Write-Host "Dry-run mode only. Pass -Apply to restore into database '$DbName' on ${DbHost}:${DbPort} as user '$DbUser'."
    return
}

if (-not (Get-Command psql -ErrorAction SilentlyContinue)) {
    throw "psql client not found in PATH. Cannot apply backup automatically."
}

psql -h $DbHost -p $DbPort -U $DbUser -d $DbName -v ON_ERROR_STOP=1 -f $item.FullName
Write-Host "Restore completed for database '$DbName'."
