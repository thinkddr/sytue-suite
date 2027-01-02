// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

// # La época de este equipo sin cuenta
//
// Los lectores de los widgets nativos solo enseñan lo publicado con la época en curso
// (epoca.go), y sin cuenta no hay sesión de la que sacarla. `equipo.epoca` es la de este
// equipo: 128 bits al azar en hexadecimal y un salto de línea, sin nada de nadie. Con el
// fichero puesto manda ella y la de la sesión no cuenta: nunca se enseña lo de la cuenta en
// un equipo que trabaja sin ella, ni al revés (ADR 0116).
//
// La pone la primera app que publica su widget sin cuenta y la quita la primera que abre con
// ella (widgets.AbrirEquipo y widgets.CerrarEquipo), o antes, la persona al conectarse
// (PonerModo).

const ficheroEquipo = "equipo.epoca"

// EquipoIlegible es la época de un fichero que está y no tiene su forma. No es la de nada
// publicado, así que no se enseña nada.
const EquipoIlegible = "?"

var reEquipo = regexp.MustCompile(`\A[0-9a-f]{32}\n\z`)

func leerEquipo(dir string) (string, error) {
	crudo, err := os.ReadFile(filepath.Join(dir, ficheroEquipo))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	case !reEquipo.Match(crudo):
		return EquipoIlegible, nil
	}
	return string(crudo[:len(crudo)-1]), nil
}

// AbrirEpocaEquipo devuelve la época de este equipo sin cuenta, y la crea si no la hay.
// Quien llama tiene el Cerrojo de la suite.
func AbrirEpocaEquipo() (string, error) {
	dir, err := Carpeta()
	if err != nil {
		return "", err
	}
	if epoca, err := leerEquipo(dir); err != nil || epoca != "" && epoca != EquipoIlegible {
		return epoca, err
	}
	var azar [16]byte
	if _, err := rand.Read(azar[:]); err != nil {
		return "", err
	}
	epoca := hex.EncodeToString(azar[:])
	return epoca, EscribirEntero(filepath.Join(dir, ficheroEquipo), []byte(epoca+"\n"))
}

// CerrarEpocaEquipo la quita: lo publicado sin cuenta deja de enseñarse.
func CerrarEpocaEquipo() error {
	dir, err := Carpeta()
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, ficheroEquipo)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
