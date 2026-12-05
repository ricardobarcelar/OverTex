package latex

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Result é o resultado de uma compilação.
type Result struct {
	OK         bool    `json:"ok"`
	PDF        string  `json:"pdf"` // caminho relativo ao projeto, vazio se não gerou
	Issues     []Issue `json:"issues"`
	Log        string  `json:"log"`
	DurationMs int64   `json:"durationMs"`
	Missing    bool    `json:"missing"` // LaTeX não instalado
	Message    string  `json:"message"`
	Engine     string  `json:"engine"` // pdflatex | xelatex | lualatex
	// Installed: pacotes instalados sozinhos nesta compilação (TinyTeX, S30).
	Installed []string `json:"installed,omitempty"`
	// Partial: compilou só este arquivo (S26).
	Partial string `json:"partial,omitempty"`
}

var magicProgramRe = regexp.MustCompile(`(?im)^\s*%\s*!\s*TEX\s+(?:TS-)?program\s*=\s*(\w+)`)

// Engine escolhe o motor: comentário mágico "% !TEX program = x" ou
// fontspec/unicode-math → xelatex; senão pdflatex.
func Engine(src string) string {
	if m := magicProgramRe.FindStringSubmatch(src); m != nil {
		switch e := strings.ToLower(m[1]); e {
		case "xelatex", "lualatex", "pdflatex":
			return e
		}
	}
	pk := LoadedPackages(src)
	if pk["fontspec"] || pk["unicode-math"] {
		return "xelatex"
	}
	return "pdflatex"
}

// BuildPDF devolve o caminho relativo do PDF gerado para o principal.
func BuildPDF(mainFile string) string {
	base := strings.TrimSuffix(path.Base(mainFile), path.Ext(mainFile))
	return BuildDir + "/" + base + ".pdf"
}

// BuildDir é a pasta de saída dentro do projeto.
const BuildDir = "build"

// Compiler serializa compilações por projeto.
type Compiler struct {
	mu      sync.Mutex
	locks   map[string]*sync.Mutex
	Timeout time.Duration
	// LookPath permite trocar a busca do executável (testes, ferramentas do OverTex).
	LookPath func(string) (string, error)
	// Env: ambiente dos processos (nil = herdado). PATH das ferramentas do OverTex (S30).
	Env func() []string
}

// NewCompiler cria um compilador com timeout padrão.
func NewCompiler() *Compiler {
	return &Compiler{locks: map[string]*sync.Mutex{}, Timeout: 3 * time.Minute, LookPath: exec.LookPath}
}

func (c *Compiler) lock(dir string) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	l, ok := c.locks[dir]
	if !ok {
		l = &sync.Mutex{}
		c.locks[dir] = l
	}
	return l
}

// latexmkRC ensina o latexmk a gerar glossário (glossaries: .glo → .gls,
// siglas .acn → .acr) e lista de siglas/símbolos (nomencl: .nlo → .nls),
// como fazem Overleaf e TeXstudio (S32). Arquivos já na pasta de saída.
const latexmkRC = `add_cus_dep('glo', 'gls', 0, 'overtex_glossaries');
add_cus_dep('acn', 'acr', 0, 'overtex_glossaries');
sub overtex_glossaries {
  my ($base, $dir) = fileparse($_[0]);
  return system('makeglossaries', '-d', $dir, $base);
}
add_cus_dep('nlo', 'nls', 0, 'overtex_nomencl');
sub overtex_nomencl {
  return system('makeindex', '-s', 'nomencl.ist', '-o', "$_[0].nls", "$_[0].nlo");
}
push @generated_exts, 'glo', 'gls', 'glg', 'acn', 'acr', 'alg', 'nlo', 'nls', 'nlg';
`

// writeRC grava as regras do OverTex para o latexmk em <saída>/.overtex-latexmkrc.
func writeRC(outDir string) (string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(outDir, ".overtex-latexmkrc")
	return p, os.WriteFile(p, []byte(latexmkRC), 0o644)
}

// Options de uma compilação.
type Options struct {
	// Source: outro arquivo (na pasta do principal) compilado no lugar do
	// principal, com o mesmo nome de saída (S26: capítulo sozinho).
	Source string
	// Force: refaz tudo (-g), p/ latexmk não achar que nada mudou.
	Force bool
}

// Compile roda latexmk no projeto em dir sobre mainFile (ex.: main.tex).
func (c *Compiler) Compile(ctx context.Context, dir, mainFile string) Result {
	return c.CompileWith(ctx, dir, mainFile, Options{})
}

// CompileWith compila com opções.
func (c *Compiler) CompileWith(ctx context.Context, dir, mainFile string, opt Options) Result {
	l := c.lock(dir)
	l.Lock()
	defer l.Unlock()

	bin, err := c.LookPath("latexmk")
	if err != nil {
		return Result{Missing: true, Message: "LaTeX não instalado. Abra Preferências → Ferramentas e clique em Instalar LaTeX."}
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	start := time.Now()
	engine := EngineIn(dir, mainFile)
	flag := map[string]string{"pdflatex": "-pdf", "xelatex": "-xelatex", "lualatex": "-lualatex"}[engine]
	// roda na pasta do principal (como o LaTeX espera); saída sempre em <projeto>/build
	mainDir := path.Dir(mainFile)
	outDir := filepath.Join(dir, BuildDir)
	base := strings.TrimSuffix(path.Base(mainFile), path.Ext(mainFile))
	args := []string{flag, "-interaction=nonstopmode", "-file-line-error", "-synctex=1", "-outdir=" + outDir}
	if rc, err := writeRC(outDir); err == nil {
		args = append([]string{"-r", rc}, args...)
	}
	if opt.Force {
		args = append(args, "-g")
	}
	run := path.Base(mainFile)
	if opt.Source != "" {
		run = opt.Source
		args = append(args, "-jobname="+base)
	}
	cmd := exec.CommandContext(ctx, bin, append(args, run)...)
	cmd.Dir = filepath.Join(dir, filepath.FromSlash(mainDir))
	if c.Env != nil {
		cmd.Env = c.Env()
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := cmd.Run()

	logBytes, err := os.ReadFile(filepath.Join(outDir, base+".log"))
	if err != nil {
		logBytes = out.Bytes()
	}
	issues := append(MissingPrograms(out.String()), ParseLog(string(logBytes))...)
	for i := range issues {
		if opt.Source != "" && strings.TrimPrefix(issues[i].File, "./") == opt.Source {
			issues[i].File = path.Base(mainFile) // cópia parcial → principal (mesmas linhas)
		}
		if f := issues[i].File; f != "" && !strings.HasPrefix(f, "/") && mainDir != "." {
			issues[i].File = path.Join(mainDir, f)
		}
	}
	res := Result{
		Log:        string(logBytes),
		Issues:     issues,
		DurationMs: time.Since(start).Milliseconds(),
		Engine:     engine,
	}
	pdfRel := BuildPDF(mainFile)
	// mesmo com erros o PDF anterior/parcial continua útil no preview
	if _, err := os.Stat(filepath.Join(dir, pdfRel)); err == nil {
		res.PDF = pdfRel
	}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.Message = "Compilação demorou demais e foi interrompida."
	case runErr != nil:
		res.Message = "Compilação terminou com erros."
	default:
		res.OK = true
		res.Message = "Compilado com sucesso."
	}
	return res
}
