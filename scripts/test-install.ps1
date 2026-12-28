# Runs install.ps1 against locally built assets, then runs the configured
# command through the shells Claude Code may use on Windows.
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot
$tmp = Join-Path ([IO.Path]::GetTempPath()) "sysbar test $([guid]::NewGuid().ToString('N'))"
$plain = Join-Path ([IO.Path]::GetTempPath()) "sysbar-$([guid]::NewGuid().ToString('N'))"
$assets = Join-Path $tmp 'assets'
New-Item -ItemType Directory -Force $assets | Out-Null
$asset = "claude-sysbar_windows_$(go env GOARCH).zip"
$port = 18765
$server = $null
$saved = @{ USERPROFILE = $env:USERPROFILE; HOME = $env:HOME; CLAUDE_CONFIG_DIR = $env:CLAUDE_CONFIG_DIR }

function Assert($ok, $message) { if (-not $ok) { throw "FAIL: $message" } }
function Publish($version) {
    $exe = Join-Path $tmp 'claude-sysbar.exe'
    $env:CGO_ENABLED = '0'
    # Build with the real profile so the Go cache is reused.
    $env:USERPROFILE = $saved.USERPROFILE
    go build -C $root -ldflags "-X main.version=$version" -o $exe .
    Assert ($LASTEXITCODE -eq 0) 'go build'
    Compress-Archive -Force $exe (Join-Path $assets $asset)
    $hash = (Get-FileHash (Join-Path $assets $asset) -Algorithm SHA256).Hash.ToLower()
    Set-Content (Join-Path $assets 'checksums.txt') "$hash  $asset"
}
function Use-Home($name) {
    $h = if ([IO.Path]::IsPathRooted($name)) { $name } else { Join-Path $tmp $name }
    New-Item -ItemType Directory -Force $h | Out-Null
    $env:USERPROFILE = $h
    $env:HOME = $h
    $h
}
function Get-Command-Line($h) {
    (Get-Content -Raw (Join-Path $h '.claude\settings.json') | ConvertFrom-Json).statusLine.command
}
# Runs the command as Claude Code may; returns the shells that did not print the line.
function Test-Shells($command) {
    # Compare bytes: PowerShell could re-encode the separator.
    $check = 'import os,subprocess,sys; o=subprocess.run(sys.argv[1:]+[os.environ["SYSBAR_COMMAND"]],stdout=subprocess.PIPE,stdin=subprocess.DEVNULL).stdout; print(o); sys.exit(0 if o.startswith(b"cpu ") and o.count(" \u00b7 ".encode())==2 else 1)'
    $script = Join-Path $tmp 'check.py'
    Set-Content $script $check
    # Through the environment: PowerShell 7 expands ~ in arguments it passes on.
    $env:SYSBAR_COMMAND = $command
    $bash = Join-Path $env:ProgramFiles 'Git\bin\bash.exe'
    foreach ($shell in @(@($bash, '-c'), @('powershell.exe', '-NoProfile', '-Command'), @('pwsh.exe', '-NoProfile', '-Command'))) {
        python $script @shell | Out-Host
        if ($LASTEXITCODE -ne 0) { "$($shell[0]): $command" }
    }
}
function Install { Get-Content -Raw (Join-Path $root 'install.ps1') | Invoke-Expression }
function Install-Error { try { Install | Out-Null; '' } catch { "$_" } }

try {
    $env:CLAUDE_CONFIG_DIR = $null
    $env:CLAUDE_SYSBAR_BASE_URL = "http://127.0.0.1:$port"
    Publish '1.0.0'
    $server = Start-Process python -ArgumentList '-m', 'http.server', $port, '--bind', '127.0.0.1', '--directory', "`"$assets`"" -PassThru -WindowStyle Hidden
    for ($i = 0; $i -lt 50; $i++) {
        try { Invoke-WebRequest -UseBasicParsing "$env:CLAUDE_SYSBAR_BASE_URL/checksums.txt" | Out-Null; break } catch { Start-Sleep -Milliseconds 200 }
    }

    $h = Use-Home 'First Last'
    Install
    $bin = Join-Path $h '.claude\bin\claude-sysbar.exe'
    Assert ((& $bin --version) -eq 'claude-sysbar 1.0.0') 'fresh install'
    Assert ((Get-Command-Line $h) -eq '~/.claude/bin/claude-sysbar.exe show') "command $(Get-Command-Line $h)"
    $failed = @(Test-Shells (Get-Command-Line $h))

    # A profile path without spaces is written in full.
    $h = Use-Home $plain
    Install
    Assert ((Get-Command-Line $h) -eq "$($h -replace '\\', '/')/.claude/bin/claude-sysbar.exe") "command $(Get-Command-Line $h)"
    $failed += @(Test-Shells (Get-Command-Line $h))
    Assert ($failed.Count -eq 0) "commands not run: $($failed -join '; ')"

    Publish '1.0.1'
    $h = Use-Home 'First Last'
    Install
    Assert ((& $bin --version) -eq 'claude-sysbar 1.0.1') 'upgrade'

    $h = Use-Home 'other'
    New-Item -ItemType Directory -Force (Join-Path $h '.claude') | Out-Null
    $settings = Join-Path $h '.claude\settings.json'
    Set-Content $settings '{"statusLine":{"type":"command","command":"mine.sh"}}'
    $before = Get-Content -Raw $settings
    Assert ((Install-Error) -ne '') 'conflict reported success'
    Assert ((Get-Content -Raw $settings) -eq $before) 'conflict changed settings'
    Assert (Test-Path (Join-Path $h '.claude\bin\claude-sysbar.exe')) 'binary missing after conflict'

    $h = Use-Home 'bad'
    Set-Content (Join-Path $assets 'checksums.txt') "$('0' * 64)  $asset"
    Assert ((Install-Error) -match 'checksum') 'bad checksum accepted'
    Assert (-not (Test-Path (Join-Path $h '.claude\bin\claude-sysbar.exe'))) 'binary left after bad checksum'
    'install.ps1: ok'
}
finally {
    if ($server) { Stop-Process -Id $server.Id -ErrorAction SilentlyContinue }
    foreach ($k in $saved.Keys) { Set-Item "env:$k" $saved[$k] -ErrorAction SilentlyContinue }
    Remove-Item -Recurse -Force $tmp, $plain -ErrorAction SilentlyContinue
}
# GitHub ends the step with $LASTEXITCODE, still 3 from the conflict case.
exit 0
