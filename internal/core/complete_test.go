package core

import (
	"strings"
	"testing"
)

func TestS19_Completions(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Comp", "abntex2")
	src, _ := s.ReadFile(p.ID, p.Main)
	src = strings.Replace(src, `\begin{document}`, "\\newcommand{\\meutermo}[1]{#1}\n\\newenvironment{caixa}{}{}\n\\begin{document}", 1)
	s.WriteFile(p.ID, p.Main, src)
	c, err := s.Completions(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	has := func(list []string, want string) bool {
		for _, x := range list {
			if x == want {
				return true
			}
		}
		return false
	}
	var cmds, envs, lbls, cites []string
	for _, x := range c.Commands {
		cmds = append(cmds, x.Label)
		if x.Label == `\meutermo` && x.Snippet != `\meutermo{${}}` {
			t.Errorf("snippet %q", x.Snippet)
		}
	}
	for _, x := range c.Environments {
		envs = append(envs, x.Label)
	}
	for _, x := range c.Labels {
		lbls = append(lbls, x.Label)
	}
	for _, x := range c.Citations {
		cites = append(cites, x.Label)
	}
	if !has(cmds, `\meutermo`) || !has(cmds, `\textbf`) || !has(envs, "caixa") || !has(envs, "itemize") {
		t.Errorf("%v %v", cmds[:3], envs)
	}
	if !has(lbls, "cap:introducao") || len(cites) == 0 {
		t.Errorf("%v %v", lbls, cites)
	}
}
