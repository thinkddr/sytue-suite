// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// TestElInstaladorQuitaLoQuePoneCadaApp: cada app deja el icono de sus avisos y dice dónde
// está, solo se ofrece en «Enviar a» quien recibe ficheros, y al desinstalar no queda nada.
// VISTO EN ROJO sin los `Delete` y ofreciendo «Enviar a» en todas.
func TestElInstaladorQuitaLoQuePoneCadaApp(t *testing.T) {
	t.Parallel()
	d := empaquetarDirs(t)
	enviar := map[string]bool{"cmd/drive": true, "cmd/mail": true, "cmd-local/mail": true}
	apps := empaquetarApps(t)
	for i := range apps {
		apps[i] = "cmd/" + apps[i]
	}
	for _, app := range empaquetarAppsOffice(t) {
		apps = append(apps, "cmd-local/"+app)
	}
	crea := regexp.MustCompile(`(?m)^ {2}(?:File "/oname=([^"]+)"|CreateShortCut "([^"]+)")`)
	for _, app := range apps {
		r := empaquetar(t, "integracion", "windows", filepath.Join(d.fyne, app))
		if r.Codigo != 0 {
			t.Errorf("%s: %s", app, r.Todo())
			continue
		}
		sale := r.Salida
		_, resto, _ := strings.Cut(sale, `File "/oname=`)
		_, resto, _ = strings.Cut(resto, `" "`)
		if icono, _, _ := strings.Cut(resto, `"`); !filepath.IsAbs(icono) || !empaquetarExiste(icono) {
			t.Errorf("%s: el icono de los avisos no está: %q", app, icono)
		}
		if n := strings.Count(sale, `"IconUri" "$INSTDIR\`); n != 1 {
			t.Errorf("%s: el icono se declara %d veces:\n%s", app, n, sale)
		}
		if hay := strings.Contains(sale, `CreateShortCut "$SENDTO\`); hay != enviar[app] {
			t.Errorf("%s: en «Enviar a» sale %v", app, hay)
		}
		for _, m := range crea.FindAllStringSubmatch(sale, -1) {
			ruta := m[2]
			if m[1] != "" {
				ruta = `$INSTDIR\` + m[1]
			}
			if strings.Count(sale, `  Delete "`+ruta+`"`) != 1 {
				t.Errorf("%s: al desinstalar se queda %s", app, ruta)
			}
		}
	}
}

// Y es NSIS que se compila: una comilla de más no se ve hasta la release.
func TestLaIntegracionDeWindowsEsNSIS(t *testing.T) {
	t.Parallel()
	makensis, err := exec.LookPath("makensis")
	if err != nil {
		t.Skip("hace falta makensis")
	}
	r := empaquetar(t, "integracion", "windows", "drive")
	if r.Codigo != 0 {
		t.Fatal(r.Todo())
	}
	dir := t.TempDir()
	nsi := filepath.Join(dir, "x.nsi")
	guiontest.Escribir(t, nsi, "Unicode true\nName x\nOutFile \""+filepath.Join(dir, "x.exe")+"\"\nInstallDir \"$LOCALAPPDATA\\x\"\nRequestExecutionLevel user\n"+
		"Section\n  SetOutPath \"$INSTDIR\"\n"+r.Salida+"SectionEnd\n")
	orden := exec.CommandContext(t.Context(), makensis, "-V2", "-WX", nsi)
	orden.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // sin UTF-8, el de Homebrew aborta
	if b, err := orden.CombinedOutput(); err != nil {
		t.Errorf("no compila: %v\n%s\n%s", err, b, r.Salida)
	}
}
