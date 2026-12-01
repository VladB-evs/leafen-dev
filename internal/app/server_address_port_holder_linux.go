package app

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func addressInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }

// portHolderOf finds the port's listening socket in /proc/net and the
// process holding it among those this user may look into; in a container
// only the container's own.
func portHolderOf(port int) portHolder {
	inodes := map[string]bool{}
	for _, table := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		file, err := os.Open(table)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			// local_address is HEXADDR:HEXPORT; state 0A is LISTEN.
			if len(fields) < 10 || fields[3] != "0A" {
				continue
			}
			colon := strings.LastIndexByte(fields[1], ':')
			if colon < 0 {
				continue
			}
			if local, err := strconv.ParseUint(fields[1][colon+1:], 16, 16); err == nil && int(local) == port {
				inodes["socket:["+fields[9]+"]"] = true
			}
		}
		_ = file.Close()
	}
	if len(inodes) == 0 {
		return portHolder{}
	}
	processes, _ := filepath.Glob("/proc/[0-9]*")
	for _, process := range processes {
		descriptors, err := os.ReadDir(filepath.Join(process, "fd"))
		if err != nil {
			continue
		}
		for _, descriptor := range descriptors {
			if target, err := os.Readlink(filepath.Join(process, "fd", descriptor.Name())); err == nil && inodes[target] {
				pid, _ := strconv.Atoi(filepath.Base(process))
				name, _ := os.ReadFile(filepath.Join(process, "comm"))
				return portHolder{PID: pid, Program: strings.TrimSpace(string(name))}
			}
		}
	}
	return portHolder{}
}
