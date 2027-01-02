// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElBotonDerechoNoMarca: marcar sin la casilla es la pulsación larga del dedo; con el
// ratón, el botón derecho llega por el mismo sitio.
//
// VISTO EN ROJO: un clic derecho en una fila la marcaba y abría la barra de selección.
func TestElBotonDerechoNoMarca(t *testing.T) {
	f := NuevaFilaConversacion()
	marcadas := 0
	f.ConCasilla, f.AlMarcar = true, func() { marcadas++ }
	f.TappedSecondary(&fyne.PointEvent{})
	if marcadas != 0 {
		t.Error("el botón derecho del ratón marca la fila")
	}
	t.Cleanup(ui.TactilDePrueba(true))
	f.TappedSecondary(&fyne.PointEvent{})
	if marcadas != 1 {
		t.Error("la pulsación larga ya no marca")
	}
}

// TestElVacioDeUnaBusquedaAcotadaDejaSalir: sin resultados en la carpeta, «En todo el correo»
// está siempre, también con un filtro puesto y al lado de «Cargar más» (MessageList.tsx).
//
// VISTO EN ROJO: tras el tope de páginas solo quedaba «Cargar más», y con un filtro, «Ver
// todas»; ninguna sacaba de la carpeta.
func TestElVacioDeUnaBusquedaAcotadaDejaSalir(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	x := b.P.Bandeja
	x.Estado, x.Buscando, x.Consulta, x.SoloCarpeta, x.Conversaciones = Vacio, true, "obra", true, nil
	acotada := true
	x.AlAcotar = func(si bool) { acotada = si }
	tr := b.P.T
	for _, c := range []struct {
		filtro  FiltroRapido
		tope    bool
		botones []string
	}{
		{FiltroTodas, false, []string{"list.scopeAll"}},
		{FiltroNoLeidas, false, []string{"list.scopeAll"}},
		{FiltroTodas, true, []string{"common.loadMore", "list.scopeAll"}},
	} {
		x.Filtro, x.FiltroTope = c.filtro, c.tope
		x.Refresh()
		v := vacioVisible(x)
		if v == nil || v.Descripcion != tr.T("filter.emptyDescription", nil) {
			t.Fatalf("%+v: el vacío dice %+v", c, v)
		}
		var hay []*ui.Boton
		for _, o := range []fyne.CanvasObject{v.Accion, v.AccionSecundaria} {
			if o != nil {
				hay = append(hay, o.(*ui.Boton))
			}
		}
		if len(hay) != len(c.botones) {
			t.Fatalf("%+v: hay %d botones", c, len(hay))
		}
		for i, clave := range c.botones {
			if hay[i].Texto != tr.T(clave, nil) {
				t.Errorf("%+v: el botón %d dice %q", c, i, hay[i].Texto)
			}
		}
		acotada = true
		hay[len(hay)-1].Tapped(nil)
		if acotada {
			t.Error("«En todo el correo» no quita el ámbito")
		}
	}
}

// TestUnBuzonDeSoloLecturaVacioOfreceRedactar: escribir no cambia nada del buzón compartido, y
// la web lo ofrece igual.
//
// VISTO EN ROJO: el vacío salía sin botón.
func TestUnBuzonDeSoloLecturaVacioOfreceRedactar(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 744))
	x := b.P.Bandeja
	x.Estado, x.Conversaciones, x.SoloLectura, x.Rol = Vacio, nil, true, "inbox"
	x.Refresh()
	if v := vacioVisible(x); v == nil || v.Accion == nil || v.Accion.(*ui.Boton).Texto != b.P.T.T("nav.compose", nil) {
		t.Errorf("sin «Redactar»: %+v", v)
	}
}

// TestLosNoLeidosExternosSonLosDelBuzonEntero: la píldora del teléfono dice los de la carpeta,
// no los que da la casualidad de haber cargado (`unreadBadgeCount`), también con el filtro.
//
// VISTO EN ROJO: con 40 sin leer en Gmail decía 1.
func TestLosNoLeidosExternosSonLosDelBuzonEntero(t *testing.T) {
	b, _ := buzonConGmail(t)
	b.P.Menu.Cuentas = []CuentaDeBuzones{{ID: "nueva", Carpetas: []api.ExternalMailFolder{{ID: "INBOX", Unread: 40}}}}
	b.P.Menu.Unificados = []BuzonUnificado{{Rol: "inbox", NoLeidos: 55}, {Rol: "sent", NoLeidos: 3}}
	cargadas := []Conversacion{{SinLeer: true}, {}}
	for _, c := range []struct {
		vista  VistaExterna
		quiero int
	}{
		{VistaExterna{Cuenta: "nueva", Carpeta: "INBOX"}, 40},
		{VistaExterna{Unificado: "inbox"}, 55},
		{VistaExterna{Unificado: "sent"}, 1},
	} {
		b.externa, b.P.Bandeja.Filtro = &c.vista, FiltroNoLeidas
		if n := b.noLeidosVista(cargadas); n != c.quiero {
			t.Errorf("%+v: %d no leídos y tocaban %d", c.vista, n, c.quiero)
		}
	}
	b.externa = nil
}

// TestVerFilaNoLaDejaBajoElRotulo: subiendo con las flechas, la fila queda por debajo del
// rótulo de fecha pegado (`scroll-pt` de la lista).
//
// VISTO EN ROJO: el foco se quedaba medio tapado por «Hoy».
func TestVerFilaNoLaDejaBajoElRotulo(t *testing.T) {
	b, _, _ := buzonConVentana(t, listaLarga(40), fyne.NewSize(1280, 744))
	r := b.P.Bandeja.r
	r.lista.ScrollToOffset(1500)
	b.P.Bandeja.VerFila(10)
	arriba := r.yDeCelda(r.celdaDeConv(10)) - r.lista.GetScrollOffset()
	if arriba < AltoGrupoFecha {
		t.Errorf("la fila asoma a %v del borde y el rótulo pegado mide %v", arriba, AltoGrupoFecha)
	}
}
