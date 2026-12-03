// Package collect relève l'état d'Office, d'Outlook, de Teams et de OneDrive.
// Registre, journaux et processus passent par des interfaces (faux dans les
// tests) ; les fichiers sont lus sous les dossiers donnés par Env.
package collect

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/maxb1906/socle/v2/winutil"
)

// Env regroupe les accès au poste.
type Env struct {
	Reg          winutil.Registry
	Events       winutil.EventSource
	Processes    func() ([]string, error) // noms d'exécutables en cours
	LocalAppData string
	AppData      string
	UserProfile  string
	ScanMax      int           // fichiers au plus dans le balayage OneDrive
	ScanTimeout  time.Duration // durée maximale du balayage
	Days         int           // historique des journaux
}

// Office décrit l'installation d'Office.
type Office struct {
	ClickToRun     bool     `json:"click_to_run"`
	Version        string   `json:"version,omitempty"`
	Platform       string   `json:"platform,omitempty"`
	Channel        string   `json:"channel,omitempty"`
	Products       []string `json:"products,omitempty"`
	UpdatesEnabled *bool    `json:"updates_enabled,omitempty"`
	SharedLicense  bool     `json:"shared_license,omitempty"`
	LicensingNext  []string `json:"licensing_next,omitempty"` // licences d'abonnement du compte
	Installed      []string `json:"installed,omitempty"`      // entrées de désinstallation Office
}

// DataFile est un fichier de données Outlook.
type DataFile struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	Network bool   `json:"network,omitempty"`
	Found   bool   `json:"found"`
}

// Addin est un complément Outlook.
type Addin struct {
	ProgID       string `json:"prog_id"`
	Name         string `json:"name,omitempty"`
	LoadBehavior int    `json:"load_behavior"`
	Machine      bool   `json:"machine,omitempty"`
	LoadMS       int    `json:"load_ms,omitempty"` // dernier temps de chargement (événement 45)
}

// Outlook décrit les profils, fichiers et compléments.
type Outlook struct {
	Profiles       []string   `json:"profiles,omitempty"`
	DefaultProfile string     `json:"default_profile,omitempty"`
	Files          []DataFile `json:"files,omitempty"`
	Addins         []Addin    `json:"addins,omitempty"`
}

// OneDriveAccount est un compte OneDrive configuré.
type OneDriveAccount struct {
	Kind   string `json:"kind"` // Business1, Personal…
	Email  string `json:"email,omitempty"`
	Tenant string `json:"tenant,omitempty"`
	Folder string `json:"folder,omitempty"`
}

// Issue est un problème de nom ou de chemin trouvé dans OneDrive.
type Issue struct {
	Kind string `json:"kind"` // long, invalid-char, reserved, trailing, lockfile, big
	Path string `json:"path"`
}

// OneDrive décrit la synchronisation.
type OneDrive struct {
	Accounts  []OneDriveAccount `json:"accounts,omitempty"`
	Running   *bool             `json:"running,omitempty"`
	KFM       map[string]bool   `json:"kfm,omitempty"` // Desktop/Documents/Pictures redirigés dans OneDrive
	Issues    []Issue           `json:"issues,omitempty"`
	IssueN    map[string]int    `json:"issue_counts,omitempty"`
	Scanned   int               `json:"scanned"`
	Complete  bool              `json:"complete"`
	ScannedIn string            `json:"scanned_folder,omitempty"`
}

// Cache est un cache d'application.
type Cache struct {
	Name string `json:"name"`
	Dir  string `json:"dir"`
	Size int64  `json:"size"`
}

// State est le relevé complet.
type State struct {
	Office   Office            `json:"office"`
	Outlook  Outlook           `json:"outlook"`
	OneDrive OneDrive          `json:"onedrive"`
	Caches   []Cache           `json:"caches,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
}

const c2r = `SOFTWARE\Microsoft\Office\ClickToRun\Configuration`

// Channels : identifiants de canal Click-to-Run (CDNBaseUrl / UpdateChannel).
var Channels = map[string]string{
	"492350f6-3a01-4f97-b9c0-c7c6ddf67d60": "Current",
	"64256afe-f5d9-4f86-8936-8840a6a4f5be": "CurrentPreview",
	"55336b82-a18d-4dd6-b5f6-9e5095c314a6": "MonthlyEnterprise",
	"7ffbc6bf-bc32-4f92-8982-f9dd17fd3114": "SemiAnnual",
	"b8f9b850-328d-4355-9145-c59439a0c4cf": "SemiAnnualPreview",
	"5440fd1f-7ecb-4221-8110-145efaa6372f": "BetaChannel",
	"f2e724c1-748f-4b47-8fb8-8e0d210e9208": "PerpetualVL2019",
	"5030841d-c919-4594-8d2d-84ae4f96e58e": "PerpetualVL2021",
	"7983bac0-e531-40cf-be00-fd24fe66619c": "PerpetualVL2024",
}

func channelOf(url string) string {
	u := strings.ToLower(url)
	for id, n := range Channels {
		if strings.Contains(u, id) {
			return n
		}
	}
	return ""
}

// ReadOffice lit l'installation d'Office.
func ReadOffice(r winutil.Registry) Office {
	var o Office
	if v, ok := winutil.GetString(r, winutil.HKLM, c2r, "VersionToReport"); ok {
		o.ClickToRun, o.Version = true, v
		o.Platform, _ = winutil.GetString(r, winutil.HKLM, c2r, "Platform")
		ch, _ := winutil.GetString(r, winutil.HKLM, c2r, "UpdateChannel")
		if ch == "" {
			ch, _ = winutil.GetString(r, winutil.HKLM, c2r, "CDNBaseUrl")
		}
		o.Channel = channelOf(ch)
		if p, ok := winutil.GetString(r, winutil.HKLM, c2r, "ProductReleaseIds"); ok {
			for _, x := range strings.Split(p, ",") {
				if x = strings.TrimSpace(x); x != "" {
					o.Products = append(o.Products, x)
				}
			}
		}
		if u, ok := winutil.GetString(r, winutil.HKLM, c2r, "UpdatesEnabled"); ok {
			b := !strings.EqualFold(u, "False")
			o.UpdatesEnabled = &b
		}
		if s, ok := winutil.GetString(r, winutil.HKLM, c2r, "SharedComputerLicensing"); ok && s == "1" {
			o.SharedLicense = true
		}
	}
	if vals, err := r.Values(winutil.HKCU, `Software\Microsoft\Office\16.0\Common\Licensing\LicensingNext`); err == nil {
		for _, v := range vals {
			if v.Name != "" && !strings.EqualFold(v.Name, "MigrationToV5Done") {
				o.LicensingNext = append(o.LicensingNext, v.Name)
			}
		}
		sort.Strings(o.LicensingNext)
	}
	seen := map[string]bool{}
	for _, base := range []string{`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`} {
		subs, _ := r.Subkeys(winutil.HKLM, base)
		for _, s := range subs {
			n, _ := winutil.GetString(r, winutil.HKLM, base+`\`+s, "DisplayName")
			if isOfficeSuite(n) && !seen[n] {
				seen[n] = true
				o.Installed = append(o.Installed, n)
			}
		}
	}
	sort.Strings(o.Installed)
	return o
}

var officeRe = regexp.MustCompile(`(?i)^Microsoft (Office (Standard|Professional|Home|Famille|Professionnel|LTSC|\d{4})|365|Office 365)`)

func isOfficeSuite(n string) bool {
	if officeRe.MatchString(n) {
		l := strings.ToLower(n)
		return !strings.Contains(l, "language pack") && !strings.Contains(l, "module linguistique") && !strings.Contains(l, "proofing") && !strings.Contains(l, "click-to-run")
	}
	return false
}

// utf16Strings extrait les chaînes UTF-16LE d'une valeur binaire.
func utf16Strings(b []byte) []string {
	var out []string
	var cur []uint16
	flush := func() {
		if len(cur) >= 4 {
			out = append(out, string(utf16.Decode(cur)))
		}
		cur = cur[:0]
	}
	for i := 0; i+1 < len(b); i += 2 {
		c := uint16(b[i]) | uint16(b[i+1])<<8
		if c >= 0x20 && c != 0xFFFF {
			cur = append(cur, c)
		} else {
			flush()
		}
	}
	flush()
	return out
}

// IsNetworkPath indique un chemin UNC (\\serveur\…).
func IsNetworkPath(p string) bool { return strings.HasPrefix(p, `\\`) && !strings.HasPrefix(p, `\\?\`) }

var dataFileRe = regexp.MustCompile(`(?i)\.(ost|pst)$`)

// ReadOutlook lit les profils et les fichiers de données qu'ils citent.
func ReadOutlook(r winutil.Registry) (Outlook, []string) {
	var o Outlook
	base := `Software\Microsoft\Office\16.0\Outlook`
	o.DefaultProfile, _ = winutil.GetString(r, winutil.HKCU, base, "DefaultProfile")
	profs, _ := r.Subkeys(winutil.HKCU, base+`\Profiles`)
	sort.Strings(profs)
	o.Profiles = profs
	var paths []string
	seen := map[string]bool{}
	for _, p := range profs {
		subs, _ := r.Subkeys(winutil.HKCU, base+`\Profiles\`+p)
		for _, s := range subs {
			vals, _ := r.Values(winutil.HKCU, base+`\Profiles\`+p+`\`+s)
			for _, v := range vals {
				cands := utf16Strings(v.Bin)
				if v.Str != "" {
					cands = append(cands, v.Str)
				}
				for _, c := range cands {
					if dataFileRe.MatchString(c) && strings.ContainsAny(c, `\`) && !seen[strings.ToLower(c)] {
						seen[strings.ToLower(c)] = true
						paths = append(paths, c)
					}
				}
			}
		}
	}
	// Compléments (utilisateur puis machine, 64 et 32 bits).
	add := map[string]bool{}
	for _, src := range []struct {
		root winutil.Root
		path string
	}{{winutil.HKCU, `Software\Microsoft\Office\Outlook\Addins`}, {winutil.HKLM, `SOFTWARE\Microsoft\Office\Outlook\Addins`}, {winutil.HKLM, `SOFTWARE\WOW6432Node\Microsoft\Office\Outlook\Addins`}} {
		subs, _ := r.Subkeys(src.root, src.path)
		for _, s := range subs {
			if add[strings.ToLower(s)] {
				continue
			}
			add[strings.ToLower(s)] = true
			a := Addin{ProgID: s, Machine: src.root == winutil.HKLM}
			a.Name, _ = winutil.GetString(r, src.root, src.path+`\`+s, "FriendlyName")
			if n, ok := winutil.GetInt(r, src.root, src.path+`\`+s, "LoadBehavior"); ok {
				a.LoadBehavior = int(n)
			}
			o.Addins = append(o.Addins, a)
		}
	}
	sort.Slice(o.Addins, func(i, j int) bool { return o.Addins[i].ProgID < o.Addins[j].ProgID })
	return o, paths
}

var (
	loadRe = regexp.MustCompile(`(?i)\(ms\)\s*:\s*(\d+)`)
	progRe = regexp.MustCompile(`(?im)^\s*ProgID\s*:\s*(\S+)`)
	nameRe = regexp.MustCompile(`(?im)^\s*Name\s*:\s*(.+?)\s*$`)
)

// AddinLoadTimes extrait des événements Outlook 45 le dernier temps de
// chargement par complément (ProgID, sinon nom).
func AddinLoadTimes(evs []winutil.Event) map[string]int {
	out := map[string]int{}
	for _, e := range evs { // du plus récent au plus ancien
		var text []string
		for _, v := range e.Data {
			text = append(text, v)
		}
		// Un événement 45 peut citer plusieurs compléments : découpage par bloc « Name: ».
		blob := strings.Join(text, "\n")
		for _, blk := range splitBlocks(blob) {
			m := loadRe.FindStringSubmatch(blk)
			if m == nil {
				continue
			}
			key := ""
			if p := progRe.FindStringSubmatch(blk); p != nil {
				key = p[1]
			} else if n := nameRe.FindStringSubmatch(blk); n != nil {
				key = n[1]
			}
			ms, _ := strconv.Atoi(m[1])
			if _, ok := out[strings.ToLower(key)]; key != "" && !ok {
				out[strings.ToLower(key)] = ms
			}
		}
	}
	return out
}

func splitBlocks(s string) []string {
	idx := nameRe.FindAllStringIndex(s, -1)
	if len(idx) <= 1 {
		return []string{s}
	}
	var out []string
	for i, p := range idx {
		end := len(s)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		out = append(out, s[p[0]:end])
	}
	return out
}
