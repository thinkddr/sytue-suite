// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android && !ios && !js && !wasm

package portapapeles

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"time"

	"golang.design/x/clipboard"
)

// CopiaFicheros dice si este sistema deja copiar y pegar ficheros.
const CopiaFicheros = true

// esperaFicheros es lo que se espera a quien copió: un programa que no contesta no puede
// dejar un Ctrl+V colgado los cinco segundos de la biblioteca.
const esperaFicheros = 1500 * time.Millisecond

// formatoHTML es el del portapapeles de cada sistema para el HTML ([aHTMLDelSistema]).
var formatoHTML = clipboard.Register(nombreHTML)

// Las dos puertas a la biblioteca, para que las pruebas no toquen el portapapeles de quien
// las corre.
var (
	leer = func(ctx context.Context, f clipboard.Format) ([]byte, error) {
		if err := preparado(); err != nil {
			return nil, err
		}
		return clipboard.Read(ctx, f)
	}
	escribir = func(ctx context.Context, piezas ...clipboard.Item) error {
		if err := preparado(); err != nil {
			return err
		}
		opciones := make([]clipboard.Option, len(piezas))
		for i, p := range piezas {
			opciones[i] = p
		}
		_, err := clipboard.WriteAll(ctx, opciones...)
		return err
	}
)

// Ficheros son las rutas de los ficheros y carpetas copiados en el Finder, el Explorador o
// el gestor de ficheros, o ninguna si el portapapeles lleva otra cosa.
//
// NO se llama en el hilo de la interfaz: en Linux lo contesta el programa que copió, y si es
// esta misma app necesita ese hilo libre para contestar.
func Ficheros(ctx context.Context) []string {
	ctx, parar := context.WithTimeout(ctx, esperaFicheros)
	defer parar()
	if lista, err := leer(ctx, clipboard.FmtFiles); err == nil {
		if rutas := rutasDeLista(lista); len(rutas) > 0 {
			return rutas
		}
	}
	if runtime.GOOS == "linux" {
		if gnome, err := leer(ctx, clipboard.Register(formatoGNOME)); err == nil {
			return rutasDeGNOME(gnome)
		}
	}
	return nil
}

// PonerFicheros deja esos ficheros del disco en el portapapeles, para pegarlos en el gestor
// de ficheros. En Linux los sirve la app: se pierden al cerrarla, salvo que el escritorio
// guarde una copia.
func PonerFicheros(ctx context.Context, rutas []string) error {
	lista, gnome := listaDeRutas(rutas)
	if lista == nil {
		return ErrNoSePuede
	}
	piezas := []clipboard.Item{{Format: clipboard.FmtFiles, Bytes: lista}}
	if runtime.GOOS == "linux" {
		// Nemo, Caja y Thunar miran antes el formato de GNOME, que dice además que es copiar y
		// no cortar.
		piezas = append(piezas, clipboard.Item{Format: clipboard.Register(formatoGNOME), Bytes: gnome})
	}
	if slices.ContainsFunc(piezas, noCabe) {
		return ErrNoSePuede
	}
	if err := escribir(ctx, piezas...); err != nil {
		return fmt.Errorf("%w: %w", ErrNoSePuede, err)
	}
	return nil
}

func copiarHTML(html, texto string) error {
	b := aHTMLDelSistema(html)
	piezas := []clipboard.Item{{Format: formatoHTML, Bytes: b}, {Format: clipboard.FmtText, Bytes: []byte(texto)}}
	if len(b) == 0 || slices.ContainsFunc(piezas, noCabe) {
		return ErrNoSePuede
	}
	return escribir(context.Background(), piezas...)
}

// topeX11 es lo más que cabe en una respuesta del portapapeles de X11: 65 535 palabras de
// cuatro bytes, menos la cabecera. La biblioteca no parte lo que pasa de ahí ni usa
// peticiones grandes, y la conexión se rompería al pegar.
const topeX11 = 65535*4 - 24

func noCabe(p clipboard.Item) bool { return runtime.GOOS == "linux" && len(p.Bytes) > topeX11 }
