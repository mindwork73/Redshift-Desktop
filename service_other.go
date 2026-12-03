//go:build !windows

package main

import "errors"

func serviceLogDir() string            { return "" }
func runService()                      {}
func installService() error            { return nil }
func uninstallService() error          { return nil }
func serviceAvailable() (engine, bool) { return nil, false }
func relaunchAfterExit(string)         {}

func launchInstaller(string) error { return errors.New("not supported") }

func relaunchElevated(string) error { return errors.New("not supported") }
