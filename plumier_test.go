package plumier

import (
	"testing"
	"time"

	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/suite/conformance"
)

func TestLocales(t *testing.T) {
	if m := i18n.Default.Missing(); len(m) > 0 {
		t.Fatal(m)
	}
	if m := i18n.Default.FormatMismatch(); len(m) > 0 {
		t.Fatal(m)
	}
}

func TestSuiteConformance(t *testing.T) {
	exe := conformance.Build(t, "./cmd/plumier", "")
	conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "plumier", Deadline: time.Minute})
}
