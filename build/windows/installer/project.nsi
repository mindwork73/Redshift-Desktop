Unicode true

; Updates run this installer as SYSTEM; NSIS before 3.11 lets a local user
; hijack its temp folder then (CVE-2025-43715).
!if ${NSIS_PACKEDVERSION} < 0x0300B000
    !error "NSIS 3.11 or newer is required"
!endif

!include "wails_tools.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"
VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

ManifestDPIAware true

!include "MUI.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "Запустить RedShift"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Russian"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-Setup-${INFO_PRODUCTVERSION}.exe"
InstallDir "$PROGRAMFILES64\${INFO_PRODUCTNAME}"
InstallDirRegKey HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}" "InstallDir"
ShowInstDetails nevershow
ShowUninstDetails nevershow

; Stop the RedShift service (it runs RedShift.exe as SYSTEM and would be
; restarted by its recovery settings if it were simply killed).
!macro stopService
    nsExec::Exec 'sc stop RedShift'
    StrCpy $R2 0
    ${Do}
        ; 0 = service is stopped; 1 = still running; anything else (1060:
        ; not installed) means there is nothing to wait for
        nsExec::Exec 'cmd /c sc query RedShift | find "STOPPED" >nul'
        Pop $R3
        ${If} $R3 == 0
            ${Break}
        ${EndIf}
        nsExec::Exec 'sc query RedShift'
        Pop $R4
        ${If} $R4 != 0
            ${Break}
        ${EndIf}
        IntOp $R2 $R2 + 1
        ${If} $R2 >= 40
            ${Break}
        ${EndIf}
        Sleep 500
    ${Loop}
!macroend

!macro closeRunningApp
    nsExec::Exec 'taskkill /IM "${PRODUCT_EXECUTABLE}"'
    Sleep 1500
    nsExec::Exec 'taskkill /F /IM "${PRODUCT_EXECUTABLE}"'
    Sleep 500
!macroend

; An old RedShift.exe may stay locked for a few seconds after it was killed
; (closing the TUN adapter delays process exit). Wait for it, and if it is
; still locked, move it aside: Windows allows renaming a running executable,
; so the new file can always be written.
!macro freeExecutable
    ${If} ${FileExists} "$INSTDIR\${PRODUCT_EXECUTABLE}"
        StrCpy $R1 0
        ${Do}
            ClearErrors
            FileOpen $R0 "$INSTDIR\${PRODUCT_EXECUTABLE}" a
            ${IfNot} ${Errors}
                FileClose $R0
                ${Break}
            ${EndIf}
            IntOp $R1 $R1 + 1
            ${If} $R1 >= 30
                ${Break}
            ${EndIf}
            ${If} $SvcUpdate == "1"
                ${Break} ; the window keeps running; rename below
            ${EndIf}
            nsExec::Exec 'taskkill /F /IM "${PRODUCT_EXECUTABLE}"'
            Sleep 500
        ${Loop}
        Delete "$INSTDIR\${PRODUCT_EXECUTABLE}.old"
        ClearErrors
        FileOpen $R0 "$INSTDIR\${PRODUCT_EXECUTABLE}" a
        ${If} ${Errors}
            Rename "$INSTDIR\${PRODUCT_EXECUTABLE}" "$INSTDIR\${PRODUCT_EXECUTABLE}.old"
        ${Else}
            FileClose $R0
        ${EndIf}
    ${EndIf}
!macroend

Var SvcUpdate



Function .onInit
    !insertmacro wails.checkArchitecture
    SetRegView 64
FunctionEnd

Function un.onInit
    SetRegView 64
FunctionEnd

Section
    !insertmacro wails.setShellContext
    ${GetParameters} $0
    StrCpy $SvcUpdate "0"
    ClearErrors
    ${GetOptions} $0 "/svcupdate" $1
    ${IfNot} ${Errors}
        StrCpy $SvcUpdate "1"
    ${EndIf}
    !insertmacro stopService
    ; An update started by the service leaves the window running: it
    ; restarts itself into the new version once the service is back.
    ${If} $SvcUpdate != "1"
        !insertmacro closeRunningApp
    ${EndIf}
    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR
    !insertmacro freeExecutable
    !insertmacro wails.files
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}.old"

    ; Leftovers of the old Kotlin prototype installed into the same folder
    ${If} ${FileExists} "$INSTDIR\app\RedShift.cfg"
        RMDir /r "$INSTDIR\app"
    ${EndIf}
    ${If} ${FileExists} "$INSTDIR\runtime\release"
        RMDir /r "$INSTDIR\runtime"
    ${EndIf}

    ; 0.1.14 started RedShift at logon with a scheduled task; the window no
    ; longer needs elevation, so autostart is a Run entry now.
    nsExec::Exec 'schtasks /Delete /TN "RedShift" /F'
    nsExec::Exec '"$INSTDIR\${PRODUCT_EXECUTABLE}" --install-service'

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    ${IfNot} ${Silent}
        CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    ${EndIf}

    WriteRegStr HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}" "InstallDir" "$INSTDIR"
    WriteRegStr HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}" "Version" "${INFO_PRODUCTVERSION}"
    !insertmacro wails.writeUninstaller

    ${If} ${Silent}
    ${AndIf} $SvcUpdate != "1"
        ${GetParameters} $0
        ClearErrors
        ${GetOptions} $0 "/norun" $1
        ${If} ${Errors}
            Exec '"$INSTDIR\${PRODUCT_EXECUTABLE}" --updated'
        ${EndIf}
    ${EndIf}
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext
    !insertmacro stopService
    !insertmacro closeRunningApp

    nsExec::Exec '"$INSTDIR\${PRODUCT_EXECUTABLE}" --uninstall-service'
    nsExec::Exec 'schtasks /Delete /TN "RedShift" /F'
    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"
    DeleteRegKey HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}"

    !insertmacro wails.deleteUninstaller
SectionEnd
