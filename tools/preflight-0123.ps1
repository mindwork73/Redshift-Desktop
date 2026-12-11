$ErrorActionPreference = 'Stop'
$oldHashes = @{'0.1.14'='CFF22444E65E2106BEAC49CA53349FD932D5B8A3DC0AB6DA0BB463DAB61AFADA'; '0.1.21'='40C9719C48E641EE44F8113D8AC87B5971D27D3D0A7F3A86D8271F6C6E824C1A'}
$oldVersion = $env:OLD_VERSION
$old = Join-Path $env:RUNNER_TEMP "RedShift-Setup-$oldVersion.exe"
$new = Join-Path $env:RUNNER_TEMP 'RedShift-Setup-0.1.23.exe'
Invoke-WebRequest -Uri "https://www.redpillcloud.ru/app/RedShift-Setup-$oldVersion.exe" -OutFile $old -TimeoutSec 180
if ((Get-FileHash $old -Algorithm SHA256).Hash -ne $oldHashes[$oldVersion]) { throw 'Old installer hash mismatch' }
gh release download v0.1.23 --repo mindwork73/Redshift-Desktop --pattern 'RedShift-Setup-0.1.23.exe' --dir $env:RUNNER_TEMP
if ($LASTEXITCODE -ne 0) { throw 'Could not download draft release' }
if ((Get-FileHash $new -Algorithm SHA256).Hash -ne '0875C73123456BE42C3E32E104B977DBD725349C622AC087E1259773809F2334') { throw 'Candidate installer hash mismatch' }
function Install([string]$path) {
    $p = Start-Process -FilePath $path -ArgumentList '/S','/norun' -Wait -PassThru
    if ($p.ExitCode -ne 0) { throw "Installer exit: $($p.ExitCode)" }
}
$registry = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\RedPill CloudRedShift'
Install $old
if ((Get-ItemProperty $registry).DisplayVersion -ne $oldVersion) { throw 'Old version did not install' }
$stateDir = Join-Path $env:APPDATA 'RedShift'
New-Item -ItemType Directory -Force $stateDir | Out-Null
$state = Join-Path $stateDir 'state.json'
$expected = '{"sources":[],"selectedId":"","settings":{"mode":"global","bypassRussia":false,"blockAds":true,"autoConnect":false,"autoStart":false},"sitesOnly":[],"sitesExcept":[]}'
Set-Content $state $expected -NoNewline -Encoding utf8
Install $new
if ((Get-ItemProperty $registry).DisplayVersion -ne '0.1.23') { throw 'New version did not install' }
if ((Get-Content $state -Raw) -ne $expected) { throw 'Settings were not preserved' }
$service = Get-Service RedShift -ErrorAction Stop
$service.WaitForStatus('Running', [TimeSpan]::FromSeconds(30))
if ((Get-CimInstance Win32_Service -Filter "Name='RedShift'").StartMode -ne 'Auto') { throw 'Service is not automatic' }
Write-Host "Upgrade $oldVersion -> 0.1.23: installer, settings, and service verified."
