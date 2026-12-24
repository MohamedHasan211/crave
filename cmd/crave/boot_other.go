//go:build !windows

package main

func setDPIAware() {}

func screenInfo() string { return "n/a" }

func windowSize() (int, int) { return 1120, 780 }
