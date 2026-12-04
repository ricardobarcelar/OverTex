package latex

import (
	"strconv"
	"strings"
)

// SyncBox é um trecho no PDF (pontos PDF, origem no canto superior esquerdo).
type SyncBox struct {
	Page int     `json:"page"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"` // topo do trecho
	W    float64 `json:"w"`
	H    float64 `json:"h"`
}

// ParseSyncView lê o 1º resultado de "synctex view".
func ParseSyncView(out string) (SyncBox, bool) {
	var b SyncBox
	var v float64
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		k, val, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok || seen[k] {
			continue
		}
		f, _ := strconv.ParseFloat(val, 64)
		switch k {
		case "Page":
			b.Page = int(f)
		case "h":
			b.X = f
		case "v":
			v = f
		case "W":
			b.W = f
		case "H":
			b.H = f
		default:
			continue
		}
		seen[k] = true
	}
	b.Y = v - b.H
	if b.Y < 0 {
		b.Y = 0
	}
	return b, b.Page > 0
}

// ParseSyncEdit lê o 1º resultado de "synctex edit": arquivo e linha.
func ParseSyncEdit(out string) (string, int, bool) {
	file, line := "", 0
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(l, "Input:"); ok && file == "" {
			file = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(l, "Line:"); ok && line == 0 {
			line, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	return file, line, file != "" && line > 0
}
