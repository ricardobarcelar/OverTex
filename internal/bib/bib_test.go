package bib

import (
	"strings"
	"testing"
)

const sample = `% comentário
@string{ieee = "IEEE Press"}
@Article{silva2019,
  author  = {Silva, Jo{\~a}o da and Souza, Maria},
  title   = {Um {Estudo} sobre {LaTeX}},
  journal = "Revista Brasileira de Computação",
  year    = 2019,
  pages   = {1--10}
}
@book{knuth1984, author={Donald E. Knuth}, title={The {\TeX}book}, publisher={Addison-Wesley}, year={1984}}
@comment{ignorar}
@inproceedings{gonzalez2020,
  author = {González, Pedro},
  title = "Ano " # "2019 no título",
  booktitle = {Anais do SBES},
  year = {2020}
}
@misc{quebrada,
`

func TestParse(t *testing.T) {
	es := Parse(sample, "r.bib")
	if len(es) != 3 {
		t.Fatalf("%d: %+v", len(es), es)
	}
	a := es[0]
	if a.Type != "article" || a.Key != "silva2019" || a.Fields["year"] != "2019" || a.Fields["title"] != "Um {Estudo} sobre {LaTeX}" || a.Line != 3 {
		t.Errorf("%+v", a)
	}
	if a.Fields["journal"] != "Revista Brasileira de Computação" {
		t.Error(a.Fields["journal"])
	}
	if es[2].Fields["title"] != "Ano 2019 no título" {
		t.Error(es[2].Fields["title"])
	}
}

func TestS08_CA1_CA2_Search(t *testing.T) {
	es := Parse(sample, "")
	if got := Search(es, "2019", "year"); len(got) != 1 || got[0].Key != "silva2019" {
		t.Errorf("ano: %+v", got)
	}
	if got := Search(es, "2019", "all"); len(got) != 2 {
		t.Errorf("tudo: %d", len(got))
	}
	if got := Search(es, "gonzalez", "author"); len(got) != 1 {
		t.Errorf("autor sem acento: %+v", got)
	}
	if got := Search(es, "joao", "author"); len(got) != 1 {
		t.Errorf("acento LaTeX: %+v", got)
	}
	if got := Search(es, "sbes", "journal"); len(got) != 1 {
		t.Errorf("periódico: %+v", got)
	}
	if got := Search(es, "", "all"); len(got) != 3 {
		t.Error("vazio deve listar tudo")
	}
}

func TestS08_CA3_MakeKeyEFormat(t *testing.T) {
	e := Entry{Type: "article", Fields: map[string]string{"author": "Gonçalves, Ana and Lima, B.", "year": "2021", "title": "X"}}
	if k := MakeKey(e, nil); k != "goncalves2021" {
		t.Error(k)
	}
	if k := MakeKey(e, map[string]bool{"goncalves2021": true, "goncalves2021a": true}); k != "goncalves2021b" {
		t.Error(k)
	}
	e2 := Entry{Fields: map[string]string{"author": "Ana Maria Braga", "year": "2020"}}
	if k := MakeKey(e2, nil); k != "braga2020" {
		t.Error(k)
	}
	e.Key = "goncalves2021"
	out := Format(e)
	if !strings.HasPrefix(out, "@article{goncalves2021,\n  author = {Gonçalves, Ana and Lima, B.},\n  title  = {X},\n  year   = {2021}\n}") {
		t.Errorf("%q", out)
	}
	if back := Parse(out, ""); len(back) != 1 || back[0].Fields["author"] != e.Fields["author"] {
		t.Error("ida e volta falhou")
	}
}
