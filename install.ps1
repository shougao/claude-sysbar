# Installs or upgrades claude-sysbar on Windows.
# Uses throw, never exit: under "irm | iex" exit would close the user's window.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $base = $env:CLAUDE_SYSBAR_BASE_URL
    if (-not $base) { $base = 'https://github.com/shougao/claude-sysbar/releases/latest/download' }

    $cpu = $env:PROCESSOR_ARCHITEW6432
    if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
    switch ($cpu) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "claude-sysbar: unsupported processor $cpu" }
    }
    $asset = "claude-sysbar_windows_$arch.zip"

    $tmp = Join-Path ([IO.Path]::GetTempPath()) "claude-sysbar-$([guid]::NewGuid().ToString('N'))"
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        Write-Host "Downloading $asset"
        $zip = Join-Path $tmp $asset
        $sums = Join-Path $tmp 'checksums.txt'
        Invoke-WebRequest -UseBasicParsing "$base/$asset" -OutFile $zip
        Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile $sums

        $expected = Get-Content $sums | ForEach-Object {
            $hash, $file = $_ -split '\s+', 2
            if ($file -eq $asset) { $hash }
        }
        $actual = (Get-FileHash $zip -Algorithm SHA256).Hash
        if (-not $expected -or $expected -ne $actual) {
            throw "claude-sysbar: checksum mismatch for $asset; nothing was installed"
        }

        Expand-Archive $zip (Join-Path $tmp 'out')
        $dir = Join-Path $env:USERPROFILE '.claude\bin'
        New-Item -ItemType Directory -Force $dir | Out-Null
        $exe = Join-Path $dir 'claude-sysbar.exe'
        # Windows locks a running program, and open sessions start it every few seconds.
        for ($try = 1; ; $try++) {
            try { Copy-Item -Force (Join-Path $tmp 'out\claude-sysbar.exe') $exe; break }
            catch { if ($try -ge 20) { throw }; Start-Sleep -Milliseconds 100 }
        }
        Write-Host "Installed $(& $exe --version) in $dir"

        & $exe install
        if ($LASTEXITCODE -ne 0) {
            throw 'claude-sysbar: the program is installed, but the status line was not configured; see the message above'
        }
    }
    finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }
}
