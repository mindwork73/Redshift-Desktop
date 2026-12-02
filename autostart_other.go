//go:build !windows

package main

func autoStartEnabled() bool     { return false }
func setAutoStart(on bool) error { return nil }
