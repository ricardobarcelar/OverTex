package history

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, rel, s string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, rel string) string {
	b, _ := os.ReadFile(filepath.Join(dir, rel))
	return string(b)
}

func TestS10_Fluxo(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.tex", "linha 1\nlinha 2\nlinha 3\n")
	write(t, dir, "build/main.pdf", "pdf")
	write(t, dir, ".overtex.json", "{}")
	if err := Init(dir); err != nil {
		t.Fatal(err)
	}
	vs, _ := List(dir)
	if len(vs) != 1 || vs[0].Message != InitialMessage { // CA1
		t.Fatal(vs)
	}
	d0, _ := Diff(dir, vs[0].ID)
	if len(d0) != 1 || d0[0].Path != "main.tex" || d0[0].Status != "added" {
		t.Fatalf("build/ e .overtex.json devem ser ignorados: %+v", d0)
	}
	if _, created, _ := Snapshot(dir, "nada"); created { // CA2: sem mudança
		t.Error("versão vazia criada")
	}

	write(t, dir, "main.tex", "linha 1\nlinha DOIS\nlinha 3\n")
	write(t, dir, "cap.tex", "novo\n")
	v, created, err := Snapshot(dir, "Enviado ao orientador")
	if err != nil || !created || v.Auto {
		t.Fatal(v, created, err)
	}
	vs, _ = List(dir)
	if vs[0].Message != "Enviado ao orientador" || len(vs) != 2 {
		t.Fatal(vs)
	}
	// CA3
	d, _ := Diff(dir, v.ID)
	if len(d) != 2 || d[1].Path != "main.tex" || d[1].Added != 1 || d[1].Removed != 1 {
		t.Fatalf("%+v", d)
	}
	var kinds []string
	for _, l := range d[1].Lines {
		kinds = append(kinds, l.Kind+":"+l.Text)
	}
	if got := strings.Join(kinds, "|"); got != "ctx:linha 1|del:linha 2|add:linha DOIS|ctx:linha 3" {
		t.Error(got)
	}

	// CA4

	r, err := RestoreFile(dir, vs[1].ID, "main.tex")
	if err != nil || !strings.HasPrefix(r.Message, "Restaurado main.tex") {
		t.Fatal(r, err)
	}
	if read(t, dir, "main.tex") != "linha 1\nlinha 2\nlinha 3\n" {
		t.Error(read(t, dir, "main.tex"))
	}
	if _, err := RestoreFile(dir, vs[1].ID, "cap.tex"); err == nil {
		t.Error("arquivo inexistente na versão deveria falhar")
	}

	// CA5
	write(t, dir, "main.tex", "mudado\n")
	if _, err := RestoreVersion(dir, vs[1].ID); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "main.tex") != "linha 1\nlinha 2\nlinha 3\n" {
		t.Error("main.tex")
	}
	if _, err := os.Stat(filepath.Join(dir, "cap.tex")); err == nil {
		t.Error("cap.tex deveria ser removido")
	}
	if read(t, dir, "build/main.pdf") != "pdf" {
		t.Error("build/ não deve ser tocado")
	}
	vs, _ = List(dir)
	if !strings.HasPrefix(vs[0].Message, "Restaurado o projeto") {
		t.Error(vs[0])
	}
	found := false
	for _, x := range vs {
		if x.Message == "Antes de restaurar o projeto" {
			found = true
		}
	}
	if !found {
		t.Error("estado anterior à restauração não foi salvo")
	}
}
