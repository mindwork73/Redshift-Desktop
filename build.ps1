$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

$core = "third_party/sing-box-lx"
if (-not (Test-Path "$core/go.mod")) {
    git clone --depth 1 --branch v1.14.4-lx.38 --recurse-submodules --shallow-submodules https://github.com/Leadaxe/sing-box-lx.git $core
}

$wg = "$core/submodules/wireguard-go"
# Windows PowerShell turns git's stderr into a terminating error under "Stop"
$ErrorActionPreference = "Continue"
foreach ($p in Get-ChildItem patches -Filter *.patch) {
    git -C $wg apply --check $p.FullName 2>$null
    if ($LASTEXITCODE -eq 0) { git -C $wg apply $p.FullName; Write-Host "applied $($p.Name)"; continue }
    git -C $wg apply -R --check $p.FullName 2>$null
    if ($LASTEXITCODE -eq 0) { Write-Host "already applied $($p.Name)"; continue }
    throw "patch $($p.Name) does not apply"
}

$ErrorActionPreference = "Stop"
$tagsLine = Select-String -Path "$core/Makefile.lx" -Pattern '^LX_TAGS \?= (.+)$'
$tags = $tagsLine.Matches[0].Groups[1].Value.Trim()
$version = (Get-Content wails.json -Raw | ConvertFrom-Json).info.productVersion

# exactly the tested Go: "auto" would pick a newer installed one
$env:GOTOOLCHAIN = "go1.26.11"
$ErrorActionPreference = "Continue"
wails build -platform windows/amd64 -nsis -tags $tags -trimpath -skipbindings -ldflags "-checklinkname=0 -X main.Version=$version" @args
if ($LASTEXITCODE -ne 0) { throw "wails build failed" }
Get-FileHash "build/bin/RedShift-Setup-$version.exe" -Algorithm SHA256
