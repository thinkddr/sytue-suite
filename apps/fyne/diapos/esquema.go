// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// # La vista de esquema
//
// Es `slides/esquema.ts` de la web: el texto de la presentación, sin nada más. Cada caja de
// texto es una lista de renglones —uno por párrafo o elemento de lista, con su nivel— que se
// edita como texto plano, un tabulador por nivel. Al volver al HTML solo se toca lo que cambió:
// un renglón intacto conserva el suyo letra a letra, y en uno tocado las letras nuevas toman el
// formato de donde se escriben. Aquí, qué le pasa al texto; el panel, en esquema_vista.go.

const (
	// maxNivel son los niveles de lista que admite un renglón, los de PowerPoint.
	maxNivel = 8
	// saltoDeLinea es un salto DENTRO del párrafo (Mayús+Intro): en el texto plano, un
	// carácter a la vista.
	saltoDeLinea = '↵'
)

// Renglon es un párrafo (nivel 0) o un elemento de lista, con su profundidad.
type Renglon struct {
	Nivel int
	Texto string
}

// listaHTML es una lista abierta. Dos renglones son de la misma si comparten el puntero.
type listaHTML struct{ etiqueta, abre string }

type bloqueHTML struct {
	etiqueta string
	abre     string // la etiqueta de apertura tal cual, con sus atributos
	dentro   string
	listas   []*listaHTML
}

var (
	reNombreHTML  = expresion.Perezosa(`(?i)^<(/?)([a-z][a-z0-9]*)`)
	reBloqueLlano = expresion.Perezosa(`^(?:p|div|h[1-6])$`)
	reEnLinea     = expresion.Perezosa(`^(?:a|abbr|b|bdi|bdo|br|cite|code|del|em|font|i|ins|kbd|mark|q|s|samp|small|span|strike|strong|sub|sup|u|var)$`)
	reBr          = expresion.Perezosa(`(?i)^<br\b`)
	reMarcas      = expresion.Perezosa(`(?i)\s(?:value|id|data-[\w-]+)=(?:"[^"]*"|'[^']*')`)
	reAbre        = expresion.Perezosa(`(?i)^<[a-z0-9]+`)
)

// lectorDeBloques reparte el HTML de una caja en párrafos y elementos de lista.
type lectorDeBloques struct {
	out     []bloqueHTML
	listas  []*listaHTML
	abierto *bloqueHTML
	// suelto: el abierto es texto fuera de todo párrafo, el primer renglón que deja un
	// navegador al escribir.
	suelto bool
}

func (l *lectorDeBloques) cerrar() {
	if l.abierto != nil {
		l.out = append(l.out, *l.abierto)
	}
	l.abierto, l.suelto = nil, false
}

func (l *lectorDeBloques) abrir(etiqueta, abre string) {
	l.abierto = &bloqueHTML{etiqueta: etiqueta, abre: abre, listas: slices.Clone(l.listas)}
}

func (l *lectorDeBloques) meter(crudo string) bool {
	if l.abierto == nil {
		if len(l.listas) > 0 {
			return false
		}
		l.abrir("p", "<p>")
		l.suelto = true
	}
	l.abierto.dentro += crudo
	return true
}

func (l *lectorDeBloques) lista(etiqueta, crudo string, cierra bool) bool {
	if l.abierto != nil && !l.suelto && l.abierto.etiqueta != "li" {
		return false
	}
	l.cerrar()
	if !cierra {
		l.listas = append(l.listas, &listaHTML{etiqueta: etiqueta, abre: crudo})
		return true
	}
	n := len(l.listas) - 1
	if n < 0 || l.listas[n].etiqueta != etiqueta {
		return false
	}
	l.listas = l.listas[:n]
	return true
}

func (l *lectorDeBloques) bloque(etiqueta, crudo string, cierra bool) bool {
	if l.suelto {
		l.cerrar()
	}
	if cierra {
		// El `</li>` de uno con una lista dentro llega con el renglón ya cerrado.
		if (l.abierto == nil && etiqueta != "li") || (l.abierto != nil && l.abierto.etiqueta != etiqueta) {
			return false
		}
		l.cerrar()
		return true
	}
	if l.abierto != nil || (etiqueta == "li") != (len(l.listas) > 0) {
		return false
	}
	l.abrir(etiqueta, crudo)
	return true
}

func (l *lectorDeBloques) trozo(crudo string) bool {
	m := reNombreHTML.FindStringSubmatch(crudo)
	if m == nil {
		if strings.HasPrefix(crudo, "<!") {
			return false
		}
		return (l.abierto == nil && strings.TrimSpace(crudo) == "") || l.meter(crudo)
	}
	etiqueta := strings.ToLower(m[2])
	switch {
	case reEnLinea.MatchString(etiqueta):
		// Lo que se lee de una ecuación no es lo que se escribe de ella.
		return !strings.Contains(crudo, ecuacion.Atributo) && l.meter(crudo)
	case etiqueta == "ul" || etiqueta == "ol":
		return l.lista(etiqueta, crudo, m[1] != "")
	case etiqueta == "li" || reBloqueLlano.MatchString(etiqueta):
		return l.bloque(etiqueta, crudo, m[1] != "")
	}
	return false
}

// leerBloques son los párrafos y elementos de lista de una caja, en orden; false si lleva algo
// que no son renglones (una tabla, una imagen, una cita…): esa caja se lee en el esquema y no
// se escribe.
func leerBloques(h string) ([]bloqueHTML, bool) {
	l := &lectorDeBloques{}
	for _, crudo := range reTrozo.FindAllString(h, -1) {
		if !l.trozo(crudo) {
			return nil, false
		}
	}
	if l.suelto {
		l.cerrar()
	}
	if l.abierto != nil || len(l.listas) > 0 {
		return nil, false
	}
	return l.out, true
}

func escribirBloques(bloques []bloqueHTML) string {
	var out strings.Builder
	// Las listas abiertas y si en cada una hay un elemento sin cerrar, que aloja a su sublista.
	type abierta struct {
		lista    *listaHTML
		elemento bool
	}
	var abiertas []abierta
	cerrarHasta := func(n int) {
		for len(abiertas) > n {
			a := abiertas[len(abiertas)-1]
			abiertas = abiertas[:len(abiertas)-1]
			if a.elemento {
				out.WriteString("</li>")
			}
			out.WriteString("</" + a.lista.etiqueta + ">")
		}
	}
	for _, b := range bloques {
		comunes := 0
		for comunes < len(abiertas) && comunes < len(b.listas) && abiertas[comunes].lista == b.listas[comunes] {
			comunes++
		}
		cerrarHasta(comunes)
		if len(b.listas) == 0 {
			out.WriteString(b.abre + b.dentro + "</" + b.etiqueta + ">")
			continue
		}
		if comunes == len(b.listas) && abiertas[comunes-1].elemento {
			out.WriteString("</li>")
		}
		for _, l := range b.listas[comunes:] {
			out.WriteString(l.abre)
			abiertas = append(abiertas, abierta{lista: l})
		}
		out.WriteString(b.abre + b.dentro)
		abiertas[len(abiertas)-1].elemento = true
	}
	cerrarHasta(0)
	return out.String()
}

// piezaHTML es una etiqueta (texto false) o un trozo de texto de un renglón, y dónde empieza en
// él. hueco es el `<br>` del final, que no se ve: solo da alto a un renglón vacío.
type piezaHTML struct {
	crudo        string
	letras       []rune
	texto, hueco bool
	en           int
}

func (p piezaHTML) fin() int { return p.en + len(p.letras) }

var blancosEnLinea = strings.NewReplacer("\t", " ", "\n", " ", "\r", " ")

func piezasDe(dentro string) ([]piezaHTML, []rune) {
	trozos := reTrozo.FindAllString(dentro, -1)
	ps := make([]piezaHTML, 0, len(trozos))
	ultima := -1
	for i, crudo := range trozos {
		p := piezaHTML{crudo: crudo}
		switch {
		case reBr.MatchString(crudo):
			p.letras, p.texto = []rune{saltoDeLinea}, true
		case len(crudo) == 1 || crudo[0] != '<':
			p.letras, p.texto = []rune(blancosEnLinea.Replace(letrasDe(crudo))), true
		}
		if p.texto {
			ultima = i
		}
		ps = append(ps, p)
	}
	if ultima >= 0 && reBr.MatchString(ps[ultima].crudo) {
		ps[ultima].letras, ps[ultima].hueco = nil, true
	}
	var texto []rune
	for i := range ps {
		ps[i].en = len(texto)
		texto = append(texto, ps[i].letras...)
	}
	return ps, texto
}

func letrasAHTML(l []rune) string {
	return strings.ReplaceAll(escaparLetras(string(l)), string(saltoDeLinea), "<br>")
}

// extremosComunes son cuántos elementos tienen en común el principio y el final de dos listas.
func extremosComunes[T comparable](a, b []T) (principio, final int) {
	tope := min(len(a), len(b))
	for principio < tope && a[principio] == b[principio] {
		principio++
	}
	for final < tope-principio && a[len(a)-1-final] == b[len(b)-1-final] {
		final++
	}
	return principio, final
}

// dondeEscribir es la pieza en la que entran las letras nuevas: la de la primera que sustituyen
// o, si no sustituyen ninguna, la de la que tienen delante; en un renglón vacío, su hueco. -1 si
// no hay ninguna.
func dondeEscribir(ps []piezaHTML, desde, hasta int) int {
	i := slices.IndexFunc(ps, func(p piezaHTML) bool {
		if len(p.letras) == 0 {
			return false
		}
		if hasta > desde || desde == 0 {
			return p.en <= desde && desde < p.fin()
		}
		return p.en < desde && desde <= p.fin()
	})
	if i < 0 {
		i = slices.IndexFunc(ps, func(p piezaHTML) bool { return p.hueco })
	}
	return i
}

// conTexto es el HTML de un renglón con el texto cambiado, tocando solo las letras que difieren.
func conTexto(dentro, nuevo string) string {
	ps, viejo := piezasDe(dentro)
	n := []rune(nuevo)
	desde, cola := extremosComunes(viejo, n)
	hasta := len(viejo) - cola
	if desde == hasta && len(n) == len(viejo) {
		return dentro
	}
	donde := dondeEscribir(ps, desde, hasta)
	if donde < 0 {
		// Vacío y sin hueco: dentro de las etiquetas que haya abiertas.
		if donde = slices.IndexFunc(ps, func(p piezaHTML) bool { return strings.HasPrefix(p.crudo, "</") }); donde < 0 {
			donde = len(ps)
		}
		ps = slices.Insert(ps, donde, piezaHTML{texto: true})
	}
	hayHueco := false
	for i, p := range ps {
		hayHueco = hayHueco || (p.hueco && i != donde)
	}
	por := letrasAHTML(n[desde : len(n)-cola])
	if len(n) == 0 && !hayHueco {
		por = "<br>"
	}
	var out strings.Builder
	for i, p := range ps {
		if !p.texto || (i != donde && (p.en >= hasta || p.fin() <= desde)) {
			out.WriteString(p.crudo)
			continue
		}
		out.WriteString(letrasAHTML(p.letras[:min(max(0, desde-p.en), len(p.letras))]))
		if i == donde {
			out.WriteString(por)
		}
		out.WriteString(letrasAHTML(p.letras[min(max(0, hasta-p.en), len(p.letras)):]))
	}
	// Un salto al final necesita otro detrás para verse, como en el navegador.
	if len(n) > 0 && n[len(n)-1] == saltoDeLinea && !hayHueco {
		out.WriteString("<br>")
	}
	return out.String()
}

func (b bloqueHTML) renglon() Renglon {
	_, texto := piezasDe(b.dentro)
	return Renglon{Nivel: len(b.listas), Texto: string(texto)}
}

func renglonesDeBloques(bs []bloqueHTML) []Renglon {
	out := make([]Renglon, 0, len(bs))
	for _, b := range bs {
		out = append(out, b.renglon())
	}
	return out
}

// renglonesDe son los renglones de una caja; false si lleva algo que no son renglones.
func renglonesDe(h string) ([]Renglon, bool) {
	bs, ok := leerBloques(h)
	return renglonesDeBloques(bs), ok
}

// sinMarcas es la apertura de un renglón que se copia: sin su número ni sus marcas propias.
func sinMarcas(abre string) string { return reMarcas.ReplaceAllString(abre, "") }

func conNivel(base bloqueHTML, nivel int, previo *bloqueHTML) bloqueHTML {
	if nivel == len(base.listas) {
		return base
	}
	if nivel < len(base.listas) {
		base.listas = slices.Clone(base.listas[:nivel])
	} else {
		// Entra en la lista del de arriba, y lo que falte es una sublista del mismo tipo.
		base.listas = nil
		if previo != nil {
			base.listas = slices.Clone(previo.listas[:min(nivel, len(previo.listas))])
		}
		etiqueta := "ul"
		if n := len(base.listas); n > 0 {
			etiqueta = base.listas[n-1].etiqueta
		}
		for len(base.listas) < nivel {
			base.listas = append(base.listas, &listaHTML{etiqueta: etiqueta, abre: "<" + etiqueta + ">"})
		}
	}
	etiqueta := base.etiqueta
	if nivel > 0 {
		etiqueta = "li"
	} else if etiqueta == "li" {
		etiqueta = "p"
	}
	if etiqueta != base.etiqueta {
		base.etiqueta = etiqueta
		base.abre = reAbre.ReplaceAllString(sinMarcas(base.abre), "<"+etiqueta)
	}
	return base
}

func bloqueVacio() bloqueHTML { return bloqueHTML{etiqueta: "p", abre: "<p>", dentro: "<br>"} }

// baseDeRenglon es de qué bloque sale el renglón `j` de los `puestos` y si es una copia. Cada
// uno sale del que sustituye; al partir un renglón, los de más salen del último, y al juntar
// varios, el último sale de todos los que quedan: así nadie pierde su formato.
func baseDeRenglon(j, puestos int, quitados []bloqueHTML, previo, siguiente *bloqueHTML) (bloqueHTML, bool) {
	if n := len(quitados); n > 0 {
		base := quitados[min(j, n-1)]
		if j == puestos-1 && n > puestos {
			base.dentro = ""
			for _, b := range quitados[j:] {
				base.dentro += b.dentro
			}
		}
		return base, j >= n
	}
	switch {
	case previo != nil:
		return *previo, true
	case siguiente != nil:
		return *siguiente, true
	}
	return bloqueVacio(), true
}

// conRenglones es el HTML de una caja con estos renglones. Los que no cambian no se tocan.
func conRenglones(h string, nuevos []Renglon) string {
	bs, ok := leerBloques(h)
	if !ok {
		return h
	}
	desde, cola := extremosComunes(renglonesDeBloques(bs), nuevos)
	quitados, puestos := bs[desde:len(bs)-cola], nuevos[desde:len(nuevos)-cola]
	if len(quitados) == 0 && len(puestos) == 0 {
		return h
	}
	var siguiente *bloqueHTML
	if desde < len(bs) {
		siguiente = &bs[desde]
	}
	out := slices.Clone(bs[:desde])
	for j, r := range puestos {
		var previo *bloqueHTML
		if len(out) > 0 {
			previo = &out[len(out)-1]
		}
		base, copia := baseDeRenglon(j, len(puestos), quitados, previo, siguiente)
		b := conNivel(base, min(r.Nivel, maxNivel), previo)
		if copia {
			b.abre = sinMarcas(b.abre)
		}
		b.dentro = conTexto(b.dentro, r.Texto)
		out = append(out, b)
	}
	return escribirBloques(append(out, bs[len(bs)-cola:]...))
}

// valorDe son los renglones como texto plano: un tabulador por nivel.
func valorDe(rs []Renglon) string {
	lineas := make([]string, 0, len(rs))
	for _, r := range rs {
		lineas = append(lineas, strings.Repeat("\t", r.Nivel)+r.Texto)
	}
	return strings.Join(lineas, "\n")
}

func leerValor(v string) []Renglon {
	lineas := strings.Split(v, "\n")
	out := make([]Renglon, 0, len(lineas))
	for _, l := range lineas {
		texto := strings.TrimLeft(l, "\t")
		out = append(out, Renglon{Nivel: min(len(l)-len(texto), maxNivel), Texto: blancosEnLinea.Replace(texto)})
	}
	return out
}

// ---- la diapositiva ----

func cajaVacia(c Caja) bool { return textoPlano(c.HTML) == "" }

// cajasDeEsquema son las cajas de texto de una diapositiva: la del título (-1 si no tiene) y
// las demás, por su puesto.
func (d *Diapo) cajasDeEsquema() (titulo int, resto []int) {
	titulo = -1
	var cajas []int
	for i, c := range d.Cajas {
		if !esTexto(c) {
			continue
		}
		cajas = append(cajas, i)
		if reEncabezado.MatchString(c.HTML) && (titulo < 0 || (cajaVacia(d.Cajas[titulo]) && !cajaVacia(c))) {
			titulo = i
		}
	}
	return titulo, slices.DeleteFunc(cajas, func(i int) bool { return i == titulo })
}

func (d *Diapo) escribirCaja(k int, valor string) {
	d.Cajas[k].HTML = conRenglones(d.Cajas[k].HTML, leerValor(valor))
}

// conTitulo es una diapositiva recién creada con ese título y sin los textos de muestra de su
// diseño.
func (d Diapo) conTitulo(titulo string) Diapo {
	d.Cajas = slices.Clone(d.Cajas)
	k, resto := d.cajasDeEsquema()
	for _, i := range resto {
		d.escribirCaja(i, "")
	}
	if k >= 0 {
		d.escribirCaja(k, titulo)
	}
	return d
}

// EscribirEnEsquema cambia el texto de la caja `k` de la diapositiva `i` por el del esquema.
func (m *Modelo) EscribirEnEsquema(i, k int, valor string) { m.Diapos[i].escribirCaja(k, valor) }

// PartirDiapo es Intro en el título: lo de detrás del cursor es el título de `nueva`. Con el
// cursor delante de todo, la nueva va antes, en blanco, y esta se queda como estaba. Dice en
// qué puesto queda la nueva.
func (m *Modelo) PartirDiapo(i, k int, antes, despues string, nueva Diapo) int {
	pos := i + 1
	if antes == "" && despues != "" {
		pos, despues = i, ""
	} else {
		m.EscribirEnEsquema(i, k, antes)
	}
	m.Diapos = slices.Insert(m.Diapos, pos, nueva.conTitulo(despues))
	return pos
}

// Ascender es Mayús+Tabulador en un párrafo: pasa a ser el título de `nueva`, que se lleva los
// renglones que tenía debajo en su caja (si el diseño tiene dónde ponerlos).
func (m *Modelo) Ascender(i, k, linea int, nueva Diapo) bool {
	bs, ok := leerBloques(m.Diapos[i].Cajas[k].HTML)
	if !ok || linea < 0 || linea >= len(bs) || len(bs[linea].listas) > 0 {
		return false
	}
	suyo, quedan, debajo := bs[linea], slices.Clone(bs[:linea]), bs[linea+1:]
	nueva = nueva.conTitulo(suyo.renglon().Texto)
	if _, resto := nueva.cajasDeEsquema(); len(resto) == 0 {
		quedan = append(quedan, debajo...)
	} else if len(debajo) > 0 {
		nueva.Cajas[resto[0]].HTML = escribirBloques(debajo)
	}
	if len(quedan) == 0 {
		suyo.dentro = conTexto(suyo.dentro, "")
		quedan = []bloqueHTML{suyo}
	}
	m.Diapos[i].Cajas[k].HTML = escribirBloques(quedan)
	m.Diapos = slices.Insert(m.Diapos, i+1, nueva)
	return true
}

// soloTexto dice si no lleva más que texto: es lo que se puede juntar con la de delante, o
// borrar sin preguntar.
func (d *Diapo) soloTexto() bool {
	return !slices.ContainsFunc(d.Cajas, func(c Caja) bool { return !esTexto(c) }) &&
		len(d.Conectores) == 0 && d.Notas == "" && d.Narracion == nil && d.ImagenFondo == ""
}

// Degradar es Tabulador en el título: la diapositiva entera pasa a ser texto de la de delante,
// detrás de lo que tuviera. False si perdería algo (imágenes, notas…) o si no hay dónde ponerlo.
func (m *Modelo) Degradar(i int) bool {
	if i <= 0 || i >= len(m.Diapos) || !m.Diapos[i].soloTexto() {
		return false
	}
	d, previa := &m.Diapos[i], &m.Diapos[i-1]
	_, cuerpos := previa.cajasDeEsquema()
	if len(cuerpos) == 0 {
		return false
	}
	destino := &previa.Cajas[cuerpos[len(cuerpos)-1]]
	suyos, ok := leerBloques(destino.HTML)
	if !ok {
		return false
	}
	titulo, resto := d.cajasDeEsquema()
	if titulo >= 0 {
		resto = slices.Insert(resto, 0, titulo)
	}
	var nuevos []bloqueHTML
	for _, k := range resto {
		bs, ok := leerBloques(d.Cajas[k].HTML)
		if !ok {
			return false
		}
		if cajaVacia(d.Cajas[k]) {
			continue
		}
		if k == titulo { // deja de serlo: su texto, sin la letra grande
			for j := range bs {
				b := bloqueVacio()
				b.dentro = conTexto("", bs[j].renglon().Texto)
				bs[j] = b
			}
		}
		nuevos = append(nuevos, bs...)
	}
	if cajaVacia(*destino) && len(nuevos) > 0 {
		suyos = nil
	}
	destino.HTML = escribirBloques(append(slices.Clone(suyos), nuevos...))
	m.quitarDiapo(i)
	return true
}

// BorrarSiVacia es Retroceso en un título vacío: quita la diapositiva si no tenía nada.
func (m *Modelo) BorrarSiVacia(i int) bool {
	if len(m.Diapos) <= 1 || !m.Diapos[i].soloTexto() ||
		slices.ContainsFunc(m.Diapos[i].Cajas, func(c Caja) bool { return !cajaVacia(c) }) {
		return false
	}
	m.quitarDiapo(i)
	return true
}
