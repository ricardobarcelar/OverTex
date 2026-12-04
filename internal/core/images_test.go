package core

import (
	"strings"
	"testing"

	"overtex/internal/snippets"
)

const doc = "\\documentclass{article}\n\\begin{document}\nx\n\\end{document}\n"

func TestS06_CA1_CA2_UploadNormalizaEDuplica(t *testing.T) {
	s := newSvc(t)
	p, _ := s.CreateProject("I", []UploadFile{{Name: "main.tex", Data: []byte(doc)}})
	rel, err := s.UploadImage(p.ID, "Gráfico 1.PNG", []byte("png"))
	if err != nil || rel != "figuras/grafico-1.png" {
		t.Fatal(rel, err)
	}
	rel2, _ := s.UploadImage(p.ID, "Gráfico 1.PNG", []byte("png"))
	if rel2 != "figuras/grafico-1-2.png" {
		t.Fatal(rel2)
	}
	if got, _ := s.ReadFile(p.ID, rel); got != "png" {
		t.Error(got)
	}
}

func TestS06_CA5_PastaDoTemplate(t *testing.T) {
	s := newSvc(t)
	gp := "\\documentclass{article}\n\\graphicspath{{img/}}\n\\begin{document}\nx\n\\end{document}\n"
	p, _ := s.CreateProject("G", []UploadFile{{Name: "main.tex", Data: []byte(gp)}})
	if rel, _ := s.UploadImage(p.ID, "a.jpg", []byte("x")); rel != "img/a.jpg" {
		t.Error(rel)
	}
	// pasta existente "figures" (sem graphicspath)
	p2, _ := s.CreateProject("F", []UploadFile{{Name: "main.tex", Data: []byte(doc)}, {Name: "figures/logo.png", Data: []byte("x")}})
	if rel, _ := s.UploadImage(p2.ID, "b.png", []byte("x")); rel != "figures/b.png" {
		t.Error(rel)
	}
	// principal em subpasta
	p3, _ := s.CreateProject("S", []UploadFile{{Name: "tex/main.tex", Data: []byte(doc)}, {Name: "outro/x.txt", Data: []byte("x")}})
	rel, _ := s.UploadImage(p3.ID, "c.png", []byte("x"))
	if rel != "tex/figuras/c.png" {
		t.Error(rel)
	}
	snip, err := s.BuildFigure(p3.ID, snippets.FigureSpec{Path: rel})
	if err != nil || !strings.Contains(snip.Latex, "{figuras/c.png}") {
		t.Error(snip.Latex, err)
	}
}

func TestS06_CA7_SVGRecusado(t *testing.T) {
	s := newSvc(t)
	p, _ := s.CreateProject("V", []UploadFile{{Name: "main.tex", Data: []byte(doc)}})
	if _, err := s.UploadImage(p.ID, "x.svg", []byte("<svg/>")); err == nil || !strings.Contains(err.Error(), "PDF ou PNG") {
		t.Fatal(err)
	}
	if _, err := s.UploadImage(p.ID, "x.gif", nil); err == nil {
		t.Error("gif aceito")
	}
}

func TestS06_CA3_CA6_BuildFigure(t *testing.T) {
	s := newSvc(t)
	create(t, s, "D", "abntex2")
	snip, err := s.BuildFigure("d", snippets.FigureSpec{Path: "figuras/a.png", Width: 0.8, Caption: "Resultado", Label: "res", Source: "Autor"})
	if err != nil {
		t.Fatal(err)
	}
	l := snip.Latex
	if !strings.Contains(l, `\includegraphics[width=0.8\linewidth]{figuras/a.png}`) || !strings.Contains(l, `\label{fig:res}`) || !strings.Contains(l, `\fonte{Autor}`) {
		t.Error(l)
	}
	if strings.Index(l, `\caption`) > strings.Index(l, `\includegraphics`) {
		t.Error("ABNT: legenda deve vir antes da imagem\n" + l)
	}
	create(t, s, "A", "artigo")
	snip, _ = s.BuildFigure("a", snippets.FigureSpec{Path: "x.png", Caption: "C"})
	if strings.Index(snip.Latex, `\caption`) < strings.Index(snip.Latex, `\includegraphics`) {
		t.Error("artigo: legenda abaixo\n" + snip.Latex)
	}
	if _, err := s.BuildFigure("a", snippets.FigureSpec{Path: "../x.png"}); err == nil {
		t.Error("caminho inválido aceito")
	}
}
