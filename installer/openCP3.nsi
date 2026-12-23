; Build: GOOS=windows go build -trimpath -ldflags "-H windowsgui -s -w" -o openCP3.exe . && makensis installer/openCP3.nsi
Unicode true
!include MUI2.nsh
!include FileFunc.nsh
!ifndef VER
!define VER "2.12.0"
!endif
Name "openCP3"
OutFile "..\openCP3-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\openCP3"
RequestExecutionLevel user   ; per-user install, no admin prompt
SetCompressor /SOLID lzma
!define MUI_ICON "..\app.ico"
!define MUI_UNICON "..\app.ico"
!define UN "Software\Microsoft\Windows\CurrentVersion\Uninstall\openCP3"
!define RUNKEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define MUI_WELCOMEPAGE_TEXT "This installs openCP3 ${VER} (beta), an unofficial app for the screen on PCCooler DC360 Pro coolers.$\r$\n$\r$\nQuit the official CPS app first. Only one app can use the cooler's screen at a time.$\r$\n$\r$\nopenCP3 only draws on the screen. It does not control your pump or fans."
!define MUI_FINISHPAGE_RUN "$INSTDIR\openCP3.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open openCP3"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\LICENSE"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
VIProductVersion "${VER}.0"
VIAddVersionKey "ProductName" "openCP3"
VIAddVersionKey "FileDescription" "openCP3 installer"
VIAddVersionKey "FileVersion" "${VER}"
VIAddVersionKey "LegalCopyright" "MIT License"

; The setup window is part of the app itself. If it can't open (no WebView2), these plain pages do the job.
Function .onInit
  IfSilent plain
  InitPluginsDir
  File "/oname=$PLUGINSDIR\openCP3 setup window.exe" "..\openCP3.exe"
  ClearErrors
  ExecWait '"$PLUGINSDIR\openCP3 setup window.exe" --setup "$EXEPATH"' $0
  IfErrors plain
  StrCmp $0 "2" plain
  Quit
  plain:
FunctionEnd

Section
  ${GetParameters} $R0
  nsExec::Exec 'taskkill /IM openCP3.exe /F'
  nsExec::Exec 'taskkill /IM CoolerScreen.exe /F'
  Sleep 800
  SetOutPath "$INSTDIR"
  ; Windows can keep a closed program's file locked for a while, but it can still be renamed.
  StrCpy $0 1
  move:
    Delete "$INSTDIR\openCP3-old$0.exe"
    IfFileExists "$INSTDIR\openCP3-old$0.exe" 0 +4
      IntOp $0 $0 + 1
      IntCmp $0 9 +2 0 +2
      Goto move
    Rename "$INSTDIR\openCP3.exe" "$INSTDIR\openCP3-old$0.exe"
  ClearErrors
  File "..\openCP3.exe"
  File "..\LICENSE"
  File "..\THIRD_PARTY.txt"
  CreateShortcut "$SMPROGRAMS\openCP3.lnk" "$INSTDIR\openCP3.exe"
  ; replace the app's earlier name
  Delete "$SMPROGRAMS\Cooler Screen.lnk"
  Delete "$LOCALAPPDATA\Programs\CoolerScreen\CoolerScreen.exe"
  Delete "$LOCALAPPDATA\Programs\CoolerScreen\CoolerScreen-new.exe"
  DeleteRegValue HKCU "${RUNKEY}" "CoolerScreen"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "${UN}" "DisplayName" "openCP3"
  WriteRegStr HKCU "${UN}" "DisplayVersion" "${VER}"
  WriteRegStr HKCU "${UN}" "Publisher" "openCP3"
  WriteRegStr HKCU "${UN}" "DisplayIcon" "$INSTDIR\openCP3.exe"
  WriteRegStr HKCU "${UN}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UN}" "NoModify" 1
  WriteRegDWORD HKCU "${UN}" "NoRepair" 1
  ClearErrors
  ${GetOptions} $R0 "/desktop" $R1
  IfErrors +2
    CreateShortcut "$DESKTOP\openCP3.lnk" "$INSTDIR\openCP3.exe"
  ; updates run with /S: put the app straight back. With /window, the setup window does that.
  ClearErrors
  ${GetOptions} $R0 "/window" $R1
  IfErrors 0 +3
  IfSilent 0 +2
    Exec '"$INSTDIR\openCP3.exe" --autostart'
SectionEnd

Section Uninstall
  nsExec::Exec 'taskkill /IM openCP3.exe /F'
  Sleep 800
  Delete "$INSTDIR\openCP3.exe"
  Delete "$INSTDIR\openCP3-old*.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\openCP3.lnk"
  Delete "$DESKTOP\openCP3.lnk"
  DeleteRegValue HKCU "${RUNKEY}" "openCP3"
  DeleteRegKey HKCU "${UN}"
  MessageBox MB_YESNO|MB_ICONQUESTION "Also delete your layouts and pictures?" /SD IDNO IDNO keep
  RMDir /r "$LOCALAPPDATA\openCP3"
  keep:
SectionEnd
