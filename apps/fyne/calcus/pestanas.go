// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// La barra de hojas de SheetCanvas.tsx:
//
//	border-border bg-surface flex h-8 shrink-0 items-center gap-1 border-t px-2 text-xs
//
// y cada pestaña `relative h-full max-w-[12rem] shrink-0 truncate px-2`, con el
// subrayado `bg-indicator absolute inset-x-1 bottom-0 h-0.5 rounded-full` en la activa.
// Todo rem: con el de 14, `h-8` son 28, `px-2` 7, `gap-1` 3,5 y `max-w-[12rem]` 168.
var (
	AltoPestanas     = tema.Espacio(8)
	MargenPestanas   = tema.Espacio(2)
	HuecoPestanas    = tema.Espacio(1)
	MargenPestana    = tema.Espacio(2)
	AnchoMaxPestana  = float32(12 * tema.Rem)
	SangriaIndicador = tema.Espacio(1)
	GrosorIndicador  = tema.Espacio(0.5)
	EscalonPestanas  = tema.TextoXS
	// AnchoChevronPestana es el `w-5` del ▾ que sigue a la pestaña activa y abre su menú
	// (`MenuPestana.tsx`). Es un botón APARTE, como en la web: la pestaña mide lo mismo
	// esté activa o no, y `MedidaPestanaHoja` no cambia.
	AnchoChevronPestana = tema.Espacio(5)
	// LadoIconoChevron es el `<Icon name="chevronDown" size={12} />` del ▾.
	LadoIconoChevron float32 = 12
	// AnchoAsaPestana es el `w-6` del asa de reordenar (`grip`, 14 px) delante de cada
	// hoja cuando el libro tiene más de una (`SheetCanvas.tsx`); 44 px con el dedo.
	AnchoAsaPestana           = tema.Espacio(6)
	LadoIconoAsa      float32 = 14
	altoContenidoTira         = AltoPestanas - tema.Borde // `h-full` dentro del `border-t`
)

// MedidaAsaPestana es lo que ocupa el asa de reordenar de una hoja (`w-6`, y 44 px en táctil).
func MedidaAsaPestana() fyne.Size {
	return fyne.NewSize(ui.SueloTactil(AnchoAsaPestana), altoContenidoTira)
}

// MedidaPestanaHoja es lo que ocupa una pestaña: su nombre en `text-xs` (seminegrita
// media si es la activa) con `px-2`, hasta el tope de `max-w-[12rem]`. Con el dedo, no menos
// de 44: una hoja «Q1» medía 30.
func MedidaPestanaHoja(nombre string, activa bool) fyne.Size {
	ancho := ui.Medir(nombre, EscalonPestanas, pesoPestana(activa)).Width + 2*MargenPestana
	return fyne.NewSize(ui.SueloTactil(min(ancho, AnchoMaxPestana)), altoContenidoTira)
}

func pesoPestana(activa bool) ui.Peso {
	if activa {
		return ui.Medio // `font-medium`
	}
	return ui.Normal
}

// Pestanas es la barra de hojas: las pestañas, los tres botones (añadir, duplicar y
// eliminar hoja), el de la hoja de atajos y el resumen del rango seleccionado.
type Pestanas struct {
	widget.BaseWidget

	lz                  *Lienzo
	tira                *tiraHojas
	mas, copiar, borrar *editor.BotonCinta
	// teclado abre la hoja de atajos (Ctrl+/), que si no nadie sabría que existe.
	teclado *editor.BotonCinta
	// resumen es el del rango marcado, que se pulsa para elegir qué enseña (`resumen.go`),
	// y medidas lo elegido.
	resumen *botonResumen
	medidas []MedidaResumen
	// menu es el de la pestaña activa mientras está abierto (o el de sus colores, o el
	// del resumen).
	menu *ui.Menu
}

var _ fyne.Widget = (*Pestanas)(nil)

func nuevasPestanas(lz *Lienzo) *Pestanas {
	p := &Pestanas{lz: lz}
	p.ExtendBaseWidget(p)
	p.tira = &tiraHojas{p: p, arrastre: -1}
	p.tira.ExtendBaseWidget(p.tira)
	p.tira.chevron = &chevronPestana{tira: p.tira}
	p.tira.chevron.ExtendBaseWidget(p.tira.chevron)
	// Los rótulos se ponen al pintar: el traductor llega DESPUÉS de construir el lienzo.
	p.mas = editor.NuevoBotonCinta(iconos.EdMas, "", lz.AnadirHoja)
	p.copiar = editor.NuevoBotonCinta(iconos.EdCopiar, "", lz.DuplicarHoja)
	p.borrar = editor.NuevoBotonCinta(iconos.EdPapelera, "", lz.PedirBorrarHoja)
	p.teclado = editor.NuevoBotonCinta(iconos.EdTeclado, "", lz.MostrarAtajos)
	p.resumen = nuevoBotonResumen(p.AbrirMenuResumen)
	p.medidas = medidasRecordadas()
	return p
}

// AccessibilityRole la anuncia como contenedor.
func (p *Pestanas) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// MinSize es el `h-8`; el ancho lo pone quien la coloca.
func (p *Pestanas) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	return fyne.NewSize(2*MargenPestanas+4*editor.LadoBotonCinta, AltoPestanas)
}

// Resumen es el texto del `<output>` con las medidas elegidas: «Suma: 6», o «Recuento: 3
// · Suma: 6». Vacío sin rango o sin ningún número, que es cuando la web no lo pinta.
func (p *Pestanas) Resumen() string {
	e, ok := p.estadisticas()
	if !ok {
		return ""
	}
	partes := make([]string, len(p.medidas))
	for i, m := range p.medidas {
		partes[i] = p.lz.textoMedida(m, e)
	}
	return strings.Join(partes, separadorResumen)
}

// CreateRenderer compone el fondo, la línea de arriba, la tira, los botones y el resumen.
func (p *Pestanas) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pestanasRenderer{
		p:     p,
		fondo: canvas.NewRectangle(tema.Color("bg-subtle", v)),
		linea: canvas.NewRectangle(tema.Color("border", v)),
	}
	r.objetos = []fyne.CanvasObject{r.fondo, r.linea, p.tira, p.mas, p.copiar, p.borrar, p.teclado, p.resumen}
	r.Refresh()
	return r
}

// FondoPie es el de las pestañas, que cierran la hoja por abajo (editor.LienzoConPie).
func (c *Lienzo) FondoPie() color.NRGBA {
	return tema.Color("bg-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

type pestanasRenderer struct {
	p            *Pestanas
	fondo, linea *canvas.Rectangle
	objetos      []fyne.CanvasObject
}

func (r *pestanasRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *pestanasRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pestanasRenderer) Destroy()                     {}

func (r *pestanasRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	// `border-t`, dentro del `h-8` por `box-sizing: border-box`.
	r.linea.Move(fyne.NewPos(0, 0))
	r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))

	alto := t.Height - tema.Borde
	der := t.Width - MargenPestanas
	enMovil := t.Width > 0 && t.Width < ui.CorteMD
	if res := r.p.resumen; res.texto != "" {
		tam := res.MinSize()
		if enMovil {
			// `max-md:max-w-[45%]`: con tres medidas se comía las hojas y echaba el «+» fuera.
			tam.Width = min(tam.Width, 0.45*t.Width)
		}
		der -= tam.Width
		res.Move(fyne.NewPos(der, tema.Borde+(alto-tam.Height)/2))
		res.Resize(tam)
		der -= HuecoPestanas
	}
	// `items-center` centra los botones de la cinta en el alto útil de la barra.
	// En teléfono táctil vertical la barra crece a 44 dp (en `lienzo.go`) y los botones
	// suben al suelo táctil; en apaisado bajo se mantienen dentro del alto real sin salirse.
	lado := editor.LadoBotonCinta
	if ui.EsTactil() && alto >= ui.SueloTactil(editor.LadoBotonCinta) {
		lado = ui.SueloTactil(editor.LadoBotonCinta)
	}
	botones := []*editor.BotonCinta{r.p.teclado, r.p.borrar, r.p.copiar, r.p.mas}
	if enMovil {
		r.p.teclado.Hide()
		r.p.borrar.Hide()
		r.p.copiar.Hide()
		botones = []*editor.BotonCinta{r.p.mas}
	} else {
		r.p.teclado.Show()
		r.p.borrar.Show()
		r.p.copiar.Show()
	}
	for _, b := range botones {
		der -= lado
		b.Move(fyne.NewPos(der, tema.Borde+(alto-lado)/2))
		b.Resize(fyne.NewSize(lado, lado))
		der -= HuecoPestanas
	}
	r.p.tira.Move(fyne.NewPos(MargenPestanas, tema.Borde))
	r.p.tira.Resize(fyne.NewSize(max(der-MargenPestanas, 0), alto))
}

func (r *pestanasRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	lz := r.p.lz
	r.fondo.FillColor = tema.Color("bg-subtle", v)
	r.linea.FillColor = tema.Color("border", v)
	res := r.p.resumen
	res.texto = r.p.Resumen()
	res.Nombre = res.texto // el nombre del `<button>` es su texto, como en la web
	if res.texto == "" {
		res.Hide()
	} else {
		res.Show()
	}
	r.p.mas.Rotulo = lz.t("sheet.add", nil)
	r.p.copiar.Rotulo = lz.t("sheet.duplicate", nil)
	r.p.borrar.Rotulo = lz.t("sheet.delete", nil)
	r.p.teclado.Rotulo = lz.t("sheet.shortcuts.title", nil)
	// Con el libro protegido los tres botones se apagan, como en la web (`disabled`).
	estructura := !lz.Rejilla.SoloLectura && lz.Libro.ProteccionLibro() == nil
	r.p.mas.Inerte = !estructura
	r.p.copiar.Inerte = !estructura
	r.p.borrar.Inerte = !estructura || !lz.Libro.quedaOtraVisible(lz.Libro.Activa())
	r.p.tira.sincronizar()
	// Con el tamaño del WIDGET y no con el del último Layout: si el renderer nace
	// después del Resize —que es lo normal—, Fyne no vuelve a colocarlo y todo se
	// quedaría en 0×0. Se vio en el guardián de píxeles: la barra salía en blanco.
	r.Layout(r.p.Size())
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// ---- la tira ----

// tiraHojas es el `overflow-x-auto` de las pestañas: se desplaza con la rueda y RECORTA
// lo que no cabe, que es lo que da implementar `fyne.Scrollable` (ver el comentario de
// la Rejilla). Con seis hojas o en un teléfono, las últimas pestañas no se saldrían de
// la barra: quedarían detrás de los botones sin forma de llegar a ellas.
//
// Con el puntero encima y pestañas que no caben, la barra de desplazamiento: en la web
// es la del sistema con `scrollbar-width: thin` y `scrollbar-color: border-strong
// transparent`, que en macOS se superpone y sale al pasar por encima. El pulgar es el
// medido en Chromium (2026-09-24, ocho pestañas en 200 px): 6 px de alto a 2 del borde
// de abajo, redondeado y en `border-strong`, de largo lo que se ve de la tira.
//
// Donde la barra del sistema NO se superpone —Linux y Windows, que Chromium pinta con
// barras clásicas— la tira que no cabe le reserva 10 px debajo: las pestañas se quedan
// en lo de arriba (su `h-full` es el alto que queda) y la barra lleva el pulgar siempre
// visible y una flecha en cada punta, que corre la tira 40 px. Medido en el Chromium de
// Linux del frontal (2026-09-26, ocho pestañas en 284 px, a ×1 y ×2): botones de 12 px,
// triángulos de 3,5 × 6 a 2,5 px de la punta y el pulgar de 6 px a 2 del borde.
type tiraHojas struct {
	widget.BaseWidget

	p        *Pestanas
	desX     float32
	encima   bool // el puntero, sobre la tira (sobre una pestaña lo dice la pestaña)
	pestanas []*pestanaHoja
	asas     []*asaPestana
	chevron  *chevronPestana // el ▾ de la activa
	arrastre int             // la pestaña que se está arrastrando, o -1
	soltarX  float32
	// sobrePulgar es el puntero sobre el pulgar; arrastrandoPulgar, que se le está
	// arrastrando, y arrastreSuelto, un arrastre que no empezó en él.
	sobrePulgar, arrastrandoPulgar, arrastreSuelto bool
	// ultimoArrastre es dónde estaba el puntero en el último Dragged de escritorio: al
	// soltar es lo único que dice si sigue sobre el pulgar (ver DragEnd).
	ultimoArrastre fyne.Position
}

var (
	_ fyne.Widget       = (*tiraHojas)(nil)
	_ fyne.Scrollable   = (*tiraHojas)(nil)
	_ fyne.Tappable     = (*tiraHojas)(nil)
	_ fyne.Draggable    = (*tiraHojas)(nil)
	_ desktop.Hoverable = (*tiraHojas)(nil)
)

// MouseIn, MouseMoved y MouseOut siguen el puntero para enseñar la barra.
func (t *tiraHojas) MouseIn(*desktop.MouseEvent) { t.encima = true; t.Refresh() }

// MouseMoved sigue si el puntero está sobre el pulgar, que cambia de color.
func (t *tiraHojas) MouseMoved(e *desktop.MouseEvent) {
	if encima := t.enPulgar(e.Position); encima != t.sobrePulgar {
		t.sobrePulgar = encima
		t.Refresh()
	}
}

// MouseOut esconde la barra.
func (t *tiraHojas) MouseOut() { t.encima, t.sobrePulgar = false, false; t.Refresh() }

// conPuntero dice si el puntero está sobre la tira o sobre alguna de sus pestañas.
func (t *tiraHojas) conPuntero() bool {
	if t.encima {
		return true
	}
	for _, ph := range t.pestanas {
		if ph.encima {
			return true
		}
	}
	for _, a := range t.asas {
		if a.encima {
			return true
		}
	}
	return false
}

// Medidas del pulgar de la barra (`scrollbar-width: thin`, medido en Chromium), y de la
// barra clásica: su alto, sus dos botones, lo que corre cada flecha
// (`kPixelsPerLineStep`) y dónde va el triángulo dentro del botón.
const (
	AltoPulgarTira   float32 = 6
	MargenPulgarTira float32 = 2

	AltoBarraClasica  float32 = 10
	LadoBotonClasico  float32 = 12
	PasoFlechaClasica float32 = 40
	ladoFlecha        float32 = 6 // la caja del triángulo, de 3,5 × 6 a 2,5 de la punta
)

// barraClasica es que el sistema pinta las barras de desplazamiento clásicas, que no se
// superponen (lo que hace Chromium en Linux y en Windows). Es una variable para probar
// las dos en cualquier sistema.
var barraClasica = runtime.GOOS == "linux" || runtime.GOOS == "windows"

// clasica dice si la tira lleva ahora la barra clásica: la del sistema y que no quepa. Con el
// dedo, nunca: la tira se arrastra, y la barra dejaba las pestañas en 34 px y descentradas.
func (t *tiraHojas) clasica() bool {
	return barraClasica && !ui.EsTactil() && t.Size().Width > 0 && t.anchoContenido() > t.Size().Width
}

// FraccionPagina es lo que corre un clic en la pista de la barra clásica, sobre lo que
// se ve: `kFractionToStepWhenPaging` de Chromium.
const FraccionPagina float32 = 0.875

// PulgarEncima es el color del pulgar clásico con el puntero encima: el MISMO que al
// arrastrarlo. Chromium de Linux lo cambia ya al pasar por encima (`kHovered`), y pulsar
// no lo cambia más: medido con ventana, el pulgar pasa de #82898b a #515b5d en claro al
// entrar el puntero y se queda ahí al pulsar y al arrastrar. Sin ventana —`--headless`—
// las barras no reciben el puntero y el pulgar no cambia hasta pulsar, que es lo que
// enseñaba la captura del 2026-10-04.
func PulgarEncima(v tema.Variante) color.NRGBA {
	return PulgarArrastrando(v)
}

// PulgarArrastrando es el color del pulgar clásico encendido —puntero encima, pulsado o
// arrastrándose—, medido en Chromium de Linux. Ahí Chromium no compone el token: saca un
// color opaco de su TINTA sola, sin el alfa ni el fondo (`GetContrastingColorForScrollbarPart`),
// así que oscurece el claro, aclara el oscuro y solo hay que volver a medirlo cuando
// cambia la tinta. Por eso va por tinta y no por variante: el traslúcido lleva la del
// claro, y el color cobalto trae otra. Con una tinta sin medir se queda en el reposo,
// y el guardián lo dice.
func PulgarArrastrando(v tema.Variante) color.NRGBA {
	t := tokens.Crudo("border-strong", v)
	if c, ok := pulgarMedido[[3]uint8{t.R, t.G, t.B}]; ok {
		return c
	}
	return tema.Color("border-strong", v)
}

// pulgarMedido es el pulgar encendido de cada tinta de `border-strong`, medido con Chrome
// 158 con ventana (xvfb), a escala 1 y con `scrollbar-color: <token> transparent`.
var pulgarMedido = map[[3]uint8]color.NRGBA{
	{15, 29, 32}:    {R: 0x51, G: 0x5b, B: 0x5d, A: 255}, // petróleo, claro y traslúcido
	{229, 235, 236}: {R: 0xac, G: 0xb0, B: 0xb2, A: 255}, // petróleo, oscuro
	{20, 26, 43}:    {R: 0x55, G: 0x59, B: 0x66, A: 255}, // cobalto, claro y traslúcido
	{233, 236, 245}: {R: 0xaf, G: 0xb1, B: 0xb8, A: 255}, // cobalto, oscuro
}

// pulgar es dónde va el pulgar —x, y, largo—, o false si no se ve: en la
// clásica, siempre que no quepa, en la pista entre los dos botones; superpuesto, solo
// con el puntero encima y a lo ancho de la tira.
func (t *tiraHojas) pulgar() (x, y, largo float32, ok bool) {
	tam, total := t.Size(), t.anchoContenido()
	if tam.Width <= 0 || total <= tam.Width {
		return 0, 0, 0, false
	}
	if t.clasica() {
		pista := tam.Width - 2*LadoBotonClasico
		return LadoBotonClasico + t.desX/total*pista, tam.Height - AltoBarraClasica + MargenPulgarTira, pista * tam.Width / total, true
	}
	if !t.conPuntero() {
		return 0, 0, 0, false
	}
	return t.desX / total * tam.Width, tam.Height - MargenPulgarTira - AltoPulgarTira, tam.Width * tam.Width / total, true
}

// enPulgar dice si el punto cae en la columna del pulgar, a todo el alto de la barra
// (como el navegador: el pulgar se coge también por sus dos márgenes).
func (t *tiraHojas) enPulgar(p fyne.Position) bool {
	x, _, largo, ok := t.pulgar()
	return ok && p.X >= x && p.X < x+largo && p.Y >= t.Size().Height-AltoBarraClasica
}

// correr mueve la tira `d` hacia la derecha, acotada.
func (t *tiraHojas) correr(d float32) {
	t.desX = clampF(t.desX+d, 0, max(t.anchoContenido()-t.Size().Width, 0))
	t.Refresh()
}

// Tapped en la barra clásica: una flecha corre 40 px, y la pista, una página hacia el
// lado del clic.
func (t *tiraHojas) Tapped(e *fyne.PointEvent) {
	if !t.clasica() || e.Position.Y < t.Size().Height-AltoBarraClasica || t.enPulgar(e.Position) {
		return
	}
	x, _, _, _ := t.pulgar()
	pagina := FraccionPagina * t.Size().Width
	switch {
	case e.Position.X < LadoBotonClasico:
		t.correr(-PasoFlechaClasica)
	case e.Position.X >= t.Size().Width-LadoBotonClasico:
		t.correr(PasoFlechaClasica)
	case e.Position.X < x:
		t.correr(-pagina)
	default:
		t.correr(pagina)
	}
}

// Dragged arrastra el pulgar en escritorio; en táctil corre la tira con el dedo, como
// `overflow-x-auto` en la web móvil (`SheetCanvas.tsx`).
func (t *tiraHojas) Dragged(e *fyne.DragEvent) {
	if ui.EsTactil() {
		t.correr(-e.Dragged.DX)
		return
	}
	t.ultimoArrastre = e.Position
	if !t.arrastrandoPulgar {
		if t.arrastreSuelto || !t.enPulgar(e.Position.SubtractXY(e.Dragged.DX, e.Dragged.DY)) {
			t.arrastreSuelto = true
			return
		}
		t.arrastrandoPulgar = true
	}
	pista := t.Size().Width
	if t.clasica() {
		pista -= 2 * LadoBotonClasico
	}
	if pista > 0 {
		t.correr(e.Dragged.DX * t.anchoContenido() / pista)
	}
}

// DragEnd suelta el pulgar. Mientras dura el arrastre Fyne no manda MouseMoved al que se
// arrastra, así que `sobrePulgar` sigue como estaba al cogerlo; y al soltar solo manda
// MouseOut si el puntero ya no está en la tira. Chromium, en cambio, vuelve a mirar qué
// hay bajo el puntero al soltar y apaga el pulgar si se ha quedado fuera —encima de la
// barra, o pasado el final con el pulgar ya en el tope—. Aquí se mira con la última posición
// del arrastre.
func (t *tiraHojas) DragEnd() {
	if !ui.EsTactil() {
		t.sobrePulgar = t.enPulgar(t.ultimoArrastre)
	}
	t.arrastrandoPulgar, t.arrastreSuelto = false, false
	t.Refresh()
}

// sincronizar deja una pestaña por hoja a la vista, con su nombre y su estado. `i` es el
// índice de la hoja en el libro, que con alguna oculta no es el puesto en la tira.
func (t *tiraHojas) sincronizar() {
	hojas, vistas := t.p.lz.Libro.Hojas(), t.p.lz.Libro.HojasVisibles()
	for len(t.pestanas) < len(vistas) {
		ph := &pestanaHoja{tira: t}
		ph.ExtendBaseWidget(ph)
		t.pestanas = append(t.pestanas, ph)
	}
	t.pestanas = t.pestanas[:len(vistas)]
	for n, ph := range t.pestanas {
		i := vistas[n]
		ph.i = i
		ph.nombre, ph.activa = hojas[i], i == t.p.lz.Libro.Activa()
		ph.color = t.p.lz.Libro.ColorPestana(i)
	}
	if len(vistas) > 1 {
		inerte := t.p.lz.Rejilla.SoloLectura || t.p.lz.Libro.ProteccionLibro() != nil
		for len(t.asas) < len(vistas) {
			a := &asaPestana{tira: t}
			a.ExtendBaseWidget(a)
			t.asas = append(t.asas, a)
		}
		t.asas = t.asas[:len(vistas)]
		for n, a := range t.asas {
			a.i, a.nombre, a.inerte = vistas[n], hojas[vistas[n]], inerte
		}
	} else {
		t.asas = t.asas[:0]
	}
	t.Refresh()
}

// Scrolled corre la tira; la rueda vertical también, como hace el navegador con una
// fila que solo se desplaza en horizontal.
func (t *tiraHojas) Scrolled(e *fyne.ScrollEvent) {
	d := e.Scrolled.DX
	if d == 0 {
		d = e.Scrolled.DY
	}
	t.correr(-d)
}

func (t *tiraHojas) anchoContenido() float32 {
	var x float32
	conAsa := len(t.pestanas) > 1
	anchoAsa := MedidaAsaPestana().Width
	for i, ph := range t.pestanas {
		if i > 0 {
			x += HuecoPestanas
		}
		if conAsa {
			x += anchoAsa
		}
		x += MedidaPestanaHoja(ph.nombre, ph.activa).Width
		if ph.activa {
			x += t.chevron.MinSize().Width
		}
	}
	return x
}

// MinSize es cero de ancho: `min-w-0 flex-1`, se lleva lo que sobre.
func (t *tiraHojas) MinSize() fyne.Size {
	t.ExtendBaseWidget(t)
	return fyne.NewSize(0, altoContenidoTira)
}

// CreateRenderer coloca las pestañas en fila.
func (t *tiraHojas) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	pulgar := canvas.NewRectangle(tema.Color("border-strong", v))
	pulgar.CornerRadius = AltoPulgarTira / 2
	pulgar.Hidden = true
	// Las flechas de la barra clásica, en la rejilla de 24 de los iconos.
	izq := iconos.RellenoDeRuta("M10 12L24 0V24Z", ladoFlecha, tema.Color("border-strong", v))
	der := iconos.RellenoDeRuta("M0 0L14 12L0 24Z", ladoFlecha, tema.Color("border-strong", v))
	izq.Ver(false)
	der.Ver(false)
	r := &tiraRenderer{t: t, pulgar: pulgar, flechas: [2]*iconos.Dibujo{izq, der}}
	r.Refresh()
	return r
}

type tiraRenderer struct {
	t       *tiraHojas
	pulgar  *canvas.Rectangle
	flechas [2]*iconos.Dibujo
}

func (r *tiraRenderer) MinSize() fyne.Size { return r.t.MinSize() }
func (r *tiraRenderer) Destroy()           {}

func (r *tiraRenderer) Objects() []fyne.CanvasObject {
	o := make([]fyne.CanvasObject, 0, len(r.t.pestanas)+len(r.t.asas)+4)
	for i, ph := range r.t.pestanas {
		if i < len(r.t.asas) {
			o = append(o, r.t.asas[i])
		}
		o = append(o, ph)
	}
	return append(o, r.t.chevron, r.pulgar, r.flechas[0].Objeto(), r.flechas[1].Objeto()) // encima de las pestañas
}

func (r *tiraRenderer) Layout(tam fyne.Size) {
	clasica := r.t.clasica()
	alto := tam.Height
	if clasica {
		alto -= AltoBarraClasica // el `h-full` de las pestañas es lo que queda encima
	}
	x := -r.t.desX
	r.t.chevron.Hide()
	anchoAsa := MedidaAsaPestana().Width
	for i, ph := range r.t.pestanas {
		if i < len(r.t.asas) {
			a := r.t.asas[i]
			a.Move(fyne.NewPos(x, 0))
			a.Resize(fyne.NewSize(anchoAsa, alto))
			x += anchoAsa
		}
		m := MedidaPestanaHoja(ph.nombre, ph.activa)
		m.Height = alto
		ph.Move(fyne.NewPos(x, 0))
		ph.Resize(m)
		x += m.Width
		if ph.activa { // el ▾, pegado a su pestaña: van en el mismo `<span>`
			ch := r.t.chevron
			ch.Show()
			ch.Move(fyne.NewPos(x, 0))
			ch.Resize(fyne.NewSize(ch.MinSize().Width, alto))
			x += ch.MinSize().Width
		}
		x += HuecoPestanas
	}
	r.flechas[0].Ver(clasica)
	r.flechas[1].Ver(clasica)
	if clasica {
		y := alto + (AltoBarraClasica-ladoFlecha)/2
		r.flechas[0].Colocar(0, y, ladoFlecha) // el triángulo va de 2,5 a 6 de la punta
		r.flechas[1].Colocar(tam.Width-ladoFlecha, y, ladoFlecha)
	}
	x, y, largo, ok := r.t.pulgar()
	r.pulgar.Hidden = !ok
	if ok {
		r.pulgar.Move(fyne.NewPos(x, y))
		r.pulgar.Resize(fyne.NewSize(largo, AltoPulgarTira))
	}
}

func (r *tiraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.pulgar.FillColor = tema.Color("border-strong", v)
	if r.t.clasica() && r.t.arrastrandoPulgar {
		r.pulgar.FillColor = PulgarArrastrando(v)
	} else if r.t.clasica() && r.t.sobrePulgar {
		r.pulgar.FillColor = PulgarEncima(v)
	}
	r.flechas[0].Tenir("border-strong", v)
	r.flechas[1].Tenir("border-strong", v)
	r.Layout(r.t.Size())
	r.pulgar.Refresh()
	for _, a := range r.t.asas {
		a.Refresh()
	}
	for _, ph := range r.t.pestanas {
		ph.Refresh()
	}
	r.t.chevron.Refresh()
}

// soltar es el `onDrop`: la pestaña arrastrada va a la posición de la que cae debajo.
func (t *tiraHojas) soltar() {
	de := t.arrastre
	t.arrastre = -1
	if de < 0 || len(t.pestanas) == 0 {
		return
	}
	for i, ph := range t.pestanas {
		ini := ph.Position().X
		if i < len(t.asas) {
			ini = t.asas[i].Position().X
		}
		fin := ph.Position().X + ph.Size().Width
		if ph.activa {
			fin += t.chevron.Size().Width
		}
		if t.soltarX >= ini && t.soltarX < fin+HuecoPestanas {
			t.p.lz.MoverHoja(de, ph.i)
			return
		}
	}
	primero := t.pestanas[0].Position().X
	if len(t.asas) > 0 {
		primero = t.asas[0].Position().X
	}
	if t.soltarX < primero {
		t.p.lz.MoverHoja(de, t.pestanas[0].i)
		return
	}
	t.p.lz.MoverHoja(de, t.pestanas[len(t.pestanas)-1].i)
}

// ---- asa de reordenar (`grip`) ----

// asaPestana es el botón `grip` de `SheetCanvas.tsx` delante de cada pestaña cuando hay
// más de una hoja: reordena por arrastre (también con el dedo, sin pelear con el
// desplazamiento de la tira) o con flechas / Inicio / Fin.
type asaPestana struct {
	widget.BaseWidget

	tira             *tiraHojas
	i                int
	nombre           string
	inerte           bool
	encima, enfocado bool
	cancelado        bool
}

var (
	_ fyne.Widget       = (*asaPestana)(nil)
	_ fyne.Draggable    = (*asaPestana)(nil)
	_ fyne.Focusable    = (*asaPestana)(nil)
	_ fyne.Accessible   = (*asaPestana)(nil)
	_ desktop.Hoverable = (*asaPestana)(nil)
)

func (a *asaPestana) FocusGained()                   { a.enfocado = true; a.Refresh() }
func (a *asaPestana) FocusLost()                     { a.enfocado = false; a.Refresh() }
func (a *asaPestana) MouseMoved(*desktop.MouseEvent) {}
func (a *asaPestana) MouseIn(*desktop.MouseEvent) {
	a.encima = true
	a.Refresh()
	a.tira.Refresh()
}
func (a *asaPestana) MouseOut() { a.encima = false; a.Refresh(); a.tira.Refresh() }

func (a *asaPestana) TypedRune(rune) {}

func (a *asaPestana) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(a, e) || a.inerte || e == nil {
		return
	}
	switch e.Name {
	case fyne.KeyLeft:
		a.tira.p.lz.MoverHoja(a.i, a.tira.p.lz.Libro.VecinaVisible(a.i, -1))
	case fyne.KeyRight:
		a.tira.p.lz.MoverHoja(a.i, a.tira.p.lz.Libro.VecinaVisible(a.i, 1))
	case fyne.KeyHome:
		a.tira.p.lz.MoverHoja(a.i, a.tira.pestanas[0].i)
	case fyne.KeyEnd:
		a.tira.p.lz.MoverHoja(a.i, a.tira.pestanas[len(a.tira.pestanas)-1].i)
	default:
	}
}

func (a *asaPestana) Dragged(e *fyne.DragEvent) {
	if a.cancelado || a.inerte {
		return
	}
	a.tira.arrastre = a.i
	a.tira.soltarX = a.Position().X + e.Position.X
}

func (a *asaPestana) DragEnd() {
	if a.cancelado {
		a.cancelado = false
		return
	}
	if a.inerte {
		return
	}
	a.tira.soltar()
}

// CancelarArrastre cancela el reordenado en curso sin mover la hoja.
func (a *asaPestana) CancelarArrastre() {
	if a.tira.arrastre != a.i {
		return
	}
	a.cancelado, a.tira.arrastre = true, -1
	a.tira.Refresh()
}

func (a *asaPestana) AccessibilityLabel() string {
	return a.tira.p.lz.t("sheet.tab.hint", i18n.Vars{"name": a.nombre})
}
func (a *asaPestana) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (a *asaPestana) MinSize() fyne.Size {
	a.ExtendBaseWidget(a)
	return MedidaAsaPestana()
}

func (a *asaPestana) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &asaPestanaRenderer{
		a:     a,
		aro:   ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
		glifo: iconos.Trazo(iconos.Arrastrar, LadoIconoAsa, "text-muted", v),
	}
	r.objetos = append(r.aro.Objetos(), r.glifo.Objeto())
	r.Refresh()
	return r
}

type asaPestanaRenderer struct {
	a       *asaPestana
	aro     *ui.Aro
	glifo   *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *asaPestanaRenderer) MinSize() fyne.Size           { return r.a.MinSize() }
func (r *asaPestanaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *asaPestanaRenderer) Destroy()                     {}

func (r *asaPestanaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.glifo.Colocar((t.Width-LadoIconoAsa)/2, (t.Height-LadoIconoAsa)/2, LadoIconoAsa)
}

func (r *asaPestanaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	token := "text-muted"
	if r.a.encima && !r.a.inerte {
		token = "text"
	}
	tinta := tema.Color(token, v)
	if r.a.inerte {
		tinta.A = uint8(float32(tinta.A) * 0.4)
	}
	r.glifo.TenirCon(tinta)
	r.aro.Pintar(v)
	r.aro.Ver(r.a.enfocado)
	r.Layout(r.a.Size())
}

// ---- una pestaña ----

// pestanaHoja es un `<button>` de la tira: clic cambia de hoja, doble clic renombra y
// arrastrar reordena. `aria-pressed` en la activa.
type pestanaHoja struct {
	widget.BaseWidget

	tira             *tiraHojas
	i                int
	nombre           string
	activa           bool
	encima, enfocado bool
	// color es el de la pestaña (`tabColor`): una banda debajo del nombre, como la web.
	color     string
	cancelado bool
}

var (
	_ fyne.Tappable          = (*pestanaHoja)(nil)
	_ fyne.DoubleTappable    = (*pestanaHoja)(nil)
	_ fyne.SecondaryTappable = (*pestanaHoja)(nil)
	_ fyne.Focusable         = (*pestanaHoja)(nil)
	_ fyne.Draggable         = (*pestanaHoja)(nil)
	_ fyne.Accessible        = (*pestanaHoja)(nil)
	_ desktop.Hoverable      = (*pestanaHoja)(nil)
)

func (ph *pestanaHoja) Tapped(*fyne.PointEvent)       { ph.tira.p.lz.CambiarHoja(ph.i) }
func (ph *pestanaHoja) DoubleTapped(*fyne.PointEvent) { ph.tira.p.lz.PedirRenombrarHoja(ph.i) }

// TappedSecondary es el clic derecho (y la pulsación larga): el menú de ESA hoja, que
// antes se activa, porque el menú actúa sobre la activa como duplicar y eliminar.
func (ph *pestanaHoja) TappedSecondary(*fyne.PointEvent) { ph.tira.p.AbrirMenuHoja(ph.i) }
func (ph *pestanaHoja) FocusGained()                     { ph.enfocado = true; ph.Refresh() }
func (ph *pestanaHoja) FocusLost()                       { ph.enfocado = false; ph.Refresh() }
func (ph *pestanaHoja) MouseMoved(*desktop.MouseEvent)   {}

func (ph *pestanaHoja) MouseIn(*desktop.MouseEvent) {
	ph.encima = true
	ph.Refresh()
	ph.tira.Refresh()
}
func (ph *pestanaHoja) MouseOut() { ph.encima = false; ph.Refresh(); ph.tira.Refresh() }

// TypedRune y TypedKey: Espacio e Intro pulsan, como en cualquier `<button>`.
func (ph *pestanaHoja) TypedRune(r rune) {
	if r == ' ' {
		ph.Tapped(nil)
	}
}

func (ph *pestanaHoja) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(ph, e) { // Escape y «atrás» son del diálogo de encima
		return
	}
	switch {
	case e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter:
		ph.Tapped(nil)
	// F2 renombra y Mayús+F10 abre el menú (`accionDeTeclaEnPestana`): el doble clic no
	// lo alcanzan ni el teclado (WCAG 2.1.1) ni el dedo.
	case e.Name == fyne.KeyF2 && !ui.Mayus():
		ph.tira.p.lz.PedirRenombrarHoja(ph.i)
	case e.Name == fyne.KeyF10 && ui.Mayus():
		ph.tira.p.AbrirMenuHoja(ph.i)
	}
}

// Dragged sigue el puntero en coordenadas de la TIRA para reordenar en escritorio; en
// táctil desliza la tira de pestañas, igual que la web móvil (`SheetCanvas.tsx`).
func (ph *pestanaHoja) Dragged(e *fyne.DragEvent) {
	if ph.cancelado {
		return
	}
	if ui.EsTactil() {
		ph.tira.correr(-e.Dragged.DX)
		return
	}
	if lz := ph.tira.p.lz; lz.Rejilla.SoloLectura || lz.Libro.ProteccionLibro() != nil { // `draggable={!protectedWorkbook}`
		return
	}
	ph.tira.arrastre = ph.i
	ph.tira.soltarX = ph.Position().X + e.Position.X
}

// DragEnd suelta.
func (ph *pestanaHoja) DragEnd() {
	if ph.cancelado {
		ph.cancelado = false
		return
	}
	if ui.EsTactil() {
		return
	}
	ph.tira.soltar()
}

// CancelarArrastre deja el orden de las hojas intacto.
func (ph *pestanaHoja) CancelarArrastre() {
	if ph.tira.arrastre != ph.i {
		return
	}
	ph.cancelado, ph.tira.arrastre = true, -1
	ph.tira.Refresh()
}

// AccessibilityLabel es el nombre de la hoja, que es el texto del botón.
func (ph *pestanaHoja) AccessibilityLabel() string { return ph.nombre }

// AccessibilityRole es botón.
func (ph *pestanaHoja) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// MinSize es su medida declarada.
func (ph *pestanaHoja) MinSize() fyne.Size {
	ph.ExtendBaseWidget(ph)
	return MedidaPestanaHoja(ph.nombre, ph.activa)
}

// CreateRenderer compone el aro, el nombre y el subrayado.
func (ph *pestanaHoja) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pestanaHojaRenderer{
		ph:        ph,
		aro:       ui.NuevoAro(0, ui.SinHueco, v), // `sytue-focus-ring` sin redondeo
		fondo:     canvas.NewRectangle(color.NRGBA{}),
		texto:     ui.Texto("", EscalonPestanas, ui.Normal, color.NRGBA{}),
		indicador: canvas.NewRectangle(tema.Color("product-sheets", v)),
		banda:     canvas.NewRectangle(color.NRGBA{}),
	}
	r.indicador.CornerRadius = GrosorIndicador / 2
	r.banda.CornerRadius = GrosorBandaColor / 2
	r.objetos = r.aro.Antes(r.fondo, r.texto, r.banda, r.indicador)
	r.Refresh()
	return r
}

type pestanaHojaRenderer struct {
	ph        *pestanaHoja
	aro       *ui.Aro
	fondo     *canvas.Rectangle
	texto     *canvas.Text
	indicador *canvas.Rectangle
	banda     *canvas.Rectangle
	objetos   []fyne.CanvasObject
}

// GrosorBandaColor es el alto de la banda del color de la pestaña (`h-1`).
const GrosorBandaColor = 4

func (r *pestanaHojaRenderer) MinSize() fyne.Size           { return r.ph.MinSize() }
func (r *pestanaHojaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pestanaHojaRenderer) Destroy()                     {}

func (r *pestanaHojaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	peso := pesoPestana(r.ph.activa)
	ancho := ui.Truncar(r.texto, r.ph.nombre, EscalonPestanas, peso, t.Width-2*MargenPestana)
	x := MargenPestana
	if ui.EsTactil() { // con el suelo de 44, un nombre corto va centrado, como en su `<button>`
		x = max(x, (t.Width-ancho)/2)
	}
	ui.ColocarTexto(r.texto, EscalonPestanas, x, (t.Height-EscalonPestanas.Linea)/2)
	r.indicador.Move(fyne.NewPos(0, 0))
	r.indicador.Resize(fyne.NewSize(t.Width, GrosorIndicador))
	r.banda.Move(fyne.NewPos(SangriaIndicador, t.Height-GrosorBandaColor))
	r.banda.Resize(fyne.NewSize(max(t.Width-2*SangriaIndicador, 0), GrosorBandaColor))
}

func (r *pestanaHojaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ph := r.ph
	token := "text-muted"
	if ph.activa || ph.encima {
		token = "text"
	}
	r.texto.Color = tema.Color(token, v)
	r.texto.FontSource = pesoPestana(ph.activa).Cara()
	r.indicador.FillColor = tema.Color("product-sheets", v)
	if ph.activa {
		r.fondo.FillColor = tema.Color("surface", v)
		r.indicador.Show()
	} else {
		r.fondo.FillColor = color.NRGBA{}
		r.indicador.Hide()
	}
	r.fondo.Refresh()
	if c, ok := editor.Hex(ph.color); ok {
		r.banda.FillColor = c
		r.banda.Show()
	} else {
		r.banda.Hide()
	}
	r.aro.Pintar(v)
	r.aro.Ver(ph.enfocado)
	r.Layout(ph.Size())
	r.texto.Refresh()
	r.banda.Refresh()
	r.indicador.Refresh()
}
