package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The window runs without administrator rights (the core lives in the
// RedShift service), so a plain per-user Run entry starts it at logon
// without a UAC prompt. 0.1.14 used a scheduled task; it is removed here.
const (
	runKey          = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue        = "RedShift"
	legacyLogonTask = "RedShift"
)

func autoStartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func setAutoStart(on bool) error {
	removeLegacyLogonTask()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runValue); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	return k.SetStringValue(runValue, `"`+selfPath()+`" --autostart`)
}

// removeAutoStartAllUsers drops the Run entry of every loaded user profile:
// the uninstaller may be elevated as a different user than the window's.
func removeAutoStartAllUsers() {
	sids, err := registry.USERS.ReadSubKeyNames(-1)
	if err != nil {
		return
	}
	for _, sid := range sids {
		k, err := registry.OpenKey(registry.USERS, sid+`\`+runKey, registry.SET_VALUE)
		if err != nil {
			continue
		}
		_ = k.DeleteValue(runValue)
		k.Close()
	}
}

func removeLegacyLogonTask() {
	cmd := exec.Command("schtasks", "/Delete", "/TN", legacyLogonTask, "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	_ = cmd.Run()
}
