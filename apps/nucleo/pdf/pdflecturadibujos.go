// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// Los dibujos hechos con trazados —un gráfico, un esquema, un logotipo— son figuras como las
// imágenes: lo que hay escrito dentro (las cifras de un eje) no se lee por su cuenta.

const (
	// cercaDeDibujo es lo que puede haber entre dos partes del mismo, en puntos.
	cercaDeDibujo = 6.0
	// creceConRectas: cuánto más grande que sus curvas puede hacerlo una recta o un recuadro que
	// lo toca. Más allá es una raya de la página.
	creceConRectas, margenConRectas = 1.6, 40.0
	// marcoDeUnGrafico es cuántas veces mayor puede ser el recuadro que lo lleva, con su título
	// y su leyenda.
	marcoDeUnGrafico = 4.0
	// ladoDeDibujo es lo menos que mide el lado largo de uno.
	ladoDeDibujo = 24.0
	// letrasDeProsa son las de un párrafo; palabrasDeProsa, las de un renglón de texto corrido.
	letrasDeProsa   = 150
	palabrasDeProsa = 5
	// Lo escrito fuera del dibujo: las cifras de un eje y su nombre, y lo más que se apartan.
	letrasDeCifra, cifrasDeUnEje         = 12, 3
	letrasDeEtiqueta, palabrasDeEtiqueta = 40, 6
	emHastaEtiqueta                      = 1.2
	// igualDeSeparadas es cuánto se puede apartar de otra la distancia entre dos marcas.
	igualDeSeparadas = 0.85
	// casiEntero es la parte de un renglón que ha de caer dentro para ser del dibujo.
	casiEntero = 0.8
	// partesConTexto: con menos, lo escrito dentro es un rótulo con su adorno.
	partesConTexto = 5
	// llenaSuCaja: un trazado con curvas que la llena es un recuadro de esquinas redondas.
	llenaSuCaja = 0.9
)

// dibujoDePagina es uno mientras se junta.
type dibujoDePagina struct {
	caja, curvas [4]float64
	partes       []int // de los objetos de la página
	renglones    []*renglonDeTexto
	conEjes      bool
}

// dibujos los junta y dice qué renglones no son de ninguno.
func (l *lecturaDePagina) dibujos(objetos []ObjetoDePagina, tablas []*piezaDePagina, rs []*renglonDeTexto) (figuras []*piezaDePagina, quedan []*renglonDeTexto) {
	usados := map[*renglonDeTexto]bool{}
	for _, x := range l.losQueValen(objetos, tablas, rs) {
		slices.Sort(x.partes)
		z := &piezaDePagina{tipo: etFigura, caja: x.caja, orden: maxOperadoresDeTexto + x.partes[0], bloque: -1, conEjes: x.conEjes, huella: huellaDeFigura(objetos, x.partes, x.renglones), renglones: x.renglones}
		for _, i := range x.partes {
			z.ops = append(z.ops, objetos[i].ID)
		}
		for _, r := range x.renglones {
			usados[r] = true
			for _, t := range slices.Concat(r.repintados, r.ops) {
				z.ops = append(z.ops, t.id())
			}
		}
		slices.SortFunc(z.ops, compararCaminos)
		z.ops = slices.Compact(z.ops)
		figuras = append(figuras, z)
	}
	return figuras, slices.DeleteFunc(slices.Clone(rs), func(r *renglonDeTexto) bool { return usados[r] })
}

// huellaDeFigura es la misma en dos páginas si tienen lo mismo en el mismo sitio.
func huellaDeFigura(objetos []ObjetoDePagina, partes []int, rs []*renglonDeTexto) uint64 {
	h := fnv.New64a()
	for _, i := range partes {
		o := objetos[i]
		_, _ = fmt.Fprintf(h, "%s %.1f %s %s %.1f %d %x;", o.Tipo, o.Rect, o.Relleno, o.Trazo, o.Grosor, o.objeto, o.huella)
	}
	for _, r := range rs {
		_, _ = io.WriteString(h, textoDeLetras(r.letras)+"\n")
	}
	return h.Sum64()
}

// graficos son las cajas de los que tienen ejes: el recuadro que lleva uno dentro no es la
// celda de una tabla.
func (l *lecturaDePagina) graficos(objetos []ObjetoDePagina, rs []*renglonDeTexto) (cajas [][4]float64) {
	for _, x := range l.losQueValen(objetos, nil, rs) {
		if x.conEjes {
			cajas = append(cajas, x.caja)
		}
	}
	return cajas
}

func (l *lecturaDePagina) losQueValen(objetos []ObjetoDePagina, tablas []*piezaDePagina, rs []*renglonDeTexto) []*dibujoDePagina {
	if !slices.ContainsFunc(objetos, func(o ObjetoDePagina) bool { return o.dibuja }) {
		return nil
	}
	j := &juntaDeDibujos{l: l, rs: rs, corriente: emCorriente(rs)}
	for _, b := range enBloques(rs) {
		for _, p := range l.parrafos(b, 0) {
			if utf8.RuneCountInString(p.texto) >= letrasDeProsa {
				j.prosa = append(j.prosa, p.caja)
			}
		}
	}
	var rectas []int
	for i, o := range objetos {
		c := cajaComun(l.cajaEnSusEjes(o.Rect), l.ancho)
		j.cajas = append(j.cajas, c)
		switch {
		case l.casiTodaLaHoja(c), j.tieneProsa(c), slices.ContainsFunc(tablas, func(t *piezaDePagina) bool { return centradaEn(t.caja, c) }):
		case o.dibuja:
			j.dibujos = append(j.dibujos, &dibujoDePagina{caja: c, curvas: c, partes: []int{i}})
		default:
			rectas = append(rectas, i)
		}
	}
	j.juntar()
	j.rectas = j.conRectas(rectas)
	return slices.DeleteFunc(j.dibujos, func(x *dibujoDePagina) bool { return !j.vale(x) })
}

type juntaDeDibujos struct {
	l       *lecturaDePagina
	rs      []*renglonDeTexto
	prosa   [][4]float64
	cajas   [][4]float64
	dibujos []*dibujoDePagina
	rectas  []int // las que no son de ninguno
	// corriente es el tamaño de la letra en que va más texto de la página.
	corriente float64
}

func (l *lecturaDePagina) casiTodaLaHoja(c [4]float64) bool {
	return superficie(c) >= casiTodaLaHoja*superficie(l.ancho)
}

func (j *juntaDeDibujos) tieneProsa(c [4]float64) bool {
	return slices.ContainsFunc(j.prosa, func(p [4]float64) bool { return centradaEn(c, p) })
}

func seTocan(a, b [4]float64, cerca float64) bool {
	return a[0] <= b[2]+cerca && b[0] <= a[2]+cerca && a[1] <= b[3]+cerca && b[1] <= a[3]+cerca
}

// juntar hace uno de los que se tocan.
func (j *juntaDeDibujos) juntar() {
	for otra := true; otra; {
		otra = false
		slices.SortFunc(j.dibujos, func(a, b *dibujoDePagina) int { return cmpDescendente(b.caja[0], a.caja[0]) })
		var out []*dibujoDePagina
		for _, x := range j.dibujos {
			i := slices.IndexFunc(out, func(y *dibujoDePagina) bool { return seTocan(x.caja, y.caja, cercaDeDibujo) })
			if i < 0 {
				out = append(out, x)
				continue
			}
			otra = true
			out[i].caja, out[i].curvas = cajaQueJunta(out[i].caja, x.caja), cajaQueJunta(out[i].curvas, x.curvas)
			out[i].partes = append(out[i].partes, x.partes...)
		}
		j.dibujos = out
	}
}

// conRectas les suma las rectas y los recuadros que los tocan y las imágenes, si no los
// llevan mucho más allá.
func (j *juntaDeDibujos) conRectas(rectas []int) (quedan []int) {
	for otra := true; otra; {
		otra = false
		for _, x := range j.dibujos {
			w, h := creceConRectas*(x.curvas[2]-x.curvas[0])+margenConRectas, creceConRectas*(x.curvas[3]-x.curvas[1])+margenConRectas
			rectas = slices.DeleteFunc(rectas, func(i int) bool {
				c := cajaQueJunta(x.caja, j.cajas[i])
				if !seTocan(x.caja, j.cajas[i], cercaDeDibujo) || c[2]-c[0] > w || c[3]-c[1] > h || j.llevaTexto(x, j.cajas[i]) {
					return false
				}
				x.caja, x.partes, otra = c, append(x.partes, i), true
				return true
			})
		}
		j.juntar()
	}
	return rectas
}

// llevaTexto dice si ese recuadro tiene dentro el dibujo y además un título o un párrafo: es el
// de una diapositiva o un apartado, no parte del dibujo.
func (j *juntaDeDibujos) llevaTexto(x *dibujoDePagina, recuadro [4]float64) bool {
	if !casiDentro(recuadro, x.curvas) {
		return false
	}
	_, suyas := j.dentroDe(x.caja)
	rs, corridas := j.dentroDe(recuadro)
	return corridas-suyas >= letrasDeProsa/2 || slices.ContainsFunc(rs, func(r *renglonDeTexto) bool {
		return r.em > j.corriente && !casiDentro(x.caja, j.l.enSusEjes(r.esquinas()))
	})
}

// vale dice si es una figura, con lo que tiene escrito: no lo es un adorno pequeño ni el fondo
// de un texto.
func (j *juntaDeDibujos) vale(x *dibujoDePagina) bool {
	w, h := x.caja[2]-x.caja[0], x.caja[3]-x.caja[1]
	if min(w, h) < ladoMinimoDeFigura || max(w, h) < ladoDeDibujo || j.l.casiTodaLaHoja(x.caja) || j.tieneProsa(x.caja) {
		return false
	}
	rs, corridas := j.dentroDe(x.caja)
	x.renglones = rs
	if corridas >= letrasDeProsa || len(x.renglones) > 0 && len(x.partes) < partesConTexto {
		return false
	}
	j.etiquetas(x)
	if x.conEjes {
		j.marco(x)
	}
	return true
}

// dentroDe son los renglones de esa caja, y cuántas letras hay en los de texto corrido.
func (j *juntaDeDibujos) dentroDe(caja [4]float64) (rs []*renglonDeTexto, corridas int) {
	for _, r := range j.rs {
		c := j.l.enSusEjes(r.esquinas())
		if !casiDentro(caja, c) {
			continue
		}
		rs = append(rs, r)
		if t := textoDeLetras(r.letras); len(strings.Fields(t)) >= palabrasDeProsa {
			corridas += utf8.RuneCountInString(t)
		}
	}
	return rs, corridas
}

func casiDentro(fuera, dentro [4]float64) bool {
	c := cajaComun(fuera, dentro)
	return !cajaVacia(c) && superficie(c) >= casiEntero*superficie(dentro)
}

// superficie es la de una caja; la que comparten dos que no se tocan es 0.
func superficie(c [4]float64) float64 { return max(0, c[2]-c[0]) * max(0, c[3]-c[1]) }

func casi(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func casiCaja(a, b [4]float64, tol float64) bool {
	for i := range a {
		if !casi(a[i], b[i], tol) {
			return false
		}
	}
	return true
}

// marco le suma el recuadro que lo lleva, con todo lo que hay en él.
func (j *juntaDeDibujos) marco(x *dibujoDePagina) {
	for _, i := range j.rectas {
		c := j.cajas[i]
		if !casiDentro(c, x.caja) || superficie(c) > marcoDeUnGrafico*superficie(x.caja) || j.l.casiTodaLaHoja(c) {
			continue
		}
		rs, corridas := j.dentroDe(c)
		if corridas >= letrasDeProsa/2 {
			continue
		}
		x.caja = cajaQueJunta(x.caja, c)
		for _, r := range rs {
			if !slices.Contains(x.renglones, r) {
				x.renglones = append(x.renglones, r)
			}
		}
	}
	for _, i := range j.rectas {
		if casiDentro(x.caja, j.cajas[i]) {
			x.partes = append(x.partes, i)
		}
	}
}

// etiquetas le suma lo que hay escrito al lado: las cifras de un eje, que son una serie de
// textos cortos en fila o en columna, y entonces también su nombre.
func (j *juntaDeDibujos) etiquetas(x *dibujoDePagina) {
	var cortas, largas, dentro []*renglonDeTexto
	for _, r := range j.rs {
		t := strings.TrimSpace(textoDeLetras(r.letras))
		switch n := utf8.RuneCountInString(t); {
		case r.em > j.corriente:
		case slices.Contains(x.renglones, r):
			if n <= letrasDeCifra {
				dentro = append(dentro, r)
			}
		case n <= letrasDeCifra:
			cortas = append(cortas, r)
		case n <= letrasDeEtiqueta && len(strings.Fields(t)) <= palabrasDeEtiqueta:
			largas = append(largas, r)
		}
	}
	// El recuadro que lleva el dibujo puede tener ya las cifras dentro.
	for lado := range 4 {
		en := func(r *renglonDeTexto) (float64, bool) { return j.aEseLado(r, lado), true }
		x.conEjes = x.conEjes || j.esEje(enSerie(dentro, en), lado)
	}
	for lado := range 4 {
		if serie := j.serie(x.caja, cortas, lado); j.esEje(serie, lado) {
			j.sumar(x, serie)
			x.conEjes = true
		}
	}
	if !x.conEjes {
		if len(x.partes) >= partesConTexto {
			// En un diagrama o figura geométrica de varios trazos sin ejes numéricos,
			// los rótulos cortos pegados a alguno de sus trazos son de la figura y no
			// párrafos sueltos (pero nunca un pie de figura).
			rotulos := slices.DeleteFunc(slices.Clone(cortas), func(r *renglonDeTexto) bool {
				if slices.Contains(x.renglones, r) || len(strings.Fields(textoDeLetras(r.letras))) > 3 {
					return true
				}
				if rePieDeFigura.MatchString(strings.TrimSpace(textoDeLetras(r.letras))) {
					return true
				}
				c := j.l.enSusEjes(r.esquinas())
				return !slices.ContainsFunc(x.partes, func(p int) bool {
					return seTocan(j.cajas[p], c, 0.75*r.em)
				})
			})
			j.sumar(x, rotulos)
		}
		return
	}
	nombres := slices.DeleteFunc(slices.Concat(cortas, largas), func(r *renglonDeTexto) bool {
		return slices.Contains(x.renglones, r) || !j.enfrente(x.caja, r)
	})
	j.sumar(x, nombres)
}

func (j *juntaDeDibujos) sumar(x *dibujoDePagina, rs []*renglonDeTexto) {
	x.renglones = append(x.renglones, rs...)
	for _, r := range rs {
		x.caja = cajaQueJunta(x.caja, j.l.enSusEjes(r.esquinas()))
	}
}

// enfrente dice si el renglón está pegado a uno de los lados de la caja, y no en una esquina.
func (j *juntaDeDibujos) enfrente(caja [4]float64, r *renglonDeTexto) bool {
	c := j.l.enSusEjes(r.esquinas())
	x, y := (c[0]+c[2])/2, (c[1]+c[3])/2
	return seTocan(caja, c, emHastaEtiqueta*r.em) && (x > caja[0] && x < caja[2] || y > caja[1] && y < caja[3])
}

// aEseLado es dónde acaba el renglón por el lado que da al dibujo: a la izquierda de él, a su
// derecha, debajo o encima.
func (j *juntaDeDibujos) aEseLado(r *renglonDeTexto, lado int) float64 {
	c := j.l.enSusEjes(r.esquinas())
	switch lado {
	case 0:
		return c[2]
	case 1:
		return c[0]
	}
	return c[1] + emBajoLaBase*r.em
}

// serie son los textos cortos que hay a ese lado de la caja, a la misma distancia de ella.
func (j *juntaDeDibujos) serie(caja [4]float64, rs []*renglonDeTexto, lado int) []*renglonDeTexto {
	return enSerie(rs, func(r *renglonDeTexto) (float64, bool) {
		c := j.l.enSusEjes(r.esquinas())
		fuera := [4]bool{c[2] <= caja[0]+r.em, c[0] >= caja[2]-r.em, c[3] <= caja[1]+r.em, c[1] >= caja[3]-r.em}
		return j.aEseLado(r, lado), fuera[lado] && j.enfrente(caja, r)
	})
}

// enSerie son los más que hay a la misma altura, de los que tienen una.
func enSerie(rs []*renglonDeTexto, en func(r *renglonDeTexto) (float64, bool)) (mejor []*renglonDeTexto) {
	for _, r := range rs {
		aqui, ok := en(r)
		if !ok {
			continue
		}
		var suya []*renglonDeTexto
		for _, s := range rs {
			if v, ok := en(s); ok && math.Abs(v-aqui) <= 0.3*r.em {
				suya = append(suya, s)
			}
		}
		if len(suya) > len(mejor) {
			mejor = suya
		}
	}
	return mejor
}

// esEje dice si son como las marcas de un eje: tres distintas seguidas a la misma distancia.
func (j *juntaDeDibujos) esEje(rs []*renglonDeTexto, lado int) bool {
	donde := func(r *renglonDeTexto) float64 {
		c := j.l.enSusEjes(r.esquinas())
		if lado < 2 {
			return (c[1] + c[3]) / 2
		}
		return (c[0] + c[2]) / 2
	}
	rs = slices.SortedFunc(slices.Values(rs), func(a, b *renglonDeTexto) int { return cmp.Compare(donde(a), donde(b)) })
	for i := cifrasDeUnEje - 1; i < len(rs); i++ {
		a, b := donde(rs[i])-donde(rs[i-1]), donde(rs[i-1])-donde(rs[i-2])
		uno, dos, tres := textoDeLetras(rs[i-2].letras), textoDeLetras(rs[i-1].letras), textoDeLetras(rs[i].letras)
		if min(a, b) >= igualDeSeparadas*max(a, b) && uno != dos && dos != tres && uno != tres {
			return true
		}
	}
	return false
}

// emCorriente es el tamaño en que va más texto de la página.
func emCorriente(rs []*renglonDeTexto) float64 {
	cuantas := map[float64]int{}
	mejor := 0.0
	for _, r := range rs {
		em := math.Round(r.em*10) / 10
		cuantas[em] += len(r.letras)
		if cuantas[em] > cuantas[mejor] || cuantas[em] == cuantas[mejor] && em > mejor {
			mejor = em
		}
	}
	return mejor + 0.05
}
