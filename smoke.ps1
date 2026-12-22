# Installs the app on a clean Windows machine and checks that it runs, draws, and shows a video.
$ErrorActionPreference = 'Stop'
$u = 'http://127.0.0.1:17630'; $h = @{ 'X-Cooler-Screen' = '1' }
New-Item -ItemType Directory -Force shots | Out-Null
# -Wait would also wait for the app the installer starts
function Setup { (Start-Process .\openCP3-Setup.exe '/S' -PassThru).WaitForExit(60000) | Out-Null }
function Up { for ($i = 0; $i -lt 30; $i++) { try { return Invoke-RestMethod "$u/api/config" } catch { Start-Sleep 1 } }; throw 'the app did not start after a silent install' }
Setup
$c = Up
Write-Host "running, $($c.layouts.Count) layouts"
$i = 0
$all = Invoke-RestMethod "$u/api/templates"
foreach ($t in $all) { $i++; Invoke-WebRequest "$u/api/preview" -Method Post -Headers $h -Body ($t | ConvertTo-Json -Depth 8) -OutFile "shots/t$i.png" }
Invoke-RestMethod "$u/api/image?name=redblue.mp4" -Method Post -Headers $h -InFile testdata/redblue.mp4 | Out-Null
function Show($video, $file, $wait) {
  $l = $c.layouts[0]; $l.bg = 'video'; $l.video = $video; $l.widgets = @(); $c.layouts = @($l); $c.active = 0
  Invoke-RestMethod "$u/api/config" -Method Post -Headers $h -Body ($c | ConvertTo-Json -Depth 8) | Out-Null
  Start-Sleep $wait
  Invoke-WebRequest "$u/frame.png" -OutFile "shots/$file.png"
}
Show 'redblue.mp4' 'video' 25
Get-Content "$env:LOCALAPPDATA\openCP3\log.txt" -ErrorAction SilentlyContinue
Get-Process msedge -ErrorAction SilentlyContinue | Where-Object MainWindowTitle | ForEach-Object { Write-Host "edge: $($_.MainWindowTitle)" }
Add-Type -AssemblyName System.Drawing
$b = [Drawing.Bitmap]::new((Resolve-Path shots/video.png).Path)
$l = $b.GetPixel(30, 160); $r = $b.GetPixel(210, 160); $b.Dispose()
Write-Host "left $l right $r"
$ok = $l.R -gt 180 -and $l.B -lt 90 -and $r.B -gt 180 -and $r.R -lt 90
Show 'yt:aqz-KE-bpKQ' 'youtube' 20
Start-Sleep 6
Invoke-WebRequest "$u/frame.png" -OutFile shots/youtube2.png
$p = [Drawing.Bitmap]::new((Resolve-Path shots/youtube.png).Path); $q = [Drawing.Bitmap]::new((Resolve-Path shots/youtube2.png).Path)
$seen = @{}; $diff = 0; $n = 0; $sum = 0
for ($y = 4; $y -lt 320; $y += 8) { for ($x = 4; $x -lt 240; $x += 8) {
  $m = $p.GetPixel($x, $y); $k = $q.GetPixel($x, $y); $n++; $seen["$m"] = 1; $sum += $m.GetBrightness()
  if ([Math]::Abs($m.R - $k.R) + [Math]::Abs($m.G - $k.G) + [Math]::Abs($m.B - $k.B) -gt 24) { $diff++ }
} }
$p.Dispose(); $q.Dispose()
# only reported: YouTube often refuses to play for GitHub's machines
Get-Content "$env:LOCALAPPDATA\openCP3\log.txt" | Select-String "video yt"
Write-Host "youtube: $($seen.Count) colors, brightness $([Math]::Round($sum / $n, 2)), $([Math]::Round(100 * $diff / $n))% of the picture changed in 6 seconds"
# updating over a running copy
Setup
Start-Sleep 3
Up | Out-Null
if (!$ok) { throw 'the video did not show up on the screen' }
Write-Host 'all good'
