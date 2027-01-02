// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func hilos(cs []Conversacion) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.HiloID)
	}
	return out
}

// TestCadaFiltroRapidoDejaVerLoSuyo es la tabla de `filtrarConversaciones`, con la
// conversación abierta que se queda aunque ya no cumpla.
//
// VISTO EN ROJO (2026-11-05): sin la excepción de la abierta, leerla con «No leídos»
// puesto la saca de la lista bajo el cursor.
func TestCadaFiltroRapidoDejaVerLoSuyo(t *testing.T) {
	cs := []Conversacion{
		{HiloID: "nueva", SinLeer: true},
		{HiloID: "estrella", Destacada: true},
		{HiloID: "adjunto", ConAdjunto: true},
	}
	for f, quiero := range map[FiltroRapido][]string{
		FiltroTodas: {"nueva", "estrella", "adjunto"}, FiltroNoLeidas: {"nueva"},
		FiltroDestacadas: {"estrella"}, FiltroConAdjuntos: {"adjunto"},
	} {
		if got := hilos(FiltrarConversaciones(cs, f, "")); !slices.Equal(got, quiero) {
			t.Errorf("filtro %d: %v, quería %v", f, got, quiero)
		}
	}
	if got := hilos(FiltrarConversaciones(cs, FiltroNoLeidas, "adjunto")); !slices.Equal(got, []string{"nueva", "adjunto"}) {
		t.Errorf("la abierta se ha ido: %v", got)
	}
}

// TestLaFranjaDeFiltrosConmutaYDiceCuandoNoHayNada: los tres botones de la franja
// filtran la lista, el activo es `secondary`, pulsarlo otra vez vuelve a todas, y un
// filtro sin nada que enseñar pide la página siguiente y lo dice con «Ver todas».
//
// VISTO EN ROJO (2026-11-05): sin `MasPagina` en `pintarLista` el filtro vacío se
// queda en la primera página, y sin el caso de `ponerVacio` dice «No hay correos».
func TestLaFranjaDeFiltrosConmutaYDiceCuandoNoHayNada(t *testing.T) {
	s := servicioDeEjemplo()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	// El cuarto, «Importantes», no sale hasta que hay alguno marcado.
	if len(r.filtros) != 4 || r.filtros[3].Visible() || r.filtros[0].Texto != "No leídos" {
		t.Fatalf("la franja de filtros: %d botones", len(r.filtros))
	}
	if r.filtros[0].Cuenta != 1 {
		t.Errorf("el recuento de «No leídos» es %d y tocaba 1", r.filtros[0].Cuenta)
	}

	test.Tap(r.filtros[0])
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"h1"}) {
		t.Errorf("«No leídos» deja ver %v", got)
	}
	if !r.filtros[0].Activo || r.filtros[1].Activo {
		t.Error("el filtro activo no se pinta con relleno `selected`")
	}

	// La ventana ya ha pedido las dos páginas al pintar sus filas; se finge que queda
	// otra para ver que un filtro sin filas la pide él.
	b.cursor = "c2"
	listas := s.pidio("Messages")
	test.Tap(r.filtros[1]) // destacados: no hay ninguno
	if !slices.Contains(s.llamadas[len(s.llamadas)-1:], "Messages(in,c2)") || s.pidio("Messages") != listas+1 {
		t.Errorf("un filtro vacío no ha pedido la página siguiente: %v", s.llamadas)
	}
	if b.P.Bandeja.Estado != Vacio || r.vacio.Titulo != "Nada de aquí cumple este filtro" {
		t.Errorf("el vacío del filtro: estado %v, título %q", b.P.Bandeja.Estado, r.vacio.Titulo)
	}

	test.Tap(r.filtros[1]) // pulsar el activo vuelve a todas
	if b.P.Bandeja.Filtro != FiltroTodas || len(b.P.Bandeja.Conversaciones) != 3 {
		t.Errorf("tras quitar el filtro: %v, %v", b.P.Bandeja.Filtro, hilos(b.P.Bandeja.Conversaciones))
	}
}

// TestUnFiltroNoTapaQueLaListaNoCargo: pulsar un filtro con la lista en error, sin red
// o sin permiso sigue diciendo eso, no «nada cumple este filtro» ni «no hay correos».
//
// VISTO EN ROJO (2026-11-05): con `pintarLista` sin condición en `ElegirFiltro`, el 403
// pasa a Vacio al pulsar «No leídos».
func TestUnFiltroNoTapaQueLaListaNoCargo(t *testing.T) {
	for _, c := range []struct {
		err  error
		want Estado
	}{
		{&api.Error{Status: http.StatusForbidden}, SinPermiso},
		{&api.Error{Status: http.StatusBadGateway}, Error},
	} {
		s := servicioDeEjemplo()
		s.errLista = c.err
		b, _ := buzonDePrueba(t, s)
		b.Arrancar(context.Background())
		for _, f := range []FiltroRapido{FiltroNoLeidas, FiltroTodas} {
			b.ElegirFiltro(f)
			if b.P.Bandeja.Estado != c.want {
				t.Errorf("filtro %d con la lista en %d la deja en %d", f, c.want, b.P.Bandeja.Estado)
			}
		}
	}
}

// TestUnFiltroVacioParaTrasElTope: un filtro sin coincidencias pide TopePaginasFiltro
// páginas por su cuenta y para; el vacío ofrece entonces «Cargar más», que pide otra
// tanda. Sin tope, «Destacados» en un buzón enorme sin estrellas se lo trae entero.
//
// VISTO EN ROJO (2026-11-05): sin el tope, el filtro pide las doce páginas de golpe.
func TestUnFiltroVacioParaTrasElTope(t *testing.T) {
	s := servicioDeEjemplo()
	s.paginas, s.siguiente = map[string][]api.MailMessage{}, map[string]string{}
	cursor := ""
	// La primera página llena la ventana, para que el final de la lista no pida más
	// por su cuenta: aquí solo pide el filtro.
	for i := range 12 {
		n := 1
		if i == 0 {
			n = 30
		}
		for j := range n {
			id := "p" + numero(i) + "-" + numero(j)
			s.paginas[cursor] = append(s.paginas[cursor],
				sobre(id, "h"+id, "in", "Sin estrella", true, time.Duration(i*30+j)*time.Minute))
		}
		if i < 11 {
			s.siguiente[cursor] = "c" + numero(i+1)
			cursor = "c" + numero(i+1)
		}
	}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	antes := s.pidio("Messages")

	b.ElegirFiltro(FiltroDestacadas)
	if got := s.pidio("Messages") - antes; got != TopePaginasFiltro {
		t.Fatalf("el filtro vacío ha pedido %d páginas y el tope es %d", got, TopePaginasFiltro)
	}
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	boton, ok := r.vacio.Accion.(*ui.Boton)
	if !b.P.Bandeja.FiltroTope || !ok || boton.Texto != "Cargar más" {
		t.Fatalf("tras el tope el vacío no ofrece «Cargar más»: tope %v, %#v", b.P.Bandeja.FiltroTope, r.vacio.Accion)
	}
	test.Tap(boton)
	if got := s.pidio("Messages") - antes; got != 2*TopePaginasFiltro {
		t.Errorf("«Cargar más» ha dejado %d páginas pedidas, quería %d", got, 2*TopePaginasFiltro)
	}
}

// TestRepintarConUnaPaginaEnCaminoNoGastaElTope: abrir, un movimiento optimista o un
// refresco repintan la lista mientras la página del filtro aún no ha llegado; esos
// repintados no piden nada (`MasPagina` espera a la que va en camino) y no pueden
// contar como páginas, o el filtro vacío ofrece «Cargar más» tras dos o tres.
//
// VISTO EN ROJO (2026-11-06): sin el `if b.pidiendo` de `pintarLista`, los cuatro
// repintados gastan el tope y al llegar la página solo se pide una más.
func TestRepintarConUnaPaginaEnCaminoNoGastaElTope(t *testing.T) {
	s := servicioDeEjemplo()
	s.paginas, s.siguiente = map[string][]api.MailMessage{}, map[string]string{}
	cursor := ""
	for i := range 12 {
		n := 1
		if i == 0 {
			n = 30
		}
		for j := range n {
			id := "p" + numero(i) + "-" + numero(j)
			s.paginas[cursor] = append(s.paginas[cursor],
				sobre(id, "h"+id, "in", "Sin estrella", true, time.Duration(i*30+j)*time.Minute))
		}
		if i < 11 {
			s.siguiente[cursor] = "c" + numero(i+1)
			cursor = "c" + numero(i+1)
		}
	}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	antes := s.pidio("Messages")

	// La página del filtro «en camino»: los repintados de mientras no piden.
	b.P.Bandeja.Filtro = FiltroDestacadas
	b.pidiendo = true
	for range 4 {
		b.pintarLista()
	}
	if got := s.pidio("Messages") - antes; got != 0 {
		t.Fatalf("con una página en camino se han pedido %d", got)
	}
	// Llega (sin nada que cumpla): desde aquí el filtro tiene sus cinco páginas.
	b.pidiendo = false
	b.pintarLista()
	if got := s.pidio("Messages") - antes; got != TopePaginasFiltro {
		t.Errorf("tras los repintados el filtro ha pedido %d páginas y el tope es %d", got, TopePaginasFiltro)
	}
}

// TestAbrirOtraSacaLaQueYaNoCumple: con «Destacados», a la abierta se le quita la
// estrella y se abre otra destacada ya leída; la primera sale de la lista, como en la
// web, aunque abrir la segunda no marque nada.
//
// VISTO EN ROJO (2026-11-05): sin `pintarLista` en `Abrir`, la primera se queda.
func TestAbrirOtraSacaLaQueYaNoCumple(t *testing.T) {
	s := servicioDeEjemplo()
	for i := range s.paginas[""] {
		s.paginas[""][i].Keywords = append(s.paginas[""][i].Keywords, api.MailFlagSeen, api.MailFlagFlagged)
	}
	b, _ := buzonDePrueba(t, s)
	b.Arrancar(context.Background())
	b.ElegirFiltro(FiltroDestacadas)
	convs := b.P.Bandeja.Conversaciones
	if len(convs) != 2 {
		t.Fatalf("destacadas: %v", hilos(convs))
	}
	b.Abrir(convs[0])
	b.marcar(idsDe(convs[:1]), api.MailFlagFlagged, false)
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Contains(got, convs[0].HiloID) {
		t.Fatalf("la abierta tiene que quedarse mientras se lee: %v", got)
	}
	b.Abrir(b.P.Bandeja.Conversaciones[1])
	if got := hilos(b.P.Bandeja.Conversaciones); slices.Contains(got, convs[0].HiloID) {
		t.Errorf("la que ya no es destacada sigue en la lista: %v", got)
	}
}

// buzonDePaginas son cuatro páginas de 50: sin leer una de cada siete, ninguna destacada, un
// adjunto en la tercera y uno de LinkedIn en la cuarta.
func buzonDePaginas() *servicioFalso {
	s := servicioDeEjemplo()
	s.paginas, s.siguiente = map[string][]api.MailMessage{}, map[string]string{}
	cursores := []string{"", "p1", "p2", "p3", ""}
	for n := range 200 {
		id := numero(n + 1)
		m := sobre("m"+id, "h"+id, "in", "Asunto "+id, n%7 != 0, time.Duration(n)*time.Hour)
		m.HasAttachment = n == 130
		if n == 160 {
			m.From = "aviso@linkedin.com"
		}
		c := cursores[n/50]
		s.paginas[c] = append(s.paginas[c], m)
		s.siguiente[c] = cursores[n/50+1]
	}
	return s
}

func centroDe(o fyne.CanvasObject) fyne.Position {
	p, t := fyne.CurrentApp().Driver().AbsolutePositionForObject(o), o.Size()
	return p.AddXY(t.Width/2, t.Height/2)
}

// TestElFiltroPuestoSeVeYNoSeMueve pulsa donde pulsa una persona, no el widget: el filtro
// puesto se enciende y enseña su recuento, y otra pulsación en el MISMO sitio lo quita,
// aunque no haya dejado ver nada.
//
// VISTO EN ROJO (2026-12-28): con la tira sin repintar a sus hijos, «No leídos» filtraba la
// lista y se quedaba apagado y sin número; y sin la línea del recuento, el vacío de
// «Destacados» subía la franja 38 px y la segunda pulsación caía fuera.
func TestElFiltroPuestoSeVeYNoSeMueve(t *testing.T) {
	b, w, _ := buzonConVentana(t, buzonDePaginas(), fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	pintado := func(f *botonFiltro) (encendido bool, cuenta string) {
		br := test.WidgetRenderer(f).(*botonFiltroRenderer)
		_, _, _, a := br.fondo.FillColor.RGBA()
		return a > 0, br.cuenta.Text
	}
	if _, n := pintado(r.filtros[0]); n == "" {
		t.Error("«No leídos» no enseña su recuento")
	}
	for i, f := range filtrosDeLaFranja[:3] {
		// En el panel de 280 la flecha de la franja tapa «Con adjuntos»: se trae a la vista
		// como quien la pulsa.
		r.tiraFiltros.Mostrar(r.filtros[i])
		sitio := centroDe(r.filtros[i])
		test.TapCanvas(w.Canvas(), sitio)
		if b.P.Bandeja.Filtro != f {
			t.Fatalf("pulsar el filtro %d deja puesto %d", f, b.P.Bandeja.Filtro)
		}
		if si, _ := pintado(r.filtros[i]); !si {
			t.Errorf("el filtro %d está puesto y se ve apagado", f)
		}
		if d := centroDe(r.filtros[i]).Y - sitio.Y; d != 0 {
			t.Errorf("al poner el filtro %d la franja se mueve %g px", f, d)
		}
		test.TapCanvas(w.Canvas(), sitio)
		if b.P.Bandeja.Filtro != FiltroTodas {
			t.Errorf("pulsar otra vez en el mismo sitio no quita el filtro %d", f)
		}
		if si, _ := pintado(r.filtros[i]); si {
			t.Errorf("el filtro %d se ha quitado y sigue encendido", f)
		}
	}
}

// TestUnaCategoriaMiraLasPaginasQueFaltan: en el teléfono, «Social» busca más allá de la
// primera página, y si se cansa ofrece seguir en vez de decir que no hay nada.
//
// VISTO EN ROJO (2026-12-28): solo pedían páginas los filtros rápidos, y «Social» decía «No
// hay correos en Social» con uno de LinkedIn en la cuarta.
func TestUnaCategoriaMiraLasPaginasQueFaltan(t *testing.T) {
	s := buzonDePaginas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(390, 780))
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	test.TapCanvas(w.Canvas(), centroDe(r.chipsCat[1]))
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"h161"}) {
		t.Errorf("«Social» deja ver %v", got)
	}

	// Una carpeta sin fin: con una sola a la vista el final de la lista está siempre delante,
	// y para igual en el tope.
	s.siguiente["p3"] = "p3"
	antes := s.pidio("Messages")
	b.cargarLista()
	w.Canvas().Capture()
	if n := s.pidio("Messages") - antes; n != 1+TopePaginasFiltro {
		t.Errorf("con una a la vista se piden %d páginas", n)
	}
	// Y sin nada de esa categoría, lo dice.
	b.ElegirCategoria(CategoriaBoletines)
	boton, ok := r.vacio.Accion.(*ui.Boton)
	if !b.P.Bandeja.FiltroTope || !ok || boton.Texto != "Cargar más" {
		t.Errorf("tras el tope no se ofrece seguir: tope %v, %#v", b.P.Bandeja.FiltroTope, r.vacio.Accion)
	}
}

// TestArchivarLaPrimeraPaginaTraeLaSegunda: sin filtro también. Con la lista vacía y páginas
// por pedir, no se dice que ya no queda correo.
//
// VISTO EN ROJO (2026-12-28): archivar los cincuenta de golpe dejaba «Estás al día» con
// ciento cincuenta correos más en Recibidos.
func TestArchivarLaPrimeraPaginaTraeLaSegunda(t *testing.T) {
	s := buzonDePaginas()
	b, _ := buzonDePrueba(t, s) // sin ventana: ninguna fila pide la página siguiente
	b.Arrancar(context.Background())
	if len(b.P.Bandeja.Conversaciones) != 50 {
		t.Fatalf("la primera página son %d", len(b.P.Bandeja.Conversaciones))
	}
	b.mensajes = nil
	b.pintarLista()
	if b.P.Bandeja.Estado != Listo || len(b.P.Bandeja.Conversaciones) != 50 {
		t.Errorf("tras vaciar la primera página: estado %v con %d", b.P.Bandeja.Estado, len(b.P.Bandeja.Conversaciones))
	}
}

// TestMientrasElFiltroBuscaNoDiceQueNoHayNada: con una página en camino se ve que carga.
//
// VISTO EN ROJO (2026-12-28): decía «Nada de aquí cumple este filtro» mientras la pedía.
func TestMientrasElFiltroBuscaNoDiceQueNoHayNada(t *testing.T) {
	b, w, _ := buzonConVentana(t, buzonDePaginas(), fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	var pendientes []func()
	b.Lanzar = func(f func()) { pendientes = append(pendientes, f) }
	b.ElegirFiltro(FiltroDestacadas)
	if !b.P.Bandeja.CargandoMas || !r.esqueleto.Visible() || r.vacio.Visible() {
		t.Errorf("buscando: cargando %v, esqueleto %v, vacío %v", b.P.Bandeja.CargandoMas, r.esqueleto.Visible(), r.vacio.Visible())
	}
	b.Lanzar = func(f func()) { f() }
	for _, f := range pendientes {
		f()
	}
	if r.esqueleto.Visible() || !r.vacio.Visible() {
		t.Errorf("sin coincidencias: esqueleto %v, vacío %v", r.esqueleto.Visible(), r.vacio.Visible())
	}
}

// TestElRecuentoSeParteAntesDeBajarElBoton: con un filtro que no deja ver nada, «0
// conversaciones» no cabe junto a «Marcar todo como leído» en el panel de 280, y en la web
// (`flex items-center gap-2`) se parte en dos líneas sin crecer la cabecera.
func TestElRecuentoSeParteAntesDeBajarElBoton(t *testing.T) {
	b, w, _ := buzonConVentana(t, buzonDePaginas(), fyne.NewSize(1280, 744))
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	alto, boton := r.cabecera.Size().Height, r.leerTodo.Position().Y
	b.ElegirFiltro(FiltroDestacadas)
	if got := r.conteo.Size().Height; got != 2*r.conteo.Escalon.Linea {
		t.Errorf("«%s» ocupa %v de alto y no dos líneas", r.conteo.Texto, got)
	}
	if got := r.cabecera.Size().Height; got != alto {
		t.Errorf("la cabecera pasa de %v a %v", alto, got)
	}
	if got := r.leerTodo.Position().Y; got != boton {
		t.Errorf("el botón pasa de y=%v a %v", boton, got)
	}
	capturarCanvas(t, w, "mail-escritorio-recuento-partido")
}

// Los renglones de la cabecera a 280, medidos en Chromium con la web: el recuento y lo que
// cabe a su lado, y lo demás debajo, sin que ningún rótulo se salga del panel.
//
// VISTO EN ROJO: con los dos botones (papelera, spam) iban los tres en tres renglones.
func TestLosBotonesDeLaCabeceraBajanSiNoCaben(t *testing.T) {
	for _, c := range []struct {
		idioma i18n.Locale
		n      int
		quiero [][]int
	}{
		{"es", 12, [][]int{{0, 1}, {2}}},
		{"es", 0, [][]int{{0, 1}, {2}}},
		{"en", 0, [][]int{{0, 1}, {2}}},
		{"de", 12, [][]int{{0, 1}, {2}}},
		{"de", 0, [][]int{{0}, {1}, {2}}},
		{"el", 12, [][]int{{0}, {1}, {2}}},
	} {
		tr, err := Traductor(c.idioma)
		if err != nil {
			t.Fatal(err)
		}
		b := NuevaBandeja(tr, c.idioma)
		b.SinLeerCarpeta = &c.n

		conteo := ui.NuevoParrafo(b.conteo(), tema.TextoXS, ui.Normal, "text-subtle", tema.Claro)
		nada := func() {}
		cab := nuevaCabeceraLista("inbox", conteo, nuevoBotonLeerTodo(tr.T("list.markAllRead", nil), nada), nuevoBotonVaciar(tr.T("purge.emptyFolder", nil), nada))
		rep := cab.repartir(panelMedido)
		if !reflect.DeepEqual(rep.lineasAcc, c.quiero) {
			t.Errorf("%s, «%s»: %v y no %v", c.idioma, conteo.Texto, rep.lineasAcc, c.quiero)
		}
		if x := cabListaPX + conteo.MinSize().Width + cabListaGapAcc + rep.visibles[1].MinSize().Width - margenBotonCab; len(rep.lineasAcc) == 2 && x > panelMedido+tema.Borde {
			t.Errorf("%s, «%s»: el rótulo acaba en %v", c.idioma, conteo.Texto, x)
		}
	}
}

// TestVacioTrasFalloDePaginaOfreceCargarMas vigila la paridad con `onMasFiltro` de
// MailApp.tsx: si una página posterior falla dejando la vista vacía con `HayMas`, el vacío
// ofrece «Cargar más» (AlFinal) y no miente diciendo «Estás al día» ni quita el reintento.
func TestVacioTrasFalloDePaginaOfreceCargarMas(t *testing.T) {
	tr := traductor(t)
	for _, caso := range []struct {
		nombre string
		config func(*Bandeja)
	}{
		{"filtro", func(b *Bandeja) {
			b.Filtro = FiltroNoLeidas
			b.AlFiltrar = func(FiltroRapido) {}
		}},
		{"carpeta", func(b *Bandeja) {
			b.Rol = "inbox"
			b.AlRedactar = func() {}
		}},
		{"acotada", func(b *Bandeja) {
			b.Buscando, b.SoloCarpeta = true, true
			b.AlAcotar = func(bool) {}
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			b := NuevaBandeja(tr, "es")
			b.Titulo, b.Estado = "Recibidos", Vacio
			b.HayMas, b.FalloMas = true, true
			reintentos := 0
			b.AlFinal = func() { reintentos++ }
			caso.config(b)
			r := test.WidgetRenderer(b).(*bandejaRenderer)
			boton, ok := r.vacio.Accion.(*ui.Boton)
			if !ok || boton.Texto != tr.T("common.loadMore", nil) {
				t.Fatalf("esperaba botón «%s», tengo %#v", tr.T("common.loadMore", nil), r.vacio.Accion)
			}
			if caso.nombre == "carpeta" && r.vacio.Titulo == tr.T("list.inboxEmptyTitle", nil) {
				t.Errorf("con páginas pendientes tras fallo dice %q", r.vacio.Titulo)
			}
			test.Tap(boton)
			if reintentos != 1 {
				t.Errorf("pulsar «Cargar más» llamó AlFinal %d veces", reintentos)
			}
		})
	}
}

// TestCategoriasEnExternaUnificadoYTrasFiltroCruzado: en el teléfono, Principal, Social,
// Promociones y Boletines filtran también en el buzón unificado y en una cuenta externa
// (donde `rolVista()` era vacío y antes no filtraba nada), y al pulsar una categoría desde
// «Destacados» se limpia el filtro cruzado en un solo paso.
func TestCategoriasEnExternaUnificadoYTrasFiltroCruzado(t *testing.T) {
	b, ext := buzonConGmail(t)
	sytue := b.S.(*servicioFalso)
	sytue.paginas = map[string][]api.MailMessage{"": {
		{ID: "p1", ThreadID: "hp1", MailboxID: "in", From: "ana@ejemplo.eu", Subject: "Reunión mañana", ReceivedAt: hace},
		{ID: "s1", ThreadID: "hs1", MailboxID: "in", From: "notifications@linkedin.com", Subject: "Nuevo contacto", ReceivedAt: hace.Add(-time.Minute), Keywords: []string{api.MailFlagFlagged}},
	}}
	sytue.siguiente = nil
	ext.paginas["nueva/INBOX/"] = api.ExternalMailPage{Items: []api.ExternalMailMessage{
		{ID: "g-prin", From: []api.ExternalMailAddress{{Email: "luis@cliente.eu"}}, Subject: "Presupuesto", Date: "2026-09-12T10:00:00Z"},
		{ID: "g-soc", From: []api.ExternalMailAddress{{Email: "notify@twitter.com"}}, Subject: "Mención", Date: "2026-09-12T09:50:00Z"},
		{ID: "g-pro", From: []api.ExternalMailAddress{{Email: "ofertas@tienda.eu"}}, Subject: "50% de descuento", Date: "2026-09-12T09:40:00Z", Flagged: true},
		{ID: "g-bol", From: []api.ExternalMailAddress{{Email: "autor@substack.com"}}, Subject: "Resumen semanal", Date: "2026-09-12T09:30:00Z"},
	}}
	w := test.NewTempWindow(t, b.P.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 780))
	b.cargarCarpetas()
	b.cargarExternas()
	asuntos := func() []string {
		out := make([]string, len(b.P.Bandeja.Conversaciones))
		for i, c := range b.P.Bandeja.Conversaciones {
			out[i] = c.Ultimo.Asunto
		}
		return out
	}

	// 0) Arranque inicial en móvil en Recibidos propio: filtra Principal desde el primer pintado.
	if got := asuntos(); !slices.Equal(got, []string{"Reunión mañana"}) {
		t.Fatalf("arranque móvil Sytue Principal: %v", got)
	}

	// 1) Buzón unificado («Todos los buzones de entrada»).
	b.ElegirUnificado("inbox")
	w.Canvas().Capture()
	r := b.P.Bandeja.r
	if got := asuntos(); !slices.Equal(got, []string{"Presupuesto", "Reunión mañana"}) {
		t.Fatalf("unificado Principal: %v", got)
	}
	test.Tap(r.chipsCat[1]) // Social
	if got := asuntos(); !slices.Equal(got, []string{"Mención", "Nuevo contacto"}) {
		t.Fatalf("unificado Social: %v", got)
	}
	test.Tap(r.chipsCat[2]) // Promociones
	if got := asuntos(); !slices.Equal(got, []string{"50% de descuento"}) {
		t.Fatalf("unificado Promociones: %v", got)
	}
	test.Tap(r.chipsCat[3]) // Boletines
	if got := asuntos(); !slices.Equal(got, []string{"Resumen semanal"}) {
		t.Fatalf("unificado Boletines: %v", got)
	}

	// 2) Cuenta externa (Gmail INBOX) + salir de «Destacados» hacia «Social».
	b.ElegirExterna("nueva", "INBOX")
	if got := asuntos(); !slices.Equal(got, []string{"Presupuesto"}) {
		t.Fatalf("externa Principal: %v", got)
	}
	test.Tap(r.chipsCat[4]) // Destacados (cruza categorías)
	if got := asuntos(); !slices.Equal(got, []string{"50% de descuento"}) {
		t.Fatalf("externa Destacados: %v", got)
	}
	test.Tap(r.chipsCat[1]) // Social limpia Destacados y filtra a Social
	if b.P.Bandeja.Filtro != FiltroTodas || !slices.Equal(asuntos(), []string{"Mención"}) {
		t.Fatalf("externa Social desde Destacados: filtro=%v asuntos=%v", b.P.Bandeja.Filtro, asuntos())
	}
}
