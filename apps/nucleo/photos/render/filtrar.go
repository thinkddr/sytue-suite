// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los radios de los filtros que no lo llevan, en fracción del lado largo.
const (
	radioColorDelRuido  = 0.006
	toleranciaDeLaLuz   = 0.35 // cuánto cambia la luz en un borde de verdad
	bordeDelPolvo       = 0.06
	inclinacionDeLaMate = 1e-6
)

func ponerLaDeAlrededor(c, b *rgb, _, _ int) { *c = *b }

// filtroDe es la otra mitad de la tabla de [operacionDe]: los ajustes y filtros que solo están
// aquí (`model/filtros.go`), y lo que se les añadió a los de antes. El navegador los pinta con
// este mismo código, así que nadie más tiene que dar los mismos píxeles.
//
//nolint:gocyclo // una rama por filtro: la ramificación ES la tabla
func (q *pintor) filtroDe(p domain.Paso) (k capa, hay bool) {
	if k, hay = q.ajusteDe(p); hay {
		return k, true
	}
	if k, hay = q.deAntesDe(p); hay {
		return k, true
	}
	v := p.Params
	largo := q.t.largo * q.t.escalaMarco
	modo, fuera := int(v["modo"]), int(v["fuera"])
	// Casi todos ponen lo que han calculado; `mueve` con su transparencia y `ajusta` sin tocarla.
	mueven := func(f func(*image.NRGBA) *image.NRGBA) (capa, bool) {
		return capa{hacer: ponerLaDeAlrededor, clase: mueve, alrededor: f}, true
	}
	mueveCrudo := func(f func(*image.NRGBA) *image.NRGBA) (capa, bool) {
		return capa{hacer: ponerLaDeAlrededor, clase: mueve, alrededor: f, cruda: true}, true
	}
	pintan := func(f func(*image.NRGBA) *image.NRGBA) (capa, bool) {
		return capa{hacer: ponerLaDeAlrededor, alrededor: f, cruda: true}, true
	}
	enPixeles := func(radio float64) int { return int(math.Round(radio * largo)) }

	switch p.Tipo {
	case domain.PasoMediana:
		return mueven(func(m *image.NRGBA) *image.NRGBA { return q.mediana(m, enPixeles(v["radio"])) })
	case domain.PasoBilateral:
		return mueven(func(m *image.NRGBA) *image.NRGBA { return q.sinCruzar(m, v["radio"]/2*largo, v["tolerancia"]) })
	case domain.PasoExtremo:
		return mueven(func(m *image.NRGBA) *image.NRGBA {
			return q.extremo(m, enPixeles(v["radio"]), modo == 0, v["redondo"] != 0)
		})
	case domain.PasoPolvo:
		return capa{hacer: func(c, b *rgb, _, _ int) {
			d := max(math.Abs(b[0]-c[0]), math.Abs(b[1]-c[1]), math.Abs(b[2]-c[2]))
			k := suave((d - v["tolerancia"]) / bordeDelPolvo)
			for i := range c {
				c[i] += (b[i] - c[i]) * k
			}
		}, alrededor: func(m *image.NRGBA) *image.NRGBA { return q.mediana(m, enPixeles(v["radio"])) }}, true
	case domain.PasoMatriz:
		return pintan(func(m *image.NRGBA) *image.NRGBA {
			return q.conPesos(m, p.Puntos, max(1, v["tamanyo"]*largo), v["constante"])
		})
	case domain.PasoFrecuencias:
		return pintan(func(m *image.NRGBA) *image.NRGBA { return q.sinFrecuencias(m, p.Puntos, v["cantidad"], largo) })
	case domain.PasoDesentrelazar:
		return pintan(func(m *image.NRGBA) *image.NRGBA { return q.desentrelazar(m, modo) })
	case domain.PasoDifundir:
		return mueveCrudo(q.mover(fueraEspejo, difundir(v["radio"]*largo)))
	case domain.PasoProfundidad:
		return mueven(func(m *image.NRGBA) *image.NRGBA { return q.segun(m, v["radio"]/2*largo, q.lejosDelFoco(v, largo)) })
	case domain.PasoCampo:
		sigma, cuanto := q.entrePuntos(p.Puntos)
		return mueven(func(m *image.NRGBA) *image.NRGBA { return q.segun(m, sigma/2*largo, cuanto) })

	case domain.PasoAfin:
		return mueveCrudo(q.mover(fuera, q.afin(v)))
	case domain.PasoCizalla:
		return mueveCrudo(q.mover(fuera, q.cizalla(p)))
	case domain.PasoPolar:
		return mueveCrudo(q.mover(fueraSigue, q.polar(modo)))
	case domain.PasoEspejos:
		return mueveCrudo(q.mover(fueraEspejo, q.espejos(v)))
	case domain.PasoDesplazar:
		return mueveCrudo(q.desplazar(p, largo))
	case domain.PasoEcuaciones:
		return mueveCrudo(q.moverPorFilas(fuera, q.ecuaciones(p)))

	case domain.PasoMalla, domain.PasoPlanos, domain.PasoEsfera, domain.PasoAnclas:
		k, _ = mueveCrudo(q.deFormaDe(p))
		k.suelta = true
		return k, true

	case domain.PasoRetoque:
		return mueveCrudo(q.retocada(p))
	case domain.PasoImagen, domain.PasoCopia, domain.PasoTrazado:
		return capa{}, true // las ponen [pintor.puesta], [pintor.copiada] y [pintor.trazada]
	case domain.PasoAplicar:
		if p.Texto != "" {
			return mueveCrudo(q.juntar(p))
		}
		return capa{hacer: func(*rgb, *rgb, int, int) {}}, true
	case domain.PasoProcedural:
		return pintan(q.procedural(p))
	case domain.PasoVoronoi:
		return mueveCrudo(func(m *image.NRGBA) *image.NRGBA {
			return q.mosaico(m, max(2, v["tamanyo"]*largo), v["grosor"]*largo, rgb{v["r"], v["g"], v["b"]})
		})
	case domain.PasoTramado:
		return pintan(func(m *image.NRGBA) *image.NRGBA {
			niveles := 2.0
			if modo == 1 {
				niveles = 6 // 0, 51, 102… son los 216 colores de la web
			}
			return q.tramar(m, max(1, enPixeles(v["tamanyo"])), modo == 0, niveles)
		})
	case domain.PasoIluminacion:
		return pintan(func(m *image.NRGBA) *image.NRGBA { return q.iluminar(m, p, largo) })
	case domain.PasoNubes:
		celda := v["tamanyo"] * largo
		a, b := rgb{v["r0"], v["g0"], v["b0"]}, rgb{v["r1"], v["g1"], v["b1"]}
		return capa{clase: pone, hacer: func(c, _ *rgb, x, y int) {
			t := azar.Nubes((float64(x)+0.5)/celda, (float64(y)+0.5)/celda, int(v["octavas"]), v["persistencia"], uint32(v["semilla"]))
			for i := range c {
				c[i] = a[i] + (b[i]-a[i])*t
			}
		}}, true
	}
	return capa{}, false
}

// ajusteDe son los que solo miran su píxel, y uno que mira la luz de su zona.
func (q *pintor) ajusteDe(p domain.Paso) (capa, bool) {
	v := p.Params
	switch p.Tipo {
	case domain.PasoBrillo:
		g := math.Pow(2, -v["valor"])
		return capa{hacer: func(c, _ *rgb, _, _ int) {
			for i := range c {
				c[i] = math.Pow(clamp01(c[i]), g)
			}
		}}, true
	case domain.PasoRecolorear:
		return capa{hacer: func(c, _ *rgb, _, _ int) {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			if z := v["luminosidad"]; z < 0 {
				l *= 1 + z
			} else {
				l += (1 - l) * z
			}
			*c = deTSL(v["tono"], v["saturacion"], l)
		}}, true
	case domain.PasoSolarizar:
		return capa{hacer: func(c, _ *rgb, _, _ int) {
			if luminancia(c[0], c[1], c[2]) >= v["umbral"] {
				c[0], c[1], c[2] = 1-c[0], 1-c[1], 1-c[2]
			}
		}}, true
	case domain.PasoNormales:
		sen, cos := math.Sincos(v["angulo"] * math.Pi / 180)
		sx, sy := v["fuerza"]*(1-2*v["invertirx"]), v["fuerza"]*(1-2*v["invertiry"])
		return capa{hacer: func(c, _ *rgb, _, _ int) {
			x, y, z := (2*c[0]-1)*sx, (2*c[1]-1)*sy, 2*c[2]-1
			x, y = x*cos-y*sen, x*sen+y*cos
			k := 0.5 / max(1e-6, math.Hypot(math.Hypot(x, y), z))
			*c = rgb{0.5 + x*k, 0.5 + y*k, 0.5 + z*k}
		}}, true
	case domain.PasoTonos:
		return capa{hacer: tonosDe(int(v["rango"]), v["valor"], v["conserva"] != 0)}, true
	case domain.PasoTransparencia:
		return capa{clase: mueve, opaca: sinMate(int(v["modo"]))}, true
	case domain.PasoLucesYSombras:
		largo := q.t.largo * q.t.escalaMarco
		return capa{hacer: func(c, b *rgb, _, _ int) {
			zona := clamp01(luminancia(b[0], b[1], b[2]))
			l := clamp01(luminancia(c[0], c[1], c[2]))
			abajo := 1 - suave(zona/max(1e-3, v["rangosombras"]))
			arriba := 1 - suave((1-zona)/max(1e-3, v["rangoluces"]))
			m := math.Pow(l, math.Pow(2, -1.5*v["sombras"]*abajo))
			m = 1 - math.Pow(1-m, math.Pow(2, 1.5*v["luces"]*arriba))
			aLuminancia(c, l, m)
		}, alrededor: func(m *image.NRGBA) *image.NRGBA { return q.sinCruzar(m, v["radio"]*largo, toleranciaDeLaLuz) }}, true
	}
	return capa{}, false
}

// tonosDe aclara u oscurece un rango como lo hace un pincel de sobreexponer: las luces, por igual;
// los medios, con una gamma; las sombras, sin que se muevan las luces. Con `conserva`, sin cambiar
// el tono de lo que toca.
func tonosDe(rango int, valor float64, conserva bool) operacion {
	uno := func(v float64) float64 {
		v = clamp01(v)
		switch d := valor / 3; {
		case rango == 1:
			return math.Pow(v, math.Pow(2, -valor))
		case rango == 2:
			return v * (1 + d)
		case d >= 0:
			return d + v*(1-d)
		default:
			return max(0, (v+d)/(1+d))
		}
	}
	return func(c, _ *rgb, _, _ int) {
		if conserva {
			l := clamp01(luminancia(c[0], c[1], c[2]))
			aLuminancia(c, l, uno(l))
			return
		}
		c[0], c[1], c[2] = uno(c[0]), uno(c[1]), uno(c[2])
	}
}

// sinMate arregla lo que un recorte se trae del papel en el que estaba: `modo` 0 deja
// transparente lo blanco; 1 y 2 quitan de un borde a medias el blanco o el negro que se le
// quedó mezclado, y 3 se lo pone.
func sinMate(modo int) func(c *rgb, hay float64) float64 {
	return func(c *rgb, hay float64) float64 {
		*c = recortado(c)
		if modo == 0 {
			a := 1 - min(c[0], c[1], c[2])
			for i := range c {
				c[i] = 1 - (1-c[i])/max(a, inclinacionDeLaMate)
			}
			return hay * a
		}
		for i := range c {
			switch modo {
			case 1:
				c[i] = clamp01(1 - (1-c[i])/max(hay, inclinacionDeLaMate))
			case 2:
				c[i] = clamp01(c[i] / max(hay, inclinacionDeLaMate))
			default:
				c[i] *= hay
			}
		}
		return hay
	}
}

// deAntesDe son los pasos que ya había, cuando llevan algo de lo que se les añadió (deMas en
// `model/filtros.go`); sin nada de eso los hace [operacionDe], que es lo que sabe el navegador.
//
//nolint:gocyclo // una rama por paso: la ramificación ES la tabla
func (q *pintor) deAntesDe(p domain.Paso) (capa, bool) {
	v := p.Params
	largo := q.t.largo * q.t.escalaMarco
	switch p.Tipo {
	case domain.PasoDesenfoque:
		switch v["modo"] {
		case 1:
			return capa{hacer: ponerLaDeAlrededor, alrededor: func(m *image.NRGBA) *image.NRGBA { return q.enCaja(m, v["radio"]*largo) }}, true
		case 2:
			media := new(rgb)
			return capa{
				antes: []func(*image.NRGBA){func(m *image.NRGBA) { *media = colorMedio(m) }},
				hacer: func(c, _ *rgb, _, _ int) { *c = *media },
			}, true
		}
	case domain.PasoBordes:
		if modo := v["modo"]; modo != 0 {
			return capa{hacer: ponerLaDeAlrededor, alrededor: func(m *image.NRGBA) *image.NRGBA {
				return bordesDe(m, v["radio"]*largo, v["cantidad"], modo == 1)
			}}, true
		}
	case domain.PasoGrano:
		if v["modo"] != 0 || v["encolor"] != 0 {
			return capa{hacer: granoDe(v, largo)}, true
		}
	case domain.PasoSemitono:
		if v["modo"] != 0 || v["encolor"] != 0 {
			return capa{hacer: semitonoDe(v, largo)}, true
		}
	case domain.PasoNeblina:
		if v["distancia"] != 0 || v["exposicion"] != 0 {
			luz := math.Pow(2, v["exposicion"])
			sigma := radioNeblina * largo
			return capa{hacer: func(c, b *rgb, _, _ int) {
				const aire = 0.95
				// Cuanta más niebla hay en un sitio, más lejos está.
				niebla := min(b[0], b[1], b[2]) / aire
				cuanta := v["valor"] * (1 - v["distancia"]*(1-suave(niebla)))
				k := 1 + 0.8*cuanta
				if cuanta > 0 {
					k = 1 / max(1-0.8*cuanta*niebla, 0.15)
				}
				for i := range c {
					c[i] = (aire + (c[i]-aire)*k) * luz
				}
			}, alrededor: func(m *image.NRGBA) *image.NRGBA { return desenfocar(m, sigma) }}, true
		}
	case domain.PasoByN:
		if v["amarillo"] != 0 || v["cian"] != 0 || v["magenta"] != 0 {
			return capa{hacer: func(c, _ *rgb, _, _ int) {
				l := v["rojo"]*c[0] + v["verde"]*c[1] + v["azul"]*c[2]
				l += v["amarillo"]*tintaDe(c, 1) + v["cian"]*tintaDe(c, 3) + v["magenta"]*tintaDe(c, 5)
				c[0], c[1], c[2] = l, l, l
			}}, true
		}
	case domain.PasoRuido:
		if v["color"] != 0 || v["detalle"] != 0 {
			return capa{hacer: ponerLaDeAlrededor, cruda: true, alrededor: func(m *image.NRGBA) *image.NRGBA {
				return q.sinRuido(m, v, largo)
			}}, true
		}
	}
	return capa{}, false
}

func colorMedio(m *image.NRGBA) (c rgb) {
	var suma [4]float64
	for o := 0; o < len(m.Pix); o += 4 {
		a := float64(m.Pix[o+3]) / 255
		for i := range 3 {
			suma[i] += a * float64(m.Pix[o+i])
		}
		suma[3] += a
	}
	for i := range c {
		c[i] = suma[i] / (255 * max(1, suma[3]))
	}
	return c
}

// bordesDe es como [contornos], solo con los que van a lo ancho o solo con los de arriba abajo.
func bordesDe(src *image.NRGBA, lejos, cantidad float64, aLoAncho bool) *image.NRGBA {
	return enGris(src, func(x, y float64) float64 {
		en := func(i, j float64) float64 {
			if aLoAncho {
				i, j = j, i
			}
			return luzEn(src, x+i*lejos, y+j*lejos)
		}
		g := en(1, -1) + 2*en(1, 0) + en(1, 1) - en(-1, -1) - 2*en(-1, 0) - en(-1, 1)
		return math.Abs(g) / 4 * cantidad
	})
}

// granoDe es el que no se parece al de una película: al azar en cada cuadro (modo 1), o casi
// todo cerca de cero, como el de un sensor (2); en color, cada canal con el suyo.
func granoDe(v map[string]float64, largo float64) operacion {
	celda := max(largo/1600*v["tamanyo"], 1e-6)
	uno := func(x, y float64, semilla uint32) float64 {
		i, j := int(x), int(y)
		switch v["modo"] {
		case 1:
			return 2*azar.En(i, j, semilla) - 1
		case 2:
			u := max(1e-9, azar.En(i, j, semilla))
			return 0.5 * math.Sqrt(-2*math.Log(u)) * math.Cos(2*math.Pi*azar.En(i, j, semilla+100))
		}
		return ruidoEn(x+float64(semilla)*97, y)
	}
	return func(c, _ *rgb, x, y int) {
		px, py := (float64(x)+0.5)/celda, (float64(y)+0.5)/celda
		l := clamp01(luminancia(c[0], c[1], c[2]))
		k := v["valor"] * 0.25 * (0.3 + 0.7*4*l*(1-l))
		if v["encolor"] == 0 {
			sumarA(c, uno(px, py, 0)*k)
			return
		}
		for i := range c {
			c[i] += uno(px, py, uint32(i)) * k //nolint:gosec // tres canales
		}
	}
}

// semitonoDe es la trama de una imprenta: de puntos, de puntos redondos o de líneas, y en
// color, con las cuatro tintas, cada una con su ángulo.
func semitonoDe(v map[string]float64, largo float64) operacion {
	celda := max(v["tamanyo"]*largo, 1e-6)
	borde := max(v["suavidad"], 1.6/celda)
	trama := func(grados float64) func(luz, x, y float64) float64 {
		sen, cos := math.Sincos((v["angulo"] + grados) * math.Pi / 180)
		return func(luz, x, y float64) float64 {
			a, b := (x*cos+y*sen)/celda, (y*cos-x*sen)/celda
			var punto float64
			switch v["modo"] {
			case 1:
				// Lo que tapa un círculo de ese radio, que es lo que tiene que oscurecer.
				a, b = a-math.Floor(a)-0.5, b-math.Floor(b)-0.5
				punto = 1 - min(1, math.Pi*(a*a+b*b))
			case 2:
				a -= math.Floor(a)
				punto = 1 - math.Abs(2*a-1)
			default:
				punto = 0.5 + 0.25*(math.Cos(2*math.Pi*a)+math.Cos(2*math.Pi*b))
			}
			return suave((clamp01(luz)-punto)/borde + 0.5)
		}
	}
	if v["encolor"] == 0 {
		de := trama(0)
		return func(c, _ *rgb, x, y int) {
			l := de(luminancia(c[0], c[1], c[2]), float64(x)+0.5, float64(y)+0.5)
			c[0], c[1], c[2] = l, l, l
		}
	}
	tintas := [3]func(luz, x, y float64) float64{trama(-30), trama(30), trama(-45)}
	negra := trama(0)
	return func(c, _ *rgb, x, y int) {
		*c = recortado(c)
		px, py := float64(x)+0.5, float64(y)+0.5
		// La negra entra sobre todo en las sombras: si llevara toda la que cabe, se comería el color.
		negro := 1 - max(c[0], c[1], c[2])
		blanco := 1 - negro*negro
		papel := negra(blanco, px, py)
		for i, de := range tintas {
			c[i] = de(c[i]/max(blanco, 1e-6), px, py) * papel
		}
	}
}

// sinRuido quita el de la luz como siempre, con cuánto detalle se deja, y el de color aparte:
// las manchas de color son mucho más anchas que el grano, y sin luz no se ven sus bordes.
func (q *pintor) sinRuido(src *image.NRGBA, v map[string]float64, largo float64) *image.NRGBA {
	fino, ancho := q.desenfocada(src, radioRuido*largo), q.desenfocada(src, radioColorDelRuido*largo)
	umbral := 255 * 0.12 * (1 - 0.8*v["detalle"])
	return q.deCada(src, func(x, y float64, c *rgb) {
		o := src.PixOffset(int(x), int(y))
		a, f, g := src.Pix[o:o+3], fino.Pix[o:o+3], ancho.Pix[o:o+3]
		e := 0.0
		for i := range c {
			c[i] = float64(a[i])
			e = max(e, math.Abs(float64(f[i])-c[i])/umbral)
		}
		k := v["valor"] * math.Exp(-e*e)
		for i := range c {
			c[i] += (float64(f[i]) - c[i]) * k
		}
		l, m := luminancia(c[0], c[1], c[2]), luminancia(float64(g[0]), float64(g[1]), float64(g[2]))
		d := (l - m) / 64
		k = v["color"] * math.Exp(-d*d)
		for i := range c {
			c[i] += (float64(g[i]) - m - c[i] + l) * k
		}
	})
}

// lejosDelFoco es cuánto se desenfoca cada punto: nada en una elipse (modo 0) o en una franja
// (1), y fuera, cada vez más.
func (q *pintor) lejosDelFoco(v map[string]float64, largo float64) func(x, y float64) float64 {
	cx, cy := v["x"]*float64(q.w), v["y"]*float64(q.h)
	sen, cos := math.Sincos(v["angulo"] * math.Pi / 180)
	return func(x, y float64) float64 {
		x, y = (x-cx)/largo, (y-cy)/largo
		a, b := (x*cos+y*sen)/v["ancho"], (y*cos-x*sen)/v["alto"]
		if v["modo"] == 1 {
			a = 0
		}
		return suave((math.Hypot(a, b) - 1) / (2*v["difuminado"] + 0.01))
	}
}

// entrePuntos es cuánto se desenfoca cada sitio según lo cerca que esté de cada punto, del
// mayor radio de todos, que es lo primero que devuelve.
func (q *pintor) entrePuntos(puntos []float64) (float64, func(x, y float64) float64) {
	mayor := 0.0
	for i := 2; i < len(puntos); i += domain.NumerosPorCampo {
		mayor = max(mayor, puntos[i])
	}
	w, h := float64(q.w), float64(q.h)
	return mayor, func(x, y float64) float64 {
		suma, total := 0.0, 0.0
		for i := 0; i+domain.NumerosPorCampo <= len(puntos); i += domain.NumerosPorCampo {
			dx, dy := (x-puntos[i]*w)/max(w, h), (y-puntos[i+1]*h)/max(w, h)
			peso := 1 / (dx*dx + dy*dy + 1e-6)
			suma, total = suma+peso*puntos[i+2], total+peso
		}
		return suma / max(1e-9, total*mayor)
	}
}
