// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// mascaraDe prepara una máscara. Lo segundo es lo que hay que llamar, con la imagen ya pintada
// hasta esa capa, antes de preguntarle nada.
func (q *pintor) mascaraDe(k *domain.Mascara) (alfa, []func(*image.NRGBA)) {
	f, antes := q.hechaMascara(k)
	if k.Params["original"] == 0 || q.foto == nil {
		return f, antes
	}
	return sobreOtra(q.foto, f, antes)
}

// deSuForma es lo que se le hace a lo que coge, sin mirar la foto: crecer, su contorno, alisarla y
// difuminarla. `mide` pasa una distancia a píxeles.
func deSuForma(params map[string]float64, mide func(nombre string) float64) (cambios []func(p *plano) *plano) {
	redondo := params["redondo"] != 0
	if r := mide("crecer"); r != 0 {
		cambios = append(cambios, func(p *plano) *plano { return p.extremado(math.Abs(r), r > 0, redondo) })
	}
	if r := mide("contorno"); r > 0 {
		cambios = append(cambios, func(p *plano) *plano { return p.contorneado(anchoDeContorno(params, r), redondo) })
	}
	if s := mide("alisado"); s > 0 {
		cambios = append(cambios, func(p *plano) *plano { return p.alisado(s) })
	}
	if s := mide("suavizado"); s > 0 {
		cambios = append(cambios, func(p *plano) *plano { return p.desenfocado(s) })
	}
	return cambios
}

// hechaMascara es la suya con todo lo que se le hace, en este orden: su curva, moverla, crecer, su
// contorno, alisarla, difuminarla, pegarla a los bordes de la foto, cerrar su rampa, invertirla y
// lo que tapa.
func (q *pintor) hechaMascara(k *domain.Mascara) (alfa, []func(*image.NRGBA)) {
	var f alfa
	var antes []func(*image.NRGBA)
	switch {
	case k.Tipo == domain.MascaraCompuesta:
		f, antes = q.juntas(k.Partes)
	case k.Tipo == domain.MascaraBanda:
		f, antes = bandaDe(k.Params, q.t)
	case k.Tipo == domain.MascaraSilueta:
		f, antes = q.siluetaDe(k)
	case k.Tipo == domain.MascaraCanal && k.Params["canal"] == domain.CanalOpacidad:
		f, antes = opacidadEnFoto()
	case conPuntas(k):
		f, antes = q.pincelConPuntas(k)
	default:
		f = formaDeMascara(k, q.t)
	}
	if en := curvaEn(k.Puntos, true); en != nil {
		de := f
		f = func(c *rgb, x, y int) float64 { return en(de(c, x, y)) }
	}
	// De una distancia de 0 a 1, los píxeles: la mayor es un veinteavo del lado largo.
	mide := func(nombre string) float64 { return k.Params[nombre] * 0.05 * q.t.largo * q.t.escalaMarco }
	if k.Sitio != nil {
		f, antes = enPlano(f, antes, func(p *plano, _ *image.NRGBA) alfa { return q.enSuSitio(p, k.Sitio) })
	}
	cambios := deSuForma(k.Params, mide)
	if len(cambios) > 0 {
		f, antes = enPlano(f, antes, func(p *plano, _ *image.NRGBA) alfa {
			for _, cambia := range cambios {
				p = cambia(p)
			}
			return func(_ *rgb, x, y int) float64 { return p.en(float64(x)+0.5, float64(y)+0.5) }
		})
	}
	if r := mide("refinado"); r > 0 {
		f, antes = enPlano(f, antes, func(p *plano, img *image.NRGBA) alfa { return guiado(p, img, r) })
	}
	rampa, densidad := k.Params["rampa"], 1.0
	if d, ok := k.Params["densidad"]; ok {
		densidad = d
	}
	if rampa == 0 && !k.Invertida && densidad == 1 {
		return f, antes
	}
	return func(c *rgb, x, y int) float64 {
		a := f(c, x, y)
		if rampa != 0 {
			a = conRampa(a, rampa)
		}
		if k.Invertida {
			a = 1 - a
		}
		return 1 - densidad*(1-a)
	}, antes
}

// sobreOtra es la máscara mirando esa imagen, y no la que se le dé.
func sobreOtra(foto *image.NRGBA, f alfa, antes []func(*image.NRGBA)) (alfa, []func(*image.NRGBA)) {
	suyos := make([]func(*image.NRGBA), len(antes))
	for i, prepara := range antes {
		suyos[i] = func(*image.NRGBA) { prepara(foto) }
	}
	return func(_ *rgb, x, y int) float64 {
		p := foto.Pix[foto.PixOffset(x, y):]
		return f(&rgb{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255}, x, y)
	}, suyos
}

// ladoMascara es el de una máscara que hay que tener entera antes de usarla.
const ladoMascara = 1024

// enPlano dibuja la máscara entera con la imagen de ese momento y la cambia por otra.
func enPlano(f alfa, antes []func(*image.NRGBA), otra func(*plano, *image.NRGBA) alfa) (alfa, []func(*image.NRGBA)) {
	var en alfa
	antes = append(antes[:len(antes):len(antes)], func(img *image.NRGBA) {
		en = otra(dibujada(f, img, ladoMascara), img)
	})
	return func(c *rgb, x, y int) float64 { return en(c, x, y) }, antes
}

// dibujada es una máscara, ya preparada, en un plano de ese lado como mucho.
func dibujada(f alfa, img *image.NRGBA, lado int) *plano {
	p := planoDe(img.Rect, lado)
	return p.llenar(func(i, j int) float64 {
		u, v := p.centro(i, j)
		x, y := min(int(u), img.Rect.Max.X-1), min(int(v), img.Rect.Max.Y-1)
		q := img.Pix[img.PixOffset(x, y):]
		c := rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255}
		return f(&c, x, y)
	})
}

// juntas son las partes de una máscara compuesta, cada una con las de antes. La primera que se
// ve decide de dónde se parte: quitar o cortar empiezan con todo, y sumar, con nada.
func (q *pintor) juntas(partes []domain.Mascara) (f alfa, antes []func(*image.NRGBA)) {
	var ven []*domain.Mascara
	peso := 0
	for i := range partes {
		if !partes[i].Oculta {
			ven, peso = append(ven, &partes[i]), peso+pesoDe(&partes[i])
		}
	}
	if len(ven) == 0 {
		return func(*rgb, int, int) float64 { return 1 }, nil
	}
	inicio := 0.0
	if ven[0].Op != "" && ven[0].Op != domain.OpXor {
		inicio = 1
	}
	f = func(*rgb, int, int) float64 { return inicio }
	if peso <= maxPlanos {
		for _, k := range ven {
			f, antes = q.conParte(f, antes, k)
		}
		return f, antes
	}
	// Con tantas que no caben a la vez, se hacen de una en una sobre el mismo plano.
	var p *plano
	leer := func(_ *rgb, x, y int) float64 { return p.en(float64(x)+0.5, float64(y)+0.5) }
	return leer, []func(*image.NRGBA){func(img *image.NRGBA) {
		p = planoDe(img.Rect, ladoPlano).cambiado(func(float64) float64 { return inicio })
		for _, k := range ven {
			if q.parar() != nil {
				return
			}
			una, antes := q.conParte(leer, nil, k)
			for _, prepara := range antes {
				prepara(img)
			}
			p = dibujada(una, img, ladoPlano)
		}
	}}
}

// conParte junta una más a lo que ya había.
func (q *pintor) conParte(f alfa, antes []func(*image.NRGBA), k *domain.Mascara) (alfa, []func(*image.NRGBA)) {
	en, suyo := q.mascaraDe(k)
	antes = append(antes[:len(antes):len(antes)], suyo...)
	var otra alfa
	switch k.Op {
	case domain.OpAfinar, domain.OpDifuminar:
		alcance, ok := k.Params["alcance"]
		if !ok {
			alcance = domain.AlcanceDeOficio
		}
		r := max(alcance, 0.01) * 0.05 * q.t.largo * q.t.escalaMarco
		otra, antes = enPlano(f, antes, func(p *plano, img *image.NRGBA) alfa {
			if k.Op == domain.OpAfinar {
				return guiado(p, img, r)
			}
			p = p.desenfocado(r)
			return func(_ *rgb, x, y int) float64 { return p.en(float64(x)+0.5, float64(y)+0.5) }
		})
	}
	return func(c *rgb, x, y int) float64 {
		s, a := f(c, x, y), en(c, x, y)
		switch k.Op {
		case domain.OpRestar:
			return s * (1 - a)
		case domain.OpCortar:
			return s * a
		case domain.OpXor:
			return s + a - 2*a*s
		case domain.OpAfinar, domain.OpDifuminar:
			if a <= 0 {
				return s
			}
			return s + (otra(c, x, y)-s)*a
		}
		return max(s, a)
	}, antes
}

// bandaDe se queda con el detalle de entre dos tamaños: lo que desaparece al pasar del
// desenfoque fino al grueso.
func bandaDe(q map[string]float64, t transformacion) (alfa, []func(*image.NRGBA)) {
	var p *plano
	largo := t.largo * t.escalaMarco
	return func(_ *rgb, x, y int) float64 { return p.en(float64(x)+0.5, float64(y)+0.5) }, []func(*image.NRGBA){func(img *image.NRGBA) {
		luz := mediaDe(img, img.Rect, ladoPlano, luzDePixel)
		fino, grueso := luz.desenfocado(q["fino"]/2*largo), luz.desenfocado(q["grueso"]/2*largo)
		p = luz.como()
		for i := range p.v {
			p.v[i] = float32(clamp01(math.Abs(float64(fino.v[i]-grueso.v[i])) * q["cantidad"]))
		}
	}}
}

func luzDePixel(p []uint8) float64 {
	return luminancia(float64(p[0]), float64(p[1]), float64(p[2])) / 255
}

// guiado pega una máscara a los bordes de la foto (He, Sun y Tang, «Guided Image Filtering»):
// en cada ventana la máscara es una función lineal del color, y así un pelo que la máscara no
// dibujó sale recortado. Se ajusta en pequeño y se aplica con los píxeles de verdad.
func guiado(p *plano, img *image.NRGBA, radio float64) alfa {
	const eps = 1e-4
	var canal [3]*plano
	for c := range canal {
		canal[c] = mediaDe(img, img.Rect, ladoMascara, func(q []uint8) float64 { return float64(q[c]) / 255 })
	}
	por := func(a, b *plano) *plano {
		m := a.como()
		for i := range m.v {
			m.v[i] = a.v[i] * b.v[i]
		}
		return m.desenfocado(radio)
	}
	var media, conP [3]*plano
	var cruz [6]*plano // rr rg rb gg gb bb
	mediaP := p.desenfocado(radio)
	k := 0
	for c := range canal {
		media[c], conP[c] = canal[c].desenfocado(radio), por(canal[c], p)
		for d := c; d < 3; d++ {
			cruz[k] = por(canal[c], canal[d])
			k++
		}
	}
	var a [3]*plano
	for c := range a {
		a[c] = p.como()
	}
	b := p.como()
	porFilas(p.h, func(j int) {
		for i := j * p.w; i < (j+1)*p.w; i++ {
			m := [3]float64{float64(media[0].v[i]), float64(media[1].v[i]), float64(media[2].v[i])}
			mp := float64(mediaP.v[i])
			var s [6]float64
			k := 0
			for c := range 3 {
				for d := c; d < 3; d++ {
					s[k] = float64(cruz[k].v[i]) - m[c]*m[d]
					if c == d {
						s[k] += eps
					}
					k++
				}
			}
			v := [3]float64{float64(conP[0].v[i]) - m[0]*mp, float64(conP[1].v[i]) - m[1]*mp, float64(conP[2].v[i]) - m[2]*mp}
			x := resolver3(s, v)
			for c := range 3 {
				a[c].v[i] = float32(x[c])
			}
			b.v[i] = float32(mp - x[0]*m[0] - x[1]*m[1] - x[2]*m[2])
		}
	})
	for c := range a {
		a[c] = a[c].desenfocado(radio)
	}
	b = b.desenfocado(radio)
	return func(_ *rgb, x, y int) float64 {
		q := img.Pix[img.PixOffset(x, y):]
		u, v := float64(x)+0.5, float64(y)+0.5
		return clamp01(a[0].en(u, v)*float64(q[0])/255 + a[1].en(u, v)*float64(q[1])/255 + a[2].en(u, v)*float64(q[2])/255 + b.en(u, v))
	}
}

// resolver3 resuelve un sistema simétrico de 3×3, por adjuntos.
func resolver3(s [6]float64, v [3]float64) [3]float64 {
	a, b, c, d, e, f := s[0], s[1], s[2], s[3], s[4], s[5]
	aa, bb, cc := d*f-e*e, c*e-b*f, b*e-c*d
	dd, ee, ff := a*f-c*c, b*c-a*e, a*d-b*b
	det := a*aa + b*bb + c*cc
	if math.Abs(det) < 1e-18 {
		return [3]float64{}
	}
	return [3]float64{
		(aa*v[0] + bb*v[1] + cc*v[2]) / det,
		(bb*v[0] + dd*v[1] + ee*v[2]) / det,
		(cc*v[0] + ee*v[1] + ff*v[2]) / det,
	}
}
