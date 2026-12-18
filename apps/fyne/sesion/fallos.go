// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// # Lo que dejó escrito el último cierre por un fallo
//
// Cuando una app de Go se cae —un `panic` que nadie recoge, un `fatal error: concurrent
// map writes`—, el runtime escribe el motivo en la salida de error y sale con código 2.
// En un iPhone esa salida no la ve nadie y, como no hay señal, iOS tampoco deja informe
// en «Datos de análisis»: la app se cierra y no queda NADA que mirar. Así pasó con Sytue
// Drive (2026-11-29 a 2026-12-03): se cerraba al abrirla y no había forma de saber por qué.
//
// Por eso cada app pide al runtime una copia de ese motivo en un fichero suyo
// (`debug.SetCrashOutput`), en su carpeta de ajustes, y al abrir la siguiente vez lo
// guarda aparte y lo enseña en una franja con «Copiar el informe»
// (ui.NuevaFranjaFallo). No sale del dispositivo por su cuenta: solo si la persona lo
// copia y lo manda. Al copiarlo o cerrar la franja se borra.
//
// Lo que se escribe es lo que el runtime imprime al caer: el motivo y la pila de cada
// gorrutina (`SetTraceback("all")`, porque en una carrera la otra mitad está en otra
// gorrutina). Son nombres de funciones del programa y direcciones, no datos de la
// cuenta; un `panic` con un texto propio sí lleva ese texto.

const (
	// carpetaFallos cuelga de la carpeta de ajustes (ajustes.Carpeta).
	carpetaFallos = "fallos"
	// topeInforme es lo que se lee de un informe: con cientos de gorrutinas la pila
	// entera puede pasar de un mega, y lo que explica la caída va al principio.
	topeInforme = 256 << 10
)

// fallos es lo de esta app: dónde escribe el runtime si se cae, y lo que dejó escrito
// la vez anterior.
type fallos struct {
	// carpeta es `<ajustes>/fallos`; anterior, el nombre del fichero (dentro de ella)
	// donde queda el informe de la vez anterior hasta que la persona lo copia o lo
	// cierra; informe, su contenido al abrir.
	carpeta, anterior string
	informe           string
}

// prepararFallos deja el informe de la vez anterior aparte y pide al runtime que el de
// esta vez vaya a `<dir>/fallos/<id>.txt`. Sin id (las pruebas) no hace nada: el destino
// del runtime es uno para todo el proceso.
func prepararFallos(dir, id string) (fallos, error) {
	f, salida, err := rotarFallos(dir, id)
	if err != nil || salida == nil {
		return f, err
	}
	// SetCrashOutput duplica el descriptor: este se puede cerrar ya.
	defer salida.Close()
	debug.SetTraceback("all")
	if err := debug.SetCrashOutput(salida, debug.CrashOptions{}); err != nil {
		return f, err
	}
	return f, nil
}

// rotarFallos es la parte de ficheros de prepararFallos: pasa lo que se escribió la vez
// anterior a `<id>-anterior.txt`, lo lee, y abre vacío el de esta vez. Sin id, nada.
// Todo pasa dentro de la carpeta (os.Root): un id raro no puede escribir fuera.
func rotarFallos(dir, id string) (fallos, *os.File, error) {
	if dir == "" || id == "" || strings.ContainsAny(id, `/\`) || strings.HasPrefix(id, ".") {
		return fallos{}, nil, nil
	}
	carpeta := filepath.Join(dir, carpetaFallos)
	if err := os.MkdirAll(carpeta, 0o700); err != nil { //nolint:gosec // G703: dir es la carpeta de ajustes de la app (ajustes.Carpeta), no un dato de fuera
		return fallos{}, nil, err
	}
	root, err := os.OpenRoot(carpeta)
	if err != nil {
		return fallos{}, nil, err
	}
	defer root.Close()
	actual := id + ".txt"
	f := fallos{carpeta: carpeta, anterior: id + "-anterior.txt"}
	// Lo que dejó la vez anterior pasa a «-anterior», salvo que esté vacío: abrir y
	// cerrar sin caer no puede borrar un informe que la persona aún no ha visto.
	if hay, err := tieneAlgo(root, actual); err != nil {
		return fallos{}, nil, err
	} else if hay {
		if err := root.Rename(actual, f.anterior); err != nil {
			return fallos{}, nil, err
		}
	}
	informe, err := leerInforme(root, f.anterior)
	if err != nil {
		return fallos{}, nil, err
	}
	f.informe = informe
	// El fichero abierto sigue valiendo cerrada la carpeta.
	salida, err := root.OpenFile(actual, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return f, nil, err
	}
	return f, salida, nil
}

// prepararFallosDe es prepararFallos con la carpeta de ajustes y el identificador de la
// app. Un fallo aquí no impide abrir: la app sigue, solo que sin informe si se cae.
func prepararFallosDe(a fyne.App) fallos {
	dir, err := ajustes.Carpeta()
	if err != nil {
		slog.Warn("sesion: sin carpeta para el informe de fallos", "error", err)
		return fallos{}
	}
	f, err := prepararFallos(dir, a.Metadata().ID)
	if err != nil {
		slog.Warn("sesion: el informe de fallos no está disponible", "error", err)
	}
	return f
}

func tieneAlgo(root *os.Root, nombre string) (bool, error) {
	info, err := root.Stat(nombre)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.Size() > 0, nil
}

// leerInforme devuelve el principio del informe, o "" si no hay.
func leerInforme(root *os.Root, nombre string) (string, error) {
	f, err := root.Open(nombre)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, topeInforme))
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(datos)), nil
}

// FalloAnterior es lo que escribió el runtime la última vez que esta app se cayó, o ""
// si no se cayó (o la persona ya lo copió o lo cerró).
func (s *Suite) FalloAnterior() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fallos.informe
}

// OlvidarFallo borra el informe de la vez anterior: ya se copió o la persona lo cerró.
func (s *Suite) OlvidarFallo() {
	if s == nil {
		return
	}
	s.mu.Lock()
	carpeta, nombre := s.fallos.carpeta, s.fallos.anterior
	s.fallos.informe = ""
	s.mu.Unlock()
	if carpeta == "" || nombre == "" {
		return
	}
	if err := borrarEn(carpeta, nombre); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("sesion: no se pudo borrar el informe del último fallo", "error", err)
	}
}

func borrarEn(carpeta, nombre string) error {
	root, err := os.OpenRoot(carpeta)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Remove(nombre)
}
