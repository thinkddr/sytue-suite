// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codemagicaltool

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sintetica es una revisión con fuentes inventadas y sus huellas reales: el
// mismo algoritmo que con altool.py, sin traer la fuente de upstream.
func sintetica(t *testing.T) (revision, []byte, []byte) {
	t.Helper()
	original := []byte("import re\n\nif " + Original + ":\n    raise error\n")
	corregido := []byte("import re\n\nif " + Corregido + ":\n    raise error\n")
	return revision{
		version: Version, originalSHA256: suma(original), corregidoSHA256: suma(corregido),
		original: []byte(Original), corregido: []byte(Corregido),
	}, original, corregido
}

func escribir(t *testing.T, ruta string, contenido []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero de la prueba.
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCorregirAplicaElBackportYEsIdempotente(t *testing.T) {
	r, original, corregido := sintetica(t)
	ruta := filepath.Join(t.TempDir(), "altool.py")
	escribir(t, ruta, original)
	if err := r.corregir(ruta, Version); err != nil {
		t.Fatal(err)
	}
	if leer(t, ruta) != string(corregido) {
		t.Fatalf("corregir() no deja la fuente corregida:\n%s", leer(t, ruta))
	}
	antes := time.Unix(1_000_000_000, 0)
	if err := os.Chtimes(ruta, antes, antes); err != nil {
		t.Fatal(err)
	}
	if err := r.corregir(ruta, Version); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(ruta); err != nil || !info.ModTime().Equal(antes) {
		t.Fatalf("corregir() reescribió una fuente ya corregida (%v)", err)
	}
}

func TestCorregirRechazaDerivasSinTocarLaFuente(t *testing.T) {
	r, original, corregido := sintetica(t)
	doble := append(append([]byte{}, original...), "# "+Original+"\n"...)
	conDoble := r
	conDoble.originalSHA256 = suma(doble)
	sinHuella := r
	sinHuella.corregidoSHA256 = OriginalSHA256
	casos := []struct {
		nombre, version string
		rev             revision
		fuente          []byte
		esperado        error
	}{
		{"original de otra versión", "0.71.0", r, original, ErrVersion},
		{"corregida de otra versión", "0.71.0", r, corregido, ErrVersion},
		{"sin versión en los metadatos", "", r, corregido, ErrVersion},
		{"otra fuente", Version, r, append(append([]byte{}, original...), "\n# otra fuente\n"...), ErrFuente},
		{"la línea dos veces", Version, conDoble, doble, ErrFuente},
		{"el backport no da la huella", Version, sinHuella, original, ErrBackport},
	}
	for _, c := range casos {
		ruta := filepath.Join(t.TempDir(), "altool.py")
		escribir(t, ruta, c.fuente)
		if err := c.rev.corregir(ruta, c.version); !errors.Is(err, c.esperado) {
			t.Errorf("%s: error %v, no %v", c.nombre, err, c.esperado)
		}
		if leer(t, ruta) != string(c.fuente) {
			t.Errorf("%s: corregir() tocó una fuente que rechazó", c.nombre)
		}
	}
}

func TestCorregirCompruebaLaVersionAntesDeLeerYDaElOSErrorDePython(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "no-existe", "altool.py")
	if err := Corregir(ruta, "0.71.0"); !errors.Is(err, ErrVersion) {
		t.Fatalf("error %v, no %v", err, ErrVersion)
	}
	err := Corregir(ruta, Version)
	if err == nil || err.Error() != "[Errno 2] No such file or directory: '"+ruta+"'" {
		t.Fatalf("error %v", err)
	}
	if citar(`/tmp/l'a`) != `"/tmp/l'a"` || citar(`/a\b`) != `'/a\\b'` {
		t.Fatal("citar() no es el repr de Python")
	}
}

func TestLasConstantesSonLasRevisadas(t *testing.T) {
	for _, h := range []string{OriginalSHA256, CorregidoSHA256} {
		if len(h) != 64 || strings.Trim(h, "0123456789abcdef") != "" {
			t.Fatalf("huella SHA-256 mal formada: %q", h)
		}
	}
	if OriginalSHA256 == CorregidoSHA256 || Original == Corregido {
		t.Fatal("el backport no cambia nada")
	}
}

// venv deja un site-packages con esos metadatos y devuelve el venv.
func venv(t *testing.T, python string, distribuciones map[string]string) string {
	t.Helper()
	raiz := t.TempDir()
	for nombre, metadatos := range distribuciones {
		escribir(t, filepath.Join(raiz, "lib", python, "site-packages", nombre, "METADATA"), []byte(metadatos))
	}
	return raiz
}

func TestLocalizarComoImportlibMetadata(t *testing.T) {
	v := venv(t, "python3.13", map[string]string{
		"codemagic_cli_tools-0.73.3.dist-info":    "Metadata-Version: 2.5\nName: codemagic-cli-tools\nVersion: 0.73.3\nSummary: CLI\n\nVersion: 9\n",
		"codemagic_cli_tools_extra-1.0.dist-info": "Version: 1.0\n",
		"cryptography-44.0.0.dist-info":           "Version: 44.0.0\n",
	})
	ruta, version, err := Localizar(v)
	if err != nil {
		t.Fatal(err)
	}
	if esperada := filepath.Join(v, "lib", "python3.13", "site-packages", "codemagic", "models", "altool", "altool.py"); ruta != esperada {
		t.Fatalf("ruta %s, no %s", ruta, esperada)
	}
	if version != Version {
		t.Fatalf("versión %q", version)
	}
}

func TestLocalizarNormalizaElNombreYLeePKGInfo(t *testing.T) {
	v := t.TempDir()
	escribir(t, filepath.Join(v, "lib", "python3.12", "site-packages", "Codemagic.CLI_Tools-0.73.3.egg-info", "PKG-INFO"),
		[]byte("Name: codemagic-cli-tools\r\nversion:   0.73.3\r\n"))
	_, version, err := Localizar(v)
	if err != nil || version != Version {
		t.Fatalf("versión %q, error %v", version, err)
	}
}

func TestLocalizarFallaCerrado(t *testing.T) {
	if _, _, err := Localizar(t.TempDir()); err == nil || err.Error() != "No package metadata was found for codemagic-cli-tools" {
		t.Fatalf("venv vacío: %v", err)
	}
	if _, _, err := Localizar(venv(t, "python3.13", map[string]string{"pip-24.0.dist-info": "Version: 24.0\n"})); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("sin la CLI: %v", err)
	}
	dos := venv(t, "python3.13", map[string]string{
		"codemagic_cli_tools-0.73.3.dist-info": "Version: 0.73.3\n",
		"codemagic_cli_tools-0.71.0.dist-info": "Version: 0.71.0\n",
	})
	if _, _, err := Localizar(dos); err == nil || !strings.Contains(err.Error(), "no se elige ninguna") {
		t.Fatalf("dos instalaciones: %v", err)
	}
	dosSitios := venv(t, "python3.13", map[string]string{"codemagic_cli_tools-0.73.3.dist-info": "Version: 0.73.3\n"})
	escribir(t, filepath.Join(dosSitios, "lib", "python3.12", "site-packages", "codemagic_cli_tools-0.73.3.dist-info", "METADATA"),
		[]byte("Version: 0.73.3\n"))
	if _, _, err := Localizar(dosSitios); err == nil || !strings.Contains(err.Error(), "no se elige ninguna") {
		t.Fatalf("dos site-packages: %v", err)
	}
}

func TestLocalizarSinVersionLaRechazaCorregir(t *testing.T) {
	ruta, version, err := Localizar(venv(t, "python3.13", map[string]string{
		"codemagic_cli_tools-0.73.3.dist-info": "Name: codemagic-cli-tools\n",
	}))
	if err != nil || version != "" {
		t.Fatalf("versión %q, error %v", version, err)
	}
	if err := Corregir(ruta, version); !errors.Is(err, ErrVersion) {
		t.Fatalf("error %v", err)
	}
}
