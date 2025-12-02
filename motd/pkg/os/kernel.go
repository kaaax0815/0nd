package os

import (
	"bufio"
	"bytes"
	"log"
	"os/exec"
	"strings"
)

func NeedsNewKernel() bool {
	uname := NewUname()
	lastKernel := getLastKernel()

	if lastKernel == "" {
		log.Println("[WARN] Failed to get latest kernel")
		return false
	}

	return uname.KernelRelease != lastKernel
}

func getLastKernel() string {
	cmd := exec.Command("/usr/bin/rpm", "-q", "--last", "kernel")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	if scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) > 0 {
			name := fields[0]
			version := strings.TrimPrefix(name, "kernel-")
			return version
		}
	}
	return ""
}
