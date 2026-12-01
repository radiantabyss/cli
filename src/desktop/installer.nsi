; The RA desktop apps' Windows installer (`ra build`, `ra release`), one-click in the spirit of
; electron-builder's: no pages to click through, a progress bar, then the app starts. It installs
; for the current user, without asking for admin rights, into %LOCALAPPDATA%\Programs\{NAME}.
;
; ra passes everything with /D: NAME, ID, VERSION, VI_VERSION, PUBLISHER, HOMEPAGE, COPYRIGHT,
; EXE, BINARY, ICON and OUTFILE, and when there are: SPLASH (assets/windows/installer-splash.bmp,
; shown while it starts), HOOKS (assets/windows/installer-hooks.nsh) and SIGN (a script that
; signs the uninstaller).
;
; Its options, as the apps' updater (and Tauri's) passes them:
;   /S         silent
;   /P         a progress bar only, which is all this installer ever shows
;   /UPDATE    an update: no splash, and the shortcuts the user removed stay removed
;   /R         start the app afterwards, with what follows /ARGS

Unicode true
ManifestDPIAware true
SetCompressor /SOLID lzma
RequestExecutionLevel user

!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"

Name "${NAME}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\${NAME}"
BrandingText "${NAME} ${VERSION}"
ShowInstDetails nevershow
ShowUninstDetails nevershow
AutoCloseWindow true

VIProductVersion "${VI_VERSION}"
VIAddVersionKey "ProductName" "${NAME}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "FileDescription" "${NAME} installer"
VIAddVersionKey "CompanyName" "${PUBLISHER}"
VIAddVersionKey "LegalCopyright" "${COPYRIGHT}"

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${ID}"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; The app's own steps, with Tauri's hook names: NSIS_HOOK_PREINSTALL, NSIS_HOOK_POSTINSTALL,
; NSIS_HOOK_PREUNINSTALL and NSIS_HOOK_POSTUNINSTALL.
!ifdef HOOKS
  !include "${HOOKS}"
!endif
!ifmacrondef NSIS_HOOK_PREINSTALL
  !macro NSIS_HOOK_PREINSTALL
  !macroend
!endif
!ifmacrondef NSIS_HOOK_POSTINSTALL
  !macro NSIS_HOOK_POSTINSTALL
  !macroend
!endif
!ifmacrondef NSIS_HOOK_PREUNINSTALL
  !macro NSIS_HOOK_PREUNINSTALL
  !macroend
!endif
!ifmacrondef NSIS_HOOK_POSTUNINSTALL
  !macro NSIS_HOOK_POSTUNINSTALL
  !macroend
!endif

; The uninstaller is written while this compiles, so it's signed here (`call`: cmd would strip
; the outer quotes of a command that starts with one).
!ifdef SIGN
  !uninstfinalize 'call "${SIGN}" "%1"'
!endif

Var Update

; The running app holds its exe: close it. An update's app is already on its way out.
!macro CloseApp
  nsExec::Exec '"$SYSDIR\taskkill.exe" /F /IM "${EXE}"'
  Pop $0
  ${If} $0 = 0
    Sleep 500
  ${EndIf}
!macroend

Function .onInit
  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/UPDATE" $R1
  ${IfNot} ${Errors}
    StrCpy $Update 1
  ${EndIf}

  !ifdef SPLASH
    ${If} $Update != 1
    ${AndIfNot} ${Silent}
      InitPluginsDir
      File "/oname=$PLUGINSDIR\splash.bmp" "${SPLASH}"
      advsplash::show 1500 300 300 -1 "$PLUGINSDIR\splash"
      Pop $0
    ${EndIf}
  !endif
FunctionEnd

Section
  !insertmacro CloseApp
  !insertmacro NSIS_HOOK_PREINSTALL

  SetOutPath "$INSTDIR"
  File "/oname=${EXE}" "${BINARY}"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ${If} $Update != 1
    CreateShortCut "$SMPROGRAMS\${NAME}.lnk" "$INSTDIR\${EXE}"
    CreateShortCut "$DESKTOP\${NAME}.lnk" "$INSTDIR\${EXE}"
  ${EndIf}

  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${NAME}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$\"$INSTDIR\${EXE}$\""
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "${PUBLISHER}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "URLInfoAbout" "${HOMEPAGE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" "$0"

  !insertmacro NSIS_HOOK_POSTINSTALL
SectionEnd

; Start the app: after a fresh install the user watched, or with /R (an update), with /ARGS.
Function .onInstSuccess
  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/R" $R1
  ${If} ${Errors}
    ${If} $Update == 1
    ${OrIf} ${Silent}
      Return
    ${EndIf}
  ${EndIf}

  ClearErrors
  ${GetOptions} $R0 "/ARGS" $R2
  ${If} ${Errors}
    StrCpy $R2 ""
  ${EndIf}

  Exec '"$INSTDIR\${EXE}" $R2'
FunctionEnd

Section "Uninstall"
  !insertmacro CloseApp
  !insertmacro NSIS_HOOK_PREUNINSTALL

  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${NAME}.lnk"
  Delete "$DESKTOP\${NAME}.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"

  ; "Open at system startup", as the apps register it (auto-launch, under the app's name)
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "${NAME}"

  !insertmacro NSIS_HOOK_POSTUNINSTALL
SectionEnd
