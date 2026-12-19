$ErrorActionPreference = "Stop"
$python = Get-Command py -ErrorAction SilentlyContinue
if ($python) {
    & py -3.12 server.py
} else {
    $python312 = Join-Path $env:LocalAppData "Programs\Python\Python312\python.exe"
    if (Test-Path $python312) {
        & $python312 server.py
    } else {
        & python server.py
    }
}
