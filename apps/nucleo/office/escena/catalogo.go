// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	_ "embed" // el catálogo
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # Las formas prediseñadas (`packages/escena/src/catalogo.ts`)
//
// Las que no son las once de siempre, con el nombre que tienen en los ficheros de Office. La
// geometría es la de la web: `formas.json` es su copia y la escribe su prueba.

//go:embed formas.json
var catalogoJSON []byte

type formaDeCatalogo struct {
	ID         string  `json:"id"`
	Grupo      string  `json:"grupo"`
	Proporcion float64 `json:"p"`
	Cuerpo     string  `json:"d"`
	Lineas     string  `json:"l"`

	Ajustada  string      `json:"da"` // la geometría de una de las once, retocada
	Ajustes   []ajuste    `json:"aj"`
	Tiradores []tiradorDe `json:"t"`

	valores []int // si no son los de fábrica
}

// GrupoFormas es un apartado de la galería: cómo se llama y sus formas, primero las de siempre.
type GrupoFormas struct {
	Grupo  string
	Formas []string
}

type galeria struct {
	catalogo   map[string]formaDeCatalogo
	ajustables map[string]formaDeCatalogo
	grupos     []GrupoFormas
}

var leida = sync.OnceValue(func() (g galeria) {
	var fs []formaDeCatalogo
	if err := json.Unmarshal(catalogoJSON, &fs); err != nil {
		panic(err) // va dentro del programa: solo falla si se compiló mal
	}
	g.catalogo, g.ajustables = make(map[string]formaDeCatalogo, len(fs)), map[string]formaDeCatalogo{}
	for _, grupo := range []string{"lines", "rects", "basic", "arrows", "math", "flow", "stars", "callouts"} {
		g.grupos = append(g.grupos, GrupoFormas{Grupo: grupo})
	}
	for _, f := range fs {
		if f.Cuerpo+f.Lineas != "" { // las once de siempre no traen su geometría aquí
			g.catalogo[f.ID] = f
		}
		if len(f.Ajustes) > 0 {
			f.Cuerpo += f.Ajustada
			g.ajustables[f.ID] = f
		}
		i := slices.IndexFunc(g.grupos, func(x GrupoFormas) bool { return x.Grupo == f.Grupo })
		g.grupos[i].Formas = append(g.grupos[i].Formas, f.ID)
	}
	return g
})

func catalogo() map[string]formaDeCatalogo { return leida().catalogo }

// Una forma que no está en el catálogo (la que sale de combinar otras, o la de forma libre de un fichero
// ajeno) es su propio trazado, con la misma gramática: lo que se rellena y, detrás de «|», las líneas que
// no. Así viaja, se pinta y se toca como las demás.

// MaxFormaLibre es lo más largo que se admite: un documento no carga con un mapa entero.
const MaxFormaLibre = 40_000

const (
	numeroLibre = ` -?\d{1,2}(?:\.\d{1,5})?`
	trazoLibre  = `M(?:` + numeroLibre + `){2}(?: [LM](?:` + numeroLibre + `){2}| C(?:` + numeroLibre + `){6}| Z)+`
)

var libreRe = expresion.Perezosa(`^(?:` + trazoLibre + `(?:\|` + trazoLibre + `)?|\|` + trazoLibre + `)$`)

// EsLibre es `esFormaLibre`.
func EsLibre(forma string) bool {
	return forma != "" && (forma[0] == 'M' || forma[0] == '|') && len(forma) <= MaxFormaLibre && libreRe.MatchString(forma)
}

// geometriaDe es la de una forma del catálogo, retocada o libre.
func geometriaDe(forma string) (formaDeCatalogo, bool) {
	f, ok := catalogo()[forma]
	if !ok && EsAjustada(forma) {
		return ajustable(forma)
	}
	if !ok && EsLibre(forma) {
		f.Cuerpo, f.Lineas, _ = strings.Cut(forma, "|")
		ok = true
	}
	return f, ok
}

// FormasPorGrupo son todas las formas, como las enseña una galería (`FORMAS_POR_GRUPO`).
func FormasPorGrupo() []GrupoFormas { return leida().grupos }

// CajaDeForma es `cajaDeForma`: lo que mide una forma al ponerla de un clic donde el editor da
// una caja de w×h px, que es la suya o la parte de ella que guarda su proporción.
func CajaDeForma(forma string, w, h float64) (float64, float64) {
	p := catalogo()[forma].Proporcion
	switch {
	case p == 0:
		return w, h
	case w > h*p:
		return h * p, h
	}
	return w, w / p
}

// SoloLineas es `soloLineas`: las que no tienen nada que rellenar, que nacen sin relleno.
func SoloLineas(forma string) bool {
	f, ok := geometriaDe(forma)
	return ok && f.Cuerpo == ""
}

// IconoDeForma es `iconoDeForma`: el trazo de su icono en un lienzo de 24×24, sin relleno; ""
// si no es del catálogo.
func IconoDeForma(forma string) string {
	f, ok := geometriaDe(forma)
	if !ok {
		return ""
	}
	alto := 21.0
	if f.Proporcion == 0 {
		alto = 16
	}
	w, h := CajaDeForma(forma, 21, alto)
	w, h = max(13, w), max(13, h)
	en := Punto{(24 - w) / 2, (24 - h) / 2}
	return strings.TrimSpace(f.trazado(f.Cuerpo, en, w, h) + " " + f.trazado(f.Lineas, en, w, h))
}

// DeCatalogo dice si es una de ellas, que en los ficheros de Office se llaman igual.
func DeCatalogo(forma string) bool { _, ok := catalogo()[forma]; return ok }

// ConTrazado dice si es una de ellas, una retocada o una libre: las que dibuja [TrazadoDeForma].
func ConTrazado(forma string) bool { _, ok := geometriaDe(forma); return ok }

// TrazadoDeForma es `trazadoDeForma`: lo que se rellena de una forma del catálogo en una caja
// de w×h px y las líneas de dentro; cualquiera de los dos puede ir vacío. false si no lo es.
func TrazadoDeForma(forma string, w, h float64) (cuerpo, lineas string, ok bool) {
	return trazadoDesde(0, forma, w, h)
}

// TrazadoJusto es [TrazadoDeForma] sin el margen que deja al borde: de lado a lado de la caja y
// con números enteros, que es como lo llevan los ficheros.
func TrazadoJusto(forma string, w, h float64) (cuerpo, lineas string, ok bool) {
	cuerpo, lineas, ok = trazadoDesde(-margenForma, forma, w+2*margenForma, h+2*margenForma)
	return enteros(cuerpo), enteros(lineas), ok
}

func enteros(d string) string {
	t := strings.Fields(d)
	for i, x := range t {
		if v, err := strconv.ParseFloat(x, 64); err == nil {
			t[i] = strconv.Itoa(int(redondo(v)))
		}
	}
	return strings.Join(t, " ")
}

// trazadoDesde es [TrazadoDeForma] con la caja en (e, e).
func trazadoDesde(e float64, forma string, w, h float64) (cuerpo, lineas string, ok bool) {
	f, ok := geometriaDe(forma)
	if !ok {
		return "", "", false
	}
	return f.trazado(f.Cuerpo, Punto{e, e}, w, h), f.trazado(f.Lineas, Punto{e, e}, w, h), true
}

// cuarto es lo que adelantan los puntos de control en un cuarto de elipse.
const cuarto = 0.5523

// trazado pasa las órdenes de `catalogo.ts` a un trazado SVG en px, con la caja en `en`.
func (f formaDeCatalogo) trazado(ordenes string, en Punto, w, h float64) string {
	if ordenes == "" {
		return ""
	}
	m := f.medidas(w, h)
	t := strings.Split(ordenes, " ")
	var de Punto
	var b strings.Builder
	for i := 0; i < len(t); {
		orden := t[i]
		i++
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		if orden == "Z" {
			b.WriteString("Z")
			continue
		}
		n := 1
		if orden == "C" {
			n = 3
		}
		p := make([]Punto, n, 3)
		for k := range p {
			p[k] = Punto{m.en(t[i], m.an, m.valor), m.en(t[i+1], m.al, m.valor)}
			i += 2
		}
		a := p[n-1]
		dx, dy := float64(cuarto*(a.X-de.X)), float64(cuarto*(a.Y-de.Y))
		switch orden {
		case "X":
			orden, p = "C", []Punto{{de.X + dx, de.Y}, {a.X, a.Y - dy}, a}
		case "Y":
			orden, p = "C", []Punto{{de.X, de.Y + dy}, {a.X - dx, a.Y}, a}
		}
		b.WriteString(orden)
		for _, q := range p {
			b.WriteString(" " + Punto{q.X + en.X, q.Y + en.Y}.svg())
		}
		de = a
	}
	return b.String()
}

// dentroDeForma dice si p cae en lo que se rellena de un trazado, o a menos de tol de su
// borde. Cuenta los tramos: el hueco de un anillo no es del anillo.
func dentroDeForma(p Punto, d string, tol float64) bool {
	dentro := false
	for _, tramo := range strings.Split(d, "M ")[1:] {
		pts := puntosDeRuta("M " + strings.TrimRight(tramo, " Z"))
		if distPolilinea(p, append(pts, pts[0])) <= tol {
			return true
		}
		dentro = dentro != dentroDe(p, pts)
	}
	return dentro
}
