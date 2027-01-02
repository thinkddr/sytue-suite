// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"crypto/sha256"
	"encoding/json"
	"image"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// maxLadoDePintura es el del lienzo de una capa de pintura. Una foto mayor se pinta con él
// estirado: el borde de un trazo no tiene tanto detalle como una hoja de un árbol.
const maxLadoDePintura = 4096

// maxPosado son los píxeles que puede tocar una capa entre todos sus toques: unos segundos. Una
// receta escrita a mala idea los pasaría en miles de veces, y entonces se pinta más en pequeño.
var maxPosado = 3e9

// medioDePintura es el de los lienzos de una foto que se está pintando a ese tamaño, con `minimo` de
// lado por lo menos.
func medioDePintura(t transformacion, minimo float64, trazos []domain.Trazo, puntas []domain.Punta) medio {
	m := medioDe(t.ow, t.oh, t.lejos, min(maxLadoDePintura, max(minimo, math.Round(t.largo*t.escalaMarco))))
	if posado := posadoEn(trazos, puntas, m); posado > maxPosado {
		m = medioDe(t.ow, t.oh, t.lejos, m.lado*math.Sqrt(maxPosado/posado))
	}
	return m
}

// posadoEn son los píxeles que tocan esos trazos en un plano.
func posadoEn(trazos []domain.Trazo, puntas []domain.Punta, m medio) (n float64) {
	for _, t := range trazos {
		if t.EsZona() {
			continue
		}
		p, m, peso := puntaDe(t, puntas), m, 1.0
		if t.Param("brocha", 0) > 0 {
			m, peso = planoDeMezcla(t, m), pesoDeMezcla
		}
		for i, una := range append([]domain.Punta{p}, p.Otras...) {
			t := t
			if i > 0 {
				t.Radio *= una.Param("escala")
			}
			d := 2 * t.Radio * m.lado
			n += peso * float64(copiasDe(t)) * (largoDe(t, m)*m.lado/(d*cadaCuanto(t, una)) + 1) * min(d*d, float64(m.w*m.h))
		}
	}
	return n
}

// puntaDe es la de un trazo; sin ninguna, un círculo, tan grande como se apriete.
func puntaDe(t domain.Trazo, puntas []domain.Punta) domain.Punta {
	if t.Punta >= 1 && t.Punta <= len(puntas) {
		return puntas[t.Punta-1]
	}
	if t.Canales[domain.CanalPresion] == nil {
		return domain.Punta{}
	}
	return domain.Punta{Varia: []domain.Variacion{{Que: "tamanyo", Con: domain.CanalPresion, Cuanto: 1}}}
}

// lienzoPintado es una capa de pintura con sus primeros trazos.
type lienzoPintado struct {
	*image.NRGBA
	// carga es lo que lleva la brocha al acabar el último trazo que mezcla.
	carga gota
}

// pintura va poniendo trazos en un lienzo.
type pintura struct {
	parar parada
	m     medio
	l     lienzoPintado
	// debajo es la foto en el plano, para lo que mezcla con ella o la mira.
	debajo func() *image.NRGBA
}

// trazo pone uno más.
func (z *pintura) trazo(t domain.Trazo, puntas []domain.Punta) {
	op := t.Param("opacidad", 1)
	if op <= 0 {
		return
	}
	k := &capa{clase: pone, mezcla: mezclaDe(t.Mezcla)}
	if t.Borrar || t.Mezcla == "borrar" {
		k.clase = borra
	}
	fija := t.Param("protege", 0) != 0
	color := rgb{t.Param("r", 0), t.Param("g", 0), t.Param("b", 0)}
	if t.EsZona() {
		b := &pincel{medio: z.m}
		tapa := make([]uint8, b.w*b.h)
		b.rellenar(tapa, t)
		caja := cajaDeAlfa(&image.Alpha{Pix: tapa, Stride: b.w, Rect: z.m.rect()})
		m := &mano{Rectangle: caja, tapa: make([]uint16, caja.Dx()*caja.Dy())}
		for i := range m.tapa {
			m.tapa[i] = uint16(tapa[(caja.Min.Y+i/caja.Dx())*b.w+caja.Min.X+i%caja.Dx()]) * 257
		}
		caer(z.l.NRGBA, m, color, k, op, fija)
		return
	}
	p := puntaDe(t, puntas)
	if t.Param("brocha", 0) > 0 && !t.Borrar {
		z.mezclar(t, p, color, op, k, fija)
		return
	}
	m := z.mano(t, p, 0, color, nil)
	if len(p.Otras) == 0 {
		if m != nil {
			caer(z.l.NRGBA, m, color, k, op, fija)
		}
		return
	}
	// Las de dentro caen sobre la grande, y lo que sale de todas, sobre lo pintado.
	junto := image.NewNRGBA(z.m.rect())
	pon := func(m *mano, mezcla string) {
		if m == nil {
			return
		}
		suya := &capa{clase: pone, mezcla: mezclaDe(mezcla)}
		if mezcla == "borrar" {
			suya.clase = borra
		}
		caer(junto, m, color, suya, 1, false)
	}
	dentro := func(detras bool) {
		for i, o := range p.Otras {
			if (o.Param("detras") != 0) != detras {
				continue
			}
			suyo := t
			suyo.Radio *= o.Param("escala")
			if o.Param("mismopaso") != 0 {
				o = o.Clonar()
				if o.Params == nil {
					o.Params = map[string]float64{}
				}
				o.Params["separa"] = p.Param("separa") / o.Param("escala")
			}
			pon(z.mano(suyo, o, i+1, color, nil), o.Mezcla)
		}
	}
	dentro(true)
	pon(m, "")
	dentro(false)
	caerEntera(z.l.NRGBA, junto, k, op, fija)
}

// mano posa la punta por donde pasa el trazo; nil si no cae nada en el plano.
func (z *pintura) mano(t domain.Trazo, p domain.Punta, cual int, color rgb, solo func(z ristra, i int, d *toque) *recorte) *mano {
	r := ristraDe(t, p, z.m, cual, cadaCuanto(t, p))
	if r.caja.Empty() || len(r.toques) == 0 {
		return nil
	}
	g := golpeDe(p, r, z.m)
	var tinta func(d *toque) [3]float32
	deDibujo := false
	for _, f := range g.formas {
		deDibujo = deDibujo || f.color
	}
	switch {
	case deDibujo:
		tinta = func(d *toque) [3]float32 {
			return [3]float32{float32(d.color[0]), float32(d.color[1]), float32(d.color[2])}
		}
	case r.colores:
		tinta = func(d *toque) [3]float32 {
			c := cambiado(color, d.color)
			return [3]float32{float32(c[0]), float32(c[1]), float32(c[2])}
		}
	}
	var donde func(i int, d *toque) *recorte
	if solo != nil {
		donde = func(i int, d *toque) *recorte { return solo(r, i, d) }
	}
	return g.pasada(z.parar, r, tinta, donde)
}

// caer pone lo que ha tapado un trazo sobre lo ya pintado. Con `fija`, solo donde ya había algo.
func caer(l *image.NRGBA, m *mano, color rgb, k *capa, op float64, fija bool) {
	r := m.Intersect(l.Rect)
	liso := k.clase == pone && k.mezcla == nil && !fija
	porFilas(r.Dy(), func(i int) {
		y := r.Min.Y + i
		tapa, pinta := m.fila(y)
		pix := l.Pix[l.PixOffset(m.Min.X, y):]
		c := color
		for x, t := range tapa {
			if t == 0 {
				continue
			}
			a := float64(t) / 65535 * op
			if pinta != nil {
				p := pinta[3*x : 3*x+3 : 3*x+3]
				c = rgb{float64(p[0]) / 65535, float64(p[1]) / 65535, float64(p[2]) / 65535}
			}
			fundirEn(pix[4*x:4*x+4:4*x+4], c, a, k, liso, fija)
		}
	})
}

// caerEntera es [caer] con un lienzo aparte.
func caerEntera(l, m *image.NRGBA, k *capa, op float64, fija bool) {
	liso := k.clase == pone && k.mezcla == nil && !fija
	porFilas(l.Rect.Dy(), func(y int) {
		for o := l.PixOffset(0, y); o < l.PixOffset(l.Rect.Dx(), y); o += 4 {
			q := m.Pix[o : o+4 : o+4]
			if q[3] == 0 {
				continue
			}
			c := rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
			fundirEn(l.Pix[o:o+4:o+4], c, float64(q[3])/255*op, k, liso, fija)
		}
	})
}

// fundirEn pone un color en un píxel, con lo que tapa.
func fundirEn(q []uint8, c rgb, a float64, k *capa, liso, fija bool) {
	hay := float64(q[3]) / 255
	if liso {
		queda := a + hay*(1-a)
		s := a / queda
		for j := range c {
			era := float64(q[j])
			q[j] = uint8(era + (c[j]*255-era)*s + 0.5)
		}
		q[3] = a8(queda)
		return
	}
	era := rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
	if k.clase == borra {
		q[3] = a8(hay * (1 - a))
		return
	}
	queda := k.fundir(&era, c, a, hay, 1, fija)
	q[0], q[1], q[2], q[3] = a8(era[0]), a8(era[1]), a8(era[2]), a8(queda)
}

// # Acordarse de lo pintado
//
// Mientras se pinta, la receta cambia en cada movimiento y solo por su último trazo. Se guarda cómo
// estaba el lienzo antes de él, y con todos: con cien trazos se pinta uno.

// pinturas son los lienzos de los que se acuerda un editor.
type pinturas struct {
	hechas []pintado
}

type pintado struct {
	clave [32]byte
	l     lienzoPintado
}

const maxPinturas = 4

func (p *pinturas) busca(claves [][32]byte) (int, *lienzoPintado) {
	if p == nil {
		return -1, nil
	}
	for i := len(claves) - 1; i >= 0; i-- {
		for k := range p.hechas {
			if p.hechas[k].clave == claves[i] {
				return i, &p.hechas[k].l
			}
		}
	}
	return -1, nil
}

func (p *pinturas) guarda(clave [32]byte, l lienzoPintado) {
	for k, h := range p.hechas {
		if h.clave == clave {
			// La que se usa, la última en irse.
			copy(p.hechas[k:], p.hechas[k+1:])
			p.hechas[len(p.hechas)-1] = h
			return
		}
	}
	if len(p.hechas) >= maxPinturas {
		copy(p.hechas, p.hechas[1:])
		p.hechas = p.hechas[:maxPinturas-1]
	}
	l.NRGBA = copia(l.NRGBA)
	p.hechas = append(p.hechas, pintado{clave, l})
}

// clavesDe es la de cada principio de la lista: con el primer trazo, con los dos primeros, y así.
func clavesDe(trazos []domain.Trazo, puntas []domain.Punta, m medio, debajo *image.NRGBA) [][32]byte {
	claves := make([][32]byte, len(trazos))
	antes, _ := json.Marshal([]any{m.w, m.h, m.fw, m.fh, m.x0, m.y0, puntas})
	va := sha256.Sum256(antes)
	mira := false
	for i, t := range trazos {
		este, _ := json.Marshal(t)
		if debajo != nil && t.Param("debajo", 0) != 0 && !mira {
			mira = true
			suma := sha256.Sum256(debajo.Pix)
			este = append(este, suma[:]...)
		}
		va = sha256.Sum256(append(va[:], este...))
		claves[i] = va
	}
	return claves
}

// pintada es una capa de pintura en el marco. `img` es lo que hay debajo.
func (q *pintor) pintada(img *image.NRGBA, p domain.Paso) *image.NRGBA {
	if len(p.Trazos) == 0 {
		return &image.NRGBA{}
	}
	m := medioDePintura(q.t, 64, p.Trazos, p.Puntas)
	debajo := func() *image.NRGBA { return nil }
	for _, t := range p.Trazos {
		if t.Param("debajo", 0) != 0 {
			foto := q.enElPlano(img, m)
			debajo = func() *image.NRGBA { return foto }
			break
		}
	}
	z := &pintura{parar: q.parar, m: m, debajo: debajo}
	n := len(p.Trazos)
	var claves [][32]byte
	desde, hecho := -1, (*lienzoPintado)(nil)
	if q.pinturas != nil {
		claves = clavesDe(p.Trazos, p.Puntas, m, debajo())
		desde, hecho = q.pinturas.busca(claves)
	}
	z.l.NRGBA = q.hoja(m.rect())
	if hecho != nil {
		copy(z.l.Pix, hecho.Pix)
		z.l.carga = hecho.carga
	}
	for i := desde + 1; i < n; i++ {
		if q.parar() != nil {
			return &image.NRGBA{}
		}
		if q.pinturas != nil && i == n-1 && i > 0 {
			q.pinturas.guarda(claves[i-1], z.l)
		}
		z.trazo(p.Trazos[i], p.Puntas)
	}
	if q.pinturas != nil {
		q.pinturas.guarda(claves[n-1], z.l)
	}
	return q.delPlano(z.l.NRGBA, m)
}

// delPlano lleva un lienzo que cubre la foto de partida a donde cae en el marco.
func (q *pintor) delPlano(l *image.NRGBA, m medio) *image.NRGBA {
	marco := image.Rect(0, 0, q.w, q.h)
	a := m.deLaFoto(q.t.ow, q.t.oh).Por(q.t.aOrigen)
	if l.Rect == marco && a.Quieta() {
		return l
	}
	dst := q.hoja(marco)
	porFilas(marco.Dy(), func(y int) {
		for x := range marco.Dx() {
			u, v := a.Aplicar(float64(x)+0.5, float64(y)+0.5)
			muestra(l, u-0.5, v-0.5, fueraNada, dst.Pix[dst.PixOffset(x, y):][:4])
		}
	})
	return dst
}

// enElPlano es lo contrario: la imagen del marco como se ve en el plano de la foto de partida. Lo
// recortado no está.
func (q *pintor) enElPlano(img *image.NRGBA, m medio) *image.NRGBA {
	kx, ky := float64(q.t.ow)/m.fw, float64(q.t.oh)/m.fh
	a := q.t.aOrigen.Inversa().Por(matriz{kx, 0, -m.x0 * kx, 0, ky, -m.y0 * ky, 0, 0, 1})
	if img.Rect == m.rect() && a.Quieta() {
		return img
	}
	dst := q.hoja(m.rect())
	porFilas(m.h, func(y int) {
		for x := range m.w {
			u, v := a.Aplicar(float64(x)+0.5, float64(y)+0.5)
			muestra(img, u-0.5, v-0.5, fueraNada, dst.Pix[dst.PixOffset(x, y):][:4])
		}
	})
	return dst
}

// # Las puntas de una máscara
//
// Un pincel que dice dónde se nota algo puede ser cualquiera de los de pintar, y además mirar la
// foto: coger solo lo que se parece a lo que tiene en el centro. Así se quita un fondo o se le
// cambia el color a un vestido sin salirse de él.

// conPuntas dice si un pincel lleva algo que el redondo de siempre no hace.
func conPuntas(k *domain.Mascara) bool {
	return k.Tipo == domain.MascaraPincel && slices.ContainsFunc(k.Trazos, func(t domain.Trazo) bool { return !t.Redondo() })
}

func miraLaFoto(t domain.Trazo) bool { return t.Param("tolerancia", -1) >= 0 }

// miraLoSuyo dice si el pincel de una capa coge según lo que hay en ella, y no debajo: al quitarle
// el fondo a una foto que se ha puesto encima, el fondo es el suyo. Un relleno es todo igual, y lo
// que mira es lo que va a tapar.
func miraLoSuyo(p domain.Paso) bool {
	return p.EsContenido() && p.Tipo != domain.PasoRelleno && p.Tipo != domain.PasoCopia && p.Mascara != nil && miraAlguno(*p.Mascara)
}

func miraAlguno(k domain.Mascara) bool {
	return slices.ContainsFunc(k.Trazos, miraLaFoto) || slices.ContainsFunc(k.Partes, miraAlguno)
}

// pincelConPuntas es [pincelDe] para uno de esos.
func (q *pintor) pincelConPuntas(k *domain.Mascara) (alfa, []func(*image.NRGBA)) {
	m := medioDePintura(q.t, ladoPincel, k.Trazos, k.Puntas)
	b := &pincel{medio: m}
	hacer := func(foto *image.NRGBA) {
		z := &pintura{parar: q.parar, m: m}
		b.pix = make([]uint8, b.w*b.h)
		trazo := make([]uint8, len(b.pix))
		for _, t := range k.Trazos {
			if q.parar() != nil {
				return
			}
			clear(trazo)
			b.uno(z, trazo, t, k.Puntas, foto)
			if t.Redondo() {
				b.juntar(trazo, t.Borrar)
				continue
			}
			for i, a := range trazo {
				switch {
				case a == 0:
				case t.Borrar:
					b.pix[i] = uint8((int(b.pix[i])*(255-int(a)) + 127) / 255) //nolint:gosec // de 0 a 255
				default:
					b.pix[i] += uint8((int(a)*(255-int(b.pix[i])) + 127) / 255) //nolint:gosec // de 0 a 255
				}
			}
		}
		b.difuminar(k.Params["difuminado"] * 0.05 * b.lado)
	}
	enFoto := func(x, y int) (float64, float64) {
		u, v := q.t.aOrigen.Aplicar(float64(x)+0.5, float64(y)+0.5)
		return u / q.t.largo, v / q.t.largo
	}
	f := func(_ *rgb, x, y int) float64 { return b.en(enFoto(x, y)) }
	if !slices.ContainsFunc(k.Trazos, miraLaFoto) {
		hacer(nil)
		return f, nil
	}
	return f, []func(*image.NRGBA){func(img *image.NRGBA) {
		if q.suya != nil {
			img = q.suya
		}
		hacer(q.enElPlano(img, m))
	}}
}

// uno dibuja un trazo de una máscara, sea como sea.
func (b *pincel) uno(z *pintura, trazo []uint8, t domain.Trazo, puntas []domain.Punta, foto *image.NRGBA) {
	op := t.Param("opacidad", 1)
	switch {
	case t.EsZona():
		b.rellenar(trazo, t)
		if op < 1 {
			for i, a := range trazo {
				trazo[i] = uint8(float64(a)*op + 0.5)
			}
		}
		return
	case t.Redondo():
		b.pasar(trazo, t)
		return
	}
	p := puntaDe(t, puntas)
	var solo func(ristra, int, *toque) *recorte
	if miraLaFoto(t) {
		solo = parecidosA(t, foto)
	}
	for i, una := range append([]domain.Punta{p}, p.Otras...) {
		suyo := t
		if i > 0 {
			suyo.Radio *= una.Param("escala")
		}
		m := z.mano(suyo, una, i, rgb{}, solo)
		if m == nil {
			continue
		}
		quita := una.Mezcla == "borrar"
		porFilas(m.Dy(), func(fila int) {
			y := m.Min.Y + fila
			tapa, _ := m.fila(y)
			va := trazo[y*b.w+m.Min.X:]
			for x, a := range tapa {
				if a == 0 {
					continue
				}
				s := float64(a) / 65535 * op
				if quita {
					va[x] = uint8(float64(va[x])*(1-s) + 0.5)
				} else {
					va[x] = uint8(float64(va[x]) + (255-float64(va[x]))*s + 0.5)
				}
			}
		})
	}
}

// parecidosA da dónde puede caer cada toque: en lo que se parece a lo que hay bajo su centro, o bajo
// el del primero. Si no es suelto, solo lo que se toca con él.
func parecidosA(t domain.Trazo, foto *image.NRGBA) func(ristra, int, *toque) *recorte {
	tolerancia := t.Param("tolerancia", 0)
	filo := 0.03 + tolerancia/4
	continuo, suelto := t.Param("continuo", 0) != 0, t.Param("suelto", 0) != 0
	n := copiasDe(t)
	en := func(x, y float64) image.Point {
		return image.Pt(min(max(int(x), 0), foto.Rect.Dx()-1), min(max(int(y), 0), foto.Rect.Dy()-1))
	}
	return func(z ristra, i int, d *toque) *recorte {
		centro := en(d.x, d.y)
		de := centro
		if !continuo {
			de = en(z.toques[i%n].x, z.toques[i%n].y)
		}
		c := colorAlrededor(foto, de)
		r := &recorte{Rectangle: d.caja().Intersect(foto.Rect)}
		if r.Empty() {
			return r
		}
		w := r.Dx()
		r.pasa = make([]uint8, w*r.Dy())
		pasa := func(x, y int) uint8 {
			p := foto.Pix[foto.PixOffset(x, y):][:4:4]
			var suma float64
			for j := range c {
				e := float64(p[j])/255 - c[j]
				suma += e * e
			}
			return a8(float64(p[3]) / 255 * (1 - suave((math.Sqrt(suma/3)-tolerancia)/filo)))
		}
		if suelto {
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := range w {
					r.pasa[(y-r.Min.Y)*w+x] = pasa(r.Min.X+x, y)
				}
			}
			return r
		}
		if !centro.In(r.Rectangle) {
			return r
		}
		r.desde(centro, pasa)
		return r
	}
}

// desde llena lo que se toca con un punto.
func (r *recorte) desde(centro image.Point, pasa func(x, y int) uint8) {
	w := r.Dx()
	visto := make([]bool, len(r.pasa))
	pila := []int{(centro.Y-r.Min.Y)*w + centro.X - r.Min.X}
	visto[pila[0]] = true
	for len(pila) > 0 {
		o := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		x, y := o%w, o/w
		a := pasa(r.Min.X+x, r.Min.Y+y)
		if r.pasa[o] = a; a < 128 {
			continue // el borde se pinta a medias, y de ahí no se pasa
		}
		ir := func(o int) {
			if !visto[o] {
				visto[o], pila = true, append(pila, o)
			}
		}
		if x > 0 {
			ir(o - 1)
		}
		if x < w-1 {
			ir(o + 1)
		}
		if y > 0 {
			ir(o - w)
		}
		if y < r.Dy()-1 {
			ir(o + w)
		}
	}
}

// colorAlrededor es el de un punto con los de al lado: el de un solo píxel es el de su grano.
func colorAlrededor(m *image.NRGBA, p image.Point) (c rgb) {
	n := 0.0
	for y := max(0, p.Y-1); y <= min(m.Rect.Max.Y-1, p.Y+1); y++ {
		for x := max(0, p.X-1); x <= min(m.Rect.Max.X-1, p.X+1); x++ {
			q := m.Pix[m.PixOffset(x, y):]
			for j := range c {
				c[j] += float64(q[j]) / 255
			}
			n++
		}
	}
	for j := range c {
		c[j] /= n
	}
	return c
}

// Muestra es un trazo de prueba con esa punta, de lado a lado: como se enseña en una biblioteca. La
// mano aprieta en medio y afloja en las dos orillas.
func Muestra(p domain.Punta, radio, dureza float64, color [3]float64, w, h int) *image.NRGBA {
	const puntos = 24
	t := domain.Trazo{Dureza: dureza, Punta: 1, Params: map[string]float64{"r": color[0], "g": color[1], "b": color[2]}}
	lado := float64(max(w, h))
	t.Radio = min(radio, 0.32*float64(h)/lado)
	canales := map[string][]byte{}
	for _, c := range domain.CanalesDeTrazo {
		canales[c] = make([]byte, puntos+1)
	}
	margen := min(0.45, 0.06+t.Radio)
	for i := range puntos + 1 {
		s := float64(i) / puntos
		t.Puntos = append(t.Puntos, margen+(1-2*margen)*s, 0.5-0.2*math.Sin(2*math.Pi*s))
		aprieta := byte(math.Round(255 * math.Sin(math.Pi*s)))
		canales[domain.CanalPresion][i], canales[domain.CanalVelocidad][i] = aprieta, 255-aprieta
		canales[domain.CanalInclinacion][i], canales[domain.CanalRueda][i] = aprieta, aprieta
		canales[domain.CanalAngulo][i], canales[domain.CanalRotacion][i] = byte(math.Round(255*s)), byte(math.Round(255*s))
	}
	t.Canales = canales
	m := medio{w: w, h: h, lado: lado, fw: float64(w), fh: float64(h), lejos: laFoto}
	z := &pintura{parar: sinParar, m: m, l: lienzoPintado{NRGBA: image.NewNRGBA(m.rect())}}
	z.trazo(t, []domain.Punta{p})
	return z.l.NRGBA
}
