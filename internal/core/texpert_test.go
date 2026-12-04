package core

import (
	"os"
	"strings"
	"testing"

	"overtex/internal/latex"
	"overtex/internal/texpert"
)

func TestS12_Core(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "TX", "artigo")
	src, _ := s.ReadFile(p.ID, p.Main)
	src = strings.Replace(src, `\end{document}`, "A velocidade v_0 é alta.\n\\end{document}", 1)
	s.WriteFile(p.ID, p.Main, src)
	n := strings.Count(src[:strings.Index(src, "A velocidade")], "\n") + 1

	as, err := s.Advise(p.ID, []latex.Issue{{Severity: "error", File: p.Main, Line: n, Message: "Missing $ inserted."}, {Message: "Undefined control sequence.", Context: `\toprule`}})
	if err != nil || len(as) != 2 || as[0].Fix == nil || as[1].Fix == nil {
		t.Fatalf("%+v %v", as, err)
	}
	if err := s.ApplyFix(p.ID, *as[0].Fix); err != nil {
		t.Fatal(err)
	}
	got, _ := s.ReadFile(p.ID, p.Main)
	if !strings.Contains(got, "A velocidade $v_0$ é alta.") {
		t.Error(got)
	}
	if err := s.ApplyFix(p.ID, *as[0].Fix); err == nil {
		t.Error("aplicar de novo deve falhar (trecho mudou)")
	}
	if err := s.ApplyFix(p.ID, *as[1].Fix); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ReadFile(p.ID, p.Main); !strings.Contains(got, `\usepackage{booktabs}`) {
		t.Error("booktabs")
	}
	if err := s.ApplyFix(p.ID, texpert.Fix{File: "../x", Line: 1, Old: "a", New: "b"}); err == nil {
		t.Error("caminho inválido")
	}
	if r, err := s.Review(p.ID, p.Main); err != nil || r == nil {
		t.Fatal(r, err)
	}
}

func TestS12_CA4_FixAll(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "TX2", "artigo")
	src, _ := s.ReadFile(p.ID, p.Main)
	src = strings.Replace(src, `\end{document}`, "Ele disse \"oi\"... e 50% riu.\n\\end{document}", 1)
	s.WriteFile(p.ID, p.Main, src)
	n, err := s.FixAll(p.ID, p.Main)
	if err != nil || n < 2 {
		t.Fatal(n, err)
	}
	got, _ := s.ReadFile(p.ID, p.Main)
	if !strings.Contains(got, "Ele disse ``oi''\\ldots{} e 50\\% riu.") {
		t.Error(got)
	}
	if r, _ := s.Review(p.ID, p.Main); len(r) != 0 {
		t.Errorf("%+v", r)
	}
}

// \ref para \label que está num capítulo fora do documento (\input comentado).
func TestRotuloEmArquivoForaDoDocumento(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Orf", "artigo")
	src, _ := s.ReadFile(p.ID, p.Main)
	src = strings.Replace(src, `\end{document}`, "%\\input{cap/fora}\nVer \\ref{sec:fora}.\n\\end{document}", 1)
	s.WriteFile(p.ID, p.Main, src)
	s.WriteFile(p.ID, "cap/fora.tex", "\\section{Fora}\\label{sec:fora}\n")
	is := latex.Issue{Severity: "warning", File: p.Main, Message: "Reference `sec:fora' on page 1 undefined on input line 3."}
	as, err := s.Advise(p.ID, []latex.Issue{is})
	if err != nil || !strings.Contains(as[0].Explanation, "cap/fora.tex") {
		t.Fatalf("%+v %v", as, err)
	}
	src = strings.Replace(src, "%\\input{cap/fora}", "\\input{cap/fora}", 1)
	s.WriteFile(p.ID, p.Main, src)
	if as, _ := s.Advise(p.ID, []latex.Issue{is}); strings.Contains(as[0].Explanation, "cap/fora.tex") {
		t.Errorf("arquivo incluído: %s", as[0].Explanation)
	}
}

// S31 CA3/CA5: a explicação diz o que o botão fará; sem como instalar, mostra o comando.
func TestS31_ExplicaInstalacao(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Dep", "artigo")
	is := latex.Issue{Severity: "error", Message: "Package babel Error: Unknown option 'italian'. Either you misspelled it or the language definition file italian.ldf was not found."}
	s.Tools.LookSystem = func(n string) (string, error) { return "/usr/bin/" + n, nil }
	as, _ := s.Advise(p.ID, []latex.Issue{is})
	if as[0].Fix == nil || !strings.Contains(as[0].Explanation, "pedir sua senha") || !strings.Contains(as[0].Explanation, "texlive-lang-italian") {
		t.Fatalf("%+v", as[0])
	}
	s.Tools.LookSystem = func(n string) (string, error) { return "", os.ErrNotExist }
	as, _ = s.Advise(p.ID, []latex.Issue{is})
	if as[0].Fix != nil || !strings.Contains(as[0].Explanation, "sudo apt install texlive-lang-italian") {
		t.Fatalf("%+v", as[0])
	}
	if err := s.InstallDep("nao-existe.sty", ""); err == nil {
		t.Error("arquivo fora da tabela")
	}
}
