// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"fmt"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # Renombrar varios (`lib/nombres.ts`)
//
// Qué nombre le queda a cada uno y cuáles chocan, ANTES de tocar nada. Los casos, los de
// la web en `testdata/mejoras.json`.

// ReglaNombre es lo que se le hace a cada nombre. La extensión de un fichero no se toca.
type ReglaNombre struct {
	Modo   string // reemplazar | prefijo | numerar
	Buscar string // reemplazar: qué
	Por    string // reemplazar: por qué
	Texto  string // prefijo, o el nombre que se numera
	Desde  int    // numerar: el primero
}

// Los problemas de un nombre nuevo. Igual se queda como está; los otros impiden aplicarlo.
const (
	nombreIgual    = "igual"
	nombreInvalido = "invalido"
	nombreRepetido = "repetido"
)

// NombreNuevo es una fila de la vista previa.
type NombreNuevo struct {
	El       Elemento
	Nuevo    string
	Problema string
}

// nombreLibre es `freePrivateDriveName` de la web: «Informe.odt», «Informe (2).odt»… La
// de Docus (`guardardrive.NombreLibre`) es la misma, pero traerla mete el repositorio
// cifrado en Sytue Office.
func nombreLibre(nombre string, cogidos map[string]bool) string {
	base, ext := partirNombre(nombre, false)
	for n := 2; cogidos[nombre]; n++ {
		nombre = fmt.Sprintf("%s (%d)%s", base, n, ext)
	}
	return nombre
}

// partirNombre separa «acta.final.pdf» en «acta.final» y «.pdf»; una carpeta no tiene
// extensión.
func partirNombre(nombre string, carpeta bool) (string, string) {
	if i := strings.LastIndexByte(nombre, '.'); i > 0 && !carpeta {
		return nombre[:i], nombre[i:]
	}
	return nombre, ""
}

func claveNombre(el Elemento, nombre string) string {
	return el.Padre + "\n" + strconv.FormatBool(el.Carpeta) + "\n" + nombre
}

// RenombrarVarios da los nombres que quedan, en el orden de `elegidos`. `ocupados` son los
// demás de sus carpetas (los elegidos pueden venir dentro, no estorban).
func RenombrarVarios(elegidos, ocupados []Elemento, r ReglaNombre) []NombreNuevo {
	cifras := 2
	if r.Modo == "numerar" {
		cifras = max(cifras, len(strconv.Itoa(r.Desde+len(elegidos)-1)))
	}
	filas := make([]NombreNuevo, 0, len(elegidos))
	suyos := map[string]bool{}
	for i, el := range elegidos {
		suyos[el.ID] = true
		base, ext := partirNombre(el.Nombre, el.Carpeta)
		nuevo := el.Nombre
		switch {
		case r.Modo == "prefijo":
			nuevo = r.Texto + el.Nombre
		case r.Modo == "numerar":
			nuevo = strings.TrimSpace(fmt.Sprintf("%s %0*d", strings.TrimSpace(r.Texto), cifras, r.Desde+i)) + ext
		case r.Buscar != "":
			nuevo = strings.ReplaceAll(base, r.Buscar, r.Por) + ext
		}
		f := NombreNuevo{El: el, Nuevo: strings.TrimSpace(nuevo)}
		switch {
		case f.Nuevo == el.Nombre:
			f.Problema = nombreIgual
		case !storage.ValidDriveName(f.Nuevo):
			f.Problema = nombreInvalido
		}
		filas = append(filas, f)
	}
	cogidos, veces := map[string]bool{}, map[string]int{}
	for _, el := range ocupados {
		if !suyos[el.ID] {
			cogidos[claveNombre(el, el.Nombre)] = true
		}
	}
	for _, f := range filas {
		if f.Problema != "" { // los que no se mueven también ocupan su nombre
			cogidos[claveNombre(f.El, f.El.Nombre)] = true
			continue
		}
		veces[claveNombre(f.El, f.Nuevo)]++
	}
	for i := range filas {
		f := &filas[i]
		if k := claveNombre(f.El, f.Nuevo); f.Problema == "" && (cogidos[k] || veces[k] > 1) {
			f.Problema = nombreRepetido
		}
	}
	// Un repetido se queda con su nombre, que entonces puede estorbar a otro; y un «a» → «b»
	// con «b» → «a» no tiene por dónde empezar. Lo que no encuentra turno también choca.
	turnos := map[string]bool{}
	for _, f := range OrdenDeCambio(filas) {
		turnos[f.El.ID] = true
	}
	for i := range filas {
		if filas[i].Problema == "" && !turnos[filas[i].El.ID] {
			filas[i].Problema = nombreRepetido
		}
	}
	return filas
}

// OrdenDeCambio dice en qué orden aplicarlos para que ninguno caiga sobre un nombre que
// otro todavía no ha soltado: «foto 01» → «foto 02» espera a que «foto 02» se vaya.
func OrdenDeCambio(filas []NombreNuevo) []NombreNuevo {
	cogidos := map[string]bool{}
	var faltan, orden []NombreNuevo
	for _, f := range filas {
		cogidos[claveNombre(f.El, f.El.Nombre)] = true
		if f.Problema == "" {
			faltan = append(faltan, f)
		}
	}
	for {
		var quedan []NombreNuevo
		for _, f := range faltan {
			if cogidos[claveNombre(f.El, f.Nuevo)] {
				quedan = append(quedan, f)
				continue
			}
			delete(cogidos, claveNombre(f.El, f.El.Nombre))
			cogidos[claveNombre(f.El, f.Nuevo)] = true
			orden = append(orden, f)
		}
		if len(quedan) == len(faltan) {
			return orden
		}
		faltan = quedan
	}
}
