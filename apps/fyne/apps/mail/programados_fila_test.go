// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func dosProgramados() *servicioFalso {
	s := servicioConTodas()
	for i, asunto := range []string{"Informe", "Acta"} {
		s.programados = append(s.programados, api.MailScheduled{
			ID: "p" + strconvInt(i+1), Subject: asunto, Recipients: []string{"grace@example.org"},
			ReleaseAt: time.Now().Add(time.Duration(48+i) * time.Hour),
		})
	}
	return s
}

// camposDeHora son los dos campos de la edición abierta: la fecha y la hora.
func camposDeHora(w fyne.Window) []*ui.Entrada {
	return enCapas[*ui.Entrada](w)
}

// «No saldrán» y «Del servidor, sin enviar» llegan después de la lista y la repintan: la
// hora que se estaba escribiendo volvía a ser la de antes, y sin el foco.
//
// VISTO EN ROJO (2026-12-29): la fecha escrita ha vuelto a ser la programada.
func TestLaHoraNuevaNoSePierdeAlLlegarElResto(t *testing.T) {
	srv := &privateOutgoingUIService{
		privateDraftService: &privateDraftService{servicioFalso: dosProgramados(), port: &draftRevisionUIProbe{}},
		outbox:              &outboxBovedaFalso{outgoingUIProbe: &outgoingUIProbe{}},
	}
	b, w, _ := buzonConVentana(t, srv, fyne.NewSize(1280, 800))
	siguiente := aPasos(b)
	b.verProgramados()
	siguiente() // la lista; las otras dos siguen en camino
	ofrece(w, b.P.T.T("scheduled.editTime", nil)).AlPulsar()
	fecha := camposDeHora(w)[0]
	if !fecha.Enfocado() {
		t.Errorf("al abrir la edición el foco está en %T", w.Canvas().Focused())
	}
	fecha.PonerTexto("31/12/2031")
	siguiente()
	siguiente()
	despues := camposDeHora(w)[0]
	if despues.Texto() != "31/12/2031" {
		t.Errorf("la fecha escrita ha vuelto a ser la programada, %q", despues.Texto())
	}
	if !despues.Enfocado() {
		t.Error("y ha perdido el foco")
	}
}

// Cerrar la edición o decir que no devuelve el foco al botón que la abrió; si la hora ya no
// se puede cambiar, la lista se vuelve a pedir y la edición se cierra.
//
// VISTO EN ROJO (2026-12-29): al descartar, el foco está en "Descartar"; al decir que no, en
// "No"; la edición sigue abierta sobre una lista nueva.
func TestElFocoEnProgramados(t *testing.T) {
	s := &servicioProgramadosFusion{servicioFalso: dosProgramados()}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := b.P.T
	enfocado := func(clave string) {
		t.Helper()
		f, _ := w.Canvas().Focused().(*ui.Boton)
		if f == nil || f.Texto != tr.T(clave, nil) || f != ofrece(w, tr.T(clave, nil)) {
			t.Errorf("el foco está en %T %q y no en el botón %q de la fila", w.Canvas().Focused(), textoDe(f), tr.T(clave, nil))
		}
	}
	pulsar := func(clave string) {
		t.Helper()
		x := ofrece(w, tr.T(clave, nil))
		w.Canvas().Focus(x)
		x.AlPulsar()
	}
	b.verProgramados()
	pulsar("scheduled.editTime")
	pulsar("common.discard")
	enfocado("scheduled.editTime")
	pulsar("scheduled.sendNow")
	pulsar("common.no")
	enfocado("scheduled.sendNow")
	s.err = errors.New("ya ha salido")
	pulsar("scheduled.editTime")
	pulsar("scheduled.saveTime")
	if ofrece(w, tr.T("scheduled.saveTime", nil)) != nil {
		t.Error("la edición sigue abierta sobre una lista nueva")
	}
}

func textoDe(b *ui.Boton) string {
	if b == nil {
		return ""
	}
	return b.Texto
}

// En el teléfono las acciones y el campo de la hora caben en la fila: si no, bajan de línea.
//
// VISTO EN ROJO (2026-12-29): a 320, "Enviar ahora" va de -0.5 a 99.140625.
func TestLasAccionesDeProgramadosCabenEnElTelefono(t *testing.T) {
	for _, ancho := range []float32{320, 390} {
		b, w, _ := buzonConVentana(t, dosProgramados(), fyne.NewSize(ancho, 800))
		b.verProgramados()
		mirar := func() {
			t.Helper()
			for _, o := range recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
				_, es := o.(fyne.Focusable)
				return es && o.Visible()
			}) {
				x := fyne.CurrentApp().Driver().AbsolutePositionForObject(o).X
				if x < 0 || x+o.Size().Width > ancho {
					t.Errorf("a %g, %q va de %g a %g", ancho, o.(interface{ AccessibilityLabel() string }).AccessibilityLabel(), x, x+o.Size().Width)
				}
			}
		}
		mirar()
		ofrece(w, b.P.T.T("scheduled.editTime", nil)).AlPulsar()
		mirar()
		ofrece(w, b.P.T.T("scheduled.sendNow", nil)).AlPulsar()
		mirar()
	}
}
