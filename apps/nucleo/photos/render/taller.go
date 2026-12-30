// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// taller es donde se dan los pasos de retoque: sobre la foto tal como vino, o sobre lo que hay
// debajo de una capa de retoque, ya recortado y girado. Los pasos se miden siempre en la foto de
// partida, así que en los dos sitios caen sobre lo mismo.
type taller struct {
	q   *pintor
	img *image.NRGBA
	// tal es que la imagen es la foto de partida, píxel a píxel.
	tal    bool
	vuelta matriz // de la foto de partida (píxeles) al marco
	largo  float64
}

func tallerDe(q *pintor, img *image.NRGBA, tal bool) *taller {
	return &taller{q: q, img: img, tal: tal, vuelta: q.t.aOrigen.Inversa(), largo: q.t.largo * q.t.escalaMarco}
}

// dar aplica los pasos de retoque de una lista, y devuelve la imagen, que puede ser otra.
func (z *taller) dar(pasos []domain.Paso) *image.NRGBA {
	// Las pinceladas seguidas de licuar se juntan en un solo campo: moviendo la foto en cada
	// paso, cada uno la desenfocaría un poco más.
	var liquido *campo
	for _, p := range pasos {
		if z.q.parar() != nil {
			return z.img
		}
		if !p.EsDeRetoque() || !seVe(p) {
			continue
		}
		if p.Tipo == domain.PasoLicuar {
			if liquido == nil {
				liquido = campoDe(z.q.t.ow, z.q.t.oh, z.q.t.lejos)
			}
			liquido.pasar(z.q.parar, p, z.suelto(p, liquido))
			continue
		}
		if liquido != nil {
			z.mover(liquido)
			liquido = nil
		}
		z.uno(p)
	}
	if liquido != nil {
		z.mover(liquido)
	}
	return z.img
}

func (z *taller) uno(p domain.Paso) {
	switch p.Tipo {
	case domain.PasoOjosRojos:
		z.quitarRojo(p)
	case domain.PasoLente:
		z.img = corregirLente(z.img, p)
	case domain.PasoRellenar:
		z.rellenar(p)
	case domain.PasoDedo:
		z.arrastrar(p)
	default:
		if z.tal && deSiempre(p) {
			tapar(z.img, p)
		} else {
			z.trasplantar(p)
		}
	}
}

// deSiempre dice si lo sabe hacer también el motor del navegador, que tiene que dar lo mismo.
func deSiempre(p domain.Paso) bool {
	if p.Mezcla != "" || p.Mascara.Tipo != domain.MascaraPincel {
		return false
	}
	for n := range p.Params {
		if n != "dx" && n != "dy" && n != "opacidad" {
			return false
		}
	}
	return true
}

// tramo es un rectángulo en píxeles que no tienen por qué ser enteros: medido en partes de la foto,
// es el mismo a cualquier tamaño.
type tramo struct{ x0, y0, x1, y1 float64 }

var sinTramo = tramo{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}

func (t tramo) con(o tramo) tramo {
	return tramo{min(t.x0, o.x0), min(t.y0, o.y0), max(t.x1, o.x1), max(t.y1, o.y1)}
}

func tramoDe(r image.Rectangle) tramo {
	return tramo{float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)}
}

// en es el tramo que queda dentro de una imagen.
func (t tramo) en(r image.Rectangle) tramo {
	d := tramoDe(r)
	return tramo{max(d.x0, min(d.x1, t.x0)), max(d.y0, min(d.y1, t.y0)), max(d.x0, min(d.x1, t.x1)), max(d.y0, min(d.y1, t.y1))}
}

// llevado es dónde cae en el marco un tramo de la foto de partida, los dos en píxeles.
func (z *taller) llevado(t tramo) tramo {
	if z.tal {
		return t
	}
	r := sinTramo
	for _, e := range [][2]float64{{t.x0, t.y0}, {t.x1, t.y0}, {t.x0, t.y1}, {t.x1, t.y1}} {
		x, y := z.vuelta.Aplicar(e[0], e[1])
		r = r.con(tramo{x, y, x, y})
	}
	return r
}

// alMarco son los píxeles de la imagen que toca un tramo de la foto de partida.
func (z *taller) alMarco(x0, y0, x1, y1 float64) image.Rectangle {
	return z.pixeles(z.llevado(tramo{x0, y0, x1, y1}))
}

// pixeles son los de la imagen que toca un tramo, con uno de margen.
func (z *taller) pixeles(t tramo) image.Rectangle {
	// Un entero de muy lejos no cabe: primero, a la imagen.
	en := func(v float64, hasta int) int { return int(min(max(v, -2), float64(hasta)+2)) }
	w, h := z.img.Rect.Max.X, z.img.Rect.Max.Y
	return image.Rect(en(t.x0-1, w), en(t.y0-1, h), en(t.x1, w)+2, en(t.y1, h)+2).Intersect(z.img.Rect)
}

// mancha es cuánto coge la máscara de un paso, ya mirado: solo lo de su caja, que se ajusta a lo
// que coge algo.
type mancha struct {
	*image.Alpha
	// sitio es dónde está, y lleno cuánto ocupa de él, de 0 a 1. De un pincel se saben por sus trazos,
	// sin contar píxeles: son los mismos en la previa y en el original.
	sitio tramo
	lleno float64
}

func (m mancha) en(x, y int) float64 {
	if !(image.Point{X: x, Y: y}).In(m.Rect) {
		return 0
	}
	return float64(m.Pix[m.PixOffset(x, y)]) / 255
}

// manchaDe mira la máscara de un paso; sin nada, no hay mancha.
func (z *taller) manchaDe(k *domain.Mascara) (mancha, bool) {
	f, antes := z.q.mascaraDe(k)
	for _, prepara := range antes {
		prepara(z.img)
	}
	sitio, lleno := z.sitioDe(k)
	caja := z.pixeles(sitio)
	if caja.Empty() {
		return mancha{}, false
	}
	m := mancha{Alpha: image.NewAlpha(caja), sitio: sitio, lleno: lleno}
	porFilas(caja.Dy(), func(fila int) {
		y := caja.Min.Y + fila
		for x := caja.Min.X; x < caja.Max.X; x++ {
			p := z.img.Pix[z.img.PixOffset(x, y):]
			c := rgb{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255}
			m.Pix[m.PixOffset(x, y)] = a8(f(&c, x, y))
		}
	})
	justa := cajaDeAlfa(m.Alpha)
	if justa.Empty() {
		return mancha{}, false
	}
	m.Alpha = &image.Alpha{Pix: m.Pix[m.PixOffset(justa.Min.X, justa.Min.Y):], Stride: m.Stride, Rect: justa}
	if lleno == 0 {
		m.sitio, m.lleno = tramoDe(justa), m.cuanto()
	}
	return m, true
}

// cuanto es la parte de su caja en la que coge algo.
func (m mancha) cuanto() float64 {
	n := 0
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		for _, a := range m.Pix[m.PixOffset(m.Rect.Min.X, y):][:m.Rect.Dx()] {
			if a > 0 {
				n++
			}
		}
	}
	return float64(n) / float64(m.Rect.Dx()*m.Rect.Dy())
}

func cajaDeAlfa(m *image.Alpha) (r image.Rectangle) {
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		fila := m.Pix[m.PixOffset(m.Rect.Min.X, y):][:m.Rect.Dx()]
		x0 := slices.IndexFunc(fila, func(a uint8) bool { return a != 0 })
		if x0 < 0 {
			continue
		}
		x1 := len(fila)
		for fila[x1-1] == 0 {
			x1--
		}
		r = r.Union(image.Rect(m.Rect.Min.X+x0, y, m.Rect.Min.X+x1, y+1))
	}
	return r
}

// sitioDe es dónde puede coger algo una máscara y cuánto lo llena, sin preguntarle píxel a píxel; si
// no se sabe, en toda la imagen y 0.
func (z *taller) sitioDe(k *domain.Mascara) (sitio tramo, lleno float64) {
	pincel := k
	if k.Tipo == domain.MascaraCompuesta {
		if len(k.Partes) == 0 {
			return tramoDe(z.img.Rect), 0
		}
		pincel = &k.Partes[0]
		for _, otra := range k.Partes[1:] {
			if !otra.Oculta && otra.Op != domain.OpCortar && otra.Op != domain.OpRestar {
				return tramoDe(z.img.Rect), 0
			}
		}
	}
	if pincel.Tipo != domain.MascaraPincel || !llana(k) || !llana(pincel) || conPuntas(pincel) {
		return tramoDe(z.img.Rect), 0
	}
	sitio = sinTramo
	t := z.q.t
	caja, area := sinTramo, 0.0
	for _, trazo := range pincel.Trazos {
		if trazo.Borrar {
			continue
		}
		r := sinTramo
		puntos := trazo.Camino()
		for i := 0; i < len(puntos); i += 2 {
			x, y := puntos[i]*float64(t.ow), puntos[i+1]*float64(t.oh)
			r = r.con(tramo{x, y, x, y})
		}
		// Un píxel de los del pincel, que se dibuja en pequeño, y lo que se difumine.
		mas := trazo.Radio*t.largo + (2+3*pincel.Params["difuminado"]*0.05*ladoPincel)*t.largo/ladoPincel
		r = tramo{r.x0 - mas, r.y0 - mas, r.x1 + mas, r.y1 + mas}
		sitio, caja = sitio.con(z.llevado(r)), caja.con(r)
		area += min(r.area(), z.areaDe(trazo, mas))
	}
	if area == 0 {
		return sitio, 0
	}
	return sitio, min(1, area/caja.area())
}

func (t tramo) area() float64 { return (t.x1 - t.x0) * (t.y1 - t.y0) }

// areaDe es lo que ocupa un trazo en la foto, en píxeles: por donde pasa el pincel, o lo de dentro de
// una zona y su borde.
func (z *taller) areaDe(trazo domain.Trazo, radio float64) float64 {
	largo, dentro := 0.0, 0.0
	puntos := trazo.Camino()
	n := len(puntos) / 2
	en := func(i int) (x, y float64) {
		return puntos[2*(i%n)] * float64(z.q.t.ow), puntos[2*(i%n)+1] * float64(z.q.t.oh)
	}
	for i := range n {
		x0, y0 := en(i)
		x1, y1 := en(i + 1)
		if trazo.EsZona() {
			dentro += (x0*y1 - x1*y0) / 2
		} else if i == n-1 {
			break
		}
		largo += math.Hypot(x1-x0, y1-y0)
	}
	return math.Abs(dentro) + 2*radio*largo + math.Pi*radio*radio
}

// llana dice si a una máscara no se le ha hecho nada que la saque de su sitio.
func llana(k *domain.Mascara) bool {
	return !k.Invertida && !seDibuja(k) && k.Params["densidad"] == 0 && k.Params["original"] == 0
}

// trasplantar es [tapar] con lo que se puede pedir de más: lo que se copia, girado, a otro tamaño
// o del revés; fundido de otra manera, solo su textura o solo su dibujo; recortado por lo que esté
// seleccionado, y encima de otras capas.
//
//nolint:gocognit // un trasplante entero: qué se lee, con qué se funde y dónde se pone
func (z *taller) trasplantar(p domain.Paso) {
	m, hay := z.manchaDe(p.Mascara)
	if !hay {
		return
	}
	img, caja, op := z.img, m.Rect, opacidadDe(p)
	de := z.deDondeSale(p)
	// Solo cambia lo de dentro de la caja: de lo demás no hace falta copia.
	antes := image.NewNRGBA(caja)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		copy(antes.Pix[antes.PixOffset(caja.Min.X, y):][:4*caja.Dx()], img.Pix[img.PixOffset(caja.Min.X, y):])
	}
	leer := func(x, y int) []uint8 {
		x, y = min(img.Rect.Max.X-1, max(0, x)), min(img.Rect.Max.Y-1, max(0, y))
		if (image.Point{X: x, Y: y}).In(caja) {
			return antes.Pix[antes.PixOffset(x, y):]
		}
		return img.Pix[img.PixOffset(x, y):]
	}
	alli := func(x, y int) (c rgb) { return de(float64(x)+0.5, float64(y)+0.5, leer) }

	corrige := p.Tipo == domain.PasoCorregir
	var piel *membrana
	if corrige {
		piel = membranaDe(func(x, y float64) bool { return m.en(int(math.Floor(x)), int(math.Floor(y))) > 0.004 }, caja,
			func(x, y int, d *[3]float64) {
				aqui, otro := leer(x, y), alli(x, y)
				for c := range 3 {
					d[c] += float64(aqui[c]) - otro[c]
				}
			})
	}
	var fondo rgb
	soloDibujo := corrige && p.Params["transparente"] != 0
	if soloDibujo {
		fondo = fondoEn(m, alli)
	}
	mezcla := mezclaDe(p.Mezcla)
	if corrige && p.Params["solotextura"] != 0 {
		mezcla = mezclaDe("luminosidad")
	}
	porFilas(caja.Dy(), func(fila int) {
		y := caja.Min.Y + fila
		for x := caja.Min.X; x < caja.Max.X; x++ {
			a := m.en(x, y) * op
			if a <= 0 {
				continue
			}
			n, era := alli(x, y), antes.Pix[antes.PixOffset(x, y):]
			if soloDibujo {
				// Tapa lo que se sale del color de su fondo.
				a *= clamp01(max(math.Abs(n[0]-fondo[0]), math.Abs(n[1]-fondo[1]), math.Abs(n[2]-fondo[2])) / 64)
			}
			if piel != nil {
				d := piel.en(float64(x)+0.5, float64(y)+0.5)
				for c := range 3 {
					n[c] = min(255, max(0, n[c]+d[c]))
				}
			}
			if mezcla != nil {
				n = mezcla(rgb{float64(era[0]) / 255, float64(era[1]) / 255, float64(era[2]) / 255}, rgb{n[0] / 255, n[1] / 255, n[2] / 255})
				escalar(&n, 255)
			}
			o := img.PixOffset(x, y)
			for c := range 3 {
				img.Pix[o+c] = uint8(math.Floor(float64(era[c]) + (n[c]-float64(era[c]))*a + 0.5))
			}
		}
	})
}

// lectura da los píxeles de una imagen; fuera de ella, los de su borde.
type lectura func(x, y int) []uint8

// entre lee entre píxeles; el centro del primero es 0,5.
func (l lectura) entre(x, y float64) (c rgb) {
	x, y = x-0.5, y-0.5
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	i, j := int(x0), int(y0)
	p, q, r, s := l(i, j), l(i+1, j), l(i, j+1), l(i+1, j+1)
	for k := range c {
		arriba := float64(p[k]) + (float64(q[k])-float64(p[k]))*fx
		abajo := float64(r[k]) + (float64(s[k])-float64(r[k]))*fx
		c[k] = arriba + (abajo-arriba)*fy
	}
	return c
}

// deDondeSale dice qué color se copia en cada punto de la imagen, de 0 a 255.
func (z *taller) deDondeSale(p domain.Paso) func(x, y float64, leer lectura) rgb {
	v, t := p.Params, z.q.t
	w, h := float64(t.ow), float64(t.oh)
	dx, dy := v["dx"]*w, v["dy"]*h
	giro, escala := v["giro"], 1.0
	if e := v["escala"]; e > 0 {
		escala = e
	}
	if giro == 0 && escala == 1 && v["espejoh"] == 0 && v["espejov"] == 0 && z.tal {
		dx, dy = math.Floor(dx+0.5), math.Floor(dy+0.5)
		return func(x, y float64, leer lectura) rgb {
			c := leer(int(math.Floor(x+dx)), int(math.Floor(y+dy)))
			return rgb{float64(c[0]), float64(c[1]), float64(c[2])}
		}
	}
	x0, y0 := z.centroDe(p)
	sen, cos := math.Sincos(giro * math.Pi / 180)
	eh, ev := 1.0, 1.0
	if v["espejoh"] != 0 {
		eh = -1
	}
	if v["espejov"] != 0 {
		ev = -1
	}
	// Con lo copiado en pequeño, cada píxel junta varios de allí.
	tomas := min(4, max(1, int(math.Ceil(1/escala-0.05))))
	return func(x, y float64, leer lectura) (c rgb) {
		for i := range tomas * tomas {
			sx := x + (float64(i%tomas)+0.5)/float64(tomas) - 0.5
			sy := y + (float64(i/tomas)+0.5)/float64(tomas) - 0.5
			u, v := t.aOrigen.Aplicar(sx, sy)
			u, v = u-x0, v-y0
			u, v = eh*(u*cos+v*sen)/escala, ev*(v*cos-u*sen)/escala
			s := leer.entre(z.vuelta.Aplicar(x0+dx+u, y0+dy+v))
			for k := range c {
				c[k] += s[k] / float64(tomas*tomas)
			}
		}
		return c
	}
}

// centroDe es alrededor de qué punto de la foto se gira y se estira lo copiado: el que diga, o el
// centro de lo pintado.
func (z *taller) centroDe(p domain.Paso) (x, y float64) {
	w, h := float64(z.q.t.ow), float64(z.q.t.oh)
	if _, hay := p.Params["x"]; hay {
		return p.Params["x"] * w, p.Params["y"] * h
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, t := range p.Pinceladas() {
		puntos := t.Camino()
		for i := 0; i < len(puntos); i += 2 {
			x0, y0 = min(x0, puntos[i]), min(y0, puntos[i+1])
			x1, y1 = max(x1, puntos[i]), max(y1, puntos[i+1])
		}
	}
	if x0 > x1 {
		return w / 2, h / 2
	}
	return (x0 + x1) / 2 * w, (y0 + y1) / 2 * h
}

// fondoEn es el color que más se repite en unas muestras repartidas por una mancha: el de en medio
// de cada canal, que no se mueve por lo que haya dibujado encima.
func fondoEn(m mancha, color func(x, y int) rgb) (c rgb) {
	const lado = 48
	var v [3][]float64
	for i := range lado * lado {
		x, y := m.Rect.Min.X+(2*(i%lado)+1)*m.Rect.Dx()/(2*lado), m.Rect.Min.Y+(2*(i/lado)+1)*m.Rect.Dy()/(2*lado)
		if m.en(x, y) >= 0.5 {
			k := color(x, y)
			for j := range v {
				v[j] = append(v[j], k[j])
			}
		}
	}
	for j := range v {
		if len(v[j]) > 0 {
			slices.Sort(v[j])
			c[j] = v[j][len(v[j])/2]
		}
	}
	return c
}

// arrastrar pasa el dedo: lleva consigo lo que va tocando, y lo deja mezclado por el camino.
func (z *taller) arrastrar(p domain.Paso) {
	m, hay := z.manchaDe(p.Mascara)
	fuerza := p.Params["fuerza"]
	if !hay || fuerza <= 0 {
		return
	}
	op, t := opacidadDe(p), z.q.t
	for _, trazo := range p.Pinceladas() {
		if z.q.parar() != nil {
			return
		}
		r := max(trazo.Radio*z.largo, 0.75)
		paso := max(1, r/16)
		// Lo que se guarda en cada toque, para que dé igual cada cuántos píxeles se da.
		guarda := math.Pow(fuerza, paso/(r/2))
		d := dedoDe(z.img, m, r, trazo.Dureza)
		n := len(trazo.Puntos) / 2
		en := func(i int) (x, y float64) {
			return z.vuelta.Aplicar(trazo.Puntos[2*i]*float64(t.ow), trazo.Puntos[2*i+1]*float64(t.oh))
		}
		x0, y0 := en(0)
		d.mojar(x0, y0)
		falta := paso
		var dados []toqueDeDedo
		lejos := int(2*r/paso) + 1
		for i := 1; i < n; i++ {
			x1, y1 := en(i)
			largo := math.Hypot(x1-x0, y1-y0)
			for ; falta <= largo; falta += paso {
				s := falta / largo
				t := toqueDeDedo{x0 + (x1-x0)*s, y0 + (y1-y0)*s, trazo.EnPunto(i-1) + (trazo.EnPunto(i)-trazo.EnPunto(i-1))*s}
				d.tocar(t, guarda, op)
				if dados = append(dados, t); len(dados) > lejos {
					d.secar(dados[len(dados)-1-lejos])
				}
			}
			falta -= largo
			x0, y0 = x1, y1
		}
	}
}

// dedo es lo que lleva pegado: lo que había bajo el pincel, mezclado con lo de antes.
type dedo struct {
	img *image.NRGBA
	// antes es lo que se coge: la imagen sin lo que acaba de dejar, que está aún bajo el pincel. Si
	// volviera a coger eso, un toque suave se arrastraría tanto como uno fuerte.
	antes *image.NRGBA
	m     mancha
	r     int
	radio float64
	dura  float64
	// pesos es cuánto deja en cada punto, por lo que se aprieta: en partes de 64 del radio.
	pesos map[int][]float32
	pega  [][3]float32
}

// toqueDeDedo es uno de los que hacen una pasada: dónde, y con qué parte del radio.
type toqueDeDedo struct{ x, y, aprieta float64 }

func dedoDe(img *image.NRGBA, m mancha, radio, dureza float64) *dedo {
	d := &dedo{img: img, antes: copia(img), m: m, r: int(math.Ceil(radio)), radio: radio, dura: dureza, pesos: map[int][]float32{}}
	lado := 2*d.r + 1
	d.pega = make([][3]float32, lado*lado)
	return d
}

func (d *dedo) peso(aprieta float64) []float32 {
	const partes = 64
	n := max(1, int(math.Round(aprieta*partes)))
	if d.pesos[n] == nil {
		lado, radio := 2*d.r+1, max(d.radio*float64(n)/partes, 0.75)
		peso := make([]float32, lado*lado)
		for i := range peso {
			l := math.Hypot(float64(i%lado-d.r), float64(i/lado-d.r)) / radio
			if l < 1 {
				peso[i] = float32(1 - suave((l-d.dura)/(1-d.dura+1e-6)))
			}
		}
		d.pesos[n] = peso
	}
	return d.pesos[n]
}

func (d *dedo) cada(cx, cy float64, uno func(k, o, x, y int)) {
	x0, y0, lado := int(math.Floor(cx))-d.r, int(math.Floor(cy))-d.r, 2*d.r+1
	caja := image.Rect(x0, y0, x0+lado, y0+lado)
	dentro := caja.Intersect(d.img.Rect)
	porFilas(dentro.Dy(), func(fila int) {
		y := dentro.Min.Y + fila
		for x := dentro.Min.X; x < dentro.Max.X; x++ {
			uno((y-y0)*lado+x-x0, d.img.PixOffset(x, y), x, y)
		}
	})
}

// mojar se lleva lo que hay sin dejar nada; lo que cae fuera de la foto se queda con lo de su borde.
func (d *dedo) mojar(cx, cy float64) {
	x0, y0, lado := int(math.Floor(cx))-d.r, int(math.Floor(cy))-d.r, 2*d.r+1
	for i := range d.pega {
		x := min(d.img.Rect.Max.X-1, max(0, x0+i%lado))
		y := min(d.img.Rect.Max.Y-1, max(0, y0+i/lado))
		p := d.img.Pix[d.img.PixOffset(x, y):]
		d.pega[i] = [3]float32{float32(p[0]), float32(p[1]), float32(p[2])}
	}
}

// secar da por pintado lo que dejó un toque: ya se puede volver a coger.
func (d *dedo) secar(t toqueDeDedo) {
	peso := d.peso(t.aprieta)
	d.cada(t.x, t.y, func(k, o, _, _ int) {
		if peso[k] > 0 {
			copy(d.antes.Pix[o:o+3], d.img.Pix[o:])
		}
	})
}

func (d *dedo) tocar(t toqueDeDedo, guarda, op float64) {
	g, peso := float32(guarda), d.peso(t.aprieta)
	d.cada(t.x, t.y, func(k, o, x, y int) {
		w := peso[k]
		if w <= 0 {
			return
		}
		a := w * float32(d.m.en(x, y)*op)
		pega, pix, era := &d.pega[k], d.img.Pix[o:o+3:o+3], d.antes.Pix[o:o+3:o+3]
		for c := range pix {
			pega[c] = pega[c]*g + float32(era[c])*(1-g)
			es := float32(pix[c])
			pix[c] = uint8(es + (pega[c]-es)*min(1, a) + 0.5)
		}
	})
}
