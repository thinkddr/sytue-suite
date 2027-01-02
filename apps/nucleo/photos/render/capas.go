// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// rgb es un color en 0..1, que entre pasos puede salirse: recortar entre pasos destruye
// lo que el siguiente todavía podía recuperar.
type rgb = [3]float64

// Los pasos que miran alrededor sin radio propio, en fracción del lado largo.
const (
	radioClaridad = 0.02
	radioTextura  = 0.003
	radioNeblina  = 0.02
	radioRuido    = 0.0012
	radioHalos    = 0.003
)

// operacionDe es LA TABLA de fórmulas, que son el contrato con el navegador
// (`editor/capas.ts`): lo que cambie aquí cambia allí, y `testdata/pixeles.json` lo mira.
//
//nolint:gocyclo,gocognit // una rama por capa: la ramificación ES la tabla
func operacionDe(p domain.Paso, t transformacion, w, h int) (operacion, func(*image.NRGBA) *image.NRGBA) {
	v := p.Params["valor"]
	q := p.Params
	largo := t.largo * t.escalaMarco
	gauss := func(sigma float64) func(*image.NRGBA) *image.NRGBA {
		return func(m *image.NRGBA) *image.NRGBA { return desenfocar(m, sigma) }
	}
	switch p.Tipo {
	case domain.PasoExposicion:
		k := math.Pow(2, v)
		return func(c, _ *rgb, _, _ int) { escalar(c, k) }, nil
	case domain.PasoContraste:
		return func(c, _ *rgb, _, _ int) {
			for i := range c {
				c[i] = (c[i]-0.5)*(1+v) + 0.5
			}
		}, nil
	case domain.PasoSaturacion:
		return func(c, _ *rgb, _, _ int) { saturar(c, 1+v) }, nil
	case domain.PasoTemperatura:
		return func(c, _ *rgb, _, _ int) { c[0], c[2] = c[0]*(1+0.15*v), c[2]*(1-0.15*v) }, nil
	case domain.PasoTinte:
		return func(c, _ *rgb, _, _ int) {
			c[0], c[1], c[2] = c[0]*(1+0.075*v), c[1]*(1-0.15*v), c[2]*(1+0.075*v)
		}, nil
	case domain.PasoIntensidad:
		return func(c, _ *rgb, _, _ int) {
			s := clamp01(max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]))
			saturar(c, 1+v*(1-s))
		}, nil
	case domain.PasoSombras:
		g := math.Pow(2, -v)
		return func(c, _ *rgb, _, _ int) {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			aLuminancia(c, l, l+(math.Pow(l, g)-l)*(1-l))
		}, nil
	case domain.PasoLuces:
		g := math.Pow(2, v)
		return func(c, _ *rgb, _, _ int) {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			aLuminancia(c, l, l-(math.Pow(1-l, g)-(1-l))*l)
		}, nil
	case domain.PasoBlancos:
		k := 1 / (1 - 0.25*v)
		return func(c, _ *rgb, _, _ int) { escalar(c, k) }, nil
	case domain.PasoNegros:
		return func(c, _ *rgb, _, _ int) {
			for i := range c {
				c[i] = (c[i] + 0.15*v) / (1 + 0.15*v)
			}
		}, nil

	case domain.PasoNiveles:
		canal, negro, rango, g := int(q["canal"]), q["negro"], max(q["blanco"]-q["negro"], 1e-4), 1/q["gamma"]
		return func(c, _ *rgb, _, _ int) {
			for i := range c {
				if canal == 0 || canal == i+1 {
					c[i] = q["salidanegro"] + math.Pow(clamp01((c[i]-negro)/rango), g)*(q["salidablanco"]-q["salidanegro"])
				}
			}
		}, nil
	case domain.PasoCurvas:
		canal, tabla := int(q["canal"]), TablaDeCurva(p.Puntos)
		return func(c, _ *rgb, _, _ int) {
			for i := range c {
				if canal == 0 || canal == i+1 {
					z := clamp01(c[i]) * float64(len(tabla)-1)
					k := min(int(z), len(tabla)-2)
					c[i] = tabla[k] + (tabla[k+1]-tabla[k])*(z-float64(k))
				}
			}
		}, nil
	case domain.PasoTSL:
		banda, tono, sat, lum := int(q["banda"]), q["tono"], q["saturacion"], q["luminosidad"]
		return func(c, _ *rgb, _, _ int) {
			*c = recortado(c)
			h, s, l, croma := aTSL(*c)
			k := 1.0
			if banda > 0 {
				k = max(0, 1-distanciaDeTono(h, float64(banda-1)*60)/60) * min(1, croma*5)
			}
			if k <= 0 {
				return
			}
			s = clamp01(s * (1 + sat*k))
			if z := lum * k; z < 0 {
				l *= 1 + z
			} else {
				l += (1 - l) * z
			}
			*c = deTSL(h+tono*k, s, l)
		}, nil
	case domain.PasoEquilibrio:
		rango, r, g, b := int(q["rango"]), q["rojo"]*0.3, q["verde"]*0.3, q["azul"]*0.3
		return func(c, _ *rgb, _, _ int) {
			l := luminancia(c[0], c[1], c[2])
			z := clamp01(l)
			k := 4 * z * (1 - z)
			switch rango {
			case 0:
				k = (1 - z) * (1 - z)
			case 2:
				k = z * z
			}
			c[0], c[1], c[2] = c[0]+r*k, c[1]+g*k, c[2]+b*k
			sumarA(c, l-luminancia(c[0], c[1], c[2]))
		}, nil
	case domain.PasoByN:
		return func(c, _ *rgb, _, _ int) {
			l := q["rojo"]*c[0] + q["verde"]*c[1] + q["azul"]*c[2]
			c[0], c[1], c[2] = l, l, l
		}, nil
	case domain.PasoMezclador:
		canal := int(q["canal"]) - 1
		return func(c, _ *rgb, _, _ int) {
			c[canal] = q["rojo"]*c[0] + q["verde"]*c[1] + q["azul"]*c[2] + q["constante"]
		}, nil
	case domain.PasoDegradado:
		if len(p.Paradas) > 0 {
			color := paradasDe(p.Paradas)
			return func(c, _ *rgb, _, _ int) { *c, _ = color(clamp01(luminancia(c[0], c[1], c[2]))) }, nil
		}
		d := [3]rgb{{q["r0"], q["g0"], q["b0"]}, {q["r1"], q["g1"], q["b1"]}, {q["r2"], q["g2"], q["b2"]}}
		return func(c, _ *rgb, _, _ int) {
			l := clamp01(luminancia(c[0], c[1], c[2])) * 2
			i := 0
			if l > 1 {
				i, l = 1, l-1
			}
			for j := range c {
				c[j] = d[i][j] + (d[i+1][j]-d[i][j])*l
			}
		}, nil
	case domain.PasoVirado:
		pivote := 0.5 - 0.4*q["balance"]
		sombras, luces := matiz(q["tonosombras"], q["satsombras"]*0.35), matiz(q["tonoluces"], q["satluces"]*0.35)
		return func(c, _ *rgb, _, _ int) {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			if l < pivote {
				for i := range c {
					c[i] += sombras[i] * (1 - l/pivote)
				}
				return
			}
			for i := range c {
				c[i] += luces[i] * (l - pivote) / (1 - pivote)
			}
		}, nil
	case domain.PasoFiltro:
		f := rgb{q["r"], q["g"], q["b"]}
		return func(c, _ *rgb, _, _ int) {
			l := luminancia(c[0], c[1], c[2])
			for i := range c {
				c[i] *= 1 + (f[i]-1)*q["densidad"]
			}
			sumarA(c, l-luminancia(c[0], c[1], c[2]))
		}, nil
	case domain.PasoInvertir:
		return func(c, _ *rgb, _, _ int) { c[0], c[1], c[2] = 1-c[0], 1-c[1], 1-c[2] }, nil
	case domain.PasoPosterizar:
		n := q["niveles"]
		return func(c, _ *rgb, _, _ int) {
			for i := range c {
				c[i] = min(math.Floor(clamp01(c[i])*n), n-1) / (n - 1)
			}
		}, nil
	case domain.PasoUmbral:
		return func(c, _ *rgb, _, _ int) {
			l := 0.0
			if luminancia(c[0], c[1], c[2]) >= v {
				l = 1
			}
			c[0], c[1], c[2] = l, l, l
		}, nil
	case domain.PasoVineta:
		return func(c, _ *rgb, x, y int) {
			dx, dy := (float64(x)+0.5)/float64(w)*2-1, (float64(y)+0.5)/float64(h)*2-1
			k := suave((math.Sqrt((dx*dx+dy*dy)/2)-q["radio"])/(q["suavidad"]+0.001)) * v
			if k < 0 {
				escalar(c, 1+k)
				return
			}
			for i := range c {
				c[i] += (1 - c[i]) * k
			}
		}, nil
	case domain.PasoGrano:
		celda := max(largo/1600*q["tamanyo"], 1e-6)
		return func(c, _ *rgb, x, y int) {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			sumarA(c, ruidoEn((float64(x)+0.5)/celda, (float64(y)+0.5)/celda)*v*0.25*(0.3+0.7*4*l*(1-l)))
		}, nil

	case domain.PasoClaridad:
		return func(c, b *rgb, _, _ int) {
			l := luminancia(c[0], c[1], c[2])
			z := clamp01(l)
			sumarA(c, v*0.8*4*z*(1-z)*(l-luminancia(b[0], b[1], b[2])))
		}, gauss(radioClaridad * largo)
	case domain.PasoTextura:
		return func(c, b *rgb, _, _ int) {
			sumarA(c, v*(luminancia(c[0], c[1], c[2])-luminancia(b[0], b[1], b[2])))
		}, gauss(radioTextura * largo)
	case domain.PasoNeblina:
		return func(c, b *rgb, _, _ int) {
			const aire = 0.95
			k := 1 + 0.8*v
			if v > 0 {
				k = 1 / max(1-0.8*v*min(b[0], b[1], b[2])/aire, 0.15)
			}
			for i := range c {
				c[i] = aire + (c[i]-aire)*k
			}
		}, gauss(radioNeblina * largo)
	case domain.PasoRuido:
		return func(c, b *rgb, _, _ int) {
			e := max(math.Abs(b[0]-c[0]), math.Abs(b[1]-c[1]), math.Abs(b[2]-c[2])) / 0.12
			k := v * math.Exp(-e*e)
			for i := range c {
				c[i] += (b[i] - c[i]) * k
			}
		}, gauss(radioRuido * largo)
	case domain.PasoNitidez:
		return func(c, b *rgb, _, _ int) {
			d := luminancia(c[0], c[1], c[2]) - luminancia(b[0], b[1], b[2])
			sumarA(c, d*q["cantidad"]*suave(math.Abs(d)/(q["umbral"]*0.2+1e-6)))
		}, gauss(q["radio"] / 2 * largo)
	case domain.PasoDesenfoque:
		return func(c, b *rgb, _, _ int) { *c = *b }, gauss(q["radio"] / 2 * largo)
	case domain.PasoMovimiento:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return arrastrar(m, q["radio"]*2*largo, q["angulo"])
		}
	case domain.PasoAlto:
		return func(c, b *rgb, _, _ int) {
			for i := range c {
				c[i] = 0.5 + c[i] - b[i]
			}
		}, gauss(q["radio"] / 2 * largo)
	case domain.PasoResplandor:
		return func(c, b *rgb, _, _ int) {
			k := suave((luminancia(b[0], b[1], b[2])-q["umbral"])/(1-q["umbral"]+1e-6)) * q["cantidad"]
			for i := range c {
				c[i] = 1 - (1-clamp01(c[i]))*(1-b[i]*k)
			}
		}, gauss(q["radio"] / 2 * largo)
	case domain.PasoPixelar:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return pixelar(m, q["tamanyo"]*largo)
		}

	case domain.PasoSelectivo:
		gama := int(q["gama"])
		tinta := rgb{q["cian"], q["magenta"], q["amarillo"]}
		return func(c, _ *rgb, _, _ int) {
			*c = recortado(c)
			k := tintaDe(c, gama)
			if k <= 0 {
				return
			}
			for i := range c {
				// Más tinta es menos luz de su color, y el negro, menos de los tres.
				d := (-1-tinta[i])*q["negro"] - tinta[i]
				c[i] += min(1-c[i], max(-c[i], d)) * k
			}
		}, nil
	case domain.PasoLUT:
		tabla := tablaDeColor(p)
		return func(c, _ *rgb, _, _ int) { tabla(c) }, nil
	case domain.PasoSemitono:
		celda := max(q["tamanyo"]*largo, 1e-6)
		sen, cos := math.Sincos(q["angulo"] * math.Pi / 180)
		borde := max(q["suavidad"], 1.6/celda)
		return func(c, _ *rgb, x, y int) {
			px, py := (float64(x)+0.5)/celda, (float64(y)+0.5)/celda
			punto := 0.5 + 0.25*(math.Cos(2*math.Pi*(px*cos+py*sen))+math.Cos(2*math.Pi*(py*cos-px*sen)))
			l := suave((clamp01(luminancia(c[0], c[1], c[2]))-punto)/borde + 0.5)
			c[0], c[1], c[2] = l, l, l
		}, nil
	case domain.PasoBokeh:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return enfocarLejos(m, q["radio"]*largo, q["brillo"])
		}
	case domain.PasoRadial:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return girarOAcercar(m, int(q["modo"]), q["cantidad"], q["x"], q["y"])
		}
	case domain.PasoRelieve:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return repujar(m, q["radio"]*largo, q["angulo"], q["cantidad"])
		}
	case domain.PasoBordes:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return contornos(m, q["radio"]*largo, q["cantidad"])
		}
	case domain.PasoDeformar:
		return func(c, b *rgb, _, _ int) { *c = *b }, func(m *image.NRGBA) *image.NRGBA {
			return ondular(m, int(q["modo"]), q["x"], q["y"], q["radio"]*largo, q["cantidad"])
		}
	case domain.PasoHalos:
		return func(c, b *rgb, _, _ int) {
			h, _, _, croma := aTSL(recortado(c))
			l := luminancia(c[0], c[1], c[2])
			k := q["cantidad"] * (1 - suave((distanciaDeTono(h, q["tono"])-q["amplitud"])/20)) *
				min(1, croma*4) * suave(math.Abs(l-luminancia(b[0], b[1], b[2]))*12)
			saturar(c, 1-k)
		}, gauss(radioHalos * largo)

	case domain.PasoRampa:
		en := rampaDe(q, w, h)
		if len(p.Paradas) > 0 {
			color := paradasDe(p.Paradas)
			return func(c, _ *rgb, x, y int) { *c, _ = color(en(x, y)) }, nil
		}
		a, b := rgb{q["r0"], q["g0"], q["b0"]}, rgb{q["r1"], q["g1"], q["b1"]}
		return func(c, _ *rgb, x, y int) {
			t := en(x, y)
			for i := range c {
				c[i] = a[i] + (b[i]-a[i])*t
			}
		}, nil
	case domain.PasoRelleno, domain.PasoForma, domain.PasoTexto:
		color := rgb{q["r"], q["g"], q["b"]}
		return func(c, _ *rgb, _, _ int) { *c = color }, nil
	}
	return func(_, _ *rgb, _, _ int) {}, nil
}

func clamp01(v float64) float64 { return min(1, max(0, v)) }

func recortado(c *rgb) rgb { return rgb{clamp01(c[0]), clamp01(c[1]), clamp01(c[2])} }

func escalar(c *rgb, k float64) { c[0], c[1], c[2] = c[0]*k, c[1]*k, c[2]*k }

func sumarA(c *rgb, d float64) { c[0], c[1], c[2] = c[0]+d, c[1]+d, c[2]+d }

func saturar(c *rgb, k float64) {
	l := luminancia(c[0], c[1], c[2])
	c[0], c[1], c[2] = l+(c[0]-l)*k, l+(c[1]-l)*k, l+(c[2]-l)*k
}

// aLuminancia lleva el píxel de la luminancia l a la m sin cambiarle el tono. El 0,02 evita
// que un negro casi puro se multiplique por una barbaridad.
func aLuminancia(c *rgb, l, m float64) { escalar(c, (m+0.02)/(l+0.02)) }

// matiz es un tono sin luminancia: sumarlo colorea sin aclarar ni oscurecer.
func matiz(tono, cuanto float64) rgb {
	c := deTSL(tono, 1, 0.5)
	l := luminancia(c[0], c[1], c[2])
	return rgb{(c[0] - l) * cuanto, (c[1] - l) * cuanto, (c[2] - l) * cuanto}
}

// aTSL da el tono (0..360), la saturación y la luminosidad de un color, y su croma.
func aTSL(c rgb) (h, s, l, croma float64) {
	hi, lo := max(c[0], c[1], c[2]), min(c[0], c[1], c[2])
	l, croma = (hi+lo)/2, hi-lo
	if croma <= 0 {
		return 0, 0, l, 0
	}
	s = croma / (1 - math.Abs(2*l-1))
	switch hi {
	case c[0]:
		h = (c[1] - c[2]) / croma
		if h < 0 {
			h += 6
		}
	case c[1]:
		h = (c[2]-c[0])/croma + 2
	default:
		h = (c[0]-c[1])/croma + 4
	}
	return h * 60, min(1, s), l, croma
}

func deTSL(h, s, l float64) rgb {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 30
	a := s * min(l, 1-l)
	f := func(n float64) float64 {
		k := math.Mod(n+h, 12)
		return l - a*max(-1, min(k-3, 9-k, 1))
	}
	return rgb{f(0), f(8), f(4)}
}

func distanciaDeTono(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return min(d, 360-d)
}

// ruidoEn es ruido suave en -1..1, igual en todas las máquinas: sale de mezclar los bits de
// la celda, no de un generador.
func ruidoEn(x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	i, j := uint32(int32(x0)), uint32(int32(y0)) //nolint:gosec // da la vuelta a propósito, como `| 0` en el navegador
	en := func(i, j uint32) float64 {
		h := i*374761393 + j*668265263
		h = (h ^ h>>13) * 1274126177
		h ^= h >> 16
		return float64(h) / 4294967295
	}
	arriba := en(i, j) + (en(i+1, j)-en(i, j))*fx
	abajo := en(i, j+1) + (en(i+1, j+1)-en(i, j+1))*fx
	return (arriba+(abajo-arriba)*fy)*2 - 1
}

// TablaDeCurva pasa los puntos de una curva a una tabla de 1025 valores: una cúbica que
// pasa por todos y no hace ondas entre ellos (Fritsch-Carlson), y plana por fuera.
func TablaDeCurva(puntos []float64) []float64 {
	n := len(puntos) / 2
	tabla := make([]float64, 1025)
	d, m := make([]float64, n), make([]float64, n)
	for i := range n - 1 {
		d[i] = (puntos[2*i+3] - puntos[2*i+1]) / (puntos[2*i+2] - puntos[2*i])
	}
	m[0], m[n-1] = d[0], d[n-2]
	for i := 1; i < n-1; i++ {
		if d[i-1]*d[i] > 0 {
			m[i] = 2 * d[i-1] * d[i] / (d[i-1] + d[i])
		}
	}
	k := 0
	for i := range tabla {
		x := float64(i) / 1024
		switch {
		case x <= puntos[0]:
			tabla[i] = puntos[1]
		case x >= puntos[2*n-2]:
			tabla[i] = puntos[2*n-1]
		default:
			for x > puntos[2*k+2] {
				k++
			}
			h := puntos[2*k+2] - puntos[2*k]
			t := (x - puntos[2*k]) / h
			y0, y1 := puntos[2*k+1], puntos[2*k+3]
			tabla[i] = clamp01(y0 + t*(h*m[k]+t*(3*(y1-y0)-h*(2*m[k]+m[k+1])+t*(2*(y0-y1)+h*(m[k]+m[k+1])))))
		}
	}
	return tabla
}
