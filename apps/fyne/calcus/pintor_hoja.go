// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Lo que pintan las herramientas de la hoja: la cruz de la celda activa, las casillas, el
// texto girado o reducido, las fórmulas a la vista, el rastreo y el mensaje de entrada.

// veloCruz es `VELO_CRUZ`: el tinte de la fila y la columna de la celda activa.
const veloCruz = 0.09

// enCruz dice si esa celda va teñida: está en la fila o en la columna de la activa.
func (r *Rejilla) enCruz(c, f int) bool {
	return r.personal.Cruz && (c == r.sel.C) != (f == r.sel.F)
}

// formulaALaVista es la fórmula de la celda si hay que enseñarla en vez de su valor. Las que
// oculta la protección siguen dando su valor, y la fila de totales de una tabla, el suyo.
func (r *Rejilla) formulaALaVista(c, f int, papel string) (string, bool) {
	if !r.personal.Formulas || papel == papelTotal || r.L.FormulaOculta(c, f) {
		return "", false
	}
	html := r.L.HTML(c, f)
	return textoPlano(html), esFormula(html)
}

func hexColor(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// svgCasilla es `casillaSvg`: el cuadro y, si está marcada, el tic, del color de la letra.
func svgCasilla(marcada bool, tinta string) string {
	tic := ""
	if marcada {
		tic = `<path d="M4 8.2 7 11l5.2-6.2" fill="none" stroke="` + tinta + `" stroke-width="1.75"/>`
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect x="2" y="2" width="12" height="12" rx="2.5" fill="none" stroke="` +
		tinta + `" stroke-width="1.25"/>` + tic + `</svg>`
}

// pintarCasilla pone la casilla centrada en la celda.
func (cp *celdaPintada) pintarCasilla(marcada bool, tinta string, x, y, w, h, z float32) {
	cp.caja.Hide()
	cp.texto.Hide()
	cp.icono.Hide()
	cp.esconderSenal()
	col, ok := tokens.ParseColor(tinta)
	if !ok {
		col = Tinta
	}
	lado := min(LadoCasilla*z, w, h)
	cp.mini.poner(svgCasilla(marcada, hexColor(col)))
	cp.mini.raster.Move(fyne.NewPos(x+(w-lado)/2, y+(h-lado)/2))
	cp.mini.raster.Resize(fyne.NewSize(lado, lado))
	cp.mini.raster.Show()
}

func (cp *celdaPintada) esconderSenal() {
	if cp.senal != nil {
		cp.senal.raster.Hide()
	}
}

// reducirLetra es `shrink`: la letra que hace falta para que el texto quepa en `ancho`, al
// porcentaje entero de la web y sin bajar del 25 %.
func reducirLetra(tam, pide, ancho float32) float32 {
	if pide <= ancho || ancho <= 0 {
		return tam
	}
	return tam * max(25, float32(math.Floor(float64(ancho)/float64(pide)*100))) / 100
}

// contenidoGirado es lo que se ve en una celda girada; dos celdas con lo mismo comparten la
// imagen, y al desplazarse no se vuelve a girar nada.
type contenidoGirado struct {
	texto, icono, marca string
	html                string // lleva la letra de sus trozos, que el texto no distingue
	esc                 tema.Escalon
	fuente              string
	estilo              fyne.TextStyle
	tinta               color.NRGBA
	grados              int
	z                   float32
}

// topeGiradas son las imágenes giradas que se guardan; al pasarse se empieza de cero.
const topeGiradas = 256

type claveGirada struct {
	contenidoGirado
	w, h int
}

var (
	muGiradas sync.Mutex
	giradas   = map[claveGirada]image.Image{}
)

// textoGirado es el ráster del texto de una celda girada (`textoGirado` de format.ts): gira
// el texto y no la celda, así que los bordes y el fondo no se mueven.
type textoGirado struct {
	raster *canvas.Raster
	que    contenidoGirado
	trozos []trozoPintado
	fuente fyne.Resource
	tam    fyne.Size // sin girar
}

func nuevoTextoGirado() *textoGirado {
	g := &textoGirado{}
	g.raster = canvas.NewRaster(g.generar)
	g.raster.ScaleMode = canvas.ImageScaleSmooth
	return g
}

func (g *textoGirado) generar(w, h int) image.Image {
	if w <= 0 || h <= 0 || g.raster.Size().Width <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, max(w, 0), max(h, 0)))
	}
	muGiradas.Lock()
	defer muGiradas.Unlock()
	k := claveGirada{g.que, w, h}
	if img, ok := giradas[k]; ok {
		return img
	}
	if len(giradas) >= topeGiradas {
		clear(giradas)
	}
	q := g.que
	t := ui.Texto(q.texto, q.esc, ui.Normal, q.tinta)
	t.FontSource, t.TextStyle = g.fuente, q.estilo
	var objs []fyne.CanvasObject
	x := float32(0)
	for _, svg := range []string{q.icono, q.marca} {
		if svg == "" {
			continue
		}
		lado := LadoIconoCond * q.z
		i := nuevoRasterSVG()
		i.poner(svg)
		i.raster.Move(fyne.NewPos(x, (q.esc.Linea-lado)/2))
		i.raster.Resize(fyne.NewSize(lado, lado))
		objs = append(objs, i.raster)
		x += (LadoIconoCond + HuecoIconoCond) * q.z
	}
	if g.trozos == nil {
		ui.ColocarTexto(t, q.esc, x, 0)
		objs = append(objs, t)
	} else {
		celda := letraPintada{tam: q.esc.Tam, cara: g.fuente, estilo: q.estilo}
		lineaCon(g.trozos, celda, q.esc.Linea, q.esc.Linea).colocar(x, 0, q.esc.Linea, func() *canvas.Text {
			t := ui.Texto("", q.esc, ui.Normal, q.tinta)
			objs = append(objs, t)
			return t
		})
	}
	cont := container.NewWithoutLayout(objs...)
	cont.Resize(g.tam)
	img := iconos.GirarImagen(ui.Instantanea(cont, float32(w)/g.raster.Size().Width), float64(-q.grados))
	giradas[k] = img
	return img
}

// velarBarra pasa el velo de la cruz por encima de la barra de datos, si la hay.
func (cp *celdaPintada) velarBarra(primario color.NRGBA) {
	if col, ok := cp.barra.FillColor.(color.NRGBA); ok {
		cp.barra.FillColor = tokens.Aplanar(primario, veloCruz, col)
	}
}

// pintarGirado centra en la caja de la celda su contenido girado, con su icono y su señal
// delante, que ocupan `delante`.
func (cp *celdaPintada) pintarGirado(q contenidoGirado, trozos []trozoPintado, icono, senal string, delante, w, h float32) {
	if f := cp.texto.FontSource; f != nil {
		q.fuente = f.Name()
	}
	if icono != "" {
		q.icono = aspecto.SvgIcono(icono)
	}
	if senal != "" {
		q.marca = aspecto.SvgSenal(senal, hexColor(q.tinta))
	}
	if cp.giro == nil {
		cp.giro = nuevoTextoGirado()
		cp.caja.objs = append(cp.caja.objs, cp.giro.raster)
	}
	g := cp.giro
	largo := medirCon(cp.texto, q.texto)
	if trozos != nil {
		largo = anchoTrozos(trozos)
	}
	tam := fyne.NewSize(largo+delante, q.esc.Linea)
	s, c := math.Sincos(float64(q.grados) * math.Pi / 180)
	tw, th := float64(tam.Width), float64(tam.Height)
	env := fyne.NewSize(float32(math.Abs(tw*c)+math.Abs(th*s)), float32(math.Abs(tw*s)+math.Abs(th*c)))
	if g.que != q {
		g.que, g.trozos, g.fuente, g.tam = q, trozos, cp.texto.FontSource, tam
		g.raster.Refresh()
	}
	g.raster.Move(fyne.NewPos((w-env.Width)/2, (h-env.Height)/2))
	g.raster.Resize(env)
	g.raster.Show()
	cp.texto.Hide()
	cp.icono.Hide()
	cp.esconderSenal()
}

// ---- rastreo ----

// trazos escribe la recta que une dos puntos como trazos de `d` (0: seguida), solo por lo que cae en
// la ventana: el marco de una columna entera mide millones de píxeles.
func trazos(sb *strings.Builder, ax, ay, bx, by, trazo, hueco, w, h float64) {
	dx, dy := bx-ax, by-ay
	largo := math.Hypot(dx, dy)
	if largo == 0 {
		return
	}
	// Liang-Barsky, con un margen que deja fuera el remate del trazo.
	t0, t1 := 0.0, 1.0
	for _, l := range [4][2]float64{{-dx, ax + 4}, {dx, w + 4 - ax}, {-dy, ay + 4}, {dy, h + 4 - ay}} {
		switch t := l[1] / l[0]; {
		case l[0] == 0:
			if l[1] < 0 {
				return
			}
		case l[0] < 0:
			t0 = max(t0, t)
		default:
			t1 = min(t1, t)
		}
	}
	if t0 >= t1 {
		return
	}
	poner := func(a, b float64) {
		fmt.Fprintf(sb, "M%.1f %.1fL%.1f %.1f", ax+dx*a, ay+dy*a, ax+dx*b, ay+dy*b)
	}
	if trazo == 0 {
		poner(t0, t1)
		return
	}
	paso := (trazo + hueco) / largo
	for t := math.Floor(t0/paso) * paso; t < t1; t += paso {
		if a, b := max(t, t0), min(t+trazo/largo, t1); b > a {
			poner(a, b)
		}
	}
}

// svgRastreo es `marcasDeRastreo`: el marco de cada celda o rango y una flecha con la celda
// rastreada. Los precedentes van a trazos y los dependientes con línea llena: el sentido se
// distingue también sin ver la punta. Devuelve "" si no se ve nada. x0 e y0 son dónde
// empieza la ventana y w y h lo que mide, en px de la hoja.
func svgRastreo(ra *rastro, vw vista, x0, y0, w, h float64, tinta string) string {
	type caja struct{ x, y, w, h float64 }
	cajaDe := func(c1, f1, c2, f2 int) (caja, bool) {
		b := caja{
			x: float64(vw.cols.borde(c1)) - x0, y: float64(vw.filas.borde(f1)) - y0,
			w: float64(vw.cols.borde(c2+1) - vw.cols.borde(c1)), h: float64(vw.filas.borde(f2+1) - vw.filas.borde(f1)),
		}
		return b, b.w > 0 && b.h > 0
	}
	yo, ok := cajaDe(ra.de.C, ra.de.F, ra.de.C, ra.de.F)
	if !ok {
		return ""
	}
	centro := func(b caja) (float64, float64) {
		// De una columna entera, el principio: el centro queda fuera de la pantalla.
		return b.x + b.w/2, b.y + min(b.h, 4*float64(AltoCelda))/2
	}
	trazo, hueco := 0.0, 0.0
	if !ra.dependientes {
		trazo, hueco = 5, 3
	}
	var lineas, llenos strings.Builder
	cerca := func(x, y float64) bool { return x > -12 && y > -12 && x < w+12 && y < h+12 }
	for _, rc := range ra.aqui {
		b, ok := cajaDe(rc.C1, rc.R1, rc.C2, rc.R2)
		if !ok {
			continue
		}
		x1, y1, x2, y2 := b.x+1, b.y+1, b.x+b.w-1, b.y+b.h-1
		for _, l := range [4][4]float64{{x1, y1, x2, y1}, {x2, y1, x2, y2}, {x2, y2, x1, y2}, {x1, y2, x1, y1}} {
			trazos(&lineas, l[0], l[1], l[2], l[3], trazo, hueco, w, h)
		}
		dx, dy := centro(b)
		ax, ay := centro(yo)
		if ra.dependientes {
			dx, dy, ax, ay = ax, ay, dx, dy
		}
		trazos(&lineas, dx, dy, ax, ay, trazo, hueco, w, h)
		if cerca(dx, dy) {
			fmt.Fprintf(&llenos, `<circle cx="%.1f" cy="%.1f" r="3" fill="%s"/>`, dx, dy, tinta)
		}
		if cerca(ax, ay) {
			ang := math.Atan2(ay-dy, ax-dx)
			fmt.Fprintf(&llenos, `<path d="M%.1f %.1fL%.1f %.1fL%.1f %.1fZ" fill="%s"/>`, ax, ay,
				ax-9*math.Cos(ang+0.4), ay-9*math.Sin(ang+0.4), ax-9*math.Cos(ang-0.4), ay-9*math.Sin(ang-0.4), tinta)
		}
	}
	if lineas.Len() == 0 && llenos.Len() == 0 {
		return ""
	}
	d := ""
	if lineas.Len() > 0 {
		d = `<path d="` + lineas.String() + `" fill="none" stroke="` + tinta + `" stroke-width="1.5"/>`
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f">`, w, h) + d + llenos.String() + `</svg>`
}

// pintarRastreo pone las marcas sobre lo que se desplaza: lo inmovilizado y las cabeceras
// las tapan, como los marcos de la fórmula en edición.
func (rr *rejillaRenderer) pintarRastreo(v tema.Variante, vw vista, t fyne.Size) {
	ra := rr.r.Rastreo()
	finX, finY := vw.finFijas()
	w, h := t.Width-finX, t.Height-finY
	svg := ""
	if ra != nil && w > 0 && h > 0 {
		z := vw.z
		svg = svgRastreo(ra, vw, float64((finX-vw.ox()+vw.desX)/z), float64((finY-vw.oy()+vw.desY)/z),
			float64(w/z), float64(h/z), hexColor(tema.Color("primary-500", v)))
	}
	if svg == "" {
		if rr.rastreo != nil {
			rr.rastreo.raster.Hide()
		}
		return
	}
	if rr.rastreo == nil {
		rr.rastreo = nuevoRasterSVG()
		rr.recomponer()
	}
	rr.rastreo.poner(svg)
	rr.rastreo.raster.Move(fyne.NewPos(finX, finY))
	rr.rastreo.raster.Resize(fyne.NewSize(w, h))
	rr.rastreo.raster.Show()
}

// ---- mensaje de entrada ----

// avisoCelda es el recuadro del mensaje de entrada, que se rehace solo si cambia lo que dice.
type avisoCelda struct {
	titulo, texto string
	v             tema.Variante
	caja          *fyne.Container
}

// Las medidas de `avisoDeCelda`: `min-w-32 max-w-64 px-2 py-1.5`.
var (
	anchoMinAviso, anchoMaxAviso = tema.Espacio(32), tema.Espacio(64)
	pxAviso, pyAviso             = tema.Espacio(2), tema.Espacio(1.5)
)

func nuevoAvisoCelda(titulo, texto string, v tema.Variante) *avisoCelda {
	a := &avisoCelda{titulo: titulo, texto: texto, v: v}
	var lineas []*ui.Parrafo
	if titulo != "" {
		lineas = append(lineas, ui.NuevoParrafo(titulo, tema.TextoXS, ui.SemiNegrita, "text", v))
	}
	if texto != "" {
		lineas = append(lineas, ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text", v))
	}
	ancho := anchoMinAviso - 2*(pxAviso+tema.Borde)
	for _, p := range lineas {
		for l := range strings.SplitSeq(p.Texto, "\n") {
			ancho = max(ancho, ui.Medir(l, p.Escalon, p.Peso).Width)
		}
	}
	ancho = min(ancho+1, anchoMaxAviso-2*(pxAviso+tema.Borde))
	fondo := ui.NuevaCaja(tema.Color("menu-surface", v), tema.Color("border", v), tema.RadioLG)
	sombra := ui.NuevaSombra(tema.SombraMD, tema.RadioLG)
	objs := append([]fyne.CanvasObject{sombra.Objeto()}, fondo.Objetos()...)
	y := tema.Borde + pyAviso
	for _, p := range lineas {
		alto := ui.AltoA(p, ancho)
		p.Move(fyne.NewPos(tema.Borde+pxAviso, y))
		p.Resize(fyne.NewSize(ancho, alto))
		y += alto
		objs = append(objs, p)
	}
	tam := fyne.NewSize(ancho+2*(pxAviso+tema.Borde), y+pyAviso+tema.Borde)
	fondo.Redimensionar(tam)
	sombra.Ajustar(fyne.NewPos(0, 0), tam, v)
	a.caja = container.NewWithoutLayout(objs...)
	a.caja.Resize(tam)
	return a
}

// avisoEntrada es el mensaje de entrada de la celda activa, bajo ella (y bajo su enlace, si
// lo tiene); nil si no hay nada que decir. No lleva controles: el puntero lo atraviesa.
func (c *Lienzo) avisoEntrada(vw vista, conChip bool) fyne.CanvasObject {
	r := c.Rejilla
	m := r.MensajeEntrada()
	if m == nil || vw.filas.oculta(r.sel.F) || vw.cols.oculta(r.sel.C) {
		return nil
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if a := c.mensaje; a == nil || a.titulo != m.TituloAviso || a.texto != m.Aviso || a.v != v {
		c.mensaje = nuevoAvisoCelda(m.TituloAviso, m.Aviso, v)
	}
	_, h, _ := vw.caja(r.sel.C, r.sel.F)
	y := vw.y(r.sel.F) + h + SeparacionChipEnlace
	if conChip {
		y += c.chip.Size().Height + SeparacionChipEnlace
	}
	// En el borde de la ventana se corre lo justo para leerse entero.
	tam := c.mensaje.caja.Size()
	x := min(vw.x(r.sel.C), max(r.Size().Width-tam.Width-SeparacionChipEnlace, 0))
	if y+tam.Height > r.Size().Height {
		y = max(vw.y(r.sel.F)-tam.Height-SeparacionChipEnlace, 0)
	}
	c.mensaje.caja.Move(fyne.NewPos(x, y))
	return c.mensaje.caja
}
