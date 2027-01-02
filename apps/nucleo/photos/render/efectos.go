// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los efectos de una capa salen de su silueta: los de fuera (la sombra, el resplandor, el
// contorno) se pintan antes que ella, sobre lo de debajo; los de dentro, encima de lo suyo.

// silueta es la de una capa ya pintada, y lo lejos que queda de su borde cada punto.
type silueta struct {
	lienzo *image.NRGBA
	tapa   *plano
	d      *plano // se calcula cuando alguien la pide
	largo  float64
}

func siluetaDe(m *image.NRGBA, largo float64) *silueta {
	return &silueta{lienzo: m, largo: largo, tapa: mediaDe(m, m.Rect, ladoPlano, func(p []uint8) float64 { return float64(p[3]) / 255 })}
}

func (s *silueta) distancia() *plano {
	if s.d == nil {
		s.d = s.tapa.distancias()
	}
	return s.d
}

// en es la silueta exacta, del lienzo.
func (s *silueta) en(x, y int) float64 {
	return float64(s.lienzo.Pix[s.lienzo.PixOffset(x, y)+3]) / 255
}

// extendida es la silueta (o lo de fuera de ella) agrandada y desenfocada: `intensidad` es
// qué parte del radio agranda, y lo demás, difumina.
func (s *silueta) extendida(radio, intensidad float64, alReves bool) *plano {
	p := s.tapa.como()
	mas := radio * intensidad
	if mas > 0 {
		d := s.distancia()
		for i, v := range d.v {
			if alReves {
				v = -v
			}
			p.v[i] = float32(clamp01(0.5 + (mas-float64(v))*p.escala()))
		}
	} else {
		for i, v := range s.tapa.v {
			if alReves {
				v = 1 - v
			}
			p.v[i] = v
		}
	}
	return p.desenfocado(radio * (1 - intensidad) / 2)
}

// margenDe es cuánto se salen de su silueta los efectos de una capa.
func margenDe(efectos []domain.Efecto, largo float64) int {
	m := 0.0
	for _, e := range efectos {
		if e.Oculto {
			continue
		}
		r := e.Params["radio"] * largo
		switch e.Tipo {
		case domain.EfectoSombra:
			r = r*1.5 + e.Params["distancia"]*largo
		case domain.EfectoDesenfoque, domain.EfectoResplandor:
			r *= 1.5
		case domain.EfectoContorno, domain.EfectoBisel:
		default:
			r = 0
		}
		m = max(m, r)
	}
	if m == 0 {
		return 0
	}
	return int(math.Ceil(m)) + 2
}

// fundirCon pone en `img` una capa pintada en su lienzo, `m`, con sus efectos.
func (q *pintor) fundirCon(img, m *image.NRGBA, p domain.Paso, marco capa, op float64, fija bool) {
	// La parte de `img` que tapa, con los mismos píxeles.
	sitio := &image.NRGBA{Pix: img.Pix[img.PixOffset(m.Rect.Min.X, m.Rect.Min.Y):], Stride: img.Stride, Rect: m.Rect}
	poner := func(k capa) {
		k.quietos = marco.quietos
		pasada(sitio, nil, []capa{k}, fija)
	}
	interior := interiorDe(p)
	var visibles []domain.Efecto
	for _, e := range p.Efectos {
		if !e.Oculto && oUno(e.Params, "opacidad") > 0 {
			visibles = append(visibles, e)
		}
	}
	if len(visibles) > 0 {
		largo := float64(max(q.w, q.h))
		m = q.desenfocarCapa(m, visibles, largo)
		s := siluetaDe(m, largo)
		for _, tipo := range []string{domain.EfectoSombra, domain.EfectoResplandor, domain.EfectoBisel, domain.EfectoContorno} {
			for _, e := range slices.Backward(visibles) { // el primero de la lista queda encima
				if e.Tipo == tipo && q.parar() == nil {
					for _, k := range s.porFuera(e, interior) {
						k.con(e, op)
						poner(k)
					}
				}
			}
		}
		var soltar func()
		m, soltar = s.porDentro(q, visibles, interior)
		defer soltar()
		interior = 1
	}
	marco.hacer, marco.donde = delLienzo(m, op*interior)
	if p.Mezcla == "borrar" {
		marco.clase = borra
	}
	poner(marco)
}

// con pone a una capa de un efecto su fusión y su opacidad.
func (k *capa) con(e domain.Efecto, op float64) {
	k.clase = pone
	if k.mezcla == nil {
		k.mezcla = mezclaDe(e.Mezcla)
	}
	if op *= oUno(e.Params, "opacidad"); op != 1 {
		de := k.donde
		k.donde = func(c *rgb, x, y int) float64 { return de(c, x, y) * op }
	}
}

func (q *pintor) desenfocarCapa(m *image.NRGBA, efectos []domain.Efecto, largo float64) *image.NRGBA {
	for _, e := range efectos {
		if e.Tipo != domain.EfectoDesenfoque {
			continue
		}
		b := q.lienzos.conAlfa(m, func(x *image.NRGBA) *image.NRGBA { return desenfocar(x, e.Params["radio"]/2*largo) })
		if e.Params["conserva"] != 0 {
			for o := 3; o < len(b.Pix); o += 4 {
				b.Pix[o] = m.Pix[o]
			}
		}
		m = b
	}
	return m
}

func colorDe(q map[string]float64, sufijo string) rgb {
	return rgb{q["r"+sufijo], q["g"+sufijo], q["b"+sufijo]}
}

func plana(color rgb) operacion { return func(c, _ *rgb, _, _ int) { *c = color } }

// porFuera son las capas que un efecto pinta debajo de la suya.
func (s *silueta) porFuera(e domain.Efecto, interior float64) []capa {
	q := e.Params
	radio := q["radio"] * s.largo
	// Con el interior a medias, lo de debajo se vería a través: se le quita la silueta.
	fuera := func(x, y int) float64 {
		if interior >= 1 {
			return 1
		}
		return 1 - s.en(x, y)
	}
	switch e.Tipo {
	case domain.EfectoSombra, domain.EfectoResplandor:
		p := s.extendida(radio, q["intensidad"], false)
		sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
		dx, dy := q["distancia"]*s.largo*cos, q["distancia"]*s.largo*sen
		calado, puesto := q["calado"]
		return []capa{{hacer: plana(colorDe(q, "")), donde: func(_ *rgb, x, y int) float64 {
			u, v := float64(x)+0.5-dx, float64(y)+0.5-dy
			if !(image.Point{X: int(math.Floor(u)), Y: int(math.Floor(v))}).In(p.caja) {
				return 0
			}
			a := p.en(u, v)
			if !puesto || calado != 0 {
				a *= fuera(x, y)
			}
			return a
		}}}
	case domain.EfectoContorno:
		ancho := anchoDeContorno(q, radio)
		if ancho[1] <= 0 {
			return nil
		}
		d := s.distancia()
		return []capa{{hacer: s.tintaDe(e, ancho), donde: func(_ *rgb, x, y int) float64 {
			return clamp01(0.5+ancho[1]-d.en(float64(x)+0.5, float64(y)+0.5)) * fuera(x, y)
		}}}
	case domain.EfectoBisel:
		if q["modo"] == 0 {
			return nil
		}
		d := s.distancia()
		ancho := radio
		if q["modo"] == 2 {
			ancho /= 2
		}
		return s.bisel(e, func(x, y int) float64 {
			return clamp01(0.5+ancho-d.en(float64(x)+0.5, float64(y)+0.5)) * fuera(x, y)
		})
	}
	return nil
}

// anchoDeContorno es hasta dónde llega por dentro y por fuera de la silueta.
func anchoDeContorno(q map[string]float64, radio float64) [2]float64 {
	switch q["alineacion"] {
	case 1:
		return [2]float64{radio / 2, radio / 2}
	case 2:
		return [2]float64{radio, 0}
	}
	return [2]float64{0, radio}
}

// tintaDe es el color de un contorno: liso, un degradado de lado a lado de la capa, o uno que
// va del borde de dentro al de fuera.
func (s *silueta) tintaDe(e domain.Efecto, ancho [2]float64) operacion {
	q := e.Params
	if q["relleno"] == 0 {
		return plana(colorDe(q, ""))
	}
	color := coloresDe(e)
	if q["relleno"] == 2 {
		d := s.distancia()
		return func(c, _ *rgb, x, y int) {
			*c, _ = color(clamp01((d.en(float64(x)+0.5, float64(y)+0.5) + ancho[0]) / max(ancho[0]+ancho[1], 1e-6)))
		}
	}
	en := s.campo(q)
	return func(c, _ *rgb, x, y int) { *c, _ = color(en(x, y)) }
}

func coloresDe(e domain.Efecto) func(float64) (rgb, float64) {
	if len(e.Paradas) > 0 {
		return paradasDe(e.Paradas)
	}
	q := e.Params
	a, b := colorDe(q, "0"), colorDe(q, "1")
	return paradasDe([]float64{0, a[0], a[1], a[2], oUno(q, "o0"), 1, b[0], b[1], b[2], oUno(q, "o1")})
}

// campo es en qué punto de un degradado cae cada píxel, medido en lo que ocupa la capa.
func (s *silueta) campo(q map[string]float64) func(x, y int) float64 {
	caja := s.ocupa()
	r := map[string]float64{"fin": 1, "modo": q["modo"], "angulo": q["angulo"], "dx": q["dx"], "dy": q["dy"]}
	r["escala"], r["escalay"] = oUno(q, "escala"), oUno(q, "escalay")
	en := rampaDe(r, max(1, caja.Dx()), max(1, caja.Dy()))
	return func(x, y int) float64 { return en(x-caja.Min.X, y-caja.Min.Y) }
}

func (s *silueta) ocupa() image.Rectangle {
	var r image.Rectangle
	p := s.tapa
	for j := range p.h {
		for i := range p.w {
			if p.v[j*p.w+i] > 0.004 {
				r = r.Union(image.Rect(i, j, i+1, j+1))
			}
		}
	}
	k := 1 / p.escala()
	return image.Rect(int(float64(r.Min.X)*k), int(float64(r.Min.Y)*k), int(math.Ceil(float64(r.Max.X)*k)), int(math.Ceil(float64(r.Max.Y)*k))).
		Add(p.caja.Min).Intersect(p.caja)
}

// porDentro pinta en el lienzo de la capa los efectos que caen sobre ella.
func (s *silueta) porDentro(q *pintor, efectos []domain.Efecto, interior float64) (m *image.NRGBA, soltar func()) {
	m, soltar = s.lienzo, func() {}
	// Lo suyo se aclara y los efectos no: la silueta entera la sigue teniendo `s`.
	entera := interior >= 1
	if !entera {
		m, soltar = q.lienzos.copia(m, m.Rect)
		for o := 3; o < len(m.Pix); o += 4 {
			m.Pix[o] = a8(float64(m.Pix[o]) / 255 * interior)
		}
	}
	for _, tipo := range []string{
		domain.EfectoColor, domain.EfectoDegradado, domain.EfectoRelieve, domain.EfectoLuzInterior,
		domain.EfectoSombraInterior, domain.EfectoBisel, domain.EfectoContorno,
	} {
		for _, e := range slices.Backward(efectos) {
			if e.Tipo != tipo || q.parar() != nil {
				continue
			}
			for _, k := range s.encimaDeLaCapa(e) {
				k.con(e, 1)
				if !entera {
					de := k.donde
					k.donde = func(c *rgb, x, y int) float64 { return de(c, x, y) * s.en(x, y) }
				}
				pasada(m, nil, []capa{k}, entera)
			}
		}
	}
	return m, soltar
}

// encimaDeLaCapa son las capas que un efecto pinta sobre la suya; se recortan a ella después.
func (s *silueta) encimaDeLaCapa(e domain.Efecto) []capa {
	q := e.Params
	radio := q["radio"] * s.largo
	toda := func(*rgb, int, int) float64 { return 1 }
	switch e.Tipo {
	case domain.EfectoColor:
		return []capa{{hacer: plana(colorDe(q, "")), donde: toda}}
	case domain.EfectoDegradado:
		color, en := coloresDe(e), s.campo(q)
		return []capa{{
			hacer: func(c, _ *rgb, x, y int) { *c, _ = color(en(x, y)) },
			donde: func(_ *rgb, x, y int) float64 { _, a := color(en(x, y)); return a },
		}}
	case domain.EfectoSombraInterior, domain.EfectoLuzInterior:
		p := s.extendida(radio, q["intensidad"], true)
		sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
		dx, dy := q["distancia"]*s.largo*cos, q["distancia"]*s.largo*sen
		return []capa{{hacer: plana(colorDe(q, "")), donde: func(_ *rgb, x, y int) float64 {
			a := clamp01(p.en(float64(x)+0.5-dx, float64(y)+0.5-dy))
			if q["centro"] != 0 {
				a = 1 - a
			}
			return a
		}}}
	case domain.EfectoContorno:
		ancho := anchoDeContorno(q, radio)
		if ancho[0] <= 0 {
			return nil
		}
		d := s.distancia()
		return []capa{{hacer: s.tintaDe(e, ancho), donde: func(_ *rgb, x, y int) float64 {
			return clamp01(0.5 + ancho[0] + d.en(float64(x)+0.5, float64(y)+0.5))
		}}}
	case domain.EfectoBisel:
		if q["modo"] == 1 {
			return nil
		}
		d := s.distancia()
		ancho := radio
		if q["modo"] == 2 {
			ancho /= 2
		}
		return s.bisel(e, func(x, y int) float64 { return clamp01(0.5 + ancho + d.en(float64(x)+0.5, float64(y)+0.5)) })
	case domain.EfectoRelieve:
		return []capa{{hacer: s.iluminar(e), donde: toda}}
	}
	return nil
}

// alturaDe es la superficie que hace un bisel: cuánto sube cada punto, en píxeles.
func (s *silueta) alturaDe(e domain.Efecto, modo float64) *plano {
	q := e.Params
	radio := max(q["radio"]*s.largo, 1e-6)
	perfil := curvaEn(e.Puntos, true)
	p := s.tapa.como()
	for i, v := range s.distancia().v {
		d := float64(v)
		var t float64
		switch modo {
		case 0:
			t = clamp01(-d / radio)
		case 1:
			t = 1 - clamp01(d/radio)
		case 2:
			t = clamp01(0.5 - d/radio)
		default:
			t = clamp01(math.Abs(d) / radio)
		}
		if perfil != nil {
			t = perfil(t)
		}
		if q["invertir"] != 0 {
			t = 1 - t
		}
		p.v[i] = float32(t * radio * q["profundidad"])
	}
	// Un poco siempre: la distancia tiene aristas, y se verían como rayas.
	return p.desenfocado(max(radio*q["suavizado"]/2, 0.7/p.escala()))
}

// normalEn es hacia dónde mira la superficie en un punto.
func normalEn(p *plano, x, y int) (nx, ny, nz float64) {
	paso := 1 / p.escala()
	u, v := float64(x)+0.5, float64(y)+0.5
	gx := (p.en(u+paso, v) - p.en(u-paso, v)) / (2 * paso)
	gy := (p.en(u, v+paso) - p.en(u, v-paso)) / (2 * paso)
	n := math.Sqrt(gx*gx + gy*gy + 1)
	return -gx / n, -gy / n, 1 / n
}

// luzDesde es la dirección de una luz. El ángulo es de dónde VIENE, a derechas desde la
// derecha, y la elevación, lo alta que está.
func luzDesde(angulo, elevacion float64) [3]float64 {
	sa, ca := math.Sincos(angulo * math.Pi / 180)
	se, ce := math.Sincos(elevacion * math.Pi / 180)
	return [3]float64{ca * ce, sa * ce, se}
}

// bisel son sus dos capas: la luz y la sombra.
func (s *silueta) bisel(e domain.Efecto, donde func(x, y int) float64) []capa {
	q := e.Params
	alto := s.alturaDe(e, q["modo"])
	luz := luzDesde(q["angulo"], q["elevacion"])
	llano := luz[2] // lo que recibe un trozo llano, que ni se aclara ni se oscurece
	brillo := func(x, y int) float64 {
		nx, ny, nz := normalEn(alto, x, y)
		return nx*luz[0] + ny*luz[1] + nz*luz[2] - llano
	}
	modo := func(nombre, deOficio string) func(a, b rgb) rgb {
		if i, ok := q[nombre]; ok {
			if i < 1 || int(i) > len(domain.Mezclas) {
				return func(_, b rgb) rgb { return b }
			}
			return mezclaDe(domain.Mezclas[int(i)-1])
		}
		return mezclaDe(deOficio)
	}
	return []capa{
		{hacer: plana(colorDe(q, "0")), mezcla: modo("mezcla0", "trama"), donde: func(_ *rgb, x, y int) float64 {
			return donde(x, y) * clamp01(brillo(x, y)/max(1-llano, 0.05)) * q["o0"]
		}},
		{hacer: plana(colorDe(q, "1")), mezcla: modo("mezcla1", "multiplicar"), donde: func(_ *rgb, x, y int) float64 {
			return donde(x, y) * clamp01(-brillo(x, y)/max(llano, 0.05)) * q["o1"]
		}},
	}
}

// iluminar es el efecto 3D: la capa como una superficie con luz de verdad (Phong).
func (s *silueta) iluminar(e domain.Efecto) operacion {
	q := e.Params
	alto := s.alturaDe(e, 0)
	type foco struct {
		de, medio [3]float64
		color     rgb
	}
	focos := []foco{{de: luzDesde(q["angulo"], q["elevacion"]), color: colorDe(q, "")}}
	for _, n := range []string{"1", "2"} {
		if _, hay := q["angulo"+n]; hay {
			focos = append(focos, foco{de: luzDesde(q["angulo"+n], q["elevacion"+n]), color: colorDe(q, n)})
		}
	}
	for i := range focos {
		f := &focos[i]
		m := [3]float64{f.de[0], f.de[1], f.de[2] + 1}
		n := math.Sqrt(m[0]*m[0] + m[1]*m[1] + m[2]*m[2])
		f.medio = [3]float64{m[0] / n, m[1] / n, m[2] / n}
	}
	ambiente, especular := rgb{1, 1, 1}, rgb{1, 1, 1}
	if _, hay := q["ra"]; hay {
		ambiente = colorDe(q, "a")
	}
	if _, hay := q["rs"]; hay {
		especular = colorDe(q, "s")
	}
	return func(c, _ *rgb, x, y int) {
		nx, ny, nz := normalEn(alto, x, y)
		var luz, brillo rgb
		for i := range luz {
			luz[i] = ambiente[i] * q["ambiente"]
		}
		for _, f := range focos {
			difusa := max(0, nx*f.de[0]+ny*f.de[1]+nz*f.de[2]) * q["difusa"]
			punto := math.Pow(max(0, nx*f.medio[0]+ny*f.medio[1]+nz*f.medio[2]), q["brillo"]) * q["especular"]
			for i := range luz {
				luz[i] += difusa * f.color[i]
				brillo[i] += punto * f.color[i] * especular[i]
			}
		}
		for i := range c {
			c[i] = c[i]*luz[i] + brillo[i]
		}
	}
}
