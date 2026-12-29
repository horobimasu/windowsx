package windowsx

import (
	"syscall"
	"unsafe"
)

var (
	gdi32 = syscall.NewLazyDLL("gdi32.dll")

	createCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection       = gdi32.NewProc("CreateDIBSection")
	selectObject           = gdi32.NewProc("SelectObject")
	deleteObject           = gdi32.NewProc("DeleteObject")
	deleteDC               = gdi32.NewProc("DeleteDC")
	createSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	bitBlt                 = gdi32.NewProc("BitBlt")
	getDIBits              = gdi32.NewProc("GetDIBits")
	createCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
)

func CreateCompatibleDc(handle uintptr) (uintptr, error) {
	ret, _, err := syscall.SyscallN(createCompatibleDC.Addr(), handle)
	if ret == 0 {
		return 0, errnoErr(err)
	}

	return ret, nil
}

func CreateDibSection(
	handle uintptr,
	info *BitmapInfoHeader,
	usage uint32,
	bits *unsafe.Pointer,
	section uintptr,
	offset uint32,
) (uintptr, error) {
	ret, _, err := syscall.SyscallN(
		createDIBSection.Addr(),
		handle,
		uintptr(unsafe.Pointer(info)),
		uintptr(usage),
		uintptr(unsafe.Pointer(bits)),
		section,
		uintptr(offset),
	)

	if ret == 0 {
		return 0, errnoErr(err)
	}

	return ret, nil
}

func SelectObject(handle uintptr, object uintptr) (uintptr, error) {
	ret, _, err := syscall.SyscallN(selectObject.Addr(), handle, object)
	if ret == 0 || ret == ^uintptr(0) { // HGDI_ERROR
		return 0, errnoErr(err)
	}

	return ret, nil
}

func DeleteObject(handle uintptr) error {
	ret, _, err := syscall.SyscallN(deleteObject.Addr(), handle)
	if ret == 0 {
		return errnoErr(err)
	}

	return nil
}

func DeleteDc(handle uintptr) error {
	ret, _, err := syscall.SyscallN(deleteDC.Addr(), handle)
	if ret == 0 {
		return errnoErr(err)
	}

	return nil
}

func CreateSolidBrush(color uint32) (uintptr, error) {
	ret, _, err := syscall.SyscallN(createSolidBrush.Addr(), uintptr(color))
	if ret == 0 {
		return 0, errnoErr(err)
	}

	return ret, nil
}

func BitBlt(
	dstHandle uintptr,
	dstX int32,
	dstY int32,
	dstWidth int32,
	dstHeight int32,
	srcHandle uintptr,
	srcX int32,
	srcY int32,
	operationCode uint32,
) error {
	ret, _, err := syscall.SyscallN(
		bitBlt.Addr(),
		dstHandle,
		uintptr(dstX),
		uintptr(dstY),
		uintptr(dstWidth),
		uintptr(dstHeight),
		uintptr(srcHandle),
		uintptr(srcX),
		uintptr(srcY),
		uintptr(operationCode),
	)

	if ret == 0 {
		return errnoErr(err)
	}

	return nil
}

func GetDiBits(
	handle uintptr,
	bitmap uintptr,
	start uint32,
	lines uint32,
	bits *byte,
	bitmapInfo *BitmapInfo,
	usage uint32,
) int32 {
	ret, _, _ := syscall.SyscallN(
		getDIBits.Addr(),
		handle,
		bitmap,
		uintptr(start),
		uintptr(lines),
		uintptr(unsafe.Pointer(bits)),
		uintptr(unsafe.Pointer(bitmapInfo)),
		uintptr(usage),
	)

	return int32(ret)
}

func CreateCompatibleBitmap(handle uintptr, width int32, height int32) (uintptr, error) {
	ret, _, err := syscall.SyscallN(createCompatibleBitmap.Addr(), handle, uintptr(width), uintptr(height))
	if ret == 0 {
		return 0, errnoErr(err)
	}

	return ret, nil
}
