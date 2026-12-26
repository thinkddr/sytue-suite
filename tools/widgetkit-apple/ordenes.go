// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// El servicio de sellos de tiempo de Apple a veces no contesta y `codesign
// --timestamp` falla con «A timestamp was expected but was not found»: dejó en rojo la
// Mac App Store de la release-desktop 45693645649 (SytueWidgetBridge de ERP) por algo
// pasajero. Solo ESE fallo se reintenta, con espera; cualquier otro rechazo de codesign
// sale a la primera. La salida va a stderr: stdout lleva el resumen JSON.
var (
	sinSello     = []string{"A timestamp was expected but was not found", "The timestamp service is not available"}
	esperasSello = []time.Duration{10 * time.Second, 30 * time.Second, 60 * time.Second}
)

// sistema son las órdenes de verdad. Cada campo es una frontera que las pruebas
// sustituyen.
type sistema struct {
	salida, errores io.Writer
	// lanzar ejecuta la orden con la salida estándar y la de errores del proceso.
	lanzar func(orden []string) error
	// combinar la ejecuta con las dos salidas juntas y devuelve el código y el texto;
	// solo da error si no se pudo lanzar.
	combinar func(orden []string) (int, string, error)
	dormir   func(time.Duration)
}

func nuevoSistema(salida, errores io.Writer) *sistema {
	s := &sistema{salida: salida, errores: errores, dormir: time.Sleep}
	s.lanzar = func(orden []string) error {
		c := exec.CommandContext(context.Background(), orden[0], orden[1:]...) //nolint:gosec // G204: órdenes fijas de Xcode y de los guiones del árbol, sin shell.
		c.Stdout, c.Stderr = s.salida, s.errores
		return errorDe(orden, c.Run())
	}
	s.combinar = func(orden []string) (int, string, error) {
		c := exec.CommandContext(context.Background(), orden[0], orden[1:]...) //nolint:gosec // G204: órdenes fijas de Xcode, sin shell.
		var junto bytes.Buffer
		c.Stdout, c.Stderr = &junto, &junto
		err := c.Run()
		var sale *exec.ExitError
		if errors.As(err, &sale) {
			return sale.ExitCode(), junto.String(), nil
		}
		return 0, junto.String(), err
	}
	return s
}

// capturar es check_output: la salida estándar, con la de errores a la vista.
func (s *sistema) capturar(orden []string) (string, error) {
	c := exec.CommandContext(context.Background(), orden[0], orden[1:]...) //nolint:gosec // G204: órdenes fijas de Xcode y de los guiones del árbol, sin shell.
	var salida bytes.Buffer
	c.Stdout, c.Stderr = &salida, s.errores
	// Primero se ejecuta y después se lee: en un solo `return`, Go evalúa la lectura antes
	// que c.Run() y la salida sale siempre vacía (release-desktop 51600087652).
	err := errorDe(orden, c.Run())
	return salida.String(), err
}

// ejecutar lanza la orden; un `codesign --timestamp` que se queda sin sello de Apple se
// reintenta tras 10, 30 y 60 s.
func (s *sistema) ejecutar(orden []string) error {
	if len(orden) == 0 || orden[0] != "codesign" || !slices.Contains(orden, "--timestamp") {
		return s.lanzar(orden)
	}
	for intento := 0; ; intento++ {
		codigo, texto, err := s.combinar(orden)
		if err != nil {
			return err
		}
		_, _ = io.WriteString(s.errores, texto)
		if codigo == 0 {
			return nil
		}
		pasajero := slices.ContainsFunc(sinSello, func(m string) bool { return strings.Contains(texto, m) })
		if intento == len(esperasSello) || !pasajero {
			return &errorOrden{orden: orden, codigo: codigo}
		}
		espera := esperasSello[intento]
		fmt.Fprintf(s.errores, "::warning::codesign sin sello de tiempo de Apple; se reintenta en %d s\n", int(espera.Seconds()))
		s.dormir(espera)
	}
}

// identificadorFirma es el signing ID de una dylib de SwiftSupport (`codesign -dv`):
// App Store Connect rechaza las que no lo tienen.
func (s *sistema) identificadorFirma(ruta string) (string, error) {
	codigo, texto, err := s.combinar([]string{"codesign", "-dv", ruta})
	if err != nil {
		return "", err
	}
	return identificadorDe(nombreDe(ruta), codigo, texto)
}

var lineaIdentificador = regexp.MustCompile(`(?m)^Identifier=(.+)$`)

func identificadorDe(nombre string, codigo int, texto string) (string, error) {
	if codigo != 0 {
		return "", fmt.Errorf("%s: sin firma en SwiftSupport (%s)", nombre, strings.TrimSpace(texto))
	}
	identificador := ""
	if m := lineaIdentificador.FindStringSubmatch(texto); m != nil {
		identificador = strings.TrimSpace(m[1])
	}
	if identificador == "" || identificador == "not set" {
		return "", fmt.Errorf("%s: sin signing ID en SwiftSupport (%s)", nombre, strings.TrimSpace(texto))
	}
	return identificador, nil
}

// errorOrden es una orden que salió con un código distinto de 0, con el texto de
// subprocess.CalledProcessError.
type errorOrden struct {
	orden  []string
	codigo int
}

func (e *errorOrden) Error() string {
	return fmt.Sprintf("Command '%s' returned non-zero exit status %d.", reprLista(e.orden), e.codigo)
}

func errorDe(orden []string, err error) error {
	var sale *exec.ExitError
	if errors.As(err, &sale) {
		return &errorOrden{orden: orden, codigo: sale.ExitCode()}
	}
	return err
}

// reprLista es repr() de una lista de cadenas de Python, para los mensajes.
func reprLista(lista []string) string {
	partes := make([]string, len(lista))
	for i, s := range lista {
		partes[i] = reprCadena(s)
	}
	return "[" + strings.Join(partes, ", ") + "]"
}

func reprCadena(s string) string {
	comilla := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		comilla = '"'
	}
	var b strings.Builder
	b.WriteRune(comilla)
	for _, r := range s {
		switch {
		case r == '\\' || r == comilla:
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f || (r < 0x100 && !unicode.IsPrint(r)):
			fmt.Fprintf(&b, `\x%02x`, r)
		case !unicode.IsPrint(r) && r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		case !unicode.IsPrint(r):
			fmt.Fprintf(&b, `\U%08x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteRune(comilla)
	return b.String()
}
