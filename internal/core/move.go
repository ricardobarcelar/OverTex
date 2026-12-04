package core

import (
	"errors"
	"path"
	"regexp"
	"strings"

	"overtex/internal/latex"
)

// blockEndRe: linhas que encerram um bloco de seção no arquivo.
var blockEndRe = regexp.MustCompile(`^\s*\\(end\{document\}|appendix|backmatter|postextual|printbibliography|bibliography\{|begin\{thebibliography\}|apendices|anexos|input\{|include\{)`)

// sectionBlock: trecho [from, to) (linhas 0-based) de um arquivo que representa a seção.
type sectionBlock struct {
	file     string
	from, to int
}

// blockOf acha o bloco da seção: capítulo sozinho em arquivo próprio → a
// linha do \input no arquivo pai; senão, do título até a próxima seção de
// nível igual ou maior.
func (s *Service) blockOf(project, mainFile string, outline []latex.Section, idx int) (sectionBlock, error) {
	sec := outline[idx]
	src, err := s.ReadFile(project, sec.File)
	if err != nil {
		return sectionBlock{}, err
	}
	lines := strings.Split(src, "\n")
	if sec.File != mainFile && s.ownsFile(outline, idx) {
		if parent, line := s.includeLine(project, mainFile, sec.File); parent != "" {
			return sectionBlock{file: parent, from: line - 1, to: line}, nil
		}
	}
	end := len(lines)
	for _, o := range outline[idx+1:] {
		if o.File == sec.File && o.Level <= sec.Level {
			end = o.Line - 1
			break
		}
	}
	for i := sec.Line; i < end; i++ {
		if blockEndRe.MatchString(latex.StripComment(lines[i])) {
			end = i
			break
		}
	}
	return sectionBlock{file: sec.File, from: sec.Line - 1, to: end}, nil
}

// ownsFile: a seção é o 1º título do arquivo e nenhuma outra do mesmo nível (ou maior) está nele.
func (s *Service) ownsFile(outline []latex.Section, idx int) bool {
	sec := outline[idx]
	for i, o := range outline {
		if o.File != sec.File || i == idx {
			continue
		}
		if i < idx || o.Level <= sec.Level {
			return false
		}
	}
	return true
}

// includeLine acha o arquivo e a linha (1-based) do \input/\include de target.
func (s *Service) includeLine(project, mainFile, target string) (string, int) {
	files, _ := s.filesByExt(project, ".tex")
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		for _, inc := range latex.Includes(src, path.Dir(mainFile)) {
			if inc.Target == target {
				return f, inc.Line
			}
		}
	}
	return "", 0
}

// MoveSection move a seção (srcFile:srcLine) para antes de outra do mesmo
// nível (dstFile:dstLine), S25. Devolve o arquivo alterado.
func (s *Service) MoveSection(project, srcFile string, srcLine int, dstFile string, dstLine int) (string, error) {
	mainFile, err := s.mainOf(project)
	if err != nil {
		return "", err
	}
	outline, err := s.Outline(project)
	if err != nil {
		return "", err
	}
	find := func(file string, line int) int {
		for i, o := range outline {
			if o.File == file && o.Line == line {
				return i
			}
		}
		return -1
	}
	si, di := find(srcFile, srcLine), find(dstFile, dstLine)
	if si < 0 || di < 0 {
		return "", errors.New("o sumário mudou: tente de novo")
	}
	if si == di {
		return "", nil
	}
	if outline[si].Level != outline[di].Level {
		return "", errors.New("só dá para mover para junto de um item do mesmo nível")
	}
	src, err := s.blockOf(project, mainFile, outline, si)
	if err != nil {
		return "", err
	}
	dst, err := s.blockOf(project, mainFile, outline, di)
	if err != nil {
		return "", err
	}
	if src.file != dst.file {
		return "", errors.New("as duas seções estão em arquivos diferentes: mova o texto recortando e colando")
	}
	text, err := s.ReadFile(project, src.file)
	if err != nil {
		return "", err
	}
	lines := strings.Split(text, "\n")
	block := append([]string{}, lines[src.from:src.to]...)
	if len(block) > 1 && strings.TrimSpace(block[len(block)-1]) != "" {
		block = append(block, "") // separa do título seguinte
	}
	rest := append(append([]string{}, lines[:src.from]...), lines[src.to:]...)
	at := dst.from
	if at > src.from {
		at -= src.to - src.from
	}
	out := append(append(append([]string{}, rest[:at]...), block...), rest[at:]...)
	return src.file, s.WriteFile(project, src.file, strings.Join(out, "\n"))
}
