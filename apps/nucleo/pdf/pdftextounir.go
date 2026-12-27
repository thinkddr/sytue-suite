// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// Unir, partir y enlazar los bloques de texto de una página.
//
// A qué bloque va cada renglón se deduce de cómo están puestos, y quien edita puede decidir otra
// cosa. Lo que decide se apunta en la marca de cada renglón (marcaDeRenglon) y manda sobre lo
// deducido: Bloque y Renglon dicen cuál es de cuál.
//
// Los bloques enlazados forman una cadena —Cadena y Lugar— y son un solo texto: lo que no cabe
// en uno sigue en el siguiente, y el último crece lo que haga falta. Caja guarda el hueco de cada
// uno, que con menos texto no se sabría.

// Lo que se hace con los bloques enteros, además de hacerTrazar.
const (
	hacerUnir    = "unir"
	hacerPartir  = "partir"
	hacerEnlazar = "enlazar"
	hacerSoltar  = "soltar"
)

var (
	errVariosTextos  = inputError("Choose at least two texts of the page.")
	errTextosAparte  = &OperationFailure{Status: 422, Code: "pdf_texts_apart", Message: "Those texts are in different parts of the page and cannot go together."}
	errNadaQuePartir = &OperationFailure{Status: 422, Code: "pdf_text_not_split", Message: "There is nothing to split there."}
	errSinEnlace     = inputError("That text is not linked to another.")
)

// --- Leer lo apuntado -------------------------------------------------------------

// claveDeBloque es la de un bloque o una cadena apuntados: su número solo vale en su nivel, que
// puede pintarse varias veces.
type claveDeBloque struct {
	nivel *nivelDeContenido
	n     int64
}

func (x *textoMostrado) clave() claveDeBloque {
	if x.bloque == 0 {
		return claveDeBloque{}
	}
	return claveDeBloque{x.nivel, x.bloque}
}

const maxApuntado = 1 << 30

func enteroApuntado(o pdfObj) int64 {
	if n, ok := comoEntero(o); ok && n > 0 && n < maxApuntado {
		return n
	}
	return 0
}

func bloqueApuntado(props pdfDict) (bloque, renglon int64) {
	return enteroApuntado(props["Bloque"]), enteroApuntado(props["Renglon"])
}

// conLosApuntados junta los renglones que dicen las marcas, y los demás como se ven. Cada uno va
// donde se pinta.
func conLosApuntados(ts []*textoMostrado) []*renglonDeTexto {
	type clave struct {
		claveDeBloque
		renglon int64
	}
	grupos := map[clave][]*textoMostrado{}
	var claves []clave
	var sueltos []*textoMostrado
	for _, x := range ts {
		k := clave{x.clave(), x.renglon}
		if k.n == 0 {
			sueltos = append(sueltos, x)
			continue
		}
		if grupos[k] == nil {
			claves = append(claves, k)
		}
		grupos[k] = append(grupos[k], x)
	}
	out := renglonesQueSeVen(sueltos)
	for _, k := range claves {
		rs := renglonesQueSeVen(grupos[k])
		slices.SortStableFunc(rs, func(p, q *renglonDeTexto) int { return cmp.Compare(p.a, q.a) })
		var r *renglonDeTexto
		for _, q := range rs {
			if r != nil && mismoRumbo(r.ops[0], q.ops[0]) {
				r.juntar(q)
				continue
			}
			r = q
			i := slices.IndexFunc(out, func(s *renglonDeTexto) bool { return s.ops[0].orden > r.ops[0].orden })
			if i < 0 {
				i = len(out)
			}
			out = slices.Insert(out, i, r)
		}
	}
	return out
}

// juntar pone detrás de un renglón acabado otro que va con él, esté donde esté.
func (r *renglonDeTexto) juntar(q *renglonDeTexto) {
	r.letras = slices.Clone(r.letras)
	ult := &r.letras[len(r.letras)-1]
	if hueco := q.a - r.hasta; hueco > emEspacioFragmento*ult.estilo.emDeAncho() && hayEspacioEntre(ult.texto, q.letras[0].texto) {
		r.letras = append(r.letras, letraPuesta{texto: " ", clase: letraHueco, ancho: hueco, base: ult.base, estilo: ult.estilo})
	} else {
		ult.tras += hueco
	}
	for _, l := range q.letras {
		l.base += q.b - r.b
		r.letras = append(r.letras, l)
	}
	r.ops, r.repintados, r.signos = slices.Concat(r.ops, q.ops), slices.Concat(r.repintados, q.repintados), slices.Concat(r.signos, q.signos)
	r.hasta, r.sigue = q.hasta, q.sigue
	r.dominante = estiloDominante(r.letras)
	r.em = r.dominante.em()
}

// cadenaDeBloques son los bloques enlazados, en su orden. Siempre son más de uno.
type cadenaDeBloques struct {
	n       int64
	global  bool // enlaza bloques de páginas distintas
	bloques []*bloqueDeTexto
}

// enCadenas junta los enlazados de una página (los locales; los globales se arman entre páginas).
func enCadenas(bs []*bloqueDeTexto) {
	juntarCadenas(bs, false)
}

// enCadenasGlobales junta los enlazados marcados como /Global entre varias páginas.
func enCadenasGlobales(bs []*bloqueDeTexto) {
	juntarCadenas(bs, true)
}

func juntarCadenas(bs []*bloqueDeTexto, soloGlobales bool) {
	cadenas := map[claveDeBloque]*cadenaDeBloques{}
	lugar := func(b *bloqueDeTexto) int64 {
		_, props := b.renglones[0].apuntado()
		return enteroApuntado(props["Lugar"])
	}
	for _, b := range bs {
		if b.bloque == 0 {
			continue
		}
		_, props := b.renglones[0].apuntado()
		esGlobal, _ := props["Global"].(bool)
		if esGlobal != soloGlobales {
			continue
		}
		n := enteroApuntado(props["Cadena"])
		if n == 0 {
			continue
		}
		k := claveDeBloque{b.primero().nivel, n}
		if soloGlobales {
			k = claveDeBloque{nil, n}
		}
		c := cadenas[k]
		if c == nil {
			c = &cadenaDeBloques{n: k.n, global: soloGlobales}
			cadenas[k] = c
		}
		if len(c.bloques) == 0 || mismoRumbo(c.bloques[0].primero(), b.primero()) {
			c.bloques = append(c.bloques, b)
		}
	}
	for _, c := range cadenas {
		if len(c.bloques) < 2 {
			continue
		}
		slices.SortStableFunc(c.bloques, func(p, q *bloqueDeTexto) int { return cmp.Compare(lugar(p), lugar(q)) })
		for i, b := range c.bloques {
			b.enlace = c
			if i+1 < len(c.bloques) {
				b.ultimo().sigue = comoSigueEnOtro(b.ultimo())
			}
		}
	}
}

// comoSigueEnOtro es cómo sigue el último renglón de un bloque en el siguiente de su cadena.
func comoSigueEnOtro(r *renglonDeTexto) salto {
	_, props := r.apuntado()
	n, _ := comoEntero(props["Sigue"])
	guion, _ := utf8.DecodeRuneInString(r.letras[len(r.letras)-1].texto)
	switch s := salto(n); {
	case s == saltoGuion && strings.ContainsRune("-\u2010\u00ad", guion):
		return saltoGuion
	case s == saltoGuion, s == saltoSuave:
		return saltoSuave
	}
	return saltoDuro
}

// cajaDeTexto es el hueco de un bloque enlazado: dónde empieza su columna y lo que mide, su
// primera línea base, lo que baja hasta la última que le cabe y lo que hay de una a otra.
type cajaDeTexto struct {
	izquierda, ancho, base, fondo, entre float64
}

// caja es la apuntada o, si no la tiene, lo que ocupa su texto.
func (b *bloqueDeTexto) caja() cajaDeTexto {
	r := b.renglones[0]
	ocupa := r.b - b.ultimo().b
	_, props := r.apuntado()
	if v, _ := b.primero().nivel.d.resolver(props["Caja"]).(pdfArray); len(v) == 4 {
		n := [4]float64{}
		for i := range n {
			n[i] = comoReal(v[i]) * r.em
		}
		if acotados(1e6, n[:]...) && n[1] > 0 && n[2] >= 0 && n[3] > 0 {
			return cajaDeTexto{izquierda: r.a + n[0], ancho: n[1], base: r.b, fondo: max(n[2], ocupa), entre: n[3]}
		}
	}
	return cajaDeTexto{izquierda: b.izquierda, ancho: b.derecha - b.izquierda, base: r.b, fondo: ocupa, entre: b.interlineado}
}

// --- Apuntarlo --------------------------------------------------------------------

// sinSalto: no se dice cómo sigue.
const sinSalto = -1

// apunteDeRenglon es lo que dice la marca de uno. La caja va en em de su letra y desde donde
// empieza: así vale aunque el renglón se mueva o crezca.
type apunteDeRenglon struct {
	alinear                        string
	viene, sigue                   int // un salto, o sinSalto
	bloque, renglon, cadena, lugar int64
	global                         bool // cadena entre páginas
	caja                           []float64
	ancho                          float64 // ancho de la columna, si los renglones no llegan a él
	cuerpo                         float64 // relación cuerpo del bloque / cuerpo del renglón si va entero subido o bajado
	espaciado                      espaciadoDeBloque
	em                             float64 // la letra del renglón; cero, no se dice el espaciado
}

func (a apunteDeRenglon) marca() string {
	props := pdfDict{"Alinear": pdfName(a.alinear)}
	if a.viene != sinSalto {
		props["Viene"] = int64(a.viene)
	}
	if a.sigue != sinSalto {
		props["Sigue"] = int64(a.sigue)
	}
	if a.bloque != 0 {
		props["Bloque"], props["Renglon"] = a.bloque, a.renglon
	}
	exacto := func(v float64) float64 { return math.Round(v*1e6) / 1e6 }
	if e := a.espaciado; a.em != 0 {
		if e.entre != 0 {
			props["Entre"], props["Parrafos"] = exacto(e.entre/a.em), exacto(e.parrafos/a.em)
		}
		if e.apuntadas {
			props["Palabras"] = exacto(e.palabras / a.em)
		}
		if a.ancho > 0 && a.cadena == 0 {
			props["Ancho"] = exacto(a.ancho / a.em)
		}
	}
	if a.cuerpo > 1 && a.cuerpo < 10 {
		props["Cuerpo"] = exacto(a.cuerpo)
	}
	if a.cadena != 0 {
		caja := make(pdfArray, len(a.caja))
		for i, v := range a.caja {
			caja[i] = exacto(v)
		}
		props["Cadena"], props["Lugar"], props["Caja"] = a.cadena, a.lugar, caja
		if a.global {
			props["Global"] = true
		}
	}
	return marcaEnLinea(marcaDeRenglon, props)
}

// apuntada es la caja como la dice un renglón que empieza ahí, con esa letra.
func (k cajaDeTexto) apuntada(a, em float64) []float64 {
	return []float64{(k.izquierda - a) / em, k.ancho / em, k.fondo / em, k.entre / em}
}

// filaDeBloque es un renglón de los que se apuntan juntos: uno de la página, o varios que estaban
// al lado, llevados a otro sitio si hace falta; o un trozo de otro que se parte.
type filaDeBloque struct {
	suyos  []*renglonDeTexto
	trozo  *renglonNuevo
	da, db float64
	sigue  salto
}

func (f filaDeBloque) empieza() (a, em float64) {
	if f.trozo != nil {
		return f.trozo.a, estiloDominante(f.trozo.letras).em()
	}
	r := f.suyos[0]
	for _, q := range f.suyos[1:] {
		junto := *r
		junto.juntar(q)
		r = &junto
	}
	return r.a + f.da, r.em
}

func filasSueltas(rs []*renglonDeTexto) []filaDeBloque {
	out := make([]filaDeBloque, len(rs))
	for i, r := range rs {
		out[i] = filaDeBloque{suyos: []*renglonDeTexto{r}, sigue: r.sigue}
	}
	return out
}

// apuntarFilas escribe en la marca de cada una que son los renglones de ese bloque.
func (w *escritorDeTexto) apuntarFilas(filas []filaDeBloque, a apunteDeRenglon, caja cajaDeTexto) {
	a.viene = sinSalto
	for i, f := range filas {
		a.renglon, a.sigue = int64(i), int(f.sigue)
		if i+1 == len(filas) && a.cadena == 0 {
			a.sigue = sinSalto
		}
		if a.cadena != 0 || a.espaciado != (espaciadoDeBloque{}) {
			empieza, em := f.empieza()
			a.caja, a.em = caja.apuntada(empieza, em), em
		}
		marca := a.marca()
		if f.trozo != nil {
			w.escribirTrozo(f, marca)
		}
		for _, r := range f.suyos {
			if f.trozo == nil {
				w.marcar(r, marca, f.da, f.db)
			}
		}
		a.viene = int(f.sigue)
	}
}

// escribirTrozo pinta parte de un renglón donde estaba.
func (w *escritorDeTexto) escribirTrozo(f filaDeBloque, marca string) {
	x := f.suyos[0].ops[0]
	s := w.ranura(x)
	s.pluma.empezar(x)
	s.pluma.marcado(marca, *f.trozo, x.cx, x.sy, 0, 0)
	w.trazarRayas(x, *f.trozo, identidad)
	for _, l := range f.trozo.letras {
		abajo, arriba := l.estilo.alto()
		s.abarcar(f.trozo.a, f.trozo.b+l.base+abajo)
		s.abarcar(f.trozo.hasta, f.trozo.b+l.base+arriba)
	}
}

// marcar pone esa marca en el renglón, y lo lleva a otro sitio si hace falta. La que ya tenía
// cambia; sin ella, cada uno de sus operadores lleva la suya.
func (w *escritorDeTexto) marcar(r *renglonDeTexto, marca string, da, db float64) {
	dx, dy := aLaPagina(r.ops[0].cx, r.ops[0].sy, da, db)
	mover := matriz{1, 0, 0, 1, dx, dy}
	quieto := math.Hypot(dx, dy) < 1e-6
	if !quieto {
		w.llevarRayas(r, mover, nil)
	}
	for _, x := range r.todosOps() {
		if k, _ := x.apuntado(); k >= 0 && w.soloSuya(x, k, r) {
			if w.junto(x, k).marca = marca; !quieto {
				w.operadorTal(x, mover, &cambioDeEstilo{}, "")
			}
			continue
		}
		if quieto && x.entero == x {
			w.ranura(x).marca = marca
			continue
		}
		w.operadorTal(x, mover, &cambioDeEstilo{}, marca)
	}
}

// marcaDe es una marca de un nivel, por el operador que la abre.
type marcaDe struct {
	nivel *nivelDeContenido
	k     int
}

// soloSuya dice si la marca que abre k no envuelve nada de otro renglón.
func (w *escritorDeTexto) soloSuya(x *textoMostrado, k int, r *renglonDeTexto) bool {
	if w.marcas == nil {
		w.marcas = map[marcaDe][]*renglonDeTexto{}
		for _, pag := range w.paginas {
			for _, b := range pag.todos {
				for _, q := range b.renglones {
					for _, y := range q.todosOps() {
						if j, _ := y.apuntado(); j >= 0 {
							m := marcaDe{y.nivel, j}
							if !slices.Contains(w.marcas[m], q) {
								w.marcas[m] = append(w.marcas[m], q)
							}
						}
					}
				}
			}
		}
	}
	de := w.marcas[marcaDe{x.nivel, k}]
	return len(de) == 1 && de[0] == r
}

// numeroNuevo da el de un bloque o una cadena que no lo tenía.
func (w *escritorDeTexto) numeroNuevo() int64 {
	w.numero++
	return w.numero
}

// numerosPuestos es el mayor de los que ya hay en las marcas de la página.
func numerosPuestos(ts []*textoMostrado) int64 {
	mayor := int64(0)
	for _, x := range ts {
		if x.bloque != 0 {
			_, props := x.apuntado()
			mayor = max(mayor, x.bloque, enteroApuntado(props["Cadena"]))
		}
	}
	return mayor
}

// --- Hacerlo ----------------------------------------------------------------------

func (w *escritorDeTexto) hacer(bs []*bloqueDeTexto, c CambioDeTextoPuesto) error {
	switch c.Hacer {
	case hacerUnir:
		return w.unir(bs)
	case hacerPartir:
		return w.partir(bs[0], c.En)
	case hacerEnlazar:
		return w.enlazar(bs)
	case hacerSoltar:
		return w.soltar(bs)
	}
	hechas := map[*cadenaDeBloques]bool{}
	for _, b := range bs {
		if b.enlace == nil || c.Quitar || !c.recompone() && c.Tamano == 0 {
			if err := w.bloque(b, c); err != nil {
				return err
			}
			continue
		}
		if hechas[b.enlace] {
			continue
		}
		hechas[b.enlace] = true
		if err := w.cadena(b.enlace, bs, c); err != nil {
			return err
		}
	}
	return nil
}

// vanJuntos dice si esos bloques pueden ir juntos: son más de uno, y del mismo contenido, que es
// de donde salen sus fuentes.
func vanJuntos(bs []*bloqueDeTexto) error {
	if len(bs) < 2 {
		return errVariosTextos
	}
	x := bs[0].primero()
	if slices.ContainsFunc(bs, func(b *bloqueDeTexto) bool { return b.primero().nivel != x.nivel || !mismoRumbo(b.primero(), x) }) {
		return errTextosAparte
	}
	return nil
}

// vanEnlazados dice si esos bloques pueden enlazarse: en la misma página exigen el mismo nivel, y
// entre páginas distintas solo requieren el mismo rumbo.
func vanEnlazados(bs []*bloqueDeTexto) error {
	if len(bs) < 2 {
		return errVariosTextos
	}
	x := bs[0].primero()
	porPagina := map[int]*nivelDeContenido{bs[0].pagina: x.nivel}
	for _, b := range bs[1:] {
		if !mismoRumbo(b.primero(), x) {
			return errTextosAparte
		}
		if prev, ok := porPagina[b.pagina]; ok && prev != b.primero().nivel {
			return errTextosAparte
		}
		porPagina[b.pagina] = b.primero().nivel
	}
	return nil
}

func unaVez(bs []*bloqueDeTexto) []*bloqueDeTexto {
	var out []*bloqueDeTexto
	for _, b := range bs {
		if !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	return out
}

// comoSeLeen los pone de arriba abajo, y los que están a la misma altura, de izquierda a derecha.
// Los de una misma cadena ya tienen su orden.
func comoSeLeen(bs []*bloqueDeTexto) []*bloqueDeTexto {
	bs = slices.Clone(bs)
	if e := bs[0].enlace; e != nil && !slices.ContainsFunc(bs, func(b *bloqueDeTexto) bool { return b.enlace != e }) {
		slices.SortFunc(bs, func(p, q *bloqueDeTexto) int {
			return cmp.Compare(slices.Index(e.bloques, p), slices.Index(e.bloques, q))
		})
		return bs
	}
	slices.SortStableFunc(bs, func(p, q *bloqueDeTexto) int {
		margen := 0.3 * min(p.em, q.em)
		if p.ultimo().b < q.renglones[0].b+margen && q.ultimo().b < p.renglones[0].b+margen {
			return cmp.Compare(p.izquierda, q.izquierda)
		}
		return cmp.Compare(q.renglones[0].b, p.renglones[0].b)
	})
	return bs
}

// comoSeJuntan dice cómo sigue un bloque en otro que se le une o se le enlaza, si el texto
// puede llegar hasta ahí.
func comoSeJuntan(p, s *renglonDeTexto, derecha float64) salto {
	antes, despues := textoDeLetras(p.letras), textoDeLetras(s.letras)
	switch {
	case acabaEnGuion(antes, despues):
		return saltoGuion
	case acabaFrase(antes, despues), trasElPunto(s) > 0, cabeDetras(p, s, derecha):
		return saltoDuro
	}
	return saltoSuave
}

// unir hace un solo bloque de varios. Los que ya están uno debajo del otro, o en el mismo
// renglón, se quedan donde están; los de al lado van debajo del primero.
func (w *escritorDeTexto) unir(bs []*bloqueDeTexto) error {
	bs = unaVez(bs)
	if err := vanJuntos(bs); err != nil {
		return err
	}
	bs = comoSeLeen(bs)
	u := &bloquesUnidos{alinear: bs[0].alinear}
	for _, b := range bs {
		u.anadir(b)
	}
	a := apunteDeRenglon{alinear: u.alineacion()}
	caja := cajaDeTexto{izquierda: u.izquierda, ancho: u.derecha - u.izquierda, base: u.renglones[0].b, entre: bs[0].interlineado}
	caja.fondo = caja.base - u.ultimo().b
	for _, b := range bs {
		if a.bloque == 0 {
			a.bloque = b.bloque
		}
		if b.enlace != nil && a.cadena == 0 {
			quedan := slices.DeleteFunc(slices.Clone(b.enlace.bloques), func(q *bloqueDeTexto) bool { return slices.Contains(bs, q) })
			if len(quedan) > 0 {
				a.cadena, a.lugar, a.global = b.enlace.n, int64(slices.Index(b.enlace.bloques, b)+1), b.enlace.global
				u.filas[len(u.filas)-1].sigue = b.ultimo().sigue
			}
		}
	}
	if a.bloque == 0 {
		a.bloque = w.numeroNuevo()
	}
	w.apuntarFilas(u.filas, a, caja)
	return nil
}

// bloquesUnidos es lo que va saliendo de juntar varios bloques.
type bloquesUnidos struct {
	bloqueDeTexto // con los renglones donde van a quedar
	filas         []filaDeBloque
	alinear       string
	mas           int // los renglones del que dice la alineación
}

func (u *bloquesUnidos) anadir(b *bloqueDeTexto) {
	rs := b.renglones
	da, db := 0.0, 0.0
	if len(u.renglones) == 0 {
		u.izquierda, u.derecha, u.interlineado = b.izquierda, b.derecha, b.interlineado
	} else {
		ult, r := u.ultimo(), rs[0]
		em := min(ult.em, r.em)
		aLaVez := b.izquierda < u.derecha && b.derecha > u.izquierda
		switch f := &u.filas[len(u.filas)-1]; {
		case math.Abs(r.b-ult.b) <= emLetraSubida*em && r.a >= ult.hasta-0.2*em:
			junto := *ult
			junto.juntar(r)
			u.renglones[len(u.renglones)-1] = &junto
			f.suyos, f.sigue = append(f.suyos, r), r.sigue
			rs = rs[1:]
		default:
			if !aLaVez || r.b > ult.b-0.5*em {
				da, db = u.izquierda-b.izquierda, ult.b-max(u.interlineado, b.interlineado)-r.b
			}
			derecha := max(u.derecha, b.derecha+da)
			if f.sigue = comoSeJuntan(ult, r, derecha); f.sigue == saltoSuave && derecha-min(u.izquierda, b.izquierda+da) < emParrafoEstrecho*em {
				f.sigue = saltoDuro
			}
		}
		u.izquierda, u.derecha = min(u.izquierda, b.izquierda+da), max(u.derecha, b.derecha+da)
	}
	for i, f := range filasSueltas(rs) {
		r := *rs[i]
		r.a, r.hasta, r.b = r.a+da, r.hasta+da, r.b+db
		f.da, f.db = da, db
		u.renglones, u.filas = append(u.renglones, &r), append(u.filas, f)
	}
	if n := len(b.renglones); n > max(1, u.mas) {
		u.alinear, u.mas = b.alinear, n
	}
}

// alineacion es la del que tiene más renglones; si todos son de uno, la que hacen juntos.
func (u *bloquesUnidos) alineacion() string {
	if u.mas > 0 {
		return u.alinear
	}
	return cmp.Or(enBandera(u.renglones, u.izquierda, u.derecha, u.renglones[0].em), alinearIzquierda)
}

// enlazar hace que el texto de cada bloque siga en el siguiente. No se ve hasta que cambia.
func (w *escritorDeTexto) enlazar(bs []*bloqueDeTexto) error {
	var todos []*bloqueDeTexto
	n := int64(0)
	for _, b := range bs {
		if b.enlace == nil {
			todos = append(todos, b)
			continue
		}
		todos = append(todos, b.enlace.bloques...) // con los que ya lo estaban
		n = cmp.Or(n, b.enlace.n)
	}
	todos = unaVez(todos)
	if len(todos) < 2 {
		return errVariosTextos
	}
	// Si algún bloque es soloMover y todos comparten nivel en su página, avisamos errSoloMover.
	mismosNiveles := true
	porPag := map[int]*nivelDeContenido{todos[0].pagina: todos[0].primero().nivel}
	for _, b := range todos[1:] {
		if prev, ok := porPag[b.pagina]; ok && prev != b.primero().nivel {
			mismosNiveles = false
			break
		}
		porPag[b.pagina] = b.primero().nivel
	}
	if mismosNiveles && slices.ContainsFunc(todos, func(b *bloqueDeTexto) bool { return b.soloMover != "" }) {
		return errSoloMover
	}
	if err := vanEnlazados(todos); err != nil {
		return err
	}
	if slices.ContainsFunc(todos, func(b *bloqueDeTexto) bool { return b.soloMover != "" }) {
		return errSoloMover
	}
	w.apuntarCadena(cmp.Or(n, w.numeroNuevo()), todos)
	return nil
}

func (w *escritorDeTexto) apuntarCadena(n int64, bs []*bloqueDeTexto) {
	global := slices.ContainsFunc(bs[1:], func(b *bloqueDeTexto) bool { return b.pagina != bs[0].pagina })
	for i, b := range bs {
		sigue := saltoDuro
		if i+1 < len(bs) {
			if sigue = b.ultimo().sigue; b.enlace == nil || !b.enlace.van(b, bs[i+1]) {
				caja := b.caja()
				sigue = comoSeJuntan(b.ultimo(), bs[i+1].renglones[0], caja.izquierda+caja.ancho)
			}
		}
		w.apuntarEntero(b, n, int64(i+1), global, sigue)
	}
}

// van dice si uno sigue al otro.
func (c *cadenaDeBloques) van(uno, otro *bloqueDeTexto) bool {
	i := slices.Index(c.bloques, uno)
	return i >= 0 && i+1 < len(c.bloques) && c.bloques[i+1] == otro
}

// apuntarEntero vuelve a apuntar un bloque como estaba, con ese lugar en esa cadena o en ninguna.
func (w *escritorDeTexto) apuntarEntero(b *bloqueDeTexto, cadena, lugar int64, global bool, sigue salto) {
	filas := filasSueltas(b.renglones)
	filas[len(filas)-1].sigue = sigue
	a := apunteDeRenglon{alinear: b.alinear, bloque: b.bloque, cadena: cadena, lugar: lugar, global: global, espaciado: b.espaciado}
	if a.bloque == 0 {
		a.bloque = w.numeroNuevo()
	}
	w.apuntarFilas(filas, a, b.caja())
}

// soltar saca de su cadena esos bloques, y al que se queda solo.
func (w *escritorDeTexto) soltar(bs []*bloqueDeTexto) error {
	var libres []*bloqueDeTexto
	for _, b := range bs {
		if b.enlace == nil {
			continue
		}
		libres = append(libres, b)
		quedan := slices.DeleteFunc(slices.Clone(b.enlace.bloques), func(q *bloqueDeTexto) bool { return slices.Contains(bs, q) })
		if len(quedan) == 1 {
			libres = append(libres, quedan[0])
		}
	}
	if len(libres) == 0 {
		return errSinEnlace
	}
	for _, b := range unaVez(libres) {
		w.apuntarEntero(b, 0, 0, false, saltoDuro)
	}
	return nil
}

// --- Partir -----------------------------------------------------------------------

// corteDeBloque es delante de qué letra de qué renglón se parte.
type corteDeBloque struct{ renglon, letra int }

// partir hace un bloque de cada parte: por esos caracteres de su texto o, si no se dicen, por
// párrafos, y si solo tiene uno, por renglones. No se mueve nada.
func (w *escritorDeTexto) partir(b *bloqueDeTexto, en []int) error {
	cortes := b.cortes(en)
	if len(cortes) == 0 {
		return errNadaQuePartir
	}
	if b.soloMover != "" && slices.ContainsFunc(cortes, func(c corteDeBloque) bool { return c.letra > 0 }) {
		return errSoloMover
	}
	partes := b.partido(cortes)
	for _, r := range b.renglones {
		if slices.ContainsFunc(cortes, func(c corteDeBloque) bool { return c.letra > 0 && b.renglones[c.renglon] == r }) {
			w.quitar(r)
			w.apuntar(r, "")
		}
	}
	caja := b.caja()
	lugar := int64(0)
	if b.enlace != nil {
		lugar = int64(slices.Index(b.enlace.bloques, b) + 1)
	}
	for i, filas := range partes {
		a := apunteDeRenglon{alinear: b.alinear, bloque: b.bloque, espaciado: b.espaciado}
		if i > 0 || a.bloque == 0 {
			a.bloque = w.numeroNuevo()
		}
		k := caja
		k.base = filas[0].base()
		if k.fondo = k.base - filas[len(filas)-1].base(); i+1 == len(partes) {
			k.fondo = max(k.fondo, caja.fondo-(caja.base-k.base))
		}
		if b.enlace != nil {
			a.cadena, a.lugar, a.global = b.enlace.n, lugar+int64(i), b.enlace.global
		}
		w.apuntarFilas(filas, a, k)
	}
	if b.enlace != nil {
		for i, q := range b.enlace.bloques[lugar:] {
			w.apuntarEntero(q, b.enlace.n, lugar+int64(len(partes)+i), b.enlace.global, q.ultimo().sigue)
		}
	}
	return nil
}

func (f filaDeBloque) base() float64 {
	if f.trozo != nil {
		return f.trozo.b
	}
	return f.suyos[0].b + f.db
}

// cortes son por dónde se parte, en orden.
func (b *bloqueDeTexto) cortes(en []int) []corteDeBloque {
	us, tramos := b.unidades()
	if len(en) == 0 {
		for i, u := range us {
			if u.r == '\n' {
				en = append(en, i)
			}
		}
	}
	var out []corteDeBloque
	if len(en) == 0 {
		for i := range b.renglones[1:] {
			out = append(out, corteDeBloque{renglon: i + 1})
		}
		return out
	}
	for _, p := range en {
		for p >= 0 && p < len(us) && (us[p].letra < 0 || us[p].parte > 0 || us[p].r == ' ' || us[p].r == '\t' ||
			b.renglones[us[p].renglon].letras[us[p].letra].pegada) {
			p++
		}
		if p <= 0 || p >= len(us) {
			continue
		}
		c := corteDeBloque{renglon: us[p].renglon, letra: us[p].letra}
		if tramos[c.renglon][0] == p {
			c.letra = 0
		}
		if c != (corteDeBloque{}) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(p, q corteDeBloque) int {
		return cmp.Or(cmp.Compare(p.renglon, q.renglon), cmp.Compare(p.letra, q.letra))
	})
	return out
}

// partido reparte los renglones del bloque, y los trozos de los que se parten.
func (b *bloqueDeTexto) partido(cortes []corteDeBloque) [][]filaDeBloque {
	out := [][]filaDeBloque{nil}
	poner := func(f filaDeBloque) { out[len(out)-1] = append(out[len(out)-1], f) }
	for i, f := range filasSueltas(b.renglones) {
		r := b.renglones[i]
		desde, a := 0, r.a
		trozo := func(hasta int) filaDeBloque {
			n := &renglonNuevo{deAntes: -1, a: a, b: r.b, letras: slices.Clone(r.letras[desde:hasta])}
			for _, l := range n.letras {
				a += l.ancho + l.tras
			}
			n.hasta, desde = a, hasta
			for len(n.letras) > 0 && n.letras[len(n.letras)-1].esEspacio() {
				l := n.letras[len(n.letras)-1]
				n.letras, n.hasta = n.letras[:len(n.letras)-1], n.hasta-l.ancho-l.tras
			}
			return filaDeBloque{suyos: f.suyos, trozo: n, sigue: saltoSuave}
		}
		for _, c := range cortes {
			if c.renglon != i {
				continue
			}
			if c.letra > 0 {
				poner(trozo(c.letra))
			}
			out = append(out, nil)
		}
		if desde > 0 {
			sigue := f.sigue
			f = trozo(len(r.letras))
			f.sigue = sigue
		}
		poner(f)
	}
	return out
}
