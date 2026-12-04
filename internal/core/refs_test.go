package core

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"overtex/internal/bib"
)

func TestS08_CA1_CA2_References(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	if _, err := s.ImportBibTeX("d", "@article{a19, author={Gonçalves, Ana}, title={T}, year={2019}}\n@book{b20, author={Lima, B}, title={2019 dias}, year={2020}}"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.References("d", "2019", "year")
	if len(got) != 1 || got[0].Key != "a19" {
		t.Errorf("ano: %+v", got)
	}
	got, _ = s.References("d", "goncalves", "author")
	if len(got) != 1 {
		t.Errorf("autor: %+v", got)
	}
	all, _ := s.References("d", "", "all")
	if len(all) != 3 { // exemplo2024 do template + 2
		t.Errorf("todas: %d", len(all))
	}
}

func TestS08_CA3_AddReferenceNoBibDoPrincipal(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2") // \bibliography{referencias}
	e, err := s.AddReference("d", bib.Entry{Type: "Article", Fields: map[string]string{
		"author": "Souza, Carla", "title": "Redes", "journal": "RBC", "year": "2022", "volume": " ",
	}})
	if err != nil || e.Key != "souza2022" || e.File != "referencias.bib" {
		t.Fatal(e, err)
	}
	src, _ := s.ReadFile("d", "referencias.bib")
	if !strings.Contains(src, "}\n\n@article{souza2022,\n  author  = {Souza, Carla},") || strings.Contains(src, "volume") {
		t.Errorf("%s", src)
	}
	e2, _ := s.AddReference("d", bib.Entry{Type: "book", Fields: map[string]string{"author": "Souza, Carla", "title": "Outro", "year": "2022"}})
	if e2.Key != "souza2022a" {
		t.Error(e2.Key)
	}
	if _, err := s.AddReference("d", bib.Entry{Type: "book"}); err == nil {
		t.Error("sem título aceito")
	}
	// sem \bibliography e sem .bib → cria referencias.bib
	p, _ := s.CreateProject("Sem", []UploadFile{{Name: "main.tex", Data: []byte(doc)}})
	e3, _ := s.AddReference(p.ID, bib.Entry{Type: "misc", Fields: map[string]string{"title": "Site"}})
	if e3.File != "referencias.bib" {
		t.Error(e3.File)
	}
}

func TestS08_CA6_ImportRenomeiaRepetida(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	keys, err := s.ImportBibTeX("d", "@book{exemplo2024, author={Outro, A}, title={X}, year={2024}}\n@misc{novo, title={Y}}")
	if err != nil || len(keys) != 2 || keys[0] != "outro2024" || keys[1] != "novo" {
		t.Fatal(keys, err)
	}
	if _, err := s.ImportBibTeX("d", "nada aqui"); err == nil {
		t.Error("texto inválido aceito")
	}
}

func TestS08_CA7_LookupDOI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") == "" || !strings.HasPrefix(r.URL.Path, "/10.1234/") {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(` @article{Silva_2020, title={Um Artigo}, author={Silva, Ana}, journal={RBC}, year={2020}}`))
	}))
	defer srv.Close()
	s := newSvc(t)
	s.DOIBase = srv.URL
	e, err := s.LookupDOI("https://doi.org/10.1234/abc.5")
	if err != nil || e.Fields["title"] != "Um Artigo" || e.Fields["doi"] != "10.1234/abc.5" {
		t.Fatal(e, err)
	}
	if _, err := s.LookupDOI("10.9999/naoexiste"); err == nil || !strings.Contains(err.Error(), "não encontrado") {
		t.Error(err)
	}
	if _, err := s.LookupDOI("abc"); err == nil || !strings.Contains(err.Error(), "inválido") {
		t.Error(err)
	}
}

func TestS08_CA4_CiteCommands(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	if c, _ := s.CiteCommands("d"); c.InText != `\citeonline` || c.Paren != `\cite` {
		t.Error(c)
	}
	create(t, s, "A", "artigo")
	if c, _ := s.CiteCommands("a"); c.InText != `\cite` {
		t.Error(c)
	}
	p, _ := s.CreateProject("B", []UploadFile{{Name: "main.tex", Data: []byte("\\documentclass{article}\n\\usepackage[style=abnt]{biblatex}\n\\begin{document}\\end{document}")}})
	if c, _ := s.CiteCommands(p.ID); c.Paren != `\parencite` {
		t.Error(c)
	}
}

func TestS08_CA5_LabelsECrossRef(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	tab := "\\begin{table}[htbp]\n  \\centering\n  \\caption{Notas dos alunos}\n  \\label{tab:notas}\n  \\begin{tabular}{l}\n  x\n  \\end{tabular}\n\\end{table}\n" +
		"\\begin{figure}\n\\includegraphics{a}\n\\caption{Mapa}\n\\label{mapa}\n\\end{figure}\n" +
		"\\begin{equation}\nx\n\\label{eq:um}\n\\end{equation}\n\\section{Resultados}\\label{sec:res}\n"
	s.WriteFile("d", "capitulos/metodologia.tex", tab)
	labels, _ := s.Labels("d")
	byKey := map[string]Label{}
	for _, l := range labels {
		byKey[l.Key] = l
	}
	if l := byKey["tab:notas"]; l.Kind != "table" || l.Context != "Notas dos alunos" || l.File != "capitulos/metodologia.tex" || l.Line != 4 {
		t.Errorf("%+v", l)
	}
	if l := byKey["mapa"]; l.Kind != "figure" || l.Context != "Mapa" {
		t.Errorf("%+v", l)
	}
	if l := byKey["cap:introducao"]; l.Kind != "chapter" || l.Context != "Introdução" {
		t.Errorf("%+v", l)
	}
	if l := byKey["sec:res"]; l.Kind != "section" || l.Context != "Resultados" {
		t.Errorf("%+v", l)
	}
	for key, want := range map[string]string{
		"tab:notas": `Tabela~\ref{tab:notas}`, "eq:um": `Equação~\eqref{eq:um}`, "mapa": `Figura~\ref{mapa}`,
	} {
		if got, _ := s.BuildCrossRef("d", key); got != want {
			t.Errorf("%s: %s", key, got)
		}
	}
	create(t, s, "En", "artigo") // babel brazil → pt
	p, _ := s.CreateProject("Eng", []UploadFile{{Name: "main.tex", Data: []byte("\\documentclass{article}\n\\begin{document}\n\\begin{figure}\\label{fig:a}\\end{figure}\n\\end{document}")}})
	if got, _ := s.BuildCrossRef(p.ID, "fig:a"); got != `Figure~\ref{fig:a}` {
		t.Error(got)
	}
}

func TestS08_CA8_CheckReferences(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	s.WriteFile("d", "capitulos/conclusao.tex", "\\chapter{Conclusão}\nVer \\cite{exemplo2024,inexistente} e \\ref{nada} e \\ref{cap:introducao}.\n% \\cite{comentado}\n")
	ws, _ := s.CheckReferences("d")
	if len(ws) != 2 || ws[0].Kind != "cite" || ws[0].Key != "inexistente" || ws[1].Key != "nada" || ws[1].Line != 2 {
		t.Errorf("%+v", ws)
	}
}
