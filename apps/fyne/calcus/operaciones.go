// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Los cambios de la hoja que hacen formato, pegado, series, orden y casillas
// (`sheets/operaciones.ts`)
//
// Cada uno prepara un borrador con TODO lo que cambia y el libro lo aplica en un solo paso
// de deshacer, después de haber leído lo que hiciera falta de la hoja sin tocar. La
// protección la mira antes quien llama.

// borrador es lo que un cambio va a escribir en la hoja activa. Una celda a "" se vacía; un
// formato nil y un estilo vacío se quitan.
type borrador struct {
	celdas   map[Celda]string
	formatos map[Celda]*FormatoNum
	estilos  map[Celda]Estilo
}

func nuevoBorrador() *borrador {
	return &borrador{celdas: map[Celda]string{}, formatos: map[Celda]*FormatoNum{}, estilos: map[Celda]Estilo{}}
}

// aplicar escribe el borrador en UN paso de deshacer.
func (l *Libro) aplicar(b *borrador) {
	l.anotar()
	l.escribirBorrador(b)
}

// escribirBorrador es aplicar sin anotar, para quien cambia más cosas en el mismo paso.
func (l *Libro) escribirBorrador(b *borrador) {
	h := l.h()
	// Una cabecera de tabla da nombre a una columna y obliga a rehacer el motor: aquí se
	// rehace una vez al final, no una por celda.
	rehacer := false
	for k, html := range b.celdas {
		if textoPlano(h.celdas[k]) != textoPlano(html) {
			if rehacer = rehacer || enCabeceraDeTabla(h.tablas, k.C, k.F); !rehacer {
				l.motor.SetCellAt(h.nombre, k.C, k.F, textoPlano(html))
			}
		}
		if html == "" {
			delete(h.celdas, k)
		} else {
			h.celdas[k] = html
		}
	}
	for k, f := range b.formatos {
		if f == nil || *f == (FormatoNum{}) {
			delete(h.formatos, k)
		} else {
			h.formatos[k] = *f
		}
	}
	for k, e := range b.estilos {
		if e.vacio() {
			delete(h.estilos, k)
		} else {
			h.estilos[k] = e
		}
	}
	l.version++
	if rehacer {
		l.rehacerMotor()
	}
}

// formatoDe es el formato de número de una celda, o nil.
func (h *hojaLibro) formatoDe(k Celda) *FormatoNum {
	if f, ok := h.formatos[k]; ok {
		return &f
	}
	return nil
}

// dentroDe dice si una lista de ocultas (`FilasOcultas`, `ColumnasOcultas`) marca la i.
func dentroDe(ocultas []bool) func(i int) bool {
	return func(i int) bool { return i >= 0 && i < len(ocultas) && ocultas[i] }
}

func nadie(int) bool { return false }

func acotado(rc formula.Rect) formula.Rect {
	rc.C2, rc.R2 = min(rc.C2, MaxColumnas-1), min(rc.R2, MaxFilas-1)
	return rc
}

// hayCombinadas dice si alguna celda combinada toca el rectángulo.
func (l *Libro) hayCombinadas(rc formula.Rect) bool {
	return slices.ContainsFunc(l.Fusiones(), func(f Fusion) bool {
		return f.C1 <= rc.C2 && f.C2 >= rc.C1 && f.F1 <= rc.R2 && f.F2 >= rc.R1
	})
}

// vestirComo es el texto de una celda con el envoltorio (negrita, cursiva, alineación) de
// otra.
func vestirComo(html, modelo string) string {
	if html == "" {
		return ""
	}
	p := leerCelda(modelo)
	p.dentro = leerCelda(html).dentro
	return p.html()
}

// ---- formato ----

// formatoOrigen es lo que se lleva la brocha: el rango y los mapas de la hoja en ese
// momento, con lo que solo hace falta de él.
type formatoOrigen struct {
	ancho, alto int
	celdas      [][]celdaCopia
}

// FormatoDe es el formato de un rango de la hoja activa, para pintarlo en otro sitio.
func (l *Libro) FormatoDe(rc formula.Rect) *formatoOrigen {
	o := &formatoOrigen{ancho: rc.C2 - rc.C1 + 1, alto: rc.R2 - rc.R1 + 1}
	for f := rc.R1; f <= rc.R2; f++ {
		o.celdas = append(o.celdas, l.leerFila(f, rc.C1, rc.C2))
	}
	return o
}

// pintarFormato pinta el formato de `o` sobre el rango elegido: en mosaico, o del tamaño del
// origen si se eligió una sola celda. No toca el contenido, ni la protección de cada celda,
// ni las filas y columnas que no se ven.
func (l *Libro) pintarFormato(o *formatoOrigen, elegido formula.Rect, filaOculta, colOculta func(int) bool) (*borrador, formula.Rect) {
	rc := acotado(destinoDeFormato(elegido, o.ancho, o.alto))
	b, h := nuevoBorrador(), l.h()
	for f := rc.R1; f <= rc.R2; f++ {
		if filaOculta(f) {
			continue
		}
		for c := rc.C1; c <= rc.C2; c++ {
			if colOculta(c) {
				continue
			}
			de, a := o.celdas[(f-rc.R1)%o.alto][(c-rc.C1)%o.ancho], Celda{C: c, F: f}
			b.estilos[a] = estiloCopiado(estiloDe(de), h.estilos[a])
			b.formatos[a] = de.num
			if html := h.celdas[a]; html != "" {
				b.celdas[a] = vestirComo(html, de.html)
			}
		}
	}
	return b, rc
}

// estiloDe es el de una celda copiada, o el vacío.
func estiloDe(cc celdaCopia) Estilo {
	if cc.est == nil {
		return Estilo{}
	}
	return *cc.est
}

// ponerEstiloDeCelda es un estilo con nombre sobre todo el rango (lo que se ve de él).
func (l *Libro) ponerEstiloDeCelda(rc formula.Rect, nombre string, filaOculta func(int) bool) *borrador {
	b, h := nuevoBorrador(), l.h()
	rango(rc.C1, rc.R1, rc.C2, rc.R2, func(k Celda) {
		if filaOculta(k.F) {
			return
		}
		b.estilos[k] = conEstiloDeCelda(h.estilos[k], nombre)
		if html := h.celdas[k]; html != "" {
			p := leerCelda(sinLetraPropia(html, func(x *formula.LetraTramo) { *x = formula.LetraTramo{} }))
			if strings.Contains(p.dentro, "<") {
				p.dentro = escaparHTML(textoPlano(html))
			}
			p.b, p.i = definicionEstilo[nombre].negrita, false
			b.celdas[k] = p.html()
		}
	})
	return b
}

// ponerBordes son los bordes de la orden sobre el rango, encima de los que haya.
func (l *Libro) ponerBordes(rc formula.Rect, o ordenBorde) *borrador {
	b, h := nuevoBorrador(), l.h()
	rango(rc.C1, rc.R1, rc.C2, rc.R2, func(k Celda) {
		e := h.estilos[k]
		e.Bordes = fundirBorde(e.Bordes, o, k.C, k.F, rc)
		b.estilos[k] = e
	})
	return b
}

// ---- pegar ----

// bloqueCopiado es `Bloque`: lo que se pega, con el sitio del que sale cada celda.
type bloqueCopiado struct {
	// c0 es la columna de la primera, y filas, la fila de cada una de las suyas: las que
	// esconde un filtro no se copian, así que no van seguidas.
	c0     int
	filas  []int
	celdas [][]celdaCopia
	// fusiones son las combinadas que caben enteras, contadas desde su esquina.
	fusiones []Fusion
}

func anchoDe(filas [][]celdaCopia) int {
	n := 0
	for _, f := range filas {
		n = max(n, len(f))
	}
	return n
}

// vecesQueCabe es cuántas veces entra un largo en `hueco`; false si no entra justo.
func vecesQueCabe(hueco, largo int) (int, bool) {
	if hueco%largo == 0 {
		return hueco / largo, true
	}
	return 1, hueco == 1
}

// pegarBloque pega el bloque en lo elegido, repetido si cabe en ello un número justo de
// veces: una celda copiada rellena todo lo elegido. `todo` trae también el formato, el estilo
// y las combinadas; sin él se quedan los de cada celda, salvo el de número que traiga lo
// pegado. Devuelve el rango escrito; las combinadas que quedan van en el segundo valor (nil:
// las mismas).
func (l *Libro) pegarBloque(q bloqueCopiado, elegido formula.Rect, todo bool) (*borrador, []string, formula.Rect) {
	alto, ancho := len(q.celdas), anchoDe(q.celdas)
	ancla, enAncla := l.FusionEn(elegido.C1, elegido.R1)
	enAncla = enAncla && ancla.C1 == elegido.C1 && ancla.F1 == elegido.R1
	nc, okC := vecesQueCabe(elegido.C2-elegido.C1+1, ancho)
	nf, okF := vecesQueCabe(elegido.R2-elegido.R1+1, alto)
	// Una combinada elegida es una sola celda.
	if !okC || !okF || enAncla && ancla.C2 >= elegido.C2 && ancla.F2 >= elegido.R2 {
		nc, nf = 1, 1
	}
	rc := acotado(formula.Rect{
		C1: elegido.C1, R1: elegido.R1, C2: elegido.C1 + ancho*nc - 1, R2: elegido.R1 + alto*nf - 1,
	})
	b := nuevoBorrador()
	rango(rc.C1, rc.R1, rc.C2, rc.R2, func(k Celda) {
		i, j := (k.F-rc.R1)%alto, (k.C-rc.C1)%ancho
		if j >= len(q.celdas[i]) {
			return // una fila más corta que las otras: lo que haya, se queda
		}
		x := q.celdas[i][j]
		switch {
		case todo:
			b.celdas[k] = desplazarCelda(x.html, k.C-q.c0-j, k.F-q.filas[i])
			b.formatos[k], b.estilos[k] = x.num, estiloDe(x)
		default:
			b.celdas[k] = x.html
			if x.num != nil {
				b.formatos[k] = x.num
			}
		}
	})
	if alto*ancho*nc*nf == 1 && enAncla {
		return b, nil, rc
	}
	// Lo que tapa una combinada no se ve: donde cae lo pegado solo quedan las que trae.
	quedan := sinLasQueTocan(l.h().fusiones, fusionDe(rc))
	if todo {
		quedan = append(quedan, repetidas(q.fusiones, rc, ancho, alto)...)
	}
	return b, quedan, rc
}

// repetidas son las combinadas de un bloque en cada sitio en el que cae entero.
func repetidas(fs []Fusion, rc formula.Rect, ancho, alto int) []string {
	var out []string
	for _, f := range fs {
		for r := rc.R1; r <= rc.R2; r += alto {
			for c := rc.C1; c <= rc.C2; c += ancho {
				if u := (Fusion{C1: f.C1 + c, F1: f.F1 + r, C2: f.C2 + c, F2: f.F2 + r}); u.C2 <= rc.C2 && u.F2 <= rc.R2 {
					out = append(out, fusionARango(u))
				}
			}
		}
	}
	return out
}

// ---- rellenar arrastrando ----

// rellenarArrastrando lleva `de` a `a`, que está a uno de sus lados. En serie, como al
// arrastrar en Excel: dos números siguen su diferencia (con más, su recta), una fecha avanza
// un día, dos del mismo día del mes, los meses que las separan, y un día, un mes o un texto que
// acaba en número, el siguiente. Lo demás —un número suelto, las fórmulas, lo mezclado— y
// siempre sin `serie`, se copia en mosaico con sus referencias movidas. Las filas que no se ven
// ni se escriben ni gastan puesto.
func (l *Libro) rellenarArrastrando(de, a formula.Rect, serie bool, listas [][]string, filaOculta func(int) bool) *borrador {
	enFilas := a.R1 > de.R2 || a.R2 < de.R1
	r := arrastre{l: l, b: nuevoBorrador(), listas: listas, serie: serie, atras: a.R2 < de.R1 || a.C2 < de.C1}
	o1, o2, d1, d2, k1, k2 := de.C1, de.C2, a.C1, a.C2, a.R1, a.R2
	if enFilas {
		o1, o2, d1, d2, k1, k2 = de.R1, de.R2, a.R1, a.R2, a.C1, a.C2
		r.puestos = visiblesEntre(d1, d2, filaOculta)
	} else {
		r.puestos = visiblesEntre(d1, d2, nadie)
	}
	for i := o1; i <= o2; i++ {
		r.semillas = append(r.semillas, i)
	}
	if r.atras {
		slices.Reverse(r.puestos)
		slices.Reverse(r.semillas)
	}
	r.primera = o1
	for k := k1; k <= k2; k++ {
		switch {
		case enFilas:
			r.carril(func(i int) Celda { return Celda{C: k, F: i} })
		case !filaOculta(k):
			r.carril(func(i int) Celda { return Celda{C: i, F: k} })
		}
	}
	return r.b
}

type arrastre struct {
	l                 *Libro
	b                 *borrador
	listas            [][]string
	serie, atras      bool
	primera           int
	semillas, puestos []int
}

// carril rellena una columna, o una fila.
func (r *arrastre) carril(donde func(int) Celda) {
	h := r.l.h()
	var sale []string
	if r.serie {
		valores := mapear(r.semillas, func(i int) formula.Value {
			if k := donde(i); !esFormula(h.celdas[k]) {
				return r.l.Valor(k.C, k.F)
			}
			return nil
		})
		sale = serieArrastrada(valores, esFormatoDeFecha(h.formatoDe(donde(r.primera))), len(r.puestos), r.atras, r.listas)
	}
	for j, i := range r.puestos {
		a, de := donde(i), donde(r.semillas[j%len(r.semillas)])
		html := h.celdas[de]
		switch {
		case j >= len(sale):
			html = desplazarCelda(html, a.C-de.C, a.F-de.F)
		default:
			if _, texto := r.l.Valor(de.C, de.F).(string); texto {
				sale[j] = formula.TextoForzado(sale[j])
			}
			html = conTexto(html, sale[j])
		}
		r.b.celdas[a], r.b.formatos[a], r.b.estilos[a] = html, h.formatoDe(de), h.estilos[de]
	}
}

// ---- pegado especial ----

// Por qué no se pega o no se rellena.
const (
	errCombinadas = "merged"
	errVacio      = "empty"
	errSinRango   = "range"
	errSinSemilla = "seed"
)

// pegarEspecial pega lo copiado de `origen` en `ancla` como dice la orden. Las filas que
// esconde el filtro no se tocan (se cuentan en `saltadas`): escribir donde nadie mira es
// como se estropean los datos filtrados. Sobre celdas combinadas no se pega nada.
func (l *Libro) pegarEspecial(copiado [][]celdaCopia, origen, ancla Celda, o ordenPegado, filaOculta func(int) bool) (b *borrador, rc formula.Rect, saltadas int, codigo string) {
	filas := copiado
	if o.Transponer {
		filas = transponer(copiado, celdaCopia{})
	}
	ancho := anchoDe(filas)
	if ancho == 0 {
		return nil, rc, 0, errVacio
	}
	rc = acotado(formula.Rect{C1: ancla.C, R1: ancla.F, C2: ancla.C + ancho - 1, R2: ancla.F + len(filas) - 1})
	if l.hayCombinadas(rc) {
		return nil, rc, 0, errCombinadas
	}
	b = nuevoBorrador()
	for i, fila := range filas {
		f := ancla.F + i
		if f > rc.R2 {
			break
		}
		if filaOculta(f) {
			saltadas++
			continue
		}
		for j, x := range fila {
			c := ancla.C + j
			if c > rc.C2 {
				break
			}
			de := Celda{C: origen.C + j, F: origen.F + i}
			if o.Transponer {
				de = Celda{C: origen.C + i, F: origen.F + j}
			}
			l.pegarUna(b, x, de, Celda{C: c, F: f}, o)
		}
	}
	return b, rc, saltadas, ""
}

// pegarUna pone en el borrador lo que le toca a la celda `a` de lo copiado en `de`.
func (l *Libro) pegarUna(b *borrador, x celdaCopia, de, a Celda, o ordenPegado) {
	h := l.h()
	hay := h.celdas[a]
	if o.Que == "formats" {
		b.formatos[a] = x.num
		b.estilos[a] = estiloCopiado(estiloDe(x), h.estilos[a])
		if hay != "" {
			b.celdas[a] = vestirComo(hay, x.html)
		}
		return
	}
	texto := textoPlano(x.html)
	esF := o.Que != "values" && strings.HasPrefix(texto, "=")
	switch {
	case esF && o.Transponer:
		texto = formula.TransposeRefs(texto, de.C, de.F, a.C, a.F)
	case esF:
		texto = formula.ShiftRefs(texto, a.C-de.C, a.F-de.F)
	case o.Que == "values":
		texto = x.vale
	}
	switch {
	case o.Op != "":
		hayN := operandoPegado{Texto: textoPlano(hay)}
		if n, ok := l.Valor(a.C, a.F).(float64); ok {
			hayN.Num = &n
		}
		if nuevo, ok := operarCelda(hayN, operandoPegado{texto, x.valor}, o.Op); ok {
			b.celdas[a] = conTexto(hay, nuevo)
		}
	case o.Que == "all":
		p := leerCelda(x.html)
		if esF {
			p.dentro = escaparHTML(texto)
		}
		b.celdas[a], b.formatos[a], b.estilos[a] = p.html(), x.num, estiloDe(x)
	default:
		b.celdas[a] = conTexto(hay, texto)
	}
}

// ---- ordenar ----

// moverFilas lleva cada fila de `orden` a la de `destinos` que está en su mismo puesto, con
// sus celdas, su formato y su estilo. Las fórmulas se ajustan como si la fila se copiara
// allí: `=C2-B2` que baja a la 5 es `=C5-B5`. Con su texto tal cual restaría lo de otra fila.
func (l *Libro) moverFilas(rc formula.Rect, orden, destinos []int) *borrador {
	b, h := nuevoBorrador(), l.h()
	for i, de := range orden {
		if de == destinos[i] {
			continue
		}
		for c := rc.C1; c <= rc.C2; c++ {
			x, y := Celda{C: c, F: de}, Celda{C: c, F: destinos[i]}
			b.celdas[y] = formula.MoverConSuFila(h.celdas[x], destinos[i]-de, h.nombre)
			b.formatos[y], b.estilos[y] = h.formatoDe(x), h.estilos[x]
		}
	}
	return b
}

// moverColumnas es lo mismo con las columnas: ordenar de izquierda a derecha.
func (l *Libro) moverColumnas(rc formula.Rect, orden, destinos []int) *borrador {
	b, h := nuevoBorrador(), l.h()
	for i, de := range orden {
		if de == destinos[i] {
			continue
		}
		for f := rc.R1; f <= rc.R2; f++ {
			x, y := Celda{C: de, F: f}, Celda{C: destinos[i], F: f}
			b.celdas[y] = formula.MoverCelda(h.celdas[x], destinos[i]-de, 0, h.nombre)
			b.formatos[y], b.estilos[y] = h.formatoDe(x), h.estilos[x]
		}
	}
	return b
}

// dejarFilas deja en el rango solo las filas de `quedan`, arriba y en su orden, y vacía el
// resto.
func (l *Libro) dejarFilas(rc formula.Rect, quedan []int) *borrador {
	n := rc.R1 + len(quedan)
	b := l.moverFilas(rc, quedan, visiblesEntre(rc.R1, n-1, nadie))
	rango(rc.C1, n, rc.C2, rc.R2, func(k Celda) {
		b.celdas[k], b.formatos[k], b.estilos[k] = "", nil, Estilo{}
	})
	return b
}

// ---- series ----

// largoSerie es hasta dónde baja una serie que sale de una sola celda y tiene final.
const largoSerie = 100_000

// rellenarSerie rellena la selección siguiendo la serie que empieza en su primera celda:
// columna a columna, o fila a fila si solo hay una. De una celda suelta con final, hacia
// abajo hasta llegar a él. Lo que no se ve no se escribe ni gasta puesto. El formato es el
// de la primera celda (y el de fecha, si la serie es de fechas y no lo tenía).
func (l *Libro) rellenarSerie(rc formula.Rect, o ordenSerie, listas [][]string, filaOculta, colOculta func(int) bool) (b *borrador, out formula.Rect, codigo string) {
	porFila := rc.R1 == rc.R2 && rc.C1 != rc.C2
	suelta := rc.R1 == rc.R2 && rc.C1 == rc.C2
	if suelta && o.Hasta == nil {
		return nil, rc, errSinRango
	}
	ultima := rc.R2
	if suelta {
		ultima = min(MaxFilas, rc.R1+largoSerie) - 1
	}
	filas, cols := visiblesEntre(rc.R1, ultima, filaOculta), visiblesEntre(rc.C1, rc.C2, colOculta)
	puestos, carriles := filas, cols
	if porFila {
		puestos, carriles = cols, []int{rc.R1}
	}
	b, out = nuevoBorrador(), rc
	hechas := 0
	for _, k := range carriles {
		if len(puestos) == 0 {
			break
		}
		donde := func(p int) Celda {
			if porFila {
				return Celda{C: p, F: k}
			}
			return Celda{C: k, F: p}
		}
		n := l.rellenarCarril(b, donde, puestos, o, listas)
		if n == 0 {
			continue
		}
		hechas++
		if suelta {
			out.R2 = puestos[n-1]
		}
	}
	switch {
	case hechas == 0:
		return nil, rc, errSinSemilla
	case l.hayCombinadas(out):
		return nil, rc, errCombinadas
	}
	return b, out, ""
}

func visiblesEntre(a, z int, oculta func(int) bool) []int {
	var out []int
	for i := a; i <= z; i++ {
		if !oculta(i) {
			out = append(out, i)
		}
	}
	return out
}

// rellenarCarril escribe la serie de una columna (o de la única fila) y devuelve cuántos
// puestos ocupa, el primero incluido; 0 si su primera celda no da para ninguna.
func (l *Libro) rellenarCarril(b *borrador, donde func(int) Celda, puestos []int, o ordenSerie, listas [][]string) int {
	h, sem := l.h(), donde(puestos[0])
	v := l.Valor(sem.C, sem.F)
	fechas := esSerieDeFechas(o.Tipo)
	n, esNum := v.(float64)
	s, esTexto := v.(string)
	var textos []string
	switch {
	case o.Tipo == "text":
		if esTexto {
			textos = mapear(textosDeSerie(s, int(o.Paso), len(puestos), listas), formula.TextoForzado)
		}
	case !esNum && fechas && esTexto:
		n, esNum = fechaTecleada(s)
		fallthrough
	default:
		if esNum {
			textos = mapear(valoresDeSerie(n, o, len(puestos)), formula.FormatNumber)
		}
	}
	if len(textos) == 0 {
		return 0
	}
	fmtNum := h.formatoDe(sem)
	if fechas && fmtNum == nil {
		fmtNum = &FormatoNum{ID: "date"}
		// Un número suelto sin formato se vería como 46000 al lado de sus fechas.
		if _, numero := v.(float64); numero {
			b.formatos[sem] = fmtNum
		}
	}
	for i := 1; i < len(textos); i++ {
		a := donde(puestos[i])
		b.celdas[a] = conTexto(h.celdas[sem], textos[i])
		b.formatos[a] = fmtNum
		b.estilos[a] = estiloCopiado(h.estilos[sem], h.estilos[a])
	}
	return len(textos)
}

// ---- casillas ----

// restarRango es lo que queda de `a` al quitarle `q`: hasta cuatro rectángulos.
func restarRango(a, q formula.Rect) []formula.Rect {
	if q.C1 > a.C2 || q.C2 < a.C1 || q.R1 > a.R2 || q.R2 < a.R1 {
		return []formula.Rect{a}
	}
	r1, r2 := max(a.R1, q.R1), min(a.R2, q.R2)
	return slices.DeleteFunc([]formula.Rect{
		{C1: a.C1, R1: a.R1, C2: a.C2, R2: q.R1 - 1},
		{C1: a.C1, R1: q.R2 + 1, C2: a.C2, R2: a.R2},
		{C1: a.C1, R1: r1, C2: q.C1 - 1, R2: r2},
		{C1: q.C2 + 1, R1: r1, C2: a.C2, R2: r2},
	}, func(x formula.Rect) bool { return x.C1 > x.C2 || x.R1 > x.R2 })
}

// comoRef es el rango en A1: «B2» o «B2:C9».
func comoRef(rc formula.Rect) string {
	if rc.C1 == rc.C2 && rc.R1 == rc.R2 {
		return Ref(rc.C1, rc.R1)
	}
	return Ref(rc.C1, rc.R1) + ":" + Ref(rc.C2, rc.R2)
}

// conCasillas son las validaciones con casillas en el rango, o sin ellas si la celda activa
// ya la tenía; de una validación mayor se quita solo lo elegido. Lo escrito se queda:
// VERDADERO y FALSO siguen siendo datos.
func conCasillas(vs []Validacion, rc formula.Rect, tenia bool) []Validacion {
	var out []Validacion
	for _, v := range vs {
		a, ok := formula.ParseRangeRef(v.Rango)
		if v.Tipo != "checkbox" || !ok {
			out = append(out, v)
			continue
		}
		for _, x := range restarRango(a, rc) {
			v.Rango = comoRef(x)
			out = append(out, v)
		}
	}
	if tenia {
		return out
	}
	return append(out, Validacion{Rango: comoRef(rc), Tipo: "checkbox", Estrict: true})
}

// PonerCasillas pone casillas en el rango, o las quita si la celda `ancla` ya la tenía.
func (l *Libro) PonerCasillas(rc formula.Rect, ancla Celda) {
	nuevas := conCasillas(l.h().validaciones, rc, l.esCasilla(ancla.C, ancla.F))
	l.anotar()
	l.version++
	l.h().validaciones = nuevas
}

// esCasilla dice si la celda de la hoja activa es una casilla.
func (l *Libro) esCasilla(c, f int) bool {
	v := l.validacionEn(c, f)
	return v != nil && v.Tipo == "checkbox"
}

// AlternarCasillas marca o desmarca esas casillas, todas a la vez y en un paso: si alguna
// está sin marcar, se marcan.
func (l *Libro) AlternarCasillas(celdas []Celda) {
	marcada := func(k Celda) bool { return strings.EqualFold(l.Crudo(k.C, k.F), "TRUE") }
	nuevo := "FALSE"
	if slices.ContainsFunc(celdas, func(k Celda) bool { return !marcada(k) }) {
		nuevo = "TRUE"
	}
	textos := make(map[Celda]string, len(celdas))
	for _, k := range celdas {
		textos[k] = nuevo
	}
	l.EscribirVarias(textos)
}
