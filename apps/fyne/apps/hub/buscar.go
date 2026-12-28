// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/portal/src/pages/buscar.astro

package hub

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La búsqueda federada: una sola consulta a Mail, Drive, Docus, Calendar, Contacts y
// Rooms, con los resultados agrupados por producto.
//
// Medido en producción a 1280×800 (`medidas/portal/buscar.ancho.json`, estado sin
// consulta): cabecera de 56 con `mb-6`, y el formulario `mb-8 flex gap-2` con un
// campo de 35 (`h-10`) y el botón «Buscar» a su lado.
//
// Lo que NO se replica es el buscador de la BARRA: la topbar es la excepción de
// paridad de §13.6, y en nativo esta pantalla ES el buscador.
const (
	// MargenBusqueda es el `mb-6` bajo la cabecera y HuecoFormulario el `mb-8` bajo
	// el formulario.
	MargenBusqueda   float32 = 6 * 0.25 * tema.Rem
	HuecoFormulario  float32 = 8 * 0.25 * tema.Rem
	HuecoCampoBoton  float32 = 2 * 0.25 * tema.Rem  // `gap-2`
	AltoCampoBuscar  float32 = 10 * 0.25 * tema.Rem // `h-10`
	HuecoResultados  float32 = 6 * 0.25 * tema.Rem  // `flex flex-col gap-6`
	MargenTituloResu float32 = 2 * 0.25 * tema.Rem  // `mb-2` bajo el rótulo del grupo
	HuecoTituloResu  float32 = 2 * 0.25 * tema.Rem  // `gap-2` entre marca y rótulo
	// LadoMarcaResultado es el `<ProductIcon size={16} />` del encabezado de grupo.
	LadoMarcaResultado float32 = 16
	// MargenResultado es el `px-4` y AltoResultado el `py-3` de cada resultado.
	MargenResultado float32 = 4 * 0.25 * tema.Rem
	AltoResultado   float32 = 3 * 0.25 * tema.Rem
	// HuecoResultado es el `gap-0.5` entre título y resumen.
	HuecoResultado float32 = 0.5 * 0.25 * tema.Rem
)

// GrupoOrigen es un producto con sus resultados, en el orden en que aparecen.
type GrupoOrigen struct {
	Origen string
	Items  []api.HubHit
}

// PorOrigen es el `groupBySource` de la web: agrupa conservando el ranking del Hub,
// así que el primer producto que aparece encabeza la lista.
func PorOrigen(hits []api.HubHit) []GrupoOrigen {
	var orden []string
	cubos := map[string][]api.HubHit{}
	for _, h := range hits {
		if _, ok := cubos[h.Source]; !ok {
			orden = append(orden, h.Source)
		}
		cubos[h.Source] = append(cubos[h.Source], h)
	}
	out := make([]GrupoOrigen, 0, len(orden))
	for _, o := range orden {
		out = append(out, GrupoOrigen{Origen: o, Items: cubos[o]})
	}
	return out
}

// «Cargar más» de la búsqueda: el `POR_PAGINA` y el `MAX_PAGINAS` de `lib/search.ts`. El
// Hub acota `limit` a su máximo por petición, así que cada página va por su `offset`.
const (
	PorPaginaBusqueda  = 20
	MaxPaginasBusqueda = 10
)

// HayMasBusqueda es el `hayMas` de la web: manda el `has_more` de la ÚLTIMA página, que
// el Hub calcula sobre el agregado, y nunca pasado el tope de páginas. El respaldo por
// total compara con lo PEDIDO (`paginas × PorPaginaBusqueda`), no con lo enseñado: tras
// quitar repetidos lo enseñado queda por debajo del total aunque no quede nada, y el
// botón no se iría nunca.
func HayMasBusqueda(res api.HubBusqueda, paginas int) bool {
	return paginas < MaxPaginasBusqueda && quedanEnElHub(res, paginas)
}

// quedanEnElHub: el Hub tiene más de lo pedido, por su `has_more` o por su total.
func quedanEnElHub(res api.HubBusqueda, paginas int) bool {
	return res.HasMore || res.Total > paginas*PorPaginaBusqueda
}

// TotalAMostrar es el `totalAMostrar` de la web: el total del «Se muestran 39 de 40». Si
// el Hub ya no tiene nada más, lo enseñado ES todo: tras quitar un repetido, «39 de 40»
// sin botón prometería un resultado que no existe. Con más en el Hub, vale su total.
func TotalAMostrar(res api.HubBusqueda, paginas, total, mostrados int) int {
	if quedanEnElHub(res, paginas) {
		return total
	}
	return mostrados
}

// claveHit identifica un resultado entre páginas: el mismo id en dos productos son dos.
func claveHit(h api.HubHit) string { return h.Source + "\x00" + h.ID }

// UnirBusqueda pega la página nueva detrás de lo que ya hay, sin repetir. Fyne pide
// solo la página nueva (la web, SSR, vuelve a pedir todo lo enseñado en UNA búsqueda),
// así que cada página es una búsqueda aparte y entre dos el ranking puede moverse; un
// resultado repetido se queda en su primera posición.
func UnirBusqueda(previos, nuevos []api.HubHit) []api.HubHit {
	visto := make(map[string]bool, len(previos)+len(nuevos))
	out := make([]api.HubHit, 0, len(previos)+len(nuevos))
	for _, h := range append(append([]api.HubHit(nil), previos...), nuevos...) {
		clave := claveHit(h)
		if visto[clave] {
			continue
		}
		visto[clave] = true
		out = append(out, h)
	}
	return out
}

// UnirFallidos junta los orígenes caídos de dos páginas: cada uno se avisa una vez.
func UnirFallidos(previos, nuevos []string) []string {
	out := append([]string(nil), previos...)
	for _, f := range nuevos {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// Buscar es la pantalla `/buscar`.
type Buscar struct {
	pagina

	T *i18n.Translator

	// Termino es lo que hay escrito. La web lo recorta a 200 en el borde.
	Termino string
	Estado  Estado
	Items   []api.HubHit
	// Fallidos son los orígenes que NO contestaron. Sin decirlo, «no hay resultados»
	// es una afirmación FALSA cuando el único producto que los tenía se cayó.
	Fallidos []string
	// Total es cuántos hay en el Hub, para el «se muestran 20 de 143».
	Total int
	// HayMas: el Hub dice que quedan resultados; AlCargarMas pide la página siguiente
	// («Cargar más resultados»). Paginas es cuántas se han cargado ya.
	HayMas      bool
	Paginas     int
	AlCargarMas func()
	// SinNovedad: el último «Cargar más» no trajo nada (falló, o llegó vacío o todo
	// repetido). Se dice junto al botón, como el aviso de la web.
	SinNovedad bool
	// AlRevelarFoco desplaza lo justo para que se vea lo enfocado; lo pone quien tiene
	// el desplazamiento (Vista.Desplazable).
	AlRevelarFoco func()

	// focoEnMas: «Cargar más» se pulsó con el foco puesto. Al llegar la página, el foco
	// va al primer resultado nuevo (enfocarRango, por su puesto en el ranking) o, si no
	// hay ninguno, al botón nuevo: rehacer cambia el botón y, sin esto, el foco se
	// quedaba en nada y el siguiente Tab empezaba desde arriba. Es el `#r-<n>` de la web.
	focoEnMas        bool
	enfocarPendiente bool
	enfocarRango     int

	AlBuscar     func(termino string)
	AlAbrirURL   func(string)
	AlReintentar func()

	// App y Periodo acotan la búsqueda: en qué producto y de cuándo. Los aplica el Hub, a
	// todo lo que hay y no solo a lo cargado. Apps son los productos que se ofrecen.
	App      string
	Periodo  Periodo
	Apps     []string
	AlFiltro func(app string, p Periodo)
	// Recientes son las últimas búsquedas de esta persona en este equipo.
	Recientes        []string
	AlPonerRecientes func([]string)
	// AlCopiarEnlace copia la dirección de un resultado; sin él no hay botón.
	AlCopiarEnlace func(string)

	// Entendiendo: lo escrito no encontró nada y se le está preguntando a la IA.
	// Entendido es lo que dedujo de la frase; AlLiteral busca las palabras exactas.
	Entendiendo bool
	Entendido   *api.HubInterpretado
	AlLiteral   func()
}

// AppsBuscables son los productos que el Hub sabe buscar: el `APPS_BUSCABLES` de
// `lib/search.ts`.
var AppsBuscables = []string{
	"mail", "calendar", "contacts", "rooms", "drive", "docs", "notes", "bases", "erp", "pages", "cloud",
}

var _ fyne.Widget = (*Buscar)(nil)

// NuevoBuscar crea la pantalla.
func NuevoBuscar(t *i18n.Translator) *Buscar {
	b := &Buscar{T: t}
	b.ExtendBaseWidget(b)
	return b
}

// Resize recuerda el ancho.
func (b *Buscar) Resize(s fyne.Size) {
	if b.recordar(s) {
		b.BaseWidget.Resize(s)
		b.Refresh()
		return
	}
	b.BaseWidget.Resize(s)
}

// AccessibilityRole: la pantalla agrupa.
func (b *Buscar) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// CreateRenderer construye la pantalla.
func (b *Buscar) CreateRenderer() fyne.WidgetRenderer {
	t := b.T
	r := &buscarRenderer{b: b, fondo: ui.NuevoFondoSuite(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))}
	// El campo y los filtros son siempre los mismos: la pantalla se rehace con cada dato
	// que llega —también de otras pantallas—, y se llevaría lo que se está escribiendo.
	// `h-10 pl-10`, con la lupa de 18 en `left-3`: no es el `Input` de la suite, son
	// clases sueltas, y por eso tiene su talla.
	r.campo = nuevoCampoDeFiltro(t.T("search.placeholder", nil), r.enviar)
	r.campo.Talla = ui.CampoBusqueda
	r.boton = ui.NuevoBoton(t.T("search.submit", nil), r.enviar)
	r.app = ui.NuevoSelector(nil, func(i int) {
		clave := ""
		if i > 0 {
			clave = b.Apps[i-1]
		}
		r.filtrar(clave, b.Periodo)
	})
	r.app.Rotulo = t.T("search.filterApp", nil)
	r.periodo = nuevoSelectorDePeriodo(t, func(p Periodo) { r.filtrar(b.App, p) })
	r.rehacer()
	return r
}

// textosBuscar son las claves propias de esta pantalla. El vacío no es un
// `EmptyState`: la web pinta una línea («No hay resultados para “x”») y, debajo, el
// aviso de orígenes caídos.
var textosBuscar = Textos{
	Fallo:       "search.failedTitle",
	FalloCuerpo: "search.failedBody",
}

type buscarRenderer struct {
	b *Buscar
	v tema.Variante

	fondo    *ui.FondoSuite
	cabecera *cabecera
	campo    *ui.Entrada
	boton    *ui.Boton
	// puesto es el último término que se escribió en el campo desde fuera.
	puesto       string
	app, periodo *ui.Selector
	quitar       *ui.Enlace // «Quitar los filtros»; nil sin ellos
	aviso        *ui.Vacio
	// previo es lo que va antes de los grupos: la pista sin consulta, el «sin
	// resultados», el aviso de los productos que no contestaron o el «se muestran 20
	// de 143», en el orden de la web. Nil es que no hay nada.
	previo bloque
	grupos []grupoResultados
	// mas es «Cargar más resultados», debajo de los grupos; nil si no quedan. sinNovedad
	// es el aviso de que el último no trajo nada, encima del botón.
	mas        *ui.Boton
	sinNovedad bloque
	// porRango es la fila de cada resultado por su puesto en el ranking (b.Items).
	porRango []*FilaResultado
	objetos  []fyne.CanvasObject
}

type grupoResultados struct {
	marca  *iconos.Dibujo
	rotulo *ui.Versal
	filas  []*FilaResultado
	lista  *listaConBorde
}

// enviar busca lo escrito.
func (r *buscarRenderer) enviar() {
	if r.b.AlBuscar != nil {
		r.b.AlBuscar(recortarTermino(r.campo.Texto()))
	}
}

// filtrar cambia los filtros y, con algo escrito, vuelve a buscar: en la web van en el
// mismo formulario que el texto.
func (r *buscarRenderer) filtrar(app string, p Periodo) {
	if r.b.AlFiltro != nil {
		r.b.AlFiltro(app, p)
	}
	if recortarTermino(r.campo.Texto()) != "" {
		r.enviar()
	}
}

// ponerFiltros pone al día el campo y los desplegables, que no se rehacen.
func (r *buscarRenderer) ponerFiltros() {
	b, t := r.b, r.b.T
	if b.Termino != r.puesto {
		// Solo si el término ha cambiado: lo escrito y sin enviar se queda.
		r.puesto = b.Termino
		if recortarTermino(r.campo.Texto()) != b.Termino {
			r.campo.PonerTexto(b.Termino)
		}
	}
	opciones := make([]string, 1, 1+len(b.Apps))
	opciones[0] = t.T("search.filterAllApps", nil)
	for _, a := range b.Apps {
		nombre := a
		if p, ok := ProductoDe(a); ok {
			nombre = p.Nombre
		}
		opciones = append(opciones, nombre)
	}
	if i := slices.Index(b.Apps, b.App) + 1; i != r.app.Elegida || !slices.Equal(opciones, r.app.Opciones) {
		r.app.Opciones, r.app.Elegida = opciones, i
		r.app.Refresh()
	}
	ponerPeriodo(r.periodo, b.Periodo)
	r.quitar = nil
	if b.Termino != "" && (b.App != "" || b.Periodo != "") {
		r.quitar = enlace(t.T("search.clearFilters", nil), ui.Medio, func() { r.filtrar("", "") }).ConDiana()
		r.quitar.Boton = true
	}
}

// barra son los filtros, debajo del campo.
func (r *buscarRenderer) barra() barraDeFiltros {
	b := barraDeFiltros{controles: []fyne.CanvasObject{r.app, r.periodo}}
	if r.quitar != nil {
		b.controles = append(b.controles, r.quitar)
	}
	return b
}

func (r *buscarRenderer) rehacer() {
	b := r.b
	r.v = tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	v, t := r.v, b.T
	_, ancho := CajaContenido(b.Ancho())

	r.fondo.PonerVariante(v)
	r.cabecera = nuevaCabecera(v, t.T("search.overline", nil), t.T("search.heading", nil), "")
	r.cabecera.preparar(v, ancho)

	r.ponerFiltros()
	r.previo, r.grupos, r.aviso, r.mas, r.sinNovedad, r.porRango = nil, nil, nil, nil, nil, nil
	_ = ancho

	switch {
	case b.Termino == "":
		r.previo = r.pista(v)
	case b.Estado == Cargando:
		clave := "search.busy"
		if b.Entendiendo {
			clave = "search.ai.busy"
		}
		r.previo = tope{AnchoParrafo, texto(t.T(clave, nil), tema.TextoBase)}
	case b.Estado == Fallo || b.Estado == SinConexion || b.Estado == Prohibido:
		r.aviso = Aviso(t, v, b.Estado, textosBuscar, b.AlReintentar)
	case len(b.Items) == 0:
		// `flex flex-col gap-3`: el «sin resultados» y, DEBAJO, qué no contestó. Es
		// donde más importa: sin el aviso, «no hay resultados» es falso cuando el único
		// origen que los tenía se cayó.
		previo := col(HuecoVacioBuscar, texto(t.T("search.empty", i18n.Vars{"query": b.Termino}), tema.TextoBase))
		if c := r.avisoCaidos(v); c != nil {
			previo.hijos = append(previo.hijos, c)
		}
		r.previo = previo
	default:
		r.resultados(v)
	}
	r.recomponer()
}

// resultados son lo entendido, los avisos, los grupos y «Cargar más».
func (r *buscarRenderer) resultados(v tema.Variante) {
	b, t := r.b, r.b.T
	// `flex flex-col gap-6`: el aviso, el «se muestran 20 de 143» y los grupos.
	previo := col(HuecoResultados)
	if e := r.bandaEntendido(v); e != nil {
		previo.hijos = append(previo.hijos, e)
	}
	if c := r.avisoCaidos(v); c != nil {
		previo.hijos = append(previo.hijos, c)
	}
	if b.Total > len(b.Items) {
		previo.hijos = append(previo.hijos, texto(t.T("search.showing",
			i18n.Vars{"count": len(b.Items), "total": b.Total}), tema.TextoSM))
	}
	if len(previo.hijos) > 0 {
		r.previo = previo
	}
	rango := make(map[string]int, len(b.Items))
	for i, h := range b.Items {
		rango[claveHit(h)] = i
	}
	r.porRango = make([]*FilaResultado, len(b.Items))
	for _, g := range PorOrigen(b.Items) {
		r.grupos = append(r.grupos, r.grupoDe(v, g, rango))
	}
	// «Cargar más»: la misma consulta con una página más. El Hub es quien dice si
	// quedan; el botón es el `Button variant="secondary" size="sm"` de la web.
	if b.HayMas && b.AlCargarMas != nil {
		r.mas = ui.NuevoBoton(t.T("search.loadMore", nil), func() {
			if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil && r.mas != nil &&
				c.Focused() == fyne.Focusable(r.mas) {
				b.focoEnMas = true
			}
			b.AlCargarMas()
		}).Con(ui.Secundario, ui.TallaSM)
		if b.SinNovedad {
			r.sinNovedad = texto(t.T("search.loadMoreFailed", nil), tema.TextoSM)
		}
	}
}

// pista es lo que se ve sin consulta: qué se puede buscar y lo buscado antes.
func (r *buscarRenderer) pista(v tema.Variante) bloque {
	out := col(HuecoFormulario, tope{AnchoParrafo, texto(r.b.T.T("search.hint", nil), tema.TextoBase)})
	if len(r.b.Recientes) > 0 && r.b.AlPonerRecientes != nil {
		out.hijos = append(out.hijos, r.buscadasAntes(v))
	}
	return out
}

// recortarTermino es el `slice(0, 200)` que la web hace en el borde antes de llamar
// al Hub, que también valida por su cuenta.
func recortarTermino(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > MaxTermino {
		return string(r[:MaxTermino])
	}
	return s
}

// avisoCaidos es el `AvisoOrigenesCaidos`: qué productos no contestaron. Nil si
// contestaron todos.
func (r *buscarRenderer) avisoCaidos(v tema.Variante) bloque {
	if len(r.b.Fallidos) == 0 {
		return nil
	}
	nombres := make([]string, 0, len(r.b.Fallidos))
	for _, c := range r.b.Fallidos {
		if p, ok := ProductoDe(c); ok {
			nombres = append(nombres, p.Nombre)
			continue
		}
		nombres = append(nombres, c)
	}
	return nuevoAvisoCaidos(v, r.b.T.T("search.partial", i18n.Vars{"sources": strings.Join(nombres, r.b.T.T("search.partialJoin", nil))}))
}

// AnchoParrafo es el `max-w-xl` de la pista de la búsqueda: 36rem, 576 px.
const AnchoParrafo float32 = 36 * tema.Rem

// HuecoSinNovedad es el `flex flex-col items-start gap-2` entre el aviso de que el
// último «Cargar más» no trajo nada y el botón.
const HuecoSinNovedad float32 = 2 * 0.25 * tema.Rem

// HuecoVacioBuscar es el `gap-3` entre el «sin resultados» y el aviso.
const HuecoVacioBuscar float32 = 3 * 0.25 * tema.Rem

// Medidas del aviso de orígenes caídos: `flex items-start gap-2 rounded-md border
// px-3 py-2 text-sm`, con el icono de 15 y su `mt-px`.
const (
	MargenCaidosX float32 = 3 * 0.25 * tema.Rem
	MargenCaidosY float32 = 2 * 0.25 * tema.Rem
	HuecoCaidos   float32 = 2 * 0.25 * tema.Rem
	IconoCaidos   float32 = 15
)

// avisoCaidosB es el aviso en su caja NEUTRA —`bg-bg-subtle`, texto `text-muted` e
// icono `text-subtle`—: no ha fallado nada de lo que la persona hizo, falta una parte
// de la respuesta, y un error rojo aquí enseñaría a ignorar los rojos.
type avisoCaidosB struct {
	caja  *ui.Caja
	icono *iconos.Dibujo
	texto *ui.Parrafo
}

func nuevoAvisoCaidos(v tema.Variante, texto string) *avisoCaidosB {
	return &avisoCaidosB{
		caja: ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD),
		// El dibujo de la web es el círculo con la exclamación: el `danger` del
		// catálogo, en la tinta apagada.
		icono: iconos.Trazo(iconos.Peligro, IconoCaidos, "text-subtle", v),
		texto: ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text-muted", v),
	}
}

func (a *avisoCaidosB) cabe(ancho float32) float32 {
	return max(ancho-2*(tema.Borde+MargenCaidosX)-IconoCaidos-HuecoCaidos, 0)
}

func (a *avisoCaidosB) alto(ancho float32) float32 {
	return 2*(tema.Borde+MargenCaidosY) + max(tema.Borde+IconoCaidos, ui.AltoParrafo(a.texto, a.cabe(ancho)))
}

func (a *avisoCaidosB) poner(x, y, ancho float32) {
	ui.MoverCaja(a.caja, fyne.NewPos(x, y), fyne.NewSize(ancho, a.alto(ancho)))
	ix, iy := x+tema.Borde+MargenCaidosX, y+tema.Borde+MargenCaidosY
	a.icono.Colocar(ix, iy+tema.Borde, IconoCaidos)
	ponerParrafo(a.texto, ix+IconoCaidos+HuecoCaidos, iy, a.cabe(ancho), true)
}

func (a *avisoCaidosB) objetos() []fyne.CanvasObject {
	return append(a.caja.Objetos(), a.icono.Objeto(), a.texto)
}

func (r *buscarRenderer) grupoDe(v tema.Variante, g GrupoOrigen, rango map[string]int) grupoResultados {
	p, ok := ProductoDe(g.Origen)
	rotulo := g.Origen
	if ok {
		rotulo = p.NombreCorto()
	}
	out := grupoResultados{
		rotulo: ui.NuevoVersal(rotulo, tema.TextoXS, ui.SemiNegrita, tema.Color("text-muted", v)),
	}
	if ok {
		out.marca = iconos.Marca(p.Marca, LadoMarcaResultado, v)
	}
	lista := make([]fyne.CanvasObject, 0, len(g.Items))
	for _, h := range g.Items {
		url := h.URL
		fila := NuevaFilaResultado(h.Title, ui.DetalleHit(r.b.T.Locale(), h), func() {
			if r.b.AlAbrirURL != nil {
				r.b.AlAbrirURL(url)
			}
		})
		out.filas = append(out.filas, fila)
		lista = append(lista, conCopiar(r.b.T, fila, h, margenMenu(huecoFiltros), r.b.AlCopiarEnlace))
		if i, ok := rango[claveHit(h)]; ok && i < len(r.porRango) {
			r.porRango[i] = fila
		}
	}
	out.lista = nuevaListaConBorde(v, lista)
	return out
}

// buscadasAntes son las búsquedas recientes, con «Quitar» en cada una y para todas.
func (r *buscarRenderer) buscadasAntes(v tema.Variante) bloque {
	b, t := r.b, r.b.T
	filas := make([]fyne.CanvasObject, 0, len(b.Recientes))
	for _, q := range b.Recientes {
		f := NuevaFilaResultado(q, "", func() {
			if b.AlBuscar != nil {
				b.AlBuscar(q)
			}
		})
		f.Icono = iconos.Reloj
		filas = append(filas, conBotonAlLado(f, margenMenu(huecoFiltros), ui.NuevoBotonIcono(iconos.Cerrar,
			t.T("search.recentRemove", i18n.Vars{"query": q}), func() { b.AlPonerRecientes(sin(b.Recientes, q)) })))
	}
	borrar := enlace(t.T("search.recentClear", nil), ui.Medio, func() { b.AlPonerRecientes(nil) }).ConDiana()
	borrar.Boton = true
	return tope{AnchoParrafo, col(huecoFiltros,
		filaConBoton{ui.NuevoParrafo(t.T("search.recent", nil), tema.TextoSM, ui.SemiNegrita, "text-muted", v), borrar},
		nuevaListaConBorde(v, filas),
		texto(t.T("search.recentNote", nil), tema.TextoXS),
	)}
}

func (r *buscarRenderer) recomponer() {
	r.objetos = []fyne.CanvasObject{r.fondo}
	r.objetos = append(r.objetos, r.cabecera.objetos()...)
	r.objetos = append(r.objetos, r.campo, r.boton)
	r.objetos = append(r.objetos, r.barra().objetos()...)
	if r.previo != nil {
		r.objetos = append(r.objetos, r.previo.objetos()...)
	}
	if r.aviso != nil {
		r.objetos = append(r.objetos, r.aviso)
	}
	for _, g := range r.grupos {
		if g.marca != nil {
			r.objetos = append(r.objetos, g.marca.Objeto())
		}
		r.objetos = append(r.objetos, g.rotulo.Objetos()...)
		r.objetos = append(r.objetos, g.lista.objetos()...)
	}
	if r.sinNovedad != nil {
		r.objetos = append(r.objetos, r.sinNovedad.objetos()...)
	}
	if r.mas != nil {
		r.objetos = append(r.objetos, r.mas)
	}
}

func (r *buscarRenderer) MinSize() fyne.Size { return fyne.NewSize(0, r.alto(r.b.Ancho())) }

func (r *buscarRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *buscarRenderer) Destroy()                     {}

// Refresh rehace la pantalla con los datos de ahora.
func (r *buscarRenderer) Refresh() {
	foco := ui.RecordarFoco(r.b, r.Objects()) // sigue en su widget rehecho (ui/foco_estable.go)
	r.rehacer()
	r.Layout(r.b.Size())
	canvas.Refresh(r.b)
	if !r.devolverFoco() {
		foco.Devolver(r.Objects())
	}
}

// devolverFoco lleva el foco, tras un «Cargar más» pulsado con él, al primer resultado
// nuevo o, si no llegó ninguno, al botón nuevo; y lo deja a la vista. Dice si lo ha movido.
func (r *buscarRenderer) devolverFoco() bool {
	b := r.b
	if !b.enfocarPendiente {
		return false
	}
	b.enfocarPendiente = false
	c := fyne.CurrentApp().Driver().CanvasForObject(b)
	if c == nil {
		return false
	}
	var o fyne.Focusable
	switch {
	case b.enfocarRango >= 0 && b.enfocarRango < len(r.porRango) && r.porRango[b.enfocarRango] != nil:
		o = r.porRango[b.enfocarRango]
	case r.mas != nil:
		o = r.mas
	default:
		return false
	}
	c.Focus(o)
	if b.AlRevelarFoco != nil {
		b.AlRevelarFoco()
	}
	return true
}

// altoCampoBuscar es el `h-10` del campo y de su botón; con el dedo, 44.
func altoCampoBuscar() float32 { return ui.SueloTactil(AltoCampoBuscar) }

// alto es lo que ocupa la pantalla entera.
func (r *buscarRenderer) alto(ventana float32) float32 {
	_, ancho := CajaContenido(ventana)
	y := MargenY + r.cabecera.alto(ancho) + MargenBusqueda
	y += altoCampoBuscar() + huecoFiltros + r.barra().alto(ancho) + HuecoFormulario
	if r.previo != nil {
		y += r.previo.alto(ancho)
	}
	if r.aviso != nil {
		y += r.aviso.MedidaVacio(ancho)
	}
	for i, g := range r.grupos {
		if i > 0 || r.previo != nil {
			y += HuecoResultados
		}
		y += r.altoGrupo(g)
	}
	if r.mas != nil {
		y += HuecoResultados + r.mas.MinSize().Height // `flex-col gap-6` hasta el botón
		if r.sinNovedad != nil {
			y += r.sinNovedad.alto(ancho) + HuecoSinNovedad
		}
	}
	return y + MargenY
}

// altoGrupo es el encabezado del producto más su lista con borde.
func (r *buscarRenderer) altoGrupo(g grupoResultados) float32 {
	return max(tema.TextoXS.Linea, LadoMarcaResultado) + MargenTituloResu + g.lista.alto(0)
}

// Layout recorre lo mismo que `alto`.
func (r *buscarRenderer) Layout(t fyne.Size) {
	if t.Width <= 0 {
		return
	}
	r.fondo.Resize(fyne.NewSize(t.Width, max(t.Height, r.alto(t.Width))))
	x, ancho := CajaContenido(t.Width)
	y := r.cabecera.colocar(x) + MargenBusqueda

	mBoton := r.boton.MinSize()
	r.boton.Move(fyne.NewPos(x+ancho-mBoton.Width, y))
	r.boton.Resize(fyne.NewSize(mBoton.Width, altoCampoBuscar()))
	r.campo.Move(fyne.NewPos(x, y))
	r.campo.Resize(fyne.NewSize(ancho-mBoton.Width-HuecoCampoBoton, altoCampoBuscar()))
	y += altoCampoBuscar() + huecoFiltros
	r.barra().poner(x, y, ancho)
	y += r.barra().alto(ancho) + HuecoFormulario

	if r.previo != nil {
		r.previo.poner(x, y, ancho)
		y += r.previo.alto(ancho)
	}
	if r.aviso != nil {
		r.aviso.Move(fyne.NewPos(x, y))
		r.aviso.Resize(fyne.NewSize(ancho, r.aviso.MedidaVacio(ancho)))
	}
	for i, g := range r.grupos {
		if i > 0 || r.previo != nil {
			y += HuecoResultados
		}
		cabeza := max(tema.TextoXS.Linea, LadoMarcaResultado)
		gx := x
		if g.marca != nil {
			g.marca.Colocar(gx, y+(cabeza-LadoMarcaResultado)/2, LadoMarcaResultado)
			gx += LadoMarcaResultado + HuecoTituloResu
		}
		g.rotulo.Colocar(gx, y+(cabeza-tema.TextoXS.Linea)/2)
		y += cabeza + MargenTituloResu

		g.lista.poner(x, y, ancho)
		y += g.lista.alto(ancho)
	}
	if r.mas != nil {
		y += HuecoResultados
		if r.sinNovedad != nil {
			r.sinNovedad.poner(x, y, ancho)
			y += r.sinNovedad.alto(ancho) + HuecoSinNovedad
		}
		r.mas.Move(fyne.NewPos(x, y))
		r.mas.Resize(r.mas.MinSize())
	}
}
