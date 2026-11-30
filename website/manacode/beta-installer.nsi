; Copyright (c) 2026 MANA-Learn contributors
; SPDX-License-Identifier: MIT
; Prepared by prepare-beta-installer.py from a verified complete beta payload.
Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
!ifndef PAYLOAD
  !error "PAYLOAD is required"
!endif
!ifndef OUTPUT
  !error "OUTPUT is required"
!endif
!ifndef APP_VERSION
  !error "APP_VERSION is required"
!endif
!ifndef FILE_VERSION
  !error "FILE_VERSION is required"
!endif
!ifndef UNINSTALL_LIST
  !error "UNINSTALL_LIST is required"
!endif
!ifndef REG_ID
  !define REG_ID "MANACodeBeta-${APP_VERSION}"
!endif
!ifndef MENU_NAME
  !define MENU_NAME "MANA Code Beta ${APP_VERSION}"
!endif
Name "MANA Code ${APP_VERSION}"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\MANA Code Beta ${APP_VERSION}"
RequestExecutionLevel user
SetCompressor zlib
SetOverwrite off
VIProductVersion "${FILE_VERSION}"
VIAddVersionKey "ProductName" "MANA Code Beta Setup"
VIAddVersionKey "FileDescription" "MANA Code Windows x64 Beta Installer"
VIAddVersionKey "FileVersion" "${FILE_VERSION}"
VIAddVersionKey "LegalCopyright" "MANA Code contributors"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TEXT "Native coding workspace. This candidate is unsigned.$\r$\nSave and exit previous versions before installing.$\r$\nInstallation requires a new empty directory. Existing state and worktrees are not migrated or removed."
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
    SetErrorLevel 2
    Abort
  ${EndIf}
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd
Function RequireEmptyDirectory
  FindFirst $0 $1 "$INSTDIR\*"
  IfErrors done
  loop:
    StrCmp $1 "" close
    StrCmp $1 "." next
    StrCmp $1 ".." next
    FindClose $0
    MessageBox MB_ICONSTOP "Choose a new empty folder. Existing files will not be overwritten."
    SetErrorLevel 2
    Abort
  next:
    FindNext $0 $1
    IfErrors close
    Goto loop
  close:
    FindClose $0
  done:
FunctionEnd
Section "MANA Code"
  Call RequireEmptyDirectory
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  File /r "${PAYLOAD}\*.*"
  File /oname=NSIS-LICENSE.txt "${NSISDIR}\COPYING"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateDirectory "$SMPROGRAMS\${MENU_NAME}"
  CreateShortcut "$SMPROGRAMS\${MENU_NAME}\MANA Code.lnk" "$INSTDIR\MANA.exe"
  CreateShortcut "$SMPROGRAMS\${MENU_NAME}\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "DisplayName" "MANA Code ${APP_VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "UninstallString" '$\"$INSTDIR\Uninstall.exe$\"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "DisplayIcon" "$INSTDIR\MANA.exe"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}" "NoRepair" 1
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  ; Refuse a locked executable before removing the rest of the payload or registration.
  IfFileExists "$INSTDIR\MANA.exe" 0 executable_removed
  ClearErrors
  Delete "$INSTDIR\MANA.exe"
  IfErrors 0 executable_removed
  MessageBox MB_ICONSTOP "Close MANA Code and retry. The executable could not be removed."
  SetErrorLevel 2
  Abort
  executable_removed:
  !include "${UNINSTALL_LIST}"
  Delete "$INSTDIR\NSIS-LICENSE.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${MENU_NAME}\MANA Code.lnk"
  Delete "$SMPROGRAMS\${MENU_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${MENU_NAME}"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${REG_ID}"
SectionEnd
