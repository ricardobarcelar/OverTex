package latex

import (
	"strings"
	"testing"
)

const pre = "\\documentclass{article}\n\\usepackage[utf8]{inputenc}\n\\usepackage{amsmath,amssymb}\n\\usepackage[hidelinks]{hyperref} % links\n\\begin{document}\nx\n\\end{document}"

func TestS11_PackageOptions(t *testing.T) {
	if o, ok := PackageOptions(pre, "amssymb"); !ok || o != "" {
		t.Error("amssymb", o, ok)
	}
	if o, ok := PackageOptions(pre, "hyperref"); !ok || o != "hidelinks" {
		t.Error(o)
	}
	if _, ok := PackageOptions(pre, "siunitx"); ok {
		t.Error("siunitx não está")
	}
}

func TestS11_SetRemove(t *testing.T) {
	out := SetUsePackage(pre, "siunitx", "")
	if !strings.Contains(out, "\\usepackage{siunitx}\n\\begin{document}") {
		t.Error(out)
	}
	out = SetUsePackage(out, "hyperref", "colorlinks")
	if !strings.Contains(out, "\\usepackage[colorlinks]{hyperref}") || strings.Contains(out, "hidelinks") {
		t.Error(out)
	}
	out = RemoveUsePackage(out, "amsmath")
	if !strings.Contains(out, "\\usepackage{amssymb}\n") || strings.Contains(out, "amsmath") {
		t.Error(out)
	}
	out = RemoveUsePackage(out, "amssymb")
	if strings.Contains(out, "amssymb") || strings.Contains(out, "\\usepackage{}") {
		t.Error(out)
	}
	if strings.Count(out, "\\usepackage") != 3 { // inputenc, siunitx, hyperref
		t.Error(out)
	}
}

func TestCatalogSemDuplicados(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Catalog() {
		if seen[p.Name] || p.Description == "" || p.Category == "" {
			t.Error(p.Name)
		}
		seen[p.Name] = true
	}
}
