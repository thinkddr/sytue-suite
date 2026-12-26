// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Las etiquetas de un PDF, como las lee el motor (`pdfaccesible.go`): aquí se recorren y se
// dice adónde va cada cosa al moverla. Es la mitad sin interfaz de `accesibilidad.ts`.

type elementoAccesible = motor.ElementoAccesible

// problemasAccesibles es lo que el motor dice que falta, en el orden en que se enseña.
var problemasAccesibles = []struct{ codigo, clave string }{
	{"sinTitulo", "pdf.access.noTitle"},
	{"sinIdioma", "pdf.archive.noLang"},
	{"lecturaProhibida", "pdf.access.noReading"},
	{"paginaSinTexto", "pdf.access.imageOnly"},
	{"textoIlegible", "pdf.access.illegible"},
	{"imagenSinAlternativo", "pdf.archive.noAltText"},
	{"campoSinNombre", "pdf.access.fieldName"},
	{"contenidoSinEtiquetar", "pdf.access.unmarked"},
	{"anotacionSinEtiquetar", "pdf.access.unmarkedAnnots"},
	{"sinOrdenDeTabulador", "pdf.access.tabOrder"},
	{"tituloSaltado", "pdf.access.heading"},
	{"tablaMalFormada", "pdf.access.table"},
	{"tablaSinCabecera", "pdf.access.tableHeader"},
	{"tablaIrregular", "pdf.access.tableRows"},
	{"listaMalFormada", "pdf.access.list"},
	{"sinMarcadores", "pdf.access.noBookmarks"},
}

// nombresDeEtiqueta son los que se dicen de cada tipo; de los demás, su etiqueta tal cual.
var nombresDeEtiqueta = map[string]string{
	"P": "group.paragraph", "H1": "style.h1", "H2": "style.h2", "H3": "style.h3", "H4": "style.h4", "H5": "style.h5", "H6": "style.h6",
	"BlockQuote": "style.quote", "Caption": "pdf.access.type.caption", "Code": "scripts.code", "Figure": "group.image",
	"Formula": "cf.formula", "Note": "pdf.access.type.note", "Div": "pdf.access.type.group", "Table": "settings.table",
	"TR": "common.row", "TH": "pdf.access.type.headerCell", "TD": "mobile.cell", "L": "smartart.list", "LI": "pdf.access.type.listItem",
	"Link": "group.link", "Form": "common.field", "Annot": "drawing.comment.label", "TOC": "group.index", "Document": "pdf.access.type.document",
}

var (
	// etiquetasSueltas son las que puede llevar un trozo suelto. Una celda solo es de
	// encabezado o no.
	etiquetasSueltas = strings.Fields("P H1 H2 H3 H4 H5 H6 BlockQuote Caption Code Figure Formula Note Div")
	etiquetasDeCelda = []string{"TH", "TD"}
	// atadas no salen de lo que las lleva, y soloLoSuyo no admite dentro otra cosa.
	atadas     = strings.Fields("Document TR TH TD THead TBody TFoot LI Lbl LBody TOCI")
	soloLoSuyo = strings.Fields("Table TR THead TBody TFoot L TOC")
	// queJuntan son las que solo juntan a otras: en la página se enseña lo que llevan.
	queJuntan = strings.Fields("Document DocumentFragment Part Art Sect Div NonStruct Private")
)

// etiquetasPara es qué se le puede poner, con la suya entre ellas.
func etiquetasPara(e elementoAccesible) []string {
	switch {
	case e.Fijo:
		return []string{e.Tipo}
	case slices.Contains(etiquetasDeCelda, e.Tipo):
		return etiquetasDeCelda
	case slices.Contains(etiquetasSueltas, e.Tipo):
		return etiquetasSueltas
	}
	return append([]string{e.Tipo}, etiquetasSueltas...)
}

func seDescribe(e elementoAccesible) bool { return e.Tipo == "Figure" || e.Tipo == "Formula" }

// finDe es dónde acaba lo que lleva dentro el i.
func finDe(els []elementoAccesible, i int) int {
	j := i + 1
	for j < len(els) && els[j].Prof > els[i].Prof {
		j++
	}
	return j
}

// padreDe es el que lo lleva, o -1.
func padreDe(els []elementoAccesible, i int) int {
	if i < 0 {
		return -1
	}
	for j := i - 1; j >= 0; j-- {
		if els[j].Prof < els[i].Prof {
			return j
		}
	}
	return -1
}

// hermanoDe es el de antes o el de después que cuelga de lo mismo, o -1.
func hermanoDe(els []elementoAccesible, i, sentido int) int {
	if sentido > 0 {
		if j := finDe(els, i); j < len(els) && els[j].Prof == els[i].Prof {
			return j
		}
		return -1
	}
	for j := i - 1; j >= 0 && els[j].Prof >= els[i].Prof; j-- {
		if els[j].Prof == els[i].Prof {
			return j
		}
	}
	return -1
}

// queDice es lo que dice un elemento o, si nada, lo de los que lleva: con unos pocos basta
// para saber cuál es.
func queDice(els []elementoAccesible, i int) string {
	if i < 0 || i >= len(els) {
		return ""
	}
	if t := cmp.Or(els[i].Alt, els[i].Texto); t != "" {
		return strings.Join(strings.Fields(t), " ")
	}
	var todo []string
	largo := 0
	for _, x := range els[i+1 : min(finDe(els, i), i+40)] {
		if largo > 80 {
			break
		}
		t := strings.Fields(cmp.Or(x.Alt, x.Texto))
		todo, largo = append(todo, t...), largo+len(strings.Join(t, " "))
	}
	return strings.Join(todo, " ")
}

// destinoDe es al lado de cuál va un elemento al moverlo, y dónde queda.
type destinoDe struct {
	junto int
	donde string
	// sitio es el que tendrá en la lista.
	sitio int
}

// haciaDonde es adónde va el i al subirlo (-1) o bajarlo (1): al lado del hermano y, si no
// hay, de lo que lo lleva.
func haciaDonde(inf *motor.InformeDeAccesibilidad, i, sentido int) (destinoDe, bool) {
	els := inf.Elementos
	if i < 0 || els[i].Tipo == "Document" {
		return destinoDe{}, false
	}
	hasta := finDe(els, i)
	junto := hermanoDe(els, i, sentido)
	if junto < 0 {
		// Detrás del último que se dice puede haber más.
		if sentido > 0 && inf.Recortado && hasta == len(els) {
			return destinoDe{}, false
		}
		junto = padreDe(els, i)
		abuelo := padreDe(els, junto)
		if abuelo < 0 || slices.Contains(atadas, els[i].Tipo) || slices.Contains(soloLoSuyo, els[abuelo].Tipo) {
			return destinoDe{}, false
		}
	}
	if sentido < 0 {
		return destinoDe{junto, "delante", junto}, true
	}
	return destinoDe{junto, "detras", finDe(els, junto) - (hasta - i)}, true
}

// junta dice si solo junta a los que lleva.
func junta(els []elementoAccesible, i int) bool {
	return slices.Contains(queJuntan, els[i].Tipo) && finDe(els, i) > i+1
}

// puedeSerAdorno: una celda no, o su fila dejaría de cuadrar; un apartado entero tampoco: de
// un clic se perdería todo lo que lleva. Ni lo que lleva un enlace o un campo.
func puedeSerAdorno(els []elementoAccesible, i int) bool {
	return !els[i].Interactivo && !slices.Contains(etiquetasDeCelda, els[i].Tipo) && !junta(els, i)
}

// bloque es uno de primer nivel en una página.
type bloque struct {
	i int
	// n es por dónde va en la lectura de esa página, desde uno.
	n    int
	caja Rect
}

// bloquesPorPagina son los de primer nivel de cada página (desde 0), en el orden en que se
// leen. Una tabla o una lista que sigue en otra página está también en ella.
func bloquesPorPagina(els []elementoAccesible) map[int][]bloque {
	out := map[int][]bloque{}
	ocupa := func(i int, e elementoAccesible) {
		if e.Pagina < 0 {
			return
		}
		suyos := out[e.Pagina]
		if k := len(suyos) - 1; k >= 0 && suyos[k].i == i {
			a, b := suyos[k].caja, e.Caja
			suyos[k].caja = Rect{min(a[0], b[0]), min(a[1], b[1]), max(a[2], b[2]), max(a[3], b[3])}
			return
		}
		out[e.Pagina] = append(suyos, bloque{i: i, n: len(suyos) + 1, caja: e.Caja})
	}
	for i := 0; i < len(els); {
		if junta(els, i) {
			i++
			continue
		}
		hasta := finDe(els, i)
		ocupa(i, els[i])
		for _, x := range els[i+1 : hasta] {
			if x.Pagina != els[i].Pagina {
				ocupa(i, x)
			}
		}
		i = hasta
	}
	return out
}

// sitioDeElemento es por lo que se le reconoce cuando el documento se vuelve a leer: los ID
// cambian al mover o quitar otro.
type sitioDeElemento struct {
	pagina int
	caja   Rect
	tipo   string
}

func sitioDe(e elementoAccesible) sitioDeElemento {
	return sitioDeElemento{e.Pagina, e.Caja, e.Tipo}
}

// buscarSitio es el que está ahora en ese sitio, o -1; si hay varios, el más cercano a `cerca`.
func buscarSitio(els []elementoAccesible, s sitioDeElemento, cerca int) int {
	mejor := -1
	for i, e := range els {
		if sitioDe(e) == s && (mejor < 0 || abs(i-cerca) < abs(mejor-cerca)) {
			mejor = i
		}
	}
	return mejor
}

func abs(n int) int { return max(n, -n) }

// ---- El idioma del documento ----

type idiomaDeDocumento struct{ codigo, nombre string }

// idiomasDeDocumento son los que se ofrecen, por su nombre en su lengua, y delante el que el
// documento declara si no es de ellos («es-MX»).
func idiomasDeDocumento(suyo string) []idiomaDeDocumento {
	todos := make([]idiomaDeDocumento, 0, 3+len(i18n.Locales))
	todos = append(todos, idiomaDeDocumento{"ca", nombresOCR["cat"]}, idiomaDeDocumento{"eu", nombresOCR["eus"]}, idiomaDeDocumento{"gl", nombresOCR["glg"]})
	for _, l := range i18n.Locales {
		todos = append(todos, idiomaDeDocumento{string(l), i18n.Names[l]})
	}
	orden := collate.New(language.Und)
	slices.SortFunc(todos, func(a, b idiomaDeDocumento) int { return orden.CompareString(a.nombre, b.nombre) })
	if suyo == "" || slices.ContainsFunc(todos, func(x idiomaDeDocumento) bool { return x.codigo == suyo }) {
		return todos
	}
	nombre := suyo
	base, _, _ := strings.Cut(strings.ToLower(suyo), "-")
	if k := slices.IndexFunc(todos, func(x idiomaDeDocumento) bool { return x.codigo == base }); k >= 0 {
		nombre = todos[k].nombre + " (" + suyo + ")"
	}
	return append([]idiomaDeDocumento{{suyo, nombre}}, todos...)
}

// nombreEnSuLengua es cómo se llama ese idioma: «Deutsch (de-DE)».
func nombreEnSuLengua(codigo string) string {
	todos := idiomasDeDocumento(codigo)
	return todos[slices.IndexFunc(todos, func(x idiomaDeDocumento) bool { return x.codigo == codigo })].nombre
}

// nombreDeEtiqueta es cómo se llama ese tipo en la lengua de la pantalla.
func nombreDeEtiqueta(tipo string, t func(string, i18n.Vars) string) string {
	if clave := nombresDeEtiqueta[tipo]; clave != "" {
		return t(clave, nil)
	}
	return tipo
}

// rotuloDeBloque es «3. Párrafo»: el de una caja de la página.
func rotuloDeBloque(n int, tipo string) string { return strconv.Itoa(n) + ". " + tipo }
