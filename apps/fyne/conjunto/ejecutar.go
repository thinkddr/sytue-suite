// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"context"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Ejecutar ejecuta un conjunto: UN binario con varias secciones, en UNA ventana con UNA
// barra de la suite. Es el `main` de Sytue One en las tiendas de Apple (`cmd/hub`, con
// la etiqueta `conjunto`) y, más adelante, el de Sytue Mail con Contacts. No vuelve
// hasta que se cierra la app. Es una excepción a «no hay selector de apps en Fyne»
// (CONVENTIONS §13.6) solo para estos binarios: ADR 0090.
//
// En su orden, que es el de [SoloCon] con lo que cambia por tener varias secciones:
//
//  1. el tema de la suite, la sesión (una para todo el conjunto) y el cromo «papel»;
//  2. `Suite.ConSecciones` con los productos de Secciones y `api.EnElConjunto`, antes de
//     montar nada: abrir un producto que va dentro cambia de sección en vez de pedírselo
//     al sistema, y un enlace que llega para una sección la monta y la pone al frente;
//  3. la ventana: con el nombre del binario, sin relleno y de 1280×800, con UN
//     repartidor de teclas, runas, atajos, lo soltado y el cierre que pregunta a la
//     sección al frente (ver apoderado.go);
//  4. el catálogo y el widget de CADA sección, montada o no, con su suite
//     (`Suite.Seccion`);
//  5. la principal, montada con su apoderado; las demás, cuando se visitan o les llega
//     un enlace. Si una falla, el fallo del almacenamiento cifrado en su hueco, con la
//     barra y la navegación encima para poder irse;
//  6. la barra de la suite con la marca de la principal, la navegación (el carril en
//     ancho, las pestañas o la hoja de secciones en el teléfono —o el selector compacto
//     en la propia barra con `Config.SelectorSuperior`— y el menú «Secciones» en macOS)
//     y el contenido de la principal;
//  7. con escena, Arrancar y AlActivar de la que está al frente; las demás arrancan la
//     primera vez que se ven;
//  8. `Suite.Arrancar` y el bucle: el Montada.Bucle de la principal o `ShowAndRun`.
//
// Cambiar de sección es AlDesactivar de la que se va, la barra a su producto
// (`BarraSuite.CambiarProducto` y su Montada.Barra), su contenido, su título y su menú,
// y Arrancar (la primera vez) y AlActivar de la que llega. Lo que no se ve sigue montado
// con su estado, fuera del árbol: no se coloca ni recibe nada.
//
// Al cerrar la ventana se pregunta a TODAS las montadas (AntesDeCerrar) y, si alguna
// dice que aún no, se queda abierta; al cerrarse, Cerrar de cada una.
func Ejecutar(cfg Config) {
	a := cfg.App
	if a == nil {
		a = local.NuevaApp("")
	}
	// Sin cuenta de Sytue, las mismas apps sin ella (ADR 0116).
	apps := make([]sincuenta.App, 0, 1+len(cfg.Secciones))
	apps = append(apps, cfg.Principal.sinCuenta())
	for _, sec := range cfg.Secciones {
		apps = append(apps, sec.sinCuenta())
	}
	if sincuenta.CorrerVarias(a, apps...) {
		return
	}
	a.Settings().SetTheme(tema.Sytue{})
	h := nuevoAnfitrion(a)
	s := sesion.Abrir(a, "")
	tema.ElegirCromo(tema.CromoPapel)
	h.armar(s, cfg)
	s.Arrancar(context.Background())
	h.bucle()
}

// anfitrion es el conjunto en marcha: la ventana real, la barra, la navegación y las
// secciones.
type anfitrion struct {
	a fyne.App
	s *sesion.Suite
	// t es el catálogo común, el de la navegación («Inicio», «Secciones»).
	t     *i18n.Translator
	w     fyne.Window
	barra *ui.BarraSuite
	nav   *navegacion

	// secciones: la principal primero y las demás en el orden del carril; por, las
	// mismas por producto. No cambian después de armar.
	secciones []*viva
	por       map[string]*viva
	frente    *viva
	// escena: ya hay interfaz (`CuandoHayaEscena`).
	escena bool
	// pendiente es la sección que pidió ir al frente antes de que el conjunto estuviera
	// armado (un enlace que llega muy pronto).
	pendiente string
	// repartidos son los atajos que el lienzo real ya reparte a la sección al frente, y
	// propios los del anfitrión (⌘1…⌘9), que van cuando la sección no tiene el suyo.
	repartidos map[string]bool
	propios    map[string]func(fyne.Shortcut)
	// pintado es el aspecto con el que se pintó por última vez el cromo.
	pintado aspecto
	// salir es la continuación pendiente de ventana.AntesDeSalir cuando alguna sección
	// difirió el cierre (p. ej. al cambiar de modo o reiniciar tras actualizar).
	salir func()
}

// viva es una sección del conjunto: montada o todavía no.
type viva struct {
	h         *anfitrion
	sec       Seccion
	principal bool
	suite     *sesion.Suite
	t         *i18n.Translator
	w         *ventana
	nombre    string

	montada bool
	m       *Montada // nil sin montar o si Montar falló
	objeto  fyne.CanvasObject
	// arrancada y activa: ya se llamó a Arrancar; AlActivar sin su AlDesactivar.
	arrancada, activa bool
	// aspecto es con el que se vio por última vez: si al volver ha cambiado, se repinta.
	aspecto aspecto
}

func nuevoAnfitrion(a fyne.App) *anfitrion {
	return &anfitrion{
		a:          a,
		por:        map[string]*viva{},
		repartidos: map[string]bool{},
		propios:    map[string]func(fyne.Shortcut){},
	}
}

// bucle corre la app hasta que se cierra. El de la principal, si lo trae: Sytue One arrancada
// por el sistema al iniciar sesión se queda en la barra de menús, sin ventana.
func (h *anfitrion) bucle() {
	if m := h.secciones[0].m; m != nil && m.Bucle != nil {
		m.Bucle()
		return
	}
	h.w.ShowAndRun()
}

// atajoPaleta es el ⌘K de la barra de la suite, que lo pone ella en el lienzo real. Una
// sección no lo recibe nunca —tampoco suelta, donde la barra lo apunta después que ella—:
// lo pide con `CederAtajoSi`. Por eso no se reparte.
var atajoPaleta = &desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault}

// armar construye el conjunto sobre una sesión ya abierta, sin enseñar la ventana: los
// pasos 2 a 7 de Ejecutar.
func (h *anfitrion) armar(s *sesion.Suite, cfg Config) {
	h.s = s
	productos := make([]string, 0, len(cfg.Secciones))
	for _, sec := range cfg.Secciones {
		productos = append(productos, sec.Producto)
	}
	s.ConSecciones(h.alLlegar, productos...)
	// Abrir un producto que va dentro lo entrega la sesión aquí, con alLlegar, en vez de
	// pedírselo al sistema; `sytue-one:/` trae la principal.
	api.EnElConjunto = s.AbrirDentro

	t, err := i18n.New(s.Idioma(), i18n.Common())
	if err != nil {
		panic(err) // el catálogo va embebido: si falla, es un error de compilación
	}
	h.t = t

	nombre := nombreDe(h.a, cfg.Principal)
	h.w = h.a.NewWindow(nombre)
	h.w.SetPadded(false)
	h.repartir()

	for i, sec := range append([]Seccion{cfg.Principal}, cfg.Secciones...) {
		v := &viva{h: h, sec: sec, principal: i == 0, suite: s.Seccion(sec.Producto), nombre: sec.Marca.Nombre()}
		if v.principal {
			// La principal lleva la identidad del binario, y su nombre es el suyo.
			v.nombre = nombre
		}
		if v.t, err = sec.Traductor(s.Idioma()); err != nil {
			panic(err)
		}
		v.w = nuevaVentana(v, h.w)
		// El widget de cada sección se publica aunque no se abra nunca.
		if sec.Widget != nil {
			sec.Widget(v.suite, v.t)
		}
		h.secciones = append(h.secciones, v)
		h.por[sec.Producto] = v
	}
	enMarcha(h.a, h.w, cfg.Principal, h.secciones[0].t)

	principal := h.secciones[0]
	h.montar(principal)
	h.barra = ui.NuevaBarraSuite(principal.t, s, cfg.Principal.Marca)
	h.nav = nuevaNavegacion(h, cfg.SelectorSuperior)
	h.barra.ConNavegacion(h.nav.carril, h.nav.pestanas)
	switch {
	case h.nav.enBarra:
		h.barra.AlPulsarMarcaEnBarra(h.t.T("shell.sections.open", nil), h.nav.abrirSelector)
	case h.nav.conHoja():
		h.barra.AlPulsarMarca(h.t.T("shell.sections.open", nil), h.nav.abrirHoja)
	}
	principal.configurarBarra()
	h.frente = principal
	h.barra.PonerSeccionAlFrente(principal.w.lienzo)
	h.w.SetContent(h.barra.Montar(principal.objeto))
	h.w.SetTitle(principal.w.titulo)
	h.ponerMenu()
	h.nav.marcar(principal.sec.Producto)
	h.pintado = aspectoDeAhora()
	principal.aspecto = h.pintado
	atenderServicios(h.w, func(producto string) *Montada {
		if !h.irA(producto) {
			return nil
		}
		return h.por[producto].m
	})
	s.CuandoHayaEscena(h.conEscena)
	if p := h.pendiente; p != "" {
		h.pendiente = ""
		h.irA(p)
	}
}

// repartir pone en la ventana y el lienzo reales los repartidores que preguntan a la
// sección al frente (ver apoderado.go). Va ANTES de montar nada: lo que `ui` envuelve
// después (la «?» de la barra, el Escape y el «atrás») los envuelve a ellos.
func (h *anfitrion) repartir() {
	c := h.w.Canvas()
	c.SetOnTypedKey(func(e *fyne.KeyEvent) {
		if f := h.lienzoAlFrente().tecla; f != nil {
			f(e)
		}
	})
	c.SetOnTypedRune(func(r rune) {
		if f := h.lienzoAlFrente().runa; f != nil {
			f(r)
		}
	})
	h.repartidos[atajoPaleta.ShortcutName()] = true
	h.w.SetOnDropped(h.alSoltar)
	h.w.SetCloseIntercept(h.cerrarVentana)
	h.w.SetOnClosed(h.alCerrarse)
}

func (h *anfitrion) cerrarVentana() {
	h.salir = nil
	h.alIntentarCerrar()
}

// lienzoAlFrente es el apoderado del lienzo de la sección al frente; uno vacío mientras
// se arma.
func (h *anfitrion) lienzoAlFrente() *lienzo {
	if h.frente == nil {
		return &lienzo{}
	}
	return h.frente.w.lienzo
}

// repartirAtajo hace que el lienzo real reparta `s` a la sección al frente, si aún no lo
// hace.
func (h *anfitrion) repartirAtajo(s fyne.Shortcut) {
	n := s.ShortcutName()
	if h.repartidos[n] {
		return
	}
	h.repartidos[n] = true
	h.w.Canvas().AddShortcut(s, h.atajo)
}

// atajo es el repartidor de atajos: el de la sección al frente y, si no tiene, el del
// anfitrión.
func (h *anfitrion) atajo(s fyne.Shortcut) {
	n := s.ShortcutName()
	if a, ok := h.lienzoAlFrente().atajos[n]; ok && a.f != nil {
		a.f(s)
		return
	}
	if f := h.propios[n]; f != nil {
		f(s)
	}
}

// atajoPropio apunta un atajo del anfitrión, que va cuando la sección al frente no tiene
// el suyo.
func (h *anfitrion) atajoPropio(s fyne.Shortcut, f func()) {
	h.propios[s.ShortcutName()] = func(fyne.Shortcut) { f() }
	h.repartirAtajo(s)
}

// montar construye la sección con su contexto y su apoderado. Si falla, en su lugar va
// el fallo del almacenamiento cifrado, como en Solo, pero bajo la barra.
func (h *anfitrion) montar(v *viva) {
	v.montada = true
	v.w.titulo = v.nombre
	c := &Contexto{
		Suite: v.suite, App: h.a, Traductor: v.t, Ventana: v.w,
		Producto: v.sec.Producto, Marca: v.sec.Marca, Nombre: v.nombre,
		activa: func() bool { return h.frente == v }, cerrar: h.alIntentarCerrar,
	}
	m, err := v.sec.Montar(c)
	if err != nil || m == nil || m.Objeto == nil {
		v.m, v.objeto = nil, ui.NuevoVacioError(v.t.T("matrix.failed", nil), "")
	} else {
		v.m, v.objeto = m, m.Objeto
		if m.Titulo != "" {
			v.w.titulo = m.Titulo
		}
	}
	v.w.contenido = v.objeto
}

// configurarBarra le da la barra a la sección (Montada.Barra).
func (v *viva) configurarBarra() {
	if v.m != nil && v.m.Barra != nil {
		v.m.Barra(v.h.barra)
	}
}

// irA pone al frente la sección de `producto`, montándola si aún no lo está. Devuelve si
// es una sección de este conjunto.
func (h *anfitrion) irA(producto string) bool {
	v := h.por[producto]
	if v == nil {
		return false
	}
	if h.barra == nil {
		h.pendiente = producto
		return true
	}
	if v != h.frente {
		h.cambiar(v)
	}
	return true
}

// cambiar pone `v` al frente.
func (h *anfitrion) cambiar(v *viva) {
	// Cualquier capa abierta sobre la sección que se va (diálogo, menú, cajón) no
	// pertenece a la sección que llega: se descarta antes de cambiar. Si alguna capa
	// no es descartable, se retira directamente para no quedar bloqueado ni flotando.
	c := h.w.Canvas()
	for top := c.Overlays().Top(); top != nil; top = c.Overlays().Top() {
		if d, ok := top.(ui.Descartable); ok {
			d.Descartar()
		}
		if c.Overlays().Top() == top {
			c.Overlays().Remove(top)
		}
	}
	ui.Descartar(c)
	if antes := h.frente; antes != nil {
		antes.desactivar()
		antes.aspecto = aspectoDeAhora()
	}
	// Lo enfocado de la que se va lo suelta ahora (un campo confirma lo escrito), antes de
	// salir del árbol.
	h.w.Canvas().Unfocus()
	h.barra.CambiarProducto(v.sec.Marca)
	if !v.montada {
		h.montar(v)
		v.aspecto = aspectoDeAhora()
	}
	v.configurarBarra()
	h.frente = v
	h.barra.PonerSeccionAlFrente(v.w.lienzo)
	h.barra.PonerContenido(v.objeto)
	h.w.SetTitle(v.w.titulo)
	h.ponerMenu()
	h.nav.marcar(v.sec.Producto)
	h.repintar(v)
	h.mostrar(v)
}

// repintar vuelve a pintar la ventana entera si la sección que llega se vio por última
// vez con otro aspecto (el tema, el color o, con el color «el de cada app», el
// producto) o si el cromo no está pintado con el de ahora. Fuera del árbol, un cambio de
// tema no le llega a nadie; `SetTheme` recorre el árbol de la ventana, como hace la
// sesión cuando cambia la apariencia.
func (h *anfitrion) repintar(v *viva) {
	ahora := aspectoDeAhora()
	if v.aspecto == ahora && h.pintado == ahora {
		return
	}
	v.aspecto, h.pintado = ahora, ahora
	h.a.Settings().SetTheme(tema.Sytue{})
}

// aspecto es lo que decide cómo se pinta una sección: el de `ui.aparienciaVista` y, con el
// color «el de cada app», el producto.
type aspecto struct {
	v     tema.Variante
	color string
	papel bool
	app   string
}

func aspectoDeAhora() aspecto {
	a := aspecto{tema.De(fyne.CurrentApp().Settings().ThemeVariant()), tema.ColorElegido(), tema.EsPapel(), ""}
	if a.color == tokens.ColorDeCadaApp {
		a.app = tema.AppElegida()
	}
	return a
}

// conEscena: ya hay interfaz.
func (h *anfitrion) conEscena() {
	h.escena = true
	ventanas.AntesDeSalir(func(salir func()) {
		for _, v := range h.secciones {
			if v.m != nil && v.m.AntesDeCerrar != nil && !v.m.AntesDeCerrar() {
				h.salir = salir
				return
			}
		}
		h.salir = nil
		salir()
	})
	h.mostrar(h.frente)
}

// mostrar arranca la sección al frente la primera vez que se ve con escena, y la activa.
func (h *anfitrion) mostrar(v *viva) {
	if !h.escena || v == nil || v.m == nil || h.frente != v {
		return
	}
	if !v.arrancada {
		v.arrancada = true
		if v.m.Arrancar != nil {
			v.m.Arrancar()
		}
	}
	if !v.activa {
		v.activa = true
		if v.m.AlActivar != nil {
			v.m.AlActivar()
		}
	}
}

// desactivar es AlDesactivar, si estaba activa.
func (v *viva) desactivar() {
	if !v.activa {
		return
	}
	v.activa = false
	if v.m.AlDesactivar != nil {
		v.m.AlDesactivar()
	}
}

// alLlegar es el de ConSecciones: la sesión va a entregarle un enlace a `producto` (la
// principal con su clave, "one"). Se llama en el hilo de la interfaz y la monta AQUÍ,
// sin esperar: al volver, la sesión le da lo que esperaba en su cola a los receptores
// que apuntó al montarse.
func (h *anfitrion) alLlegar(producto string) {
	h.irA(producto)
	if !h.a.Driver().Device().IsMobile() {
		sesion.MostrarVentana(h.w)
	}
}

// alSoltar: lo soltado en la ventana es de la sección al frente, si lo recoge.
func (h *anfitrion) alSoltar(p fyne.Position, uris []fyne.URI) {
	if v := h.frente; v != nil && v.w.soltado != nil {
		v.w.soltado(p, uris)
	}
}

// alIntentarCerrar es el gesto de cerrar la ventana: pregunta a TODAS las montadas
// (también a las que no se ven: una edición cifrada que aún no ha llegado a su diario
// no se pierde por estar detrás) y, si alguna dice que aún no, la ventana se queda; el
// siguiente gesto vuelve a preguntar. Si todas están listas, el gesto es el de la
// principal, que es de toda la ventana (la bandeja del Hub, que esconde en vez de
// cerrar, también con otra sección al frente) o, si no tiene, el de la sección al
// frente; sin ninguno, se cierra.
func (h *anfitrion) alIntentarCerrar() {
	for _, v := range h.secciones {
		if v.m != nil && v.m.AntesDeCerrar != nil && !v.m.AntesDeCerrar() {
			return
		}
	}
	if salir := h.salir; salir != nil {
		h.salir = nil
		h.w.SetCloseIntercept(nil)
		salir()
		return
	}
	for _, v := range []*viva{h.secciones[0], h.frente} {
		if v != nil && v.w.interceptar != nil {
			v.w.interceptar()
			return
		}
	}
	h.w.Close()
}

// alCerrarse: la ventana se ha cerrado. Cerrar de cada montada y lo que cada sección
// apuntó con SetOnClosed.
func (h *anfitrion) alCerrarse() {
	h.salir = nil
	ventanas.AntesDeSalir(nil)
	for _, v := range h.secciones {
		if v.m != nil && v.m.Cerrar != nil {
			v.m.Cerrar()
		}
		if v.w.alCerrar != nil {
			v.w.alCerrar()
		}
	}
	h.barra.PonerSeccionAlFrente(nil)
	api.EnElConjunto = nil
}

// conMenu: el menú principal solo lo pone macOS (como `ponerMenu` del Hub); en el iPad
// y en el iPhone no hay barra de menús.
var conMenu = runtime.GOOS == "darwin"

// ponerMenu pone en la ventana el menú de la principal (el del Hub, que sustituye al
// selector), el de la sección al frente si es otra y, detrás, «Secciones».
func (h *anfitrion) ponerMenu() {
	if h.barra != nil && h.frente != nil {
		h.barra.PonerMenu(h.w, h.frente.sec.Producto, h.frente.t) // Archivo, Ajustes… y Ayuda son de la que está al frente
	}
	if !conMenu || h.frente == nil || h.nav == nil {
		return
	}
	var menus []*fyne.Menu
	vistas := []*viva{h.secciones[0]}
	if h.frente != h.secciones[0] {
		vistas = append(vistas, h.frente)
	}
	for _, v := range vistas {
		if m := v.w.menu; m != nil {
			menus = append(menus, m.Items...)
		}
	}
	h.w.SetMainMenu(fyne.NewMainMenu(append(menus, h.nav.menu())...))
}
