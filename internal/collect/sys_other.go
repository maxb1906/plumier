//go:build !windows

package collect

import (
	"os"
	"time"

	"github.com/maxb1906/socle/v2/winutil"
)

// SystemEnv renvoie l'environnement du poste (hors Windows : vide, pour les tests de contrat).
func SystemEnv() Env {
	return Env{Reg: winutil.SystemRegistry(), Events: winutil.SystemEvents(), LocalAppData: os.Getenv("LOCALAPPDATA"),
		AppData: os.Getenv("APPDATA"), UserProfile: os.Getenv("USERPROFILE"), ScanMax: 200000, ScanTimeout: 60 * time.Second, Days: 14}
}
