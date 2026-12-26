// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"os"
	"path/filepath"
	"strings"
)

// FicheroFuera es un fichero que se arrastra FUERA de la app, al gestor de ficheros o a
// otro programa.
type FicheroFuera struct {
	// Nombre es con el que se queda al soltarlo.
	Nombre string
	// Ruta es dónde está si ya está en el disco. Si no, Escribir lo deja en `destino` cuando
	// se suelta (una descarga de Drive), y se llama en su propia rutina.
	Ruta     string
	Escribir func(destino string) error
}

// PuedeArrastrarFuera dice si se puede arrastrar un fichero fuera de la app; con
// `diferido`, uno que no está en el disco y se escribe al soltarlo.
func PuedeArrastrarFuera(diferido bool) bool { return puedeArrastrarFuera(diferido) }

// ArrastrarFuera empieza a arrastrar esos ficheros desde la ventana (la NSWindow o el
// HWND) con el botón del ratón apretado. Windows vuelve cuando la persona lo suelta y macOS,
// enseguida; en los dos la ventana ve después el botón soltado.
func ArrastrarFuera(ventana uintptr, f []FicheroFuera) error {
	diferido := false
	for _, x := range f {
		if x.Ruta == "" && x.Escribir == nil {
			return ErrNoDisponible
		}
		diferido = diferido || x.Ruta == ""
	}
	if ventana == 0 || len(f) == 0 || !puedeArrastrarFuera(diferido) {
		return ErrNoDisponible
	}
	return arrastrarFuera(ventana, f)
}

// nombreFuera es el nombre con el que se queda, sin nada que lo saque de la carpeta donde
// se suelta: en Drive un fichero se puede llamar «../x» o llevar barras.
func (f FicheroFuera) nombreFuera() string {
	n := f.Nombre
	if n == "" {
		n = filepath.Base(f.Ruta)
	}
	n = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, n)
	if n = strings.Trim(n, " ."); n == "" {
		return "_"
	}
	return n
}

// escribirFuera deja en `destino` un fichero que no estaba en el disco: primero a un lado
// y luego a su sitio, para que una descarga que falla no deje medio fichero con su nombre.
func (f FicheroFuera) escribirFuera(destino string) error {
	parcial := destino + ".parte"
	if err := f.Escribir(parcial); err != nil {
		_ = os.Remove(parcial)
		return err
	}
	return os.Rename(parcial, destino)
}
