; The Windows installer for Job Hunt. Built by .github/workflows/release.yml:
;
;   makensis /DVERSION=26.11.22 /DEXE=..\dist\JobHunt3.exe /DOUT=..\dist\JobHunt3-Setup.exe installer\jobhunt.nsi
;
; It installs for the person's own Windows account, so it never asks for an
; administrator. Their data lives elsewhere and is never touched here.

Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef EXE
  !define EXE "..\dist\JobHunt3.exe"
!endif
!ifndef OUT
  !define OUT "..\dist\JobHunt3-Setup.exe"
!endif
!ifndef EXT
  !define EXT "..\extension"
!endif

!ifndef CONNECTOR
  !define CONNECTOR "..\dist\JobHuntConnector.exe"
!endif

!define NAME "Job Hunt"
; Before 26.11.52 this was "Job Hunt 3"; its install folder, program file and
; registry names keep the 3 so that updates and the person's data carry on.
!define OLDNAME "Job Hunt 3"
!define PROGRAM "JobHunt3.exe"
!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\JobHunt3"
!define RUNKEY "Software\Microsoft\Windows\CurrentVersion\Run"

Name "${NAME}"
OutFile "${OUT}"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Job Hunt 3"
InstallDirRegKey HKCU "${UNKEY}" "InstallLocation"
SetCompressor /SOLID lzma
ShowInstDetails nevershow
ShowUninstDetails nevershow
BrandingText "Job Hunt ${VERSION}"

VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "${NAME}"
VIAddVersionKey "FileDescription" "Job Hunt installer"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" ""

!define MUI_ICON "jobhunt.ico"
!define MUI_UNICON "jobhunt.ico"
!define MUI_ABORTWARNING
!define MUI_COMPONENTSPAGE_NODESC
!define MUI_COMPONENTSPAGE_TEXT_TOP "You need your own paid Claude plan to use Job Hunt. Your data is kept on this computer, but Claude is sent your CV and the postings, because it does the reading and writing."
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PROGRAM}"
!define MUI_FINISHPAGE_RUN_TEXT "Open Job Hunt"
!define MUI_FINISHPAGE_LINK "What Job Hunt sends, and where"
!define MUI_FINISHPAGE_LINK_LOCATION "https://github.com/hisXLNC/job-hunt-agent/blob/redesign/PRIVACY.md"

!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; "/S /UPDATE" is how Job Hunt updates itself: quietly, keeping the person's
; choices about the desktop shortcut and starting with Windows, and starting
; Job Hunt again afterwards.
Var Updating
Function .onInit
  StrCpy $Updating 0
  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/UPDATE" $R1
  ${IfNot} ${Errors}
    StrCpy $Updating 1
  ${EndIf}
  ClearErrors
FunctionEnd
Function .onInstSuccess
  ${If} $Updating == 1
    Exec '"$INSTDIR\${PROGRAM}" -no-window'
  ${EndIf}
FunctionEnd

; Ask the Job Hunt that is running to stop, so its file can be replaced. It
; finishes what it is writing first. Only if it does not answer is it ended.
!macro StopRunning
  ${If} ${FileExists} "$INSTDIR\${PROGRAM}"
    nsExec::Exec '"$INSTDIR\${PROGRAM}" -quit'
    Pop $0
    nsExec::Exec 'taskkill /F /IM ${PROGRAM}'
    Pop $0
  ${EndIf}
  ClearErrors
!macroend

; The previous Job Hunt (the one before the rewrite) also called itself "Job
; Hunt". Its shortcuts and its entry in Windows' list of apps become "Job Hunt
; Classic", so the two can be told apart. Nothing of it is removed or changed
; otherwise. FROM is the name it has now: "Job Hunt" the first time this one
; takes that name, or "Job Hunt Old", which versions 26.11.52 to 26.12.59 gave
; it. Once it is renamed, "Job Hunt.lnk" is this program's own shortcut, so only
; shortcuts under the name found in the list of apps are touched.
!macro RenameShortcut DIR FROM
  ${If} ${FileExists} "${DIR}\${FROM}.lnk"
    Rename "${DIR}\${FROM}.lnk" "${DIR}\Job Hunt Classic.lnk"
  ${EndIf}
!macroend
!macro RenameTheOldOneFrom KEY FROM
  ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${KEY}" "DisplayName"
  ${If} $0 == "${FROM}"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${KEY}" "DisplayName" "Job Hunt Classic"
    !insertmacro RenameShortcut "$SMPROGRAMS" "${FROM}"
    !insertmacro RenameShortcut "$SMPROGRAMS\Job Hunt" "${FROM}"
    !insertmacro RenameShortcut "$DESKTOP" "${FROM}"
  ${EndIf}
  ClearErrors
!macroend
!macro RenameTheOldOne KEY
  !insertmacro RenameTheOldOneFrom "${KEY}" "Job Hunt"
  !insertmacro RenameTheOldOneFrom "${KEY}" "Job Hunt Old"
!macroend

Var HadDesktop
Section "Job Hunt" SecApp
  SectionIn RO
  !insertmacro StopRunning
  !insertmacro RenameTheOldOne "Job Hunt"
  !insertmacro RenameTheOldOne "net.jobhunt.desktop"
  ; Shortcuts made under the earlier name "Job Hunt 3" give way to the new name;
  ; a desktop shortcut the person kept is kept, under the new name.
  StrCpy $HadDesktop 0
  ${If} ${FileExists} "$DESKTOP\${OLDNAME}.lnk"
    StrCpy $HadDesktop 1
    Delete "$DESKTOP\${OLDNAME}.lnk"
  ${EndIf}
  Delete "$SMPROGRAMS\${OLDNAME}.lnk"
  SetOutPath "$INSTDIR"
  File "/oname=${PROGRAM}" "${EXE}"
  ; The small program the Claude app starts. While the Claude app has it open
  ; Windows won't replace it but will rename it: that one carries on under the
  ; other name until the Claude app closes, and the new one is there for the next start.
  Delete "$INSTDIR\JobHuntConnector.old"
  Rename "$INSTDIR\JobHuntConnector.exe" "$INSTDIR\JobHuntConnector.old"
  SetOverwrite try
  File "/oname=JobHuntConnector.exe" "${CONNECTOR}"
  SetOverwrite on
  Delete "$INSTDIR\JobHuntConnector.old"
  ClearErrors
  SetOutPath "$INSTDIR\extension"
  File /r /x *.go /x testpages "${EXT}\*.*"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortCut "$SMPROGRAMS\${NAME}.lnk" "$INSTDIR\${PROGRAM}"

  WriteRegStr HKCU "${UNKEY}" "DisplayName" "${NAME}"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\${PROGRAM}"
  WriteRegStr HKCU "${UNKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNKEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNKEY}" "NoRepair" 1
  WriteRegDWORD HKCU "${UNKEY}" "EstimatedSize" 21000
  ; A click on one of Job Hunt's notifications comes back to Job Hunt, not to a browser.
  WriteRegStr HKCU "Software\Classes\jobhunt3" "" "URL:Job Hunt"
  WriteRegStr HKCU "Software\Classes\jobhunt3" "URL Protocol" ""
  WriteRegStr HKCU "Software\Classes\jobhunt3\shell\open\command" "" '"$INSTDIR\${PROGRAM}" "%1"'
SectionEnd

Section "Shortcut on the desktop" SecDesktop
  ${If} $Updating != 1
  ${OrIf} $HadDesktop == 1
    CreateShortCut "$DESKTOP\${NAME}.lnk" "$INSTDIR\${PROGRAM}"
  ${EndIf}
SectionEnd

; Being early to new postings needs Job Hunt running. This starts it quietly,
; with no window, when the person signs in to Windows.
Section "Keep searching: start with Windows" SecStart
  ${If} $Updating != 1
    WriteRegStr HKCU "${RUNKEY}" "JobHunt3" '"$INSTDIR\${PROGRAM}" -no-window'
  ${EndIf}
SectionEnd

Section "Uninstall"
  !insertmacro StopRunning
  ; Take this Job Hunt out of the Claude app's settings, if it is there.
  nsExec::Exec '"$INSTDIR\JobHuntConnector.exe" -remove'
  Pop $0
  nsExec::Exec 'taskkill /F /IM JobHuntConnector.exe'
  Pop $0
  Sleep 300
  ; The person's data stays unless they say so. A quiet removal never asks and never deletes it.
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Delete your Job Hunt data as well?$\r$\n$\r$\nYes removes your CVs, roles, messages and the saved copies for good. The CVs and letters in Documents stay.$\r$\n$\r$\nNo keeps everything, in case you install Job Hunt again." /SD IDNO IDNO keepdata
  nsExec::Exec '"$INSTDIR\${PROGRAM}" -forget'
  Pop $0
  keepdata:
  Delete "$INSTDIR\JobHuntConnector.exe"
  Delete "$INSTDIR\JobHuntConnector.old"
  Delete "$INSTDIR\${PROGRAM}"
  RMDir /r "$INSTDIR\extension"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${NAME}.lnk"
  Delete "$DESKTOP\${NAME}.lnk"
  Delete "$SMPROGRAMS\${OLDNAME}.lnk"
  Delete "$DESKTOP\${OLDNAME}.lnk"
  DeleteRegValue HKCU "${RUNKEY}" "JobHunt3"
  DeleteRegKey HKCU "${UNKEY}"
  DeleteRegKey HKCU "Software\Classes\jobhunt3"
  ; The person's roles, CVs and settings are in %APPDATA%\Job Hunt 3 (see the question above).
SectionEnd
