// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// permisos es verificar_permisos_apple: dentro de un instalador el .app pertenece a
// root, y cada usuario tiene que poder leer cada fichero y atravesar cada directorio
// para verificar la firma (Apple rechaza 90255). Recorre como os.walk(app,
// followlinks=False): los enlaces simbólicos no se miran ni se siguen, y un
// directorio que no se deja listar se salta sin decir nada.
func permisos(_ *entorno, args []string) error {
	app := args[0]
	info, err := os.Lstat(app) //nolint:gosec // G703: el .app que pasa empaquetar.sh.
	if err != nil || !info.IsDir() {
		return salir("::error::no existe un bundle Apple que comprobar")
	}
	return recorrerPermisos(app, ".")
}

func recorrerPermisos(dir, relativo string) error {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil //nolint:nilerr // os.walk sin onerror se salta lo que no puede listar.
	}
	if err := exigirLectura(dir, relativo); err != nil {
		return err
	}
	var subdirectorios []fs.DirEntry
	for _, e := range entradas {
		switch {
		case e.Type()&fs.ModeSymlink != 0:
		case e.IsDir():
			subdirectorios = append(subdirectorios, e)
		default:
			if err := exigirLectura(filepath.Join(dir, e.Name()), unir(relativo, e.Name())); err != nil {
				return err
			}
		}
	}
	for _, e := range subdirectorios {
		if err := recorrerPermisos(filepath.Join(dir, e.Name()), unir(relativo, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// exigirLectura: r-x para todos en un directorio y r para todos en lo demás.
func exigirLectura(ruta, relativo string) error {
	info, err := os.Lstat(ruta) //nolint:gosec // G703: una entrada de ese .app.
	if err != nil {
		return err
	}
	requerido := fs.FileMode(0o444)
	if info.IsDir() {
		requerido = 0o555
	}
	if info.Mode().Perm()&requerido != requerido {
		return salir("::error::Apple necesita lectura pública: " + relativo)
	}
	return nil
}

// unir es str(path.relative_to(app)): «.» para el propio .app.
func unir(relativo, nombre string) string {
	if relativo == "." {
		return nombre
	}
	return path.Join(relativo, nombre)
}
