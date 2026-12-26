// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package codemagicaltool verifica (y aplica un backport acotado) al altool de
// codemagic-cli-tools 0.73.3 instalado en el venv del job.
//
// Notes 3.13.12 (release-desktop 39846152453): altool salió 0 y confirmó la
// entrega en su JSON, tras recuperarse de un HTTP 500. En 0.70.0 la CLI buscaba
// «UPLOAD SUCCEEDED» con re.match sin DOTALL y no lo veía después de la primera
// línea. Desde 0.73.3 upstream incorporó el arreglo («"UPLOAD SUCCEEDED" not in
// stdout»); este guardián verifica la versión y la huella SHA-256 sin modificar
// la fuente cuando ya coincide con la versión revisada.
//
// Origen de la fuente y de su SHA-256, idéntico al fichero del wheel de PyPI:
// https://github.com/codemagic-ci-cd/cli-tools/blob/v0.73.3/src/codemagic/models/altool/altool.py
// La comprobación de product-errors y de códigos de salida se conserva íntegra.
// Una actualización requiere revisar el guardián; no se parchea otra fuente.
package codemagicaltool

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// La versión revisada de la CLI, las huellas de altool.py antes y después del
// backport y la única línea que cambia.
const (
	Version         = "0.73.3"
	OriginalSHA256  = "4726d579660a654bd73b8db4e3edfee02fadf85c757720eaa5d45b82aada9d93"
	CorregidoSHA256 = "42e43e96898466711f3cbbe08373e676900cba0c73dab2de39d57954e1fbbc8f"
	Original        = `not re.match(".*UPLOAD SUCCEEDED.*", stdout)`
	Corregido       = `"UPLOAD SUCCEEDED" not in stdout`
)

// Paquete es la distribución que se busca en el venv y Modulo, la ruta de
// altool.py dentro de su site-packages.
const (
	Paquete = "codemagic-cli-tools"
	Modulo  = "codemagic/models/altool/altool.py"
)

// Mensajes de rechazo: los del guardián en Python.
var (
	ErrVersion  = errors.New("versión de codemagic-cli-tools distinta de la revisada; revisa el backport de altool")
	ErrFuente   = errors.New("la fuente de altool no coincide con la huella revisada; no se modifica")
	ErrBackport = errors.New("el backport de altool no produce la huella esperada; no se modifica")
)

// revision agrupa lo revisado, para probar el algoritmo con fuentes sintéticas.
type revision struct {
	version, originalSHA256, corregidoSHA256 string
	original, corregido                      []byte
}

var revisada = revision{
	version: Version, originalSHA256: OriginalSHA256, corregidoSHA256: CorregidoSHA256,
	original: []byte(Original), corregido: []byte(Corregido),
}

// Corregir deja altool.py (ruta) con la huella corregida: no lo toca si ya la
// tiene, aplica el backport si es exactamente la fuente original y rechaza
// cualquier otra versión o fuente sin modificarla.
func Corregir(ruta, version string) error {
	return revisada.corregir(ruta, version)
}

func (r revision) corregir(ruta, version string) error {
	if version != r.version {
		return ErrVersion
	}
	fuente, err := os.ReadFile(ruta) //nolint:gosec // G304: el altool.py del venv del job.
	if err != nil {
		return errorDeSistema(err)
	}
	huella := suma(fuente)
	if huella == r.corregidoSHA256 {
		return nil
	}
	if huella != r.originalSHA256 || bytes.Count(fuente, r.original) != 1 {
		return ErrFuente
	}
	corregido := bytes.ReplaceAll(fuente, r.original, r.corregido)
	if suma(corregido) != r.corregidoSHA256 {
		return ErrBackport
	}
	// Como Path.write_bytes: trunca y reescribe el mismo fichero, con sus permisos.
	if err := os.WriteFile(ruta, corregido, 0o600); err != nil { //nolint:gosec // G703: el altool.py del venv del job, ya leído y verificado.
		return errorDeSistema(err)
	}
	return nil
}

func suma(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// errorDeSistema escribe un error de E/S como el OSError de Python
// («[Errno 2] No such file or directory: '/ruta'»).
func errorDeSistema(err error) error {
	var ruta *os.PathError
	if !errors.As(err, &ruta) {
		return err
	}
	var numero syscall.Errno
	if errors.As(ruta.Err, &numero) {
		return fmt.Errorf("[Errno %d] %s: %s", int(numero), capitalizar(numero.Error()), citar(ruta.Path))
	}
	return fmt.Errorf("%s: %s", capitalizar(ruta.Err.Error()), citar(ruta.Path))
}

func capitalizar(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// citar es el repr de una ruta sencilla: comillas dobles solo si lleva simples.
func citar(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
}

// separadores es lo que importlib.metadata trata como un solo guion al comparar
// nombres de distribución (Prepared.normalize).
var separadores = regexp.MustCompile(`[-_.]+`)

func normalizar(nombre string) string {
	return separadores.ReplaceAllString(strings.ToLower(nombre), "_")
}

// ErrNoEncontrado es el PackageNotFoundError de importlib.metadata.
var ErrNoEncontrado = errors.New("No package metadata was found for " + Paquete) //nolint:staticcheck // ST1005: el mensaje de importlib.metadata.

// Localizar busca codemagic-cli-tools en el site-packages del venv, como
// importlib.metadata.distribution desde el Python de ese venv, y devuelve la
// ruta de su altool.py (exista o no, como locate_file) y la versión de sus
// metadatos. Más de un site-packages o más de una distribución con ese nombre
// es un venv que no dejó instalar-cli.sh: falla cerrado en vez de elegir.
func Localizar(venv string) (ruta, version string, err error) {
	sitios, err := filepath.Glob(filepath.Join(venv, "lib", "python*", "site-packages"))
	if err != nil {
		return "", "", err
	}
	var encontradas []string
	for _, sitio := range sitios {
		entradas, err := os.ReadDir(sitio)
		if err != nil {
			return "", "", errorDeSistema(err)
		}
		for _, e := range entradas {
			bajo := strings.ToLower(e.Name())
			if !strings.HasSuffix(bajo, ".dist-info") && !strings.HasSuffix(bajo, ".egg-info") {
				continue
			}
			nombre, _, _ := strings.Cut(bajo[:strings.LastIndexByte(bajo, '.')], "-")
			if normalizar(nombre) == normalizar(Paquete) {
				encontradas = append(encontradas, filepath.Join(sitio, e.Name()))
			}
		}
	}
	switch len(encontradas) {
	case 0:
		return "", "", ErrNoEncontrado
	case 1:
	default:
		return "", "", fmt.Errorf("hay %d instalaciones de %s en %s; no se elige ninguna", len(encontradas), Paquete, venv)
	}
	version, err = leerVersion(encontradas[0])
	if err != nil {
		return "", "", err
	}
	return filepath.Join(filepath.Dir(encontradas[0]), filepath.FromSlash(Modulo)), version, nil
}

// leerVersion lee la cabecera Version de METADATA (o de PKG-INFO, en un
// .egg-info), la primera si se repite, como email.message.
func leerVersion(distribucion string) (string, error) {
	var texto []byte
	for _, nombre := range []string{"METADATA", "PKG-INFO"} {
		b, err := os.ReadFile(filepath.Join(distribucion, nombre)) //nolint:gosec // G304: metadatos del venv del job.
		if err == nil && len(b) > 0 {
			texto = b
			break
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", errorDeSistema(err)
		}
	}
	for _, linea := range strings.Split(strings.ReplaceAll(string(texto), "\r\n", "\n"), "\n") {
		if linea == "" {
			break
		}
		clave, valor, ok := strings.Cut(linea, ":")
		if ok && strings.EqualFold(clave, "Version") {
			return strings.TrimRight(strings.TrimLeft(valor, " \t"), "\r\n"), nil
		}
	}
	return "", nil
}
