param(
  [string]$Version = '0.23.3', # release-version
  [string]$InstallDir = (Join-Path $env:LOCALAPPDATA 'iso-topology\bin')
)
$ErrorActionPreference = 'Stop'
$Version = $Version.TrimStart('v')
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw 'Expected a stable release version' }
$arch = [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
if ($arch -eq 'x64') { $arch = 'amd64' }
if ($arch -notin @('amd64','arm64')) { throw "Unsupported architecture: $arch" }
$work = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $work | Out-Null
try {
  $archive = "isotopo_${Version}_windows_${arch}.zip"
  $base = "https://github.com/NexusFox88/iso-topology/releases/download/v$Version"
  Invoke-WebRequest "$base/$archive" -OutFile (Join-Path $work $archive)
  $checksums = (Invoke-WebRequest "$base/checksums.txt").Content
  if ($checksums -is [byte[]]) { $checksums = [Text.Encoding]::UTF8.GetString($checksums) }
  $lines = @($checksums -split "`n" | Where-Object { ($_ -split '\s+')[1] -eq $archive })
  if ($lines.Count -ne 1) { throw 'Missing or ambiguous checksum' }
  $expected = ($lines[0] -split '\s+')[0]
  $actual = (Get-FileHash (Join-Path $work $archive) -Algorithm SHA256).Hash
  if ($actual -ne $expected) { throw 'Checksum mismatch; nothing installed.' }
  Expand-Archive (Join-Path $work $archive) -DestinationPath (Join-Path $work 'unpacked')
  New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
  foreach ($name in @('isotopo.exe','isotopo-mcp.exe')) {
    Copy-Item (Join-Path $work "unpacked/$name") (Join-Path $InstallDir $name) -Force
  }
  Write-Host "Installed iso-topology $Version to $InstallDir"
  Write-Host 'For this PowerShell session:'
  Write-Host ('$env:Path = "' + $InstallDir + ';$env:Path"')
  Write-Host "Connect your agent: & `"$InstallDir\isotopo.exe`" setup --list"
  Write-Host "Generic MCP configuration: & `"$InstallDir\isotopo.exe`" setup generic"
  Write-Host 'Then ask your agent to draw your architecture: https://iso-topology.mintlify.site/quickstart'
  Write-Host 'Upgrade: rerun the installer after stopping Studio. Uninstall: remove the two executables; your diagrams are kept.'
} finally { Remove-Item $work -Recurse -Force }
