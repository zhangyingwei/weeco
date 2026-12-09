//go:build windows

package skills

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	advapi32                = syscall.NewLazyDLL("advapi32.dll")
	procRegSetValueExW      = advapi32.NewProc("RegSetValueExW")
	user32                  = syscall.NewLazyDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

// RegisterUserPath adds dir to the current user's PATH and updates the current
// process PATH, so the running App sees the entry immediately. It only adds one
// entry, preserves the existing value and its registry type, and never touches
// the system PATH. WEECO_BIN_DIR is a caller-owned location, so install leaves
// it alone and the PATH warning keeps its manual command.
func RegisterUserPath(dir string) (changed bool, err error) {
	if strings.TrimSpace(os.Getenv("WEECO_BIN_DIR")) != "" {
		return false, nil
	}
	dir = filepath.Clean(dir)
	if dir == "" || dir == "." {
		return false, nil
	}
	key, err := openEnvironmentKey()
	if err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(key)

	value, typ, err := registryString(key, "Path")
	if err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return false, err
	}
	if !pathListHas(value, dir) {
		if err := writeRegistryString(key, "Path", appendPathList(value, dir), typ); err != nil {
			return false, err
		}
		changed = true
		broadcastEnvironmentChange()
	}
	if !pathListHas(os.Getenv("PATH"), dir) {
		if err := os.Setenv("PATH", appendPathList(os.Getenv("PATH"), dir)); err != nil {
			return changed, fmt.Errorf("update process PATH: %w", err)
		}
		changed = true
	}
	return changed, nil
}

func openEnvironmentKey() (syscall.Handle, error) {
	subkey, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return 0, err
	}
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, subkey, 0, syscall.KEY_READ|syscall.KEY_WRITE, &key); err != nil {
		return 0, fmt.Errorf("open HKCU\\Environment: %w", err)
	}
	return key, nil
}

// registryString reads a REG_SZ or REG_EXPAND_SZ value. The caller treats
// ERROR_FILE_NOT_FOUND as an empty value.
func registryString(key syscall.Handle, name string) (string, uint32, error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", 0, err
	}
	var typ uint32
	var size uint32
	if err := syscall.RegQueryValueEx(key, namePtr, nil, &typ, nil, &size); err != nil {
		return "", typ, err
	}
	if typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ {
		return "", typ, fmt.Errorf("%s has unsupported registry type %d", name, typ)
	}
	if size == 0 {
		return "", typ, nil
	}
	buf := make([]byte, size)
	if err := syscall.RegQueryValueEx(key, namePtr, nil, &typ, &buf[0], &size); err != nil {
		return "", typ, err
	}
	units := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[0])), len(buf)/2)
	for i, unit := range units {
		if unit == 0 {
			units = units[:i]
			break
		}
	}
	return syscall.UTF16ToString(units), typ, nil
}

func writeRegistryString(key syscall.Handle, name, value string, typ uint32) error {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	data, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	if typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ {
		typ = syscall.REG_EXPAND_SZ
	}
	r0, _, _ := procRegSetValueExW.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(typ),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)*2),
	)
	if r0 != 0 {
		return fmt.Errorf("write HKCU\\Environment\\%s: %w", name, syscall.Errno(r0))
	}
	return nil
}

// broadcastEnvironmentChange tells Explorer and other listeners that the
// environment changed, so new processes inherit the updated user PATH.
func broadcastEnvironmentChange() {
	env, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	const (
		hwndBroadcast   = 0xFFFF
		wmSettingChange = 0x001A
		smtoAbortIfHung = 0x0002
	)
	var result uintptr
	_, _, _ = procSendMessageTimeoutW.Call(
		uintptr(hwndBroadcast),
		uintptr(wmSettingChange),
		0,
		uintptr(unsafe.Pointer(env)),
		uintptr(smtoAbortIfHung),
		uintptr(1000),
		uintptr(unsafe.Pointer(&result)),
	)
}
