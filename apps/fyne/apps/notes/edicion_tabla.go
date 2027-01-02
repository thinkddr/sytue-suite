// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// LAS ÓRDENES DE TABLA del editor: el botón «Tabla» (`insertarTabla` de RichText.tsx) y
// la barra que sale con el cursor en una celda, que son las funciones de
// `packages/ui/src/browser/tabla.ts` —las mismas que usa el redactor de Mail—.
//
// Cada orden rehace la tabla entera en una `Tabla` NUEVA (las fotos de deshacer
// comparten la vieja) y deja el cursor en la misma celda, que es lo que hace el
// navegador al tocar el DOM sin mover la selección.

// Los estilos que la barra de la web escribe en línea: `ESTILO_CELDA` de tabla.ts y el
// de la tabla de `insertarTabla`. El servicio los quita al guardar (ver tabla.go).
const (
	EstiloCelda      = "border: 1px solid #d4d0c8; padding: 6px 8px"
	EstiloTablaNueva = "border-collapse: collapse; width: 100%"
)

// TablaDeCorreo es el valor con que el redactor de Mail pide su tabla (la orden «tabla»).
const TablaDeCorreo = "correo"

// Las órdenes de la barra de tabla, con su clave de catálogo, en el orden de la web.
var OrdenesTabla = []struct{ Orden, Clave string }{
	{"filaEncima", "editor.rowAbove"},
	{"filaDebajo", "editor.rowBelow"},
	{"colAntes", "editor.colBefore"},
	{"colDespues", "editor.colAfter"},
	{"borrarFila", "editor.rowDelete"},
	{"borrarCol", "editor.colDelete"},
	{"borrarTabla", "editor.tableDelete"},
}

// celdaVacia son los bloques de una celda nueva: `&nbsp;` para que no se colapse.
func celdaVacia() []Bloque {
	return []Bloque{{Tipo: Parrafo, Tramos: []Tramo{{Texto: "\u00a0"}}}}
}

func celdaNueva() CeldaTabla {
	return CeldaTabla{Atributos: []html.Attribute{{Key: "style", Val: EstiloCelda}}}
}

// InsertarTabla mete en el cursor la tabla de una nota, de filas × columnas con la primera de
// cabecera, y detrás un párrafo vacío; el cursor va a la primera celda (`insertarTabla` de
// RichText.tsx). Sin estilos: el servicio no los guarda, y los bordes y la cabecera los pinta la
// prosa. Dentro de una celda no hace nada: una tabla anidada no se edita (va opaca, ver
// documento.go), y meter algo que no se puede rellenar es peor que no meterlo.
func (d *Documento) InsertarTabla(p Pos, filas, columnas int) Pos {
	if len(d.Bloques) > 0 && d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	t := &Tabla{Filas: make([]FilaTabla, filas)}
	for f := range t.Filas {
		t.Filas[f] = FilaTabla{Seccion: "tbody", Celdas: make([]CeldaTabla, columnas)}
	}
	ponerCabeceraFila(t.Filas, true)
	return Pos{d.ponerConParrafo(p, aplanar(t, nil)), 0}
}

// insertarTablaDeCorreo es la del redactor de Mail (`insertarTabla` de RichTextEditor.tsx): con
// los estilos en línea, que en un correo no hay hoja que valga, y el cursor en el párrafo de
// detrás, que es donde lo deja el `insertHTML` del navegador.
func (d *Documento) insertarTablaDeCorreo(p Pos, filas, columnas int) Pos {
	if len(d.Bloques) > 0 && d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	t := &Tabla{Atributos: []html.Attribute{{Key: "style", Val: EstiloTablaNueva}}}
	celdas := make([][][]Bloque, filas)
	for f := range filas {
		fila := FilaTabla{Seccion: "tbody", Nueva: f == 0}
		for range columnas {
			fila.Celdas = append(fila.Celdas, celdaNueva())
			celdas[f] = append(celdas[f], celdaVacia())
		}
		t.Filas = append(t.Filas, fila)
	}
	tabla := aplanar(t, celdas)
	return Pos{d.ponerConParrafo(p, tabla) + len(tabla), 0}
}

// ponerConParrafo mete unos bloques (una tabla, unas columnas) en el cursor y detrás un
// párrafo vacío, como el `insertHTML` del navegador: en el sitio de un bloque vacío o,
// si no, partiendo el del cursor. Devuelve dónde empiezan.
func (d *Documento) ponerConParrafo(p Pos, nuevos []Bloque) int {
	parrafo := Bloque{Tipo: Parrafo, Etiqueta: "p"}
	if len(d.Bloques) == 0 {
		d.Bloques = slices.Concat(nuevos, []Bloque{parrafo})
		return 0
	}
	actual := d.Bloques[p.B]
	parrafo.Caja = actual.Caja
	for i := range nuevos {
		if !nuevos[i].Celda.Tabla.EsColumnas() {
			nuevos[i].Caja = actual.Caja // en un panel, la tabla es del panel
		}
	}
	if vacio(actual) {
		d.Bloques = slices.Concat(d.Bloques[:p.B], nuevos, []Bloque{parrafo}, d.Bloques[p.B+1:])
		return p.B
	}
	q := d.Partir(p)
	if vacio(d.Bloques[q.B]) {
		d.Bloques[q.B] = parrafo // al final de la línea, el que nace es el de detrás
		d.Bloques = slices.Insert(d.Bloques, q.B, nuevos...)
	} else {
		d.Bloques = slices.Insert(d.Bloques, q.B, append(nuevos, parrafo)...)
	}
	return q.B
}

// vacio dice si en un bloque escribible no hay nada escrito.
func vacio(b Bloque) bool {
	return b.Tipo != Regla && b.Tipo != BloqueOpaco &&
		strings.TrimSpace(strings.ReplaceAll(b.Texto(), "\u00a0", " ")) == ""
}

// aplanar son los bloques de una tabla, fila por fila y celda por celda, cada uno con su
// `Celda`. Una celda sin bloques recibe uno vacío: sin él no habría dónde poner el cursor.
func aplanar(t *Tabla, celdas [][][]Bloque) []Bloque {
	var out []Bloque
	// La caja en la que está una tabla es de toda ella: también de las celdas que nacen.
	var caja *Caja
	if !t.EsColumnas() {
		for _, fila := range celdas {
			for _, bs := range fila {
				if len(bs) > 0 {
					caja = cmp.Or(caja, bs[0].Caja)
				}
			}
		}
	}
	for f, fila := range t.Filas {
		for c := range fila.Celdas {
			var bs []Bloque
			if f < len(celdas) && c < len(celdas[f]) {
				bs = celdas[f][c]
			}
			if len(bs) == 0 {
				bs = []Bloque{{Tipo: Parrafo}}
			}
			for _, b := range bs {
				b.Celda = Celda{Tabla: t, Fila: f, Col: c}
				if !t.EsColumnas() {
					b.Caja = caja
				}
				out = append(out, b)
			}
		}
	}
	return out
}

// rangoTabla son los bloques [i, j) de la tabla del bloque `b`.
func (d *Documento) rangoTabla(b int) (int, int) {
	t := d.Bloques[b].Celda.Tabla
	i, j := b, b+1
	for i > 0 && d.Bloques[i-1].Celda.Tabla == t {
		i--
	}
	for j < len(d.Bloques) && d.Bloques[j].Celda.Tabla == t {
		j++
	}
	return i, j
}

// desplegar son los bloques de la tabla por fila y celda.
func (d *Documento) desplegar(i, j int) [][][]Bloque {
	t := d.Bloques[i].Celda.Tabla
	celdas := make([][][]Bloque, len(t.Filas))
	for f := range t.Filas {
		celdas[f] = make([][]Bloque, len(t.Filas[f].Celdas))
	}
	for _, b := range d.Bloques[i:j] {
		if f, c := b.Celda.Fila, b.Celda.Col; f < len(celdas) && c < len(celdas[f]) {
			celdas[f][c] = append(celdas[f][c], b)
		}
	}
	return celdas
}

// EditarTabla aplica una de OrdenesTabla a la tabla del cursor y devuelve dónde queda.
// Fuera de una tabla no hace nada.
//
//nolint:gocognit,gocyclo // Las órdenes de tabla comparten cursor y estructura, separarlas duplica invariantes.
func (d *Documento) EditarTabla(orden string, p Pos) Pos {
	if len(d.Bloques) == 0 || !d.Bloques[p.B].Celda.EnTabla() || d.Bloques[p.B].Celda.Tabla.EsColumnas() {
		return p
	}
	en := d.Bloques[p.B].Celda
	i, j := d.rangoTabla(p.B)
	k := p.B // qué bloque de su celda es el del cursor, para volver a él
	for k > i && d.Bloques[k-1].Celda == en {
		k--
	}
	dentro := p.B - k
	viejas := en.Tabla.Filas
	filas := make([]FilaTabla, len(viejas))
	for f, fila := range viejas {
		fila.Celdas = slices.Clone(fila.Celdas)
		filas[f] = fila
	}
	celdas := d.desplegar(i, j)
	f, c := en.Fila, en.Col
	// La celda del cursor, para encontrarla donde quede: con celdas combinadas una orden
	// puede llevarla a otra fila (borrar la fila donde empieza) o a otro índice.
	marca := primerBloque(celdas[f][c])
	vieja := en.Tabla
	cursor := rejillaDe(vieja).de(f, c)
	ok := true
	switch orden {
	case "filaEncima":
		filas, celdas, ok = insertarFila(vieja, filas, celdas, cursor.fila, filas[f])
		if ok {
			// La nueva pasa a abrir la sección si la de encima la abría.
			filas[cursor.fila].Nueva, filas[cursor.fila+1].Nueva = filas[cursor.fila+1].Nueva, false
		}
	case "filaDebajo":
		// Debajo de la ÚLTIMA fila de la celda: debajo de la primera partiría la combinada.
		filas, celdas, ok = insertarFila(vieja, filas, celdas, cursor.fila+cursor.filas, filas[f])
	case "colAntes":
		filas, celdas, ok = insertarColumna(filas, celdas, cursor.col)
	case "colDespues":
		filas, celdas, ok = insertarColumna(filas, celdas, cursor.col+cursor.cols)
	case "borrarFila":
		// La última fila se lleva la tabla: una sin filas no se ve ni se alcanza.
		if len(filas) <= 1 {
			return d.quitarTabla(i, j)
		}
		if filas[f].Nueva && f+1 < len(filas) && !filas[f+1].Nueva {
			filas[f+1].Nueva = true
		}
		filas, celdas = borrarFila(vieja, filas, celdas, f)
		dentro = 0
	case "borrarCol":
		if rejillaDe(vieja).ancho <= 1 {
			return d.quitarTabla(i, j)
		}
		filas, celdas = borrarColumna(vieja, filas, celdas, cursor.col)
		// Una fila que se queda sin celdas propias (todo lo tapaba una de arriba) sobra:
		// se quita como una fila, encogiendo lo que la cruza.
		for f := 0; f < len(filas); f++ {
			if len(filas[f].Celdas) == 0 && len(filas) > 1 {
				filas, celdas = borrarFila(&Tabla{Filas: filas}, filas, celdas, f)
				f--
			}
		}
		dentro = 0
	case "borrarTabla":
		return d.quitarTabla(i, j)
	default:
		return p
	}
	if !ok {
		return p
	}
	t := &Tabla{Atributos: en.Tabla.Atributos, Filas: filas}
	nuevos := aplanar(t, celdas)
	d.Bloques = slices.Concat(d.Bloques[:i], nuevos, d.Bloques[j:])
	// Vuelta a la celda del cursor o, si se fue, a la que quede en su sitio.
	if g, k, esta := buscarCelda(celdas, marca); esta {
		f, c = g, k
	} else {
		f = min(f, len(filas)-1)
		c = max(0, min(c, len(filas[f].Celdas)-1))
	}
	for k := i; k < i+len(nuevos); k++ {
		if b := d.Bloques[k]; b.Celda.Fila == f && b.Celda.Col == c {
			k += min(dentro, len(celdas[f][c])-1)
			if dentro == 0 || k != p.B {
				return Pos{k, min(p.O, largo(d.Bloques[k]))}
			}
			return Pos{k, p.O}
		}
	}
	return Pos{i, 0}
}

// ---- La rejilla ----
//
// Las órdenes de fila y columna miran la tabla como la pinta el navegador, por RANURAS,
// y no por el índice de cada celda en su fila. Por índice, con celdas combinadas, una
// fila nueva salía con menos columnas que las demás, borrar la fila donde empieza un
// `rowspan` corría hacia la izquierda la fila de debajo, y una columna nueva caía en un
// sitio distinto en cada fila: la tabla quedaba dentada. tabla.ts hace lo mismo en la web.

// enRejilla es una celda en la rejilla: su fila y su índice en ella, la ranura donde
// empieza y cuántas filas y columnas ocupa (el `rowspan`, recortado al final de la tabla,
// como lo recorta el navegador).
type enRejilla struct{ fila, celda, col, filas, cols int }

// rejilla son las celdas de una tabla en la rejilla, fila a fila y de izquierda a
// derecha, y su ancho en ranuras.
type rejilla struct {
	celdas []enRejilla
	ancho  int
}

func rejillaDe(t *Tabla) rejilla {
	var r rejilla
	pos := ranuras(t)
	for f, fila := range t.Filas {
		for c, celda := range fila.Celdas {
			e := enRejilla{f, c, pos[f][c], min(tramo(celda, "rowspan"), len(t.Filas)-f), tramo(celda, "colspan")}
			r.ancho = max(r.ancho, e.col+e.cols)
			r.celdas = append(r.celdas, e)
		}
	}
	return r
}

// de es la celda (f, c) en la rejilla.
func (r rejilla) de(f, c int) enRejilla {
	for _, e := range r.celdas {
		if e.fila == f && e.celda == c {
			return e
		}
	}
	return enRejilla{fila: f, celda: c, filas: 1, cols: 1}
}

// insertarFila mete una fila en `donde` con una celda nueva en cada ranura que quede
// libre: las celdas de arriba que cruzan el hueco crecen una fila y la tapan. Si alguna
// pasaría del tope del saneador, no hace nada (false): recortada al guardar, dejaría la
// tabla dentada.
func insertarFila(t *Tabla, filas []FilaTabla, celdas [][][]Bloque, donde int, como FilaTabla) ([]FilaTabla, [][][]Bloque, bool) {
	r := rejillaDe(t)
	tapada := make([]bool, r.ancho)
	for _, e := range r.celdas {
		if e.fila < donde && e.fila+e.filas > donde {
			if e.filas+1 > MaxRowspan {
				return filas, celdas, false
			}
			filas[e.fila].Celdas[e.celda] = conTramo(filas[e.fila].Celdas[e.celda], "rowspan", e.filas+1)
			for k := e.col; k < e.col+e.cols; k++ {
				tapada[k] = true
			}
		}
	}
	fila := FilaTabla{Seccion: como.Seccion, AtributosSeccion: como.AtributosSeccion}
	var nuevas [][]Bloque
	for k := range r.ancho {
		if !tapada[k] {
			fila.Celdas = append(fila.Celdas, celdaNueva())
			nuevas = append(nuevas, celdaVacia())
		}
	}
	return slices.Insert(filas, donde, fila), slices.Insert(celdas, donde, nuevas), true
}

// borrarFila quita la fila `f`: las celdas de arriba que la cruzan pierden una fila, y
// las que empiezan en ella y ocupan más bajan a la siguiente, en su ranura y con lo que
// llevan dentro, con una fila menos.
func borrarFila(t *Tabla, filas []FilaTabla, celdas [][][]Bloque, f int) ([]FilaTabla, [][][]Bloque) {
	r := rejillaDe(t)
	pos := ranuras(t)
	bajadas := 0
	for _, e := range r.celdas {
		switch {
		case e.fila < f && e.fila+e.filas > f:
			filas[e.fila].Celdas[e.celda] = conTramo(filas[e.fila].Celdas[e.celda], "rowspan", e.filas-1)
		case e.fila == f && e.filas > 1:
			// Delante de la primera de la fila de debajo que empiece más a la derecha;
			// las bajadas antes que ella, más a la izquierda, ya están puestas.
			donde := bajadas
			for _, col := range pos[f+1] {
				if col < e.col {
					donde++
				}
			}
			celda := conTramo(filas[f].Celdas[e.celda], "rowspan", e.filas-1)
			filas[f+1].Celdas = slices.Insert(filas[f+1].Celdas, donde, celda)
			celdas[f+1] = slices.Insert(celdas[f+1], donde, celdas[f][e.celda])
			bajadas++
		}
	}
	return slices.Delete(filas, f, f+1), slices.Delete(celdas, f, f+1)
}

// insertarColumna mete una columna en la ranura `g`. Primero nivela las filas cortas
// (con celdas nuevas en las ranuras que les faltan, que van al final porque el
// navegador las llena por orden); después, las celdas que cruzan el hueco crecen una
// columna y las demás filas reciben una celda nueva en su sitio. Con el tope de
// `colspan` pasado, no hace nada (false).
func insertarColumna(filas []FilaTabla, celdas [][][]Bloque, g int) ([]FilaTabla, [][][]Bloque, bool) {
	r := rejillaDe(&Tabla{Filas: filas})
	cubre := make([]int, len(filas))
	for _, e := range r.celdas {
		for df := range e.filas {
			cubre[e.fila+df] += e.cols
		}
	}
	for f := range filas {
		for ; cubre[f] < r.ancho; cubre[f]++ {
			filas[f].Celdas = append(filas[f].Celdas, celdaNueva())
			celdas[f] = append(celdas[f], celdaVacia())
		}
	}
	nivelada := &Tabla{Filas: filas}
	r, pos := rejillaDe(nivelada), ranuras(nivelada)
	hecha := make([]bool, len(filas))
	for _, e := range r.celdas {
		if e.col < g && e.col+e.cols > g {
			if e.cols+1 > MaxColspan {
				return filas, celdas, false
			}
			filas[e.fila].Celdas[e.celda] = conTramo(filas[e.fila].Celdas[e.celda], "colspan", e.cols+1)
			for df := range e.filas {
				hecha[e.fila+df] = true
			}
		}
	}
	for f := range filas {
		if hecha[f] {
			continue
		}
		donde := 0
		for _, col := range pos[f] {
			if col < g {
				donde++
			}
		}
		filas[f].Celdas = slices.Insert(filas[f].Celdas, donde, celdaNueva())
		celdas[f] = slices.Insert(celdas[f], donde, celdaVacia())
	}
	return filas, celdas, true
}

// borrarColumna quita la ranura `g`: las celdas que la ocupan con más columnas pierden
// una, y las que solo ocupan esa se van (con todas sus filas).
func borrarColumna(t *Tabla, filas []FilaTabla, celdas [][][]Bloque, g int) ([]FilaTabla, [][][]Bloque) {
	r := rejillaDe(t)
	// De atrás adelante: así quitar una no mueve el índice de las que quedan por mirar.
	for _, e := range slices.Backward(r.celdas) {
		if e.col > g || e.col+e.cols <= g {
			continue
		}
		if e.cols > 1 {
			filas[e.fila].Celdas[e.celda] = conTramo(filas[e.fila].Celdas[e.celda], "colspan", e.cols-1)
			continue
		}
		filas[e.fila].Celdas = slices.Delete(filas[e.fila].Celdas, e.celda, e.celda+1)
		celdas[e.fila] = slices.Delete(celdas[e.fila], e.celda, e.celda+1)
	}
	return filas, celdas
}

// primerBloque es la seña de una celda: la dirección de su primer bloque, que no cambia
// aunque la celda cambie de fila o de índice. Nil si no tiene.
func primerBloque(bs []Bloque) *Bloque {
	if len(bs) == 0 {
		return nil
	}
	return &bs[0]
}

// buscarCelda es dónde quedó la celda de seña `marca`.
func buscarCelda(celdas [][][]Bloque, marca *Bloque) (int, int, bool) {
	if marca == nil {
		return 0, 0, false
	}
	for f, fila := range celdas {
		for c, bs := range fila {
			if primerBloque(bs) == marca {
				return f, c, true
			}
		}
	}
	return 0, 0, false
}

// quitarTabla borra la tabla entera y deja el cursor en lo que venía detrás, o en lo de
// delante si era lo último.
func (d *Documento) quitarTabla(i, j int) Pos {
	d.Bloques = slices.Delete(d.Bloques, i, j)
	switch {
	case i < len(d.Bloques):
		return Pos{i, 0}
	case i > 0:
		return Pos{i - 1, largo(d.Bloques[i-1])}
	}
	return Pos{}
}

// acomodar prepara lo que se pega para el sitio de `destino`: todo pasa a ser de su celda y de
// su caja, y lo que allí el modelo no lleva —una tabla dentro de otra, unas columnas o un panel
// dentro de una celda o de otro panel— va entero como bloque opaco, que es como se lee
// (documento.go). Aplanado, sus bloques partirían lo de fuera en dos.
func acomodar(bloques []Bloque, destino Bloque) []Bloque {
	celda, caja := destino.Celda, destino.Caja
	var out []Bloque
	for i := 0; i < len(bloques); i++ {
		if j, escribir := corrida(bloques, i); escribir != nil {
			out = append(out, acomodarCorrida(slices.Clone(bloques[i:j]), destino, escribir)...)
			i = j - 1
			continue
		}
		b := bloques[i]
		b.Celda, b.Caja = celda, caja
		if caja != nil && b.Tipo == Parrafo && b.Etiqueta == "" && !celda.EnTabla() {
			b.Etiqueta = "p"
		}
		out = append(out, b)
	}
	return out
}

// acomodarCorrida es lo mismo con los bloques de UNA tabla, de unas columnas o de una caja.
func acomodarCorrida(run []Bloque, destino Bloque, escribir func(*strings.Builder, []Bloque)) []Bloque {
	celda, caja := destino.Celda, destino.Caja
	switch {
	case run[0].Celda.Tabla.EsColumnas():
		if !celda.EnTabla() && caja == nil {
			return run
		}
		return []Bloque{opaco(run, destino, opacoColumnas, escribir)}
	case run[0].Caja != nil:
		conTabla := slices.ContainsFunc(run, func(b Bloque) bool { return b.Celda.EnTabla() })
		if caja != nil || celda.EnTabla() && (!celda.Tabla.EsColumnas() || conTabla) {
			return []Bloque{opaco(run, destino, opacoSuelto, escribir)}
		}
		if celda.EnTabla() {
			for k := range run {
				run[k].Celda = celda
			}
		}
		return run
	case celda.EnTabla():
		return []Bloque{opaco(run, destino, "table", escribir)}
	default:
		for k := range run {
			run[k].Caja = caja
		}
		return run
	}
}

// opaco guarda unos bloques tal como se escriben en uno solo, en el sitio de `destino`.
func opaco(run []Bloque, destino Bloque, etiqueta string, escribir func(*strings.Builder, []Bloque)) Bloque {
	var h strings.Builder
	escribir(&h, run)
	texto := make([]string, len(run))
	for i, b := range run {
		texto[i] = b.Texto()
	}
	return Bloque{
		Tipo: BloqueOpaco, Etiqueta: etiqueta, Crudo: h.String(), Celda: destino.Celda, Caja: destino.Caja,
		Tramos: []Tramo{{Texto: strings.Join(texto, " ")}},
	}
}
