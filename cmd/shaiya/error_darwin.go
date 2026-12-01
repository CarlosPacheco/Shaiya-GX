package main

import "os/exec"

func showStartupError(message string) {
	_ = exec.Command("/usr/bin/osascript", "-e", `on run argv
display alert "Shaiya GX" message (item 1 of argv) as critical
end run`, "--", message).Run()
}
