package app

import (
	"encoding/binary"
	"errors"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

func addressInUse(err error) bool {
	return errors.Is(err, windows.WSAEADDRINUSE) || errors.Is(err, syscall.EADDRINUSE)
}

const (
	tcpTableOwnerPIDListener = 3 // TCP_TABLE_OWNER_PID_LISTENER
	addressFamilyIPv4        = 2
	addressFamilyIPv6        = 23
)

// portHolderOf reads the system's table of listening sockets with their
// processes (GetExtendedTcpTable) and names the process by its program file.
func portHolderOf(port int) portHolder {
	for _, family := range []uint32{addressFamilyIPv4, addressFamilyIPv6} {
		if pid := listenerPID(family, port); pid > 0 {
			return portHolder{PID: int(pid), Program: processProgram(pid)}
		}
	}
	return portHolder{}
}

func listenerPID(family uint32, port int) uint32 {
	size := uint32(0)
	_, _, _ = procGetExtendedTCPTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, uintptr(family), tcpTableOwnerPIDListener, 0)
	if size == 0 {
		return 0
	}
	table := make([]byte, size)
	result, _, _ := procGetExtendedTCPTable.Call(uintptr(unsafe.Pointer(&table[0])), uintptr(unsafe.Pointer(&size)), 0,
		uintptr(family), tcpTableOwnerPIDListener, 0)
	if result != 0 || len(table) < 4 {
		return 0
	}
	// MIB_TCPTABLE_OWNER_PID: a count, then rows of state, local address,
	// local port, remote address, remote port and pid (IPv4: six DWORDs;
	// IPv6: a 16-byte local address and its scope, the port, the remote
	// address, scope and port, state and pid).
	count := binary.LittleEndian.Uint32(table)
	rowSize, portAt, pidAt := 24, 8, 20
	if family == addressFamilyIPv6 {
		rowSize, portAt, pidAt = 56, 20, 52
	}
	for row := 0; row < int(count); row++ {
		at := 4 + row*rowSize
		if at+rowSize > len(table) {
			break
		}
		local := binary.LittleEndian.Uint32(table[at+portAt:])
		// The port is in network order in the low 16 bits.
		if int(local&0xff)<<8|int(local>>8&0xff) == port {
			return binary.LittleEndian.Uint32(table[at+pidAt:])
		}
	}
	return 0
}

func processProgram(pid uint32) string {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(process)
	name := make([]uint16, windows.MAX_PATH)
	size := uint32(len(name))
	if err := windows.QueryFullProcessImageName(process, 0, &name[0], &size); err != nil {
		return ""
	}
	return filepath.Base(windows.UTF16ToString(name[:size]))
}
