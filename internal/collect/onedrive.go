package collect

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/socle/v2/winutil"
)

// ReadOneDrive lit les comptes OneDrive et le déplacement des dossiers connus.
func ReadOneDrive(r winutil.Registry, userProfile string) OneDrive {
	od := OneDrive{KFM: map[string]bool{}}
	base := `Software\Microsoft\OneDrive\Accounts`
	subs, _ := r.Subkeys(winutil.HKCU, base)
	sort.Strings(subs)
	for _, s := range subs {
		k := base + `\` + s
		folder, _ := winutil.GetString(r, winutil.HKCU, k, "UserFolder")
		if folder == "" {
			continue
		}
		a := OneDriveAccount{Kind: s, Folder: folder}
		a.Email, _ = winutil.GetString(r, winutil.HKCU, k, "UserEmail")
		a.Tenant, _ = winutil.GetString(r, winutil.HKCU, k, "DisplayName")
		od.Accounts = append(od.Accounts, a)
	}
	usf := `Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`
	for name, val := range map[string]string{"Desktop": "Desktop", "Documents": "Personal", "Pictures": "My Pictures"} {
		p, ok := winutil.GetString(r, winutil.HKCU, usf, val)
		if !ok {
			continue
		}
		p = strings.ReplaceAll(p, "%USERPROFILE%", userProfile)
		in := false
		for _, a := range od.Accounts {
			if hasPrefixFold(p, a.Folder) {
				in = true
			}
		}
		od.KFM[name] = in
	}
	return od
}

func hasPrefixFold(p, prefix string) bool {
	p, prefix = strings.ToLower(strings.TrimRight(p, `\/`)), strings.ToLower(strings.TrimRight(prefix, `\/`))
	return prefix != "" && (p == prefix || strings.HasPrefix(p, prefix+`\`) || strings.HasPrefix(p, prefix+"/"))
}

// Limites de OneDrive / SharePoint.
const (
	MaxRelPath   = 400       // caractères du chemin relatif à la bibliothèque (limite SharePoint : 400 pour le chemin décodé)
	MaxLocalPath = 260       // MAX_PATH des applications non compatibles chemins longs
	MaxFileSize  = 250 << 30 // 250 Go
	maxIssues    = 200       // problèmes conservés (les compteurs restent exacts)
)

var reservedNames = map[string]bool{".lock": true, "con": true, "prn": true, "aux": true, "nul": true, "desktop.ini": false}

func init() {
	for _, p := range []string{"com", "lpt"} {
		for i := 0; i <= 9; i++ {
			reservedNames[p+string(rune('0'+i))] = true
		}
	}
}

// NameIssue renvoie le type de problème d'un nom de fichier ou de dossier pour OneDrive ("" si aucun).
func NameIssue(name string) string {
	if strings.ContainsAny(name, `"*:<>?|`) {
		return "invalid-char"
	}
	if strings.HasSuffix(name, " ") || strings.HasPrefix(name, " ") || strings.HasSuffix(name, ".") {
		return "trailing"
	}
	base := strings.ToLower(name)
	stem := base
	if i := strings.IndexByte(stem, '.'); i > 0 {
		stem = stem[:i]
	}
	if reservedNames[base] || reservedNames[stem] || strings.Contains(base, "_vti_") {
		return "reserved"
	}
	if strings.HasPrefix(name, "~$") {
		return "lockfile"
	}
	return ""
}

// Scan balaie un dossier OneDrive sans ouvrir aucun fichier (les fichiers
// « à la demande » ne sont jamais téléchargés : seules les entrées de
// répertoire sont lues).
func Scan(od *OneDrive, root string, max int, timeout time.Duration) {
	od.ScannedIn = root
	od.IssueN = map[string]int{}
	od.Complete = true
	deadline := time.Now().Add(timeout)
	add := func(kind, p string) {
		od.IssueN[kind]++
		if len(od.Issues) < maxIssues {
			od.Issues = append(od.Issues, Issue{Kind: kind, Path: p})
		}
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == root {
			return nil //nolint:nilerr // entrée illisible : ignorée
		}
		if od.Scanned >= max || time.Now().After(deadline) {
			od.Complete = false
			return filepath.SkipAll
		}
		od.Scanned++
		rel, _ := filepath.Rel(root, p)
		if k := NameIssue(d.Name()); k != "" {
			add(k, rel)
		}
		if n := len([]rune(rel)); n > MaxRelPath {
			add("long", rel)
		} else if len([]rune(p)) > MaxLocalPath {
			add("local-long", rel)
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil && info.Size() > MaxFileSize {
				add("big", rel)
			}
		}
		return nil
	})
}

// fileSize renvoie la taille d'un fichier (found = existe).
func fileSize(p string) (int64, bool) {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return 0, false
	}
	return st.Size(), true
}
