// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"net/url"
	"testing"
	"time"
)

// espera devuelve lo que llegue por el canal, o false si en un rato no ha llegado nada.
func espera[T any](c <-chan T) (v T, ok bool) {
	select {
	case v = <-c:
		return v, true
	case <-time.After(200 * time.Millisecond):
		return v, false
	}
}

func enlaceDe(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// TestUnBotonSinClaveVivaNoHaceNada: el enlace de un botón lo puede escribir cualquier
// web, así que sin la clave de un aviso de ESTE proceso no archiva, ni contesta, ni nada:
// solo se sigue el destino, como un clic en un aviso viejo. VISTO EN ROJO atendiendo
// `accion` antes de mirar la clave.
func TestUnBotonSinClaveVivaNoHaceNada(t *testing.T) {
	hecho, sigue := make(chan string, 4), make(chan Destino, 4)
	AlSeguir(func(d Destino) { sigue <- d })
	t.Cleanup(func() { AlSeguir(nil) })
	a := Aviso{
		Esquema: "sytue-mail", Destino: Destino{Aviso: "n-1", Origen: "mail", Ruta: "/mail/inbox?m=1"},
		AlPulsar: func() { hecho <- "clic" },
		Acciones: []Accion{{ID: "archivar", Titulo: "Archivar"}},
		AlActuar: func(id, _ string) { hecho <- id },
	}
	clave := apuntar(a)

	falso := EnlaceDeAccion(EnlaceDeAviso(a.Esquema, "no", a.Destino), "archivar")
	if want := "sytue-mail:/_aviso?aviso=n-1&clave=no&origen=mail&ruta=%2Fmail%2Finbox%3Fm%3D1&accion=archivar"; falso != want {
		t.Fatalf("el enlace del botón es %q, y se esperaba %q", falso, want)
	}
	if !Pulsado(enlaceDe(t, falso)) {
		t.Fatal("el enlace de un botón no se reconoce como de un aviso")
	}
	if id, ok := espera(hecho); ok {
		t.Fatalf("un enlace con la clave inventada ha hecho %q", id)
	}
	if d, ok := espera(sigue); !ok || d != a.Destino {
		t.Fatalf("sin clave viva se tiene que abrir el destino: %+v, %v", d, ok)
	}

	// Con la clave de verdad se hace, y una sola vez: el mismo enlace, repetido, ya no.
	bueno := enlaceDe(t, EnlaceDeAccion(EnlaceDeAviso(a.Esquema, clave, a.Destino), "archivar"))
	Pulsado(bueno)
	if id, ok := espera(hecho); !ok || id != "archivar" {
		t.Fatalf("el botón de un aviso vivo ha hecho %q (%v)", id, ok)
	}
	Pulsado(bueno)
	if id, ok := espera(hecho); ok {
		t.Fatalf("la misma clave ha servido dos veces: %q", id)
	}
}

// TestUnBotonQueElAvisoNoOfreceEsUnClic: con la clave viva, una acción que ese aviso no
// llevaba no llega a quien la atiende. VISTO EN ROJO sin el `ofrecida` de `pulsar`.
func TestUnBotonQueElAvisoNoOfreceEsUnClic(t *testing.T) {
	hecho := make(chan string, 4)
	clave := apuntar(Aviso{
		AlPulsar: func() { hecho <- "clic" },
		Acciones: []Accion{{ID: "leida", Titulo: "Marcar como leída"}},
		AlActuar: func(id, _ string) { hecho <- id },
	})
	Pulsado(enlaceDe(t, EnlaceDeAccion(EnlaceDeAviso("sytue-mail", clave, Destino{}), "borrar")))
	if id, _ := espera(hecho); id != "clic" {
		t.Fatalf("se ha hecho %q", id)
	}
}

// TestLoEscritoLlegaSoloPorElSistema: la respuesta que la persona escribe en el aviso
// llega tal cual, pero nunca por el enlace (lo podría escribir una web) ni en un botón que
// no la pedía. VISTO EN ROJO leyendo `texto` de la consulta en `Pulsado`.
func TestLoEscritoLlegaSoloPorElSistema(t *testing.T) {
	hecho := make(chan [2]string, 4)
	a := Aviso{
		Acciones: []Accion{{ID: "responder", Titulo: "Responder", Texto: true}, {ID: "leida", Titulo: "Leída"}},
		AlActuar: func(id, texto string) { hecho <- [2]string{id, texto} },
	}
	const texto = " Voy en 5 min 🚲\n«ya»"
	for _, c := range []struct{ accion, quiere string }{{"responder", texto}, {"leida", ""}} {
		pulsadoCon(enlaceDe(t, EnlaceDeAviso("sytue-rooms", apuntar(a), Destino{})), c.accion, texto)
		if got, _ := espera(hecho); got != [2]string{c.accion, c.quiere} {
			t.Errorf("%s: ha llegado %q", c.accion, got)
		}
	}
	Pulsado(enlaceDe(t, EnlaceDeAccion(EnlaceDeAviso("sytue-rooms", apuntar(a), Destino{}), "responder")+"&texto=hola"))
	if got, _ := espera(hecho); got != [2]string{"responder", ""} {
		t.Errorf("por el enlace ha llegado %q", got)
	}
}

// TestCaenLosBotonesQueNoSeLeen: tres como mucho, y ninguno sin título o sin nombre.
func TestCaenLosBotonesQueNoSeLeen(t *testing.T) {
	got := accionesOfrecidas([]Accion{{ID: "a"}, {Titulo: "B"}, {ID: "1", Titulo: "1"}, {ID: "2", Titulo: "2"}, {ID: "3", Titulo: "3"}, {ID: "4", Titulo: "4"}})
	if len(got) != 3 || got[0].ID != "1" || got[2].ID != "3" {
		t.Errorf("se ofrecen %+v", got)
	}
}
