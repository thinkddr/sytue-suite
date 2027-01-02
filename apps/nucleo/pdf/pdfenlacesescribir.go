// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// EnlaceNuevo es una zona pulsable que se pone: lleva a una dirección o a una página.
type EnlaceNuevo struct {
	Pagina int        `json:"pagina"`
	Rect   [4]float64 `json:"rect"`
	AdondeLleva
}

// AdondeLleva es una dirección; si no la hay, un destino con nombre, y si tampoco, una página
// (desde 0).
type AdondeLleva struct {
	URL      string      `json:"url,omitempty"`
	Destino  int         `json:"destino"`
	Nombrado IDDeDestino `json:"nombrado,omitempty"`
}

// EnlaceCambiado le da otro destino al enlace número Indice de EnlacesDelDocumento.
type EnlaceCambiado struct {
	Indice int `json:"indice"`
	AdondeLleva
}

// CambiosDeEnlaces es lo que se hace con los enlaces del documento de una vez.
type CambiosDeEnlaces struct {
	Poner   []EnlaceNuevo    `json:"poner,omitempty"`
	Cambiar []EnlaceCambiado `json:"cambiar,omitempty"`
	Quitar  []int            `json:"quitar,omitempty"`
	// Direcciones pone uno en cada dirección web o de correo escrita en el documento que
	// aún no lo tiene.
	Direcciones bool `json:"direcciones,omitempty"`
}

// ErrSinDirecciones: no hay ninguna dirección escrita que no sea ya un enlace.
var ErrSinDirecciones = &OperationFailure{Status: 422, Code: "pdf_links_none", Message: "The document has no written addresses without a link."}

// ErrEnlaceImposible: ni una dirección web o de correo ni una página del documento.
var ErrEnlaceImposible = &OperationFailure{Status: 400, Code: "pdf_link_invalid", Message: "A link needs a web or an email address, or a page of the document."}

// CambiarEnlacesPDF pone, cambia y quita enlaces. Va anexado: una firma que admite
// comentarios sigue valiendo tras poner o quitar uno; cambiar uno ya firmado se pregunta.
func CambiarEnlacesPDF(doc *PDFDoc, c CambiosDeEnlaces) ([]byte, error) {
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	if c.Direcciones {
		escritas := doc.direccionesSinEnlace()
		if len(escritas) == 0 && len(c.Poner)+len(c.Cambiar)+len(c.Quitar) == 0 {
			return nil, ErrSinDirecciones
		}
		c.Poner = append(slices.Clone(c.Poner), escritas...)
	}
	if len(c.Poner)+len(c.Cambiar)+len(c.Quitar) == 0 {
		return nil, inputError("There are no link changes.")
	}
	if len(c.Poner) > maxEnlacesPorDocumento {
		return nil, inputError(fmt.Sprintf("Too many links (maximum %d).", maxEnlacesPorDocumento))
	}
	if doc.conservaFirmas() {
		if len(c.Cambiar) > 0 {
			return nil, fmt.Errorf("%w: cambiar un enlace cambia lo firmado", ErrInvalidaFirmas)
		}
		if err := admiteAnexo(doc, anexoAnotaciones); err != nil {
			return nil, err
		}
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return anexarEnlaces(d, c) })
}

func anexarEnlaces(doc *PDFDoc, c CambiosDeEnlaces) ([]byte, error) {
	e, err := nuevoAnexo(doc)
	if err != nil {
		return nil, err
	}
	var paginas []int
	var sitios []sitioDeEnlace
	doc.recorrerEnlaces(func(en Enlace, s sitioDeEnlace) { paginas, sitios = append(paginas, en.Pagina), append(sitios, s) })
	cual := func(i int) (int, sitioDeEnlace, error) {
		if i < 0 || i >= len(sitios) {
			return 0, sitioDeEnlace{}, inputError(fmt.Sprintf("There is no link number %d.", i+1))
		}
		return paginas[i], sitios[i], nil
	}
	cambiados := map[int]objetoSalida{}
	listas := listasDeAnotaciones{doc: doc, cambian: map[int]pdfArray{}}
	for _, x := range c.Cambiar {
		pagina, s, err := cual(x.Indice)
		if err != nil {
			return nil, err
		}
		dict := copiaLlana(s.dict)
		for _, k := range []pdfName{"A", "Dest", "PA"} {
			delete(dict, k)
		}
		if err := x.escribirEn(doc, dict); err != nil {
			return nil, err
		}
		if s.num != 0 {
			cambiados[s.num] = objetoSalida{valor: dict}
			continue
		}
		lista := listas.de(pagina)
		lista[s.lugar] = dict
		listas.poner(pagina, lista)
	}
	quitar := map[int][]int{} // objeto de la página → lugares
	paginaDe := map[int]int{}
	for _, i := range c.Quitar {
		pagina, s, err := cual(i)
		if err != nil {
			return nil, err
		}
		num := doc.paginas[pagina].num
		quitar[num], paginaDe[num] = append(quitar[num], s.lugar), pagina
	}
	for num, lugares := range quitar {
		pagina := paginaDe[num]
		var quedan pdfArray
		for k, a := range listas.de(pagina) {
			if !slices.Contains(lugares, k) {
				quedan = append(quedan, a)
			}
		}
		listas.poner(pagina, quedan)
	}
	for _, n := range c.Poner {
		num, err := e.escribirEnlace(doc, n)
		if err != nil {
			return nil, err
		}
		listas.poner(n.Pagina, append(listas.de(n.Pagina), pdfRef{Num: num}))
	}
	if err := listas.escribirEn(cambiados); err != nil {
		return nil, err
	}
	return anexar(doc, e, cambiados)
}

// listasDeAnotaciones son las /Annots que cambian, por el objeto de su página y no por su
// puesto: el árbol puede llevar la misma página dos veces, y sus enlaces son los mismos.
type listasDeAnotaciones struct {
	doc     *PDFDoc
	cambian map[int]pdfArray
}

func (l listasDeAnotaciones) de(pagina int) pdfArray {
	if a, ok := l.cambian[l.doc.paginas[pagina].num]; ok {
		return a
	}
	return arrayResuelto(l.doc, l.doc.paginas[pagina].dict["Annots"])
}

func (l listasDeAnotaciones) poner(pagina int, a pdfArray) {
	l.cambian[l.doc.paginas[pagina].num] = a
}

func (l listasDeAnotaciones) escribirEn(cambiados map[int]objetoSalida) error {
	for num, lista := range l.cambian {
		nodo, ok := l.doc.resolver(pdfRef{Num: num}).(pdfDict)
		if num == 0 || !ok {
			return fmt.Errorf("%w: una página no es un objeto propio", ErrInvalidaFirmas)
		}
		pagina := copiaLlana(nodo)
		pagina["Annots"] = lista
		if len(lista) == 0 {
			delete(pagina, "Annots")
		}
		cambiados[num] = objetoSalida{valor: pagina}
	}
	return nil
}

func sePuedePulsar(r [4]float64) bool {
	return finitos(r[:]...) && r[2]-r[0] >= 1 && r[3]-r[1] >= 1
}

func (e *PDFEnsamblador) escribirEnlace(doc *PDFDoc, n EnlaceNuevo) (int, error) {
	if n.Pagina < 0 || n.Pagina >= len(doc.paginas) {
		return 0, inputError(fmt.Sprintf("Page %d does not exist.", n.Pagina+1))
	}
	if !sePuedePulsar(n.Rect) {
		return 0, inputError("A link needs an area to click.")
	}
	num := e.reservar()
	dict := pdfDict{
		"Type": pdfName("Annot"), "Subtype": pdfName("Link"), "Rect": rectPDF(n.Rect),
		// Sin recuadro, que muchos lectores pintan si no se dice nada, y con la marca de
		// imprimir, que pide un PDF/A.
		"Border": pdfArray{int64(0), int64(0), int64(0)}, "F": int64(4),
		"P": pdfRef{Num: doc.paginas[n.Pagina].num},
	}
	if err := n.escribirEn(doc, dict); err != nil {
		return 0, err
	}
	dict["NM"] = nombreNuevo(num, dict)
	e.cuerpos[num-1] = objetoSalida{valor: dict}
	return num, nil
}

// escribirEn pone el destino en el diccionario de un enlace.
func (a AdondeLleva) escribirEn(doc *PDFDoc, dict pdfDict) error {
	if strings.TrimSpace(a.URL) != "" {
		url, ok := direccionDeEnlace(a.URL)
		if !ok {
			return ErrEnlaceImposible
		}
		dict["A"] = pdfDict{"Type": pdfName("Action"), "S": pdfName("URI"), "URI": pdfString(url)}
		dict["Contents"] = cadenaDeTexto(url) // es lo que lee un lector de pantalla
		return nil
	}
	if a.Nombrado != "" {
		t := doc.tablasDeDestinos()
		if !t.tiene(string(a.Nombrado)) {
			return ErrSinDestino
		}
		delete(dict, "Contents")
		dict["Dest"] = t.escrito(string(a.Nombrado))
		return nil
	}
	if a.Destino < 0 || a.Destino >= len(doc.paginas) || doc.paginas[a.Destino].num == 0 {
		return ErrEnlaceImposible
	}
	delete(dict, "Contents")
	p := doc.paginas[a.Destino]
	x, y := p.Ancho, p.Alto
	if inversa, ok := matrizBase(p).inversa(); ok {
		x, y = puntoEn(inversa, 0, 0) // la esquina de arriba a la izquierda, como se ve
	}
	// El 0 es «el zoom que haya».
	dict["Dest"] = pdfArray{pdfRef{Num: p.num}, pdfName("XYZ"), x, y, int64(0)}
	return nil
}

var correoEntero = expresion.Perezosa(`^[^\s@/:]+@[^\s@/:]+\.[^\s@/:]+$`)

// direccionDeEnlace completa lo que se escribe a mano —«www.example.org», «ana@example.org»—
// y lo deja en ASCII, que es lo que admite /URI.
func direccionDeEnlace(s string) (string, bool) {
	s = strings.TrimSpace(s)
	switch {
	case correoEntero.MatchString(s):
		s = "mailto:" + s
	case !strings.Contains(s, ":") && strings.Contains(s, ".") && !strings.ContainsAny(s, " \\"):
		s = "https://" + s
	}
	s, ok := urlSegura(s)
	if !ok {
		return "", false
	}
	var b strings.Builder
	for i := range len(s) {
		if c := s[i]; c <= ' ' || c >= 0x7F || c == '"' || c == '<' || c == '>' {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// --- Las direcciones escritas -----------------------------------------------------

var direccionWeb = patronDeDatos{formas: expresion.Perezosas(`(?i)(?:https?://|www\.)[\p{L}\d\[][^\s<>"«»“”‘’\x{3000}-\x{303F}\x{FF00}-\x{FF0F}\x{FF1A}-\x{FF20}]*`), sinPuntoFinal: true}

// direccionesSinEnlace son las direcciones escritas en el documento que no tienen ya un
// enlace encima.
func (d *PDFDoc) direccionesSinEnlace() []EnlaceNuevo {
	hay := map[int][]Enlace{}
	total := 0
	d.recorrerEnlaces(func(e Enlace, _ sitioDeEnlace) { hay[e.Pagina] = append(hay[e.Pagina], e); total++ })
	var out []EnlaceNuevo
	vistas := map[int]bool{}
	for i := range d.paginas {
		// La misma página dos veces en el árbol lleva los mismos enlaces.
		num := d.paginas[i].num
		if num != 0 && vistas[num] {
			continue
		}
		vistas[num] = true
		for _, n := range d.direccionesDeLaPagina(i) {
			if slices.ContainsFunc(hay[i], func(e Enlace) bool { return seCubren(e.Rect, n.Rect) }) {
				continue
			}
			total++
			if total > maxEnlacesPorDocumento {
				return out
			}
			hay[i] = append(hay[i], Enlace{Rect: n.Rect})
			out = append(out, n)
		}
	}
	return out
}

// puedeLlevarDireccion descarta sin buscar el texto de casi todas las páginas.
func puedeLlevarDireccion(texto string) bool {
	return strings.Contains(texto, "@") || strings.Contains(texto, "://") || strings.Contains(strings.ToLower(texto), "www.")
}

// direccionesEscritas son las de esas páginas que no llevan ya un enlace encima. El visor las
// deja pulsar como si lo llevaran, sin tocar el documento.
func (d *PDFDoc) direccionesEscritas(paginas []int, enlaces []Enlace, hasta plazo) []Enlace {
	var out []Enlace
	for _, i := range paginas {
		if !hasta.queda() {
			break
		}
		for _, n := range d.direccionesDeLaPagina(i) {
			url, _ := direccionDeEnlace(n.URL)
			e := Enlace{Pagina: i, Rect: n.Rect, URL: url, Destino: -1}
			encima := func(o Enlace) bool { return o.Pagina == i && seCubren(o.Rect, e.Rect) }
			if !slices.ContainsFunc(enlaces, encima) && !slices.ContainsFunc(out, encima) && len(out) < maxEnlacesPorDocumento {
				out = append(out, e)
			}
		}
	}
	return out
}

func (d *PDFDoc) direccionesDeLaPagina(i int) []EnlaceNuevo {
	// Lo que dicen los campos y las notas no: el enlace se pondría encima de ellos.
	letras, err := d.letrasDe(i, false)
	if err != nil || len(letras) == 0 {
		return nil
	}
	var out []EnlaceNuevo
	p := sinCorteTrasGuion(pajarDe(letras, renglonesDe(letras), false))
	for _, patron := range []patronDeDatos{direccionWeb, patronesDeDatos["correo"]} {
		for _, r := range patron.buscar(p.runas) {
			escrita := string(p.runas[r[0]:r[1]])
			if _, ok := direccionDeEnlace(escrita); !ok {
				continue
			}
			for _, zona := range zonasDeEnlace(letras, p.letras[r[0]:r[1]]) {
				if sePuedePulsar(zona) {
					out = append(out, EnlaceNuevo{Pagina: i, Rect: zona, AdondeLleva: AdondeLleva{URL: escrita}})
				}
			}
		}
	}
	return out
}

// sinCorteTrasGuion sigue una dirección que se parte tras un guion al final del renglón. El
// guion es suyo: es donde la parten los procesadores de textos, y así la une PDFium.
func sinCorteTrasGuion(p pajar) pajar {
	var out pajar
	for i, r := range p.runas {
		if p.letras[i] < 0 && i > 0 && p.runas[i-1] == '-' {
			continue
		}
		out.runas, out.letras = append(out.runas, r), append(out.letras, p.letras[i])
	}
	return out
}

// zonasDeEnlace son las cajas de unas letras, una por renglón y con algo de aire.
func zonasDeEnlace(letras []letraColocada, suyas []int) [][4]float64 {
	var out [][4]float64
	antes := -1
	for _, i := range suyas {
		if i < 0 {
			continue
		}
		aire := 0.15 * letras[i].tam
		c := letras[i].caja
		c = [4]float64{c[0] - aire/3, c[1] - aire, c[2] + aire/3, c[3] + aire}
		if antes >= 0 && separa(letras[antes], letras[i]) != otroRenglon {
			out[len(out)-1] = unirCajas(out[len(out)-1], c)
		} else {
			out = append(out, c)
		}
		antes = i
	}
	return out
}

// seCubren dice si dos zonas comparten al menos la mitad de la más pequeña.
func seCubren(a, b [4]float64) bool {
	area := func(r [4]float64) float64 { return max(0, r[2]-r[0]) * max(0, r[3]-r[1]) }
	comun := area([4]float64{max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])})
	return comun > 0 && comun >= 0.5*min(area(a), area(b))
}
