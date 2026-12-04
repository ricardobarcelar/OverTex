package latex

import (
	"strings"
	"testing"
)

// S20 CA1: só as palavras do texto contam.
func TestS20_CA1_Words(t *testing.T) {
	src := `Um \textbf{duas palavras} e $x+y$ aqui % comentário longo
\cite{a} fim.\label{x} Ver \ref{fig:a}~agora.\\[2mm]
\begin{equation} a = b \end{equation}
\begin{figure}\includegraphics{img.png}\caption[curta]{Legenda da figura}\end{figure}`
	// Um duas palavras e aqui fim Ver agora Legenda da figura
	if got := Words(src); got != 11 {
		t.Fatalf("Words = %d (%q)", got, PlainText(src))
	}
}

func TestS20_CountWordsParts(t *testing.T) {
	files := map[string]string{
		"main.tex": "\\documentclass{abntex2}\n\\usepackage{x}\n\\titulo{Não conta}\n\\begin{document}\n" +
			"\\begin{resumo}\n" + strings.Repeat("palavra ", 100) + "\n\\textbf{Palavras-chave}: a. b.\n\\end{resumo}\n" +
			"\\input{cap1}\n\\chapter{Dois}\nTrês palavras aqui. \\cite{k1,k2}\n\\begin{table}\\caption{T}\\end{table}\n\\[ x \\]\n\\end{document}\n",
		"cap1.tex": "\\chapter{Introdução}\nOlá mundo \\cite{k1}.\n\\begin{figure}\\caption{F}\\end{figure}\n",
	}
	src := Flatten("main.tex", func(rel string) (string, error) { return files[rel], nil })
	wc := CountWords(src)
	if len(wc.Abstracts) != 1 || wc.Abstracts[0].Words != 100 || !strings.Contains(wc.Abstracts[0].Warning, "abaixo de 150") {
		t.Fatalf("resumo: %+v", wc.Abstracts)
	}
	if len(wc.Parts) != 3 || wc.Parts[1].Title != "Introdução" || wc.Parts[1].Words != 4 || wc.Parts[2].Words != 5 {
		t.Fatalf("partes: %+v", wc.Parts)
	}
	if wc.Figures != 1 || wc.Tables != 1 || wc.Equations != 1 || wc.Citations != 2 {
		t.Fatalf("contagens: %+v", wc)
	}
	if wc.Total != wc.Parts[0].Words+4+5 {
		t.Fatalf("total %d", wc.Total)
	}
}
