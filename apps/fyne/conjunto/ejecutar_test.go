// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"context"
	"errors"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/zalando/go-keyring"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestMain(m *testing.M) {
	test.NewApp().Settings().SetTheme(tema.Sytue{})
	tema.SistemaDeLosGuardianes()
	os.Exit(m.Run())
}

// appDeOne es la app de pruebas con el `FyneApp.toml` de Sytue One. Sin identificador de
// paquete: con él, `sesion.Abrir` buscaría la copia ya abierta.
type appDeOne struct{ fyne.App }

func (appDeOne) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: "Sytue One", Custom: map[string]string{"esquema": "sytue-one"}}
}

// appDeConjunto es la app de pruebas con el `FyneApp.toml` de otro conjunto (Sytue Mail).
type appDeConjunto struct {
	fyne.App
	nombre, esquema string
}

func (a appDeConjunto) Metadata() fyne.AppMetadata {
	return fyne.AppMetadata{Name: a.nombre, Custom: map[string]string{"esquema": a.esquema}}
}

// falsa es una sección de pruebas: apunta lo que le pasa en un diario compartido, pone
// sus receptores en su ventana como una de verdad y lleva un campo con estado.
type falsa struct {
	producto string
	diario   *[]string
	// pideSesion: no llama a ConSinSesionPropia (sin nadie dentro, «Iniciar sesión»).
	pideSesion bool
	fallar     bool
	listo      func() bool

	ctx                                      *Contexto
	objeto                                   fyne.CanvasObject
	entrada                                  *widget.Entry
	montajes, widgets, barras                int
	teclas, runas, copias, soltados, atrases int
	// enlaces son los que la sesión le ha entregado (AlAbrirURL de su suite).
	enlaces []string
}

func nuevaFalsa(producto string, diario *[]string) *falsa {
	return &falsa{producto: producto, diario: diario}
}

func (f *falsa) apuntar(que string) { *f.diario = append(*f.diario, f.producto+":"+que) }

func (f *falsa) seccion() Seccion {
	marca, _ := iconos.ProductoDe(f.producto)
	return Seccion{
		Producto: f.producto,
		Marca:    marca,
		Traductor: func(l i18n.Locale) (*i18n.Translator, error) {
			return i18n.New(l, i18n.Common())
		},
		Widget: func(*sesion.Suite, *i18n.Translator) { f.widgets++ },
		Montar: f.montar,
	}
}

func (f *falsa) montar(c *Contexto) (*Montada, error) {
	f.montajes++
	f.ctx = c
	if f.fallar {
		return nil, errors.New("sin almacenamiento")
	}
	f.entrada = widget.NewEntry()
	// Con su relleno, como una sección de verdad: en las capturas de 390 la etiqueta y
	// la caja pegadas al borde parecían defectos del armazón.
	f.objeto = container.NewPadded(container.NewVBox(widget.NewLabel(c.Marca.Nombre()), f.entrada))
	c.Suite.AlAbrirURL(func(u *url.URL) { f.enlaces = append(f.enlaces, u.String()) })
	l := c.Ventana.Canvas()
	l.SetOnTypedKey(func(*fyne.KeyEvent) { f.teclas++ })
	l.SetOnTypedRune(func(rune) { f.runas++ })
	l.AddShortcut(&fyne.ShortcutCopy{}, func(fyne.Shortcut) { f.copias++ })
	ui.AlAtras(l, func() bool { f.atrases++; return true })
	c.Ventana.SetOnDropped(func(fyne.Position, []fyne.URI) { f.soltados++ })
	c.Ventana.SetTitle("Título de " + f.producto)
	return &Montada{
		Objeto: f.objeto,
		Barra: func(b *ui.BarraSuite) {
			f.barras++
			if !f.pideSesion {
				b.ConSinSesionPropia()
			}
		},
		Arrancar:      func() { f.apuntar("arrancar") },
		AlActivar:     func() { f.apuntar("activar") },
		AlDesactivar:  func() { f.apuntar("desactivar") },
		AntesDeCerrar: func() bool { f.apuntar("antes"); return f.listo == nil || f.listo() },
		Cerrar:        func() { f.apuntar("cerrar") },
	}, nil
}

// armarDePrueba arma un conjunto con la sesión de verdad (sin nadie dentro y sin red) y
// la ventana del driver de pruebas, a 1280×800.
func armarDePrueba(t *testing.T, principal *falsa, secciones ...*falsa) *anfitrion {
	t.Helper()
	return armarDePruebaCon(t, false, principal, secciones...)
}

func armarDePruebaCon(t *testing.T, selectorSuperior bool, principal *falsa, secciones ...*falsa) *anfitrion {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	app := test.NewTempApp(t)
	app.Settings().SetTheme(tema.Sytue{})
	var a fyne.App = appDeOne{app}
	if principal.producto != "one" {
		marca, _ := iconos.ProductoDe(principal.producto)
		a = appDeConjunto{App: app, nombre: marca.Nombre(), esquema: "sytue-" + principal.producto}
	}
	previa := tema.AppElegida()
	h := nuevoAnfitrion(a)
	s := sesion.Abrir(a, "sytue.invalid")
	cfg := Config{App: a, Principal: principal.seccion(), SelectorSuperior: selectorSuperior}
	for _, f := range secciones {
		cfg.Secciones = append(cfg.Secciones, f.seccion())
	}
	h.armar(s, cfg)
	t.Cleanup(func() {
		api.EnElConjunto = nil
		h.barra.Parar()
		tema.ElegirApp(previa)
	})
	h.w.Resize(fyne.NewSize(anchoInicial, altoInicial))
	h.w.Canvas().Capture()
	return h
}

// suite son la principal y las nueve secciones de Sytue One.
func suite(diario *[]string) []*falsa {
	productos := []string{"one", "docs", "sheets", "slides", "pdf", "notes", "drive", "photos", "bases", "erp"}
	r := make([]*falsa, 0, len(productos))
	for _, p := range productos {
		r = append(r, nuevaFalsa(p, diario))
	}
	return r
}

// montado es lo que hay ahora bajo la barra.
func montado(h *anfitrion) fyne.CanvasObject {
	return ui.ContenidoMontado(h.w.Content())
}

// TestSoloSeMontaLaPrincipal: al arrancar se monta la principal y se publica el widget de
// TODAS; las demás se montan la primera vez que se visitan, una sola vez. Arrancar va
// una vez por sección, la primera vez que se ve, y AlActivar/AlDesactivar en cada cambio.
func TestSoloSeMontaLaPrincipal(t *testing.T) {
	var diario []string
	fs := suite(&diario)
	h := armarDePrueba(t, fs[0], fs[1:]...)
	for _, f := range fs {
		if f.widgets != 1 {
			t.Errorf("%s: widget publicado %d veces", f.producto, f.widgets)
		}
		if want := 0; f != fs[0] && f.montajes != want {
			t.Errorf("%s: montada sin visitarla", f.producto)
		}
	}
	if fs[0].montajes != 1 || !slices.Equal(diario, []string{"one:arrancar", "one:activar"}) {
		t.Fatalf("la principal: %d montajes, diario %v", fs[0].montajes, diario)
	}
	docs := fs[1]
	h.irA("docs")
	h.irA("one")
	h.irA("docs")
	if docs.montajes != 1 {
		t.Fatalf("docs montada %d veces", docs.montajes)
	}
	want := []string{
		"one:arrancar", "one:activar", "one:desactivar", "docs:arrancar", "docs:activar",
		"docs:desactivar", "one:activar", "one:desactivar", "docs:activar",
	}
	if !slices.Equal(diario, want) {
		t.Fatalf("diario %v", diario)
	}
	if fs[0].barras != 2 || docs.barras != 2 {
		t.Fatalf("Montada.Barra: la principal %d veces y docs %d; tiene que ser cada vez que pasa al frente", fs[0].barras, docs.barras)
	}
	if h.irA("mail") {
		t.Fatal("irA acepta un producto que no va en el conjunto")
	}
}

// TestCambiarConservaElEstado: volver a una sección devuelve el MISMO contenido con lo
// que tenía (lo escrito en un campo), su título y su `Activa`.
func TestCambiarConservaElEstado(t *testing.T) {
	var diario []string
	one, docs := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario)
	h := armarDePrueba(t, one, docs)
	if montado(h) != one.objeto || h.w.Title() != "Título de one" {
		t.Fatalf("al arrancar: contenido %v, título %q", montado(h), h.w.Title())
	}
	one.entrada.SetText("hola")
	h.irA("docs")
	docs.entrada.SetText("adiós")
	if montado(h) != docs.objeto || h.w.Title() != "Título de docs" || one.ctx.Activa() || !docs.ctx.Activa() {
		t.Fatalf("en docs: título %q, activa one %v docs %v", h.w.Title(), one.ctx.Activa(), docs.ctx.Activa())
	}
	// El título de una sección que no se ve se guarda y no toca la ventana.
	one.ctx.Ventana.SetTitle("Otro")
	if h.w.Title() != "Título de docs" || one.ctx.Ventana.Title() != "Otro" {
		t.Fatalf("el título de la sección de detrás ha llegado a la ventana: %q", h.w.Title())
	}
	h.irA("one")
	if montado(h) != one.objeto || one.entrada.Text != "hola" || docs.entrada.Text != "adiós" || h.w.Title() != "Otro" {
		t.Fatalf("al volver: título %q, textos %q y %q", h.w.Title(), one.entrada.Text, docs.entrada.Text)
	}
	if h.barra.Producto() != iconos.One || tema.AppElegida() != "one" {
		t.Fatalf("la barra se ha quedado en %v (%q)", h.barra.Producto(), tema.AppElegida())
	}
}

// TestLasRanurasSonDeLaSeccionAlFrente: las teclas, las runas, los atajos, lo soltado, el
// «atrás» y la ventana nativa llegan a la sección que se ve, y a ninguna otra.
func TestLasRanurasSonDeLaSeccionAlFrente(t *testing.T) {
	var diario []string
	one, docs := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario)
	h := armarDePrueba(t, one, docs)
	deVerdad := h.w.Canvas()
	pulsar := func() {
		deVerdad.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyF2})
		test.TypeOnCanvas(deVerdad, "a")
		atajoEn(t, deVerdad, &fyne.ShortcutCopy{})
		h.alSoltar(fyne.Position{}, nil)
		ui.Descartar(deVerdad) // sin capas no hace nada
	}
	pulsar()
	if one.teclas != 1 || one.runas != 1 || one.copias != 1 || one.soltados != 1 || docs.montajes != 0 {
		t.Fatalf("con la principal al frente: %+v", one)
	}
	h.irA("docs")
	pulsar()
	if one.teclas != 1 || one.runas != 1 || one.copias != 1 || one.soltados != 1 {
		t.Fatalf("la principal recibe con docs al frente: %+v", one)
	}
	if docs.teclas != 1 || docs.runas != 1 || docs.copias != 1 || docs.soltados != 1 {
		t.Fatalf("docs no recibe al frente: %+v", docs)
	}
	// El apoderado guarda lo suyo: lo que lee la sección es su ranura, no el repartidor.
	if one.ctx.Ventana.Canvas().OnTypedKey() == nil || one.ctx.Ventana.Canvas() == deVerdad {
		t.Fatal("la sección ve el lienzo real")
	}
	// La ventana nativa solo responde con la sección al frente (lo que mira `soltar`).
	llamada := false
	one.ctx.Ventana.(driver.NativeWindow).RunNative(func(any) { llamada = true })
	if llamada {
		t.Fatal("la ventana nativa responde para una sección que no se ve")
	}
	// ⌘1 lleva a Inicio y ⌘2 a la segunda, cuando la sección no usa esos atajos.
	atajoEn(t, deVerdad, atajoDe(0))
	if h.frente != h.por["one"] {
		t.Fatal("⌘1 no lleva a Inicio")
	}
	atajoEn(t, deVerdad, atajoDe(1))
	if h.frente != h.por["docs"] {
		t.Fatal("⌘2 no lleva a la segunda sección")
	}
	// Y Ctrl/Cmd+P de un editor, puesto en el lienzo de su sección: no se queda en la
	// ventana con otra al frente.
	if ui.LienzoDeSeccion(docs.entrada) != docs.ctx.Ventana.Canvas() {
		t.Fatal("LienzoDeSeccion no da el lienzo de la sección al frente")
	}
}

// TestElCierrePreguntaATodas: el gesto de cerrar pregunta a todas las montadas, también
// a las que no se ven; si una dice que no, la ventana se queda. El de la principal (la
// bandeja del Hub) va cuando están listas. Al cerrarse, Cerrar de cada montada.
func TestElCierrePreguntaATodas(t *testing.T) {
	var diario []string
	one, docs, sheets := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario), nuevaFalsa("sheets", &diario)
	h := armarDePrueba(t, one, docs, sheets)
	h.irA("docs")
	h.irA("one")
	listo := false
	docs.listo = func() bool { return listo }
	diario = nil
	h.alIntentarCerrar()
	if !slices.Contains(diario, "one:antes") || !slices.Contains(diario, "docs:antes") || slices.Contains(diario, "one:cerrar") {
		t.Fatalf("no se ha preguntado a todas o se ha cerrado: %v", diario)
	}
	escondida := 0
	one.ctx.Ventana.SetCloseIntercept(func() { escondida++ })
	listo = true
	h.alIntentarCerrar()
	if escondida != 1 || slices.Contains(diario, "one:cerrar") {
		t.Fatalf("el cierre de la principal no ha ido: %d, %v", escondida, diario)
	}
	one.ctx.Ventana.SetCloseIntercept(nil)
	diario = nil
	h.alIntentarCerrar()
	if !slices.Equal(diario, []string{"one:antes", "docs:antes", "one:cerrar", "docs:cerrar"}) || sheets.montajes != 0 {
		t.Fatalf("al cerrar: %v", diario)
	}
	if api.EnElConjunto != nil {
		t.Fatal("el gancho del conjunto sigue puesto con la ventana cerrada")
	}
}

// TestEnElConjunto: abrir un producto que va dentro cambia de sección y le entrega el
// enlace por la sesión; su raíz solo cambia; lo de fuera sigue al sistema.
func TestEnElConjunto(t *testing.T) {
	var diario []string
	fs := suite(&diario)
	h := armarDePrueba(t, fs[0], fs[1:]...)
	// La sesión no reparte enlaces (ni llama a alLlegar) hasta Arrancar.
	ctx, cancelar := context.WithCancel(context.Background())
	t.Cleanup(cancelar)
	h.s.Arrancar(ctx)
	abrir := func(s string) bool {
		u, err := url.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		return api.EnElConjunto(u)
	}
	docs := fs[1]
	if !abrir("sytue-docs:/docus/edit?id=1") || h.frente != h.por["docs"] || docs.montajes != 1 ||
		!slices.Equal(docs.enlaces, []string{"sytue-docs:/docus/edit?id=1"}) {
		t.Fatalf("docs: frente %s, montajes %d, enlaces %v", h.frente.sec.Producto, docs.montajes, docs.enlaces)
	}
	for _, fuera := range []string{"sytue-mail:/inbox", "https://sytue.eu/", "sytue-rooms:/"} {
		if abrir(fuera) {
			t.Errorf("%s se queda en el conjunto", fuera)
		}
	}
	if h.frente != h.por["docs"] {
		t.Fatal("lo de fuera ha cambiado de sección")
	}
	// `sytue-one:/` trae la principal.
	if !abrir("sytue-one:/") || h.frente != h.por["one"] {
		t.Fatalf("sytue-one:/ deja al frente %s", h.frente.sec.Producto)
	}
	// Lo que llega por la sesión (ConSecciones) monta y pone al frente.
	h.alLlegar("photos")
	if h.frente != h.por["photos"] || fs[7].montajes != 1 {
		t.Fatal("alLlegar no pone la sección al frente")
	}
}

// atajoEn teclea un atajo en el lienzo como lo hace el driver cuando no hay nada
// enfocado. El lienzo de pruebas lo esconde: va en el de software que lleva dentro.
func atajoEn(t *testing.T, c fyne.Canvas, s fyne.Shortcut) {
	t.Helper()
	if sc, es := c.(fyne.Shortcutable); es {
		sc.TypedShortcut(s)
		return
	}
	sc, es := reflect.ValueOf(c).Elem().FieldByName("WindowlessCanvas").Interface().(fyne.Shortcutable)
	if !es {
		t.Fatal("el lienzo de pruebas no reparte atajos")
	}
	sc.TypedShortcut(s)
}

// TestUnaSeccionQueFallaNoTiraElConjunto: si Montar falla, en su hueco va el fallo del
// almacenamiento cifrado, con la barra y la navegación encima para irse.
func TestUnaSeccionQueFallaNoTiraElConjunto(t *testing.T) {
	var diario []string
	one, docs := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario)
	docs.fallar = true
	h := armarDePrueba(t, one, docs)
	h.irA("docs")
	if _, es := montado(h).(*ui.Vacio); !es {
		t.Fatalf("en el hueco de docs va %T", montado(h))
	}
	h.irA("one")
	if montado(h) != one.objeto {
		t.Fatal("no se puede volver de una sección que ha fallado")
	}
}

// TestSueltaQueFallaConservaLaBarra: en la app suelta (Solo), si Montar falla, su
// fallo va bajo la barra de la suite, como en el conjunto: sin ella no había forma de
// salir de la cuenta ni de cambiar de organización desde esa app, que en Android, en
// Linux o en Windows puede ser la única de la suite en el dispositivo.
//
// VISTO EN ROJO (2026-12-06): «el fallo de la app suelta va sin la barra de la suite».
func TestSueltaQueFallaConservaLaBarra(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	keyring.MockInit()
	previa := tema.AppElegida()
	t.Cleanup(func() { tema.ElegirApp(previa) })
	s := sesion.Abrir(appDeOne{test.NewTempApp(t)}, "sytue.invalid")
	var diario []string
	sec := nuevaFalsa("docs", &diario).seccion()
	tr, err := sec.Traductor(s.Idioma())
	if err != nil {
		t.Fatal(err)
	}
	barra, contenido := contenidoSolo(tr, s, sec, nil)
	if barra == nil {
		t.Fatal("el fallo de la app suelta va sin la barra de la suite")
	}
	t.Cleanup(barra.Parar)
	// Sin nadie dentro, bajo la barra va su «Iniciar sesión»; dentro, el fallo.
	if ui.ContenidoMontado(contenido) == nil {
		t.Fatal("el fallo de la app suelta no va montado bajo la barra")
	}
}

// TestSinSesionLaSeccionPideEntrar: una sección que no sirve sin sesión enseña «Iniciar
// sesión» en su hueco, y la de al lado que sí sirve sigue enseñando lo suyo.
func TestSinSesionLaSeccionPideEntrar(t *testing.T) {
	var diario []string
	one, drive := nuevaFalsa("one", &diario), nuevaFalsa("drive", &diario)
	drive.pideSesion = true
	h := armarDePrueba(t, one, drive)
	h.irA("drive")
	if montado(h) == drive.objeto || montado(h) == nil {
		t.Fatal("sin sesión, Drive enseña su contenido")
	}
	h.irA("one")
	if montado(h) != one.objeto {
		t.Fatal("la principal, que sirve sin sesión, no vuelve")
	}
}

// buscar recorre el árbol (también el de los widgets) y devuelve lo que es un T.
func buscar[T any](o fyne.CanvasObject) []T {
	var r []T
	var mirar func(fyne.CanvasObject)
	mirar = func(o fyne.CanvasObject) {
		if o == nil {
			return
		}
		if x, es := o.(T); es {
			r = append(r, x)
		}
		switch v := o.(type) {
		case *fyne.Container:
			for _, h := range v.Objects {
				mirar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(v).Objects() {
				mirar(h)
			}
		}
	}
	mirar(o)
	return r
}

// TestElCarrilYLaHoja: con las diez de Sytue One, el carril lleva Inicio y las nueve, de
// 44 y con su nombre, y enciende la del frente; en el teléfono no hay pestañas (no
// caben) y la marca de la barra abre la hoja de secciones, cuyas teselas llevan a cada
// una. En macOS, el menú «Secciones» con ⌘1…⌘9.
func TestElCarrilYLaHoja(t *testing.T) {
	antes := conMenu
	conMenu = true
	t.Cleanup(func() { conMenu = antes })
	var diario []string
	fs := suite(&diario)
	h := armarDePrueba(t, fs[0], fs[1:]...)
	carril := buscar[*accionSeccion](h.nav.carril)
	if len(carril) != 10 || h.nav.pestanas != nil || !h.nav.conHoja() {
		t.Fatalf("carril de %d, pestañas %v", len(carril), h.nav.pestanas != nil)
	}
	if carril[0].AccessibilityLabel() != h.t.T("shell.sections.home", nil) || carril[1].AccessibilityLabel() != iconos.Docs.Nombre() {
		t.Fatalf("nombres del carril: %q, %q", carril[0].AccessibilityLabel(), carril[1].AccessibilityLabel())
	}
	if !h.nav.carril.Visible() || h.nav.carril.Size().Width != anchoCarril || carril[0].Size() != fyne.NewSize(ladoAccion, ladoAccion) {
		t.Fatalf("carril de %v con acciones de %v", h.nav.carril.Size(), carril[0].Size())
	}
	test.Tap(carril[4])
	if h.frente != h.por["pdf"] || !carril[4].Activa || carril[0].Activa {
		t.Fatal("pulsar en el carril no cambia de sección o no enciende la suya")
	}
	menu := h.w.MainMenu()
	if menu == nil || len(menu.Items) == 0 {
		t.Fatal("sin menú en macOS")
	}
	secciones := menu.Items[len(menu.Items)-1]
	if secciones.Label != h.t.T("shell.sections", nil) || len(secciones.Items) != 10 || !secciones.Items[4].Checked ||
		secciones.Items[8].Shortcut == nil || secciones.Items[9].Shortcut != nil {
		t.Fatalf("menú «Secciones»: %q con %d", secciones.Label, len(secciones.Items))
	}
	guardar(t, h, "carril-1280.png")

	defer ui.TactilDePrueba(true)()
	h.w.Resize(fyne.NewSize(390, 844))
	h.w.Canvas().Capture()
	if h.nav.carril.Visible() {
		t.Fatal("el carril se ve en el teléfono")
	}
	marca := buscar[fyne.Tappable](h.barra)
	var boton fyne.Tappable
	for _, x := range marca {
		if a, es := x.(fyne.Accessible); es && a.AccessibilityLabel() == h.t.T("shell.sections.open", nil) {
			boton = x
		}
	}
	if boton == nil {
		t.Fatal("la marca de la barra no abre las secciones en el teléfono")
	}
	test.Tap(boton)
	hoja := h.w.Canvas().Overlays().Top()
	if hoja == nil {
		t.Fatal("la hoja de secciones no se abre")
	}
	h.w.Canvas().Capture()
	guardar(t, h, "hoja-390.png")
	teselas := buscar[*accionSeccion](hoja)
	if len(teselas) != 10 || !teselas[4].Activa {
		t.Fatalf("la hoja lleva %d teselas", len(teselas))
	}
	for _, x := range teselas {
		if s := x.Size(); s.Width < 44 || s.Height < 44 {
			t.Fatalf("tesela de %v: menos que el suelo táctil", s)
		}
	}
	test.Tap(teselas[6])
	if h.frente != h.por["drive"] || h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("la tesela no lleva a Drive o la hoja no se cierra")
	}
}

// TestLasPestanasDelTelefono: con cinco destinos o menos, el teléfono lleva una barra de
// pestañas abajo, de 44 o más, que cambia de sección; y la marca no es un botón.
func TestLasPestanasDelTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	var diario []string
	one, docs, sheets := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario), nuevaFalsa("sheets", &diario)
	h := armarDePrueba(t, one, docs, sheets)
	h.w.Resize(fyne.NewSize(390, 844))
	h.w.Canvas().Capture()
	if h.nav.pestanas == nil || !h.nav.pestanas.Visible() || h.nav.carril.Visible() {
		t.Fatal("sin pestañas en el teléfono")
	}
	pestanas := buscar[*accionSeccion](h.nav.pestanas)
	if len(pestanas) != 3 || pestanas[0].Size().Height < 44 || pestanas[0].Size().Width < 44 {
		t.Fatalf("%d pestañas de %v", len(pestanas), pestanas[0].Size())
	}
	if p := h.nav.pestanas.Position(); p.Y+h.nav.pestanas.Size().Height != h.w.Canvas().Size().Height {
		t.Fatalf("las pestañas no van abajo: %v", p)
	}
	guardar(t, h, "pestanas-390.png")
	test.Tap(pestanas[2])
	if h.frente != h.por["sheets"] || !pestanas[2].Activa {
		t.Fatal("la pestaña no lleva a su sección")
	}
	for _, x := range buscar[fyne.Accessible](h.barra) {
		if x.AccessibilityLabel() == h.t.T("shell.sections.open", nil) {
			t.Fatal("con pestañas la marca no tiene por qué abrir nada")
		}
	}
}

// TestElContenidoVaASangreJuntoAlCarril: con el cromo «papel» de Ejecutar, el contenido
// empieza en el borde del carril y llega al de la ventana.
func TestElContenidoVaASangreJuntoAlCarril(t *testing.T) {
	var diario []string
	fs := suite(&diario)
	h := armarDePrueba(t, fs[0], fs[1:]...)
	tema.ElegirCromo(tema.CromoPapel)
	t.Cleanup(func() { tema.ElegirCromo("") })
	h.irA("docs")
	h.a.Settings().SetTheme(tema.Sytue{})
	h.w.Canvas().Capture()
	if c := montado(h); c.Position().X != anchoCarril || c.Size().Width != anchoInicial-anchoCarril {
		t.Fatalf("el contenido va en %v con %v; empieza en el carril (%v) y llega al borde", c.Position(), c.Size(), anchoCarril)
	}
	guardar(t, h, "carril-papel-1280.png")
}

// TestSelectorSuperiorMailYContacts: con Config.SelectorSuperior (Sytue Mail con
// Contacts), no hay carril a la izquierda ni barra de pestañas abajo en ningún ancho; el
// contenido ocupa toda la ventana bajo la barra, los destinos se llaman «Mail» y
// «Contacts» (no «Inicio»), el selector compacto en la barra cambia entre secciones en
// escritorio (1280×800) y en teléfono (390×844 táctil), y ⌘1/⌘2 y el menú «Secciones»
// de macOS siguen funcionando.
func TestSelectorSuperiorMailYContacts(t *testing.T) {
	antes := conMenu
	conMenu = true
	t.Cleanup(func() { conMenu = antes })

	var diario []string
	mail, contacts := nuevaFalsa("mail", &diario), nuevaFalsa("contacts", &diario)
	h := armarDePruebaCon(t, true, mail, contacts)

	if h.nav.carril != nil || h.nav.pestanas != nil || h.nav.conHoja() || !h.nav.enBarra {
		t.Fatalf("SelectorSuperior debe ir sin carril ni pestañas: carril=%v pestañas=%v hoja=%v enBarra=%v",
			h.nav.carril != nil, h.nav.pestanas != nil, h.nav.conHoja(), h.nav.enBarra)
	}
	if len(h.nav.destinos) != 2 ||
		h.nav.destinos[0].nombre != iconos.Mail.NombreCorto() ||
		h.nav.destinos[0].rotulo != iconos.Mail.Nombre() ||
		h.nav.destinos[1].nombre != iconos.Contacts.NombreCorto() ||
		h.nav.destinos[1].rotulo != iconos.Contacts.Nombre() {
		t.Fatalf("destinos = %+v; quiero Mail y Contacts", h.nav.destinos)
	}

	altoEscritorio := h.barra.MinSize().Height
	if c := montado(h); c.Position() != fyne.NewPos(0, altoEscritorio) ||
		c.Size() != fyne.NewSize(anchoInicial, altoInicial-altoEscritorio) {
		t.Fatalf("a 1280×800 el contenido ocupa %v en %v; quiero %dx%v bajo la barra (%v)",
			c.Size(), c.Position(), anchoInicial, altoInicial-altoEscritorio, altoEscritorio)
	}

	ancla := h.barra.DisparadorMarca()
	if ancla == nil || !ancla.Visible() {
		t.Fatal("a 1280 falta el disparador de la marca en la barra")
	}
	if acc, ok := ancla.(fyne.Accessible); !ok || acc.AccessibilityLabel() != h.t.T("shell.sections.open", nil) {
		t.Fatalf("rótulo accesible del selector: %v", ancla)
	}
	boton, ok := ancla.(fyne.Tappable)
	if !ok {
		t.Fatalf("DisparadorMarca (%T) no es pulsable", ancla)
	}

	// Pulsar abre el menú; volver a pulsar lo cierra.
	test.Tap(boton)
	if h.w.Canvas().Overlays().Top() == nil {
		t.Fatal("a 1280 pulsar la marca no abre el selector de secciones")
	}
	test.Tap(boton)
	if h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("a 1280 volver a pulsar la marca no cierra el selector")
	}

	// En escritorio: abrir, comprobar Mail y Contacts, cambiar a Contacts y volver a Mail.
	test.Tap(boton)
	h.w.Canvas().Capture()
	items := buscar[*ui.ElementoMenu](h.w.Canvas().Overlays().Top())
	if len(items) != 2 || items[0].Texto != "Mail" || items[1].Texto != "Contacts" ||
		!items[0].Marcada || !items[0].Actual || items[1].Marcada || items[1].Actual ||
		items[0].Glifo == nil || items[1].Glifo == nil {
		t.Fatalf("menú en escritorio: %d elementos", len(items))
	}
	test.Tap(items[1])
	if h.frente != h.por["contacts"] || h.barra.Producto() != iconos.Contacts || h.w.Canvas().Overlays().Top() != nil {
		t.Fatalf("a 1280 al elegir Contacts: frente=%s producto=%v capa=%v",
			h.frente.sec.Producto, h.barra.Producto(), h.w.Canvas().Overlays().Top())
	}
	test.Tap(boton)
	h.w.Canvas().Capture()
	items = buscar[*ui.ElementoMenu](h.w.Canvas().Overlays().Top())
	if len(items) != 2 || items[0].Marcada || !items[1].Marcada || !items[1].Actual {
		t.Fatal("tras cambiar a Contacts el menú no marca Contacts")
	}
	test.Tap(items[0])
	if h.frente != h.por["mail"] || h.barra.Producto() != iconos.Mail || h.w.Canvas().Overlays().Top() != nil {
		t.Fatalf("a 1280 al volver a Mail: frente=%s producto=%v", h.frente.sec.Producto, h.barra.Producto())
	}

	// Atajos ⌘1/⌘2 y menú «Secciones» en macOS.
	atajoEn(t, h.w.Canvas(), atajoDe(1))
	if h.frente != h.por["contacts"] || h.barra.Producto() != iconos.Contacts {
		t.Fatalf("⌘2 no lleva a Contacts: frente=%s producto=%v", h.frente.sec.Producto, h.barra.Producto())
	}
	menu := h.w.MainMenu()
	if menu == nil || len(menu.Items) == 0 {
		t.Fatal("sin menú en macOS")
	}
	secciones := menu.Items[len(menu.Items)-1]
	if secciones.Label != h.t.T("shell.sections", nil) || len(secciones.Items) != 2 ||
		secciones.Items[0].Label != "Mail" || secciones.Items[1].Label != "Contacts" ||
		secciones.Items[0].Checked || !secciones.Items[1].Checked ||
		secciones.Items[0].Shortcut == nil || secciones.Items[1].Shortcut == nil {
		t.Fatalf("menú «Secciones» en macOS: %q con %d filas", secciones.Label, len(secciones.Items))
	}
	atajoEn(t, h.w.Canvas(), atajoDe(0))
	if h.frente != h.por["mail"] || h.barra.Producto() != iconos.Mail {
		t.Fatalf("⌘1 no devuelve a Mail: frente=%s producto=%v", h.frente.sec.Producto, h.barra.Producto())
	}

	// Teléfono (390×844 táctil): sin barra inferior; todo el alto bajo la barra superior.
	defer ui.TactilDePrueba(true)()
	h.w.Resize(fyne.NewSize(390, 844))
	h.w.Canvas().Capture()
	altoMovil := h.barra.MinSize().Height
	if c := montado(h); c.Position() != fyne.NewPos(0, altoMovil) ||
		c.Size() != fyne.NewSize(390, 844-altoMovil) {
		t.Fatalf("a 390×844 el contenido ocupa %v en %v; quiero todo el alto bajo la barra (%v)",
			c.Size(), c.Position(), altoMovil)
	}
	if !ancla.Visible() || ancla.Size().Width < 44 || ancla.Size().Height < 44 {
		t.Fatalf("a 390 el disparador mide %v (visible=%v)", ancla.Size(), ancla.Visible())
	}
	test.Tap(boton)
	h.w.Canvas().Capture()
	items = buscar[*ui.ElementoMenu](h.w.Canvas().Overlays().Top())
	if len(items) != 2 || items[0].Texto != "Mail" || items[1].Texto != "Contacts" || !items[0].Marcada {
		t.Fatalf("menú en teléfono: %d elementos", len(items))
	}
	for _, it := range items {
		if it.Size().Height < 44 {
			t.Fatalf("opción %q en teléfono mide %v de alto: menos que el suelo táctil", it.Texto, it.Size().Height)
		}
	}
	test.Tap(items[1])
	if h.frente != h.por["contacts"] || h.barra.Producto() != iconos.Contacts || h.w.Canvas().Overlays().Top() != nil {
		t.Fatalf("a 390 al elegir Contacts: frente=%s producto=%v", h.frente.sec.Producto, h.barra.Producto())
	}
	test.Tap(boton)
	h.w.Canvas().Capture()
	items = buscar[*ui.ElementoMenu](h.w.Canvas().Overlays().Top())
	if len(items) != 2 || !items[1].Marcada {
		t.Fatal("a 390 tras cambiar a Contacts no se marca Contacts")
	}
	test.Tap(items[0])
	if h.frente != h.por["mail"] || h.barra.Producto() != iconos.Mail || h.w.Canvas().Overlays().Top() != nil {
		t.Fatalf("a 390 al volver a Mail: frente=%s producto=%v", h.frente.sec.Producto, h.barra.Producto())
	}
}

func TestCambiarSeccionDescartaCapasYSalidaRespetaAntesDeCerrar(t *testing.T) {
	var diario []string
	one, docs := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario)
	h := armarDePrueba(t, one, docs)
	t.Cleanup(func() { ventanas.AntesDeSalir(nil) })

	// Una capa abierta en Inicio se descarta al pasar a Docus.
	ui.NuevoDialogo("Aviso", widget.NewLabel("cuerpo")).Mostrar(h.w.Canvas())
	if h.w.Canvas().Overlays().Top() == nil {
		t.Fatal("no se abrió el diálogo")
	}
	h.irA("docs")
	if h.w.Canvas().Overlays().Top() != nil {
		t.Fatal("al cambiar de sección quedó abierto un diálogo de la anterior")
	}

	// ventana.AntesDeSalir difiere el cierre y Contexto.Cerrar retoma la continuación.
	listo := false
	docs.listo = func() bool { return listo }
	salio := 0
	ventanas.Saliendo()(func() { salio++ })
	if salio != 0 {
		t.Fatal("salió con una sección pendiente")
	}
	listo = true
	docs.ctx.Cerrar()
	if salio != 1 {
		t.Fatalf("tras quedar lista, salió %d veces; quiero 1", salio)
	}
}

// guardar deja la captura de la ventana en SYTUE_CAPTURAS, si lo hay.
func guardar(t *testing.T, h *anfitrion, nombre string) {
	t.Helper()
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, nombre))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, h.w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
