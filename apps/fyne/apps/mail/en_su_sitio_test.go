// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// listaLarga es Recibidos con dos páginas de `n` correos, uno por hora.
func listaLarga(n int) *servicioFalso {
	s := servicioConTodas()
	pagina := func(desde int) []api.MailMessage {
		out := make([]api.MailMessage, 0, n)
		for i := desde; i < desde+n; i++ {
			out = append(out, sobre(fmt.Sprintf("m%03d", i), fmt.Sprintf("h%03d", i), "in", "Correo", true, time.Duration(i)*time.Hour))
		}
		return out
	}
	s.paginas = map[string][]api.MailMessage{"": pagina(0), "c2": pagina(n)}
	s.siguiente = map[string]string{"": "c2"}
	return s
}

// TestElFalloDevuelveSoloLoQuitado: si el servicio dice que no, vuelve lo que se quitó y nada
// más. Mientras tanto ha podido entrar correo o salir otro hilo.
//
// VISTO EN ROJO: volvía la lista de antes entera, sin lo recién llegado y con lo que otra
// acción ya había archivado.
func TestElFalloDevuelveSoloLoQuitado(t *testing.T) {
	quitar := map[string]func(*Buzon, Conversacion){
		"mover":     func(b *Buzon, c Conversacion) { b.moverConvs([]Conversacion{c}, carpetaPorRol(b, "trash")) },
		"bloquear":  func(b *Buzon, c Conversacion) { b.P.Acciones.Bloquear(c) },
		"posponer":  func(b *Buzon, c Conversacion) { b.posponer(c, hace.Add(time.Hour)) },
		"silenciar": func(b *Buzon, c Conversacion) { b.silenciar(c, true) },
	}
	for nombre, hacer := range quitar {
		t.Run(nombre, func(t *testing.T) {
			s := conPospuestos()
			l := listaLarga(4)
			s.paginas, s.siguiente = l.paginas, nil
			b := buzonConAvisos(t, s)
			b.Arrancar(t.Context())
			var cola []func()
			b.Lanzar = func(f func()) { cola = append(cola, f) }
			s.errTriaje = &api.Error{Status: http.StatusBadGateway}
			s.errPospon = s.errTriaje
			hacer(b, b.P.Bandeja.Conversaciones[1])
			if got := hilos(b.P.Bandeja.Conversaciones); slices.Contains(got, "h001") {
				t.Fatalf("no se ha quitado: %q", got)
			}
			fallo := cola[0]
			b.aplicarDelta(api.MailCambios{
				Changed:   []api.MailMessage{sobre("mx", "hx", "in", "Nuevo", false, 0)},
				Destroyed: []string{"m002"},
			})
			fallo()
			if got, quiero := hilos(b.P.Bandeja.Conversaciones), []string{"hx", "h000", "h001", "h003"}; !slices.Equal(got, quiero) {
				t.Errorf("tras el fallo quedan %q y tocaban %q", got, quiero)
			}
			if tono, _ := ultimoAviso(b); tono != ui.AvisoPeligro {
				t.Error("no se avisa del fallo")
			}
		})
	}
}

// TestConLaFusionEnCursoElTriajeNoSaleEnRojo: el servicio cierra mientras dos organizaciones
// se funden; no ha fallado nada.
//
// VISTO EN ROJO: «No se ha podido mover a Papelera», con tono de peligro.
func TestConLaFusionEnCursoElTriajeNoSaleEnRojo(t *testing.T) {
	s := servicioConTodas()
	b := buzonConAvisos(t, s)
	b.Arrancar(t.Context())
	s.errTriaje = api.ErrFusionEnCurso
	c := b.P.Bandeja.Conversaciones[0]
	for nombre, hacer := range map[string]func(){
		"mover":            func() { b.P.Acciones.Papelera(c) },
		"destacar":         func() { b.P.Acciones.Destacar(c) },
		"etiquetar":        func() { b.etiquetarConvs([]Conversacion{c}, "e1", true, "") },
		"deshacer":         func() { b.trasDeshacer(s.errTriaje) },
		"marcar una tanda": func() { b.deshacerMarca([]string{"m1"}, api.MailFlagSeen, false, "error.seen") },
	} {
		hacer()
		if tono, titulo := ultimoAviso(b); tono != ui.AvisoInfo || titulo != b.P.T.T("vault.releaseMerging", nil) {
			t.Errorf("%s: dice %q (tono %d)", nombre, titulo, tono)
		}
	}
}

// TestLaListaSoloSubeSiSePide: deshacer, borrar o reintentar recargan la lista donde estaba;
// «Actualizar» y pulsar la carpeta en la que ya se está la llevan arriba (`arribaVez`).
//
// VISTO EN ROJO: deshacer un archivado a media carpeta devolvía al principio.
func TestLaListaSoloSubeSiSePide(t *testing.T) {
	s := listaLarga(40)
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	lista := b.P.Bandeja.r.lista
	for _, c := range []struct {
		nombre string
		hacer  func()
		arriba bool
	}{
		{"deshacer", func() { b.trasDeshacer(nil) }, false},
		{"un lote que falla", func() { b.recargarTrasFallo(2, &api.Error{Status: 500}) }, false},
		{"borrar para siempre", func() { b.purgar(b.P.Bandeja.Conversaciones[30:31], nil, nil) }, false},
		{"Actualizar", b.Refrescar, true},
		{"la misma carpeta", func() { b.ElegirCarpeta(carpetaPorRol(b, "inbox")) }, true},
	} {
		lista.ScrollToOffset(900)
		antes := lista.GetScrollOffset()
		c.hacer()
		if y := lista.GetScrollOffset(); c.arriba && y != 0 || !c.arriba && y != antes {
			t.Errorf("%s: la lista queda en %v y estaba en %v", c.nombre, y, antes)
		}
	}
}

// TestTirarPoneAlDiaSinPerderElSitio: `alRefrescar` de MailApp.tsx. Lo nuevo entra arriba, lo
// ya bajado y la conversación abierta se quedan, y los números del lateral se piden.
//
// VISTO EN ROJO: tirar volvía a la primera página con el esqueleto y cerraba lo que se leía.
func TestTirarPoneAlDiaSinPerderElSitio(t *testing.T) {
	s := listaLarga(20)
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	b.MasPagina()
	b.Abrir(b.P.Bandeja.Conversaciones[25])
	// Una borrada, una nueva: lo que la página fresca cubre lo dice ella.
	fresca := slices.Clone(s.paginas[""])
	s.paginas[""] = append([]api.MailMessage{sobre("mx", "hx", "in", "Nuevo", false, 0)}, slices.Delete(fresca, 3, 4)...)
	pedidas := map[string]int{"Mailboxes": 0, "Labels": 0, "Quota": 0}
	for k := range pedidas {
		pedidas[k] = s.pidio(k)
	}
	b.P.Bandeja.Refresco.Actualizar()
	got := hilos(b.P.Bandeja.Conversaciones)
	if len(got) != 40 || !slices.Contains(got[:2], "hx") || slices.Contains(got, "h003") || got[39] != "h039" {
		t.Errorf("la lista queda con %d: %q", len(got), got)
	}
	if b.hiloID != "h025" || b.cursor != "" {
		t.Errorf("abierta %q, cursor %q: tirar ha cerrado lo que se leía o ha vuelto a la primera página", b.hiloID, b.cursor)
	}
	for k, n := range pedidas {
		if s.pidio(k) == n {
			t.Errorf("tirar no vuelve a pedir %s", k)
		}
	}
	// Un fallo no pinta nada, y con la lista caída el gesto es «Reintentar».
	s.errLista = &api.Error{Status: 500}
	b.P.Bandeja.Refresco.Actualizar()
	if b.P.Bandeja.Estado != Listo || len(b.P.Bandeja.Conversaciones) != 40 {
		t.Error("un fallo al tirar se lleva la lista que había")
	}
	b.cargarLista()
	s.errLista = nil
	b.P.Bandeja.Refresco.Actualizar()
	if b.P.Bandeja.Estado != Listo {
		t.Errorf("con la lista caída, tirar no la reintenta: %d", b.P.Bandeja.Estado)
	}
}

// TestActualizarPideLaCuotaYLosProgramados: cambian desde otro sitio, y «Actualizar» es para
// eso (`listTry` en sus efectos).
//
// VISTO EN ROJO: el primer envío programado desde la web no salía hasta reiniciar.
func TestActualizarPideLaCuotaYLosProgramados(t *testing.T) {
	s := servicioConTodas()
	b := buzonConAvisos(t, s)
	b.Arrancar(t.Context())
	s.programados = []api.MailScheduled{{ID: "p1"}}
	cuota := s.pidio("Quota")
	b.P.Menu.AlRefrescar()
	if b.P.Menu.Programados != 1 || s.pidio("Quota") != cuota+1 {
		t.Errorf("programados %d, cuota pedida %d veces más", b.P.Menu.Programados, s.pidio("Quota")-cuota)
	}
}
