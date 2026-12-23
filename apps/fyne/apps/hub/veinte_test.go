// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que cada persona hace con la portada, la búsqueda, la actividad y los avisos. Las
// reglas puras están en `personal_test.go`, con los casos de la web.

func diaDePrueba() time.Time { return time.Date(2026, 12, 22, 9, 48, 0, 0, time.UTC) }

// clavesDe son las teselas de la rejilla, en orden.
func clavesDe(l *Lanzador) []string {
	teselas := test.WidgetRenderer(l).(*lanzadorRenderer).teselas
	out := make([]string, 0, len(teselas))
	for _, x := range teselas {
		out = append(out, x.Producto.Marca.Clave())
	}
	return out
}

// ---- ⌘K ----

func TestLasOrdenesDelHubEnLaPaleta(t *testing.T) {
	a := &abridorDoble{}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba())
	v.abrir = a
	l := v.lanzador
	l.Apps = slices.DeleteFunc(slices.Clone(Productos), func(p Producto) bool { return p.Marca.Clave() == "contacts" })
	l.Levantados = l.Apps
	l.Apagados = map[string]bool{"erp": true}
	l.Sustitutos = map[string]api.Sustituto{"calendar": {Name: "Agenda ajena", Href: "https://agenda.example"}}
	l.Orden = OrdenDeApps{Ocultas: []string{"cast"}}

	var ido Destino
	porID := map[string]ui.ComandoDePaleta{}
	ordenes := v.ordenes(func(d Destino) { ido = d })
	ids, grupos := make([]string, 0, len(ordenes)), []string{}
	for _, c := range ordenes {
		porID[c.ID], ids = c, append(ids, c.ID)
		if !slices.Contains(grupos, c.Grupo) {
			grupos = append(grupos, c.Grupo)
		}
		if c.Rotulo == "" || strings.Contains(c.Rotulo, ".") {
			t.Errorf("%s se llama %q", c.ID, c.Rotulo)
		}
	}
	if len(grupos) != 3 {
		t.Errorf("grupos: %v", grupos)
	}
	// Lo apagado, lo que no se tiene y Admin, fuera; lo que la persona oculta se sigue
	// pudiendo abrir por su nombre.
	for _, no := range []string{"app:erp", "app:contacts", "app:console", "app:one", "quick.newContact", "quick.newEvent"} {
		if _, esta := porID[no]; esta {
			t.Errorf("no debería ofrecerse %s", no)
		}
	}
	for _, si := range []string{"app:cast", "app:calendar", "quick.compose", "quick.newNote", "quick.newChannel", "ir:/buscar"} {
		if _, esta := porID[si]; !esta {
			t.Errorf("falta %s en %v", si, ids)
		}
	}
	if p := porID["app:calendar"].Palabras; !strings.Contains(p, "Agenda ajena") {
		t.Errorf("no se encuentra por el nombre de quien lo sustituye: %q", p)
	}

	porID["ir:/notificaciones"].Ejecutar()
	porID["quick.compose"].Ejecutar()
	if ido != AAvisos || len(a.abiertas) != 1 || !strings.Contains(a.abiertas[0], "action=compose") {
		t.Errorf("va a %v y abre %v", ido, a.abiertas)
	}
}

func TestLaPaletaSePoneAlDiaAlAbrirse(t *testing.T) {
	test.NewTempApp(t)
	v := NuevaVista(enEspanol(t), nil, diaDePrueba())
	p := ui.NuevaPaletaDeLaSuite(enEspanol(t))
	v.EnPaleta(p, func(Destino) {})
	hay := func() bool {
		return slices.ContainsFunc(p.Opciones(), func(o ui.OpcionDePaleta) bool { return o.Rotulo == "Sytue Cast" })
	}
	p.Abrir()
	p.Escribir("cast")
	antes := hay()
	p.Cerrar()
	v.lanzador.Apagados = map[string]bool{"cast": true}
	p.Abrir()
	p.Escribir("cast")
	if !antes || hay() {
		t.Errorf("Cast antes %v; apagado, sigue %v", antes, hay())
	}
}

// ---- La búsqueda ----

type buscadorAcotado struct {
	hubDoble
	filtros []api.HubFiltro
	// espera retiene la primera petición hasta que se cierra.
	espera chan struct{}
}

func (h *buscadorAcotado) SearchCon(_ context.Context, texto string, f api.HubFiltro, _, _ int) (api.HubBusqueda, error) {
	h.mu.Lock()
	h.filtros = append(h.filtros, f)
	primera := len(h.filtros) == 1
	h.mu.Unlock()
	if primera && h.espera != nil {
		<-h.espera
	}
	origen := "todo"
	if len(f.Origenes) > 0 {
		origen = f.Origenes[0]
	}
	return api.HubBusqueda{Hits: []api.HubHit{{Source: "drive", ID: origen, Title: texto, URL: "https://drive.sytue.eu/" + origen}}, Total: 1}, nil
}

func TestLosFiltrosDeLaBusqueda(t *testing.T) {
	d := &buscadorAcotado{espera: make(chan struct{})}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).Con(d)
	v.Ir(ABuscar)
	fyne.DoAndWait(func() { v.buscar.AlBuscar("factura") })
	esperar(t, "la primera petición", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return len(d.filtros) == 1 })

	// Se acota mientras la primera sigue en camino: la suya llega tarde y no se enseña.
	fyne.DoAndWait(func() { test.WidgetRenderer(v.buscar).(*buscarRenderer).filtrar("drive", "semana") })
	id := func() string {
		v.mu.Lock()
		defer v.mu.Unlock()
		if len(v.buscar.Items) != 1 {
			return ""
		}
		return v.buscar.Items[0].ID
	}
	esperar(t, "lo acotado", func() bool { return id() == "drive" })
	close(d.espera)
	time.Sleep(30 * time.Millisecond)
	fyne.DoAndWait(func() {})
	if got := id(); got != "drive" {
		t.Errorf("la respuesta vieja ha pisado la nueva: %q", got)
	}
	d.mu.Lock()
	f := d.filtros[len(d.filtros)-1]
	d.mu.Unlock()
	if !slices.Equal(f.Origenes, []string{"drive"}) || time.Since(f.Desde).Round(time.Hour) != 7*24*time.Hour {
		t.Errorf("al Hub le llega %+v", f)
	}
}

func TestLasBusquedasRecientes(t *testing.T) {
	a := test.NewTempApp(t)
	sujeto, org := "ana", "acme"
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).Con(&buscadorAcotado{}).ConPersonal(personalDe(a, &sujeto, &org))
	lista := func() []string { v.mu.Lock(); defer v.mu.Unlock(); return slices.Clone(v.buscar.Recientes) }
	for _, q := range []string{"nómina", "factura", "Nómina"} {
		fyne.DoAndWait(func() { v.buscar.AlBuscar(q) })
		esperar(t, q, func() bool { l := lista(); return len(l) > 0 && l[0] == q })
	}
	if got := lista(); !slices.Equal(got, []string{"Nómina", "factura"}) { // sin repetir
		t.Errorf("se recuerdan %v", got)
	}

	fyne.DoAndWait(func() { v.buscar.AlPonerRecientes(sin(v.buscar.Recientes, "factura")) })
	if got := lista(); !slices.Equal(got, []string{"Nómina"}) {
		t.Errorf("al borrar una quedan %v", got)
	}

	// Al salir se olvidan, también lo que hubiera en pantalla.
	sujeto = ""
	v.RecargarPersonal()
	esperar(t, "se olvidan al salir", func() bool {
		v.mu.Lock()
		defer v.mu.Unlock()
		return len(v.buscar.Recientes) == 0 && v.buscar.Termino == "" && len(v.buscar.Items) == 0
	})
	if crudo := a.Preferences().String(cajonBusquedas); crudo != "" {
		t.Errorf("siguen en el equipo: %s", crudo)
	}
}

func TestDireccionEntera(t *testing.T) {
	for dada, quiero := range map[string]string{
		"https://drive.sytue.eu/f/1": "https://drive.sytue.eu/f/1",
		"/one/actividad":             "https://one.sytue.eu/one/actividad",
		"javascript:alert(1)":        "",
		"":                           "",
	} {
		if got := direccionEntera(api.ApexProd, dada); got != quiero {
			t.Errorf("%q → %q, quiero %q", dada, got, quiero)
		}
	}
}

// ---- La actividad ----

func TestAcotarLaActividad(t *testing.T) {
	test.NewTempApp(t)
	hace := func(h time.Duration) *time.Time { x := diaDePrueba().Add(-h); return &x }
	a := NuevaActividad(enEspanol(t), diaDePrueba())
	a.Estado, a.Items = Listo, []api.HubHit{
		{Source: "drive", ID: "1", Title: "Factura de enero", Timestamp: hace(2 * time.Hour)},
		{Source: "mail", ID: "2", Title: "Re: factura", Snippet: "Cooperativa Norte", Timestamp: hace(200 * time.Hour)},
		{Source: "notes", ID: "3", Title: "Lista", Timestamp: hace(3 * time.Hour)},
	}
	r := test.WidgetRenderer(a).(*actividadRenderer)
	filas := func() (n int) {
		for _, g := range r.grupos {
			n += len(g.filas)
		}
		return n
	}
	for _, c := range []struct {
		texto   string
		periodo Periodo
		quiero  int
	}{{"", "", 3}, {"FACTURA", "", 2}, {"factura norte", "", 1}, {"factura", "semana", 1}, {"no está", "", 0}} {
		a.Texto, a.Periodo = c.texto, c.periodo
		a.Refresh()
		if got := filas(); got != c.quiero {
			t.Errorf("%q/%q: %d filas, quiero %d", c.texto, c.periodo, got, c.quiero)
		}
		if acotado := c.texto != "" || c.periodo != ""; acotado && (r.cuantos == nil) != (c.quiero == 0) {
			t.Errorf("%q: cuántos se ven, dicho=%v con %d filas", c.texto, r.cuantos != nil, c.quiero)
		}
	}
	if r.aviso == nil {
		t.Error("sin coincidencias no se dice nada")
	}
	r.quitarFiltros()
	if filas() != 3 {
		t.Error("quitar los filtros no los devuelve todos")
	}
}

// ---- Los avisos ----

// avisosRepetidos son tres iguales, uno de ellos leído, y uno distinto.
func avisosRepetidos() []api.HubNotification {
	var out []api.HubNotification
	for i, id := range []string{"a", "b", "c"} {
		out = append(out, api.HubNotification{
			ID: id, Source: "docs", Type: "docs.comment", Title: "Marta ha comentado",
			Body: "Falta un apartado", URL: "https://docus.sytue.eu/d/1", Read: id == "b", CreatedAt: diaDePrueba().Add(-time.Duration(i+1) * time.Hour),
		})
	}
	return append(out, api.HubNotification{ID: "m", Source: "mail", Type: "mail.x", Title: "Presupuesto aceptado", CreatedAt: diaDePrueba().Add(-5 * time.Hour)})
}

func bandejaRepetida(t *testing.T) (*Avisos, *avisosRenderer) {
	t.Helper()
	test.NewTempApp(t)
	a := NuevaAvisos(enEspanol(t))
	a.Estado, a.Ahora, a.Items = Listo, diaDePrueba(), avisosRepetidos()
	w := test.NewTempWindow(t, a)
	w.Resize(fyne.NewSize(900, 800))
	a.Refresh()
	return a, test.WidgetRenderer(a).(*avisosRenderer)
}

func TestLosAvisosRepetidosSePliegan(t *testing.T) {
	a, r := bandejaRepetida(t)
	if !slices.Equal(r.ids, []string{"a", "m"}) {
		t.Fatalf("plegados se ven %v", r.ids)
	}
	// Lo sin leer que queda detrás se cuenta en el enlace: «2 más… · Sin leer (1)».
	e := r.pliegues[0].enlace
	if !strings.Contains(e.Texto, "2") || !strings.Contains(e.Texto, "1") {
		t.Errorf("el enlace dice %q", e.Texto)
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(a)
	c.Focus(e)
	e.AlPulsar()
	if !slices.Equal(r.ids, []string{"a", "b", "c", "m"}) {
		t.Errorf("desplegados se ven %v", r.ids)
	}
	if r.pliegues[0].enlace != e || c.Focused() != fyne.Focusable(e) {
		t.Error("al desplegar se pierde el foco")
	}
}

func TestBuscarEnLosAvisos(t *testing.T) {
	a, r := bandejaRepetida(t)
	r.campo.PonerTexto("PRESUPUESTO acept")
	a.Consulta = "PRESUPUESTO acept"
	a.Refresh()
	if !slices.Equal(r.ids, []string{"m"}) {
		t.Errorf("se ven %v", r.ids)
	}
	if r.campo.Texto() != "PRESUPUESTO acept" {
		t.Errorf("al rehacer la pantalla el campo se queda en %q", r.campo.Texto())
	}
	a.Consulta = "nada de esto"
	a.Refresh()
	if len(r.ids) != 0 || r.aviso == nil {
		t.Errorf("sin coincidencias: %v, aviso %v", r.ids, r.aviso)
	}
}

// buzonAMedida falla con unos avisos sí y con otros no.
type buzonAMedida struct {
	*buzonDoble
	falla map[string]bool
}

func (b buzonAMedida) MarkRead(ctx context.Context, id string) error {
	_ = b.buzonDoble.MarkRead(ctx, id)
	if b.mira(func() bool { return b.falla[id] }) {
		return errors.New("500")
	}
	return nil
}

func TestMarcarVariosAvisos(t *testing.T) {
	d := buzonAMedida{&buzonDoble{items: avisosRepetidos(), flujo: make(chan api.HubNotification)}, map[string]bool{"c": true}}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConBuzon(d)
	lee := func(f func(a *Avisos) bool) func() bool {
		return func() bool { v.mu.Lock(); defer v.mu.Unlock(); return f(v.avisos) }
	}
	v.Ir(AAvisos)
	defer v.Ir(AInicio)
	esperar(t, "la carga", lee(func(a *Avisos) bool { return a.Estado == Listo && len(a.Items) == 4 }))
	leido := func(a *Avisos, id string) bool {
		return slices.ContainsFunc(a.Items, func(n api.HubNotification) bool { return n.ID == id && n.Read })
	}
	marcar := func() {
		fyne.DoAndWait(func() {
			a := v.avisos
			marcados := a.marcados(a.visibles())
			ids := make([]string, 0, len(marcados))
			for _, n := range marcados {
				ids = append(ids, n.ID)
			}
			a.AlMarcarVarios(ids, true)
		})
	}
	fyne.DoAndWait(func() {
		a := v.avisos
		a.Eligiendo = true
		a.elegir(true, a.Items...)
		// Un filtro que tapa el del correo: no se marca a ciegas.
		a.Producto = "docs"
		a.Refresh()
	})
	marcar()
	esperar(t, "lo que falla se queda elegido y sin leer", lee(func(a *Avisos) bool {
		return !a.Marcando && a.Lote != nil && a.Lote.Hechos == 2 && a.Lote.Fallidos == 1 &&
			len(a.Elegidos) == 1 && a.Elegidos["c"] && leido(a, "a") && !leido(a, "c") && !leido(a, "m")
	}))
	// «b» ya estaba leído: no se pide otra vez.
	if got := func() []string { d.mu.Lock(); defer d.mu.Unlock(); return slices.Sorted(slices.Values(d.leidos)) }(); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("se ha pedido marcar %v", got)
	}
	d.mira(func() bool { delete(d.falla, "c"); return true })
	marcar()
	esperar(t, "al repetir se marca", lee(func(a *Avisos) bool {
		return !a.Marcando && leido(a, "c") && len(a.Elegidos) == 0 && a.Lote != nil && a.Lote.Fallidos == 0
	}))
}

// La barra de lo elegido no se va con la lista: se queda arriba de lo que se ve.
func TestLaBarraDeLoElegidoSeQuedaArriba(t *testing.T) {
	a, r := bandejaRepetida(t)
	a.Eligiendo = true
	a.elegir(true, a.Items...)
	a.Resize(fyne.NewSize(900, 1200))
	y := r.lote.barra.controles[0].Position().Y
	a.desplazado = r.sitioLote.Y + 40
	r.pegarLote()
	if baja := r.lote.barra.controles[0].Position().Y - y; baja < 39 || baja > 41 {
		t.Errorf("al desplazar 40 por debajo de su sitio baja %g", baja)
	}
}

// ---- La portada ----

type agendaPorAlcance struct {
	espera chan struct{} // retiene la de mañana
	desde  []time.Time
	buzonDoble
}

func (a *agendaPorAlcance) Dias(_ context.Context, desde, hasta time.Time, _ int) (api.AgendaDeHoy, error) {
	a.mu.Lock()
	a.desde = append(a.desde, desde)
	n := len(a.desde)
	a.mu.Unlock()
	if n == 1 {
		<-a.espera
	}
	return api.AgendaDeHoy{Total: 1, Eventos: []EventoDeHoy{{ID: "e", Resumen: hasta.Sub(desde).String(), Inicio: desde.Add(10 * time.Hour), Fin: desde.Add(11 * time.Hour)}}}, nil
}

func (*agendaPorAlcance) SinLeer(context.Context) (int, []CorreoDeHoy, error) { return 0, nil, nil }

func TestCambiarDeDiaEnHoy(t *testing.T) {
	d := &agendaPorAlcance{espera: make(chan struct{})}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConAgenda(d)
	resumen := func() string {
		v.mu.Lock()
		defer v.mu.Unlock()
		if e := v.lanzador.Agenda.Eventos; len(e) == 1 {
			return e[0].Resumen
		}
		return ""
	}
	fyne.DoAndWait(func() { v.lanzador.AlCambiarAlcance(api.AgendaDeManana) })
	esperar(t, "que se pida mañana", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return len(d.desde) == 1 })
	fyne.DoAndWait(func() { v.lanzador.AlCambiarAlcance(api.AgendaDeSemana) })
	esperar(t, "la semana", func() bool { return resumen() == "144h0m0s" }) // de martes a domingo
	close(d.espera)
	time.Sleep(30 * time.Millisecond)
	fyne.DoAndWait(func() {})
	if got := resumen(); got != "144h0m0s" {
		t.Errorf("la respuesta de mañana ha pisado la semana: %q", got)
	}
}

func TestUnirseDesdeHoy(t *testing.T) {
	const sala = "0b0f6c1e-6c1f-4d0c-9d55-0a4f2f1f9a10"
	for _, c := range []struct{ enlace, abre string }{
		{"https://meet.example.org/equipo", "https://meet.example.org/equipo"},
		{"https://rooms.sytue.eu/?rooms=" + sala + "&clave=k1", "clave=k1"},
		{"http://meet.example.org/equipo", ""},
		{"https://ana@malo.example/", ""},
		{"javascript:alert(1)", ""},
	} {
		a := &abridorDoble{}
		v := NuevaVista(enEspanol(t), nil, diaDePrueba())
		v.abrir = a
		v.AbrirReunion(c.enlace)
		if c.abre == "" {
			if len(a.abiertas) != 0 {
				t.Errorf("%s abre %v", c.enlace, a.abiertas)
			}
			continue
		}
		if len(a.abiertas) != 1 || !strings.Contains(a.abiertas[0], c.abre) {
			t.Errorf("%s abre %v", c.enlace, a.abiertas)
		}
	}
}

func TestElOrdenYLasAppsOcultas(t *testing.T) {
	a := test.NewTempApp(t)
	sujeto, org := "ana", "acme"
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConPersonal(personalDe(a, &sujeto, &org))
	fyne.DoAndWait(func() {})
	l := v.lanzador
	l.Apps = slices.DeleteFunc(slices.Clone(Productos), func(p Producto) bool { return p.Marca.Clave() == "drive" })
	l.AlOrdenar(OrdenDeApps{Orden: []string{"rooms", "mail"}, Ocultas: []string{"cast"}})
	l.Orden = v.personal.Orden()
	l.Refresh()
	claves := clavesDe(l)
	if !slices.Equal(claves[:2], []string{"rooms", "mail"}) || slices.Contains(claves, "cast") {
		t.Errorf("la rejilla es %v", claves)
	}
	r := test.WidgetRenderer(l).(*lanzadorRenderer)
	if !strings.Contains(r.personalizar.Texto, "1") {
		t.Errorf("no se dice que hay una oculta: %q", r.personalizar.Texto)
	}

	// Una app que antes no estaba sale, aunque el orden guardado no la conozca.
	l.Apps = Productos
	l.Refresh()
	if claves = clavesDe(l); !slices.Contains(claves, "drive") || claves[0] != "rooms" {
		t.Errorf("con una app nueva la rejilla es %v", claves)
	}

	// Con todas ocultas queda cómo volver a mostrarlas.
	l.Orden.Ocultas = append(slices.Clone(claves), "cast")
	l.Refresh()
	if len(clavesDe(l)) != 0 || r.personalizar.Hidden || r.sinApps == nil {
		t.Errorf("todas ocultas: teselas %v, frase %v", clavesDe(l), r.sinApps != nil)
	}

	// Otra organización, su propia rejilla.
	org = "otra"
	v.RecargarPersonal()
	esperar(t, "la rejilla de siempre", func() bool { v.mu.Lock(); defer v.mu.Unlock(); return len(l.Orden.Ocultas) == 0 })
}

func TestOrdenarDesdeElDialogo(t *testing.T) {
	l := lanzadorDePrueba(t)
	l.T = enEspanol(t)
	w := test.NewTempWindow(t, l)
	w.Resize(fyne.NewSize(900, 900))
	var guardado OrdenDeApps
	l.AlOrdenar = func(o OrdenDeApps) { guardado = o; l.Refresh() }
	antes := clavesDe(l)
	p := l.dialogoDeApps()
	p.dialogo.Mostrar(w.Canvas())
	segunda := p.filas[antes[1]]
	w.Canvas().Focus(segunda.subir)
	segunda.subir.AlPulsar()
	if got := clavesDe(l); got[0] != antes[1] || got[1] != antes[0] {
		t.Errorf("al subir la segunda la rejilla es %v", got[:2])
	}
	if w.Canvas().Focused() != fyne.Focusable(segunda.subir) {
		t.Error("al llegar arriba se pierde el foco")
	}
	segunda.verla.AlPulsar()
	if !slices.Equal(guardado.Ocultas, []string{antes[1]}) || slices.Contains(clavesDe(l), antes[1]) {
		t.Errorf("al ocultarla: %+v", guardado)
	}
	segunda.verla.AlPulsar()
	if len(guardado.Ocultas) != 0 || clavesDe(l)[0] != antes[1] {
		t.Errorf("al volver a mostrarla: %+v", guardado)
	}
}

func TestLasInsignias(t *testing.T) {
	l := lanzadorDePrueba(t)
	l.T = enEspanol(t)
	l.AvisosPorApp = SinLeerPorProducto([]api.HubNotification{{Source: "mail"}, {Source: "mail"}, {Source: "mail", Read: true}, {Source: "drive"}})
	l.Refresh()
	for _, x := range test.WidgetRenderer(l).(*lanzadorRenderer).teselas {
		quiero := map[string]string{"mail": "2", "drive": "1"}[x.Producto.Marca.Clave()]
		if x.SinLeer != quiero {
			t.Errorf("%s lleva %q, quiero %q", x.Producto.Nombre, x.SinLeer, quiero)
		}
	}
	if insigniaDe(120, true) != "99+" || insigniaDe(12, true) != "12+" || insigniaDe(0, true) != "" {
		t.Error("insigniaDe con muchos")
	}
}

func TestFijarYQuitarDeReciente(t *testing.T) {
	a := test.NewTempApp(t)
	sujeto, org := "ana", "acme"
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConPersonal(personalDe(a, &sujeto, &org))
	fyne.DoAndWait(func() {})
	l := v.lanzador
	l.Reciente = Reciente{Estado: Listo, Items: []api.HubHit{
		{Source: "drive", ID: "1", Title: "Uno", Snippet: "lo que dice dentro", URL: "https://drive.sytue.eu/1"},
		{Source: "docs", ID: "2", Title: "Dos", URL: "https://docus.sytue.eu/2"},
	}}
	l.Refresh()
	r := test.WidgetRenderer(l).(*lanzadorRenderer)
	titulos := func() (out []string) {
		for _, f := range r.filas {
			out = append(out, f.Titulo)
		}
		return out
	}
	l.ponerRecientes(l.Mios.AlternarFijado(l.Reciente.Items[1]))
	if got := titulos(); !slices.Equal(got, []string{"Dos", "Uno"}) {
		t.Errorf("con uno fijado: %v", got)
	}
	l.ponerRecientes(l.Mios.AlternarFijado(l.Reciente.Items[0]))
	if crudo := v.personal.Guardado.Leer(cajonReciente); strings.Contains(crudo, "dentro") {
		t.Errorf("se guarda contenido: %s", crudo)
	}

	var deshacer func()
	l.AlQuitarReciente = func(_ api.HubHit, f func()) { deshacer = f }
	l.quitarReciente(l.Reciente.Items[1])
	if got := titulos(); slices.Contains(got, "Dos") || r.restaurar == nil {
		t.Errorf("quitado: %v, volver a mostrar %v", got, r.restaurar != nil)
	}
	deshacer()
	if got := titulos(); !slices.Contains(got, "Dos") || !l.Mios.EstaFijado(l.Reciente.Items[1]) {
		t.Errorf("al deshacer: %v", got)
	}
	l.quitarReciente(l.Reciente.Items[1])
	r.restaurar.AlPulsar()
	if got := titulos(); !slices.Contains(got, "Dos") {
		t.Errorf("al volver a mostrar: %v", got)
	}
}

func TestElEspacioUsado(t *testing.T) {
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConCuota(func(context.Context) (api.DriveQuota, error) {
		return api.DriveQuota{}, errors.New("503")
	})
	tarjeta := func() *tarjetaAlmacen { return test.WidgetRenderer(v.lanzador).(*lanzadorRenderer).almacen }
	v.cargarCuota()
	fyne.DoAndWait(func() {})
	if v.lanzador.Cuota != nil || tarjeta() != nil {
		t.Error("sin respuesta hay tarjeta de espacio")
	}
	v.ConCuota(func(context.Context) (api.DriveQuota, error) {
		return api.DriveQuota{LimitBytes: 10 << 30, UsedBytes: 4 << 30}, nil
	})
	v.cargarCuota()
	fyne.DoAndWait(func() {})
	if tarjeta() == nil {
		t.Error("con respuesta no hay tarjeta de espacio")
	}
}

type agendaContada struct{ pedidas chan struct{} }

func (a agendaContada) Dias(context.Context, time.Time, time.Time, int) (api.AgendaDeHoy, error) {
	a.pedidas <- struct{}{}
	return api.AgendaDeHoy{}, nil
}

func (agendaContada) SinLeer(context.Context) (int, []CorreoDeHoy, error) { return 0, nil, nil }

func TestElMinuto(t *testing.T) {
	d := agendaContada{make(chan struct{}, 4)}
	v := NuevaVista(enEspanol(t), nil, diaDePrueba()).ConAgenda(d)
	v.Minuto(diaDePrueba().Add(time.Minute))
	fyne.DoAndWait(func() {})
	if !v.lanzador.Ahora.Equal(diaDePrueba().Add(time.Minute)) {
		t.Errorf("la portada sigue a las %v", v.lanzador.Ahora)
	}
	select {
	case <-d.pedidas:
		t.Error("se pide la agenda cada minuto")
	case <-time.After(50 * time.Millisecond):
	}
	v.Minuto(diaDePrueba().AddDate(0, 0, 1)) // a medianoche la agenda es otra
	select {
	case <-d.pedidas:
	case <-time.After(2 * time.Second):
		t.Error("al cambiar de día sigue la agenda de ayer")
	}
	esperar(t, "que termine", func() bool { v.mu.Lock(); defer v.mu.Unlock(); return v.lanzador.Agenda.Estado != Cargando })
}
