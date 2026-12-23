// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command generar-xcode escribe el proyecto de Xcode de las apps de apps/fyne, para
// Xcode Cloud.
//
//	go run ./tools/generar-xcode               # reescribe el proyecto, plists y lo de cada app
//	go run ./tools/generar-xcode --comprobar   # rojo si lo versionado no es lo que saldría
//
// Desde un guion cuyo directorio no sea la raíz: `go -C "$RAIZ" run ./tools/generar-xcode`.
//
// Xcode Cloud solo construye proyectos de Xcode versionados («a consistent Xcode
// project or workspace that's continuously present»), con esquemas compartidos y firma
// automática. Las apps son de Go (Fyne), así que el proyecto es un ENVOLTORIO: un
// target por app, para iOS y macOS a la vez (mismo App ID, un producto de Xcode Cloud
// por app), sin fuentes. Su fase «Compilar el Go» llama a `empaquetar.sh xcode`, que
// compila con la misma cadena que Codemagic y pone el esquema y los permisos en el
// Info.plist; Xcode pone el icono, firma, archiva y sube.
//
// QUÉ APPS HAY LO DICE EL ÁRBOL (tools/internal/catalogo): cada
// `apps/fyne/cmd/<app>/FyneApp.toml` menos la demo. En las tiendas de Apple, una app
// que va DENTRO de otra (`conjunto_apple` del FyneApp.toml del anfitrión: Docus,
// Notes, Drive… en Sytue One) no tiene target de app ni esquema; sus extensiones siguen
// aquí para el .dmg de Developer ID, y el anfitrión lleva su nombre de tienda, sus
// derechos y documentos unidos (empaquetar.sh) y una extensión de widgets con los de
// sus secciones (`<app>-widgets-conjunto`). Lo que sale de aquí no se edita a mano: se
// cambia el FyneApp.toml (o esta herramienta) y se vuelve a generar. Los derechos de
// macOS son los de `empaquetar.sh derechos-tienda`, la tabla que vigila
// empaquetar-test.sh. Lo común va en Sytue.xcconfig.
//
// ERA apps/fyne/xcode/generar.py, y la salida es la misma byte a byte: el árbol
// versionado es la referencia y `--comprobar` no admite ni una diferencia. Por eso lo
// que se escribe a mano imita a Python donde importa (plistlib, json.dumps,
// ElementTree, el PNG sin comprimir); ver tools/internal/plist y tools/internal/pyjson.
package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

const nombreHerramienta = "tools/generar-xcode"

func main() {
	args := os.Args[1:]
	comprobar := len(args) == 1 && args[0] == "--comprobar"
	if len(args) != 0 && !comprobar {
		fmt.Fprintln(os.Stderr, "uso: generar-xcode [--comprobar]")
		os.Exit(1)
	}
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(ejecutar(raiz, comprobar, os.Stdout, os.Stderr))
}

// ejecutar genera y, según `comprobar`, compara con el árbol o lo actualiza. Devuelve
// el código de salida.
func ejecutar(raiz string, comprobar bool, salida, errores io.Writer) int {
	g, err := nuevoGenerador(raiz)
	if err == nil {
		err = g.generar()
	}
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	aqui := catalogo.Xcode(g.raiz)
	hay, err := ficherosPropios(aqui, g.cat.Claves())
	if err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	var distintos, sobran []string
	for _, r := range g.rutas {
		if !igual(filepath.Join(aqui, r), g.contenido[r]) {
			distintos = append(distintos, r)
		}
	}
	for r := range hay {
		if _, generado := g.contenido[r]; !generado {
			sobran = append(sobran, r)
		}
	}
	sort.Strings(distintos)
	sort.Strings(sobran)
	if comprobar {
		if len(distintos)+len(sobran) == 0 {
			fmt.Fprintf(salida, "ok - Sytue.xcodeproj es el de las %d apps de apps/fyne/cmd\n", len(g.cat.Apps))
			return 0
		}
		for _, r := range distintos {
			fmt.Fprintf(errores, "not ok - apps/fyne/xcode/%s no es lo que genera %s\n", r, nombreHerramienta)
		}
		for _, r := range sobran {
			fmt.Fprintf(errores, "not ok - apps/fyne/xcode/%s sobra: ya no lo genera %s\n", r, nombreHerramienta)
		}
		fmt.Fprintf(errores, "  go run ./%s, y versiona el resultado\n", nombreHerramienta)
		return 1
	}
	if err := actualizar(aqui, g, distintos, sobran); err != nil {
		fmt.Fprintln(errores, err)
		return 1
	}
	fmt.Fprintf(salida, "%d ficheros escritos, %d borrados\n", len(distintos), len(sobran))
	return 0
}

// ficherosPropios es lo que es de esta herramienta en el árbol: el proyecto (menos lo
// de cada persona, xcuserdata, y el manifest.json de Xcode Cloud, xcodecloud), los
// idiomas de los widgets y una carpeta por app, de las de ahora y de cualquiera que aún
// tenga su tienda.entitlements. Los plists compartidos se comparan directamente.
// Devuelve rutas relativas a `aqui`, con los enlaces simbólicos como ficheros.
func ficherosPropios(aqui string, claves []string) (map[string]bool, error) {
	mios := append([]string{catalogo.Proyecto, "widgets/locales"}, claves...)
	entradas, err := os.ReadDir(aqui)
	if err != nil {
		return nil, err
	}
	for _, e := range entradas {
		if info, err := os.Stat(filepath.Join(aqui, e.Name(), "tienda.entitlements")); err == nil && info.Mode().IsRegular() {
			mios = append(mios, e.Name())
		}
	}
	hay := map[string]bool{}
	for _, m := range mios {
		if err := recorrer(aqui, m, hay); err != nil {
			return nil, err
		}
	}
	return hay, nil
}

// recorrer es el os.walk de generar.py: apunta en `hay` los ficheros y los enlaces de
// `aqui/m` (sin seguirlos), y no entra en xcuserdata ni en xcodecloud.
func recorrer(aqui, m string, hay map[string]bool) error {
	return filepath.WalkDir(filepath.Join(aqui, m), func(ruta string, d fs.DirEntry, err error) error {
		switch {
		case os.IsNotExist(err):
			return nil
		case err != nil:
			return err
		case d.IsDir() && excluido(d.Name()):
			return filepath.SkipDir
		case d.IsDir():
			return nil
		case d.Type()&fs.ModeSymlink != 0 && excluido(d.Name()) && esDirectorio(ruta):
			return nil // como os.walk: un enlace a directorio con ese nombre se filtra
		}
		relativa, err := filepath.Rel(aqui, ruta)
		if err != nil {
			return err
		}
		hay[filepath.ToSlash(relativa)] = true
		return nil
	})
}

func excluido(nombre string) bool { return nombre == "xcuserdata" || nombre == "xcodecloud" }

func esDirectorio(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && info.IsDir()
}

// igual dice si en `ruta` hay un fichero normal (no un enlace) con `contenido`.
func igual(ruta string, contenido []byte) bool {
	info, err := os.Lstat(ruta)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	actual, err := os.ReadFile(ruta) //nolint:gosec // G304: ficheros generados dentro de apps/fyne/xcode.
	return err == nil && bytes.Equal(actual, contenido)
}

// actualizar borra lo que sobra y escribe lo que cambia, con los permisos por defecto
// (0666 y 0777 menos la umask), como hacía generar.py.
func actualizar(aqui string, g *generador, distintos, sobran []string) error {
	for _, r := range sobran {
		if err := os.Remove(filepath.Join(aqui, r)); err != nil {
			return err
		}
	}
	for _, r := range distintos {
		final := filepath.Join(aqui, r)
		if err := os.MkdirAll(filepath.Dir(final), 0o777); err != nil { //nolint:gosec // G301: la umask decide, como os.makedirs.
			return err
		}
		if _, err := os.Lstat(final); err == nil {
			if err := os.Remove(final); err != nil {
				return err
			}
		}
		if err := os.WriteFile(final, g.contenido[r], 0o666); err != nil { //nolint:gosec // G306: ficheros versionados; la umask decide.
			return err
		}
	}
	return nil
}
