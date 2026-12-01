package app

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func addressInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }

// portHolderOf asks lsof, which macOS ships, for the port's listener; it
// sees this user's programs only.
func portHolderOf(port int) portHolder {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fpc").Output()
	if err != nil {
		return portHolder{}
	}
	holder := portHolder{}
	for _, line := range strings.Split(string(output), "\n") {
		switch {
		case strings.HasPrefix(line, "p") && holder.PID == 0:
			holder.PID, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "c") && holder.Program == "":
			holder.Program = line[1:]
		}
	}
	return holder
}
