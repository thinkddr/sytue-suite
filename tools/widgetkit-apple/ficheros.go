// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// nombreDe es Path.name.
func nombreDe(ruta string) string { return filepath.Base(ruta) }

// sufijo es Path.suffix: la extensión, pero no la de un nombre que empieza por punto
// («.dylib» no tiene) ni la de uno que acaba en punto.
func sufijo(nombre string) string {
	i := strings.LastIndexByte(nombre, '.')
	if i <= 0 || i == len(nombre)-1 {
		return ""
	}
	return nombre[i:]
}

func esEnlace(ruta string) bool {
	info, err := os.Lstat(ruta) //nolint:gosec // G703: rutas de la línea de órdenes (el host y la salida), solo se miran.
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// existe es Path.exists(): sigue los enlaces.
func existe(ruta string) bool {
	_, err := os.Stat(ruta) //nolint:gosec // G703: rutas de la línea de órdenes (el host y la salida), solo se miran.
	return err == nil
}

func esDirectorio(ruta string) bool {
	info, err := os.Stat(ruta) //nolint:gosec // G703: rutas de la línea de órdenes (el host y la salida), solo se miran.
	return err == nil && info.IsDir()
}

func esFichero(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && info.Mode().IsRegular()
}

// resolver es Path.resolve() (no estricto): absoluta, con los enlaces de la parte que
// existe resueltos y el resto tal cual.
func resolver(ruta string) string {
	absoluta, err := filepath.Abs(ruta)
	if err != nil {
		return filepath.Clean(ruta)
	}
	resto := ""
	for actual := absoluta; ; {
		if resuelta, err := filepath.EvalSymlinks(actual); err == nil {
			return filepath.Join(resuelta, resto)
		}
		padre := filepath.Dir(actual)
		if padre == actual {
			return absoluta
		}
		resto = filepath.Join(filepath.Base(actual), resto)
		actual = padre
	}
}

// dentroDe es Path.is_relative_to: `ruta` es `base` o está debajo.
func dentroDe(ruta, base string) bool {
	return ruta == base || strings.HasPrefix(ruta, strings.TrimSuffix(base, string(filepath.Separator))+string(filepath.Separator))
}

const permisosChmod = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// hacerLegiblePublico da lectura a todos (y paso, a los directorios y ejecutables) en
// el árbol de `raiz`, sin seguir enlaces: Apple rechaza un bundle instalado por root que
// quien ejecuta la app no puede leer (90255).
func hacerLegiblePublico(raiz string) error {
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && ruta == raiz {
				return nil
			}
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := os.Stat(ruta)
		if err != nil {
			return err
		}
		modo := info.Mode() & permisosChmod
		minimo := fs.FileMode(0o444)
		if info.IsDir() || modo&0o100 != 0 {
			minimo = 0o555
		}
		if modo&minimo != minimo {
			return os.Chmod(ruta, modo|minimo) //nolint:gosec // G122: el bundle que se está montando, sin seguir sus enlaces (se saltan arriba), como os.walk.
		}
		return nil
	})
	return err
}

// copiarArbol es shutil.copytree(origen, destino, symlinks=True): los enlaces como
// enlaces y los permisos y fechas de cada fichero y directorio, como copy2 y copystat.
func copiarArbol(origen, destino string) error {
	info, err := os.Stat(origen)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s no es un directorio", origen)
	}
	if err := os.MkdirAll(destino, 0o777); err != nil { //nolint:gosec // G301: como os.makedirs; la umask y copystat deciden.
		return err
	}
	entradas, err := os.ReadDir(origen)
	if err != nil {
		return err
	}
	for _, e := range entradas {
		de, a := filepath.Join(origen, e.Name()), filepath.Join(destino, e.Name())
		switch {
		case e.Type()&fs.ModeSymlink != 0:
			objetivo, err := os.Readlink(de)
			if err != nil {
				return err
			}
			if err := os.Symlink(objetivo, a); err != nil {
				return err
			}
		case e.IsDir():
			if err := copiarArbol(de, a); err != nil {
				return err
			}
		default:
			if err := copiarFichero(de, a); err != nil {
				return err
			}
		}
	}
	return copiarEstado(info, destino)
}

func copiarFichero(origen, destino string) error {
	info, err := os.Stat(origen)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s no es un fichero normal", origen)
	}
	de, err := os.Open(origen) //nolint:gosec // G304: un producto de Xcode de la carpeta de salida.
	if err != nil {
		return err
	}
	defer func() { _ = de.Close() }()
	a, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666) //nolint:gosec // G302,G304: copystat pone después el modo del original.
	if err != nil {
		return err
	}
	if _, err := io.Copy(a, de); err != nil {
		_ = a.Close()
		return err
	}
	if err := a.Close(); err != nil {
		return err
	}
	return copiarEstado(info, destino)
}

func copiarEstado(info fs.FileInfo, destino string) error {
	if err := os.Chmod(destino, info.Mode()&permisosChmod); err != nil {
		return err
	}
	return os.Chtimes(destino, info.ModTime(), info.ModTime())
}

// copiarContenido es shutil.copyfile: solo el contenido, con el modo de un fichero nuevo.
func copiarContenido(origen, destino string) error {
	de, err := os.Open(origen) //nolint:gosec // G304: el perfil que da apple-firma.sh.
	if err != nil {
		return err
	}
	defer func() { _ = de.Close() }()
	a, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666) //nolint:gosec // G302,G304: se cambia a 0600 justo después.
	if err != nil {
		return err
	}
	if _, err := io.Copy(a, de); err != nil {
		_ = a.Close()
		return err
	}
	return a.Close()
}

// descendientes son las rutas bajo `raiz` (sin ella), sin entrar en enlaces, en orden:
// Path.rglob("*").
func descendientes(raiz string) ([]string, error) {
	var rutas []string
	err := filepath.WalkDir(raiz, func(ruta string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ruta != raiz {
			rutas = append(rutas, ruta)
		}
		return nil
	})
	return rutas, err
}
