// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"context"
	"image/color"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El buscador de la suite: `GlobalSearch.tsx`.
//
// # El panel NO va a una capa, y esa es la decisión que lo sostiene
//
// Los menús de la suite se despliegan en `Overlays()` —es lo que hace `ui.Menu`— y ahí
// Fyne apila un gestor de foco nuevo: mientras la capa está puesta, `Canvas.Focused()`
// contesta por ella y el campo de debajo DEJA DE RECIBIR TECLAS. Para un menú está
// bien, porque el foco se va al menú a propósito; para un combobox es justo lo que no
// puede pasar: los resultados aparecen mientras se escribe y hay que poder seguir
// escribiendo (patrón `combobox` de WAI-ARIA, que deja el foco en el campo y marca la
// fila con `aria-activedescendant`).
//
// Así que el panel es un hijo más del árbol, colgado por debajo de la barra. Lo que
// eso obliga a resolver a mano: que se pinte ENCIMA del contenido —de ahí el orden de
// `BarraSuite.Montar`— y que se cierre solo, que aquí es con Escape, al elegir, y
// cuando el campo pierde el foco.
const (
	// EsperaBuscador es el `setTimeout(…, 250)` de la web entre tecla y petición.
	EsperaBuscador = 250 * time.Millisecond
	// MinimoBuscador es el `query.trim().length < 2` que decide si se busca.
	MinimoBuscador = 2
	// MaxResultadosBarra es lo que se pide al Hub. La web no acota y el panel enseña
	// `max-h-96` con desplazamiento; aquí se acota la petición y el panel desplaza si
	// la pantalla es baja (p. ej. móvil apaisado).
	MaxResultadosBarra = 12
	// AltoMaximoPanelBarra es el `max-h-96` (24 rem) del desplegable de resultados.
	AltoMaximoPanelBarra float32 = 24 * tema.Rem
	// LadoLimpiarBuscador es el botón interior de vaciado (`×`) cuando hay texto escrito.
	LadoLimpiarBuscador float32 = 28
	// MargenLimpiarBuscador separa el botón de vaciado del borde derecho de la píldora.
	MargenLimpiarBuscador float32 = 4
	// SeparacionPanel es el `top-[calc(100%+6px)]` del panel bajo el campo.
	SeparacionPanel float32 = 6
	// MargenPanel es el `p-1` del panel.
	MargenPanel = 1 * 0.25 * tema.Rem
	// RaizAtajo es el `right-3` de la tecla del atajo.
	RaizAtajo = 3 * 0.25 * tema.Rem
	// CorteAtajo es el `hidden md:inline-flex` de la pista: `md:` son 768 px de VENTANA
	// (rem de 16). Por debajo, y siempre en un teléfono, no hay teclado que anunciar.
	CorteAtajo float32 = 768
)

// estadoBarra es en qué punto está una de las piezas que piden datos.
type estadoBarra uint8

const (
	enReposo estadoBarra = iota
	cargando
	listo
	fallo
)

// buscadorBarra es el campo de la barra y su panel de resultados.
type buscadorBarra struct {
	t   *i18n.Translator
	hub *api.Hub
	s   *suiteSesion

	campo   *Entrada
	panel   *panelBarra
	atajo   *Tecla
	limpiar *BotonIcono

	ultimoX, ultimoAncho float32
	ultimaVentana        fyne.Size

	mu       sync.Mutex
	termino  string
	estado   estadoBarra
	hits     []api.HubHit
	fallidos []string
	activa   int
	// estrecho es la ventana por debajo de `md:` o un teléfono: sin pista del atajo.
	estrecho bool
	espera   *time.Timer
	cancelar context.CancelFunc
	atajoUna sync.Once
	// alAtajoSi es la app que se queda ⌘K cuando quiere (`BarraSuite.CederAtajoSi`): si
	// devuelve false, ⌘K abre la paleta como siempre.
	alAtajoSi func() bool
	// paleta es la de la suite, que es lo que abre ⌘K (la pone la barra).
	paleta *PaletaDeLaSuite
	// alCambiarFoco avisa a la barra de que el campo ha ganado o perdido el foco: en el
	// teléfono ocupa la fila mientras se escribe en él (la pone la barra).
	alCambiarFoco func()
}

func nuevoBuscadorBarra(t *i18n.Translator, s *suiteSesion) *buscadorBarra {
	b := &buscadorBarra{t: t, s: s, activa: -1}
	if s != nil {
		b.hub = s.Hub
	}
	b.campo = NuevaEntrada(t.T("search.placeholder", nil))
	// Su nombre accesible es el `aria-label` de la web, «Búsqueda global»: sin él, el
	// lector leía la marca de agua, que es un ejemplo de qué escribir y no lo que es.
	b.campo.Rotulo = t.T("search.label", nil)
	b.campo.Icono = iconos.Buscar
	b.campo.SobreCromo = true
	b.campo.AlCambiar(b.alEscribir)
	b.campo.AlTeclear = b.alTeclear
	b.campo.AlEnfocar = b.alEnfocar
	b.panel = nuevoPanelBarra()
	b.panel.Hide()
	b.atajo = nuevaPistaAtajo(atajoDelSistema())
	b.limpiar = NuevoBotonIcono(iconos.Cerrar, t.T("ui.close", nil), b.vaciar)
	b.limpiar.Lado = LadoLimpiarBuscador
	b.limpiar.TamIcono = iconos.TallaXS
	b.limpiar.Radio = tema.RadioPill
	b.limpiar.Hide()
	b.enCarril(false)
	return b
}

func (b *buscadorBarra) enCarril(carril bool) {
	if carril {
		b.limpiar.Trazo, b.limpiar.TrazoEncima = "sidebar-fg-muted", "sidebar-fg"
		b.limpiar.FondoEncima, b.limpiar.FondoActivo, b.limpiar.TokenAro = "sidebar-hover-bg", "sidebar-active-bg", "sidebar-focus"
	} else {
		b.limpiar.Trazo, b.limpiar.TrazoEncima = "text-muted", "text"
		b.limpiar.FondoEncima, b.limpiar.FondoActivo, b.limpiar.TokenAro = "bg-subtle", "selected", "focus-ring"
	}
	b.limpiar.Refresh()
}

func (b *buscadorBarra) vaciar() {
	b.parar()
	b.campo.PonerTexto("")
	b.mu.Lock()
	b.termino, b.estado, b.hits, b.fallidos, b.activa = "", enReposo, nil, nil, -1
	b.mu.Unlock()
	b.verAtajo()
	b.pintar()
	if esMovil() {
		enfocar(lienzoDe(b.campo), nil)
	} else {
		enfocar(lienzoDe(b.campo), b.campo)
	}
}

// atajoDelSistema es «⌘K» en un Mac y «Ctrl K» en todo lo demás, igual que la web lo
// decide al montar y no en el servidor.
func atajoDelSistema() string { return AtajoDelSistema("Ctrl K") }

// colocar sitúa el campo, la pista del atajo, el aspa de vaciado y el panel. `ventana`
// es el tamaño de la barra, que es lo que acota el ancho del panel.
func (b *buscadorBarra) colocar(x, y, ancho float32, ventana fyne.Size) {
	b.ultimoX, b.ultimoAncho, b.ultimaVentana = x, ancho, ventana
	altoCampo := AltoCampo(CampoMD)
	b.campo.Move(fyne.NewPos(x, y))
	b.campo.Resize(fyne.NewSize(max(ancho, 0), altoCampo))
	tam := b.atajo.MinSize()
	b.atajo.Move(fyne.NewPos(x+ancho-RaizAtajo-tam.Width, y+(altoCampo-tam.Height)/2))
	b.atajo.Resize(tam)
	// Con el dedo, el aspa es tan alta como el campo (44) y va pegada a su borde: el
	// glifo queda donde estaba y la diana deja de ser un botón de 28 en la esquina.
	ladoLimpiar := min(LadoLimpiarBuscador, max(altoCampo-2*MargenLimpiarBuscador, 0))
	margen := MargenLimpiarBuscador
	if EsTactil() {
		ladoLimpiar, margen = altoCampo, 0
	}
	b.limpiar.Lado, b.limpiar.SinSuelo = ladoLimpiar, true // nunca más alta que su campo
	b.limpiar.Move(fyne.NewPos(max(x+ancho-margen-ladoLimpiar, x), y+(altoCampo-ladoLimpiar)/2))
	b.limpiar.Resize(fyne.NewSize(ladoLimpiar, ladoLimpiar))
	b.estrecho = EsTactil() || ventana.Width < CorteAtajo
	b.verAtajo()
	b.registrarAtajo()
	b.colocarPanel()
}

func (b *buscadorBarra) colocarPanel() {
	x, ancho, ventana := b.ultimoX, b.ultimoAncho, b.ultimaVentana
	alto := b.panel.MinSize().Height
	yPanel := AltoBarraSuite() + SeparacionPanel
	if ventana.Width > 0 && ventana.Width < Estrecho {
		yPanel = AltoBarraSuite()
	}
	tope := AltoMaximoPanelBarra
	if c := lienzoDe(b.campo); c != nil {
		_, util := c.InteractiveArea()
		if enHoja(ventana) {
			// `max-md:max-h-[calc(100dvh-8rem)]` de GlobalSearch.tsx.
			tope = max(120, util.Height-8*tema.Rem)
		}
		// El teclado puede dejar menos que el mínimo habitual, incluso en apaisado.
		tope = min(tope, max(util.Height-yPanel-tema.Espacio(2), 0))
	}
	if alto > tope {
		alto = tope
	}
	if ventana.Width > 0 && ventana.Width < Estrecho {
		// En el teléfono, a todo el ancho bajo la barra (como la web, `max-md:inset-x-0
		// top-14`): colgado del campo medía lo que él y los títulos no se leían.
		b.panel.aSangre = true
		b.panel.Move(fyne.NewPos(0, yPanel))
		b.panel.Resize(fyne.NewSize(ventana.Width, alto))
		return
	}
	b.panel.aSangre = false
	b.panel.Move(fyne.NewPos(x, yPanel))
	b.panel.Resize(fyne.NewSize(max(ancho, 0), alto))
}

// verAtajo enseña la pista solo en reposo, vacío y con sitio, y el aspa de vaciado
// siempre que haya texto escrito en el campo (`type="search"`).
func (b *buscadorBarra) verAtajo() {
	conTexto := b.campo.Texto() != ""
	mostrarLimpiar := conTexto && b.ultimoAncho >= 2*LadoLimpiarBuscador
	esconder(b.atajo, b.estrecho || b.campo.enfocado || conTexto)
	esconder(b.limpiar, !mostrarLimpiar)
	margenDer := float32(0)
	if mostrarLimpiar {
		// De donde empieza el aspa al borde del campo: con el dedo va pegada y sin margen.
		margenDer = b.ultimoX + b.ultimoAncho - b.limpiar.Position().X
	}
	if b.campo.MargenDerecho != margenDer {
		b.campo.MargenDerecho = margenDer
		b.campo.Refresh()
	}
}

// parar cancela la búsqueda que estuviera esperando su turno.
//
// No es cosmética: entre la última tecla y la petición hay 250 ms, y ese
// temporizador dispara en SU PROPIA gorutina. Si la ventana se cierra por medio, lo
// que despierta después repinta un panel que ya no existe. En los guardianes se nota
// más todavía —el `fyne.Do` del driver de pruebas NO marshalla nada, así que la
// gorutina del reloj conforma texto a la vez que el test siguiente y el conformador
// revienta—, y es como se encontró.
func (b *buscadorBarra) parar() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cancelarBusqueda()
}

// Con mu tomado. También invalida una consulta anterior con el mismo texto.
func (b *buscadorBarra) cancelarBusqueda() {
	if b.cancelar != nil {
		b.cancelar()
		b.cancelar = nil
	}
	if b.espera != nil {
		b.espera.Stop()
		b.espera = nil
	}
}

// registrarAtajo engancha ⌘K / Ctrl+K al lienzo, UNA vez, en cuanto hay lienzo.
//
// En la web lo escucha `document`; aquí el equivalente es el lienzo de la ventana, al
// que solo se llega cuando el widget ya está montado — de ahí que se intente en cada
// colocación y se quede con la primera que encuentra algo. Es también cuando la paleta
// sabe sobre qué ventana abrirse.
func (b *buscadorBarra) registrarAtajo() {
	c := lienzoDe(b.campo)
	if c == nil {
		return
	}
	b.atajoUna.Do(func() {
		if b.paleta != nil {
			b.paleta.EnLienzo(c)
		}
		c.AddShortcut(&desktop.CustomShortcut{
			KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault,
		}, func(fyne.Shortcut) { b.pulsarAtajo(c) })
	})
}

// pulsarAtajo es lo que hace ⌘K: lo de la app que se lo quedó o, si no, abrir la paleta
// de la suite (y cerrarla si ya lo está). Con otro diálogo encima, ⌘K es de ese diálogo:
// abrir otra capa encima lo taparía. Ya no enfoca este campo, como en la web: el
// buscador de la barra sigue ahí para buscar con el ratón, y su tecla es decoración.
func (b *buscadorBarra) pulsarAtajo(c fyne.Canvas) {
	if b.alAtajoSi != nil && b.alAtajoSi() {
		return
	}
	if b.paleta == nil {
		enfocar(c, b.campo)
		return
	}
	b.paleta.EnLienzo(c)
	if !b.paleta.Abierta() && c != nil && c.Overlays().Top() != nil {
		return
	}
	b.paleta.Alternar()
}

// buscarParaPaleta es la pregunta de la paleta al Hub: la misma que la de este campo,
// con su tope y su sesión. Sin nadie dentro no se pregunta.
func (b *buscadorBarra) buscarParaPaleta(ctx context.Context, q string) ([]api.HubHit, error) {
	if b.s != nil && !b.s.Estado().Dentro() {
		return nil, nil
	}
	res, err := b.hub.Search(ctx, q, MaxResultadosBarra)
	return res.Hits, err
}

func (b *buscadorBarra) alEnfocar(enfocado bool) {
	b.verAtajo()
	if !enfocado {
		b.cerrar()
	}
	if b.alCambiarFoco != nil {
		b.alCambiarFoco()
	}
}

// alEscribir es el efecto de la web: por debajo de dos letras no se busca y el panel
// se cierra; por encima, se espera 250 ms desde la última tecla.
func (b *buscadorBarra) alEscribir(texto string) {
	b.verAtajo()
	b.mu.Lock()
	b.termino = texto
	b.preparar(EsperaBuscador)
	b.mu.Unlock()
	b.pintar()
}

// preparar se llama con mu tomado, también al reintentar.
func (b *buscadorBarra) preparar(espera time.Duration) {
	b.cancelarBusqueda()
	b.estado, b.hits, b.fallidos, b.activa = enReposo, nil, nil, -1
	q := strings.TrimSpace(b.termino)
	if len([]rune(q)) < MinimoBuscador {
		return
	}
	b.estado = cargando
	ctx, cancelar := context.WithCancel(context.Background())
	b.cancelar = cancelar
	b.espera = time.AfterFunc(espera, func() {
		defer cancelar()
		b.buscar(ctx, q)
	})
}

// buscar pregunta al Hub. Sin Hub no hay búsqueda posible y se dice: el panel enseña
// el fallo con su reintento, que es lo mismo que enseña la web cuando el Hub no
// contesta.
func (b *buscadorBarra) buscar(consulta context.Context, q string) {
	if consulta.Err() != nil {
		return
	}
	var cuenta estadoSesion
	if b.s != nil {
		cuenta = b.s.Estado()
		if !cuenta.Dentro() {
			return
		}
	}
	if b.hub == nil {
		b.mu.Lock()
		if consulta.Err() != nil || strings.TrimSpace(b.termino) != q {
			b.mu.Unlock()
			return
		}
		b.estado = fallo
		b.mu.Unlock()
		b.pintar()
		return
	}
	ctx, cancelar := context.WithTimeout(consulta, 20*time.Second)
	defer cancelar()
	res, err := b.hub.Search(ctx, q, MaxResultadosBarra)
	if b.s != nil {
		actual := b.s.Estado()
		if actual.Sujeto != cuenta.Sujeto || actual.GeneracionSesion != cuenta.GeneracionSesion {
			return
		}
	}

	b.mu.Lock()
	if consulta.Err() != nil || strings.TrimSpace(b.termino) != q { // ha seguido escribiendo: esta respuesta ya no vale
		b.mu.Unlock()
		return
	}
	// Agrupados por origen, que es el orden en que se VEN y por el que se mueven las
	// flechas (`ordenados` de GlobalSearch.tsx).
	b.hits, b.fallidos, b.activa = agruparPorOrigen(res.Hits), res.Fallidos(), 0
	b.estado = listo
	if err != nil {
		b.hits, b.fallidos, b.activa, b.estado = nil, nil, -1, fallo
	}
	b.mu.Unlock()
	b.pintar()
}

// alTeclear es la navegación del combobox. Devuelve true cuando se queda la tecla: el
// campo no la ve y el cursor no se mueve.
func (b *buscadorBarra) alTeclear(k *fyne.KeyEvent) bool {
	b.mu.Lock()
	abierto := b.panel.Visible() && b.estado != enReposo
	b.mu.Unlock()

	switch k.Name {
	case fyne.KeyEscape, mobile.KeyBack:
		if !abierto {
			return false
		}
		b.cerrar()
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		b.mu.Lock()
		i := b.activa
		var hit api.HubHit
		if abierto && b.estado == listo && i >= 0 && i < len(b.hits) {
			hit = b.hits[i]
		}
		b.mu.Unlock()
		if hit.URL == "" {
			return false
		}
		b.abrir(hit)
		return true
	case fyne.KeyDown, fyne.KeyUp:
		b.mu.Lock()
		n := len(b.hits)
		if !abierto || b.estado != listo || n == 0 {
			b.mu.Unlock()
			return false
		}
		paso := 1
		if k.Name == fyne.KeyUp {
			paso = -1
		}
		b.activa = (b.activa + paso + n) % n
		activa := b.activa
		b.mu.Unlock()
		b.panel.marcar(activa)
		return true
	default: // las demás son del editor: escribir, borrar, mover el cursor
		return false
	}
}

// abrir lanza el resultado EN EL SISTEMA: la aplicación de su producto por su esquema
// y, si no está instalada, su dirección web.
//
// Es la regla del encargo y de §13.6: un resultado de otra aplicación no se pinta
// dentro de esta. Y también vale para uno de la propia: en nativo cada producto es su
// binario, así que «abrir en Sytue Mail» es lo mismo se mire desde donde se mire.
//
// ponytail: un resultado de la aplicación en la que ya estás sale por el sistema y
// vuelve a entrar por el esquema, en vez de navegar aquí dentro. Se releva cuando las
// pantallas tengan rutas: hoy ninguna de las trece sabe «ve a este correo».
func (b *buscadorBarra) abrir(h api.HubHit) {
	b.cerrar()
	_ = api.AbrirURL(fyne.CurrentApp(), h.Source, h.URL)
}

func (b *buscadorBarra) cerrar() {
	b.mu.Lock()
	b.cancelarBusqueda()
	b.estado, b.hits, b.fallidos, b.activa = enReposo, nil, nil, -1
	b.mu.Unlock()
	b.pintar()
}

// pintar rehace el panel con el estado de ahora. Va por `fyne.Do` porque lo llama
// también el temporizador de la búsqueda, que corre en otra gorutina.
func (b *buscadorBarra) pintar() {
	fyne.Do(func() {
		b.mu.Lock()
		estado, hits, fallidos, activa, termino := b.estado, b.hits, b.fallidos, b.activa, strings.TrimSpace(b.termino)
		b.mu.Unlock()

		switch estado {
		case enReposo:
			b.panel.Poner(nil)
			b.panel.Hide()
			return
		case cargando:
			b.panel.Poner(esqueletosDeLista(3))
		case fallo:
			b.panel.Poner([]fyne.CanvasObject{b.vacio(
				b.t.T("search.failed", nil), b.t.T("error.connection", nil), true,
			)})
		case listo:
			b.panel.Poner(b.filas(hits, fallidos, activa, termino))
		}
		b.panel.Show()
		b.colocarPanel()
		b.panel.Refresh()
	})
}

// filas son los resultados, o el estado vacío si no hay ninguno.
func (b *buscadorBarra) filas(hits []api.HubHit, fallidos []string, activa int, termino string) []fyne.CanvasObject {
	if len(hits) == 0 {
		desc := b.t.T("search.emptyDescription", nil)
		if len(fallidos) > 0 {
			desc = b.t.T("search.partial", i18n.Vars{"sources": nombresDeOrigenes(fallidos)})
		}
		return []fyne.CanvasObject{b.vacio(
			b.t.T("search.emptyTitle", i18n.Vars{"query": termino}), desc, false,
		)}
	}
	out := make([]fyne.CanvasObject, 0, len(hits)+1)
	if len(fallidos) > 0 {
		// El aviso de los orígenes caídos, `px-3 py-2 text-xs` sobre el panel: sin
		// él, «no hay resultados» afirma algo falso cuando el único origen que los
		// tenía no contestó.
		out = append(out, NuevoParrafo(
			b.t.T("search.partial", i18n.Vars{"sources": nombresDeOrigenes(fallidos)}),
			tema.TextoXS, Normal, "text-muted",
			tema.De(fyne.CurrentApp().Settings().ThemeVariant()),
		))
	}
	for i, h := range hits {
		hit := h
		// Un grupo por producto, con su cabecera: la marca de 15 y el nombre en
		// versalitas. El color del producto va SOLO en la tesela.
		if i == 0 || hits[i-1].Source != hit.Source {
			out = append(out, nuevaCabeceraGrupo(hit.Source, i == 0))
		}
		f := nuevaFilaResultado(hit.Title, DetalleHit(b.t.Locale(), hit), func() { b.abrir(hit) })
		f.marcada = i == activa
		out = append(out, f)
	}
	return out
}

// agruparPorOrigen es `groupBySource(...).flatMap(g => g.items)`: los resultados juntos
// por producto, en el orden en que aparece cada producto por primera vez.
func agruparPorOrigen(hits []api.HubHit) []api.HubHit {
	var orden []string
	grupos := map[string][]api.HubHit{}
	for _, h := range hits {
		if _, ya := grupos[h.Source]; !ya {
			orden = append(orden, h.Source)
		}
		grupos[h.Source] = append(grupos[h.Source], h)
	}
	out := make([]api.HubHit, 0, len(hits))
	for _, o := range orden {
		out = append(out, grupos[o]...)
	}
	return out
}

// Medidas de un grupo de resultados de GlobalSearch.tsx.
var (
	margenXResultado = tema.Espacio(2.5) // px-2.5 de la cabecera y de la fila
	margenYResultado = tema.Espacio(1.5) // py-1.5 de la fila
	arribaGrupo      = tema.Espacio(2.5) // pt-2.5 de la cabecera…
	arribaPrimero    = tema.Espacio(1.5) // …y first:pt-1.5
	abajoGrupo       = tema.Espacio(1)   // pb-1
	huecoGrupo       = tema.Espacio(1.5) // gap-1.5 entre la marca y el nombre
)

// LadoMarcaGrupo es el `<ProductIcon size={15}>` de la cabecera de grupo.
const LadoMarcaGrupo float32 = 15

// cabeceraGrupo es el `<li role="presentation">` de un grupo: la marca del producto y su
// nombre corto en `sytue-overline`. Un origen sin marca (hosts legados) enseña su clave.
type cabeceraGrupo struct {
	widget.BaseWidget
	origen  string
	primero bool
}

func nuevaCabeceraGrupo(origen string, primero bool) *cabeceraGrupo {
	c := &cabeceraGrupo{origen: origen, primero: primero}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cabeceraGrupo) arriba() float32 {
	if c.primero {
		return arribaPrimero
	}
	return arribaGrupo
}

func (c *cabeceraGrupo) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	return fyne.NewSize(0, c.arriba()+max(LadoMarcaGrupo, tema.TextoXS.Linea)+abajoGrupo)
}

func (c *cabeceraGrupo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &cabeceraGrupoRenderer{
		c:      c,
		nombre: NuevoVersal(nombreDeOrigen(c.origen), tema.TextoXS, SemiNegrita, tema.Color("text-muted", v)),
	}
	if p, ok := iconos.ProductoDe(c.origen); ok {
		r.marca = iconos.Marca(p, LadoMarcaGrupo, v)
		r.objetos = append(r.objetos, r.marca.Objeto())
	}
	r.objetos = append(r.objetos, r.nombre.Objetos()...)
	return r
}

type cabeceraGrupoRenderer struct {
	c       *cabeceraGrupo
	marca   *iconos.Dibujo
	nombre  *Versal
	objetos []fyne.CanvasObject
}

func (r *cabeceraGrupoRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *cabeceraGrupoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraGrupoRenderer) Destroy()                     {}

func (r *cabeceraGrupoRenderer) Layout(fyne.Size) {
	fila := max(LadoMarcaGrupo, tema.TextoXS.Linea)
	y, x := r.c.arriba(), margenXResultado
	if r.marca != nil {
		r.marca.Colocar(x, y+(fila-LadoMarcaGrupo)/2, LadoMarcaGrupo)
		x += LadoMarcaGrupo + huecoGrupo
	}
	r.nombre.Colocar(x, y+(fila-tema.TextoXS.Linea)/2)
}

func (r *cabeceraGrupoRenderer) Refresh() {
	r.nombre.Pintar(tema.Color("text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
}

// filaResultado es el `<a>` de un resultado: `rounded-md px-2.5 py-1.5`, el título en
// `text-base font-medium` y el fragmento en `text-sm` apagado, los dos en una línea.
// El marcado va en `bg-menu-selected` —el foco se queda en el campo, así que es un estado
// propio y no un foco— y el puntero encima, en `bg-menu-hover`.
type filaResultado struct {
	pulsable
	titulo, fragmento string
	marcada           bool
}

func nuevaFilaResultado(titulo, fragmento string, alPulsar func()) *filaResultado {
	f := &filaResultado{titulo: titulo, fragmento: fragmento}
	// El nombre es lo que se ve, título Y detalle, como el texto del `<a>` de la web: con
	// el título solo, dos «Informe» de Drive (un PDF y una hoja) se oían iguales.
	f.Nombre, f.AlPulsar = nombreConDetalle(titulo, fragmento), alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// MedidaFilaResultado es el alto de la fila, con fragmento o sin él. En táctil respeta
// los 44 px mínimos de control de navegación.
func MedidaFilaResultado(conFragmento bool) float32 {
	alto := 2*margenYResultado + tema.TextoBase.Linea
	if conFragmento {
		alto += tema.TextoSM.Linea
	}
	return SueloTactil(alto)
}

func (f *filaResultado) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(0, MedidaFilaResultado(f.fragmento != ""))
}

func (f *filaResultado) fondo(v tema.Variante) color.NRGBA {
	switch {
	case f.pulsado:
		return tema.Color("menu-selected", v)
	case f.marcada:
		return tema.Color("menu-selected", v)
	case f.encima:
		return tema.Color("menu-hover", v)
	}
	return color.NRGBA{}
}

func (f *filaResultado) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaResultadoRenderer{
		f:         f,
		caja:      NuevaCaja(f.fondo(v), color.NRGBA{}, tema.RadioMD),
		titulo:    Texto(f.titulo, tema.TextoBase, Medio, tema.Color("text", v)),
		fragmento: Texto(f.fragmento, tema.TextoSM, Normal, tema.Color("text-muted", v)),
	}
	r.objetos = append(r.caja.Objetos(), r.titulo, r.fragmento)
	return r
}

type filaResultadoRenderer struct {
	f                 *filaResultado
	caja              *Caja
	titulo, fragmento *canvas.Text
	objetos           []fyne.CanvasObject
}

func (r *filaResultadoRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *filaResultadoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaResultadoRenderer) Destroy()                     {}

func (r *filaResultadoRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	ancho := max(t.Width-2*margenXResultado, 0)
	bloque := tema.TextoBase.Linea
	if r.f.fragmento != "" {
		bloque += tema.TextoSM.Linea
	}
	y := max((t.Height-bloque)/2, margenYResultado)
	r.titulo.Text = recorta(r.f.titulo, tema.TextoBase, Medio, ancho)
	ColocarTexto(r.titulo, tema.TextoBase, margenXResultado, y)
	r.fragmento.Hidden = r.f.fragmento == ""
	r.fragmento.Text = recorta(r.f.fragmento, tema.TextoSM, Normal, ancho)
	ColocarTexto(r.fragmento, tema.TextoSM, margenXResultado, y+tema.TextoBase.Linea)
}

func (r *filaResultadoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.Pintar(r.f.fondo(v), color.NRGBA{})
	r.titulo.Color, r.fragmento.Color = tema.Color("text", v), tema.Color("text-muted", v)
	r.Layout(r.f.Size())
	r.titulo.Refresh()
	r.fragmento.Refresh()
}

// vacio es el `EmptyState` del panel, con su reintento cuando ha fallado.
func (b *buscadorBarra) vacio(titulo, descripcion string, conReintento bool) fyne.CanvasObject {
	v := NuevoVacio(titulo, descripcion)
	if conReintento {
		v.Accion = NuevoBoton(b.t.T("action.retry", nil), b.reintentar).Con(Secundario, TallaSM)
	}
	return v
}

// reintentar arranca otra consulta por acción del usuario. La que mostró
// el error ya ha terminado y su contexto se ha cancelado.
func (b *buscadorBarra) reintentar() {
	b.mu.Lock()
	if b.estado != fallo {
		b.mu.Unlock()
		return
	}
	b.preparar(0)
	b.mu.Unlock()
	b.pintar()
}

// nombreDeOrigen es la marca del producto que manda ese resultado, con el nombre
// corto: «Mail», no `mail`. Un origen que no conocemos se enseña con su clave, que es
// lo que hace la web (`appForKey(f.source)?.name ?? f.source`).
func nombreDeOrigen(clave string) string {
	if p, ok := iconos.ProductoDe(clave); ok {
		return p.NombreCorto()
	}
	return clave
}

// DetalleHit es la segunda línea de un resultado del Hub —búsqueda, «Reciente», actividad—:
// el tamaño de un fichero en el idioma de la app, o el fragmento. El Hub escribe el tamaño
// siempre igual en el fragmento («11.7 KiB»), que salía en inglés y con otras unidades que
// el resto de la suite. Nadie lee `Snippet` de un HubHit sin pasar por aquí: lo vigila
// `TestLosTamanosSeEscribenConFormatBytes`.
func DetalleHit(l i18n.Locale, h api.HubHit) string {
	if h.SizeBytes != nil {
		return i18n.FormatBytes(l, float64(*h.SizeBytes))
	}
	return h.Snippet
}

// nombresDeOrigenes es la lista de los que no han contestado, para decirlo.
func nombresDeOrigenes(claves []string) string {
	var out strings.Builder
	for i, c := range claves {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(nombreDeOrigen(c))
	}
	return out.String()
}

// esqueletosDeLista son las tres filas grises de la carga, que es lo que enseña la web
// mientras pide (`Skeleton width="65%"` y `"90%"`).
func esqueletosDeLista(n int) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, n)
	for range n {
		out = append(out, NuevoEsqueleto(0, AltoEsqueleto))
	}
	return out
}

// ---- el panel ----

// panelBarra es la caja flotante de la barra: el `rounded-lg border bg-menu-surface
// shadow-[var(--shadow-md)]` con su `p-1`, apilando lo que le den.
type panelBarra struct {
	widget.BaseWidget
	hijos []fyne.CanvasObject
	r     *panelBarraRenderer
	// aSangre es el teléfono: a todo el ancho bajo la barra, sin cantos.
	aSangre bool
}

var _ fyne.Widget = (*panelBarra)(nil)

func nuevoPanelBarra() *panelBarra {
	p := &panelBarra{}
	p.ExtendBaseWidget(p)
	return p
}

// marcar conserva las filas y el desplazamiento al navegar. Las cabeceras
// y los avisos no forman parte del índice de resultados.
func (p *panelBarra) marcar(activa int) {
	i := 0
	for _, h := range p.hijos {
		f, ok := h.(*filaResultado)
		if !ok {
			continue
		}
		marcada := i == activa
		if f.marcada != marcada {
			f.marcada = marcada
			f.Refresh()
		}
		if marcada && p.r != nil && p.r.conScroll {
			revelarFila(p.r.desplaza, f)
		}
		i++
	}
}

// Poner cambia el contenido del panel.
func (p *panelBarra) Poner(hijos []fyne.CanvasObject) {
	p.hijos = hijos
	if r := p.r; r != nil {
		r.rehacer()
	}
}

// MinSize es el alto de lo que lleva dentro más el marco. El ancho lo pone quien lo
// coloca (es `left-0 right-0` del campo).
func (p *panelBarra) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	var alto float32
	for _, h := range p.hijos {
		alto += h.MinSize().Height
	}
	return fyne.NewSize(0, alto+2*(MargenPanel+tema.Borde))
}

func (p *panelBarra) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-card")
	r := &panelBarraRenderer{
		p:      p,
		sombra: NuevaSombra(tema.SombraMD, radio),
		caja:   NuevaCaja(tema.Color("menu-surface", v), tema.Color("border", v), radio),
	}
	p.r = r
	r.rehacer()
	r.Refresh()
	return r
}

type panelBarraRenderer struct {
	p         *panelBarra
	sombra    *Sombra
	caja      *Caja
	desplaza  *container.Scroll
	conScroll bool
	objetos   []fyne.CanvasObject
}

// IsClip recorta lo que se salga: el panel es una caja con esquinas y lo de dentro no
// puede pintarse fuera de ellas.
func (r *panelBarraRenderer) IsClip() {}

func (r *panelBarraRenderer) rehacer() {
	if r.desplaza != nil {
		r.desplaza.Content = container.New(Columna{}, r.p.hijos...)
		r.desplaza.Offset = fyne.Position{}
		r.desplaza.Refresh()
	}
	r.sincronizarObjetos(r.p.Size())
}

func (r *panelBarraRenderer) sincronizarObjetos(t fyne.Size) bool {
	conScroll := t.Height > 0 && t.Height+0.5 < r.p.MinSize().Height && len(r.p.hijos) > 0
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.caja.Objetos()...)
	if conScroll {
		if r.desplaza == nil {
			r.desplaza = container.NewVScroll(container.New(Columna{}, r.p.hijos...))
		}
		r.objetos = append(r.objetos, r.desplaza)
		return true
	}
	r.objetos = append(r.objetos, r.p.hijos...)
	return false
}

func (r *panelBarraRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *panelBarraRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *panelBarraRenderer) Destroy()                     {}

func (r *panelBarraRenderer) Layout(t fyne.Size) {
	// Escondido no se ve, y su sombra es un `md` del ancho de la barra: ~4,5 ms al
	// arrancar y en cada redimensión de TODAS las apps (medido el 2026-11-24). Al
	// enseñarlo, Show pasa por Refresh, que vuelve aquí ya visible.
	if r.p.Visible() {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	}
	// A sangre (teléfono): sin cantos ni bordes laterales (`max-md:rounded-none max-md:border-x-0`).
	if r.p.aSangre {
		r.caja.CambiarRadio(0)
		MoverCaja(r.caja, fyne.NewPos(-tema.Borde, 0), fyne.NewSize(t.Width+2*tema.Borde, t.Height))
	} else {
		r.caja.CambiarRadio(tema.Forma("radius-card"))
		MoverCaja(r.caja, fyne.NewPos(0, 0), t)
	}
	dentro := MargenPanel + tema.Borde
	r.conScroll = r.sincronizarObjetos(t)
	if r.conScroll {
		r.desplaza.Move(fyne.NewPos(dentro, dentro))
		r.desplaza.Resize(fyne.NewSize(max(t.Width-2*dentro, 0), max(t.Height-2*dentro, 0)))
		return
	}
	y := dentro
	for _, h := range r.p.hijos {
		alto := h.MinSize().Height
		h.Move(fyne.NewPos(dentro, y))
		h.Resize(fyne.NewSize(max(t.Width-2*dentro, 0), alto))
		y += alto
	}
}

func (r *panelBarraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.Pintar(tema.Color("menu-surface", v), tema.Color("border", v))
	r.Layout(r.p.Size())
	for _, h := range r.p.hijos {
		h.Refresh()
	}
}

// tokenDentroDelCampo es el relleno del buscador, que es lo que se ve detrás de la
// tecla del atajo (la `Kbd` del cromo no lleva fondo): la superficie, como pinta la web
// (ver colorCampoCromo).
//
// Tiene que ser OPACO porque `ui.Caja` pinta el borde como un rectángulo RELLENO con la
// caja encima: con un relleno transparente el borde se vería ENTERO y la tecla saldría
// maciza.
const tokenDentroDelCampo = "surface"

// nuevaPistaAtajo es el `<Kbd tone="chrome">⌘K</Kbd>` del borde derecho del campo,
// que se ve mientras el campo está en reposo y vacío.
//
// Es decorativa —`aria-hidden`— porque el atajo de verdad lo escucha el lienzo; está
// por lo mismo que en Spotlight: quien lo ve una vez ya no lo busca en ningún manual.
func nuevaPistaAtajo(texto string) *Tecla {
	t := TeclaCromo(texto)
	t.Fondo = tokenDentroDelCampo
	return t
}
