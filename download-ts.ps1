$ErrorActionPreference = "Stop"
$ProgressPreference = 'SilentlyContinue'

$thisScriptDirectory=$PSScriptRoot

$platforms = @(
  "win32-x64",
  "linux-x64",
  "linux-arm64",
  "darwin-x64",
  "darwin-arm64"
)

foreach ($platform in $platforms) {
  mkdir "$thisScriptDirectory\pkg\js\ts" -Force | Out-Null

  Invoke-WebRequest `
    -Uri "https://registry.npmjs.org/@typescript/typescript-${platform}/-/typescript-${platform}-7.0.2.tgz" `
    -OutFile "$thisScriptDirectory\pkg\js\ts\ts-${platform}.tgz"
}