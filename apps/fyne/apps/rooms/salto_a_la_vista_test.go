// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElSaltoSeRetiraConElSeparadorALaVista: «Saltar a no leído» lleva a «Nuevos
// mensajes». Con el separador ya en pantalla —pocos sin leer, o porque se ha subido
// a mano hasta él— el botón llevaba a lo que ya se ve y tapaba el principio de la
// lista. Se da por usado en cuanto el separador asoma, y no vuelve al repintar.
func TestElSaltoSeRetiraConElSeparadorALaVista(t *testing.T) {
	abrir := func(sinLeer int) *Historial {
		s := servicioConDos()
		base := time.Date(2026, 9, 22, 9, 0, 0, 0, time.UTC)
		for i := range 40 {
			s.mensajes["c1"] = append(s.mensajes["c1"], api.RoomsMessage{
				ID: "n" + strconv.Itoa(i), AuthorSub: "ana", AuthorName: "Ana", Body: "línea",
				CreatedAt: base.Add(time.Duration(i) * time.Minute),
			})
		}
		s.pend = []api.RoomsUnread{{ChannelID: "c1", Unread: sinLeer}}
		sa, _ := salaDePrueba(t, s)
		sa.Arrancar(context.Background())
		return sa.P.Canal.Historial
	}
	visible := func(h *Historial) bool {
		return slices.Contains(h.objetos, fyne.CanvasObject(h.salto)) && h.salto.Visible()
	}
	separador := func(h *Historial) (*container.Scroll, *Separador) {
		sc := h.cuerpo.(*container.Scroll)
		for _, o := range sc.Content.(*fyne.Container).Objects {
			if x, ok := o.(*Separador); ok && x.Acento {
				return sc, x
			}
		}
		t.Fatal("no se pinta «Nuevos mensajes»")
		return nil, nil
	}

	// Dos sin leer: el canal se abre por el final y el separador ya se ve.
	h := abrir(2)
	sc, sep := separador(h)
	if y := sep.Position().Y; y < sc.Offset.Y || y > sc.Offset.Y+sc.Size().Height {
		t.Fatalf("el separador (y = %v) no está en la vista [%v, %v]", y, sc.Offset.Y, sc.Offset.Y+sc.Size().Height)
	}
	if visible(h) {
		t.Error("con «Nuevos mensajes» en pantalla se ofrece saltar a él")
	}

	// Treinta: el separador queda arriba, fuera, y el botón tiene sentido…
	h = abrir(30)
	if !visible(h) {
		t.Fatal("con el separador fuera de la vista no se ofrece saltar")
	}
	// …hasta que se sube a mano y asoma.
	sc, sep = separador(h)
	sc.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, sc.Offset.Y-sep.Position().Y+10)})
	if visible(h) || !h.SaltoUsado {
		t.Errorf("con el separador a la vista el botón sigue (usado: %v)", h.SaltoUsado)
	}
	h.Refresh()
	if visible(h) {
		t.Error("un repintado devuelve el botón")
	}
}
