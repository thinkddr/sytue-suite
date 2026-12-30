// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"slices"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/folio"
)

// Las HOJAS del documento: el folio se maqueta de corrido, como siempre, y luego se reparte en
// páginas (`office/folio`, el mismo reparto que en la web). Repartir es bajar: cada corte baja su
// renglón, y todo lo que va detrás, hasta la cabeza de la página siguiente. Así, quien coloca el
// cursor, la selección o un comentario sigue mirando las cajas y no sabe de páginas; solo lo que
// tiene fondo o marco se parte por los huecos ([Folio.porTrozos]).
//
// Todo está en px de maqueta, desde la esquina del texto de la primera página SIN contar lo que la
// ensanche su encabezado. Las secciones van centradas unas con otras, como en la web.
//
// No hay hojas en una caja de Diapos, en la vista móvil (que es de corrido) ni en [Lectura].

const (
	// huecoHojas es lo que separa una hoja de la siguiente.
	huecoHojas float32 = 24
	// aireBanda es lo que hay entre el encabezado y el texto, y bordeBanda, lo mínimo entre el
	// encabezado y el borde del papel: uno que no cabe en su margen lo ensancha.
	aireBanda  float32 = 3
	bordeBanda float32 = 16
	// anchoRayaNotas es lo que mide la que separa las notas al pie.
	anchoRayaNotas float32 = 192
)

// papelMaq es el papel de una sección.
type papelMaq struct {
	ancho, alto float32
	m           [4]float32
	// x es su borde izquierdo, desde el del papel de la primera; dx, dónde empieza su texto, desde
	// el de la primera, y texto, lo que mide de ancho.
	x, dx, texto float32
}

// hojaMaq es una página ya colocada. Lo de [folio.Pagina] va en px del papel, desde lo alto de la
// primera hoja.
type hojaMaq struct {
	folio.Pagina
	// desde y hasta son lo que ocupa su texto.
	desde, hasta float32
	titulos      []titulosMaq
	notas        [][2]int // los bloques de las que van a su pie
	// bandas son sus encabezados y pies si el de verdad está en otra página; se hacen al pintarlos.
	bandas [2][]caja
}

// titulosMaq son las filas de título de una tabla que sigue en otra página, repetidas encima.
type titulosMaq struct {
	tabla *tablaMaq
	filas int
	y     float32
}

// regionMaq es un encabezado o un pie del documento, con las páginas en las que sale. Solo está en
// una, en la que se escribe; en las demás se pinta una copia con su número.
type regionMaq struct {
	r            rico.Region
	clase        int // 0, encabezado; 1, pie
	desde, hasta int // sus bloques
	alto         float32
	paginas      []int
	pagina       int
}

var clasesDeRegion = [2]string{rico.Encabezado, rico.Pie}

// conHojas dice si el folio va en páginas.
func (f *Folio) conHojas() bool { return f.caja == nil && !f.enReflujo() }

// papelesDe es el papel de cada sección, con el de la primera puesto por la vista.
func (f *Folio) papelesDe() []papelMaq {
	out := make([]papelMaq, len(f.secciones))
	for i := range f.secciones {
		p := f.pagina
		if i > 0 {
			p = paginaDe(&f.secciones[i].Pagina, f.pagina)
		}
		m := p.margenes()
		ancho, alto := p.medidas()
		out[i] = papelMaq{ancho: ancho, alto: alto, m: m, texto: max(ancho-m[1]-m[3], 1)}
		out[i].x = (out[0].ancho - ancho) / 2
		out[i].dx = out[i].x + m[3] - out[0].m[3]
	}
	return out
}

// papelMayor es lo que mide la hoja más ancha.
func (f *Folio) papelMayor() float32 {
	if !f.conHojas() || len(f.papeles) == 0 {
		ancho, _ := f.pagina.medidas()
		return ancho
	}
	var ancho float32
	for _, p := range f.papeles {
		ancho = max(ancho, p.ancho)
	}
	return ancho
}

// papelDe es el papel del bloque b.
func (f *Folio) papelDe(b int) papelMaq {
	if b < 0 || b >= len(f.bloques) || f.bloques[b].Seccion >= len(f.papeles) {
		b = 0
	}
	if !f.conHojas() || len(f.papeles) == 0 {
		m := f.pagina.margenes()
		return papelMaq{m: m, texto: f.anchoTexto()}
	}
	return f.papeles[f.bloques[b].Seccion]
}

// seccionDelCursor es la suya; sin cursor, la primera.
func (f *Folio) seccionDelCursor() int {
	if !f.conCursor || f.cur.b < 0 || f.cur.b >= len(f.bloques) || f.bloques[f.cur.b].Seccion >= len(f.secciones) {
		return 0
	}
	return f.bloques[f.cur.b].Seccion
}

// ---- medir ----

// medido es lo que baja con un tramo: unos bloques o la fila de una tabla.
type medido struct {
	desde, hasta int
	tabla        *tablaMaq
	fila         int
	pieza        bool // un cuadro de texto, que no se parte
	titulos      int  // las filas de título de su tabla, si se repiten
	celdas       [][]medido
}

// recuadroEn es el borde del índice con los bloques que rodea.
type recuadroEn struct {
	r            *recuadroMaq
	desde, hasta int
	arriba, pie  float32
}

// reparto es lo que se necesita para repartir el folio.
type reparto struct {
	f         *Folio
	notas     [][2]int       // los bloques de cada nota al pie de su página
	cualNota  map[string]int // la de cada llamada
	altoMenor float32        // de las hojas
	recuadros []recuadroEn
	// por dónde va al bajar
	corte, fila int
	pag         folio.Paginado
}

// repartir maqueta el documento y lo coloca en sus hojas.
func (f *Folio) repartir() {
	f.papeles = f.papelesDe()
	f.rotularCombinacion()
	f.ponerNumeros(func(i, _ int) string {
		if i < len(f.numeros) {
			return f.numeros[i]
		}
		return f.numeroDePagina(rico.FormatoPagina{}, 1, max(len(f.hojas), 1))
	})
	f.repartirUnaVez()
	// Un número de página en el texto no sabe el suyo hasta que está repartido; si no era el de la
	// última vez, puede haber cambiado de ancho.
	if f.numerarCuerpo() {
		f.repartirUnaVez()
		f.numerarCuerpo()
	}
}

func (f *Folio) repartirUnaVez() {
	r := &reparto{f: f, cualNota: map[string]int{}}
	f.leerRegiones()
	flujo := r.leerNotas()
	hojas := r.hojas()
	f.cajas = make([]caja, len(f.bloques))
	m0 := f.papeles[0].m[0]
	// El texto empieza donde lo deje el encabezado de la primera página.
	tope := float32(folio.Paginar(nil, hojas, nil, 0).Paginas[0].Arriba) - m0
	r.apilar(flujo, tope)
	altos := r.maquetarNotas()
	tramos, medidos := r.tramos(flujo, m0)
	r.pag = folio.Paginar(tramos, hojas, altos, float64(huecoHojas))
	f.hojas = make([]hojaMaq, len(r.pag.Paginas))
	for i, p := range r.pag.Paginas {
		y := float32(p.Y+p.Arriba) - m0
		f.hojas[i] = hojaMaq{Pagina: p, desde: y, hasta: y}
	}
	r.bajar(medidos, 0, 0)
	r.cerrarRecuadros()
	r.colocarNotas(m0)
	f.colocarBandas()
	f.alto = f.hojas[len(f.hojas)-1].hasta
}

// leerRegiones son los encabezados y los pies del documento, con lo que abulta cada uno en su sección.
func (f *Folio) leerRegiones() {
	f.regiones = f.regiones[:0]
	for i := range f.bloques {
		b := &f.bloques[i]
		if b.Region == "" {
			continue
		}
		if n := len(f.regiones); n > 0 && f.regiones[n-1].r == b.DeRegion {
			f.regiones[n-1].hasta = i + 1
			continue
		}
		f.regiones = append(f.regiones, regionMaq{r: b.DeRegion, clase: slices.Index(clasesDeRegion[:], b.Region), desde: i, hasta: i + 1})
	}
	for i := range f.regiones {
		r := &f.regiones[i]
		_, r.alto = f.maquetarBanda(r, f.papeles[f.bloques[r.desde].Seccion].texto, 1)
	}
}

func (f *Folio) regionMaquetada(r rico.Region) *regionMaq {
	if !r.Hay() {
		return nil
	}
	for i := range f.regiones {
		if f.regiones[i].r == r {
			return &f.regiones[i]
		}
	}
	return nil
}

// hojas es el papel de cada sección para repartir: el encabezado que no cabe en su margen lo ensancha.
func (r *reparto) hojas() []folio.Hoja {
	f := r.f
	out := make([]folio.Hoja, len(f.secciones))
	r.altoMenor = f.papeles[0].alto
	for i := range f.secciones {
		s, p := &f.secciones[i], &f.papeles[i]
		r.altoMenor = min(r.altoMenor, p.alto)
		con := func(primera, par bool) folio.Margenes {
			lado := func(clase int, margen float32) float64 {
				if x := f.regionMaquetada(s.Region(clasesDeRegion[clase], primera, par)); x != nil {
					margen = max(margen, x.alto+aireBanda+bordeBanda)
				}
				return float64(margen)
			}
			return folio.Margenes{Arriba: lado(0, p.m[0]), Abajo: lado(1, p.m[2])}
		}
		h := folio.Hoja{Margenes: con(false, false), Alto: float64(p.alto), Desde: s.Desde}
		if s.Distinta() {
			m := con(true, false)
			h.Primera = &m
		}
		if s.Pares() {
			m := con(false, true)
			h.Par = &m
		}
		out[i] = h
	}
	numero, _ := f.doc.FormatoDePagina()
	out[0].Desde = &numero.Desde
	return out
}

// leerNotas aparta las notas que van al pie de la página que las cita, y devuelve lo demás del texto.
func (r *reparto) leerNotas() []int {
	f := r.f
	citadas := map[string]bool{}
	hay := false
	flujo := make([]int, 0, len(f.bloques))
	for i := range f.bloques {
		b := &f.bloques[i]
		hay = hay || b.Notas
		if b.Region == "" && !b.Notas {
			flujo = append(flujo, i)
			for j := range b.Tramos {
				if n := b.Tramos[j].LlamadaDeNota(); n != "" {
					citadas[n] = true
				}
			}
		}
	}
	if !hay {
		return flujo
	}
	quedan := false // alguna que nadie cita se queda al final, con su raya
	for i := range f.bloques {
		b := &f.bloques[i]
		if !b.Notas {
			continue
		}
		if !citadas[b.Nota] {
			quedan = quedan || b.Nota != ""
			continue
		}
		if k, ok := r.cualNota[b.Nota]; ok {
			r.notas[k][1] = i + 1
			continue
		}
		r.cualNota[b.Nota] = len(r.notas)
		r.notas = append(r.notas, [2]int{i, i + 1})
	}
	for i := range f.bloques {
		if b := &f.bloques[i]; b.Notas && !citadas[b.Nota] {
			if b.Oculta = !quedan && len(r.notas) > 0; !b.Oculta {
				flujo = append(flujo, i)
			}
		}
	}
	return flujo
}

// apilar maqueta el texto de corrido, cada sección a su ancho.
func (r *reparto) apilar(flujo []int, y float32) {
	f := r.f
	for a := 0; a < len(flujo); {
		s := f.bloques[flujo[a]].Seccion
		z := a + 1
		for z < len(flujo) && f.bloques[flujo[z]].Seccion == s {
			z++
		}
		p := f.papeles[s]
		i, j := flujo[a], flujo[z-1]+1
		var cajas []caja
		if j-i == z-a { // seguidos: lo normal
			cajas, y = apilarEn(f.bloques[i:j], p.texto, y, true, true)
			copy(f.cajas[i:j], cajas)
			desplazar(f.cajas[i:j], p.dx, 0)
		} else {
			sueltos := make([]rico.Bloque, 0, z-a)
			for _, k := range flujo[a:z] {
				sueltos = append(sueltos, f.bloques[k])
			}
			cajas, y = apilarEn(sueltos, p.texto, y, true, true)
			desplazar(cajas, p.dx, 0)
			for n, k := range flujo[a:z] {
				f.cajas[k] = cajas[n]
			}
		}
		a = z
	}
	for i := range f.cajas {
		if b := f.bloques[i]; b.Oculta && b.Notas {
			f.cajas[i] = caja{b: b, y: y, aparte: true}
		}
	}
}

// desplazar mueve unas cajas seguidas, con las tablas y los marcos que las rodean.
func desplazar(cajas []caja, dx, dy float32) {
	if dx == 0 && dy == 0 {
		return
	}
	var tabla *tablaMaq
	var recuadro *recuadroMaq
	for i := range cajas {
		c := &cajas[i]
		c.x += dx
		c.izq += dx
		c.y += dy
		if c.colDer != 0 {
			c.colIzq += dx
			c.colDer += dx
		}
		if c.tabla != nil && c.tabla != tabla {
			tabla = c.tabla
			tabla.x += dx
			tabla.y += dy
			for k := range tabla.celdas {
				tabla.celdas[k].x += dx
				tabla.celdas[k].y += dy
			}
			for k := range tabla.filas {
				tabla.filas[k] += dy
			}
		}
		if c.recuadro != nil && c.recuadro != recuadro {
			recuadro = c.recuadro
			recuadro.x += dx
			recuadro.y += dy
		}
	}
}

// maquetarNotas maqueta cada nota al ancho de la sección que la cita, desde 0, y dice lo que miden.
func (r *reparto) maquetarNotas() []float64 {
	f := r.f
	if len(r.notas) == 0 {
		return nil
	}
	seccion := make([]int, len(r.notas))
	for i := range slices.Backward(f.bloques) {
		b := &f.bloques[i]
		if b.Region != "" || b.Notas {
			continue
		}
		for j := range b.Tramos {
			if k, ok := r.cualNota[b.Tramos[j].LlamadaDeNota()]; ok {
				seccion[k] = b.Seccion
			}
		}
	}
	altos := make([]float64, len(r.notas))
	for k, n := range r.notas {
		p := f.papeles[seccion[k]]
		for i := n[0]; i < n[1]; i++ { // la nota es de la sección que la cita
			f.bloques[i].Seccion = seccion[k]
		}
		suyos := slices.Clone(f.bloques[n[0]:n[1]])
		suyos[0].Arriba, suyos[len(suyos)-1].Abajo = 0, 0
		cajas, alto := apilarEn(suyos, p.texto, 0, true, true)
		desplazar(cajas, p.dx, 0)
		for i := range cajas {
			cajas[i].aparte = true
		}
		copy(f.cajas[n[0]:n[1]], cajas)
		altos[k] = float64(alto)
	}
	return altos
}

// citaEn es la llamada a una nota: su runa en el bloque y cuál es.
type citaEn struct{ pos, nota int }

func (r *reparto) citas(b *rico.Bloque) []citaEn {
	if len(r.notas) == 0 {
		return nil
	}
	var out []citaEn
	pos := 0
	for i := range b.Tramos {
		t := &b.Tramos[i]
		if t.Salto {
			pos++
		}
		if k, ok := r.cualNota[t.LlamadaDeNota()]; ok && !b.Notas {
			out = append(out, citaEn{pos, k})
		}
		if t.Objeto != "" {
			pos++
		}
		for range t.Texto {
			pos++
		}
	}
	return out
}

func notasDe(citas []citaEn, desde, hasta int) []int {
	var out []int
	for _, c := range citas {
		if c.pos >= desde && c.pos < hasta {
			out = append(out, c.nota)
		}
	}
	return out
}

// tramos es lo que se reparte, en px del papel, y lo que baja con cada uno.
func (r *reparto) tramos(flujo []int, m0 float32) ([]folio.Tramo, []medido) {
	f := r.f
	var out []folio.Tramo
	var suyos []medido
	var salto folio.Salto
	sigue := 0 // la sección que empieza el salto pendiente
	seccion := 0
	fondo := f.papelArriba()
	var flotan float32
	añadir := func(ts []folio.Tramo, ms []medido) {
		if salto != "" && len(ts) > 0 {
			ts[0].Salto, ts[0].Hoja = salto, sigue
			salto, sigue = "", 0
		}
		out, suyos = append(out, ts...), append(suyos, ms...)
	}
	for k := 0; k < len(flujo); {
		i := flujo[k]
		b, c := &f.bloques[i], &f.cajas[i]
		if b.Tipo == rico.SaltoPagina && b.Celda == nil {
			// El salto acaba su página: no baja nunca, ni ocupa sitio.
			abre := b.Seccion != seccion
			p := f.papeles[seccion]
			c.x, c.izq, c.ancho, c.y = p.dx, p.dx, p.texto, fondo
			y := float64(fondo + m0)
			t := []folio.Tramo{{Y: y, Y2: y}}
			// Dos seguidos dejan una página en blanco entre medias; un salto y luego una sección, no.
			if abre && sigue == 0 {
				salto = ""
			}
			añadir(t, []medido{{desde: i, hasta: i + 1}})
			salto = folio.EnPagina
			if seccion = b.Seccion; abre {
				salto, sigue = f.secciones[seccion].Salto, seccion
			}
			k++
			continue
		}
		var z int
		var ts []folio.Tramo
		var ms []medido
		switch {
		case b.Marco != nil && r.deUnaPieza(c.recuadro, i, flujo[k:]):
			z = f.seguidos(flujo, k, func(q *rico.Bloque) bool { return q.Marco == b.Marco })
			t := r.columnas(i, i+z-k, m0) // sus notas
			q := c.recuadro
			t.Y, t.Y2 = float64(q.y+m0), float64(q.y+q.alto+m0)
			ts, ms = []folio.Tramo{t}, []medido{{desde: i, hasta: i + z - k, pieza: true}}
			if q.flota() {
				// Cambia de página con el párrafo que lo rodea, y los dos empiezan a la misma altura.
				t.Y, t.Unido = t.Y-float64(q.cuadro.Margen[0]), true
				ts[0] = t
				flotan = max(flotan, q.y+q.alto)
			} else {
				fondo = max(fondo, q.y+q.alto)
			}
		case b.Celda != nil:
			z = f.seguidos(flujo, k, func(q *rico.Bloque) bool { return q.Celda != nil && q.Celda.Tabla == b.Celda.Tabla })
			ts, ms = r.tabla(c.tabla, i, i+z-k, m0)
			if c.tabla != nil {
				fondo = max(fondo, c.tabla.y+c.tabla.alto)
			}
		case b.Columnas != nil:
			z = f.seguidos(flujo, k, func(q *rico.Bloque) bool { return q.Columnas == b.Columnas })
			t := r.columnas(i, i+z-k, m0)
			ts, ms = []folio.Tramo{t}, []medido{{desde: i, hasta: i + z - k}}
			fondo = max(fondo, float32(t.Y2)-m0)
		default:
			z = f.seguidos(flujo, k, func(q *rico.Bloque) bool {
				return q.Recuadro != nil && q.Recuadro == b.Recuadro || q.Marco != nil && q.Marco == b.Marco
			})
			var abajo float32
			ts, ms, flotan, abajo = r.parrafos(i, i+z-k, m0, flotan)
			fondo = max(fondo, abajo)
		}
		añadir(ts, ms)
		k = z
	}
	return out, suyos
}

// deUnaPieza dice si un cuadro va entero en una página: el que flota y el que cabe, o lleva una tabla.
func (r *reparto) deUnaPieza(q *recuadroMaq, i int, flujo []int) bool {
	if q.flota() || q.alto < r.altoMenor {
		return true
	}
	m := r.f.bloques[i].Marco
	for _, k := range flujo {
		if b := &r.f.bloques[k]; b.Marco != m {
			break
		} else if b.Celda != nil {
			return true
		}
	}
	return false
}

// seguidos es dónde acaban los que van con el k: los de detrás que cumplen eso.
func (f *Folio) seguidos(flujo []int, k int, van func(*rico.Bloque) bool) int {
	for k++; k < len(flujo) && van(&f.bloques[flujo[k]]); k++ {
	}
	return k
}

// parrafos son los de un recuadro, o uno suelto; con ellos, hasta dónde llega lo que flota y el último.
func (r *reparto) parrafos(desde, hasta int, m0, flotan float32) ([]folio.Tramo, []medido, float32, float32) {
	ts, ms := make([]folio.Tramo, 0, hasta-desde), make([]medido, 0, hasta-desde)
	c, ult := &r.f.cajas[desde], &r.f.cajas[hasta-1]
	abajo := ult.y + ult.alto
	for j := desde; j < hasta; j++ {
		t, pie := r.texto(j, m0, flotan)
		ts, ms = append(ts, t), append(ms, medido{desde: j, hasta: j + 1})
		flotan = max(flotan, pie)
	}
	if q := c.recuadro; q != nil {
		en := recuadroEn{r: q, desde: desde, hasta: hasta, arriba: c.y - q.y, pie: q.y + q.alto - ult.y - ult.alto}
		r.recuadros = append(r.recuadros, en)
		ts[len(ts)-1].Y2 += float64(en.pie)
		abajo = max(abajo, q.y+q.alto)
	}
	return ts, ms, flotan, abajo
}

// columnas es el tramo de unas columnas, que no se parten.
func (r *reparto) columnas(desde, hasta int, m0 float32) folio.Tramo {
	arriba, abajo := r.f.cajas[desde].y, r.f.cajas[desde].y
	var t folio.Tramo
	for j := desde; j < hasta; j++ {
		c := &r.f.cajas[j]
		arriba, abajo = min(arriba, c.y), max(abajo, c.y+c.alto)
		t.Notas = append(t.Notas, notasDe(r.citas(&r.f.bloques[j]), 0, 1<<30)...)
	}
	t.Y, t.Y2 = float64(arriba+m0), float64(abajo+m0)
	return t
}

// papelArriba es dónde empieza el texto del documento.
func (f *Folio) papelArriba() float32 {
	for i := range f.cajas {
		if !f.cajas[i].aparte && f.bloques[i].Region == "" {
			return f.cajas[i].y
		}
	}
	return 0
}

// texto es el tramo de un bloque, y hasta dónde llega lo que flota desde él.
func (r *reparto) texto(i int, m0, flotan float32) (folio.Tramo, float32) {
	f := r.f
	b, c := &f.bloques[i], &f.cajas[i]
	y, y2 := c.y, c.y+c.alto
	if !b.Tipo.EsTexto() {
		return folio.Tramo{Y: float64(y + m0), Y2: float64(y2 + m0)}, 0
	}
	// El borde y el relleno asoman por fuera de la página, como en Word.
	y, y2 = y+c.arribaTexto, y2-c.marco.Hueco(2)
	citas := r.citas(b)
	dice := b.Reparto()
	t := folio.Tramo{Y: float64(y + m0), Y2: float64(y2 + m0), Unido: dice.Siguiente, Sueltas: dice.Sueltas, Notas: notasDe(citas, 0, 1<<30)}
	if dice.Antes {
		t.Salto = folio.EnPagina
	}
	var pie float32
	for _, l := range c.lineas {
		for _, fm := range l.flotas {
			pie = max(pie, y+fm.y+fm.h)
		}
	}
	t.Y2 = max(t.Y2, float64(pie+m0))
	if dice.Juntas || pie > 0 || c.y < flotan || rico.EsMarcaDeCasilla(b.Marca) || len(c.lineas) < 2 {
		return t, pie
	}
	t.Renglones = func() []folio.Renglon {
		out := make([]folio.Renglon, len(c.lineas))
		for k, l := range c.lineas {
			arriba := float64(y + l.y + m0)
			out[k] = folio.Renglon{Y: arriba, Y2: arriba + float64(l.alto), Notas: notasDe(citas, l.desde, max(l.hasta, l.desde+1))}
			if k > 0 { // sin hueco entre uno y otro
				raya := (out[k-1].Y2 + out[k].Y) / 2
				out[k-1].Y2, out[k].Y = raya, raya
			}
		}
		out[0].Y, out[len(out)-1].Y2 = t.Y, t.Y2
		return out
	}
	return t, pie
}

// tabla son sus filas, cada una con lo que lleva en sus celdas.
func (r *reparto) tabla(tm *tablaMaq, desde, hasta int, m0 float32) ([]folio.Tramo, []medido) {
	if tm == nil || len(tm.filas) < 2 {
		return []folio.Tramo{{}}, []medido{{desde: desde, hasta: hasta}}
	}
	f := r.f
	n := len(tm.filas) - 1
	titulos := f.bloques[desde].Celda.Tabla.Titulos()
	cabecera := tm.filas[titulos] - tm.y
	if cabecera >= r.altoMenor/3 { // unos títulos que se comen la página no se repiten
		cabecera = 0
	}
	ts, ms := make([]folio.Tramo, n), make([]medido, n)
	for k := range n {
		ts[k] = folio.Tramo{Y: float64(tm.filas[k] + m0), Y2: float64(tm.filas[k+1] + m0), Unido: k < titulos}
		ms[k] = medido{tabla: tm, fila: k}
		if k >= titulos && cabecera > 0 {
			ts[k].Cabecera, ms[k].titulos = float64(cabecera), titulos
		}
	}
	ts[n-1].Y2 = float64(tm.y + tm.alto + m0)
	for j := range tm.celdas {
		cm := &tm.celdas[j]
		cm.desde += desde
		cm.hasta += desde
		k := cm.c.Fila
		var dentro []folio.Tramo
		var suyos []medido
		var flotan float32
		for i := cm.desde; i < cm.hasta; i++ {
			t, pie := r.texto(i, m0, flotan)
			flotan = max(flotan, pie)
			dentro, suyos = append(dentro, t), append(suyos, medido{desde: i, hasta: i + 1})
			ts[k].Notas = append(ts[k].Notas, t.Notas...)
		}
		ts[k].Celdas, ms[k].celdas = append(ts[k].Celdas, dentro), append(ms[k].celdas, suyos)
	}
	return ts, ms
}

// ---- bajar ----

// toca apunta que en esa página llega algo hasta y.
func (r *reparto) toca(pagina int, y float32) {
	h := &r.f.hojas[pagina]
	h.hasta = max(h.hasta, y)
}

// siguiente es el próximo corte, si es de esa ruta.
func (r *reparto) siguiente(ruta []int) (folio.Corte, bool) {
	if r.corte < len(r.pag.Cortes) && slices.Equal(r.pag.Cortes[r.corte].Ruta, ruta) {
		return r.pag.Cortes[r.corte], true
	}
	return folio.Corte{}, false
}

// bajar lleva a su sitio lo de un hilo de texto —el del documento o el de una celda—, y dice en qué
// página acaba.
func (r *reparto) bajar(ms []medido, baja float32, pagina int, ruta ...int) int {
	f := r.f
	var bajas []float32 // lo que baja cada fila de la tabla en curso, y lo que crece
	for i := range ms {
		m := &ms[i]
		suya := append(slices.Clone(ruta), i)
		for c, ok := r.siguiente(suya); ok && c.Renglon == 0; c, ok = r.siguiente(suya) {
			r.corte++
			baja, pagina = baja+float32(c.Baja), c.Pagina
			if m.titulos > 0 {
				h := &f.hojas[pagina]
				h.titulos = append(h.titulos, titulosMaq{tabla: m.tabla, filas: m.titulos, y: h.desde})
				h.desde += m.tabla.filas[m.titulos] - m.tabla.filas[0]
			}
		}
		if m.tabla != nil {
			tm := m.tabla
			crece := float32(0)
			if r.fila < len(r.pag.Filas) && slices.Equal(r.pag.Filas[r.fila].Ruta, suya) {
				crece = float32(r.pag.Filas[r.fila].Crece)
				r.fila++
			}
			fin := pagina
			for j, celda := range m.celdas {
				fin = max(fin, r.bajar(celda, baja, pagina, append(suya, j)...))
			}
			bajas = append(bajas, baja, crece)
			baja, pagina = baja+crece, fin
			if m.fila < len(tm.filas)-2 {
				r.toca(pagina, tm.filas[m.fila+1]+baja)
				continue
			}
			r.toca(pagina, tm.y+tm.alto+baja)
			bajarFilas(tm, bajas)
			bajas = nil
			continue
		}
		if m.pieza || m.hasta-m.desde > 1 { // un cuadro o unas columnas
			desplazar(f.cajas[m.desde:m.hasta], 0, baja)
			if q := f.cajas[m.desde].recuadro; q != nil {
				r.toca(pagina, q.y+q.alto)
			}
			for k := m.desde; k < m.hasta; k++ {
				r.toca(pagina, f.cajas[k].y+f.cajas[k].alto)
			}
			continue
		}
		baja, pagina = r.bajarTexto(&f.cajas[m.desde], baja, pagina, suya)
	}
	return pagina
}

// bajarTexto baja un bloque, y las líneas que le caen detrás de cada corte.
func (r *reparto) bajarTexto(c *caja, baja float32, pagina int, suya []int) (float32, int) {
	c.y += baja
	propias := false
	for q, ok := r.siguiente(suya); ok; q, ok = r.siguiente(suya) {
		r.corte++
		if !propias { // las líneas pueden ser de lo ya maquetado, que se comparte
			c.lineas, propias = slices.Clone(c.lineas), true
		}
		u := c.lineas[q.Renglon-1]
		r.toca(pagina, c.y+c.arribaTexto+u.y+u.alto)
		for k := q.Renglon; k < len(c.lineas); k++ {
			c.lineas[k].y += float32(q.Baja)
		}
		c.alto += float32(q.Baja)
		baja, pagina = baja+float32(q.Baja), q.Pagina
	}
	r.toca(pagina, c.y+c.alto)
	return baja, pagina
}

// bajarFilas baja la tabla: `bajas` lleva, por fila, lo que baja y lo que crece.
func bajarFilas(tm *tablaMaq, bajas []float32) {
	n := len(tm.filas) - 1
	fin := tm.y + tm.alto - tm.filas[n] // el borde de abajo
	arriba, abajo := make([]float32, n), make([]float32, n)
	for k := range n {
		arriba[k], abajo[k] = tm.filas[k]+bajas[2*k], tm.filas[k+1]+bajas[2*k]+bajas[2*k+1]
	}
	for j := range tm.celdas {
		cm := &tm.celdas[j]
		cm.y = arriba[cm.c.Fila]
		cm.h = abajo[cm.c.Fila+cm.c.Filas-1] - cm.y
	}
	copy(tm.filas, arriba)
	tm.filas[n] = abajo[n-1]
	tm.y = arriba[0]
	tm.alto = abajo[n-1] + fin - tm.y
}

func (r *reparto) cerrarRecuadros() {
	for _, q := range r.recuadros {
		a, z := &r.f.cajas[q.desde], &r.f.cajas[q.hasta-1]
		q.r.y = a.y - q.arriba
		q.r.alto = z.y + z.alto + q.pie - q.r.y
	}
}

// colocarNotas lleva cada nota al pie de su página.
func (r *reparto) colocarNotas(m0 float32) {
	f := r.f
	for i := range f.hojas {
		h := &f.hojas[i]
		y := float32(h.YNotas) - m0
		for _, k := range h.Notas {
			n := r.notas[k]
			var alto float32
			for j := n[0]; j < n[1]; j++ {
				alto = max(alto, f.cajas[j].y+f.cajas[j].alto)
			}
			desplazar(f.cajas[n[0]:n[1]], 0, y)
			f.hojas[i].notas = append(f.hojas[i].notas, n)
			y += alto
		}
	}
}

// ---- los encabezados y los pies ----

// numeroDePagina es lo que se lee en un número de página: «Página 3 de 12» o, con su formato, solo el
// número. El que se pasa del total es de una numeración que no empieza en 1.
func (f *Folio) numeroDePagina(n rico.FormatoPagina, numero, total int) string {
	if n.Valor() != "" || numero > total {
		n.Desde = 1
		return n.Escrito(numero)
	}
	if f.ctx == nil {
		return "status.page"
	}
	return f.ctx.Traducir("status.page", i18n.Vars{"page": numero, "pages": total})
}

// maquetarBanda es el encabezado o el pie con el número de una página, desde 0, y lo que abulta.
func (f *Folio) maquetarBanda(r *regionMaq, ancho float32, numero int) ([]caja, float32) {
	bs := slices.Clone(f.bloques[r.desde:r.hasta])
	for i := range bs {
		bs[i].Oculta = false
		for j := range bs[i].Tramos {
			if t := bs[i].Tramos[j]; t.CampoPagina {
				bs[i].Tramos = slices.Clone(bs[i].Tramos)
				t.Rotulo = f.numeroDePagina(t.FormatoPagina, numero, max(len(f.hojas), 1))
				bs[i].Tramos[j] = t
			}
		}
	}
	return maquetarRegion(bs, ancho)
}

// banda es la de esa página, en su sitio.
func (f *Folio) banda(r *regionMaq, pagina int) []caja {
	h := &f.hojas[pagina]
	p := &f.papeles[h.Hoja]
	out, alto := f.maquetarBanda(r, p.texto, h.Numero)
	y := float32(h.Y+h.Arriba) - aireBanda - alto
	if r.clase == 1 {
		y = float32(h.Y+h.Alto-h.Abajo) + aireBanda
	}
	desplazar(out, p.dx, y-f.papeles[0].m[0])
	return out
}

// colocarBandas dice en qué páginas sale cada encabezado y cada pie, y pone el de verdad en una.
func (f *Folio) colocarBandas() {
	for i := range f.hojas {
		for clase := range clasesDeRegion {
			if r := f.regionDePagina(i, clase); r != nil {
				r.paginas = append(r.paginas, i)
			}
		}
	}
	for k := range f.regiones {
		r := &f.regiones[k]
		oculta := len(r.paginas) == 0
		for i := r.desde; i < r.hasta; i++ {
			f.bloques[i].Oculta = oculta
			f.cajas[i] = caja{b: f.bloques[i], aparte: true}
		}
		if oculta {
			continue
		}
		r.pagina = r.paginas[0]
		if k < len(f.enPagina) && slices.Contains(r.paginas, f.enPagina[k]) {
			r.pagina = f.enPagina[k]
		}
		copy(f.cajas[r.desde:r.hasta], f.banda(r, r.pagina))
	}
}

// regionDePagina es el encabezado o el pie de esa página, o nil.
func (f *Folio) regionDePagina(pagina, clase int) *regionMaq {
	h := &f.hojas[pagina]
	if h.Blanca {
		return nil
	}
	return f.regionMaquetada(f.secciones[h.Hoja].Region(clasesDeRegion[clase], h.Primera, h.Numero%2 == 0))
}

// llevarRegion trae el encabezado o el pie de verdad a esa página, para escribir en él ahí.
func (f *Folio) llevarRegion(r *regionMaq, pagina int) {
	if r == nil || r.pagina == pagina || !slices.Contains(r.paginas, pagina) {
		return
	}
	for k := range f.regiones {
		if &f.regiones[k] != r {
			continue
		}
		for len(f.enPagina) <= k {
			f.enPagina = append(f.enPagina, 0)
		}
		f.enPagina[k] = pagina
	}
	r.pagina = pagina
	copy(f.cajas[r.desde:r.hasta], f.banda(r, pagina))
}

// acercarRegion lo hace con el que se ha pulsado, si era una copia.
func (f *Folio) acercarRegion(pos fyne.Position) {
	if len(f.hojas) == 0 {
		return
	}
	_, oy := f.pag.origen()
	my := (pos.Y - oy) / f.escala()
	i := f.hojaEn(my)
	for clase := range clasesDeRegion {
		r := f.regionDePagina(i, clase)
		if r == nil || r.pagina == i {
			continue
		}
		if cs := f.copiaDeBanda(i, clase); len(cs) > 0 && my >= cs[0].y && my < cs[len(cs)-1].y+cs[len(cs)-1].alto {
			f.llevarRegion(r, i)
		}
	}
}

// copiaDeBanda es la de esa página, si el de verdad está en otra.
func (f *Folio) copiaDeBanda(pagina, clase int) []caja {
	r := f.regionDePagina(pagina, clase)
	if r == nil || r.pagina == pagina {
		return nil
	}
	h := &f.hojas[pagina]
	if h.bandas[clase] == nil {
		h.bandas[clase] = f.banda(r, pagina)
	}
	return h.bandas[clase]
}

// ---- los números de página del texto ----

// ponerNumeros escribe los que no están en un encabezado ni en un pie: `texto` recibe su orden y su
// bloque.
func (f *Folio) ponerNumeros(texto func(i, b int) string) (cambian bool) {
	n := 0
	for i := range f.bloques {
		if f.bloques[i].Region != "" {
			continue
		}
		for j := range f.bloques[i].Tramos {
			t := &f.bloques[i].Tramos[j]
			if !t.CampoPagina {
				continue
			}
			nuevo := texto(n, i)
			cambian = cambian || nuevo != t.Rotulo
			t.Rotulo = nuevo
			n++
		}
	}
	return cambian
}

// numerarCuerpo les pone el de la página en la que han caído, y dice si alguno cambia.
func (f *Folio) numerarCuerpo() bool {
	f.numeros = f.numeros[:0]
	vistos := map[int]int{} // cuántos lleva cada bloque
	return f.ponerNumeros(func(_, b int) string {
		c := &f.cajas[b]
		y, formato, k := c.y, rico.FormatoPagina{}, 0
		for _, t := range f.bloques[b].Tramos {
			if t.CampoPagina {
				if k == vistos[b] {
					formato = t.FormatoPagina
					break
				}
				k++
			}
		}
		k = 0
		for _, l := range c.lineas {
			for _, p := range l.piezas {
				if p.atomo && p.numero {
					if k == vistos[b] {
						y = c.y + c.arribaTexto + l.y
					}
					k++
				}
			}
		}
		vistos[b]++
		f.numeros = append(f.numeros, f.numeroDePagina(formato, f.hojas[f.hojaEn(y+0.5)].Numero, len(f.hojas)))
		return f.numeros[len(f.numeros)-1]
	})
}

// ---- dónde está cada cosa ----

// hojaEn es la página que hay a esa altura de la maqueta; el hueco es de la de encima.
func (f *Folio) hojaEn(y float32) int {
	if len(f.hojas) == 0 {
		return 0
	}
	y64 := float64(y + f.papeles[0].m[0])
	i := sort.Search(len(f.hojas), func(i int) bool { return f.hojas[i].Y > y64 })
	return max(i-1, 0)
}

// conTexto es la página i o, si está en blanco, la siguiente que no (o la anterior, con paso -1).
func (f *Folio) conTexto(i, paso int) int {
	for j := i; j >= 0 && j < len(f.hojas); j += paso {
		if !f.hojas[j].Blanca {
			return j
		}
	}
	return min(max(i, 0), len(f.hojas)-1)
}

// porTrozos llama a `cada` con lo que ocupa en cada página algo que va de y a y+alto.
func (f *Folio) porTrozos(y, alto float32, cada func(y, alto float32)) {
	fin := y + alto
	i := f.hojaEn(y)
	for i+1 < len(f.hojas) {
		sig := f.conTexto(i+1, 1)
		if fin <= f.hojas[sig].desde || y >= f.hojas[sig].desde {
			break
		}
		if h := f.hojas[i].hasta; h > y {
			cada(y, h-y)
		}
		y, i = f.hojas[sig].desde, sig
	}
	cada(y, fin-y)
}

// alPie dice en qué nota al pie cae esa altura de la página, o -1: su primer bloque que acaba por
// debajo, o el último.
func (f *Folio) alPie(pagina int, my float32) int {
	h := &f.hojas[pagina]
	if len(h.notas) == 0 || my < float32(h.YNotas)-folio.RayaDeNotas/2-f.papeles[0].m[0] || my > float32(h.Y+h.Alto-h.Abajo)-f.papeles[0].m[0] {
		return -1
	}
	ultimo := -1
	for _, n := range h.notas {
		for b := n[0]; b < n[1]; b++ {
			if c := &f.cajas[b]; my < c.y+c.alto {
				return b
			}
			ultimo = b
		}
	}
	return ultimo
}

// enTexto lleva una altura cualquiera a la más cercana que tenga texto en su página.
func (f *Folio) enTexto(my float32) float32 {
	if len(f.hojas) == 0 {
		return my
	}
	i := f.hojaEn(my)
	j := f.conTexto(i, -1)
	h := &f.hojas[j]
	if j != i {
		return max(h.hasta-0.5, h.desde)
	}
	return max(min(my, h.hasta-0.5), h.desde)
}

// sinHuecos lleva a su página una altura que sigue contando desde la página de `y` como si el texto
// fuera de corrido: la del renglón de encima o de debajo.
func (f *Folio) sinHuecos(y, my float32) float32 {
	if len(f.hojas) == 0 {
		return my
	}
	i := f.conTexto(f.hojaEn(y), -1)
	for my >= f.hojas[i].hasta && i+1 < len(f.hojas) {
		sig := f.conTexto(i+1, 1)
		if sig == i || f.hojas[sig].Blanca {
			break
		}
		my, i = f.hojas[sig].desde+my-f.hojas[i].hasta, sig
	}
	for my < f.hojas[i].desde && i > 0 {
		ant := f.conTexto(i-1, -1)
		if ant == i || f.hojas[ant].Blanca {
			break
		}
		my, i = f.hojas[ant].hasta-(f.hojas[i].desde-my), ant
	}
	return my
}

// yAnclada es la altura en el papel de lo que está anclado a la página, que se guarda de corrido, sin
// los huecos entre hojas; y yGuardada, al revés.
func (f *Folio) yAnclada(y float32) float32 {
	i := 0
	for i+1 < len(f.hojas) && float32(f.hojas[i+1].Y)-float32(i+1)*huecoHojas <= y {
		i++
	}
	return y + float32(i)*huecoHojas
}

func (f *Folio) yGuardada(y float32) float32 {
	return y - float32(f.hojaEn(y-f.pagina.margenes()[0]))*huecoHojas
}

// ---- pintar ----

// visibles son las hojas entre esas dos alturas del papel.
func (f *Folio) visibles(yMin, yMax float32) (desde, hasta int) {
	for i := range f.hojas {
		h := &f.hojas[i]
		if float32(h.Y+h.Alto) < yMin {
			desde = i + 1
		}
		if float32(h.Y) <= yMax {
			hasta = i + 1
		}
	}
	return desde, max(desde, hasta)
}

// tintaDeFolio es `--editor-folio-ink`.
var tintaDeFolio = color.NRGBA{R: 15, G: 29, B: 32, A: 0xFF}

// pintarRepetidos añade lo que se repite en cada página a la vista: sus encabezados y sus pies, los
// títulos de las tablas que siguen en ella y la raya de sus notas.
func (f *Folio) pintarRepetidos(objs []fyne.CanvasObject, ox, oy, z float32, usadas map[string]*canvas.Image, desde, hasta int) []fyne.CanvasObject {
	for i := desde; i < hasta; i++ {
		h := &f.hojas[i]
		for clase := range clasesDeRegion {
			for _, c := range f.copiaDeBanda(i, clase) {
				objs = f.pintarCajaVentana(objs, c, ox, oy, z, usadas, -1e9, 1e9)
			}
		}
		for _, t := range h.titulos {
			objs = append(objs, f.pintarCajas(f.copiaDeTitulos(t), ox, oy, z, usadas)...)
		}
		if len(h.notas) > 0 {
			tinta := tintaDeFolio
			tinta.A = 102 // .4
			p := &f.papeles[h.Hoja]
			raya := canvas.NewRectangle(tinta)
			y := float32(h.YNotas) - folio.RayaDeNotas/2 - f.papeles[0].m[0]
			raya.Move(fyne.NewPos(ox+p.dx*z, oy+y*z))
			raya.Resize(fyne.NewSize(min(anchoRayaNotas, p.texto)*z, max(z, 1)))
			objs = append(objs, raya)
		}
	}
	return objs
}

// copiaDeTitulos son las cajas de esas filas, en la página en la que se repiten.
func (f *Folio) copiaDeTitulos(t titulosMaq) []caja {
	tm := *t.tabla
	dy := t.y - tm.y
	tm.celdas = nil
	copia := &tm
	var out []caja
	fin := t.tabla.filas[t.filas]
	for _, cm := range t.tabla.celdas {
		if cm.c.Fila >= t.filas {
			continue
		}
		cm.h = min(cm.h, fin-cm.y)
		cm.y += dy
		tm.celdas = append(tm.celdas, cm)
		for _, c := range f.cajas[cm.desde:cm.hasta] {
			c.y += dy
			c.tabla = copia
			out = append(out, c)
		}
	}
	tm.y, tm.alto, tm.filas = t.y, fin-t.tabla.y, nil
	return out
}
