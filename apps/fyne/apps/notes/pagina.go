// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las piezas de una PÁGINA de Notepads, como libreta (styles/app.css): una
// columna de lectura para el día, un cuaderno en lista y las páginas de Tareas, Fijadas,
// Buscar, Archivo, Papelera y Compartido conmigo; el título escrito una vez y en grande,
// filas sin caja y los controles en voz baja.

// filaCentro pone a sus hijos en fila, centrados en vertical (`flex items-center gap-*`).
type filaCentro struct{ hueco float32 }

func (f filaCentro) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	n := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if n > 0 {
			ancho += f.hueco
		}
		ancho, alto, n = ancho+m.Width, max(alto, m.Height), n+1
	}
	return fyne.NewSize(ancho, alto)
}

func (f filaCentro) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var x float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		o.Resize(m)
		x += m.Width + f.hueco
	}
}

// AltoSegmento es el `min-h-7` de `.notes-seg-item`.
var AltoSegmento = tema.Espacio(7)

// segmento es una opción del segmentado de Notepads (`.notes-seg-item`): una palabra
// que se elige, con píldora sentada (`surface-sunken`) en la activa y suelo táctil de
// 44 dp en dedo (`Fila: true`). `cuenta` es el número que la acompaña («Todas 11»), o "".
func segmento(rotulo, cuenta string, elegido bool, v tema.Variante, accion func()) *Opcion {
	tinta, peso := "text-subtle", ui.Normal
	if elegido {
		tinta, peso = "text", ui.SemiNegrita
	}
	piezas := []fyne.CanvasObject{lineaTok(rotulo, tema.TextoSM, peso, tinta, v)}
	nombre := rotulo
	if cuenta != "" {
		piezas = append(piezas, lineaTok(cuenta, tema.TextoXS, ui.Normal, "text-subtle", v))
		nombre += " " + cuenta
	}
	o := NuevaOpcion(nombre, container.New(filaCentro{hueco: tema.Espacio(1.5)}, piezas...), accion)
	o.PX, o.PY = tema.Espacio(2), (AltoSegmento-tema.TextoSM.Linea)/2
	o.Radio = tema.RadioMD
	o.Fila = true
	filaDePagina(o)
	if elegido {
		o.Activa, o.FondoActivo = true, tema.Color("surface-sunken", v)
	}
	return o
}

// filaDePagina deja una Opcion como una fila de una página (`.notes-row`): sobre el
// papel y, al pasar, con el velo de tinta. La fila guarda el NOMBRE del color y lo busca en
// cada repintado, también al cambiar de Marco a Carril: por eso `FondoHojaEn`.
func filaDePagina(o *Opcion) *Opcion {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	o.Superficie, o.VeloEncima = ui.FondoHojaEn(v), true
	return o
}

// HuecoSegmento es el `gap-1` de `.notes-seg`.
var HuecoSegmento = tema.Espacio(1)

// enVozBaja deja un botón de la libreta en gris (`.notes-day-nav`, `.notes-capture`): el
// glifo en `text-subtle` y en `text` al pasar, con el velo neutro y no el tinte de marca.
// En táctil garantiza el suelo de 44 dp (WCAG / Apple HIG) sin alterar el escritorio.
func enVozBaja(b *ui.BotonIcono) *ui.BotonIcono {
	b.Trazo, b.TrazoEncima, b.FondoEncima, b.FondoPulsado = "text-subtle", "text", "bg-subtle", "bg-subtle"
	b.Lado = ui.SueloTactil(b.Lado)
	return b
}

// enVozBajaTodos aplica enVozBaja a los botones de icono de una fila de acciones.
func enVozBajaTodos(objs []fyne.CanvasObject) []fyne.CanvasObject {
	for _, o := range objs {
		switch x := o.(type) {
		case *ui.BotonIcono:
			enVozBaja(x)
		case *fyne.Container:
			enVozBajaTodos(x.Objects)
		}
	}
	return objs
}

// Las medidas de la marca de una línea (`.notes-stream-bullet`, `.notes-capture-kind-*`):
// la raya de una cosa, 16 × 2 con los extremos redondos, y la casilla de una tarea, 20. Con 10
// y 15 no se distinguía qué era cada fila. En la captura y en las líneas de Semana, Días y
// «Este día» van a su escala.
var (
	AnchoRaya         = tema.Espacio(4)
	GruesoRaya        = float32(2)
	LadoCasilla       = tema.Espacio(5)
	BordeCasilla      = float32(1.5)
	AnchoRayaMenor    = tema.Espacio(3.5)
	LadoCasillaMenor  = tema.Espacio(4.5)
	RadioCasillaMenor = float32(4)
)

// GlifoLista es el glifo que dice qué es una nota en listas, resultados y diálogos.
const GlifoLista = 18

// raya es la marca de una cosa: la raya corta, en `text-subtle`.
func raya(v tema.Variante) *canvas.Rectangle {
	r := canvas.NewRectangle(tema.Color("text-subtle", v))
	r.CornerRadius = GruesoRaya / 2
	r.SetMinSize(fyne.NewSize(AnchoRaya, GruesoRaya))
	return r
}

// rayaMenor es la raya de la captura y de las líneas de otros días.
func rayaMenor(v tema.Variante) *canvas.Rectangle {
	r := raya(v)
	r.SetMinSize(fyne.NewSize(AnchoRayaMenor, GruesoRaya))
	return r
}

// casillaVacia es la casilla sin marcar de esos mismos sitios. El trazo va a caballo del canto:
// se mete medio para que mida lo que la marcada.
func casillaVacia(v tema.Variante) fyne.CanvasObject {
	c := canvas.NewRectangle(tema.Color("surface", v))
	c.StrokeColor, c.StrokeWidth, c.CornerRadius = tema.Color("border-strong", v), BordeCasilla, RadioCasillaMenor
	c.SetMinSize(fyne.NewSquareSize(LadoCasillaMenor - BordeCasilla))
	return container.New(ui.MargenXY(BordeCasilla/2, BordeCasilla/2), c)
}

// ladoAro es el `size-3.5` del aro de progreso.
var ladoAro = tema.Espacio(3.5)

// arco es la ruta SVG de un arco de `fraccion` de vuelta, desde arriba y en el sentido del
// reloj, en la rejilla de 24 de los iconos. Dos radios hacen el grosor de `stroke-width
// 2.5` sobre 16 de la web, que el trazo fijo de los iconos (2 sobre 24) dejaría en la mitad.
func arco(fraccion float64) string {
	var d strings.Builder
	for _, r := range []float64{9.4, 8} {
		if fraccion >= 0.999 {
			fmt.Fprintf(&d, "M12 %.2fa%.2f %.2f 0 1 1 0 %.2fa%.2f %.2f 0 1 1 0 %.2f", 12-r, r, r, 2*r, r, r, -2*r)
			continue
		}
		a := 2 * math.Pi * fraccion
		largo := 0
		if fraccion > 0.5 {
			largo = 1
		}
		fmt.Fprintf(&d, "M12 %.2fA%.2f %.2f 0 %d 1 %.2f %.2f", 12-r, r, r, largo, 12+r*math.Sin(a), 12-r*math.Cos(a))
	}
	return d.String()
}

// aroProgreso es el progreso de las tareas (`.notes-ring`): un aro de 14 px en `primary`
// mientras quedan tareas y en `success` con el recuento en `success-text` al completarlas.
func aroProgreso(hechas, total int, v tema.Variante) fyne.CanvasObject {
	tintaTexto, pesoTexto := "text-subtle", ui.Normal
	if total > 0 && hechas >= total {
		tintaTexto, pesoTexto = "success-text", ui.Medio
	}
	return container.New(filaCentro{hueco: tema.Espacio(1.5)}, trazoProgreso(hechas, total, v),
		lineaTok(strconv.Itoa(hechas)+"/"+strconv.Itoa(total), tema.TextoXS, pesoTexto, tintaTexto, v))
}

// trazoProgreso es el aro solo.
func trazoProgreso(hechas, total int, v tema.Variante) fyne.CanvasObject {
	colorArco := tema.Color("primary", v)
	if total > 0 && hechas >= total {
		colorArco = tema.Color("success", v)
	}
	capas := []fyne.CanvasObject{iconos.TrazoDeRuta(arco(1), ladoAro, tema.Color("border", v)).Objeto()}
	if hechas > 0 {
		capas = append(capas, iconos.TrazoDeRuta(arco(float64(hechas)/float64(total)), ladoAro, colorArco).Objeto())
	}
	return container.New(&lado{l: ladoAro}, capas...)
}

// aroCompacto es el aro sin su recuento, que lleva en el nombre.
type aroCompacto struct {
	widget.BaseWidget
	aro    fyne.CanvasObject
	rotulo string
}

func nuevoAroCompacto(aro fyne.CanvasObject, rotulo string) *aroCompacto {
	a := &aroCompacto{aro: aro, rotulo: rotulo}
	a.ExtendBaseWidget(a)
	return a
}

// CreateRenderer pinta el aro y nada más.
func (a *aroCompacto) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(a.aro) }

// AccessibilityLabel es el recuento, dicho entero.
func (a *aroCompacto) AccessibilityLabel() string { return a.rotulo }

// AccessibilityRole: se lee, no se pulsa.
func (a *aroCompacto) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// lado es una caja cuadrada con sus hijos apilados dentro.
type lado struct{ l float32 }

func (c *lado) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(c.l, c.l) }
func (c *lado) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(c.l, c.l))
	}
}

// Los dos tamaños del título de una página (`.notes-page-title`): `text-[1.625rem]
// leading-[2rem]` y, desde `sm`, `text-[1.875rem] leading-[2.375rem]`. Grande pero sin
// gritar: es una libreta, no la cabecera de un panel.
var (
	TituloPaginaMovil = tema.Escalon{Tam: 1.625 * tema.Rem, Linea: 2 * tema.Rem}
	TituloPagina      = tema.Escalon{Tam: 1.875 * tema.Rem, Linea: 2.375 * tema.Rem}
)

// escalonTitulo es el título que toca a este ancho: en el teléfono no se come media
// pantalla.
func (p *Pantalla) escalonTitulo() tema.Escalon {
	if p.anchoVentana() >= ui.CorteSM {
		return TituloPagina
	}
	return TituloPaginaMovil
}

// tituloPagina es el título de una página (`.notes-page-title`): grande, en negrita y una
// sola vez.
func (p *Pantalla) tituloPagina(s string, v tema.Variante) fyne.CanvasObject {
	return ui.NuevoParrafo(s, p.escalonTitulo(), ui.Negrita, "text", v)
}

// cabeceraPagina es el título a la izquierda y, a la derecha, lo que la página ofrezca:
// las acciones de un cuaderno en lista o el segmentado de Tareas (`.notes-page-head`).
func (p *Pantalla) cabeceraPagina(titulo string, derecha fyne.CanvasObject, interior float32, v tema.Variante) fyne.CanvasObject {
	if derecha == nil {
		return ui.AlAnchoFluido(interior, p.tituloPagina(titulo, v))
	}
	// En el teléfono lo de la derecha baja a su línea (`flex-wrap`): el título no cabe a
	// su lado y, partido en lo que le dejaba, se pisaba con las flechas. La línea es
	// entera: lo de la derecha ya se coloca desde la izquierda, y una fila que parte
	// (`AlAnchoFluido`) declara ancho 0. Envuelta en un `FilaAuto` que le daba su mínimo,
	// cada botón caía en su propia fila: una columna de 20 px pegada al borde.
	if p.anchoVentana() < ui.CorteSM {
		return ui.PilaBloques(
			ui.Bloque{Obj: ui.AlAnchoFluido(interior, p.tituloPagina(titulo, v)), Margen: tema.Espacio(1)},
			ui.Bloque{Obj: derecha},
		)
	}
	// `min-w-0` del título: parte en líneas en lo que deja lo de la derecha.
	resto := max(interior-derecha.MinSize().Width-tema.Espacio(3), 1)
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: 1, Elastico: 1},
		ui.AlAnchoFluido(resto, p.tituloPagina(titulo, v)), derecha)
}

// reserva guarda el alto de su hijo aunque esté oculto: la pista de la captura aparece al
// entrar en el campo sin empujar lo de debajo (en la web va en absoluto sobre el hueco).
type reserva struct{ alto float32 }

func (r reserva) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(1, r.alto) }
func (r reserva) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}

// anchoApp es el ancho de la ventana de la app, o el de escritorio si aún no hay ninguna.
func anchoApp() float32 {
	for _, w := range fyne.CurrentApp().Driver().AllWindows() {
		if a := w.Canvas().Size().Width; a > 0 {
			return a
		}
	}
	return 1280
}

// columnaPagina es `.notes-col .notes-page`: la columna de lectura centrada, con su
// `px-4 sm:px-6`, `pt-8 max-sm:pt-5` y `pb-10`.
type columnaPagina struct{}

// ancho es el de la ventana: por él van los cortes `sm:` de los dos márgenes, y no por el
// del panel, con el que un teléfono de 393 se llevaba los 24 del escritorio.
func (columnaPagina) ancho(objs []fyne.CanvasObject) float32 {
	ancho := anchoApp()
	for _, o := range objs {
		if c := fyne.CurrentApp().Driver().CanvasForObject(o); c != nil {
			if _, tam := c.InteractiveArea(); tam.Width > 0 {
				ancho = tam.Width
			} else if c.Size().Width > 0 {
				ancho = c.Size().Width
			}
			break
		}
	}
	return ancho
}

func (c columnaPagina) margenX(objs []fyne.CanvasObject) float32 {
	if c.ancho(objs) >= ui.CorteSM {
		return tema.Espacio(6)
	}
	return tema.Espacio(4)
}

func (c columnaPagina) margenArriba(objs []fyne.CanvasObject) float32 {
	if c.ancho(objs) < ui.CorteSM {
		return tema.Espacio(5) // `max-sm:pt-5` (20px)
	}
	return tema.Espacio(8) // `pt-8` (32px)
}

func (c columnaPagina) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*tema.Espacio(4), m.Height+c.margenArriba(objs)+tema.Espacio(10))
}

func (c columnaPagina) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	ancho := min(t.Width, AnchoLectura+2*tema.Espacio(6))
	mx, arr := c.margenX(objs), c.margenArriba(objs)
	objs[0].Move(fyne.NewPos((t.Width-ancho)/2+mx, arr))
	objs[0].Resize(fyne.NewSize(max(ancho-2*mx, 1), max(t.Height-arr, 0)))
}

// paginaDe arma una página de Notepads: el título grande, lo que lleve a su derecha (el
// segmentado de Tareas, «Vaciar la papelera») y el cuerpo, en la columna de lectura.
func paginaDe(titulo string, derecha, cuerpo fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	return container.NewVScroll(cuerpoDePagina(titulo, derecha, cuerpo, v))
}

// cuerpoDePagina es la página sin su desplazador, para la que lo conserva entre repintados.
func cuerpoDePagina(titulo string, derecha, cuerpo fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	e := tema.Texto3XL
	if anchoApp() < ui.CorteSM {
		e = tema.Texto2XL
	}
	cab := []fyne.CanvasObject{lineaTok(titulo, e, ui.SemiNegrita, "text", v)}
	if derecha != nil {
		cab = append(cab, derecha)
	}
	return container.New(columnaPagina{}, container.New(ui.Columna{Hueco: tema.Espacio(5)},
		container.New(&filaElastica{hueco: tema.Espacio(3)}, cab...), cuerpo))
}

// fraseVacia es una página sin nada: una frase en voz baja, sin ilustración.
func fraseVacia(s string, v tema.Variante) fyne.CanvasObject {
	return ui.NuevoParrafo(s, tema.TextoBase, ui.Normal, "text-subtle", v)
}

// filasDePagina apila las filas de una página (`.notes-rows`): un píxel entre ellas y
// sangradas 8 px hacia fuera, para que su texto caiga en el borde de la columna.
func filasDePagina(filas ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: -tema.Espacio(2), Der: -tema.Espacio(2)}, container.New(ui.Columna{Hueco: 1}, filas...))
}

// Las filas de carga de «Tareas» y «Compartidas conmigo» (`rows` de su `SkeletonRows`).
const (
	FilasEsqueletoTareas      = 5
	FilasEsqueletoCompartidas = 4
)

// filasDeCarga son las filas comunes de carga (`<SkeletonRows class="-mx-2">`) de una
// página: sangradas 8 px hacia fuera como las filas de verdad (`filasDePagina`).
func filasDeCarga(n, lineas int) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: -tema.Espacio(2), Der: -tema.Espacio(2)}, ui.NuevasFilasEsqueleto(n, ui.SinDelantero, lineas))
}

// celdaFila es la columna fija del glifo de una fila (`.notes-stream-glyph`, `size-6`).
func celdaFila(dentro fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&celdaGlifo{lado: ColumnaGlifoFila}, dentro)
}

// glifoDeHit es lo que abre la fila de un resultado: el glifo de una tarea o de un
// enlace, y la raya de una cosa para lo demás.
func glifoDeHit(tipo string, v tema.Variante) fyne.CanvasObject {
	if tipo == "todo" || tipo == "link" {
		if d := GlifoDeTipo(tipo); d != "" {
			return celdaFila(Glifo(d, GlifoLista, "text-subtle", v))
		}
	}
	return celdaFila(raya(v))
}

// rotuloGrupo es el rótulo de un grupo dentro de una página (`.notes-group`): en gris y
// con su mayúscula inicial, como un margen escrito a lápiz; no en versalitas.
func rotuloGrupo(s string, v tema.Variante) fyne.CanvasObject {
	return lineaTok(conMayuscula(s), tema.TextoSM, ui.Medio, "text-subtle", v)
}
