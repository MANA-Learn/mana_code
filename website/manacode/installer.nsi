; MANA Code Windows Beta installer. Original installer script, no app changes.
; Compile with NSIS 3.13, /DPAYLOAD=<verified complete app directory>
; and /DOUTPUT=<absolute output EXE path>.
Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
!ifndef PAYLOAD
  !error "PAYLOAD must point to the verified complete Windows distribution"
!endif
!ifndef OUTPUT
  !error "OUTPUT must name the output executable"
!endif
Name "MANA Code 0.42 Beta"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\MANA Code Beta"
RequestExecutionLevel user
SetCompressor zlib
BrandingText "MANA Code | Windows x64 Beta"
VIProductVersion "0.42.0.1"
VIAddVersionKey "ProductName" "MANA Code Beta Setup"
VIAddVersionKey "FileDescription" "MANA Code Windows x64 Beta Installer"
VIAddVersionKey "FileVersion" "0.42.0.1"
VIAddVersionKey "LegalCopyright" "MANA Code contributors"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "MANA Code 0.42 Beta"
!define MUI_WELCOMEPAGE_TEXT "A lightweight native workspace for coding agents.$\r$\n$\r$\nThis is an unsigned Beta build. Save your work and close all MANA Code windows before installing.$\r$\n$\r$\nGit, SSH and agent CLIs are installed separately."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\MANA.exe"
!define MUI_FINISHPAGE_RUN_NOTCHECKED
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "Japanese"
Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "MANA Code requires 64-bit Windows."
    Abort
  ${EndIf}
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd
Section "MANA Code"
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  File /r "${PAYLOAD}\*.*"
  File /oname=NSIS-LICENSE.txt "${NSISDIR}\COPYING"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateDirectory "$SMPROGRAMS\MANA Code Beta"
  CreateShortcut "$SMPROGRAMS\MANA Code Beta\MANA Code.lnk" "$INSTDIR\MANA.exe"
  CreateShortcut "$SMPROGRAMS\MANA Code Beta\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "DisplayName" "MANA Code Beta"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "DisplayVersion" "0.42.0-beta.1"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "UninstallString" '$\"$INSTDIR\Uninstall.exe$\"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "DisplayIcon" "$INSTDIR\MANA.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "URLInfoAbout" "https://www.manatech.ai/manacode/"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta" "NoRepair" 1
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  ; Delete only files shipped by this installer; never recursively erase user folders.
  !include "uninstall-files.nsh"
  Delete "$INSTDIR\NSIS-LICENSE.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\MANA Code Beta\MANA Code.lnk"
  Delete "$SMPROGRAMS\MANA Code Beta\Uninstall.lnk"
  RMDir "$SMPROGRAMS\MANA Code Beta"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MANACodeBeta"
SectionEnd
