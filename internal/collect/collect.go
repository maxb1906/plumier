package collect

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/maxb1906/plumier/internal/kit"
	"github.com/maxb1906/socle/v2/winutil"
)

// Collect fait le relevé complet. scan : balayer aussi le dossier OneDrive.
func Collect(env Env, scan bool) *State {
	s := &State{Errors: map[string]string{}}
	s.Office = ReadOffice(env.Reg)
	var refs []string
	s.Outlook, refs = ReadOutlook(env.Reg)
	// Fichiers de données : ceux des profils, plus ceux des dossiers par défaut.
	seen := map[string]bool{}
	addFile := func(p string) {
		k := strings.ToLower(p)
		if seen[k] {
			return
		}
		seen[k] = true
		f := DataFile{Path: p, Network: IsNetworkPath(p)}
		if !f.Network { // jamais d'accès réseau pour mesurer un PST distant
			f.Size, f.Found = fileSize(p)
		}
		s.Outlook.Files = append(s.Outlook.Files, f)
	}
	for _, p := range refs {
		addFile(p)
	}
	for _, dir := range []string{filepath.Join(env.LocalAppData, "Microsoft", "Outlook"), filepath.Join(env.UserProfile, "Documents", "Outlook Files"), filepath.Join(env.UserProfile, "Documents", "Fichiers Outlook")} {
		if env.LocalAppData == "" && env.UserProfile == "" {
			break
		}
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !e.IsDir() && dataFileRe.MatchString(e.Name()) {
				addFile(filepath.Join(dir, e.Name()))
			}
		}
	}
	if env.Events != nil {
		since := time.Now().AddDate(0, 0, -max(env.Days, 1))
		evs, err := env.Events.Query(winutil.EventQuery{Channel: "Application", Providers: []string{"Outlook"}, IDs: []int{45}, Since: since, Max: 50})
		if err != nil {
			s.Errors["events"] = err.Error()
		}
		times := AddinLoadTimes(evs)
		for i := range s.Outlook.Addins {
			a := &s.Outlook.Addins[i]
			if ms, ok := times[strings.ToLower(a.ProgID)]; ok {
				a.LoadMS = ms
			} else if ms, ok := times[strings.ToLower(a.Name)]; ok && a.Name != "" {
				a.LoadMS = ms
			}
		}
	}
	s.OneDrive = ReadOneDrive(env.Reg, env.UserProfile)
	if env.Processes != nil && len(s.OneDrive.Accounts) > 0 {
		if procs, err := env.Processes(); err == nil {
			run := false
			for _, p := range procs {
				if strings.EqualFold(p, "OneDrive.exe") {
					run = true
				}
			}
			s.OneDrive.Running = &run
		} else {
			s.Errors["processes"] = err.Error()
		}
	}
	if scan {
		for _, a := range s.OneDrive.Accounts {
			if strings.HasPrefix(a.Kind, "Business") || len(s.OneDrive.Accounts) == 1 {
				Scan(&s.OneDrive, a.Folder, env.ScanMax, env.ScanTimeout)
				break
			}
		}
	}
	for _, c := range []Cache{
		{Name: "Teams", Dir: filepath.Join(env.LocalAppData, "Packages", "MSTeams_8wekyb3d8bbwe", "LocalCache", "Microsoft", "MSTeams")},
		{Name: "Teams (classic)", Dir: filepath.Join(env.AppData, "Microsoft", "Teams")},
		{Name: "Office (OfficeFileCache)", Dir: filepath.Join(env.LocalAppData, "Microsoft", "Office", "16.0", "OfficeFileCache")},
	} {
		if env.LocalAppData == "" || !filepath.IsAbs(c.Dir) {
			continue
		}
		if st, err := os.Stat(c.Dir); err == nil && st.IsDir() {
			c.Size, _, _ = kit.DirSize(c.Dir, 200000, 5*time.Second)
			s.Caches = append(s.Caches, c)
		}
	}
	if len(s.Errors) == 0 {
		s.Errors = nil
	}
	return s
}
