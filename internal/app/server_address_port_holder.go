package app

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
)

// Leafen never takes a port another program already listens on: the
// administrator's own proxy (Caddy, nginx, a NAS's web station) or anything
// else holding 443 goes on as it was, and the server says which program holds
// it — on the remote access screen and to an agent — rather than failing
// unexplained. Each platform names the holder its own way
// (server_address_port_holder_*.go); a program the server may not look into
// (another user's) is "another program".

// portHolder is the program listening on a TCP port of this computer.
type portHolder struct {
	PID     int
	Program string
}

// known is the holder's name and pid, "" when neither could be read.
func (holder portHolder) known() string {
	if holder.Program == "" && holder.PID == 0 {
		return ""
	}
	return holder.String()
}

func (holder portHolder) String() string {
	switch {
	case holder.Program != "" && holder.PID > 0:
		return fmt.Sprintf("%s (pid %d)", holder.Program, holder.PID)
	case holder.Program != "":
		return holder.Program
	case holder.PID > 0:
		return fmt.Sprintf("the program with pid %d", holder.PID)
	}
	return "another program"
}

// errPortTaken is a port another program listens on, which the server
// didn't take.
type errPortTaken struct {
	Port int
	// Holder names the program, "another program" when it can't be read;
	// Program is "" then.
	Holder, Program string
}

func (err *errPortTaken) Error() string {
	return fmt.Sprintf("port %d on this computer is in use by %s, so Leafen didn't take it: stop that program, or keep it "+
		"and let it hand the address on to this server (the address without a certificate, served by your own proxy)", err.Port, err.Holder)
}

// portTakenElsewhere tries the port on every interface and lets it go: nil
// when the server could take it or holds it already, errPortTaken when
// another program does, and why it can't otherwise (a port that needs
// administrator rights here).
func portTakenElsewhere(port int) error {
	listener, err := net.Listen("tcp", net.JoinHostPort("", strconv.Itoa(port)))
	if err == nil {
		return listener.Close()
	}
	if !addressInUse(err) {
		return fmt.Errorf("port %d couldn't be taken on this computer: %w", port, err)
	}
	holder := portHolderOf(port)
	if holder.PID == os.Getpid() {
		return nil
	}
	return &errPortTaken{Port: port, Holder: holder.String(), Program: holder.known()}
}

// portTakenOf is the port and holder a failure names, if it is one.
func portTakenOf(err error) (*errPortTaken, bool) {
	var taken *errPortTaken
	return taken, errors.As(err, &taken)
}
