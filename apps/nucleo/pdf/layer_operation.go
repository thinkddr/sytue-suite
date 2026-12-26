// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// LAS CAPAS QUE SE SUPERPONEN A CADA PÁGINA: marca de agua, fondo, numeración
// —corriente o Bates— y encabezado o pie.
//
// Vivían en el servicio de Docs (`aplicarCapa` de `pdfpages.go`), así que solo el
// servidor sabía componerlas: con el Drive en la bóveda (ADR 0086) el estudio del
// navegador y la app nativa no podían poner un sello ni numerar un PDF que el
// servidor no ve. Ahora la composición es del motor, y el servicio, la sesión del
// dispositivo (`DeviceSession.Pages`) y la fachada local de las apps nativas
// llaman a la MISMA función con los mismos campos que `/pdf/pages`.

// MaxLayerText acota el texto de una capa: se dibuja en CADA página, y una cadena
// de un megabyte daría un fichero absurdo.
const MaxLayerText = 500

// layerOperations son las `op` de `/pdf/pages` que superponen texto.
var layerOperations = []string{"marca-agua", "fondo", "numerar", "bates", "encabezado", "pie"}

// quitarCapas es la `op` que quita las que nombre `capas` (CapasPuestas).
const quitarCapas = "quitar-capas"

// IsLayerOperation dice si `op` superpone una capa o las quita (y no reordena páginas).
func IsLayerOperation(op string) bool {
	op = strings.TrimSpace(op)
	return op == quitarCapas || slices.Contains(layerOperations, op)
}

// LayerFields son los campos que lee ApplyLayerOperation. Todos menos `texto` —o, con un
// fichero, `nombre`— se pueden omitir: cada operación tiene los suyos por defecto.
//
//   - posicion: una de las seis de LayerPosition; una marca de agua y un fondo con texto van en
//     diagonal, y con un fichero, además, en el centro («centro»).
//   - desde y digitos: por qué número se empieza y con cuántas cifras (numerar y bates).
//   - tamano, en puntos, y opacidad, de 1 a 100.
//   - nombre: el del fichero, que es lo que se lee en la lista de las puestas.
//   - hoja: si es un PDF, qué página suya se pone. escala: qué tanto por ciento de la página
//     ocupa, o EscalaDePagina, que la ajusta a ella. giro: grados en el sentido del reloj.
//   - paginas: en cuáles se pone; vacío, en todas.
//   - capa: el nombre de la capa del documento a la que va, que es la que ya se llame así o una
//     nueva; vacío, no es de ninguna y se ve siempre.
//   - sustituye: la que ya está puesta y se cambia por esta.
//   - capas: las que quita `quitar-capas`, separadas por comas, o `todas`.
var LayerFields = append(slices.Clone(layerSettings), "hoja", "paginas", "capa", "sustituye", "capas")

// textLayerSettings y fileLayerSettings son los que se guardan con la capa, para rellenar el
// diálogo al cambiarla. En qué páginas está se mira en las páginas.
var (
	textLayerSettings = []string{"texto", "posicion", "desde", "digitos", "tamano", "opacidad"}
	fileLayerSettings = []string{"nombre", "posicion", "escala", "giro", "opacidad"}
	layerSettings     = append(slices.Clone(textLayerSettings), "nombre", "escala", "giro")
)

// ApplyLayerOperation superpone la capa `op` a las páginas de `doc` con los
// campos de `/pdf/pages` (LayerFields). file es la imagen o el PDF con que se hace, en vez de
// con un texto; al cambiar una hecha así, sin él se queda el que tenía. Reescribe el documento,
// así que uno firmado pide antes la confirmación de invalidar sus firmas
// (`pdf_invalidates_signatures`), como organizar páginas.
func ApplyLayerOperation(op string, doc *PDFDoc, fields map[string]string, file []byte) ([]byte, error) {
	op = strings.TrimSpace(op)
	if !IsLayerOperation(op) {
		return nil, inputError(fmt.Sprintf("Unknown op: %q.", op))
	}
	text := strings.TrimSpace(fields["texto"])
	if len([]rune(text)) > MaxLayerText {
		return nil, inputError(fmt.Sprintf("The text is too long (maximum %d characters).", MaxLayerText))
	}
	if op == quitarCapas {
		return quitarCapasDesdeCampos(doc, strings.TrimSpace(fields["capas"]))
	}
	if err := MayBeRewritten(doc); err != nil {
		return nil, err
	}
	var fuera *capasFuera
	var cambiada serieDeCapa
	if id := strings.TrimSpace(fields["sustituye"]); id != "" {
		var err error
		if fuera, err = doc.capasQueSobran([]string{id}); err != nil {
			return nil, err
		}
		cambiada = *fuera.series[0]
	}
	var capa CapaTexto
	var err error
	settings := textLayerSettings
	_, admite := capasConFichero[op]
	if file != nil || admite && text == "" && cambiada.contenido != nil {
		settings = fileLayerSettings
		capa, err = fileLayerFromFields(op, file, cambiada.contenido, doc, fields)
	} else {
		capa, err = layerFromFields(op, text, doc, fields)
	}
	if err != nil {
		return nil, err
	}
	if capa.grupo, err = nombreDeGrupo(fields["capa"]); err != nil {
		return nil, err
	}
	capa.campos = map[string]string{"op": op}
	for _, k := range settings {
		if v := strings.TrimSpace(fields[k]); v != "" {
			capa.campos[k] = v
		}
	}
	if capa.fichero != nil && capa.campos["nombre"] == "" {
		capa.campos["nombre"] = cmp.Or(cambiada.campos["nombre"], LayerFile)
	}
	capa.numeros = mismosNumeros(op, capa, cambiada, doc.NumPaginas())
	return superponerTexto(doc, capa, fuera)
}

func quitarCapasDesdeCampos(doc *PDFDoc, pedidas string) ([]byte, error) {
	ids := strings.Split(pedidas, ",")
	if pedidas == "todas" {
		ids = nil
		for _, c := range doc.CapasPuestas() {
			ids = append(ids, c.ID)
		}
		if len(ids) == 0 {
			return nil, &OperationFailure{Status: 422, Code: "pdf_layers_none", Message: "The document has no watermarks, backgrounds, headers, footers or numbers of ours."}
		}
	}
	if err := MayBeRewritten(doc); err != nil {
		return nil, err
	}
	return QuitarCapasPDF(doc, ids)
}

// SiguienteBates es el número que le toca a la primera hoja del documento que siga a doc, si
// a este se le pone esa numeración: un expediente de varios ficheros va seguido. "" en
// cualquier otra operación.
func SiguienteBates(op string, doc *PDFDoc, fields map[string]string) string {
	if strings.TrimSpace(op) != "bates" {
		return ""
	}
	desde, err := ParseOptionalInteger(fields["desde"], 1, maxNumeroDeCapa)
	if err != nil {
		return ""
	}
	paginas, err := optionalPages(fields["paginas"], doc)
	if err != nil {
		return ""
	}
	numeradas := slices.Compact(slices.Sorted(slices.Values(todasSiNada(doc, paginas))))
	return strconv.Itoa(desde + len(numeradas))
}

// mismosNumeros son los que cada página lleva ya, si se cambia una numeración Bates sin tocar
// por cuál empieza ni en qué páginas va. El número identifica la hoja en el expediente:
// contarlos otra vez daría a una hoja el de otra si entre medias se quitó o se movió alguna.
func mismosNumeros(op string, capa CapaTexto, s serieDeCapa, total int) map[int]int {
	if op != "bates" || s.clase != op || strconv.Itoa(max(capa.Desde, 1)) != s.campos["desde"] {
		return nil
	}
	paginas := capa.SoloPaginas
	if len(paginas) == 0 {
		for i := range total {
			paginas = append(paginas, i)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(paginas)), s.paginas) {
		return nil
	}
	return s.numeros
}

// capasDeSerie es cada operación sin tocar nada: las de las funciones de producto de
// pdfoverlay.go.
var capasDeSerie = map[string]CapaTexto{
	"marca-agua": capaMarcaDeAgua,
	"fondo":      capaFondo,
	"numerar":    {Posicion: CapaInferiorCen, Tamano: 9},
	"bates":      {Posicion: CapaInferiorDer, Tamano: 9, Digitos: 6, Desde: 1},
	"encabezado": {Posicion: CapaSuperiorCen, Tamano: 10},
	"pie":        {Posicion: CapaInferiorCen, Tamano: 10},
}

const maxNumeroDeCapa = 1_000_000_000

// maxTamanoDeCapa es el cuerpo más grande que se puede pedir, en puntos: ocho centímetros y
// medio de alto. En una hoja donde no quepa se achica igual (tamanoDeCapa).
const maxTamanoDeCapa = 240

func layerFromFields(op, text string, doc *PDFDoc, fields map[string]string) (CapaTexto, error) {
	capa := capasDeSerie[op]
	capa.Texto = text
	numera := op == "numerar" || op == "bates"
	if !numera && text == "" {
		return capa, inputError("The text to be written is missing.")
	}
	switch {
	case op == "bates":
		capa.Texto = text + "{pagina}"
	case numera && text == "":
		capa.Texto = "{pagina} / {total}"
	case numera && !strings.Contains(text, "{pagina}"):
		// El diálogo lo llama «prefijo»: sin esto, «Pág.» se escribía en todas, sin número.
		capa.Texto = text + " {pagina}"
	}
	if capa.Posicion != CapaDiagonal && strings.TrimSpace(fields["posicion"]) != "" {
		if pos := LayerPosition(fields["posicion"]); op == "numerar" || op == "bates" || mismaBanda(pos, capa.Posicion) {
			capa.Posicion = pos
		}
	}
	var err error
	if numera {
		if capa.Desde, err = ParseOptionalInteger(fields["desde"], capa.Desde, maxNumeroDeCapa); err != nil {
			return capa, err
		}
		if capa.Digitos, err = ParseOptionalInteger(fields["digitos"], capa.Digitos, 12); err != nil {
			return capa, err
		}
	}
	if capa.Tamano, err = porcentaje(fields["tamano"], capa.Tamano, 4, maxTamanoDeCapa); err != nil {
		return capa, err
	}
	// Quien elige páginas y dice por qué número empezar quiere que la PRIMERA de ellas lo
	// lleve: «de la 3 en adelante, desde el 1». Bates cuenta siempre seguido.
	capa.Correlativo = op == "bates" || numera && strings.TrimSpace(fields["desde"]) != ""
	err = capa.opacidadYPaginas(doc, fields)
	return capa, err
}

// opacidadYPaginas lee lo que se elige igual en un texto y en un fichero.
func (c *CapaTexto) opacidadYPaginas(doc *PDFDoc, fields map[string]string) error {
	opacidad, err := porcentaje(fields["opacidad"], 100*c.Opacidad, 1, 100)
	if err != nil {
		return err
	}
	c.Opacidad = opacidad / 100
	c.SoloPaginas, err = optionalPages(fields["paginas"], doc)
	return err
}

// mismaBanda dice si las dos posiciones están arriba, o las dos abajo: un encabezado no se
// pone al pie.
func mismaBanda(a, b PosicionCapa) bool {
	arriba := func(p PosicionCapa) bool { return strings.HasPrefix(string(p), "superior-") }
	return arriba(a) == arriba(b)
}

// LayerPosition traduce el nombre de posición que manda el cliente. Uno
// desconocido cae en el pie centrado en vez de dar error: es una preferencia
// estética, y fallar por ella tiraría el trabajo entero.
func LayerPosition(s string) PosicionCapa {
	switch strings.TrimSpace(s) {
	case "superior-izquierda":
		return CapaSuperiorIzq
	case "superior-centro":
		return CapaSuperiorCen
	case "superior-derecha":
		return CapaSuperiorDer
	case "inferior-izquierda":
		return CapaInferiorIzq
	case "inferior-derecha":
		return CapaInferiorDer
	default:
		return CapaInferiorCen
	}
}
