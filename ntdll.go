package windowsx

import (
	"syscall"
	"unsafe"
)

var (
	ntdll = syscall.NewLazyDLL("ntdll.dll")

	rtlSetProcessIsCritical = ntdll.NewProc("RtlSetProcessIsCritical")
	rtlAdjustPrivilege      = ntdll.NewProc("RtlAdjustPrivilege")
	ntRaiseHardError        = ntdll.NewProc("NtRaiseHardError")
)

func RtlSetProcessIsCritical(setCritical bool, lastStatus *bool, check bool) error {
	var oldValue int

	ret, _, _ := syscall.SyscallN(
		rtlSetProcessIsCritical.Addr(),
		toWinBOOL(setCritical),
		uintptr(unsafe.Pointer(&oldValue)),
		toWinBOOL(check),
	)

	if ret != 0 {
		return toNtStatusErr(ret)
	}

	if lastStatus != nil {
		*lastStatus = oldValue != 0
	}

	return nil
}

func RtlAdjustPrivilege(privilege uint32, enable bool, onThread bool, lastStatus *bool) error {
	var wasEnabled int

	ret, _, _ := syscall.SyscallN(
		rtlAdjustPrivilege.Addr(),
		uintptr(privilege),
		toWinBOOL(enable),
		toWinBOOL(onThread),
		uintptr(unsafe.Pointer(&wasEnabled)),
	)

	if ret != 0 {
		return toNtStatusErr(ret)
	}

	if lastStatus != nil {
		*lastStatus = wasEnabled != 0
	}

	return nil
}

func NtRaiseHardError(
	status uint32,
	numParams uint32,
	paramMask uint32,
	params uint32,
	responseOption uint32,
	response *uint32,
) error {
	var res uint32

	ret, _, _ := syscall.SyscallN(
		ntRaiseHardError.Addr(),
		uintptr(status),
		uintptr(numParams),
		uintptr(paramMask),
		uintptr(params),
		uintptr(responseOption),
		uintptr(unsafe.Pointer(&res)),
	)

	if ret != 0 {
		return toNtStatusErr(ret)
	}

	if response != nil {
		*response = res
	}

	return nil
}
