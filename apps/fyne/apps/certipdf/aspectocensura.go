// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"encoding/json"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
Qué se verá encima de lo censurado: el recuadro, un texto —que suele ser el artículo que obliga a
taparlo— y su letra. Un expediente con recuadros negros y nada más no dice por qué falta cada
cosa. Es `aspectoDeCensura.ts` y `DialogoDeAspecto.tsx`.
*/

const (
	// sinRecuadro es el relleno de una zona sin él.
	sinRecuadro = "no"
	negroLleno  = "#000000"
	// maxTextoDeCensura y maxTamanoDeCensura son los del motor.
	maxTextoDeCensura  = 500
	maxTamanoDeCensura = 200
	maxCodigoPropio    = 60
)

func colorDeCensura(hex string) string {
	if c, ok := tokens.ParseColor(strings.ToLower(hex)); ok && c.A == 255 {
		return hexDe(c)
	}
	return ""
}

// tintaDeCensura es el color de la letra: el elegido, o el que se lea sobre el recuadro.
func tintaDeCensura(x motor.EncimaRedaccion) string {
	return hexDe(colorDelMotor(x.Muestra(0, 0).Tinta))
}

func colorDelMotor(c [3]float64) color.NRGBA {
	en := func(x float64) uint8 { return uint8(min(max(x, 0), 1)*255 + 0.5) } //nolint:gosec // G115: de 0 a 255
	return color.NRGBA{R: en(c[0]), G: en(c[1]), B: en(c[2]), A: 255}
}

// aspectoNormal deja solo lo que se aparta del recuadro negro, y nada que el motor no admita.
func aspectoNormal(x motor.EncimaRedaccion) motor.EncimaRedaccion {
	if x.Relleno != sinRecuadro {
		if x.Relleno = colorDeCensura(x.Relleno); x.Relleno == negroLleno {
			x.Relleno = ""
		}
	}
	x.Texto = strings.TrimSpace(x.Texto)
	if letras := []rune(x.Texto); len(letras) > maxTextoDeCensura {
		x.Texto = strings.TrimSpace(string(letras[:maxTextoDeCensura]))
	}
	if x.Texto == "" {
		return motor.EncimaRedaccion{Relleno: x.Relleno}
	}
	if x.Color = colorDeCensura(x.Color); x.Color == tintaDeCensura(motor.EncimaRedaccion{Relleno: x.Relleno}) {
		x.Color = ""
	}
	if x.Tamano = min(x.Tamano, maxTamanoDeCensura); !(x.Tamano >= 1) {
		x.Tamano = 0
	}
	if x.Alineacion != "izquierda" && x.Alineacion != "derecha" {
		x.Alineacion = ""
	}
	return x
}

func aspectoPuesto(x *motor.EncimaRedaccion) motor.EncimaRedaccion {
	if x == nil {
		return motor.EncimaRedaccion{}
	}
	return aspectoNormal(*x)
}

func mismoAspecto(a, b *motor.EncimaRedaccion) bool { return aspectoPuesto(a) == aspectoPuesto(b) }

// conAspecto es la zona con ese. La que ya se ve así no se toca: en el documento sigue siendo la
// misma.
func conAspecto(z ZonaCensura, x motor.EncimaRedaccion) ZonaCensura {
	if mismoAspecto(z.Encima, &x) {
		return z
	}
	if z.Encima = nil; x != (motor.EncimaRedaccion{}) {
		z.Encima = &x
	}
	return z
}

// ---- Los códigos del motivo ----

const codigosPropios = "pdf.redact.codes.own"

// codigosDeMotivo son los de cada norma. Son códigos: ni se traducen ni se explican.
var codigosDeMotivo = []struct {
	clave   string
	codigos []string
}{
	{"pdf.redact.codes.foia", slices.Concat(conLetras("(b)", "123456"), conLetras("(b)(7)", "ABCDEF"), conLetras("(b)", "89"))},
	{"pdf.redact.codes.privacy", slices.Concat([]string{"(d)(5)", "(j)(2)"}, conLetras("(k)", "1234567"))},
	{"pdf.redact.codes.regulation", []string{"Art. 4(1)(a)", "Art. 4(1)(b)", "Art. 4(2)", "Art. 4(3)"}},
	{clave: codigosPropios},
}

func conLetras(de, hay string) []string {
	out := make([]string, 0, len(hay))
	for _, l := range hay {
		out = append(out, de+"("+string(l)+")")
	}
	return out
}

func entreComas(texto string) string { return ", " + strings.TrimSpace(texto) + ", " }

func llevaCodigo(texto, codigo string) bool {
	return strings.Contains(entreComas(texto), entreComas(codigo))
}

// alternarCodigo lo pone detrás de lo que ya dice o, si lo decía, lo quita.
func alternarCodigo(texto, codigo string) string {
	if llevaCodigo(texto, codigo) {
		sin := strings.Replace(entreComas(texto), entreComas(codigo), ", ", 1)
		return strings.TrimSuffix(strings.TrimPrefix(sin, ", "), ", ")
	}
	if texto = strings.TrimSpace(texto); texto == "" {
		return codigo
	}
	return texto + ", " + codigo
}

// ---- Lo que recuerda el dispositivo ----

// ajustesDeCensura son el aspecto de las zonas nuevas y los códigos propios.
type ajustesDeCensura struct {
	Encima  motor.EncimaRedaccion `json:"encima"`
	Codigos []string              `json:"codigos"`
}

func (p *Pantalla) ajustesDeCensura() ajustesDeCensura {
	var a ajustesDeCensura
	_ = json.Unmarshal([]byte(p.leerGuardado(claveCensura)), &a)
	a.Encima = aspectoNormal(a.Encima)
	a.Codigos = slices.DeleteFunc(a.Codigos, func(c string) bool { return strings.TrimSpace(c) == "" })
	return a
}

func (p *Pantalla) ponerAjustesDeCensura(a ajustesDeCensura) {
	if a.Codigos == nil {
		a.Codigos = []string{}
	}
	p.guardarJSON(claveCensura, a, false)
}

// ---- El diálogo ----

type dialogoAspecto struct {
	dialogoDePaginas
	// cual es la zona de la que es; -1, el de las nuevas. ancho y alto son los suyos.
	cual        int
	ancho, alto float64

	x                      motor.EncimaRedaccion
	juego                  string
	texto                  *ui.AreaTexto
	tamano, nuevo          *ui.Entrada
	todas                  bool
	otroRelleno, otraTinta bool
}

// abrirAspecto abre el de esa zona; con -1, el de las nuevas.
func (p *Pantalla) abrirAspecto(cual int) {
	// Lo que se marca de un documento de oficina: un nombre, en su renglón.
	d := &dialogoAspecto{cual: cual, ancho: 180, alto: 34, x: p.ajustesDeCensura().Encima}
	titulo := p.t("pdf.redact.aspect.title")
	if cual >= 0 {
		if cual >= len(p.zonas) {
			return
		}
		z := p.zonas[cual]
		pag, ok := p.paginaDe(z.Pagina + 1)
		if !ok {
			return
		}
		c := RectEnSVG(pag, z.Rect)
		d.ancho, d.alto, d.x = c.Ancho, c.Alto, aspectoPuesto(z.Encima)
		titulo = p.tv("pdf.redact.zone", i18n.Vars{"n": strconv.Itoa(cual + 1)})
	}
	p.montarDialogo(titulo, ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo {
		d.a = a
		d.preparar()
		return d.vista
	})
}

func (d *dialogoAspecto) preparar() {
	a := d.a
	d.otroRelleno, d.otraTinta = !slices.Contains(rellenosDeCensura[:], cmp.Or(d.x.Relleno, negroLleno)), d.x.Color != ""
	d.texto = ui.NuevaAreaTexto("")
	d.texto.Filas = 2
	d.texto.ConPropia(campoDialogo())
	d.texto.Radio, d.texto.Rotulo = tema.RadioMD, a.t("pdf.redact.text")
	d.texto.PonerTextoAlFinal(d.x.Texto)
	d.texto.AlCambiar(func(s string) {
		if letras := []rune(s); len(letras) > maxTextoDeCensura {
			d.texto.PonerTextoAlFinal(string(letras[:maxTextoDeCensura])) // que vuelve a pasar por aquí
			return
		}
		d.x.Texto = s
		a.rehacer()
	})
	d.tamano = entradaDialogo(a.t("chart.series.auto"), 0)
	d.tamano.Rotulo = a.t("pdf.dialog.capas.size")
	if d.x.Tamano > 0 {
		d.tamano.PonerTexto(strconv.FormatFloat(d.x.Tamano, 'g', 5, 64))
	}
	d.tamano.AlCambiar(func(s string) {
		var vale bool
		d.x.Tamano, vale = tamanoEscrito(s)
		d.tamano.Invalida = !vale
		a.rehacer()
	})
	d.nuevo = entradaDialogo("", 0)
	d.nuevo.Rotulo = a.t("pdf.redact.codes.new")
	d.nuevo.AlCambiar(func(s string) {
		if letras := []rune(s); len(letras) > maxCodigoPropio {
			d.nuevo.PonerTextoAlFinal(string(letras[:maxCodigoPropio]))
			return
		}
		a.rehacer()
	})
	// El juego del que ya lleva alguno; si no, los propios de quien los tenga.
	d.juego = codigosDeMotivo[0].clave
	if len(a.p.ajustesDeCensura().Codigos) > 0 {
		d.juego = codigosPropios
	}
	for _, j := range codigosDeMotivo {
		if slices.ContainsFunc(j.codigos, func(c string) bool { return llevaCodigo(d.x.Texto, c) }) {
			d.juego = j.clave
			break
		}
	}
}

// tamanoEscrito es el de un campo; vacío es 0, el que quepa.
func tamanoEscrito(s string) (tam float64, vale bool) {
	if s = strings.Replace(strings.TrimSpace(s), ",", ".", 1); s == "" {
		return 0, true
	}
	tam, err := strconv.ParseFloat(s, 64)
	if err != nil || !(tam >= 1 && tam <= maxTamanoDeCensura) {
		return 0, false
	}
	return tam, true
}

var (
	rellenosDeCensura     = [...]string{negroLleno, "#ffffff", "#808080", sinRecuadro}
	clavesDeRelleno       = [...]string{"pdf.press.ink.black", "pdf.redact.box.white", "pdf.redact.box.gray", "pdf.redact.box.none"}
	alineacionesDeCensura = [...]string{"izquierda", "centro", "derecha"}
)

func (d *dialogoAspecto) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.texto.Ancho = ancho
	partes := []fyne.CanvasObject{
		d.muestra(ancho),
		d.conOtroColor("pdf.redact.box", clavesDeRelleno[:], max(slices.Index(rellenosDeCensura[:], cmp.Or(d.x.Relleno, negroLleno)), 0), &d.otroRelleno, cmp.Or(d.x.Relleno, negroLleno), "#1f4e79", ancho, func(i int, hex string) {
			if d.x.Relleno = hex; i >= 0 {
				d.x.Relleno = rellenosDeCensura[i]
			}
		}),
		etiquetado(d.texto.Rotulo, ancho, d.texto),
		d.codigos(ancho),
	}
	if strings.TrimSpace(d.x.Texto) != "" {
		partes = append(partes, d.letra(ancho))
	}
	if d.cual < 0 && len(a.p.zonas) > 0 {
		elegida := 0
		if d.todas {
			elegida = 1
		}
		partes = append(partes, d.elegir("pdf.redact.for", []string{"pdf.redact.for.new", "pdf.redact.for.all"}, elegida, ancho, func(i int) { d.todas = i == 1 }))
	}
	if d.cual >= 0 {
		partes = append(partes, container.New(alPrincipio{}, ui.NuevoBoton(a.t("pdf.redact.unmark"), d.quitar).Con(ui.Secundario, ui.TallaSM)))
	}
	d.pie(a.t("pdf.apply"), d.tamano.Invalida, d.aplicar)
	return d.montar(partes...)
}

func (d *dialogoAspecto) elegir(clave string, opciones []string, elegida int, ancho float32, f func(int)) fyne.CanvasObject {
	return etiquetado(d.a.t(clave), ancho, d.selector(clave, opciones, elegida, ancho, f))
}

func (d *dialogoAspecto) selector(clave string, opciones []string, elegida int, ancho float32, f func(int)) *ui.Selector {
	rotulos := make([]string, len(opciones))
	for i, o := range opciones {
		rotulos[i] = d.a.t(o)
	}
	s := selectorDialogo(rotulos, elegida, ancho, func(i int) { f(i); d.a.rehacer() })
	s.Rotulo = d.a.t(clave)
	return s
}

// conOtroColor elige entre unos fijos y «Otro», que enseña el suyo y deja cambiarlo. f recibe cuál
// de los fijos o, con -1, el color.
func (d *dialogoAspecto) conOtroColor(clave string, fijos []string, elegida int, otro *bool, hex, deEntrada string, ancho float32, f func(int, string)) fyne.CanvasObject {
	n, hueco := len(fijos), tema.Espacio(2)
	fila := []fyne.CanvasObject{nil}
	queda := ancho
	if *otro {
		elegida = n
		m := d.a.p.barra.muestraQueAbre(colorDePapel(hex, ColorPapel), true, clave, hex, func(hex string) { f(-1, hex); d.a.rehacer() })
		fila, queda = append(fila, m), ancho-hueco-m.MinSize().Width
	}
	fila[0] = d.selector(clave, append(slices.Clone(fijos), "pdf.color.other"), elegida, queda, func(i int) {
		if *otro = i == n; *otro {
			f(-1, deEntrada)
		} else {
			f(i, "")
		}
	})
	return etiquetado(d.a.t(clave), ancho, container.New(filaCentrada{hueco: hueco}, fila...))
}

// codigos son los del motivo, que se juntan en el texto con comas.
func (d *dialogoAspecto) codigos(ancho float32) fyne.CanvasObject {
	a, propios := d.a, d.a.p.ajustesDeCensura().Codigos
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	claves, cual := make([]string, len(codigosDeMotivo)), 0
	for i, j := range codigosDeMotivo {
		if claves[i] = j.clave; j.clave == d.juego {
			cual = i
		}
	}
	lista := codigosDeMotivo[cual].codigos
	if d.juego == codigosPropios {
		lista = propios
	}
	fichas := make([]fyne.CanvasObject, len(lista))
	for i, c := range lista {
		fichas[i] = d.ficha(c, dentro, propios)
	}
	filas := []fyne.CanvasObject{d.elegir("pdf.redact.codes", claves, cual, dentro, func(i int) { d.juego = claves[i] })}
	if len(fichas) > 0 {
		filas = append(filas, container.New(&filaQueEnvuelve{hueco: tema.Espacio(1.5), huecoY: tema.Espacio(1.5), ancho: dentro}, fichas...))
	}
	if d.juego == codigosPropios {
		anadir := ui.NuevoBoton(a.t("action.add"), d.anadir).Con(ui.Secundario, ui.TallaSM)
		anadir.Inerte = strings.TrimSpace(d.nuevo.Texto()) == ""
		d.nuevo.Ancho = dentro - tema.Espacio(2) - anadir.MinSize().Width
		filas = append(filas, etiquetado(d.nuevo.Rotulo, dentro, container.New(filaCentrada{hueco: tema.Espacio(2)}, d.nuevo, anadir)))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...), ancho)
}

// ficha es un código, que se pone o se quita; los propios llevan el aspa que los olvida.
func (d *dialogoAspecto) ficha(codigo string, ancho float32, propios []string) fyne.CanvasObject {
	alto := ui.SueloTactil(tema.Espacio(8))
	b := NuevaAccion(codigo, func() { d.texto.PonerTextoAlFinal(alternarCodigo(d.x.Texto, codigo)) }).ConBorde()
	b.Peso, b.Radio, b.Alto = ui.Normal, tema.RadioMD, alto
	if llevaCodigo(d.x.Texto, codigo) {
		b.Fondo, b.FondoEncima, b.Peso = "selected", "", ui.SemiNegrita
	}
	if d.juego != codigosPropios {
		return b
	}
	cabeEn(b, ancho-alto)
	return container.New(ui.Fila{}, b, botonBarra(iconos.Cerrar, d.a.p.tv("pdf.stamp.forget", i18n.Vars{"name": codigo}), alto, 14, func() {
		d.ponerPropios(slices.DeleteFunc(propios, func(x string) bool { return x == codigo }))
		d.a.rehacer()
	}))
}

func (d *dialogoAspecto) ponerPropios(codigos []string) {
	x := d.a.p.ajustesDeCensura()
	x.Codigos = codigos
	d.a.p.ponerAjustesDeCensura(x)
}

// anadir guarda el código que se ha escrito, y lo pone.
func (d *dialogoAspecto) anadir() {
	codigo := strings.TrimSpace(d.nuevo.Texto())
	if codigo == "" {
		return
	}
	if propios := d.a.p.ajustesDeCensura().Codigos; !slices.Contains(propios, codigo) {
		d.ponerPropios(append(propios, codigo))
	}
	if !llevaCodigo(d.x.Texto, codigo) {
		d.texto.PonerTextoAlFinal(alternarCodigo(d.x.Texto, codigo))
	}
	d.nuevo.PonerTexto("")
	d.a.rehacer()
}

// letra es cómo se escribe el texto.
func (d *dialogoAspecto) letra(ancho float32) fyne.CanvasObject {
	hueco := tema.Espacio(2)
	medio := (ancho - hueco) / 2
	d.tamano.Ancho = medio
	remates := 0
	if d.x.Remates {
		remates = 1
	}
	casilla := func(clave string, v *bool) fyne.CanvasObject {
		return casillaDeDialogo(d.a.t(clave), *v, medio, func(x bool) { *v = x; d.a.rehacer() })
	}
	donde := slices.Index(alineacionesDeCensura[:], d.x.Alineacion)
	if donde < 0 {
		donde = 1
	}
	return container.New(ui.Rejilla{Fijas: 2, Hueco: hueco},
		d.elegir("font.family", []string{"pdf.block.font.sans", "pdf.block.font.serif"}, remates, medio, func(i int) { d.x.Remates = i == 1 }),
		etiquetado(d.tamano.Rotulo, medio, d.tamano),
		d.conOtroColor("brand.ink", []string{"chart.series.auto"}, 0, &d.otraTinta, d.x.Color, tintaDeCensura(d.x), medio, func(_ int, hex string) { d.x.Color = hex }),
		d.elegir("image.align", []string{"image.align.left", "image.align.center", "image.align.right"}, donde, medio, func(i int) { d.x.Alineacion = alineacionesDeCensura[i] }),
		casilla("format.bold", &d.x.Negrita),
		casilla("pdf.redact.repeat", &d.x.Repetir),
	)
}

// muestra es la zona como quedará.
func (d *dialogoAspecto) muestra(ancho float32) fyne.CanvasObject {
	m := tema.Espacio(3)
	aumento := min(1.8, float64(ancho-2*m)/d.ancho, 160/d.alto)
	papel := ui.NuevoLiso("bg-subtle")
	papel.Radio = tema.RadioMD
	x := nuevaZonaCensurada(&d.x, d.ancho, d.alto, 0)
	x.nombre = d.a.t("sheet.preview")
	return container.NewStack(papel, container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m},
		container.NewCenter(container.NewGridWrap(fyne.NewSize(float32(d.ancho*aumento), float32(d.alto*aumento)), x))))
}

func (d *dialogoAspecto) aplicar() {
	p, x := d.a.p, aspectoNormal(d.x)
	d.a.cerrar()
	zonas := slices.Clone(p.zonas)
	switch {
	case d.cual >= 0 && d.cual < len(zonas):
		zonas[d.cual] = conAspecto(zonas[d.cual], x)
	case d.cual < 0:
		ajustes := p.ajustesDeCensura()
		ajustes.Encima = x
		p.ponerAjustesDeCensura(ajustes)
		for i := range zonas {
			if d.todas {
				zonas[i] = conAspecto(zonas[i], x)
			}
		}
	}
	p.ponerZonasCensura(zonas)
}

func (d *dialogoAspecto) quitar() {
	p := d.a.p
	d.a.cerrar()
	if d.cual < len(p.zonas) {
		p.ponerZonasCensura(slices.Delete(slices.Clone(p.zonas), d.cual, d.cual+1))
	}
}

// ---- Una zona como quedará ----

// zonaCensurada pinta el recuadro y lo que va encima.
type zonaCensurada struct {
	widget.BaseWidget
	x *motor.EncimaRedaccion
	// ancho y alto son los suyos en la página, en puntos y sin girar; giro, cómo se mira.
	ancho, alto float64
	giro        int
	// pendiente: con el contorno de que todavía no está hecha.
	pendiente bool
	nombre    string
}

func nuevaZonaCensurada(x *motor.EncimaRedaccion, ancho, alto float64, giro int) *zonaCensurada {
	z := &zonaCensurada{x: x, ancho: ancho, alto: alto, giro: giro}
	z.ExtendBaseWidget(z)
	return z
}

// AccessibilityLabel es el de la muestra; sobre la página lo dice lo que se pulsa.
func (z *zonaCensurada) AccessibilityLabel() string { return z.nombre }

func (z *zonaCensurada) CreateRenderer() fyne.WidgetRenderer {
	return &zonaCensuradaRenderer{z: z, borde: canvas.NewRectangle(color.Transparent)}
}

type zonaCensuradaRenderer struct {
	z      *zonaCensurada
	dibujo fyne.CanvasObject
	borde  *canvas.Rectangle
	hecho  fyne.Size
}

func (r *zonaCensuradaRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *zonaCensuradaRenderer) Destroy()           {}

func (r *zonaCensuradaRenderer) Objects() []fyne.CanvasObject {
	if r.dibujo == nil {
		return nil
	}
	return []fyne.CanvasObject{r.dibujo, r.borde}
}

func (r *zonaCensuradaRenderer) Layout(t fyne.Size) {
	if r.dibujo == nil || r.hecho != t {
		r.dibujo, r.hecho = r.z.dibujar(t), t
	}
	r.dibujo.Resize(t)
	r.borde.StrokeWidth = 0
	if r.z.pendiente {
		// Por dentro, que el trazo de Fyne va a los dos lados del borde.
		medio := 0.75 * tema.Borde
		r.borde.StrokeColor, r.borde.StrokeWidth = color.NRGBA{R: 255, A: 255}, 2*medio
		r.borde.Move(fyne.NewPos(medio, medio))
		t = t.SubtractWidthHeight(2*medio, 2*medio)
	}
	r.borde.Resize(t)
}

func (r *zonaCensuradaRenderer) Refresh() {
	r.hecho = fyne.Size{}
	r.Layout(r.z.Size())
	canvas.Refresh(r.z)
}

// topeDeLineas: una hoja entera de letra de un punto no se lee, y con esto ya está llena.
const topeDeLineas = 200

// dibujar es la zona a ese tamaño.
func (z *zonaCensurada) dibujar(t fyne.Size) fyne.CanvasObject {
	derecha := t
	if z.giro%180 != 0 {
		derecha = fyne.NewSize(t.Height, t.Width)
	}
	x := motor.EncimaRedaccion{}
	if z.x != nil {
		x = *z.x
	}
	m, zoom := x.Muestra(z.ancho, z.alto), float64(derecha.Width)/max(z.ancho, 1e-6)
	// Sin recuadro queda el hueco: casi blanco, que debajo aún está lo que se va a borrar.
	fondo := canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 217})
	if m.ConFondo {
		fondo.FillColor = colorDelMotor(m.Fondo)
	}
	fondo.Resize(derecha)
	c := container.NewWithoutLayout(fondo)
	e := tema.Escalon{Tam: float32(m.Tamano * zoom), Linea: float32(m.Interlinea * zoom)}
	y := (float64(derecha.Height) - m.Interlinea*zoom*float64(len(m.Lineas))) / 2
	for _, l := range m.Lineas[:min(len(m.Lineas), topeDeLineas)] {
		o := ui.Texto(l.Texto, e, ui.Normal, colorDelMotor(m.Tinta))
		o.FontSource = caraDe(letra{Negrita: x.Negrita, Remate: x.Remates})
		ui.ColocarTexto(o, e, float32(l.X*zoom), float32(y))
		c.Add(o)
		y += m.Interlinea * zoom
	}
	if z.giro != 0 {
		return girado(c, derecha, z.giro)
	}
	return container.NewClip(c)
}
