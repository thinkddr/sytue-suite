// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
)

// Quitar acciones de un documento. Se escribe entero otra vez: anexado, el guion seguiría en el
// fichero y cualquiera podría recuperarlo.

// ErrAccionesCambiadas: alguna de las que se pide quitar ya no está donde estaba.
var ErrAccionesCambiadas = &OperationFailure{
	Status: 409, Code: "pdf_actions_changed",
	Message: "The document has changed since its actions were listed. Look at the list again.",
}

var errSinAcciones = &OperationFailure{
	Status: 422, Code: "pdf_actions_none",
	Message: "This document has none of those actions.",
}

// CambioDeAcciones dice cuáles se quitan: esas, y todas las de esos tipos.
type CambioDeAcciones struct {
	IDs []string `json:"ids"`
	// Tipos son los de AccionDelDocumento.Tipo; «*» son todas. Los saltos dentro del documento
	// no se quitan así: solo por su ID.
	Tipos []string `json:"tipos"`
}

// quitadorDeAcciones junta lo que cambia de cada diccionario.
type quitadorDeAcciones struct {
	d *PDFDoc
	e *PDFEnsamblador
	// quedan son, de cada sitio, las acciones de su cadena que no se quitan.
	sitios []sitioCambiado
	donde  map[string]int
	// nuevos son los diccionarios que cambian, por el que había.
	nuevos map[uintptr]pdfDict
	// calculos son los campos que se quedan sin su cálculo: salen del orden (/CO).
	calculos map[uintptr]bool
}

type sitioCambiado struct {
	sitioDeAccion
	quedan []pdfDict
	cambia bool
}

// QuitarAccionesPDF da el documento sin esas acciones. Lo que lanzaba una detrás se sigue
// haciendo, en el mismo orden.
func QuitarAccionesPDF(doc *PDFDoc, c CambioDeAcciones) ([]byte, error) {
	return quitarAcciones(doc, c, false)
}

// quitarAcciones lo hace, y en claro si se va a volver a leer.
func quitarAcciones(doc *PDFDoc, c CambioDeAcciones, enClaro bool) ([]byte, error) {
	if len(c.IDs) == 0 && len(c.Tipos) == 0 {
		return nil, inputError("Choose which actions to remove.")
	}
	q := &quitadorDeAcciones{
		d: doc, e: NuevoEnsambladorPDF(), donde: map[string]int{},
		nuevos: map[uintptr]pdfDict{}, calculos: map[uintptr]bool{},
	}
	q.e.enClaro = enClaro
	pedidas := map[string]bool{}
	for _, id := range c.IDs {
		pedidas[id] = true
	}
	quitadas := 0
	fuera := func(a AccionDelDocumento) bool {
		deTipo := slices.Contains(c.Tipos, a.Tipo) || slices.Contains(c.Tipos, "*")
		if !pedidas[a.ID] && (!deTipo || esSalto(a)) {
			return false
		}
		delete(pedidas, a.ID)
		quitadas++
		return true
	}
	doc.recorrerAcciones(func(s sitioDeAccion, a AccionDelDocumento, accion pdfDict) {
		if accion != nil {
			q.apuntar(s, accion, fuera(a))
		}
	})
	paquetes, guiones := doc.guionesXFA()
	hayXFA := false
	for i, g := range guiones {
		a := g.accion
		a.ID = marcarAccion(fmt.Sprintf("x%d", i), a)
		if fuera(a) {
			g.quitar()
			hayXFA = true
		}
	}
	switch {
	case len(pedidas) > 0:
		return nil, ErrAccionesCambiadas
	case quitadas == 0:
		return nil, errSinAcciones
	case doc.conservaFirmas():
		return nil, fmt.Errorf("%w: quitar acciones reescribe el documento", ErrInvalidaFirmas)
	}
	if hayXFA {
		q.e.ponerPlantilla(doc, paquetes)
	}
	return q.escribir()
}

func (q *quitadorDeAcciones) apuntar(s sitioDeAccion, accion pdfDict, fuera bool) {
	i, hay := q.donde[s.id]
	if !hay {
		i = len(q.sitios)
		q.donde[s.id] = i
		q.sitios = append(q.sitios, sitioCambiado{sitioDeAccion: s})
	}
	if fuera {
		q.sitios[i].cambia = true
		return
	}
	q.sitios[i].quedan = append(q.sitios[i].quedan, accion)
}

// nuevo es el diccionario que irá en lugar de ese.
func (q *quitadorDeAcciones) nuevo(de pdfDict) pdfDict {
	yo := identidadDe(de)
	if q.nuevos[yo] == nil {
		q.nuevos[yo] = copiaLlana(de)
	}
	return q.nuevos[yo]
}

func (q *quitadorDeAcciones) escribir() ([]byte, error) {
	d, e := q.d, q.e
	raiz := d.catalogo()
	guiones := false
	for _, s := range q.sitios {
		guiones = guiones || (s.cambia && s.clave == "JavaScript")
		if !s.cambia || s.clave == "JavaScript" {
			continue
		}
		q.cambiar(s)
	}
	if guiones {
		q.guionesDelDocumento()
	}
	q.sinCalculos()

	e.otros = q.nuevos
	e.extrasCatalogo = pdfDict{}
	if nueva := q.nuevos[identidadDe(raiz)]; nueva != nil {
		for _, k := range []pdfName{"OpenAction", "AA"} {
			switch v, hay := nueva[k]; {
			case !hay:
				e.extrasCatalogo[k] = pdfNull{}
			case k == "OpenAction":
				e.extrasCatalogo[k] = e.copiarValor(d, v)
			}
		}
	}
	for i, p := range d.paginas {
		if err := e.AnadirPagina(d, i, 0); err != nil {
			return nil, err
		}
		if nueva := q.nuevos[identidadDe(p.dict)]; nueva != nil && nueva["AA"] == nil {
			delete(e.ultimaPendiente().dict, "AA")
		}
	}
	return e.Bytes()
}

// cambiar deja en su sitio las acciones que quedan de una cadena. Sin ninguna, se va la clave, y
// un /AA que se queda vacío, también.
func (q *quitadorDeAcciones) cambiar(s sitioCambiado) {
	dict := q.nuevo(s.dict)
	if v := enCadena(s.quedan); v != nil {
		dict[s.clave] = v
		return
	}
	delete(dict, s.clave)
	if s.dueno == nil {
		return
	}
	if s.clave == "C" && s.donde.Donde == accionDeCampo {
		q.calculos[identidadDe(s.dueno)] = true
	}
	if len(dict) == 0 {
		delete(q.nuevo(s.dueno), "AA")
	}
}

// enCadena escribe unas acciones para que ocurran una detrás de otra; nil si no hay ninguna.
func enCadena(acciones []pdfDict) pdfObj {
	var sigue pdfDict
	for _, a := range slices.Backward(acciones) {
		a = copiaLlana(a)
		delete(a, "Next")
		if sigue != nil {
			a["Next"] = sigue
		}
		sigue = a
	}
	if sigue == nil {
		return nil
	}
	return sigue
}

// guionesDelDocumento rehace /Names /JavaScript con los que quedan.
func (q *quitadorDeAcciones) guionesDelDocumento() {
	nombres, _ := q.d.resolver(q.d.catalogo()["Names"]).(pdfDict)
	pares, n := pdfArray{}, 0
	q.d.recorrerArbol(nombres["JavaScript"], "Names", func(clave, valor pdfObj) {
		s := q.sitios[q.donde[fmt.Sprintf("js%d", n)]]
		n++
		if s.cambia {
			valor = enCadena(s.quedan)
		}
		if valor != nil {
			pares = append(pares, clave, valor)
		}
	})
	nuevos := q.nuevo(nombres)
	if nuevos["JavaScript"] = (pdfDict{"Names": pares}); len(pares) == 0 {
		delete(nuevos, "JavaScript")
	}
}

// sinCalculos quita del orden de cálculo (/CO) los campos que ya no calculan nada.
func (q *quitadorDeAcciones) sinCalculos() {
	forma := q.d.formulario()
	orden, _ := q.d.resolver(forma["CO"]).(pdfArray)
	if len(orden) == 0 || len(q.calculos) == 0 {
		return
	}
	quedan := slices.DeleteFunc(slices.Clone(orden), func(o pdfObj) bool {
		campo, ok := q.d.resolver(o).(pdfDict)
		return ok && q.calculos[identidadDe(campo)]
	})
	nueva := q.nuevo(forma)
	if nueva["CO"] = quedan; len(quedan) == 0 {
		delete(nueva, "CO")
	}
}

// --- Los guiones de una plantilla XFA -------------------------------------------------

// guionXFA es un <script> o un <submit> de la plantilla, y de quién cuelga.
type guionXFA struct {
	accion       AccionDelDocumento
	nodo, evento *nodoXML
	contenedor   *nodoXML
}

// quitar lo saca de la plantilla, con el evento que se quede sin nada que hacer.
func (g guionXFA) quitar() {
	sin := func(de, quien *nodoXML) {
		de.hijos = slices.DeleteFunc(de.hijos, func(n *nodoXML) bool { return n == quien })
	}
	sin(g.evento, g.nodo)
	if l := g.evento.local(); (l == "event" || l == "calculate") && len(g.evento.elementos("")) == 0 {
		sin(g.contenedor, g.evento)
	}
}

// eventosXFA son los de `activity` (XFA 3.3 §10) que coinciden con los de un PDF.
var eventosXFA = map[string]string{
	"initialize": "abrir", "docReady": "abrir", "ready": "abrir", "docClose": "antes-de-cerrar",
	"preSave": "antes-de-guardar", "postSave": "despues-de-guardar",
	"prePrint": "antes-de-imprimir", "postPrint": "despues-de-imprimir",
	"click": "pulsar", "enter": "foco", "exit": "sin-foco", "mouseEnter": "entrar", "mouseExit": "salir",
	"mouseDown": "apretar", "mouseUp": "soltar", "change": "escribir",
}

// guionesXFA son los de la plantilla, en su orden.
func (d *PDFDoc) guionesXFA() (*paquetesXFA, []guionXFA) {
	if d.formulario()["XFA"] == nil {
		return nil, nil
	}
	p, ok := d.paquetesXFA()
	if !ok || p.plantilla == nil {
		return nil, nil
	}
	var out []guionXFA
	var bajar func(n *nodoXML, ruta []string)
	bajar = func(n *nodoXML, ruta []string) {
		if nombre := n.attr("name"); nombre != "" && n.local() != "event" {
			ruta = append(slices.Clip(ruta), nombre)
		}
		for _, h := range n.elementos("") {
			var cuando string
			switch h.local() {
			case "event":
				if cuando = eventosXFA[h.attr("activity")]; cuando == "" {
					cuando = "otro"
				}
			case "calculate":
				cuando = "calcular"
			case "validate":
				cuando = "validar"
			case "variables":
				cuando = "abrir"
			default:
				bajar(h, ruta)
				continue
			}
			for _, g := range h.elementos("") {
				if a, es := accionXFA(g); es {
					a.Nombre, a.Evento, a.Sola = recortarMetadato(strings.Join(ruta, ".")), cuando, sinPulsar[cuando]
					out = append(out, guionXFA{accion: a, nodo: g, evento: h, contenedor: n})
				}
			}
		}
	}
	bajar(p.plantilla, nil)
	return p, out
}

func accionXFA(n *nodoXML) (AccionDelDocumento, bool) {
	a := AccionDelDocumento{Donde: accionDeFormularioX, Pagina: -1}
	switch n.local() {
	case "script":
		a.Tipo = "FormCalc"
		if strings.Contains(strings.ToLower(n.attr("contentType")), "javascript") {
			a.Tipo = "JavaScript"
		}
		crudo := n.contenido()
		a.Codigo, a.Hace = guionParaLeer(crudo), loQuePide(a, crudo)
		return a, a.Codigo != ""
	case "submit":
		a.Tipo, a.Adonde = "SubmitForm", adondeParaLeer(n.attr("target"))
		a.Hace = loQuePide(a, "")
		return a, true
	}
	return a, false
}

// ponerPlantilla escribe la plantilla cambiada donde estaba.
func (e *PDFEnsamblador) ponerPlantilla(doc *PDFDoc, p *paquetesXFA) {
	if p.numEntero > 0 {
		e.reemplazarXML(doc, p.numEntero, p.entero)
		return
	}
	e.reemplazarXML(doc, p.numPlantilla, p.arbolPlantilla)
}
