// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Marcar todo como leído» llega a la app de Fyne. La web
// lo tenía en la cabecera de la lista; aquí no había forma de poner leída una carpeta
// entera sin abrir hilo por hilo.
//
// Estos guardianes vigilan que el botón esté donde la web lo pone (carpeta propia con
// no leídos, nunca en una búsqueda) y que la orden recorra la carpeta ENTERA, página a
// página, marcando cada no leído por su lado: el buzón privado de la bóveda rechaza
// los lotes (`changeMessage` del núcleo exige un solo id), así que un `SetFlagMany`
// con varios ids fallaría siempre.

// servicioUnoPorUno es el doble con la regla del núcleo privado: un cambio, un id.
type servicioUnoPorUno struct {
	*servicioFalso
	lotes int // llamadas con más de un id
}

func (s *servicioUnoPorUno) SetFlagMany(ctx context.Context, ids []string, marca string, poner bool) error {
	if len(ids) != 1 {
		s.lotes++
		return api.ErrPrivateMailOperation
	}
	return s.servicioFalso.SetFlagMany(ctx, ids, marca, poner)
}

// conNoLeidosEnDosPaginas es Recibidos con un no leído en cada página.
func conNoLeidosEnDosPaginas() *servicioUnoPorUno {
	s := servicioConTodas()
	s.carpetas[2].UnreadEmails = 2 // «in»
	s.paginas = map[string][]api.MailMessage{
		"": {
			sobre("m1", "h1", "in", "Calendario", false, 0),
			sobre("m2", "h2", "in", "Encuesta", true, time.Hour),
		},
		"c2": {
			sobre("m5", "h5", "in", "Presupuesto", false, 3*time.Hour),
			sobre("m4", "h4", "in", "Factura", true, 4*time.Hour),
		},
	}
	s.siguiente = map[string]string{"": "c2"}
	return &servicioUnoPorUno{servicioFalso: s}
}

func TestMarcarTodoLeidoRecorreLaCarpetaEntera(t *testing.T) {
	s := conNoLeidosEnDosPaginas()
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	if !b.P.Bandeja.ConLeerTodo {
		t.Fatal("Recibidos tiene no leídos y la cabecera no ofrece «Marcar todo como leído»")
	}
	carpetasAntes := s.pidio("Mailboxes")

	b.P.Bandeja.AlLeerTodo()

	if s.lotes > 0 {
		t.Errorf("se han pedido %d marcas en lote: el buzón privado las rechaza", s.lotes)
	}
	if !slices.Equal(s.marcados, []string{"m1", "m5"}) {
		t.Errorf("se han marcado %v; tenían que ser los dos no leídos, también el de la página que no estaba cargada", s.marcados)
	}
	if s.pidio("Mailboxes") != carpetasAntes+1 {
		t.Error("tras marcar no se han vuelto a pedir las carpetas: el contador del lateral se queda con el número viejo")
	}
	for _, c := range b.P.Bandeja.Conversaciones {
		if c.SinLeer {
			t.Errorf("el hilo %s sigue sin leer en la lista", c.HiloID)
		}
	}
	tono, titulo := ultimoAviso(b)
	if want := b.P.T.T("list.markedAllRead", map[string]any{"count": 2}); tono != ui.AvisoExito || titulo != want {
		t.Errorf("el aviso dice %q (tono %d) y tenía que decir %q", titulo, tono, want)
	}
}

func TestMarcarTodoLeidoAvisaDelFallo(t *testing.T) {
	s := conNoLeidosEnDosPaginas()
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	s.errTriaje = api.ErrPrivateMailOperation

	b.P.Bandeja.AlLeerTodo()

	if tono, titulo := ultimoAviso(b); tono != ui.AvisoPeligro || titulo != b.P.T.T("error.seen", nil) {
		t.Errorf("el fallo dice %q (tono %d)", titulo, tono)
	}
	if !b.P.Bandeja.Conversaciones[0].SinLeer {
		t.Error("ha fallado y la lista da el hilo por leído")
	}
	if b.leyendoTodo {
		t.Error("tras el fallo el botón se queda ocupado para siempre")
	}
}

func TestMarcarTodoLeidoSoloEnCarpetaPropiaConNoLeidos(t *testing.T) {
	s := conNoLeidosEnDosPaginas()
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())

	b.consulta = "factura"
	b.ponerAcciones()
	if b.P.Bandeja.ConLeerTodo {
		t.Error("los resultados de una búsqueda no son una carpeta y ofrecen «Marcar todo como leído»")
	}
	b.consulta = ""
	b.soloLectura(true)
	if b.P.Bandeja.ConLeerTodo {
		t.Error("un buzón de solo lectura ofrece «Marcar todo como leído»")
	}
	b.soloLectura(false)
	b.ponerCarpetas([]api.Mailbox{{ID: "in", Name: "INBOX", Role: "inbox"}})
	if b.P.Bandeja.ConLeerTodo {
		t.Error("Recibidos ya no tiene no leídos y sigue el botón")
	}
}

// La cabecera de la lista: el botón va tras el conteo y, como no cabe junto al título
// en los 279 del panel, baja a una segunda línea que empuja la lista hacia abajo en vez
// de pisarla.
func TestElBotonLeerTodoVaEnLaCabeceraYLaHaceCrecer(t *testing.T) {
	s := conNoLeidosEnDosPaginas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	r := test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer)
	if !sePinta(r, r.leerTodo) {
		t.Fatal("la cabecera no pinta «Marcar todo como leído»")
	}
	if r.cabecera.Size().Height <= AltoCabeceraLista {
		t.Errorf("la cabecera mide %v con el botón: no ha bajado a su segunda línea", r.cabecera.Size().Height)
	}
	if fin, busca := r.cabecera.Position().Y+r.cabecera.Size().Height, r.busqueda.Position().Y; busca < fin {
		t.Errorf("el buscador empieza en %v y la cabecera acaba en %v: se pisan", busca, fin)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-marcar-todo-leido")

	b.consulta = "factura"
	b.ponerAcciones()
	b.P.Bandeja.Buscando = true
	b.P.Bandeja.Refresh()
	if sePinta(r, r.leerTodo) {
		t.Error("en resultados de búsqueda sigue «Marcar todo como leído»")
	}
}

// sePinta dice si un botón de la cabecera está entre lo que su renderer PINTA, que es
// lo que recibe el clic; estar en `Acciones` solo le da sitio.
func sePinta(r *bandejaRenderer, o fyne.CanvasObject) bool {
	return slices.Contains(test.WidgetRenderer(r.cabecera).Objects(), o)
}

// VISTO EN ROJO (2026-12-05): «Vaciar carpeta» no se pintaba en la app de Fyne. La
// cabecera de la lista arma lo que pinta al crear su renderer, cuando aún no hay
// carpeta, y el botón que llegaba al entrar en la Papelera se colocaba (el conteo le
// dejaba el hueco) pero ni se veía ni recibía el clic. Le habría pasado igual a
// «Marcar todo como leído».
func TestVaciarCarpetaSePintaAlEntrarEnLaPapelera(t *testing.T) {
	s := servicioConTodas()
	s.carpetas[1].TotalEmails = 3 // «tr»
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.ElegirCarpeta(Carpeta{ID: "tr", Nombre: "Trash", Rol: "trash", Total: 3})
	r := test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer)
	if !b.P.Bandeja.ConVaciar {
		t.Fatal("la Papelera con correo no ofrece «Vaciar carpeta»")
	}
	if !sePinta(r, r.vaciar) {
		t.Error("«Vaciar carpeta» está en la cabecera pero no se pinta")
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-papelera-vaciar")
}
