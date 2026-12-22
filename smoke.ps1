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
# a song in Edge should show up with its title and cover
$c.layouts = @($all | Where-Object name -eq 'Now playing'); $c.active = 0
Invoke-RestMethod "$u/api/config" -Method Post -Headers $h -Body ($c | ConvertTo-Json -Depth 8) | Out-Null
$page = 'file:///' + ((Resolve-Path testdata/song.html).Path -replace '\\', '/')
Start-Process msedge "--user-data-dir=$env:TEMP\song --no-first-run --autoplay-policy=no-user-gesture-required --app=$page"
for ($i = 0; $i -lt 25; $i++) { Start-Sleep 1; $s = Invoke-RestMethod "$u/api/status"; if ($s.song.cover) { break } }
Write-Host "song: $($s.song | ConvertTo-Json -Compress), picture $([Math]::Round($s.kb)) KB"
Start-Sleep 2
Invoke-WebRequest "$u/frame.png" -OutFile shots/song.png
$b = [Drawing.Bitmap]::new((Resolve-Path shots/song.png).Path); $m = $b.GetPixel(120, 100); $b.Dispose()
Write-Host "cover color $m"
$okSong = $s.song.title -like 'Low Desert*' -and $s.song.artist -eq 'The Night Shift' -and $m.R -gt 180 -and $m.B -lt 90
Get-Content "$env:LOCALAPPDATA\openCP3\log.txt" | Select-String 'now playing'
# SignalRGB: the add-on goes where SignalRGB looks, and colors sent to the app light up a shape
Invoke-RestMethod "$u/api/signalrgb" -Method Post -Headers $h | ForEach-Object { Write-Host "add-on in $_" }
if (!(Test-Path "$([Environment]::GetFolderPath('MyDocuments'))\WhirlwindFX\Plugins\openCP3.js")) { throw 'the add-on was not installed' }
$c.layouts = @($all | Where-Object name -eq 'RGB frame'); $c.active = 0
Invoke-RestMethod "$u/api/config" -Method Post -Headers $h -Body ($c | ConvertTo-Json -Depth 8) | Out-Null
$udp = [Net.Sockets.UdpClient]::new(); $pkt = [byte[]](0x43, 0x53, 0x32, 2, 1, 255, 0, 0, 0, 0, 255)
for ($i = 0; $i -lt 8; $i++) { $udp.Send($pkt, $pkt.Length, '127.0.0.1', 17631) | Out-Null; Start-Sleep -Milliseconds 400 }
Invoke-WebRequest "$u/frame.png" -OutFile shots/rgb.png
$b = [Drawing.Bitmap]::new((Resolve-Path shots/rgb.png).Path); $rl = 0; $bl = 0
for ($y = 0; $y -lt 320; $y++) { if ($b.GetPixel(5, $y).R -gt 200) { $rl++ }; if ($b.GetPixel(234, $y).B -gt 200) { $bl++ } }
$b.Dispose(); Write-Host "lights: red $rl, blue $bl"
if ($rl -lt 150 -or $bl -lt 150) { throw 'SignalRGB colors did not reach the screen' }
# updating: an old copy finds the new version, installs it and comes back by itself.
# Its file is held open the whole time, which is what a program stuck on a USB device looks like.
$dir = "$env:LOCALAPPDATA\Programs\openCP3"
$new = (Invoke-RestMethod "$u/api/update").current
Stop-Process -Name openCP3 -Force; Start-Sleep 3
Copy-Item old-copy.exe "$dir\openCP3.exe" -Force
$sum = (Get-FileHash openCP3-Setup.exe).Hash.ToLower()
New-Item -ItemType Directory -Force web | Out-Null; Copy-Item openCP3-Setup.exe web
"[{`"tag_name`":`"v$new-beta`",`"body`":`"- test`",`"assets`":[{`"name`":`"openCP3-Setup.exe`",`"browser_download_url`":`"http://127.0.0.1:9777/openCP3-Setup.exe`",`"digest`":`"sha256:$sum`"}]}]" | Set-Content web/list.json
Start-Process python '-m http.server 9777 --bind 127.0.0.1 --directory web' -WindowStyle Hidden
$ready = $false
for ($i = 0; $i -lt 60 -and !$ready; $i++) { try { Invoke-WebRequest http://127.0.0.1:9777/list.json -TimeoutSec 2 | Out-Null; $ready = $true } catch { Start-Sleep 1 } }
if (!$ready) { throw 'the stand-in for GitHub did not start' }
Start-Process "$dir\openCP3.exe" '--autostart'
Up | Out-Null
$was = (Invoke-RestMethod "$u/api/update").current
$lock = [IO.File]::Open("$dir\openCP3.exe", 'Open', 'Read', [IO.FileShare]'Read,Delete')
$t = Get-Date
Invoke-RestMethod "$u/api/update?install=1" -Method Post -Headers $h -Body '' | Out-Null
$now = ''
for ($i = 0; $i -lt 60 -and $now -ne $new; $i++) { Start-Sleep 1; try { $now = (Invoke-RestMethod "$u/api/update" -TimeoutSec 2).current } catch {} }
$lock.Close()
Write-Host "self-update: $was to $now in $([Math]::Round(((Get-Date) - $t).TotalSeconds)) seconds"
if ($was -ne '1.0.0' -or $now -ne $new) { throw 'the app did not update itself' }
if (!$ok) { throw 'the video did not show up on the screen' }
if (!$okSong) { throw 'the song did not show up' }
Write-Host 'all good'
