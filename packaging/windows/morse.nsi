; The setup program for Windows. make setup builds it and passes OUT, EXE, ARCH,
; ICON, LICENSE, LICENSES, VERSION and VERSION4. It installs for the current
; user, over any version that is there, and leaves %AppData%\morse alone.
Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include MUI2.nsh
!include x64.nsh
!include FileFunc.nsh
!include LogicLib.nsh
!include StrFunc.nsh
${Using:StrFunc} StrStr
${Using:StrFunc} UnStrRep

!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Morse"

Name "Morse"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\Morse"
InstallDirRegKey HKCU "${KEY}" "InstallLocation"

VIProductVersion "${VERSION4}"
VIAddVersionKey ProductName "Morse"
VIAddVersionKey FileDescription "Morse setup"
VIAddVersionKey FileVersion "${VERSION}"
VIAddVersionKey LegalCopyright "MIT License"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION Launch
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; WaitForExit asks the learner to quit a running morse, whose file Windows
; locks. A silent run stops with exit code 2.
!macro WaitForExit un
Function ${un}WaitForExit
  retry:
  IfFileExists "$INSTDIR\morse.exe" 0 free
  ClearErrors
  FileOpen $0 "$INSTDIR\morse.exe" a
  IfErrors 0 close
  IfSilent stop
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Morse is running. Quit it, then press Retry." IDRETRY retry
  stop:
  SetErrorLevel 2
  Abort
  close:
  FileClose $0
  free:
FunctionEnd
!macroend

; ReadPath puts the user's Path in $1, or sets $0 to "long" when it does not fit
; an NSIS string: writing a cut one back would lose the rest.
!macro ReadPath
  StrCpy $0 ""
  StrCpy $1 ""
  System::Call 'advapi32::RegOpenKeyExW(p 0x80000001, w "Environment", i 0, i 1, *p .r2) i.r3'
  ${If} $3 = 0
    System::Call 'advapi32::RegQueryValueExW(p r2, w "Path", p 0, p 0, p 0, *i 0 r4) i.r3'
    System::Call 'advapi32::RegCloseKey(p r2)'
    ${If} $3 = 0
      IntOp $4 $4 / 2
      ${If} $4 > 800
        StrCpy $0 "long"
      ${Else}
        ReadRegStr $1 HKCU "Environment" "Path"
      ${EndIf}
    ${EndIf}
  ${EndIf}
!macroend

; TellPrograms has the Start menu pass the new Path to what it opens.
!macro TellPrograms
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=2000
!macroend

!if ${ARCH} == arm64
Function .onInit
  ${IfNot} ${IsNativeARM64}
    MessageBox MB_ICONSTOP "This setup is for Windows on ARM. Download morse_setup_amd64.exe for this PC." /SD IDOK
    SetErrorLevel 2
    Abort
  ${EndIf}
FunctionEnd
!endif

Section
  Call WaitForExit
  SetOutPath "$INSTDIR"
  File "/oname=morse.exe" "${EXE}"
  File "${LICENSE}"
  RMDir /r "$INSTDIR\licenses"
  SetOutPath "$INSTDIR\licenses"
  File /r "${LICENSES}/*"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Morse.lnk" "$INSTDIR\morse.exe" "-hold"

  WriteRegStr HKCU "${KEY}" "DisplayName" "Morse"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\morse.exe"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${KEY}" "EstimatedSize" $0

  !insertmacro ReadPath
  ${If} $0 == ""
    ${StrStr} $2 ";$1;" ";$INSTDIR;"
    ${If} $2 == ""
      ${If} $1 != ""
        StrCpy $1 "$1;"
      ${EndIf}
      WriteRegExpandStr HKCU "Environment" "Path" "$1$INSTDIR"
      !insertmacro TellPrograms
    ${EndIf}
  ${EndIf}
SectionEnd

Section Uninstall
  Call un.WaitForExit
  Delete "$INSTDIR\morse.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\uninstall.exe"
  RMDir /r "$INSTDIR\licenses"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Morse.lnk"

  !insertmacro ReadPath
  ${If} $0 == ""
    ${UnStrRep} $2 ";$1;" ";$INSTDIR;" ";"
    StrCpy $2 $2 -1 1
    ${If} $2 != $1
      ${If} $2 == ""
        DeleteRegValue HKCU "Environment" "Path"
      ${Else}
        WriteRegExpandStr HKCU "Environment" "Path" "$2"
      ${EndIf}
      !insertmacro TellPrograms
    ${EndIf}
  ${EndIf}
  DeleteRegKey HKCU "${KEY}"
SectionEnd

Function Launch
  ExecShell "" "$SMPROGRAMS\Morse.lnk"
FunctionEnd

!insertmacro WaitForExit ""
!insertmacro WaitForExit "un."
