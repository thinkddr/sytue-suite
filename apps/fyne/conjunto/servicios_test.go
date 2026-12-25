// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// TestCadaServicioVaASuSeccion: los cuatro tienen quien los atienda, y uno de un producto que
// el binario no lleva no toca nada. VISTO EN ROJO sin `ServicioAdjuntar` en la tabla: «Enviar
// con Sytue Mail» no hacía nada.
func TestCadaServicioVaASuSeccion(t *testing.T) {
	a := test.NewTempApp(t)
	var pedir func(servicio, texto string, rutas []string)
	alServicio = func(f func(string, string, []string)) { pedir = f }
	delante := 0
	traerVentana = func(fyne.Window) { delante++ }
	t.Cleanup(func() { alServicio, traerVentana = escritorio.AlServicio, sesion.MostrarVentana })

	var llegado []string
	secciones := map[string]*Montada{}
	for _, p := range []string{"notes", "mail", "drive"} {
		secciones[p] = &Montada{AlServicio: func(s, texto string, rutas []string) {
			llegado = append(llegado, p+" "+s+" "+texto+" "+slices.Concat(rutas, []string{""})[0])
		}}
	}
	atenderServicios(a.NewWindow(""), func(p string) *Montada { return secciones[p] })
	pedir(escritorio.ServicioNota, "pan", nil)
	pedir(escritorio.ServicioCorreo, "hola", nil)
	pedir(escritorio.ServicioAdjuntar, "", []string{"/a.pdf"})
	pedir(escritorio.ServicioSubir, "", []string{"/b.pdf"})
	fyne.DoAndWait(func() {})
	if want := []string{"notes nota pan ", "mail correo hola ", "mail adjuntar  /a.pdf", "drive subir  /b.pdf"}; !slices.Equal(llegado, want) || delante != 4 {
		t.Errorf("llega %q, con la ventana delante %d veces", llegado, delante)
	}
	delete(secciones, "mail")
	pedir(escritorio.ServicioCorreo, "hola", nil)
	fyne.DoAndWait(func() {})
	if len(llegado) != 4 || delante != 4 {
		t.Errorf("sin Mail dentro, llega %q", llegado)
	}
}

// TestSytueOneArrancadaAlEntrarNoEnseñaLaVentana: el bucle es el de la principal, que en ese
// caso no abre nada; con `ShowAndRun` saldría la ventana cada vez que se enciende el Mac.
// VISTO EN ROJO llamando siempre a `ShowAndRun`.
func TestSytueOneArrancadaAlEntrarNoEnseñaLaVentana(t *testing.T) {
	a := test.NewTempApp(t)
	corridas := 0
	h := &anfitrion{w: a.NewWindow(""), secciones: []*viva{{m: &Montada{Bucle: func() { corridas++ }}}}}
	h.bucle()
	if corridas != 1 {
		t.Errorf("el bucle de la principal corre %d veces", corridas)
	}
}
