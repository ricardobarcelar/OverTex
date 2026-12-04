// Package core expõe as operações do OverTex. Todo método exportado de
// *Service vira binding Wails e endpoint POST /api/<Metodo> no devserver.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"overtex/internal/assist"
	"overtex/internal/history"
	"overtex/internal/latex"
	"overtex/internal/snippets"
	"overtex/internal/texdeps"
	"overtex/internal/tools"
)

const metaFile = ".overtex.json"

// Service é a fachada do backend.
type Service struct {
	root     string
	compiler *latex.Compiler
	// DOIBase é o resolvedor de DOI (padrão https://doi.org); trocável em testes.
	DOIBase string
	// Assist é o assistente IA opcional (S13); config em ~/.config/overtex.
	Assist *assist.Assistant
	// Tools: LaTeX/pandoc/latexdiff do sistema ou instalados pelo OverTex (S30).
	Tools *tools.Manager

	partialMu    sync.Mutex
	partialBuilt map[string]bool // S26: última compilação foi parcial
}

// New cria o serviço com projetos em root (criada se não existir).
func New(root string) (*Service, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	s := &Service{root: root, compiler: latex.NewCompiler(), Assist: assist.New(os.Getenv("OVERTEX_CONFIG")), Tools: tools.New(""), partialBuilt: map[string]bool{}}
	s.compiler.LookPath = func(n string) (string, error) { return s.Tools.LookPath(n) }
	s.compiler.Env = func() []string { return s.Tools.Env() }
	return s, nil
}

// DefaultRoot: $OVERTEX_HOME ou ~/OverTex.
func DefaultRoot() string {
	if v := os.Getenv("OVERTEX_HOME"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "OverTex")
}

// ProjectInfo resume um projeto.
type ProjectInfo struct {
	ID       string    `json:"id"` // nome da pasta
	Name     string    `json:"name"`
	Main     string    `json:"main"`   // arquivo principal (relativo)
	Source   string    `json:"source"` // arquivo(s) de template enviados
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
	// LinkedBib: .bib externo (Zotero/Mendeley) copiado para o projeto (S22).
	LinkedBib *LinkedBib `json:"linkedBib,omitempty"`
	// Backup: pasta/repositório para cópias a cada versão (S29).
	Backup *BackupConfig `json:"backup,omitempty"`
}

// FileNode é um item da árvore de arquivos.
type FileNode struct {
	Path  string `json:"path"` // relativo, com /
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

// ListProjects lista projetos, mais recentes primeiro.
func (s *Service) ListProjects() ([]ProjectInfo, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	out := []ProjectInfo{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info, err := s.readMeta(e.Name())
		if err != nil {
			continue
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out, nil
}

// CreateProject cria um projeto a partir do template enviado pelo usuário
// (.zip, .tex único, vários arquivos ou pasta). Ver S02.
func (s *Service) CreateProject(name string, files []UploadFile) (ProjectInfo, error) {
	name = strings.TrimSpace(name)
	id := snippets.Slug(name)
	if id == "" {
		return ProjectInfo{}, errors.New("informe um nome para o projeto")
	}
	if len(files) == 0 {
		return ProjectInfo{}, errors.New("envie o template (.zip, .tex ou pasta)")
	}
	dir := filepath.Join(s.root, id)
	if _, err := os.Stat(dir); err == nil {
		return ProjectInfo{}, fmt.Errorf("já existe um projeto chamado %q", name)
	}
	content, err := collectUpload(files)
	if err != nil {
		return ProjectInfo{}, err
	}
	main, err := detectMain(content)
	if err != nil {
		return ProjectInfo{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ProjectInfo{}, err
	}
	for rel, data := range content {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		err := os.MkdirAll(filepath.Dir(p), 0o755)
		if err == nil {
			err = os.WriteFile(p, data, 0o644)
		}
		if err != nil {
			os.RemoveAll(dir)
			return ProjectInfo{}, err
		}
	}
	var src []string
	for _, f := range files {
		src = append(src, path.Base(strings.ReplaceAll(f.Name, `\`, "/")))
	}
	if len(src) > 3 {
		src = append(src[:3], fmt.Sprintf("+%d", len(files)-3))
	}
	now := time.Now()
	info := ProjectInfo{ID: id, Name: name, Main: main, Source: strings.Join(src, ", "), Created: now, Modified: now}
	if err := s.writeMeta(info); err != nil {
		os.RemoveAll(dir)
		return ProjectInfo{}, err
	}
	if err := history.Init(dir); err != nil { // S10 CA1
		os.RemoveAll(dir)
		return ProjectInfo{}, err
	}
	return info, nil
}

// SetMainFile define o arquivo principal (S02 CA10).
func (s *Service) SetMainFile(project, rel string) (ProjectInfo, error) {
	info, err := s.readMeta(project)
	if err != nil {
		return ProjectInfo{}, err
	}
	src, err := s.ReadFile(project, rel)
	if err != nil {
		return ProjectInfo{}, err
	}
	if !strings.EqualFold(path.Ext(rel), ".tex") || !isMainTex([]byte(src)) {
		return ProjectInfo{}, errors.New("o arquivo principal precisa ter \\documentclass e \\begin{document}")
	}
	info.Main = path.Clean(filepath.ToSlash(rel))
	return info, s.writeMeta(info)
}

func (s *Service) writeMeta(info ProjectInfo) error {
	data, _ := json.MarshalIndent(info, "", "  ")
	return os.WriteFile(filepath.Join(s.root, info.ID, metaFile), data, 0o644)
}

// main devolve o arquivo principal do projeto.
func (s *Service) mainOf(project string) (string, error) {
	info, err := s.readMeta(project)
	if err != nil {
		return "", fmt.Errorf("projeto %q não encontrado", project)
	}
	if info.Main == "" {
		info.Main = "main.tex"
	}
	return info.Main, nil
}

// GetProject devolve metadados do projeto.
func (s *Service) GetProject(project string) (ProjectInfo, error) {
	return s.readMeta(project)
}

// ListFiles lista arquivos do projeto (sem build/ e ocultos).
func (s *Service) ListFiles(project string) ([]FileNode, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	out := []FileNode{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, dir+string(filepath.Separator)))
		if strings.HasPrefix(d.Name(), ".") || rel == latex.BuildDir {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		fi, _ := d.Info()
		n := FileNode{Path: rel, IsDir: d.IsDir()}
		if fi != nil && !d.IsDir() {
			n.Size = fi.Size()
		}
		out = append(out, n)
		return nil
	})
	return out, err
}

// ReadFile lê um arquivo de texto do projeto.
func (s *Service) ReadFile(project, rel string) (string, error) {
	p, err := s.Resolve(project, rel)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	return string(b), err
}

// WriteFile grava um arquivo de texto do projeto.
func (s *Service) WriteFile(project, rel, content string) error {
	p, err := s.Resolve(project, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return err
	}
	s.touch(project)
	return nil
}

// CreateFile cria arquivo vazio (.tex se sem extensão). Erro se já existe.
func (s *Service) CreateFile(project, rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if path.Ext(rel) == "" {
		rel += ".tex"
	}
	p, err := s.Resolve(project, rel)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); err == nil {
		return "", fmt.Errorf("arquivo %q já existe", rel)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		return "", err
	}
	return filepath.ToSlash(path.Clean(rel)), nil
}

// Outline devolve o sumário a partir de main.tex.
func (s *Service) Outline(project string) ([]latex.Section, error) {
	if _, err := s.projectDir(project); err != nil {
		return nil, err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return nil, err
	}
	secs := latex.Outline(mainFile, func(rel string) (string, error) { return s.ReadFile(project, rel) })
	if secs == nil {
		secs = []latex.Section{}
	}
	return secs, nil
}

// Compile compila o projeto.
func (s *Service) Compile(project string) (latex.Result, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return latex.Result{}, err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return latex.Result{}, err
	}
	_, _ = s.SyncBib(project) // S22: .bib vinculado atualizado antes de compilar
	r := s.compileAuto(dir, mainFile)
	if r.Issues == nil {
		r.Issues = []latex.Issue{}
	}
	return r, nil
}

var (
	missingFileRe = regexp.MustCompile("File [`']([^']+\\.(?:sty|cls|def|cfg|fd|bst|cbx|bbx|lbx))' not found")
	missingLdfRe  = regexp.MustCompile(`definition file (\S+\.ldf) was not found`) // idioma do babel
)

// compileAuto compila; com TinyTeX, instala pacotes faltando e recompila (S30 CA3).
func (s *Service) compileAuto(dir, mainFile string) latex.Result {
	ctx := context.Background()
	tried := map[string]bool{}
	var installed []string
	force := s.needsForce(filepath.Base(dir))
	for {
		r := s.compiler.CompileWith(ctx, dir, mainFile, latex.Options{Force: force})
		r.Installed = installed
		if r.OK || !s.Tools.TinyTeX() || len(tried) >= 5 {
			return r
		}
		file, prog := "", ""
		for _, is := range r.Issues {
			m := missingFileRe.FindStringSubmatch(is.Message)
			if m == nil {
				m = missingLdfRe.FindStringSubmatch(is.Message)
			}
			if m != nil && !tried[m[1]] {
				file = m[1]
				break
			}
			if p, ok := strings.CutPrefix(is.Message, "Program not found: "); ok && !tried[p] {
				prog = p // S31: biber, makeglossaries… também vêm sozinhos
				break
			}
		}
		var pkg string
		var err error
		switch {
		case file != "":
			tried[file] = true
			pkg, err = s.Tools.InstallMissing(ctx, file)
		case prog != "":
			tried[prog] = true
			d, ok := texdeps.Program(prog)
			if !ok {
				return r
			}
			pkg, err = d.TL, s.Tools.InstallDep(ctx, d)
		default:
			return r
		}
		if err != nil {
			return r
		}
		installed = append(installed, pkg)
	}
}

// ToolsStatus: LaTeX, pandoc, latexdiff e synctex (S30).
func (s *Service) ToolsStatus() tools.Status { return s.Tools.Status() }

// InstallTool instala em segundo plano: "tex" (TinyTeX), "pandoc" ou "latexdiff" (S30).
// Acompanhar por ToolsStatus.
func (s *Service) InstallTool(name string) error {
	f := map[string]func(context.Context) error{
		"tex": s.Tools.InstallTeX, "pandoc": s.Tools.InstallPandoc, "latexdiff": s.Tools.InstallLatexdiff,
	}[name]
	if f == nil {
		return fmt.Errorf("ferramenta desconhecida: %s", name)
	}
	return s.Tools.Run(name, f)
}

// BuildTable gera o LaTeX de uma tabela (estilo do documento detectado).
func (s *Service) BuildTable(project string, spec snippets.TableSpec) (snippets.Snippet, error) {
	if src, err := s.readMain(project); err == nil {
		spec.ABNT = latex.DocumentClass(src) == "abntex2"
	}
	return snippets.Table(spec)
}

// BuildEquation gera o LaTeX de uma equação (S07).
func (s *Service) BuildEquation(spec snippets.EquationSpec) (snippets.Snippet, error) {
	return snippets.Equation(spec)
}

// Symbols devolve a paleta de símbolos matemáticos (S07).
func (s *Service) Symbols() []latex.SymbolGroup { return latex.Symbols() }

// InMath diz se o cursor (fim de prefix) está em modo matemático (S07 CA1).
func (s *Service) InMath(prefix string) bool { return latex.InMath(prefix) }

// PackageState é um pacote do catálogo com seu estado no documento (S11).
type PackageState struct {
	latex.PackageInfo
	Active  bool   `json:"active"`
	Options string `json:"options"`
}

// Packages lista o catálogo com o estado atual no preâmbulo do principal.
func (s *Service) Packages(project string) ([]PackageState, error) {
	src, err := s.readMain(project)
	if err != nil {
		return nil, err
	}
	var out []PackageState
	for _, p := range latex.Catalog() {
		opts, on := latex.PackageOptions(src, p.Name)
		out = append(out, PackageState{PackageInfo: p, Active: on, Options: opts})
	}
	return out, nil
}

// SetPackage ativa (com opções) ou desativa um pacote. Devolve avisos de conflito.
func (s *Service) SetPackage(project, name string, active bool, options string) ([]string, error) {
	mainFile, err := s.mainOf(project)
	if err != nil {
		return nil, err
	}
	src, err := s.ReadFile(project, mainFile)
	if err != nil {
		return nil, err
	}
	warnings := []string{}
	if active {
		src = latex.SetUsePackage(src, name, strings.TrimSpace(options))
		if info, ok := latex.CatalogInfo(name); ok {
			loaded := latex.LoadedPackages(src)
			for _, c := range info.Conflicts {
				if loaded[c] {
					warnings = append(warnings, fmt.Sprintf("%s e %s não funcionam bem juntos: desative um deles.", name, c))
				}
			}
		}
	} else {
		src = latex.RemoveUsePackage(src, name)
	}
	return warnings, s.WriteFile(project, mainFile, src)
}

// EnsurePackages garante \usepackage no main.tex. Devolve os adicionados.
func (s *Service) EnsurePackages(project string, pkgs []string) ([]string, error) {
	mainFile, err := s.mainOf(project)
	if err != nil {
		return nil, err
	}
	src, err := s.ReadFile(project, mainFile)
	if err != nil {
		return nil, err
	}
	out, added := latex.EnsurePackages(src, pkgs)
	if len(added) == 0 {
		return []string{}, nil
	}
	return added, s.WriteFile(project, mainFile, out)
}

func (s *Service) readMain(project string) (string, error) {
	m, err := s.mainOf(project)
	if err != nil {
		return "", err
	}
	return s.ReadFile(project, m)
}

// Resolve converte caminho relativo do projeto em absoluto, barrando fuga.
func (s *Service) Resolve(project, rel string) (string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	if rel == "" || strings.HasPrefix(rel, "/") || filepath.IsAbs(rel) {
		return "", errors.New("caminho inválido")
	}
	for _, part := range strings.Split(rel, "/") {
		if part == ".." || part == ".git" {
			return "", errors.New("caminho inválido")
		}
	}
	return filepath.Join(dir, filepath.FromSlash(path.Clean(rel))), nil
}

func (s *Service) projectDir(project string) (string, error) {
	if project == "" || project != filepath.Base(project) || strings.HasPrefix(project, ".") {
		return "", errors.New("projeto inválido")
	}
	dir := filepath.Join(s.root, project)
	if _, err := os.Stat(filepath.Join(dir, metaFile)); err != nil {
		return "", fmt.Errorf("projeto %q não encontrado", project)
	}
	return dir, nil
}

func (s *Service) readMeta(project string) (ProjectInfo, error) {
	dir := filepath.Join(s.root, project)
	b, err := os.ReadFile(filepath.Join(dir, metaFile))
	if err != nil {
		return ProjectInfo{}, err
	}
	var info ProjectInfo
	if err := json.Unmarshal(b, &info); err != nil {
		return ProjectInfo{}, err
	}
	info.ID = project
	if st, err := os.Stat(filepath.Join(dir, metaFile)); err == nil {
		info.Modified = st.ModTime()
	}
	return info, nil
}

// touch marca o projeto como modificado (mtime do metadado).
func (s *Service) touch(project string) {
	now := time.Now()
	_ = os.Chtimes(filepath.Join(s.root, project, metaFile), now, now)
}
