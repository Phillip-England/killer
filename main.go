package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: killer <port>\n")
		os.Exit(1)
	}
	port := os.Args[1]

	pids, err := findPIDs(port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding processes on port %s: %s\n", port, err)
		os.Exit(1)
	}
	if len(pids) == 0 {
		fmt.Printf("no processes found on port %s\n", port)
		return
	}

	for _, pid := range pids {
		if err := killPID(pid); err != nil {
			fmt.Fprintf(os.Stderr, "failed to kill pid %s: %s\n", pid, err)
		} else {
			fmt.Printf("killed pid %s on port %s\n", pid, port)
		}
	}
}

func findPIDs(port string) ([]string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("netstat", "-ano", "-p", "TCP")
	} else {
		cmd = exec.Command("lsof", "-ti", fmt.Sprintf(":%s", port))
	}

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		return nil, err
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return nil, nil
	}

	if runtime.GOOS == "windows" {
		return parseNetstat(output, port), nil
	}

	pids := strings.Split(output, "\n")
	seen := make(map[string]bool)
	var unique []string
	for _, pid := range pids {
		pid = strings.TrimSpace(pid)
		if pid != "" && !seen[pid] {
			seen[pid] = true
			unique = append(unique, pid)
		}
	}
	return unique, nil
}

func parseNetstat(output, port string) []string {
	seen := make(map[string]bool)
	var pids []string
	suffix := ":" + port
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		if strings.HasSuffix(fields[1], suffix) {
			pid := fields[len(fields)-1]
			if pid != "0" && !seen[pid] {
				seen[pid] = true
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

func killPID(pid string) error {
	if runtime.GOOS == "windows" {
		return exec.Command("taskkill", "/F", "/PID", pid).Run()
	}
	return exec.Command("kill", "-9", pid).Run()
}
