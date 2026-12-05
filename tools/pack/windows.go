package main

import (
	"archive/zip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

// WinOptions do pacote Windows.
type WinOptions struct {
	Version string
	Arch    string
	OutDir  string
	Root    string // pasta do módulo (onde está main.go)
}

const leiame = `OverTex — editor LaTeX para quem não é TeXpert

1. Abra OverTex.exe (precisa do Microsoft Edge WebView2, que já vem no Windows 10/11).
2. Na primeira vez, vá em Preferências → Ferramentas e clique em "Instalar LaTeX":
   o OverTex baixa o TinyTeX (~200 MB) só para o seu usuário, sem senha de administrador.
   Pacotes LaTeX que faltarem são instalados sozinhos ao compilar.
3. Para exportar para Word, clique em "Instalar" ao lado de Pandoc.

Seus projetos ficam na pasta OverTex do seu usuário (C:\Users\<você>\OverTex).

Licença: PolyForm Noncommercial 1.0.0 — uso, cópia e modificação permitidos
só para fins não comerciais, mantendo o aviso abaixo.
Required Notice: Copyright (c) 2026 Ricardo Barcelar (https://github.com/ricardobarcelar/OverTex)
Termos completos: https://polyformproject.org/licenses/noncommercial/1.0.0
`

// nsis: instalador por usuário (sem administrador), atalhos e desinstalador.
const nsis = `Unicode true
!include "MUI2.nsh"
Name "OverTex"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\OverTex"
RequestExecutionLevel user
!define MUI_ICON "${ICON}"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "PortugueseBR"
Section
  SetOutPath "$INSTDIR"
  File "/oname=OverTex.exe" "${EXE}"
  File "/oname=LEIA-ME.txt" "${README}"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  CreateDirectory "$SMPROGRAMS\OverTex"
  CreateShortcut "$SMPROGRAMS\OverTex\OverTex.lnk" "$INSTDIR\OverTex.exe"
  CreateShortcut "$DESKTOP\OverTex.lnk" "$INSTDIR\OverTex.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\OverTex" "DisplayName" "OverTex"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\OverTex" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\OverTex" "DisplayIcon" "$INSTDIR\OverTex.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\OverTex" "UninstallString" "$INSTDIR\Desinstalar.exe"
SectionEnd
Section "Uninstall"
  Delete "$INSTDIR\OverTex.exe"
  Delete "$INSTDIR\LEIA-ME.txt"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\OverTex\OverTex.lnk"
  RMDir "$SMPROGRAMS\OverTex"
  Delete "$DESKTOP\OverTex.lnk"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\OverTex"
SectionEnd
`

// writeSyso grava o recurso Windows (ícone, manifesto, versão) para o go build.
func writeSyso(path, ver, arch string) error {
	rs := &winres.ResourceSet{}
	ic, err := winres.NewIconFromResizedImage(Logo(256), []int{256, 64, 48, 32, 16})
	if err != nil {
		return err
	}
	if err := rs.SetIcon(winres.Name("APPICON"), ic); err != nil {
		return err
	}
	rs.SetManifest(winres.AppManifest{
		Description:         "OverTex",
		DPIAwareness:        winres.DPIPerMonitorV2,
		UseCommonControlsV6: true,
		LongPathAware:       true,
	})
	vi := version.Info{}
	vi.SetFileVersion(ver)
	vi.SetProductVersion(ver)
	for k, v := range map[string]string{version.ProductName: "OverTex", version.FileDescription: "OverTex — editor LaTeX",
		version.OriginalFilename: "OverTex.exe", version.InternalName: "overtex",
		version.LegalCopyright: "Copyright (c) 2026 Ricardo Barcelar — PolyForm Noncommercial 1.0.0"} {
		if err := vi.Set(0, k, v); err != nil {
			return err
		}
	}
	rs.SetVersionInfo(vi)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	a := map[string]winres.Arch{"amd64": winres.ArchAMD64, "arm64": winres.ArchARM64, "386": winres.ArchI386}[arch]
	return rs.WriteObject(f, a)
}

// BuildWindows compila OverTex.exe (GUI, WebView2) e gera o .zip portátil e,
// se houver makensis, o instalador. Devolve os arquivos gerados.
func BuildWindows(o WinOptions) ([]string, error) {
	if o.Arch == "" {
		o.Arch = "amd64"
	}
	root, _ := filepath.Abs(o.Root)
	outDir, _ := filepath.Abs(o.OutDir)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	syso := filepath.Join(root, "rsrc_windows_"+o.Arch+".syso")
	if err := writeSyso(syso, o.Version, o.Arch); err != nil {
		return nil, err
	}
	defer os.Remove(syso)
	exe := filepath.Join(outDir, "OverTex.exe")
	cmd := exec.Command("go", "build", "-tags", "desktop,production", "-trimpath",
		"-ldflags", "-s -w -H windowsgui", "-o", exe, ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+o.Arch, "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go build windows: %v\n%s", err, out)
	}
	exeData, err := os.ReadFile(exe)
	if err != nil {
		return nil, err
	}
	zipPath := filepath.Join(outDir, fmt.Sprintf("OverTex-%s-windows-%s-portatil.zip", o.Version, o.Arch))
	zf, err := os.Create(zipPath)
	if err != nil {
		return nil, err
	}
	zw := zip.NewWriter(zf)
	for name, data := range map[string][]byte{"OverTex/OverTex.exe": exeData, "OverTex/LEIA-ME.txt": []byte(strings.ReplaceAll(leiame, "\n", "\r\n"))} {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if err := zf.Close(); err != nil {
		return nil, err
	}
	made := []string{exe, zipPath}

	if mk, err := exec.LookPath("makensis"); err == nil {
		tmp, err := os.MkdirTemp("", "overtex-nsis-")
		if err != nil {
			return made, err
		}
		defer os.RemoveAll(tmp)
		files := map[string][]byte{"overtex.nsi": []byte(nsis), "overtex.ico": LogoICO(256, 48, 32, 16), "LEIA-ME.txt": []byte(strings.ReplaceAll(leiame, "\n", "\r\n"))}
		for n, d := range files {
			if err := os.WriteFile(filepath.Join(tmp, n), d, 0o644); err != nil {
				return made, err
			}
		}
		setup := filepath.Join(outDir, fmt.Sprintf("OverTex-%s-instalador.exe", o.Version))
		c := exec.Command(mk, "-V2", "-DOUT="+setup, "-DEXE="+exe, "-DICON="+filepath.Join(tmp, "overtex.ico"),
			"-DREADME="+filepath.Join(tmp, "LEIA-ME.txt"), "-DVERSION="+o.Version, filepath.Join(tmp, "overtex.nsi"))
		if out, err := c.CombinedOutput(); err != nil {
			return made, fmt.Errorf("makensis: %v\n%s", err, out)
		}
		made = append(made, setup)
	}
	return made, nil
}
