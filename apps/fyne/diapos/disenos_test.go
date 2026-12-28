// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// TestLaListaVaciaDeDisposicionesNoEsLaDeSerie: sin `layouts` valen las tres de serie; con la
// lista vacía —se han borrado todas— no hay ninguna, y guardar la presentación la conserva.
func TestLaListaVaciaDeDisposicionesNoEsLaDeSerie(t *testing.T) {
	leer := func(s string) *Modelo {
		m, err := Leer([]byte(s))
		if err != nil || !m.Fiel([]byte(s)) {
			t.Fatalf("no se lee entera (%v): %s", err, s)
		}
		return m
	}
	if n := len(leer(`{"slides":[{"id":"a","boxes":[]}],"master":{"boxes":[]}}`).Disenos(sinTraducir)); n != len(Disposiciones) {
		t.Errorf("sin lista se ofrecen %d y son las de serie", n)
	}
	m := leer(`{"slides":[{"id":"a","boxes":[]}],"master":{"boxes":[],"layouts":[]}}`)
	if n := len(m.Disenos(sinTraducir)); n != 0 {
		t.Errorf("con la lista vacía se ofrecen %d", n)
	}
	if d := m.NuevaDiapoCon(m.disenoPorDefecto(0, sinTraducir), sinTraducir); len(d.Cajas) != 0 || d.Diseno != "" {
		t.Errorf("sin disposiciones la diapositiva nace en blanco: %+v", d)
	}
}

// TestLasDisposicionesSeCreanSeCopianYSeBorran: la primera que se toca convierte la lista en la
// de la presentación; la copia lleva sus formas con marcadores de identificador nuevo; y borrar
// una deja a sus diapositivas sin ella y con su contenido.
func TestLasDisposicionesSeCreanSeCopianYSeBorran(t *testing.T) {
	m := &Modelo{Diapos: []Diapo{{ID: "d", Cajas: []Caja{{ID: "t", HTML: "<p>Mío</p>"}}}}}
	id := m.NuevoDiseno("Portada", sinTraducir)
	if id != "diseno-1" || len(m.Patron.Disenos) != len(Disposiciones)+1 {
		t.Fatalf("id %q con %d disposiciones", id, len(m.Patron.Disenos))
	}
	m.Patron.Disenos[3].Decor = []Caja{{ID: "franja", Tipo: "shape"}}
	copia := m.diseno(m.DuplicarDiseno(id, "Copia", sinTraducir), sinTraducir)
	if copia == nil || copia.ID != "diseno-2" || len(copia.Decor) != 1 || len(copia.Cajas) != 2 ||
		copia.Cajas[0].ID == m.Patron.Disenos[3].Cajas[0].ID {
		t.Fatalf("la copia es %+v", copia)
	}
	m.AplicarDisposicion(0, id, sinTraducir)
	if d := m.Diapos[0]; d.Diseno != id || d.Cajas[0].HTML != "<p>Mío</p>" || len(d.Cajas) != 2 {
		t.Fatalf("aplicada: %+v", d)
	}
	m.RenombrarDiseno(id, "  "+strings.Repeat("a", 70))
	if n := len(m.diseno(id, sinTraducir).Nombre); n != maxNombre {
		t.Errorf("el nombre mide %d", n)
	}
	m.QuitarDiseno(id)
	if d := m.Diapos[0]; m.indiceDiseno(id) >= 0 || d.Diseno != "" || d.Cajas[0].HTML != "<p>Mío</p>" {
		t.Errorf("al borrarla, la diapositiva queda %+v", d)
	}
	for len(m.Patron.Disenos) < MaxDisenos {
		m.NuevoDiseno("x", sinTraducir)
	}
	if got := m.NuevoDiseno("de más", sinTraducir); got != "" || len(m.Patron.Disenos) != MaxDisenos {
		t.Errorf("pasado el tope se ha creado %q", got)
	}
}

// TestLaDiapositivaNuevaLlevaSuDisposicion: `defaultNewLayoutId`.
func TestLaDiapositivaNuevaLlevaSuDisposicion(t *testing.T) {
	una := Diseno{ID: "una", Cajas: []Caja{{ID: "a"}}}
	dos := Diseno{ID: "dos", Cajas: []Caja{{ID: "a"}, {ID: "b"}}}
	m := &Modelo{Diapos: []Diapo{{ID: "d"}, {ID: "e", Diseno: "una"}}}
	if got := m.disenoPorDefecto(0, sinTraducir); got != DispTituloCuerpo {
		t.Errorf("de serie nace con %q", got)
	}
	m.Patron = &Patron{Cajas: []Caja{}, Disenos: []Diseno{una, dos}}
	if a, b := m.disenoPorDefecto(0, sinTraducir), m.disenoPorDefecto(1, sinTraducir); a != "dos" || b != "una" {
		t.Errorf("sin la de serie: %q (toca la de dos marcadores) y %q (toca la de la activa)", a, b)
	}
	if d := m.NuevaDiapoCon("dos", sinTraducir); d.Diseno != "dos" || len(d.Cajas) != 2 || d.Cajas[0].ID == "a" {
		t.Errorf("la diapositiva nueva es %+v", d)
	}
}

// TestEditarUnaDisposicionDesdeLaBanda: elegirla la hace de la presentación y pasa a editarla;
// en ella solo entra texto y formas; el nombre se cambia sin rehacer la banda, que tiraría el
// foco; y deshacer su creación deja el patrón y no una disposición que ya no existe.
func TestEditarUnaDisposicionDesdeLaBanda(t *testing.T) {
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[]}]}`)
		e.EditarPatron()
		e.ElegirDiseno(DispDosColumnas)
		if e.DisenoEditado() != DispDosColumnas || len(e.m.Patron.Disenos) != len(Disposiciones) {
			t.Fatalf("se edita %q con %+v", e.DisenoEditado(), e.m.Patron)
		}
		antes := len(e.cajasEdit())
		e.NuevoGrafico()
		e.NuevoDiagrama("list")
		if len(e.cajasEdit()) != antes || avisosCon(e, "Una disposición solo lleva marcadores de texto.") == 0 {
			t.Error("en una disposición no entran gráficos ni diagramas, y se dice")
		}
		banda := e.bandaDelPatron()
		banda.nombre.campo.PonerTexto("Comparar")
		banda.nombre.confirmar()
		if e.m.diseno(DispDosColumnas, e.t).Nombre != "Comparar" || e.bandaDelPatron() != banda {
			t.Error("cambiar el nombre no rehace la banda")
		}
		e.NuevaDisposicion()
		if e.DisenoEditado() != "diseno-1" || e.m.diseno("diseno-1", e.t).Nombre != "Disposición 4" {
			t.Fatalf("la nueva es %q", e.DisenoEditado())
		}
		e.Deshacer(false)
		if e.DisenoEditado() != "" || !e.EditandoPatron() {
			t.Errorf("deshecha, se sigue editando %q", e.DisenoEditado())
		}
	})
}
