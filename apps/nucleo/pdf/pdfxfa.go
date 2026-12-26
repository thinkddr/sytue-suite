// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los DATOS de un formulario XFA dinámico (LiveCycle).
//
// En un XFA dinámico el PDF no trae las páginas: trae una plantilla XML y el
// lector las genera. Este fichero no las genera —eso es pdfxfamaqueta.go, que
// las pinta para la vista—, pero el formulario se LEE y se RELLENA sin ellas,
// porque los datos van aparte: la plantilla dice qué campos hay y el paquete
// `datasets` guarda sus valores. Rellenar es escribir en `datasets`, y la vista,
// como Acrobat y Foxit, enseña el impreso con esos datos.
//
// QUÉ SE ENTIENDE de la plantilla (XFA 3.3 §4): los subformularios con nombre
// hacen de carpetas, los que no lo tienen son transparentes, y cada campo se
// enlaza al dato de su mismo nombre dentro de su carpeta. Los enlaces explícitos
// se siguen cuando son relativos (`$.a.b`) y el campo se omite si declara que no
// guarda dato (`match="none"`). Lo que no se entiende no se inventa: un enlace
// global o absoluto deja el campo con su enlace por nombre, que es donde lo
// buscaría un lector si el otro no existiera.
package pdf

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	maxBytesXFA  = 32 << 20
	maxNodosXFA  = 400_000
	maxFondoXFA  = 96
	maxCamposXFA = 5000
)

// nodoXML es un árbol XML mínimo que conserva los nombres TAL COMO VIENEN
// (con su prefijo): reescribir los datos no puede cambiarles el espacio de
// nombres, y el codificador de la biblioteca estándar lo haría.
type nodoXML struct {
	nombre string // "" en un nodo de texto o crudo
	attrs  []xml.Attr
	hijos  []*nodoXML
	texto  string // texto (nombre == "") o trozo crudo (crudo == true)
	crudo  bool   // comentario o instrucción de proceso: se reescribe igual
}

func nombreCrudo(n xml.Name) string {
	if n.Space != "" {
		return n.Space + ":" + n.Local
	}
	return n.Local
}

// local es el nombre sin prefijo.
func (n *nodoXML) local() string {
	if i := strings.IndexByte(n.nombre, ':'); i >= 0 {
		return n.nombre[i+1:]
	}
	return n.nombre
}

func (n *nodoXML) attr(nombre string) string {
	for _, a := range n.attrs {
		if a.Name.Space == "" && a.Name.Local == nombre {
			return a.Value
		}
	}
	return ""
}

// elementos son los hijos que son elementos, y con `local` solo los de ese nombre.
func (n *nodoXML) elementos(local string) []*nodoXML {
	var out []*nodoXML
	for _, h := range n.hijos {
		if h.nombre != "" && (local == "" || h.local() == local) {
			out = append(out, h)
		}
	}
	return out
}

func (n *nodoXML) primero(local string) *nodoXML {
	for _, h := range n.hijos {
		if h.nombre != "" && h.local() == local {
			return h
		}
	}
	return nil
}

// contenido es el texto del nodo, sin el de sus elementos.
func (n *nodoXML) contenido() string {
	var sb strings.Builder
	for _, h := range n.hijos {
		if h.nombre == "" && !h.crudo {
			sb.WriteString(h.texto)
		}
	}
	return sb.String()
}

// leerXML arma el árbol. Devuelve un nodo sin nombre cuyos hijos son lo que hay
// en el documento (el elemento raíz y lo que lo rodee).
func leerXML(datos []byte) (*nodoXML, error) {
	if len(datos) > maxBytesXFA {
		return nil, errors.New("pdf: el XML del formulario es demasiado grande")
	}
	// El decodificador de Go no resuelve entidades externas ni DTD, y aquí solo se
	// leen fichas en crudo con tope de bytes, de nodos y de fondo.
	dec := xml.NewDecoder(bytes.NewReader(datos)) //nolint:gosec // G709: sin entidades externas y acotado; ver arriba
	dec.Strict = false
	raiz := &nodoXML{}
	pila := []*nodoXML{raiz}
	nodos := 0
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("pdf: el XML del formulario no se puede leer: %w", err)
		}
		nodos++
		if nodos > maxNodosXFA {
			return nil, errors.New("pdf: el XML del formulario tiene demasiados nodos")
		}
		arriba := pila[len(pila)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			if len(pila) > maxFondoXFA {
				return nil, errors.New("pdf: el XML del formulario está demasiado anidado")
			}
			n := &nodoXML{nombre: nombreCrudo(t.Name), attrs: append([]xml.Attr(nil), t.Attr...)}
			arriba.hijos = append(arriba.hijos, n)
			pila = append(pila, n)
		case xml.EndElement:
			if len(pila) > 1 {
				pila = pila[:len(pila)-1]
			}
		case xml.CharData:
			arriba.hijos = append(arriba.hijos, &nodoXML{texto: string(t)})
		case xml.Comment:
			arriba.hijos = append(arriba.hijos, &nodoXML{crudo: true, texto: "<!--" + string(t) + "-->"})
		case xml.ProcInst:
			if t.Target != "xml" {
				arriba.hijos = append(arriba.hijos, &nodoXML{crudo: true, texto: "<?" + t.Target + " " + string(t.Inst) + "?>"})
			}
		}
	}
	return raiz, nil
}

func (n *nodoXML) escribir(b *bytes.Buffer) {
	switch {
	case n.crudo:
		b.WriteString(n.texto)
		return
	case n.nombre == "":
		_ = xml.EscapeText(b, []byte(n.texto))
		return
	}
	b.WriteByte('<')
	b.WriteString(n.nombre)
	for _, a := range n.attrs {
		b.WriteByte(' ')
		b.WriteString(nombreCrudo(a.Name))
		b.WriteString(`="`)
		_ = xml.EscapeText(b, []byte(a.Value))
		b.WriteByte('"')
	}
	if len(n.hijos) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	for _, h := range n.hijos {
		h.escribir(b)
	}
	b.WriteString("</" + n.nombre + ">")
}

// --- Los paquetes del /XFA ---------------------------------------------------

// paquetesXFA es el /XFA abierto: o una lista de paquetes sueltos (lo normal) o
// un único flujo con el XDP entero.
type paquetesXFA struct {
	plantilla *nodoXML // el elemento <template>
	datos     *nodoXML // el elemento <datasets>, o nil si no hay
	// numDatos es el objeto del paquete datasets (lista) y numEntero, el del
	// flujo único. entero es su árbol, para reescribirlo con los datos dentro.
	numDatos, numEntero int
	entero              *nodoXML
	// numPlantilla es el objeto del paquete template, y arbolPlantilla, lo que hay en él.
	numPlantilla   int
	arbolPlantilla *nodoXML
}

func (d *PDFDoc) flujoXML(o pdfObj) (*nodoXML, int) {
	st, ok := d.resolver(o).(*pdfStream)
	if !ok {
		return nil, 0
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		return nil, 0
	}
	arbol, err := leerXML(datos)
	if err != nil {
		return nil, 0
	}
	return arbol, numDeRef(o)
}

func (d *PDFDoc) paquetesXFA() (*paquetesXFA, bool) {
	p := &paquetesXFA{}
	switch x := d.resolver(d.formulario()["XFA"]).(type) {
	case pdfArray:
		for i := 0; i+1 < len(x) && i < 64; i += 2 {
			nombre, _ := d.resolver(x[i]).(pdfString)
			switch string(nombre) {
			case "template":
				if arbol, num := d.flujoXML(x[i+1]); arbol != nil {
					p.plantilla, p.numPlantilla, p.arbolPlantilla = arbol.primero("template"), num, arbol
				}
			case "datasets":
				if arbol, num := d.flujoXML(x[i+1]); arbol != nil {
					p.datos, p.numDatos = arbol.primero("datasets"), num
				}
			}
		}
	case *pdfStream:
		arbol, num := d.flujoXML(d.formulario()["XFA"])
		if arbol == nil {
			return nil, false
		}
		xdp := arbol.primero("xdp")
		if xdp == nil {
			return nil, false
		}
		p.entero, p.numEntero = arbol, num
		p.plantilla, p.datos = xdp.primero("template"), xdp.primero("datasets")
	}
	return p, p.plantilla != nil
}

// --- La plantilla ------------------------------------------------------------

// campoXFA es un campo de la plantilla con lo que hace falta para escribirlo.
type campoXFA struct {
	CampoFormulario
	ruta []string // camino del dato, con índices: "form1", "linea[1]", "importe"
	// exporta va de lo que se ve a lo que se guarda (listas y grupos de radio), y
	// si, no son los valores de una casilla marcada y sin marcar.
	exporta map[string]string
	si, no  string
}

type lectorXFA struct {
	campos []campoXFA
}

// indexado le pone a `nombre` su índice entre los hermanos que se llaman igual:
// el primero va sin él, que es como se escribe en SOM.
func indexado(nombre string, vistos map[string]int) string {
	n := vistos[nombre]
	vistos[nombre] = n + 1
	if n == 0 {
		return nombre
	}
	return nombre + "[" + strconv.Itoa(n) + "]"
}

// enlace dice dónde guarda su dato un contenedor o un campo: "" con su nombre
// (lo normal), una ruta relativa, o falso si declara que no guarda nada.
func enlaceXFA(n *nodoXML) (relativa []string, guarda bool) {
	b := n.primero("bind")
	if b == nil {
		return nil, true
	}
	switch b.attr("match") {
	case "none":
		return nil, false
	case "dataRef":
		ref := b.attr("ref")
		if strings.HasPrefix(ref, "$.") && !strings.ContainsAny(ref, "*()@#") {
			return strings.Split(strings.TrimPrefix(ref, "$."), "."), true
		}
	}
	return nil, true
}

func (l *lectorXFA) recorrer(n *nodoXML, ruta []string, prof int) {
	if prof > maxFondoXFA {
		return
	}
	vistos := map[string]int{}
	for _, h := range n.elementos("") {
		if len(l.campos) >= maxCamposXFA {
			return
		}
		nombre := h.attr("name")
		switch h.local() {
		case "subform", "subformSet", "area":
			relativa, guarda := enlaceXFA(h)
			dentro := ruta
			switch {
			case h.local() != "subform" || nombre == "" || !guarda:
				// Transparente: sus campos cuelgan del dato de quien lo contiene.
			case relativa != nil:
				dentro = append(append([]string{}, ruta...), relativa...)
			default:
				dentro = append(append([]string{}, ruta...), indexado(nombre, vistos))
			}
			l.recorrer(h, dentro, prof+1)
		case "exclGroup":
			if _, guarda := enlaceXFA(h); guarda && nombre != "" {
				l.grupoDeRadio(h, append(append([]string{}, ruta...), indexado(nombre, vistos)))
			}
		case "field":
			relativa, guarda := enlaceXFA(h)
			if !guarda || nombre == "" {
				continue
			}
			destino := append(append([]string{}, ruta...), indexado(nombre, vistos))
			if relativa != nil {
				destino = append(append([]string{}, ruta...), relativa...)
			}
			l.campo(h, destino)
		}
	}
}

// textosDe son los valores de un <items>, sean <text>, <integer> o <float>.
func textosDe(items *nodoXML) []string {
	valores := items.elementos("")
	out := make([]string, 0, len(valores))
	for _, v := range valores {
		out = append(out, v.contenido())
	}
	return out
}

func comunesXFA(n *nodoXML, c *CampoFormulario) {
	c.SoloLectura = n.attr("access") == "readOnly" || n.attr("access") == "protected"
	if v := n.primero("validate"); v != nil {
		c.Obligatorio = v.attr("nullTest") == "error"
	}
	if a := n.primero("assist"); a != nil {
		if tip := a.primero("toolTip"); tip != nil {
			c.Etiqueta = strings.TrimSpace(tip.contenido())
		}
	}
	if rotulo := n.primero("caption"); rotulo != nil && c.Etiqueta == "" {
		if v := rotulo.primero("value"); v != nil {
			if t := v.primero("text"); t != nil {
				c.Etiqueta = strings.TrimSpace(t.contenido())
			}
		}
	}
}

func (l *lectorXFA) campo(n *nodoXML, ruta []string) {
	c := campoXFA{ruta: ruta, Nombre: strings.Join(ruta, "."), Tipo: CampoTexto}
	comunesXFA(n, &c.CampoFormulario)
	if !c.segunSuControl(n.primero("ui")) {
		return // un botón, una firma: no guardan un valor que se escriba a mano
	}
	c.segunSusListas(n)
	c.porDefectoXFA(n)
	l.campos = append(l.campos, c)
}

// porDefectoXFA es el <value> de la plantilla: lo que enseña el impreso mientras
// sus datos no digan otra cosa (la fusión de XFA 3.3 §4), y adonde lo devuelve
// «Restablecer». El texto rico (<exData>) no es un valor que se escriba a mano.
func (c *campoXFA) porDefectoXFA(n *nodoXML) {
	v := n.primero("value")
	if v == nil {
		return
	}
	dentro := v.elementos("")
	if len(dentro) == 0 || dentro[0].local() == "exData" {
		return
	}
	c.valorCrudo = dentro[0].contenido()
	c.PorDefecto = c.visible(c.valorCrudo)
	c.Valor = c.PorDefecto
}

// segunSuControl pone el tipo del campo según su <ui>. Falso si es de los que no
// guardan un valor.
func (c *campoXFA) segunSuControl(ui *nodoXML) bool {
	if ui == nil {
		return true
	}
	for _, w := range ui.elementos("") {
		switch w.local() {
		case "textEdit":
			c.VariasLineas = w.attr("multiLine") == "1"
		case "passwordEdit":
			c.Contrasena = true
		case "choiceList":
			c.Tipo = CampoDesplegable
			if w.attr("open") == "always" || w.attr("open") == "multiSelect" {
				c.Tipo = CampoLista
			}
		case "checkButton":
			c.Tipo, c.si, c.no = CampoCasilla, "1", "0"
		case "button", "signature", "barcode", "imageEdit":
			return false
		}
	}
	return true
}

// segunSusListas lee los <items> del campo: los valores de una casilla, las
// opciones de una lista o el tope de un texto.
func (c *campoXFA) segunSusListas(n *nodoXML) {
	listas := n.elementos("items")
	switch c.Tipo {
	case CampoCasilla:
		if len(listas) > 0 {
			if v := textosDe(listas[0]); len(v) > 0 {
				c.si = v[0]
				if len(v) > 1 {
					c.no = v[1]
				}
			}
		}
		c.EstadoActivado = c.si
	case CampoLista, CampoDesplegable:
		// La primera lista es lo que se ve; la marcada con save="1", lo que se guarda.
		var ven, guardan []string
		for _, it := range listas {
			if it.attr("save") == "1" {
				guardan = textosDe(it)
			} else if ven == nil {
				ven = textosDe(it)
			}
		}
		if ven == nil {
			ven = guardan
		}
		c.Opciones = ven
		if len(guardan) == len(ven) {
			c.exporta = map[string]string{}
			for i, v := range ven {
				c.exporta[v] = guardan[i]
			}
		}
	case CampoTexto:
		if v := n.primero("value"); v != nil {
			if t := v.primero("text"); t != nil {
				c.MaxLongitud, _ = strconv.Atoi(t.attr("maxChars"))
			}
		}
	case CampoOpcion, CampoBoton, CampoFirma:
	}
}

// grupoDeRadio es un <exclGroup>: un dato, y un botón por valor posible.
func (l *lectorXFA) grupoDeRadio(n *nodoXML, ruta []string) {
	c := campoXFA{ruta: ruta, exporta: map[string]string{}, Nombre: strings.Join(ruta, "."), Tipo: CampoOpcion}
	comunesXFA(n, &c.CampoFormulario)
	for i, f := range n.elementos("field") {
		valor := valorDeRadioXFA(f, i)
		// Se ofrece por su rótulo si lo tiene, y si no por su valor.
		var rotulo CampoFormulario
		comunesXFA(f, &rotulo)
		visible := rotulo.Etiqueta
		if _, repetido := c.exporta[visible]; visible == "" || repetido {
			visible = valor
		}
		c.Opciones = append(c.Opciones, visible)
		c.exporta[visible] = valor
	}
	if len(c.Opciones) > 0 {
		l.campos = append(l.campos, c)
	}
}

// valorDeRadioXFA es lo que guarda el botón i de un grupo cuando está marcado:
// su primer <items>, o su posición contada desde uno si no lo declara.
func valorDeRadioXFA(f *nodoXML, i int) string {
	if it := f.primero("items"); it != nil {
		if v := textosDe(it); len(v) > 0 {
			return v[0]
		}
	}
	return strconv.Itoa(i + 1)
}

// --- Los datos ---------------------------------------------------------------

// trozoDeRuta separa "linea[2]" en su nombre y su índice.
func trozoDeRuta(s string) (string, int) {
	if i := strings.IndexByte(s, '['); i > 0 && strings.HasSuffix(s, "]") {
		if n, err := strconv.Atoi(s[i+1 : len(s)-1]); err == nil && n >= 0 && n < maxCamposXFA {
			return s[:i], n
		}
	}
	return s, 0
}

// datoXFA baja por la ruta desde <xfa:data>. Con `crear`, hace los nodos que
// falten; sin él devuelve nil si alguno no está.
func datoXFA(data *nodoXML, ruta []string, crear bool) *nodoXML {
	n := data
	for _, trozo := range ruta {
		nombre, indice := trozoDeRuta(trozo)
		iguales := n.elementos(nombre)
		for crear && len(iguales) <= indice {
			nuevo := &nodoXML{nombre: nombre}
			n.hijos = append(n.hijos, nuevo)
			iguales = append(iguales, nuevo)
		}
		if len(iguales) <= indice {
			return nil
		}
		n = iguales[indice]
	}
	return n
}

// visibleXFA es el valor guardado como lo ve la persona.
func (c campoXFA) visible(guardado string) string {
	switch c.Tipo {
	case CampoCasilla:
		if guardado == c.si && guardado != "" {
			return c.si
		}
		return ""
	case CampoLista, CampoDesplegable, CampoOpcion:
		for _, o := range c.Opciones {
			if c.exporta[o] == guardado {
				return o
			}
		}
	case CampoTexto, CampoBoton, CampoFirma:
	}
	return guardado
}

// guardado es lo que se escribe en los datos para lo que pide la persona.
func (c campoXFA) guardado(valor string) string {
	switch c.Tipo {
	case CampoCasilla:
		if esAfirmativo(valor) || (valor == c.si && valor != "") {
			return c.si
		}
		return c.no
	case CampoLista, CampoDesplegable, CampoOpcion:
		if v, hay := c.exporta[valor]; hay {
			return v
		}
	case CampoTexto, CampoBoton, CampoFirma:
	}
	return valor
}

// camposXFA lee los campos de la plantilla con el valor que tengan en los datos.
func (d *PDFDoc) camposXFA() ([]campoXFA, *paquetesXFA) {
	p, ok := d.paquetesXFA()
	if !ok {
		return nil, nil
	}
	l := &lectorXFA{}
	l.recorrer(p.plantilla, nil, 0)
	var data *nodoXML
	if p.datos != nil {
		data = p.datos.primero("data")
	}
	for i := range l.campos {
		c := &l.campos[i]
		if data == nil {
			continue
		}
		if n := datoXFA(data, c.ruta, false); n != nil && len(n.elementos("")) == 0 {
			c.Valor = c.visible(n.contenido())
			c.valorCrudo = n.contenido()
		}
	}
	return l.campos, p
}

// rellenarXFA escribe los valores en el paquete de datos y reescribe el
// documento con él. Solo cambia ese paquete: las páginas de un XFA dinámico se
// componen de la plantilla con los datos al abrirlo (PDFDoc.Vista).
func rellenarXFA(doc *PDFDoc, valores map[string]string) ([]byte, error) {
	campos, p := doc.camposXFA()
	if p == nil || len(campos) == 0 {
		return nil, ErrXFADinamico
	}
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: los datos de un formulario XFA van en un paquete que la firma cubre", ErrInvalidaFirmas)
	}
	porNombre := make(map[string]campoXFA, len(campos))
	for _, c := range campos {
		porNombre[c.Nombre] = c
	}
	nuevoPaquete := p.datos == nil
	if nuevoPaquete {
		p.datos = &nodoXML{nombre: "xfa:datasets", attrs: []xml.Attr{{
			Name: xml.Name{Space: "xmlns", Local: "xfa"}, Value: "http://www.xfa.org/schema/xfa-data/1.0/",
		}}}
	}
	data := p.datos.primero("data")
	if data == nil {
		prefijo := strings.TrimSuffix(p.datos.nombre, p.datos.local())
		data = &nodoXML{nombre: prefijo + "data"}
		p.datos.hijos = append(p.datos.hijos, data)
	}
	for _, nombre := range clavesDeTexto(valores) {
		c, hay := porNombre[nombre]
		if !hay {
			return nil, fmt.Errorf("pdf: el formulario no tiene ningún campo llamado %q", nombre)
		}
		n := datoXFA(data, c.ruta, true)
		n.hijos = nil
		if v := c.guardado(valores[nombre]); v != "" {
			n.hijos = []*nodoXML{{texto: v}}
		}
	}

	e := NuevoEnsambladorPDF()
	var salida bytes.Buffer
	switch {
	case p.numEntero > 0:
		if xdp := p.entero.primero("xdp"); nuevoPaquete && xdp != nil {
			xdp.hijos = append(xdp.hijos, p.datos)
		}
		e.reemplazarXML(doc, p.numEntero, p.entero)
	case p.numDatos > 0:
		e.reemplazarXML(doc, p.numDatos, &nodoXML{hijos: []*nodoXML{p.datos}})
	default:
		p.datos.escribir(&salida)
	}
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	e.ConservarFormulario(doc)
	if p.numEntero == 0 && p.numDatos == 0 {
		e.anadirPaqueteDeDatos(salida.Bytes())
	}
	return e.Bytes()
}

// reemplazarXML pone lo que hay en ese árbol en el flujo `num`.
func (e *PDFEnsamblador) reemplazarXML(doc *PDFDoc, num int, arbol *nodoXML) {
	var salida bytes.Buffer
	for _, h := range arbol.hijos {
		h.escribir(&salida)
	}
	if e.reemplazos == nil {
		e.reemplazos = map[int][]byte{}
	}
	e.reemplazos[num] = salida.Bytes()
	e.Parchear(doc, num, func(_ *PDFEnsamblador, dict pdfDict) {
		delete(dict, "Filter")
		delete(dict, "DecodeParms")
	})
}

// anadirPaqueteDeDatos cuelga un paquete datasets nuevo del /XFA ya copiado,
// delante del cierre (postamble) si lo hay, que es donde va en un XDP.
func (e *PDFEnsamblador) anadirPaqueteDeDatos(datos []byte) {
	forma, _ := e.extrasCatalogo["AcroForm"].(pdfDict)
	lista, ok := forma["XFA"].(pdfArray)
	var enObjeto int
	if ref, esRef := forma["XFA"].(pdfRef); esRef && ref.Num >= 1 && ref.Num <= len(e.cuerpos) {
		lista, ok = e.cuerpos[ref.Num-1].valor.(pdfArray)
		enObjeto = ref.Num
	}
	if !ok {
		return
	}
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{valor: pdfDict{}, flujo: datos, esFlujo: true}
	corte := len(lista)
	if n := len(lista); n >= 2 {
		if s, _ := lista[n-2].(pdfString); string(s) == "postamble" {
			corte = n - 2
		}
	}
	nueva := append(append(append(pdfArray{}, lista[:corte]...), pdfString("datasets"), pdfRef{Num: num}), lista[corte:]...)
	if enObjeto > 0 {
		e.cuerpos[enObjeto-1].valor = nueva
		return
	}
	forma["XFA"] = nueva
}
