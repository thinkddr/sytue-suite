// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package openssl3 encuentra un OpenSSL 3 YA instalado, sin instalar ni modificar
// nada ni leer su configuración. Rechaza LibreSSL (el `openssl` de macOS), un
// OpenSSL antiguo o el 4 de Homebrew, una ruta relativa y un ejecutable que otros
// puedan escribir.
//
// Lo usan tools/seleccionar-openssl3, que lo deja elegido para el resto del job, y
// tools/internal/perfilcms, para que un gate lanzado a mano en el Mac encuentre el
// mismo sin pasar por el CI.
package openssl3

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// ErrSinOpenSSL3 dice que ningún candidato sirve.
var ErrSinOpenSSL3 = errors.New("se requiere OpenSSL 3 existente y verificable; no se instala ni modifica software del Mac")

// version es lo que `openssl version` tiene que decir: OpenSSL 3.x.y en una
// sola línea.
var version = regexp.MustCompile(`^OpenSSL 3\.\d+\.\d+[^\r\n]*\r?\n?$`)

// Ejecutor corre `<openssl> version` con ese entorno y devuelve su código y su
// salida estándar. Las pruebas lo sustituyen: sus «binarios» nunca se ejecutan.
type Ejecutor func(argv, entorno []string) (int, []byte, error)

// Ejecutar es el Ejecutor de verdad: con cinco segundos de plazo.
func Ejecutar(argv, entorno []string) (int, []byte, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	orden := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: un openssl ya validado.
	orden.Env = entorno
	var salida bytes.Buffer
	orden.Stdout = &salida
	orden.Stderr = io.Discard
	err := orden.Run()
	if ctx.Err() != nil {
		return 0, nil, ctx.Err()
	}
	var fin *exec.ExitError
	if errors.As(err, &fin) {
		return fin.ExitCode(), salida.Bytes(), nil
	}
	if err != nil {
		return 0, nil, err
	}
	return 0, salida.Bytes(), nil
}

// Candidatos son, por orden, el que diga SYTUE_OPENSSL, el `openssl`
// del PATH y los de Homebrew en Apple Silicon e Intel.
func Candidatos() []string {
	// Como shutil.which: si el PATH lo encuentra por una entrada relativa, la
	// ruta es relativa y Seleccionar la descarta.
	enPath, err := exec.LookPath("openssl")
	if err != nil && !errors.Is(err, exec.ErrDot) {
		enPath = ""
	}
	return []string{
		os.Getenv("SYTUE_OPENSSL"),
		enPath,
		"/opt/homebrew/opt/openssl@3/bin/openssl",
		"/usr/local/opt/openssl@3/bin/openssl",
		"/opt/homebrew/bin/openssl",
		"/usr/local/bin/openssl",
	}
}

// confiable dice si la ruta (ya resuelta) es un `openssl` regular, de root o de
// quien corre el job, que nadie más puede escribir y que este proceso puede
// ejecutar.
func confiable(ruta string) bool {
	info, err := os.Stat(ruta)
	if err != nil || filepath.Base(ruta) != "openssl" || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 {
		return false
	}
	dato, ok := info.Sys().(*syscall.Stat_t)
	if !ok || (dato.Uid != 0 && int(dato.Uid) != os.Getuid()) {
		return false
	}
	return syscall.Access(ruta, 0x1) == nil // X_OK
}

// Seleccionar devuelve el primer candidato que es un OpenSSL 3 verificable.
// Cada uno se pregunta solo por `version` y con OPENSSL_CONF=/dev/null: ni se
// lee la configuración del Mac.
func Seleccionar(candidatos []string, correr Ejecutor) (string, error) {
	entorno := append(os.Environ(), "OPENSSL_CONF="+os.DevNull)
	vistos := map[string]bool{}
	for _, candidato := range candidatos {
		if candidato == "" || strings.ContainsAny(candidato, "\r\n") || !filepath.IsAbs(candidato) {
			continue
		}
		ruta, err := filepath.EvalSymlinks(candidato)
		if err != nil {
			continue
		}
		ruta = filepath.Clean(ruta)
		if vistos[ruta] || !confiable(ruta) {
			continue
		}
		vistos[ruta] = true
		codigo, salida, err := correr([]string{ruta, "version"}, entorno)
		if err == nil && codigo == 0 && len(salida) <= 1024 && version.Match(salida) {
			return ruta, nil
		}
	}
	return "", ErrSinOpenSSL3
}
