Unicode true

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

Function .onInit
    !insertmacro wails.checkArchitecture
    SetRegView 64
FunctionEnd

Function un.onInit
    SetRegView 64
FunctionEnd

Section
    !insertmacro wails.setShellContext
    !insertmacro closeRunningApp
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

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    ${IfNot} ${Silent}
        CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    ${EndIf}

    WriteRegStr HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}" "InstallDir" "$INSTDIR"
    WriteRegStr HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}" "Version" "${INFO_PRODUCTVERSION}"
    !insertmacro wails.writeUninstaller

    ${If} ${Silent}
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
    !insertmacro closeRunningApp

    nsExec::Exec 'schtasks /Delete /TN "RedShift" /F'
    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"
    DeleteRegKey HKLM "Software\${INFO_COMPANYNAME}\${INFO_PRODUCTNAME}"

    !insertmacro wails.deleteUninstaller
SectionEnd
