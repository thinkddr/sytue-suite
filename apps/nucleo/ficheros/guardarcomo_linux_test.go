// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ficheros

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGuardarComoPideNombreYTipo: con un zenity fingido, GuardarComo le pasa el modo de
// guardar, el nombre propuesto con su extensión y el filtro, y devuelve la ruta que el
// selector escribe con la extensión puesta si la persona la quitó.
func TestGuardarComoPideNombreYTipo(t *testing.T) {
	conProgramasFingidos(t)
	dir := t.TempDir()
	apunte := filepath.Join(dir, "apunte")
	guion := "#!/bin/sh\nfor a in \"$@\"; do echo \"$a\" >> " + apunte + "; done\necho /home/ana/Informe\n"
	if err := os.WriteFile(filepath.Join(dir, "zenity"), []byte(guion), 0o755); err != nil { //nolint:gosec // G306: tiene que poder ejecutarse
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	ruta, err := GuardarComo("Guardar como", "Informe / Q3", "docus", "docx")
	if err != nil || ruta != "/home/ana/Informe.docus" {
		t.Fatalf("GuardarComo = %q, %v", ruta, err)
	}
	datos, _ := os.ReadFile(apunte) //nolint:gosec // G304: fichero del propio test
	for _, quiero := range []string{"--save\n", "--filename=Informe - Q3.docus\n", "--file-filter=Guardar como (*.docx) | *.docx\n"} {
		if !strings.Contains(string(datos), quiero) {
			t.Errorf("zenity no recibió %q:\n%s", quiero, datos)
		}
	}
}

// TestGuardarComoCancelar: un selector que sale con código distinto de cero es cancelar.
func TestGuardarComoCancelar(t *testing.T) {
	conProgramasFingidos(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "zenity"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil { //nolint:gosec // G306: tiene que poder ejecutarse
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if ruta, err := GuardarComo("Guardar", "x", "calcus"); ruta != "" || err != nil {
		t.Fatalf("cancelar = %q, %v", ruta, err)
	}
	if ruta, err := GuardarComo("Guardar", "x.CALCUS", "calcus"); ruta != "" || err != nil {
		t.Fatalf("cancelar = %q, %v", ruta, err)
	}
	if got := conExtension("/a/b.CALCUS", []string{"calcus"}); got != "/a/b.CALCUS" {
		t.Errorf("conExtension = %q", got)
	}
}

// TestEscribirComo: en la ruta que se elige; cancelar no escribe nada, y sin selector va a descargas
// sin pisar lo que haya.
func TestEscribirComo(t *testing.T) {
	conProgramasFingidos(t)
	dir := t.TempDir()
	poner := func(guion string) {
		if err := os.WriteFile(filepath.Join(dir, "zenity"), []byte("#!/bin/sh\n"+guion+"\n"), 0o755); err != nil { //nolint:gosec // G306: tiene que poder ejecutarse
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("XDG_DOWNLOAD_DIR", dir)
	escrito := func(ruta string) string {
		datos, _ := os.ReadFile(ruta) //nolint:gosec // G304: fichero del propio test
		return string(datos)
	}
	poner("echo " + dir + "/Informe")
	if ruta, err := EscribirComo("Exportar", "x.docx", []byte("uno"), "docx"); err != nil || ruta != filepath.Join(dir, "Informe.docx") || escrito(ruta) != "uno" {
		t.Errorf("elegida: %q (%q), %v", ruta, escrito(ruta), err)
	}
	poner("echo " + dir + "/no está/Informe")
	if ruta, err := EscribirComo("Exportar", "x.docx", nil, "docx"); err == nil {
		t.Errorf("donde no se puede escribir: %q", ruta)
	}
	poner("exit 1")
	if ruta, err := EscribirComo("Exportar", "x.docx", nil, "docx"); err != nil || ruta != "" {
		t.Errorf("cancelar: %q, %v", ruta, err)
	}
	if err := os.Remove(filepath.Join(dir, "zenity")); err != nil {
		t.Fatal(err)
	}
	antes := porPortalGuardar
	t.Cleanup(func() { porPortalGuardar = antes })
	porPortalGuardar = nil
	for _, quiero := range []string{"x.docx", "x (1).docx"} {
		if ruta, err := EscribirComo("Exportar", "x.docx", []byte("dos"), "docx"); err != nil || filepath.Base(ruta) != quiero || escrito(ruta) != "dos" {
			t.Errorf("sin selector: %q, %v; quiero %q", ruta, err, quiero)
		}
	}
}

// TestGuardarComoWindowsVaEnBase64: ni el título, ni el nombre, ni el filtro van como
// literal de PowerShell (FYS-12).
func TestGuardarComoWindowsVaEnBase64(t *testing.T) {
	g := guionGuardarWindows("L’app", "Informe’s", []string{"docus"})
	if strings.Contains(g, "’") || !strings.Contains(g, "SaveFileDialog") || !strings.Contains(g, "OverwritePrompt = $true") {
		t.Errorf("guion: %s", g)
	}
}
