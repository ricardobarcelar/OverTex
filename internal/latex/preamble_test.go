package latex

import "testing"

func TestS18_DocLanguage(t *testing.T) {
	cases := map[string]string{
		"\\documentclass{abntex2}":                                      "pt-BR",
		"\\documentclass{article}\n\\usepackage[english]{babel}":        "en",
		"\\documentclass{article}\n\\usepackage[english,brazil]{babel}": "pt-BR",
		"\\documentclass[12pt]{article}":                                "pt-BR",
		"\\documentclass{article}\n\\setmainlanguage{english}":          "en",
	}
	for src, want := range cases {
		if got := DocLanguage(src); got != want {
			t.Errorf("%q → %s", src, got)
		}
	}
}
