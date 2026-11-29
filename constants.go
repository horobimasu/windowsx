package windowsx

const (
	SE_CREATE_TOKEN_PRIVILEGE                      uint32 = 2
	SE_ASSIGNPRIMARYTOKEN_PRIVILEGE                uint32 = 3
	SE_LOCK_MEMORY_PRIVILEGE                       uint32 = 4
	SE_INCREASE_QUOTA_PRIVILEGE                    uint32 = 5
	SE_MACHINE_ACCOUNT_PRIVILEGE                   uint32 = 6
	SE_TCB_PRIVILEGE                               uint32 = 7
	SE_SECURITY_PRIVILEGE                          uint32 = 8
	SE_TAKE_OWNERSHIP_PRIVILEGE                    uint32 = 9
	SE_LOAD_DRIVER_PRIVILEGE                       uint32 = 10
	SE_SYSTEM_PROFILE_PRIVILEGE                    uint32 = 11
	SE_SYSTEMTIME_PRIVILEGE                        uint32 = 12
	SE_PROF_SINGLE_PROCESS_PRIVILEGE               uint32 = 13
	SE_INC_BASE_PRIORITY_PRIVILEGE                 uint32 = 14
	SE_CREATE_PAGEFILE_PRIVILEGE                   uint32 = 15
	SE_CREATE_PERMANENT_PRIVILEGE                  uint32 = 16
	SE_BACKUP_PRIVILEGE                            uint32 = 17
	SE_RESTORE_PRIVILEGE                           uint32 = 18
	SE_SHUTDOWN_PRIVILEGE                          uint32 = 19
	SE_DEBUG_PRIVILEGE                             uint32 = 20
	SE_AUDIT_PRIVILEGE                             uint32 = 21
	SE_SYSTEM_ENVIRONMENT_PRIVILEGE                uint32 = 22
	SE_CHANGE_NOTIFY_PRIVILEGE                     uint32 = 23
	SE_REMOTE_SHUTDOWN_PRIVILEGE                   uint32 = 24
	SE_UNDOCK_PRIVILEGE                            uint32 = 25
	SE_SYNC_AGENT_PRIVILEGE                        uint32 = 26
	SE_ENABLE_DELEGATION_PRIVILEGE                 uint32 = 27
	SE_MANAGE_VOLUME_PRIVILEGE                     uint32 = 28
	SE_IMPERSONATE_PRIVILEGE                       uint32 = 29
	SE_CREATE_GLOBAL_PRIVILEGE                     uint32 = 30
	SE_TRUSTED_CREDMAN_ACCESS_PRIVILEGE            uint32 = 31
	SE_RELABEL_PRIVILEGE                           uint32 = 32
	SE_INC_WORKING_SET_PRIVILEGE                   uint32 = 33
	SE_TIME_ZONE_PRIVILEGE                         uint32 = 34
	SE_CREATE_SYMBOLIC_LINK_PRIVILEGE              uint32 = 35
	SE_DELEGATE_SESSION_USER_IMPERSONATE_PRIVILEGE uint32 = 36
)

const (
	EVENT_AIA_START                               uint32 = 0xA000
	EVENT_AIA_END                                 uint32 = 0xAFFF
	EVENT_MIN                                     uint32 = 0x00000001
	EVENT_MAX                                     uint32 = 0x7FFFFFFF
	EVENT_OBJECT_ACCELERATORCHANGE                uint32 = 0x8012
	EVENT_OBJECT_CLOAKED                          uint32 = 0x8017
	EVENT_OBJECT_CONTENTSCROLLED                  uint32 = 0x8015
	EVENT_OBJECT_CREATE                           uint32 = 0x8000
	EVENT_OBJECT_DEFACTIONCHANGE                  uint32 = 0x8011
	EVENT_OBJECT_DESCRIPTIONCHANGE                uint32 = 0x800D
	EVENT_OBJECT_DESTROY                          uint32 = 0x8001
	EVENT_OBJECT_DRAGSTART                        uint32 = 0x8021
	EVENT_OBJECT_DRAGCANCEL                       uint32 = 0x8022
	EVENT_OBJECT_DRAGCOMPLETE                     uint32 = 0x8023
	EVENT_OBJECT_DRAGENTER                        uint32 = 0x8024
	EVENT_OBJECT_DRAGLEAVE                        uint32 = 0x8025
	EVENT_OBJECT_DRAGDROPPED                      uint32 = 0x8026
	EVENT_OBJECT_END                              uint32 = 0x80FF
	EVENT_OBJECT_FOCUS                            uint32 = 0x8005
	EVENT_OBJECT_HELPCHANGE                       uint32 = 0x8010
	EVENT_OBJECT_HIDE                             uint32 = 0x8003
	EVENT_OBJECT_HOSTEDOBJECTSINVALIDATED         uint32 = 0x8020
	EVENT_OBJECT_IME_HIDE                         uint32 = 0x8028
	EVENT_OBJECT_IME_SHOW                         uint32 = 0x8027
	EVENT_OBJECT_IME_CHANGE                       uint32 = 0x8029
	EVENT_OBJECT_INVOKED                          uint32 = 0x8013
	EVENT_OBJECT_LIVEREGIONCHANGED                uint32 = 0x8019
	EVENT_OBJECT_LOCATIONCHANGE                   uint32 = 0x800B
	EVENT_OBJECT_NAMECHANGE                       uint32 = 0x800C
	EVENT_OBJECT_PARENTCHANGE                     uint32 = 0x800F
	EVENT_OBJECT_REORDER                          uint32 = 0x8004
	EVENT_OBJECT_SELECTION                        uint32 = 0x8006
	EVENT_OBJECT_SELECTIONADD                     uint32 = 0x8007
	EVENT_OBJECT_SELECTIONREMOVE                  uint32 = 0x8008
	EVENT_OBJECT_SELECTIONWITHIN                  uint32 = 0x8009
	EVENT_OBJECT_SHOW                             uint32 = 0x8002
	EVENT_OBJECT_STATECHANGE                      uint32 = 0x800A
	EVENT_OBJECT_TEXTEDIT_CONVERSIONTARGETCHANGED uint32 = 0x8030
	EVENT_OBJECT_TEXTSELECTIONCHANGED             uint32 = 0x8014
	EVENT_OBJECT_UNCLOAKED                        uint32 = 0x8018
	EVENT_OBJECT_VALUECHANGE                      uint32 = 0x800E
	EVENT_OEM_DEFINED_START                       uint32 = 0x0101
	EVENT_OEM_DEFINED_END                         uint32 = 0x01FF
	EVENT_SYSTEM_ALERT                            uint32 = 0x0002
	EVENT_SYSTEM_ARRANGMENTPREVIEW                uint32 = 0x8016
	EVENT_SYSTEM_CAPTUREEND                       uint32 = 0x0009
	EVENT_SYSTEM_CAPTURESTART                     uint32 = 0x0008
	EVENT_SYSTEM_CONTEXTHELPEND                   uint32 = 0x000D
	EVENT_SYSTEM_CONTEXTHELPSTART                 uint32 = 0x000C
	EVENT_SYSTEM_DESKTOPSWITCH                    uint32 = 0x0020
	EVENT_SYSTEM_DIALOGEND                        uint32 = 0x0011
	EVENT_SYSTEM_DIALOGSTART                      uint32 = 0x0010
	EVENT_SYSTEM_DRAGDROPEND                      uint32 = 0x000F
	EVENT_SYSTEM_DRAGDROPSTART                    uint32 = 0x000E
	EVENT_SYSTEM_END                              uint32 = 0x00FF
	EVENT_SYSTEM_FOREGROUND                       uint32 = 0x0003
	EVENT_SYSTEM_MENUPOPUPEND                     uint32 = 0x0007
	EVENT_SYSTEM_MENUPOPUPSTART                   uint32 = 0x0006
	EVENT_SYSTEM_MENUEND                          uint32 = 0x0005
	EVENT_SYSTEM_MENUSTART                        uint32 = 0x0004
	EVENT_SYSTEM_MINIMIZEEND                      uint32 = 0x0017
	EVENT_SYSTEM_MINIMIZESTART                    uint32 = 0x0016
	EVENT_SYSTEM_MOVESIZEEND                      uint32 = 0x000B
	EVENT_SYSTEM_MOVESIZESTART                    uint32 = 0x000A
	EVENT_SYSTEM_SCROLLINGEND                     uint32 = 0x0013
	EVENT_SYSTEM_SCROLLINGSTART                   uint32 = 0x0012
	EVENT_SYSTEM_SOUND                            uint32 = 0x0001
	EVENT_SYSTEM_SWITCHEND                        uint32 = 0x0015
	EVENT_SYSTEM_SWITCHSTART                      uint32 = 0x0015
	EVENT_UIA_EVENTID_START                       uint32 = 0x4E00
	EVENT_UIA_EVENTID_END                         uint32 = 0x4EFF
	EVENT_UIA_PROPID_START                        uint32 = 0x7500
	EVENT_UIA_PROPID_END                          uint32 = 0x75FF
)

const (
	WINEVENT_OUTOFCONTEXT   uint32 = 0x0000
	WINEVENT_SKIPOWNTHREAD  uint32 = 0x0001
	WINEVENT_SKIPOWNPROCESS uint32 = 0x0002
	WINEVENT_INCONTEXT      uint32 = 0x0004
)

const (
	PM_NOREMOVE uint32 = 0x0000
	PM_REMOVE   uint32 = 0x0001
	PM_NOYIELD  uint32 = 0x0002
)

const (
	SM_ARRANGE                     uint32 = 56
	SM_CLEANBOOT                   uint32 = 67
	SM_CMONITORS                   uint32 = 80
	SM_CMOUSEBUTTONS               uint32 = 43
	SM_CONVERTIBLESLATEMODE        uint32 = 0x2003
	SM_CXBORDER                    uint32 = 5
	SM_CXCURSOR                    uint32 = 13
	SM_CXDLGFRAME                  uint32 = 7
	SM_CXDOUBLECLK                 uint32 = 36
	SM_CXDRAG                      uint32 = 68
	SM_CXEDGE                      uint32 = 45
	SM_CXFIXEDFRAME                uint32 = 7
	SM_CXFOCUSBORDER               uint32 = 83
	SM_CXFRAME                     uint32 = 32
	SM_CXFULLSCREEN                uint32 = 16
	SM_CXHSCROLL                   uint32 = 21
	SM_CXHTHUMB                    uint32 = 10
	SM_CXICON                      uint32 = 11
	SM_CXICONSPACING               uint32 = 38
	SM_CXMAXIMIZED                 uint32 = 61
	SM_CXMAXTRACK                  uint32 = 59
	SM_CXMENUCHECK                 uint32 = 71
	SM_CXMENUSIZE                  uint32 = 54
	SM_CXMIN                       uint32 = 28
	SM_CXMINIMIZED                 uint32 = 57
	SM_CXMINSPACING                uint32 = 47
	SM_CXMINTRACK                  uint32 = 34
	SM_CXPADDEDBORDER              uint32 = 92
	SM_CXSCREEN                    uint32 = 0
	SM_CXSIZE                      uint32 = 30
	SM_CXSIZEFRAME                 uint32 = 32
	SM_CXSMICON                    uint32 = 49
	SM_CXSMSIZE                    uint32 = 52
	SM_CXVIRTUALSCREEN             uint32 = 78
	SM_CXVSCROLL                   uint32 = 2
	SM_CYBORDER                    uint32 = 6
	SM_CYCAPTION                   uint32 = 4
	SM_CYCURSOR                    uint32 = 14
	SM_CYDLGFRAME                  uint32 = 8
	SM_CYDOUBLECLK                 uint32 = 37
	SM_CYDRAG                      uint32 = 69
	SM_CYEDGE                      uint32 = 46
	SM_CYFIXEDFRAME                uint32 = 8
	SM_CYFOCUSBORDER               uint32 = 84
	SM_CYFRAME                     uint32 = 33
	SM_CYFULLSCREEN                uint32 = 17
	SM_CYHSCROLL                   uint32 = 3
	SM_CYICON                      uint32 = 12
	SM_CYICONSPACING               uint32 = 39
	SM_CYKANJIWINDOW               uint32 = 18
	SM_CYMAXIMIZED                 uint32 = 62
	SM_CYMAXTRACK                  uint32 = 60
	SM_CYMENU                      uint32 = 15
	SM_CYMENUCHECK                 uint32 = 72
	SM_CYMENUSIZE                  uint32 = 55
	SM_CYMIN                       uint32 = 29
	SM_CYMINIMIZED                 uint32 = 58
	SM_CYMINSPACING                uint32 = 48
	SM_CYMINTRACK                  uint32 = 35
	SM_CYSCREEN                    uint32 = 1
	SM_CYSIZE                      uint32 = 31
	SM_CYSIZEFRAME                 uint32 = 33
	SM_CYSMCAPTION                 uint32 = 51
	SM_CYSMICON                    uint32 = 50
	SM_CYSMSIZE                    uint32 = 53
	SM_CYVIRTUALSCREEN             uint32 = 79
	SM_CYVSCROLL                   uint32 = 20
	SM_CYVTHUMB                    uint32 = 9
	SM_DBCSENABLED                 uint32 = 42
	SM_DEBUG                       uint32 = 22
	SM_DIGITIZER                   uint32 = 94
	SM_IMMENABLED                  uint32 = 82
	SM_MAXIMUMTOUCHES              uint32 = 95
	SM_MEDIACENTER                 uint32 = 87
	SM_MENUDROPALIGNMENT           uint32 = 40
	SM_MIDEASTENABLED              uint32 = 74
	SM_MOUSEPRESENT                uint32 = 19
	SM_MOUSEHORIZONTALWHEELPRESENT uint32 = 91
	SM_MOUSEWHEELPRESENT           uint32 = 75
	SM_NETWORK                     uint32 = 63
	SM_PENWINDOWS                  uint32 = 41
	SM_REMOTECONTROL               uint32 = 0x2001
	SM_REMOTESESSION               uint32 = 0x1000
	SM_SAMEDISPLAYFORMAT           uint32 = 81
	SM_SECURE                      uint32 = 44
	SM_SERVERR2                    uint32 = 89
	SM_SHOWSOUNDS                  uint32 = 70
	SM_SHUTTINGDOWN                uint32 = 0x2000
	SM_SLOWMACHINE                 uint32 = 73
	SM_STARTER                     uint32 = 88
	SM_SWAPBUTTON                  uint32 = 23
	SM_SYSTEMDOCKED                uint32 = 0x2004
	SM_TABLETPC                    uint32 = 86
	SM_XVIRTUALSCREEN              uint32 = 76
	SM_YVIRTUALSCREEN              uint32 = 77
)

const (
	NID_INTEGRATED_TOUCH uint32 = 0x01
	NID_EXTERNAL_TOUCH   uint32 = 0x02
	NID_INTEGRATED_PEN   uint32 = 0x04
	NID_EXTERNAL_PEN     uint32 = 0x08
	NID_MULTI_INPUT      uint32 = 0x40
	NID_READY            uint32 = 0x80
)

const (
	HWND_BOTTOM    = uintptr(1)
	HWND_NOTOPMOST = ^uintptr(1)
	HWND_TOP       = uintptr(0)
	HWND_TOPMOST   = ^uintptr(0)
)

const (
	SWP_ASYNCWINDOWPOS uint32 = 0x4000
	SWP_DEFERERASE     uint32 = 0x2000
	SWP_DRAWFRAME      uint32 = 0x0020
	SWP_FRAMECHANGED   uint32 = 0x0020
	SWP_HIDEWINDOW     uint32 = 0x0080
	SWP_NOACTIVATE     uint32 = 0x0010
	SWP_NOCOPYBITS     uint32 = 0x0100
	SWP_NOMOVE         uint32 = 0x0002
	SWP_NOOWNERZORDER  uint32 = 0x0200
	SWP_NOREDRAW       uint32 = 0x0008
	SWP_NOREPOSITION   uint32 = 0x0200
	SWP_NOSENDCHANGING uint32 = 0x0400
	SWP_NOSIZE         uint32 = 0x0001
	SWP_NOZORDER       uint32 = 0x0004
	SWP_SHOWWINDOW     uint32 = 0x0040
)

const (
	WS_BORDER           uint32 = 0x00800000
	WS_CAPTION          uint32 = 0x00C00000
	WS_CHILD            uint32 = 0x40000000
	WS_CHILDWINDOW      uint32 = 0x40000000
	WS_CLIPCHILDREN     uint32 = 0x02000000
	WS_CLIPSIBLINGS     uint32 = 0x04000000
	WS_DISABLED         uint32 = 0x08000000
	WS_DLGFRAME         uint32 = 0x00400000
	WS_GROUP            uint32 = 0x00020000
	WS_HSCROLL          uint32 = 0x00100000
	WS_ICONIC           uint32 = 0x20000000
	WS_MAXIMIZE         uint32 = 0x01000000
	WS_MAXIMIZEBOX      uint32 = 0x00010000
	WS_MINIMIZE         uint32 = 0x20000000
	WS_MINIMIZEBOX      uint32 = 0x00020000
	WS_OVERLAPPED       uint32 = 0x00000000
	WS_OVERLAPPEDWINDOW uint32 = (WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX)
	WS_POPUP            uint32 = 0x80000000
	WS_POPUPWINDOW      uint32 = (WS_POPUP | WS_BORDER | WS_SYSMENU)
	WS_SIZEBOX          uint32 = 0x00040000
	WS_SYSMENU          uint32 = 0x00080000
	WS_TABSTOP          uint32 = 0x00010000
	WS_THICKFRAME       uint32 = 0x00040000
	WS_TILED            uint32 = 0x00000000
	WS_TILEDWINDOW      uint32 = (WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME | WS_MINIMIZEBOX | WS_MAXIMIZEBOX)
	WS_VISIBLE          uint32 = 0x10000000
	WS_VSCROLL          uint32 = 0x00200000
)

const (
	WS_EX_ACCEPTFILES         uint32 = 0x00000010
	WS_EX_APPWINDOW           uint32 = 0x00040000
	WS_EX_CLIENTEDGE          uint32 = 0x00000200
	WS_EX_COMPOSITED          uint32 = 0x02000000
	WS_EX_CONTEXTHELP         uint32 = 0x00000400
	WS_EX_CONTROLPARENT       uint32 = 0x00010000
	WS_EX_DLGMODALFRAME       uint32 = 0x00000001
	WS_EX_LAYERED             uint32 = 0x00080000
	WS_EX_LAYOUTRTL           uint32 = 0x00400000
	WS_EX_LEFT                uint32 = 0x00000000
	WS_EX_LEFTSCROLLBAR       uint32 = 0x00004000
	WS_EX_LTRREADING          uint32 = 0x00000000
	WS_EX_MDICHILD            uint32 = 0x00000040
	WS_EX_NOACTIVATE          uint32 = 0x08000000
	WS_EX_NOINHERITLAYOUT     uint32 = 0x00100000
	WS_EX_NOPARENTNOTIFY      uint32 = 0x00000004
	WS_EX_NOREDIRECTIONBITMAP uint32 = 0x00200000
	WS_EX_OVERLAPPEDWINDOW    uint32 = (WS_EX_WINDOWEDGE | WS_EX_CLIENTEDGE)
	WS_EX_PALETTEWINDOW       uint32 = (WS_EX_WINDOWEDGE | WS_EX_TOOLWINDOW | WS_EX_TOPMOST)
	WS_EX_RIGHT               uint32 = 0x00001000
	WS_EX_RIGHTSCROLLBAR      uint32 = 0x00000000
	WS_EX_RTLREADING          uint32 = 0x00002000
	WS_EX_STATICEDGE          uint32 = 0x00020000
	WS_EX_TOOLWINDOW          uint32 = 0x00000080
	WS_EX_TOPMOST             uint32 = 0x00000008
	WS_EX_TRANSPARENT         uint32 = 0x00000020
	WS_EX_WINDOWEDGE          uint32 = 0x00000100
)

const (
	FIND_STREAM_INFO_STANDARD       uint32 = 0 // FindStreamInfoStandard
	FIND_STREAM_INFO_MAX_INFO_LEVEL uint32 = 1 // FindStreamInfoMaxInfoLevel
)

const (
	RT_ACCELERATOR  uint32 = 9
	RT_ANICURSOR    uint32 = 21
	RT_ANIICON      uint32 = 22
	RT_BITMAP       uint32 = 2
	RT_CURSOR       uint32 = 1
	RT_DIALOG       uint32 = 5
	RT_DLGINCLUDE   uint32 = 17
	RT_FONT         uint32 = 8
	RT_FONTDIR      uint32 = 7
	RT_GROUP_CURSOR uint32 = (RT_CURSOR) + 11
	RT_GROUP_ICON   uint32 = (RT_ICON) + 11
	RT_HTML         uint32 = 23
	RT_ICON         uint32 = 3
	RT_MANIFEST     uint32 = 24
	RT_MENU         uint32 = 4
	RT_MESSAGETABLE uint32 = 11
	RT_PLUGPLAY     uint32 = 19
	RT_RCDATA       uint32 = 10
	RT_STRING       uint32 = 6
	RT_VERSION      uint32 = 16
	RT_VXD          uint32 = 20
)

const (
	CF_BITMAP          uint32 = 2
	CF_DIB             uint32 = 8
	CF_DIBV5           uint32 = 17
	CF_DIF             uint32 = 5
	CF_DSPBITMAP       uint32 = 0x0082
	CF_DSPENHMETAFILE  uint32 = 0x008E
	CF_DSPMETAFILEPICT uint32 = 0x0083
	CF_DSPTEXT         uint32 = 0x0081
	CF_ENHMETAFILE     uint32 = 14
	CF_GDIOBJFIRST     uint32 = 0x0300
	CF_GDIOBJLAST      uint32 = 0x03FF
	CF_HDROP           uint32 = 15
	CF_LOCALE          uint32 = 16
	CF_METAFILEPICT    uint32 = 3
	CF_OEMTEXT         uint32 = 7
	CF_OWNERDISPLAY    uint32 = 0x0080
	CF_PALETTE         uint32 = 9
	CF_PENDATA         uint32 = 10
	CF_PRIVATEFIRST    uint32 = 0x0200
	CF_PRIVATELAST     uint32 = 0x02FF
	CF_RIFF            uint32 = 11
	CF_SYLK            uint32 = 4
	CF_TEXT            uint32 = 1
	CF_TIFF            uint32 = 6
	CF_UNICODETEXT     uint32 = 13
	CF_WAVE            uint32 = 12
)

const (
	GHND          uint32 = 0x0042
	GMEM_FIXED    uint32 = 0x0000
	GMEM_MOVEABLE uint32 = 0x0002
	GMEM_ZEROINIT uint32 = 0x0040
	GPTR          uint32 = 0x0040
)

const (
	IDABORT    int32 = 3
	IDCANCEL   int32 = 2
	IDCONTINUE int32 = 11
	IDIGNORE   int32 = 5
	IDNO       int32 = 7
	IDOK       int32 = 1
	IDRETRY    int32 = 4
	IDTRYAGAIN int32 = 10
	IDYES      int32 = 6
)

const (
	DMDO_DEFAULT uint32 = 0
	DMDO_90      uint32 = 1
	DMDO_180     uint32 = 2
	DMDO_270     uint32 = 3
)

const (
	ENUM_CURRENT_SETTINGS  uint32 = ^uint32(0)
	ENUM_REGISTRY_SETTINGS uint32 = ^uint32(0) - 1
)

const (
	DISP_CHANGE_SUCCESSFUL  int32 = 0
	DISP_CHANGE_RESTART     int32 = 1
	DISP_CHANGE_FAILED      int32 = -1
	DISP_CHANGE_BADMODE     int32 = -2
	DISP_CHANGE_NOTUPDATED  int32 = -3
	DISP_CHANGE_BADFLAGS    int32 = -4
	DISP_CHANGE_BADPARAM    int32 = -5
	DISP_CHANGE_BADDUALVIEW int32 = -6
)

const (
	DM_ORIENTATION        uint32 = 0x00000001
	DM_PAPERSIZE          uint32 = 0x00000002
	DM_PAPERLENGTH        uint32 = 0x00000004
	DM_PAPERWIDTH         uint32 = 0x00000008
	DM_SCALE              uint32 = 0x00000010
	DM_POSITION           uint32 = 0x00000020
	DM_NUP                uint32 = 0x00000040
	DM_DISPLAYORIENTATION uint32 = 0x00000080
	DM_COPIES             uint32 = 0x00000100
	DM_DEFAULTSOURCE      uint32 = 0x00000200
	DM_PRINTQUALITY       uint32 = 0x00000400
	DM_COLOR              uint32 = 0x00000800
	DM_DUPLEX             uint32 = 0x00001000
	DM_YRESOLUTION        uint32 = 0x00002000
	DM_TTOPTION           uint32 = 0x00004000
	DM_COLLATE            uint32 = 0x00008000
	DM_FORMNAME           uint32 = 0x00010000
	DM_LOGPIXELS          uint32 = 0x00020000
	DM_BITSPERPEL         uint32 = 0x00040000
	DM_PELSWIDTH          uint32 = 0x00080000
	DM_PELSHEIGHT         uint32 = 0x00100000
	DM_DISPLAYFLAGS       uint32 = 0x00200000
	DM_DISPLAYFREQUENCY   uint32 = 0x00400000
	DM_ICMMETHOD          uint32 = 0x00800000
	DM_ICMINTENT          uint32 = 0x01000000
	DM_MEDIATYPE          uint32 = 0x02000000
	DM_DITHERTYPE         uint32 = 0x04000000
	DM_PANNINGWIDTH       uint32 = 0x08000000
	DM_PANNINGHEIGHT      uint32 = 0x10000000
	DM_DISPLAYFIXEDOUTPUT uint32 = 0x20000000
)

const (
	CDS_UPDATEREGISTRY       uint32 = 0x00000001
	CDS_TEST                 uint32 = 0x00000002
	CDS_FULLSCREEN           uint32 = 0x00000004
	CDS_GLOBAL               uint32 = 0x00000008
	CDS_SET_PRIMARY          uint32 = 0x00000010
	CDS_VIDEOPARAMETERS      uint32 = 0x00000020
	CDS_ENABLE_UNSAFE_MODES  uint32 = 0x00000100
	CDS_DISABLE_UNSAFE_MODES uint32 = 0x00000200
	CDS_RESET                uint32 = 0x40000000
	CDS_RESET_EX             uint32 = 0x20000000
	CDS_NORESET              uint32 = 0x10000000
)

const (
	HCF_HIGHCONTRASTON       uint32 = 0x00000001
	HCF_AVAILABLE            uint32 = 0x00000002
	HCF_HOTKEYACTIVE         uint32 = 0x00000004
	HCF_CONFIRMHOTKEY        uint32 = 0x00000008
	HCF_HOTKEYSOUND          uint32 = 0x00000010
	HCF_INDICATOR            uint32 = 0x00000020
	HCF_HOTKEYAVAILABLE      uint32 = 0x00000040
	HCF_LOGONDESKTOP         uint32 = 0x00000100
	HCF_DEFAULTDESKTOP       uint32 = 0x00000200
	HCF_OPTION_NOTHEMECHANGE uint32 = 0x00001000
)

const (
	WM_NULL                           uint32 = 0x0000
	WM_CREATE                         uint32 = 0x0001
	WM_DESTROY                        uint32 = 0x0002
	WM_MOVE                           uint32 = 0x0003
	WM_SIZE                           uint32 = 0x0005
	WM_ACTIVATE                       uint32 = 0x0006
	WM_SETFOCUS                       uint32 = 0x0007
	WM_KILLFOCUS                      uint32 = 0x0008
	WM_ENABLE                         uint32 = 0x000A
	WM_SETREDRAW                      uint32 = 0x000B
	WM_SETTEXT                        uint32 = 0x000C
	WM_GETTEXT                        uint32 = 0x000D
	WM_GETTEXTLENGTH                  uint32 = 0x000E
	WM_PAINT                          uint32 = 0x000F
	WM_CLOSE                          uint32 = 0x0010
	WM_QUERYENDSESSION                uint32 = 0x0011
	WM_QUIT                           uint32 = 0x0012
	WM_QUERYOPEN                      uint32 = 0x0013
	WM_ERASEBKGND                     uint32 = 0x0014
	WM_SYSCOLORCHANGE                 uint32 = 0x0015
	WM_ENDSESSION                     uint32 = 0x0016
	WM_SHOWWINDOW                     uint32 = 0x0018
	WM_WININICHANGE                   uint32 = 0x001A
	WM_SETTINGCHANGE                  uint32 = WM_WININICHANGE
	WM_DEVMODECHANGE                  uint32 = 0x001B
	WM_ACTIVATEAPP                    uint32 = 0x001C
	WM_FONTCHANGE                     uint32 = 0x001D
	WM_TIMECHANGE                     uint32 = 0x001E
	WM_CANCELMODE                     uint32 = 0x001F
	WM_SETCURSOR                      uint32 = 0x0020
	WM_MOUSEACTIVATE                  uint32 = 0x0021
	WM_CHILDACTIVATE                  uint32 = 0x0022
	WM_QUEUESYNC                      uint32 = 0x0023
	WM_GETMINMAXINFO                  uint32 = 0x0024
	WM_PAINTICON                      uint32 = 0x0026
	WM_ICONERASEBKGND                 uint32 = 0x0027
	WM_NEXTDLGCTL                     uint32 = 0x0028
	WM_SPOOLERSTATUS                  uint32 = 0x002A
	WM_DRAWITEM                       uint32 = 0x002B
	WM_MEASUREITEM                    uint32 = 0x002C
	WM_DELETEITEM                     uint32 = 0x002D
	WM_VKEYTOITEM                     uint32 = 0x002E
	WM_CHARTOITEM                     uint32 = 0x002F
	WM_SETFONT                        uint32 = 0x0030
	WM_GETFONT                        uint32 = 0x0031
	WM_SETHOTKEY                      uint32 = 0x0032
	WM_GETHOTKEY                      uint32 = 0x0033
	WM_QUERYDRAGICON                  uint32 = 0x0037
	WM_COMPAREITEM                    uint32 = 0x0039
	WM_GETOBJECT                      uint32 = 0x003D
	WM_COMPACTING                     uint32 = 0x0041
	WM_WINDOWPOSCHANGING              uint32 = 0x0046
	WM_WINDOWPOSCHANGED               uint32 = 0x0047
	WM_POWER                          uint32 = 0x0048
	WM_COPYDATA                       uint32 = 0x004A
	WM_CANCELJOURNAL                  uint32 = 0x004B
	WM_NOTIFY                         uint32 = 0x004E
	WM_INPUTLANGCHANGEREQUEST         uint32 = 0x0050
	WM_INPUTLANGCHANGE                uint32 = 0x0051
	WM_TCARD                          uint32 = 0x0052
	WM_HELP                           uint32 = 0x0053
	WM_USERCHANGED                    uint32 = 0x0054
	WM_NOTIFYFORMAT                   uint32 = 0x0055
	WM_CONTEXTMENU                    uint32 = 0x007B
	WM_STYLECHANGING                  uint32 = 0x007C
	WM_STYLECHANGED                   uint32 = 0x007D
	WM_DISPLAYCHANGE                  uint32 = 0x007E
	WM_GETICON                        uint32 = 0x007F
	WM_SETICON                        uint32 = 0x0080
	WM_NCCREATE                       uint32 = 0x0081
	WM_NCDESTROY                      uint32 = 0x0082
	WM_NCCALCSIZE                     uint32 = 0x0083
	WM_NCHITTEST                      uint32 = 0x0084
	WM_NCPAINT                        uint32 = 0x0085
	WM_NCACTIVATE                     uint32 = 0x0086
	WM_GETDLGCODE                     uint32 = 0x0087
	WM_SYNCPAINT                      uint32 = 0x0088
	WM_NCMOUSEMOVE                    uint32 = 0x00A0
	WM_NCLBUTTONDOWN                  uint32 = 0x00A1
	WM_NCLBUTTONUP                    uint32 = 0x00A2
	WM_NCLBUTTONDBLCLK                uint32 = 0x00A3
	WM_NCRBUTTONDOWN                  uint32 = 0x00A4
	WM_NCRBUTTONUP                    uint32 = 0x00A5
	WM_NCRBUTTONDBLCLK                uint32 = 0x00A6
	WM_NCMBUTTONDOWN                  uint32 = 0x00A7
	WM_NCMBUTTONUP                    uint32 = 0x00A8
	WM_NCMBUTTONDBLCLK                uint32 = 0x00A9
	WM_NCXBUTTONDOWN                  uint32 = 0x00AB
	WM_NCXBUTTONUP                    uint32 = 0x00AC
	WM_NCXBUTTONDBLCLK                uint32 = 0x00AD
	WM_INPUT_DEVICE_CHANGE            uint32 = 0x00FE
	WM_INPUT                          uint32 = 0x00FF
	WM_KEYFIRST                       uint32 = 0x0100
	WM_KEYDOWN                        uint32 = 0x0100
	WM_KEYUP                          uint32 = 0x0101
	WM_CHAR                           uint32 = 0x0102
	WM_DEADCHAR                       uint32 = 0x0103
	WM_SYSKEYDOWN                     uint32 = 0x0104
	WM_SYSKEYUP                       uint32 = 0x0105
	WM_SYSCHAR                        uint32 = 0x0106
	WM_SYSDEADCHAR                    uint32 = 0x0107
	WM_UNICHAR                        uint32 = 0x0109
	WM_KEYLAST                        uint32 = 0x0109
	WM_IME_STARTCOMPOSITION           uint32 = 0x010D
	WM_IME_ENDCOMPOSITION             uint32 = 0x010E
	WM_IME_COMPOSITION                uint32 = 0x010F
	WM_IME_KEYLAST                    uint32 = 0x010F
	WM_INITDIALOG                     uint32 = 0x0110
	WM_COMMAND                        uint32 = 0x0111
	WM_SYSCOMMAND                     uint32 = 0x0112
	WM_TIMER                          uint32 = 0x0113
	WM_HSCROLL                        uint32 = 0x0114
	WM_VSCROLL                        uint32 = 0x0115
	WM_INITMENU                       uint32 = 0x0116
	WM_INITMENUPOPUP                  uint32 = 0x0117
	WM_GESTURE                        uint32 = 0x0119
	WM_GESTURENOTIFY                  uint32 = 0x011A
	WM_MENUSELECT                     uint32 = 0x011F
	WM_MENUCHAR                       uint32 = 0x0120
	WM_ENTERIDLE                      uint32 = 0x0121
	WM_MENURBUTTONUP                  uint32 = 0x0122
	WM_MENUDRAG                       uint32 = 0x0123
	WM_MENUGETOBJECT                  uint32 = 0x0124
	WM_UNINITMENUPOPUP                uint32 = 0x0125
	WM_MENUCOMMAND                    uint32 = 0x0126
	WM_CHANGEUISTATE                  uint32 = 0x0127
	WM_UPDATEUISTATE                  uint32 = 0x0128
	WM_QUERYUISTATE                   uint32 = 0x0129
	WM_CTLCOLORMSGBOX                 uint32 = 0x0132
	WM_CTLCOLOREDIT                   uint32 = 0x0133
	WM_CTLCOLORLISTBOX                uint32 = 0x0134
	WM_CTLCOLORBTN                    uint32 = 0x0135
	WM_CTLCOLORDLG                    uint32 = 0x0136
	WM_CTLCOLORSCROLLBAR              uint32 = 0x0137
	WM_CTLCOLORSTATIC                 uint32 = 0x0138
	WM_MOUSEFIRST                     uint32 = 0x0200
	WM_MOUSEMOVE                      uint32 = 0x0200
	WM_LBUTTONDOWN                    uint32 = 0x0201
	WM_LBUTTONUP                      uint32 = 0x0202
	WM_LBUTTONDBLCLK                  uint32 = 0x0203
	WM_RBUTTONDOWN                    uint32 = 0x0204
	WM_RBUTTONUP                      uint32 = 0x0205
	WM_RBUTTONDBLCLK                  uint32 = 0x0206
	WM_MBUTTONDOWN                    uint32 = 0x0207
	WM_MBUTTONUP                      uint32 = 0x0208
	WM_MBUTTONDBLCLK                  uint32 = 0x0209
	WM_MOUSEWHEEL                     uint32 = 0x020A
	WM_XBUTTONDOWN                    uint32 = 0x020B
	WM_XBUTTONUP                      uint32 = 0x020C
	WM_XBUTTONDBLCLK                  uint32 = 0x020D
	WM_MOUSEHWHEEL                    uint32 = 0x020E
	WM_MOUSELAST                      uint32 = 0x020E
	WM_PARENTNOTIFY                   uint32 = 0x0210
	WM_ENTERMENULOOP                  uint32 = 0x0211
	WM_EXITMENULOOP                   uint32 = 0x0212
	WM_NEXTMENU                       uint32 = 0x0213
	WM_SIZING                         uint32 = 0x0214
	WM_CAPTURECHANGED                 uint32 = 0x0215
	WM_MOVING                         uint32 = 0x0216
	WM_POWERBROADCAST                 uint32 = 0x0218
	WM_DEVICECHANGE                   uint32 = 0x0219
	WM_MDICREATE                      uint32 = 0x0220
	WM_MDIDESTROY                     uint32 = 0x0221
	WM_MDIACTIVATE                    uint32 = 0x0222
	WM_MDIRESTORE                     uint32 = 0x0223
	WM_MDINEXT                        uint32 = 0x0224
	WM_MDIMAXIMIZE                    uint32 = 0x0225
	WM_MDITILE                        uint32 = 0x0226
	WM_MDICASCADE                     uint32 = 0x0227
	WM_MDIICONARRANGE                 uint32 = 0x0228
	WM_MDIGETACTIVE                   uint32 = 0x0229
	WM_MDISETMENU                     uint32 = 0x0230
	WM_ENTERSIZEMOVE                  uint32 = 0x0231
	WM_EXITSIZEMOVE                   uint32 = 0x0232
	WM_DROPFILES                      uint32 = 0x0233
	WM_MDIREFRESHMENU                 uint32 = 0x0234
	WM_POINTERDEVICECHANGE            uint32 = 0x0238
	WM_POINTERDEVICEINRANGE           uint32 = 0x0239
	WM_POINTERDEVICEOUTOFRANGE        uint32 = 0x023A
	WM_TOUCH                          uint32 = 0x0240
	WM_NCPOINTERUPDATE                uint32 = 0x0241
	WM_NCPOINTERDOWN                  uint32 = 0x0242
	WM_NCPOINTERUP                    uint32 = 0x0243
	WM_POINTERUPDATE                  uint32 = 0x0245
	WM_POINTERDOWN                    uint32 = 0x0246
	WM_POINTERUP                      uint32 = 0x0247
	WM_POINTERENTER                   uint32 = 0x0249
	WM_POINTERLEAVE                   uint32 = 0x024A
	WM_POINTERACTIVATE                uint32 = 0x024B
	WM_POINTERCAPTURECHANGED          uint32 = 0x024C
	WM_TOUCHHITTESTING                uint32 = 0x024D
	WM_POINTERWHEEL                   uint32 = 0x024E
	WM_POINTERHWHEEL                  uint32 = 0x024F
	WM_POINTERROUTEDTO                uint32 = 0x0251
	WM_POINTERROUTEDAWAY              uint32 = 0x0252
	WM_POINTERROUTEDRELEASED          uint32 = 0x0253
	WM_IME_SETCONTEXT                 uint32 = 0x0281
	WM_IME_NOTIFY                     uint32 = 0x0282
	WM_IME_CONTROL                    uint32 = 0x0283
	WM_IME_COMPOSITIONFULL            uint32 = 0x0284
	WM_IME_SELECT                     uint32 = 0x0285
	WM_IME_CHAR                       uint32 = 0x0286
	WM_IME_REQUEST                    uint32 = 0x0288
	WM_IME_KEYDOWN                    uint32 = 0x0290
	WM_IME_KEYUP                      uint32 = 0x0291
	WM_NCMOUSEHOVER                   uint32 = 0x02A0
	WM_MOUSEHOVER                     uint32 = 0x02A1
	WM_NCMOUSELEAVE                   uint32 = 0x02A2
	WM_MOUSELEAVE                     uint32 = 0x02A3
	WM_WTSSESSION_CHANGE              uint32 = 0x02B1
	WM_TABLET_FIRST                   uint32 = 0x02C0
	WM_TABLET_LAST                    uint32 = 0x02DF
	WM_DPICHANGED                     uint32 = 0x02E0
	WM_DPICHANGED_BEFOREPARENT        uint32 = 0x02E2
	WM_DPICHANGED_AFTERPARENT         uint32 = 0x02E3
	WM_GETDPISCALEDSIZE               uint32 = 0x02E4
	WM_CUT                            uint32 = 0x0300
	WM_COPY                           uint32 = 0x0301
	WM_PASTE                          uint32 = 0x0302
	WM_CLEAR                          uint32 = 0x0303
	WM_UNDO                           uint32 = 0x0304
	WM_RENDERFORMAT                   uint32 = 0x0305
	WM_RENDERALLFORMATS               uint32 = 0x0306
	WM_DESTROYCLIPBOARD               uint32 = 0x0307
	WM_DRAWCLIPBOARD                  uint32 = 0x0308
	WM_PAINTCLIPBOARD                 uint32 = 0x0309
	WM_VSCROLLCLIPBOARD               uint32 = 0x030A
	WM_SIZECLIPBOARD                  uint32 = 0x030B
	WM_ASKCBFORMATNAME                uint32 = 0x030C
	WM_CHANGECBCHAIN                  uint32 = 0x030D
	WM_HSCROLLCLIPBOARD               uint32 = 0x030E
	WM_QUERYNEWPALETTE                uint32 = 0x030F
	WM_PALETTEISCHANGING              uint32 = 0x0310
	WM_PALETTECHANGED                 uint32 = 0x0311
	WM_HOTKEY                         uint32 = 0x0312
	WM_PRINT                          uint32 = 0x0317
	WM_PRINTCLIENT                    uint32 = 0x0318
	WM_APPCOMMAND                     uint32 = 0x0319
	WM_THEMECHANGED                   uint32 = 0x031A
	WM_CLIPBOARDUPDATE                uint32 = 0x031D
	WM_DWMCOMPOSITIONCHANGED          uint32 = 0x031E
	WM_DWMNCRENDERINGCHANGED          uint32 = 0x031F
	WM_DWMCOLORIZATIONCOLORCHANGED    uint32 = 0x0320
	WM_DWMWINDOWMAXIMIZEDCHANGE       uint32 = 0x0321
	WM_DWMSENDICONICTHUMBNAIL         uint32 = 0x0323
	WM_DWMSENDICONICLIVEPREVIEWBITMAP uint32 = 0x0326
	WM_GETTITLEBARINFOEX              uint32 = 0x033F
	WM_HANDHELDFIRST                  uint32 = 0x0358
	WM_HANDHELDLAST                   uint32 = 0x035F
	WM_AFXFIRST                       uint32 = 0x0360
	WM_AFXLAST                        uint32 = 0x037F
	WM_PENWINFIRST                    uint32 = 0x0380
	WM_PENWINLAST                     uint32 = 0x038F
	WM_USER                           uint32 = 0x0400
	WM_APP                            uint32 = 0x8000
)

const (
	CURSOR_SHOWING    uint32 = 0x00000001
	CURSOR_SUPPRESSED uint32 = 0x00000002
)

const (
	DI_COMPAT      uint32 = 0x0004
	DI_DEFAULTSIZE uint32 = 0x0008
	DI_IMAGE       uint32 = 0x0002
	DI_MASK        uint32 = 0x0001
	DI_NOMIRROR    uint32 = 0x0010
	DI_NORMAL      uint32 = 0x0003
)

const ATTACH_PARENT_PROCESS = ^uint32(0)

const (
	WDA_NONE               uint32 = 0x00000000
	WDA_MONITOR            uint32 = 0x00000001
	WDA_EXCLUDEFROMCAPTURE uint32 = 0x00000011
)
