// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

// Lo que AppKit devuelve a Go en los ficheros de este paquete. Los `//export` van aparte
// porque cgo no admite definiciones de C en el preámbulo de un fichero que exporta.

// #include <stdint.h>
import "C"

//export sytueSucesoEquipo
func sytueSucesoEquipo(suceso C.int) { repartirSuceso(SucesoEquipo(suceso)) }

//export sytueMandoMedio
func sytueMandoMedio(sesion, mando C.int, segundos C.double) {
	pulsarMando(int(sesion), int(mando), float64(segundos))
}

// sytueEscribirPromesa devuelve el fallo, que libera quien llama, o nil.
//
//export sytueEscribirPromesa
func sytueEscribirPromesa(promesa C.int, destino *C.char) *C.char {
	err := cumplir(int(promesa), C.GoString(destino))
	if err != nil {
		return C.CString(err.Error())
	}
	return nil
}

//export sytueMenuPulsado
func sytueMenuPulsado(orden C.int, ventana C.uintptr_t) { menuPulsado(Orden(orden), uintptr(ventana)) }

//export sytueServicio
func sytueServicio(servicio, texto, rutas *C.char) {
	servir(C.GoString(servicio), C.GoString(texto), C.GoString(rutas))
}

// Aparte del hilo principal: quien enseñaba los ficheros puede borrar sus copias.
//
//export sytueVistaCerrada
func sytueVistaCerrada() { go vistaCambia(nil) }
