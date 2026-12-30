// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// LOS FONDOS CON IMAGEN DE UN CORREO: `background-image`, con sus capas, y los degradados. Una
// caja los pinta con un `canvas.Raster`, que se rellena a los píxeles de la pantalla y solo
// cuando se ve.

const (
	// maxCapasFondo son las capas que se pintan de un fondo: el correo viene de fuera.
	maxCapasFondo = 6
	// tiraFondo es lo alto que es cada pedazo de un fondo: uno entero de un boletín largo no cabe
	// en una textura, y a trozos solo se rellenan los que se ven. maxTirasFondo es el tope de
	// pedazos, y maxPuntosFondo, el de los puntos de uno: de ahí en adelante se estira.
	tiraFondo      float32 = 1024
	maxTirasFondo          = 64
	maxPuntosFondo         = 8 << 20
)

// fondosCorreo son las propiedades `background-*` de un elemento, cada una con un valor por
// capa.
type fondosCorreo struct {
	capas  []capaFondo
	tam    []tamFondo
	pos    [][2]posFondo
	repite [][2]bool
	// propio dice que venían en un `background-image`: ver luzCorreo. enLetra es
	// `background-clip: text`.
	propio, enLetra bool
}

// capaFondo es una imagen por su `url()` o un degradado; vacía, un `none`.
type capaFondo struct {
	src  string
	grad *degradado
}

func (c capaFondo) vacia() bool { return c.src == "" && c.grad == nil }

type tamFondo struct {
	encaje string // cover, contain o, vacío, lo que digan las medidas
	an, al medidaCSS
}

// posFondo es un `background-position`: un tanto del hueco que queda, más unos px.
type posFondo struct{ ciento, px float32 }

// luzCorreo es un elemento que de noche se queda con sus colores, con todo lo que lleva: la web
// le da la vuelta a la luz dos veces al que trae un `background-image`, porque una foto en
// negativo no se entiende. fuera es el que lo envuelve.
type luzCorreo struct {
	fondos *fondosCorreo
	fondo  color.NRGBA
	fuera  *luzCorreo
}

func (f *fondosCorreo) hay() bool {
	return f != nil && slices.ContainsFunc(f.capas, func(c capaFondo) bool { return !c.vacia() })
}

func (f *fondosCorreo) conFoto() bool {
	return f != nil && slices.ContainsFunc(f.capas, func(c capaFondo) bool { return c.src != "" })
}

// declararFondo son `background` y sus propiedades sueltas.
func (e *estiloCorreo) declararFondo(prop, valor string) {
	if prop == "background-color" {
		if c, ok := tokens.ParseColor(valor); ok {
			e.fondo = c
		}
		return
	}
	if prop == "background" {
		e.atajoFondo(valor)
		return
	}
	if e.fondos == nil {
		e.fondos = &fondosCorreo{}
	}
	f := e.fondos
	capas := PartirCSS(valor, ',')
	capas = capas[:min(len(capas), maxCapasFondo)]
	switch prop {
	case "background-image":
		f.capas, f.propio = nil, true
		for _, c := range capas {
			f.capas = append(f.capas, leerCapaFondo(c))
		}
	case "background-size":
		f.tam = nil
		for _, c := range capas {
			f.tam = append(f.tam, tamDeFondo(CamposCSS(strings.ToLower(c)), e.tam))
		}
	case "background-position":
		f.pos = nil
		for _, c := range capas {
			f.pos = append(f.pos, posDeFondo(CamposCSS(strings.ToLower(c)), e.tam))
		}
	case "background-repeat":
		f.repite = nil
		for _, c := range capas {
			f.repite = append(f.repite, repiteFondo(CamposCSS(strings.ToLower(c))))
		}
	case "background-clip", "-webkit-background-clip":
		f.enLetra = strings.EqualFold(valor, "text")
	}
}

// atajoFondo es `background`, que pone todo lo que dice y quita lo que no.
func (e *estiloCorreo) atajoFondo(valor string) {
	if c, ok := tokens.ParseColor(valor); ok { // lo de casi siempre
		e.fondo, e.fondos = c, nil
		return
	}
	e.fondo, e.fondos = color.NRGBA{}, &fondosCorreo{}
	for i, capa := range PartirCSS(valor, ',') {
		if i == maxCapasFondo {
			break
		}
		var (
			c          capaFondo
			pos, tam   []string
			rep        []string
			enElTamano bool
		)
		for _, tok := range CamposCSS(separarBarra(capa)) {
			v := strings.ToLower(tok)
			switch v {
			case "/":
				enElTamano = true
				continue
			case "repeat", "no-repeat", "repeat-x", "repeat-y", "round", "space":
				rep = append(rep, v)
				continue
			case "text":
				e.fondos.enLetra = true
				continue
			case "none", "scroll", "fixed", "local", "border-box", "padding-box", "content-box":
				continue
			}
			if x := leerCapaFondo(tok); !x.vacia() {
				c = x
				continue
			}
			if col, ok := tokens.ParseColor(tok); ok {
				e.fondo = col
				continue
			}
			if enElTamano {
				tam = append(tam, v)
			} else {
				pos = append(pos, v)
			}
		}
		f := e.fondos
		f.capas, f.tam = append(f.capas, c), append(f.tam, tamDeFondo(tam, e.tam))
		f.pos, f.repite = append(f.pos, posDeFondo(pos, e.tam)), append(f.repite, repiteFondo(rep))
	}
}

// cerrarFondos deja los fondos de un elemento como se van a pintar, ya con todo su estilo leído.
func (e *estiloCorreo) cerrarFondos() {
	f := e.fondos
	if f == nil {
		return
	}
	if f.enLetra {
		// El fondo solo se ve por dentro de la letra, que va transparente: aquí, la letra va del
		// primer color del degradado.
		for _, c := range f.capas {
			if c.grad != nil && e.tinta.de == tintaPropia && e.tinta.c.A == 0 {
				e.tinta = propia(c.grad.paradas[0].c)
			}
		}
		e.fondos, e.fondo = nil, color.NRGBA{}
		return
	}
	if f.hay() && (f.propio || f.conFoto()) {
		e.luz = &luzCorreo{fondos: f, fondo: e.fondo, fuera: e.luz}
	}
}

// separarBarra aparta la barra que separa la posición del tamaño: `center/cover`.
func separarBarra(s string) string { return strings.Join(PartirCSS(s, '/'), " / ") }

func leerCapaFondo(tok string) capaFondo {
	if u, ok := URLDeCSS(tok); ok {
		return capaFondo{src: u}
	}
	return capaFondo{grad: leerDegradado(tok)}
}

// URLDeCSS es la dirección de un `url(…)`, con o sin comillas.
func URLDeCSS(tok string) (string, bool) {
	tok = strings.TrimSpace(tok)
	if len(tok) < len("url()") || !strings.EqualFold(tok[:4], "url(") || tok[len(tok)-1] != ')' {
		return "", false
	}
	u, malas := strings.TrimSpace(tok[4:len(tok)-1]), "\"'( "
	if n := len(u); n >= 2 && (u[0] == '"' || u[0] == '\'') && u[n-1] == u[0] {
		u, malas = strings.TrimSpace(u[1:n-1]), u[:1]
	}
	return u, u != "" && !strings.ContainsAny(u, malas) // la mal escrita no es ninguna
}

func tamDeFondo(f []string, em float32) tamFondo {
	if len(f) == 0 {
		return tamFondo{}
	}
	if f[0] == "cover" || f[0] == "contain" {
		return tamFondo{encaje: f[0]}
	}
	t := tamFondo{}
	t.an, _ = medidaCSSDe(f[0], em)
	if len(f) > 1 {
		t.al, _ = medidaCSSDe(f[1], em)
	}
	return t
}

func repiteFondo(f []string) [2]bool {
	if len(f) == 0 {
		return [2]bool{true, true}
	}
	switch f[0] {
	case "repeat-x":
		return [2]bool{true, false}
	case "repeat-y":
		return [2]bool{false, true}
	}
	return [2]bool{f[0] != "no-repeat", f[min(1, len(f)-1)] != "no-repeat"}
}

// posDeFondo lee de una a cuatro partes: `center`, `right top`, `20px 50%`, `right 10px bottom`.
func posDeFondo(f []string, em float32) [2]posFondo {
	if len(f) == 0 {
		return [2]posFondo{}
	}
	var x, y, anterior *posFondo // anterior es el lado que se acaba de decir: lo que sigue es su distancia
	for i, v := range f {
		switch v {
		case "left", "right":
			x = &posFondo{}
			if v == "right" {
				x.ciento = 100
			}
			anterior = x
		case "top", "bottom":
			y = &posFondo{}
			if v == "bottom" {
				y.ciento = 100
			}
			anterior = y
		case "center":
			// Es el medio de lo que no se diga: solo hace falta apuntarlo si lo que sigue es una
			// medida, que va entonces en vertical.
			if x == nil && i < len(f)-1 && f[i+1] != "left" && f[i+1] != "right" {
				x = &posFondo{ciento: 50}
			}
			anterior = nil
		default:
			m, ok := medidaCSSDe(v, em)
			if !ok {
				continue
			}
			p := posFondo{px: m.v}
			if m.u == enCiento {
				p = posFondo{ciento: m.v}
			}
			switch {
			case anterior != nil && len(f) > 2 && anterior.ciento == 100: // desde la derecha o desde abajo
				anterior.ciento, anterior.px = 100-p.ciento, -p.px
			case anterior != nil && len(f) > 2:
				*anterior = p
			case x == nil:
				x = &p
			default:
				y = &p
			}
			anterior = nil
		}
	}
	medio := posFondo{ciento: 50}
	return [2]posFondo{*cmp.Or(x, &medio), *cmp.Or(y, &medio)}
}

// ---- Los degradados ----

// degradado es un `linear-gradient`: hacia dónde va, en radianes desde arriba y como un reloj, o
// a qué esquina, y sus colores.
type degradado struct {
	angulo  float64
	esquina [2]float64 // a dónde apunta, si es a una esquina: el ángulo depende de la caja
	repite  bool
	paradas []paradaColor
}

type paradaColor struct {
	c   color.NRGBA
	en  medidaCSS
	hay bool
}

// maxParadas son los colores que se leen de un degradado.
const maxParadas = 32

// leerDegradado lee un `linear-gradient(…)`, también con prefijo; nil si es otra cosa.
func leerDegradado(tok string) *degradado {
	v := strings.ToLower(strings.TrimSpace(tok))
	v, viejo := strings.CutPrefix(v, "-webkit-")
	v, repite := strings.CutPrefix(v, "repeating-")
	v, ok := strings.CutPrefix(v, "linear-gradient(")
	if !ok || !strings.HasSuffix(v, ")") {
		return nil
	}
	partes := PartirCSS(strings.TrimSuffix(v, ")"), ',')
	g := &degradado{angulo: math.Pi, repite: repite}
	if len(partes) > 0 && g.direccion(CamposCSS(partes[0]), viejo) {
		partes = partes[1:]
	}
	for _, p := range partes[:min(len(partes), maxParadas)] {
		f := CamposCSS(p)
		if len(f) == 0 {
			continue
		}
		c, ok := tokens.ParseColor(f[0])
		if !ok {
			continue // una pista de color, o un color que no se entiende
		}
		if len(f) == 1 {
			g.paradas = append(g.paradas, paradaColor{c: c})
		}
		for _, s := range f[1:min(len(f), 3)] {
			m, ok := medidaCSSDe(s, tamCorreo)
			g.paradas = append(g.paradas, paradaColor{c, m, ok && (m.u == enPx || m.u == enCiento)})
		}
	}
	if len(g.paradas) == 0 {
		return nil
	}
	return g
}

// direccion lee `45deg`, `to right`, `to bottom left` o, con el prefijo viejo, de dónde viene.
func (g *degradado) direccion(f []string, viejo bool) bool {
	if len(f) == 0 {
		return false
	}
	for _, u := range []struct {
		sufijo string
		por    float64
	}{{"deg", math.Pi / 180}, {"grad", math.Pi / 200}, {"rad", 1}, {"turn", 2 * math.Pi}} {
		n, ok := strings.CutSuffix(f[0], u.sufijo)
		if !ok {
			continue
		}
		a, err := strconv.ParseFloat(n, 64)
		if err != nil || math.IsNaN(a) || math.IsInf(a, 0) {
			continue
		}
		if g.angulo = math.Mod(a*u.por, 2*math.Pi); viejo {
			g.angulo = math.Pi/2 - g.angulo
		}
		return true
	}
	signo := 1.0
	if f[0] == "to" {
		f = f[1:]
	} else if signo = -1; !viejo {
		return false
	}
	var d [2]float64
	for _, l := range f {
		switch l {
		case "left":
			d[0] = -signo
		case "right":
			d[0] = signo
		case "top":
			d[1] = -signo
		case "bottom":
			d[1] = signo
		default:
			return false
		}
	}
	if d[0] != 0 && d[1] != 0 {
		g.esquina = d
	}
	g.angulo = math.Atan2(d[0], -d[1])
	return true
}

// con es el mismo degradado con otros colores.
func (g *degradado) con(otra func(color.NRGBA) color.NRGBA) *degradado {
	otro := *g
	otro.paradas = slices.Clone(g.paradas)
	for i := range otro.paradas {
		otro.paradas[i].c = otra(otro.paradas[i].c)
	}
	return &otro
}

// ajustar son las paradas a lo largo de `largo` px, de menos a más y con las que no dicen dónde
// van repartidas entre sus vecinas.
func (g *degradado) ajustar(largo, k float64) []float64 {
	n := len(g.paradas)
	out := make([]float64, n)
	for i, p := range g.paradas {
		switch {
		case p.hay && p.en.u == enCiento:
			out[i] = float64(p.en.v) / 100
		case p.hay:
			out[i] = float64(p.en.v) * k / max(largo, 1)
		case i == n-1:
			out[i] = 1
		case i > 0:
			out[i] = math.NaN()
		}
	}
	for i := 1; i < n; i++ {
		if math.IsNaN(out[i]) {
			j := i
			for math.IsNaN(out[j]) {
				j++
			}
			for ; i < j; i++ {
				out[i] = out[i-1] + (max(out[j], out[i-1])-out[i-1])/float64(j-i+1)
			}
		}
		out[i] = max(out[i], out[i-1])
	}
	return out
}

func premultiplicado(c color.NRGBA) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8 & 0xff), uint8(g >> 8 & 0xff), uint8(b >> 8 & 0xff), uint8(a >> 8 & 0xff)}
}

// tabla son 1024 colores del degradado, premultiplicados, de cero a uno.
func (g *degradado) tabla(paradas []float64) *[1024]color.RGBA {
	out := &[1024]color.RGBA{}
	desde, tramo := 0.0, 1.0
	if g.repite {
		desde, tramo = paradas[0], paradas[len(paradas)-1]-paradas[0]
	}
	j := 0
	for i := range out {
		t := desde + tramo*float64(i)/(float64(len(out))-1)
		for j < len(paradas) && paradas[j] < t {
			j++
		}
		a, b := premultiplicado(g.paradas[max(j-1, 0)].c), premultiplicado(g.paradas[min(j, len(paradas)-1)].c)
		f := 0.0
		if j > 0 && j < len(paradas) && paradas[j] > paradas[j-1] {
			f = (t - paradas[j-1]) / (paradas[j] - paradas[j-1])
		}
		canal := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*f)) }
		out[i] = color.RGBA{canal(a.R, b.R), canal(a.G, b.G), canal(a.B, b.B), canal(a.A, b.A)}
	}
	return out
}

// pintar pone el degradado de una caja `r` en `dst`, que puede ser solo un trozo de ella; k son
// los puntos de un px de CSS.
func (g *degradado) pintar(dst *image.RGBA, r image.Rectangle, k float64) {
	w, h := float64(r.Dx()), float64(r.Dy())
	ang := g.angulo
	if g.esquina != [2]float64{} {
		// Hacia una esquina, la línea del medio pasa por las otras dos.
		ang = math.Atan2(g.esquina[0]*h, -g.esquina[1]*w)
	}
	dx, dy := math.Sin(ang), -math.Cos(ang)
	largo := math.Abs(w*dx) + math.Abs(h*dy)
	paradas := g.ajustar(largo, k)
	colores := g.tabla(paradas)
	desde, tramo := 0.0, 1.0
	if g.repite {
		desde, tramo = paradas[0], paradas[len(paradas)-1]-paradas[0]
	}
	if largo <= 0 || tramo <= 0 {
		draw.Draw(dst, r, image.NewUniform(g.paradas[len(g.paradas)-1].c), image.Point{}, draw.Over)
		return
	}
	zona := r.Intersect(dst.Bounds())
	fila := image.NewRGBA(image.Rect(0, 0, zona.Dx(), 1))
	for y := zona.Min.Y; y < zona.Max.Y; y++ {
		t := ((float64(zona.Min.X-r.Min.X)+0.5-w/2)*dx+(float64(y-r.Min.Y)+0.5-h/2)*dy)/largo + 0.5
		for x := range zona.Dx() {
			u := (t + float64(x)*dx/largo - desde) / tramo
			if g.repite {
				u -= math.Floor(u)
			}
			c := colores[int(min(max(u, 0), 1)*float64(len(colores)-1)+0.5)]
			copy(fila.Pix[4*x:4*x+4], []uint8{c.R, c.G, c.B, c.A})
		}
		draw.Draw(dst, image.Rect(zona.Min.X, y, zona.Max.X, y+1), fila, image.Point{}, draw.Over)
	}
}

// ---- El pintado ----

// capaPintada es una capa ya resuelta: su imagen o su degradado, y cómo se pone.
type capaPintada struct {
	img    image.Image
	grad   *degradado
	tam    tamFondo
	pos    [2]posFondo
	repite [2]bool
}

// capasDe son las capas de `e` que se pueden pintar, de la de encima a la de debajo. La imagen
// que no está —bloqueada, o que no ha llegado— no es ninguna: se ve el color.
func (q *maquetaCorreo) capasDe(e *estiloCorreo) []capaPintada {
	f := e.fondos
	if !f.hay() {
		return nil
	}
	var out []capaPintada
	for i, c := range f.capas {
		p := capaPintada{grad: c.grad, repite: [2]bool{true, true}}
		if c.src != "" {
			p.img = q.imagenDe(c.src)
		}
		if p.grad == nil && p.img == nil {
			continue
		}
		if p.grad != nil && q.invierte(e.luz) {
			p.grad = p.grad.con(deNoche)
		}
		if n := len(f.tam); n > 0 {
			p.tam = f.tam[i%n]
		}
		if n := len(f.pos); n > 0 {
			p.pos = f.pos[i%n]
		}
		if n := len(f.repite); n > 0 {
			p.repite = f.repite[i%n]
		}
		out = append(out, p)
	}
	return out
}

// invierte dice si a lo de dentro de `l` hay que darle la vuelta a la luz.
//
// La web se la deja a quien trae un `background-image` aunque la imagen esté bloqueada, y su
// letra oscura cae entonces sobre el fondo oscuro del lector. Aquí, solo si debajo hay algo: su
// imagen o su color.
func (q *maquetaCorreo) invierte(l *luzCorreo) bool {
	if !q.noche || l == nil {
		return q.noche
	}
	si, ya := q.luces[l]
	if !ya {
		debajo := l.fondo.A == 0xff || slices.ContainsFunc(l.fondos.capas, func(c capaFondo) bool {
			return c.grad != nil || c.src != "" && q.imagenDe(c.src) != nil
		})
		si = !debajo && q.invierte(l.fuera)
		q.luces[l] = si
	}
	return si
}

// medida es lo que mide una vez la capa en una caja de w × h, y dónde empieza; todo en puntos,
// con k por px de CSS.
func (c *capaPintada) medida(w, h, k float32) (x, y, an, al float32) {
	nw, nh := w, h
	if c.img != nil {
		t := c.img.Bounds().Size()
		nw, nh = max(float32(t.X), 1)*k, max(float32(t.Y), 1)*k
	}
	an, al = nw, nh
	encaje := c.tam.encaje
	if svg, ok := c.img.(*SVG); ok && svg.suelto && c.tam == (tamFondo{}) {
		encaje = "contain" // sin medida propia, lo que quepa
	}
	switch encaje {
	case "cover", "contain":
		f := max(w/nw, h/nh)
		if encaje == "contain" {
			f = min(w/nw, h/nh)
		}
		an, al = nw*f, nh*f
	default:
		conAn, conAl := c.tam.an.u == enPx || c.tam.an.u == enCiento, c.tam.al.u == enPx || c.tam.al.u == enCiento
		if conAn {
			an = c.tam.an.de(w, k)
		}
		if conAl {
			al = c.tam.al.de(h, k)
		}
		switch {
		case conAn && !conAl && c.img != nil:
			al = an * nh / nw
		case conAl && !conAn && c.img != nil:
			an = al * nw / nh
		}
	}
	x = c.pos[0].ciento/100*(w-an) + c.pos[0].px*k
	y = c.pos[1].ciento/100*(h-al) + c.pos[1].px*k
	return x, y, an, al
}

// una pinta la capa una vez en `r`.
func (c *capaPintada) una(dst *image.RGBA, r image.Rectangle, k float64) {
	if svg, ok := c.img.(*SVG); ok {
		im := svg.A(r.Dx(), r.Dy(), color.NRGBA{A: 0xff})
		xdraw.ApproxBiLinear.Scale(dst, r, im, im.Bounds(), xdraw.Over, nil)
		return
	}
	switch {
	case c.grad != nil:
		c.grad.pintar(dst, r, k)
	case r.Dx() < c.img.Bounds().Dx():
		// Al encoger, con todos los puntos de la foto: si no, salen dientes.
		xdraw.CatmullRom.Scale(dst, r, c.img, c.img.Bounds(), xdraw.Over, nil)
	default:
		xdraw.ApproxBiLinear.Scale(dst, r, c.img, c.img.Bounds(), xdraw.Over, nil)
	}
}

// pintar pone la capa en `dst`, que empieza en el punto `y0` de una caja que está en (ox, oy) y
// mide w × h.
func (c *capaPintada) pintar(dst *image.RGBA, ox, oy, w, h, k float32) {
	x, y, an, al := c.medida(w, h, k)
	const tope = 1 << 20 // más allá no hay pantalla, y las cuentas se salen de un entero
	if !(an > 0 && al > 0 && an < tope && al < tope && x > -tope && x < tope && y > -tope && y < tope) {
		return
	}
	red := func(v float32) int { return int(math.Round(float64(v))) }
	tw, th := max(red(an), 1), max(red(al), 1)
	r := image.Rect(0, 0, tw, th).Add(image.Pt(red(ox+x), red(oy+y)))
	b := dst.Bounds()
	if !c.repite[0] || !c.repite[1] {
		// Lo que no se repite no pasa del relleno: el borde queda sin él.
		if dentro, ok := dst.SubImage(image.Rect(red(ox), red(oy), red(ox+w), red(oy+h))).(*image.RGBA); ok {
			dst = dentro
		}
	}
	if !c.repite[0] {
		b.Min.X, b.Max.X = r.Min.X, r.Max.X
	}
	if !c.repite[1] {
		b.Min.Y, b.Max.Y = r.Min.Y, r.Max.Y
	}
	if b.In(r) || r.Eq(b) {
		c.una(dst, r, float64(k))
		return
	}
	azulejos(dst, b, r, func(d *image.RGBA) { c.una(d, d.Bounds(), float64(k)) })
}

// azulejos repite por `b` lo que pinta `una`, con un azulejo en `r`.
func azulejos(dst *image.RGBA, b, r image.Rectangle, una func(*image.RGBA)) {
	tw, th := r.Dx(), r.Dy()
	if tw*th > maxPuntosFondo {
		return
	}
	azulejo := image.NewRGBA(image.Rect(0, 0, tw, th))
	una(azulejo)
	// Uno de un punto son millones de copias: se juntan antes en uno más grande.
	const lado = 64
	if nx, ny := (lado+tw-1)/tw, (lado+th-1)/th; nx > 1 || ny > 1 {
		grande := image.NewRGBA(image.Rect(0, 0, tw*nx, th*ny))
		for j := range ny {
			for i := range nx {
				draw.Draw(grande, azulejo.Bounds().Add(image.Pt(i*tw, j*th)), azulejo, image.Point{}, draw.Src)
			}
		}
		azulejo, tw, th = grande, tw*nx, th*ny
	}
	op := draw.Over
	if azulejo.Opaque() {
		op = draw.Src // lo mismo, copiando
	}
	atras := func(v, desde, paso int) int { return v - (((v-desde)%paso)+paso)%paso }
	zona := b.Intersect(dst.Bounds())
	for y := atras(zona.Min.Y, r.Min.Y, th); y < zona.Max.Y; y += th {
		for x := atras(zona.Min.X, r.Min.X, tw); x < zona.Max.X; x += tw {
			sitio := image.Rect(x, y, x+tw, y+th)
			trozo := sitio.Intersect(zona)
			draw.Draw(dst, trozo, azulejo, trozo.Min.Sub(sitio.Min), op)
		}
	}
}

// pintarCapas son los objetos de las capas de `p` en la caja `a`, con sus esquinas recortadas.
func pintarCapas(a Adorno, radio [4]float32) []fyne.CanvasObject {
	if a.An <= 0 || a.Al <= 0 {
		return nil
	}
	paso := max(tiraFondo, float32(math.Ceil(float64(a.Al/maxTirasFondo))))
	var out []fyne.CanvasObject
	for y := float32(0); y < a.Al; y += paso {
		al := min(paso, a.Al-y)
		r := canvas.NewRaster(func(w, h int) image.Image { return a.correo.tira(a, radio, y, al, w, h) })
		r.Move(fyne.NewPos(a.X, a.Y+y))
		r.Resize(fyne.NewSize(a.An, al))
		out = append(out, r)
	}
	return out
}

// tira es el pedazo del fondo que empieza en `y` y mide `al`, en w × h puntos.
func (p *pinturaCorreo) tira(a Adorno, radio [4]float32, y, al float32, w, h int) image.Image {
	if w <= 0 || h <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if f := math.Sqrt(float64(w) * float64(h) / maxPuntosFondo); f > 1 {
		w, h = max(int(float64(w)/f), 1), max(int(float64(h)/f), 1)
	}
	// Si una medida es disparatada, la otra se queda en un punto: no pasa nada por estirarlo.
	w, h = min(w, maxPuntosFondo), min(h, maxPuntosFondo/min(w, maxPuntosFondo))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	esc := float32(h) / al
	izq, arriba := p.borde[ladoIzquierda].an, p.borde[ladoArriba].an
	an, alto := a.An-izq-p.borde[ladoDerecha].an, a.Al-arriba-p.borde[ladoAbajo].an
	for _, c := range slices.Backward(p.capas) {
		c.pintar(dst, izq*esc, (arriba-y)*esc, an*esc, alto*esc, p.k*esc)
	}
	redondearEsquinas(dst, a, radio, y, esc)
	return dst
}

// redondearEsquinas quita de `dst`, que empieza en `y` de la caja `a`, lo que cae fuera de sus
// esquinas.
func redondearEsquinas(dst *image.RGBA, a Adorno, radio [4]float32, y, esc float32) {
	w, h, y0 := float64(a.An*esc), float64(a.Al*esc), float64(y*esc)
	for i, r32 := range radio {
		if r := float64(r32 * esc); r > 0 {
			cx, cy := r, r-y0
			if i == 1 || i == 2 {
				cx = w - r
			}
			if i >= 2 {
				cy = h - r - y0
			}
			quitarEsquina(dst, cx, cy, r, i == 1 || i == 2, i >= 2)
		}
	}
}

// quitarEsquina borra lo que pasa del arco de centro (cx, cy) y radio r hacia su esquina.
func quitarEsquina(dst *image.RGBA, cx, cy, r float64, derecha, abajo bool) {
	zona := image.Rect(int(math.Floor(cx-r)), int(math.Floor(cy-r)), int(math.Ceil(cx+r)), int(math.Ceil(cy+r))).Intersect(dst.Bounds())
	for py := zona.Min.Y; py < zona.Max.Y; py++ {
		dy := float64(py) + 0.5 - cy
		for px := zona.Min.X; px < zona.Max.X && dy > 0 == abajo; px++ {
			dx := float64(px) + 0.5 - cx
			queda := r + 0.5 - math.Hypot(dx, dy)
			if dx > 0 != derecha || queda >= 1 {
				continue
			}
			o := dst.PixOffset(px, py)
			for k := range 4 {
				dst.Pix[o+k] = uint8(float64(dst.Pix[o+k]) * max(queda, 0))
			}
		}
	}
}

// pintarConCapas es la caja que lleva imágenes en su fondo: su color, ellas y, encima, el borde.
func pintarConCapas(a Adorno, radio [4]float32) []fyne.CanvasObject {
	p := a.correo
	var out []fyne.CanvasObject
	if p.fondo.A > 0 {
		out = append(out, redondeada(p.fondo, a, 0, radio))
	}
	out = append(out, pintarCapas(a, radio)...)
	if b := p.borde; bordeRedondo(b, radio) {
		r := redondeada(color.NRGBA{}, a, b[0].an/2, radio)
		r.StrokeColor, r.StrokeWidth = b[0].c, b[0].an
		return append(out, r)
	}
	for i, b := range p.borde {
		out = append(out, pintarBorde(b, i, a)...)
	}
	return out
}

// bordeRedondo dice si el borde se pinta entero y no lado a lado: es el mismo en los cuatro y la
// caja tiene esquinas.
func bordeRedondo(b [4]bordePintado, radio [4]float32) bool {
	return radio != [4]float32{} && b[0].an > 0 && b[0] == b[1] && b[1] == b[2] && b[2] == b[3] && b[0].tipo == "solid"
}
