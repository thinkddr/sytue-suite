// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"encoding/base64"
	"image/color"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Las tres piezas repetidas del lanzador. Son de ESTA aplicación y no del catálogo
// compartido, igual que en la web: viven en `apps/portal/src/components/Launcher.tsx`
// y no en `packages/ui`. La cáscara sí es la compartida (`ui.Pulsable`).

// ---- La tesela de producto ----

// Medidas de la tesela, del marcado de `TeselaProducto.tsx` y medidas en producción a
// 1280×800 (`inicio.ancho.json`):
//
//	tesela      239,19 × 115,39 · `rounded-lg border p-4 gap-3`
//	marca       40 (`ProductIcon size={40}`)
//	nombre      14/19,25 · 600 · `truncate`
//	descripción 11,375/15,6406 · 400 · `text-sm leading-snug line-clamp-2`
//
// 115,39 = 2 de borde + 28 de `p-4` + 40 + 10,5 de `gap-3` + 19,25 + 15,6406. Sale
// clavado, y por eso la descripción de esas trece teselas cabe en UNA línea.
const (
	// MargenTesela es el `p-4`.
	MargenTesela float32 = 4 * 0.25 * tema.Rem
	// HuecoTesela es el `gap-3` entre la marca y el bloque de texto.
	HuecoTesela float32 = 3 * 0.25 * tema.Rem
	// LineasDescripcion es el `line-clamp-2`.
	LineasDescripcion = 2
)

// La tesela COMPACTA de la forma Marco (`marco:flex-row marco:items-center marco:px-3
// marco:py-2.5` en `TeselaProducto.tsx`): la marca a la izquierda —el `ProductIcon` de 40 al
// 105 %, 42— y, a su derecha, el nombre y la descripción, en UNA línea cada uno.
const (
	// TeselaCompactaPX es el `marco:px-3` y TeselaCompactaPY el `marco:py-2.5`.
	TeselaCompactaPX float32 = 3 * 0.25 * tema.Rem
	TeselaCompactaPY float32 = 2.5 * 0.25 * tema.Rem
	// EscalaMarcaCompacta es el `marco:[&>span:first-child]:scale-105` de la marca.
	EscalaMarcaCompacta float32 = 1.05
	// AltoTeselaCompacta es el borde, el `py-2.5` y la caja de la marca, que es lo más
	// alto de la fila: 62, medido en la web.
	AltoTeselaCompacta float32 = 2*tema.Borde + 2*TeselaCompactaPY + iconos.MarcaLG
)

// # La descripción compacta en el teléfono
//
// En Marco la descripción va en UNA línea (`marco:line-clamp-1`), y a 390 las dos
// columnas dejan unos 90 px al texto: «Archivos y col…», «Documentos de t…» (auditoría
// estética del 2026-11-24). Por debajo de `sm` va en hasta DOS líneas, como en Carril
// (`line-clamp-2`), y la fila crece a lo que pida su tesela más alta.

// AltoTeselaCompactaCon es lo que mide la tesela compacta con la descripción en
// `lineas` líneas: lo de siempre, o lo que pida el texto si pasa de la marca.
func AltoTeselaCompactaCon(lineas int) float32 {
	return max(AltoTeselaCompacta,
		2*tema.Borde+2*TeselaCompactaPY+tema.TextoRaiz.Linea+float32(lineas)*EscalonDescripcion.Linea)
}

// anchoTextoCompacta es lo que deja al texto una tesela compacta de ese ancho.
func anchoTextoCompacta(ancho float32) float32 {
	return max(ancho-2*tema.Borde-2*TeselaCompactaPX-iconos.MarcaLG-HuecoTesela, 0)
}

// LineasCompacta es en cuántas líneas va la descripción de una tesela compacta de ese
// ancho: una y, en el teléfono, hasta dos.
func LineasCompacta(descripcion string, ancho float32, telefono bool) int {
	if !telefono {
		return 1
	}
	return max(min(len(ui.Repartir(descripcion, EscalonDescripcion, ui.Normal, anchoTextoCompacta(ancho))), LineasDescripcion), 1)
}

// colocarTextoCompacta pone el nombre y la descripción de una tesela compacta de `t`:
// centrados en su alto y, si la tesela tiene alto para dos líneas, la descripción en
// las que pida (hasta dos, con «…» en la segunda).
func colocarTextoCompacta(nombre *canvas.Text, desc []*canvas.Text, n, d string, x, cabe, cabeNombre float32, t fyne.Size) {
	lineas := ui.Repartir(d, EscalonDescripcion, ui.Normal, cabe)
	cuantas := 1
	if t.Height >= AltoTeselaCompactaCon(LineasDescripcion)-0.5 {
		cuantas = max(min(len(lineas), LineasDescripcion), 1)
	}
	y := (t.Height - tema.TextoRaiz.Linea - float32(cuantas)*EscalonDescripcion.Linea) / 2
	ui.Truncar(nombre, n, tema.TextoRaiz, ui.SemiNegrita, cabeNombre)
	ui.ColocarTexto(nombre, tema.TextoRaiz, x, y)
	y += tema.TextoRaiz.Linea
	for i, o := range desc {
		if i >= cuantas {
			o.Hide()
			continue
		}
		o.Show()
		texto := d
		if cuantas > 1 {
			texto = lineas[i]
			if i == cuantas-1 && len(lineas) > cuantas {
				texto = juntar(lineas[i:])
			}
		}
		ui.Truncar(o, texto, EscalonDescripcion, ui.Normal, cabe)
		ui.ColocarTexto(o, EscalonDescripcion, x, y)
		y += EscalonDescripcion.Linea
	}
}

// radioTesela es el `rounded-card` de la tesela: un token de forma.
func radioTesela() float32 { return tema.Forma("radius-card") }

// EscalonDescripcion es `text-sm leading-snug`: el tamaño de `text-sm` con el
// interlineado 1,375 que le pone `leading-snug`, y no el 1,125 de la escala. Medido:
// 15,6406, no 15,75. Son 0,11 px por línea, que en una rejilla de tres filas de
// teselas son 0,33 — y es la diferencia entre que la tesela mida 115,39 o 115,5.
var EscalonDescripcion = tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.375 * tema.TextoSM.Tam}

// TeselaApp es el lanzador de un producto: la marca, el nombre corto y la
// descripción. Pulsarla NO abre una pantalla de este binario: le pide al sistema que
// abra la aplicación de ese producto (ver `productos.go`).
type TeselaApp struct {
	ui.Pulsable

	Producto Producto
	// Descripcion ya traducida (`app.<clave>.description`).
	Descripcion string
	// Rotulo es el `aria-label`/`title`: «{name} — {description}».
	Rotulo string
	// Deshabilitada es el `disabled` de la web: una cuenta personal no tiene los productos
	// solo de organizaciones (SyERP, Sytue Web, SyBases). Solo se apaga la marca; el texto
	// conserva su contraste AA (`TeselaProducto.tsx:145-170`).
	Deshabilitada bool
	// RotuloDeshabilitada es «Desactivado», la insignia con borde junto al nombre.
	RotuloDeshabilitada string
	// RotuloAyuda es «Más información» (`launcher.orgOnlyHelp`), NombreAyuda su nombre
	// accesible (`launcher.orgOnlyHelpAria`) y AlAyuda adónde lleva.
	RotuloAyuda string
	NombreAyuda string
	AlAyuda     func()
	// Vecina es la tesela a la que lleva una flecha, Inicio o Fin, o nil. La pone el
	// lanzador, que es quien conoce la rejilla (`navegarProducto` en `Launcher.tsx`).
	Vecina Vecina
	// SinLeer son los avisos sin leer del producto ya escritos («3», «99+»); vacío, sin
	// insignia. Que se oiga lo pone quien crea la tesela, en Rotulo.
	SinLeer string
}

// AyudaSoloOrganizaciones es `ayudaSoloOrganizaciones` de `lib/teselas.ts`: lleva a la
// ficha pública del producto en el sitio de la suite, en el idioma actual (`pages` → `web`).
func AyudaSoloOrganizaciones(clave string, locale i18n.Locale) string {
	seg := clave
	if seg == "pages" {
		seg = "web"
	}
	idioma := ""
	if locale != "" && locale != i18n.Default {
		idioma = "/" + string(locale)
	}
	return "https://www." + api.ApexProd + idioma + "/product/" + url.PathEscape(seg)
}

// Medidas de la insignia con borde y el bloque de texto de una tesela deshabilitada
// (`TeselaProducto.tsx:150-169`).
const (
	insigniaDeshabPX float32 = 1.5 * 0.25 * tema.Rem // `px-1.5`
	insigniaDeshabPY float32 = 0.5 * 0.25 * tema.Rem // `py-0.5`
	huecoDeshab      float32 = 0.5 * 0.25 * tema.Rem // `gap-0.5`
)

func medidaInsigniaDeshab(texto string) fyne.Size {
	w := ui.Medir(texto, tema.TextoXS, ui.Medio).Width + 2*insigniaDeshabPX + 2*tema.Borde
	h := tema.TextoXS.Linea + 2*insigniaDeshabPY + 2*tema.Borde
	return fyne.NewSize(w, h)
}

func sangriaAyudaDeshab() float32 {
	return max((ui.SueloTactil(tema.TextoSM.Linea)-tema.TextoSM.Linea)/2, 0)
}

// Vecina da la tesela a la que lleva una flecha, Inicio o Fin desde `desde`, o nil. La
// galería son las DOS rejillas, la de producto y la de apps conectadas: el destino
// puede ser de cualquiera de las dos (`[data-hub-galeria]` en la web).
type Vecina func(desde fyne.Focusable, tecla fyne.KeyName) fyne.Focusable

// moverEnGaleria atiende las flechas, Inicio y Fin de una tesela con vecinas; devuelve
// false con cualquier otra tecla, o fuera de una galería, para que siga su camino.
// La sobrescritura va en las teselas y no en el `Pulsable` común: fuera de una rejilla
// las flechas tienen que seguir subiendo a la ventana.
func moverEnGaleria(p *ui.Pulsable, yo fyne.Focusable, vecina Vecina, e *fyne.KeyEvent) bool {
	switch e.Name {
	case fyne.KeyLeft, fyne.KeyRight, fyne.KeyUp, fyne.KeyDown, fyne.KeyHome, fyne.KeyEnd:
	default:
		return false
	}
	if vecina == nil {
		return false
	}
	// Como el `preventDefault` de la web: sin destino (borde de la galería), la tecla
	// se consume igual y el foco no se mueve.
	if d := vecina(yo, e.Name); d != nil && d != yo {
		if c := p.Lienzo(); c != nil {
			c.Focus(d)
		}
	}
	return true
}

var _ fyne.Widget = (*TeselaApp)(nil)

// NuevaTeselaApp crea la tesela.
func NuevaTeselaApp(p Producto, descripcion, rotulo string, alPulsar func()) *TeselaApp {
	t := &TeselaApp{Producto: p, Descripcion: descripcion, Rotulo: rotulo}
	t.Nombre = rotulo
	t.AlPulsar = alPulsar
	t.ExtendBaseWidget(t)
	return t
}

// AccessibilityLabel es el `aria-label` de la web, que junta nombre y descripción: un
// lector de pantalla que solo diga «Mail» no dice a dónde lleva.
func (t *TeselaApp) AccessibilityLabel() string { return t.Rotulo }

// TypedKey mueve el foco entre las teselas con las flechas, Inicio y Fin, como el
// `onKeyDown={navegarProducto}` de la web. Lo demás (Intro, Escape…) lo sigue
// atendiendo el `Pulsable`.
func (t *TeselaApp) TypedKey(e *fyne.KeyEvent) {
	if !moverEnGaleria(&t.Pulsable, t, t.Vecina, e) {
		t.Pulsable.TypedKey(e)
	}
}

// AltoTesela es lo que ocupa una tesela cuya descripción se reparte en `lineas`.
func AltoTesela(lineas int) float32 {
	return 2*tema.Borde + 2*MargenTesela + iconos.MarcaLG + HuecoTesela +
		tema.TextoRaiz.Linea + float32(lineas)*EscalonDescripcion.Linea
}

// LineasDe es en cuántas líneas cae la descripción dentro de una tesela de ese ancho,
// con el tope de `line-clamp-2`.
func LineasDe(descripcion string, ancho float32) int {
	cabe := ancho - 2*tema.Borde - 2*MargenTesela
	return min(len(ui.Repartir(descripcion, EscalonDescripcion, ui.Normal, cabe)), LineasDescripcion)
}

// AltoEn es lo que ocupa la tesela a un ancho de columna dado (en Marco o en Carril).
// Las deshabilitadas no truncan el motivo y reservan el enlace «Más información» (44 px
// en táctil), como `TeselaProducto.tsx:150-169`.
func (t *TeselaApp) AltoEn(ancho float32, telefono bool) float32 {
	if !t.Deshabilitada {
		if tema.EsMarco() {
			return AltoTeselaCompactaCon(LineasCompacta(t.Descripcion, ancho, telefono))
		}
		return AltoTesela(LineasDe(t.Descripcion, ancho))
	}
	cabe := max(ancho-2*tema.Borde-2*MargenTesela, 0)
	if tema.EsMarco() {
		cabe = anchoTextoCompacta(ancho)
	}
	hCabeza := tema.TextoRaiz.Linea
	if t.RotuloDeshabilitada != "" {
		hCabeza = max(hCabeza, medidaInsigniaDeshab(t.RotuloDeshabilitada).Height)
	}
	nMotivo := 1
	if cabe > 0 {
		nMotivo = max(len(ui.Repartir(t.Descripcion, EscalonDescripcion, ui.Normal, cabe)), 1)
	}
	bloque := hCabeza + huecoDeshab + float32(nMotivo)*EscalonDescripcion.Linea
	if t.RotuloAyuda != "" {
		bloque += huecoDeshab + ui.SueloTactil(tema.TextoSM.Linea)
	}
	if tema.EsMarco() {
		return max(AltoTeselaCompacta, 2*tema.Borde+2*TeselaCompactaPY+bloque)
	}
	return 2*tema.Borde + 2*MargenTesela + iconos.MarcaLG + HuecoTesela + bloque
}

// CreateRenderer construye la tesela. Solo primitivas y piezas de `iconos` (y el enlace
// «Más información» en las deshabilitadas).
func (t *TeselaApp) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &teselaRenderer{
		t:      t,
		v:      v,
		sombra: ui.NuevaSombra(tema.SombraSM, radioTesela()).SinInterior(),
		caja:   ui.NuevaCaja(t.relleno(v), t.borde(v), radioTesela()).ConTrazo(),
		aro:    ui.NuevoAro(radioTesela(), ui.SinHueco, v),
		marca:  iconos.Marca(t.Producto.Marca, iconos.MarcaLG, v),
		nombre: ui.Texto(t.Producto.NombreCorto(), tema.TextoRaiz, ui.SemiNegrita, t.tintaNombre(v)),
	}
	r.marca.Apagar(t.Deshabilitada) // `opacity-50 grayscale` solo en la marca
	// La sombra, la primera: va detrás del relleno, como en `ui.Tarjeta`.
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.marca.Objeto(), r.nombre)
	if t.SinLeer != "" {
		r.anilloSinLeer = canvas.NewRectangle(color.Transparent)
		r.pildoraSinLeer = canvas.NewRectangle(color.Transparent)
		r.textoSinLeer = ui.Texto(t.SinLeer, tema.TextoXS, ui.SemiNegrita, color.NRGBA{255, 255, 255, 255})
		r.objetos = append(r.objetos, r.anilloSinLeer, r.pildoraSinLeer, r.textoSinLeer)
	}
	if t.Deshabilitada {
		r.motivo = ui.NuevoParrafo(t.Descripcion, EscalonDescripcion, ui.Normal, "text-muted", v)
		r.objetos = append(r.objetos, r.motivo)
		if t.RotuloDeshabilitada != "" {
			// `text-text-muted bg-bg-subtle border-border shrink-0 rounded border px-1.5 py-0.5 text-xs font-medium`
			r.cajaInsignia = ui.NuevaCaja(tema.Color("bg-subtle", v), ui.BordeSobre("border", "bg-subtle", v), tema.RadioSM).ConTrazo()
			r.textoInsignia = ui.Texto(t.RotuloDeshabilitada, tema.TextoXS, ui.Medio, tema.Color("text-muted", v))
			r.objetos = append(r.objetos, r.cajaInsignia.Objetos()...)
			r.objetos = append(r.objetos, r.textoInsignia)
		}
		if t.RotuloAyuda != "" {
			r.ayuda = ui.NuevoEnlace(t.RotuloAyuda, tema.TextoSM, ui.Medio, "primary-text", t.AlAyuda)
			if t.NombreAyuda != "" {
				r.ayuda.Nombre = t.NombreAyuda
			}
			r.ayuda.Sangria = sangriaAyudaDeshab()
			r.objetos = append(r.objetos, r.ayuda)
		}
	} else {
		for range LineasDescripcion {
			d := ui.Texto("", EscalonDescripcion, ui.Normal, t.tinta(v, "text-muted"))
			r.desc = append(r.desc, d)
			r.objetos = append(r.objetos, d)
		}
	}
	r.Refresh()
	return r
}

// tinta devuelve el color del token a plena opacidad: en una tesela deshabilitada lo que
// se apaga es SOLO la marca, nunca el texto ni la tarjeta (`TeselaProducto.tsx:145-149`).
func (t *TeselaApp) tinta(v tema.Variante, token string) color.NRGBA {
	return tema.Color(token, v)
}

func (t *TeselaApp) tintaNombre(v tema.Variante) color.NRGBA {
	if t.Deshabilitada {
		return tema.Color("text-muted", v)
	}
	return tema.Color("text", v)
}

// Cada acceso es una tarjeta de recurso (`.hub-product-card`): la superficie blanca,
// despegada del lienzo con `shadow-sm`, y el color de la marca solo en su icono —la
// tesela del producto ya es un relleno sólido—. Fue la marca al 12 % sobre la superficie
// hasta la forma Carril.
func (t *TeselaApp) fondo(v tema.Variante) color.NRGBA {
	return tema.Color("surface", v)
}

// relleno es siempre la superficie a plena opacidad (sin aplanar al 40 % las deshabilitadas).
func (t *TeselaApp) relleno(v tema.Variante) color.NRGBA {
	return t.fondo(v)
}

func (t *TeselaApp) borde(v tema.Variante) color.NRGBA {
	// `border-border-subtle` y, con el puntero encima, `hover:border-border-strong`: la
	// regla de `.hub-product-card` ya no fija el borde y el hover vuelve a aplicarse
	// (la tarjeta apagada no lo lleva, pero conserva su borde íntegro).
	nombre := "border-subtle"
	if t.Encima() && !t.Deshabilitada {
		nombre = "border-strong"
	}
	return tokens.SobreConAlfa(tokens.Crudo(nombre, v), t.fondo(v))
}

type teselaRenderer struct {
	t             *TeselaApp
	v             tema.Variante
	sombra        *ui.Sombra
	caja          *ui.Caja
	aro           *ui.Aro
	marca         *iconos.Dibujo
	nombre        *canvas.Text
	desc          []*canvas.Text
	motivo        *ui.Parrafo
	cajaInsignia  *ui.Caja
	textoInsignia *canvas.Text
	ayuda         *ui.Enlace
	// La insignia de avisos sin leer: su píldora, el anillo de superficie que la separa de
	// la marca y el número. nil sin avisos.
	anilloSinLeer, pildoraSinLeer *canvas.Rectangle
	textoSinLeer                  *canvas.Text
	objetos                       []fyne.CanvasObject
}

// Medidas de la insignia (`absolute -top-1 -right-1 min-w-5 px-1 leading-5 ring-2`).
const (
	ladoSinLeer   float32 = 5 * 0.25 * tema.Rem
	saleSinLeer   float32 = 0.25 * tema.Rem
	anilloSinLeer float32 = 2
)

// colocarSinLeer la pone en la esquina de arriba a la derecha de la marca, que está en (x, y).
func (r *teselaRenderer) colocarSinLeer(x, y float32) {
	if r.textoSinLeer == nil {
		return
	}
	texto := ui.Medir(r.t.SinLeer, tema.TextoXS, ui.SemiNegrita).Width
	m := fyne.NewSize(max(texto+2*saleSinLeer, ladoSinLeer), ladoSinLeer)
	x, y = x+iconos.MarcaLG+saleSinLeer-m.Width, y-saleSinLeer
	r.pildoraSinLeer.Move(fyne.NewPos(x, y))
	r.pildoraSinLeer.Resize(m)
	r.pildoraSinLeer.CornerRadius = m.Height / 2
	r.anilloSinLeer.Move(fyne.NewPos(x-anilloSinLeer, y-anilloSinLeer))
	r.anilloSinLeer.Resize(m.AddWidthHeight(2*anilloSinLeer, 2*anilloSinLeer))
	r.anilloSinLeer.CornerRadius = m.Height/2 + anilloSinLeer
	ui.ColocarTexto(r.textoSinLeer, tema.TextoXS, x+(m.Width-texto)/2, y+(m.Height-tema.TextoXS.Linea)/2)
}

// MinSize es la medida declarada. La rejilla la estira al ancho de columna y al alto
// de la fila (`h-full`), así que el mínimo solo manda cuando no hay rejilla.
func (r *teselaRenderer) MinSize() fyne.Size {
	if r.t.Deshabilitada {
		return fyne.NewSize(0, r.t.AltoEn(r.t.Size().Width, false))
	}
	if tema.EsMarco() {
		return fyne.NewSize(0, AltoTeselaCompacta)
	}
	return fyne.NewSize(0, AltoTesela(LineasDescripcion))
}

func (r *teselaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *teselaRenderer) Destroy()                     {}

// colocarInsignia pone el rótulo «Desactivado» en su caja con borde a la derecha de la
// cabecera y devuelve cuánto ancho resta al nombre.
func (r *teselaRenderer) colocarInsignia(xDer, yCabeza, hCabeza float32) float32 {
	if r.cajaInsignia == nil || r.textoInsignia == nil {
		return 0
	}
	m := medidaInsigniaDeshab(r.t.RotuloDeshabilitada)
	ix := max(xDer-m.Width, 0)
	iy := yCabeza + (hCabeza-m.Height)/2
	ui.MoverCaja(r.cajaInsignia, fyne.NewPos(ix, iy), m)
	ui.ColocarTexto(r.textoInsignia, tema.TextoXS, ix+tema.Borde+insigniaDeshabPX, iy+tema.Borde+insigniaDeshabPY)
	return m.Width + 0.25*tema.Rem
}

// colocarBloqueDeshabilitada coloca cabecera (nombre + insignia), motivo completo y enlace
// «Más información» (con suelo táctil de 44 px) en el bloque [x, x+cabe] empezando en y.
func (r *teselaRenderer) colocarBloqueDeshabilitada(x, y, cabe float32) {
	hCabeza := tema.TextoRaiz.Linea
	if r.cajaInsignia != nil {
		hCabeza = max(hCabeza, medidaInsigniaDeshab(r.t.RotuloDeshabilitada).Height)
	}
	reservado := r.colocarInsignia(x+cabe, y, hCabeza)
	ui.Truncar(r.nombre, r.t.Producto.NombreCorto(), tema.TextoRaiz, ui.SemiNegrita, max(cabe-reservado, 0))
	ui.ColocarTexto(r.nombre, tema.TextoRaiz, x, y+(hCabeza-tema.TextoRaiz.Linea)/2)
	y += hCabeza + huecoDeshab

	if r.motivo != nil {
		hm := ui.AltoParrafo(r.motivo, cabe)
		r.motivo.Move(fyne.NewPos(x, y))
		r.motivo.Resize(fyne.NewSize(cabe, hm))
		y += hm
	}
	if r.ayuda != nil {
		y += huecoDeshab
		r.ayuda.Sangria = sangriaAyudaDeshab()
		ma := ui.MedidaEnlace(r.ayuda)
		r.ayuda.Move(fyne.NewPos(x, y))
		r.ayuda.Resize(fyne.NewSize(min(ma.Width, cabe), ma.Height))
	}
}

func (r *teselaRenderer) altoBloqueDeshabilitada(cabe float32) float32 {
	hCabeza := tema.TextoRaiz.Linea
	if r.cajaInsignia != nil {
		hCabeza = max(hCabeza, medidaInsigniaDeshab(r.t.RotuloDeshabilitada).Height)
	}
	hm := EscalonDescripcion.Linea
	if r.motivo != nil && cabe > 0 {
		hm = ui.AltoParrafo(r.motivo, cabe)
	}
	alto := hCabeza + huecoDeshab + hm
	if r.ayuda != nil {
		alto += huecoDeshab + ui.SueloTactil(tema.TextoSM.Linea)
	}
	return alto
}

// colocarCompacta es la tesela de Marco: la marca a la izquierda y, centrados en su
// alto (`items-center`), el nombre y la descripción, en una línea o, en el teléfono, en
// hasta dos (colocarTextoCompacta).
func (r *teselaRenderer) colocarCompacta(t fyne.Size) {
	x := tema.Borde + TeselaCompactaPX
	// `scale-105`: la marca crece desde su centro y no mueve lo de al lado.
	crece := iconos.MarcaLG * (EscalaMarcaCompacta - 1) / 2
	r.marca.Colocar(x-crece, (t.Height-iconos.MarcaLG)/2-crece, iconos.MarcaLG*EscalaMarcaCompacta)
	r.colocarSinLeer(x, (t.Height-iconos.MarcaLG)/2)
	x += iconos.MarcaLG + HuecoTesela
	cabe := max(t.Width-x-TeselaCompactaPX-tema.Borde, 0)
	if r.t.Deshabilitada {
		y := (t.Height - r.altoBloqueDeshabilitada(cabe)) / 2
		r.colocarBloqueDeshabilitada(x, y, cabe)
		return
	}
	colocarTextoCompacta(r.nombre, r.desc, r.t.Producto.NombreCorto(), r.t.Descripcion, x, cabe, cabe, t)
}

// Layout coloca marca, nombre, insignia y descripción, de arriba abajo
// (`flex-col items-start`), o en fila en la forma Marco.
func (r *teselaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, r.v)
	r.caja.Redimensionar(t)
	if t.Width <= 0 {
		return
	}
	if tema.EsMarco() {
		r.colocarCompacta(t)
		return
	}
	x := tema.Borde + MargenTesela
	y := tema.Borde + MargenTesela
	cabe := max(t.Width-2*x, 0)
	r.marca.Colocar(x, y, iconos.MarcaLG)
	r.colocarSinLeer(x, y)
	y += iconos.MarcaLG + HuecoTesela
	if r.t.Deshabilitada {
		r.colocarBloqueDeshabilitada(x, y, cabe)
		return
	}

	ui.Truncar(r.nombre, r.t.Producto.NombreCorto(), tema.TextoRaiz, ui.SemiNegrita, cabe)
	ui.ColocarTexto(r.nombre, tema.TextoRaiz, x, y)
	y += tema.TextoRaiz.Linea

	lineas := ui.Repartir(r.t.Descripcion, EscalonDescripcion, ui.Normal, cabe)
	for i, d := range r.desc {
		if i >= len(lineas) || i >= LineasDescripcion {
			d.Hide()
			continue
		}
		d.Show()
		// La ÚLTIMA línea del `line-clamp-2` se trunca con puntos suspensivos si
		// todavía queda texto por debajo, que es lo que hace `-webkit-line-clamp`.
		texto := lineas[i]
		if i == LineasDescripcion-1 && len(lineas) > LineasDescripcion {
			texto = juntar(lineas[i:])
		}
		ui.Truncar(d, texto, EscalonDescripcion, ui.Normal, cabe)
		ui.ColocarTexto(d, EscalonDescripcion, x, y)
		y += EscalonDescripcion.Linea
	}
}

// Refresh repinta con el estado del puntero y del foco.
func (r *teselaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.v = v
	r.sombra.CambiarRadio(radioTesela()) // la forma se cambia en caliente
	r.caja.CambiarRadio(radioTesela())
	r.aro.CambiarRadio(radioTesela())
	r.caja.Pintar(r.t.relleno(v), r.t.borde(v))
	r.aro.Pintar(v)
	r.aro.Ver(r.t.Enfocado())
	r.marca.Apagar(r.t.Deshabilitada)
	r.marca.Tenir("product-tile-ring", v)
	r.nombre.Color = r.t.tintaNombre(v)
	r.nombre.Refresh()
	if r.textoSinLeer != nil {
		r.anilloSinLeer.FillColor, r.pildoraSinLeer.FillColor = tema.Color("surface", v), tema.Color("danger", v)
		r.anilloSinLeer.Refresh()
		r.pildoraSinLeer.Refresh()
	}
	for _, d := range r.desc {
		d.Color = r.t.tinta(v, "text-muted")
		d.Refresh()
	}
	if r.motivo != nil {
		r.motivo.Tinta = tema.Color("text-muted", v)
		r.motivo.Refresh()
	}
	if r.cajaInsignia != nil && r.textoInsignia != nil {
		r.cajaInsignia.Pintar(tema.Color("bg-subtle", v), ui.BordeSobre("border", "bg-subtle", v))
		r.textoInsignia.Color = tema.Color("text-muted", v)
		r.textoInsignia.Refresh()
	}
	if r.ayuda != nil {
		r.ayuda.Sangria = sangriaAyudaDeshab()
		r.ayuda.Refresh()
	}
	r.Layout(r.t.Size())
}

// juntar pega las líneas que sobran del `line-clamp` en una sola, para que el
// truncado las considere: sin esto, la última línea acabaría sin puntos suspensivos
// aunque quede texto detrás.
func juntar(lineas []string) string {
	var out strings.Builder
	out.WriteString(lineas[0])
	for _, l := range lineas[1:] {
		out.WriteString(" " + l)
	}
	return out.String()
}

// ---- La tesela de una aplicación conectada ----

// La tesela de una aplicación de terceros (`TeselaConectada` de `TeselaProducto.tsx`) es
// la de producto: la misma caja, las mismas medidas, la forma compacta de Marco y su
// sitio en las flechas. Iba con caja propia —`rounded-lg border-border`, un cuadro de 42
// y sin forma compacta— y, al lado de las propias, se leía como de otro sitio.
//
// Su marca es un distintivo NEUTRO con la geometría de `ProductIcon size={40}` (de 4 a
// 36, radio del 22,5 %): el logotipo lo pone un tercero y su forma es impredecible, así
// que va dentro, a 20, sin teñirlo con el color de la app. Sin icono, la inicial del
// nombre sobre ese neutro, en vez de una caja gris vacía.
const (
	// LadoIconoConectada es el `<img width={20} height={20}>` dentro del distintivo.
	LadoIconoConectada float32 = 20
	// MargenDistintivo y RadioDistintivo son el `inset: 4px` y el `border-radius: 9px`
	// del distintivo sobre su caja de 40 (los de `ProductIcon`), en proporción.
	MargenDistintivo = 0.1
	RadioDistintivo  = 0.225
)

// TeselaConectada es el lanzador de una aplicación conectada por la organización.
// Pulsarla abre su dirección de lanzamiento en el navegador (`target="_blank"`).
type TeselaConectada struct {
	ui.Pulsable

	App api.AppConectada
	// Rotulo es el `aria-label`/`title`: «{name} — {description}».
	Rotulo string
	// Vecina es la de `TeselaApp`: la pone el lanzador, y la galería es una sola.
	Vecina Vecina
}

var _ fyne.Widget = (*TeselaConectada)(nil)

// NuevaTeselaConectada crea la tesela.
func NuevaTeselaConectada(a api.AppConectada, rotulo string, alPulsar func()) *TeselaConectada {
	t := &TeselaConectada{App: a, Rotulo: rotulo}
	t.Nombre, t.AlPulsar = rotulo, alPulsar
	t.ExtendBaseWidget(t)
	return t
}

// AccessibilityLabel junta nombre y descripción, como la de producto.
func (t *TeselaConectada) AccessibilityLabel() string { return t.Rotulo }

// TypedKey: las flechas, Inicio y Fin recorren la galería entera, como la de producto.
func (t *TeselaConectada) TypedKey(e *fyne.KeyEvent) {
	if !moverEnGaleria(&t.Pulsable, t, t.Vecina, e) {
		t.Pulsable.TypedKey(e)
	}
}

// InicialDe es la letra de reserva de una app sin icono: la primera LETRA, en
// mayúscula (`inicialDe` de la web: «écija» da «É» y no medio carácter).
func InicialDe(nombre string) string {
	for _, r := range strings.TrimSpace(nombre) {
		return strings.ToUpper(string(r))
	}
	return "?"
}

// iconoDe convierte el `data:image/svg+xml;base64,…` del manifiesto en un dibujo, con
// las mismas correcciones de `oksvg` que las marcas de la suite (`iconos.DeSVGAjeno`) y
// encajado sin deformar en su cuadro, como el `<img width=20 height=20>` de la web. Sin
// icono, o con uno que no se deja leer, nil: la tesela pone la inicial.
func iconoDe(a api.AppConectada) *iconos.Dibujo {
	const prefijo = "data:image/svg+xml;base64,"
	if !strings.HasPrefix(a.IconURL, prefijo) {
		return nil
	}
	svg, err := base64.StdEncoding.DecodeString(a.IconURL[len(prefijo):])
	if err != nil || len(svg) == 0 {
		return nil
	}
	d, ok := iconos.DeSVGAjeno(svg, LadoIconoConectada)
	if !ok {
		return nil
	}
	return d
}

// CreateRenderer compone la caja de la tesela de producto, el distintivo con su imagen
// o su inicial, el nombre y la descripción.
func (t *TeselaConectada) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &teselaConectadaRenderer{
		t:          t,
		v:          v,
		sombra:     ui.NuevaSombra(tema.SombraSM, radioTesela()).SinInterior(),
		caja:       ui.NuevaCaja(tema.Color("surface", v), t.borde(v), radioTesela()).ConTrazo(),
		aro:        ui.NuevoAro(radioTesela(), ui.SinHueco, v),
		distintivo: canvas.NewRectangle(tema.Color("bg-subtle", v)),
		nombre:     ui.Texto(t.App.Name, tema.TextoRaiz, ui.SemiNegrita, tema.Color("text", v)),
	}
	r.distintivo.StrokeColor = tema.Color("border-subtle", v)
	r.distintivo.StrokeWidth = tema.Borde
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.distintivo)
	if d := iconoDe(t.App); d != nil {
		r.icono = d
		r.objetos = append(r.objetos, d.Objeto())
	} else {
		r.inicial = ui.Texto(InicialDe(t.App.Name), tema.TextoRaiz, ui.SemiNegrita,
			tema.Color("text-muted", v))
		r.objetos = append(r.objetos, r.inicial)
	}
	r.objetos = append(r.objetos, r.nombre)
	for range LineasDescripcion {
		d := ui.Texto("", EscalonDescripcion, ui.Normal, tema.Color("text-muted", v))
		r.desc = append(r.desc, d)
		r.objetos = append(r.objetos, d)
	}
	return r
}

// borde es el de la tesela de producto: `border-border-subtle` y, con el puntero
// encima, `hover:border-border-strong`.
func (t *TeselaConectada) borde(v tema.Variante) color.NRGBA {
	nombre := "border-subtle"
	if t.Encima() {
		nombre = "border-strong"
	}
	return tokens.SobreConAlfa(tokens.Crudo(nombre, v), tema.Color("surface", v))
}

type teselaConectadaRenderer struct {
	t          *TeselaConectada
	v          tema.Variante
	sombra     *ui.Sombra
	caja       *ui.Caja
	aro        *ui.Aro
	distintivo *canvas.Rectangle
	icono      *iconos.Dibujo
	inicial    *canvas.Text
	nombre     *canvas.Text
	desc       []*canvas.Text
	objetos    []fyne.CanvasObject
}

// MinSize es el de la tesela de producto: las dos rejillas miden lo mismo.
func (r *teselaConectadaRenderer) MinSize() fyne.Size {
	if tema.EsMarco() {
		return fyne.NewSize(0, AltoTeselaCompacta)
	}
	return fyne.NewSize(0, AltoTesela(LineasDescripcion))
}
func (r *teselaConectadaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *teselaConectadaRenderer) Destroy()                     {}

// colocarMarca pone el distintivo en la caja de la marca de lado `lado` con su esquina
// en (x, y), y dentro, centrados, el icono o la inicial.
func (r *teselaConectadaRenderer) colocarMarca(x, y, lado float32) {
	m := lado * MargenDistintivo
	r.distintivo.CornerRadius = lado * RadioDistintivo
	r.distintivo.Move(fyne.NewPos(x+m, y+m))
	r.distintivo.Resize(fyne.NewSize(lado-2*m, lado-2*m))
	cx, cy := x+lado/2, y+lado/2
	if r.icono != nil {
		// `xMidYMid`: el dibujo ya encajado, centrado, y con el `scale-105` de Marco.
		tam := r.icono.Medida()
		esc := lado / iconos.MarcaLG
		tam = fyne.NewSize(tam.Width*esc, tam.Height*esc)
		r.icono.ColocarCaja(cx-tam.Width/2, cy-tam.Height/2, tam)
	}
	if r.inicial != nil {
		w := ui.Medir(r.inicial.Text, tema.TextoRaiz, ui.SemiNegrita).Width
		ui.ColocarTexto(r.inicial, tema.TextoRaiz, cx-w/2, cy-tema.TextoRaiz.Linea/2)
	}
}

// colocarCompacta es la de `teselaRenderer`: marca a la izquierda, nombre y
// descripción (colocarTextoCompacta).
func (r *teselaConectadaRenderer) colocarCompacta(t fyne.Size) {
	x := tema.Borde + TeselaCompactaPX
	crece := iconos.MarcaLG * (EscalaMarcaCompacta - 1) / 2
	r.colocarMarca(x-crece, (t.Height-iconos.MarcaLG)/2-crece, iconos.MarcaLG*EscalaMarcaCompacta)
	x += iconos.MarcaLG + HuecoTesela
	cabe := max(t.Width-x-TeselaCompactaPX-tema.Borde, 0)
	colocarTextoCompacta(r.nombre, r.desc, r.t.App.Name, r.t.App.Description, x, cabe, cabe, t)
}

func (r *teselaConectadaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, r.v)
	r.caja.Redimensionar(t)
	if tema.EsMarco() {
		r.colocarCompacta(t)
		return
	}
	x, y := tema.Borde+MargenTesela, tema.Borde+MargenTesela
	cabe := t.Width - 2*x
	r.colocarMarca(x, y, iconos.MarcaLG)
	y += iconos.MarcaLG + HuecoTesela
	ui.Truncar(r.nombre, r.t.App.Name, tema.TextoRaiz, ui.SemiNegrita, cabe)
	ui.ColocarTexto(r.nombre, tema.TextoRaiz, x, y)
	y += tema.TextoRaiz.Linea
	lineas := ui.Repartir(r.t.App.Description, EscalonDescripcion, ui.Normal, cabe)
	for i, d := range r.desc {
		if i >= len(lineas) {
			d.Hide()
			continue
		}
		d.Show()
		texto := lineas[i]
		if i == LineasDescripcion-1 && len(lineas) > LineasDescripcion {
			texto = juntar(lineas[i:])
		}
		ui.Truncar(d, texto, EscalonDescripcion, ui.Normal, cabe)
		ui.ColocarTexto(d, EscalonDescripcion, x, y)
		y += EscalonDescripcion.Linea
	}
}

// Refresh repinta con el tema, la forma, el puntero y el foco, como la de producto.
func (r *teselaConectadaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.v = v
	r.sombra.CambiarRadio(radioTesela())
	r.caja.CambiarRadio(radioTesela())
	r.aro.CambiarRadio(radioTesela())
	r.caja.Pintar(tema.Color("surface", v), r.t.borde(v))
	r.aro.Pintar(v)
	r.aro.Ver(r.t.Enfocado())
	r.distintivo.FillColor = tema.Color("bg-subtle", v)
	r.distintivo.StrokeColor = tema.Color("border-subtle", v)
	r.distintivo.Refresh()
	if r.inicial != nil {
		r.inicial.Color = tema.Color("text-muted", v)
		r.inicial.Refresh()
	}
	r.nombre.Color = tema.Color("text", v)
	r.nombre.Refresh()
	for _, d := range r.desc {
		d.Color = tema.Color("text-muted", v)
		d.Refresh()
	}
	r.Layout(r.t.Size())
}
