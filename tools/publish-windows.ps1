param(
    [Parameter(Mandatory = $true)][string]$Installer,
    [Parameter(Mandatory = $true)][string]$Version,
    [string]$Changelog = "",
    [string]$Key = $env:REDSHIFT_PUBLISH_KEY,
    [string]$HostName = $env:REDSHIFT_PUBLISH_HOST,
    [string]$ReleaseDir = $env:REDSHIFT_PUBLISH_DIR
)

if (-not $Key -or -not $HostName -or -not $ReleaseDir) {
    throw "Укажите -Key, -HostName и -ReleaseDir (или REDSHIFT_PUBLISH_KEY / REDSHIFT_PUBLISH_HOST / REDSHIFT_PUBLISH_DIR)"
}

$ErrorActionPreference = "Stop"
$Installer = (Resolve-Path $Installer).Path
$name = "RedShift-Setup-$Version.exe"
$hash = (Get-FileHash $Installer -Algorithm SHA256).Hash.ToLower()
$size = (Get-Item $Installer).Length
$url = "https://www.redpillcloud.ru/app/$name"

Write-Host "Installer: $Installer"
Write-Host "Version:   $Version"
Write-Host "SHA256:    $hash"
Write-Host "Size:      $size"

ssh -i $Key -o BatchMode=yes $HostName "test -f $ReleaseDir/latest.json"
if ($LASTEXITCODE -ne 0) { throw "На сервере нет $ReleaseDir/latest.json — проверьте путь" }

scp -i $Key $Installer "${HostName}:$ReleaseDir/$name.part"
if ($LASTEXITCODE -ne 0) { throw "scp не удался" }

$py = @"
import json, os, sys, time, hashlib
d = sys.argv[1]; name, ver, sha, size, url, log = sys.argv[2:8]
part = os.path.join(d, name + '.part')
h = hashlib.sha256(open(part, 'rb').read()).hexdigest()
if h != sha:
    sys.exit('sha256 on server mismatch: ' + h)
os.replace(part, os.path.join(d, name))
os.chmod(os.path.join(d, name), 0o644)
p = os.path.join(d, 'latest.json')
raw = open(p, encoding='utf-8').read()
open(p + '.bak-win-' + time.strftime('%Y%m%d_%H%M%S'), 'w', encoding='utf-8').write(raw)
m = json.loads(raw)
m['windows'] = {'version': ver, 'url': url, 'sha256': sha, 'size': int(size), 'changelog': log}
tmp = p + '.tmp'
open(tmp, 'w', encoding='utf-8').write(json.dumps(m, ensure_ascii=False, indent=2))
os.replace(tmp, p)
os.chmod(p, 0o644)
print('latest.json updated: windows', ver)
"@
$b64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($py))
$logB64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($Changelog))
ssh -i $Key -o BatchMode=yes $HostName "echo $b64 | base64 -d > /tmp/rs_publish.py && python3 /tmp/rs_publish.py $ReleaseDir $name $Version $hash $size $url `"`$(echo $logB64 | base64 -d)`" && rm -f /tmp/rs_publish.py"
if ($LASTEXITCODE -ne 0) { throw "Обновление latest.json не удалось" }

Start-Sleep -Seconds 2
$manifest = Invoke-RestMethod -Uri "https://www.redpillcloud.ru/app/latest.json?t=$([DateTimeOffset]::Now.ToUnixTimeSeconds())" -Headers @{ "Cache-Control" = "no-cache" }
if ($manifest.windows.version -ne $Version) { throw "latest.json по HTTPS отдаёт windows.version=$($manifest.windows.version)" }
if ($manifest.version -eq $null) { throw "В latest.json пропала Android-версия!" }

$check = Join-Path $env:TEMP "rs-publish-check.exe"
Invoke-WebRequest -Uri $url -OutFile $check -UseBasicParsing
$remote = (Get-FileHash $check -Algorithm SHA256).Hash.ToLower()
Remove-Item $check
if ($remote -ne $hash) { throw "Скачанный по HTTPS файл не совпадает по sha256" }

Write-Host ""
Write-Host "Готово: windows $Version опубликован, Android-версия в манифесте: $($manifest.version)" -ForegroundColor Green
