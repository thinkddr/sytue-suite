// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"maps"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// Las formas que se eligen, con qué empieza cada una y sus mandos los dice la web
// (`editor/catalogo-formas.ts`), y van en la misma copia que los de las capas.

// siDeMando es lo que tiene que valer otro parámetro, o no valer, para que un mando haga algo.
type siDeMando struct {
	P        string
	Vale, No []float64
}

// accionDeMando es un botón que cambia varios parámetros de una vez.
type accionDeMando struct {
	Rotulo string
	trazado.Accion
	Si []siDeMando
}

// formaDelCatalogo es una de las que se dibujan. Sin figura, lleva sus curvas.
type formaDelCatalogo struct {
	ID, Rotulo, Figura, Texto string
	Params                    map[string]float64
	Curvas                    []model.Curva
}

func (f *formaDelCatalogo) paso() model.Paso {
	return model.Paso{Tipo: model.PasoTrazado, Figura: f.Figura, Texto: f.Texto, Params: f.Params, Curvas: f.Curvas}
}

// grupoDeForma son mandos que van juntos: sin rótulo, a la vista, y con él, plegados. ConCabos es que solo
// sirven si alguna de sus curvas los tiene; ConArea, que una línea recta no los tiene, y DeSitio, que son de
// una ya dibujada.
type grupoDeForma struct {
	Rotulo                     string
	Si                         []siDeMando
	ConCabos, ConArea, DeSitio bool
	Mandos                     []mandoDeCapa
}

// nombreDeQR es de algo que se traduce, o un nombre propio.
type nombreDeQR struct{ ID, Rotulo, Nombre string }

type campoDeQR struct {
	ID, Rotulo, Que, Teclado string
	Opciones                 []nombreDeQR
}

type tipoDeQR struct {
	nombreDeQR
	Campos []campoDeQR
}

type formasDelCatalogo struct {
	Cuales   []formaDelCatalogo
	Figuras  map[string][]mandoDeCapa
	Grupos   []grupoDeForma
	Parejas  map[string][]trazado.Pareja
	Estilo   map[string]float64
	DeOficio map[string]float64
	QR       []tipoDeQR
}

// formaLlamada es la del catálogo con ese nombre.
func formaLlamada(id string) *formaDelCatalogo {
	cuales := catalogo().Formas.Cuales
	return &cuales[max(0, slices.IndexFunc(cuales, func(f formaDelCatalogo) bool { return f.ID == id }))]
}

// deOficioDeForma es lo que vale un parámetro que no se ha tocado.
func deOficioDeForma(p string) float64 {
	if p == "opacidad" || p == "interior" {
		return 1
	}
	return catalogo().Formas.DeOficio[p]
}

// tieneSentido dice si, con lo que vale ahora, se cumple todo eso.
func tieneSentido(p *api.PasoReceta, si []siDeMando) bool {
	return !slices.ContainsFunc(si, func(s siDeMando) bool {
		v, hay := p.Params[s.P]
		if !hay {
			v = deOficioDeForma(s.P)
		}
		return len(s.Vale) > 0 && !slices.Contains(s.Vale, v) || slices.Contains(s.No, v)
	})
}

// gruposDeForma son los mandos de UNA: los de su figura y los demás grupos, sin los que, tal como está, no
// harían nada (`gruposDeForma` de catalogo-formas.ts). De una de dentro de una compuesta, solo por dónde va.
func gruposDeForma(p *api.PasoReceta, dentro bool) (grupos []grupoDeForma) {
	f := catalogo().Formas
	recta := trazado.EsRecta(p)
	conCabos := p.Figura == model.FiguraEspiral || slices.ContainsFunc(p.Curvas, func(c model.Curva) bool { return !c.Cerrada })
	for i, g := range append([]grupoDeForma{{ConArea: true, Mandos: f.Figuras[p.Figura]}}, f.Grupos...) {
		if !tieneSentido(p, g.Si) || g.ConArea && recta || g.ConCabos && !conCabos || dentro && i > 0 && !g.DeSitio {
			continue
		}
		if g.Mandos = losQueHacenAlgo(p, g, recta); len(g.Mandos) > 0 {
			grupos = append(grupos, g)
		}
	}
	return grupos
}

// losQueHacenAlgo son los mandos de un grupo que, tal como está la forma, cambian algo.
func losQueHacenAlgo(p *api.PasoReceta, g grupoDeForma, recta bool) (mandos []mandoDeCapa) {
	for _, m := range g.Mandos {
		if g.DeSitio && m.Medida != "" && (recta || p.Figura == model.FiguraQR) { // solo se ensanchan
			if m.Medida != trazado.MedidaAncho {
				continue
			}
			m.Medida = ""
		}
		m.Acciones = slices.DeleteFunc(slices.Clone(m.Acciones), func(a accionDeMando) bool { return !tieneSentido(p, a.Si) })
		if tieneSentido(p, m.Si) && (m.Que != mandoAcciones || len(m.Acciones) > 0) {
			mandos = append(mandos, m)
		}
	}
	return mandos
}

// nombreDe es como se lee, traducido o no.
func (n nombreDeQR) nombreDe(v Vista) string {
	if n.Nombre != "" {
		return n.Nombre
	}
	return v.Traduce(n.Rotulo)
}

// cualForma es de cuál de las que se eligen es una; vacío, unas curvas cualesquiera.
func cualForma(p *api.PasoReceta) string {
	switch p.Figura {
	case "":
		if trazado.EsRecta(p) {
			return formaLinea
		}
		return ""
	case model.FiguraRectangulo:
		if p.Params["esquina1"] != 0 || p.Params["sueltas"] != 0 {
			return formaRedondeada
		}
	}
	return p.Figura
}

const (
	formaLinea      = "linea"
	formaRedondeada = "redondeado"
)

// glifoDeForma es su dibujo, en un cuadrado de lado uno, como lo escribe un `path`.
func glifoDeForma(f *formaDelCatalogo) string {
	switch f.Figura {
	case model.FiguraQR:
		return glifoDeQR
	case model.FiguraEspiral:
		mas := maps.Clone(f.Params)
		mas["vueltas"] = 2.5 // con más, a ese tamaño se emborrona
		f = &formaDelCatalogo{Figura: f.Figura, Params: mas}
	}
	p := f.paso()
	p.Params = maps.Clone(p.Params)
	maps.Copy(p.Params, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 1})
	m, err := trazado.MandosDe(&p, 1000, 1000)
	if err != nil {
		return ""
	}
	return m.Camino
}

// glifoDeQR son las tres esquinas de un código y unos cuantos puntos: uno entero no se vería.
const glifoDeQR = "M0 0H0.4V0.4H0ZM0.6 0H1V0.4H0.6ZM0 0.6H0.4V1H0ZM0.18 0.18H0.22V0.22H0.18ZM0.78 0.18H0.82V0.22H0.78Z" +
	"M0.18 0.78H0.22V0.82H0.18ZM0.62 0.62H0.7V0.7H0.62ZM0.88 0.62H0.96V0.7H0.88ZM0.75 0.78H0.83V0.86H0.75ZM0.62 0.9H0.7V0.98H0.62ZM0.88 0.9H0.96V0.98H0.88Z"
