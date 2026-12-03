package collect

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/maxb1906/socle/v2/winutil"
)

func u16(s string) []byte {
	var b []byte
	for _, c := range utf16.Encode([]rune(s)) {
		b = append(b, byte(c), byte(c>>8))
	}
	return append(b, 0, 0)
}

func fixture(t *testing.T) (Env, string) {
	dir := t.TempDir()
	r := winutil.NewMemRegistry()
	_ = r.Set(winutil.HKLM, c2r, winutil.SZ("VersionToReport", "16.0.18129.20158"))
	_ = r.Set(winutil.HKLM, c2r, winutil.SZ("Platform", "x64"))
	_ = r.Set(winutil.HKLM, c2r, winutil.SZ("CDNBaseUrl", "http://officecdn.microsoft.com/pr/55336b82-a18d-4dd6-b5f6-9e5095c314a6"))
	_ = r.Set(winutil.HKLM, c2r, winutil.SZ("ProductReleaseIds", "O365BusinessRetail,LanguagePack"))
	_ = r.Set(winutil.HKLM, c2r, winutil.SZ("UpdatesEnabled", "False"))
	un := `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	_ = r.Set(winutil.HKLM, un+`\O365BusinessRetail - fr-fr`, winutil.SZ("DisplayName", "Microsoft 365 Apps for business - fr-fr"))
	_ = r.Set(winutil.HKLM, un+`\{90140000-0011}`, winutil.SZ("DisplayName", "Microsoft Office Professional Plus 2010"))
	_ = r.Set(winutil.HKLM, un+`\{90140000-0015}`, winutil.SZ("DisplayName", "Microsoft Office Proofing Tools 2016 - Français"))
	ol := `Software\Microsoft\Office\16.0\Outlook`
	_ = r.Set(winutil.HKCU, ol, winutil.SZ("DefaultProfile", "Outlook"))
	_ = r.Set(winutil.HKCU, ol+`\Profiles\Outlook\0a0d020000000000c000000000000046`, winutil.Value{Name: "001f6610", Type: winutil.RegBinary, Bin: u16(`\\nas\perso\archives.pst`)})
	ost := filepath.Join(dir, "Local", "Microsoft", "Outlook", "jean@exemple.be.ost")
	_ = os.MkdirAll(filepath.Dir(ost), 0o755)
	_ = os.WriteFile(ost, []byte("x"), 0o644)
	_ = r.Set(winutil.HKCU, `Software\Microsoft\Office\Outlook\Addins\Acme.Sig`, winutil.DWORD("LoadBehavior", 2))
	_ = r.Set(winutil.HKCU, `Software\Microsoft\Office\Outlook\Addins\Acme.Sig`, winutil.SZ("FriendlyName", "Acme Signatures"))
	_ = r.Set(winutil.HKLM, `SOFTWARE\Microsoft\Office\Outlook\Addins\Slow.Connect`, winutil.DWORD("LoadBehavior", 3))
	od := filepath.Join(dir, "OneDrive - Exemple")
	_ = r.Set(winutil.HKCU, `Software\Microsoft\OneDrive\Accounts\Business1`, winutil.SZ("UserFolder", od))
	_ = r.Set(winutil.HKCU, `Software\Microsoft\OneDrive\Accounts\Business1`, winutil.SZ("UserEmail", "jean@exemple.be"))
	usf := `Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`
	_ = r.Set(winutil.HKCU, usf, winutil.Value{Name: "Desktop", Type: winutil.RegExpandSZ, Str: od + `\Bureau`})
	_ = r.Set(winutil.HKCU, usf, winutil.Value{Name: "Personal", Type: winutil.RegExpandSZ, Str: `%USERPROFILE%\Documents`})
	for _, n := range []string{"ok.docx", "Rapport: final.docx", "CON.txt", "~$Budget.xlsx", "note ", "sub/desktop.ini"} {
		p := filepath.Join(od, n)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, nil, 0o644)
	}
	ev := &winutil.FakeEvents{Events: []winutil.Event{{Channel: "Application", Provider: "Outlook", ID: 45, Time: time.Now(),
		Data: map[string]string{"param1": "Outlook a chargé le(s) complément(s) suivant(s) :\n\nName: Slow Connector\nDescription: x\nProgID: Slow.Connect\nGUID: {x}\nLoad Behavior: 3\nHKLM: 1\nLocation: C:\\x.dll\nLoad Time (ms): 2350\n\nName: Fast\nProgID: Fast.One\nLoad Time (ms): 12"}}}}
	return Env{Reg: r, Events: ev, Processes: func() ([]string, error) { return []string{"explorer.exe"}, nil },
		LocalAppData: filepath.Join(dir, "Local"), AppData: filepath.Join(dir, "Roaming"), UserProfile: dir,
		ScanMax: 1000, ScanTimeout: 10 * time.Second, Days: 14}, od
}

func TestCollect(t *testing.T) {
	env, od := fixture(t)
	s := Collect(env, true)
	o := s.Office
	if !o.ClickToRun || o.Channel != "MonthlyEnterprise" || o.UpdatesEnabled == nil || *o.UpdatesEnabled || len(o.Installed) != 2 {
		t.Fatalf("office %+v", o)
	}
	if len(s.Outlook.Files) != 2 || !s.Outlook.Files[0].Network || !s.Outlook.Files[1].Found {
		t.Fatalf("fichiers %+v", s.Outlook.Files)
	}
	var slow, sig bool
	for _, a := range s.Outlook.Addins {
		if a.ProgID == "Slow.Connect" && a.LoadMS == 2350 && a.Machine {
			slow = true
		}
		if a.ProgID == "Acme.Sig" && a.LoadBehavior == 2 && a.Name == "Acme Signatures" {
			sig = true
		}
	}
	if !slow || !sig {
		t.Fatalf("compléments %+v", s.Outlook.Addins)
	}
	d := s.OneDrive
	if len(d.Accounts) != 1 || d.Running == nil || *d.Running || !d.KFM["Desktop"] || d.KFM["Documents"] {
		t.Fatalf("onedrive %+v", d)
	}
	if d.ScannedIn != od || !d.Complete || d.IssueN["invalid-char"] != 1 || d.IssueN["reserved"] != 1 || d.IssueN["lockfile"] != 1 || d.IssueN["trailing"] != 1 {
		t.Fatalf("balayage %+v", d)
	}
}

func TestNameIssue(t *testing.T) {
	for n, want := range map[string]string{"a.docx": "", "a?b": "invalid-char", "LPT1": "reserved", "com3.log": "reserved", ".lock": "reserved",
		"x_vti_y": "reserved", "dossier.": "trailing", " a": "trailing", "~$doc.docx": "lockfile", "desktop.ini": "", "console.txt": ""} {
		if got := NameIssue(n); got != want {
			t.Errorf("%q : %q, attendu %q", n, got, want)
		}
	}
}

func TestScanLimit(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 10; i++ {
		_ = os.WriteFile(filepath.Join(dir, string(rune('a'+i))), nil, 0o644)
	}
	var od OneDrive
	Scan(&od, dir, 3, time.Second)
	if od.Complete || od.Scanned != 3 {
		t.Fatalf("%+v", od)
	}
}
