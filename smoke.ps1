# Installs the app on a clean Windows machine and checks that it runs, draws, and shows a video.
$ErrorActionPreference = 'Stop'
$u = 'http://127.0.0.1:17630'; $h = @{ 'X-Cooler-Screen' = '1' }
New-Item -ItemType Directory -Force shots | Out-Null
# -Wait would also wait for the app the installer starts
function Setup { (Start-Process .\openCP3-Setup.exe '/S' -PassThru).WaitForExit(60000) | Out-Null }
function Up { for ($i = 0; $i -lt 30; $i++) { try { return Invoke-RestMethod "$u/api/config" } catch { Start-Sleep 1 } }; throw 'the app did not start after a silent install' }
Add-Type -AssemblyName System.Drawing, System.Windows.Forms
Add-Type @'
using System; using System.Runtime.InteropServices;
public static class Wn {
  [StructLayout(LayoutKind.Sequential)] public struct R { public int L, T, Rt, B; }
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindow(string c, string t);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out R r);
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h, ref R r);
  [DllImport("user32.dll")] public static extern bool IsZoomed(IntPtr h);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(int f, int x, int y, int d, IntPtr e);
}
'@
function Find($class, $seconds) { for ($i = 0; $i -lt $seconds * 2; $i++) { $w = [Wn]::FindWindow($class, [NullString]::Value); if ($w -ne [IntPtr]::Zero -and [Wn]::IsWindowVisible($w)) { return $w }; Start-Sleep -Milliseconds 500 }; return [IntPtr]::Zero }
function Click($x, $y) { [Wn]::SetCursorPos($x, $y) | Out-Null; Start-Sleep -Milliseconds 200; [Wn]::mouse_event(2, 0, 0, 0, [IntPtr]::Zero); [Wn]::mouse_event(4, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Milliseconds 900 }
# prints how the window looks: its frame, the color of the title bar and how much is drawn
function Look($w, $name) {
  $r = [Wn+R]::new(); $c = [Wn+R]::new(); $o = [Wn+R]::new()
  [Wn]::GetWindowRect($w, [ref]$r) | Out-Null; [Wn]::GetClientRect($w, [ref]$c) | Out-Null; [Wn]::ClientToScreen($w, [ref]$o) | Out-Null
  $b = [Drawing.Bitmap]::new($c.Rt, $c.B); $g = [Drawing.Graphics]::FromImage($b); $g.CopyFromScreen($o.L, $o.T, 0, 0, $b.Size); $g.Dispose(); $b.Save("$pwd/shots/$name.png")
  $n = @{}; for ($y = 2; $y -lt $c.B; $y += 9) { for ($x = 2; $x -lt $c.Rt; $x += 9) { $n["$($b.GetPixel($x, $y))"] = 1 } }
  $bar = $b.GetPixel(7, 7); $b.Dispose()
  Write-Host "$name window: $($c.Rt)x$($c.B), Windows title bar $($o.T - $r.T) px, bar color $($bar.R),$($bar.G),$($bar.B), $($n.Count) colors"
  return @{ X = $o.L; Y = $o.T; W = $c.Rt; H = $c.B; Top = $o.T - $r.T; Bar = $bar; Colors = $n.Count }
}
# the installer as a person sees it: its own window, Enter to install, Enter to open the app
$p = Start-Process .\openCP3-Setup.exe -PassThru
$w = Find 'openCP3Setup' 40
if ($w -eq [IntPtr]::Zero) { Get-Process | Where-Object MainWindowTitle | ForEach-Object { Write-Host "open: $($_.ProcessName) $($_.MainWindowTitle)" }; throw 'the setup window did not open' }
Start-Sleep 3
$l = Look $w 'setup'
if ($l.Top -ne 0 -or $l.Colors -lt 8) { throw 'the setup window looks wrong' }
Click ($l.X + $l.W - 90) ($l.Y + $l.H - 52)
$exe = "$env:LOCALAPPDATA\Programs\openCP3\openCP3.exe"
for ($i = 0; $i -lt 40 -and !(Test-Path "$env:USERPROFILE\Desktop\openCP3.lnk"); $i++) { Start-Sleep 1 }
Start-Sleep 3
Look $w 'setup-done' | Out-Null
Write-Host "installed: $(Test-Path $exe), desktop shortcut: $(Test-Path "$env:USERPROFILE\Desktop\openCP3.lnk"), running already: $([bool](Get-Process openCP3 -ErrorAction SilentlyContinue))"
Click ($l.X + $l.W - 100) ($l.Y + $l.H - 52)
$c = Up
if (!$c.welcome) { throw 'the first-run guide would not show' }
$w = Find 'openCP3Window' 40
if ($w -eq [IntPtr]::Zero) { Get-Content "$env:LOCALAPPDATA\openCP3\log.txt"; throw 'the editor window did not open' }
Start-Sleep 5
$l = Look $w 'guide'
if ($l.Top -ne 0 -or $l.Bar.R -ne 247 -or $l.Bar.B -ne 248 -or $l.Colors -lt 20) { throw 'the editor window looks wrong' }
Click ($l.X + $l.W - 66) ($l.Y + 24)
$z = [Wn]::IsZoomed($w); $m = Look $w 'maximized'
Click ($m.X + $m.W - 66) ($m.Y + 24)
Write-Host "maximize button: $z, restore button: $(![Wn]::IsZoomed($w)), setup closed: $($p.HasExited)"
if (!$z -or [Wn]::IsZoomed($w)) { throw 'the maximize button does not work' }
$l = Look $w 'restored'
[Wn]::SetCursorPos($l.X + 180, $l.Y + 8) | Out-Null; [Wn]::mouse_event(2, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Milliseconds 400
foreach ($d in 10, 25, 40) { [Wn]::SetCursorPos($l.X + 180 - $d, $l.Y + 8 + $d) | Out-Null; Start-Sleep -Milliseconds 150 }
[Wn]::mouse_event(4, 0, 0, 0, [IntPtr]::Zero); Start-Sleep -Milliseconds 500
$d = Look $w 'dragged'
Write-Host "dragging moved it $($d.X - $l.X), $($d.Y - $l.Y)"
if ($d.X -ge $l.X -or $d.Y -le $l.Y) { throw 'dragging the title bar does not move the window' }
Click ($d.X + $d.W - 22) ($d.Y + 24); Start-Sleep 1
if ([Wn]::FindWindow('openCP3Window', [NullString]::Value) -ne [IntPtr]::Zero) { throw 'the close button does not work' }
Up | Out-Null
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
# smooth playback: the window turns a video into a clip the cooler can play
Invoke-RestMethod "$u/api/window" -Method Post -Headers $h -Body '' | Out-Null
$l = $c.layouts[0] | ConvertTo-Json -Depth 8 | ConvertFrom-Json; $l.name = 'Smooth'; $l.bg = 'video'; $l.video = 'redblue.mp4'; $l | Add-Member smooth $true -Force; $c.layouts = @($l)
Invoke-RestMethod "$u/api/config" -Method Post -Headers $h -Body ($c | ConvertTo-Json -Depth 8) | Out-Null
Start-Sleep 5; $k = [Wn]::FindWindow('openCP3Window', [NullString]::Value); [Wn]::SetForegroundWindow($k) | Out-Null
(New-Object -ComObject WScript.Shell).SendKeys('{F5}')
for ($i = 0; $i -lt 60; $i++) { Start-Sleep 1; $s = Invoke-RestMethod "$u/api/status"; if ($s.clip.ready -or $s.clip.error) { break } }
Write-Host "smooth clip: ready $($s.clip.ready), error '$($s.clip.error)'"
Get-Content "$env:LOCALAPPDATA\openCP3\log.txt" | Select-String 'smooth'
if (!$s.clip.ready) { throw 'the smooth clip was not made' }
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
Invoke-RestMethod "$u/api/window" -Method Post -Headers $h -Body '' | Out-Null
if ((Find 'openCP3Window' 30) -eq [IntPtr]::Zero) { throw 'no window before the update' }
$was = (Invoke-RestMethod "$u/api/update").current
$lock = [IO.File]::Open("$dir\openCP3.exe", 'Open', 'Read', [IO.FileShare]'Read,Delete')
$t = Get-Date
Invoke-RestMethod "$u/api/update?install=1" -Method Post -Headers $h -Body '' | Out-Null
$now = ''
for ($i = 0; $i -lt 60 -and $now -ne $new; $i++) { Start-Sleep 1; try { $now = (Invoke-RestMethod "$u/api/update" -TimeoutSec 2).current } catch {} }
$lock.Close()
Write-Host "self-update: $was to $now in $([Math]::Round(((Get-Date) - $t).TotalSeconds)) seconds"
if ($was -ne '1.0.0' -or $now -ne $new) { throw 'the app did not update itself' }
$w = Find 'openCP3Window' 40
Write-Host "window came back after the update: $($w -ne [IntPtr]::Zero)"
if ($w -eq [IntPtr]::Zero) { throw 'the window did not come back' }
Start-Sleep 4; Look $w 'updated' | Out-Null
if (!$ok) { throw 'the video did not show up on the screen' }
if (!$okSong) { throw 'the song did not show up' }
Write-Host 'all good'
