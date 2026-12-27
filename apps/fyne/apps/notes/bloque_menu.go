// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EL ASA DE CADA BLOQUE (⋮⋮) Y SU MENÚ: con el ratón encima de una línea, a su izquierda
// sale el asa; pulsarla abre lo que se hace con el bloque entero —subir, bajar, duplicar,
// eliminar y «Convertir en…»—, y en unas columnas, «Quitar columnas». Con el dedo no hay «encima»: las mismas acciones van en el
// menú de mantener pulsado (editor_menu.go).
//
// Cada acción es un paso de deshacer. Un bloque de una tabla no se mueve ni se duplica
// solo (rompería la rejilla): sus acciones son las de la barra de tabla.
//
// Y arrastrar el asa lleva el bloque (o la tabla, o las columnas, enteras) a otro sitio:
// una raya en el color de marca dice entre qué bloques caerá (`.notes-soltar` de la web),
// y soltarlo es un paso de deshacer (arrastre_bloque.go).

var _ desktop.Hoverable = (*zonaEdicion)(nil)

// Medidas del asa: botón de 20 × 24 dentro del carril izquierdo de 32 px (`PXZonaEdAsa`)
// en escritorio y 28 × 44 (`left-0.5 w-7 h-11`) dentro del carril de 36 px (`pl-9`) en
// táctil, con el glifo `drag` de 14 centrado dentro.
const (
	xAsaBloque           float32 = 4
	anchoAsaBloque       float32 = 20
	altoAsaBloque        float32 = 24
	xAsaBloqueTactil     float32 = 2  // `left-0.5`
	anchoAsaBloqueTactil float32 = 28 // `w-7`
	altoAsaBloqueTactil  float32 = 44 // `h-11`
	ladoAsaBloque        float32 = 16
)

func medidaAsaBloque() (x, ancho, alto float32) {
	if ui.EsTactil() {
		return xAsaBloqueTactil, anchoAsaBloqueTactil, altoAsaBloqueTactil
	}
	return xAsaBloque, anchoAsaBloque, altoAsaBloque
}

// bloqueAsaVisible es el bloque cuya asa se pinta: el arrastrado, el bloque actual en
// táctil (donde no hay hover) o el bloque bajo el puntero en escritorio.
func (z *zonaEdicion) bloqueAsaVisible() int {
	if z.e == nil || z.e.SinAsa || len(z.e.doc.Bloques) == 0 {
		return -1
	}
	if z.llevando >= 0 && z.llevando < len(z.e.doc.Bloques) {
		i, _ := z.e.doc.unidad(z.llevando)
		return i
	}
	if ui.EsTactil() {
		b := min(max(z.e.cur.B, 0), len(z.e.doc.Bloques)-1)
		i, _ := z.e.doc.unidad(b)
		return i
	}
	if z.encima >= 0 && z.encima < len(z.e.doc.Bloques) {
		i, _ := z.e.doc.unidad(z.encima)
		return i
	}
	return -1
}

// MouseIn y MouseMoved apuntan qué bloque está debajo del ratón, para su asa.
func (z *zonaEdicion) MouseIn(ev *desktop.MouseEvent) { z.MouseMoved(ev) }

func (z *zonaEdicion) MouseMoved(ev *desktop.MouseEvent) {
	if ui.EsTactil() || (z.e != nil && z.e.SinAsa) {
		return
	}
	if z.llevando >= 0 || z.asaPulsada >= 0 {
		return
	}
	b := z.bloqueEnAltura(ev.Position)
	sobre := b >= 0 && z.puntoEnCajaAsa(b, ev.Position)
	if b != z.encima || sobre != z.sobreAsa {
		z.encima = b
		z.sobreAsa = sobre
		z.Refresh()
	}
}

// MouseOut quita el asa (salvo mientras se mantiene pulsada o se arrastra).
func (z *zonaEdicion) MouseOut() {
	if z.llevando >= 0 || z.asaPulsada >= 0 {
		return
	}
	if z.encima >= 0 || z.sobreAsa {
		z.encima = -1
		z.sobreAsa = false
		z.Refresh()
	}
}

// bloqueEnAltura devuelve el primer bloque de la unidad bajo `pos`, incluyendo cuando
// el puntero se desplaza por el carril izquierdo del asa o por los huecos entre bloques.
func (z *zonaEdicion) bloqueEnAltura(pos fyne.Position) int {
	d := z.e.doc
	if len(d.Bloques) == 0 {
		return -1
	}
	if pos.X >= z.pxIzq() {
		if p, ok := z.posEn(pos); ok && p.B >= 0 && p.B < len(d.Bloques) {
			i, _ := d.unidad(p.B)
			return i
		}
	}
	m := z.maquetado()
	y := pos.Y - PYZonaEd
	mejor, dist := -1, float32(1e9)
	for i := 0; i < len(d.Bloques) && i < len(m.Bloques); {
		_, j := d.unidad(i)
		arriba, abajo := m.Bloques[i].Y, m.Bloques[i].Y+m.Bloques[i].Alto
		for k := i + 1; k < j && k < len(m.Bloques); k++ {
			arriba = min(arriba, m.Bloques[k].Y)
			abajo = max(abajo, m.Bloques[k].Y+m.Bloques[k].Alto)
		}
		var distY float32
		switch {
		case y < arriba:
			distY = arriba - y
		case y > abajo:
			distY = y - abajo
		}
		if distY < dist {
			mejor, dist = i, distY
		}
		i = j
	}
	if mejor >= 0 && dist <= tema.Rem {
		return mejor
	}
	return -1
}

// cajaAsa es dónde va el asa del bloque `b` (normalizado al principio de su unidad), en
// el sistema de la zona: dentro del carril izquierdo, alineada con su primera línea o,
// para bloques sin líneas como `<hr>`, con su caja de bloque.
func (z *zonaEdicion) cajaAsa(b int) (fyne.Position, bool) {
	if z.e == nil || b < 0 || b >= len(z.e.doc.Bloques) {
		return fyne.Position{}, false
	}
	xAsa, _, altoAsa := medidaAsaBloque()
	minY := float32(PYZonaEd)
	if ui.EsTactil() {
		minY = 0
	}
	i, _ := z.e.doc.unidad(b)
	m := z.maquetado()
	for _, l := range m.Lineas {
		if l.Bloque == i {
			y := max(PYZonaEd+l.Y+(l.Alto-altoAsa)/2, minY)
			return fyne.NewPos(xAsa, y), true
		}
	}
	if i < len(m.Bloques) {
		mb := m.Bloques[i]
		y := max(PYZonaEd+mb.Y+(mb.Alto-altoAsa)/2, minY)
		return fyne.NewPos(xAsa, y), true
	}
	return fyne.Position{}, false
}

func (z *zonaEdicion) puntoEnCajaAsa(b int, pos fyne.Position) bool {
	p, ok := z.cajaAsa(b)
	if !ok {
		return false
	}
	_, _, altoAsa := medidaAsaBloque()
	return pos.X >= 0 && pos.X <= z.pxIzq()-2 && pos.Y >= p.Y-2 && pos.Y <= p.Y+altoAsa+2
}

// asaEn devuelve el bloque cuya asa está bajo `pos`, si el punto cae en el carril del asa.
func (z *zonaEdicion) asaEn(pos fyne.Position) (int, bool) {
	if (z.e != nil && z.e.SinAsa) || pos.X < 0 || pos.X > z.pxIzq()-2 {
		return -1, false
	}
	if b := z.bloqueAsaVisible(); b >= 0 && z.puntoEnCajaAsa(b, pos) {
		return b, true
	}
	if b := z.bloqueEnAltura(pos); b >= 0 && z.puntoEnCajaAsa(b, pos) {
		return b, true
	}
	return -1, false
}

// asa pinta el botón del asa del bloque activo/bajo el ratón (fondo suave al pasar encima
// o al arrastrar + glifo). En táctil queda visible en el bloque del cursor a 28 × 44.
func (z *zonaEdicion) asa(v tema.Variante) []fyne.CanvasObject {
	b := z.bloqueAsaVisible()
	if b < 0 {
		return nil
	}
	p, ok := z.cajaAsa(b)
	if !ok {
		return nil
	}
	_, anchoAsa, altoAsa := medidaAsaBloque()
	var out []fyne.CanvasObject
	tinta := "text-subtle"
	if z.sobreAsa || z.llevando >= 0 {
		tinta = "text"
		out = append(out, rect(tema.Color("bg-subtle", v), p.X, p.Y, anchoAsa, altoAsa, tema.RadioSM))
	}
	d := iconos.TrazoDeRuta(AsaD, ladoAsaBloque, tema.Color(tinta, v))
	d.Colocar(p.X+(anchoAsa-ladoAsaBloque)/2, p.Y+(altoAsa-ladoAsaBloque)/2, ladoAsaBloque)
	return append(out, d.Objeto())
}

// tocarAsa abre el menú del bloque si el toque cae en su asa. Dice si era ahí.
func (z *zonaEdicion) tocarAsa(pos fyne.Position) bool {
	b, ok := z.asaEn(pos)
	if !ok {
		return false
	}
	z.abrirMenuAsa(b)
	return true
}

func (z *zonaEdicion) abrirMenuAsa(b int) {
	if b < 0 || b >= len(z.e.doc.Bloques) {
		return
	}
	p, ok := z.cajaAsa(b)
	if !ok {
		return
	}
	_, _, altoAsa := medidaAsaBloque()
	z.e.cur = Pos{b, inicioEditable(z.e.doc.Bloques[b])}
	z.e.ancla = z.e.cur
	z.e.menuDeBloque(z.anclaEn(fyne.NewPos(p.X, p.Y+altoAsa)))
}

// opcionesDeBloque son las acciones sobre el bloque del cursor.
func (e *EditorNota) opcionesDeBloque() []*opcionMenu {
	t := func(k string) string { return e.tr.T(k, nil) }
	b := e.cur.B
	if len(e.doc.Bloques) == 0 {
		return nil
	}
	moverUnidad := func(paso int) func() {
		return func() { e.hacer(func() { e.cur = e.doc.moverUnidad(e.cur, paso); e.ancla = e.cur }) }
	}
	iU, jU := e.doc.unidad(b)
	opcionesMoverUnidad := func() []*opcionMenu {
		var out []*opcionMenu
		if iU > 0 || e.doc.cajaFuera(iU) != nil {
			out = append(out, &opcionMenu{icono: iconos.ChevronArriba, rotulo: t("editor.moveUp"), hacer: moverUnidad(-1)})
		}
		if jU < len(e.doc.Bloques) || e.doc.cajaFuera(iU) != nil {
			out = append(out, &opcionMenu{icono: iconos.ChevronAbajo, rotulo: t("editor.moveDown"), hacer: moverUnidad(1)})
		}
		return out
	}
	// En unas columnas, el asa ofrece subir/bajar si hay bloques contiguos y siempre
	// «Quitar columnas» para deshacerlas enteras.
	if e.doc.enColumnas(b) {
		return append(opcionesMoverUnidad(), &opcionMenu{
			glifo: ColumnasD, rotulo: t("editor.removeColumns"), hacer: func() {
				e.hacer(func() { e.cur = e.doc.QuitarColumnas(e.cur); e.ancla = e.cur })
			},
		})
	}
	// En una tabla, el asa solo ofrece subir/bajar la tabla entera cuando hay otros bloques.
	if e.doc.Bloques[b].Celda.EnTabla() {
		return opcionesMoverUnidad()
	}
	mover := func(paso int) func() {
		return func() { e.hacer(func() { e.cur = e.doc.MoverBloque(e.cur, paso); e.ancla = e.cur }) }
	}
	var enlace []*opcionMenu
	if slug := e.slugDeBloque(b); slug != "" && e.AlCopiarTitulo != nil {
		enlace = []*opcionMenu{{glifo: EnlaceD, rotulo: t("note.copyHeadingLink"), hacer: func() { e.AlCopiarTitulo(slug) }}}
	}
	return slices.Concat([]*opcionMenu{
		{icono: iconos.ChevronArriba, rotulo: t("editor.moveUp"), hacer: mover(-1)},
		{icono: iconos.ChevronAbajo, rotulo: t("editor.moveDown"), hacer: mover(1)},
		{icono: iconos.Copias, rotulo: t("editor.duplicate"), hacer: func() {
			e.hacer(func() { e.cur = e.doc.DuplicarBloque(e.cur); e.ancla = e.cur })
		}},
		{icono: iconos.Papelera, rotulo: t("editor.delete"), hacer: func() {
			e.hacer(func() { e.cur = e.doc.BorrarBloque(e.cur); e.ancla = e.cur })
		}},
		nil,
		{glifo: TituloD, rotulo: t("editor.convertTo") + "…", hacer: func() {
			e.menuConvertir(e.disparadorDe("bloque"))
		}},
	}, enlace, e.opcionesDeLista())
}

// slugDeBloque es el del título del bloque `b`, con su número si se repite; vacío si no es un
// título con texto.
func (e *EditorNota) slugDeBloque(b int) string {
	es := func(x Bloque) bool { return x.Tipo == Titulo && strings.TrimSpace(x.Texto()) != "" }
	if !es(e.doc.Bloques[b]) {
		return ""
	}
	k := 0
	for _, x := range e.doc.Bloques[:b] {
		if es(x) {
			k++
		}
	}
	if ts := titulosDe(e.HTML()); k < len(ts) {
		return ts[k].slug
	}
	return ""
}

// opcionesDeLista son las de la lista (o las tareas) del cursor: ordenarla y, en las tareas,
// llevar las hechas al final o desmarcarlas (listas.go). Con un solo elemento no hay qué
// ordenar.
func (e *EditorNota) opcionesDeLista() []*opcionMenu {
	elementos, tareas := e.doc.listaEn(e.cur.B)
	opcion := func(glifo, clave, accion string) *opcionMenu {
		return &opcionMenu{glifo: glifo, rotulo: e.tr.T(clave, nil), hacer: func() {
			e.hacer(func() {
				e.cur = e.doc.OrdenarLista(e.cur, accion, comparadorDe(e.tr.Locale()))
				e.ancla = e.cur
			})
		}}
	}
	if len(elementos) < 2 {
		return nil
	}
	out := []*opcionMenu{nil, opcion(OrdenD, "editor.listSort", listaAZ)}
	if tareas {
		out = append(out, opcion(TareaD, "editor.listDoneLast", listaHechas), opcion(DeshacerD, "editor.listUncheck", listaDesmarcar))
	}
	return out
}

// menuDeBloque abre las acciones del bloque del cursor colgando de `disparador`.
func (e *EditorNota) menuDeBloque(disparador fyne.CanvasObject) {
	if o := e.opcionesDeBloque(); len(o) > 0 {
		e.mostrarMenu(disparador, e.tr.T("editor.blockMenu", nil), o)
	}
}

// menuConvertir es «Convertir en…»: los bloques en que se puede convertir el del cursor.
func (e *EditorNota) menuConvertir(disparador fyne.CanvasObject) {
	t := func(k string) string { return e.tr.T(k, nil) }
	bloque := func(glifo string, icono iconos.Icono, clave, valor string) *opcionMenu {
		return &opcionMenu{glifo: glifo, icono: icono, rotulo: t(clave), hacer: func() { e.Orden("bloque", valor) }}
	}
	e.mostrarMenu(disparador, t("editor.convertTo"), []*opcionMenu{
		bloque("", iconos.Texto, "editor.paragraph", "p"),
		bloque(TituloD, iconos.Ninguno, "editor.heading1", "h1"),
		bloque(TituloD, iconos.Ninguno, "editor.heading2", "h2"),
		bloque(TituloD, iconos.Ninguno, "editor.heading3", "h3"),
		{glifo: VinetasD, rotulo: t("editor.bulletList"), hacer: func() { e.Orden("vinetas", "") }},
		{glifo: NumerosD, rotulo: t("editor.numberedList"), hacer: func() { e.Orden("numeros", "") }},
		{glifo: TareaD, rotulo: t("editor.taskList"), hacer: func() { e.Orden("tarea", "") }},
		bloque(CitaD, iconos.Ninguno, "editor.quote", "blockquote"),
		bloque("", iconos.Codigo, "editor.codeBlock", "pre"),
	})
}

// unidad son los bloques [i, j) que se mueven juntos con el `b`: él solo, o la tabla (o
// las columnas) entera si es de una.
func (d *Documento) unidad(b int) (int, int) {
	if d.Bloques[b].Celda.EnTabla() {
		return d.rangoTabla(b)
	}
	return b, b + 1
}

// MoverBloque sube (paso −1) o baja (+1) el bloque del cursor por encima del bloque (o
// la tabla) de al lado, y devuelve dónde queda el cursor, que va con él.
func (d *Documento) MoverBloque(p Pos, paso int) Pos {
	if len(d.Bloques) == 0 || d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	return d.moverUnidad(p, paso)
}

// moverUnidad mueve el bloque del cursor, o su tabla o sus columnas enteras. Un panel o un
// desplegable se pasa de una vez —en medio lo partiría en dos—, y en el borde del suyo se sale
// de él; si es lo único que lleva, va con él.
func (d *Documento) moverUnidad(p Pos, paso int) Pos {
	i, j := d.unidad(p.B)
	caja := d.cajaFuera(i)
	if solo := caja != nil && d.cajaFuera(i-1) != caja && d.cajaFuera(j) != caja; caja != nil && !solo {
		if paso < 0 && d.cajaFuera(i-1) != caja || paso > 0 && d.cajaFuera(j) != caja {
			for k := i; k < j; k++ {
				d.Bloques[k].Caja = nil
			}
			return p
		}
	}
	a, b := i, j // lo que cambia de sitio: [a, i) con [i, j), o [i, j) con [j, b)
	switch {
	case paso < 0 && i > 0:
		a, _ = d.vecino(i-1, caja)
	case paso > 0 && j < len(d.Bloques):
		_, b = d.vecino(j, caja)
	default:
		return p
	}
	d.Bloques = slices.Concat(d.Bloques[:a], d.Bloques[j:b], d.Bloques[i:j], d.Bloques[a:i], d.Bloques[b:])
	return Pos{p.B - (i - a) + (b - j), p.O}
}

// vecino son los bloques [i, j) que se saltan juntos al mover algo de la caja `desde` por
// encima del bloque `k`: su unidad, o la caja entera si es de otra.
func (d *Documento) vecino(k int, desde *Caja) (int, int) {
	i, j := d.unidad(k)
	c := d.cajaFuera(k)
	if c == nil || c == desde {
		return i, j
	}
	for i > 0 && d.cajaFuera(i-1) == c {
		i--
	}
	for j < len(d.Bloques) && d.cajaFuera(j) == c {
		j++
	}
	return i, j
}

// DuplicarBloque pone una copia del bloque del cursor debajo de él y el cursor en ella.
func (d *Documento) DuplicarBloque(p Pos) Pos {
	if len(d.Bloques) == 0 || d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	b := d.Bloques[p.B]
	b.Tramos = slices.Clone(b.Tramos)
	d.Bloques = slices.Insert(d.Bloques, p.B+1, b)
	return Pos{p.B + 1, p.O}
}

// BorrarBloque quita el bloque del cursor entero. Si era el único, deja una línea vacía.
func (d *Documento) BorrarBloque(p Pos) Pos {
	if len(d.Bloques) == 0 || d.Bloques[p.B].Celda.EnTabla() {
		return p
	}
	d.Bloques = slices.Delete(d.Bloques, p.B, p.B+1)
	if len(d.Bloques) == 0 {
		d.Bloques = []Bloque{{Tipo: Parrafo, Etiqueta: "p"}}
	}
	b := min(p.B, len(d.Bloques)-1)
	return Pos{b, 0}
}
