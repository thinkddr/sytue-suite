// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/toml"
)

// valor imprime plist[clave] (CFBundleExecutable en verificar_ios_paquete).
func valor(e *entorno, args []string) error {
	d, err := leerDict(args[0])
	if err != nil {
		return err
	}
	v, ok := d[args[1]]
	if !ok {
		return fmt.Errorf("KeyError: %q", args[1])
	}
	fmt.Fprintln(e.salida, texto(v))
	return nil
}

// cadenasInfo son los textos de permiso del Info.plist (NSCameraUsageDescription…) en
// cada idioma del catálogo de apps/nucleo/i18n: el inglés, en el propio Info.plist
// (con PlistBuddy, borrando antes la clave), y todos en <recursos>/<idioma>.lproj/
// InfoPlist.strings; el portugués va también como pt-PT, porque Apple llama «pt» al
// de Brasil. Cada par es `<clave del plist>=<clave del catálogo>`.
func cadenasInfo(e *entorno, args []string) error {
	locales, infoPlist, recursos := args[0], args[1], args[2]
	catalogo, err := leerCatalogo(locales)
	if err != nil {
		return err
	}
	pares := args[3:]
	for _, par := range pares {
		clavePlist, clave, ok := strings.Cut(par, "=")
		if !ok {
			return fmt.Errorf("ValueError: %q no es clave_plist=clave", par)
		}
		borrar := exec.CommandContext(context.Background(), e.plistBuddy, "-c", "Delete :"+clavePlist, infoPlist) //nolint:gosec // G204: PlistBuddy con la orden de siempre.
		borrar.Stdout, borrar.Stderr = &bytes.Buffer{}, &bytes.Buffer{}
		// La clave puede no estar: solo cuenta que PlistBuddy no se pueda ejecutar.
		var salidaFallida *exec.ExitError
		if err := borrar.Run(); err != nil && !errors.As(err, &salidaFallida) {
			return err
		}
		ingles, err := entrada(catalogo, "en", clave)
		if err != nil {
			return err
		}
		anadir := exec.CommandContext(context.Background(), e.plistBuddy, "-c", "Add :"+clavePlist+" string "+comopython.Texto(ingles), infoPlist) //nolint:gosec // G204: ídem.
		anadir.Stdout, anadir.Stderr = e.salida, e.errores
		if err := anadir.Run(); err != nil {
			return fmt.Errorf("PlistBuddy Add :%s: %w", clavePlist, err)
		}
	}
	return escribirCadenas(catalogo, recursos, "InfoPlist.strings", pares)
}

// cadenasServicios son los nombres del menú Servicios de macOS en cada idioma, en
// <recursos>/<idioma>.lproj/ServicesMenu.strings: ahí la clave de cada uno es su nombre en
// inglés, que es el que va en el Info.plist y el que se imprime, uno por línea.
func cadenasServicios(e *entorno, args []string) error {
	catalogo, err := leerCatalogo(args[0])
	if err != nil {
		return err
	}
	pares := make([]string, 0, len(args)-2)
	for _, clave := range args[2:] {
		ingles, err := entrada(catalogo, "en", clave)
		if err != nil {
			return err
		}
		pares = append(pares, texto(ingles)+"="+clave)
		fmt.Fprintln(e.salida, texto(ingles))
	}
	return escribirCadenas(catalogo, args[1], "ServicesMenu.strings", pares)
}

// escribirCadenas deja `fichero` con esos pares en la carpeta de cada idioma del catálogo; el
// portugués va también como pt-PT.
func escribirCadenas(catalogo map[string]any, recursos, fichero string, pares []string) error {
	idiomas := make([]string, 0, len(catalogo))
	for idioma := range catalogo {
		idiomas = append(idiomas, idioma)
	}
	sort.Strings(idiomas)
	for _, idioma := range idiomas {
		lineas, err := cadenasDe(catalogo, idioma, pares)
		if err != nil {
			return err
		}
		carpetas := []string{idioma}
		if idioma == "pt" {
			carpetas = append(carpetas, "pt-PT")
		}
		for _, carpeta := range carpetas {
			dir := filepath.Join(recursos, carpeta+".lproj")
			if err := os.MkdirAll(dir, 0o777); err != nil { //nolint:gosec // G301: el modo de os.makedirs.
				return err
			}
			if err := escribirFichero(filepath.Join(dir, fichero), []byte(lineas)); err != nil {
				return err
			}
		}
	}
	return nil
}

// escapado deja un texto listo para ir entre comillas en un .strings.
var escapado = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// cadenasDe es el .strings de un idioma: `"<clave>" = "<texto>";`
// por par, con \ y " escapados.
func cadenasDe(catalogo map[string]any, idioma string, pares []string) (string, error) {
	var lineas strings.Builder
	for _, par := range pares {
		clavePlist, clave, _ := strings.Cut(par, "=")
		v, err := entrada(catalogo, idioma, clave)
		if err != nil {
			return "", err
		}
		s, ok := v.(string)
		if !ok {
			return "", fmt.Errorf("AttributeError: %s.%s es %T y no una cadena", idioma, clave, v)
		}
		fmt.Fprintf(&lineas, "\"%s\" = \"%s\";\n", escapado.Replace(clavePlist), escapado.Replace(s))
	}
	return lineas.String(), nil
}

// leerCatalogo es {f[:-5]: json.load(f) for f in os.listdir(locales) if f.endswith(".json")}.
func leerCatalogo(locales string) (map[string]any, error) {
	entradas, err := os.ReadDir(locales)
	if err != nil {
		return nil, err
	}
	catalogo := map[string]any{}
	for _, f := range entradas {
		if !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		datos, err := os.ReadFile(filepath.Join(locales, f.Name())) //nolint:gosec // G304: el catálogo de apps/nucleo/i18n.
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(datos))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), err)
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s: datos de más tras el JSON", f.Name())
		}
		catalogo[strings.TrimSuffix(f.Name(), ".json")] = v
	}
	return catalogo, nil
}

// entrada es catalogo[idioma][clave], con el KeyError de Python si falta.
func entrada(catalogo map[string]any, idioma, clave string) (any, error) {
	textos, ok := catalogo[idioma].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("KeyError: el catálogo %q no es un objeto o no existe", idioma)
	}
	v, ok := textos[clave]
	if !ok {
		return nil, fmt.Errorf("KeyError: %q en %s.json", clave, idioma)
	}
	return v, nil
}

// infoSonda escribe el Info.plist de la sonda del llavero (apple-keychain-test.sh) a
// partir del FyneApp.toml de la app cuyo identificador y esquema toma.
func infoSonda(_ *entorno, args []string) error {
	fuente, destino := args[0], args[1]
	datos, err := os.ReadFile(fuente) //nolint:gosec // G304: el FyneApp.toml de una app de cmd/.
	if err != nil {
		return err
	}
	meta, err := toml.Decodificar(string(datos))
	if err != nil {
		return err
	}
	// open(…, "wb") va antes que el dict: con una clave que falte, el fichero queda vacío.
	if err := escribirFichero(destino, nil); err != nil {
		return err
	}
	id, err := subclave(meta, "Details", "ID")
	if err != nil {
		return err
	}
	esquema, err := subclave(meta, "Development", "esquema")
	if err != nil {
		return err
	}
	return escribirPlist(destino, map[string]any{
		"CFBundleIdentifier": id, "CFBundleExecutable": "probe", "CFBundleName": "Sytue Keychain QA",
		"CFBundlePackageType": "APPL",
		"CFBundleURLTypes":    []any{map[string]any{"CFBundleURLSchemes": []any{esquema}}},
	})
}

// subclave es meta[tabla][clave].
func subclave(meta map[string]any, tabla, clave string) (any, error) {
	t, ok := meta[tabla].(map[string]any)
	if !ok {
		return nil, errors.New("KeyError: " + tabla)
	}
	v, ok := t[clave]
	if !ok {
		return nil, errors.New("KeyError: " + clave)
	}
	return v, nil
}
