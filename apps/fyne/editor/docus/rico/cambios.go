// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// El CONTROL DE CAMBIOS de la web (`trackchanges.ts` y §«Control de cambios» de
// `canvas/exec.ts`), con el mismo HTML: lo tecleado va en `<ins data-track …>`, lo borrado
// en `<del data-track …>` —no se quita—, cada marca con su autor, su sello de tiempo y el
// color de su autor en línea (`style="--sytue-track:var(--sytue-avatar-N)"`). El modo del
// documento viaja en la sentinela del frente del HTML.
//
// Difiere de la web, a propósito, en tres sitios donde la web tiene un «MVP» declarado:
//   - borrar conserva el formato de lo borrado (la web lo aplana en un `<del>` de texto);
//   - una selección que cruza párrafos se marca párrafo a párrafo, sin fundirlos (la web
//     los funde y ese cambio de estructura no se puede rechazar);
//   - lo propio sin aceptar se RETIRA también dentro de una selección más ancha (la web
//     solo si la selección cae entera dentro de la inserción).
//
// Las tres dejan marcas que la web lee, lista y resuelve igual.

// Sentinela es `TRACK_SENTINEL`: el documento está «en control de cambios». Va al frente
// del HTML guardado y no entra en el árbol, para que nadie la borre al teclear.
const Sentinela = "<!--sytue-track-->"

// Autor es el de una marca: el nombre visible y el id estable (el `sub` de la sesión).
type Autor struct{ Nombre, ID string }

// AutorReserva es el de la web sin sesión (`currentAuthor`).
var AutorReserva = Autor{Nombre: "Autor", ID: "anon"}

// Rastreo dice si el documento está en control de cambios.
func (d *Documento) Rastreo() bool { return d.rastreo }

// PonerRastreo enciende o apaga el control de cambios: cambia la sentinela, no las marcas.
func (d *Documento) PonerRastreo(on bool) { d.rastreo = on }

// esPista dice si n es una marca del control de cambios.
func esPista(n *html.Node) bool {
	return n != nil && n.Type == html.ElementNode && n.Namespace == "" &&
		(n.DataAtom == atom.Ins || n.DataAtom == atom.Del) && tieneAtributo(n, "data-track")
}

// rePista es el `style` que escribe `trackAttrs`, y lo único que se admite en él.
var rePista = expresion.Perezosa(`^\s*--sytue-track\s*:\s*var\(\s*--sytue-(avatar-[1-6])\s*\)\s*;?\s*$`)

// colorPista es el color de una marca: el de su autor, o `--sytue-avatar-1` si no lo dice
// (`var(--sytue-track, var(--sytue-avatar-1))` de `editor.css`). El papel es blanco en los
// dos temas, así que es siempre el del tema claro.
func colorPista(n *html.Node) color.NRGBA {
	token := "avatar-1"
	if m := rePista.FindStringSubmatch(atributo(n, "style")); m != nil {
		token = m[1]
	}
	return tokens.Color(token, tokens.Light)
}

// estiloPista es cómo pinta `editor.css` una marca: en el color de su autor; lo insertado
// subrayado y con un fondo del 10 %, y lo borrado tachado y al 75 % (`opacity: 0.75`, que
// sobre el papel es la misma tinta con alfa).
func estiloPista(e Estilo, n *html.Node) Estilo {
	c := colorPista(n)
	movido := atributo(n, model.AtributoTrackMovido) != ""
	e.Color = c
	if n.DataAtom == atom.Ins {
		e.Subrayado, e.Raya, e.Fondo = true, efectos.Raya{}, conAlfa(c, 0.1)
		if movido {
			e.Raya.Clase = efectos.RayaDoble
		}
		return e
	}
	// El fondo que haya es el de una caja de FUERA (la inserción de otro): la opacidad
	// del borrado no lo toca.
	e.Tachado, e.TachadoDoble = true, movido
	e.Color.A = uint8(float32(e.Color.A)*0.75 + 0.5)
	return e
}

// nuevaPista es la marca de `trackAttrs`, sin el texto.
func nuevaPista(etiqueta string, a Autor, ts int64) *html.Node {
	return elemento(etiqueta,
		html.Attribute{Key: "data-track"},
		html.Attribute{Key: "data-author", Val: a.Nombre},
		html.Attribute{Key: "data-author-id", Val: a.ID},
		html.Attribute{Key: "data-ts", Val: strconv.FormatInt(ts, 10)},
		html.Attribute{Key: "style", Val: "--sytue-track:var(--sytue-" + tokens.Persona(a.ID) + ")"})
}

// pistaDe es la marca más de dentro de una cadena (la que envuelve directamente el texto),
// o nil.
func pistaDe(c []*html.Node) *html.Node {
	for _, v := range slices.Backward(c) {
		if esPista(v) {
			return v
		}
	}
	return nil
}

func mismaPista(a, b *html.Node) bool {
	return esPista(a) && esPista(b) && a.DataAtom == b.DataAtom && atributo(a, "data-author-id") == atributo(b, "data-author-id") &&
		atributo(a, model.AtributoTrackMovido) == atributo(b, model.AtributoTrackMovido)
}

// propia dice si la runa i está en una inserción de ese autor aún sin aceptar.
func (e *Edicion) propia(i int, a Autor) bool {
	return e.enInsercion(i, a) || e.EsInsercionDe(i, a)
}

// enInsercion es propia sin contar lo que está marcado entero: el texto que se escriba al lado de una
// ecuación no entra en su marca.
func (e *Edicion) enInsercion(i int, a Autor) bool {
	return slices.ContainsFunc(e.cadenas[i], func(n *html.Node) bool {
		return esPista(n) && n.DataAtom == atom.Ins && atributo(n, "data-author-id") == a.ID
	})
}

// EsInsercionDe dice si el objeto que ocupa la runa i lo ha insertado, entero, ese autor.
func (e *Edicion) EsInsercionDe(i int, a Autor) bool {
	n := e.objeto(i)
	return n != nil && claseDeNodo(n) == model.MarcaInsercion && atributo(n, "data-author-id") == a.ID
}

func borrada(c []*html.Node) bool {
	return slices.ContainsFunc(c, func(n *html.Node) bool {
		return esPista(n) && n.DataAtom == atom.Del || claseDeNodo(n) == model.MarcaBorrado
	})
}

// marcaEntera marca un elemento como insertado o borrado entero (`marcarNodo`).
func marcaEntera(n *html.Node, tipo string, a Autor, ts int64) {
	model.AutorDeMarcas{Nombre: a.Nombre, ID: a.ID, TS: ts}.MarcarNodo(n, tipo)
}

// deMarcaEntera dice si lo borrado en la runa i se marca entero: una ecuación o una imagen, que en un
// `<del>` no contarían.
func (e *Edicion) deMarcaEntera(i int) bool {
	n := e.objeto(i)
	return n != nil && (esEcuacion(n) || n.DataAtom == atom.Img)
}

// InsertarRastreado es `trackInsert` con el cursor en pos: lo escrito va en una inserción
// de `a`. Si lo de al lado ya es una inserción suya, crece esa; dentro de un borrado o de
// la inserción de otro, la nueva va aparte (la web la metería dentro de la del otro).
func (e *Edicion) InsertarRastreado(pos int, texto string, a Autor, ts int64) {
	pos = max(0, min(pos, len(e.runas)))
	nuevo := limpiar(texto)
	if len(nuevo) == 0 {
		return
	}
	var cadena []*html.Node
	if pos > 0 && e.enInsercion(pos-1, a) && (!e.hayPendiente || e.pendienteEn != pos) {
		cadena = e.sinObjeto(pos - 1) // crece la suya, con su formato
	} else {
		cadena = slices.DeleteFunc(slices.Clone(e.hereda(pos)), esPista)
		cadena = append(slices.Clip(cadena), nuevaPista("ins", a, ts))
	}
	cadenas := slices.Clone(e.cadenas[:pos])
	for range nuevo {
		cadenas = append(cadenas, cadena)
	}
	e.cadenas = append(cadenas, e.cadenas[pos:]...)
	e.runas = slices.Concat(e.runas[:pos], nuevo, e.runas[pos:])
	e.hayPendiente = false
	e.fundirPistas()
	e.reescribir()
}

// BorrarRastreado es `deleteLiveRange` en [desde, hasta): lo borrado se MARCA con un
// `<del>` de `a` en vez de quitarse, y devuelve dónde queda el cursor —delante de lo
// marcado con Retroceso (`atras`), detrás si no—, como el que «salta» lo borrado, y si ha cambiado algo.
//
// Lo que NO se marca, como en la web: lo que ya estaba borrado (el cursor lo salta), lo
// que el propio autor insertó sin aceptar (se retira, sin más) y los saltos de línea y los
// campos, que en la web no tienen texto que envolver y se quitan. Una ecuación y una imagen se marcan
// enteras.
func (e *Edicion) BorrarRastreado(desde, hasta int, a Autor, ts int64, atras bool) (int, bool) {
	desde, hasta = max(0, min(desde, len(e.runas))), max(0, min(hasta, len(e.runas)))
	if desde >= hasta {
		return desde, false
	}
	// Todo dentro de UN borrado: solo se mueve el cursor, al borde de ese borrado.
	if del := pistaDe(e.cadenas[desde]); del != nil && del.DataAtom == atom.Del && e.todoEn(desde, hasta, del) {
		i, j := e.racha(desde, del)
		if atras {
			return i, false
		}
		return j, false
	}
	if !slices.ContainsFunc(e.cadenas[desde:hasta], func(c []*html.Node) bool { return !borrada(c) }) {
		if atras {
			return desde, false
		}
		return hasta, false
	}
	marca := nuevaPista("del", a, ts)
	var runas []rune
	var cadenas [][]*html.Node
	primera, ultima := -1, -1
	for i, r := range e.runas {
		c := e.cadenas[i]
		if i >= desde && i < hasta {
			switch {
			case e.propia(i, a) || r == '\n' || r == ObjetoRuna && !e.deMarcaEntera(i):
				continue // se quita
			case !borrada(c):
				if e.deMarcaEntera(i) {
					marcaEntera(e.objeto(i), "del", a, ts)
				} else {
					c = append(slices.Clip(c), marca)
				}
				if primera < 0 {
					primera = len(runas)
				}
				ultima = len(runas)
			}
		}
		runas, cadenas = append(runas, r), append(cadenas, c)
	}
	e.runas, e.cadenas = runas, cadenas
	e.hayPendiente = false
	e.fundirPistas()
	e.reescribir()
	switch {
	case primera < 0:
		return desde, true
	case atras:
		i, _ := e.racha(primera, pistaDe(e.cadenas[primera]))
		return i, true
	}
	_, j := e.racha(ultima, pistaDe(e.cadenas[ultima]))
	return max(j, ultima+1), true
}

// todoEn dice si todas las runas de [desde, hasta) llevan esa marca.
func (e *Edicion) todoEn(desde, hasta int, n *html.Node) bool {
	for i := desde; i < hasta; i++ {
		if !slices.Contains(e.cadenas[i], n) {
			return false
		}
	}
	return true
}

// racha es el tramo [i, j) de runas seguidas que lleva la marca n y contiene la runa p.
func (e *Edicion) racha(p int, n *html.Node) (int, int) {
	i, j := p, p
	for i > 0 && slices.Contains(e.cadenas[i-1], n) {
		i--
	}
	for j < len(e.cadenas) && slices.Contains(e.cadenas[j], n) {
		j++
	}
	return i, j
}

// fundirPistas es `coalesceMark`: dos marcas seguidas, del mismo tipo y del mismo autor y
// en el mismo sitio del árbol, pasan a ser UNA —la primera, con su `data-ts`, que es el
// principio de la racha—. Se hace cambiando en las cadenas el nodo de la segunda por el de
// la primera: `construir` levanta un solo elemento para las runas que lo comparten.
func (e *Edicion) fundirPistas() {
	sust := map[*html.Node]*html.Node{}
	for i := range e.cadenas {
		c := e.cadenas[i]
		for k, n := range c {
			if s, ok := sust[n]; ok {
				c = slices.Clone(c)
				c[k] = s
			}
		}
		if i > 0 {
			ant := e.cadenas[i-1]
			for k := 0; k < len(ant) && k < len(c); k++ {
				if ant[k] == c[k] {
					continue
				}
				if !mismaPista(ant[k], c[k]) {
					break
				}
				sust[c[k]] = ant[k]
				c = slices.Clone(c)
				c[k] = ant[k]
			}
		}
		e.cadenas[i] = c
	}
}

// Cambio es un cambio rastreado: una fila del panel «Revisión» (`TrackedChange`).
type Cambio struct {
	Clase model.ClaseMarca
	Autor string
	// Movido es que no es solo eso: ha cambiado de sitio, y se resuelve con su otra mitad.
	Movido bool
	// Texto es el de la marca, o la descripción de una imagen; "" si no tiene (una raya).
	Texto string
	// TS es el `data-ts` en milisegundos, o 0 si falta o no es una fecha (`trackTime`).
	TS   int64
	nodo *html.Node
}

// Cambios lista los cambios EN ORDEN DE DOCUMENTO, con el criterio de [model.Marcas], que es el
// de la web: el ordinal de cada uno es su sitio en la lista.
func (d *Documento) Cambios() []Cambio {
	marcas := model.Marcas(d.raiz)
	out := make([]Cambio, 0, len(marcas))
	for _, n := range marcas {
		texto := textoDe(n)
		if texto == "" {
			texto = atributo(n, "alt")
		}
		out = append(out, Cambio{
			Clase: model.ClaseDeMarca(n), Autor: atributo(n, "data-author"), Texto: texto,
			TS: selloDe(atributo(n, "data-ts")), Movido: atributo(n, model.AtributoTrackMovido) != "", nodo: n,
		})
	}
	return out
}

// RastrearFormato marca los bloques a los que les ha cambiado el formato desde `antes`, que es el
// [Documento.HTML] de entonces.
func (d *Documento) RastrearFormato(antes string, a Autor, ts int64) {
	model.RastrearFormato(Parse(antes).raiz, d.raiz, model.AutorDeMarcas{Nombre: a.Nombre, ID: a.ID, TS: ts})
}

// maxSello es el último instante que admite un `Date` de JavaScript (8,64·10¹⁵ ms).
const maxSello = 8.64e15

// selloDe es `trackTime`: el sello en ms si describe una fecha real, y 0 si no.
func selloDe(crudo string) int64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(crudo), 64)
	if err != nil || n <= 0 || n > maxSello {
		return 0
	}
	return int64(n)
}

// Resolver es `resolveTrackedChanges`: acepta (o rechaza) TODOS los cambios de una vez.
// Aceptar deja el texto insertado y quita el borrado; rechazar, lo contrario. Dice si
// había alguno.
func (d *Documento) Resolver(aceptar bool) bool {
	marcas := model.Marcas(d.raiz)
	for _, n := range marcas {
		model.ResolverMarca(n, aceptar)
	}
	fundirTextos(d.raiz)
	d.Asegurar() // aceptar el borrado de todo deja el folio sin un párrafo
	return len(marcas) > 0
}

// ResolverCambio es `resolveTrackedChange`: solo el de ese ordinal; fuera de rango, nada.
func (d *Documento) ResolverCambio(i int, aceptar bool) bool {
	marcas := model.Marcas(d.raiz)
	if i < 0 || i >= len(marcas) {
		return false
	}
	model.ResolverMarca(marcas[i], aceptar)
	fundirTextos(d.raiz)
	d.Asegurar()
	return true
}

// Donde dice en qué runas del bloque está el cambio: de la primera a la última que lleva
// su marca. Un bloque marcado entero —o dentro de una fila, una lista o una tabla marcadas— las
// lleva todas; una figura o una raya no tienen ninguna, y dan [0, 0).
func (b Bloque) Donde(c Cambio) (desde, hasta int, ok bool) {
	if b.dentroDe(c.nodo) {
		return 0, len([]rune(b.Texto())), true
	}
	pos := 0
	for _, t := range b.Tramos {
		n := len([]rune(t.Texto))
		if t.Salto || t.Objeto != "" {
			n++
		}
		if t.nodo == c.nodo || slices.Contains(t.cadena, c.nodo) {
			if !ok {
				desde, ok = pos, true
			}
			hasta = pos + n
		}
		pos += n
	}
	return desde, hasta, ok
}

// dentroDe dice si el bloque entero cae en ese elemento.
func (b Bloque) dentroDe(n *html.Node) bool {
	if !b.Tipo.EsTexto() && b.primero == n {
		return true
	}
	for p := b.cont; p != nil; p = p.Parent {
		if p == n {
			return true
		}
	}
	return false
}

// Pista es la marca de ELEMENTO en la que está algo: la clase y el color de su autor. Va aparte
// de la letra —la de un `<ins>` sí es su letra— porque no es formato del texto: copiarlo o ver
// «Subrayado» encendido en la cinta no la cuenta.
type Pista struct {
	Clase  model.ClaseMarca
	Color  color.NRGBA
	Movido bool
}

// pistaDeNodo es la de n sobre la que ya hubiera por fuera, como en `editor.css`: el color sale de
// `data-track-color`, y dentro de algo que entra o sale entero su formato no dice nada.
func pistaDeNodo(fuera Pista, n *html.Node) Pista {
	clase := claseDeNodo(n)
	if clase == "" || clase == model.MarcaFormato && fuera.Clase != "" {
		return fuera
	}
	token := "avatar-1"
	if v := atributo(n, model.AtributoTrackColor); reColorPista.MatchString(v) {
		token = "avatar-" + v
	}
	return Pista{Clase: clase, Color: tokens.Color(token, tokens.Light), Movido: atributo(n, model.AtributoTrackMovido) != ""}
}

var reColorPista = expresion.Perezosa(`^[1-6]$`)

// claseDeNodo es [model.ClaseDeMarca] sin las de texto.
func claseDeNodo(n *html.Node) model.ClaseMarca {
	if esPista(n) {
		return ""
	}
	return model.ClaseDeMarca(n)
}

// atributoDeMarca dice si a es de los que una marca de elemento le añade a n, y apunta lo que no
// se entienda del formato de antes: rechazarla lo pone en el documento.
func atributoDeMarca(n *html.Node, a html.Attribute, motivos map[string]bool) bool {
	if a.Namespace != "" || claseDeNodo(n) == "" {
		return false
	}
	switch a.Key {
	case "data-author", "data-author-id", "data-ts", model.AtributoTrackMovido:
		return true
	case model.AtributoTrackNodo:
		return a.Val == "ins" || a.Val == "del"
	case model.AtributoTrackColor:
		return reColorPista.MatchString(a.Val)
	case model.AtributoTrackAntes:
		return entenderAntes(n, a.Val, motivos)
	}
	return false
}

func entenderAntes(n *html.Node, antes string, motivos map[string]bool) bool {
	viejo := model.BloqueDe(antes, n.Parent)
	if viejo == nil {
		return false
	}
	padre := &html.Node{Type: html.ElementNode, DataAtom: n.Parent.DataAtom, Data: n.Parent.Data, Attr: n.Parent.Attr}
	padre.AppendChild(viejo)
	entender(padre, 0, motivos)
	return true
}
