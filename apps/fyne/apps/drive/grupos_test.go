// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Jueves 12 de noviembre de 2026 a las 10:30 en Madrid: los mismos casos que
// `lib/grupos-fecha.test.ts` de la web.
func jueves(t *testing.T) (time.Time, func(dia, h, m int) time.Time) {
	t.Helper()
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Skip("sin zona Europe/Madrid:", err)
	}
	local := func(dia, h, m int) time.Time { return time.Date(2026, 11, dia, h, m, 0, 0, madrid) }
	return local(12, 10, 30), local
}

func TestLosTramosSonDiasDeCalendarioYLaSemanaEmpiezaElLunes(t *testing.T) {
	ahora, local := jueves(t)
	casos := []struct {
		cuando time.Time
		quiero GrupoFecha
	}{
		{local(12, 0, 1), GrupoHoy},
		{local(11, 23, 50), GrupoAyer},
		{local(11, 0, 0), GrupoAyer},
		{local(10, 12, 0), GrupoEstaSemana},
		{local(9, 0, 0), GrupoEstaSemana},
		{local(8, 23, 59), GrupoAntes},
		{local(1, 12, 0), GrupoAntes},
		{local(13, 9, 0), GrupoHoy},
		{time.Time{}, GrupoAntes},
		// El servicio manda UTC: cuenta el instante, no la zona en que llega. Las 23:30
		// UTC del miércoles son ya las 00:30 del jueves en Madrid.
		{time.Date(2026, 11, 11, 23, 30, 0, 0, time.UTC), GrupoHoy},
	}
	for _, c := range casos {
		if got := GrupoDeFecha(c.cuando, ahora); got != c.quiero {
			t.Errorf("%s: tramo %d, quiero %d", c.cuando, got, c.quiero)
		}
	}
	// Pasada la medianoche, lo de hace diez minutos ya es de ayer.
	if got := GrupoDeFecha(local(11, 23, 59), local(12, 0, 9)); got != GrupoAyer {
		t.Errorf("las 23:59 de anoche vistas a las 00:09: tramo %d", got)
	}
	// Un lunes, lo del domingo es «Ayer» y lo del sábado, «Antes».
	lunes := local(9, 9, 0)
	if GrupoDeFecha(local(8, 18, 0), lunes) != GrupoAyer || GrupoDeFecha(local(7, 18, 0), lunes) != GrupoAntes {
		t.Error("un lunes, la semana anterior no es «Esta semana»")
	}
	// Y un domingo, la semana va del lunes al viernes.
	domingo := local(15, 9, 0)
	if GrupoDeFecha(local(9, 8, 0), domingo) != GrupoEstaSemana || GrupoDeFecha(local(8, 23, 0), domingo) != GrupoAntes {
		t.Error("un domingo, el lunes ya no cuenta como «Esta semana»")
	}
}

func TestAgruparConservaElOrdenYOmiteLosTramosVacios(t *testing.T) {
	ahora, local := jueves(t)
	el := func(id string, cuando time.Time) Elemento { return Elemento{ID: id, Modificado: cuando} }
	tramos := AgruparPorFecha([]Elemento{
		el("a", local(12, 9, 0)), el("b", local(11, 12, 0)), el("c", local(1, 12, 0)),
		el("d", local(12, 8, 0)), el("e", time.Time{}),
	}, ahora)
	got := make([]string, 0, len(tramos))
	for _, tr := range tramos {
		got = append(got, strings.Join(append([]string{claveGrupo[tr.Grupo]}, ids(tr.Elementos)...), " "))
	}
	quiero := []string{"recent.group.today a d", "recent.group.yesterday b", "recent.group.earlier c e"}
	if !slices.Equal(got, quiero) {
		t.Errorf("tramos %q, quiero %q", got, quiero)
	}
	if AgruparPorFecha(nil, ahora) != nil {
		t.Error("sin elementos no debe haber tramos")
	}
}

// rotulosDeTramo son los textos de los rótulos de tramo pintados, en orden.
func rotulosDeTramo(o fyne.CanvasObject) []string {
	var out []string
	recorrer(o, func(o fyne.CanvasObject) {
		c, ok := o.(*fyne.Container)
		if !ok {
			return
		}
		if _, ok := c.Layout.(*enTramo); !ok {
			return
		}
		var b strings.Builder
		for _, l := range c.Objects {
			b.WriteString(l.(*canvas.Text).Text)
		}
		out = append(out, b.String())
	})
	return out
}

// TestRecientesPintaLosRotulosDeSusTramos: «Recientes» lleva un rótulo por tramo con
// algo, escrito como se escribe (sin versalitas desde el ADR 0092) y en el orden de los
// tramos, en la lista y en la cuadrícula; «Favoritos», ninguno.
//
// VISTO EN ROJO (27-12-2026) sin `ajustarTramos` y sin los tramos de la cuadrícula.
func TestRecientesPintaLosRotulosDeSusTramos(t *testing.T) {
	ahora, local := jueves(t)
	tr := traductor(t)
	els := []Elemento{
		{ID: "f1", Nombre: "acta.md", Tamano: 10, Modificado: local(12, 9, 0), Ruta: "/acta.md"},
		{ID: "f2", Nombre: "plano.pdf", Tamano: 10, Modificado: local(10, 9, 0), Ruta: "/plano.pdf"},
		{ID: "f3", Nombre: "viejo.txt", Tamano: 10, Modificado: local(2, 9, 0), Ruta: "/viejo.txt"},
	}
	for _, s := range []Seccion{Recientes, Favoritos} {
		for _, rejilla := range []bool{false, true} {
			e := NuevoExplorador(tr)
			e.Plana, e.Rejilla, e.Fase, e.Ventana, e.Ahora, e.Elementos = s, rejilla, Exito, 1280, ahora, els
			w := test.NewWindow(e.Objeto(tema.Claro))
			w.Resize(fyne.NewSize(1020, 744))
			got := rotulosDeTramo(w.Content())
			w.Close()
			var quiero []string
			if s == Recientes {
				for _, k := range []string{"recent.group.today", "recent.group.thisWeek", "recent.group.earlier"} {
					quiero = append(quiero, tr.T(k, nil))
				}
			}
			if !slices.Equal(got, quiero) {
				t.Errorf("sección %d, cuadrícula %v: rótulos %q, quiero %q", s, rejilla, got, quiero)
			}
		}
	}
}
