// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Creación de campos de formulario sobre un PDF que no los tenía.
//
// Es lo que convierte un impreso escaneado en algo que se rellena en pantalla, y
// hasta ahora Sytue solo sabía leer y rellenar campos ajenos.
//
// Se escribe por ANEXO (pdfsignincr.go) y no reescribiendo el fichero: si el
// documento ya venía firmado, la firma sigue verificando su rango. El fichero
// crece, que es el precio correcto por no estropear lo que ya había.
package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// CampoNuevo describe un campo a crear. Rect va en coordenadas de la PÁGINA
// (puntos, origen abajo a la izquierda), igual que todo lo demás del motor.
type CampoNuevo struct {
	Tipo     TipoCampo  `json:"tipo"`
	Nombre   string     `json:"nombre"`
	Pagina   int        `json:"pagina"`
	Rect     [4]float64 `json:"rect"`
	Valor    string     `json:"valor,omitempty"`
	Opciones []string   `json:"opciones,omitempty"`

	Etiqueta     string `json:"etiqueta,omitempty"`
	Obligatorio  bool   `json:"obligatorio,omitempty"`
	SoloLectura  bool   `json:"solo_lectura,omitempty"`
	MaxLongitud  int    `json:"max_longitud,omitempty"`
	VariasLineas bool   `json:"varias_lineas,omitempty"`
	Contrasena   bool   `json:"contrasena,omitempty"`
	// Opcion es lo que vale una casilla o un botón de opción. Los botones que se llaman igual
	// son un grupo, también con uno que ya estuviera; sin ella, su número en él.
	Opcion string `json:"opcion,omitempty"`
	// Formato es el de uno de texto.
	Formato *FormatoPuesto `json:"formato,omitempty"`
	// Imagen hace de un botón un campo de imagen (pdfformimagen.go).
	Imagen bool `json:"imagen,omitempty"`
	// Codigo hace de uno de texto un código de barras. Puede llevar los que se crean con él.
	Codigo *CodigoDeCampo `json:"codigo,omitempty"`
}

// Banderas de /Ff (§12.7.3.1 y §12.7.4). Se nombran para que el que lea el
// código no tenga que buscar qué es 4096.
const (
	ffSoloLectura  = 1 << 0  // 1
	ffObligatorio  = 1 << 1  // 2
	ffNoSeApaga    = 1 << 14 // NoToggleToOff: pulsar la opción elegida no la quita
	ffRadio        = 1 << 15 // 32768
	ffPulsador     = 1 << 16 // 65536, botón sin estado
	ffVariasLineas = 1 << 12 // 4096
	ffContrasena   = 1 << 13 // 8192
	ffDesplegable  = 1 << 17 // 131072, /Ch con caja de edición
	ffEditable     = 1 << 18 // Edit, en desplegables: también vale lo que se escriba
	ffSeleccionN   = 1 << 21 // MultiSelect, en listas
	ffSinCorrector = 1 << 22 // DoNotSpellCheck, en texto y desplegables
	ffPeine        = 1 << 24 // Comb: cada letra en su casilla, /MaxLen casillas
	ffRadiosAUna   = 1 << 25 // RadiosInUnison: los radios con el mismo valor van juntos
)

// apartarCodigo deja uno de texto vacío: su código se pone cuando ya están todos los campos.
func (c *CampoNuevo) apartarCodigo(codigos []CampoCambiado) []CampoCambiado {
	if c.Codigo == nil {
		return codigos
	}
	c.Valor = ""
	return append(codigos, CampoCambiado{Nombre: c.Nombre, Codigo: c.Codigo})
}

// AnadirCamposPDF crea los campos indicados y devuelve el documento resultante.
func AnadirCamposPDF(doc *PDFDoc, campos []CampoNuevo) ([]byte, error) {
	if doc == nil || len(doc.buf) == 0 {
		return nil, fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	if len(campos) == 0 {
		return nil, fmt.Errorf("pdf: no se indicó ningún campo que crear")
	}
	if !doc.anexoCifrable() {
		return nil, fmt.Errorf("%w: está cifrado y no se tiene su clave", ErrNoIncremental)
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	raizRef, ok := doc.trailer["Root"].(pdfRef)
	if !ok {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}
	raiz, ok := doc.resolver(raizRef).(pdfDict)
	if !ok {
		return nil, fmt.Errorf("%w: el catálogo no se pudo leer", ErrNoIncremental)
	}
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return nil, err
	}
	usados := nombresUsados(doc)

	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	reservar := e.reservar
	nuevos := map[int]objetoSalida{}
	widgets := map[int]widgetSinEtiqueta{}
	porPagina := map[int][]int{} // página → widgets nuevos
	var refsCampos []pdfObj
	grupos := map[string]*grupoDeOpciones{}
	sinLetra := false
	var codigos []CampoCambiado

	for i, c := range campos {
		pag, err := doc.paginaDelCampo(i, c)
		if err != nil {
			return nil, err
		}
		num := reservar()
		if c.Tipo == CampoOpcion {
			grupo, existe := grupos[c.Nombre]
			if !existe {
				grupo = doc.grupoDeOpciones(c.Nombre)
			}
			if grupo == nil {
				de := c.Nombre
				c.Nombre = nombreLibre(c.Nombre, i, usados)
				usados[c.Nombre] = true
				grupo = &grupoDeOpciones{num: reservar(), dict: grupoNuevo(c)}
				refsCampos = append(refsCampos, pdfRef{Num: grupo.num})
				grupos[de] = grupo
			}
			grupos[c.Nombre] = grupo
			widget, estados := grupo.otra(c, pag.num, pag.Rotacion)
			conApariencias(widget, nil, estados, reservar, nuevos)
			grupo.dict["Kids"] = append(arrayResuelto(doc, grupo.dict["Kids"]), pdfRef{Num: num})
			nuevos[num], nuevos[grupo.num] = objetoSalida{valor: widget}, objetoSalida{valor: grupo.dict}
			porPagina[pag.num] = append(porPagina[pag.num], num)
			widgets[num] = widgetSinEtiqueta{pagina: c.Pagina, dict: widget}
			continue
		}
		// Dos campos con el mismo /T son el MISMO campo para un lector: escribir en
		// uno cambiaría el otro. Se desambigua aquí en vez de dejarlo pasar.
		c.Nombre = nombreLibre(c.Nombre, i, usados)
		usados[c.Nombre] = true

		codigos = c.apartarCodigo(codigos)
		letra := c.letra()
		dict, ap, estados := construirCampo(c, pag.num, pag.Rotacion, letra)
		if err := c.conFormato(dict); err != nil {
			return nil, err
		}
		sinLetra = !c.escribirLetra(letra, ap, escritorEnAnexo{nuevos, reservar}) || sinLetra
		conApariencias(dict, ap, estados, reservar, nuevos)
		nuevos[num] = objetoSalida{valor: dict}
		refsCampos = append(refsCampos, pdfRef{Num: num})
		porPagina[pag.num] = append(porPagina[pag.num], num)
		widgets[num] = widgetSinEtiqueta{pagina: c.Pagina, dict: dict}
	}

	// Antes que el catálogo: las letras de su /DR, que no se usan, no cuentan.
	e.marcaPDFAEnAnexo(doc, nuevos)
	if err := doc.enSusPaginas(porPagina, nuevos); err != nil {
		return nil, err
	}

	catalogo := copiaLlana(raiz)
	catalogo["AcroForm"] = acroFormConCampos(doc, raiz, refsCampos, sinLetra)
	nuevos[raizRef.Num] = objetoSalida{valor: catalogo}

	if err := doc.etiquetarNuevos(e, nuevos, widgets); err != nil {
		return nil, err
	}
	out, err := escribirAnexo(doc, nuevos, len(e.cuerpos)+1, raizRef, xrefAnterior, nil)
	if err != nil {
		return nil, err
	}
	return doc.conCodigos(out, codigos)
}

// enSusPaginas pone los widgets nuevos de cada página en su /Annots.
//
// Cada página tocada se reescribe una sola vez con TODOS sus widgets nuevos:
// hacerlo por campo dejaría varias versiones del mismo objeto en el anexo y
// solo valdría la última, perdiendo los demás campos de esa página.
func (d *PDFDoc) enSusPaginas(porPagina map[int][]int, nuevos map[int]objetoSalida) error {
	for numPag, widgets := range porPagina {
		nodo, ok := d.resolver(pdfRef{Num: numPag}).(pdfDict)
		if !ok {
			return fmt.Errorf("%w: la página %d no es un diccionario", ErrNoIncremental, numPag)
		}
		pagina := copiaLlana(nodo)
		annots := arrayResuelto(d, nodo["Annots"])
		for _, w := range widgets {
			annots = append(annots, pdfRef{Num: w})
		}
		pagina["Annots"] = annots
		nuevos[numPag] = objetoSalida{valor: pagina}
	}
	return nil
}

// etiquetarNuevos los mete en el árbol, y apunta en nuevos lo que eso añade.
func (d *PDFDoc) etiquetarNuevos(e *PDFEnsamblador, nuevos map[int]objetoSalida, widgets map[int]widgetSinEtiqueta) error {
	if d.conservaFirmas() { // el árbol lo cubre la firma
		return nil
	}
	antes := len(e.cuerpos)
	if err := d.etiquetarWidgets(e, nuevos, widgets); err != nil {
		return err
	}
	for i := antes; i < len(e.cuerpos); i++ {
		nuevos[i+1] = e.cuerpos[i]
	}
	return nil
}

// conCodigos pone los códigos en el documento ya con todos los campos.
func (d *PDFDoc) conCodigos(pdf []byte, codigos []CampoCambiado) ([]byte, error) {
	if len(codigos) == 0 {
		return pdf, nil
	}
	doc, err := d.releer(pdf)
	if err != nil {
		return nil, err
	}
	return CambiarCamposPDF(doc, codigos)
}

// conApariencias pone en el /AP del campo su apariencia, o la de cada estado,
// cada una en su propio objeto: un flujo no puede ir dentro de un diccionario.
func conApariencias(dict pdfDict, ap *objetoSalida, estados map[pdfName]objetoSalida, reservar func() int, nuevos map[int]objetoSalida) {
	if ap != nil {
		numAP := reservar()
		nuevos[numAP] = *ap
		dict["AP"] = pdfDict{"N": pdfRef{Num: numAP}}
	}
	if len(estados) > 0 {
		n := pdfDict{}
		for _, estado := range slices.Sorted(maps.Keys(estados)) {
			numAP := reservar()
			nuevos[numAP] = estados[estado]
			n[estado] = pdfRef{Num: numAP}
		}
		dict["AP"] = pdfDict{"N": n}
	}
}

// construirCampo devuelve el diccionario del campo —que es a la vez su widget,
// porque hay uno solo— y su apariencia, si la tiene: una sola, o una por estado
// en una casilla.
func construirCampo(c CampoNuevo, numPag, giro int, letra *letraAnot) (pdfDict, *objetoSalida, map[pdfName]objetoSalida) {
	dict := widgetNuevo(c, numPag, giro)
	mk, _ := dict["MK"].(pdfDict)
	dict["T"] = cadenaUTF16(c.Nombre)
	ff := c.banderasComunes()
	if c.Etiqueta != "" {
		dict["TU"] = cadenaUTF16(c.Etiqueta) // texto de ayuda al pasar por encima
	}

	switch c.Tipo {
	case CampoCasilla:
		dict["FT"], dict["Ff"] = pdfName("Btn"), ff
		estados := c.estadosDeCasilla(dict, cmp.Or(c.Opcion, "Yes"))
		dict["V"] = dict["AS"]
		return dict, nil, estados

	case CampoLista, CampoDesplegable:
		dict["FT"] = pdfName("Ch")
		if c.Tipo == CampoDesplegable {
			ff |= ffDesplegable
		}
		opciones := make(pdfArray, 0, len(c.Opciones))
		for _, o := range c.Opciones {
			opciones = append(opciones, cadenaUTF16(o))
		}
		dict["Opt"] = opciones

	case CampoFirma:
		dict["FT"] = pdfName("Sig")
		dict["Ff"] = ff
		// Un campo de firma vacío no dibuja valor, solo su recuadro, y lo trae
		// dibujado: PDFium no enseña un campo de firma sin /AP, y quien
		// recibía el documento no veía dónde firmar. Al firmar se sustituye.
		return conApariencia(dict, CampoFormulario{Tipo: CampoFirma, Rect: c.Rect}, "", letra)

	case CampoBoton:
		// Un pulsador: no tiene valor, solo su rótulo, que va en /MK /CA. Se
		// escribía como /Tx, una caja de texto que cualquiera podía rellenar.
		dict["FT"] = pdfName("Btn")
		dict["Ff"] = ff | ffPulsador
		if c.Imagen {
			(&PDFDoc{}).ensenarIcono(mk)
			dict["A"] = pdfDict{"S": pdfName("JavaScript"), "JS": pdfString(guionDeImagen)}
		}
		rotulo := c.textoVisible()
		if rotulo != "" {
			mk["CA"] = cadenaUTF16(rotulo)
		}
		return conApariencia(dict, CampoFormulario{Tipo: CampoBoton, Rect: c.Rect}, rotulo, letra)

	default: // CampoTexto y cualquier cosa que no reconozcamos
		dict["FT"] = pdfName("Tx")
		if c.VariasLineas {
			ff |= ffVariasLineas
		}
		if c.Contrasena {
			ff |= ffContrasena
		}
		if c.MaxLongitud > 0 {
			dict["MaxLen"] = int64(c.MaxLongitud)
		}
	}

	dict["Ff"] = ff
	if c.Valor != "" {
		dict["V"] = cadenaUTF16(c.Valor)
	}
	vista := CampoFormulario{
		Tipo: c.Tipo, Rect: c.Rect,
		VariasLineas: c.VariasLineas, Contrasena: c.Contrasena,
	}
	texto := c.Valor
	if c.Tipo == CampoLista {
		vista.Opciones = c.Opciones // se ven siempre, y salía un recuadro vacío
	} else {
		texto = c.textoVisible()
	}
	// El recuadro sale del /MK que se acaba de escribir arriba, no de una bandera:
	// así el campo se dibuja igual cuando se crea y cuando alguien lo rellena, que
	// es cuando la apariencia se regenera desde cero.
	return conApariencia(dict, vista, texto, letra)
}

// conFormato pone los guiones del formato de un campo de texto.
func (c CampoNuevo) conFormato(dict pdfDict) error {
	if c.Formato == nil {
		return nil
	}
	pulsacion, formato, err := c.Formato.guiones()
	if err == nil && c.Tipo != CampoTexto {
		err = inputError("Only a text field has a format.")
	}
	aa := pdfDict{}
	ponerGuiones(aa, map[pdfName]string{"K": pulsacion, "F": formato})
	if len(aa) > 0 {
		dict["AA"] = aa
	}
	return err
}

// textoVisible es lo que se lee en un campo recién puesto: su valor, las opciones de una
// lista o el rótulo de un botón.
func (c CampoNuevo) textoVisible() string {
	if c.Tipo == CampoBoton && c.Imagen {
		return ""
	}
	if c.Tipo == CampoBoton {
		return cmp.Or(c.Etiqueta, c.Valor)
	}
	if c.Tipo == CampoLista {
		return c.Valor + strings.Join(c.Opciones, "")
	}
	if c.Formato != nil {
		_, formato, _ := c.Formato.guiones() //nolint:errcheck // lo dice conFormato
		visto, _ := formatoDeAcrobat(formato, c.Valor)
		return visto
	}
	return c.Valor
}

// escribirLetra pone en la apariencia la letra con la que se dibujó, si es incrustada. Falso
// es que no sabe escribir el texto: lo dibuja quien lo abra (aplicarApariencia).
func (c CampoNuevo) escribirLetra(letra *letraAnot, ap *objetoSalida, e escritorEnAnexo) bool {
	if letra == nil {
		return true
	}
	if !letra.escribe(c.textoVisible()) {
		return false
	}
	if ap != nil {
		forma, _ := ap.valor.(pdfDict)
		recursos, _ := forma["Resources"].(pdfDict)
		recursos["Font"] = pdfDict{"SytueCampoF": letra.fuentePara(e)}
	}
	return true
}

// letra es la de su apariencia: nil, que es la Helvetica del /DR, mientras WinAnsi le baste,
// y si no la Liberation incrustada. Una «Ω» o una «Ж» salían como «?».
func (c CampoNuevo) letra() *letraAnot {
	if !strings.ContainsFunc(c.textoVisible(), fueraDeWinAnsi) {
		return nil
	}
	return nuevaLetraAnot()
}

// daCampoNuevo es el /DA de los campos que creamos: negro, con la letra del
// formulario y tamaño automático.
const daCampoNuevo = "0 0 0 rg /SytueCampoF 0 Tf"

// conApariencia devuelve el campo con la apariencia que se dibuja para él, o
// sin ninguna si no se pudo dibujar.
func conApariencia(dict pdfDict, vista CampoFormulario, texto string, letra *letraAnot) (pdfDict, *objetoSalida, map[pdfName]objetoSalida) {
	if letra != nil && !letra.escribe(texto+strings.Join(vista.Opciones, "")) {
		vista.Opciones, texto = nil, "" // solo el recuadro
	}
	ap, ok := aparienciaDeCampoConLetra(dict, vista, texto, daCampoNuevo, marcoDeMK(dict), letra)
	if !ok {
		return dict, nil, nil
	}
	return dict, &ap, nil
}

// widgetNuevo es lo que tiene el sitio de un campo en la página, sea del tipo que sea.
func widgetNuevo(c CampoNuevo, numPag, giro int) pdfDict {
	// /MK lo usa el lector para redibujar el campo cuando el usuario escribe;
	// la apariencia que se le pone es para verlo antes de que ningún lector lo toque.
	mk := pdfDict{
		"BC": pdfArray{0.45, 0.47, 0.5},
		"BG": pdfArray{0.98, 0.98, 0.98},
	}
	if c.Codigo != nil {
		mk = pdfDict{"BG": pdfArray{1.0, 1.0, 1.0}} // lo claro tiene que ser claro
	}
	if giro != 0 {
		mk["R"] = int64(giro) // el campo se lee derecho en una página girada
	}
	return pdfDict{
		"Type":    pdfName("Annot"),
		"Subtype": pdfName("Widget"),
		"Rect":    rectPDF(c.Rect),
		"P":       pdfRef{Num: numPag},
		"F":       int64(4), // impreso: sin esto no sale al imprimir el formulario
		"MK":      mk,
		"DA":      pdfString(daCampoNuevo),
	}
}

func (c CampoNuevo) banderasComunes() int64 {
	ff := int64(0)
	if c.SoloLectura {
		ff |= ffSoloLectura
	}
	if c.Obligatorio {
		ff |= ffObligatorio
	}
	return ff
}

// paginaDelCampo es la página en la que se crea el campo número i de los pedidos.
func (d *PDFDoc) paginaDelCampo(i int, c CampoNuevo) (PDFPagina, error) {
	if c.Pagina < 0 || c.Pagina >= d.NumPaginas() {
		return PDFPagina{}, fmt.Errorf("pdf: el campo %d va a la página %d, que no existe", i+1, c.Pagina+1)
	}
	if c.Rect[2]-c.Rect[0] <= 1 || c.Rect[3]-c.Rect[1] <= 1 {
		return PDFPagina{}, fmt.Errorf("pdf: el campo %q no tiene tamaño", c.Nombre)
	}
	pag := d.paginas[c.Pagina]
	if pag.num == 0 {
		return PDFPagina{}, fmt.Errorf("%w: no se sabe qué objeto es la página %d", ErrNoIncremental, c.Pagina+1)
	}
	return pag, nil
}

// estadosDeCasilla pone en el widget de una casilla o de una opción su símbolo y su estado, y
// devuelve el dibujo de los dos. Cada uno va en su propio objeto: un flujo no puede ir dentro
// de un diccionario, y escrito ahí salía como null, una casilla que no se veía hasta que
// alguien la rellenaba.
func (c CampoNuevo) estadosDeCasilla(w pdfDict, valor string) map[pdfName]objetoSalida {
	mk, _ := w["MK"].(pdfDict)
	radio := c.Tipo == CampoOpcion
	mk["CA"] = pdfString([]byte{simboloDeCasilla(nil, radio)})
	w["AS"] = pdfName("Off")
	if esAfirmativo(c.Valor) {
		w["AS"] = pdfName(valor)
	}
	out := map[pdfName]objetoSalida{}
	for _, estado := range []pdfName{pdfName(valor), "Off"} {
		if dibujo, ok := dibujarCasilla(w, c.Rect, radio, estado != "Off", daCampoNuevo); ok {
			out[estado] = dibujo
		}
	}
	return out
}

// grupoDeOpciones es un grupo de botones de opción al que se le añaden: de los que se eligen,
// uno solo.
type grupoDeOpciones struct {
	num     int
	dict    pdfDict
	valores []string
	// conOpt: los valores van en su /Opt, y los estados de sus botones son números.
	conOpt bool
}

func grupoNuevo(c CampoNuevo) pdfDict {
	dict := pdfDict{
		"FT": pdfName("Btn"), "T": cadenaUTF16(c.Nombre), "V": pdfName("Off"),
		"Ff": c.banderasComunes() | ffRadio | ffNoSeApaga,
	}
	if c.Etiqueta != "" {
		dict["TU"] = cadenaUTF16(c.Etiqueta)
	}
	return dict
}

// grupoDeOpciones es el que ya tiene el documento con ese nombre, o nil si no hay o no se le
// puede añadir otra: la única opción de un grupo escrita en el propio campo.
func (d *PDFDoc) grupoDeOpciones(nombre string) *grupoDeOpciones {
	for _, c := range d.CamposDelFormulario() {
		if c.Nombre != nombre || c.Tipo != CampoOpcion || c.objeto <= 0 {
			continue
		}
		dict, _ := d.resolver(pdfRef{Num: c.objeto}).(pdfDict)
		if d.resolver(dict["Kids"]) == nil {
			return nil
		}
		g := &grupoDeOpciones{num: c.objeto, dict: copiaLlana(dict), valores: c.Opciones, conOpt: len(c.optCrudo) > 0}
		if g.conOpt {
			g.valores = c.optCrudo
			opt := make(pdfArray, len(c.optCrudo))
			for i, o := range c.optCrudo {
				opt[i] = cadenaDeTexto(o)
			}
			g.dict["Opt"] = opt
		}
		return g
	}
	return nil
}

// otra es el widget de una opción más, y sus dibujos.
func (g *grupoDeOpciones) otra(c CampoNuevo, numPag, giro int) (pdfDict, map[pdfName]objetoSalida) {
	valor := strings.TrimSpace(c.Opcion)
	for n := len(g.valores) + 1; valor == "" || valor == "Off" || slices.Contains(g.valores, valor); n++ {
		valor = strconv.Itoa(n)
	}
	estado := valor
	if g.conOpt {
		estado = strconv.Itoa(len(g.valores))
		opt, _ := g.dict["Opt"].(pdfArray)
		g.dict["Opt"] = append(opt, cadenaDeTexto(valor))
	}
	g.valores = append(g.valores, valor)
	w := widgetNuevo(c, numPag, giro)
	w["Parent"] = pdfRef{Num: g.num}
	estados := c.estadosDeCasilla(w, estado)
	if w["AS"] != pdfName("Off") {
		g.dict["V"] = w["AS"]
	}
	return w, estados
}

// acroFormConCampos añade los campos al /AcroForm conservando lo que hubiera.
func acroFormConCampos(doc *PDFDoc, raiz pdfDict, refs []pdfObj, sinLetra bool) pdfDict {
	var out pdfDict
	if ya, ok := doc.resolver(raiz["AcroForm"]).(pdfDict); ok {
		out = copiaLlana(ya)
	} else {
		out = pdfDict{}
	}
	out["Fields"] = append(arrayResuelto(doc, out["Fields"]), refs...)
	// /DR es el catálogo de recursos que los /DA de los campos pueden nombrar.
	// Sin la fuente aquí, un lector que regenere la apariencia no sabe qué es
	// /SytueCampoF y dibuja el texto con lo que le parezca, o nada.
	dr, _ := doc.resolver(out["DR"]).(pdfDict)
	recursos := copiaLlana(dr)
	fuentes, _ := doc.resolver(recursos["Font"]).(pdfDict)
	fuentesNuevas := copiaLlana(fuentes)
	fuentesNuevas["SytueCampoF"] = fuenteDeCampo()
	recursos["Font"] = fuentesNuevas
	out["DR"] = recursos
	if _, ya := out["DA"]; !ya {
		out["DA"] = pdfString(daCampoNuevo)
	}
	if sinLetra {
		out["NeedAppearances"] = true
	}
	return out
}

// nombresUsados recoge los nombres de campo que ya hay, para no chocar.
func nombresUsados(doc *PDFDoc) map[string]bool { return nombresDe(doc.CamposDelFormulario()) }

func nombresDe(campos []CampoFormulario) map[string]bool {
	out := map[string]bool{}
	for _, c := range campos {
		out[c.Nombre] = true
	}
	return out
}

// nombreLibre devuelve un nombre que no choque con los ya usados. Un campo sin
// nombre recibe uno: sin /T no se puede rellenar ni leer su valor.
func nombreLibre(nombre string, i int, usados map[string]bool) string {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		nombre = fmt.Sprintf("campo%d", i+1)
	}
	if !usados[nombre] {
		return nombre
	}
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s_%d", nombre, n)
		if !usados[cand] {
			return cand
		}
	}
}
