# Installs disks on Windows for the current user:
#   irm https://raw.githubusercontent.com/eyecrasher0/disks/main/install.ps1 | iex
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072

    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } 'x86' { '386' } default { throw "Unsupported processor: $cpu" } }
    $file = "disks_windows_$arch.zip"
    $base = 'https://github.com/eyecrasher0/disks/releases/latest/download'
    $dir = Join-Path $env:LOCALAPPDATA 'Programs\disks'
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        Write-Host "Downloading $file"
        Invoke-WebRequest "$base/$file" -OutFile "$tmp\$file" -UseBasicParsing
        Invoke-WebRequest "$base/checksums.txt" -OutFile "$tmp\checksums.txt" -UseBasicParsing
        $want = (Get-Content "$tmp\checksums.txt" | Where-Object { ($_ -split '\s+')[1] -eq $file }) -split '\s+' | Select-Object -First 1
        if (-not $want -or (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash -ne $want) { throw "Checksum mismatch for $file" }
        Expand-Archive "$tmp\$file" "$tmp\out"
        New-Item -ItemType Directory -Force $dir | Out-Null
        Copy-Item "$tmp\out\disks.exe" $dir -Force
    } finally {
        Remove-Item $tmp -Recurse -Force
    }

    $path = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (($path -split ';') -notcontains $dir) {
        [Environment]::SetEnvironmentVariable('Path', (@($path, $dir) | Where-Object { $_ }) -join ';', 'User')
    }
    if (($env:Path -split ';') -notcontains $dir) { $env:Path += ";$dir" }
    Write-Host "Installed $dir\disks.exe"

    if (-not (Get-Command smartctl -ErrorAction SilentlyContinue) -and -not (Test-Path "$env:ProgramFiles\smartmontools\bin\smartctl.exe")) {
        if (Get-Command winget -ErrorAction SilentlyContinue) {
            Write-Host 'Installing smartmontools'
            winget install --exact --id smartmontools.smartmontools --accept-source-agreements --accept-package-agreements
        } else {
            Write-Warning 'Install smartmontools too: https://www.smartmontools.org/wiki/Download'
        }
    }
    Write-Host 'Open a terminal as administrator and run: disks'
}
