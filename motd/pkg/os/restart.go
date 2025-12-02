package os

import (
	"log"
	"os/exec"
	"strings"
)

func NeedsRestart() bool {
	cmd := exec.Command("/usr/bin/needs-restarting", "-r")
	err := cmd.Run()
	if err != nil && strings.Contains(err.Error(), "no such file") {
		log.Println("[WARN] needs-restarting not installed")
		return false
	}
	return err != nil
}
