// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"errors"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// servicioConPrivado es el doble que sabe «Convertir en canal privado», como
// *api.Rooms. El doble base no lo sabe, y así se ve que sin el método no se ofrece.
type servicioConPrivado struct {
	*servicioFalso
	errPrivado error
}

func (s *servicioConPrivado) MakeChannelPrivate(_ context.Context, c string) (api.RoomsChannel, error) {
	s.apuntar("MakeChannelPrivate", c)
	if s.errPrivado != nil {
		return api.RoomsChannel{}, s.errPrivado
	}
	return api.RoomsChannel{ID: c, Kind: "private"}, nil
}

// officeConPrivado es Sytue Office: decide él, canal a canal, por lo que diga cada
// proveedor (el nivel de Matrix), sin mirar el rol de equipo de Rooms.
type officeConPrivado struct {
	*servicioConPrivado
	cerrables []string
}

func (s *officeConPrivado) PuedeHacerPrivado(c string) bool { return slices.Contains(s.cerrables, c) }

// rotulosMenu son los rótulos de los elementos de un menú, sin separadores.
func rotulosMenu(m *ui.Menu) []string {
	if m == nil {
		return nil
	}
	var out []string
	for _, e := range m.Elementos {
		if x, ok := e.(*ui.ElementoMenu); ok {
			out = append(out, x.Texto)
		}
	}
	return out
}

// ultimoAviso es el último aviso pedido, esté ya en pantalla o esperando turno.
func ultimoAviso(sa *Sala) *ui.Aviso {
	avisos := append(sa.P.Avisos.Avisos(), sa.P.Avisos.EnCola()...)
	if len(avisos) == 0 {
		return nil
	}
	return avisos[len(avisos)-1]
}

// TestReglasDeHacerPrivado es el gemelo de lib/hacerPrivado.test.ts: se ofrece en un
// público a quien lo administra, y un canal por defecto tiene su propia explicación.
//
// VISTO EN ROJO (2026-12-06): ofreciéndolo sin mirar la clase, un privado y un directo
// lo ofrecían; y con ClaveErrorPrivado devolviendo siempre «no se pudo», el 409 de
// `default_channel` perdía su explicación. Deshecho.
func TestReglasDeHacerPrivado(t *testing.T) {
	for _, caso := range []struct {
		c          Canal
		administra bool
		quiero     bool
	}{
		{Canal{ID: "c1", Clase: Publico}, true, true},
		{Canal{ID: "c1", Clase: Publico}, false, false},
		{Canal{ID: "p1", Clase: Privado}, true, false},
		{Canal{ID: "d1", Clase: Directo}, true, false},
	} {
		if got := OfreceHacerPrivado(caso.c, caso.administra); got != caso.quiero {
			t.Errorf("OfreceHacerPrivado(%v, %v) = %v", caso.c.Clase, caso.administra, got)
		}
	}
	porDefecto := &api.Error{Status: 409, Body: `{"error":{"code":"default_channel","message":"default"}}`}
	if got := ClaveErrorPrivado(porDefecto); got != "channel.makePrivateDefault" {
		t.Errorf("un canal por defecto dice %q", got)
	}
	for _, err := range []error{
		&api.Error{Status: 409, Body: `{"error":{"code":"conflict"}}`},
		&api.Error{Status: 403},
		errors.New("sin red"),
	} {
		if got := ClaveErrorPrivado(err); got != "channel.makePrivateFailed" {
			t.Errorf("%v dice %q", err, got)
		}
	}
}

// TestHacerPrivadoDesdeElMenu es `pedirHacerPrivado` de `ChatApp.tsx`: «Convertir en
// canal privado» sale en el menú de la fila y en el de la cabecera solo a quien
// administra un público y si el servicio sabe hacerlo; confirma antes de pedir nada;
// pone el candado ya, y si el servicio dice que no lo quita y avisa con la explicación
// del canal por defecto.
//
// VISTO EN ROJO (2026-12-06): sin el `marcarPrivado(c.ID, "public")` del fallo, el
// canal se quedaba con candado tras el 409; y llamando a HacerPrivado desde
// PedirHacerPrivado sin esperar a la confirmación, se pedía sin preguntar. Deshecho.
func TestHacerPrivadoDesdeElMenu(t *testing.T) {
	base := servicioConDos()
	base.rolEquipo = "admin"
	s := &servicioConPrivado{servicioFalso: base}
	sa, _ := salaDePrueba(t, base)
	sa.S = s
	sa.Arrancar(context.Background())
	l := sa.P.Lateral
	tr := sa.P.T
	ofrecer := tr.T("channel.makePrivate", nil)

	sa.MenuFila(l.Canales[0], sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); !slices.Contains(got, ofrecer) {
		t.Fatalf("a quien administra un público el menú de la fila no lo ofrece: %q", got)
	}
	sa.MenuCanal(sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuCanal); !slices.Contains(got, ofrecer) {
		t.Errorf("el menú de la cabecera no lo ofrece: %q", got)
	}
	// Un directo no tiene equipo al que cerrarlo.
	sa.MenuFila(l.Canales[1], sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
		t.Errorf("un directo lo ofrece: %q", got)
	}

	sa.PedirHacerPrivado(l.Canales[0])
	if sa.pregunta == nil || s.pidio("MakeChannelPrivate(c1)") {
		t.Fatal("se hace privado sin confirmar")
	}
	sa.pregunta.Cerrar()

	s.errPrivado = &api.Error{Status: 409, Body: `{"error":{"code":"default_channel","message":"default"}}`}
	sa.HacerPrivado(l.Canales[0])
	if a := ultimoAviso(sa); !s.pidio("MakeChannelPrivate(c1)") || l.Canales[0].Clase != Publico ||
		sa.P.Canal.Cabecera.Canal.Clase != Publico || a == nil ||
		a.Titulo != tr.T("channel.makePrivateDefault", nil) || a.Tono != ui.AvisoPeligro {
		t.Fatalf("un canal por defecto: carril %v, cabecera %v, aviso %+v",
			l.Canales[0].Clase, sa.P.Canal.Cabecera.Canal.Clase, a)
	}

	s.errPrivado = nil
	sa.HacerPrivado(l.Canales[0])
	if l.Canales[0].Clase != Privado || sa.P.Canal.Cabecera.Canal.Clase != Privado {
		t.Fatalf("hecho privado, carril %v y cabecera %v", l.Canales[0].Clase, sa.P.Canal.Cabecera.Canal.Clase)
	}
	// Ya privado, no se vuelve a ofrecer: no hay vuelta atrás ni nada más que cerrar.
	sa.MenuFila(l.Canales[0], sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
		t.Errorf("un privado lo sigue ofreciendo: %q", got)
	}
}

// TestHacerPrivadoNoSeOfreceSinPoder: a quien no administra no se le enseña, y un
// servicio que no sabe hacerlo (el doble base, un proveedor de Office sin el método)
// tampoco, aunque quien mira administre.
//
// VISTO EN ROJO (2026-12-06): sin mirar si el servicio es un HacedorPrivado, el doble
// base lo ofrecía al administrador en la fila y en la cabecera; y pasando `true` en
// vez de `puedeBorrar(c)`, salía a un miembro sin rol. Deshecho.
func TestHacerPrivadoNoSeOfreceSinPoder(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		rol    string
		sabe   bool
	}{
		{"miembro", "member", true},
		{"servicio sin el método", "admin", false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			base := servicioConDos()
			base.rolEquipo = caso.rol
			sa, _ := salaDePrueba(t, base)
			if caso.sabe {
				sa.S = &servicioConPrivado{servicioFalso: base}
			}
			sa.Arrancar(context.Background())
			ofrecer := sa.P.T.T("channel.makePrivate", nil)
			sa.MenuFila(sa.P.Lateral.Canales[0], sa.P.Canal.Cabecera)
			if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
				t.Errorf("se ofrece: %q", got)
			}
			sa.MenuCanal(sa.P.Canal.Cabecera)
			if got := rotulosMenu(sa.menuCanal); slices.Contains(got, ofrecer) {
				t.Errorf("la cabecera lo ofrece: %q", got)
			}
		})
	}
}

// TestSytueOfficeDecideCanalACanal: el Agregador dice él dónde se puede (en Matrix,
// donde tu nivel alcanza), sin mirar el rol de equipo de Rooms.
//
// VISTO EN ROJO (2026-12-06): sin la rama de DecidePrivado, un miembro sin rol de
// equipo no lo veía en una sala que su nivel sí deja cerrar. Deshecho.
func TestSytueOfficeDecideCanalACanal(t *testing.T) {
	base := servicioConDos()
	base.rolEquipo = "member"
	s := &officeConPrivado{servicioConPrivado: &servicioConPrivado{servicioFalso: base}, cerrables: []string{"c1"}}
	sa, _ := salaDePrueba(t, base)
	sa.S = s
	sa.Arrancar(context.Background())
	ofrecer := sa.P.T.T("channel.makePrivate", nil)
	sa.MenuFila(sa.P.Lateral.Canales[0], sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); !slices.Contains(got, ofrecer) {
		t.Fatalf("donde el proveedor deja, no se ofrece: %q", got)
	}
	s.cerrables = nil
	sa.MenuFila(sa.P.Lateral.Canales[0], sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
		t.Errorf("donde el proveedor no deja, se ofrece: %q", got)
	}
}

// TestLaTramaDeCanalPrivado es `channel_made_private`: el candado sin recargar en el
// carril y la cabecera, y en el canal abierto el aviso de que ha pasado, que es la
// constancia que queda. Una trama repetida no vuelve a avisar.
//
// VISTO EN ROJO (2026-12-06): sin el `case "channel_made_private"` de alLlegar, el
// canal seguía público hasta recargar; y sin la guarda de `Kind != "public"`, la
// trama repetida avisaba dos veces. Deshecho.
func TestLaTramaDeCanalPrivado(t *testing.T) {
	s := servicioConDos()
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	l := sa.P.Lateral
	antes := len(sa.P.Avisos.Avisos()) + len(sa.P.Avisos.EnCola())

	sa.alLlegar(api.RoomsEvent{Type: "channel_made_private", ChannelID: "c1"})
	a := ultimoAviso(sa)
	if l.Canales[0].Clase != Privado || sa.P.Canal.Cabecera.Canal.Clase != Privado {
		t.Fatalf("tras la trama, carril %v y cabecera %v", l.Canales[0].Clase, sa.P.Canal.Cabecera.Canal.Clase)
	}
	if a == nil || a.Tono != ui.AvisoInfo || a.Titulo != sa.P.T.T("channel.nowPrivate", i18n.Vars{"name": "equipo"}) {
		t.Fatalf("el aviso del canal abierto: %+v", a)
	}
	sa.alLlegar(api.RoomsEvent{Type: "channel_made_private", ChannelID: "c1"})
	if despues := len(sa.P.Avisos.Avisos()) + len(sa.P.Avisos.EnCola()); despues != antes+1 {
		t.Errorf("la trama repetida avisa otra vez: %d avisos y había %d", despues, antes)
	}
	// Un canal que no está en tu carril (no eras miembro) no hace nada.
	sa.alLlegar(api.RoomsEvent{Type: "channel_made_private", ChannelID: "ajeno"})
	if despues := len(sa.P.Avisos.Avisos()) + len(sa.P.Avisos.EnCola()); despues != antes+1 || len(l.Canales) != 2 {
		t.Errorf("la trama de un canal ajeno cambia algo: %d avisos, %d canales", despues, len(l.Canales))
	}
}
