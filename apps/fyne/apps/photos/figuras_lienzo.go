// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Lo que se ve encima de la forma elegida
//
// Su contorno, su marco con las asas de estirarla y girarla, las rojas de lo que se le mueve a su figura, los
// cabos de una línea y por dónde va su degradado (`FiguraALaVista.tsx`). Las rojas, los cabos y las del
// degradado son tiradores: llevan nombre y se mueven con las flechas.

// ladoAsaRoja es el de las de la figura (`size-2.5`).
const ladoAsaRoja = 2.5 * 0.25 * tema.Rem

// figuraPuesta es una capa de forma en un marco: su caja y cómo se va de un sitio a otro.
type figuraPuesta struct {
	*api.PasoReceta
	w, h float64
	caja caja.Caja
	// enCaja lleva un punto del marco al de su caja, los dos en píxeles.
	enCaja func(trazado.Punto) trazado.Punto
	// alMarco es el camino de vuelta.
	alMarco func(trazado.Punto) trazado.Punto
}

func ponerFigura(p *api.PasoReceta, w, h float64) figuraPuesta {
	c := caja.De(p.Params, w, h, 1, 1)
	return figuraPuesta{p, w, h, c, trazado.EnFigura(c, p.Params), trazado.Sitio(c, p.Params)}
}

func (f figuraPuesta) enPartes(p trazado.Punto) punto  { return punto{p[0] / f.w, p[1] / f.h} }
func (f figuraPuesta) enPx(p punto) trazado.Punto      { return trazado.Punto{p[0] * f.w, p[1] * f.h} }
func (f figuraPuesta) deLaCaja(p trazado.Punto) punto  { return f.enPartes(f.alMarco(p)) }
func (f figuraPuesta) haciaCaja(p punto) trazado.Punto { return f.enCaja(f.enPx(p)) }
func (f figuraPuesta) asaDeEstirar(a caja.Asa) punto   { return f.enPartes(f.caja.Donde(a)) }

// encimaDeLaFigura pone lo suyo, y da las asas de su marco: moviendo, con las que ya hubiera. Mientras se
// dibuja solo se ve por dónde va.
func (t *taller) encimaDeLaFigura(s *sobreLaFoto, capa *api.PasoReceta, asas []asaDeCapa) []asaDeCapa {
	hoja := t.enQue().enHoja()
	f := ponerFigura(capa, hoja.W, hoja.H)
	mueve, quieta, recta := t.puesta == herramientaMover, !t.dibuja(), trazado.EsRecta(capa)
	if capa.Figura != model.FiguraQR { // el de un código es el de cada uno de sus cuadros: taparía lo que hay que leer
		k := t.escala()
		for _, l := range trazado.Contorno(capa, hoja.W*k, hoja.H*k) {
			linea := make([]punto, len(l))
			for i, p := range l {
				linea[i] = punto{p[0] / (hoja.W * k), p[1] / (hoja.H * k)}
			}
			s.Contornos = append(s.Contornos, linea)
		}
	}
	if !mueve {
		asas = nil
	}
	var tiradores []tirador
	switch {
	case t.puesta == herramientaDegradado:
		tiradores = t.tiradoresDeDegradado(s, f, t.enLinea())
	case quieta:
		if mueve || !recta {
			s.Marco = marcoDeImagen(*capa, hoja.W, hoja.H, caja.Punto{1, 1})
			s.Marco.Fijo = !mueve // debajo se empieza otra
		}
		if recta {
			tiradores = t.cabosDe(f)
		} else {
			asas = append(asasDeEstirar(f), asas...)
			tiradores = t.asasRojas(f)
		}
	}
	t.ponerTiradores(s, tiradores)
	return asas
}

// asasDeEstirar son las de su marco. Al revés que una foto, sus esquinas van sueltas y con Mayús guardan la
// proporción; un código no la suelta nunca.
func asasDeEstirar(f figuraPuesta) []asaDeCapa {
	codigo := f.Figura == model.FiguraQR
	libre := func() bool { return !codigo && !mayusPulsada() }
	suyas := asasDeImagen(*f.PasoReceta, f.w, f.h, caja.Punto{1, 1}) // en el orden de [caja.Asas], y al final la de girar
	asas := make([]asaDeCapa, 0, len(suyas))
	for i, cual := range caja.Asas {
		if codigo && !esEsquina(cual) {
			continue
		}
		asa, enfrente := suyas[i], f.asaDeEstirar(deEnfrente(cual))
		recta, estirar := porSuRecta(f.w, f.h, asa.en, enfrente), conTallas(enfrente, cual)
		asa.mover = func(p *api.PasoReceta, a punto) {
			p.Params = trazado.Estirada(p.Params, f.w, f.h, cual, f.enPx(a), libre())
		}
		asa.pega = func(p punto) (punto, comoVa) {
			if esEsquina(cual) && libre() {
				return estirar(p)
			}
			return recta(p)
		}
		asas = append(asas, asa)
	}
	return append(asas, suyas[len(suyas)-1])
}

// asasRojas son las de los parámetros de su figura. Con Mayús, los ángulos van de quince en quince; con Ctrl,
// los que son pareja se mueven a la vez, y con dos toques vuelve a donde empieza.
func (t *taller) asasRojas(f figuraPuesta) (hay []tirador) {
	asas := trazado.AsasDe(f.PasoReceta, f.caja.W, f.caja.H, max(f.w, f.h))
	sitios := trazado.Apartadas(f.Params, f.w, f.h, 1/t.escala(), asas)
	for i, asa := range asas {
		en := f.deLaCaja(asa.En)
		limites, vale := model.LimiteDeTrazado(f.Figura, asa.Param), f.Params[asa.Param]
		poner := func(p model.Paso, v float64, juntos bool) model.Paso {
			var parejas []trazado.Pareja
			if juntos {
				parejas = catalogo().Formas.Parejas[p.Figura]
			}
			return trazado.Con(p, trazado.Emparejados(p.Params, parejas, asa.Param, acotado(v, limites[0], limites[1])))
		}
		hay = append(hay, tirador{
			tiradorPuesto: tiradorPuesto{
				En: f.enPartes(sitios[i]), Nombre: t.rotuloDeAsa(f.Figura, asa.Param),
				Tinta: tema.Color("danger", t.a.v.Variante), Filo: blancoDeAsa, Lado: ladoAsaRoja,
			},
			nudo: -1, asaDe: -1, libre: true,
			llevar: func(p model.Paso, d punto, con conQue) model.Paso {
				v := asa.Vale(f.haciaCaja(punto{en[0] + d[0], en[1] + d[1]}))
				switch {
				case asa.Gira && con.recto:
					v = 15 * math.Round(v/15)
				case asa.Gira:
					v = math.Round(v)
				default:
					v = preciso(v)
				}
				return poner(p, v, con.juntos)
			},
			flecha: func(p model.Paso, signo float64, con conQue) model.Paso {
				cuanto := 0.01
				switch {
				case asa.Gira && con.recto:
					cuanto = 15
				case asa.Gira:
					cuanto = 1
				case con.recto:
					cuanto = 0.1
				}
				return poner(p, preciso(vale+signo*cuanto), con.juntos)
			},
			deOficio: func(p model.Paso) model.Paso { return poner(p, deSuForma(f.PasoReceta)[asa.Param], false) },
		})
	}
	return hay
}

// deSuForma es con qué empieza una como esa en el catálogo.
func deSuForma(p *api.PasoReceta) map[string]float64 {
	cual := cualForma(p)
	if cual == "" {
		return nil
	}
	return formaLlamada(cual).Params
}

// rotuloDeAsa es el del mando de ese parámetro.
func (t *taller) rotuloDeAsa(figura, p string) string {
	mandos := catalogo().Formas.Figuras[figura]
	i := slices.IndexFunc(mandos, func(m mandoDeCapa) bool { return m.Que == mandoDeslizador && m.P == p && m.Medida == "" })
	if i < 0 {
		return t.a.v.Traduce("editor.shape")
	}
	return dichoDeMando(t.a.v, mandos[i])
}

// cabosDe son los dos de una línea recta: se lleva cada uno por su lado, y con Mayús, de 45 en 45 grados.
func (t *taller) cabosDe(f figuraPuesta) []tirador {
	hay := make([]tirador, 2)
	for i, clave := range [...]string{"editor.start", "editor.end"} {
		en := f.deLaCaja(trazado.Punto{float64(i) * f.caja.W, f.caja.H / 2})
		hay[i] = tirador{
			tiradorPuesto: tiradorPuesto{En: en, Nombre: t.a.v.Traduce(clave)}, nudo: -1, asaDe: -1,
			llevar: func(p model.Paso, d punto, con conQue) model.Paso {
				p.Params = trazado.ConCabo(p.Params, f.w, f.h, i, f.enPx(punto{en[0] + d[0], en[1] + d[1]}), con.recto)
				return p
			},
		}
	}
	return hay
}

// tiradoresDeDegradado son por dónde va el del relleno o el de la línea: dónde empieza, dónde acaba y lo que se
// ensancha uno elíptico, y los colores que lleva por medio.
func (t *taller) tiradoresDeDegradado(s *sobreLaFoto, f figuraPuesta, l string) []tirador {
	tinta, plano := "tinta", f.Paradas
	if l != "" {
		tinta, plano = "lineatinta", f.ParadasLinea
	}
	clase := f.Params[tinta]
	if clase < model.TintaLineal {
		return nil
	}
	a, b, ancho := trazado.AsasDeTinta(f.Params, l, f.caja.W, f.caja.H)
	s.Lineas = append(s.Lineas, []punto{f.deLaCaja(a), f.deLaCaja(b)})
	puntos := []trazado.Punto{a, b}
	if clase == model.TintaEliptica {
		puntos = append(puntos, ancho)
		s.Lineas = append(s.Lineas, []punto{f.deLaCaja(a), f.deLaCaja(ancho)})
	}
	v := t.a.v
	hay := make([]tirador, 0, len(puntos)+len(plano)/model.NumerosPorParada)
	for i, p := range puntos {
		en := f.deLaCaja(p)
		hay = append(hay, tirador{
			tiradorPuesto: tiradorPuesto{
				En: en, Cuadrado: i == trazado.AsaAncho,
				Nombre: v.Traduce("editor.gradient") + ": " + v.Traduce([...]string{"editor.start", "editor.end", "editor.stretch"}[i]),
			},
			nudo: -1, asaDe: -1,
			llevar: func(q model.Paso, d punto, _ conQue) model.Paso {
				q.Params = trazado.ConAsaDeTinta(q.Params, l, f.caja.W, f.caja.H, i, f.haciaCaja(punto{en[0] + d[0], en[1] + d[1]}))
				return q
			},
		})
	}
	paradas := paradasDe(nil, plano, 2)
	for i := 1; i < len(paradas)-1; i++ {
		c := paradas[i]
		en := f.deLaCaja(trazado.Punto{a[0] + c[0]*(b[0]-a[0]), a[1] + c[0]*(b[1]-a[1])})
		hay = append(hay, tirador{
			tiradorPuesto: tiradorPuesto{
				En: en, Nombre: v.Traduce("editor.gradientStop", i18n.Vars{"index": i + 1}), Pequenyo: true,
				Tinta: deCanales([3]float64{c[1], c[2], c[3]}), Filo: blancoDeAsa,
			},
			nudo: -1, asaDe: -1,
			llevar: func(q model.Paso, d punto, _ conQue) model.Paso {
				p := f.haciaCaja(punto{en[0] + d[0], en[1] + d[1]})
				dx, dy := b[0]-a[0], b[1]-a[1]
				k := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / max(1e-9, dx*dx+dy*dy)
				suyas := slices.Clone(paradas)
				suyas[i][0] = redondeado(acotado(k, paradas[i-1][0], paradas[i+1][0]))
				lista := aLaLista(suyas)
				if l != "" {
					q.ParadasLinea = lista
				} else {
					q.Paradas = lista
				}
				return q
			},
		})
	}
	return hay
}

var blancoDeAsa = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
