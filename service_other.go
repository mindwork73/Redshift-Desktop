//go:build !windows

package main

import "errors"

func serviceLogDir() string            { return "" }
func runService()                      {}
func installService() error            { return nil }
func uninstallService() error          { return nil }
func stopServiceForUpdate() error      { return nil }
func serviceAvailable() (engine, bool) { return nil, false }
func relaunchAfterExit(string)         {}

func startInstaller(path string) error { return startInstallerHook(path) }

// startInstallerHook lets tests observe the installer launch.
var startInstallerHook = func(string) error { return nil }

func relaunchElevated(string) error { return errors.New("not supported") }
