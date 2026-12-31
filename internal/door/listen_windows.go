package door

import (
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

var tcpTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

// mineListens says whether the program that answers on 127.0.0.1 at this port
// runs in the same Windows account as this one. Another account's program is
// never shown the key, whatever it says it is.
func mineListens(port int) bool {
	pid := listener(port)
	if pid == 0 {
		return false
	}
	theirs, err := userOf(pid)
	if err != nil {
		return false // another account's program can't be looked at
	}
	own, err := windows.GetCurrentProcessToken().GetTokenUser()
	return err == nil && theirs.Equals(own.User.Sid)
}

// listener is the number of the program listening on 127.0.0.1 at port, 0 for
// none. One that listens on that address itself comes before one that listens
// on every address, as it does when a connection arrives.
func listener(port int) uint32 {
	const (
		ipv4          = 2 // AF_INET
		listenersOnly = 3 // TCP_TABLE_OWNER_PID_LISTENER
		rowSize       = 24
	)
	size := uint32(16 << 10)
	for range 5 {
		buf := make([]byte, size)
		code, _, _ := tcpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, ipv4, listenersOnly, 0)
		if code == uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
			size += 4 << 10
			continue
		}
		if code != 0 || len(buf) < 4 {
			return 0
		}
		// Each row: state, address, port (in network order), the other side's address and port, program.
		var any uint32
		for i := range int(binary.LittleEndian.Uint32(buf)) {
			row := buf[4+i*rowSize:]
			if len(row) < rowSize {
				break
			}
			if int(binary.BigEndian.Uint16(row[8:])) != port {
				continue
			}
			pid := binary.LittleEndian.Uint32(row[20:])
			switch [4]byte(row[4:8]) {
			case [4]byte{127, 0, 0, 1}:
				return pid
			case [4]byte{}:
				any = pid
			}
		}
		return any
	}
	return 0
}

func userOf(pid uint32) (*windows.SID, error) {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(p)
	var t windows.Token
	if err := windows.OpenProcessToken(p, windows.TOKEN_QUERY, &t); err != nil {
		return nil, err
	}
	defer t.Close()
	u, err := t.GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid, nil
}
