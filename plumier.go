// Package plumier est l'outil de diagnostic Office, Outlook, Teams et
// OneDrive de la suite Casse (cadrage docs/cadrages/plumier.md). Lecture
// seule : le balayage OneDrive ne lit que les entrées de répertoire.
package plumier

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"strconv"
	"strings"

	"github.com/maxb1906/plumier/internal/analyze"
	"github.com/maxb1906/plumier/internal/collect"
	"github.com/maxb1906/plumier/internal/kit"
	_ "github.com/maxb1906/plumier/internal/loc" // catalogues
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/report"
	"github.com/maxb1906/socle/v2/suite"
)

//go:embed frontend
var frontend embed.FS

// Env fournit l'environnement du poste (remplaçable dans les tests).
var Env = collect.SystemEnv

// Tool renvoie la définition de Plumier.
func Tool() *app.Tool {
	fe, _ := fs.Sub(frontend, "frontend")
	footprint := suite.T3("Lecture seule (registre, journal Application, tailles de fichiers ; aucun fichier OneDrive ouvert ni téléchargé).",
		"Alleen lezen (register, toepassingslogboek, bestandsgroottes; geen OneDrive-bestand geopend of gedownload).",
		"Read-only (registry, Application log, file sizes; no OneDrive file opened or downloaded).")
	return &app.Tool{ID: "plumier", Suite: "casse", TitleKey: "plumier.title", Assets: fe, Width: 1180, Height: 800,
		Commands: []app.Command{
			{Name: "check", Summary: "plumier.cmd.check", Usage: "[--scan]", Run: cmdCheck},
			{Name: "scan", Summary: "plumier.cmd.scan", Usage: "<dossier>", Run: cmdScan},
		},
		Methods: map[string]app.Method{
			"check": func(c *app.Context, a json.RawMessage) (any, error) {
				var x struct {
					Scan bool `json:"scan"`
				}
				if err := app.Decode(a, &x); err != nil {
					return nil, err
				}
				r := Check(c, x.Scan)
				c.FinishReport(r)
				return r, nil
			},
		},
		Contract: &app.Contract{Domain: "bureautique", Scope: suite.ScopeMachine, Profiles: []app.Profile{
			{Profile: suite.Profile{ID: "bilan", Label: suite.T3("Office, Outlook et OneDrive", "Office, Outlook en OneDrive", "Office, Outlook and OneDrive"),
				Admin: suite.AdminNo, DurationS: 20, Footprint: footprint},
				Run: func(c *app.Context, _ *suite.Request) (*report.Report, error) { return Check(c, false), nil }},
			{Profile: suite.Profile{ID: "complet", Label: suite.T3("Office, Outlook et OneDrive avec balayage OneDrive", "Office, Outlook en OneDrive met OneDrive-scan", "Office, Outlook and OneDrive with OneDrive scan"),
				Admin: suite.AdminNo, DurationS: 90, Footprint: footprint},
				Run: func(c *app.Context, _ *suite.Request) (*report.Report, error) { return Check(c, true), nil }},
		}},
	}
}

func cmdCheck(c *app.Context, args []string) (*report.Report, error) {
	fl := flag.NewFlagSet("check", flag.ContinueOnError)
	scan := fl.Bool("scan", false, "")
	rest, err := app.ParseFlags(fl, args)
	if err != nil {
		return nil, app.Usagef("check: %v", err)
	}
	if len(rest) > 0 {
		return nil, app.Usagef("check: argument inattendu %q", rest[0])
	}
	return Check(c, *scan), nil
}

func cmdScan(c *app.Context, args []string) (*report.Report, error) {
	if len(args) != 1 {
		return nil, app.Usagef("scan <dossier>")
	}
	env := Env()
	od := collect.OneDrive{Accounts: []collect.OneDriveAccount{{Kind: "dir", Folder: args[0]}}}
	collect.Scan(&od, args[0], env.ScanMax, env.ScanTimeout)
	s := &collect.State{OneDrive: od}
	r := c.NewReport("plumier.report.scan")
	for _, f := range analyze.Analyze(c.L, s) {
		if strings.HasPrefix(f.Code, "plumier.onedrive.name.") || f.Code == "plumier.ok" {
			r.Add(f)
		}
	}
	issues(c, r, s)
	if !od.Complete {
		r.AddLimit(c.T("plumier.limit.scan", od.Scanned))
	}
	_ = r.SetData(od)
	return r, nil
}

// Check produit le rapport complet.
func Check(c *app.Context, scan bool) *report.Report {
	s := collect.Collect(Env(), scan)
	r := c.NewReport("plumier.report.check")
	for _, f := range analyze.Analyze(c.L, s) {
		r.Add(f)
	}
	sections(c, r, s)
	for k, e := range s.Errors {
		r.AddLimit(c.T("plumier.limit.collect", k, e))
	}
	switch {
	case !scan && len(s.OneDrive.Accounts) > 0:
		r.AddLimit(c.T("plumier.limit.noscan"))
	case scan && s.OneDrive.ScannedIn != "" && !s.OneDrive.Complete:
		r.AddLimit(c.T("plumier.limit.scan", s.OneDrive.Scanned))
	}
	r.AddLimit(c.T("plumier.limit.license"))
	r.AddLimit(c.T("plumier.limit.odl"))
	_ = r.SetData(s)
	return r
}

func yn(c *app.Context, b bool) string {
	if b {
		return c.T("app.yes")
	}
	return c.T("app.no")
}

func sections(c *app.Context, r *report.Report, s *collect.State) {
	o := s.Office
	kv := [][2]string{{c.T("plumier.k.c2r"), yn(c, o.ClickToRun)}, {c.T("plumier.k.version"), o.Version}, {c.T("plumier.k.platform"), o.Platform},
		{c.T("plumier.k.channel"), o.Channel}, {c.T("plumier.k.products"), strings.Join(o.Products, ", ")},
		{c.T("plumier.k.shared"), yn(c, o.SharedLicense)}, {c.T("plumier.k.licenses"), strings.Join(o.LicensingNext, ", ")},
		{c.T("plumier.k.installed"), strings.Join(o.Installed, " ; ")}}
	if o.UpdatesEnabled != nil {
		kv = append(kv, [2]string{c.T("plumier.k.updates"), yn(c, *o.UpdatesEnabled)})
	}
	r.AddSection(report.Section{ID: "office", Title: c.T("plumier.s.office"), KV: kv})
	ft := report.Table{Columns: []string{c.T("plumier.c.file"), c.T("plumier.c.size"), c.T("plumier.c.where")}}
	for _, f := range s.Outlook.Files {
		where := c.T("plumier.where.local")
		size := kit.Human(f.Size)
		if f.Network {
			where, size = c.T("plumier.where.network"), ""
		} else if !f.Found {
			where, size = c.T("plumier.where.missing"), ""
		}
		ft.Rows = append(ft.Rows, []string{f.Path, size, where})
	}
	at := report.Table{Columns: []string{c.T("plumier.c.addin"), "ProgID", c.T("plumier.c.behavior"), c.T("plumier.c.loadms")}}
	for _, a := range s.Outlook.Addins {
		ms := ""
		if a.LoadMS > 0 {
			ms = strconv.Itoa(a.LoadMS)
		}
		at.Rows = append(at.Rows, []string{a.Name, a.ProgID, strconv.Itoa(a.LoadBehavior), ms})
	}
	r.AddSection(report.Section{ID: "outlook", Title: c.T("plumier.s.outlook"),
		KV:     [][2]string{{c.T("plumier.k.profiles"), strings.Join(s.Outlook.Profiles, ", ")}, {c.T("plumier.k.default"), s.Outlook.DefaultProfile}},
		Tables: []report.Table{ft, at}})
	od := s.OneDrive
	ot := report.Table{Columns: []string{c.T("plumier.c.account"), c.T("plumier.c.folder")}}
	for _, a := range od.Accounts {
		ot.Rows = append(ot.Rows, []string{strings.TrimSpace(a.Kind + " " + a.Email + " " + a.Tenant), a.Folder})
	}
	var kfm []string
	for _, k := range []string{"Desktop", "Documents", "Pictures"} {
		if v, ok := od.KFM[k]; ok {
			kfm = append(kfm, k+" : "+yn(c, v))
		}
	}
	okv := [][2]string{{c.T("plumier.k.kfm"), strings.Join(kfm, ", ")}}
	if od.Running != nil {
		okv = append(okv, [2]string{c.T("plumier.k.running"), yn(c, *od.Running)})
	}
	if od.ScannedIn != "" {
		okv = append(okv, [2]string{c.T("plumier.k.scanned"), strconv.Itoa(od.Scanned)})
	}
	r.AddSection(report.Section{ID: "onedrive", Title: c.T("plumier.s.onedrive"), KV: okv, Tables: []report.Table{ot}})
	issues(c, r, s)
	ct := report.Table{Columns: []string{c.T("plumier.c.cache"), c.T("plumier.c.size"), c.T("plumier.c.folder")}}
	for _, x := range s.Caches {
		ct.Rows = append(ct.Rows, []string{x.Name, kit.Human(x.Size), x.Dir})
	}
	r.AddSection(report.Section{ID: "caches", Title: c.T("plumier.s.caches"), Tables: []report.Table{ct}})
}

func issues(c *app.Context, r *report.Report, s *collect.State) {
	if len(s.OneDrive.Issues) == 0 {
		return
	}
	it := report.Table{Columns: []string{c.T("plumier.c.kind"), c.T("plumier.c.path")}}
	for _, is := range s.OneDrive.Issues {
		it.Rows = append(it.Rows, []string{c.T("plumier.kind." + is.Kind), is.Path})
	}
	r.AddSection(report.Section{ID: "issues", Title: c.T("plumier.s.issues"), Tables: []report.Table{it}})
}
