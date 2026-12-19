$ErrorActionPreference = "Stop"

$features = @(
    "Microsoft-Windows-Subsystem-Linux",
    "VirtualMachinePlatform"
)

foreach ($feature in $features) {
    Enable-WindowsOptionalFeature -Online -FeatureName $feature -All -NoRestart | Out-Null
}

wsl.exe --update
wsl.exe --set-default-version 2
winget install --id Canonical.Ubuntu.2404 --exact --accept-package-agreements --accept-source-agreements

Write-Host "WSL setup requested. Restart Windows if prompted, then run:"
Write-Host "  wsl"
