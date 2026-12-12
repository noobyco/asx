# Install ASX from the latest published GitHub release.
# powershell -c "irm https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1 | iex"

& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'
  try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
  } catch {
  }

  $repo = if ($env:ASX_GITHUB_REPO) { $env:ASX_GITHUB_REPO } else { 'noobyco/asx' }
  $homeDir = if ($env:USERPROFILE) { $env:USERPROFILE } else { $HOME }
  $installDir = if ($env:ASX_INSTALL_DIR) { $env:ASX_INSTALL_DIR } else { Join-Path $homeDir '.local\bin' }

  $windows = $env:OS -eq 'Windows_NT'
  if (-not $windows -and -not $env:ASX_ARCH) {
    throw "This installer is for Windows PowerShell. On macOS or Linux, run: curl -fsSL https://noobyco.github.io/asx/install.sh | bash"
  }

  if ($env:ASX_ARCH) {
    $arch = $env:ASX_ARCH
  } else {
    # A 32-bit PowerShell on 64-bit Windows reports x86 in PROCESSOR_ARCHITECTURE.
    $rawArch = $env:PROCESSOR_ARCHITEW6432
    if (-not $rawArch) { $rawArch = $env:PROCESSOR_ARCHITECTURE }
    switch -Regex ($rawArch) {
      '^(AMD64|x86_64)$' { $arch = 'amd64' }
      '^ARM64$' { $arch = 'arm64' }
      default { throw "Unsupported architecture: $rawArch" }
    }
  }
  if ($arch -ne 'amd64' -and $arch -ne 'arm64') {
    throw "Unsupported architecture: $arch"
  }

  if ($env:ASX_VERSION) {
    $version = $env:ASX_VERSION -replace '^v', ''
  } elseif ($env:ASX_DOWNLOAD_BASE -and (Test-Path -LiteralPath $env:ASX_DOWNLOAD_BASE -PathType Container)) {
    throw 'Set ASX_VERSION when installing from a local directory.'
  } else {
    $meta = Invoke-RestMethod -UseBasicParsing -Headers @{ Accept = 'application/vnd.github+json'; 'User-Agent' = 'asx-install' } -Uri "https://api.github.com/repos/$repo/releases/latest"
    if (-not $meta.tag_name) { throw "No published ASX release was found for $repo." }
    $version = $meta.tag_name -replace '^v', ''
  }

  $asset = "asx_${version}_windows_${arch}.zip"
  $downloadBase = if ($env:ASX_DOWNLOAD_BASE) { $env:ASX_DOWNLOAD_BASE } else { "https://github.com/$repo/releases/download/v$version" }
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ("asx-install-" + [guid]::NewGuid().ToString('n'))
  New-Item -ItemType Directory -Path $tmp | Out-Null
  try {
    $zip = Join-Path $tmp $asset
    $sums = Join-Path $tmp 'checksums.txt'
    if (Test-Path -LiteralPath $downloadBase -PathType Container) {
      Copy-Item -LiteralPath (Join-Path $downloadBase $asset) -Destination $zip
      Copy-Item -LiteralPath (Join-Path $downloadBase 'checksums.txt') -Destination $sums
    } else {
      Invoke-WebRequest -UseBasicParsing -Uri ("$downloadBase/$asset") -OutFile $zip
      Invoke-WebRequest -UseBasicParsing -Uri ("$downloadBase/checksums.txt") -OutFile $sums
    }

    $expected = $null
    foreach ($line in Get-Content -LiteralPath $sums) {
      $parts = $line -split '\s+'
      if ($parts.Length -ge 2 -and $parts[-1] -eq $asset) {
        $expected = $parts[0]
        break
      }
    }
    if (-not $expected) { throw "checksums.txt has no entry for $asset." }
    $actual = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash
    if ($actual.ToLowerInvariant() -ne $expected.ToLowerInvariant()) {
      throw "Checksum mismatch for $asset."
    }

    Expand-Archive -LiteralPath $zip -DestinationPath $tmp -Force
    New-Item -ItemType Directory -Force -Path $installDir | Out-Null
    $dest = Join-Path $installDir 'asx.exe'
    Move-Item -LiteralPath (Join-Path $tmp 'asx.exe') -Destination $dest -Force
  } finally {
    Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
  }

  $normalized = $installDir.TrimEnd('\')
  $onPath = $false
  foreach ($entry in ($env:Path -split ';')) {
    if ($entry.TrimEnd('\').Equals($normalized, [StringComparison]::OrdinalIgnoreCase)) { $onPath = $true }
  }

  Write-Output "ASX $version installed to $dest"
  if ($windows -and -not $onPath) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) { $userPath = '' }
    $kept = @()
    foreach ($entry in ($userPath -split ';')) {
      if ($entry -and -not $entry.TrimEnd('\').Equals($normalized, [StringComparison]::OrdinalIgnoreCase)) { $kept += $entry }
    }
    $updated = (@($installDir) + $kept) -join ';'
    [Environment]::SetEnvironmentVariable('Path', $updated, 'User')
    $env:Path = "$installDir;$env:Path"
    Write-Output "Added $installDir to your user PATH."
    Write-Output 'Open a new PowerShell 7 window, then run: asx init'
  } elseif (-not $onPath) {
    Write-Output "Add $installDir to PATH, then run: asx init"
  } else {
    Write-Output 'Run: asx init'
  }
}
