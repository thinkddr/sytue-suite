// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// canalDe es lo que hay en un canal de los de color de [domain.MascaraCanal].
func canalDe(canal int) alfa {
	espacio, cual := domain.EspacioRGB, canal-1
	switch {
	case canal == 0:
		espacio, cual = domain.EspacioGris, 0
	case canal >= domain.CanalLab:
		espacio, cual = domain.EspacioLab, canal-domain.CanalLab
	case canal >= domain.CanalCMYK:
		espacio, cual = domain.EspacioCMYK, canal-domain.CanalCMYK
	}
	return func(c *rgb, _, _ int) float64 {
		var en [4]float64
		enEspacio(espacio, *c, en[:])
		return clamp01(en[cual])
	}
}

// opacidadEnFoto es lo que tapa lo que hay debajo.
func opacidadEnFoto() (alfa, []func(*image.NRGBA)) {
	var debajo *image.NRGBA
	return func(_ *rgb, x, y int) float64 { return float64(debajo.Pix[debajo.PixOffset(x, y)+3]) / 255 },
		[]func(*image.NRGBA){func(img *image.NRGBA) { debajo = img }}
}

// parecidoA es la máscara de un color: 1 en lo que se separa de él menos de la tolerancia.
func parecidoA(q map[string]float64) alfa {
	color := colorDe(q, "")
	hasta, borde := q["tolerancia"], q["suavidad"]*0.5+1e-6
	var lejos func(c rgb) float64
	en := func(espacio int, medir func(a, b *[4]float64) float64) func(rgb) float64 {
		var suyo [4]float64
		enEspacio(espacio, color, suyo[:])
		return func(c rgb) float64 {
			var de [4]float64
			enEspacio(espacio, c, de[:])
			return medir(&de, &suyo)
		}
	}
	switch q["modelo"] {
	case 1:
		tono, _, _, vivo := aTSL(color)
		lejos = func(c rgb) float64 {
			h, _, _, croma := aTSL(c)
			if vivo <= 0 { // un gris no tiene tono: se parecen los demás grises
				return croma
			}
			return max(distanciaDeTono(h, tono)/180, 1-min(1, croma*8))
		}
	case 2:
		lejos = en(domain.EspacioLab, func(a, b *[4]float64) float64 {
			return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + 6.5*((a[1]-b[1])*(a[1]-b[1])+(a[2]-b[2])*(a[2]-b[2])))
		})
	case 3:
		lejos = en(domain.EspacioGris, func(a, b *[4]float64) float64 { return math.Abs(a[0] - b[0]) })
	case 4:
		lejos = en(domain.EspacioCMYK, func(a, b *[4]float64) float64 {
			return max(math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(a[2]-b[2]), math.Abs(a[3]-b[3]))
		})
	default:
		lejos = func(c rgb) float64 {
			return math.Sqrt(((c[0]-color[0])*(c[0]-color[0]) + (c[1]-color[1])*(c[1]-color[1]) + (c[2]-color[2])*(c[2]-color[2])) / 3)
		}
	}
	return func(c *rgb, _, _ int) float64 { return 1 - suave((lejos(recortado(c))-hasta)/borde) }
}

// siluetaDe es lo que tapa una capa, pintada sola en un marco como el de verdad, o más pequeño si
// ese es muy grande.
func (q *pintor) siluetaDe(k *domain.Mascara) (alfa, []func(*image.NRGBA)) {
	var p *plano
	return func(_ *rgb, x, y int) float64 { return p.en(float64(x)+0.5, float64(y)+0.5) }, []func(*image.NRGBA){func(*image.NRGBA) {
		p = planoDe(image.Rect(0, 0, q.w, q.h), ladoPlano)
		capa := k.Pasos[0].Clonar()
		capa.Oculto, capa.Recorta = false, false
		m, soltar := q.lienzos.nuevo(image.Rect(0, 0, p.w, p.h))
		defer soltar()
		suyo := pintorDeFoto(q.parar, q.lienzos, q.otras, q.t.enTamanyo(p.w), m.Rect)
		if q.foto != nil {
			// La máscara de esa capa también puede mirarla, y en el mismo tamaño.
			suyo.foto = NRGBA(reducirEn(q.foto, p.w, p.h))
		}
		suyo.lista(m, []domain.Paso{capa}, false)
		luz := k.Params["luz"] != 0
		p.llenar(func(i, j int) float64 {
			pix := m.Pix[m.PixOffset(i, j):][:4]
			a := float64(pix[3]) / 255
			if luz {
				a *= luzDePixel(pix)
			}
			return a
		})
	}}
}

// enSuSitio es la máscara movida, girada o estirada: en cada píxel, la de donde estaba. Lo que
// venga de fuera del marco no coge nada.
func (q *pintor) enSuSitio(p *plano, sitio map[string]float64) alfa {
	ow, oh := float64(q.t.ow), float64(q.t.oh)
	caja, vuelta := marco.De(sitio, ow, oh, ow, oh), q.t.aOrigen.Inversa()
	w, h := float64(q.w), float64(q.h)
	return func(_ *rgb, x, y int) float64 {
		u, v := q.t.aOrigen.Aplicar(float64(x)+0.5, float64(y)+0.5)
		u, v = caja.Dentro(marco.Punto{u, v})
		u, v = vuelta.Aplicar((u/caja.W+0.5)*ow, (v/caja.H+0.5)*oh)
		if u < 0 || v < 0 || u > w || v > h {
			return 0
		}
		return p.en(u, v)
	}
}

// extremado es el plano agrandado (o encogido) `r` píxeles del marco.
func (p *plano) extremado(r float64, claro, redondo bool) *plano {
	n := int(math.Round(r * p.escala()))
	if n < 1 {
		return p
	}
	img := image.NewNRGBA(image.Rect(0, 0, p.w, p.h))
	for i, a := range p.v {
		img.Pix[4*i], img.Pix[4*i+3] = a8(float64(a)), 255
	}
	q := pintor{lienzos: enMemoria()}
	img = q.extremo(img, n, claro, redondo)
	m := p.como()
	for i := range m.v {
		m.v[i] = float32(img.Pix[4*i]) / 255
	}
	return m
}

func (p *plano) cambiado(f func(a float64) float64) *plano {
	m := p.como()
	for i, a := range p.v {
		m.v[i] = float32(f(float64(a)))
	}
	return m
}

// contorneado es el borde del plano, del ancho que diga [anchoDeContorno].
func (p *plano) contorneado(ancho [2]float64, redondo bool) *plano {
	fuera, dentro := p.extremado(ancho[1], true, redondo), p.extremado(ancho[0], false, redondo)
	m := p.como()
	for i := range m.v {
		m.v[i] = min(fuera.v[i], 1-dentro.v[i])
	}
	return m
}

// alisado redondea la línea de la silueta sin difuminarla: la desenfoca, y donde acaba siendo la
// mitad vuelve a poner el borde.
func (p *plano) alisado(sigma float64) *plano {
	k := max(1, sigma*p.escala()*math.Sqrt(2*math.Pi)/2)
	return p.desenfocado(sigma).cambiado(func(a float64) float64 { return clamp01((a-0.5)*k + 0.5) })
}

// conRampa cierra la transición hacia fuera o, con menos de cero, hacia dentro; lo que ya coge del
// todo, o nada, se queda igual.
func conRampa(a, rampa float64) float64 {
	k := 1 / (1 - 0.95*math.Abs(rampa))
	if rampa < 0 {
		return 1 - min(1, (1-a)*k)
	}
	return min(1, a*k)
}

// miraEntera dice si una máscara necesita la imagen entera, y no le vale un trozo.
func miraEntera(k *domain.Mascara) bool {
	if k == nil {
		return false
	}
	switch k.Tipo {
	case domain.MascaraBanda, domain.MascaraCompuesta, domain.MascaraSilueta:
		return true
	}
	return seDibuja(k)
}

// seDibuja dice si lo que se le hace a una máscara pide tenerla entera.
func seDibuja(k *domain.Mascara) bool {
	return k.Sitio != nil || k.Params["suavizado"] > 0 || k.Params["refinado"] > 0 ||
		k.Params["crecer"] != 0 || k.Params["contorno"] > 0 || k.Params["alisado"] > 0
}

// pesoDe es, a bulto, lo que guarda una máscara mientras se pinta.
func pesoDe(k *domain.Mascara) (n int) {
	const chico = 4 * ladoMascara * ladoMascara
	if len(k.Trazos) > 0 {
		n += ladoPincel * ladoPincel
	}
	if k.Tipo == domain.MascaraSilueta || k.Tipo == domain.MascaraBanda {
		n += 4 * ladoPlano * ladoPlano
	}
	for _, p := range []string{"crecer", "contorno", "alisado", "suavizado"} {
		if k.Params[p] != 0 {
			n += chico
		}
	}
	if k.Sitio != nil {
		n += chico
	}
	if k.Params["refinado"] > 0 || k.Op == domain.OpAfinar {
		n += 4 * chico
	}
	for i := range k.Partes {
		n += pesoDe(&k.Partes[i])
	}
	return n
}
