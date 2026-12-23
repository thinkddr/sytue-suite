// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package xmlpy lee, cambia y escribe XML como `xml.etree.ElementTree` de Python.
//
// POR QUÉ NO encoding/xml SIN MÁS. Las herramientas de Android que pasan de Python a
// Go (tools/android-widgets, tools/android-mlkit) escriben manifiestos y recursos que
// aapt2 compila a XML binario, y el XML binario guarda el NÚMERO DE LÍNEA de cada
// elemento: si el texto cambia de forma, cambian los bytes del AAB. Así que el árbol
// tiene que salir como lo escribía ElementTree, byte a byte:
//
//   - Las etiquetas y los atributos con espacio de nombres se guardan en la notación
//     de Clark (`{uri}local`), y al escribir todas las declaraciones `xmlns:` van en
//     la raíz, ordenadas por prefijo. El prefijo es el registrado
//     (`ET.register_namespace`, aquí el mapa que se pasa a Documento), uno de los que
//     ElementTree conoce de serie o `ns0`, `ns1`… en el orden en que aparecen.
//   - Los atributos en el orden en que se pusieron; los que se cambian, en su sitio.
//   - El texto y la cola de cada elemento tal cual se leyeron: lo que se añade sin
//     ellos queda en la misma línea que lo anterior.
//   - `<etiqueta />` (con espacio) para un elemento vacío, y la declaración
//     `<?xml version='1.0' encoding='utf-8'?>` con comillas simples.
//   - Al leer, como expat: los comentarios, las instrucciones de proceso y el
//     DOCTYPE desaparecen; los saltos de línea de un atributo pasan a espacios (los
//     `&#10;` no) y los \r\n del texto a \n.
//
// Las búsquedas son las de ElementPath que usaban los guiones (`find("etiqueta")`,
// `find("etiqueta[@atributo='valor']")`, `find(".//*[@atributo='valor']")`,
// `findall("a/b")`), con nombre propio.
package xmlpy

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// EspacioXML es el espacio de nombres del prefijo `xml`, que nunca se declara.
const EspacioXML = "http://www.w3.org/XML/1998/namespace"

// prefijosDeSerie son los de `_namespace_map` de ElementTree.
var prefijosDeSerie = map[string]string{
	EspacioXML:                     "xml",
	"http://www.w3.org/1999/xhtml": "html",
	"http://www.w3.org/1999/02/22-rdf-syntax-ns#": "rdf",
	"http://schemas.xmlsoap.org/wsdl/":            "wsdl",
	"http://www.w3.org/2001/XMLSchema":            "xs",
	"http://www.w3.org/2001/XMLSchema-instance":   "xsi",
	"http://purl.org/dc/elements/1.1/":            "dc",
}

// Atributo es un atributo, con el nombre en la notación de Clark.
type Atributo struct {
	Nombre, Valor string
}

// Elemento es un `Element` de ElementTree. Texto y Cola vacíos son el None de Python.
type Elemento struct {
	Etiqueta  string
	Atributos []Atributo
	Texto     string
	Cola      string
	Hijos     []*Elemento
}

// Nuevo es `ET.Element(etiqueta, {…})`.
func Nuevo(etiqueta string, atributos ...Atributo) *Elemento {
	return &Elemento{Etiqueta: etiqueta, Atributos: atributos}
}

// Sub es `ET.SubElement(e, etiqueta, {…})`.
func (e *Elemento) Sub(etiqueta string, atributos ...Atributo) *Elemento {
	h := Nuevo(etiqueta, atributos...)
	e.Hijos = append(e.Hijos, h)
	return h
}

// Valor es `e.get(nombre)`: el valor y si está.
func (e *Elemento) Valor(nombre string) (string, bool) {
	for _, a := range e.Atributos {
		if a.Nombre == nombre {
			return a.Valor, true
		}
	}
	return "", false
}

// Poner es `e.set(nombre, valor)`: en su sitio si ya estaba, al final si no.
func (e *Elemento) Poner(nombre, valor string) {
	for i := range e.Atributos {
		if e.Atributos[i].Nombre == nombre {
			e.Atributos[i].Valor = valor
			return
		}
	}
	e.Atributos = append(e.Atributos, Atributo{nombre, valor})
}

// PonerVarios es `e.attrib.update({…})`, en el orden dado.
func (e *Elemento) PonerVarios(atributos []Atributo) {
	for _, a := range atributos {
		e.Poner(a.Nombre, a.Valor)
	}
}

// Primero es `e.find(etiqueta)`: el primer hijo con esa etiqueta («*», cualquiera).
func (e *Elemento) Primero(etiqueta string) *Elemento {
	return e.ConAtributo(etiqueta, "", "")
}

// Todos es `e.findall(etiqueta)`: los hijos con esa etiqueta, en orden.
func (e *Elemento) Todos(etiqueta string) []*Elemento {
	var salida []*Elemento
	for _, h := range e.Hijos {
		if etiqueta == "*" || h.Etiqueta == etiqueta {
			salida = append(salida, h)
		}
	}
	return salida
}

// Ruta es `e.findall("a/b/c")`: los nietos por ese camino, en el orden del documento.
func (e *Elemento) Ruta(etiquetas ...string) []*Elemento {
	actuales := []*Elemento{e}
	for _, etiqueta := range etiquetas {
		siguientes := make([]*Elemento, 0, len(actuales))
		for _, a := range actuales {
			siguientes = append(siguientes, a.Todos(etiqueta)...)
		}
		actuales = siguientes
	}
	return actuales
}

// ConAtributo es `e.find("etiqueta[@nombre='valor']")`: el primer hijo con esa
// etiqueta («*», cualquiera) y ese atributo. Sin nombre, no mira los atributos.
func (e *Elemento) ConAtributo(etiqueta, nombre, valor string) *Elemento {
	for _, h := range e.Hijos {
		if (etiqueta == "*" || h.Etiqueta == etiqueta) && h.tiene(nombre, valor) {
			return h
		}
	}
	return nil
}

// DescendienteConAtributo es `e.find(".//*[@nombre='valor']")`: el primer
// descendiente (no e) con ese atributo, en el orden del documento.
func (e *Elemento) DescendienteConAtributo(nombre, valor string) *Elemento {
	for _, h := range e.Hijos {
		if h.tiene(nombre, valor) {
			return h
		}
		if d := h.DescendienteConAtributo(nombre, valor); d != nil {
			return d
		}
	}
	return nil
}

func (e *Elemento) tiene(nombre, valor string) bool {
	if nombre == "" {
		return true
	}
	v, ok := e.Valor(nombre)
	return ok && v == valor
}

// Indice es `list(e).index(hijo)`, o -1.
func (e *Elemento) Indice(hijo *Elemento) int {
	for i, h := range e.Hijos {
		if h == hijo {
			return i
		}
	}
	return -1
}

// Insertar es `e.insert(i, hijo)`.
func (e *Elemento) Insertar(i int, hijo *Elemento) {
	e.Hijos = append(e.Hijos, nil)
	copy(e.Hijos[i+1:], e.Hijos[i:])
	e.Hijos[i] = hijo
}

// Anadir es `e.append(hijo)`.
func (e *Elemento) Anadir(hijo *Elemento) { e.Hijos = append(e.Hijos, hijo) }

// --- Lectura ---------------------------------------------------------------------

// Leer es `ET.parse(ruta).getroot()`.
func Leer(ruta string) (*Elemento, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: el fichero que nombra quien llama.
	if err != nil {
		return nil, err
	}
	raiz, err := Analizar(datos)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	return raiz, nil
}

// abierto es un elemento aún sin cerrar: su nombre tal cual y sus espacios de nombres.
type abierto struct {
	elemento *Elemento
	nombre   xml.Name
	espacios map[string]string // prefijo → uri; "" es el espacio por omisión
}

// lector es el TreeBuilder de ElementTree: junta el texto hasta el siguiente
// elemento y lo pone en el texto del último abierto o en la cola del último cerrado.
type lector struct {
	pila    []abierto
	raiz    *Elemento
	ultimo  *Elemento
	cola    bool
	pendite strings.Builder
}

// Analizar es `ET.fromstring(datos)`.
func Analizar(datos []byte) (*Elemento, error) {
	datos = bytes.TrimPrefix(datos, []byte("\xef\xbb\xbf"))
	d := xml.NewDecoder(bytes.NewReader(normalizarAtributos(datos)))
	d.Strict = true
	d.CharsetReader = juegoDeCaracteres
	var l lector
	for {
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if err := l.token(tok); err != nil {
			return nil, err
		}
	}
	switch {
	case l.raiz == nil:
		return nil, errors.New("no element found")
	case len(l.pila) > 0:
		return nil, fmt.Errorf("no element found: <%s> sin cerrar", nombreCrudo(l.pila[len(l.pila)-1].nombre))
	}
	return l.raiz, nil
}

func (l *lector) token(tok xml.Token) error {
	switch t := tok.(type) {
	case xml.StartElement:
		return l.abrir(t)
	case xml.EndElement:
		return l.cerrar(t)
	case xml.CharData:
		if len(l.pila) == 0 {
			if len(bytes.TrimLeft(t, " \t\r\n")) > 0 {
				return errors.New("syntax error: texto fuera del elemento raíz")
			}
			return nil
		}
		l.pendite.Write(t)
	default: // comentarios, instrucciones de proceso y el DOCTYPE: ElementTree no los guarda
	}
	return nil
}

func (l *lector) volcar() {
	if l.pendite.Len() == 0 {
		return
	}
	if l.ultimo != nil {
		if l.cola {
			l.ultimo.Cola = l.pendite.String()
		} else {
			l.ultimo.Texto = l.pendite.String()
		}
	}
	l.pendite.Reset()
}

func (l *lector) abrir(t xml.StartElement) error {
	if l.raiz != nil && len(l.pila) == 0 {
		return errors.New("junk after document element")
	}
	l.volcar()
	espacios := map[string]string{}
	if len(l.pila) > 0 {
		espacios = l.pila[len(l.pila)-1].espacios
	}
	propios := false
	var atributos []xml.Attr
	for _, a := range t.Attr {
		prefijo, ok := declaracion(a.Name)
		if !ok {
			atributos = append(atributos, a)
			continue
		}
		if prefijo != "" && a.Value == "" {
			return fmt.Errorf("cannot undeclare a prefix: xmlns:%s", prefijo)
		}
		if !propios {
			espacios = copiar(espacios)
			propios = true
		}
		espacios[prefijo] = a.Value
	}
	etiqueta, err := clark(t.Name, espacios, true)
	if err != nil {
		return err
	}
	e := Nuevo(etiqueta)
	vistos := map[string]bool{}
	for _, a := range atributos {
		nombre, err := clark(a.Name, espacios, false)
		if err != nil {
			return err
		}
		if vistos[nombre] {
			return fmt.Errorf("duplicate attribute: %s", nombreCrudo(a.Name))
		}
		vistos[nombre] = true
		e.Atributos = append(e.Atributos, Atributo{nombre, a.Value})
	}
	if len(l.pila) == 0 {
		l.raiz = e
	} else {
		padre := l.pila[len(l.pila)-1].elemento
		padre.Hijos = append(padre.Hijos, e)
	}
	l.pila = append(l.pila, abierto{elemento: e, nombre: t.Name, espacios: espacios})
	l.ultimo, l.cola = e, false
	return nil
}

func (l *lector) cerrar(t xml.EndElement) error {
	if len(l.pila) == 0 {
		return fmt.Errorf("mismatched tag: </%s>", nombreCrudo(t.Name))
	}
	arriba := l.pila[len(l.pila)-1]
	if arriba.nombre != t.Name {
		return fmt.Errorf("mismatched tag: <%s> se cierra con </%s>", nombreCrudo(arriba.nombre), nombreCrudo(t.Name))
	}
	l.volcar()
	l.pila = l.pila[:len(l.pila)-1]
	l.ultimo, l.cola = arriba.elemento, true
	return nil
}

// declaracion dice si el atributo declara un espacio de nombres y de qué prefijo.
func declaracion(n xml.Name) (string, bool) {
	switch {
	case n.Space == "" && n.Local == "xmlns":
		return "", true
	case n.Space == "xmlns":
		return n.Local, true
	}
	return "", false
}

// clark es el nombre en la notación de Clark. Un atributo sin prefijo no tiene
// espacio de nombres; un elemento sin prefijo, el de por omisión.
func clark(n xml.Name, espacios map[string]string, elemento bool) (string, error) {
	switch {
	case n.Space == "xml":
		return "{" + EspacioXML + "}" + n.Local, nil
	case n.Space == "" && !elemento:
		return n.Local, nil
	}
	uri, ok := espacios[n.Space]
	switch {
	case n.Space == "" && (!ok || uri == ""):
		return n.Local, nil
	case !ok:
		return "", fmt.Errorf("unbound prefix: %s", nombreCrudo(n))
	}
	return "{" + uri + "}" + n.Local, nil
}

func nombreCrudo(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

func copiar(m map[string]string) map[string]string {
	c := make(map[string]string, len(m)+1)
	for k, v := range m {
		c[k] = v
	}
	return c
}

// juegoDeCaracteres son los que expat entiende sin ayuda, además de UTF-8.
func juegoDeCaracteres(nombre string, entrada io.Reader) (io.Reader, error) {
	datos, err := io.ReadAll(entrada)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(nombre) {
	case "iso-8859-1", "latin-1", "latin1":
		var b strings.Builder
		for _, c := range datos {
			b.WriteRune(rune(c))
		}
		return strings.NewReader(b.String()), nil
	case "us-ascii", "ascii":
		for _, c := range datos {
			if c >= 0x80 {
				return nil, errors.New("not well-formed (invalid token): byte fuera de US-ASCII")
			}
		}
		return bytes.NewReader(datos), nil
	}
	return nil, fmt.Errorf("unknown encoding: %s", nombre)
}

// normalizarAtributos hace con los valores de los atributos lo que expat (XML 1.0
// §3.3.3): cada \t, \n, \r o \r\n literal pasa a un espacio. encoding/xml no lo
// hace, y después ya no se distingue un salto escrito de un `&#10;`, que se queda.
func normalizarAtributos(datos []byte) []byte {
	salida := make([]byte, 0, len(datos))
	for i := 0; i < len(datos); {
		if datos[i] != '<' {
			salida = append(salida, datos[i])
			i++
			continue
		}
		fin := finDeMarca(datos, i)
		if fin > i && esEtiqueta(datos[i:]) {
			salida = append(salida, normalizarEtiqueta(datos[i:fin])...)
		} else {
			salida = append(salida, datos[i:fin]...)
		}
		i = fin
	}
	return salida
}

func esEtiqueta(d []byte) bool {
	return len(d) > 1 && d[1] != '!' && d[1] != '?'
}

// finDeMarca es dónde acaba la marca que empieza en i (comentario, CDATA,
// instrucción, DOCTYPE con su subconjunto o etiqueta), o el final de los datos.
func finDeMarca(d []byte, i int) int {
	resto := d[i:]
	buscar := func(cierre string) int {
		if j := bytes.Index(resto, []byte(cierre)); j >= 0 {
			return i + j + len(cierre)
		}
		return len(d)
	}
	switch {
	case bytes.HasPrefix(resto, []byte("<!--")):
		return buscar("-->")
	case bytes.HasPrefix(resto, []byte("<![CDATA[")):
		return buscar("]]>")
	case bytes.HasPrefix(resto, []byte("<?")):
		return buscar("?>")
	}
	profundidad, comilla := 0, byte(0)
	for j := i + 1; j < len(d); j++ {
		c := d[j]
		switch {
		case comilla != 0:
			if c == comilla {
				comilla = 0
			}
		case c == '"' || c == '\'':
			comilla = c
		case c == '[':
			profundidad++
		case c == ']':
			profundidad--
		case c == '>' && profundidad <= 0:
			return j + 1
		}
	}
	return len(d)
}

func normalizarEtiqueta(etiqueta []byte) []byte {
	salida := make([]byte, 0, len(etiqueta))
	comilla := byte(0)
	for j := 0; j < len(etiqueta); j++ {
		c := etiqueta[j]
		switch {
		case comilla == 0:
			if c == '"' || c == '\'' {
				comilla = c
			}
		case c == comilla:
			comilla = 0
		case c == '\r' && j+1 < len(etiqueta) && etiqueta[j+1] == '\n':
			j++
			c = ' '
		case c == '\t' || c == '\n' || c == '\r':
			c = ' '
		}
		salida = append(salida, c)
	}
	return salida
}

// --- Escritura -------------------------------------------------------------------

// Declaracion es la que escribe `ElementTree.write(…, encoding="utf-8", xml_declaration=True)`.
const Declaracion = "<?xml version='1.0' encoding='utf-8'?>\n"

// Documento es lo que deja `ET.ElementTree(raiz).write(ruta, encoding="utf-8",
// xml_declaration=True)`, con `registrados` (uri → prefijo) como los espacios de
// `ET.register_namespace`.
func Documento(raiz *Elemento, registrados map[string]string) []byte {
	var b bytes.Buffer
	b.WriteString(Declaracion)
	nombres, espacios := nombresCualificados(raiz, registrados)
	escribirElemento(&b, raiz, nombres, espacios)
	return b.Bytes()
}

// Escribir guarda Documento(raiz, registrados) en ruta.
func Escribir(ruta string, raiz *Elemento, registrados map[string]string) error {
	return os.WriteFile(ruta, Documento(raiz, registrados), 0o666) //nolint:gosec // G306: como ElementTree.write, la umask decide.
}

type espacio struct{ uri, prefijo string }

// nombresCualificados es `_namespaces` de ElementTree: el nombre escrito de cada
// etiqueta y atributo, y los espacios que hay que declarar en la raíz.
func nombresCualificados(raiz *Elemento, registrados map[string]string) (map[string]string, []espacio) {
	nombres := map[string]string{}
	prefijos := map[string]string{} // uri → prefijo de lo ya visto
	var espacios []espacio
	anadir := func(q string) {
		if _, ok := nombres[q]; ok {
			return
		}
		if !strings.HasPrefix(q, "{") {
			nombres[q] = q
			return
		}
		uri, local := q[1:], ""
		if j := strings.LastIndex(uri, "}"); j >= 0 {
			uri, local = uri[:j], uri[j+1:]
		}
		prefijo, ok := prefijos[uri]
		if !ok {
			if prefijo, ok = registrados[uri]; !ok {
				if prefijo, ok = prefijosDeSerie[uri]; !ok {
					prefijo = "ns" + strconv.Itoa(len(espacios))
				}
			}
			if prefijo != "xml" {
				prefijos[uri] = prefijo
				espacios = append(espacios, espacio{uri, prefijo})
			}
		}
		if prefijo != "" {
			nombres[q] = prefijo + ":" + local
		} else {
			nombres[q] = local
		}
	}
	var recorrer func(e *Elemento)
	recorrer = func(e *Elemento) {
		anadir(e.Etiqueta)
		for _, a := range e.Atributos {
			anadir(a.Nombre)
		}
		for _, h := range e.Hijos {
			recorrer(h)
		}
	}
	recorrer(raiz)
	sort.SliceStable(espacios, func(i, j int) bool { return espacios[i].prefijo < espacios[j].prefijo })
	return nombres, espacios
}

func escribirElemento(b *bytes.Buffer, e *Elemento, nombres map[string]string, espacios []espacio) {
	etiqueta := nombres[e.Etiqueta]
	b.WriteString("<" + etiqueta)
	for _, s := range espacios {
		if s.prefijo != "" {
			b.WriteString(" xmlns:" + s.prefijo + `="` + escaparAtributo(s.uri) + `"`)
		} else {
			b.WriteString(` xmlns="` + escaparAtributo(s.uri) + `"`)
		}
	}
	for _, a := range e.Atributos {
		b.WriteString(" " + nombres[a.Nombre] + `="` + escaparAtributo(a.Valor) + `"`)
	}
	if e.Texto != "" || len(e.Hijos) > 0 {
		b.WriteString(">")
		b.WriteString(escaparTexto(e.Texto))
		for _, h := range e.Hijos {
			escribirElemento(b, h, nombres, nil)
		}
		b.WriteString("</" + etiqueta + ">")
	} else {
		b.WriteString(" />")
	}
	b.WriteString(escaparTexto(e.Cola))
}

// escaparTexto es `_escape_cdata`.
var escaparTexto = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace

// escaparAtributo es `_escape_attrib`.
var escaparAtributo = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;",
	"\r", "&#13;", "\n", "&#10;", "\t", "&#09;").Replace
