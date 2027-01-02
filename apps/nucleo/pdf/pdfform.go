// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Formularios AcroForm (ola P3 de Sytue PDF): detectar los campos, rellenarlos,
// aplanarlos y firmar.
//
// ES EL CASO EMPRESARIAL QUE MÁS SE PIDE. Un parte de baja, una hoja de gastos o
// un contrato llegan como PDF con campos, y hoy la única salida de mucha gente
// es imprimir, escribir a bolígrafo y escanear. Que la suite lo rellene y lo
// devuelva firmado ahorra ese viaje entero.
//
// UN CAMPO NO ES UNA COSA, SON DOS. El CAMPO guarda el nombre y el valor; el
// WIDGET es el rectángulo que se ve en una página. Casi siempre van fundidos en
// el mismo objeto, pero un campo que aparece en varias páginas —«firma aquí» al
// pie de cada una— es un campo con varios widgets, y confundirlos hace que
// rellenar uno no rellene el resto. Aquí se distinguen siempre.
//
// Y LAS APARIENCIAS SE GENERAN. Se podría poner /NeedAppearances y dejar que las
// dibuje el lector, que es lo que hacen muchas herramientas; el resultado es un
// PDF que se ve relleno en Acrobat y VACÍO en el visor del móvil, del navegador
// y al imprimir. Aquí se escribe el dibujo, así que lo relleno se ve relleno en
// todas partes.
package pdf

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// TipoCampo es la clase de campo, con los nombres del producto.
type TipoCampo string

const (
	CampoTexto       TipoCampo = "texto"
	CampoCasilla     TipoCampo = "casilla"
	CampoOpcion      TipoCampo = "opcion" // botón de radio
	CampoLista       TipoCampo = "lista"
	CampoDesplegable TipoCampo = "desplegable"
	CampoBoton       TipoCampo = "boton"
	CampoFirma       TipoCampo = "firma"
)

// CampoFormulario es un campo tal y como lo ve la interfaz.
type CampoFormulario struct {
	Nombre      string     `json:"nombre"`
	Etiqueta    string     `json:"etiqueta,omitempty"`
	Tipo        TipoCampo  `json:"tipo"`
	Valor       string     `json:"valor,omitempty"`
	Opciones    []string   `json:"opciones,omitempty"`
	Pagina      int        `json:"pagina"`
	Rect        [4]float64 `json:"rect"`
	Obligatorio bool       `json:"obligatorio"`
	SoloLectura bool       `json:"solo_lectura"`
	MaxLongitud int        `json:"max_longitud,omitempty"`
	// VariasLineas y Contrasena solo aplican a los de texto.
	VariasLineas bool `json:"varias_lineas,omitempty"`
	Contrasena   bool `json:"contrasena,omitempty"`
	// EstadoActivado es el nombre interno del estado «marcado» de una casilla, que
	// NO siempre es «Yes»: cada generador elige el suyo y ponerlo mal deja la
	// casilla marcada en el dato y vacía en la pantalla.
	EstadoActivado string `json:"estado_activado,omitempty"`
	// Multiple: una lista que admite varias opciones a la vez. Su Valor son las
	// elegidas, una por línea, al leer y al rellenar.
	Multiple bool `json:"multiple,omitempty"`
	// Calculado: su valor sale de otros campos (un total). Se recalcula solo al
	// rellenar; lo que se escriba en él se pisa.
	Calculado bool `json:"calculado,omitempty"`
	// PorDefecto es su /DV, leído como Valor: lo que deja «Restablecer
	// formulario» (pdfformrestablecer.go). Vacío si no trae.
	PorDefecto string `json:"por_defecto,omitempty"`
	// Restablece, en un botón, es su acción ResetForm: qué campos vuelve a su
	// valor por defecto al pulsarlo.
	Restablece *Restablecimiento `json:"restablece,omitempty"`
	// Formato es lo que el formulario espera en un campo de texto (una fecha, un
	// número, una máscara, un rango), si sus guiones son de los que se entienden
	// (pdfformreglas.go). Nil si no hay nada que decir.
	Formato *FormatoCampo `json:"formato,omitempty"`
	// FormatoPuesto y Cuenta son ese formato y su cálculo tal y como se eligen, para
	// cambiarlos (pdfformformato.go). Nil si no lleva.
	FormatoPuesto *FormatoPuesto `json:"formato_puesto,omitempty"`
	Cuenta        *CuentaDeCampo `json:"cuenta,omitempty"`
	// Codigo es lo que dibuja un campo de código de barras (pdfformcodigo.go).
	Codigo *CodigoDeCampo `json:"codigo,omitempty"`
	// Firma, en un campo de firma, dice si ya está firmado y lo que pide quien
	// hizo el formulario para firmarlo (pdffirmaencampo.go).
	Firma *FirmaDelCampo `json:"firma,omitempty"`
	// Sitios son todos los lugares donde está el campo en las páginas, para
	// rellenarlo ahí mismo (pdfformsitios.go). Pagina y Rect son los del primero.
	Sitios []SitioDeCampo `json:"sitios,omitempty"`
	// Ocultos son los que ahora no se ven y se verían si un botón los enseña.
	Ocultos []SitioDeCampo `json:"ocultos,omitempty"`
	// Alineacion es /Q (0 izquierda, 1 centro, 2 derecha) y Peine, la bandera
	// Comb: cada letra en su casilla, MaxLongitud casillas.
	Alineacion int  `json:"alineacion,omitempty"`
	Peine      bool `json:"peine,omitempty"`
	// Editable: un desplegable en el que también se puede escribir otra cosa.
	Editable bool `json:"editable,omitempty"`
	// SinCorrector: quien hizo el formulario no quiere que se revise la ortografía de lo escrito.
	SinCorrector bool `json:"sin_corrector,omitempty"`

	// Lo de abajo no viaja a la interfaz: es lo que hace falta para escribir bien
	// lo que la interfaz enseña con otras palabras.
	//
	// valorCrudo es el /V tal cual: en una lista con pares [exportado visible] y
	// en un grupo de radio con /Opt, Valor es lo que VE la persona y esto lo que
	// GUARDA el fichero, que es lo que viaja en un XFDF.
	valorCrudo string
	// exporta va de la opción visible a su valor exportado (listas con pares).
	exporta map[string]string
	// optCrudo es el /Opt de un grupo de radio, una entrada por widget y con sus
	// repeticiones: la posición dice qué widget es.
	optCrudo []string
	// objetos son los de todos los nodos que se llaman así (juntarPorNombre).
	objetos []int
	// objeto es el número del objeto del campo (lo que nombra el /CO); calculo,
	// guionFormato, pulsacion y validacion son los guiones de /AA /C, /F, /K y /V
	// (pdfformcalculo.go y pdfformreglas.go).
	objeto                                       int
	calculo, guionFormato, pulsacion, validacion string
	// visor es que lo redibuja el visor al pintar, no quien lo rellena: un
	// desplegable lleva entonces su botón y una lista se queda en su /TI aunque
	// la elegida no se vea (pdfformdibujo.go). primeraVisible es ese /TI: la
	// opción que queda arriba.
	visor          bool
	primeraVisible int
}

// maxProfundidadCampos corta un árbol de campos con un ciclo.
const maxProfundidadCampos = 32

// CamposDelFormulario devuelve los campos del documento, en el orden del árbol.
func (d *PDFDoc) CamposDelFormulario() []CampoFormulario {
	// Un XFA dinámico no tiene campos en sus páginas, que genera el lector: los
	// suyos son los de la plantilla.
	if d.FormularioXFA() == XFADinamico {
		if xfa, _ := d.camposXFA(); len(xfa) > 0 {
			out := make([]CampoFormulario, 0, len(xfa))
			for _, c := range xfa {
				out = append(out, c.CampoFormulario)
			}
			return out
		}
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if raiz == nil {
		return nil
	}
	forma, _ := d.resolver(raiz["AcroForm"]).(pdfDict)
	if forma == nil {
		return nil
	}
	campos := d.raicesDeCampos()
	if len(campos) == 0 {
		return nil
	}
	lector := d.lectorDeCampos()
	for _, c := range campos {
		lector.recorrer(c, "", pdfDict{}, 0)
	}
	out := juntarPorNombre(lector.campos)
	lector.losQueOcultan(out)
	// Lo que bloqueó una firma ya hecha —con el /Lock de su campo o su FieldMDP—
	// no se puede tocar sin romperla: Acrobat y Foxit lo dejan de solo lectura, y
	// aquí se ofrecía para escribir y la firma pasaba a «modificada».
	if b := d.bloqueosDeFirmas(); len(b.firmas) > 0 {
		for i := range out {
			if out[i].Tipo != CampoFirma && b.quien(out[i].Nombre) != "" {
				out[i].SoloLectura = true
			}
		}
	}
	return out
}

// indicePorWidget mapea cada objeto anotación a su página, para poder decir en
// qué página está un campo sin recorrer el documento por cada uno.
func (d *PDFDoc) indicePorWidget() map[int]int {
	out := map[int]int{}
	for i := 0; i < d.NumPaginas(); i++ {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			if ref, ok := a.(pdfRef); ok {
				out[ref.Num] = i
			}
		}
	}
	return out
}

// atributosHeredadosDeCampo son los que un campo padre pasa a sus hijos: el
// tipo, las banderas, el valor por defecto y la cadena de apariencia.
var atributosHeredadosDeCampo = []pdfName{"FT", "Ff", "V", "DV", "DA", "Opt", "MaxLen", "Q"}

// conLoHeredado es lo que vale para un campo: lo heredable de sus padres, con lo
// suyo encima (§12.7.3.1).
func conLoHeredado(heredado, dict pdfDict) pdfDict {
	efectivo := copiaLlana(heredado)
	for _, k := range atributosHeredadosDeCampo {
		if v, hay := dict[k]; hay {
			efectivo[k] = v
		}
	}
	return efectivo
}

// nombreCompleto es el del campo detrás de los de sus padres, con puntos: es como lo
// referencian el JavaScript del documento y cualquier herramienta de relleno.
func (d *PDFDoc) nombreCompleto(prefijo string, dict pdfDict) string {
	t, ok := d.resolver(dict["T"]).(pdfString)
	if !ok {
		return prefijo
	}
	if prefijo != "" {
		prefijo += "."
	}
	return prefijo + decodificarTextoPDF(t)
}

// hijosSonCampos: un nodo con hijos puede ser un campo con varios widgets (los hijos
// son widgets, sin /T) o un grupo de campos (alguno tiene nombre propio).
func (d *PDFDoc) hijosSonCampos(hijos pdfArray) bool {
	return slices.ContainsFunc(hijos, d.esCampoHijo)
}

// esCampoHijo: el hijo de /Kids tiene nombre propio, así que es otro campo y no
// un widget del de arriba.
func (d *PDFDoc) esCampoHijo(h pdfObj) bool {
	hd, ok := d.resolver(h).(pdfDict)
	return ok && hd["T"] != nil
}

// widgetsDeCampo son los hijos de un campo, y en vez de un hijo sin nombre que a su vez los
// tiene, los de él: iText deja ese nodo de más al juntar dos campos que se llaman igual, y
// al rellenar se escribía el valor y el papel seguía enseñando el de antes. Los que tienen
// nombre son otros campos; van también, porque /Opt cuenta posiciones.
func (d *PDFDoc) widgetsDeCampo(dict pdfDict) pdfArray {
	var out pdfArray
	var bajar func(dict pdfDict, prof int)
	bajar = func(dict pdfDict, prof int) {
		hijos, _ := d.resolver(dict["Kids"]).(pdfArray)
		for _, h := range hijos {
			hd, _ := d.resolver(h).(pdfDict)
			nietos, _ := d.resolver(hd["Kids"]).(pdfArray)
			if len(nietos) > 0 && hd["T"] == nil && prof < maxProfundidadCampos && len(out) < maxAnotacionesPorDocumento {
				bajar(hd, prof+1)
				continue
			}
			out = append(out, h)
		}
	}
	bajar(dict, 0)
	return out
}

// lectorDeCampos recorre el árbol de campos apuntando lo que ya leyó: un campo que cuelga dos
// veces es uno, y uno que cuelga de sí mismo no se repite treinta.
type lectorDeCampos struct {
	*PDFDoc
	lugares map[int][]lugarDeWidget
	vistos  map[int]bool
	campos  []CampoFormulario
	// porObjeto lleva cada página a su número, para saber adónde va un botón.
	porObjeto map[int]int
	cadenas   []cadenaDeBoton
}

func (d *PDFDoc) lectorDeCampos() *lectorDeCampos {
	return &lectorDeCampos{PDFDoc: d, lugares: d.lugaresDeWidgets(), vistos: map[int]bool{}, porObjeto: d.paginaPorObjeto()}
}

// juntarPorNombre deja en uno los campos que se llaman igual y son del mismo tipo: para
// PDFium y Acrobat son el mismo, con más sitios. Un grupo de opciones escrito como campos
// sueltos se leía como varios grupos de una sola opción.
func juntarPorNombre(campos []CampoFormulario) []CampoFormulario {
	out := make([]CampoFormulario, 0, len(campos))
	donde := map[string]int{}
	for _, c := range campos {
		i, ya := donde[c.Nombre]
		if !ya || out[i].Tipo != c.Tipo || len(out[i].optCrudo)+len(c.optCrudo) > 0 {
			donde[c.Nombre] = len(out)
			out = append(out, c)
			continue
		}
		este := &out[i]
		este.Sitios, este.Ocultos = append(este.Sitios, c.Sitios...), append(este.Ocultos, c.Ocultos...)
		este.objetos = append(este.objetos, c.objetos...)
		if este.Tipo == CampoOpcion {
			for _, o := range c.Opciones {
				if !slices.Contains(este.Opciones, o) {
					este.Opciones = append(este.Opciones, o)
				}
			}
		}
		if este.Valor == "" {
			este.Valor, este.valorCrudo = c.Valor, c.valorCrudo
		}
	}
	return out
}

// recorrer lee el árbol de campos: el nombre y lo heredado bajan por cada rama
// (§12.7.3) y cada tipo de campo lee cosas distintas.
//
//nolint:gocognit,gocyclo // El árbol de campos de AcroForm hereda atributos por rama
func (d *lectorDeCampos) recorrer(ref pdfObj, prefijo string, heredado pdfDict, prof int) {
	if prof > maxProfundidadCampos || len(d.campos) > 5000 || d.vistos[numDeRef(ref)] {
		return
	}
	d.vistos[numDeRef(ref)] = numDeRef(ref) > 0
	dict, ok := d.resolver(ref).(pdfDict)
	if !ok {
		return
	}

	efectivo := conLoHeredado(heredado, dict)
	nombre := d.nombreCompleto(prefijo, dict)
	hijos, _ := d.resolver(dict["Kids"]).(pdfArray)
	if d.hijosSonCampos(hijos) {
		for _, h := range hijos {
			d.recorrer(h, nombre, efectivo, prof+1)
		}
		return
	}

	hijos = d.widgetsDeCampo(dict)

	tipo, _ := d.resolver(efectivo["FT"]).(pdfName)
	if tipo == "" {
		return // un nodo intermedio sin tipo no es un campo
	}

	c := CampoFormulario{Nombre: nombre, Tipo: tipoDeCampo(tipo, d.banderas(efectivo)), objeto: numDeRef(ref), objetos: []int{numDeRef(ref)}}
	banderas := d.banderas(efectivo)
	c.SoloLectura = banderas&1 != 0
	c.Obligatorio = banderas&2 != 0
	c.VariasLineas = tipo == "Tx" && banderas&(1<<12) != 0
	c.Contrasena = tipo == "Tx" && banderas&(1<<13) != 0
	if tu, ok := d.resolver(dict["TU"]).(pdfString); ok {
		c.Etiqueta = decodificarTextoPDF(tu)
	}
	if v, ok := comoInt(d.resolver(efectivo["MaxLen"])); ok {
		c.MaxLongitud = v
	}
	c.Valor = d.valorDeCampo(efectivo["V"])
	c.valorCrudo = c.Valor
	c.Opciones = d.opcionesDeCampo(efectivo["Opt"])
	if q, ok := comoInt(d.resolver(efectivo["Q"])); ok && q >= 0 && q <= 2 {
		c.Alineacion = q
	} else if q, ok := comoInt(d.resolver(d.formulario()["Q"])); ok && q >= 0 && q <= 2 {
		c.Alineacion = q
	}
	c.SinCorrector = banderas&ffSinCorrector != 0 && (c.Tipo == CampoTexto || c.Tipo == CampoDesplegable)
	switch c.Tipo {
	case CampoTexto:
		// Comb solo vale con /MaxLen y sin varias líneas ni contraseña (§12.7.4.3).
		c.Peine = banderas&ffPeine != 0 && c.MaxLongitud > 0 && !c.VariasLineas && !c.Contrasena
		d.leerGuiones(&c, dict)
	case CampoLista, CampoDesplegable:
		c.Multiple = c.Tipo == CampoLista && banderas&ffSeleccionN != 0
		c.Editable = c.Tipo == CampoDesplegable && banderas&ffEditable != 0
		c.exporta = d.exportadosDeLista(efectivo["Opt"])
		c.Valor = d.valorVisibleDeLista(efectivo["V"], c.exporta)
		if c.Multiple {
			// Una por línea, que es también como se rellena: lo leído se puede
			// volver a escribir tal cual. Del array y no partiendo el texto: una
			// opción con «, » dentro no son dos.
			c.Valor = d.valorVisibleDeListaCon(efectivo["V"], c.exporta, "\n")
		}
	case CampoOpcion:
		d.leerGrupoDeRadio(&c, dict, hijos)
	case CampoFirma:
		c.Firma = d.firmaDelCampo(dict)
	case CampoCasilla, CampoBoton:
	}

	// El widget: o es este mismo objeto, o es su primer hijo.
	widget, numWidget := dict, numDeRef(ref)
	if len(hijos) > 0 {
		if hd, ok := d.resolver(hijos[0]).(pdfDict); ok {
			widget, numWidget = hd, numDeRef(hijos[0])
		}
	}
	if en := d.lugares[numWidget]; len(en) > 0 {
		c.Pagina = en[0].pagina
	}
	if r, ok := (&lienzo{d: d.PDFDoc}).rectangulo(widget["Rect"]); ok {
		c.Rect = r
	}
	if tipo == "Btn" {
		c.EstadoActivado = d.estadoActivado(widget)
	}
	c.PorDefecto = d.valorPorDefecto(c, efectivo["DV"])
	c.Sitios, c.Ocultos = d.sitiosDeCampo(c, ref, dict, efectivo, d.lugares)
	if c.Tipo == CampoBoton {
		c.Restablece = d.accionRestablecer(widget, dict)
		l := &lienzo{d: d.PDFDoc}
		for _, sitios := range [][]SitioDeCampo{c.Sitios, c.Ocultos} {
			for i, s := range sitios {
				w, _ := d.resolver(pdfRef{Num: s.widget}).(pdfDict)
				if s.widget <= 0 {
					w = widget
				}
				sitios[i].Rotulo = l.rotuloDeBoton(w)
				sitios[i].Accion = d.accionDeBoton(w, dict)
				if a := sitios[i].Accion; a != nil && a.Hace == "imagen" {
					if b, ok := l.botonConIcono(w); ok {
						sitios[i].Imagen = &b.hueco
					}
				}
			}
		}
	}
	d.campos = append(d.campos, c)
}

func numDeRef(o pdfObj) int {
	if r, ok := o.(pdfRef); ok {
		return r.Num
	}
	return -1
}

func (d *PDFDoc) banderas(dict pdfDict) int64 {
	v, _ := comoEntero(d.resolver(dict["Ff"]))
	return v
}

func tipoDeCampo(ft pdfName, banderas int64) TipoCampo {
	switch ft {
	case "Tx":
		return CampoTexto
	case "Sig":
		return CampoFirma
	case "Btn":
		const (
			botonSinEstado = 1 << 16 // pushbutton
			radio          = 1 << 15
		)
		switch {
		case banderas&botonSinEstado != 0:
			return CampoBoton
		case banderas&radio != 0:
			return CampoOpcion
		default:
			return CampoCasilla
		}
	case "Ch":
		const combo = 1 << 17
		if banderas&combo != 0 {
			return CampoDesplegable
		}
		return CampoLista
	}
	return CampoTexto
}

func (d *PDFDoc) valorDeCampo(v pdfObj) string {
	switch x := d.resolver(v).(type) {
	case pdfString:
		return decodificarTextoPDF(x)
	case pdfName:
		if x == "Off" {
			return ""
		}
		return string(x)
	case pdfArray:
		// Una lista de selección múltiple guarda un array de valores.
		var partes []string
		for _, e := range x {
			partes = append(partes, d.valorDeCampo(e))
		}
		return strings.Join(partes, ", ")
	}
	return ""
}

func (d *PDFDoc) opcionesDeCampo(v pdfObj) []string {
	arr, ok := d.resolver(v).(pdfArray)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		switch x := d.resolver(e).(type) {
		case pdfString:
			out = append(out, decodificarTextoPDF(x))
		case pdfArray:
			// [valorInterno textoVisible]: al usuario se le enseña el segundo.
			if len(x) >= 2 {
				if s, ok := d.resolver(x[1]).(pdfString); ok {
					out = append(out, decodificarTextoPDF(s))
					continue
				}
			}
			if len(x) >= 1 {
				if s, ok := d.resolver(x[0]).(pdfString); ok {
					out = append(out, decodificarTextoPDF(s))
				}
			}
		}
	}
	return out
}

// formulario es el /AcroForm del catálogo, o nil.
func (d *PDFDoc) formulario() pdfDict {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	forma, _ := d.resolver(raiz["AcroForm"]).(pdfDict)
	return forma
}

// exportadosDeLista va de la opción VISIBLE de una lista a su valor exportado,
// cuando /Opt trae pares [exportado visible] (§12.7.4.4). Lo que se guarda en /V
// es el exportado; lo que elige la persona, el visible.
func (d *PDFDoc) exportadosDeLista(v pdfObj) map[string]string {
	arr, _ := d.resolver(v).(pdfArray)
	var out map[string]string
	for _, e := range arr {
		par, ok := d.resolver(e).(pdfArray)
		if !ok || len(par) < 2 {
			continue
		}
		exp, ok1 := d.resolver(par[0]).(pdfString)
		vis, ok2 := d.resolver(par[1]).(pdfString)
		if !ok1 || !ok2 {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		if _, ya := out[decodificarTextoPDF(vis)]; !ya { // dos visibles iguales: manda el primero
			out[decodificarTextoPDF(vis)] = decodificarTextoPDF(exp)
		}
	}
	return out
}

// valorVisibleDeLista es el /V de una lista dicho con las palabras que ve la
// persona: cada valor exportado, cambiado por su opción visible.
func (d *PDFDoc) valorVisibleDeLista(v pdfObj, exporta map[string]string) string {
	return d.valorVisibleDeListaCon(v, exporta, ", ")
}

// valorVisibleDeListaCon es valorVisibleDeLista con las opciones de un array
// separadas por `sep`.
func (d *PDFDoc) valorVisibleDeListaCon(v pdfObj, exporta map[string]string, sep string) string {
	visible := func(exportado string) string {
		for _, vis := range clavesDeTexto(exporta) {
			if exporta[vis] == exportado {
				return vis
			}
		}
		return exportado
	}
	switch x := d.resolver(v).(type) {
	case pdfString:
		return visible(decodificarTextoPDF(x))
	case pdfArray:
		var partes []string
		for _, e := range x {
			if s, ok := d.resolver(e).(pdfString); ok {
				partes = append(partes, visible(decodificarTextoPDF(s)))
			}
		}
		return strings.Join(partes, sep)
	}
	return d.valorDeCampo(v)
}

func clavesDeTexto(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// leerGrupoDeRadio deja en el campo lo que la persona puede elegir y lo que hay
// elegido, con sus palabras.
//
// Con /Opt (§12.7.4.2.4) los estados de los widgets se llaman «0», «1», «2»… y lo
// que significan está en /Opt, una entrada por widget: /V «1» es «Female». Sin
// /Opt, las opciones son los nombres de los estados de cada widget. Antes salía
// el /Opt con sus repeticiones y el valor «1», que no era ninguna de las opciones:
// la interfaz no podía enseñar cuál estaba marcada.
func (d *PDFDoc) leerGrupoDeRadio(c *CampoFormulario, dict pdfDict, hijos pdfArray) {
	c.optCrudo = c.Opciones
	vistos := map[string]bool{}
	unicas := func(lista []string) []string {
		var out []string
		for _, o := range lista {
			if !vistos[o] {
				vistos[o] = true
				out = append(out, o)
			}
		}
		return out
	}
	if len(c.optCrudo) > 0 {
		c.Opciones = unicas(c.optCrudo)
		if i, err := strconv.Atoi(c.valorCrudo); err == nil && i >= 0 && i < len(c.optCrudo) {
			c.Valor = c.optCrudo[i]
		}
		return
	}
	var estados []string
	for _, w := range append([]pdfObj{dict}, hijos...) {
		if wd, ok := d.resolver(w).(pdfDict); ok && d.resolver(wd["AP"]) != nil {
			if _, hay := d.resolver(wd["AP"]).(pdfDict); hay {
				estados = append(estados, d.estadoActivado(wd))
			}
		}
	}
	c.Opciones = unicas(estados)
}

// estadoActivado busca en /AP /N el nombre del estado que NO es «Off». Ese es el
// que hay que escribir en /V y /AS para marcar la casilla.
func (d *PDFDoc) estadoActivado(widget pdfDict) string {
	ap, _ := d.resolver(widget["AP"]).(pdfDict)
	if ap == nil {
		return "Yes"
	}
	normal, _ := d.resolver(ap["N"]).(pdfDict)
	if normal == nil {
		return "Yes"
	}
	for _, k := range clavesOrdenadas(normal) {
		if k != "Off" {
			return string(k)
		}
	}
	return "Yes"
}

// --- Relleno -----------------------------------------------------------------

// conLosYaRellenos añade a `valores` los campos que ya tenían valor, para
// redibujarlos todos. Las casillas, los radios, los botones y las firmas no: su
// apariencia no se escribe con una fuente.
func conLosYaRellenos(campos []CampoFormulario, valores map[string]string) map[string]string {
	todos := make(map[string]string, len(campos))
	for _, c := range campos {
		if c.Valor == "" || c.Tipo == CampoCasilla || c.Tipo == CampoOpcion || c.Tipo == CampoBoton || c.Tipo == CampoFirma {
			continue
		}
		todos[c.Nombre] = c.Valor
	}
	maps.Copy(todos, valores)
	return todos
}

// RellenarFormularioPDF escribe una copia con los campos indicados rellenos. Las
// claves de `valores` son los nombres completos que devuelve CamposDelFormulario.
func RellenarFormularioPDF(doc *PDFDoc, valores map[string]string) ([]byte, error) {
	return rellenarTodo(doc, loRellenado{valores: valores})
}

// loRellenado es lo que se guarda de una vez.
type loRellenado struct {
	valores map[string]string
	// ocultos son los campos que se ocultan (true) o se enseñan (false), como un botón con /Hide.
	ocultos map[string]bool
	// imagenes es el fichero de cada campo de imagen; vacío, se le quita la que tenga.
	imagenes map[string][]byte
}

func (r loRellenado) vacio() bool { return len(r.valores)+len(r.ocultos)+len(r.imagenes) == 0 }

func rellenarTodo(doc *PDFDoc, pide loRellenado) ([]byte, error) {
	if pide.vacio() {
		return nil, fmt.Errorf("pdf: no se ha indicado ningún valor")
	}
	campos := doc.CamposDelFormulario()
	if len(campos) == 0 {
		return nil, fmt.Errorf("pdf: el documento no tiene formulario")
	}
	porNombre := make(map[string]CampoFormulario, len(campos))
	for _, c := range campos {
		porNombre[c.Nombre] = c
	}
	for _, nombre := range slices.Concat(slices.Collect(maps.Keys(pide.valores)), slices.Collect(maps.Keys(pide.ocultos)), slices.Collect(maps.Keys(pide.imagenes))) {
		if _, hay := porNombre[nombre]; !hay {
			return nil, fmt.Errorf("pdf: el formulario no tiene ningún campo llamado %q", nombre)
		}
	}
	// Lo que el propio formulario no admite —una fecha que no existe, letras en un
	// importe, un porcentaje fuera de rango— no se escribe (pdfformreglas.go).
	if err := comprobarValores(campos, pide.valores); err != nil {
		return nil, err
	}

	if err := doc.dejaPonerImagenes(pide.imagenes, porNombre); err != nil {
		return nil, err
	}
	if doc.FormularioXFA() == XFADinamico {
		// Sus campos son los de la plantilla y sus valores van en el paquete de
		// datos (pdfxfa.go); si la plantilla no se entiende, se dice.
		return rellenarXFA(doc, pide.valores)
	}
	valores, bloqueos, err := doc.sinCamposBloqueados(pide.valores, porNombre)
	if err != nil {
		return nil, err
	}
	if err := doc.dejaOcultar(pide.ocultos, bloqueos, porNombre); err != nil {
		return nil, err
	}
	pide.valores = valores
	if pide.vacio() {
		return nil, fmt.Errorf("pdf: no se ha indicado ningún valor")
	}
	// Los totales se ponen al día con lo que se acaba de escribir.
	pide.valores = doc.conCalculados(campos, pide.valores)
	for nombre := range pide.valores {
		if bloqueos.quien(nombre) != "" {
			delete(pide.valores, nombre)
		}
	}

	if doc.conservaFirmas() || doc.anexaPorAdjuntos(anexoFormulario) {
		return anexarRelleno(doc, &rellenador{d: doc, loRellenado: pide, porNombre: porNombre})
	}

	// Con /NeedAppearances el lector tira las apariencias y redibuja cada campo
	// con la fuente de su /DA, que en un subconjunto no trae ni la «Ñ» ni, en las
	// casillas, la ZapfDingbats (Poppler: «couldn't find a font», «Unknown font
	// tag 'ZaDb'»). Se dibujan aquí TODOS los campos con valor, no solo los que se
	// acaban de rellenar, y la marca se quita si ya no queda nada por dibujar.
	redibujar := doc.necesitaApariencias()
	if redibujar {
		pide.valores = conLosYaRellenos(campos, pide.valores)
	}

	e := NuevoEnsambladorPDF()
	// Los parches se registran ANTES de copiar: el recorrido del grafo es quien
	// los dispara, y registrarlos después no llegaría a tiempo.
	if err := (&rellenador{d: doc, e: e, loRellenado: pide, porNombre: porNombre}).registrar(); err != nil {
		return nil, err
	}
	for i := 0; i < doc.NumPaginas(); i++ {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	e.ConservarFormulario(doc)
	e.formularioRelleno(redibujar)
	return e.Bytes()
}

// formularioRelleno deja el /AcroForm como toca tras escribir sus valores.
func (e *PDFEnsamblador) formularioRelleno(redibujado bool) {
	if forma, ok := e.extrasCatalogo["AcroForm"].(pdfDict); ok {
		switch {
		case e.sinLetra:
			forma["NeedAppearances"] = true
		case redibujado && !e.widgetSinApariencia():
			delete(forma, "NeedAppearances")
		}
		// Un formulario híbrido lleva los datos DOS veces: en los campos y en el XML
		// del /XFA, y Acrobat y Foxit enseñan los del XFA. Rellenar solo los campos
		// dejaba un fichero que aquí se veía relleno y allí con los datos de antes.
		// Se quita el /XFA, que es lo que hace cualquier herramienta que no lo
		// reescribe: sin él, todos los lectores leen los campos.
		delete(forma, "XFA")
	}
}

// Clases de formulario XFA (XML Forms Architecture), la tecnología de LiveCycle
// que convive con AcroForm en muchos formularios de la administración.
const (
	// XFAHibrido: el documento trae sus páginas y sus campos AcroForm, y además el
	// XML del XFA. Se lee y se rellena como cualquier formulario.
	XFAHibrido = "hibrido"
	// XFADinamico: las páginas salen del XML (plantilla y datos); el PDF solo trae
	// una hoja de «espere, por favor». Aquí se componen desde la plantilla
	// (PDFDoc.Vista, pdfxfamaqueta.go) y se rellenan sus datos (pdfxfa.go).
	XFADinamico = "dinamico"
)

// ErrXFADinamico es el formulario XFA dinámico del que no se ha entendido ningún campo
// de su plantilla: sus páginas se pintan (PDFDoc.Vista), pero no hay nada que rellenar.
var ErrXFADinamico = errors.New("pdf: es un formulario XFA dinámico (LiveCycle) y no se ha entendido ningún campo de su plantilla: aquí no se puede rellenar")

// FormularioXFA dice si el formulario es XFA y de qué clase, o "" si no lo es.
// Es dinámico cuando el catálogo lo declara con /NeedsRendering (§12.7.8).
func (d *PDFDoc) FormularioXFA() string {
	if d.resolver(d.formulario()["XFA"]) == nil {
		return ""
	}
	if _, nulo := d.resolver(d.formulario()["XFA"]).(pdfNull); nulo {
		return ""
	}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if v, _ := d.resolver(raiz["NeedsRendering"]).(bool); v {
		return XFADinamico
	}
	return XFAHibrido
}

// necesitaApariencias dice si el formulario pide al lector que redibuje los
// campos (/NeedAppearances true).
func (d *PDFDoc) necesitaApariencias() bool {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	forma, _ := d.resolver(raiz["AcroForm"]).(pdfDict)
	v, _ := d.resolver(forma["NeedAppearances"]).(bool)
	return v
}

// aparienciaRegenerada dibuja un campo desde su valor cuando el formulario lleva
// /NeedAppearances: el documento avisa de que sus apariencias no valen (suelen
// venir vacías, «/Tx BMC EMC») y el lector tiene que redibujarlas. Sin esto el
// valor no se veía ni salía en el texto de la página: medido en el corpus, 18
// formularios de qpdf y PDFBox con «abc», «elephant» o «delta» invisibles.
//
// Texto y desplegable enseñan su valor; una lista, sus opciones; un pulsador,
// su rótulo. Las casillas y los botones de opción, el símbolo de su estado
// (pdfformcasilla.go).
//
// Todo con las reglas de PDFium al redibujar, que no son las de la norma: el
// grosor de /Border manda sobre el de /BS y los guiones van de 3 en 3
// (bsComoPDFium). Y solo en un formulario: sin /AcroForm en el catálogo, PDFium
// no redibuja ningún widget, ni casillas ni campos de texto.
func (l *lienzo) aparienciaRegenerada(ad pdfDict) *pdfStream {
	if sub, _ := l.d.resolver(ad["Subtype"]).(pdfName); sub != "Widget" || l.d.formulario() == nil {
		return nil
	}
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok {
		return nil
	}
	at := l.atributosDeCampo(ad)
	ft, _ := l.d.resolver(at["FT"]).(pdfName)
	ff, _ := comoEntero(l.d.resolver(at["Ff"]))
	if t := tipoDeCampo(ft, ff); t == CampoCasilla || t == CampoOpcion {
		return l.casillaRegenerada(ad, rect, t == CampoOpcion, l.daDeCampo(at))
	}
	campo, valor, ok := l.campoParaDibujar(ad, at, rect)
	if !ok {
		return nil
	}
	campo.visor = true
	mk, _ := l.d.resolver(ad["MK"]).(pdfDict)
	dst := pdfDict{"Rect": ad["Rect"], "MK": mk, "BS": l.bsComoPDFium(ad), "PMD": l.d.pmdDe(ad)}
	marco := marcoDeMK(dst)
	if valor == "" && !dibujaSinValor(campo, marco, l.aparienciaNormal(ad) == nil) {
		return nil
	}
	da := l.daDeCampo(at)
	letra := l.letraDelDA(da, campo, valor)
	if letra == nil {
		letra = l.letraParaRedibujarComo(valor+strings.Join(campo.Opciones, ""), l.fuenteParecidaDelDA(da))
	}
	obj, ok := aparienciaDeCampoConLetra(dst, campo, valor, da, marco, letra)
	if !ok {
		return nil
	}
	dict, _ := obj.valor.(pdfDict)
	return l.conLetra(&pdfStream{Dict: dict, Raw: obj.flujo, sinCifrar: true}, letra)
}

// dibujaSinValor dice si un campo sin valor se redibuja. Si no trae /AP, cuando
// tiene recuadro en /MK —un botón sin rótulo o un campo de firma vacío se ven
// igual en Acrobat y en Poppler, con su fondo y su borde— o si es un
// desplegable, que en PDFium enseña su botón aunque no haya nada elegido. Si
// la trae, es que /NeedAppearances pide redibujar, y PDFium redibuja vacíos el
// texto, las listas, los desplegables y los pulsadores: lo que hubiera en su
// /AP no se ve. La firma no: se queda con la suya.
func dibujaSinValor(campo CampoFormulario, marco *marcoCampo, sinAP bool) bool {
	if !sinAP {
		return campo.Tipo != CampoFirma
	}
	return marco != nil || campo.Tipo == CampoDesplegable
}

// daDeCampo es el /DA del campo, propio o heredado, o el del formulario.
func (l *lienzo) daDeCampo(at pdfDict) string {
	if s, ok := l.d.resolver(at["DA"]).(pdfString); ok {
		return string(s)
	}
	if s, ok := l.d.resolver(l.d.formulario()["DA"]).(pdfString); ok {
		return string(s)
	}
	return ""
}

// atributosDeCampo junta los atributos de campo de un widget, heredados por
// /Parent (§12.7.3.1).
func (l *lienzo) atributosDeCampo(ad pdfDict) pdfDict {
	at := pdfDict{}
	for n, nodo := 0, ad; nodo != nil && n < maxProfundidadCampos; n++ {
		for _, k := range []pdfName{"FT", "Ff", "V", "DA", "Opt", "Q", "MaxLen", "TI"} {
			if _, ya := at[k]; !ya {
				if v, hay := nodo[k]; hay {
					at[k] = v
				}
			}
		}
		nodo, _ = l.d.resolver(nodo["Parent"]).(pdfDict)
	}
	return at
}

// colocacionDeTexto pone en el campo cómo se coloca su texto: la alineación
// (/Q, propia o la del formulario) y si va en casillas (comb).
func (l *lienzo) colocacionDeTexto(campo *CampoFormulario, at pdfDict, ft pdfName, ff int64) {
	if q, ok := comoInt(l.d.resolver(at["Q"])); ok && q >= 0 && q <= 2 {
		campo.Alineacion = q
	} else if q, ok := comoInt(l.d.resolver(l.d.formulario()["Q"])); ok && q >= 0 && q <= 2 {
		campo.Alineacion = q
	}
	if n, ok := comoInt(l.d.resolver(at["MaxLen"])); ok && ft == "Tx" {
		campo.MaxLongitud = n
		campo.Peine = ff&ffPeine != 0 && n > 0 && !campo.VariasLineas && !campo.Contrasena
	}
}

// campoParaDibujar arma, con esos atributos, el campo y el valor que hay que
// dibujar. Falso si el widget no es de los que se dibujan aquí; el valor puede
// venir vacío, y entonces quien llama decide si basta con el recuadro.
func (l *lienzo) campoParaDibujar(ad, at pdfDict, rect [4]float64) (CampoFormulario, string, bool) {
	ft, _ := l.d.resolver(at["FT"]).(pdfName)
	ff, _ := comoEntero(l.d.resolver(at["Ff"]))
	campo := CampoFormulario{
		Tipo: tipoDeCampo(ft, ff), Rect: rect,
		VariasLineas: ft == "Tx" && ff&(1<<12) != 0, Contrasena: ft == "Tx" && ff&(1<<13) != 0,
	}
	l.colocacionDeTexto(&campo, at, ft, ff)
	campo.primeraVisible, _ = comoInt(l.d.resolver(at["TI"]))
	valor := l.d.valorDeCampo(at["V"])
	switch campo.Tipo {
	case CampoTexto:
		// Con el formato del impreso («1.234,50 €»), que es como se dibuja al rellenarlo: un
		// total guardado se veía bien al escribirlo y sin formato al volver a abrirlo.
		for n, nodo := 0, ad; nodo != nil && campo.guionFormato == "" && n < maxProfundidadCampos; n++ {
			campo.guionFormato = l.d.javascriptDeAccion(nodo, "F")
			nodo, _ = l.d.resolver(nodo["Parent"]).(pdfDict)
		}
		valor = campo.formatoVisible(valor)
	case CampoDesplegable:
		campo.exporta = l.d.exportadosDeLista(at["Opt"])
		valor = l.d.valorVisibleDeLista(at["V"], campo.exporta)
	case CampoLista:
		campo.Opciones = l.d.opcionesDeCampo(at["Opt"])
		campo.exporta = l.d.exportadosDeLista(at["Opt"])
		campo.Multiple = ff&ffSeleccionN != 0
		valor = l.d.valorVisibleDeListaCon(at["V"], campo.exporta, "\n")
		if valor == "" && len(campo.Opciones) > 0 {
			valor = listaSinEleccion
		}
	case CampoBoton:
		mk, _ := l.d.resolver(ad["MK"]).(pdfDict)
		// Con un icono (/MK /I) que se enseña —/TP distinto de 0, que es «solo
		// el rótulo»—, PDFium lo dibuja; aquí no, y su apariencia es lo más
		// parecido que hay.
		tp, _ := comoEntero(l.d.resolver(mk["TP"]))
		if _, icono := mk["I"]; icono && tp != 0 && l.aparienciaNormal(ad) != nil {
			return campo, "", false
		}
		valor = ""
		if ca, ok := l.d.resolver(mk["CA"]).(pdfString); ok && tp != 1 { // 1 es sin rótulo
			valor = decodificarTextoPDF(ca)
		}
	case CampoFirma:
		valor = "" // /V es la firma, no un texto que escribir
	default:
		return campo, "", false
	}
	return campo, valor, true
}

// listaSinEleccion es el «valor» con el que se pide dibujar una lista que no tiene
// nada elegido: se dibuja igual, con sus opciones, y no hay cadena vacía que valga
// porque la cadena vacía es «no hay nada que dibujar».
const listaSinEleccion = "\x00"

// widgetSinApariencia dice si algún widget del documento nuevo sigue
// dependiendo de que el lector lo dibuje: sin /AP /N, o una casilla cuyo estado
// no está dibujado.
func (e *PDFEnsamblador) widgetSinApariencia() bool {
	valor := func(o pdfObj) (pdfObj, bool) {
		if r, ok := o.(pdfRef); ok {
			if r.Num < 1 || r.Num > len(e.cuerpos) {
				return nil, false
			}
			return e.cuerpos[r.Num-1].valor, e.cuerpos[r.Num-1].esFlujo
		}
		return o, false
	}
	sinDibujo := func(w pdfDict) bool {
		if t, _ := w["Subtype"].(pdfName); t != "Widget" {
			return false
		}
		ap, _ := valor(w["AP"])
		apd, _ := ap.(pdfDict)
		n, esFlujo := valor(apd["N"])
		if esFlujo {
			return false
		}
		estados, ok := n.(pdfDict)
		if !ok {
			return true
		}
		as, _ := w["AS"].(pdfName)
		_, dibujado := estados[as]
		return as != "" && as != "Off" && !dibujado
	}
	for _, c := range e.cuerpos {
		d, ok := c.valor.(pdfDict)
		if !ok || c.esFlujo {
			continue
		}
		if sinDibujo(d) {
			return true
		}
		annots, _ := valor(d["Annots"])
		lista, _ := annots.(pdfArray)
		for _, a := range lista {
			if w, ok := a.(pdfDict); ok && sinDibujo(w) {
				return true
			}
		}
	}
	return false
}

// sinCamposBloqueados devuelve `valores` sin lo que no cambia en los campos que
// bloqueó una firma, y se niega a cambiar el resto: un campo bloqueado no se
// cambia sin romper la firma, así que se dice, como cualquier otro cambio que la
// invalidaría, en vez de anexarlo. Devuelve también los bloqueos, para que
// tampoco se recalculen los totales bloqueados. El mapa de quien llama no se
// toca.
func (doc *PDFDoc) sinCamposBloqueados(valores map[string]string, porNombre map[string]CampoFormulario) (map[string]string, bloqueosDeFirmas, error) {
	var bloqueos bloqueosDeFirmas
	if doc.conservaFirmas() {
		bloqueos = doc.bloqueosDeFirmas()
	}
	if len(bloqueos.firmas) == 0 {
		return valores, bloqueos, nil
	}
	quedan := maps.Clone(valores)
	for _, nombre := range slices.Sorted(maps.Keys(valores)) {
		firma := bloqueos.quien(nombre)
		switch {
		case firma == "":
		case valores[nombre] == porNombre[nombre].Valor:
			delete(quedan, nombre)
		default:
			return nil, bloqueos, fmt.Errorf("%w: la firma %q bloqueó el campo %q", ErrInvalidaFirmas, firma, nombre)
		}
	}
	return quedan, bloqueos, nil
}

// dejaOcultar se niega a ocultar o enseñar lo que bloqueó una firma, y también un campo de firma,
// que no es rellenar: quien compruebe la que ya hay la da por rota.
func (doc *PDFDoc) dejaOcultar(ocultos map[string]bool, bloqueos bloqueosDeFirmas, porNombre map[string]CampoFormulario) error {
	for nombre := range ocultos {
		if bloqueos.quien(nombre) != "" || porNombre[nombre].Tipo == CampoFirma && doc.conservaFirmas() {
			return fmt.Errorf("%w: no deja ocultar ni enseñar el campo %q", ErrInvalidaFirmas, nombre)
		}
	}
	return nil
}

// anexarRelleno escribe los campos rellenos en una actualización incremental: el
// documento firmado no se reescribe y sus firmas siguen validando (pdfanexo.go).
// Los mismos parches que el camino de siempre, aplicados al objeto ORIGINAL de
// cada campo en vez de a su copia.
func anexarRelleno(doc *PDFDoc, r *rellenador) ([]byte, error) {
	if err := admiteAnexo(doc, anexoFormulario); err != nil {
		return nil, err
	}
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	r.e = e
	if err := r.registrar(); err != nil {
		return nil, err
	}
	nums := make([]int, 0, len(e.parches))
	for llave := range e.parches {
		nums = append(nums, llave.num)
	}
	sort.Ints(nums) // los objetos nuevos se numeran en el orden en que se crean
	cambiados := make(map[int]objetoSalida, len(nums))
	for _, num := range nums {
		obj, err := doc.objeto(num)
		dict, ok := obj.(pdfDict)
		if err != nil || !ok {
			return nil, fmt.Errorf("%w: el campo %d no se puede leer", ErrInvalidaFirmas, num)
		}
		copia := copiaLlana(dict)
		e.parches[origenObj{doc: doc, num: num}](e, copia)
		cambiados[num] = objetoSalida{valor: copia}
	}
	if e.sinLetra {
		pedirApariencias(doc, cambiados)
	}
	return anexar(doc, e, cambiados)
}

// pedirApariencias pone /NeedAppearances en el /AcroForm, que puede ser un objeto o ir
// dentro del catálogo.
func pedirApariencias(doc *PDFDoc, cambiados map[int]objetoSalida) {
	raizRef, _ := doc.trailer["Root"].(pdfRef)
	catalogo, _ := doc.resolver(raizRef).(pdfDict)
	forma := copiaLlana(doc.formulario())
	forma["NeedAppearances"] = true
	if ref, ok := catalogo["AcroForm"].(pdfRef); ok {
		cambiados[ref.Num] = objetoSalida{valor: forma}
		return
	}
	catalogo = copiaLlana(catalogo)
	catalogo["AcroForm"] = forma
	cambiados[raizRef.Num] = objetoSalida{valor: catalogo}
}

// rellenador reparte los valores de un relleno por los campos del formulario.
type rellenador struct {
	d         *PDFDoc
	e         *PDFEnsamblador
	l         *lienzo // la misma para todos: recuerda las letras ya leídas
	porNombre map[string]CampoFormulario
	loRellenado
}

// registrar localiza el objeto de cada campo a rellenar y anota qué hay que cambiarle.
func (r *rellenador) registrar() error {
	d := r.d
	r.l = &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	if raiz == nil {
		return nil
	}
	forma, _ := d.resolver(raiz["AcroForm"]).(pdfDict)
	if forma == nil {
		return nil
	}
	campos := d.raicesDeCampos()
	da := ""
	if s, ok := d.resolver(forma["DA"]).(pdfString); ok {
		da = string(s)
	}
	for _, c := range campos {
		r.rama(c, "", da, 0)
	}
	for nombre, oculto := range r.ocultos {
		r.e.ocultaCampos = r.e.ocultaCampos || oculto
		for _, num := range d.widgetsDe(r.porNombre[nombre]) {
			r.ademas(num, func(_ *PDFEnsamblador, dst pdfDict) {
				f, _ := comoEntero(d.resolver(dst["F"]))
				if f &^= marcaOculta; oculto {
					f |= marcaOculta
				}
				dst["F"] = f
			})
		}
	}
	return r.ponerImagenes()
}

// ademas añade otro cambio al objeto, tras los que ya tuviera.
func (r *rellenador) ademas(num int, parche parcheObjeto) {
	antes := r.e.parches[origenObj{doc: r.d, num: num}]
	r.e.Parchear(r.d, num, func(e *PDFEnsamblador, dst pdfDict) {
		if antes != nil {
			antes(e, dst)
		}
		parche(e, dst)
	})
}

// rama rellena un campo y los que cuelgan de él.
func (r *rellenador) rama(ref pdfObj, prefijo, da string, prof int) {
	d := r.d
	if prof > maxProfundidadCampos {
		return
	}
	dict, ok := d.resolver(ref).(pdfDict)
	if !ok {
		return
	}
	nombre := prefijo
	if t, ok := d.resolver(dict["T"]).(pdfString); ok {
		if nombre != "" {
			nombre += "."
		}
		nombre += decodificarTextoPDF(t)
	}
	if s, ok := d.resolver(dict["DA"]).(pdfString); ok {
		da = string(s)
	}

	hijos, _ := d.resolver(dict["Kids"]).(pdfArray)
	if nuevo, hay := r.valores[nombre]; hay {
		r.campo(ref, dict, r.porNombre[nombre], nuevo, da)
		// iText, al añadir un hijo a un campo que ya tenía widget, deja en /Kids
		// los dos: el widget es de este campo, y el hijo, que tiene /T, es otro
		// campo y se rellena por su cuenta (cmp_addChildToFormFieldTest.pdf).
		hijos = slices.DeleteFunc(slices.Clone(hijos), func(h pdfObj) bool { return !d.esCampoHijo(h) })
	}
	for _, h := range hijos {
		r.rama(h, nombre, da, prof+1)
	}
}

// campo registra los parches de UN campo: su valor en el diccionario del campo y la
// apariencia en cada uno de sus widgets.
func (r *rellenador) campo(ref pdfObj, dict pdfDict, campo CampoFormulario, nuevo, da string) {
	d, e, l := r.d, r.e, r.l
	hijos := d.widgetsDeCampo(dict)
	var encendidos map[int]bool
	if campo.Tipo == CampoCasilla || campo.Tipo == CampoOpcion {
		campo.EstadoActivado, encendidos = d.estadoElegido(campo, nuevo, dict, hijos)
	}
	arriba := 0
	// Cada sitio se dibuja a su tamaño, con su letra, su color y su alineación.
	deSitio := func(w pdfDict) (CampoFormulario, string) {
		c, at := campo, l.atributosDeCampo(w)
		l.colocacionDeTexto(&c, at, "", 0)
		if rect, ok := l.rectangulo(w["Rect"]); ok {
			c.Rect = rect
		}
		suDA := cmp.Or(l.daDeCampo(at), da)
		if c.Tipo == CampoLista {
			c.primeraVisible, _ = comoInt(l.d.resolver(at["TI"]))
			dib, _ := nuevoDibujoDeCampo(l.widgetResuelto(w), c, suDA, l.letraParaRellenar(suDA, c, nuevo))
			arriba = dib.asomarElegida(nuevo)
		}
		return c, suDA
	}
	if num := numDeRef(ref); num > 0 {
		propio, suDA := deSitio(dict)
		enWidget := d.valorEnWidget(campo, nuevo, dict)
		e.Parchear(d, num, func(e *PDFEnsamblador, dst pdfDict) {
			ponerValor(dst, campo, nuevo)
			if campo.Tipo == CampoLista && (arriba > 0 || dst["TI"] != nil) {
				dst["TI"] = int64(arriba)
			}
			l.aplicarApariencia(e, dst, dict, propio, enWidget, suDA)
		})
	}
	// Con widgets aparte, la apariencia va en CADA uno: rellenar solo el campo
	// deja el dato bien y la pantalla vacía. Un hijo con /T no es un widget suyo
	// sino otro campo, con su valor y su apariencia.
	for i, h := range hijos {
		hn := numDeRef(h)
		if hn <= 0 || d.esCampoHijo(h) {
			continue
		}
		hd, _ := d.resolver(h).(pdfDict)
		delWidget, suDA := deSitio(hd)
		enWidget := d.valorEnWidget(campo, nuevo, hd)
		if encendidos != nil {
			// Con /Opt cada widget tiene su propio estado («0», «1»…): se
			// enciende con EL SUYO, no con el del primero que coincide.
			enWidget = "Off"
			if encendidos[i] {
				delWidget.EstadoActivado, enWidget = d.estadoActivado(hd), nuevo
			}
		}
		e.Parchear(d, hn, func(e *PDFEnsamblador, dst pdfDict) {
			l.aplicarApariencia(e, dst, hd, delWidget, enWidget, suDA)
		})
	}
	d.valorEnMedio(e, dict, campo, nuevo)
}

// valorEnMedio pone el valor nuevo en los nodos sin nombre que hay entre el campo y sus
// widgets, si alguno repite el del campo: quien lea subiendo desde el widget encontraría el
// de antes.
func (d *PDFDoc) valorEnMedio(e *PDFEnsamblador, dict pdfDict, campo CampoFormulario, nuevo string) {
	var bajar func(dict pdfDict, prof int)
	bajar = func(dict pdfDict, prof int) {
		hijos, _ := d.resolver(dict["Kids"]).(pdfArray)
		for _, h := range hijos {
			hd, _ := d.resolver(h).(pdfDict)
			if hd["Kids"] == nil || hd["T"] != nil || prof > maxProfundidadCampos {
				continue
			}
			if num := numDeRef(h); num > 0 && hd["V"] != nil {
				e.Parchear(d, num, func(e *PDFEnsamblador, dst pdfDict) { ponerValor(dst, campo, nuevo) })
			}
			bajar(hd, prof+1)
		}
	}
	bajar(dict, 0)
}

// estadoElegido es el estado que queda marcado en una casilla o un grupo de
// radio: el que se pide por su nombre si algún widget lo dibuja (el «2» de un
// grupo de tres), y si no, el estado activado del campo.
//
// Con /Opt devuelve además QUÉ widgets se encienden (por su posición en /Kids):
// el primero cuyo /Opt es el valor y, con la bandera RadiosInUnison, todos los que
// lo comparten. Sin /Opt devuelve nil y decide cada widget por su estado.
func (d *PDFDoc) estadoElegido(campo CampoFormulario, valor string, dict pdfDict, hijos pdfArray) (string, map[int]bool) {
	// Con /Opt, el valor es el de exportación y su posición dice qué widget
	// (§12.7.4.2.4): «Female» en ["Male" "Female"] es el estado del segundo, que
	// se suele llamar «1».
	opt := campo.optCrudo
	if campo.Tipo != CampoOpcion {
		opt = campo.Opciones
	}
	aUna := campo.Tipo == CampoOpcion && d.banderasHeredadas(dict)&ffRadiosAUna != 0
	estado, encendidos := "", map[int]bool{}
	for i, o := range opt {
		if o != valor || i >= len(hijos) {
			continue
		}
		hd, ok := d.resolver(hijos[i]).(pdfDict)
		if !ok {
			continue
		}
		e := d.estadoActivado(hd)
		if !d.dibujaEstado(hd, pdfName(e)) {
			continue
		}
		if estado == "" {
			estado = e
		}
		encendidos[i] = true
		if !aUna {
			break
		}
	}
	if estado != "" {
		return estado, encendidos
	}
	if len(campo.optCrudo) > 0 && len(hijos) > 0 && !campo.marca(valor) {
		return campo.EstadoActivado, map[int]bool{} // apagar el grupo: ninguno encendido
	}
	if campo.marca(valor) && d.algunoDibuja(append(pdfArray{dict}, hijos...), campo, valor) {
		return valor, nil
	}
	if campo.EstadoActivado == "" {
		return "Yes", nil
	}
	return campo.EstadoActivado, nil
}

// algunoDibuja dice si ese estado lo dibuja alguno de los widgets, o uno de otro campo que se
// llama igual: entonces este se apaga.
func (d *PDFDoc) algunoDibuja(widgets pdfArray, campo CampoFormulario, estado string) bool {
	return slices.ContainsFunc(widgets, func(w pdfObj) bool {
		wd, ok := d.resolver(w).(pdfDict)
		return ok && d.dibujaEstado(wd, pdfName(estado))
	}) || slices.ContainsFunc(campo.Sitios, func(s SitioDeCampo) bool { return s.Valor == estado })
}

// banderasHeredadas es el /Ff de un campo, suyo o de sus padres.
func (d *PDFDoc) banderasHeredadas(dict pdfDict) int64 {
	for i := 0; dict != nil && i < maxProfundidadCampos; i++ {
		if v, ok := comoEntero(d.resolver(dict["Ff"])); ok {
			return v
		}
		dict, _ = d.resolver(dict["Parent"]).(pdfDict)
	}
	return 0
}

// valorEnWidget es lo que se aplica a un widget de una casilla o un radio: el
// valor pedido si dibuja el estado elegido, y «Off» si no. Marcar con /AS un
// estado que el widget no tiene lo deja sin dibujo, y Poppler lo rehace con la
// ZapfDingbats del /DA («Unknown font tag 'ZaDb'»): en un grupo de radio, marcar
// uno encendía los tres.
func (d *PDFDoc) valorEnWidget(campo CampoFormulario, valor string, w pdfDict) string {
	if campo.Tipo == CampoTexto {
		return campo.formatoVisible(valor)
	}
	if (campo.Tipo != CampoCasilla && campo.Tipo != CampoOpcion) || !campo.marca(valor) {
		return valor
	}
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	if _, estados := d.resolver(ap["N"]).(pdfDict); !estados || d.dibujaEstado(w, pdfName(campo.EstadoActivado)) {
		return valor
	}
	return "Off"
}

// dibujaEstado dice si el widget trae dibujo para ese estado en /AP /N.
func (d *PDFDoc) dibujaEstado(w pdfDict, estado pdfName) bool {
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	n, _ := d.resolver(ap["N"]).(pdfDict)
	_, hay := n[estado]
	return hay
}

// ponerValor escribe /V, y /I en una lista.
func ponerValor(dst pdfDict, campo CampoFormulario, valor string) {
	switch campo.Tipo {
	case CampoCasilla, CampoOpcion:
		estado := pdfName("Off")
		if campo.marca(valor) {
			estado = pdfName(campo.EstadoActivado)
			if estado == "" {
				estado = "Yes"
			}
		}
		dst["V"] = estado
	case CampoLista, CampoDesplegable:
		elegidas := campo.elegidas(valor)
		exportadas := make(pdfArray, 0, len(elegidas))
		indices := pdfArray{}
		for _, v := range elegidas {
			for i, o := range campo.Opciones {
				if o == v {
					indices = append(indices, int64(i))
					break
				}
			}
			if exp, ok := campo.exporta[v]; ok {
				v = exp // /V guarda el valor exportado, no el que se ve (§12.7.4.4)
			}
			exportadas = append(exportadas, cadenaUTF16(v))
		}
		switch len(exportadas) {
		case 0:
			dst["V"] = cadenaUTF16("")
		case 1:
			dst["V"] = exportadas[0]
		default:
			dst["V"] = exportadas
		}
		// /I son las posiciones elegidas y MANDA sobre /V donde está: dejar el viejo
		// hacía que Acrobat siguiera enseñando la opción anterior.
		delete(dst, "I")
		if campo.Multiple && len(indices) > 0 {
			sort.Slice(indices, func(a, b int) bool { return indices[a].(int64) < indices[b].(int64) }) //nolint:errcheck,forcetypeassert // solo se guardan int64
			dst["I"] = indices
		}
	default:
		dst["V"] = cadenaUTF16(valor)
		// El texto enriquecido (/RV) manda sobre /V en los lectores que lo
		// entienden: si se queda el viejo, lo escrito no se ve.
		delete(dst, "RV")
	}
}

// elegidas son las opciones que nombra `valor` en una lista: una, o varias
// separadas por saltos de línea si la lista las admite. Valen las palabras que se
// ven y también los valores exportados (los que trae un XFDF).
func (c CampoFormulario) elegidas(valor string) []string {
	partes := []string{valor}
	if c.Multiple {
		partes = strings.Split(valor, "\n")
	}
	var out []string
	for _, p := range partes {
		if p == "" {
			continue
		}
		for _, vis := range clavesDeTexto(c.exporta) {
			if c.exporta[vis] == p {
				if _, esVisible := c.exporta[p]; !esVisible {
					p = vis
				}
				break
			}
		}
		out = append(out, p)
	}
	return out
}

// aplicarApariencia dibuja el valor en el widget `w` y lo cuelga de `dst`, que es su
// diccionario en lo que se escribe.
func (l *lienzo) aplicarApariencia(e *PDFEnsamblador, dst, w pdfDict, campo CampoFormulario, valor, da string) {
	if campo.Tipo == CampoCasilla || campo.Tipo == CampoOpcion {
		// Las casillas ya traen dibujado su estado marcado: basta con decir cuál. Redibujarlas
		// perdería la marca que eligió el diseñador.
		dst["AS"] = pdfName("Off")
		if campo.marca(valor) {
			dst["AS"] = pdfName(cmp.Or(campo.EstadoActivado, "Yes"))
		}
		return
	}
	if campo.Tipo == CampoTexto {
		valor = norm.NFC.String(valor) // una «é» de dos piezas no está en casi ninguna letra
	}
	vista := l.widgetResuelto(w)
	letra := l.letraParaRellenar(da, campo, valor)
	obj, ok := aparienciaDeCampoConLetra(vista, campo, valor, da, marcoDeMK(vista), letra)
	if !ok {
		return
	}
	dict, _ := obj.valor.(pdfDict)
	if rec, _ := dict["Resources"].(pdfDict); rec["Font"] != nil && (letra == nil || !e.letraDeCampo(letra, rec)) {
		// Ni la letra del impreso ni la nuestra saben escribirlo —chino, árabe—: lo dibuja
		// quien lo abra, que tiene las del sistema. Escribirlo daba un cuadro por letra. La
		// apariencia se queda con el recuadro: sin ninguna, pyHanko no lo admite después
		// de una firma.
		campo.Opciones = nil
		obj, _ = aparienciaDeCampoConLetra(vista, campo, "", da, marcoDeMK(vista), nil)
		e.sinLetra = true
	}
	numAP := e.reservar()
	e.cuerpos[numAP-1] = obj
	dst["AP"] = pdfDict{"N": pdfRef{Num: numAP}}
}

// widgetResuelto es lo que hace falta de un widget para dibujarlo —su sitio y su recuadro—,
// sin referencias: /MK y /BS pueden ir en su propio objeto, y sin seguirlas el recuadro se
// borraba al rellenar y el texto de un campo girado salía tumbado.
func (l *lienzo) widgetResuelto(w pdfDict) pdfDict {
	vista := pdfDict{"Rect": w["Rect"]}
	if w["Rect"] == nil {
		delete(vista, "Rect")
	}
	if mk := l.d.mkDeWidget(w); mk != nil {
		vista["MK"] = mk
	}
	if pmd := l.d.pmdDe(w); pmd != nil {
		vista["PMD"] = pmd
	}
	if bs, ok := l.d.resolver(w["BS"]).(pdfDict); ok {
		bs = copiaLlana(bs)
		for k, v := range bs {
			bs[k] = l.d.resolver(v)
		}
		vista["BS"] = bs
	}
	return vista
}

// letraDeCampo pone en los recursos de una apariencia la letra con la que se escribió.
func (e *PDFEnsamblador) letraDeCampo(letra *letraAnot, recursos pdfDict) bool {
	var ref pdfObj
	if letra.doc != nil {
		ref = letra.doc.recurso
		if e.origenAnexo == nil {
			ref = e.copiarValor(letra.doc.de, ref)
		}
	} else {
		num, err := letra.sub.Escribir(escritorDeFuente{e})
		if err != nil {
			return false
		}
		ref = pdfRef{Num: num}
	}
	recursos["Font"] = pdfDict{"SytueCampoF": ref}
	return true
}

// aparienciaDeCampo dibuja el valor dentro del widget. Solo tiene sentido si el
// objeto ES un widget: un campo puro sin /Rect no se pinta. Devuelve false
// cuando no hay nada que dibujar (una casilla se resuelve con /AS).
//
// `marco` pinta además el recuadro del campo, y lo dice el propio widget: es lo
// que hay en su /MK. Quien CREA un campo lo escribe (sin recuadro, uno vacío es
// invisible y nadie sabe dónde pinchar) y quien lo RELLENA lo respeta, porque
// esta función sustituye el /AP entero: el dibujo anterior —recuadro incluido—
// se pierde, y sin releer /MK el campo se quedaba sin borde en cuanto alguien
// escribía en él. Un widget ajeno que no declara /MK sigue sin recuadro, que es
// la elección de su diseñador.
func aparienciaDeCampo(dst pdfDict, campo CampoFormulario, valor, da string, marco *marcoCampo) (objetoSalida, bool) {
	return aparienciaDeCampoConLetra(dst, campo, valor, da, marco, nil)
}

func aparienciaDeCampoConLetra(dst pdfDict, campo CampoFormulario, valor, da string, marco *marcoCampo, letra *letraAnot) (objetoSalida, bool) {
	if _, tieneRect := dst["Rect"]; !tieneRect || campo.Rect[2]-campo.Rect[0] <= 1 || campo.Rect[3]-campo.Rect[1] <= 1 {
		return objetoSalida{}, false
	}
	dib, matriz := nuevoDibujoDeCampo(dst, campo, da, letra)
	ancho, alto := dib.ancho, dib.alto
	_, color := interpretarDA(da)
	texto := valor
	if campo.Contrasena {
		texto = strings.Repeat("•", len([]rune(valor)))
	}
	if texto == listaSinEleccion {
		texto = ""
	}
	if campo.Tipo == CampoDesplegable {
		// Se dibuja lo que se VE, aunque el valor llegara como exportado (XFDF).
		if e := campo.elegidas(texto); len(e) > 0 {
			texto = e[0]
		}
	}
	if campo.Tipo == CampoLista && !campo.visor {
		dib.campo.primeraVisible = dib.asomarElegida(texto)
	}

	var b strings.Builder
	dibujarMarcoCampo(&b, marco, ancho, alto)
	dib.separarCasillas(&b, marco)
	if pmd, _ := dst["PMD"].(pdfDict); campo.Tipo == CampoTexto {
		if q, ok := codigoDePMD(pmd); ok {
			q.dibujar(&b, texto, ancho, alto)
			texto = ""
		}
	}
	// /Tx BMC … EMC marca el bloque como «texto variable de un campo»: es lo que
	// permite a un lector volver a generarlo si el usuario lo edita.
	b.WriteString("/Tx BMC\nq\n")
	fmt.Fprintf(&b, "1 1 %s %s re W n\n", numPDF(ancho-2), numPDF(alto-2))
	hayTexto := texto != "" || (campo.Tipo == CampoLista && len(campo.Opciones) > 0)
	if hayTexto {
		dib.escribir(&b, texto, color)
	}
	b.WriteString("Q\nEMC\n")
	dib.botonDesplegable(&b)

	recursos := pdfDict{
		"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto(), "DefaultGray": calGrayDefecto()},
	}
	if hayTexto {
		recursos["Font"] = pdfDict{"SytueCampoF": letra.fuente()}
	}
	forma := pdfDict{
		"Type":      pdfName("XObject"),
		"Subtype":   pdfName("Form"),
		"FormType":  int64(1),
		"BBox":      pdfArray{0.0, 0.0, ancho, alto},
		"Resources": recursos,
	}
	if matriz != nil {
		forma["Matrix"] = matriz
	}
	return objetoSalida{valor: forma, flujo: []byte(b.String()), esFlujo: true}, true
}

func dibujarMarcoCampo(b *strings.Builder, marco *marcoCampo, ancho, alto float64) {
	if marco == nil {
		return
	}
	b.WriteString("q\n")
	if marco.fondo != "" {
		fmt.Fprintf(b, "%s rg 0 0 %s %s re f\n", marco.fondo, numPDF(ancho), numPDF(alto))
	}
	g := marco.grosor
	if g > 0 && (marco.estilo == "B" || marco.estilo == "I") && ancho > 4*g && alto > 4*g {
		// El bisel va por dentro del borde y es de su mismo grosor, también
		// sin /BC: dos marcos en L, uno arriba a la izquierda y otro abajo a la
		// derecha. Biselado (/B) es blanco y el fondo a la mitad; hundido (/I),
		// gris al 50 % y al 75 %. Así lo pintan Acrobat y PDFium.
		claro, oscuro := "1 1 1", marco.sombraBisel
		if marco.estilo == "I" {
			claro, oscuro = "0.5 0.5 0.5", "0.75 0.75 0.75"
		}
		x0, y0, x1, y1 := g, g, ancho-g, alto-g
		fmt.Fprintf(b, "%s rg %s %s m %s %s l %s %s l %s %s l %s %s l %s %s l f\n", claro,
			numPDF(x0), numPDF(y0), numPDF(x0), numPDF(y1), numPDF(x1), numPDF(y1),
			numPDF(x1-g), numPDF(y1-g), numPDF(x0+g), numPDF(y1-g), numPDF(x0+g), numPDF(y0+g))
		fmt.Fprintf(b, "%s rg %s %s m %s %s l %s %s l %s %s l %s %s l %s %s l f\n", oscuro,
			numPDF(x1), numPDF(y1), numPDF(x1), numPDF(y0), numPDF(x0), numPDF(y0),
			numPDF(x0+g), numPDF(y0+g), numPDF(x1-g), numPDF(y0+g), numPDF(x1-g), numPDF(y1-g))
	}
	if marco.borde != "" && g > 0 {
		// El trazo se centra en el camino, así que el recuadro se mete media
		// anchura hacia dentro: si no, la mitad de fuera cae fuera del /BBox y
		// el borde sale a la mitad de grueso.
		fmt.Fprintf(b, "%s RG %s w ", marco.borde, numPDF(g))
		if marco.estilo == "U" {
			// Subrayado: solo el lado de abajo.
			fmt.Fprintf(b, "0 %s m %s %s l S\n", numPDF(g/2), numPDF(ancho), numPDF(g/2))
		} else {
			x0, y0, x1, y1 := numPDF(g/2), numPDF(g/2), numPDF(ancho-g/2), numPDF(alto-g/2)
			if len(marco.guiones) == 0 {
				fmt.Fprintf(b, "%s %s %s %s re S\n", x0, y0, numPDF(ancho-g), numPDF(alto-g))
			} else {
				// Los trazos empiezan abajo a la izquierda y suben, en el sentido
				// de las agujas del reloj, como en PDFium: con `re` irían al
				// revés y caerían en otro sitio.
				fmt.Fprintf(b, "%s%s %s m %s %s l %s %s l %s %s l h S\n", marco.trazos(), x0, y0, x0, y1, x1, y1, x1, y0)
			}
		}
	}
	b.WriteString("Q\n")
}

// marcoCampo son los operandos ya listos del recuadro de un widget: el color de
// fondo y el del borde tal y como se escriben en un flujo («0.98 0.98 0.98»), y
// el grosor del trazo. Se guardan como texto porque el espacio de color lo
// decide el NÚMERO de componentes del /MK y aquí ya está resuelto.
type marcoCampo struct {
	fondo  string
	borde  string
	grosor float64
	// estilo es el /S de /BS (§12.5.4): S liso, D a trazos (con `guiones`),
	// B biselado, I hundido y U subrayado.
	estilo  pdfName
	guiones []float64
	// sombraBisel es el color de abajo a la derecha del biselado: el fondo a
	// la mitad, o gris si no hay fondo.
	sombraBisel string
}

// trazos es el operador `d` del borde de guiones, o nada si es continuo.
func (m *marcoCampo) trazos() string {
	if len(m.guiones) == 0 {
		return ""
	}
	partes := make([]string, len(m.guiones))
	for i, g := range m.guiones {
		partes[i] = numPDF(g)
	}
	return "[" + strings.Join(partes, " ") + "] 0 d "
}

// marcoDeMK lee el recuadro que el widget declara en /MK (§12.5.6.19: /BG el
// fondo, /BC el borde) y el grosor de su /BS (§12.5.4, /W, 1 por defecto).
//
// Es lo que un lector usa para redibujar el campo, así que es también lo que
// tiene que respetar quien regenera su apariencia. Devuelve nil cuando el widget
// no declara ninguno de los dos: un array VACÍO es «sin color» en el estándar, y
// no lo mismo que no traer la clave.
func marcoDeMK(dst pdfDict) *marcoCampo {
	mk, _ := dst["MK"].(pdfDict)
	if mk == nil {
		return nil
	}
	m := marcoCampo{
		fondo:       colorDeMK(mk["BG"]),
		borde:       colorDeMK(mk["BC"]),
		grosor:      1,
		estilo:      "S",
		sombraBisel: "0.5 0.5 0.5",
	}
	if s := colorDeMKCambiado(mk["BG"], func(v float64) float64 { return v / 2 }); s != "" {
		m.sombraBisel = s
	}
	if bs, ok := dst["BS"].(pdfDict); ok {
		if w, hay := bs["W"]; hay {
			m.grosor = comoReal(w)
		}
		if s, ok := bs["S"].(pdfName); ok {
			m.estilo = s
		}
		if m.estilo == "D" {
			m.guiones = []float64{3}
			if d, ok := bs["D"].(pdfArray); ok {
				m.guiones = m.guiones[:0]
				for _, v := range d {
					m.guiones = append(m.guiones, comoReal(v))
				}
			}
			m.guiones = guionesDibujables(m.guiones)
		}
	}
	if m.fondo == "" && m.borde == "" {
		return nil
	}
	return &m
}

// colorDeMK convierte un array de color de /MK en los operandos de un `rg`/`RG`.
// El espacio lo da la longitud (§12.5.6.19): 1 gris, 3 RGB, 4 CMYK. Todo se
// devuelve en RGB porque el flujo que se escribe solo usa `rg` y `RG`.
func colorDeMK(o pdfObj) string {
	c, ok := rgbDeMK(o)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s %s %s", numPDF(c[0]), numPDF(c[1]), numPDF(c[2]))
}

// colorDeMKCambiado es colorDeMK con cada componente pasado antes por f, en el
// espacio del /MK: así oscurece PDFium la sombra de un bisel, también en CMYK,
// donde la mitad de cada tinta es un color más claro y no más oscuro.
func colorDeMKCambiado(o pdfObj, f func(float64) float64) string {
	arr, ok := o.(pdfArray)
	if !ok {
		return ""
	}
	cambiado := make(pdfArray, len(arr))
	for i, v := range arr {
		cambiado[i] = f(comoReal(v))
	}
	return colorDeMK(cambiado)
}

// rgbDeMK es colorDeMK en números: falso si no hay color.
func rgbDeMK(o pdfObj) ([3]float64, bool) {
	arr, ok := o.(pdfArray)
	if !ok {
		return [3]float64{}, false
	}
	v := make([]float64, len(arr))
	for i := range arr {
		v[i] = comoReal(arr[i])
	}
	switch len(v) {
	case 1:
		return [3]float64{v[0], v[0], v[0]}, true
	case 3:
		return [3]float64{v[0], v[1], v[2]}, true
	case 4:
		// CMYK → RGB con la misma conversión que el pintado: un borde de campo
		// en magenta de imprenta no puede salir de otro color que el texto.
		r, g, bl := rgbDeCMYK(v[0], v[1], v[2], v[3])
		return [3]float64{r, g, bl}, true
	default:
		return [3]float64{}, false // 0 componentes es «sin color», y cualquier otra cosa no es un color
	}
}

func fuenteDeCampo() pdfDict {
	return pdfDict{
		"Type":     pdfName("Font"),
		"Subtype":  pdfName("Type1"),
		"BaseFont": pdfName("Helvetica"),
		"Encoding": pdfName("WinAnsiEncoding"),
	}
}

// interpretarDA saca el tamaño de fuente y el color de la cadena /DA, que es un
// trocito de flujo de contenido («/Helv 0 Tf 0 g»).
func interpretarDA(da string) (float64, [3]float64) {
	tam := 0.0
	color := [3]float64{0, 0, 0}
	campos := strings.Fields(da)
	for i, c := range campos {
		switch c {
		case "Tf":
			if i >= 1 {
				// Un valor ilegible deja los componentes a cero, que es negro: el color por
				// defecto de un campo y la degradación que ya se quería.
				_, _ = fmt.Sscanf(campos[i-1], "%f", &tam)
			}
		case "g":
			if i >= 1 {
				var v float64
				// Un valor ilegible deja los componentes a cero, que es negro: el color por
				// defecto de un campo y la degradación que ya se quería.
				_, _ = fmt.Sscanf(campos[i-1], "%f", &v)
				color = [3]float64{v, v, v}
			}
		case "rg":
			if i >= 3 {
				for j := range 3 {
					// Un valor ilegible deja los componentes a cero, que es negro: el color por
					// defecto de un campo y la degradación que ya se quería.
					_, _ = fmt.Sscanf(campos[i-3+j], "%f", &color[j])
				}
			}
		case "k":
			if i >= 4 {
				var v [4]float64
				for j := range v {
					_, _ = fmt.Sscanf(campos[i-4+j], "%f", &v[j])
				}
				color[0], color[1], color[2] = rgbDeCMYK(v[0], v[1], v[2], v[3])
			}
		}
	}
	return tam, color
}

// marca dice si el valor enciende una casilla o un radio: si es el nombre de
// uno de sus estados marcados, aunque se lea como un no —«0» en un grupo de
// radio de «0», «1» y «2», o «No» en una casilla de «No acepto»—, y si no, si
// es un sí. Antes se miraba solo lo segundo, y elegir la opción «0» apagaba el
// grupo entero; y lo mismo al importar unos datos XFDF o restablecer un
// formulario, que dan el nombre del estado. «Off» es siempre apagado (§12.7.4.2.3).
func (c CampoFormulario) marca(valor string) bool {
	if valor == "" || valor == "Off" {
		return false
	}
	if valor == c.EstadoActivado || slices.Contains(c.Opciones, valor) || slices.Contains(c.optCrudo, valor) ||
		slices.ContainsFunc(c.Sitios, func(s SitioDeCampo) bool { return s.Valor == valor }) {
		return true
	}
	return esAfirmativo(valor)
}

func esAfirmativo(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "0", "no", "off", "false", "n":
		return false
	}
	return true
}

// --- Aplanado ----------------------------------------------------------------

// errAplanarSinLetra es aplanar un texto que ninguna letra a mano sabe escribir, y que hasta
// ahí dibujaba el lector.
var errAplanarSinLetra = &OperationFailure{
	Status:  422,
	Code:    "pdf_flatten_letters",
	Message: "A field or comment has text that no available font can draw, so it cannot be flattened.",
}

// AplanarFormularioPDF convierte los campos en contenido fijo de la página: el
// documento sigue viéndose igual y ya no se puede editar.
//
// Es lo que hay que hacer antes de enviar un formulario relleno: sin aplanar,
// quien lo recibe puede cambiar cualquier dato y no queda rastro.
func AplanarFormularioPDF(doc *PDFDoc) ([]byte, error) {
	e := NuevoEnsambladorPDF()
	for i := 0; i < doc.NumPaginas(); i++ {
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		anots, _ := doc.resolver(p.dict["Annots"]).(pdfArray)

		// Se separan los widgets del resto: los widgets se funden con la página y
		// las demás anotaciones —los comentarios— se quedan como estaban.
		quedan := pdfArray{}
		var aFundir []pdfDict
		for _, a := range anots {
			ad, ok := doc.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			if sub, _ := doc.resolver(ad["Subtype"]).(pdfName); sub != "Widget" {
				quedan = append(quedan, a)
				continue
			}
			aFundir = append(aFundir, ad)
		}
		if err := e.anadirPagina(doc, i, 0, opcionesPagina{annots: quedan}); err != nil {
			return nil, err
		}
		if len(aFundir) > 0 {
			if err := e.fundirWidgets(doc, aFundir); err != nil {
				return nil, err
			}
		}
	}
	// El /AcroForm NO se conserva a propósito: aplanar es dejar de ser formulario.
	e.extrasCatalogo = pdfDict{"AcroForm": pdfNull{}}
	return e.Bytes()
}

// fundirWidgets añade las apariencias de los widgets al contenido de la última
// página, colocándolas en su /Rect.
//
// Falla si hay que dibujar un texto que ninguna letra nuestra tiene —un campo en chino o
// en árabe que dibujaba el lector—: aplanado quedaría en cuadros, y ya sin el valor debajo.
func (e *PDFEnsamblador) fundirWidgets(doc *PDFDoc, widgets []pdfDict) error {
	pp := e.ultimaPendiente()
	if pp == nil {
		return nil
	}
	l := &lienzo{d: doc, fuentes: map[string]*fuentePDF{}, incrustadas: map[*pdfStream]*letraAnot{}}
	var contenido strings.Builder
	xobjects := pdfDict{}
	// La página sale con el mismo /Rotate, y lo fundido tiene que verse igual
	// que la anotación: también derecha si llevaba NoRotate.
	r, _ := comoEntero(pp.dict["Rotate"])
	rotacion := int(r)

	// Lo mismo que se pinta: el campo redibujado si el formulario lleva
	// /NeedAppearances o no trae /AP, y el marcado o el /FreeText que el lector
	// dibuja con su diccionario. Aplanar no debe cambiar lo que se estaba viendo.
	redibujar := doc.necesitaApariencias()
	for i, w := range widgets {
		if l.anotacionOculta(w) {
			continue
		}
		ap, rect, letra, ok := e.aparienciaParaFundir(l, w, redibujar)
		if l.sinLetra && !e.aplanarLoQueSePueda {
			return errAplanarSinLetra
		}
		if l.sinLetra {
			l.sinLetra = false
			continue
		}
		if !ok || ap == nil {
			continue
		}
		numXO := e.copiarApariencia(doc, ap, letra)
		if numXO == 0 {
			continue // apariencia en línea: sin número no se puede referenciar
		}
		nombre := e.recursoLibre(pp, pdfName(fmt.Sprintf("SytueApl%d_", i)))
		xobjects[nombre] = pdfRef{Num: numXO}

		// La apariencia se dibuja en su /BBox; hay que llevarla a /Rect, que es lo
		// mismo que hace el visor al pintarla. Sin esta escala, un campo sale del
		// tamaño de su plantilla y no del que ocupa en la página.
		//
		// Con seis decimales: la escala multiplica las coordenadas de la /BBox, que
		// pueden andar por los cientos, y con tres un sello girado de iText se
		// corría casi dos décimas de punto. Y recortada a rect, que es donde la
		// recorta su /BBox al pintarla como anotación: con la escala redondeada
		// hacia arriba una millonésima, el borde de un campo que acaba justo en 190
		// caía en 190,00001 y ganaba una columna de píxeles.
		ajuste, encaja := encajeDeApariencia(l, ap, rect)
		contenido.WriteString("q ")
		if giro := l.giroSinRotar(w, rect, rotacion); giro != identidad {
			contenido.WriteString(matrizCM(giro) + " ")
		}
		if encaja {
			fmt.Fprintf(&contenido, "%s %s %s %s re W n ", numPDFDecimales(rect[0], 6), numPDFDecimales(rect[1], 6),
				numPDFDecimales(rect[2]-rect[0], 6), numPDFDecimales(rect[3]-rect[1], 6))
		}
		fmt.Fprintf(&contenido, "%s /%s Do Q\n", matrizCM(ajuste), escaparNombrePDF(string(nombre)))
	}
	if contenido.Len() == 0 {
		return nil
	}

	numFlujo := e.reservar()
	e.cuerpos[numFlujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte(contenido.String()), esFlujo: true}
	e.anadirAlContenido(pp, pdfRef{Num: numFlujo}, false)
	pp.dict["Resources"] = e.recursosCon(pp, map[pdfName]pdfDict{"XObject": xobjects})
	e.reserializarPendiente(pp)
	return nil
}

// copiarApariencia copia una apariencia como formulario, con la letra que se le diga si no es
// cero, y devuelve su número; 0 si va en línea dentro de su documento.
func (e *PDFEnsamblador) copiarApariencia(doc *PDFDoc, ap *pdfStream, letra int) int {
	var num int
	switch {
	case ap.Num == 0 && ap.sinCifrar:
		// Dibujada aquí: va entera, con lo que nombre del documento copiado.
		num = e.reservar()
		e.cuerpos[num-1] = objetoSalida{valor: e.copiarValor(doc, ap.Dict), flujo: ap.Raw, esFlujo: true}
	case ap.Num == 0:
		return 0
	default:
		num = e.copiarObjeto(doc, ap.Num)
	}
	// Como apariencia, un flujo sin /Subtype se lee como formulario (así
	// vienen algunas firmas); llamado con Do desde la página, no: PDFium y
	// Poppler lo ignoran, y la firma desaparecía al aplanar.
	if d, ok := e.cuerpos[num-1].valor.(pdfDict); ok && e.cuerpos[num-1].esFlujo {
		if _, hay := d["Subtype"]; !hay {
			d["Type"], d["Subtype"] = pdfName("XObject"), pdfName("Form")
		}
		if letra != 0 {
			fijarLetra(d, letra)
		}
	}
	return num
}

// aparienciaParaFundir es la apariencia que se ve de w y, si se dibujó con la
// Liberation incrustada (letraParaRedibujar), el número de su subconjunto, que
// solo se puede escribir ya dibujado. Si no se puede, la misma apariencia sin
// incrustar.
func (e *PDFEnsamblador) aparienciaParaFundir(l *lienzo, w pdfDict, redibujar bool) (*pdfStream, [4]float64, int, bool) {
	ap, rect, ok := l.aparienciaVisible(w, redibujar, false)
	if suya := l.aparienciaNormal(w); l.sinLetra && redibujar && suya != nil && l.llevaTexto(suya) {
		// Con /NeedAppearances se redibuja, pero la suya tiene las letras que aquí faltan.
		l.sinLetra = false
		ap, rect, ok = l.aparienciaVisible(w, false, false)
	}
	if varias := l.incrustadasVarias[ap]; len(varias) > 0 {
		rec, _ := ap.Dict["Resources"].(pdfDict)
		if rec == nil {
			rec = pdfDict{}
			ap.Dict["Resources"] = rec
		}
		if e.escribirLetrasRicas(varias, rec) {
			return ap, rect, 0, true
		}
		l.aplanarSinIncrustar = true
		defer func() { l.aplanarSinIncrustar = false }()
		ap, rect, ok = l.aparienciaVisible(w, redibujar, false)
		return ap, rect, 0, ok
	}
	letra := l.incrustadas[ap]
	if !ok || letra == nil || letra.sub.Vacio() {
		return ap, rect, 0, ok
	}
	if num, err := letra.sub.Escribir(escritorDeFuente{e}); err == nil {
		return ap, rect, num, true
	}
	l.aplanarSinIncrustar = true
	defer func() { l.aplanarSinIncrustar = false }()
	ap, rect, ok = l.aparienciaVisible(w, redibujar, false)
	return ap, rect, 0, ok
}

// llevaTexto dice si una apariencia escribe algo, ella o lo que llame con Do: la que solo
// tiene el recuadro es la de un texto que no se supo escribir (aplicarApariencia).
func (l *lienzo) llevaTexto(ap *pdfStream) bool {
	datos, err := l.d.datosDeFlujo(ap)
	return err == nil && (bytes.Contains(datos, []byte("Tj")) || bytes.Contains(datos, []byte("TJ")) || bytes.Contains(datos, []byte("Do")))
}

// fijarLetra hace del subconjunto num la letra de una apariencia dibujada al
// aplanar, que no lleva otra.
func fijarLetra(d pdfDict, num int) {
	rec, _ := d["Resources"].(pdfDict)
	fuentes, _ := rec["Font"].(pdfDict)
	for k := range fuentes {
		fuentes[k] = pdfRef{Num: num}
	}
}

// matrizDeApariencia calcula la transformación que encaja la /BBox de una
// apariencia en el /Rect de su anotación (§12.5.5): se transforma la /BBox por
// la /Matrix y el rectángulo que la envuelve se estira hasta /Rect. La /Matrix
// entra en el cálculo pero no en el resultado, porque la aplica el propio
// formulario al pintarse (`Do`); devolverla también la aplicaba dos veces, y
// un campo girado salía desplazado al aplanar.
func matrizDeApariencia(l *lienzo, ap *pdfStream, rect [4]float64) matriz {
	m, _ := encajeDeApariencia(l, ap, rect)
	return m
}

// encajeDeApariencia es matrizDeApariencia y si la /BBox queda encajada en rect
// en los dos ejes: sin /BBox, o con una que no mide nada en uno, la apariencia
// no se estira ni se recorta.
func encajeDeApariencia(l *lienzo, ap *pdfStream, rect [4]float64) (matriz, bool) {
	m := identidad
	if arr, ok := l.d.resolver(ap.Dict["Matrix"]).(pdfArray); ok && len(arr) >= 6 {
		for i := range 6 {
			m[i] = comoReal(l.d.resolver(arr[i]))
		}
	}
	bbox, tiene := l.rectangulo(ap.Dict["BBox"])
	if !tiene {
		return identidad, false
	}
	// Las cuatro esquinas transformadas: con rotación, el envolvente no es la
	// caja transformada esquina a esquina.
	var xs, ys []float64
	for _, pt := range [4][2]float64{{bbox[0], bbox[1]}, {bbox[2], bbox[1]}, {bbox[2], bbox[3]}, {bbox[0], bbox[3]}} {
		xs = append(xs, m[0]*pt[0]+m[2]*pt[1]+m[4])
		ys = append(ys, m[1]*pt[0]+m[3]*pt[1]+m[5])
	}
	minX, maxX, minY, maxY := minimo(xs), maximo(xs), minimo(ys), maximo(ys)
	sx, sy := 1.0, 1.0
	anchoX, anchoY := maxX-minX > 1e-9, maxY-minY > 1e-9
	if anchoX {
		sx = (rect[2] - rect[0]) / (maxX - minX)
	}
	if anchoY {
		sy = (rect[3] - rect[1]) / (maxY - minY)
	}
	return matriz{sx, 0, 0, sy, rect[0] - minX*sx, rect[1] - minY*sy}, anchoX && anchoY
}

// matrizCM es la matriz como operandos de `cm`, con seis decimales.
func matrizCM(m matriz) string {
	n := func(v float64) string { return numPDFDecimales(v, 6) }
	return n(m[0]) + " " + n(m[1]) + " " + n(m[2]) + " " + n(m[3]) + " " + n(m[4]) + " " + n(m[5]) + " cm"
}

// --- Firma dibujada ----------------------------------------------------------

// Firma es una rúbrica puesta sobre el documento: el trazo de un dedo o un
// lápiz, o una imagen escaneada.
type Firma struct {
	Pagina int        `json:"pagina"`
	Rect   [4]float64 `json:"rect"`
	// Trazos es la rúbrica dibujada en su recuadro, en coordenadas de la página
	// y como si no estuviera girada: se pone derecha como se ve (pdfgiro.go).
	Trazos [][][2]float64 `json:"trazos,omitempty"`
	// ImagenPNG es una firma escaneada. Manda sobre los trazos si van las dos.
	ImagenPNG []byte     `json:"-"`
	Color     [3]float64 `json:"color"`
	Grosor    float64    `json:"grosor"`
	// Pie es la línea de texto bajo la rúbrica: quién firma y cuándo.
	Pie string `json:"pie,omitempty"`
	// TodasLasPaginas repite la rúbrica en las de Paginas, en el mismo sitio. Es lo
	// que se pide en un contrato de varias hojas, donde firmar solo la última
	// deja las demás sin marcar y cualquiera puede cambiarlas de sitio.
	TodasLasPaginas bool `json:"todas_las_paginas,omitempty"`
	// Paginas son «1-3,7», «:pares»… Vacío, todas.
	Paginas string `json:"paginas,omitempty"`
}

// FirmarDibujadoPDF pone una rúbrica sobre el documento y lo aplana, para que no
// se pueda mover ni quitar sin dejar rastro.
//
// AVISO QUE LA INTERFAZ TIENE QUE DAR: esto es una firma MANUSCRITA digitalizada,
// no una firma electrónica cualificada. Vale para el «conforme» de un albarán y
// no para lo que exija eIDAS avanzada; para eso está FirmarConCertificadoPDF.
func FirmarDibujadoPDF(doc *PDFDoc, f Firma) ([]byte, error) {
	if f.Pagina < 0 || f.Pagina >= doc.NumPaginas() {
		return nil, fmt.Errorf("pdf: la página %d no existe", f.Pagina+1)
	}
	if len(f.Trazos) == 0 && len(f.ImagenPNG) == 0 {
		return nil, fmt.Errorf("pdf: la firma no lleva ni trazo ni imagen")
	}
	// La rúbrica se aplana, y aplanar reescribe el documento: las firmas que ya
	// tuviera se perderían. Se pregunta antes, como en cualquier cambio que no
	// se puede anexar.
	if doc.conservaFirmas() {
		return nil, fmt.Errorf("%w: la firma dibujada se funde con la página y reescribirla borraría las firmas que ya tiene",
			ErrInvalidaFirmas)
	}
	if f.Grosor <= 0 {
		f.Grosor = 1.6
	}
	if f.Color == [3]float64{} {
		f.Color = [3]float64{0.06, 0.09, 0.16} // tinta, no negro puro
	}
	if len(f.ImagenPNG) > 0 {
		// La imagen no tiene geometría de la que sacar una caja, como el trazo:
		// sin caja no hay dónde ponerla.
		if f.Rect[2]-f.Rect[0] < 1 || f.Rect[3]-f.Rect[1] < 1 {
			return nil, fmt.Errorf("pdf: la firma escaneada necesita la caja donde va")
		}
		// Se prueba antes de nada: una imagen que no se lee no puede acabar en
		// un documento «firmado» sin la firma.
		if _, _, _, err := NuevoEnsambladorPDF().escribirImagen(f.ImagenPNG, "la firma"); err != nil {
			return nil, err
		}
	}

	// En qué páginas cae la rúbrica: la misma, en el mismo sitio de cada hoja (sitioDeFirma).
	paginas := []int{f.Pagina}
	if f.TodasLasPaginas {
		var err error
		if paginas, err = doc.paginasDeFirma(f.Paginas); err != nil {
			return nil, err
		}
	}
	anots := make([]Anotacion, 0, len(paginas)*2)
	for _, pg := range paginas {
		p := doc.paginas[pg]
		rect := sitioDeFirma(doc.paginas[f.Pagina], p, f.Rect)
		rubrica := Anotacion{
			Pagina: pg,
			Tipo:   AnotTinta,
			Rect:   rect,
			Trazos: f.trazosEn(rect, p.Rotacion),
			Color:  f.Color,
			Grosor: f.Grosor,
		}
		if len(f.ImagenPNG) > 0 {
			rubrica = Anotacion{Pagina: pg, Tipo: AnotSello, Rect: rect, Color: f.Color, Imagen: f.ImagenPNG}
		}
		anots = append(anots, rubrica)
		if f.Pie != "" {
			anots = append(anots, Anotacion{
				Pagina: pg,
				Tipo:   AnotTextoLibre,
				Rect:   rectDelPie(rect, p.Rotacion),
				Texto:  f.Pie,
				Color:  [3]float64{0.35, 0.37, 0.4},
				Tamano: 8,
			})
		}
	}
	conFirma, err := AnadirAnotacionesPDF(doc, anots)
	if err != nil {
		return nil, err
	}
	// Se aplana: una firma que se puede arrastrar a otro sitio no es una firma.
	d2, err := doc.releer(conFirma)
	if err != nil {
		return nil, err
	}
	return AplanarAnotacionesPDF(d2)
}

// trazosEn son los trazos puestos en `rect`, derechos como se ven.
func (f Firma) trazosEn(rect [4]float64, giro int) [][][2]float64 {
	w, h := f.Rect[2]-f.Rect[0], f.Rect[3]-f.Rect[1]
	if (giro == 0 && rect == f.Rect) || w <= 0 || h <= 0 {
		return f.Trazos
	}
	m := (matriz{1 / w, 0, 0, 1 / h, -f.Rect[0] / w, -f.Rect[1] / h}).
		por(matriz{rect[2] - rect[0], 0, 0, rect[3] - rect[1], 0, 0}).
		por(enRecuadroDerecho(rect, giro))
	out := make([][][2]float64, len(f.Trazos))
	for i, tr := range f.Trazos {
		out[i] = make([][2]float64, len(tr))
		for j, p := range tr {
			out[i][j][0], out[i][j][1] = puntoEn(m, p[0], p[1])
		}
	}
	return out
}

// rectDelPie es la línea de 16 puntos que se ve debajo de la firma.
func rectDelPie(rect [4]float64, giro int) [4]float64 {
	switch giro {
	case 90:
		return [4]float64{rect[2], rect[1], rect[2] + 16, rect[3]}
	case 180:
		return [4]float64{rect[0], rect[3], rect[2], rect[3] + 16}
	case 270:
		return [4]float64{rect[0] - 16, rect[1], rect[0], rect[3]}
	}
	return [4]float64{rect[0], rect[1] - 16, rect[2], rect[1]}
}

// AplanarAnotacionesPDF funde TODAS las anotaciones en el contenido de la
// página. Después ya no se pueden mover ni borrar.
func AplanarAnotacionesPDF(doc *PDFDoc) ([]byte, error) {
	return NuevoEnsambladorPDF().aplanarAnotaciones(doc)
}

func (e *PDFEnsamblador) aplanarAnotaciones(doc *PDFDoc) ([]byte, error) {
	for i := 0; i < doc.NumPaginas(); i++ {
		p, err := doc.Pagina(i)
		if err != nil {
			return nil, err
		}
		anots, _ := doc.resolver(p.dict["Annots"]).(pdfArray)
		quedan := pdfArray{}
		var aFundir []pdfDict
		for _, a := range anots {
			ad, ok := doc.resolver(a).(pdfDict)
			if !ok {
				continue
			}
			sub, _ := doc.resolver(ad["Subtype"]).(pdfName)
			if sub == "Link" || sub == "Popup" {
				quedan = append(quedan, a)
				continue
			}
			if e.ver.sale(sub) {
				aFundir = append(aFundir, ad)
			}
		}
		if err := e.anadirPagina(doc, i, 0, opcionesPagina{annots: quedan}); err != nil {
			return nil, err
		}
		if len(aFundir) > 0 {
			if err := e.fundirWidgets(doc, aFundir); err != nil {
				return nil, err
			}
		}
	}
	// Los widgets se han fundido con la página: un /AcroForm que los nombrara
	// sería un formulario de campos sin dónde escribir.
	e.extrasCatalogo = pdfDict{"AcroForm": pdfNull{}}
	return e.Bytes()
}
