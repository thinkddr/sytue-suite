// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm

package portapapeles

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.design/x/clipboard"
)

func TestPDFDesdePortapapeles(t *testing.T) {
	pdfValido := []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n%%EOF\n")

	t.Run("vacio", func(t *testing.T) {
		falso(t, nil)
		if nombre, datos, err := PDF(t.Context()); !errors.Is(err, ErrSinPDF) || nombre != "" || datos != nil {
			t.Fatalf("vacío dio (%q, %d bytes, %v)", nombre, len(datos), err)
		}
	})

	t.Run("flujo application/pdf", func(t *testing.T) {
		puesto := falso(t, nil)
		*puesto = []clipboard.Item{{Format: clipboard.Register("application/pdf"), Bytes: pdfValido}}
		nombre, datos, err := PDF(t.Context())
		if err != nil || nombre != "" || !bytes.Equal(datos, pdfValido) {
			t.Fatalf("application/pdf dio (%q, %q, %v)", nombre, datos, err)
		}
	})

	t.Run("basura en application/pdf se descarta", func(t *testing.T) {
		puesto := falso(t, nil)
		*puesto = []clipboard.Item{{Format: clipboard.Register("application/pdf"), Bytes: []byte("no es un pdf")}}
		if _, _, err := PDF(t.Context()); !errors.Is(err, ErrSinPDF) {
			t.Fatalf("basura dio %v; quería ErrSinPDF", err)
		}
	})

	t.Run("fichero pdf copiado conserva el nombre", func(t *testing.T) {
		falso(t, nil)
		dir := t.TempDir()
		foto := filepath.Join(dir, "nota.txt")
		doc := filepath.Join(dir, "Contrato 2026.PDF")
		if err := os.WriteFile(foto, []byte("texto"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(doc, pdfValido, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := PonerFicheros(t.Context(), []string{foto, doc}); err != nil {
			t.Fatal(err)
		}
		nombre, datos, err := PDF(t.Context())
		if err != nil || nombre != "Contrato 2026.PDF" || !bytes.Equal(datos, pdfValido) {
			t.Fatalf("fichero pdf dio (%q, %d bytes, %v)", nombre, len(datos), err)
		}
	})

	t.Run("fichero pdf invalido o carpeta se salta", func(t *testing.T) {
		falso(t, nil)
		dir := t.TempDir()
		carpeta := filepath.Join(dir, "carpeta.pdf")
		falsoPDF := filepath.Join(dir, "falso.pdf")
		if err := os.Mkdir(carpeta, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(falsoPDF, []byte("hola mundo"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := PonerFicheros(t.Context(), []string{carpeta, falsoPDF, filepath.Join(dir, "no-existe.pdf")}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := PDF(t.Context()); !errors.Is(err, ErrSinPDF) {
			t.Fatalf("inválidos dieron %v; quería ErrSinPDF", err)
		}
	})

	t.Run("lista de GNOME sin FmtFiles", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("formato de GNOME solo en Linux")
		}
		puesto := falso(t, nil)
		dir := t.TempDir()
		doc := filepath.Join(dir, "anexo.pdf")
		if err := os.WriteFile(doc, pdfValido, 0o600); err != nil {
			t.Fatal(err)
		}
		_, gnome := listaDeRutas([]string{doc})
		*puesto = []clipboard.Item{{Format: clipboard.Register(formatoGNOME), Bytes: gnome}}
		nombre, datos, err := PDF(t.Context())
		if err != nil || nombre != "anexo.pdf" || !bytes.Equal(datos, pdfValido) {
			t.Fatalf("GNOME dio (%q, %d bytes, %v)", nombre, len(datos), err)
		}
	})

	t.Run("demasiado grande devuelve ErrPDFGrande", func(t *testing.T) {
		antes := maxPDFPortapapeles
		maxPDFPortapapeles = 16
		t.Cleanup(func() { maxPDFPortapapeles = antes })
		puesto := falso(t, nil)
		*puesto = []clipboard.Item{{Format: clipboard.Register("application/pdf"), Bytes: pdfValido}}
		if _, _, err := PDF(t.Context()); !errors.Is(err, ErrPDFGrande) {
			t.Errorf("flujo grande dio %v; quería ErrPDFGrande", err)
		}
		dir := t.TempDir()
		doc := filepath.Join(dir, "grande.pdf")
		if err := os.WriteFile(doc, pdfValido, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := PonerFicheros(t.Context(), []string{doc}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := PDF(t.Context()); !errors.Is(err, ErrPDFGrande) {
			t.Errorf("fichero grande dio %v; quería ErrPDFGrande", err)
		}
	})
}

func TestRutasDeGNOME(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("las rutas de la prueba son de Unix")
	}
	got := rutasDeGNOME([]byte("copy\nfile:///tmp/a%20b.pdf\nfile:///tmp/c.png\n"))
	if len(got) != 2 || got[0] != "/tmp/a b.pdf" || got[1] != "/tmp/c.png" {
		t.Errorf("got = %q", got)
	}
	if rutasDeGNOME([]byte("otra\nfile:///tmp/a.pdf")) != nil {
		t.Error("aceptó acción desconocida")
	}
}
