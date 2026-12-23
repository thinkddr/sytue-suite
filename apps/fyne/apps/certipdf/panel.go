// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
El PANEL LATERAL de CertiPDF (`PanelLateral` de `pdf/Paneles.tsx`): una columna de
`w-72` con su tira de pestañas y, debajo, el panel abierto.

# Qué paneles hay y cuáles NO, dicho aquí para que nadie los dé por hechos

La web tiene diez. Los que no están tampoco tienen pestaña: una pestaña que abre un
panel vacío es fingir cobertura, y un panel a medias que escribe en el documento es
peor, porque un PDF firmado no se reescribe dos veces. Ver [panelPortado].
*/

// PanelActivo es uno de los diez paneles de `PanelActivo` en `Paneles.tsx`.
type PanelActivo uint8

// Todos, en el orden de la tira de la web.
const (
	PanelPaginas PanelActivo = iota
	PanelIndice
	PanelAdjuntos
	PanelComentarios
	PanelCampos
	PanelFirmas
	PanelEditar
	PanelAccesibilidad
	PanelRepaso
	PanelImprenta
	PanelBuscar
	PanelAsistente
)

// panelPortado son los paneles que este paquete sabe pintar. La tira enseña SOLO
// estos: los demás no aparecen hasta que existan.
//
// Están los diez; el guardián `TestLaTiraDelPanelEsLaDeLaWeb` obliga a que un panel
// que se quite vuelva a su lista de pendientes.
var panelPortado = map[PanelActivo]bool{
	PanelPaginas: true, PanelIndice: true, PanelAdjuntos: true, PanelComentarios: true, PanelCampos: true,
	PanelFirmas: true, PanelEditar: true, PanelAccesibilidad: true, PanelRepaso: true, PanelImprenta: true, PanelBuscar: true, PanelAsistente: true,
}

// pestanaDelPanel es una fila de `pestanas` en `PanelLateral`.
type pestanaDelPanel struct {
	id    PanelActivo
	clave string
	n     int
}

// tiraDelPanel es `pestanas` de la web, con las DIEZ filas y su misma regla: el índice
// y los adjuntos están siempre, porque ahí es donde se CREAN, y el PDF al que se le
// quiere poner un fichero es justo el que todavía no lleva ninguno.
func tiraDelPanel(c *Contenido) []pestanaDelPanel {
	// En una cartera PDF los adjuntos son el documento: se llaman como ella.
	adjuntos := "pdf.panel.attachments"
	if c.Portfolio != nil {
		adjuntos = "pdf.panel.portfolio"
	}
	return []pestanaDelPanel{
		{PanelPaginas, "pdf.panel.pages", c.Total},
		{PanelIndice, "pdf.panel.outline", len(c.Indice)},
		{PanelAdjuntos, adjuntos, len(c.Adjuntos) + len(c.Multimedia)},
		{PanelComentarios, "pdf.panel.comments", cuantosComentarios(c.Anotaciones)},
		{PanelCampos, "pdf.panel.fields", len(c.Campos)},
		{PanelFirmas, "pdf.panel.signatures", len(c.Firmas)},
		{PanelEditar, "pdf.panel.edit", 0},
		{PanelAccesibilidad, "accessibility.title", 0},
		{PanelBuscar, "pdf.panel.search", 0},
		{PanelAsistente, "pdf.ai.tab", 0},
	}
}

// Las medidas de `PanelLateral`, con raíz de 16 px.
var (
	// AnchoPanel es `w-72`: 288 px con la raíz de 16 de la suite.
	AnchoPanel = tema.Espacio(72)
	// rellenoPanel es el `p-2` del cuerpo.
	rellenoPanel = tema.Espacio(2)
	// pestanaPX y pestanaPY son el `px-2.5 py-2` de cada pestaña.
	pestanaPX = tema.Espacio(2.5)
	pestanaPY = tema.Espacio(2)
	// subrayadoPestana es su `border-b-2`, transparente en las que no están abiertas.
	subrayadoPestana float32 = 2
)

// AltoPestanaPanel es lo que ocupa la tira: `py-2` sobre la caja de línea de `text-2xs`
// y el subrayado, más el `border-b` de la tira: 35 px a rem16.
func AltoPestanaPanel() float32 {
	return tema.Texto2XS.Linea + 2*pestanaPY + subrayadoPestana + tema.Borde
}

// PanelLateral es la columna entera.
type PanelLateral struct {
	t  func(clave string, vars i18n.Vars) string
	c  *Contenido
	on PanelActivo
	// AlIrA lleva a una página (1-based). Lo pone la pantalla; puede ser nil.
	AlIrA func(n int)
	// PaginaActual es la que se está mirando: la miniatura que va marcada.
	PaginaActual int
	// Imagen es el dibujo de una página si ya llegó; lo que pintan las miniaturas.
	Imagen func(n int) image.Image

	miniaturas map[int]*filaMiniatura
	// desplazador es el que mueve el cuerpo del panel: el que acompaña a la página que
	// se lee para que su miniatura no se quede fuera de la vista.
	desplazador *container.Scroll
	// tiraDe es la de las pestañas, que se desliza porque no caben todas, y activa, la abierta.
	tiraDe *ui.DesplazaLado
	activa *pestanaPanel
	// pant es la pantalla, que es quien habla con el motor. Nil en las pruebas del
	// panel suelto: entonces sus acciones no hacen nada.
	pant *Pantalla
	// El estado de cada panel que lo tiene: sobrevive a cambiar de pestaña y a volver a
	// leer el documento tras un cambio, como el componente montado de la web.
	buscarP      *panelBuscar
	comentariosP *panelComentarios
	indiceP      *panelIndice
	titulosP     *indiceDeTitulos
	destinosP    *panelDestinos
	articulosP   *panelArticulos
	camposP      *panelCampos
	// rell es lo escrito en el formulario de rellDe y sin guardar.
	rell       *relleno
	rellDe     *Contenido
	editarP    *panelEditar
	accesibleP *panelAccesible
	repasoP    *panelRepaso
	imprentaP  *panelImprenta
	asistenteP *panelAsistente
	firmasP    *panelFirmas
	// bajando es el adjunto que se está guardando, abriendo el que se está abriendo y
	// errorAdjunto, el fallo del último.
	bajando, abriendo, errorAdjunto string

	raiz *fyne.Container
}

// PonerContenido cambia el documento sin cerrar el panel que se estaba mirando: tras
// aplicar un cambio, la web vuelve a leer y el panel sigue donde estaba.
func (p *PanelLateral) PonerContenido(c *Contenido) {
	p.c = c
	// El veredicto de una firma es de unos bytes concretos: si el documento cambió, el
	// informe ya no vale.
	if p.firmasP != nil {
		p.firmasP.olvidar()
	}
	if p.comentariosP != nil {
		p.comentariosP.respondiendo, p.comentariosP.replica = -1, nil
	}
	p.rehacerConservando()
	p.accesibleP.alCambiarDocumento()
	p.repasoP.alCambiarDocumento()
}

// Recomponer vuelve a pintar el panel abierto, con su estado.
func (p *PanelLateral) Recomponer() { p.rehacerConservando() }

// rehacerConservando rehace el panel abierto sin perder por dónde iba su desplazamiento:
// en la web el componente sigue montado al volver a leer el documento y la tira no
// salta al principio. Después sigue a la página que se lee, por si el cambio la movió.
func (p *PanelLateral) rehacerConservando() {
	if p.raiz == nil {
		return
	}
	var antes fyne.Position
	if p.desplazador != nil {
		antes = p.desplazador.Offset
	}
	p.raiz.Objects = p.componer()
	p.raiz.Refresh()
	if antes.Y > 0 {
		p.desplazador.ScrollToOffset(antes)
	}
	p.verPestana()
	p.seguirMiniaturaActual()
	p.accesibleP.trasComponer()
	p.repasoP.trasComponer()
	p.imprentaP.trasComponer()
}

// verPestana trae a la vista la del panel abierto: la tira se monta de nuevo por el principio.
func (p *PanelLateral) verPestana() {
	if p.activa != nil && p.tiraDe.Size().Width > 0 {
		p.tiraDe.Mostrar(p.activa.Position().X-ui.AnchoDifuminado, p.activa.Size().Width+2*ui.AnchoDifuminado)
	}
}

// trabajando es que hay una operación en vuelo: los botones que escriben se apagan.
func (p *PanelLateral) trabajando() bool { return p.pant != nil && p.pant.Trabajando }

// sinCapaDeTexto es que el documento no tiene ni una letra: un escaneo. Se sabe sin
// pedir nada más, porque el extracto de las páginas leídas —la primera siempre— viene
// vacío. Las que el motor no llegó a leer no cuentan: sin leer no es sin texto.
func (p *PanelLateral) sinCapaDeTexto() bool {
	leidas := 0
	for _, pg := range p.c.Paginas {
		if pg.Extracto == nil {
			continue
		}
		if *pg.Extracto != "" {
			return false
		}
		leidas++
	}
	return leidas > 0
}

// NuevoPanelLateral monta el panel sobre lo que devolvió `op: contenido`. Abre en
// Páginas, como la web (`useState<PanelActivo>('miniaturas')`), salvo una cartera PDF,
// que se abre por sus ficheros: su página es solo la portada. Se monta al abrir el
// documento, no cada vez que se vuelve a leer tras un cambio (PonerContenido).
func NuevoPanelLateral(t func(clave string, vars i18n.Vars) string, c *Contenido) *PanelLateral {
	on := panelQuePide(c)
	if c != nil && c.Portfolio != nil && len(c.Adjuntos) > 0 {
		on = PanelAdjuntos
	}
	return &PanelLateral{t: t, c: c, on: on, PaginaActual: 1}
}

// RefrescarMiniatura repinta la miniatura de la página `n` cuando llega su dibujo.
func (p *PanelLateral) RefrescarMiniatura(n int) {
	if f := p.miniaturas[n]; f != nil {
		f.Refresh()
	}
}

// RefrescarActual marca la miniatura de la página que se está mirando.
func (p *PanelLateral) RefrescarActual() {
	if p.camposP != nil && p.on == PanelCampos {
		p.camposP.alCambiarPagina()
	}
	if p.editarP != nil && p.on == PanelEditar {
		p.editarP.alCambiarPagina()
	}
	for n, f := range p.miniaturas {
		if f.actual != (n == p.PaginaActual) {
			f.actual = n == p.PaginaActual
			f.Refresh()
		}
	}
	p.seguirMiniaturaActual()
}

// seguirMiniaturaActual desplaza la lista de Páginas lo justo para que se vea la
// miniatura de la página que se lee, como `scrollIntoView({ block: 'nearest' })` en la
// web: si ya se ve no se mueve, y si no, queda pegada al borde por el que asomaba. Sin
// esto, al leer un documento largo la miniatura marcada se quedaba fuera, cuando en
// Acrobat o Vista Previa la tira acompaña. El salto es seco, sin animación, que es lo
// que pide `prefers-reduced-motion` y lo que hace el visor al pasar de página.
func (p *PanelLateral) seguirMiniaturaActual() {
	s := p.desplazador
	if s == nil || p.on != PanelPaginas {
		return
	}
	f := p.miniaturas[p.PaginaActual]
	if f == nil || s.Size().Height <= 0 || f.Size().Height <= 0 {
		return // sin colocar todavía: no hay posición que perseguir
	}
	// La lista va dentro del `p-2` del cuerpo: la fila empieza un relleno más abajo.
	arriba := f.Position().Y + rellenoPanel
	abajo := arriba + f.Size().Height
	alto := s.Size().Height
	y := s.Offset.Y
	switch {
	case arriba < y:
		y = arriba
	case abajo > y+alto:
		y = min(arriba, abajo-alto)
	default:
		return
	}
	s.ScrollToOffset(fyne.NewPos(s.Offset.X, max(y, 0)))
}

// Abierto es el panel que se ve.
func (p *PanelLateral) Abierto() PanelActivo { return p.on }

// Abrir cambia de panel. Uno que no está portado se ignora: no hay pestaña que lo pida.
func (p *PanelLateral) Abrir(a PanelActivo) {
	if !panelPortado[a] {
		return
	}
	if p.on == PanelRepaso && a != PanelRepaso {
		p.repasoP.guardar(nil)
	}
	p.on = a
	if a != PanelBuscar && p.pant != nil {
		p.pant.quitarHallazgos()
	}
	if a != PanelImprenta && p.pant != nil && p.pant.tintas() != nil {
		p.pant.dejarTintas()
		p.pant.Recomponer()
	}
	if p.pant != nil && (p.accesibleP != nil || p.imprentaP != nil) {
		p.pant.refrescarEtiquetas()
	}
	if p.raiz != nil {
		p.raiz.Objects = p.componer()
		p.raiz.Refresh()
		p.verPestana()
		// Volver a Páginas monta la lista de nuevo, arriba del todo: como el
		// `useEffect` de `Miniaturas` al montarse, se lleva a la vista la de la página
		// que se lee.
		p.seguirMiniaturaActual()
		p.repasoP.trasComponer()
	}
}

// Objeto es la columna: la tira arriba y el panel, que se desplaza, debajo.
func (p *PanelLateral) Objeto() fyne.CanvasObject {
	if p.raiz == nil {
		p.raiz = container.New(ui.Pila{Elastico: 1})
		p.raiz.Objects = p.componer()
	}
	// El panel se superpone al PDF en estrecho: sus opciones conservan un papel
	// opaco también en traslúcido. El borde va por dentro del ancho del panel.
	return container.New(bordeDerecho{}, ui.NuevoLiso(fondoPanel), filetePanel(), p.raiz)
}

// tira es la del documento, con «Repaso» e «Imprenta» solo si se han pedido: la mayoría de los
// documentos ni tienen nada que repasar ni van a una imprenta.
func (p *PanelLateral) tira() []pestanaDelPanel {
	t := tiraDelPanel(p.c)
	i := slices.IndexFunc(t, func(x pestanaDelPanel) bool { return x.id == PanelBuscar })
	if p.imprentaP != nil {
		t = slices.Insert(t, i, pestanaDelPanel{PanelImprenta, "pdf.press", 0})
	}
	if p.repasoP != nil {
		t = slices.Insert(t, i, pestanaDelPanel{PanelRepaso, "pdf.ocr.review.tab", 0})
	}
	return t
}

func (p *PanelLateral) componer() []fyne.CanvasObject {
	pestanas := make([]fyne.CanvasObject, 0, len(panelPortado))
	for _, x := range p.tira() {
		if !panelPortado[x.id] {
			continue
		}
		id := x.id
		pestana := nuevaPestanaPanel(p.t(x.clave, nil), x.n, id == p.on, func() { p.Abrir(id) })
		if id == p.on {
			p.activa = pestana
		}
		pestanas = append(pestanas, pestana)
	}
	// SE DESLIZA, no se reparte: los diez rótulos no caben en los 252 del panel y
	// cortarlos deja rótulos ilegibles de cuatro letras. La web enmascara la tira con su
	// `border-b`, sobre el papel opaco del panel.
	deslizante, s := deslizableCon(container.New(ui.Fila{}, pestanas...))
	p.tiraDe = s
	tira := conMascara(container.New(conLineaAbajo{}, filetePanel(), deslizante), s, fondoPanel)
	cuerpo := container.New(ui.Margen{Izq: rellenoPanel, Arr: rellenoPanel, Der: rellenoPanel, Abj: rellenoPanel},
		p.panel())
	p.desplazador = container.NewVScroll(cuerpo)
	switch p.on {
	case PanelAccesibilidad:
		return []fyne.CanvasObject{tira, p.accesibleP.conPie(p.desplazador)}
	case PanelImprenta:
		return []fyne.CanvasObject{tira, p.imprentaP.conPie(p.desplazador)}
	default:
		return []fyne.CanvasObject{tira, p.desplazador}
	}
}

// anchoUtil es lo que le queda al contenido de un panel: la columna menos su borde y
// el `p-2` de los dos lados. 237.
func anchoUtil() float32 { return AnchoPanel - tema.Borde - 2*rellenoPanel }

func (p *PanelLateral) panel() fyne.CanvasObject {
	switch p.on {
	case PanelAdjuntos:
		return p.conMultimedia(p.adjuntos())
	case PanelFirmas:
		return p.firmas()
	case PanelPaginas:
		return p.paginas()
	case PanelComentarios:
		return p.comentarios()
	case PanelBuscar:
		return p.buscar()
	case PanelCampos:
		return p.campos()
	case PanelEditar:
		return p.editar()
	case PanelAccesibilidad:
		return p.accesible()
	case PanelRepaso:
		return p.repaso()
	case PanelImprenta:
		return p.imprenta()
	case PanelAsistente:
		return p.asistente()
	case PanelIndice:
	}
	return p.indice()
}

// ---- Índice ----

// sangriaIndice es el `paddingInlineStart` de la web: `0.5rem` más `0.75rem` por nivel,
// con el nivel topado en 6 para que un documento con cuarenta niveles no se salga.
func sangriaIndice(nivel int) float32 {
	return (0.5 + float32(min(max(nivel, 0), 6))*0.75) * tema.Rem
}

// indice es `Indice`: la lista en lectura con «Editar índice» o «Crear índice» debajo,
// o el borrador en edición (ver [panelIndice]).
func (p *PanelLateral) indice() fyne.CanvasObject {
	if p.indiceP != nil && p.indiceP.borrador != nil {
		return p.indiceP.edicion()
	}
	ancho := anchoUtil() - 2*tema.Espacio(1)
	var lista fyne.CanvasObject
	if len(p.c.Indice) == 0 {
		lista = parrafoVacio(p.t("pdf.outline.empty", nil), ancho)
	} else {
		filas := make([]fyne.CanvasObject, 0, len(p.c.Indice))
		for _, m := range p.c.Indice {
			f := nuevaFilaIndice(m, ancho, p.t("pdf.outline.noTarget", nil))
			if m.Pagina >= 0 {
				f.AlPulsar = func() { p.irAlMarcador(m) }
			}
			filas = append(filas, f)
		}
		lista = container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)
	}
	clave := "pdf.outline.edit"
	if len(p.c.Indice) == 0 {
		clave = "pdf.outline.create"
	}
	editar := botonPanel(p.t(clave, nil), tema.TextoXS, tema.Espacio(1.5), p.editarIndice)
	editar.Peso, editar.FondoEncima, editar.Ancho = ui.Medio, "bg-subtle", ancho
	if p.titulosP == nil {
		p.titulosP = &indiceDeTitulos{l: p}
	}
	partes := append([]fyne.CanvasObject{lista, container.New(ui.Margen{Arr: tema.Espacio(1)}, editar)}, p.titulosP.vista(ancho)...)
	partes = append(partes, p.destinos(ancho)...)
	partes = append(partes, p.articulos(ancho)...)
	return container.New(ui.Margen{Izq: tema.Espacio(1), Arr: tema.Espacio(1), Der: tema.Espacio(1), Abj: tema.Espacio(1)},
		container.New(ui.Columna{Hueco: tema.Espacio(1)}, partes...))
}

func (p *PanelLateral) irAlMarcador(m Marcador) {
	if p.AlIrA != nil {
		p.AlIrA(m.Pagina + 1)
	}
	if p.pant != nil && m.Altura != nil {
		p.pant.bajarEnLaPagina(m.Pagina+1, *m.Altura)
	}
}

// parrafoVacio es el `<p class="text-text-subtle p-2 text-xs">` de un panel sin nada.
func parrafoVacio(texto string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := tema.Espacio(2)
	return container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m},
		ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho-2*m))
}

// ---- Adjuntos ----

// adjuntos es `Adjuntos`: una ficha por fichero, `gap-1.5`, cada una con «Guardar» y
// «Quitar». En una cartera PDF van por carpetas, con las columnas de su autor
// (portfolio.go). «Adjuntar un fichero» va DEBAJO de la lista, como en la web.
func (p *PanelLateral) adjuntos() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	anadir := botonPanel(p.t("pdf.attachments.add", nil), tema.Texto2XS, tema.Espacio(1), p.adjuntar)
	anadir.Inerte = p.trabajando() || p.bajando != "" || p.abriendo != ""
	if len(p.c.Adjuntos) == 0 {
		m := tema.Espacio(3)
		partes := []fyne.CanvasObject{parrafoVacio(p.t("pdf.attachments.empty", nil), anchoUtil())}
		if p.errorAdjunto != "" {
			partes = append(partes, container.New(ui.Margen{Izq: m, Der: m, Abj: tema.Espacio(2)},
				ui.NuevoParrafo(p.errorAdjunto, tema.Texto2XS, ui.Normal, "danger-text", v).A(anchoUtil()-2*m)))
		}
		partes = append(partes, container.New(ui.Margen{Izq: m, Der: m}, container.New(alPrincipio{}, anadir)))
		return container.New(ui.Columna{}, partes...)
	}
	margen := ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)}
	nota := func(texto, token string) fyne.CanvasObject {
		return container.New(margen, ui.NuevoParrafo(texto, tema.Texto2XS, ui.Normal, token, v).A(anchoUtil()-2*tema.Espacio(1)))
	}
	var partes []fyne.CanvasObject
	if p.c.Portfolio != nil {
		partes = append(partes, nota(p.t("pdf.portfolio.note", nil), "text-subtle"))
	}
	if p.errorAdjunto != "" {
		partes = append(partes, nota(p.errorAdjunto, "danger-text"))
	}
	for _, g := range porCarpetas(p.c.Adjuntos, p.c.Portfolio) {
		var grupo []fyne.CanvasObject
		if g.carpeta != "" {
			titulo := strings.ReplaceAll(g.carpeta, "/", " › ")
			grupo = append(grupo, container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1), Arr: tema.Espacio(1)},
				rotuloRecortado(titulo, tema.Texto2XS, ui.Medio, "text-subtle", anchoUtil()-2*tema.Espacio(1))))
		}
		if len(g.adjuntos) == 0 {
			grupo = append(grupo, nota(p.t("pdf.portfolio.emptyFolder", nil), "text-subtle"))
		}
		for _, a := range g.adjuntos {
			grupo = append(grupo, p.fichaAdjunto(a))
		}
		partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, grupo...))
	}
	partes = append(partes, container.New(alPrincipio{}, anadir))
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, partes...)
}

// fichaAdjunto es el `<li>` de un fichero: nombre, si es el documento inicial de la
// cartera, descripción, tamaño, columnas y «Guardar»; si es un PDF, también «Abrir».
func (p *PanelLateral) fichaAdjunto(a Adjunto) fyne.CanvasObject {
	dentro := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
	lineas := []fyne.CanvasObject{rotuloRecortado(a.Nombre, tema.TextoXS, ui.Medio, "text", dentro)}
	if esInicial(a, p.c.Portfolio) {
		lineas = append(lineas, ui.NuevoRotulo(p.t("pdf.portfolio.initial", nil), tema.Texto2XS, ui.Medio, "primary-text"))
	}
	if a.Descripcion != "" {
		lineas = append(lineas, rotuloRecortado(a.Descripcion, tema.Texto2XS, ui.Normal, "text-subtle", dentro))
	}
	lineas = append(lineas, ui.NuevoRotulo(p.metaAdjunto(a), tema.Texto2XS, ui.Normal, "text-subtle"))
	for _, l := range lineasDeColumnas(a, p.c.Portfolio, p.idioma()) {
		lineas = append(lineas, rotuloRecortado(l, tema.Texto2XS, ui.Normal, "text-subtle", dentro))
	}
	ocupado := p.bajando != "" || p.abriendo != "" || p.trabajando()
	rotulo := "pdf.attachments.save"
	if p.bajando == idDeAdjunto(a) {
		rotulo = "pdf.attachments.saving"
	}
	guardar := botonPanel(p.t(rotulo, nil), tema.Texto2XS, tema.Espacio(1), func() { p.guardarAdjunto(a) })
	guardar.Inerte = ocupado
	botones := []fyne.CanvasObject{guardar}
	if esPDF(a) && p.pant != nil && p.pant.AlAbrirRuta != nil {
		rotulo = "pdf.attachments.open"
		if p.abriendo == idDeAdjunto(a) {
			rotulo = "pdf.working"
		}
		abrir := botonPanel(p.t(rotulo, nil), tema.Texto2XS, tema.Espacio(1), func() { p.abrirAdjunto(a) })
		abrir.Inerte = ocupado
		botones = append(botones, abrir)
	}
	quitar := botonPanel(p.t("pdf.attachments.remove", nil), tema.Texto2XS, tema.Espacio(1), func() { p.quitarAdjunto(a) })
	quitar.Tinta, quitar.Inerte = "danger-text", ocupado
	botones = append(botones, quitar)
	lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(1.5)},
		container.New(alPrincipio{}, container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, botones...))))
	return nuevoRecuadro(container.New(ui.Columna{}, lineas...))
}

// abrirAdjunto abre un PDF de dentro como la web: deja una copia en la carpeta «PDF» de
// Drive ([SubirYAbrir]), que es como se abre aquí lo que no está en Drive, y la abre en
// esta misma ventana ([Pantalla.AlAbrirRuta], como la copia que deja una operación).
func (p *PanelLateral) abrirAdjunto(a Adjunto) {
	pant := p.pant
	if pant == nil || pant.doc == nil || pant.AlAbrirRuta == nil {
		return
	}
	p.abriendo, p.errorAdjunto = idDeAdjunto(a), ""
	p.Recomponer()
	doc := pant.doc
	go func() {
		ctx, parar := context.WithTimeout(pant.ctx, plazo)
		defer parar()
		var ruta string
		datos, err := doc.Binario(ctx, "/pdf/attachment", camposDeAdjunto(a))
		if err == nil {
			var copia *Documento
			if copia, err = SubirYAbrir(ctx, doc.pdf, a.Nombre, datos); err == nil {
				ruta = copia.Ruta()
			}
		}
		fyne.Do(func() {
			defer pant.avisarRed()
			p.abriendo = ""
			if err != nil {
				p.errorAdjunto = p.t("pdf.open.failed", nil)
				p.Recomponer()
				return
			}
			pant.AlAbrirRuta(ruta)
		})
	}()
}

// maxAdjuntoBytes es lo más grande que se adjunta: `pdf.MaxAttachmentBytes` del motor,
// que lo fija un test. Se mira antes de leerlo, para no cargar en memoria uno que el
// motor va a rechazar.
const maxAdjuntoBytes = 25 << 20

// elegirAdjunto pide un fichero con el selector del sistema —cualquiera, como el
// `<input type="file">` sin `accept` de la web— y lo lee si no pasa de
// [maxAdjuntoBytes]. `listo` llega en el hilo de la interfaz con el nombre y los bytes,
// o con el error (errAdjuntoGrande si pasa del tope); sin elegir nada no llega.
func elegirAdjunto(listo func(nombre string, datos []byte, err error)) {
	leerElegido(ficheros.Elegir, listo)
}

func leerElegido(elegir func() ([]string, error), listo func(nombre string, datos []byte, err error)) {
	go func() {
		rutas, err := elegir()
		if err != nil || len(rutas) == 0 {
			return
		}
		nombre := filepath.Base(rutas[0])
		var datos []byte
		info, err := os.Stat(rutas[0])
		switch {
		case err == nil && info.Size() > maxAdjuntoBytes:
			err = errAdjuntoGrande
		case err == nil:
			datos, err = os.ReadFile(rutas[0])
		}
		fyne.Do(func() { listo(nombre, datos, err) })
	}()
}

// mensajeDeAdjunto es el error de elegir un fichero que adjuntar, en la lengua de la
// pantalla.
func mensajeDeAdjunto(t func(string, i18n.Vars) string, nombre string, err error) string {
	if errors.Is(err, errAdjuntoGrande) {
		return t("pdf.attachments.tooLarge", i18n.Vars{"name": nombre})
	}
	return t("pdf.error.apply", nil)
}

// adjuntar pide un fichero y lo incrusta en el mismo documento.
func (p *PanelLateral) adjuntar() {
	pant := p.pant
	if pant == nil {
		return
	}
	p.errorAdjunto = ""
	elegirAdjunto(func(nombre string, datos []byte, err error) {
		if err != nil {
			p.errorAdjunto = mensajeDeAdjunto(p.t, nombre, err)
			p.Recomponer()
			return
		}
		pant.Aplicar(cambioAdjuntar(nombre, datos), p.t("pdf.saved.attached", nil), nil)
	})
}

// adjuntarEnPagina es la herramienta «Adjuntar fichero»: pide un fichero y lo pone en
// la página (desde 1) con el clip en (x, y), en puntos del PDF.
func (p *Pantalla) adjuntarEnPagina(pagina int, x, y float64) {
	elegirAdjunto(func(nombre string, datos []byte, err error) {
		if err != nil {
			p.Error = mensajeDeAdjunto(func(c string, v i18n.Vars) string { return p.tv(c, v) }, nombre, err)
			p.Recomponer()
			return
		}
		p.Aplicar(cambioAdjuntarEnPagina(nombre, datos, pagina, x, y, p.Autor), p.t("pdf.saved.attached"), nil)
	})
}

// errAdjuntoGrande es el fichero que pasa de [maxAdjuntoBytes].
var errAdjuntoGrande = errors.New("adjunto demasiado grande")

// quitarAdjunto lo quita del documento, preguntando antes: el motor reescribe el PDF
// para que sus bytes desaparezcan, no solo de la lista. Con el nombre y cuál de los
// que se llaman igual, como al extraerlo ([camposDeAdjunto]).
func (p *PanelLateral) quitarAdjunto(a Adjunto) {
	pant := p.pant
	if pant == nil {
		return
	}
	pant.confirmarCon(p.t("pdf.attachments.remove.title", nil),
		p.t("pdf.attachments.remove.confirm", i18n.Vars{"name": a.Nombre}), p.t("pdf.attachments.remove", nil), func() {
			pant.Aplicar(cambioQuitarAdjunto(a), p.t("pdf.saved.attachmentRemoved", nil), nil)
		})
}

// cambioAdjuntar es el cuerpo de «Adjuntar» de la web: el nombre en los campos y el
// fichero en la parte `adjunto`, que es la que lee el motor para esa operación.
func cambioAdjuntar(nombre string, datos []byte) api.PDFCambio {
	return api.PDFCambio{
		Op:     "adjuntar",
		Campos: map[string]string{"nombre": nombre},
		Partes: []api.PDFParte{{Campo: "adjunto", Nombre: nombre, Datos: datos}},
	}
}

// cambioAdjuntarEnPagina es el de la herramienta «Adjuntar fichero» de la web: el de
// «Adjuntar» con la página, la esquina del clip y quien lo pone.
func cambioAdjuntarEnPagina(nombre string, datos []byte, pagina int, x, y float64, autor string) api.PDFCambio {
	c := cambioAdjuntar(nombre, datos)
	c.Campos["pagina"] = strconv.Itoa(pagina)
	c.Campos["x"] = strconv.FormatFloat(x, 'f', -1, 64)
	c.Campos["y"] = strconv.FormatFloat(y, 'f', -1, 64)
	if autor != "" {
		c.Campos["autor"] = autor
	}
	return c
}

// cambioQuitarAdjunto es el de «Quitar»: sin `copia`, como en la web, porque Drive
// guarda la versión de antes.
func cambioQuitarAdjunto(a Adjunto) api.PDFCambio {
	return api.PDFCambio{Op: "quitar-adjunto", Campos: camposDeAdjunto(a)}
}

// guardarAdjunto saca el fichero incrustado (`op: adjunto`) y lo deja en la carpeta de
// descargas, que es lo que hace el navegador con `descargarBlob`: sin preguntar dónde, y
// sin pisar uno que ya se llame igual.
func (p *PanelLateral) guardarAdjunto(a Adjunto) {
	pant := p.pant
	if pant == nil || pant.doc == nil {
		return
	}
	p.bajando, p.errorAdjunto = idDeAdjunto(a), ""
	p.Recomponer()
	doc := pant.doc
	go func() {
		ctx, parar := context.WithTimeout(pant.ctx, plazo)
		defer parar()
		datos, err := doc.Binario(ctx, "/pdf/attachment", camposDeAdjunto(a))
		if err == nil {
			var carpeta string
			if carpeta, err = ficheros.Carpeta(); err == nil {
				_, err = ficheros.Guardar(carpeta, a.Nombre, bytes.NewReader(datos))
			}
		}
		fyne.Do(func() {
			defer pant.avisarRed()
			p.bajando = ""
			if err != nil {
				p.errorAdjunto = p.t("pdf.attachments.failed", i18n.Vars{"name": a.Nombre})
			}
			p.Recomponer()
		})
	}()
}

// idioma es el de la pantalla que lo abrió; sin ella (las pruebas), el de respaldo.
func (p *PanelLateral) idioma() i18n.Locale {
	if p.pant == nil {
		return ""
	}
	return i18n.Locale(p.pant.Idioma)
}

// metaAdjunto es la línea `sytue-meta-dense` de la ficha: el tamaño con el
// `formatBytes` de la suite, el tipo si lo declara y la página si cuelga de una.
func (p *PanelLateral) metaAdjunto(a Adjunto) string {
	s := i18n.FormatBytes(p.idioma(), float64(a.TamanoBytes))
	if a.Tipo != "" {
		s += " · " + a.Tipo
	}
	if a.Pagina >= 0 {
		s += " · " + p.t("pdf.page.n", i18n.Vars{"n": p.c.NombreDePagina(a.Pagina + 1)})
	}
	return s
}

// rotuloRecortado es un `truncate`: el rótulo recortado con puntos suspensivos al ancho.
// Recorta con [ui.Truncar], que es la búsqueda del catálogo, y se queda con el texto.
func rotuloRecortado(s string, e tema.Escalon, p ui.Peso, token string, ancho float32) fyne.CanvasObject {
	c := ui.Texto(s, e, p, color.Transparent)
	ui.Truncar(c, s, e, p, ancho)
	return ui.NuevoRotulo(c.Text, e, p, token)
}

// ---- piezas de este panel ----

// recuadro es el `border-border rounded-md border p-2` de las fichas de Adjuntos y
// Firmas. No se pulsa ni se enfoca: es un contenedor con su caja.
//
// La web no le pone fondo y deja ver el de lo que tiene detrás: el panel lateral (un
// `aside` `sytue-popover-surface`, que pinta `menu-surface`) o, en Comparar, el
// `panel-surface` del diálogo. Por eso el relleno es ese fondo y el borde se compone
// sobre él. Era `surface`: en oscuro, #1d2224 dentro de un panel #24292b.
type recuadro struct {
	widget.BaseWidget
	dentro fyne.CanvasObject
	// fondo es el token de lo que hay detrás.
	fondo string
}

// fondoPanel es el del panel lateral: `sytue-popover-surface` es `menu-surface`.
const fondoPanel = "menu-surface"

// filetePanel es una línea `border-border` del panel lateral —su `border-r`, el `border-b`
// de la tira y de la cabecera del cajón, el `border-t` de una sección—: la tinta del
// borde compuesta sobre el `menu-surface` del panel, que es donde la pinta la web.
// `ui.NuevoLiso("border")` es el borde aplanado sobre `surface`: igual en claro, donde
// los dos son blancos, y en oscuro (57,62,64) donde Chromium pinta (62,68,69).
func filetePanel() *ui.Liso {
	return ui.NuevoLisoCon(func(v tema.Variante) color.NRGBA { return ui.BordeSobre("border", fondoPanel, v) })
}

// nuevoRecuadro es un recuadro del panel lateral.
func nuevoRecuadro(dentro fyne.CanvasObject) *recuadro { return nuevoRecuadroSobre(fondoPanel, dentro) }

// nuevoRecuadroSobre es un recuadro sobre otro fondo que el del panel.
func nuevoRecuadroSobre(fondo string, dentro fyne.CanvasObject) *recuadro {
	r := &recuadro{dentro: dentro, fondo: fondo}
	r.ExtendBaseWidget(r)
	return r
}

func medidaRecuadro(dentro fyne.CanvasObject) fyne.Size {
	m := dentro.MinSize()
	e := 2*tema.Borde + 2*tema.Espacio(2)
	return fyne.NewSize(m.Width+e, m.Height+e)
}

func (r *recuadro) MinSize() fyne.Size { r.ExtendBaseWidget(r); return medidaRecuadro(r.dentro) }

func (r *recuadro) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x := &recuadroRenderer{r: r, caja: ui.NuevaCaja(tema.Color(r.fondo, v), tema.Color("border", v), tema.RadioMD)}
	x.Refresh()
	return x
}

type recuadroRenderer struct {
	r    *recuadro
	caja *ui.Caja
}

func (x *recuadroRenderer) MinSize() fyne.Size { return medidaRecuadro(x.r.dentro) }
func (x *recuadroRenderer) Objects() []fyne.CanvasObject {
	return append(x.caja.Objetos(), x.r.dentro)
}
func (x *recuadroRenderer) Destroy() {}
func (x *recuadroRenderer) Layout(t fyne.Size) {
	x.caja.Redimensionar(t)
	e := tema.Borde + tema.Espacio(2)
	x.r.dentro.Move(fyne.NewPos(e, e))
	x.r.dentro.Resize(fyne.NewSize(t.Width-2*e, t.Height-2*e))
}

func (x *recuadroRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.caja.Pintar(tema.Color(x.r.fondo, v), tema.Color("border", v))
	x.Layout(x.r.Size())
}

// bordeDerecho coloca [fondo, línea, contenido]: el fondo entero, la línea de 1 px al
// borde derecho y el contenido en lo que queda. Mide [AnchoPanel] de ancho.
type bordeDerecho struct{}

func (bordeDerecho) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(AnchoPanel, objs[2].MinSize().Height)
}

func (bordeDerecho) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(t.Width-tema.Borde, 0))
	objs[1].Resize(fyne.NewSize(tema.Borde, t.Height))
	objs[2].Move(fyne.NewPos(0, 0))
	objs[2].Resize(fyne.NewSize(t.Width-tema.Borde, t.Height))
}

// conLineaAbajo coloca [línea, contenido]: el contenido a su alto y la línea de 1 px
// debajo, a todo el ancho. Es el `border-b` de la tira.
type conLineaAbajo struct{}

func (conLineaAbajo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[1].MinSize()
	return fyne.NewSize(m.Width, m.Height+tema.Borde)
}

func (conLineaAbajo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSize(t.Width, t.Height-tema.Borde))
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
}

// conLineaArriba coloca [línea, contenido]: la línea de 1 px arriba y el contenido
// `sep` más abajo. Es el `border-t pt-2` del descargo.
type conLineaArriba struct{ sep float32 }

func (c conLineaArriba) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[1].MinSize()
	return fyne.NewSize(m.Width, m.Height+tema.Borde+c.sep)
}

func (c conLineaArriba) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[1].Move(fyne.NewPos(0, tema.Borde+c.sep))
	objs[1].Resize(fyne.NewSize(t.Width, t.Height-tema.Borde-c.sep))
}
