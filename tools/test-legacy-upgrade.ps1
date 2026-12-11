$ErrorActionPreference = 'Stop'

function Download-Verified([string]$version, [string]$hash) {
    $file = Join-Path $env:RUNNER_TEMP "RedShift-Setup-$version.exe"
    $url = "https://www.redpillcloud.ru/app/RedShift-Setup-$version.exe"
    Invoke-WebRequest -Uri $url -OutFile $file -TimeoutSec 180
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $hash) {
        throw "Installer $version has an unexpected SHA-256"
    }
    return $file
}

function Install-Version([string]$file) {
    $process = Start-Process -FilePath $file -ArgumentList '/S', '/norun' -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "Installer exited with $($process.ExitCode)" }
}

$old = Download-Verified '0.1.14' 'CFF22444E65E2106BEAC49CA53349FD932D5B8A3DC0AB6DA0BB463DAB61AFADA'
$new = Download-Verified '0.1.21' '40C9719C48E641EE44F8113D8AC87B5971D27D3D0A7F3A86D8271F6C6E824C1A'
$registry = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\RedPill CloudRedShift'
$stateDir = Join-Path $env:APPDATA 'RedShift'
$stateFile = Join-Path $stateDir 'upgrade-test-sentinel.txt'
$settingsFile = Join-Path $stateDir 'state.json'

if (Get-Service -Name RedShift -ErrorAction SilentlyContinue) { throw 'Runner already has the RedShift service' }
Install-Version $old
$oldVersion = (Get-ItemProperty -LiteralPath $registry).DisplayVersion
if ($oldVersion -ne '0.1.14') { throw "Old install version: $oldVersion" }
if (Get-Service -Name RedShift -ErrorAction SilentlyContinue) { throw 'Old installer unexpectedly created a service' }
New-Item -ItemType Directory -Path $stateDir -Force | Out-Null
Set-Content -LiteralPath $stateFile -Value 'preserve-user-data' -NoNewline
$settings = '{"sources":[],"selectedId":"","settings":{"mode":"global","bypassRussia":false,"blockAds":true,"autoConnect":false,"autoStart":false},"sitesOnly":[],"sitesExcept":[]}'
Set-Content -LiteralPath $settingsFile -Value $settings -NoNewline -Encoding utf8
Write-Host 'Old version installed without service; sentinel created.'

Install-Version $new
$newVersion = (Get-ItemProperty -LiteralPath $registry).DisplayVersion
if ($newVersion -ne '0.1.21') { throw "Installed version: $newVersion" }
if ((Get-Content -LiteralPath $stateFile -Raw) -ne 'preserve-user-data') { throw 'User data sentinel was not preserved' }
if ((Get-Content -LiteralPath $settingsFile -Raw) -ne $settings) { throw 'Settings file changed during installation' }
$service = Get-Service -Name RedShift -ErrorAction Stop
$service.WaitForStatus('Running', [TimeSpan]::FromSeconds(30))
$serviceInfo = Get-CimInstance Win32_Service -Filter "Name='RedShift'"
if ($serviceInfo.StartMode -ne 'Auto') { throw "Unexpected service start mode: $($serviceInfo.StartMode)" }
if ($serviceInfo.PathName -notmatch 'RedShift.exe.*--service') { throw "Unexpected service command: $($serviceInfo.PathName)" }
Write-Host "Upgrade succeeded: $oldVersion -> $newVersion; service running and set to automatic; test settings and user data preserved."
