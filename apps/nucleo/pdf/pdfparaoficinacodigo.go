// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Los listados de código, y lo demás que se escribe a máquina a golpe de espacios: sus líneas acaban
// donde acaban, y sus sangrías y sus huecos son espacios. Al leer la página, lo que va a la derecha
// de una línea —un comentario— es otro párrafo; aquí se junta con ella.

const (
	// huecoDeListado es lo más que hay entre dos líneas seguidas del mismo, en veces su letra.
	huecoDeListado = 1.8
	// maxHuecoDeCodigo son los espacios que caben, como mucho, entre dos letras de una línea.
	maxHuecoDeCodigo = 200
	// anchoDeCourier es lo que avanza cada letra de Courier New, en veces su tamaño.
	anchoDeCourier = 0.6
)

// enListado reparte por líneas unos renglones de letra de ancho fijo que no son prosa: nil, si lo son.
func enListado(rs []*renglonDeTexto) [][]*renglonDeTexto {
	if slices.ContainsFunc(rs, func(r *renglonDeTexto) bool { return !r.dominante.fuente.deAnchoFijo }) {
		return nil
	}
	filas := enLineas(rs)
	if len(filas) == len(rs) && !cortadasAMano(filas) {
		return nil
	}
	return filas
}

// enLineas junta los que están a la misma altura, de arriba abajo y de izquierda a derecha.
func enLineas(rs []*renglonDeTexto) [][]*renglonDeTexto {
	rs = slices.Clone(rs)
	slices.SortStableFunc(rs, func(p, q *renglonDeTexto) int { return cmp.Compare(q.b, p.b) })
	var out [][]*renglonDeTexto
	for _, r := range rs {
		if n := len(out); n > 0 && out[n-1][0].b-r.b < 0.3*r.em {
			out[n-1] = append(out[n-1], r)
			continue
		}
		out = append(out, []*renglonDeTexto{r})
	}
	for _, f := range out {
		slices.SortStableFunc(f, func(p, q *renglonDeTexto) int { return cmp.Compare(p.a, q.a) })
	}
	return out
}

// cortadasAMano dice si las líneas acaban donde aún cabía la palabra que sigue: la mitad o más.
func cortadasAMano(filas [][]*renglonDeTexto) bool {
	hasta := math.Inf(-1)
	for _, f := range filas {
		hasta = max(hasta, f[len(f)-1].hasta)
	}
	caben := 0
	for i := range len(filas) - 1 {
		sigue := filas[i+1][0]
		n := slices.IndexFunc(sigue.letras, letraPuesta.esEspacio)
		if n < 0 {
			n = len(sigue.letras)
		}
		if f := filas[i]; f[len(f)-1].hasta+float64(n+1)*sigue.anchoFijo() <= hasta {
			caben++
		}
	}
	return caben > 0 && 2*caben >= len(filas)-1
}

// anchoFijo es lo que avanza cada una de sus letras.
func (r *renglonDeTexto) anchoFijo() float64 {
	for _, l := range r.letras {
		if !l.esEspacio() && l.ancho > 0 {
			return l.ancho
		}
	}
	return anchoDeCourier * r.em
}

// codigo son las líneas de un listado, con sus sangrías y sus huecos en espacios.
func (o *lectorDeOficina) codigo(filas [][]*renglonDeTexto) []pdfoficina.Tramo {
	desde := math.Inf(1)
	for _, f := range filas {
		desde = min(desde, f[0].a)
	}
	var out []pdfoficina.Tramo
	for i, f := range filas {
		if i > 0 {
			out[len(out)-1].Texto += "\n"
		}
		en := desde
		for _, r := range f {
			medios, paso := r.medios(), r.anchoFijo()
			for k, l := range r.letras {
				if l.esEspacio() {
					continue
				}
				a := medios[k] - l.ancho/2
				t := o.tramoEn(r, k, medios[k])
				// Con una letra más ancha que la suya, las líneas no cabrían.
				if t.Letra.Familia == maquinaDeOficina && paso < 0.97*anchoDeCourier*r.em {
					t.Letra.Tam = math.Floor(2*paso/anchoDeCourier) / 2
				}
				t.Texto = strings.Repeat(" ", min(maxHuecoDeCodigo, max(0, int(math.Round((a-en)/paso))))) + comoSeVeEscrita.Replace(l.texto)
				en = a + l.ancho
				if n := len(out); n > 0 && out[n-1].Letra == t.Letra && out[n-1].URL == t.URL && out[n-1].Pagina == t.Pagina {
					out[n-1].Texto += t.Texto
					continue
				}
				out = append(out, t)
			}
		}
	}
	return out
}

// juntarListados hace un solo párrafo de los seguidos que son el mismo listado.
func (o *lectorDeOficina) juntarListados() {
	l := o.l
	out := make([]*piezaDePagina, 0, len(l.piezas))
	for i := 0; i < len(l.piezas); {
		j, columna := i, [2]float64{}
		for ; j < len(l.piezas) && esFijo(l.piezas[j]); j++ {
			c := o.columnaDe(l.piezas[j].caja)
			if j > i && (c[0] >= columna[1] || c[1] <= columna[0]) { // en otra columna de la hoja
				break
			}
			columna = c
		}
		if j < i+2 {
			out = append(out, l.piezas[i])
			i++
			continue
		}
		out = append(out, o.enListados(l.piezas[i:j])...)
		i = j
	}
	l.piezas = out
}

// esFijo dice si una pieza es un párrafo suelto, o una tabla, de letra de ancho fijo.
func esFijo(z *piezaDePagina) bool {
	if len(z.hijos) > 0 && z.tipo != etTabla || z.tipo != etTabla && z.tipo != etParrafo && nivelDeH(z.tipo) == 0 {
		return false
	}
	rs := z.todosSusRenglones()
	return len(rs) > 0 && !slices.ContainsFunc(rs, func(r *renglonDeTexto) bool { return !r.dominante.fuente.deAnchoFijo })
}

func (z *piezaDePagina) todosSusRenglones() []*renglonDeTexto {
	out := slices.Clone(z.renglones)
	for _, h := range z.hijos {
		out = append(out, h.todosSusRenglones()...)
	}
	return out
}

// enListados junta las piezas que se tocan; las que forman un listado se quedan en una. Lo que en él
// parece una tabla lo es si ocupa más que lo demás.
func (o *lectorDeOficina) enListados(ps []*piezaDePagina) []*piezaDePagina {
	var out []*piezaDePagina
	for i := 0; i < len(ps); {
		rs, caja, enTablas := ps[i].todosSusRenglones(), ps[i].caja, 0
		j := i + 1
		for ; j < len(ps); j++ {
			suyos, c := ps[j].todosSusRenglones(), ps[j].caja
			if aire := (huecoDeListado - 1) * suyos[0].em; c[3] < caja[1]-aire || c[1] > caja[3]+aire {
				break
			}
			rs, caja = append(rs, suyos...), cajaQueJunta(caja, c)
		}
		for _, z := range ps[i:j] {
			if z.tipo == etTabla {
				enTablas += len(enLineas(z.todosSusRenglones()))
			}
		}
		if filas := enListado(rs); j > i+1 && filas != nil && 2*enTablas < len(filas) {
			z := *ps[i]
			z.tipo, z.caja, z.suyo, z.renglones, z.hijos = etParrafo, caja, nil, slices.Concat(filas...), nil
			out = append(out, &z)
		} else {
			out = append(out, ps[i:j]...)
		}
		i = j
	}
	return out
}
