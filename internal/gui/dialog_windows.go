//go:build windows

package gui

import (
	"syscall"
	"unsafe"
)

var (
	modOle32    = syscall.NewLazyDLL("ole32.dll")
	modShell32  = syscall.NewLazyDLL("shell32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")
	modUser32   = syscall.NewLazyDLL("user32.dll")

	procCoInitializeEx        = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize        = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance      = modOle32.NewProc("CoCreateInstance")
	procCoTaskMemFree         = modOle32.NewProc("CoTaskMemFree")
	procSHCreateItemFromParse = modShell32.NewProc("SHCreateItemFromParsingName")
	procGetConsoleProcessList = modKernel32.NewProc("GetConsoleProcessList")
	procGetConsoleWindow      = modKernel32.NewProc("GetConsoleWindow")
	procShowWindow            = modUser32.NewProc("ShowWindow")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	clsidFileOpenDialog = guid{0xDC1C5A9C, 0xE88A, 0x4dde, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidIFileOpenDialog  = guid{0xd57c7288, 0xd4ad, 0x4768, [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	iidIShellItem       = guid{0x43826d1e, 0xe718, 0x42ee, [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

const (
	coinitApartmentThreaded = 0x2
	clsctxInprocServer      = 0x1
	fosPickFolders          = 0x00000020
	fosForceFileSystem      = 0x00000040
	fosPathMustExist        = 0x00000800
	sigdnFileSysPath        = 0x80058000
	swHide                  = 0
)

type iFileOpenDialogVtbl struct {
	QueryInterface      uintptr
	AddRef              uintptr
	Release             uintptr
	Show                uintptr
	SetFileTypes        uintptr
	SetFileTypeIndex    uintptr
	GetFileTypeIndex    uintptr
	Advise              uintptr
	Unadvise            uintptr
	SetOptions          uintptr
	GetOptions          uintptr
	SetDefaultFolder    uintptr
	SetFolder           uintptr
	GetFolder           uintptr
	GetCurrentSelection uintptr
	SetFileName         uintptr
	GetFileName         uintptr
	SetTitle            uintptr
	SetOkButtonLabel    uintptr
	SetFileNameLabel    uintptr
	GetResult           uintptr
}

type iFileOpenDialog struct {
	vtbl *iFileOpenDialogVtbl
}

type iShellItemVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	BindToHandler  uintptr
	GetParent      uintptr
	GetDisplayName uintptr
	GetAttributes  uintptr
	Compare        uintptr
}

type iShellItem struct {
	vtbl *iShellItemVtbl
}

// HideTransientConsole hides the black cmd/conhost window if sort.exe was double-clicked from Explorer.
func HideTransientConsole() {
	var pids [4]uint32
	count, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), 4)
	if count == 1 {
		hwnd, _, _ := procGetConsoleWindow.Call()
		if hwnd != 0 {
			_, _, _ = procShowWindow.Call(hwnd, swHide)
		}
	}
}

// PickFolderDialog opens the modern Windows 10/11 Explorer native folder picker dialog.
func PickFolderDialog(hwnd uintptr, title, initialDir string) (string, error) {
	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	if int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}

	var dlg *iFileOpenDialog
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidFileOpenDialog)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIFileOpenDialog)),
		uintptr(unsafe.Pointer(&dlg)),
	)
	if int32(hr) < 0 || dlg == nil {
		return "", nil
	}
	defer syscall.SyscallN(dlg.vtbl.Release, uintptr(unsafe.Pointer(dlg)))

	var opts uint32
	_, _, _ = syscall.SyscallN(dlg.vtbl.GetOptions, uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&opts)))
	opts |= fosPickFolders | fosForceFileSystem | fosPathMustExist
	_, _, _ = syscall.SyscallN(dlg.vtbl.SetOptions, uintptr(unsafe.Pointer(dlg)), uintptr(opts))

	if title != "" {
		if titlePtr, err := syscall.UTF16PtrFromString(title); err == nil {
			_, _, _ = syscall.SyscallN(dlg.vtbl.SetTitle, uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(titlePtr)))
		}
	}

	if initialDir != "" {
		if dirPtr, err := syscall.UTF16PtrFromString(initialDir); err == nil {
			var folderItem *iShellItem
			r, _, _ := procSHCreateItemFromParse.Call(
				uintptr(unsafe.Pointer(dirPtr)),
				0,
				uintptr(unsafe.Pointer(&iidIShellItem)),
				uintptr(unsafe.Pointer(&folderItem)),
			)
			if int32(r) >= 0 && folderItem != nil {
				_, _, _ = syscall.SyscallN(dlg.vtbl.SetFolder, uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(folderItem)))
				_, _, _ = syscall.SyscallN(folderItem.vtbl.Release, uintptr(unsafe.Pointer(folderItem)))
			}
		}
	}

	hr, _, _ = syscall.SyscallN(dlg.vtbl.Show, uintptr(unsafe.Pointer(dlg)), hwnd)
	if int32(hr) < 0 {
		// User cancelled dialog
		return "", nil
	}

	var resultItem *iShellItem
	hr, _, _ = syscall.SyscallN(dlg.vtbl.GetResult, uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&resultItem)))
	if int32(hr) < 0 || resultItem == nil {
		return "", nil
	}
	defer syscall.SyscallN(resultItem.vtbl.Release, uintptr(unsafe.Pointer(resultItem)))

	var namePtr *uint16
	sigdn := uint32(sigdnFileSysPath)
	hr, _, _ = syscall.SyscallN(
		resultItem.vtbl.GetDisplayName,
		uintptr(unsafe.Pointer(resultItem)),
		uintptr(sigdn),
		uintptr(unsafe.Pointer(&namePtr)),
	)
	if int32(hr) < 0 || namePtr == nil {
		return "", nil
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(namePtr)))

	return utf16PtrToString(namePtr), nil
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	end := unsafe.Pointer(p)
	n := 0
	for *(*uint16)(end) != 0 {
		end = unsafe.Add(end, unsafe.Sizeof(uint16(0)))
		n++
		if n > 32768 {
			break
		}
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}
