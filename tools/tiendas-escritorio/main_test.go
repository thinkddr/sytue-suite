// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoRaiz(t *testing.T) string {
	t.Helper()
	raiz, err := raizDelRepo()
	if err != nil {
		t.Fatal(err)
	}
	return raiz
}

func TestValidarArbolReal(t *testing.T) {
	var out, errBuf bytes.Buffer
	p := &programa{raiz: repoRaiz(t), salida: &out, errores: &errBuf}
	if code := p.correr([]string{"validar"}); code != 0 {
		t.Fatalf("validar salió con %d:\n%s\n%s", code, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), "7 apps válidas") {
		t.Errorf("salida inesperada: %s", out.String())
	}
}

func TestGenerarManifiestosDeRelease(t *testing.T) {
	raiz := repoRaiz(t)
	tmp := t.TempDir()
	sumasPath := filepath.Join(tmp, "SHA256SUMS")
	var sumas strings.Builder
	h := strings.Repeat("a", 64)
	for _, app := range []string{"calendar", "drive", "hub", "mail", "notes", "photos", "rooms"} {
		sumas.WriteString(h + "  sytue-" + app + "-windows-tienda-amd64-installer.exe\n")
		sumas.WriteString(h + "  sytue-" + app + "-linux-tienda-amd64.tar.xz\n")
		sumas.WriteString(h + "  sytue-" + app + "-linux-tienda-arm64.tar.xz\n")
	}
	if err := os.WriteFile(sumasPath, []byte(sumas.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	base := "https://github.com/thinkddr/sytue-suite/releases/download/v4.3.0"
	casos := [][]string{
		{"winget", "--version", "4.3.0", "--base-url", base, "--sumas", sumasPath, "--salida", filepath.Join(tmp, "winget")},
		{"msstore", "--version", "4.3.0", "--base-url", base, "--sumas", sumasPath, "--salida", filepath.Join(tmp, "msstore")},
		{"flathub", "--version", "4.3.0", "--fecha", "2026-12-27", "--base-url", base, "--sumas", sumasPath, "--salida", filepath.Join(tmp, "flathub")},
		{"snap", "--version", "4.3.0", "--base-url", base, "--sumas", sumasPath, "--salida", filepath.Join(tmp, "snap")},
	}
	for _, args := range casos {
		var out, errBuf bytes.Buffer
		p := &programa{raiz: raiz, salida: &out, errores: &errBuf}
		if code := p.correr(args); code != 0 {
			t.Fatalf("%v salió con %d:\n%s\n%s", args[0], code, out.String(), errBuf.String())
		}
	}
	wingetOne := filepath.Join(tmp, "winget", "manifests", "s", "Sytue", "SytueOne", "4.3.0", "Sytue.SytueOne.installer.yaml")
	raw, err := os.ReadFile(wingetOne) //nolint:gosec // G304: ruta temporal de prueba.
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "InstallerType: nullsoft") || !strings.Contains(string(raw), "ProductCode: eu.sytue.one") || !strings.Contains(string(raw), "Silent: /S") {
		t.Errorf("manifiesto WinGet incompleto:\n%s", string(raw))
	}
	flathubOne := filepath.Join(tmp, "flathub", "eu.sytue.one", "eu.sytue.one.yml")
	rawFH, err := os.ReadFile(flathubOne) //nolint:gosec // G304: ruta temporal de prueba.
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawFH), "__SYTUE_") {
		t.Errorf("flathub dejó marcadores sin sustituir:\n%s", string(rawFH))
	}
	snapOne := filepath.Join(tmp, "snap", "hub", "snapcraft.yaml")
	rawSnap, err := os.ReadFile(snapOne) //nolint:gosec // G304: ruta temporal de prueba.
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawSnap), "__SYTUE_") {
		t.Errorf("snap dejó marcadores sin sustituir:\n%s", string(rawSnap))
	}
}

func TestValidarRechazaPermisosExcesivosEnLinux(t *testing.T) {
	tmp := t.TempDir()
	// Solo ejercita validarFlatpak y validarSnap con un fixture mínimo en rojo.
	fhDir := filepath.Join(tmp, "apps", "fyne", "linux", "flathub")
	snDir := filepath.Join(tmp, "apps", "fyne", "linux", "snap", "notes")
	if err := os.MkdirAll(fhDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(snDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fhDir, "eu.sytue.notes.yml"), []byte(
		"app-id: eu.sytue.notes\nruntime: org.freedesktop.Platform\nsdk: org.freedesktop.Sdk\ncommand: sytue-notes\nfinish-args:\n  - --filesystem=host\n  - --device=all\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(snDir, "snapcraft.yaml"), []byte(
		"name: sytue-notepads\nbase: core24\nadopt-info: sytue-notes\ngrade: stable\nconfinement: strict\napps:\n  sytue-notepads:\n    command: bin/sytue-notes\n    desktop: usr/share/applications/eu.sytue.notes.desktop\n    plugs:\n      - camera\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &programa{raiz: tmp}
	app := metaApp{clave: "notes", id: "eu.sytue.notes", nombre: "Sytue Notepads"}
	if f := p.validarFlatpak(app); len(f) < 2 {
		t.Errorf("validarFlatpak no rechazó permisos excesivos: %v", f)
	}
	if f := p.validarSnap(app); len(f) < 1 {
		t.Errorf("validarSnap no rechazó plug camera en notes: %v", f)
	}
}
