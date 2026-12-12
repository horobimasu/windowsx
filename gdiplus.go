package windowsx

import (
	"syscall"
	"unsafe"
)

var (
	gdiplus = syscall.NewLazyDLL("gdiplus.dll")

	gdiplusStartup           = gdiplus.NewProc("GdiplusStartup")
	gdiplusShutdown          = gdiplus.NewProc("GdiplusShutdown")
	gdipLoadImageFromFile    = gdiplus.NewProc("GdipLoadImageFromFile")
	gdipGetImageWidth        = gdiplus.NewProc("GdipGetImageWidth")
	gdipGetImageHeight       = gdiplus.NewProc("GdipGetImageHeight")
	gdipCreateFromHDC        = gdiplus.NewProc("GdipCreateFromHDC")
	gdipDrawImageRectI       = gdiplus.NewProc("GdipDrawImageRectI")
	gdipDeleteGraphics       = gdiplus.NewProc("GdipDeleteGraphics")
	gdipDisposeImage         = gdiplus.NewProc("GdipDisposeImage")
	gdipGraphicsClear        = gdiplus.NewProc("GdipGraphicsClear")
	gdipSetInterpolationMode = gdiplus.NewProc("GdipSetInterpolationMode")
)

func GdiplusStartup(token *uintptr, input *GdiplusStartupInput, output *GdiplusStartupOutput) error {
	ret, _, _ := syscall.SyscallN(
		gdiplusStartup.Addr(),
		uintptr(unsafe.Pointer(token)),
		uintptr(unsafe.Pointer(input)),
		uintptr(unsafe.Pointer(output)),
	)

	return toGpStatusErr(ret)
}

func GdiplusShutdown(token uintptr) {
	syscall.SyscallN(gdiplusShutdown.Addr(), token)
}

func GdipLoadImageFromFile(fileName *uint16) (uintptr, error) {
	var image uintptr

	ret, _, _ := syscall.SyscallN(
		gdipLoadImageFromFile.Addr(),
		uintptr(unsafe.Pointer(fileName)),
		uintptr(unsafe.Pointer(&image)),
	)

	err := toGpStatusErr(ret)
	if err != nil {
		return 0, err
	}

	return image, nil
}

func GdipGetImageWidth(image uintptr) (uint32, error) {
	var width uint32

	ret, _, _ := syscall.SyscallN(gdipGetImageWidth.Addr(), image, uintptr(unsafe.Pointer(&width)))

	err := toGpStatusErr(ret)
	if err != nil {
		return 0, err
	}

	return width, err
}

func GdipGetImageHeight(image uintptr) (uint32, error) {
	var height uint32

	ret, _, _ := syscall.SyscallN(gdipGetImageHeight.Addr(), image, uintptr(unsafe.Pointer(&height)))

	err := toGpStatusErr(ret)
	if err != nil {
		return 0, err
	}

	return height, err
}

func GdipCreateFromHdc(hdc uintptr) (uintptr, error) {
	var graphics uintptr

	ret, _, _ := syscall.SyscallN(gdipCreateFromHDC.Addr(), hdc, uintptr(unsafe.Pointer(&graphics)))

	err := toGpStatusErr(ret)
	if err != nil {
		return 0, err
	}

	return graphics, err
}

func GdipDrawImageRect(
	graphics uintptr,
	image uintptr,
	x int32,
	y int32,
	width int32,
	height int32,
) error {
	ret, _, _ := syscall.SyscallN(gdipDrawImageRectI.Addr(),
		graphics,
		image,
		uintptr(x),
		uintptr(y),
		uintptr(width),
		uintptr(height),
	)

	return toGpStatusErr(ret)
}

func GdipDeleteGraphics(graphics uintptr) error {
	ret, _, _ := syscall.SyscallN(gdipDeleteGraphics.Addr(), graphics)
	return toGpStatusErr(ret)
}

func GdipDisposeImage(image uintptr) error {
	ret, _, _ := syscall.SyscallN(gdipDisposeImage.Addr(), image)
	return toGpStatusErr(ret)
}

func GdipGraphicsClear(graphics uintptr, color uint32) error {
	ret, _, _ := syscall.SyscallN(gdipGraphicsClear.Addr(), graphics, uintptr(color))
	return toGpStatusErr(ret)
}

func GdipSetInterpolationMode(graphics uintptr, mode int32) error {
	ret, _, _ := syscall.SyscallN(gdipSetInterpolationMode.Addr(), graphics, uintptr(mode))
	return toGpStatusErr(ret)
}
