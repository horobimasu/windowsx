package windowsx

import "fmt"

func toWinBOOL(theBool bool) uintptr {
	if theBool == true {
		return 1
	} else {
		return 0
	}
}

func toGpStatusErr(ret uintptr) error {
	if ret == 0 {
		return nil
	}

	return fmt.Errorf("dgi+ error %d", ret)
}

func toNtStatusErr(ret uintptr) error {
	// if ret == 0 {
	//     return nil
	// }

	return fmt.Errorf("NTSTATUS 0x%08X", ret)
}
