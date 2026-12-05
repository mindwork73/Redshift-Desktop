Copy of github.com/energye/systray v1.0.3 (Apache-2.0, see LICENSE) with one
addition: `EnsureIcon()` in systray_windows.go (re-adds the tray icon if the
shell lost it — app started at logon before the taskbar was ready).
Wired in via `replace` in the main go.mod. Example and icon folders removed.
