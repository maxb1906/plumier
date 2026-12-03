//go:build windows

package collect

import (
	"os"
	"time"
	"unsafe"

	"github.com/maxb1906/socle/v2/winutil"
	"golang.org/x/sys/windows"
)

// SystemEnv renvoie l'environnement du poste Windows.
func SystemEnv() Env {
	return Env{Reg: winutil.SystemRegistry(), Events: winutil.SystemEvents(), Processes: processes,
		LocalAppData: os.Getenv("LOCALAPPDATA"), AppData: os.Getenv("APPDATA"), UserProfile: os.Getenv("USERPROFILE"),
		ScanMax: 200000, ScanTimeout: 60 * time.Second, Days: 14}
}

func processes() ([]string, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	var out []string
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out = append(out, windows.UTF16ToString(pe.ExeFile[:]))
	}
	return out, nil
}
