// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Cambiar el texto de una página en su sitio.
//
// Un renglón que solo se mueve, crece o cambia de color se queda con sus operadores, con
// otra matriz delante. Uno que se compone de nuevo se escribe en lugar del primero de los
// suyos —dentro de su mismo contenido marcado y con lo mismo encima y debajo— y detrás se
// deja todo como estaba: la fuente, el color y el punto en que seguía la línea. El que se
// sale de lo que deja ver su recorte se pinta fuera de él, como una imagen
// (pdfimagenescambiar.go).

// CambioDeTextoPuesto es lo que se le hace a un bloque de texto, o a varios a la vez.
type CambioDeTextoPuesto struct {
	Pagina int `json:"pagina"`
	// Paginas dice en qué página está cada uno de IDs cuando pertenecen a páginas distintas
	// (por ejemplo, al enlazar textos entre páginas). Vacío significa que todos son de Pagina.
	Paginas []int    `json:"paginas,omitempty"`
	IDs     []string `json:"ids"`
	// Texto es el nuevo, de un solo bloque, con un salto de línea entre párrafos.
	Texto *string `json:"texto,omitempty"`
	// Mover son los puntos que se corre, en la página.
	Mover [2]float64 `json:"mover"`
	// Ancho es el nuevo de su columna: se vuelven a repartir los renglones.
	Ancho float64 `json:"ancho,omitempty"`
	// Alinear es «izquierda», «centro», «derecha» o «justificado».
	Alinear string `json:"alinear,omitempty"`
	// Cómo se ven las letras. Fuente es «sans» o «remate»; sin ella, la que tenga.
	Tamano  float64 `json:"tamano,omitempty"`
	Color   string  `json:"color,omitempty"`
	Negrita *bool   `json:"negrita,omitempty"`
	Cursiva *bool   `json:"cursiva,omitempty"`
	Fuente  string  `json:"fuente,omitempty"`
	// Subrayado y Tachado ponen o quitan la raya (pdftextorayas.go).
	Subrayado *bool `json:"subrayado,omitempty"`
	Tachado   *bool `json:"tachado,omitempty"`
	// Posicion es «superindice», «subindice» o «normal», de una parte del texto.
	Posicion string `json:"posicion,omitempty"`
	// Lista pone delante de cada párrafo una viñeta o un número como ese, o los quita con «no»
	// (pdftextolistas.go).
	Lista string `json:"lista,omitempty"`
	EspaciadoDeTexto
	// Desde y Hasta dicen a qué caracteres del texto les cambia la letra, si no es a todos.
	Desde  int  `json:"desde,omitempty"`
	Hasta  int  `json:"hasta,omitempty"`
	Quitar bool `json:"quitar,omitempty"`
	// Hacer es lo que se hace con los bloques enteros en vez de cambiar su letra o su sitio:
	// «trazar» (pdftrazar.go), «unir», «partir», «enlazar» o «soltar» (pdftextounir.go).
	Hacer string `json:"hacer,omitempty"`
	// En son los caracteres del texto por los que se parte.
	En []int `json:"en,omitempty"`
}

// TextoNuevo es un bloque de texto que se añade a una página.
type TextoNuevo struct {
	Pagina int `json:"pagina"`
	// Rect es su caja: el texto empieza en la esquina de arriba a la izquierda, según se ve
	// la hoja, y ocupa lo ancho. Sin anchura, hasta el borde de la hoja.
	Rect    [4]float64 `json:"rect"`
	Texto   string     `json:"texto"`
	Tamano  float64    `json:"tamano"`
	Color   string     `json:"color,omitempty"`
	Negrita bool       `json:"negrita,omitempty"`
	Cursiva bool       `json:"cursiva,omitempty"`
	Fuente  string     `json:"fuente,omitempty"`
	Alinear string     `json:"alinear,omitempty"`

	Subrayado bool   `json:"subrayado,omitempty"`
	Tachado   bool   `json:"tachado,omitempty"`
	Lista     string `json:"lista,omitempty"`
	EspaciadoDeTexto
}

// Lo que se hace con los bloques enteros.
const hacerTrazar = "trazar"

const (
	maxCortes        = 1000
	minTamanoDeTexto = 1
	maxTamanoDeTexto = 2000
	maxTextoNuevo    = 100000
	// interlineadoNuevo es el de un texto que se añade, en em.
	interlineadoNuevo = 1.2
)

var errTextoPerdido = inputError("That text is no longer in the document.")

// errSoloMover: su texto no se puede reescribir.
var errSoloMover = inputError("The letters of that text cannot be changed; it can be moved, resized, recoloured or removed.")

// paginaDeTexto guarda los bloques, tapas, rayas y cambios pendientes de una página.
type paginaDeTexto struct {
	num      int
	p        PDFPagina
	cambios  cambiosDeNivel
	tapas    []tapa
	rayas    []*rayaSuelta
	todos    []*bloqueDeTexto
	ts       []*textoMostrado
	muestras *muestrasDePagina
	numeros  int64
	global   bool
}

func (d *PDFDoc) leerPaginaDeTexto(pagina int, pintar, conTapas, conMuestras bool) (*paginaDeTexto, error) {
	p, err := d.Pagina(pagina)
	if err != nil {
		return nil, err
	}
	var contenido []byte
	if pintar {
		contenido, err = d.contenidoParaPintar(p)
	} else {
		contenido, err = d.contenidoDePagina(p)
	}
	if err != nil {
		return nil, err
	}
	pag := &paginaDeTexto{num: pagina, p: p, cambios: cambiosDeNivel{}}
	lector := &lectorDeTexto{pagina: pagina, rayas: &pag.rayas}
	if conTapas {
		lector.tapas = &pag.tapas
	}
	if conMuestras {
		pag.muestras = &muestrasDePagina{}
		lector.muestras = pag.muestras
	}
	ts := d.leerTextos(p, contenido, lector)
	pag.numeros = numerosPuestos(ts)
	for _, x := range ts {
		if x.bloque != 0 {
			_, props := x.apuntado()
			if g, _ := props["Global"].(bool); g {
				pag.global = true
				break
			}
		}
	}
	pag.ts = slices.DeleteFunc(ts, func(x *textoMostrado) bool { return !x.seVe(p) })
	pag.todos = conSusRayas(enBloques(enRenglones(pag.ts)), pag.rayas)
	return pag, nil
}

// cargarGlobales lee también las demás páginas que llevan cadenas /Global para armar la cadena
// completa entre páginas.
func (d *PDFDoc) cargarGlobales(pags map[int]*paginaDeTexto, pintar, conTapas bool) {
	for i := range d.NumPaginas() {
		if pags[i] != nil {
			continue
		}
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		var contenido []byte
		if pintar {
			contenido, err = d.contenidoParaPintar(p)
		} else {
			contenido, err = d.contenidoDePagina(p)
		}
		if err != nil || !bytes.Contains(contenido, []byte("/Global")) {
			continue
		}
		if pag, err := d.leerPaginaDeTexto(i, pintar, conTapas, false); err == nil {
			pags[i] = pag
		}
	}
	var todos []*bloqueDeTexto
	for _, pag := range pags {
		todos = append(todos, pag.todos...)
	}
	enCadenasGlobales(todos)
}

// TextosDeLaPagina son los bloques de texto que se ven en una página, contada desde cero, en
// el orden en que se pintan.
func (d *PDFDoc) TextosDeLaPagina(pagina int) ([]TextoDePagina, error) {
	pag, err := d.leerPaginaDeTexto(pagina, true, false, false)
	if err != nil {
		return nil, err
	}
	if pag.global {
		d.cargarGlobales(map[int]*paginaDeTexto{pagina: pag}, true, false)
	}
	out := []TextoDePagina{}
	for _, b := range pag.todos {
		t := b.descrito(pag.p, pagina)
		if c := b.enlace; c != nil {
			t.Cadena, t.Lugar = c.bloques[0].id(), slices.Index(c.bloques, b)+1
			if p0 := c.bloques[0].pagina; p0 != pagina {
				t.PaginaCadena = &p0
			}
		}
		out = append(out, t)
	}
	slices.SortStableFunc(out, func(x, y TextoDePagina) int { return compararCaminos(x.ID, y.ID) })
	return out, nil
}

// TextosDeLasPaginas son los de varias. Una que no se puede leer no tiene ninguno.
func (d *PDFDoc) TextosDeLasPaginas(paginas []int) []TextoDePagina {
	out := []TextoDePagina{}
	for _, i := range paginas {
		if ts, err := d.TextosDeLaPagina(i); err == nil {
			out = append(out, ts...)
		}
	}
	return out
}

func (b *bloqueDeTexto) id() string {
	id := b.renglones[0].ops[0].ruta()
	for _, r := range b.renglones {
		for _, x := range r.ops {
			if otro := x.ruta(); compararCaminos(otro, id) < 0 {
				id = otro
			}
		}
	}
	return id
}

func (b *bloqueDeTexto) descrito(p PDFPagina, pagina int) TextoDePagina {
	us, _ := b.unidades()
	primero, ultimo := b.renglones[0], b.ultimo()
	a0, a1 := b.izquierda, b.derecha
	b0, _ := ultimo.dominante.alto()
	_, b1 := primero.dominante.alto()
	b0, b1 = ultimo.b+b0, primero.b+b1
	e := b.dominante
	t := TextoDePagina{
		ID: b.id(), Pagina: pagina, Texto: textoDeUnidades(us),
		Rect:  cajaDePuntos(esquinasDelRenglon(b.cx, b.sy, a0, b0, a1, b1)),
		Ancho: a1 - a0, Alto: b1 - b0, Giro: giroEnLaHoja(p, b.cx, b.sy),
		Tamano: b.em, Interlineado: b.interlineado, Color: e.colorHex, Fuente: sinPrefijo(e.fuente.nombreBase),
		Negrita: e.fuente.negrita, Cursiva: e.fuente.italica, Remate: e.fuente.conRemate, AnchoFijo: e.fuente.deAnchoFijo,
		Alinear: b.alinear, SoloMover: b.soloMover, Tramos: b.tramosDe(us),
		EntreParrafos: aDosCifras(b.espaciado.parrafos), EntrePalabras: aDosCifras(b.espaciado.palabras),
		Subrayado: b.rayado(rayaDebajo), Tachado: b.rayado(rayaEnMedio),
	}
	t.Lista = listaDe(t.Texto)
	t.EntreLetras, t.AnchoLetra = b.espaciadoDe(e)
	return t
}

// tramosDe es cómo va cada parte del texto. Lo que no es una letra va como lo de delante, salvo si
// lo subrayan o lo tachan.
func (b *bloqueDeTexto) tramosDe(us []unidad) []TramoDeTexto {
	var out []TramoDeTexto
	for i, u := range us {
		if u.letra < 0 || u.r == ' ' || u.r == '\t' {
			if n := len(out); n > 0 {
				t := out[n-1]
				if t.Subrayado, t.Tachado = b.rayaEn(us, i, rayaDebajo), b.rayaEn(us, i, rayaEnMedio); t != out[n-1] {
					out = append(out, t)
					n++
				}
				out[n-1].Hasta = i + 1
			}
			continue
		}
		l := b.renglones[u.renglon].letras[u.letra]
		e := l.estilo
		t := TramoDeTexto{
			Tamano: e.em(), Color: e.colorHex, Fuente: sinPrefijo(e.fuente.nombreBase),
			Negrita: e.fuente.negrita, Cursiva: e.fuente.italica, Remate: e.fuente.conRemate, AnchoFijo: e.fuente.deAnchoFijo,
			Subrayado: l.lleva(rayaDebajo), Tachado: l.lleva(rayaEnMedio),
		}
		if l.sube(b.em) {
			t.Subida = aDosCifras(l.subida())
		}
		t.EntreLetras, t.AnchoLetra = b.espaciadoDe(e)
		if n := len(out); n > 0 {
			t.Hasta = out[n-1].Hasta
			if math.Abs(t.Tamano-out[n-1].Tamano) < 0.01 {
				t.Tamano = out[n-1].Tamano
			}
			if t == out[n-1] {
				out[n-1].Hasta = i + 1
				continue
			}
		}
		t.Hasta = i + 1
		out = append(out, t)
	}
	if len(out) < 2 && (len(out) == 0 || out[0].Subida == 0) {
		return nil
	}
	return out
}

func sinPrefijo(nombre string) string {
	if i := strings.IndexByte(nombre, '+'); i == 6 {
		return nombre[i+1:]
	}
	return nombre
}

// giroEnLaHoja es hacia dónde va ese rumbo según se ve la hoja, en grados como el reloj.
func giroEnLaHoja(p PDFPagina, cx, sy float64) float64 {
	v := aSuVista(p)
	g := math.Mod(-math.Atan2(cx*v[1]+sy*v[3], cx*v[0]+sy*v[2])*180/math.Pi+360, 360)
	g = math.Round(g*100) / 100
	if g == 360 {
		return 0
	}
	return g
}

// --- Validar ----------------------------------------------------------------------

func (c CambioDeTextoPuesto) validar(doc *PDFDoc) error {
	if err := c.validarPaginas(doc); err != nil {
		return err
	}
	switch {
	case c.Texto != nil && len(c.IDs) > 1:
		return inputError("The text can only be changed in one block at a time.")
	case c.Texto != nil && utf8.RuneCountInString(*c.Texto) > maxTextoNuevo:
		return inputError("That text is too long.")
	case !acotados(1e6, c.Mover[0], c.Mover[1], c.Ancho) || c.Ancho < 0:
		return inputError("The new position of the text is not valid.")
	case c.Desde < 0 || c.Hasta < c.Desde:
		return inputError("That part of the text is not valid.")
	}
	if err := cmp.Or(letraValida(c.Tamano, c.Color, c.Fuente, c.Alinear), c.EspaciadoDeTexto.validar(), c.posicionValida(), listaValida(c.Lista)); err != nil {
		return err
	}
	if c.Hacer != "" {
		return c.validarLoQueHace()
	}
	if !c.Quitar && c.Mover == [2]float64{} && !c.recompone() && !c.conOtraLetra() && !c.conRayas() {
		return inputError("Say what to change in the text.")
	}
	return nil
}

func (c CambioDeTextoPuesto) validarPaginas(doc *PDFDoc) error {
	if c.Pagina < 0 || c.Pagina >= doc.NumPaginas() {
		return inputError("That page does not exist.")
	}
	if len(c.IDs) == 0 {
		return inputError("Say which text to change.")
	}
	if len(c.Paginas) > 0 && len(c.Paginas) != len(c.IDs) {
		return inputError("Each text must specify its page.")
	}
	for _, p := range c.Paginas {
		if p < 0 || p >= doc.NumPaginas() {
			return inputError("That page does not exist.")
		}
	}
	return nil
}

func (c CambioDeTextoPuesto) validarLoQueHace() error {
	switch c.Hacer {
	case hacerTrazar, hacerUnir, hacerEnlazar, hacerSoltar:
		return nil
	case hacerPartir:
		if len(c.IDs) > 1 || len(c.En) > maxCortes {
			return inputError("Split one text at a time, in fewer places.")
		}
		return nil
	}
	return inputError("That cannot be done with a text.")
}

// recompone dice si ese cambio puede repartir los renglones de otra manera.
func (c CambioDeTextoPuesto) recompone() bool {
	return c.Texto != nil || c.Ancho != 0 || c.Alinear != "" || c.hay() || c.Negrita != nil || c.Cursiva != nil || c.Fuente != "" ||
		c.Posicion != "" || c.Lista != "" || c.Hasta > c.Desde && c.conOtraLetra()
}

func (c CambioDeTextoPuesto) conRayas() bool { return c.Subrayado != nil || c.Tachado != nil }

// posicionValida: el bloque entero no puede subir sobre sí mismo.
func (c CambioDeTextoPuesto) posicionValida() error {
	switch c.Posicion {
	case "":
		return nil
	case posicionSuper, posicionSub, posicionNormal:
		if c.Hasta > c.Desde && c.Tamano == 0 {
			return nil
		}
		return inputError("Say which letters to raise or lower.")
	}
	return inputError("That position is not valid.")
}

func (c CambioDeTextoPuesto) conOtraLetra() bool {
	return c.Tamano != 0 || c.Color != "" || c.Negrita != nil || c.Cursiva != nil || c.Fuente != ""
}

// otroReparto dice si los renglones ya no se parten por donde se partían.
func (c CambioDeTextoPuesto) otroReparto() bool {
	return c.Ancho != 0 || c.Negrita != nil || c.Cursiva != nil || c.Fuente != "" || c.Tamano != 0 || c.Posicion != "" || c.deLetras()
}

func acotados(tope float64, vs ...float64) bool {
	return !slices.ContainsFunc(vs, func(v float64) bool { return !(math.Abs(v) < tope) }) // tampoco NaN
}

func letraValida(tamano float64, color, fuente, alinear string) error {
	if tamano != 0 && !(tamano >= minTamanoDeTexto && tamano <= maxTamanoDeTexto) {
		return inputError("The size of the text is not valid.")
	}
	if color != "" {
		if _, ok := colorDeHex(color); !ok {
			return inputError("The colour of the text is not valid.")
		}
	}
	if fuente != "" && fuente != familiaSans && fuente != familiaRemate {
		return inputError(`The font can be "sans" or "remate".`)
	}
	switch alinear {
	case "", alinearIzquierda, alinearCentro, alinearDerecha, justificado:
		return nil
	}
	return inputError("That alignment is not valid.")
}

// --- Cambiar ----------------------------------------------------------------------

// CambiarTextoPuestoPDF devuelve el documento con ese cambio.
func CambiarTextoPuestoPDF(doc *PDFDoc, c CambioDeTextoPuesto) ([]byte, error) {
	out, _, err := cambiarTextoPuesto(doc, c)
	return out, err
}

func (c CambioDeTextoPuesto) paginaDe(i int) int {
	if i < len(c.Paginas) {
		return c.Paginas[i]
	}
	return c.Pagina
}

func cambiarTextoPuesto(doc *PDFDoc, c CambioDeTextoPuesto) ([]byte, informeEdicion, error) {
	if err := c.validar(doc); err != nil {
		return nil, informeEdicion{}, err
	}
	paginas := map[int]*paginaDeTexto{}
	cargar := func(num int) error {
		if paginas[num] != nil {
			return nil
		}
		pag, err := doc.leerPaginaDeTexto(num, false, true, c.Hacer == hacerTrazar)
		if err != nil {
			return err
		}
		paginas[num] = pag
		return nil
	}
	if err := cargar(c.Pagina); err != nil {
		return nil, informeEdicion{}, err
	}
	for i := range c.IDs {
		if err := cargar(c.paginaDe(i)); err != nil {
			return nil, informeEdicion{}, err
		}
	}
	conGlobal := c.Hacer == hacerEnlazar && len(paginas) > 1
	for _, pag := range paginas {
		if pag.global {
			conGlobal = true
			break
		}
	}
	if conGlobal {
		doc.cargarGlobales(paginas, false, true)
	}
	bloques, err := elegidosPorPagina(paginas, c)
	if err != nil {
		return nil, informeEdicion{}, err
	}
	if c.Hacer == hacerTrazar {
		pag := paginas[c.Pagina]
		out, quedan, err := trazarTexto(doc, c.Pagina, pag.p, bloques, pag.muestras)
		return out, informeEdicion{comoTexto: quedan}, err
	}
	var numeros int64
	var todosTS []*textoMostrado
	for _, pag := range paginas {
		numeros = max(numeros, pag.numeros)
		todosTS = append(todosTS, pag.ts...)
	}
	w := &escritorDeTexto{
		doc: doc, paginas: paginas, letras: nuevoEditorFuentes(doc),
		ranuras: map[*textoMostrado]*escrituraDeTexto{}, quitados: map[*textoMostrado]bool{},
		contextos: map[*nivelDeContenido]*contextoFuente{}, numero: numeros,
	}
	w.letras.vistas = letrasVistas(todosTS)
	if err := w.hacer(bloques, c); err != nil {
		return nil, informeEdicion{}, err
	}
	ed := &editorDeContenido{doc: doc, e: NuevoEnsambladorPDF(), copias: map[string]int{}, letras: w.letras}
	w.acabar(ed)
	if ed.nums, err = w.letras.escribir(ed.e); err != nil {
		return nil, informeEdicion{}, err
	}
	porPagina := map[int]cambiosDeNivel{}
	for num, pag := range paginas {
		if len(pag.cambios) > 0 {
			porPagina[num] = pag.cambios
		}
	}
	if len(porPagina) == 0 {
		porPagina[c.Pagina] = paginas[c.Pagina].cambios
	}
	out, err := ed.documento(porPagina)
	return out, w.letras.informe, err
}

// elegidosPorPagina son los bloques con esos identificadores y páginas, en su orden.
func elegidosPorPagina(paginas map[int]*paginaDeTexto, c CambioDeTextoPuesto) ([]*bloqueDeTexto, error) {
	out := make([]*bloqueDeTexto, 0, len(c.IDs))
	for i, id := range c.IDs {
		pag := paginas[c.paginaDe(i)]
		if pag == nil {
			return nil, errTextoPerdido
		}
		k := slices.IndexFunc(pag.todos, func(b *bloqueDeTexto) bool { return b.id() == id })
		if k < 0 {
			return nil, errTextoPerdido
		}
		if !slices.Contains(out, pag.todos[k]) {
			out = append(out, pag.todos[k])
		}
	}
	return out, nil
}

// PonerTextoPDF añade un bloque de texto a una página, por encima de lo que tenga y derecho
// según se ve la hoja.
func PonerTextoPDF(doc *PDFDoc, t TextoNuevo) ([]byte, error) {
	texto := conLista(limpiarTexto(t.Texto), t.Lista, 0, 0)
	switch {
	case t.Pagina < 0 || t.Pagina >= doc.NumPaginas():
		return nil, inputError("That page does not exist.")
	case strings.TrimSpace(string(texto)) == "" || len(texto) > maxTextoNuevo:
		return nil, inputError("Write the text to add.")
	case t.Tamano == 0 || !acotados(1e6, t.Rect[:]...):
		return nil, inputError("The size or the position of the text is not valid.")
	}
	if err := cmp.Or(letraValida(t.Tamano, t.Color, t.Fuente, t.Alinear), t.validar(), listaValida(t.Lista)); err != nil {
		return nil, err
	}
	p, err := doc.Pagina(t.Pagina)
	if err != nil {
		return nil, err
	}
	letras := nuevoEditorFuentes(doc)
	recursos, _ := doc.resolver(p.dict["Resources"]).(pdfDict)
	ctx := &contextoFuente{ed: letras, recursos: recursos, pagina: t.Pagina}
	c, db := t.compositor(p, ctx, texto)
	c.espaciar(t.EspaciadoDeTexto, func() int64 {
		contenido, _ := doc.contenidoParaPintar(p)
		return numerosPuestos(doc.textosColocados(p, contenido, nil)) + 1
	})
	if err := c.componer(); err != nil {
		return nil, err
	}
	pl := &pluma{c: ctx, alSitio: identidad, th: 1}
	rayas := ""
	for i, r := range c.out {
		pl.marcado(c.marca(i), r, c.b.cx, c.b.sy, 0, db)
		for _, y := range rayasDe(r) {
			ops, _ := y.dibujo(r.b+db, c.b.cx, c.b.sy, identidad)
			rayas += ops
		}
	}
	if rayas != "" {
		rayas = "/Artifact BMC\n" + rayas + "EMC\n"
	}
	e := NuevoEnsambladorPDF()
	nums, err := letras.escribir(e)
	if err != nil {
		return nil, err
	}
	for i := range doc.NumPaginas() {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
		if i != t.Pagina {
			continue
		}
		pp := e.ultimaPendiente()
		flujo := e.reservar()
		e.cuerpos[flujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("q BT\n" + pl.b.String() + "ET\n" + rayas + "Q\n"), esFlujo: true}
		e.anadirAlContenido(pp, pdfRef{Num: flujo}, false)
		letras.colgar(e, ctx.usos, nums)
	}
	e.ConservarFormulario(doc)
	return e.Bytes()
}

// compositor prepara el reparto del texto nuevo, y dice en qué línea base empieza.
func (t TextoNuevo) compositor(p PDFPagina, ctx *contextoFuente, texto []rune) (*compositor, float64) {
	vista := aSuVista(p)
	vuelta, _ := vista.inversa()
	v := rectEn(vista, t.Rect)
	cx, sy := vuelta[0], vuelta[1]
	x, y := puntoEn(vuelta, v[0], v[3])
	izquierda, arriba := alRenglon(cx, sy, x, y)
	n := 0
	for bit, si := range []bool{t.Negrita, t.Cursiva, t.Fuente == familiaRemate} {
		if si {
			n |= 1 << bit
		}
	}
	e := &estiloDeTexto{reserva: n, tam: t.Tamano, th: 1, lin: identidad}
	if t.AnchoDeLetra != 0 {
		e.th = t.AnchoDeLetra / 100
	}
	if t.Letras != nil {
		e.tc = max(*t.Letras/e.th, emLetrasJuntas*t.Tamano)
	}
	color, _ := colorDeHex(t.Color)
	e.ponerColor(color)
	b := &bloqueDeTexto{cx: cx, sy: sy, izquierda: izquierda, em: t.Tamano, interlineado: interlineadoNuevo * t.Tamano, dominante: e}
	base := arriba - emSobreLaBase*t.Tamano
	if t.Palabras != nil {
		b.espaciado.palabras = *t.Palabras
	}
	c := &compositor{
		b: b, c: ctx, escala: 1, todo: true, entero: true, izquierda: izquierda, ancho: v[2] - v[0], alinear: t.Alinear, nuevo: texto,
		viene: make([]int, len(texto)), estilo: make([]int, len(texto)), zonas: [][2]int{{0, len(texto)}},
	}
	if c.cambio.em = t.Tamano; t.Subrayado {
		c.cambio.subrayado = &t.Subrayado
	}
	if t.Tachado {
		c.cambio.tachado = &t.Tachado
	}
	for i := range texto {
		c.viene[i], c.estilo[i] = -1, -1
	}
	if c.alinear == "" {
		c.alinear = alinearIzquierda
	}
	if c.ancho < t.Tamano {
		c.ancho = hastaElBorde(p, cx, sy, izquierda, base, t.Tamano)
	}
	c.cabe = c.ancho
	return c, base
}

// hastaElBorde es lo que queda de hoja desde ese punto en ese rumbo, menos medio em.
func hastaElBorde(p PDFPagina, cx, sy, a, b, em float64) float64 {
	x, y := aLaPagina(cx, sy, a, b)
	queda := math.Inf(1)
	for _, eje := range [][4]float64{{cx, x, p.Caja[0], p.Caja[2]}, {sy, y, p.Caja[1], p.Caja[3]}} {
		switch {
		case eje[0] > 1e-9:
			queda = min(queda, (eje[3]-eje[1])/eje[0])
		case eje[0] < -1e-9:
			queda = min(queda, (eje[2]-eje[1])/eje[0])
		}
	}
	if queda -= em / 2; queda < 4*em {
		return math.Inf(1) // ya se sale: no hay borde que respetar
	}
	return queda
}

// escritorDeTexto reúne lo que se escribe en lugar de los operadores de una o varias páginas.
type escritorDeTexto struct {
	doc       *PDFDoc
	paginas   map[int]*paginaDeTexto
	letras    *editorFuentes
	ranuras   map[*textoMostrado]*escrituraDeTexto
	quitados  map[*textoMostrado]bool
	contextos map[*nivelDeContenido]*contextoFuente
	marcas    map[marcaDe][]*renglonDeTexto
	numero    int64 // el último de los bloques y las cadenas que se apuntan
}

// escrituraDeTexto es lo que se pinta en lugar de un operador de texto, o detrás de él.
type escrituraDeTexto struct {
	x     *textoMostrado
	quita bool   // el suyo ya no se pinta
	marca string // la que lo envuelve, si no se quita
	pluma *pluma
	// caja es lo que ocupa lo nuevo en su renglón: a0, b0, a1, b1.
	caja [4]float64
	// frente: donde va ahora se pinta algo encima, que no lo tapaba.
	frente bool
	// moverMotivo es el movimiento que lleva consigo un texto relleno o trazado con un motivo.
	moverMotivo matriz
	// rayas son las que se trazan detrás de él, y enRayas, sus esquinas en la página.
	rayas   string
	enRayas [][2]float64
}

func (s *escrituraDeTexto) enLaPagina() [][2]float64 {
	return esquinasDelRenglon(s.x.cx, s.x.sy, s.caja[0], s.caja[1], s.caja[2], s.caja[3])
}

func (w *escritorDeTexto) contexto(pagina int, n *nivelDeContenido) *contextoFuente {
	if w.contextos[n] == nil {
		w.contextos[n] = &contextoFuente{ed: w.letras, recursos: n.recursos, pagina: pagina}
	}
	return w.contextos[n]
}

func (w *escritorDeTexto) ranura(x *textoMostrado) *escrituraDeTexto {
	x = x.entero
	if s := w.ranuras[x]; s != nil {
		return s
	}
	alSitio, _ := x.st.ctm.inversa()
	s := &escrituraDeTexto{x: x, caja: [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}}
	s.pluma = &pluma{
		c: w.contexto(x.pagina, x.nivel), alSitio: alSitio, fuente: x.nombre, tam: x.st.tamano, tc: x.st.espCar, tw: x.st.espPal,
		th: x.st.escalaH, ts: x.st.subida, color: x.color, trazo: x.trazo,
	}
	w.ranuras[x] = s
	w.en(x.pagina, x.camino).texto = s
	return s
}

// en es el cambio del operador con ese camino en esa página.
func (w *escritorDeTexto) en(pagina int, camino []int) *cambioDeOperador {
	return w.paginas[pagina].cambios.en(camino)
}

func (cs cambiosDeNivel) en(camino []int) *cambioDeOperador {
	for i, k := range camino {
		if cs[k] == nil {
			cs[k] = &cambioDeOperador{mover: identidad}
		}
		if i == len(camino)-1 {
			return cs[k]
		}
		if cs[k].dentro == nil {
			cs[k].dentro = cambiosDeNivel{}
		}
		cs = cs[k].dentro
	}
	return nil
}

// bloque apunta el cambio de uno.
func (w *escritorDeTexto) bloque(b *bloqueDeTexto, c CambioDeTextoPuesto) error {
	if c.Quitar {
		for _, r := range b.renglones {
			w.quitar(r)
		}
		return nil
	}
	da, db := alRenglon(b.cx, b.sy, c.Mover[0], c.Mover[1])
	estilo := cambioDeEstilo{
		negrita: c.Negrita, cursiva: c.Cursiva, familia: c.Fuente, letras: c.Letras, palabras: c.Palabras, ancho: c.AnchoDeLetra,
		subrayado: c.Subrayado, tachado: c.Tachado, posicion: c.Posicion, em: b.em,
	}
	if color, ok := colorDeHex(c.Color); ok {
		estilo.color = &color
	}
	parte := c.Hasta > c.Desde
	if parte {
		estilo.tamano = c.Tamano
	} else if c.Tamano != 0 {
		estilo.escala = c.Tamano / b.em
	}
	if !c.recompone() && (estilo.escala == 0 || !b.reparte || b.soloMover != "") {
		mover := b.llevado(estilo.escala, da, db)
		if c.Mover != [2]float64{} || c.conOtraLetra() {
			for _, r := range b.renglones {
				w.tal(r, mover, estilo)
			}
		}
		if c.conRayas() {
			return w.rayarSolo(b, c, estilo, mover)
		}
		return nil
	}
	if b.soloMover != "" {
		return errSoloMover
	}
	return w.componer(b, c, estilo, parte, da, db)
}

// llevado es la matriz que mueve y agranda el bloque entero sin repartirlo otra vez.
func (b *bloqueDeTexto) llevado(f, da, db float64) matriz {
	if f == 0 {
		f = 1
	}
	fijo := b.izquierda // lo que no se mueve al crecer
	switch b.alinear {
	case alinearDerecha:
		fijo = b.derecha
	case alinearCentro:
		fijo = (b.izquierda + b.derecha) / 2
	}
	x0, y0 := aLaPagina(b.cx, b.sy, fijo, b.renglones[0].b)
	x1, y1 := aLaPagina(b.cx, b.sy, fijo+da, b.renglones[0].b+db)
	return matriz{f, 0, 0, f, x1 - f*x0, y1 - f*y0}
}

// tal vuelve a pintar los operadores de un renglón llevados a otro sitio de la página.
func (w *escritorDeTexto) tal(r *renglonDeTexto, mover matriz, estilo cambioDeEstilo) {
	for _, x := range r.todosOps() {
		w.operadorTal(x, mover, &estilo, "")
	}
	w.llevarRayas(r, mover, estilo.color)
}

// operadorTal hace lo mismo con uno, y lo envuelve en una marca si se le da.
func (w *escritorDeTexto) operadorTal(x *textoMostrado, mover matriz, estilo *cambioDeEstilo, marca string) {
	s := w.quitarDe(x)
	s.pluma.empezar(x)
	s.pluma.b.WriteString(marca)
	if x.entero != x { // solo una celda
		s.pluma.celda(x, mover, estilo)
	} else {
		s.pluma.ponerFuente(x.nombre, x.st.tamano)
		s.pluma.ponerEspaciado(x.st.espCar, x.st.espPal, x.st.escalaH, x.st.subida)
		if c := estilo.color; c != nil {
			s.pluma.ponerColor(operadorDeColor(*c, "rg"), operadorDeColor(*c, "RG"), x.st.modoRender)
		} else {
			s.pluma.ponerColor(x.color, x.trazo, x.st.modoRender)
			if mover != identidad && (x.st.patRelleno != nil || x.st.patTrazo != nil) {
				s.moverMotivo = mover
			}
		}
		s.pluma.b.WriteString(matrizTm(x.antes.por(x.st.ctm).por(mover).por(s.pluma.alSitio)) + x.crudo() + "\n")
	}
	if marca != "" {
		s.pluma.b.WriteString("EMC\n")
	}
	abajo, arriba := x.letras[0].estilo.alto()
	a, hasta := x.a, x.hasta
	if a == hasta {
		em := x.letras[0].estilo.emDeAncho()
		a, hasta = a-0.25*em, hasta+0.25*em
	}
	for _, p := range esquinasDelRenglon(x.cx, x.sy, a, x.b+abajo, hasta, x.b+arriba) {
		px, py := puntoEn(mover, p[0], p[1])
		s.abarcar(alRenglon(x.cx, x.sy, px, py))
	}
}

// pluma escribe texto y lleva la cuenta de lo que deja puesto.
type pluma struct {
	b       strings.Builder
	c       *contextoFuente
	alSitio matriz // de la página al espacio en que escribe
	fuente  pdfName
	tam     float64
	// Tc, Tw, Tz en tanto por uno y Ts.
	tc, tw, th, ts float64
	color, trazo   string
	empezada       bool
}

// celda escribe una de las de un operador, llevada a otro sitio.
func (p *pluma) celda(x *textoMostrado, mover matriz, estilo *cambioDeEstilo) {
	px, py := aLaPagina(x.cx, x.sy, x.a, x.b)
	a, b := alRenglon(x.cx, x.sy, mover[0]*px+mover[2]*py+mover[4], mover[1]*px+mover[3]*py+mover[5])
	r := renglonNuevo{a: a, b: b}
	for i, l := range x.letras {
		r.letras = append(r.letras, estilo.letra(l, i+1 < len(x.letras) && x.letras[i+1].pegada))
	}
	p.renglon(r, x.cx, x.sy, 0, 0)
}

func (s *escrituraDeTexto) abarcar(a, b float64) {
	s.caja = [4]float64{min(s.caja[0], a), min(s.caja[1], b), max(s.caja[2], a), max(s.caja[3], b)}
}

// crudo es el operador que muestra lo mismo desde donde esté la matriz de texto.
func (x *textoMostrado) crudo() string {
	o := x.nivel.ops[x.k]
	if o.op == "Tj" || o.op == "TJ" {
		return string(x.nivel.contenido[o.ini:o.fin])
	}
	return string(serializarObjetoPDF(ultimaCadena(x.nivel.operandosDe(o)))) + " Tj"
}

func (w *escritorDeTexto) quitar(r *renglonDeTexto) {
	for _, x := range r.todosOps() {
		w.quitarDe(x)
		w.sinActualText(x)
		w.sinPunto(x)
	}
	for _, y := range r.rayas {
		w.en(y.pagina, y.camino).quitar = true
	}
}

// quitarDe apunta que lo que muestra el operador ya no se pinta como estaba.
func (w *escritorDeTexto) quitarDe(x *textoMostrado) *escrituraDeTexto {
	s := w.ranura(x)
	s.quita = true
	w.quitados[x] = true
	return s
}

// sinActualText quita el de las marcas que envuelven un texto que cambia: diría lo de antes.
func (w *escritorDeTexto) sinActualText(x *textoMostrado) {
	for _, m := range x.marcas {
		o := x.nivel.ops[m]
		if o.op != "BDC" {
			continue
		}
		_, props := w.doc.propiedadesDeMarca(x.nivel.recursos, o.operandos)
		if props["ActualText"] == nil {
			continue
		}
		w.junto(x, m).marca = marcaEnLinea(o.nombre(0), propiedadesEnLinea(props, "ActualText"))
	}
}

func (w *escritorDeTexto) componer(b *bloqueDeTexto, c CambioDeTextoPuesto, estilo cambioDeEstilo, parte bool, da, db float64) error {
	ctx := w.contexto(b.pagina, b.primero().nivel)
	co := &compositor{b: b, c: ctx, cambio: estilo, escala: 1, izquierda: b.izquierda, ancho: b.derecha - b.izquierda, alinear: b.alinear}
	co.antes, co.tramos = b.unidades()
	co.nuevo = []rune(textoDeUnidades(co.antes))
	if c.Texto != nil {
		co.nuevo = limpiarTexto(*c.Texto)
	}
	if c.Lista != "" {
		co.nuevo = conLista(co.nuevo, c.Lista, c.Desde, c.Hasta)
	}
	co.viene, co.estilo = casarTexto(co.antes, co.nuevo)
	co.zonas, co.entero = [][2]int{{0, len(co.nuevo)}}, !parte
	if parte {
		desde, hasta := min(c.Desde, len(co.nuevo)), min(c.Hasta, len(co.nuevo))
		co.zonas = [][2]int{{desde, hasta}}
		co.cambio.solo = strings.TrimSpace(string(co.nuevo[:desde])+string(co.nuevo[hasta:])) == ""
	} else if estilo.escala != 0 {
		co.escala = estilo.escala
	}
	if c.Alinear != "" {
		co.alinear, co.todo = c.Alinear, true
	}
	co.todo = co.todo || c.Ancho != 0 || !parte && estilo.hay()
	co.otroAncho = c.otroReparto()
	co.cambio.ajustes = b.ajustes
	co.espaciar(c.EspaciadoDeTexto, w.numeroNuevo)
	w.acotarAnchoComposicion(b, c, co)
	return w.reescribir(b, co, da, db)
}

func (w *escritorDeTexto) acotarAnchoComposicion(b *bloqueDeTexto, c CambioDeTextoPuesto, co *compositor) {
	co.cabe = co.ancho
	switch {
	case c.Ancho != 0:
		co.ancho, co.cabe = max(c.Ancho, b.em*co.escala), max(c.Ancho, b.em*co.escala)
	case !b.reparte && co.alinear != justificado:
		co.suelto = true
		co.cabe = max(co.ancho, hastaElBorde(w.paginas[b.pagina].p, b.cx, b.sy, b.izquierda, b.renglones[0].b, b.em))
	}
	if c.Ancho == 0 && c.Lista != "" && c.Lista != sinLista {
		if lim, hay := w.limiteDeCelda(b); hay {
			tope := max(lim, b.em*co.escala)
			if co.suelto || tope < co.cabe {
				co.cabe, co.ancho, co.suelto, co.celda = tope, tope, false, true
			}
		}
	}
	co.guardarAncho = !co.suelto && (co.alinear == alinearIzquierda || co.alinear == justificado) && (c.Lista != "" || c.Ancho != 0 || b.conAncho)
}

// limiteDeCelda es el ancho máximo que tiene el bloque hasta la celda de al lado o el borde
// vertical que lo separa, si está en una tabla o columna con vecinos a la derecha.
func (w *escritorDeTexto) limiteDeCelda(b *bloqueDeTexto) (float64, bool) {
	pag := w.paginas[b.pagina]
	bMin, bMax := b.ultimo().b-emBajoLaBase*b.em, b.renglones[0].b+emSobreLaBase*b.em
	tope, hay := math.Inf(1), false
	for _, o := range pag.todos {
		if o == b || !mismoRumbo(b.primero(), o.primero()) {
			continue
		}
		oMin, oMax := o.ultimo().b-emBajoLaBase*o.em, o.renglones[0].b+emSobreLaBase*o.em
		if min(bMax, oMax) <= max(bMin, oMin) || o.izquierda < b.derecha-0.2*b.em {
			continue
		}
		hueco := 0.85 * max(b.em, o.em)
		if lim := o.izquierda - hueco - b.izquierda; lim > 0 && lim < tope {
			tope, hay = lim, true
		}
	}
	for _, y := range pag.rayas {
		if y.deLetras {
			continue
		}
		a0, y0 := alRenglon(b.cx, b.sy, y.puntas[0][0], y.puntas[0][1])
		a1, y1 := alRenglon(b.cx, b.sy, y.puntas[1][0], y.puntas[1][1])
		alto := math.Abs(y1 - y0)
		if alto < 0.5*b.em || math.Abs(a1-a0) > 0.05*alto {
			continue
		}
		if min(max(y0, y1), bMax) <= max(min(y0, y1), bMin) {
			continue
		}
		ya := (a0 + a1) / 2
		if ya < b.derecha-0.1*b.em {
			continue
		}
		if lim := ya - y.grosor/2 - 0.25*b.em - b.izquierda; lim > 0 && lim < tope {
			tope, hay = lim, true
		}
	}
	return tope, hay
}

// reescribir compone el texto del bloque y lo escribe en su sitio.
func (w *escritorDeTexto) reescribir(b *bloqueDeTexto, co *compositor, da, db float64) error {
	co.c.delBloque = w.estilosDe(b)
	for _, e := range co.c.delBloque {
		e.conHueco = b.huecoNatural
	}
	co.cambio.parecida = func(e *estiloDeTexto, negrita, cursiva bool) (pdfName, *fuentePDF) {
		return w.hermana(b.primero().pagina, b.primero().nivel, e.fuente, negrita, cursiva, co.nuevo)
	}
	if strings.TrimSpace(string(co.nuevo)) == "" {
		for _, r := range b.renglones {
			w.quitar(r)
		}
		return nil
	}
	if err := co.componer(); err != nil {
		return err
	}
	co.enSusCajas()
	w.repartir(b, co, da, db)
	return nil
}

func (w *escritorDeTexto) estilosDe(b *bloqueDeTexto) []*estiloDeTexto {
	var out []*estiloDeTexto
	for _, r := range b.renglones {
		for _, l := range r.letras {
			if !slices.Contains(out, l.estilo) {
				out = append(out, l.estilo)
			}
		}
	}
	return out
}

// repartir escribe los renglones nuevos en el sitio de los de antes: los que siguen, en el
// suyo, y los compuestos, en el del que les dio la primera letra o en el que haya (cada bloque de
// una cadena en sus propios operadores, aunque pertenezcan a otra página).
func (w *escritorDeTexto) repartir(b *bloqueDeTexto, co *compositor, da, db float64) {
	siguen := make([]bool, len(b.renglones))
	for _, r := range co.out {
		if r.deAntes >= 0 {
			siguen[r.deAntes] = true
		}
	}
	for i, r := range b.renglones {
		if !siguen[i] {
			w.quitar(r)
		}
	}
	if co.cajas != nil {
		for ci, k := range co.cajas {
			w.repartirTramo(b, co, siguen, da, db, k.primero, k.primero+len(k.b.renglones), ci)
		}
	} else {
		w.repartirTramo(b, co, siguen, da, db, 0, len(siguen), -1)
	}
	for i, r := range b.renglones {
		if !siguen[i] {
			w.apuntar(r, "")
		}
	}
}

func (w *escritorDeTexto) repartirTramo(b *bloqueDeTexto, co *compositor, siguen []bool, da, db float64, ini, fin, caja int) {
	donde := ini
	for i, r := range co.out {
		if caja >= 0 && r.caja != caja {
			continue
		}
		if r.deAntes >= 0 {
			donde = r.deAntes
			w.moverRenglonConservado(b, co, i, r, da, db)
			continue
		}
		donde = avanzarSitioRenglon(donde, fin, r.viene, siguen)
		if len(r.letras) == 0 {
			continue
		}
		w.escribirRenglonCompuesto(b, co, siguen, donde, i, r, da, db)
	}
}

func (w *escritorDeTexto) moverRenglonConservado(b *bloqueDeTexto, co *compositor, i int, r renglonNuevo, da, db float64) {
	antes := b.renglones[r.deAntes]
	if co.espaciado.entre != 0 {
		w.marcar(antes, co.marca(i), r.a-antes.a+da, r.b-antes.b+db)
		return
	}
	w.apuntar(antes, co.marca(i))
	if x, y := aLaPagina(b.cx, b.sy, r.a-antes.a+da, r.b-antes.b+db); math.Abs(x) > 1e-6 || math.Abs(y) > 1e-6 {
		w.tal(antes, matriz{1, 0, 0, 1, x, y}, cambioDeEstilo{})
	}
}

func avanzarSitioRenglon(donde, fin, viene int, siguen []bool) int {
	if viene >= donde && viene < fin && !siguen[viene] {
		return viene
	}
	if donde+1 < fin && siguen[donde] && !siguen[donde+1] {
		return donde + 1
	}
	return donde
}

func (w *escritorDeTexto) escribirRenglonCompuesto(b *bloqueDeTexto, co *compositor, siguen []bool, donde, i int, r renglonNuevo, da, db float64) {
	// En el último operador del renglón: uno que sigue se queda delante de lo nuevo.
	ops := b.renglones[donde].ops
	x := ops[0]
	if siguen[donde] {
		x = ops[len(ops)-1]
	}
	s := w.ranura(x)
	s.pluma.empezar(x)
	if co.cambio.color == nil && (x.st.patRelleno != nil || x.st.patTrazo != nil) {
		if dx, dy := aLaPagina(b.cx, b.sy, da, db); math.Hypot(dx, dy) > 1e-6 {
			s.moverMotivo = matriz{1, 0, 0, 1, dx, dy}
		}
	}
	s.pluma.marcado(co.marca(i), r, b.cx, b.sy, da, db)
	w.trazarRayas(x, r.corrido(da, db), identidad)
	for _, l := range r.letras {
		abajo, arriba := l.estilo.alto()
		s.abarcar(r.a+da, r.b+db+l.base+abajo)
		s.abarcar(r.hasta+da, r.b+db+l.base+arriba)
	}
}

// apuntar cambia la marca de un renglón que sigue, si la tiene; vacía, se quita.
func (w *escritorDeTexto) apuntar(r *renglonDeTexto, marca string) {
	for _, x := range r.todosOps() {
		k, _ := x.apuntado()
		if k < 0 || marca == "" && !w.soloSuya(x, k, r) {
			continue
		}
		if w.junto(x, k).marca = marca; marca == "" {
			w.junto(x, k).quitar, w.junto(x, x.nivel.finDeMarca(k)).quitar = true, true
		}
	}
}

// finDeMarca es el EMC de la que abre m, o -1.
func (n *nivelDeContenido) finDeMarca(m int) int {
	dentro := 0
	for j := m + 1; j < len(n.ops); j++ {
		switch op := n.ops[j].op; {
		case op == "BMC" || op == "BDC":
			dentro++
		case op == "EMC" && dentro == 0:
			return j
		case op == "EMC":
			dentro--
		}
	}
	return -1
}

// junto es el cambio del operador k del nivel de x.
func (w *escritorDeTexto) junto(x *textoMostrado, k int) *cambioDeOperador {
	camino := slices.Clone(x.camino)
	camino[len(camino)-1] = k
	return w.en(x.pagina, camino)
}

// hermana busca entre las fuentes de la página la de la misma familia en ese estilo que
// tenga todas las letras del texto.
func (w *escritorDeTexto) hermana(pagina int, n *nivelDeContenido, f *fuentePDF, negrita, cursiva bool, texto []rune) (pdfName, *fuentePDF) {
	cat, _ := w.doc.resolver(n.recursos["Font"]).(pdfDict)
	familia := familiaDelNombre(f.nombreBase)
	if familia == "" {
		return "", nil
	}
	ctx := w.contexto(pagina, n)
	for _, nombre := range clavesOrdenadas(cat) {
		dict, _ := w.doc.resolver(cat[nombre]).(pdfDict)
		base, _ := w.doc.resolver(dict["BaseFont"]).(pdfName)
		if familiaDelNombre(string(base)) != familia {
			continue
		}
		g := n.l.fuente(nombre, n.recursos)
		if g == nil || g == f || g.negrita != negrita || g.italica != cursiva || g.vertical || g.type3 != nil {
			continue
		}
		inversa := ctx.inversaDe(g)
		if !slices.ContainsFunc(texto, func(r rune) bool {
			if r == '\n' || r == ' ' || r == '\t' || string(r) == letraIlegible {
				return false
			}
			if _, ok := w.letras.vistas[letraDeFuente{g, r}]; ok {
				return false
			}
			_, ok := g.codigoDeRuna(r, inversa)
			return !ok
		}) {
			return nombre, g
		}
	}
	return "", nil
}

// familiaDelNombre es el nombre de una fuente sin su prefijo ni lo que dice de su estilo.
func familiaDelNombre(nombre string) string {
	s := strings.ToLower(sinPrefijo(nombre))
	for _, estilo := range []string{"bold", "italic", "oblique", "regular", "roman", "medium", "semibold", "demi", "black", "mt", "psmt", "ps"} {
		s = strings.ReplaceAll(s, estilo, "")
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

// tapado dice si algo que se pinta después tapa lo nuevo y no tapaba lo que había: el fondo
// de la celda de al lado, o el del renglón siguiente. El subrayado de un texto no tapa.
func (w *escritorDeTexto) tapado(s *escrituraDeTexto) bool {
	x := s.x
	e := x.letras[0].estilo
	_, arriba := e.alto()
	antes := cajaDePuntos(esquinasDelRenglon(x.cx, x.sy, x.a, x.b, x.hasta, x.b+arriba/2))
	ahora := cajaDePuntos(s.enLaPagina())
	tapas := w.paginas[x.pagina].tapas
	i, _ := slices.BinarySearchFunc(tapas, x.orden+1, func(t tapa, n int) int { return t.tras - n })
	return slices.ContainsFunc(tapas[i:], func(t tapa) bool {
		if t.raya != nil && t.raya.deLetras {
			return false
		}
		c := cajaComun(t.caja, ahora)
		return !cajaVacia(c) && min(c[2]-c[0], c[3]-c[1]) > 0.05*e.em() && cajaVacia(cajaComun(t.caja, antes))
	})
}

// acabar vuelve a escribir las celdas que no cambian de los operadores que sí, y cuelga en
// cada nivel las fuentes nuevas que nombra.
func (w *escritorDeTexto) acabar(ed *editorDeContenido) {
	for _, s := range w.ranuras {
		for _, x := range s.x.partes {
			if s.quita && !w.quitados[x] {
				s.pluma.empezar(s.x)
				s.pluma.celda(x, identidad, &cambioDeEstilo{})
				s.abarcar(x.a, x.b)
				s.abarcar(x.hasta, x.b)
			}
		}
		s.frente = s.pluma.empezada && w.tapado(s)
		usos := s.pluma.c.usos
		if camino := s.x.camino; len(camino) == 1 {
			if len(usos) > 0 {
				if ed.fuentesPorPagina == nil {
					ed.fuentesPorPagina = map[int]map[pdfName]destinoFuente{}
				}
				ed.fuentesPorPagina[s.x.pagina] = usos
			}
		} else {
			w.en(s.x.pagina, camino[:len(camino)-1]).fuentes = usos
		}
	}
}

// --- Escribir ---------------------------------------------------------------------

// empezar deja lo que habría dejado `"`, que pone el espaciado antes de pintar.
func (p *pluma) empezar(x *textoMostrado) {
	if !p.empezada && x.nivel.ops[x.k].op == `"` {
		p.b.WriteString(numPDFDecimales(p.tw, 5) + " Tw " + numPDFDecimales(p.tc, 5) + " Tc ")
	}
	p.empezada = true
}

func (p *pluma) ponerColor(color, trazo string, modo int) {
	if color != p.color {
		p.b.WriteString(color + " ")
		p.color = color
	}
	if modo != 0 && trazo != p.trazo {
		p.b.WriteString(trazo + " ")
		p.trazo = trazo
	}
}

func (p *pluma) ponerFuente(nombre pdfName, tam float64) {
	if nombre != p.fuente || tam != p.tam {
		p.b.WriteString("/" + escaparNombrePDF(string(nombre)) + " " + numPDFDecimales(tam, 5) + " Tf ")
		p.fuente, p.tam = nombre, tam
	}
}

func (p *pluma) ponerEspaciado(tc, tw, th, ts float64) {
	for _, v := range []struct {
		ya    *float64
		nuevo float64
		por   float64
		op    string
	}{{&p.tc, tc, 1, "Tc"}, {&p.tw, tw, 1, "Tw"}, {&p.th, th, 100, "Tz"}, {&p.ts, ts, 1, "Ts"}} {
		if *v.ya != v.nuevo {
			p.b.WriteString(numPDFDecimales(v.nuevo*v.por, 5) + " " + v.op + " ")
			*v.ya = v.nuevo
		}
	}
}

func matrizTm(m matriz) string { return strings.TrimSuffix(matrizCM(m), "cm") + "Tm " }

// renglon escribe uno compuesto, corrido en da y db.
func (p *pluma) renglon(r renglonNuevo, cx, sy, da, db float64) {
	x := r.a + da
	ancho := func(l letraPuesta) float64 {
		if l.esEspacio() {
			return l.ancho + l.tras + r.extra
		}
		return l.ancho + l.tras
	}
	punto := r.punto()
	if punto > 0 {
		p.b.WriteString("/" + marcaDePunto + " BMC\n")
	}
	for i := 0; i < len(r.letras); {
		if punto > 0 && i >= punto {
			p.b.WriteString("EMC\n")
			punto = 0
		}
		l := r.letras[i]
		if l.clase == letraHueco {
			x += ancho(l)
			i++
			continue
		}
		j, fin := i, i
		// Lo de detrás del punto de una lista va aparte: así se lee otra vez como una lista.
		for ; j < len(r.letras) && !r.letras[j].esTabulador() && r.letras[j].conLaDe(l) && (j == i || r.letras[j].marcada == l.marcada && (!l.marcada || r.letras[j].pegada)); j++ {
			if r.letras[j].clase != letraHueco {
				fin = j + 1
			}
		}
		grupo := r.letras[i:fin]
		px, py := aLaPagina(cx, sy, x, r.b+db+l.base)
		m := l.estilo.lin.por(matriz{cx, sy, -sy, cx, px, py}).por(p.alSitio)
		p.grupo(grupo, m, ancho)
		for _, g := range grupo {
			x += ancho(g)
		}
		i = fin
	}
}

// marcado escribe un renglón con su marca, si la lleva.
func (p *pluma) marcado(marca string, r renglonNuevo, cx, sy, da, db float64) {
	if marca == "" || len(r.letras) == 0 {
		p.renglon(r, cx, sy, da, db)
		return
	}
	p.b.WriteString(marca)
	p.renglon(r, cx, sy, da, db)
	p.b.WriteString("EMC\n")
}

// conLaDe dice si dos letras se escriben con la misma fuente puesta.
func (l letraPuesta) conLaDe(otra letraPuesta) bool {
	return l.estilo == otra.estilo && l.base == otra.base && (l.clase == letraHueco || (l.clase == letraSustituida) == (otra.clase == letraSustituida))
}

// grupo escribe unas letras seguidas con la misma fuente, en un solo TJ.
func (p *pluma) grupo(ls []letraPuesta, m matriz, ancho func(letraPuesta) float64) {
	e := ls[0].estilo
	nombre, tam := p.c.fuenteDe(ls)
	p.ponerFuente(nombre, tam)
	p.ponerEspaciado(e.tc, 0, e.th, e.ts)
	p.ponerColor(e.color, e.trazo, e.modo)
	if ls[0].marcada {
		p.b.WriteString("/Span " + string(serializarObjetoPDF(pdfDict{"ActualText": cadenaUTF16(ls[0].texto)})) + " BDC ")
	}
	p.b.WriteString(matrizTm(m) + "[")
	falta, abierta := 0.0, false
	for _, l := range ls {
		if l.clase == letraHueco {
			falta += ancho(l)
			continue
		}
		if n := -falta * 1000 / (tam * e.th * e.lin[0]); math.Abs(n) >= 0.05 {
			if abierta {
				p.b.WriteString(">")
				abierta = false
			}
			p.b.WriteString(numPDFDecimales(n, 3))
			falta = 0
		}
		if !abierta {
			p.b.WriteString("<")
			abierta = true
		}
		p.b.WriteString(p.c.hexDe(l))
		falta += ancho(l) - (l.mil/1000*tam+e.tc)*e.th*e.lin[0]
	}
	if abierta {
		p.b.WriteString(">")
	}
	p.b.WriteString("] TJ\n")
	if ls[0].marcada {
		p.b.WriteString("EMC\n")
	}
}

// fuenteDe es el nombre y el cuerpo con que se escriben unas letras del mismo estilo.
func (c *contextoFuente) fuenteDe(ls []letraPuesta) (pdfName, float64) {
	e := ls[0].estilo
	if ls[0].clase == letraSustituida {
		n := e.deReserva()
		nombre := c.nombreLibre("SytueEditR" + strconv.Itoa(n))
		c.usar(nombre, destinoFuente{reserva: n})
		return nombre, e.tam
	}
	for _, l := range ls {
		if l.clase != letraAmpliada {
			continue
		}
		// La copia lo tiene todo: también escribe lo que ya tenía la original.
		var amp *fuenteAmpliada
		c.nombre = e.nombre
		for _, k := range ls {
			if k.clase == letraAmpliada {
				r, _ := utf8.DecodeRuneInString(k.texto)
				amp = c.registrarAmpliada(e.fuente, []rune{r}, []int{letraAmpliada}, []uint32{k.codigo}, map[uint32]float64{k.codigo: k.mil})
			}
		}
		return c.nombreDe(letraAmpliada, e.fuente, amp), e.tam
	}
	if e.pagina != c.pagina && e.fuente != nil {
		origen := e.origen
		if origen == nil {
			origen = e.fuente.origen
		}
		if origen != nil {
			if cat, ok := c.ed.doc.resolver(c.recursos["Font"]).(pdfDict); ok {
				if ref, ok := origen.(pdfRef); ok && cat[e.nombre] == ref {
					return e.nombre, e.tam
				}
			}
			if c.copias == nil {
				c.copias = map[*fuentePDF]pdfName{}
			}
			if nombre, ok := c.copias[e.fuente]; ok {
				return nombre, e.tam
			}
			nombre := c.nombreLibre("SytueEditC")
			c.copias[e.fuente] = nombre
			c.usar(nombre, destinoFuente{origen: origen})
			return nombre, e.tam
		}
	}
	return e.nombre, e.tam
}

// hexDe es lo que se escribe para que se pinte la letra con la fuente de fuenteDe.
func (c *contextoFuente) hexDe(l letraPuesta) string {
	if l.clase == letraSustituida {
		if !l.esEspacio() {
			c.ed.informe.sustituidas++
		}
		return strings.Trim(c.ed.reserva(l.estilo.deReserva()).glifos(l.texto), "<>")
	}
	return strings.ToUpper(hex.EncodeToString(l.estilo.fuente.anexarCodigo(nil, l.codigo)))
}

// textoCambiado pone en su sitio lo que se escribe en lugar del operador k, y detrás de un
// ET, los textos que salen de los suyos.
func (ed *editorDeContenido) textoCambiado(n *nivelCambiado, k int, r *lecturaDeNivel, c *cambioDeOperador) error {
	if n.ops[k].op == "ET" && len(n.pendientes[k]) > 0 {
		n.piezas[k] = append([]dibujoNuevo{{dibujo: "ET", mover: identidad}}, n.pendientes[k]...)
		n.cortes[k] = r.corte()
		return nil
	}
	if c == nil {
		return nil
	}
	if c.quitar {
		n.pag.quitados[k] = true
		return nil
	}
	if c.enLugar != "" {
		n.piezas[k] = []dibujoNuevo{{dibujo: c.enLugar, mover: identidad}}
		return nil
	}
	if c.marca != "" {
		n.marcas[k] = c.marca
		n.piezas[k] = []dibujoNuevo{{dibujo: c.marca, mover: identidad}}
		return nil
	}
	if c.texto == nil {
		return nil
	}
	return ed.escribirTextoCambiado(n, k, r, c.texto)
}

func (ed *editorDeContenido) escribirTextoCambiado(n *nivelCambiado, k int, r *lecturaDeNivel, s *escrituraDeTexto) error {
	x := s.x
	esquinas := s.enLaPagina()
	recorte := r.estado().recorte
	fuera := s.pluma.empezada && !recorte.deja([4][2]float64(esquinas))
	cuerpo := s.pluma.b.String()
	mot := ""
	if cuerpo != "" && s.moverMotivo != (matriz{}) && s.moverMotivo != identidad {
		mot = ed.motivosMovidos(n, r, &cambioDeOperador{mover: s.moverMotivo})
	}
	if (fuera || s.frente) && x.fin > k && r.repetible() {
		caja := cajaDePuntos(esquinas)
		d := dibujoNuevo{dibujo: mot + "BT\n" + cuerpo + "ET", aparte: true, mover: identidad, libre: &caja, estado: r.corteLibre()}
		if s.frente {
			d.orden = ordenFrente
		}
		n.pendientes[x.fin] = append(n.pendientes[x.fin], d)
		cuerpo, mot = "", ""
	} else if fuera && cajaVacia(cajaComun(cajaDePuntos(esquinas), recorte.caja)) {
		return inputError("That text cannot leave its place: it is cut out with a shape, or its page is damaged.")
	}
	antes := ""
	if !s.quita {
		if antes = string(n.contenido[n.ops[k].ini:n.ops[k].fin]) + "\n"; s.marca != "" {
			antes = s.marca + antes + "EMC\n"
		}
	}
	n.piezas[k] = []dibujoNuevo{{dibujo: "\n" + antes + s.conLoDeDetras(mot+cuerpo, mot != ""), mover: identidad}}
	return n.rayasNuevas(k, r, s)
}

// conLoDeDetras deja todo como lo dejaba el operador que había.
func (s *escrituraDeTexto) conLoDeDetras(cuerpo string, restaurarColor bool) string {
	x := s.x
	var p pluma
	op := x.nivel.ops[x.k].op
	if cuerpo != "" {
		p = pluma{fuente: s.pluma.fuente, tam: s.pluma.tam, tc: s.pluma.tc, tw: s.pluma.tw, th: s.pluma.th, ts: s.pluma.ts, color: s.pluma.color, trazo: s.pluma.trazo}
		p.b.WriteString(cuerpo)
		p.ponerFuente(x.nombre, x.st.tamano)
		p.ponerEspaciado(x.st.espCar, x.st.espPal, x.st.escalaH, x.st.subida)
		if restaurarColor {
			p.color, p.trazo = "", ""
			modo := x.st.modoRender
			if x.st.patTrazo != nil {
				modo = 2
			}
			p.ponerColor(x.color, x.trazo, modo)
		} else {
			p.ponerColor(x.color, x.trazo, x.st.modoRender)
		}
	} else if s.quita && op == `"` {
		p.b.WriteString(numPDFDecimales(x.st.espPal, 5) + " Tw " + numPDFDecimales(x.st.espCar, 5) + " Tc ")
	}
	linea, punto := x.loQueSigue()
	desde := x.linea
	switch {
	case cuerpo != "" && (linea || punto):
		p.b.WriteString(matrizTm(x.linea))
	case cuerpo == "" && s.quita && (op == "'" || op == `"`):
		p.b.WriteString("T* ")
		desde = x.antes
	case cuerpo == "" && s.quita:
		desde = x.antes
	default:
		punto = false
	}
	if punto {
		p.b.WriteString(x.avance(desde))
	}
	return p.b.String()
}

// loQueSigue dice qué necesita lo que viene detrás: la matriz de la línea, y también el
// punto en que acababa el texto.
func (x *textoMostrado) loQueSigue() (linea, punto bool) {
	for _, o := range x.nivel.ops[x.k+1:] {
		switch o.op {
		case "BT", "ET", "Tm":
			return false, false
		case "Td", "TD", "T*", "'", `"`:
			return true, false
		case "Tj", "TJ":
			return true, true
		}
	}
	return false, false
}

// avance lleva la matriz de texto de `desde` a donde acababa el operador, sin pintar.
func (x *textoMostrado) avance(desde matriz) string {
	vuelta, ok := desde.inversa()
	if !ok {
		return ""
	}
	dx, dy := puntoEn(vuelta, x.despues[4], x.despues[5])
	n := -dx * 1000 / (x.st.tamano * x.st.escalaH)
	if x.st.fuente.vertical {
		n = -dy * 1000 / x.st.tamano
	}
	if math.Abs(n) < 1e-3 {
		return ""
	}
	return "[" + numPDFDecimales(n, 3) + "] TJ "
}
