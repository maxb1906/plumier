package analyze

import (
	"strings"
	"testing"

	"github.com/maxb1906/plumier/internal/collect"
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

func TestAnalyze(t *testing.T) {
	f, no := false, false
	s := &collect.State{
		Office: collect.Office{ClickToRun: true, Products: []string{"O365BusinessRetail"}, UpdatesEnabled: &f, Installed: []string{"Microsoft 365", "Microsoft Office 2010"}},
		Outlook: collect.Outlook{Files: []collect.DataFile{
			{Path: `\\nas\a.pst`, Network: true}, {Path: `C:\x\b.ost`, Found: true, Size: 30 * GB}, {Path: `C:\x\c.pst`, Found: true, Size: 48 * GB}, {Path: `C:\x\d.pst`}},
			Addins: []collect.Addin{{ProgID: "Slow", LoadMS: 2000}, {ProgID: "Off", LoadBehavior: 2}}},
		OneDrive: collect.OneDrive{Accounts: []collect.OneDriveAccount{{Kind: "Business1"}}, Running: &no,
			KFM:    map[string]bool{"Desktop": true, "Documents": false},
			IssueN: map[string]int{"invalid-char": 2, "lockfile": 1}, Issues: []collect.Issue{{Kind: "invalid-char", Path: "a:b"}}},
		Caches: []collect.Cache{{Name: "Teams", Size: 2 * GB}},
	}
	got := map[string]report.Severity{}
	for _, x := range Analyze(i18n.For("fr"), s) {
		got[x.Code] = x.Severity
		if strings.HasPrefix(x.Title, "plumier.") {
			t.Errorf("non traduit : %s", x.Title)
		}
	}
	want := map[string]report.Severity{
		"plumier.office.multiple": report.SevWarning, "plumier.office.updates.disabled": report.SevWarning, "plumier.license.none": report.SevWarning,
		"plumier.pst.network": report.SevProblem, "plumier.ost.big": report.SevWarning, "plumier.pst.full": report.SevProblem,
		"plumier.datafile.missing": report.SevWarning, "plumier.addin.slow": report.SevWarning, "plumier.addin.disabled": report.SevInfo,
		"plumier.onedrive.notrunning": report.SevProblem, "plumier.onedrive.kfm.partial": report.SevInfo,
		"plumier.onedrive.name.invalid-char": report.SevProblem, "plumier.onedrive.name.lockfile": report.SevInfo, "plumier.cache.big": report.SevInfo,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s : %q, attendu %q", k, got[k], v)
		}
	}
}

func TestAnalyzeNone(t *testing.T) {
	fs := Analyze(i18n.For("nl"), &collect.State{})
	if len(fs) != 2 || fs[0].Code != "plumier.office.none" || fs[1].Code != "plumier.onedrive.none" {
		t.Fatalf("%+v", fs)
	}
}
