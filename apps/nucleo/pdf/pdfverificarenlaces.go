package pdf

import (
	"maps"
	"slices"
)

// maxObjetosIndexados acota el índice de enlaces de la versión firmada. Pasado el
// tope no se admite reescribir un flujo en su sitio: prometer de menos es lo
// barato, y un documento de ese tamaño rellenado así es raro.
const maxObjetosIndexados = 50000

// maxProfEnlaces acota cuánto se baja dentro de un objeto buscando enlaces. Pasado
// el tope el índice no vale: un enlace sin ver sería un uso sin contar.
const maxProfEnlaces = 32

// indiceEnlaces dice, de la versión firmada, qué objetos enlazan a cada uno
// (objeto → los que lo enlazan, uno por enlace). Se construye la primera vez que
// se pide, y solo se pide si hay un flujo reescrito en su sitio que juzgar.
type indiceEnlaces struct {
	hecho bool
	desde map[int][]int
}

// de es el índice, o nil si no se pudo construir: entonces ningún objeto tiene un
// único dueño y no se admite reescribir ninguno.
func (u *indiceEnlaces) de(d *PDFDoc) map[int][]int {
	if !u.hecho {
		u.hecho = true
		u.desde = indexarEnlaces(d)
	}
	return u.desde
}

// indexarEnlaces recorre todos los objetos de la tabla, alcanzables o no: un
// objeto suelto que enlaza el flujo cuenta como uso, que es lo prudente. Por orden
// de número, que es como los escritores llenan los ObjStm: así cada uno se
// descomprime una vez y no una por objeto.
func indexarEnlaces(d *PDFDoc) map[int][]int {
	if len(d.xref) > maxObjetosIndexados {
		return nil
	}
	desde := map[int][]int{}
	for _, num := range slices.Sorted(maps.Keys(d.xref)) {
		o, _ := d.objeto(num)
		if !enlacesEn(o, nil, func(a int, _ []pdfName) { desde[a] = append(desde[a], num) }) {
			return nil
		}
	}
	return desde
}

// enlacesEn llama a f con cada referencia que hay dentro de o y la ruta de claves
// que lleva a ella («[]» en un array). f no debe guardar la ruta: se reutiliza.
// Devuelve false si o es más hondo que maxProfEnlaces.
func enlacesEn(o pdfObj, ruta []pdfName, f func(num int, ruta []pdfName)) bool {
	if len(ruta) > maxProfEnlaces {
		return false
	}
	switch v := o.(type) {
	case pdfRef:
		f(v.Num, ruta)
	case *pdfStream:
		return v == nil || enlacesEn(v.Dict, ruta, f)
	case pdfDict:
		for k, x := range v {
			if !enlacesEn(x, append(ruta, k), f) {
				return false
			}
		}
	case pdfArray:
		for _, x := range v {
			if !enlacesEn(x, append(ruta, "[]"), f) {
				return false
			}
		}
	}
	return true
}

// soloEnlazaEn: todas las referencias a `num` que hay dentro de o están en una de
// esas rutas.
func soloEnlazaEn(o pdfObj, num int, rutas ...[]pdfName) bool {
	fuera := false
	enlacesEn(o, nil, func(a int, ruta []pdfName) {
		if a == num && !slices.ContainsFunc(rutas, func(r []pdfName) bool { return slices.Equal(r, ruta) }) {
			fuera = true
		}
	})
	return !fuera
}

// duenoUnico es el objeto que enlaza a `num` en la versión firmada, si es uno solo
// (puede enlazarlo más de una vez), y su diccionario; si no, nil, que no es el
// widget de ningún campo.
func (k comparador) duenoUnico(desde map[int][]int, num int) (int, pdfDict) {
	quien := desde[num]
	if len(quien) == 0 || slices.ContainsFunc(quien, func(n int) bool { return n != quien[0] }) {
		return 0, nil
	}
	d, _ := k.antes.resolver(pdfRef{Num: quien[0]}).(pdfDict)
	return quien[0], d
}

var (
	rutasApariencia = [][]pdfName{{"AP", "N"}, {"AP", "R"}, {"AP", "D"}}
	rutasDelAP      = [][]pdfName{{"N"}, {"R"}, {"D"}}
)

// aparienciaDeCampo dice si el flujo `num`, reescrito en su sitio después de
// firmar, es el dibujo (/AP /N, /R o /D) de un campo que se puede rellenar y nada
// más lo usa en la versión firmada, y devuelve el nombre del campo.
//
// iText 7 rellena así (DSS1376-rev_n-*.pdf, de las pruebas de DSS): cambia la /V
// y reescribe el dibujo en el mismo objeto en vez de crear otro. Es lo que admite
// pyHanko, con sus mismas condiciones. Si el flujo lo usara también una página u
// otra anotación, reescribirlo cambiaría lo que se ve fuera del campo; y el /AP,
// si es un objeto aparte, tiene que ser solo de ese widget. Las casillas y los
// radios (con /AS) eligen entre dibujos que ya estaban: no reescriben ninguno.
func (k comparador) aparienciaDeCampo(num int) (string, bool) {
	desde := k.enlaces.de(k.antes)
	ap, widget := k.duenoUnico(desde, num)
	if !soloEnlazaEn(widget, num, rutasApariencia...) {
		// El /AP es un objeto aparte, que enlaza el flujo, y cuelga de un widget.
		if !soloEnlazaEn(widget, num, rutasDelAP...) {
			return "", false
		}
		if _, widget = k.duenoUnico(desde, ap); !soloEnlazaEn(widget, ap, []pdfName{"AP"}) {
			return "", false
		}
	}
	if _, conEstado := widget["AS"]; conEstado {
		return "", false
	}
	return k.campoRellenable(widget)
}

// datoQueNoSePinta dice si, en la versión firmada, el objeto `num` lo enlazaba un
// solo objeto y solo bajo una de esas claves: el /Metadata (XMP) de algo, el /DSS
// del catálogo o el /VRI del /DSS. Son datos que ningún lector pinta, y por eso se
// pueden reescribir en su sitio después de firmar.
//
// Se mira en la versión firmada, y no en lo que el objeto nuevo dice de sí mismo
// (/Type /DSS) ni en adónde apunta el catálogo nuevo: los dos los escribe quien
// cambia el documento. Así entraban los ataques de sombra (dss-2236/hide.pdf, de
// las pruebas de DSS): la imagen que tapaba la página, reescrita con /Type
// /Metadata, o el contenido de la página con el /DSS del catálogo apuntando a él.
// Es lo que hace pyHanko.
func (k comparador) datoQueNoSePinta(num int, claves ...pdfName) bool {
	_, d := k.duenoUnico(k.enlaces.de(k.antes), num)
	rutas := make([][]pdfName, 0, len(claves))
	for _, c := range claves {
		rutas = append(rutas, []pdfName{c})
	}
	return d != nil && soloEnlazaEn(d, num, rutas...)
}
