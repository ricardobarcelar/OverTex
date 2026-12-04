package texpert

// cmdPackages: comando → pacote que o define.
var cmdPackages = map[string]string{
	"toprule": "booktabs", "midrule": "booktabs", "bottomrule": "booktabs", "cmidrule": "booktabs",
	"includegraphics": "graphicx", "graphicspath": "graphicx", "rotatebox": "graphicx", "scalebox": "graphicx",
	"url": "url", "href": "hyperref", "autoref": "hyperref",
	"textcolor": "xcolor", "color": "xcolor", "colorbox": "xcolor",
	"SI": "siunitx", "si": "siunitx", "num": "siunitx", "qty": "siunitx", "unit": "siunitx",
	"mathbb": "amssymb", "mathfrak": "amssymb", "checkmark": "amssymb", "therefore": "amssymb",
	"eqref": "amsmath", "text": "amsmath", "dfrac": "amsmath", "tfrac": "amsmath", "binom": "amsmath",
	"intertext": "amsmath", "boldsymbol": "amsmath", "operatorname": "amsmath", "DeclareMathOperator": "amsmath",
	"bm": "bm", "mathscr": "mathrsfs",
	"multirow": "multirow", "lipsum": "lipsum", "blindtext": "blindtext",
	"cref": "cleveref", "Cref": "cleveref",
	"enquote": "csquotes", "lstinline": "listings", "lstinputlisting": "listings",
	"captionof": "caption", "subcaptionbox": "subcaption", "FloatBarrier": "placeins",
	"sout": "ulem", "uline": "ulem", "hl": "soul", "ce": "mhchem",
	"euro": "eurosym", "degree": "gensymb", "celsius": "gensymb",
	"citeonline": "abntex2cite", "citeyear": "abntex2cite",
	"tikz": "tikz", "usetikzlibrary": "tikz", "onehalfspacing": "setspace", "doublespacing": "setspace",
	"todo": "todonotes", "missingfigure": "todonotes", "newgeometry": "geometry",
}

// envPackages: ambiente → pacote que o define.
var envPackages = map[string]string{
	"align": "amsmath", "gather": "amsmath", "multline": "amsmath", "split": "amsmath", "cases": "amsmath",
	"pmatrix": "amsmath", "bmatrix": "amsmath", "vmatrix": "amsmath", "matrix": "amsmath", "aligned": "amsmath",
	"longtable": "longtable", "tabularx": "tabularx", "subfigure": "subcaption", "subtable": "subcaption",
	"lstlisting": "listings", "landscape": "pdflscape", "multicols": "multicol", "tikzpicture": "tikz",
	"adjustwidth": "changepage", "spacing": "setspace", "onehalfspace": "setspace", "doublespace": "setspace",
	"threeparttable": "threeparttable", "wrapfigure": "wrapfig",
}

// knownCmds: comandos comuns, para sugerir correção de digitação.
var knownCmds = []string{
	"textbf", "textit", "emph", "underline", "texttt", "textsc", "section", "subsection", "subsubsection",
	"chapter", "paragraph", "part", "cite", "citeonline", "ref", "eqref", "label", "caption", "centering",
	"includegraphics", "begin", "end", "item", "footnote", "usepackage", "documentclass", "input", "include",
	"hline", "toprule", "midrule", "bottomrule", "multicolumn", "multirow", "newpage", "clearpage",
	"tableofcontents", "maketitle", "title", "author", "date", "textwidth", "linewidth", "frac", "sqrt",
	"sum", "int", "alpha", "beta", "gamma", "delta", "lambda", "sigma", "theta", "infty", "leq", "geq",
	"times", "cdot", "ldots", "vspace", "hspace", "noindent", "bibliography", "bibliographystyle",
	"printbibliography", "url", "href", "fonte", "listoffigures", "listoftables", "appendix", "textcolor",
	"newline", "linebreak", "pagebreak", "small", "large", "Large", "footnotesize", "normalsize",
}

// unicodeMap: caracteres colados do Word → forma LaTeX.
var unicodeMap = map[string]string{
	"–": "--", "—": "---", "“": "``", "”": "''", "‘": "`", "’": "'", "…": `\ldots{}`,
	"°": `\textdegree{}`, "≤": `$\leq$`, "≥": `$\geq$`, "≠": `$\neq$`, "×": `$\times$`, "±": `$\pm$`,
	"µ": `$\mu$`, "α": `$\alpha$`, "β": `$\beta$`, "→": `$\rightarrow$`, "²": `$^2$`, "³": `$^3$`,
	" ": "~",
}
