param(
  [Parameter(Mandatory = $true)][string]$HubUrl,
  [Parameter(Mandatory = $true)][string]$Token,
  [string]$NodeName = $env:COMPUTERNAME.ToLower(),
  [string]$BinaryPath = "$env:LOCALAPPDATA\topos\toposd.exe",
  [string]$TaskName = "ToposStation"
)

$ErrorActionPreference = "Stop"

if (!(Test-Path $BinaryPath)) {
  throw "Binary not found at $BinaryPath. Copy toposd-windows-amd64.exe there first."
}

$wrapperPath = Join-Path (Split-Path $BinaryPath -Parent) "run-toposd.cmd"
@"
@echo off
set TOPOS_TOKEN=$Token
"$BinaryPath" run --hub "$HubUrl" --name "$NodeName" --interval 3
"@ | Set-Content -Path $wrapperPath -Encoding ASCII

$action   = New-ScheduledTaskAction -Execute "cmd.exe" -Argument "/c `"$wrapperPath`""
$trigger  = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
$settings = New-ScheduledTaskSettingsSet `
  -AllowStartIfOnBatteries `
  -DontStopIfGoingOnBatteries `
  -RestartCount 999 `
  -RestartInterval (New-TimeSpan -Minutes 1) `
  -ExecutionTimeLimit ([TimeSpan]::Zero)

Register-ScheduledTask `
  -TaskName $TaskName `
  -Action $action `
  -Trigger $trigger `
  -Settings $settings `
  -Description "Topos Station Daemon (toposd)" `
  -Force | Out-Null

Start-ScheduledTask -TaskName $TaskName
Write-Host "Installed and started Scheduled Task '$TaskName' ($NodeName -> $HubUrl)"
