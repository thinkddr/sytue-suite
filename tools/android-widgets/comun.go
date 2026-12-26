// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// aapt lanza aapt2 con su salida a la vista, y falla si falla (el check=True de
// subprocess.run).
func (o opciones) aapt(args ...string) error {
	c := exec.CommandContext(context.Background(), o.aapt2, args...) //nolint:gosec // G204: el aapt2 del SDK que pasa empaquetar.sh.
	c.Stdout, c.Stderr = o.salida, o.errores
	if err := c.Run(); err != nil {
		return fmt.Errorf("Command '%s %s' falló: %w", o.aapt2, strings.Join(args, " "), err) //nolint:staticcheck // ST1005: el CalledProcessError de Python.
	}
	return nil
}

// sustituirRecursos quita el res/ del APK y pone en su lugar el manifiesto, la tabla y
// los res/ del APK enlazado por aapt2.
func sustituirRecursos(apkRoot, enlazado string) error {
	if err := os.RemoveAll(filepath.Join(apkRoot, "res")); err != nil {
		return err
	}
	if _, err := os.Stat(apkRoot); err != nil {
		return err
	}
	z, err := zip.OpenReader(enlazado)
	if err != nil {
		return err
	}
	defer func() { _ = z.Close() }()
	ultimo := map[string]*zip.File{} // ZipFile.extract(nombre) toma la última entrada con ese nombre
	for _, f := range z.File {
		ultimo[f.Name] = f
	}
	for _, f := range z.File {
		if f.Name == "AndroidManifest.xml" || f.Name == "resources.arsc" || strings.HasPrefix(f.Name, "res/") {
			if err := extraer(ultimo[f.Name], apkRoot); err != nil {
				return err
			}
		}
	}
	return nil
}

// extraer es `ZipFile.extract(f, destino)`: sin componentes vacíos, «.» ni «..».
func extraer(f *zip.File, destino string) error {
	var partes []string
	for p := range strings.SplitSeq(f.Name, "/") {
		if p != "" && p != "." && p != ".." {
			partes = append(partes, p)
		}
	}
	ruta := filepath.Join(append([]string{destino}, partes...)...)
	if strings.HasSuffix(f.Name, "/") {
		return comopython.CrearCarpetas(ruta)
	}
	if err := comopython.CrearCarpetas(filepath.Dir(ruta)); err != nil {
		return err
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	w, err := os.Create(ruta) //nolint:gosec // G304: dentro del APK extraído.
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil { //nolint:gosec // G110: la salida de aapt2, no algo ajeno.
		_ = w.Close()
		return err
	}
	return w.Close()
}

// copiarFichero es `shutil.copyfile`: solo el contenido.
func copiarFichero(origen, destino string) error {
	datos, err := os.ReadFile(origen) //nolint:gosec // G304: un icono del APK extraído.
	if err != nil {
		return err
	}
	return comopython.Escribir(destino, datos)
}

// copiarArbol es `shutil.copytree(origen, destino)`: las carpetas y los ficheros, con
// sus permisos y sus fechas (copy2 y copystat; las de las carpetas, al final).
func copiarArbol(origen, destino string) error {
	type carpeta struct {
		ruta string
		info fs.FileInfo
	}
	var carpetas []carpeta
	err := filepath.WalkDir(origen, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		info, err := os.Stat(ruta)
		if err != nil {
			return err
		}
		objetivo := filepath.Join(destino, rel)
		if info.IsDir() {
			carpetas = append(carpetas, carpeta{objetivo, info})
			return comopython.CrearCarpetas(objetivo)
		}
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: apps/fyne/android/res del árbol.
		if err != nil {
			return err
		}
		if err := comopython.Escribir(objetivo, datos); err != nil {
			return err
		}
		return copiarEstado(objetivo, info)
	})
	if err != nil {
		return err
	}
	for i := len(carpetas) - 1; i >= 0; i-- {
		if err := copiarEstado(carpetas[i].ruta, carpetas[i].info); err != nil {
			return err
		}
	}
	return nil
}

// copiarEstado es `shutil.copystat`: el modo y la fecha.
func copiarEstado(ruta string, info fs.FileInfo) error {
	if err := os.Chmod(ruta, info.Mode().Perm()); err != nil {
		return err
	}
	return os.Chtimes(ruta, info.ModTime(), info.ModTime())
}
