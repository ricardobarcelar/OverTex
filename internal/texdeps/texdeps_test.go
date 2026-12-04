package texdeps

import "testing"

func TestS31_CA1_ArquivoParaPacote(t *testing.T) {
	cases := map[string][2]string{ // arquivo → TeX Live, Debian
		"spanish.ldf":  {"babel-spanish", "texlive-lang-spanish"},
		"lipsum.sty":   {"lipsum", "texlive-latex-extra"},
		"abntex2.cls":  {"abntex2", "texlive-publishers"},
		"biblatex.sty": {"biblatex", "texlive-bibtex-extra"},
		"booktabs.sty": {"booktabs", "texlive-latex-recommended"},
		"fontspec.sty": {"fontspec", "texlive-latex-recommended"},
	}
	for f, want := range cases {
		d, ok := File(f)
		if !ok || d.TL != want[0] || d.Debian != want[1] {
			t.Errorf("%s: %+v", f, d)
		}
	}
	if d, _ := File("spanish.ldf"); d.Name != "idioma espanhol" {
		t.Error(d.Name)
	}
	if _, ok := File("nao-existe-xyz.sty"); ok {
		t.Error("inexistente")
	}
	if d, ok := Program("xelatex"); !ok || d.Debian != "texlive-xetex" || d.TL != "xetex" {
		t.Errorf("%+v", d)
	}
}
