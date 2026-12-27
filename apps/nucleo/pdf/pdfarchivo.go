// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// PDF/A (archivo a largo plazo) y PDF/UA (accesibilidad) — la parte de la ola P6
// y P8 que no es render, sino DECLARAR y COMPROBAR.
//
// QUÉ SON, sin la jerga. Un PDF normal puede depender de cosas que no están
// dentro: una fuente que se supone instalada, un perfil de color del sistema, un
// vídeo que se descarga. Dentro de veinte años nada de eso existe y el documento
// se ve distinto o no se ve. **PDF/A** es la promesa de que el fichero se basta a
// sí mismo. **PDF/UA** es la otra promesa: que un lector de pantalla puede
// recorrerlo en el orden correcto y decir qué es cada cosa.
//
// LO QUE AQUÍ SE HACE Y LO QUE NO. Se COMPRUEBA (qué falta para cumplir) y se
// DECLARA (marcar el fichero y añadir metadatos XMP, el identificador de
// conformidad, el idioma, el marcado). Lo que en el documento no cumple lo arregla
// la copia sin que cambie lo que se ve: las fuentes (pdfincrustar.go,
// pdfrehacerfuente.go) y lo demás (pdfarchivar.go). Las etiquetas de uno
// que no las tiene se ponen aparte (pdfetiquetar.go), cuando alguien lo pide y para
// que las revise: un documento etiquetado solo no se declara nunca PDF/UA, porque
// si el orden de lectura estuviera mal diría que es accesible sin serlo.
package pdf

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// IncumplimientoArchivo es una razón concreta por la que el documento no cumple.
type IncumplimientoArchivo struct {
	// Codigo es estable y traducible; el texto lo pone la interfaz.
	Codigo string `json:"codigo"`
	// Detalle nombra el objeto o la página, para poder ir a arreglarlo.
	Detalle string `json:"detalle,omitempty"`
	// Bloqueante distingue lo que impide cumplir de lo que solo lo empeora.
	Bloqueante bool `json:"bloqueante"`
	// Arreglable es lo que la copia de archivo resuelve sola (PrepararArchivoPDF).
	Arreglable bool `json:"arreglable,omitempty"`
}

// InformeArchivo es el resultado de comprobar un documento.
type InformeArchivo struct {
	CumplePDFA  bool `json:"cumple_pdfa"`
	CumplePDFUA bool `json:"cumple_pdfua"`
	// SePuede dice que se puede hacer una copia PDF/A, aunque el documento no lo sea.
	SePuede bool `json:"se_puede"`
	// DeclaraPDFUA dice que el fichero se identifica como PDF/UA-1 como pide la norma (XMP
	// con pdfuaid:part=1, MarkInfo/Marked y DisplayDocTitle). Es lo que escribe el exportador
	// accesible de Docus; CumplePDFUA, en cambio, solo mira que haya estructura e idioma.
	DeclaraPDFUA bool                    `json:"declara_pdfua"`
	Problemas    []IncumplimientoArchivo `json:"problemas"`
}

// ComprobarArchivo dice qué le falta al documento para ser PDF/A y PDF/UA.
//
// Se comprueba lo que se puede comprobar con el motor de la casa, y se dice cuál
// es el alcance: no es una validación certificada como la de veraPDF, y la
// interfaz lo tiene que decir. Prometer conformidad sin haberla verificado del
// todo es exactamente el problema que PDF/A viene a resolver.
func (d *PDFDoc) ComprobarArchivo() InformeArchivo {
	var out InformeArchivo

	// 1. Cifrado: PDF/A lo prohíbe. Un documento que necesita una contraseña para
	// abrirse no se puede archivar: dentro de veinte años nadie la tendrá.
	if d.EstaCifrado() {
		out.Problemas = append(out.Problemas, IncumplimientoArchivo{
			Codigo: "cifrado", Bloqueante: true,
		})
	}

	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)

	// 2. Fuentes sin incrustar: es LA razón por la que un PDF se ve distinto en
	// otra máquina, y por la que existe PDF/A.
	faltan, sinRemedio := d.fuentesSinIncrustar()
	if len(sinRemedio) > 0 {
		faltan = sinRemedio
	}
	if len(faltan) > 0 {
		out.Problemas = append(out.Problemas, IncumplimientoArchivo{
			Codigo: "fuenteSinIncrustar", Detalle: strings.Join(faltan, ", "), Bloqueante: true, Arreglable: len(sinRemedio) == 0,
		})
	}

	// 3. Contenido que depende de fuera o se ejecuta, y 4. metadatos.
	if raiz != nil {
		out.Problemas = append(out.Problemas, d.loQueLlevaElCatalogo(raiz)...)
	}

	// 5. Lo de PDF/UA: estructura etiquetada, idioma y títulos.
	sinEtiquetas := true
	if raiz != nil {
		if _, hay := raiz["StructTreeRoot"]; hay {
			sinEtiquetas = false
		}
	}
	if sinEtiquetas {
		out.Problemas = append(out.Problemas, IncumplimientoArchivo{
			Codigo: "sinEstructura", Bloqueante: true,
		})
	}
	sinIdioma := raiz == nil || raiz["Lang"] == nil
	if sinIdioma {
		out.Problemas = append(out.Problemas, IncumplimientoArchivo{
			Codigo: "sinIdioma", Bloqueante: true,
		})
	}
	// Una imagen sin texto alternativo es la barrera de accesibilidad más común.
	if n := d.imagenesSinAlternativo(); n > 0 {
		out.Problemas = append(out.Problemas, IncumplimientoArchivo{
			Codigo: "imagenSinAlternativo", Detalle: fmt.Sprintf("%d", n), Bloqueante: false,
		})
	}

	bloqueaA, bloqueaUA := false, false
	out.SePuede = true
	for _, p := range out.Problemas {
		if !p.Bloqueante {
			continue
		}
		switch p.Codigo {
		case "sinEstructura", "sinIdioma":
			bloqueaUA = true
		default:
			bloqueaA = true
			out.SePuede = out.SePuede && p.Arreglable
		}
	}
	out.CumplePDFA = !bloqueaA
	out.CumplePDFUA = !bloqueaUA && !sinEtiquetas && !sinIdioma
	out.DeclaraPDFUA = d.declaraPDFUA(raiz, out.CumplePDFUA)
	return out
}

// loQueLlevaElCatalogo mira lo que un documento de archivo no puede llevar, y lo que tiene que
// llevar, en el catálogo.
func (d *PDFDoc) loQueLlevaElCatalogo(raiz pdfDict) (out []IncumplimientoArchivo) {
	nombres, _ := d.resolver(raiz["Names"]).(pdfDict)
	if _, hay := nombres["JavaScript"]; hay {
		out = append(out, IncumplimientoArchivo{Codigo: "conJavaScript", Bloqueante: true, Arreglable: true})
	}
	if _, hay := nombres["EmbeddedFiles"]; hay {
		// PDF/A-3 sí los permite; A-1 y A-2 no. Se marca sin bloquear.
		out = append(out, IncumplimientoArchivo{Codigo: "conAdjuntos", Arreglable: true})
	}
	if _, hay := raiz["OpenAction"]; hay {
		out = append(out, IncumplimientoArchivo{Codigo: "conAccionDeApertura", Arreglable: true})
	}
	// PDF/A exige metadatos XMP, y ahí va el identificador que declara la conformidad.
	if _, hay := raiz["Metadata"]; !hay {
		out = append(out, IncumplimientoArchivo{Codigo: "sinMetadatosXMP", Bloqueante: true, Arreglable: true})
	}
	return out
}

var reDeclaraPDFUA = expresion.Perezosa(`<pdfuaid:part>\s*1\s*</pdfuaid:part>`)

// declaraPDFUA mira la identificación de la norma: MarkInfo/Marked true, DisplayDocTitle true
// y el XMP con pdfuaid:part=1. Que lo declare no lo prueba (para eso está veraPDF, que es
// el control de los tests del exportador): es lo que distingue un PDF hecho para ser
// accesible de uno que solo tiene un árbol de estructura.
func (d *PDFDoc) declaraPDFUA(raiz pdfDict, cumple bool) bool {
	if raiz == nil || !cumple {
		return false
	}
	if mi, _ := d.resolver(raiz["MarkInfo"]).(pdfDict); mi == nil || d.resolver(mi["Marked"]) != true {
		return false
	}
	if vp, _ := d.resolver(raiz["ViewerPreferences"]).(pdfDict); vp == nil || d.resolver(vp["DisplayDocTitle"]) != true {
		return false
	}
	st, _ := d.resolver(raiz["Metadata"]).(*pdfStream)
	if st == nil {
		return false
	}
	xmp, err := d.datosDeFlujo(st)
	return err == nil && reDeclaraPDFUA.Match(xmp)
}

// fuentesSinIncrustar da los nombres de las fuentes que no van en el fichero, y los de las que
// la copia no puede completar (pdfincrustar.go).
func (d *PDFDoc) fuentesSinIncrustar() (faltan, sinRemedio []string) {
	letras := nuevasLetrasQueFaltan()
	fuera := map[string]bool{}
	d.cadaFuente(func(fd pdfDict) {
		if nombre, falta := d.fuenteQueFalta(fd); falta {
			fuera[nombre] = true
			if !letras.faltan[nombre] {
				letras.tieneRemedio(d, fd)
			}
		}
	})
	return slices.Sorted(maps.Keys(fuera)), slices.Sorted(maps.Keys(letras.faltan))
}

func (d *PDFDoc) fuenteTieneFichero(fd pdfDict) bool {
	descendiente := fd
	if sub, _ := d.resolver(fd["Subtype"]).(pdfName); sub == "Type0" {
		if arr, ok := d.resolver(fd["DescendantFonts"]).(pdfArray); ok && len(arr) > 0 {
			if dd, ok := d.resolver(arr[0]).(pdfDict); ok {
				descendiente = dd
			}
		}
	}
	desc, ok := d.resolver(descendiente["FontDescriptor"]).(pdfDict)
	if !ok {
		return false
	}
	for _, k := range []pdfName{"FontFile", "FontFile2", "FontFile3"} {
		if _, hay := desc[k]; hay {
			return true
		}
	}
	return false
}

// imagenesSinAlternativo cuenta las que no dicen qué enseñan. En uno sin etiquetas no lo dice
// ninguna: son todas las que se dibujan.
func (d *PDFDoc) imagenesSinAlternativo() int {
	n := 0
	if raiz := d.estructura(); raiz != nil {
		raiz.recorrer(func(e *elementoLeido) {
			if e.tipo == etFigura && len(e.hijos) > 0 && textoDeObjeto(d, e.dict["Alt"]) == "" && textoDeObjeto(d, e.dict["ActualText"]) == "" {
				n++
			}
		})
		return n
	}
	for i := 0; i < d.NumPaginas() && i < 200; i++ {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
		cat, _ := d.resolver(recursos["XObject"]).(pdfDict)
		for _, k := range clavesOrdenadas(cat) {
			if st, ok := d.resolver(cat[k]).(*pdfStream); ok {
				if sub, _ := d.resolver(st.Dict["Subtype"]).(pdfName); sub == "Image" {
					n++
				}
			}
		}
	}
	return n
}

// --- Declarar ----------------------------------------------------------------

// NivelPDFA es la variante que se declara.
type NivelPDFA string

const (
	// PDFA2B es el nivel «visual»: el documento se verá igual dentro de veinte
	// años. Es el que puede prometer un documento sin estructura etiquetada.
	PDFA2B NivelPDFA = "2B"
	// PDFA2A añade la accesibilidad, y por eso EXIGE estructura: no se declara
	// sobre un documento que no la tenga.
	PDFA2A NivelPDFA = "2A"
)

// OpcionesArchivo describe la declaración que se quiere escribir.
type OpcionesArchivo struct {
	Nivel NivelPDFA
	// Idioma en formato BCP 47 («es-ES»). Obligatorio para PDF/UA.
	Idioma string
	Titulo string
	Autor  string
	// Marcado escribe /MarkInfo << /Marked true >>, que es lo que declara que el
	// contenido está etiquetado. Solo se pone si de verdad hay estructura.
	Fecha time.Time
}

// errFuentesDeArchivo dice cuáles impiden la copia: no van dentro, o les faltan letras que se usan.
func errFuentesDeArchivo(nombres []string) error {
	v := strings.Join(nombres, ", ")
	return &OperationFailure{Status: 422, Code: "pdf_archive_fonts", Message: "These fonts lack letters that the document uses, so it cannot be saved as PDF/A: " + v + ".", Params: map[string]string{"fuentes": v}}
}

// PrepararArchivoPDF escribe una copia con la declaración de archivo y los
// metadatos que exige.
//
// Las fuentes que falten se completan (pdfincrustar.go) y lo que la norma no admite —guiones,
// adjuntos, acciones al abrir— no viaja. Se NIEGA a declarar lo que no puede cumplir: sin
// fuentes incrustadas no hay PDF/A, y marcar el fichero igualmente produciría un documento que
// MIENTE — que es peor que uno honesto que no lo promete, porque quien lo archive creerá que
// está a salvo.
func PrepararArchivoPDF(doc *PDFDoc, opts OpcionesArchivo) ([]byte, error) {
	if doc.EstaCifrado() {
		return nil, fmt.Errorf("pdf: un documento cifrado no se puede archivar; quítale la protección antes")
	}
	if opts.Nivel == PDFA2A && !doc.ComprobarArchivo().CumplePDFUA {
		return nil, fmt.Errorf("pdf: el nivel 2A exige estructura etiquetada e idioma, y este documento no los tiene")
	}
	if opts.Nivel == "" {
		opts.Nivel = PDFA2B
	}
	if opts.Titulo == "" {
		info, _ := doc.resolver(doc.trailer["Info"]).(pdfDict)
		opts.Titulo = textoDeObjeto(doc, info["Title"])
	}
	if opts.Fecha.IsZero() {
		opts.Fecha = time.Now().UTC()
	}

	e := NuevoEnsambladorPDF()
	e.enClaro = true // PDF/A prohíbe el cifrado (6.1.3 / 6.1.4)
	// PDF/A prohíbe parte de lo que un catálogo puede llevar (JavaScript,
	// adjuntos que no son PDF/A, capas en la parte 1): aquí se conserva solo la
	// lista de abajo, no el catálogo entero.
	e.sinCatalogo = true
	e.filtrosDeArchivo = true
	e.letras = nuevasLetrasQueFaltan()
	e.letras.queCasen = true
	e.archivo = nuevoArchivador(e, doc)
	err := e.archivo.paginas(doc)
	if err != nil {
		return nil, err
	}
	if faltan := slices.Sorted(maps.Keys(e.letras.faltan)); len(faltan) > 0 {
		return nil, errFuentesDeArchivo(faltan)
	}
	e.conservarFormulario(doc, "XFA", "NeedAppearances", "SigFlags")

	xmp := xmpDeArchivo(opts)
	if q := doc.quedan(); q.Productor != "" {
		// Lo corregido en Propiedades también se archiva; lo que se pide aquí, manda.
		q.Titulo, q.Autor = opts.Titulo, cmp.Or(opts.Autor, q.Autor)
		if xmp, err = q.enXMP(xmp); err != nil {
			return nil, err
		}
		e.propiedades = q
	}
	e.ponerEnCatalogo("Metadata", e.flujoXMP(xmp))

	if opts.Idioma != "" {
		e.extrasCatalogo["Lang"] = cadenaUTF16(opts.Idioma)
	}
	// La estructura del original se conserva si la había; no se inventa.
	raiz, _ := doc.resolver(doc.trailer["Root"]).(pdfDict)
	if raiz != nil {
		for _, k := range []pdfName{"StructTreeRoot", "MarkInfo", "ViewerPreferences", "Outlines", "PageLabels"} {
			if v, hay := raiz[k]; hay {
				e.extrasCatalogo[k] = e.copiarValor(doc, v)
			}
		}
		if capas := e.capasDeArchivo(doc, raiz["OCProperties"]); capas != nil {
			e.extrasCatalogo["OCProperties"] = capas
		}
		e.ponerArticulos(e.extrasCatalogo, doc)
	}
	intencion, err := e.archivo.rematar(doc)
	if err != nil {
		return nil, err
	}
	e.extrasCatalogo["OutputIntents"] = pdfArray{intencion}
	return e.Bytes()
}

// capasDeArchivo copia las capas (/OCProperties) como las admite PDF/A-2 (ISO
// 19005-2, §6.9): cada configuración con un /Name que no repite otra, sin /AS y,
// si lleva /Order, con todas las capas en él. Sin ellas, lo que el documento
// tiene apagado se veía en la copia de archivo, que es justo lo que no puede
// cambiar al archivar. La parte 1 no admite capas, pero aquí se escribe la 2.
func (e *PDFEnsamblador) capasDeArchivo(doc *PDFDoc, v pdfObj) pdfDict {
	props, _ := doc.resolver(v).(pdfDict)
	if props == nil {
		return nil
	}
	ocgs, _ := doc.resolver(props["OCGs"]).(pdfArray)
	out := pdfDict{}
	for _, k := range clavesOrdenadas(props) {
		if k != "D" && k != "Configs" {
			out[k] = e.copiarValor(doc, props[k])
		}
	}
	usados := map[string]bool{}
	config := func(c pdfObj, nombre string) pdfDict {
		d, _ := doc.resolver(c).(pdfDict)
		copia := pdfDict{}
		for _, k := range clavesOrdenadas(d) {
			if k != "AS" && k != "Name" && k != "Order" {
				copia[k] = e.copiarValor(doc, d[k])
			}
		}
		if s, ok := doc.resolver(d["Name"]).(pdfString); ok && decodificarTextoPDF(s) != "" {
			nombre = decodificarTextoPDF(s)
		}
		unico := nombre
		for i := 2; usados[unico]; i++ {
			unico = fmt.Sprintf("%s (%d)", nombre, i)
		}
		usados[unico] = true
		copia["Name"] = cadenaUTF16(unico)
		if orden, ok := doc.resolver(d["Order"]).(pdfArray); ok {
			vistas := map[int]bool{}
			doc.capasDelOrden(orden, vistas, 0)
			completo, _ := e.copiarValor(doc, orden).(pdfArray)
			for _, g := range ocgs {
				if r, ok := g.(pdfRef); ok && !vistas[r.Num] {
					completo = append(completo, e.copiarValor(doc, r))
					vistas[r.Num] = true
				}
			}
			copia["Order"] = completo
		}
		return copia
	}
	out["D"] = config(props["D"], "Predeterminada")
	if lista, ok := doc.resolver(props["Configs"]).(pdfArray); ok {
		configs := make(pdfArray, 0, len(lista))
		for i, c := range lista {
			configs = append(configs, config(c, fmt.Sprintf("Configuración %d", i+1)))
		}
		out["Configs"] = configs
	}
	return out
}

// capasDelOrden marca las capas que nombra un /Order, que anida listas (los
// grupos del panel de capas) y lleva cadenas como rótulos.
func (d *PDFDoc) capasDelOrden(orden pdfArray, vistas map[int]bool, nivel int) {
	if nivel > 32 {
		return
	}
	for _, x := range orden {
		switch v := x.(type) {
		case pdfRef:
			if sub, ok := d.resolver(v).(pdfArray); ok {
				d.capasDelOrden(sub, vistas, nivel+1)
			} else {
				vistas[v.Num] = true
			}
		case pdfArray:
			d.capasDelOrden(v, vistas, nivel+1)
		}
	}
}

// flujoXMP escribe el XMP como flujo /Metadata y devuelve su referencia.
func (e *PDFEnsamblador) flujoXMP(xmp string) pdfRef {
	num := e.reservar()
	e.cuerpos[num-1] = objetoSalida{
		valor: pdfDict{
			"Type":    pdfName("Metadata"),
			"Subtype": pdfName("XML"),
			// El XMP va SIN comprimir a propósito: la especificación de PDF/A pide
			// poder leerlo sin descomprimir nada, para que una herramienta de
			// archivo lo encuentre sin entender el resto del fichero.
		},
		flujo: []byte(xmp), esFlujo: true,
	}
	return pdfRef{Num: num}
}

// xmpDeArchivo construye el paquete XMP con el identificador de conformidad.
// Es XML a mano porque es un documento FIJO con cuatro huecos: una biblioteca de
// XMP para esto sería una dependencia por un `Sprintf`.
func xmpDeArchivo(opts OpcionesArchivo) string {
	conformidad := "B"
	if opts.Nivel == PDFA2A {
		conformidad = "A"
	}
	return xmpPDFA(declaracionPDFA{parte: "2", conformidad: conformidad}, opts)
}

// declaracionPDFA es el identificador de conformidad del XMP (pdfaid).
type declaracionPDFA struct{ parte, conformidad, revision string }

var (
	rePDFAParte       = expresion.Perezosa(`pdfaid:part\s*(?:=\s*["']|>)\s*([1-4])`)
	rePDFAConformidad = expresion.Perezosa(`pdfaid:conformance\s*(?:=\s*["']|>)\s*([ABUFEabufe])`)
	rePDFARevision    = expresion.Perezosa(`pdfaid:rev\s*(?:=\s*["']|>)\s*(\d{4})`)
)

// declaraPDFA lee del XMP del documento si se declara PDF/A, y cuál.
func (d *PDFDoc) declaraPDFA() (declaracionPDFA, bool) {
	raiz, _ := d.resolver(d.trailer["Root"]).(pdfDict)
	st, ok := d.resolver(raiz["Metadata"]).(*pdfStream)
	if !ok {
		return declaracionPDFA{}, false
	}
	xmp, err := d.datosDeFlujo(st)
	if err != nil {
		return declaracionPDFA{}, false
	}
	m := rePDFAParte.FindSubmatch(xmp)
	if m == nil {
		return declaracionPDFA{}, false
	}
	dec := declaracionPDFA{parte: string(m[1])}
	if c := rePDFAConformidad.FindSubmatch(xmp); c != nil {
		dec.conformidad = strings.ToUpper(string(c[1]))
	}
	if r := rePDFARevision.FindSubmatch(xmp); r != nil {
		dec.revision = string(r[1])
	}
	return dec, true
}

// xmpPDFA escribe el paquete XMP con la declaración y, si las hay, la fecha, el
// título y el autor de opts.
func xmpPDFA(dec declaracionPDFA, opts OpcionesArchivo) string {
	var b strings.Builder
	b.WriteString("<?xpacket begin=\"\uFEFF\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>\n")
	b.WriteString(`<x:xmpmeta xmlns:x="adobe:ns:meta/">` + "\n")
	b.WriteString(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` + "\n")
	b.WriteString(`<rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/">` + "\n")
	b.WriteString(`<pdfaid:part>` + dec.parte + `</pdfaid:part>` + "\n")
	if dec.conformidad != "" {
		b.WriteString(`<pdfaid:conformance>` + dec.conformidad + `</pdfaid:conformance>` + "\n")
	}
	if dec.revision != "" {
		b.WriteString(`<pdfaid:rev>` + dec.revision + `</pdfaid:rev>` + "\n")
	}
	b.WriteString(`</rdf:Description>` + "\n")
	if !opts.Fecha.IsZero() {
		fecha := opts.Fecha.UTC().Format(time.RFC3339)
		b.WriteString(`<rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/">` + "\n")
		b.WriteString(`<xmp:CreateDate>` + fecha + `</xmp:CreateDate>` + "\n")
		b.WriteString(`<xmp:ModifyDate>` + fecha + `</xmp:ModifyDate>` + "\n")
		b.WriteString(`<xmp:CreatorTool>Sytue PDF</xmp:CreatorTool>` + "\n")
		b.WriteString(`</rdf:Description>` + "\n")
	}
	if opts.Titulo != "" || opts.Autor != "" {
		b.WriteString(`<rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">` + "\n")
		if opts.Titulo != "" {
			b.WriteString(`<dc:title><rdf:Alt><rdf:li xml:lang="x-default">` +
				escaparXML(recortarMetadato(opts.Titulo)) + `</rdf:li></rdf:Alt></dc:title>` + "\n")
		}
		if opts.Autor != "" {
			b.WriteString(`<dc:creator><rdf:Seq><rdf:li>` +
				escaparXML(recortarMetadato(opts.Autor)) + `</rdf:li></rdf:Seq></dc:creator>` + "\n")
		}
		b.WriteString(`</rdf:Description>` + "\n")
	}
	b.WriteString(`</rdf:RDF>` + "\n</x:xmpmeta>\n")
	// El relleno final lo pide la especificación de XMP: deja sitio para que una
	// herramienta reescriba los metadatos sin mover el resto del fichero.
	b.WriteString(strings.Repeat(strings.Repeat(" ", 99)+"\n", 4))
	b.WriteString(`<?xpacket end="w"?>`)
	return b.String()
}

// filtrosEnteros son los nombres de los que en una imagen en línea se pueden acortar.
var filtrosEnteros = map[pdfName]pdfName{
	"AHx": "ASCIIHexDecode", "A85": "ASCII85Decode", "Fl": "FlateDecode", "RL": "RunLengthDecode",
	"CCF": "CCITTFaxDecode", "DCT": "DCTDecode",
}

// filtroSinArchivo dice si PDF/A prohíbe el filtro: LZWDecode expresamente, y todo lo
// que no está en la Tabla 6 de ISO 32000-1, como BrotliDecode (ISO 19005-2 §6.1.7.2).
func filtroSinArchivo(f pdfName) bool {
	f = filtroCanonico(f)
	if f == "LZWDecode" || f == "LZW" {
		return true
	}
	_, normativo := filtrosConocidos[strings.ToLower(string(f))]
	return !normativo || f == "BrotliDecode"
}

// filtrosParaArchivo rehace un flujo con un filtro que PDF/A no admite: lo deshace
// hasta su filtro de imagen, si lo tiene, y lo vuelve a comprimir con FlateDecode
// delante. Lo que viene detrás (un DCT, un CCITT) viaja como estaba, con sus
// parámetros. Copiarlo tal cual declaraba PDF/A un fichero que no lo es; si no se
// puede deshacer, el archivo falla en vez de mentir.
func (e *PDFEnsamblador) filtrosParaArchivo(doc *PDFDoc, st *pdfStream, dict pdfDict, datos []byte) []byte {
	filtros := doc.listaDeNombres(st.Dict["Filter"])
	if !slices.ContainsFunc(filtros, filtroSinArchivo) {
		if d := doc.resolver(st.Dict["Filter"]); d != nil && len(filtros) > 0 {
			// Con su nombre entero: los cortos son de las imágenes en línea.
			enteros := make(pdfArray, len(filtros))
			for i, f := range filtros {
				enteros[i] = cmp.Or(filtrosEnteros[filtroCanonico(f)], filtroCanonico(f))
			}
			dict["Filter"] = enteros
			if len(enteros) == 1 {
				dict["Filter"] = enteros[0]
			}
		}
		return datos
	}
	claro, terminal, err := doc.datosDeFlujoHasta(st)
	if err != nil {
		if e.fallo == nil {
			e.fallo = fmt.Errorf("pdf: un flujo con un filtro que PDF/A no admite no se puede rehacer: %w", err)
		}
		return datos
	}
	z := comprimirFlateAlMaximo(claro)

	delete(dict, "DP")
	delete(dict, "DecodeParms")
	dict["Filter"] = pdfName("FlateDecode")
	if terminal == "" {
		return z
	}
	i := slices.IndexFunc(filtros, func(f pdfName) bool { return filtroCanonico(f) == terminal })
	nombres := pdfArray{pdfName("FlateDecode")}
	parms := pdfArray{pdfNull{}}
	conParms := false
	for j := i; j < len(filtros); j++ {
		nombres = append(nombres, cmp.Or(filtrosEnteros[filtroCanonico(filtros[j])], filtroCanonico(filtros[j])))
		if p := doc.parmsDeFiltro(st, j); p != nil {
			parms = append(parms, e.copiarValor(doc, p))
			conParms = true
		} else {
			parms = append(parms, pdfNull{})
		}
	}
	dict["Filter"] = nombres
	if conParms {
		dict["DecodeParms"] = parms
	}
	return z
}
