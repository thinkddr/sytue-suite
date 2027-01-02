// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// conLecturas es el servicio que sabe hasta cuándo ha leído cada persona, y conTiempoReal, el
// que deja caer la conexión.
type conLecturas struct {
	*servicioFalso
	leidos []api.RoomsReceipt
}

func (s *conLecturas) Receipts(_ context.Context, canal string) ([]api.RoomsReceipt, error) {
	s.apuntar("Receipts", canal)
	return s.leidos, nil
}

type conTiempoReal struct {
	*servicioFalso
	caida error
}

func (s *conTiempoReal) Listen(ctx context.Context, cs []string, al func(api.RoomsEvent)) error {
	if s.caida != nil {
		return s.caida
	}
	return s.servicioFalso.Listen(ctx, cs, al)
}

// «Visto» sale bajo el último mensaje propio del directo cuando la otra persona lo ha leído,
// y no antes; se pregunta cada quince segundos, solo en un directo y con la app a la vista.
// En uno de grupo dice cuántos.
//
// VISTO EN ROJO (2026-12-27): sin comparar la hora dice «Visto» de lo que nadie ha leído,
// y sin mirar si es un directo se pregunta también en los canales.
func TestVistoEnUnDirecto(t *testing.T) {
	base := servicioConDos()
	hora := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	base.mensajes["d1"] = []api.RoomsMessage{
		{ID: "a", AuthorSub: "yo", AuthorName: "Yo", Body: "¿vienes?", CreatedAt: hora},
		{ID: "b", AuthorSub: "yo", AuthorName: "Yo", Body: "¿o no?", CreatedAt: hora.Add(time.Minute)},
		{ID: "c", AuthorSub: "ana", AuthorName: "Ana", Body: "voy", CreatedAt: hora.Add(2 * time.Minute)},
	}
	s := &conLecturas{servicioFalso: base}
	leyo := func(cuando time.Time) {
		s.leidos = []api.RoomsReceipt{{Subject: "ana", LastReadAt: &cuando}, {Subject: "luis"}}
	}
	leyo(hora)
	sa, relojes := salaDePrueba(t, base)
	sa.S = s
	sa.Arrancar(context.Background())
	if s.pidio("Receipts(c1)") {
		t.Error("un canal pregunta quién lo ha visto")
	}
	sa.Elegir(canalDelCarril(t, sa, "d1"))
	vistos := func() (out [3]string) {
		for i, m := range sa.P.Canal.Historial.Mensajes {
			out[i] = m.Visto
		}
		return out
	}
	if v := vistos(); v != [3]string{} {
		t.Errorf("con el último sin leer dice %q", v)
	}
	leyo(hora.Add(time.Minute))
	relojes[CadaVisto]()
	if v := vistos(); v != [3]string{1: "Visto"} {
		t.Fatalf("leído, dice %q", v)
	}
	f := filaDe(t, sa.P.Canal.Historial, "b")
	if f.visto == nil || f.visto.Position().Y+f.visto.MinSize().Height > f.Size().Height ||
		f.visto.Position().X < f.Size().Width/2 {
		t.Errorf("«Visto» no está abajo a la derecha de su fila de %v", f.Size())
	}

	sa.canales[1].Peers = []string{"Ana Ruiz", "Luis"}
	sa.pintarMensajes()
	if v := vistos()[1]; v != "Visto por 1" {
		t.Errorf("en uno de grupo dice %q", v)
	}
	sa.EnSegundoPlano()
	if relojes[CadaVisto] != nil {
		t.Error("de fondo se sigue preguntando")
	}
	sa.EnPrimerPlano()
	if relojes[CadaVisto] == nil {
		t.Error("al volver no se vuelve a preguntar")
	}
}

// Con la conexión caída tu presencia se enseña «Sin conexión», y al volver se pide lo que
// llegó mientras tanto.
//
// VISTO EN ROJO (2026-12-27): sin apuntar la caída no se dice, y sin recargar al volver
// falta lo de entretanto.
func TestSinTiempoRealSeDiceYAlVolverSePoneAlDia(t *testing.T) {
	base := servicioConDos()
	s := &conTiempoReal{servicioFalso: base, caida: errors.New("caído")}
	sa, relojes := salaDePrueba(t, base)
	sa.S = s
	sa.Arrancar(context.Background())
	mia := func() ui.Presencia {
		t.Helper()
		e, ok := sa.P.Lateral.cabecera().(*fyne.Container).Objects[0].(*EstadoPropio)
		if !ok {
			t.Fatal("la cabecera no lleva tu estado")
		}
		test.WidgetRenderer(e)
		return e.Presencia
	}
	if p := mia(); p != ui.Desconectado {
		t.Errorf("con la conexión caída se enseña %v", p)
	}
	base.mensajes["c1"] = append(base.mensajes["c1"], api.RoomsMessage{
		ID: "entretanto", AuthorSub: "ana", AuthorName: "Ana", Body: "¿estás?", CreatedAt: base.mensajes["c1"][3].CreatedAt.Add(time.Minute),
	})
	s.caida, base.tramas = nil, []api.RoomsEvent{{Type: api.RoomsReady}}
	relojes[ReconectarBase]()
	if p := mia(); p != ui.EnLinea {
		t.Errorf("de vuelta se enseña %v", p)
	}
	if m := ultimoMensaje(sa); m.ID != "entretanto" {
		t.Errorf("de vuelta falta lo de entretanto: %+v", m)
	}
}
