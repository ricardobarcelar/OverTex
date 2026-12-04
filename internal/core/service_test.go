package core

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"overtex/internal/snippets"
	"overtex/internal/testkit"
)

func newSvc(t *testing.T) *Service {
	t.Helper()
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// zipUpload monta upload .zip a partir de testdata/templates/<tpl>.
func zipUpload(t *testing.T, tpl, prefix string, extra map[string]string) []UploadFile {
	t.Helper()
	data, err := testkit.ZipDir(testkit.TemplateDir(tpl), prefix, extra)
	if err != nil {
		t.Fatal(err)
	}
	return []UploadFile{{Name: tpl + ".zip", Data: data}}
}

func create(t *testing.T, s *Service, name, tpl string) ProjectInfo {
	t.Helper()
	p, err := s.CreateProject(name, zipUpload(t, tpl, "", nil))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func paths(t *testing.T, s *Service, id string) string {
	files, err := s.ListFiles(id)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		out = append(out, f.Path)
	}
	return strings.Join(out, " ")
}

func TestS02_CA1_ZipComPastaRaiz(t *testing.T) {
	s := newSvc(t)
	up := zipUpload(t, "abntex2", "modelo-ufx/", map[string]string{
		"__MACOSX/modelo-ufx/._main.tex": "lixo",
		"modelo-ufx/.DS_Store":           "lixo",
	})
	p, err := s.CreateProject("Minha Dissertação", up)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "minha-dissertacao" || p.Main != "main.tex" || p.Source != "abntex2.zip" {
		t.Fatalf("%+v", p)
	}
	got := paths(t, s, p.ID)
	for _, want := range []string{"main.tex", "capitulos/introducao.tex", "referencias.bib"} {
		if !strings.Contains(got, want) {
			t.Errorf("faltou %s em %s", want, got)
		}
	}
	for _, bad := range []string{"modelo-ufx", "MACOSX", "DS_Store", ".overtex"} {
		if strings.Contains(got, bad) {
			t.Errorf("não devia ter %s: %s", bad, got)
		}
	}
	list, _ := s.ListProjects()
	if len(list) != 1 || list[0].Name != "Minha Dissertação" {
		t.Error(list)
	}
}

func TestS02_CA2_DetectaPrincipal(t *testing.T) {
	doc := "\\documentclass{article}\n\\begin{document}x\\end{document}"
	cases := []struct {
		files map[string]string
		want  string
	}{
		{map[string]string{"a.tex": "\\section{x}", "z.tex": doc}, "z.tex"},
		{map[string]string{"exemplo.tex": doc, "main.tex": doc, "b.tex": doc}, "main.tex"},
		{map[string]string{"aaa.tex": doc, "sbc-template.tex": doc}, "sbc-template.tex"},
		{map[string]string{"src/main.tex": doc, "x/y/main.tex": doc}, "src/main.tex"},
		{map[string]string{"c.tex": "% \\documentclass{article}\n\\begin{document}", "d.tex": doc}, "d.tex"},
	}
	for i, c := range cases {
		files := map[string][]byte{}
		for k, v := range c.files {
			files[k] = []byte(v)
		}
		got, err := detectMain(files)
		if err != nil || got != c.want {
			t.Errorf("%d: %q %v (quer %q)", i, got, err, c.want)
		}
	}
}

func TestS02_CA3_TexUnico(t *testing.T) {
	s := newSvc(t)
	src := "\\documentclass{article}\n\\begin{document}\n\\section{Única}\n\\end{document}\n"
	p, err := s.CreateProject("Solo", []UploadFile{{Name: "artigo-evento.tex", Data: []byte(src)}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Main != "artigo-evento.tex" {
		t.Fatal(p)
	}
	if secs, _ := s.Outline(p.ID); len(secs) != 1 || secs[0].Title != "Única" {
		t.Error(secs)
	}
}

func TestS02_PastaComCaminhos(t *testing.T) {
	s := newSvc(t)
	doc := "\\documentclass{article}\n\\begin{document}\\input{sec/a}\\end{document}"
	p, err := s.CreateProject("Pasta", []UploadFile{
		{Name: "modelo/main.tex", Data: []byte(doc)},
		{Name: "modelo/sec/a.tex", Data: []byte("\\section{A}")},
		{Name: "modelo/estilo.cls", Data: []byte("%")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := paths(t, s, p.ID); got != "estilo.cls main.tex sec sec/a.tex" {
		t.Error(got)
	}
}

func TestS02_CA4_SemPrincipal(t *testing.T) {
	s := newSvc(t)
	_, err := s.CreateProject("Ruim", []UploadFile{{Name: "x.tex", Data: []byte("\\section{x}")}})
	if err == nil || !strings.Contains(err.Error(), "principal") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.root, "ruim")); err == nil {
		t.Error("pasta criada mesmo com erro")
	}
	if _, err := s.CreateProject("Ruim", []UploadFile{{Name: "x.zip", Data: []byte("não é zip")}}); err == nil {
		t.Error("zip inválido aceito")
	}
}

func TestS02_CA5_ZipMalicioso(t *testing.T) {
	s := newSvc(t)
	for _, evil := range []string{"../fora.tex", "a/../../fora.tex", "/etc/x.tex"} {
		_, err := s.CreateProject("Mal", zipUpload(t, "artigo", "", map[string]string{evil: "x"}))
		if err == nil {
			t.Errorf("aceitou %q", evil)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(s.root), "fora.tex")); err == nil {
		t.Error("gravou fora")
	}
	if _, err := os.Stat(filepath.Join(s.root, "mal")); err == nil {
		t.Error("projeto criado")
	}
}

func TestS02_CA6_Duplicado(t *testing.T) {
	s := newSvc(t)
	create(t, s, "X", "artigo")
	if _, err := s.CreateProject("x", zipUpload(t, "artigo", "", nil)); err == nil || !strings.Contains(err.Error(), "já existe") {
		t.Fatal(err)
	}
}

func TestS02_CA7_PathTraversal(t *testing.T) {
	s := newSvc(t)
	create(t, s, "P", "artigo")
	for _, bad := range []string{"../x.tex", "a/../../x", "/etc/passwd", ""} {
		if _, err := s.ReadFile("p", bad); err == nil {
			t.Errorf("aceitou %q", bad)
		}
		if err := s.WriteFile("p", bad, "x"); err == nil {
			t.Errorf("gravou %q", bad)
		}
	}
	if _, err := s.ReadFile("../p", "main.tex"); err == nil {
		t.Error("projeto inválido aceito")
	}
}

func TestS02_CA8_CA9_WriteReadCreate(t *testing.T) {
	s := newSvc(t)
	create(t, s, "P", "artigo")
	if err := s.WriteFile("p", "main.tex", "novo"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ReadFile("p", "main.tex"); got != "novo" {
		t.Error(got)
	}
	rel, err := s.CreateFile("p", "capitulos/novo")
	if err != nil || rel != "capitulos/novo.tex" {
		t.Fatal(rel, err)
	}
	if _, err := s.CreateFile("p", "capitulos/novo.tex"); err == nil {
		t.Error("duplicado aceito")
	}
}

func TestS02_CA10_TornarPrincipal(t *testing.T) {
	s := newSvc(t)
	doc := func(sec string) []byte {
		return []byte("\\documentclass{article}\n\\begin{document}\n\\section{" + sec + "}\n\\end{document}")
	}
	p, err := s.CreateProject("Dois", []UploadFile{{Name: "main.tex", Data: doc("A")}, {Name: "outro.tex", Data: doc("B")}, {Name: "sec.tex", Data: []byte("x")}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetMainFile(p.ID, "sec.tex"); err == nil {
		t.Error("aceitou arquivo sem \\documentclass")
	}
	if info, err := s.SetMainFile(p.ID, "outro.tex"); err != nil || info.Main != "outro.tex" {
		t.Fatal(info, err)
	}
	if secs, _ := s.Outline(p.ID); len(secs) != 1 || secs[0].Title != "B" {
		t.Error(secs)
	}
}

func TestS03_CA1_OutlineABNT(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	secs, err := s.Outline("d")
	if err != nil {
		t.Fatal(err)
	}
	var chapters []string
	for _, x := range secs {
		if x.Level == 1 {
			chapters = append(chapters, x.Title)
		}
	}
	if strings.Join(chapters, "|") != "Introdução|Referencial Teórico|Metodologia|Conclusão" {
		t.Error(chapters)
	}
}

func TestBuildTableDetectsABNT(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	out, err := s.BuildTable("d", snippets.TableSpec{Rows: [][]snippets.Cell{{{Text: "a"}}}, Source: "Autor"})
	if err != nil || !strings.Contains(out.Latex, `\fonte{Autor}`) {
		t.Fatal(out.Latex, err)
	}
}

func TestAPIHandler(t *testing.T) {
	s := newSvc(t)
	h := APIHandler(s)
	call := func(name string, args ...any) (int, string) {
		b, _ := json.Marshal(args)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/"+name, bytes.NewReader(b)))
		return rec.Code, rec.Body.String()
	}
	up := zipUpload(t, "artigo", "", nil) // []byte vira base64 no JSON, como no Wails
	if code, body := call("CreateProject", "Api", up); code != 200 || !strings.Contains(body, `"id":"api"`) {
		t.Fatal(code, body)
	}
	if code, body := call("CreateProject", "Api", up); code != 400 || !strings.Contains(body, "já existe") {
		t.Fatal(code, body)
	}
	if code, _ := call("Resolve", "api", "main.tex"); code != 404 {
		t.Error("Resolve não deve ser exposto")
	}
	if code, body := call("ListProjects"); code != 200 || !strings.Contains(body, `"main":"main.tex"`) {
		t.Error(code, body)
	}
}
