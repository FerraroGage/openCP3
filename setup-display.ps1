# Adds one 480x640 virtual monitor. openCP3 shows whatever is on it.
$xml = 'C:\VirtualDisplayDriver\vdd_settings.xml'
if (-not (Test-Path $xml)) {
  Write-Host "Installing Virtual Display Driver..."
  winget install --id=VirtualDrivers.Virtual-Display-Driver -e --accept-package-agreements --accept-source-agreements
}
if (-not (Test-Path $xml)) {
  Write-Warning "One more step: open 'Virtual Driver Control' from the Start menu, click Install, and approve it."
  Write-Host "Then click 'Set up the extra screen' in openCP3 again."
  pause; exit 1
}
Copy-Item $xml "$xml.bak" -Force
[xml]$s = Get-Content $xml
$s.SelectSingleNode('/vdd_settings/monitors/count').InnerText = '1'
$res = $s.SelectSingleNode('/vdd_settings/resolutions')
$res.RemoveAll()
$n = $s.CreateElement('resolution')
foreach ($kv in @(@('width','480'), @('height','640'), @('refresh_rate','60'))) {
  $e = $s.CreateElement($kv[0]); $e.InnerText = $kv[1]; [void]$n.AppendChild($e)
}
[void]$res.AppendChild($n)
$s.Save($xml)
$dev = Get-PnpDevice -Class Display -ErrorAction SilentlyContinue | Where-Object { $_.FriendlyName -match 'Virtual Display|MttVDD' }
if (-not $dev) { Write-Warning "The settings are saved, but the driver isn't installed. Open 'Virtual Driver Control' and click Install."; pause; exit 1 }
$dev | ForEach-Object { Disable-PnpDevice -InstanceId $_.InstanceId -Confirm:$false; Start-Sleep 2; Enable-PnpDevice -InstanceId $_.InstanceId -Confirm:$false }
Write-Host "Done. In the window that opens, choose 'Extend these displays' and drag the small new screen beside your monitors." -ForegroundColor Green
Start-Process 'ms-settings:display'
pause
