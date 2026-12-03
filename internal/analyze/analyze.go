// Package analyze tire les constats du relevé Office/Outlook/OneDrive.
package analyze

import (
	"strings"

	"github.com/maxb1906/plumier/internal/collect"
	"github.com/maxb1906/plumier/internal/kit"
	_ "github.com/maxb1906/plumier/internal/loc" // catalogues
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

// Seuils.
const (
	GB            = int64(1) << 30
	DataWarn      = 25 * GB
	DataProblem   = 45 * GB // limite par défaut d'Outlook : 50 Go
	AddinSlowMS   = 1000    // Outlook désactive un complément plus lent (résilience)
	CacheBig      = 1 * GB
	issueExamples = 3
)

// Analyze renvoie les constats.
func Analyze(l i18n.Localizer, s *collect.State) []report.Finding {
	f := &kit.Finder{L: l, Source: "plumier"}
	office(f, s)
	outlook(f, s)
	onedrive(f, s)
	for _, c := range s.Caches {
		if c.Size >= CacheBig {
			x := f.Add("plumier.cache.big", report.SevInfo, "plumier.f.cache.big", c.Name, kit.Human(c.Size))
			x.Subject = c.Dir
		}
	}
	if len(f.Out) == 0 {
		f.Add("plumier.ok", report.SevOK, "plumier.f.ok")
	}
	return f.Out
}

func office(f *kit.Finder, s *collect.State) {
	o := s.Office
	if !o.ClickToRun && len(o.Installed) == 0 {
		f.Add("plumier.office.none", report.SevInfo, "plumier.f.office.none")
		return
	}
	if len(o.Installed) >= 2 {
		x := f.Add("plumier.office.multiple", report.SevWarning, "plumier.f.office.multiple", len(o.Installed))
		x.Subject = strings.Join(o.Installed, " ; ")
	}
	if o.UpdatesEnabled != nil && !*o.UpdatesEnabled {
		f.Add("plumier.office.updates.disabled", report.SevWarning, "plumier.f.updates.disabled")
	}
	subscription := false
	for _, p := range o.Products {
		if strings.HasPrefix(strings.ToLower(p), "o365") {
			subscription = true
		}
	}
	if o.ClickToRun && subscription && !o.SharedLicense && len(o.LicensingNext) == 0 {
		f.Add("plumier.license.none", report.SevWarning, "plumier.f.license.none")
	}
}

func outlook(f *kit.Finder, s *collect.State) {
	o := s.Outlook
	for _, d := range o.Files {
		ext := strings.ToLower(d.Path[max(0, len(d.Path)-3):])
		switch {
		case d.Network && ext == "pst":
			x := f.Add("plumier.pst.network", report.SevProblem, "plumier.f.pst.network")
			x.Subject = d.Path
		case !d.Network && !d.Found:
			x := f.Add("plumier.datafile.missing", report.SevWarning, "plumier.f.datafile.missing")
			x.Subject = d.Path
		case d.Size >= DataProblem:
			x := f.Add("plumier."+ext+".full", report.SevProblem, "plumier.f.data.full", kit.Human(d.Size))
			x.Subject = d.Path
		case d.Size >= DataWarn:
			x := f.Add("plumier."+ext+".big", report.SevWarning, "plumier.f.data.big", kit.Human(d.Size))
			x.Subject = d.Path
		}
	}
	var disabled []string
	for _, a := range o.Addins {
		name := a.Name
		if name == "" {
			name = a.ProgID
		}
		if a.LoadMS > AddinSlowMS {
			x := f.Add("plumier.addin.slow", report.SevWarning, "plumier.f.addin.slow", name, a.LoadMS)
			x.Subject = a.ProgID
		}
		if a.LoadBehavior == 2 {
			disabled = append(disabled, name)
		}
	}
	if len(disabled) > 0 {
		x := f.Add("plumier.addin.disabled", report.SevInfo, "plumier.f.addin.disabled", len(disabled))
		x.Subject = strings.Join(disabled, ", ")
	}
}

// Sévérité par type de problème de nom OneDrive.
var issueSev = map[string]report.Severity{
	"invalid-char": report.SevProblem, "reserved": report.SevProblem, "long": report.SevProblem, "big": report.SevProblem,
	"trailing": report.SevWarning, "local-long": report.SevWarning, "lockfile": report.SevInfo,
}

func onedrive(f *kit.Finder, s *collect.State) {
	od := s.OneDrive
	if len(od.Accounts) == 0 {
		f.Add("plumier.onedrive.none", report.SevInfo, "plumier.f.onedrive.none")
		return
	}
	if od.Running != nil && !*od.Running {
		f.Add("plumier.onedrive.notrunning", report.SevProblem, "plumier.f.onedrive.notrunning")
	}
	in, out := 0, []string{}
	for _, k := range []string{"Desktop", "Documents", "Pictures"} {
		if v, ok := od.KFM[k]; ok {
			if v {
				in++
			} else {
				out = append(out, k)
			}
		}
	}
	if in > 0 && len(out) > 0 {
		x := f.Add("plumier.onedrive.kfm.partial", report.SevInfo, "plumier.f.kfm.partial", strings.Join(out, ", "))
		x.Subject = strings.Join(out, ", ")
	}
	for _, kind := range []string{"invalid-char", "reserved", "long", "big", "trailing", "local-long", "lockfile"} {
		n := od.IssueN[kind]
		if n == 0 {
			continue
		}
		var ex []string
		for _, is := range od.Issues {
			if is.Kind == kind && len(ex) < issueExamples {
				ex = append(ex, is.Path)
			}
		}
		x := f.Add("plumier.onedrive.name."+kind, issueSev[kind], "plumier.f.name."+kind, n)
		x.Subject = strings.Join(ex, " ; ")
	}
}
