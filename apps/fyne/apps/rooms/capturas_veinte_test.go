// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasDeLasVeinte deja en SYTUE_CAPTURAS las funciones del 2026-12-22 para
// mirarlas, en claro y oscuro, a 1280 y a 390. Sin la variable no hace nada.
func TestCapturasDeLasVeinte(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	for _, e := range []struct {
		nombre string
		al     func(*Sala, *tarjetaDeSonido, map[time.Duration]func())
	}{
		{"canal", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			if !sa.borrandose.Espera("mio") {
				sa.PedirBorrar(sa.mensajeDePrueba(t, "mio"))
			}
			sa.P.Canal.Historial.IrAlFinal()
		}},
		{"lateral", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.ponerRecordatorio(Recordatorio{Canal: "c1", Mensaje: "m1", Cuando: sa.ahora().Add(time.Hour).UnixMilli()})
			sa.P.armazon.AbrirCajon()
		}},
		{"menciones", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.cerrarDerecho() // Abrir el que ya está abierto lo cierra
			sa.AbrirPanel(PanelMenciones)
		}},
		{"recordatorios", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			if len(sa.recordatorios) == 0 {
				sa.ponerRecordatorio(Recordatorio{Canal: "c1", Mensaje: "largo", Cuando: sa.ahora().Add(time.Hour).UnixMilli()})
			}
			sa.cerrarDerecho()
			sa.AbrirPanel(PanelRecordatorios)
		}},
		{"seleccion", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.soltarSeleccion()
			sa.alternarElegido(sa.mensajeDePrueba(t, "m1"))
			sa.alternarElegido(sa.mensajeDePrueba(t, "m4"))
		}},
		{"recordar", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.PedirRecordar("c1", "m1")
		}},
		{"fecha", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) { sa.AbrirIrAFecha() }},
		{"respuestas", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.respuestas = []Respuesta{
				{Nombre: "gracias", Texto: "Gracias por avisar, lo miro esta tarde."},
				{Nombre: "guardia", Texto: strings.Repeat("Estoy de guardia y contesto en cuanto pueda. ", 4)},
			}
			sa.AbrirRespuestas(sa.P.Canal.Compositor)
		}},
		{"emojis", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.anotarEmoji("🎉")
			sa.anotarEmoji("👀")
			sa.AbrirEmojis(sa.P.Canal.Compositor, func(string) {})
		}},
		{"visor", func(sa *Sala, _ *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.Ficheros = ficheroDe{&ficherosFalso{}, imagenDeMuestra(t)}
			sa.AbrirVisor("c1", []Adjunto{{ID: "i1", Nombre: "plano.png", Tipo: "image/png"}, {ID: "i2", Nombre: "b.png", Tipo: "image/png"}}, 0)
			sa.pregunta.Foco.(*imagenAmpliable).paso(1)
		}},
		{"voz-graba", func(sa *Sala, d *tarjetaDeSonido, plazos map[time.Duration]func()) {
			sa.descartarVoz()
			sa.GrabarVoz()
			d.hablar(12 * time.Second)
			plazos[cadaVoz]()
		}},
		{"voz-lista", func(sa *Sala, d *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.descartarVoz()
			sa.GrabarVoz()
			d.hablar(12 * time.Second)
			sa.voz.terminar(true)
		}},
		{"voz-fallo", func(sa *Sala, d *tarjetaDeSonido, _ map[time.Duration]func()) {
			sa.descartarVoz()
			sa.GrabarVoz()
			d.capturado(make([]int16, llamada.Tramo))
			sa.voz.terminar(false)
		}},
	} {
		sa, s, _, d, plazos := salaConTarjeta(t)
		s.mensajes["c1"][1] = api.RoomsMessage{
			ID: "m2", AuthorSub: "ana", AuthorName: "Ana", Body: "Os lo cuento aquí, y sigue en #equipo", CreatedAt: s.mensajes["c1"][0].CreatedAt.Add(time.Minute),
			Attachments: []api.RoomsAttachment{{FileID: "n1", Name: "audio-2026-12-22-0905.wav", ContentType: TipoVoz, SizeBytes: 320_044}},
		}
		s.mensajes["c1"][0].ChannelID, s.mensajes["c1"][0].Mentions = "c1", []string{"yo"}
		sa.Elegir(sa.P.Lateral.Canales[1])
		sa.Elegir(sa.P.Lateral.Canales[0])
		w := fyne.CurrentApp().Driver().AllWindows()
		montaje.Capturar(t, w[len(w)-1], "veinte-"+e.nombre, iconos.Rooms, func(montaje.MedidaCaptura) {
			c := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
			for c.Overlays().Top() != nil {
				c.Overlays().Remove(c.Overlays().Top())
			}
			sa.P.armazon.CerrarCajon()
			e.al(sa, d, plazos)
		})
	}
}

// imagenDeMuestra es un ajedrez de color: se ve dónde acaba y si está recortado.
func imagenDeMuestra(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 640, 420))
	for y := range 420 {
		for x := range 640 {
			c := color.NRGBA{R: uint8(x / 3), G: 120, B: uint8(y / 2), A: 255} //nolint:gosec // caben
			if (x/40+y/40)%2 == 0 {
				c.G = 180
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestCapturasDeLaVozEnLaLlamada: el reloj, el aviso de silenciado, «Hablando» y el menú.
func TestCapturasDeLaVozEnLaLlamada(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	for _, e := range []string{"mudo", "hablando", "menu"} {
		p := vistaDePrueba(t)
		v, c := p.v, p.c
		v.Titulo = "Revisión trimestral con el equipo de guardias"
		p.ahora = p.ahora.Add(65 * time.Minute)
		p.plazos[latidoLlamada]()
		v.conTeclaLarga = true
		w := fyne.CurrentApp().Driver().AllWindows()
		montaje.Capturar(t, w[len(w)-1], "veinte-llamada-"+e, iconos.Rooms, func(montaje.MedidaCaptura) {
			for c.Overlays().Top() != nil {
				c.Overlays().Remove(c.Overlays().Top())
			}
			switch e {
			case "mudo":
				v.mudoALaVista = true
			case "hablando":
				v.hablando = true
			case "menu":
				v.PulsarHablar = true
				test.Tap(v.barra.Objects[len(v.barra.Objects)-2].(*ui.Boton))
			}
			v.Refresh()
		})
	}
}
