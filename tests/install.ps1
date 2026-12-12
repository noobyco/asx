# Install the Windows zip produced by goreleaser. PowerShell 7 runs this on Linux CI.
$ErrorActionPreference = 'Stop'
$root = Resolve-Path (Join-Path $PSScriptRoot '..')
$zips = @(Get-ChildItem -Path (Join-Path $root 'dist') -Filter 'asx_*_windows_amd64.zip')
if ($zips.Count -ne 1) { throw 'expected one windows/amd64 archive in dist/' }
$version = $zips[0].Name -replace '^asx_', '' -replace '_windows_amd64\.zip$', ''
$work = Join-Path ([IO.Path]::GetTempPath()) ("asx-ps1-test-" + [guid]::NewGuid().ToString('n'))
New-Item -ItemType Directory -Path $work | Out-Null
$saved = @{
  ASX_VERSION = $env:ASX_VERSION
  ASX_DOWNLOAD_BASE = $env:ASX_DOWNLOAD_BASE
  ASX_INSTALL_DIR = $env:ASX_INSTALL_DIR
  ASX_ARCH = $env:ASX_ARCH
}
try {
  $env:ASX_VERSION = $version
  $env:ASX_DOWNLOAD_BASE = Join-Path $root 'dist'
  $env:ASX_INSTALL_DIR = Join-Path $work 'bin'
  $env:ASX_ARCH = 'amd64'
  $installer = Join-Path $root 'docs/install.ps1'
  & $installer
  $exe = Join-Path $env:ASX_INSTALL_DIR 'asx.exe'
  if (-not (Test-Path -LiteralPath $exe)) { throw 'asx.exe was not installed' }
  if ((Get-Item -LiteralPath $exe).Length -lt 1) { throw 'asx.exe is empty' }
  & $installer
  if (-not (Test-Path -LiteralPath $exe)) { throw 'asx.exe disappeared on the second install' }
} finally {
  foreach ($name in $saved.Keys) {
    [Environment]::SetEnvironmentVariable($name, $saved[$name], 'Process')
  }
  Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}
