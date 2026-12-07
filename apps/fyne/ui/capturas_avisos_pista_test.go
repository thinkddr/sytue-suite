// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestCapturasDeAvisosYPista deja con SYTUE_CAPTURAS lo que la auditoría del 2026-11-24
// no pudo mirar en una captura quieta (DS-03 y DS-05): cuatro avisos seguidos —tres en
// la esquina y el cuarto esperando, sin pintarse— y la pista de un botón de icono con
// el puntero encima, pasado su retardo. En el teléfono de 390×844 y el escritorio de
// 1280×800, claro y oscuro. Solo se asegura de retratar lo que toca (tres en pantalla y
// uno en cola, la pista abierta); lo comprueban `TestElCuartoAvisoEsperaEnCola` y
// `TestElBotonIconoEnseñaSuPistaDeSerie`. Mirado el 2026-12-05: los tres avisos abajo a
// la derecha, el cuarto sin pintar, y la pista bajo el botón sin salirse de la ventana.
func TestCapturasDeAvisosYPista(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		for _, tam := range []fyne.Size{fyne.NewSize(390, 844), fyne.NewSize(1280, 800)} {
			sufijo := fmt.Sprintf("%d-%s", int(tam.Width), modo)

			// DS-03: los cuatro avisos de una importación con un fallo por medio.
			fondo := canvas.NewRectangle(tema.Color("bg", v))
			p := NuevaPilaAvisos()
			w := test.NewTempWindow(t, container.NewStack(fondo, p))
			w.SetPadded(false)
			w.Resize(tam)
			deshacer := NuevoAviso(AvisoExito, "12 fotos movidas a «Viaje»", "")
			deshacer.RotuloAccion, deshacer.AlPulsarAccion = "Deshacer", func() {}
			for _, a := range []*Aviso{
				NuevoAviso(AvisoInfo, "Subiendo 3 ficheros", "presupuesto.ods, planos.pdf y acta.odt"),
				deshacer,
				NuevoAviso(AvisoPeligro, "No se ha podido subir «planos.pdf»", "El fichero pasa del tamaño máximo de 5 GB."),
				NuevoAviso(AvisoAdvertencia, "Te queda poco espacio", "Usas el 92 % de tu almacenamiento."),
			} {
				a.Duracion = time.Hour // que ninguno se vaya mientras se retrata
				p.Notificar(a)
			}
			if len(p.Avisos()) != MaxAvisosVisibles || len(p.EnCola()) != 1 {
				t.Fatalf("en pantalla %d y en cola %d", len(p.Avisos()), len(p.EnCola()))
			}
			esperarReloj(400 * time.Millisecond) // el fundido de entrada
			guardarEn(t, dir, "avisos-"+sufijo+".png", w.Canvas().Capture())
			for len(p.Avisos()) > 0 {
				for _, a := range p.Avisos() {
					p.Descartar(a)
				}
			}

			// DS-05: la pista, con el puntero encima del botón.
			ultimoCierrePista = time.Time{}
			b := NuevoBotonIcono(iconos.Lapiz, "Archivar la conversación", nil)
			fondo2 := canvas.NewRectangle(tema.Color("surface", v))
			w2 := test.NewTempWindow(t, container.NewStack(fondo2, container.NewWithoutLayout(b)))
			w2.SetPadded(false)
			w2.Resize(tam)
			b.Resize(b.MinSize())
			b.Move(fyne.NewPos(tam.Width-b.MinSize().Width-16, 16)) // arriba a la derecha, como en una cabecera
			test.MoveMouse(w2.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(b).AddXY(10, 10))
			esperarReloj(RetardoPista + 400*time.Millisecond)
			if pista := b.ayudaAbierta(); pista == nil || !pista.Abierta() {
				t.Fatal("la pista no se ha abierto con el puntero encima")
			}
			guardarEn(t, dir, "pista-"+sufijo+".png", w2.Canvas().Capture())
			test.MoveMouse(w2.Canvas(), fyne.NewPos(1, tam.Height-1))
		}
	}
}
