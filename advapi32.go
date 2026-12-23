package windowsx

import (
	"syscall"
	"unsafe"
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	lookupPrivilegeNameW = advapi32.NewProc("LookupPrivilegeNameW")
)

func LookupPrivilegeName(systemName *uint16, luid *Luid) (string, error) {
	var buffer [256]uint16
	bufferLen := uint32(len(buffer))

	ret, _, err := syscall.SyscallN(
		lookupPrivilegeNameW.Addr(),
		uintptr(unsafe.Pointer(systemName)),
		uintptr(unsafe.Pointer(luid)),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&bufferLen)),
	)
	if ret == 0 {
		return "", err
	}

	return syscall.UTF16ToString(buffer[:bufferLen]), nil
}
