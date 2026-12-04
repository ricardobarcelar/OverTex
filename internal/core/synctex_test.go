package core

import (
	"os/exec"
	"strings"
	"testing"
)

func TestS17_CA1_CA2_SyncTeX(t *testing.T) {
	for _, b := range []string{"latexmk", "synctex"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("sem " + b)
		}
	}
	s := newSvc(t)
	p := create(t, s, "Sync", "artigo")
	if _, err := s.SyncToPDF(p.ID, p.Main, 1); err == nil {
		t.Error("sem PDF devia falhar")
	}
	if r, err := s.Compile(p.ID); err != nil || r.PDF == "" {
		t.Fatalf("%+v %v", r, err)
	}
	src, _ := s.ReadFile(p.ID, p.Main)
	n := strings.Count(src[:strings.Index(src, `\section{`)], "\n") + 1
	box, err := s.SyncToPDF(p.ID, p.Main, n)
	if err != nil || box.Page < 1 || box.W <= 0 {
		t.Fatalf("%+v %v", box, err)
	}
	got, err := s.SyncToSource(p.ID, box.Page, box.X+5, box.Y+box.H/2)
	if err != nil || got.File != p.Main || got.Line < n-1 || got.Line > n+1 {
		t.Fatalf("%+v %v (linha %d)", got, err, n)
	}
}
