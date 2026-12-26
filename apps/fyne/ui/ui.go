// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ui son los widgets PROPIOS de la suite para Fyne.
//
// # El patrón. Léelo entero antes de escribir el segundo widget
//
// Fyne no está pensado para paridad a píxel: trae un juego de widgets con tema propio y
// escalado por densidad. Llegar al píxel con `widget.Button` y `theme.Size()` no se
// puede, y no por falta de maña. Lo que sí se puede —medido, no supuesto— es bajar al
// `fyne.CanvasObject` y gobernar la geometría nosotros. Eso es este paquete.
//
// Seis reglas. Las cuatro primeras salen de medir Fyne v2.8.1 el 2026-09-21 con el
// pintor de software; la quinta y la sexta, de cómo se rompe lo que no se mide.
//
//  1. **Solo primitivas.** Un widget de la suite se compone de `canvas.Rectangle`,
//     `canvas.Text`, `canvas.Image`, `canvas.Line` y otros widgets de ESTE paquete.
//     Nunca `widget.Button`, `widget.Label` ni `container.NewVBox`: cada uno trae su
//     propio relleno sacado del tema y su propio redondeo, y entonces la medida final
//     la decide Fyne.
//
//  2. **La medida se declara una vez y es pública.** Cada widget tiene una función
//     `MedidaX(...) fyne.Size` que devuelve exactamente lo que el widget va a ocupar.
//     El `MinSize()` del renderer la llama a ella; el guardián compara contra ella Y
//     contra los píxeles pintados. Calcular la medida en dos sitios es cómo se acaba
//     con un widget que dice 32 y pinta 33.
//
//  3. **Los decimales de la web se escriben tal cual y NO se redondean.** Fyne
//     cuantiza al píxel de DISPOSITIVO, así que lo que a ×1 sale medio píxel largo, a
//     ×2 —Retina, HiDPI, cualquier teléfono— sale exacto: 31,5 son 63 filas clavadas.
//     Redondear en nuestro código congela a ×1 un error que la pantalla arregla sola.
//     Los guardianes miden a ×2, que es donde se ve si la cuenta es correcta. Detalle
//     en `tema/medidas.go`.
//
//  4. **El borde no es un trazo.** `canvas.Rectangle.StrokeWidth = 1` pinta el trazo
//     CENTRADO en el contorno, así que reparte su cobertura entre dos filas y sale a
//     media fuerza: medido, (240,242,243) donde la web pone (227,230,232) — el mismo
//     síntoma que tuvo Gio por otra causa. Un borde es un rectángulo RELLENO del color
//     del borde con el radio pedido, y encima el relleno a un píxel por dentro. Eso es
//     `Caja`, y hay que usarla.
//
//     Y hay otra razón, medida el 2026-10-05: ese «centrado» es del pintor de SOFTWARE,
//     el de los tests. El de GL pinta el trazo por DENTRO de la caja, así que un trazo
//     sale en un sitio en el guardián y en otro en la ventana. Le pasó al aro de foco
//     abierto (ver `Aro`): lo que se traza no lo protege ningún test.
//
//  5. **Colores por token, nunca por `fyne.Theme`.** `tema.Color("border-strong", v)`.
//     El mapa de Fyne tiene cuarenta nombres y la hoja ciento cincuenta.
//
//  6. **Un widget nuevo llega con su guardián**, y el guardián compara con el número
//     MEDIDO en producción, no con lo que calcula el propio widget. Un test que compara
//     la implementación consigo misma pasa siempre. Ver `boton_test.go`, que es el
//     ejemplo a copiar: mide la caja declarada, la caja pintada y el color del píxel
//     del borde.
//
//  7. **`CreateRenderer` termina llamando a `r.Refresh()`.** Fyne NO llama al `Refresh`
//     del renderer antes del primer pintado: llama a `Layout` y pinta lo que haya. Un
//     renderer que nazca a medias —un color todavía a cero, un hijo que solo se
//     materializa al repintar— sale INVISIBLE, y se arregla solo en cuanto algo toque
//     la pantalla, que es lo que hace que no se note en una sesión de desarrollo.
//
//     No es teórico: le pasó a DOS widgets del catálogo a la vez. `Pestana` nacía con
//     el rótulo en `color.NRGBA{}` y pintaba **0 píxeles** de tinta recién montada
//     (1 623 tras un `Refresh`). Y `Entrada` no pintaba su MARCA DE AGUA —2 324 píxeles
//     con ella y sin ella, ni uno del rótulo— porque `widget.Entry` solo la materializa
//     en su propio `Refresh`; eso es todo campo de búsqueda de la suite.
//
//     Lo vigila `TestNingunWidgetNaceInvisible`, que monta cada widget del catálogo,
//     lo pinta SIN repintar y compara con lo que pinta después de un `Refresh`.
//
// # El techo tipográfico, y por qué ya no está
//
// El conformador que usan Fyne y Gio (github.com/go-text/typesetting) escalaba la
// fuente a `ceil(tamaño)` antes de colocar un glifo, así que los tamaños fraccionarios
// de la escala de la web no existían: `text-base` (12,25 px) se conformaba como 13 y
// cada rótulo salía un +6,12 % más ancho, a ×1 igual que a ×2. Lo quita un `replace` a
// un fork de una línea; está explicado en `apps/fyne/go.mod` y en el ADR 0048, y lo
// vigila `TestElConformadorNoRedondea`.
//
// Lo que queda por debajo es el redondeo de harfbuzz a 1/64 px por glifo —medido, 0,23 %
// en el peor caso— y que el pintor pone el origen de cada tirada en un píxel de
// dispositivo entero.
package ui

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Peso es el `font-weight` de la web. Fyne solo distingue negrita en `fyne.TextStyle`,
// así que los pesos intermedios se piden por `FontSource`, que es lo que hacen Texto y
// Medir.
type Peso uint8

// Los cuatro pesos que usa la suite (`font-normal`, `font-medium`, `font-semibold`,
// `font-bold`), y dos CARAS que no son un peso pero se piden igual: `italic` y
// `font-mono`, las dos en su peso normal.
//
// ponytail: van en Peso y no en un eje aparte porque lo único que decide un peso es qué
// fichero de letra se usa (Peso.Cara), y medir, repartir, truncar y pintar ya pasan por
// ahí: con unas constantes más, `ui.Texto`, `ui.Parrafo` y `ui.Repartir` las admiten sin
// tocarlos.
const (
	Normal Peso = iota
	Medio
	SemiNegrita
	Negrita
	// Cursiva es `italic` (la cursiva de verdad de la familia, no una inclinada).
	Cursiva
	// Mono es `font-mono` (JetBrains Mono).
	Mono
	// ExtraNegrita es el 800 (`font-extrabold`). La letra de la interfaz acaba en 700, así
	// que se pinta con la negra (ver tema.ExtraNegra); se conserva como peso porque el
	// número existe en la web. Va detrás de los demás para no mover sus valores.
	ExtraNegrita
	// Los pesos del CONTENIDO de un documento: los mismos cuatro y la cursiva, con la
	// letra de los documentos (Figtree, `--font-document`) en vez de la de la interfaz.
	// Se llega a ellos con Peso.Documento, no a mano.
	docNormal
	docMedio
	docSemiNegrita
	docNegrita
	docCursiva
	// NegritaCursiva es las dos cosas a la vez, con la letra de la interfaz.
	NegritaCursiva
)

// Documento es este mismo peso con la letra del CONTENIDO de los documentos: lo que se
// pinta DENTRO de la página de Docus, de una diapositiva o de la rejilla de Calcus —el
// rótulo de un gráfico, el nodo de un diagrama, la cabecera de una columna— va con la
// letra del documento y no con la de la interfaz que lo rodea, como en la web
// (`--font-document`). Mono no cambia: la monoespaciada es la misma en los dos sitios.
func (p Peso) Documento() Peso {
	switch p {
	case Normal:
		return docNormal
	case Medio:
		return docMedio
	case SemiNegrita:
		return docSemiNegrita
	case Negrita, ExtraNegrita:
		return docNegrita
	case Cursiva:
		return docCursiva
	case NegritaCursiva, Mono, docNormal, docMedio, docSemiNegrita, docNegrita, docCursiva:
	}
	return p
}

// Cara es el recurso de fuente de este peso. Es pública porque una fila que se
// RECICLA cambia de peso sin rehacer el `canvas.Text` —leído a no leído, cincuenta
// veces por pantalla en una bandeja—, y quien lo hace vive fuera de este paquete.
func (p Peso) Cara() fyne.Resource { return p.cara() }

func (p Peso) cara() fyne.Resource {
	switch p {
	case Medio:
		return tema.Media
	case SemiNegrita:
		return tema.SemiNegra
	case Negrita:
		return tema.Negra
	case ExtraNegrita:
		return tema.ExtraNegra
	case Cursiva:
		return tema.Cursiva
	case NegritaCursiva:
		return tema.NegraCursiva
	case Mono:
		return tema.Mono
	case docNormal:
		return tema.DocRegular
	case docMedio:
		return tema.DocMedia
	case docSemiNegrita:
		return tema.DocSemiNegra
	case docNegrita:
		return tema.DocNegra
	case docCursiva:
		return tema.DocCursiva
	case Normal:
	}
	return tema.Regular
}

// Medir devuelve la CAJA CSS de un texto: el ancho que el conformador le da con esa
// cara y ese tamaño, y de alto la caja de línea del escalón.
//
// Las dos mitades tienen su motivo:
//
//   - El ancho no se pide a `fyne.MeasureText`, que mide siempre con la fuente del tema
//     —la Regular—: un rótulo semi-negrita es más ancho, y medir con una cara y pintar
//     con otra es cómo se recorta la última letra de un botón.
//   - El alto NO es el que devuelve Fyne. `canvas.Text` contesta con la caja de línea
//     de la FUENTE —1,2 em—: `text-base` (12,25 px) da 14,70. La que ocupa sitio en el
//     layout de la web es la caja de línea de CSS —19,25 para el texto raíz—, y es la
//     que hay que usar. El glifo se centra dentro de ella: ver ColocarTexto.
func Medir(texto string, e tema.Escalon, p Peso) fyne.Size {
	return MedirConCara(texto, e, p.cara())
}

// MedirConCara mide con la misma cara explícita que se utilizará al pintar.
func MedirConCara(texto string, e tema.Escalon, cara fyne.Resource) fyne.Size {
	// Sin texto no hay nada que conformar, y así una medida puede ser una variable de
	// paquete: `AltoKPI` del ERP mide una insignia vacía ANTES de que exista la app, y el
	// binario se caía al arrancar.
	if texto == "" {
		return fyne.NewSize(0, e.Linea)
	}
	tam, _ := fyne.CurrentApp().Driver().RenderedTextSize(texto, e.Tam, fyne.TextStyle{}, cara)
	return fyne.NewSize(tam.Width, e.Linea)
}

// Texto crea el `canvas.Text` de la suite: cara de la familia explícita y tamaño de la
// escala. Se mide con Medir y los dos usan la MISMA cara.
func Texto(s string, e tema.Escalon, p Peso, c color.Color) *canvas.Text {
	return TextoConCara(s, e, p.cara(), c)
}

// TextoConCara crea un texto con una cara de marca o de reserva ya resuelta.
func TextoConCara(s string, e tema.Escalon, cara fyne.Resource, c color.Color) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize = e.Tam
	t.FontSource = cara
	return t
}

// ColocarTexto pone un texto con su esquina superior izquierda en (x, y) DE SU CAJA DE
// LÍNEA, con la línea base donde la pone Chromium.
//
// # Dónde pone Chromium la línea base, medido
//
// Centrar la caja de la fuente (1,2 em en Figtree) en la caja de línea —lo que se hacía
// hasta el 2026-09-23— es la cuenta de CSS sobre el papel, pero no la del navegador ni la
// del pintor de Fyne, y la tinta caía de 1 a 1,5 px más abajo que en la web en seis
// escalones de seis (medido en el frontal, Chromium con `--font-render-hinting=none`, a
// ×2). Son dos redondeos por cada lado:
//
//   - Blink redondea el ascendente y el descendente de la fuente a píxeles ENTEROS, y la
//     media interlínea hacia abajo: línea base = arriba + ⌊(línea − (⌊A⌉ + ⌊D⌉)) / 2⌋ + ⌊A⌉.
//     Con esa cuenta caen EXACTAS las seis medidas (`TestLaLineaBaseEsLaDeChromium`).
//   - El pintor de Fyne (los dos: el de software y el de GL comparten `DrawString`)
//     pone la línea base en ⌈y·escala⌉ + ⌈ascendente·escala⌉: dos techos, hasta dos
//     píxeles de dispositivo de más.
//
// Así que aquí se calcula la línea base de Blink y se coloca el texto para que los dos
// techos caigan justo en ella a ×2 —Retina, HiDPI, cualquier teléfono y los guardianes—.
// A ×1 queda a lo sumo un píxel.
//
// ponytail: a ×1 y a ×3 puede quedar un píxel de dispositivo; lo exacto a toda escala es
// que el pintor del fork ponga la línea base en ⌊(y + ascendente)·escala⌉, y entonces
// aquí sobra el ⌈2·A⌉/2.
func ColocarTexto(t *canvas.Text, e tema.Escalon, x, y float32) {
	caja := t.MinSize() // la de la FUENTE, que es la que Fyne va a pintar
	t.Move(fyne.NewPos(x, y+desfaseTexto(t.TextSize, e.Linea, t.FontSource, t.TextStyle)))
	t.Resize(caja)
}

// TachadoLetra y SubrayadoLetra son dónde van las rayas de `line-through` y `underline`
// en la letra de la interfaz, en em desde la línea base: el `yStrikeoutPosition` (OS/2)
// y el `underlinePosition` (post) de IBM Plex Sans, 0,31 por encima y 0,095 por debajo.
// En Figtree eran 0,3 y 0,1. Quien pinta una raya a mano —Fyne no las tiene— las pide
// aquí, con LineaBase, en vez de escribirse las métricas de una fuente.
const (
	TachadoLetra   float32 = 0.31
	SubrayadoLetra float32 = 0.095
)

// LineaBase es dónde cae la línea base de un texto de ese escalón y ese peso DENTRO de su
// caja de línea, contando desde arriba, tal como la pinta ColocarTexto. Es lo que necesita
// un `items-baseline`: alinear dos textos de escalones distintos por su línea base.
func LineaBase(e tema.Escalon, p Peso) float32 {
	return LineaBaseConCara(e, p.cara())
}

// LineaBaseConCara alinea una reserva con la línea base de la cara principal.
func LineaBaseConCara(e tema.Escalon, cara fyne.Resource) float32 {
	return lineaBaseBlink(e.Tam, e.Linea, cara, fyne.TextStyle{})
}

// DesfaseTexto es cuánto baja ColocarTexto el `canvas.Text` desde el borde de arriba de
// su caja de línea de alto `linea`. Lo necesita quien recupera la caja de línea de un
// texto ya colocado para compararla con la web: la caja es la posición menos esto.
func DesfaseTexto(t *canvas.Text, linea float32) float32 {
	return desfaseTexto(t.TextSize, linea, t.FontSource, t.TextStyle)
}

// lineaBaseBlink es la línea base de Blink dentro de la caja de línea (ver ColocarTexto).
func lineaBaseBlink(tam, linea float32, cara fyne.Resource, estilo fyne.TextStyle) float32 {
	caja, base := fyne.CurrentApp().Driver().RenderedTextSize("H", tam, estilo, cara)
	a := float32(math.Round(float64(base)))
	d := float32(math.Round(float64(caja.Height - base)))
	if linea < a+d {
		return lineaBaseApretada(linea, base, caja.Height-base)
	}
	return float32(math.Floor(float64(linea-(a+d))/2)) + a
}

// lineaBaseApretada es la cuenta de Blink cuando el medio interlineado es NEGATIVO (una
// caja de línea más baja que la fuente: `leading-none`). Ahí la redondez de la subida y
// la bajada decide el píxel, y Blink la hace a ×2 (zoom por DSF) y, en Linux con
// posicionamiento subpíxel, si la bajada se redondeó hacia abajo le quita una unidad a
// la subida para que la cola de las letras no se corte (`SimpleFontData::PlatformInit`).
// Medido contra la web en la insignia y el contador de `text-xs`: sin esto caían un píxel
// de dispositivo más arriba.
func lineaBaseApretada(linea, sube, baja float32) float32 {
	s := math.Round(float64(2 * sube))
	b := math.Round(float64(2 * baja))
	if b < float64(2*baja) && s >= 1 {
		s, b = s-1, b+1
	}
	return float32(math.Floor((float64(2*linea)-(s+b))/2)+s) / 2
}

// desfaseTexto es cuánto hay que bajar el `canvas.Text` desde el borde de arriba de su caja
// de línea para que el pintor ponga su línea base en la de Blink a ×2.
func desfaseTexto(tam, linea float32, cara fyne.Resource, estilo fyne.TextStyle) float32 {
	_, base := fyne.CurrentApp().Driver().RenderedTextSize("H", tam, estilo, cara)
	// El pintor pone la línea base ⌈2·base⌉ píxeles por debajo del borde de arriba del
	// texto, así que el texto va ⌈2·base⌉/2 por encima de la línea base que se quiere.
	return lineaBaseBlink(tam, linea, cara, estilo) - float32(math.Ceil(float64(2*base)))/2
}

// Caja es el fondo de un control: un relleno con su radio y, si lleva, un borde de un
// píxel por fuera.
//
// Son DOS rectángulos y no uno con `StrokeWidth` porque el trazo de Fyne va centrado en
// el contorno y sale a media fuerza (ver la regla 4 del paquete). El de fuera es del
// color del borde; el de dentro, del relleno, un píxel más pequeño por cada lado.
//
// Sin borde (`borde` con alfa 0) el rectángulo exterior no se pinta, así que una caja
// sin borde cuesta lo mismo que antes.
//
// Un relleno TRANSLÚCIDO o TRANSPARENTE con borde usa ConTrazo para dejar ver lo que hay
// detrás: la caja hueca, el `border rounded-*` sin fondo de la web. El modo de dos
// rectángulos necesita un relleno opaco, porque el rectángulo exterior cubre también el
// interior de la caja.
type Caja struct {
	fuera, dentro *canvas.Rectangle
	// filete es el borde de una caja ConTrazo con relleno translúcido: cuatro franjas
	// —arriba, abajo, izquierda y derecha— pintadas píxel a píxel del color `tinta`.
	filete         []*canvas.Raster
	tinta          color.NRGBA
	oculta         bool
	conBorde       bool
	trazo          bool
	grosor         float32
	relleno, borde color.NRGBA
	radio          float32
	// abajo es el radio de las dos esquinas de abajo cuando no es el de arriba (la hoja
	// del teléfono las lleva rectas); cero, el mismo.
	abajo  float32
	tamano fyne.Size
	// origen es donde la dejó MoverCaja; Redimensionar la vuelve a (0,0).
	origen fyne.Position
}

// NuevaCaja construye la caja. `radio` es el de la esquina exterior; la interior lleva
// uno menos, que es lo que hace el navegador con `border-radius` y un borde de 1px.
func NuevaCaja(relleno, borde color.NRGBA, radio float32) *Caja {
	c := &Caja{
		fuera:    canvas.NewRectangle(bordeSobre(borde, relleno)),
		dentro:   canvas.NewRectangle(relleno),
		conBorde: borde.A != 0,
		grosor:   tema.Borde,
		relleno:  relleno,
		borde:    borde,
		radio:    radio,
	}
	c.fuera.CornerRadius = radio
	c.dentro.CornerRadius = radio
	if c.conBorde {
		c.dentro.CornerRadius = max(radio-tema.Borde, 0)
	}
	return c
}

// ConBorde conserva el contrato del puente Astro: ancho CSS medido, incluso
// fraccionario. Los controles de la suite mantienen un píxel por defecto.
func (c *Caja) ConBorde(grosor float32) *Caja {
	c.grosor = max(grosor, 0)
	c.dentro.CornerRadius = max(c.radio-c.grosor, 0)
	if c.grosor == 0 {
		c.conBorde = false
	}
	c.Pintar(c.relleno, c.borde)
	c.colocar(c.tamano)
	return c
}

// ConTrazo deja la caja HUECA cuando su relleno no es opaco: el borde no es el
// rectángulo exterior, que taparía lo de detrás, sino un anillo de cuatro franjas
// pintadas píxel a píxel, y por dentro solo el relleno translúcido (o nada). Es el
// `border rounded-*` sin fondo de la web. Con relleno opaco sigue siendo la caja de dos
// rectángulos, y Pintar pasa de un modo al otro sin cambiar los objetos.
//
// El anillo es una imagen y no el trazo de un `canvas.Rectangle`, por lo mismo que el aro
// abierto (ver Aro): el pintor de software centra el trazo en el contorno y el de GL lo
// pone por dentro, y a escala 1 un trazo de un píxel a medio píxel del canto se reparte
// en dos columnas a media fuerza. Medido el 2026-12-13 con el `border` de una caja sin
// fondo en claro: (238,239,239) en las dos columnas donde Chromium pinta una de
// (212,216,218) sobre `bg`. Una imagen la pintan igual los dos, nítida a ×1 y a ×2.
func (c *Caja) ConTrazo() *Caja {
	if c.trazo {
		return c
	}
	c.trazo = true
	for i := range 4 {
		f := canvas.NewRaster(func(w, h int) image.Image { return c.pintarFilete(i, w, h) })
		f.ScaleMode = canvas.ImageScalePixels
		f.Hide()
		c.filete = append(c.filete, f)
	}
	c.Pintar(c.relleno, c.borde)
	return c
}

// CambiarRadioAbajo da a las dos esquinas de abajo un radio distinto del de arriba: la
// hoja del teléfono —el diálogo, el desplegable o la paleta que suben desde abajo— solo
// redondea arriba, y pide aquí `esquinaRecta`. Cero las devuelve al radio de arriba. El
// relleno lleva un borde menos, como arriba, y el anillo de una caja hueca las sigue.
func (c *Caja) CambiarRadioAbajo(abajo float32) {
	c.abajo = abajo
	dentro := float32(0)
	if abajo > 0 && c.conBorde {
		dentro = max(abajo-c.grosor, esquinaRecta)
	} else if abajo > 0 {
		dentro = abajo
	}
	c.fuera.BottomLeftCornerRadius, c.fuera.BottomRightCornerRadius = abajo, abajo
	c.dentro.BottomLeftCornerRadius, c.dentro.BottomRightCornerRadius = dentro, dentro
	c.fuera.Refresh()
	c.dentro.Refresh()
	if c.trazo {
		c.colocar(c.tamano)
	}
}

// radioEn es el radio de la esquina que toca a una altura `y` de la caja: el de arriba en
// la mitad de arriba y el de abajo en la otra, sin pasar de la mitad del lado menor.
func (c *Caja) radioEn(y float32) float32 {
	r := c.radio
	if c.abajo > 0 && y >= c.tamano.Height/2 {
		r = c.abajo
	}
	return min(r, min(c.tamano.Width, c.tamano.Height)/2)
}

// hueca dice si el borde lo pinta el anillo: ConTrazo con borde y relleno no opaco.
func (c *Caja) hueca() bool { return c.trazo && c.conBorde && c.relleno.A != 0xff }

// CambiarRadio adapta las esquinas sin reconstruir los objetos ni mover la caja.
// El borde sigue dentro: su radio interior es uno menos que el exterior.
func (c *Caja) CambiarRadio(radio float32) {
	if c.radio == radio {
		return
	}
	c.radio = radio
	c.fuera.CornerRadius = radio
	c.dentro.CornerRadius = radio
	if c.conBorde {
		c.dentro.CornerRadius = max(radio-c.grosor, 0)
	}
	c.fuera.Refresh()
	c.dentro.Refresh()
	if c.trazo {
		c.colocar(c.tamano) // las franjas de arriba y de abajo llevan las esquinas
	}
}

// Objetos son los rectángulos de la caja, en el orden en que se pintan. Va al principio
// de los `Objects()` del renderer.
func (c *Caja) Objetos() []fyne.CanvasObject {
	if !c.conBorde {
		return []fyne.CanvasObject{c.dentro}
	}
	if c.trazo {
		return []fyne.CanvasObject{c.fuera, c.filete[0], c.filete[1], c.filete[2], c.filete[3], c.dentro}
	}
	return []fyne.CanvasObject{c.fuera, c.dentro}
}

// Ver la muestra u oculta sin sacarla de los objetos del renderer: una caja que solo
// aparece en un estado (el fondo bajo el puntero de un segmento) se crea una vez.
func (c *Caja) Ver(visible bool) {
	c.oculta = !visible
	for _, o := range c.Objetos() {
		if visible {
			o.Show()
		} else {
			o.Hide()
		}
	}
	c.verFilete()
}

// verFilete enseña el borde del modo en que esté la caja ConTrazo: el anillo si es hueca
// (y ya tiene tamaño) o el rectángulo exterior si no.
func (c *Caja) verFilete() {
	if !c.trazo || c.oculta || !c.conBorde {
		return
	}
	hueca := c.hueca()
	if hueca {
		c.fuera.Hide()
	} else {
		c.fuera.Show()
	}
	for _, f := range c.filete {
		if hueca && f.Size().Width > 0 && f.Size().Height > 0 {
			f.Show()
		} else {
			f.Hide()
		}
	}
}

// Redimensionar coloca la caja en (0,0) con el tamaño pedido. Un tamaño negativo —un
// padre que aún no ha repartido, un hueco que resta más de lo que hay— se queda en cero:
// el rasterizador de las esquinas entra en pánico con un lado negativo (visto en Docus
// con −2).
func (c *Caja) Redimensionar(t fyne.Size) {
	c.origen = fyne.Position{}
	c.colocar(t)
}

// colocar pone los dos rectángulos en `origen` con el tamaño pedido.
func (c *Caja) colocar(t fyne.Size) {
	t = fyne.NewSize(max(t.Width, 0), max(t.Height, 0))
	c.tamano = t
	o := c.origen
	c.fuera.Move(o)
	c.fuera.Resize(t)
	if c.trazo {
		for i, f := range c.filete {
			p, tam := c.franja(i)
			f.Move(o.Add(p))
			f.Resize(tam)
			f.Refresh()
		}
		c.verFilete()
	}
	if !c.conBorde {
		c.dentro.Move(o)
		c.dentro.Resize(t)
		return
	}
	c.dentro.Move(o.AddXY(c.grosor, c.grosor))
	// Nunca negativo: una caja con borde que todavía mide 0 —un widget recién creado al
	// que aún no le ha llegado el layout— dejaba el relleno en −2 × −2, y el pintor de
	// software de Fyne entra en pánico al rasterizar un rectángulo redondeado así.
	c.dentro.Resize(fyne.NewSize(max(t.Width-2*c.grosor, 0), max(t.Height-2*c.grosor, 0)))
}

// Pintar cambia los colores sin reconstruir nada: es lo que llama un renderer en su
// Refresh cuando el puntero entra o sale.
//
// Lo que NO cambia es si la caja lleva borde o no: eso lo decide la VARIANTE del
// control y no su estado —un botón secundario siempre lo lleva, uno fantasma nunca—,
// así que se fija al construirla. Si algún día hace falta un control que gane borde al
// pasar por encima, se reconstruye la caja, no se parchea esto: el rectángulo de fuera
// solo está en `Objetos()` cuando se declaró con borde.
func (c *Caja) Pintar(relleno, borde color.NRGBA) {
	c.relleno, c.borde = relleno, borde
	c.dentro.FillColor = relleno
	c.dentro.Refresh()
	if c.conBorde {
		filete := bordeSobre(borde, relleno)
		c.fuera.FillColor, c.tinta = filete, color.NRGBA{}
		if c.hueca() {
			c.fuera.FillColor, c.tinta = color.Transparent, filete
		}
		if c.trazo {
			c.colocar(c.tamano)
		}
		c.fuera.Refresh()
	}
}

// colorBorde es el color con el que se pinta el borde: el del anillo en una caja hueca y
// el del rectángulo exterior en las demás.
func (c *Caja) colorBorde() color.NRGBA {
	if c.hueca() {
		return c.tinta
	}
	borde, _ := color.NRGBAModel.Convert(c.fuera.FillColor).(color.NRGBA)
	return borde
}

// tramoFilete es la unidad en la que se corta el anillo en franjas. Cuatro unidades son
// un número entero de píxeles a cualquier escala de cuartos —1, 1,25, 1,5, 2…—, así que
// una franja que empieza a un múltiplo del tramo desde el canto de la caja empieza justo
// en el píxel donde acaba la anterior: el pintor redondea el origen de cada imagen y le
// da `⌈lado·escala⌉` píxeles, y con cortes en cualquier sitio (el radio redondeado hacia
// arriba y lo que sobrara del alto) dos franjas se pisaban una fila o se quedaban a una
// columna. Medido el 2026-12-13 con una caja de 200×60,5 en (20; 20,5) a ×1: el punto
// donde arranca cada esquina de abajo, pintado dos veces, salía (193,197,198) donde el
// `border` sobre blanco es (221,223,224); y con 200,25 de ancho las esquinas de la
// derecha acababan una columna más allá que el lado.
const tramoFilete float32 = 4

// franja es dónde cae cada franja del anillo dentro de la caja y lo que mide. La de
// arriba y la de abajo llevan las esquinas enteras; las de los lados, el tramo recto
// que queda entre ellas. Todos los cortes caen en múltiplos de tramoFilete, y lo que no
// llega a un tramo se lo quedan la franja de abajo y la de la derecha, que son las que
// acaban en el canto. Una caja demasiado estrecha para los dos lados es una franja sola.
func (c *Caja) franja(i int) (fyne.Position, fyne.Size) {
	w, h := c.tamano.Width, c.tamano.Height
	sube := func(v float32) float32 { return float32(math.Ceil(float64(v/tramoFilete))) * tramoFilete }
	baja := func(v float32) float32 { return float32(math.Floor(float64(v/tramoFilete))) * tramoFilete }
	ancho := sube(c.grosor)
	arriba := min(sube(max(c.radioEn(0), c.grosor)), h)
	lado := max(baja(h-arriba-max(c.radioEn(h), c.grosor)), 0)
	der := baja(w - c.grosor)
	if der < ancho {
		if i == 0 {
			return fyne.NewPos(0, 0), fyne.NewSize(w, h)
		}
		return fyne.Position{}, fyne.Size{}
	}
	switch i {
	case 0:
		return fyne.NewPos(0, 0), fyne.NewSize(w, arriba)
	case 1:
		return fyne.NewPos(0, arriba+lado), fyne.NewSize(w, h-arriba-lado)
	case 2:
		return fyne.NewPos(0, arriba), fyne.NewSize(min(ancho, w), lado)
	}
	return fyne.NewPos(der, arriba), fyne.NewSize(max(w-der, 0), lado)
}

// pintarFilete pinta una franja del anillo a la resolución que pida el pintor: lo que
// cae dentro del contorno de la caja y fuera del contorno de su relleno, que va un
// borde más adentro con un radio un borde menor. Es el `border` del navegador.
//
// La cuenta va en píxeles de la CAJA entera y no de la franja: la franja empieza en un
// píxel entero de la caja (ver tramoFilete) y la caja acaba donde acaban la franja de
// abajo y la de la derecha. Así el canto cae siempre en el borde de un píxel, nítido a
// ×1 y a ×2 aunque la caja mida 60,5, como lo pinta Chromium; con la proporción de cada
// franja el canto de una caja fraccionaria se repartía en dos filas a media fuerza.
func (c *Caja) pintarFilete(i, w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	p, t := c.franja(i)
	if w == 0 || h == 0 || t.Width <= 0 || t.Height <= 0 || c.tinta.A == 0 {
		return img
	}
	e := escalaFranja(t, w, h)
	ox, oy := math.Round(float64(p.X)*e), math.Round(float64(p.Y)*e)
	// La franja que llega al canto lo dice: su último píxel es el último de la caja.
	ancho, alto := math.Ceil(float64(c.tamano.Width)*e), math.Ceil(float64(c.tamano.Height)*e)
	if p.X+t.Width >= c.tamano.Width {
		ancho = ox + float64(w)
	}
	if p.Y+t.Height >= c.tamano.Height {
		alto = oy + float64(h)
	}
	g := float64(c.grosor) * e
	for py := range h {
		y := oy + float64(py) + 0.5
		r := float64(c.radioEn(float32(y/e))) * e
		for px := range w {
			x := ox + float64(px) + 0.5
			a := cubierto(distanciaCaja(x, y, 0, 0, ancho, alto, r), 1) -
				cubierto(distanciaCaja(x, y, g, g, ancho-g, alto-g, max(r-g, 0)), 1)
			if a > 0 {
				img.SetNRGBA(px, py, color.NRGBA{R: c.tinta.R, G: c.tinta.G, B: c.tinta.B, A: uint8(float64(c.tinta.A)*a + 0.5)})
			}
		}
	}
	return img
}

// escalaFranja es la escala a la que el pintor pide una franja de tamaño `t` en `w`×`h`
// píxeles. Es un número de cuartos —las escalas de los sistemas— con el que los dos
// lados dan esos píxeles, redondeados hacia arriba (el pintor de software) o al más
// cercano (el de GL). Si ninguno encaja, la proporción del lado más largo.
func escalaFranja(t fyne.Size, w, h int) float64 {
	lado, px := t.Width, w
	if t.Height > t.Width {
		lado, px = t.Height, h
	}
	encaja := func(v float32, e float64, n int) bool {
		d := float64(v * float32(e))
		return int(math.Ceil(d)) == n || int(math.Round(d)) == n
	}
	q := math.Round(float64(px)/float64(lado)*4) / 4
	for _, e := range []float64{q, q - 0.25, q + 0.25} {
		if e > 0 && encaja(t.Width, e, w) && encaja(t.Height, e, h) {
			return e
		}
	}
	return float64(px) / float64(lado)
}

// distanciaCaja es la distancia, con signo, del punto (x, y) al contorno del rectángulo
// de (x0, y0) a (x1, y1) con esquinas de radio `r`. Negativa, dentro.
func distanciaCaja(x, y, x0, y0, x1, y1, r float64) float64 {
	dx := math.Abs(x-(x0+x1)/2) - ((x1-x0)/2 - r)
	dy := math.Abs(y-(y0+y1)/2) - ((y1-y0)/2 - r)
	if dx > 0 && dy > 0 {
		return math.Hypot(dx, dy) - r
	}
	return max(dx, dy) - r
}

// cubierto es cuánto de un píxel de `escala` píxeles por unidad cae dentro de un
// contorno que está a `d` de su centro.
func cubierto(d, escala float64) float64 { return min(max(0.5-d*escala, 0), 1) }

// bordeSobre compone el borde de la hoja sobre el relleno OPACO de la propia caja, que es
// lo que hace el navegador (`background-clip: border-box`: el `rgba` de tinta del borde
// se ve sobre el fondo del elemento). `tema.Color` da los bordes aplanados sobre
// `surface`, y en una caja de otro relleno eso no acierta: medido el 2026-09-27 en oscuro,
// con la paleta de entonces, el borde de los menús y de las tarjetas sobre
// `surface-raised` salía #2d3b42 y la web pintaba #32434b (Δ 9). Con relleno translúcido
// conserva el alfa; un borde ya compuesto queda como viene.
func bordeSobre(borde, relleno color.NRGBA) color.NRGBA {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if crudo, ok := tokens.BordeCrudo(borde, v); ok {
		if relleno.A != 0xff {
			return tokens.SobreConAlfa(crudo, relleno)
		}
		return tokens.SobreSRGB(crudo, relleno)
	}
	return borde
}

// Fila y Columna son los `fyne.Layout` de la suite: hijos uno detrás de otro con un
// hueco constante, cada uno a su MinSize.
//
// Son propios y no `layout.NewHBoxLayout()` porque el de serie usa
// `theme.Padding()` como hueco —que el ajuste de tamaño de letra del sistema mueve— y
// reparte el sobrante entre los hijos. Aquí el hueco es el que se pide, en píxeles, y
// nadie se estira: la web tampoco lo hace.
type Fila struct {
	Hueco float32
	// AlPie es `items-end`: los que son más bajos que la fila, abajo.
	AlPie bool
}

var _ fyne.Layout = Fila{}

// MinSize suma los anchos más los huecos, y toma el alto del más alto.
func (f Fila) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if i > 0 {
			ancho += f.Hueco
		}
		ancho += m.Width
		alto = max(alto, m.Height)
	}
	return fyne.NewSize(ancho, alto)
}

// Layout coloca los hijos de izquierda a derecha, en píxeles enteros.
func (f Fila) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	var x float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		var y float32
		if f.AlPie {
			y = size.Height - m.Height
		}
		o.Move(fyne.NewPos(x, y))
		o.Resize(m)
		x += m.Width + f.Hueco
	}
}

// Columna es Fila en vertical.
//
// OJO con el valor cero: por defecto ESTIRA a los hijos al ancho de la columna. Es
// `items-stretch`, el defecto de CSS para un `flex-col`, y es lo que quiere una lista
// de filas. No es lo que quiere una miniatura: en Sytue Diapos una de 128 salió a 145
// y su contenido quedó descentrado. Para eso está `Encaja`.
type Columna struct {
	Hueco float32
	// Encaja es `items-center`: cada hijo se queda con su ancho mínimo y va centrado
	// en la columna, en vez de estirarse.
	Encaja bool
	// Tope es, con Encaja, el `max-w-full` de cada hijo: ninguno pasa del ancho de la
	// columna, y el que no cabe se queda con ese ancho (un botón recorta su rótulo con
	// «…»), como las acciones del estado vacío. Sin él, el hijo más ancho que la columna
	// se sale por los dos lados: le pasaba a la casilla de la fuente retenida del Hub en
	// un teléfono, que con los atajos debajo iba de -23,6 a 383,6 en 360 de ancho.
	Tope bool
}

var _ fyne.Layout = Columna{}

// MinSize suma los altos más los huecos, y toma el ancho del más ancho.
func (c Columna) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if i > 0 {
			alto += c.Hueco
		}
		alto += m.Height
		ancho = max(ancho, m.Width)
	}
	return fyne.NewSize(ancho, alto)
}

// AltoCon cuenta el reparto de sus hijos al ancho disponible. El mínimo de un
// párrafo todavía sin colocar no sabe cuántas líneas tendrá en un teléfono.
func (c Columna) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	var alto float32
	visibles := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		if visibles > 0 {
			alto += c.Hueco
		}
		if c.Encaja {
			alto += o.MinSize().Height
		} else {
			alto += AltoA(o, ancho)
		}
		visibles++
	}
	return alto
}

// Layout coloca los hijos de arriba abajo, en píxeles enteros: estirados al ancho de
// la columna, o con el suyo y centrados si `Encaja` (sin pasar del de la columna si
// además `Tope`).
func (c Columna) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var y float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if c.Encaja {
			if c.Tope {
				m.Width = min(m.Width, t.Width)
			}
			o.Move(fyne.NewPos((t.Width-m.Width)/2, y))
			o.Resize(m)
		} else {
			m.Height = AltoA(o, t.Width)
			o.Move(fyne.NewPos(0, y))
			o.Resize(fyne.NewSize(t.Width, m.Height))
		}
		y += m.Height + c.Hueco
	}
}

// Pila es `flex h-full flex-col` con UN hijo en `flex-1`: los demás a su alto con el
// ancho asignado, y el elástico se lleva lo que sobra.
//
// Es la disposición de toda pantalla de la suite —cabecera fija, cuerpo que crece, pie
// fijo—, así que vive aquí y no en una app. Nació en `apps/drive`, donde sigue
// referenciada por su nombre viejo; `apps/photos` tenía además su versión horizontal
// (`filaConCampoElastico`), que es lo que pasa cuando una pieza compartida se queda
// dentro de un producto.
//
// Es propia y no `layout.NewBorderLayout` porque el de serie separa los hijos con
// `theme.Padding()` —7 px con este tema— y entre una cabecera y su lista no hay hueco.
type Pila struct {
	// Elastico es el índice del hijo que crece. Fuera de rango: no crece ninguno, y la
	// pila mide lo que suman sus hijos.
	Elastico int
}

var _ fyne.Layout = Pila{}

// MinSize suma los altos y toma el ancho del más ancho.
func (p Pila) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		ancho = max(ancho, m.Width)
		alto += m.Height
	}
	return fyne.NewSize(ancho, alto)
}

// Layout reparte: los fijos a su alto con el ancho real y el elástico a lo que quede,
// nunca negativo. Medir antes de redimensionarlos evita usar la envoltura anterior.
func (p Pila) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var fijo float32
	for i, o := range objs {
		if i != p.Elastico && o.Visible() {
			fijo += AltoA(o, t.Width)
		}
	}
	var y float32
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		alto := max(t.Height-fijo, 0)
		if i != p.Elastico {
			alto = AltoA(o, t.Width)
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, alto))
		y += alto
	}
}
