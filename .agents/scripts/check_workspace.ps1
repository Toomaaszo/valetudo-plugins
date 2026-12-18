# PostToolUse hook helper for valetudo-plugins
# Enforces LF line endings on Linux text files and validates JSON via .NET JavaScriptSerializer.
try {
    Add-Type -AssemblyName System.Web.Extensions -ErrorAction SilentlyContinue
    $ser = New-Object System.Web.Script.Serialization.JavaScriptSerializer
    $rawInput = [Console]::In.ReadToEnd()
    if (-not [string]::IsNullOrWhiteSpace($rawInput)) {
        $payload = $ser.DeserializeObject($rawInput)
        $targetPath = $null
        if ($payload -and $payload.ContainsKey("toolCall") -and $payload["toolCall"] -and $payload["toolCall"].ContainsKey("args")) {
            $argsMap = $payload["toolCall"]["args"]
            if ($argsMap -and $argsMap.ContainsKey("Path")) {
                $targetPath = [string]$argsMap["Path"]
            }
        }
        if ($targetPath -and [System.IO.File]::Exists($targetPath)) {
            $ext = [System.IO.Path]::GetExtension($targetPath).ToLowerInvariant()
            if ($ext -in @(".sh", ".init", ".json", ".js", ".css", ".go")) {
                $content = [System.IO.File]::ReadAllText($targetPath)
                if ($content.Contains("`r`n")) {
                    $utf8 = New-Object System.Text.UTF8Encoding($false)
                    [System.IO.File]::WriteAllText($targetPath, ($content -replace "`r`n", "`n"), $utf8)
                }
                if ($ext -eq ".json") {
                    $null = $ser.DeserializeObject($content)
                }
            }
        }
    }
} catch {
    # Non-blocking: always emit valid hook response JSON
}
Write-Output "{}"
