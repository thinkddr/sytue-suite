// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

// # Varios productos en un binario (etiqueta `conjunto`)
//
// En las tiendas de Apple, Sytue One lleva dentro a Docus, Calcus, Diapos, CertiPDF,
// Notes, Drive, Photos, Bases y ERP como SECCIONES de un solo binario
// (`apps/fyne/conjunto`). Hasta ahora la sesión daba por hecho un producto por proceso
// y lo sacaba del esquema del `FyneApp.toml` (`Metadata().Custom["esquema"]`): el
// consumidor del almacenamiento (almacen_consumidor.go), el widget (widgets.go), la
// vuelta de Matrix y la del consentimiento. Dentro de un conjunto, cada sección tiene
// que seguir siendo SU producto.
//
// Por eso una Suite es una VISTA: lo transversal (`compartida`: la sesión, los tokens,
// el Hub, la apariencia, los receptores de vida) es uno por proceso, y cada vista lleva
// el producto desde el que se mira. La de Abrir es la del binario; Seccion da la de
// cada sección, que es la que la sección recibe como `conjunto.Contexto.Suite`. Lo que
// depende de «qué producto soy» lo resuelve la vista con SU producto:
//
//   - los receptores de lo que llega del sistema (`receptores`): AlAbrirURL,
//     AlAbrirFichero, RutaPropia, AceptarFicheros, AlNoEncontrar y
//     AlConfirmarSubidaLocal son los de su producto;
//   - el consumidor del almacenamiento (ConsumidorAlmacenamiento), la vuelta de Matrix
//     (MatrixBrowserReturn) y la del consentimiento (Autorizar*), por su esquema;
//   - el widget: su publicador, su Fuente y su snapshot (`<bundle>.<producto>.json`,
//     widgets.FicheroSnapshot).
//
// Con un producto por binario —todas las apps sueltas, y `conjunto.Solo`— no se llama a
// ConSecciones, la única vista es la del binario y todo hace lo mismo que antes.
//
// El PRINCIPAL es siempre el producto del binario, el del esquema de su `FyneApp.toml`,
// y nunca una sección: en Sytue One, el Hub (`sytue-one`); en Sytue Mail, Mail
// (`sytue-mail`), con Contactos de sección. Conserva su esquema, su `<bundle>.json` de
// widget y sus receptores de siempre. Las secciones son solo los productos que lista
// ConSecciones.
//
// # Cómo se reparte lo que llega
//
// Con ConSecciones, cada enlace que llega del sistema (o de api.EnElConjunto, por
// AbrirDentro) va a UN producto:
//
//   - el de su esquema, `sytue-<producto>:`, si es una sección declarada (o el de su app
//     nativa con otro nombre, storage.NativeApp);
//   - un fichero de la máquina (`file://`, una ruta de Windows), al producto que lo abre
//     por su extensión (api.AppQueAbre) si es una sección; un `content://` de Android
//     no lleva extensión fiable y va al principal;
//   - TODO lo demás, al principal, como siempre: su propio esquema y el de antes
//     (`sytue-hub` en One), `mailto:` y `tel:` (en Sytue Mail, a Mail y nunca a
//     Contactos), los enlaces universales `https:` y cualquier otro esquema que el
//     sistema le dé al binario. Nada se pierde por no ser de una sección, y una sección
//     no reclama esquemas ajenos: si un día una tuviera que recibir uno, se declararía
//     aquí, no en la sección.
//
// Antes de entregarlo se llama a `alLlegar(producto)` en el hilo de la interfaz, para
// que el anfitrión ponga esa sección al frente. Si la sección aún no tiene receptores
// (no está montada), el enlace espera en SU cola y `alLlegar` la monta: cada receptor
// que la sección apunte durante ese `alLlegar` recibe la cola entera, como los que
// apunta el `main` antes de Arrancar reciben lo que llegó antes. Al volver de `alLlegar`
// la cola se cierra; si nadie se apuntó, el destino no existe en esa sección y se dice
// con SU «no encontrada». Así ninguna sección ve nunca un enlace de otra, y su
// AlAbrirFichero no toma por «no encontrado» lo que no era suyo.
//
// Antes de Arrancar no se llama a `alLlegar` (el anfitrión aún se está montando): lo que
// llega espera en la cola de su producto y, al Arrancar, se llama a `alLlegar` de cada
// uno en el orden en que llegó, el último al final.

// receptores es lo que UN producto del binario apunta para lo que le llega del sistema:
// el principal (el de su `FyneApp.toml`) o una sección de un conjunto.
type receptores struct {
	alAbrirURL []func(*url.URL)
	// cola es lo que llegó para este producto y espera a sus receptores: se le entrega a
	// cada uno que se apunte mientras dura. La del principal dura hasta Arrancar; la de
	// una sección, hasta Arrancar o hasta que acaba el `alLlegar` que la monta.
	cola []*url.URL
	// montando: una sección está dentro del `alLlegar` que la monta.
	montando bool
	// propias son las rutas que la app atiende con su propio AlAbrirURL (RutaPropia):
	// AlAbrirFichero no las toma por un destino que no existe.
	propias []func(*url.URL) bool
	// noEncontrado enseña la página «no encontrada» (noencontrado.go). Una sección sin la
	// suya enseña la del principal, que es la de la barra de la suite.
	noEncontrado func()
	// alFallarLocal lo pone AceptarFicheros; nil es «este producto no abre ficheros
	// sueltos». ventanaLocal es la ventana que le dio.
	alFallarLocal func()
	ventanaLocal  fyne.Window
	// confirmarLocal pregunta antes de subir un fichero de la máquina (FYP-02). Una
	// sección sin el suyo usa el del principal.
	confirmarLocal func(w fyne.Window, nombre string, aceptar func(recordar bool))
	// localesAntes son los ficheros de la máquina que llegaron antes de AceptarFicheros:
	// al arrancar con uno, AlAbrirFichero se apunta primero y los recibe cuando aún no
	// se sabe si este producto los abre.
	localesAntes []func()
	// consentimiento y matrixConsent son la vuelta por el navegador que espera este
	// producto (consentimiento.go, matrix.go). Vuelve por SU esquema, así que dos
	// secciones pueden esperar la suya a la vez.
	consentimiento *autorizacionApp
	matrixConsent  *matrixAuthorization
}

// conjuntoSuite es lo que declara ConSecciones.
type conjuntoSuite struct {
	// alLlegar es el del anfitrión (ConSecciones); nil fuera de un conjunto.
	alLlegar func(producto string)
	// productos son las secciones declaradas, en orden, sin el principal.
	productos []string
	// llegadas son los destinos ("" el principal) de lo que llegó antes de Arrancar, en
	// el orden en que llegó: a quién llevar `alLlegar` al arrancar.
	llegadas []string
	// vistas son las suites de cada producto (Seccion), para dar siempre la misma.
	vistas map[string]*Suite
}

// ConSecciones declara los productos que este binario lleva DENTRO además del suyo
// (`productos`: la clave del esquema, `sytue-<producto>`: "docs", "sheets", "pdf"…). Lo
// llama el anfitrión del conjunto (`conjunto.Ejecutar`) UNA vez, antes de que ninguna
// sección apunte receptores y antes de Arrancar. Devuelve la misma suite. Lo que no es
// un producto de la suite, o es el del propio binario, se ignora.
//
// `alLlegar` se llama en el hilo de la interfaz ANTES de entregar un enlace a un producto
// del binario —el principal incluido, con su clave ("one")—: el anfitrión monta la
// sección si aún no lo está (al montarse apunta sus receptores con AlAbrirURLDe y le
// llega lo que esperaba en su cola) y la pone al frente. La monta DENTRO de la llamada:
// al volver, la cola se cierra y un enlace que nadie recogió es un destino que no hay.
// Antes de Arrancar no se llama; al Arrancar, una vez por producto que recibió algo, en
// el orden en que llegó. nil: el anfitrión lo monta todo al empezar.
//
// Lo que llegó antes de esta llamada —la línea de órdenes, que Fyne entrega dentro de
// Abrir— se vuelve a repartir aquí, ya con las secciones.
func (s *Suite) ConSecciones(alLlegar func(producto string), productos ...string) *Suite {
	if s == nil || s.compartida == nil {
		return s
	}
	propio := s.productoBinario()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conjunto.alLlegar = alLlegar
	for _, p := range productos {
		if p == "" || p == propio || !api.EsProducto(p) || slices.Contains(s.conjunto.productos, p) {
			continue
		}
		s.conjunto.productos = append(s.conjunto.productos, p)
		s.ranuraLocked(p)
	}
	cola := s.principal.cola
	s.principal.cola = nil
	s.conjunto.llegadas = slices.DeleteFunc(s.conjunto.llegadas, func(d string) bool { return d == "" })
	for _, u := range cola {
		d := s.destinoLocked(u)
		r := s.ranuraLocked(d)
		r.cola = append(r.cola, u)
		s.conjunto.llegadas = append(s.conjunto.llegadas, d)
	}
	return s
}

// Seccion es esta suite tal como la ve la sección `producto` de un conjunto: la misma
// sesión, el mismo Hub, el mismo estado y los mismos receptores de vida (AlCambiar,
// CuandoHayaEscena, AlFondo, AlVolver), pero con SU producto donde hoy se lee el del
// binario. Es lo que `conjunto.Contexto.Suite` le da a cada sección, para que su código
// sea el mismo suelta y dentro de un conjunto: en ella
//
//   - AlAbrirURL, AlAbrirFichero, RutaPropia, AceptarFicheros, AlNoEncontrar,
//     AlConfirmarSubidaLocal y NoEncontrado son los de su producto (los «De»);
//   - ConsumidorAlmacenamiento(p) es ConsumidorAlmacenamientoDe(producto, p), así que
//     `cifrado`, que recibe esta suite, consume el Drive como "photos" y no como "one";
//   - PublicadorWidget, FuenteWidget, WidgetDesde*, AvisarWidget, AvisarEscritura y
//     ClienteConAviso usan el publicador y la fuente de su producto, con su snapshot en
//     `<bundle>.<producto>.json`;
//   - la vuelta de Matrix y la del consentimiento van por su esquema.
//
// Arrancar, Entrar y lo que no depende del producto siguen siendo de la suite entera:
// una sección no los llama (conjunto/LEEME.md). El producto del binario, "" o lo que no
// es un producto de la suite dan la suite del binario. Para el mismo producto devuelve
// siempre la misma.
func (s *Suite) Seccion(producto string) *Suite {
	if s == nil || s.compartida == nil {
		return s
	}
	if producto == s.productoBinario() || !api.EsProducto(producto) {
		producto = ""
	}
	if producto == s.producto {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conjunto.vistas == nil {
		s.conjunto.vistas = map[string]*Suite{}
	}
	// La del binario es la de Abrir: Seccion("") desde una sección vuelve a ella.
	if s.producto == "" && s.conjunto.vistas[""] == nil {
		s.conjunto.vistas[""] = s
	}
	if v := s.conjunto.vistas[producto]; v != nil {
		return v
	}
	v := &Suite{compartida: s.compartida, producto: producto}
	s.conjunto.vistas[producto] = v
	return v
}

// SinSesion dice si detrás de la suite no hay sesión que usar: nil, una `Suite{}` a
// secas (algunas pruebas: sin Abrir no hay nada compartido detrás) o sin Sesion.
func (s *Suite) SinSesion() bool { return s == nil || s.compartida == nil || s.Sesion == nil }

// AlAbrirURLDe es AlAbrirURL solo para los enlaces de `producto`: los de su esquema,
// `sytue-<producto>:`, y los `file://` que api.AppQueAbre le da. Es
// `Seccion(producto).AlAbrirURL(f)`.
func (s *Suite) AlAbrirURLDe(producto string, f func(*url.URL)) {
	s.Seccion(producto).AlAbrirURL(f)
}

// AlAbrirFicheroDe es AlAbrirFichero solo para las aperturas de `producto`, que es a la
// vez el esquema que filtra y el producto de api.LeerApertura (son la misma clave:
// "docs", "sheets", "slides", "pdf", "photos"). Lo que no sea suyo no le llega, así que
// no lo toma por un destino que no existe: es de otra sección.
func (s *Suite) AlAbrirFicheroDe(producto string, cargar func(context.Context, api.Apertura) error) {
	s.Seccion(producto).AlAbrirFichero(producto, cargar)
}

// RutaPropiaDe es RutaPropia de `producto`: las rutas que esa sección atiende con su
// propio AlAbrirURLDe, para que su AlAbrirFicheroDe no las tome por un destino que no
// existe.
func (s *Suite) RutaPropiaDe(producto string, f func(*url.URL) bool) {
	s.Seccion(producto).RutaPropia(f)
}

// AbrirDentro es lo que el anfitrión de un conjunto pone en api.EnElConjunto
// (`api.EnElConjunto = s.AbrirDentro`): si `u` es un enlace a un producto de este
// binario —una sección declarada o el principal—, lo entrega aquí, como si lo hubiera
// devuelto el sistema (con su `alLlegar`), y dice true. Si no, o fuera de un conjunto,
// false, y quien abre sigue como siempre. Se llama en el hilo de la interfaz, como
// `OpenURL`.
func (s *Suite) AbrirDentro(u *url.URL) bool {
	if s == nil || s.compartida == nil || u == nil {
		return false
	}
	s.mu.Lock()
	conjunto := len(s.conjunto.productos) > 0
	s.mu.Unlock()
	if !conjunto || !s.esEsquemaDelBinario(u.Scheme) {
		return false
	}
	s.recibirURL(u)
	return true
}

// ConsumidorAlmacenamientoDe es ConsumidorAlmacenamiento con la app que consume dicha
// por quien llama (`app`, la clave de la sección: "photos", "pdf"…) en vez de sacada del
// esquema del binario: dentro de Sytue One, Photos sigue consumiendo el Drive como
// "photos" y no como "one". `product` es, como siempre, el producto cuyos datos se abren.
// `app` vacía es la del binario, como ConsumidorAlmacenamiento de la suite del binario.
// La regla es la de siempre: "" para los datos propios, la app para el Drive que consume
// otra app, y el error de siempre para lo demás.
func (s *Suite) ConsumidorAlmacenamientoDe(app, product string) (string, error) {
	if s == nil || s.compartida == nil || s.app == nil {
		return "", auth.ErrTrabajoSesion
	}
	esquema := s.app.Metadata().Custom["esquema"]
	if app != "" {
		esquema = api.Esquema(app)
	}
	return consumidorDe(esquema, product)
}

// PublicadorWidgetDe es el publicador del widget de `producto` en este binario, o nil
// si no tiene (no lo ha creado el PublicadorWidget de su suite, o no hay lector nativo).
// Un conjunto tiene uno por sección; cada uno escribe su `<bundle>.<producto>.json`
// (widgets.FicheroSnapshot), salvo el principal, que sigue en `<bundle>.json`. AvisoDelHub,
// los disparadores comunes (iniciarWidgets) y el refresco en fondo los recorren todos.
func (s *Suite) PublicadorWidgetDe(producto string) *widgets.Publicador {
	if s == nil || s.compartida == nil || s.app == nil {
		return nil
	}
	return s.Seccion(producto).publicadorWidget()
}

// productoBinario es la clave del producto del binario: su esquema sin «sytue-».
func (s *Suite) productoBinario() string {
	if s.app == nil {
		return ""
	}
	return strings.TrimPrefix(s.app.Metadata().Custom["esquema"], "sytue-")
}

// productoPropio es la clave del producto de esta vista: el de su sección o, en la del
// binario, el del binario.
func (s *Suite) productoPropio() string {
	if s.producto != "" {
		return s.producto
	}
	return s.productoBinario()
}

// esquemaPropio es el esquema por el que el sistema le devuelve a esta vista lo suyo: el
// del `FyneApp.toml` en la del binario y `sytue-<producto>` en la de una sección.
func (s *Suite) esquemaPropio() string {
	if s.producto != "" {
		return api.Esquema(s.producto)
	}
	if s.app == nil {
		return ""
	}
	return s.app.Metadata().Custom["esquema"]
}

// esEsquemaDe dice si `esquema` es el de `producto`: `sytue-<producto>` o el de su app
// nativa con otro nombre (`storage.NativeApp`: los datos de "hub" vuelven por
// `sytue-one`).
func esEsquemaDe(producto, esquema string) bool {
	if esquema == "" {
		return false
	}
	if esquema == api.Esquema(producto) {
		return true
	}
	nativa := storage.NativeApp(producto)
	return nativa != "" && nativa != producto && esquema == api.Esquema(nativa)
}

// esEsquemaDelBinario dice si el sistema le entrega `esquema` a este binario: el del
// `FyneApp.toml` o el de una sección declarada.
func (s *Suite) esEsquemaDelBinario(esquema string) bool {
	_, ok := s.ranuraDeEsquema(esquema)
	return ok
}

// ranuraDeEsquema es el producto ("" el principal) cuyo esquema es `esquema`.
func (s *Suite) ranuraDeEsquema(esquema string) (string, bool) {
	if esquema == "" || s.app == nil {
		return "", false
	}
	if esquema == s.app.Metadata().Custom["esquema"] {
		return "", true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.conjunto.productos {
		if esEsquemaDe(p, esquema) {
			return p, true
		}
	}
	return "", false
}

// receptoresLocked son los receptores del producto de esta vista. Con s.mu.
func (s *Suite) receptoresLocked() *receptores { return s.ranuraLocked(s.producto) }

// ranuraLocked son los receptores de `producto` ("" el principal), creados si aún no
// los hay. Con s.mu.
func (c *compartida) ranuraLocked(producto string) *receptores {
	if producto == "" {
		return &c.principal
	}
	r := c.secciones[producto]
	if r == nil {
		if c.secciones == nil {
			c.secciones = map[string]*receptores{}
		}
		r = &receptores{}
		c.secciones[producto] = r
	}
	return r
}

// destinoLocked es el producto al que va `u` ("" el principal; ver «Cómo se reparte lo
// que llega»). Con s.mu.
func (c *compartida) destinoLocked(u *url.URL) string {
	if len(c.conjunto.productos) == 0 || u == nil {
		return ""
	}
	if uri, ok := ficheroLocal(u); ok {
		if uri.Scheme() == "content" {
			return ""
		}
		if p, _ := api.AppQueAbre(uri.Name()); slices.Contains(c.conjunto.productos, p) {
			return p
		}
		return ""
	}
	for _, p := range c.conjunto.productos {
		if esEsquemaDe(p, u.Scheme) {
			return p
		}
	}
	return ""
}

// claveDe es la clave de producto de un destino: la de la sección o, para el principal
// (""), la del binario. Es lo que recibe `alLlegar`.
func (s *Suite) claveDe(destino string) string {
	if destino != "" {
		return destino
	}
	return s.productoBinario()
}

// vistaDe es la suite del destino `destino` ("" el principal).
func (s *Suite) vistaDe(destino string) *Suite {
	if destino == "" {
		return s.Seccion(s.productoBinario())
	}
	return s.Seccion(destino)
}

// entregar le da `u` a los receptores de `destino` (ver «Cómo se reparte lo que llega»).
func (s *Suite) entregar(destino string, u *url.URL) {
	s.mu.Lock()
	r := s.ranuraLocked(destino)
	quienes := slices.Clone(r.alAbrirURL)
	alLlegar := s.conjunto.alLlegar
	switch {
	case !s.arrancada:
		// A los que ya están y a los que se apunten hasta Arrancar; `alLlegar`, al
		// Arrancar (finArranque).
		r.cola = append(r.cola, u)
		if len(s.conjunto.productos) > 0 {
			s.conjunto.llegadas = append(s.conjunto.llegadas, destino)
		}
		s.mu.Unlock()
		for _, f := range quienes {
			f(u)
		}
		return
	case r.montando:
		// La sección se está montando: lo recibirán los receptores que apunte.
		r.cola = append(r.cola, u)
		s.mu.Unlock()
		return
	}
	montar := destino != "" && len(quienes) == 0 && alLlegar != nil
	if montar {
		r.cola, r.montando = append(r.cola, u), true
	}
	s.mu.Unlock()
	if alLlegar != nil {
		alLlegar(s.claveDe(destino))
	}
	if montar {
		s.cerrarCola(destino)
		return
	}
	if len(quienes) == 0 && !esRaiz(u) {
		// Nadie de este producto atiende enlaces y ya no va a apuntarse nadie: el
		// destino no existe aquí.
		s.vistaDe(destino).NoEncontrado()
	}
	for _, f := range quienes {
		f(u)
	}
}

// cerrarCola cierra la cola de la sección `destino` al acabar de montarla: lo que
// esperaba ya lo recibió cada receptor que apuntó. Si no apuntó ninguno, lo que no era
// solo «ábrete» es un destino que esa sección no tiene.
func (s *Suite) cerrarCola(destino string) {
	s.mu.Lock()
	r := s.ranuraLocked(destino)
	cola, nadie := r.cola, len(r.alAbrirURL) == 0
	r.cola, r.montando = nil, false
	s.mu.Unlock()
	if !nadie {
		return
	}
	for _, u := range cola {
		if !esRaiz(u) {
			s.vistaDe(destino).NoEncontrado()
			return
		}
	}
}

// llevarLlegadas es la parte de finArranque del conjunto: `alLlegar` de cada producto
// que recibió algo antes de Arrancar, en el orden de su ÚLTIMA llegada (el último queda
// al frente), y el cierre de la cola de cada sección.
func (s *Suite) llevarLlegadas(llegadas []string) {
	s.mu.Lock()
	alLlegar := s.conjunto.alLlegar
	s.mu.Unlock()
	var orden []string
	for i, d := range llegadas {
		if !slices.Contains(llegadas[i+1:], d) {
			orden = append(orden, d)
		}
	}
	for _, d := range orden {
		if d != "" {
			s.mu.Lock()
			s.ranuraLocked(d).montando = true
			s.mu.Unlock()
		}
		if alLlegar != nil {
			alLlegar(s.claveDe(d))
		}
		if d != "" {
			s.cerrarCola(d)
		}
	}
}
