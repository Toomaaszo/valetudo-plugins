param(
    [string]$Target = "all"
)

$ErrorActionPreference = "Stop"

$ToolsDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ToolsDir
$DistDir = Join-Path $RootDir "dist"

function ConvertTo-LF {
    param([string]$RootPath)
    $utf8 = New-Object System.Text.UTF8Encoding($false)
    $exts = @(".sh", ".init", ".json", ".js", ".css")
    Get-ChildItem -Path $RootPath -Recurse -File | ForEach-Object {
        if ($exts -contains $_.Extension.ToLowerInvariant()) {
            $txt = [System.IO.File]::ReadAllText($_.FullName)
            if ($txt.Contains("`r`n")) {
                $txt = $txt -replace "`r`n", "`n"
                [System.IO.File]::WriteAllText($_.FullName, $txt, $utf8)
            }
        }
    }
}

function Invoke-GoBuild {
    param(
        [string]$PkgPath,
        [string]$OutRelPath
    )
    $OutFull = Join-Path $RootDir $OutRelPath
    $OutParent = Split-Path -Parent $OutFull
    New-Item -ItemType Directory -Force -Path $OutParent | Out-Null

    $GoCmd = Get-Command go -ErrorAction SilentlyContinue
    if ($GoCmd) {
        Push-Location $RootDir
        try {
            $env:CGO_ENABLED = "0"
            $env:GOOS = "linux"
            $env:GOARCH = "arm"
            $env:GOARM = "7"
            & go build -trimpath -ldflags="-s -w" -o $OutFull $PkgPath
            if ($LASTEXITCODE -ne 0) { throw "go build failed for $PkgPath" }
        } finally {
            Pop-Location
            Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH, Env:GOARM -ErrorAction SilentlyContinue
        }
    } else {
        $DockerCmd = Get-Command docker -ErrorAction SilentlyContinue
        if (-not $DockerCmd) {
            throw "Neither 'go' nor 'docker' was found. Install Go (https://go.dev/dl/) or start Docker Desktop."
        }
        $OutLinux = "/src/" + ($OutRelPath -replace "\\", "/")
        & docker run --rm `
            -v "${RootDir}:/src" `
            -w /src `
            golang:1.22-alpine `
            sh -c "CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' -o '${OutLinux}' '${PkgPath}'"
        if ($LASTEXITCODE -ne 0) { throw "docker build failed for $PkgPath" }
    }
}

function Invoke-GoTests {
    $GoCmd = Get-Command go -ErrorAction SilentlyContinue
    if ($GoCmd) {
        Write-Host "==> Running Go unit tests (local Go)..."
        Push-Location $RootDir
        try {
            & go test ./...
            if ($LASTEXITCODE -ne 0) { throw "go test failed" }
        } finally {
            Pop-Location
        }
    } else {
        $DockerCmd = Get-Command docker -ErrorAction SilentlyContinue
        if (-not $DockerCmd) {
            throw "Neither 'go' nor 'docker' was found."
        }
        Write-Host "==> Running Go unit tests (Docker golang:1.22-alpine)..."
        & docker run --rm -v "${RootDir}:/src" -w /src golang:1.22-alpine go test ./...
        if ($LASTEXITCODE -ne 0) { throw "docker go test failed" }
    }
}

function Build-SinglePlugin {
    param(
        [string]$PluginID,
        [string]$DstPluginDir
    )
    $SrcDir = Join-Path (Join-Path $RootDir "plugins") $PluginID
    $ManifestPath = Join-Path $SrcDir "plugin.json"
    if (-not (Test-Path $ManifestPath)) {
        throw "Plugin '$PluginID' not found (missing $ManifestPath)"
    }
    $Manifest = Get-Content -Raw -Path $ManifestPath | ConvertFrom-Json

    New-Item -ItemType Directory -Force -Path $DstPluginDir | Out-Null
    Copy-Item $ManifestPath (Join-Path $DstPluginDir "plugin.json") -Force

    $CfgPath = Join-Path $SrcDir "config.json"
    if (Test-Path $CfgPath) {
        Copy-Item $CfgPath (Join-Path $DstPluginDir "config.json") -Force
    }

    $UIPath = Join-Path $SrcDir "ui\ui.js"
    if (Test-Path $UIPath) {
        Copy-Item $UIPath (Join-Path $DstPluginDir "ui.js") -Force
    }

    $ScriptsDir = Join-Path $SrcDir "scripts"
    if (Test-Path $ScriptsDir) {
        $DstScripts = Join-Path $DstPluginDir "scripts"
        New-Item -ItemType Directory -Force -Path $DstScripts | Out-Null
        Copy-Item (Join-Path $ScriptsDir "*") $DstScripts -Recurse -Force
    }

    if ($Manifest.backend -and $Manifest.backend.type -eq "http-daemon" -and $Manifest.backend.binary) {
        $BinName = $Manifest.backend.binary
        $PkgPath = "./plugins/$PluginID/cmd/$BinName"
        $RelOut = $DstPluginDir.Substring($RootDir.Length + 1) + "\" + $BinName
        Write-Host "==> Building plugin binary: $PluginID ($BinName)..."
        Invoke-GoBuild -PkgPath $PkgPath -OutRelPath $RelOut
    }
}

Invoke-GoTests

if ($Target -eq "all" -or $Target -eq "manager") {
    $BundleDir = Join-Path $DistDir "bundle"
    if (Test-Path $BundleDir) { Remove-Item -Recurse -Force $BundleDir }
    New-Item -ItemType Directory -Force -Path (Join-Path $BundleDir "manager"), (Join-Path $BundleDir "sdk\ui"), (Join-Path $BundleDir "plugins") | Out-Null

    Write-Host "==> Building valetudo-plugin-host (ARMv7)..."
    Invoke-GoBuild -PkgPath "./manager/cmd/valetudo-plugin-host" -OutRelPath "dist\bundle\manager\valetudo-plugin-host"

    Copy-Item (Join-Path $RootDir "manager\config.json") (Join-Path $BundleDir "manager\config.json") -Force
    Copy-Item (Join-Path $RootDir "manager\ui\manager-ui.js") (Join-Path $BundleDir "manager\manager-ui.js") -Force
    Copy-Item (Join-Path $RootDir "manager\init\valetudo-plugins.init") (Join-Path $BundleDir "manager\valetudo-plugins.init") -Force
    Copy-Item (Join-Path $RootDir "manager\install.sh") (Join-Path $BundleDir "install.sh") -Force
    Copy-Item (Join-Path $RootDir "manager\uninstall.sh") (Join-Path $BundleDir "uninstall.sh") -Force
    Copy-Item (Join-Path $RootDir "sdk\ui\sdk.css") (Join-Path $BundleDir "sdk\ui\sdk.css") -Force
    Copy-Item (Join-Path $RootDir "sdk\ui\sdk.js") (Join-Path $BundleDir "sdk\ui\sdk.js") -Force

    if ($Target -eq "all") {
        Get-ChildItem -Path (Join-Path $RootDir "plugins") -Directory | ForEach-Object {
            if (-not $_.Name.StartsWith("_") -and -not $_.Name.StartsWith(".")) {
                Build-SinglePlugin -PluginID $_.Name -DstPluginDir (Join-Path (Join-Path $BundleDir "plugins") $_.Name)
            }
        }
    }

    ConvertTo-LF -RootPath $BundleDir
    Write-Host ""
    Write-Host "Done! Full bundle ready at: $BundleDir"
} else {
    $PluginOut = Join-Path $DistDir ("plugin-" + $Target)
    if (Test-Path $PluginOut) { Remove-Item -Recurse -Force $PluginOut }
    Build-SinglePlugin -PluginID $Target -DstPluginDir (Join-Path $PluginOut $Target)
    Copy-Item (Join-Path $RootDir "tools\install-plugin.sh") (Join-Path $PluginOut "install-plugin.sh") -Force
    ConvertTo-LF -RootPath $PluginOut
    Write-Host ""
    Write-Host "Done! Single-plugin bundle ready at: $PluginOut"
}
