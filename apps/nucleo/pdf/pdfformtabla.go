// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/validation"
)

// LOS DATOS DE MUCHOS FORMULARIOS EN UNA HOJA, Y AL REVÉS.
//
// «Reunir» saca de unos PDF rellenados una fila por documento y una columna por campo;
// «repartir» hace de un formulario y una hoja un PDF relleno por fila. Las dos son puras:
// entran bytes y salen bytes, y no se guarda nada.

const (
	// MaxFormulariosReunidos y MaxFilasDeDatos acotan lo que se hace de una vez.
	MaxFormulariosReunidos = 500
	MaxFilasDeDatos        = 500
	// MaxHojaDeDatosBytes es el tope del CSV que se reparte.
	MaxHojaDeDatosBytes = 5 << 20
	// maxInformeDeDatos es lo que puede ocupar el informe: viaja en una cabecera.
	maxInformeDeDatos = 6 << 10
	// Las operaciones de ApplyFormSheet.
	ReunirDatos   = "reunir"
	RepartirDatos = "repartir"
	MirarHoja     = "mirar-hoja"
)

// reNumeroDeHoja es un número que una hoja de cálculo guarda sin perder nada: tiene quince
// cifras exactas.
var reNumeroDeHoja = expresion.Perezosa(`^-?\d{1,12}([.,]\d{1,3})?$|^-?\d{1,9}([.,]\d{1,6})?$`)

// FicheroSuelto es un fichero que llega sin abrir: un PDF con contraseña entre los que se
// reúnen se cuenta, y no para los demás.
type FicheroSuelto struct {
	Nombre string
	Datos  []byte
}

// InformeDeDatos es lo que hay que contar después: lo que entró y lo que no.
type InformeDeDatos struct {
	// Documentos son las filas escritas al reunir y los PDF hechos al repartir; Campos, las
	// columnas con datos; Filas, las que traía la hoja.
	Documentos int `json:"documentos"`
	Campos     int `json:"campos"`
	Filas      int `json:"filas,omitempty"`
	// Omitidos son los PDF que no dan ninguna fila.
	Omitidos []DocumentoOmitido `json:"omitidos,omitempty"`
	// Rechazados son los datos que el formulario no admite.
	Rechazados []DatoRechazado `json:"rechazados,omitempty"`
	// Sobrantes son las columnas que no son de ningún campo que se rellene.
	Sobrantes []string `json:"sobrantes,omitempty"`
	// Mas es cuántas entradas no caben en el informe.
	Mas int `json:"mas,omitempty"`
}

// DocumentoOmitido es un PDF sin fila y por qué: un código de DescribeReadError, o
// `pdf_no_fields`.
type DocumentoOmitido struct {
	Nombre string `json:"nombre"`
	Motivo string `json:"motivo"`
}

// Motivos por los que un dato de la hoja no entra.
const (
	NoCumpleFormato = "formato" // lo dice el propio formulario
	NoEsOpcion      = "opcion"  // no es ninguna de sus opciones
	NoCabe          = "largo"   // más letras de las que admite
)

// DatoRechazado es un campo que no se ha rellenado, y en qué filas de la hoja: «2-5,9»,
// contadas como en ella (la 1 es la de los nombres).
type DatoRechazado struct {
	Campo  string `json:"campo"`
	Filas  string `json:"filas"`
	Motivo string `json:"motivo"`
	// Aviso es lo que dice el formulario, con sus palabras (CampoRechazado).
	Aviso string `json:"aviso,omitempty"`

	filas []int
}

// FormSheetFields son los campos que lee ApplyFormSheet.
var FormSheetFields = []string{"op", "clave", "idioma", "formato", "fichero", "firmado", "columna", "unir", "invalidar_firmas"}

// ApplyFormSheet hace las dos. Al reunir, files son los PDF; al repartir, el formulario, y
// data la hoja. Campos: `clave` (la contraseña de los PDF), `idioma` (el de quien la pide),
// `formato` (csv o xlsx), los rótulos `fichero` y `firmado`; y al repartir, `columna` (la que
// da nombre a cada PDF; vacía, un número) y `unir` (`1`, uno solo con todas las filas).
// `mirar-hoja` solo dice lo que trae la hoja: sus columnas, sus filas y las que sobran.
func ApplyFormSheet(ctx context.Context, fields map[string]string, files []FicheroSuelto, data []byte) (FormOperationResult, error) {
	switch op := strings.TrimSpace(fields["op"]); op {
	case ReunirDatos:
		return reunirDatos(ctx, fields, files)
	case RepartirDatos, MirarHoja:
		if len(files) != 1 {
			return FormOperationResult{}, inputError("Send a single PDF.")
		}
		doc, err := LeerPDFConClave(files[0].Datos, fields["clave"])
		if err != nil {
			failure := DescribeReadError(err, files[0].Nombre)
			return FormOperationResult{}, &OperationFailure{Status: 400, Code: failure.Code, Message: failure.Message}
		}
		if v := fields["invalidar_firmas"]; v == "1" || v == "true" {
			doc.PermitirInvalidarFirmas()
		}
		return repartirDatos(ctx, doc, files[0].Nombre, fields, data)
	default:
		return FormOperationResult{}, inputError(fmt.Sprintf("%q is not a valid operation. Use reunir, repartir or mirar-hoja.", op))
	}
}

// IsFormSheet says whether an operation of `/pdf/form` goes through ApplyFormSheet.
func IsFormSheet(op string) bool {
	op = strings.TrimSpace(op)
	return op == ReunirDatos || op == RepartirDatos || op == MirarHoja
}

// --- Reunir ------------------------------------------------------------------

func reunirDatos(ctx context.Context, fields map[string]string, files []FicheroSuelto) (FormOperationResult, error) {
	if len(files) == 0 {
		return FormOperationResult{}, inputError("Send at least one PDF.")
	}
	if len(files) > MaxFormulariosReunidos {
		return FormOperationResult{}, hojaInservible("pdf_too_many_documents",
			fmt.Sprintf("Send up to %d PDFs.", MaxFormulariosReunidos), map[string]string{"max": strconv.Itoa(MaxFormulariosReunidos)})
	}
	informe := &InformeDeDatos{}
	titulos := []string{cmp.Or(fields["fichero"], "File")}
	columna := map[string]int{}
	var filas [][]celdaDeHoja
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return FormOperationResult{}, err
		}
		nombre := UploadedDocumentName(f.Nombre)
		campos, motivo := camposConDatos(f.Datos, fields["clave"])
		if motivo != "" {
			informe.Omitidos = append(informe.Omitidos, DocumentoOmitido{Nombre: nombre, Motivo: motivo})
			continue
		}
		fila := make([]celdaDeHoja, len(titulos), len(titulos)+len(campos))
		fila[0].texto = nombre
		for _, c := range campos {
			k, hay := columna[c.Nombre]
			if !hay {
				k = len(titulos)
				columna[c.Nombre] = k
				titulos = append(titulos, c.Nombre)
				fila = append(fila, celdaDeHoja{})
			}
			fila[k] = c.enHoja(fields["firmado"])
		}
		filas = append(filas, fila)
	}
	informe.Documentos, informe.Campos = len(filas), len(titulos)-1
	result := FormOperationResult{Report: informe}
	var err error
	if fields["formato"] == "xlsx" {
		if len(titulos) > maxColumnasDeHoja {
			return FormOperationResult{}, inputError(fmt.Sprintf("The files have more than %d fields between them.", maxColumnasDeHoja))
		}
		result.ContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		result.Data, err = hojaXLSX(titulos, filas)
	} else {
		result.ContentType = "text/csv; charset=utf-8"
		result.Data, err = hojaCSV(titulos, filas, fields["idioma"])
	}
	return result, err
}

// camposConDatos son los campos de un PDF que van en la hoja, o por qué no da ninguna fila.
func camposConDatos(datos []byte, clave string) ([]CampoFormulario, string) {
	doc, err := LeerPDFConClave(datos, clave)
	if err != nil {
		return nil, DescribeReadError(err, "").Code
	}
	campos := slices.DeleteFunc(doc.CamposDelFormulario(), func(c CampoFormulario) bool { return c.Tipo == CampoBoton || c.Codigo != nil || c.Nombre == "" })
	if len(campos) == 0 {
		return nil, "pdf_no_fields"
	}
	return campos, ""
}

// celdaDeHoja es el valor de un campo; esNumero, si el formulario lo trata como tal, y entonces
// lleva punto decimal.
type celdaDeHoja struct {
	texto    string
	esNumero bool
}

// enHoja es lo que dice el campo en la hoja: una casilla, su estado; una lista, lo que se ve;
// una firma, si está.
func (c CampoFormulario) enHoja(firmado string) celdaDeHoja {
	switch c.Tipo {
	case CampoFirma:
		if c.Firma != nil && c.Firma.Firmado {
			return celdaDeHoja{texto: cmp.Or(firmado, "Signed")}
		}
		return celdaDeHoja{}
	case CampoCasilla:
		// Sin marcar no es lo mismo que no estar en ese documento.
		if c.valorCrudo == "" || c.valorCrudo == "Off" {
			return celdaDeHoja{texto: "Off"}
		}
		return celdaDeHoja{texto: c.exportado(c.valorCrudo)}
	case CampoTexto:
		if p, ok := pulsacionDeAcrobat(c.pulsacion); c.esDeNumero() && reNumeroDeHoja.MatchString(c.Valor) && (!ok || p.cumple(c.Valor)) {
			return celdaDeHoja{texto: strings.Replace(c.Valor, ",", ".", 1), esNumero: true}
		}
	case CampoOpcion, CampoLista, CampoDesplegable, CampoBoton:
	}
	return celdaDeHoja{texto: c.Valor}
}

// esDeNumero dice si el formulario trata el campo como un número: un código postal o un
// teléfono son texto aunque solo lleven cifras.
func (c CampoFormulario) esDeNumero() bool {
	return c.Cuenta != nil || c.Formato != nil && (c.Formato.Clase == "numero" || c.Formato.Clase == "porcentaje")
}

// comaDecimal dice si en ese idioma los números llevan coma decimal, y entonces las hojas de
// cálculo separan las celdas de un CSV con punto y coma.
func comaDecimal(idioma string) bool {
	idioma, _, _ = strings.Cut(idioma, "-")
	return idioma != "" && idioma != "en" && idioma != "ga" && idioma != "mt"
}

// hojaCSV es la hoja en UTF-8 con BOM, sin nada que se ejecute al abrirla.
func hojaCSV(titulos []string, filas [][]celdaDeHoja, idioma string) ([]byte, error) {
	b := bytes.NewBufferString("\ufeff")
	w := csv.NewWriter(b)
	coma := comaDecimal(idioma)
	if coma {
		w.Comma = ';'
	}
	linea := make([]string, len(titulos))
	for i, t := range titulos {
		linea[i] = validation.CSVSafe(t)
	}
	_ = w.Write(linea)
	for _, fila := range filas {
		for i := range linea {
			linea[i] = ""
			if i >= len(fila) {
				continue
			}
			switch c := fila[i]; {
			case !c.esNumero:
				linea[i] = validation.CSVSafe(c.texto)
			case coma:
				linea[i] = strings.Replace(c.texto, ".", ",", 1) // «12.5» se abriría como una fecha
			default:
				linea[i] = c.texto
			}
		}
		_ = w.Write(linea)
	}
	w.Flush()
	return b.Bytes(), w.Error()
}

// --- Repartir ----------------------------------------------------------------

func hojaInservible(code, message string, params map[string]string) error {
	return &OperationFailure{Status: 422, Code: code, Message: message, Params: params}
}

// repartirDatos hace un PDF por fila; con `mirar-hoja`, ninguno.
func repartirDatos(ctx context.Context, doc *PDFDoc, nombre string, fields map[string]string, data []byte) (FormOperationResult, error) {
	campos := doc.CamposDelFormulario()
	if len(campos) == 0 {
		return FormOperationResult{}, hojaInservible("pdf_no_fields", "The PDF has no form fields.", nil)
	}
	h, err := leerHoja(data, fields["idioma"], campos)
	if err != nil {
		return FormOperationResult{}, err
	}
	if strings.TrimSpace(fields["op"]) == MirarHoja {
		return formJSONResult(map[string]any{"columnas": h.titulos, "filas": len(h.filas), "sobrantes": h.sobrantes(-1)})
	}
	unir := fields["unir"] == "1"
	if unir {
		// Uno solo se hace con las páginas de todos: un documento nuevo, sin sus firmas.
		if doc.FormularioXFA() == XFADinamico {
			return FormOperationResult{}, ErrXFADinamico
		}
		if err := pageSourcesMayBeRewritten([]*PDFDoc{doc}); err != nil {
			return FormOperationResult{}, err
		}
	}
	base := UploadedDocumentName(nombre)
	if n := len(base) - len(".pdf"); n > 0 && strings.EqualFold(base[n:], ".pdf") {
		base = base[:n]
	}
	r := reparto1a1{doc: doc, h: h, informe: &InformeDeDatos{Filas: len(h.filas), Campos: h.usadas()}}
	r.nombres = nombresDeFila{base: base, columna: slices.Index(h.titulos, fields["columna"]), usados: map[string]bool{}}
	if fields["columna"] == "" {
		r.nombres.columna = -1
	}
	if unir {
		r.recoger = r.paraUnir
	} else {
		r.zip = zip.NewWriter(&r.salida)
		r.recoger = r.alZip
	}
	if err := r.hacer(ctx); err != nil {
		return FormOperationResult{}, err
	}
	r.informe.Rechazados = rechazosJuntos(r.rechazos)
	r.informe.Sobrantes = h.sobrantes(r.nombres.columna)
	result := FormOperationResult{Report: r.informe, ContentType: "application/zip"}
	if !unir {
		err := r.zip.Close()
		result.Data = r.salida.Bytes()
		return result, err
	}
	result.ContentType = "application/pdf"
	result.Data, err = CombinarPDF(r.unidos...)
	return result, err
}

// reparto1a1 hace un PDF por fila.
type reparto1a1 struct {
	doc      *PDFDoc
	h        hojaDeDatos
	nombres  nombresDeFila
	informe  *InformeDeDatos
	rechazos []DatoRechazado
	recoger  func(nombre string, pdf []byte) error
	salida   bytes.Buffer
	zip      *zip.Writer
	unidos   []*PDFDoc
	total    int
}

func (r *reparto1a1) hacer(ctx context.Context) error {
	for i, fila := range r.h.filas {
		if err := ctx.Err(); err != nil {
			return err
		}
		if sinDatos(fila) {
			r.informe.Filas--
			continue
		}
		pdf, err := r.rellenar(i, fila)
		if err != nil {
			return err
		}
		if r.total += len(pdf); r.total > MaxPDFBytes {
			return &OperationFailure{Status: 413, Code: "pdf_sheet_too_big", Message: "The filled documents take up too much space. Use a sheet with fewer rows."}
		}
		if err := r.recoger(r.nombres.de(i, fila), pdf); err != nil {
			return err
		}
		r.informe.Documentos++
	}
	return nil
}

// rellenar es el formulario con los datos de la fila `i`.
func (r *reparto1a1) rellenar(i int, fila []string) ([]byte, error) {
	rechazar := func(campo, motivo, aviso string) {
		r.rechazos = append(r.rechazos, DatoRechazado{Campo: campo, Motivo: motivo, Aviso: aviso, filas: []int{i + 1}})
	}
	valores := map[string]string{}
	for k, c := range r.h.campos {
		if c == nil || c.Calculado || k >= len(fila) {
			continue
		}
		if fila[k] == c.enHoja("").texto {
			continue // es lo que ya pone
		}
		v, motivo := c.deHoja(fila[k])
		if motivo != "" {
			rechazar(c.Nombre, motivo, "")
			continue
		}
		valores[c.Nombre] = v
	}
	for len(valores) > 0 {
		pdf, err := RellenarFormularioPDF(r.doc, valores)
		rechazo, ok := errors.AsType[*CampoRechazado](err)
		if !ok {
			return pdf, err
		}
		// Como al rellenar a mano: ese no entra, y los demás sí.
		delete(valores, rechazo.Campo)
		rechazar(rechazo.Campo, NoCumpleFormato, rechazo.Aviso)
	}
	return r.doc.buf, nil
}

func (r *reparto1a1) alZip(nombre string, pdf []byte) error {
	w, err := r.zip.CreateHeader(&zip.FileHeader{Name: nombre + ".pdf", Method: zip.Deflate, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = w.Write(pdf)
	return err
}

// paraUnir deja la fila lista para el documento único. Sus campos se quedan fijos: cien
// copias del mismo campo serían cien con otro nombre.
func (r *reparto1a1) paraUnir(_ string, pdf []byte) error {
	doc, err := r.doc.releer(pdf)
	if err != nil {
		return err
	}
	fijo, err := AplanarFormularioPDF(doc)
	if errors.Is(err, errAplanarSinLetra) {
		r.unidos = append(r.unidos, doc) // lo dibuja el lector, que tiene la letra
		return nil
	}
	if err != nil {
		return err
	}
	if doc, err = r.doc.releer(fijo); err == nil {
		r.unidos = append(r.unidos, doc)
	}
	return err
}

// rechazosJuntos junta los del mismo campo y el mismo motivo, con sus filas.
func rechazosJuntos(todos []DatoRechazado) []DatoRechazado {
	var out []DatoRechazado
	for _, r := range todos {
		k := slices.IndexFunc(out, func(o DatoRechazado) bool {
			return o.Campo == r.Campo && o.Motivo == r.Motivo && o.Aviso == r.Aviso
		})
		if k < 0 {
			out = append(out, r)
			continue
		}
		out[k].filas = append(out[k].filas, r.filas...)
	}
	for i := range out {
		out[i].Filas = tramosDePaginas(out[i].filas)
	}
	return out
}

// nombresDeFila da nombre a cada PDF: el dato de una columna o, sin él, un número.
type nombresDeFila struct {
	base    string
	columna int
	usados  map[string]bool
}

func (n nombresDeFila) de(i int, fila []string) string {
	nombre := ""
	if n.columna >= 0 && n.columna < len(fila) {
		nombre = nombreDeAdjuntoSeguro(strings.NewReplacer("/", "-", `\`, "-", "\n", " ").Replace(fila[n.columna]))
	}
	if nombre == "" {
		nombre = fmt.Sprintf("%s %03d", n.base, i+1)
	}
	libre := nombre
	for k := 2; n.usados[strings.ToLower(libre)]; k++ {
		libre = fmt.Sprintf("%s (%d)", nombre, k)
	}
	n.usados[strings.ToLower(libre)] = true
	return libre
}

// --- La hoja que se lee ------------------------------------------------------

// hojaDeDatos es un CSV leído para un formulario: campos[k] es el campo de la columna k, o nil.
type hojaDeDatos struct {
	titulos []string
	campos  []*CampoFormulario
	filas   [][]string
}

// leerHoja lee el CSV. El separador es el que da más columnas de este formulario.
func leerHoja(data []byte, idioma string, campos []CampoFormulario) (hojaDeDatos, error) {
	if len(data) > MaxHojaDeDatosBytes {
		return hojaDeDatos{}, &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The file is larger than the maximum allowed size."}
	}
	texto := textoDelCSV(data, idioma)
	porNombre := map[string]*CampoFormulario{}
	for i, c := range campos {
		if c.Tipo != CampoBoton && c.Tipo != CampoFirma {
			porNombre[strings.TrimSpace(c.Nombre)] = &campos[i]
		}
	}
	var h hojaDeDatos
	var separador rune
	mejor := [2]int{}
	for _, s := range []rune{',', ';', '\t'} {
		titulos, err := lectorDeHoja(texto, s).Read()
		if err != nil {
			continue
		}
		suya := hojaDeDatos{titulos: titulos, campos: make([]*CampoFormulario, len(titulos))}
		for k := range titulos {
			titulos[k] = strings.TrimSpace(validation.CSVUnsafe(titulos[k]))
			suya.campos[k] = porNombre[titulos[k]]
		}
		if n := [2]int{suya.usadas(), len(titulos)}; slices.Compare(n[:], mejor[:]) > 0 {
			h, separador, mejor = suya, s, n
		}
	}
	if h.usadas() == 0 {
		return hojaDeDatos{}, hojaInservible("pdf_sheet_no_columns", "No column of the sheet has the name of a field.", nil)
	}
	l := lectorDeHoja(texto, separador)
	_, _ = l.Read()
	for {
		fila, err := l.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return hojaDeDatos{}, hojaInservible("pdf_sheet_unreadable", "The sheet could not be read.", nil)
		}
		for k := range fila {
			fila[k] = validation.CSVUnsafe(fila[k])
		}
		h.filas = append(h.filas, fila)
	}
	for len(h.filas) > 0 && sinDatos(h.filas[len(h.filas)-1]) {
		h.filas = h.filas[:len(h.filas)-1] // las que deja una hoja de cálculo al final
	}
	switch {
	case len(h.filas) == 0:
		return hojaDeDatos{}, hojaInservible("pdf_sheet_empty", "The sheet has no rows.", nil)
	case len(h.filas) > MaxFilasDeDatos:
		return hojaDeDatos{}, hojaInservible("pdf_sheet_too_many_rows",
			fmt.Sprintf("The sheet has more than %d rows.", MaxFilasDeDatos), map[string]string{"max": strconv.Itoa(MaxFilasDeDatos)})
	}
	return h, nil
}

func sinDatos(fila []string) bool {
	return !slices.ContainsFunc(fila, func(s string) bool { return strings.TrimSpace(s) != "" })
}

func lectorDeHoja(texto string, separador rune) *csv.Reader {
	l := csv.NewReader(strings.NewReader(texto))
	l.Comma, l.FieldsPerRecord, l.LazyQuotes = separador, -1, true
	return l
}

func (h hojaDeDatos) usadas() int {
	n := 0
	for _, c := range h.campos {
		if c != nil {
			n++
		}
	}
	return n
}

func (h hojaDeDatos) sobrantes(nombre int) []string {
	var out []string
	for k, c := range h.campos {
		if c == nil && k != nombre && h.titulos[k] != "" {
			out = append(out, h.titulos[k])
		}
	}
	return out
}

// textoDelCSV es el CSV en UTF-8: con BOM en UTF-8 o UTF-16 y, si no, en la página de códigos
// con que lo guarda una hoja de cálculo en ese idioma.
func textoDelCSV(data []byte, idioma string) string {
	if resto, ok := bytes.CutPrefix(data, []byte("\xef\xbb\xbf")); ok {
		return string(resto)
	}
	for _, o := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		if len(data) >= 2 && o.Uint16(data) == 0xfeff {
			u := make([]uint16, 0, len(data)/2)
			for i := 2; i+1 < len(data); i += 2 {
				u = append(u, o.Uint16(data[i:]))
			}
			return string(utf16.Decode(u))
		}
	}
	if utf8.Valid(data) {
		return string(data)
	}
	pagina := charmap.Windows1252
	switch idioma, _, _ = strings.Cut(idioma, "-"); idioma {
	case "cs", "hr", "hu", "pl", "ro", "sk", "sl":
		pagina = charmap.Windows1250
	case "bg":
		pagina = charmap.Windows1251
	case "el":
		pagina = charmap.Windows1253
	case "et", "lt", "lv":
		pagina = charmap.Windows1257
	}
	texto, _ := pagina.NewDecoder().Bytes(data)
	return string(texto)
}

// deHoja es el valor que se escribe en el campo por lo que dice la celda, o por qué no entra.
func (c CampoFormulario) deHoja(celda string) (valor, motivo string) {
	switch c.Tipo {
	case CampoCasilla, CampoOpcion:
		if celda = strings.TrimSpace(celda); celda == "" || celda == "Off" {
			return "", ""
		}
		return c.estadoEnHoja(celda)
	case CampoLista, CampoDesplegable:
		return c.elegidasEnHoja(celda)
	case CampoTexto, CampoBoton, CampoFirma:
	}
	if c.esDeNumero() {
		celda = c.numeroEnHoja(celda)
	}
	if c.MaxLongitud > 0 && utf8.RuneCountInString(celda) > c.MaxLongitud {
		return "", NoCabe
	}
	return celda, ""
}

// estadoEnHoja es la opción o el estado de una casilla que nombra la celda. Una casilla
// admite además un sí o un no.
func (c CampoFormulario) estadoEnHoja(celda string) (valor, motivo string) {
	suyos := slices.Concat(c.Opciones, c.optCrudo, []string{c.EstadoActivado})
	for _, s := range c.Sitios {
		suyos = append(suyos, s.Valor)
	}
	if v, ok := laQueDice(suyos, celda); ok {
		return v, ""
	}
	if c.Tipo == CampoCasilla {
		switch strings.ToLower(celda) {
		case "1", "x", "yes", "true", "on", "sí", "si":
			return cmp.Or(c.EstadoActivado, "Yes"), ""
		case "0", "no", "false":
			return "", ""
		}
	}
	return "", NoEsOpcion
}

func (c CampoFormulario) elegidasEnHoja(celda string) (valor, motivo string) {
	if c.Tipo == CampoDesplegable && c.Editable {
		return celda, ""
	}
	elegidas := c.elegidas(strings.ReplaceAll(celda, "\r\n", "\n"))
	for i, v := range elegidas {
		suya, ok := laQueDice(c.Opciones, v)
		if !ok {
			return "", NoEsOpcion
		}
		elegidas[i] = suya
	}
	return strings.Join(elegidas, "\n"), ""
}

// laQueDice busca una opción tal cual o, si no está, sin mirar mayúsculas ni espacios.
func laQueDice(opciones []string, celda string) (string, bool) {
	if celda != "" && slices.Contains(opciones, celda) {
		return celda, true
	}
	celda = strings.TrimSpace(celda)
	k := slices.IndexFunc(opciones, func(o string) bool { return celda != "" && strings.EqualFold(strings.TrimSpace(o), celda) })
	if k < 0 {
		return "", false
	}
	return opciones[k], true
}

// numeroEnHoja cambia la coma decimal de la hoja por la del formulario, o al revés, si es lo
// que le falta para que lo admita.
func (c CampoFormulario) numeroEnHoja(celda string) string {
	celda = strings.TrimSpace(celda)
	p, ok := pulsacionDeAcrobat(c.pulsacion)
	if !ok || p.cumple(celda) || strings.Count(celda, ",")+strings.Count(celda, ".") != 1 {
		return celda
	}
	if otra := strings.NewReplacer(",", ".", ".", ",").Replace(celda); p.cumple(otra) {
		return otra
	}
	return celda
}

// --- El informe --------------------------------------------------------------

// FormReportHeader es el informe en JSON y solo con ASCII, para una cabecera; vacío si no
// hay. Lo que no cabe se cuenta en `mas`.
func FormReportHeader(result FormOperationResult) string {
	if result.Report == nil {
		return ""
	}
	r := *result.Report
	r.Omitidos, r.Rechazados, r.Sobrantes = slices.Clone(r.Omitidos), slices.Clone(r.Rechazados), slices.Clone(r.Sobrantes)
	for i := range r.Omitidos {
		r.Omitidos[i].Nombre = corto(r.Omitidos[i].Nombre)
	}
	for i, d := range r.Rechazados {
		r.Rechazados[i] = DatoRechazado{Campo: corto(d.Campo), Filas: corto(d.Filas), Motivo: d.Motivo, Aviso: corto(d.Aviso)}
	}
	for i := range r.Sobrantes {
		r.Sobrantes[i] = corto(r.Sobrantes[i])
	}
	for {
		data, _ := json.Marshal(r)
		texto := jsonEnASCII(string(data))
		queda := max(len(r.Omitidos), len(r.Rechazados), len(r.Sobrantes)) / 2
		if len(texto) <= maxInformeDeDatos || queda == 0 {
			return texto
		}
		r.Mas += recortada(&r.Omitidos, queda) + recortada(&r.Rechazados, queda) + recortada(&r.Sobrantes, queda)
	}
}

// corto deja las primeras letras de un texto que puso otro: uno solo no puede llenar la cabecera.
func corto(s string) string {
	const letras = 100
	if r := []rune(s); len(r) > letras {
		return string(r[:letras-1]) + "…"
	}
	return s
}

func recortada[T any](lista *[]T, queda int) int {
	fuera := max(len(*lista)-queda, 0)
	*lista = (*lista)[:len(*lista)-fuera]
	return fuera
}

// jsonEnASCII escribe con \u lo que no es ASCII.
func jsonEnASCII(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x7f {
			b.WriteRune(r)
			continue
		}
		for _, u := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&b, `\u%04x`, u)
		}
	}
	return b.String()
}
