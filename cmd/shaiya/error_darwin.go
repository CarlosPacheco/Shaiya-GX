package main

import (
	"os/exec"
	"strconv"
)

func showStartupError(message string) {
	script := "display dialog " + strconv.Quote(message) + " with title \"Shaiya GX\" buttons {\"OK\"} default button \"OK\" with icon stop"
	_ = exec.Command("osascript", "-e", script).Run()
}
