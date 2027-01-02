// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # Las macros de un .xlsm
//
// Aquí NO se ejecutan, ni se leen, ni se guardan en el documento: `xl/vbaProject.bin` es para Sytue
// unos bytes que son del fichero. Lo que se hace es DEVOLVERLOS al guardar en ese mismo fichero:
// [ConMacrosDe] coge el libro recién exportado y le pone el proyecto del original, byte a byte, con
// su firma, su relación y el tipo de contenido de un .xlsm (MS-OFFMACRO2 §2.2.1 y ECMA-376 Parte 2).
//
// Para que Excel ate el código de cada hoja a la suya hace falta un dato del libro: su `codeName`
// (ECMA-376 Parte 1, §18.2.28 y §18.3.1.82). Ese sí va en el documento, en la hoja, así que la sigue
// si se renombra o se mueve.
//
// En el documento, `macros` dice que el fichero las trae y se le pueden devolver. Si además están en
// `lost`, es una copia aparte que no las lleva; quien lo ancla al fichero las quita de ahí
// (api.Importado.ConMacros y `open-from-drive.ts`).
//
// Solo se hace si el resultado es el mismo libro. Un control o una forma que llama a una macro, una
// hoja de macros de Excel 4 o una cinta propia no se saben volver a escribir: con algo de eso, el
// libro se abre como copia aparte, como siempre, y se dice (macrosDevolubles). Y si al guardar falta
// una hoja que tenía código, no se escribe: el proyecto citaría una hoja que ya no está.

// ErrMacros: las macros del original no se pueden devolver al libro que se va a guardar.
var ErrMacros = errors.New("office: las macros del fichero no se pueden conservar")

const (
	relVBA     = "http://schemas.microsoft.com/office/2006/relationships/vbaProject"
	ctVBA      = "application/vnd.ms-office.vbaProject"
	ctLibro    = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	ctLibroVBA = "application/vnd.ms-excel.sheet.macroEnabled.main+xml"
	// maxCodigo es lo que mide como mucho el nombre de una hoja en VBA.
	maxCodigo = 31
)

// firmaCFB es la de un fichero compuesto, que es lo que es un proyecto de VBA (MS-CFB §2.2).
var firmaCFB = []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")

var (
	// reMacroDeDibujo es una forma, una imagen o un gráfico que llama a una macro al pulsarlo.
	reMacroDeDibujo = expresion.Perezosa(`\bmacro=["'][^"']`)
	// reNombreDeMacro es un nombre del libro que es una macro: su atajo de teclado o su ayuda.
	reNombreDeMacro = expresion.Perezosa(`\b(?:vbProcedure|xlm)=["'](?:1|true)`)
	// dependenDeMacros son las partes que no se saben volver a escribir y llaman a macros.
	dependenDeMacros = []string{
		"/macrosheets/", "/dialogsheets/", "/chartsheets/", "/activex/", "/ctrlprops/", "/customui/", "/attachedtoolbars",
	}
)

// EsXlsm dice si un fichero se llama como un libro con macros.
func EsXlsm(nombre string) bool { return strings.EqualFold(path.Ext(nombre), ".xlsm") }

// proyectoVBA es la parte con las macros de un paquete; "" si no tiene.
func proyectoVBA(files map[string][]byte, principal string) string {
	for _, r := range parseRelsTyped(files[relsPath(principal)]) {
		if r.Type == relVBA {
			return destinoRel(principal, r.Target)
		}
	}
	return ""
}

// macrosDevolubles dice si al guardar se le pueden devolver al libro las macros que trae: hay un
// proyecto y nada más que dependa de él.
func macrosDevolubles(files map[string][]byte, principal string) bool {
	if !bytes.HasPrefix(files[proyectoVBA(files, principal)], firmaCFB) || reNombreDeMacro.Match(files[principal]) {
		return false
	}
	for ruta, raw := range files {
		ruta = "/" + strings.ToLower(ruta)
		if slices.ContainsFunc(dependenDeMacros, func(x string) bool { return strings.Contains(ruta, x) }) {
			return false
		}
		switch path.Ext(ruta) {
		case ".xml":
			if strings.Contains(ruta, "/drawings/") && reMacroDeDibujo.Match(raw) {
				return false
			}
		case ".vml": // ahí van también las notas, que sí se guardan
			if bytes.Count(raw, []byte(`ObjectType`)) != bytes.Count(raw, []byte(`ObjectType="Note"`)) {
				return false
			}
		}
	}
	return true
}

// ponerCodigos deja en el modelo recién leído lo que hace falta para devolverle sus macros.
func (l *libroXlsx) ponerCodigos(m *sheetModel, partes []string) {
	m.Macros, m.CodeName = true, codigoSano(l.wb.Pr.Codigo)
	for i := range min(len(m.Sheets), len(partes)) {
		m.Sheets[i].CodeName = codigoSano(codigoDeHoja(l.files[partes[i]]))
	}
}

// devolverMacros dice si a un libro recién convertido se le pueden devolver las suyas al guardar en
// su fichero, y si son lo único que perdería: las demás pérdidas lo dejan en una copia aparte.
func devolverMacros(fichero, contenido string, perdidas []string) bool {
	return EsXlsm(fichero) && slices.Equal(perdidas, []string{perdidasMacros}) && strings.Contains(contenido, `"macros":true`)
}

// codigoSano es el nombre de un libro o de una hoja en VBA si lo puede ser; "" si no.
func codigoSano(s string) string {
	if len([]rune(s)) > maxCodigo || strings.ContainsFunc(s, func(r rune) bool { return r < ' ' }) {
		return ""
	}
	return s
}

// atributoCodigo es el ` codeName="…"` del libro o de una hoja.
func atributoCodigo(s string) string {
	if s = codigoSano(s); s == "" {
		return ""
	}
	return ` codeName="` + xmlEscape(s) + `"`
}

// codigosUnicos deja el código de cada hoja solo en la primera que lo lleve.
func (m *sheetModel) codigosUnicos() {
	vistos := map[string]bool{}
	for i := range m.Sheets {
		if c := &m.Sheets[i].CodeName; vistos[*c] {
			*c = ""
		} else {
			vistos[*c] = true
		}
	}
}

// libroDeMacrosXlsx es el `workbookPr` con el nombre del libro en el código; "" si no lo tiene.
func libroDeMacrosXlsx(codigo string) string {
	if codigo = atributoCodigo(codigo); codigo == "" {
		return ""
	}
	return `<workbookPr` + codigo + `/>`
}

// codigoDeHoja es el `codeName` de una hoja: el del `sheetPr`, que va el primero.
func codigoDeHoja(raw []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	for raiz := true; ; {
		t, err := dec.Token()
		if err != nil {
			return ""
		}
		e, ok := t.(xml.StartElement)
		switch {
		case ok && raiz:
			raiz = false
		case ok && e.Name.Local == "sheetPr":
			return attrLocal(e, "codeName")
		case ok:
			return ""
		}
	}
}

// codigosDeHojas son los de las hojas de un libro.
func codigosDeHojas(files map[string][]byte, principal string) map[string]bool {
	out := map[string]bool{}
	for _, r := range parseRelsTyped(files[relsPath(principal)]) {
		if strings.HasSuffix(r.Type, "/worksheet") {
			if c := codigoDeHoja(files[destinoRel(principal, r.Target)]); c != "" {
				out[c] = true
			}
		}
	}
	return out
}

// ConMacrosDe es el libro `nuevo` (un .xlsx recién exportado) como .xlsm, con las macros que tenga
// `original`, que es el fichero encima del que se va a guardar. Si no se pueden conservar todas,
// ErrMacros, y no hay que escribir nada.
func ConMacrosDe(original, nuevo []byte) ([]byte, error) {
	antes, err := readZip(original)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMacros, err)
	}
	files, err := readZip(nuevo)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMacros, err)
	}
	tipos := string(files["[Content_Types].xml"])
	if !strings.Contains(tipos, `"`+ctLibro+`"`) {
		return nil, fmt.Errorf("%w: lo exportado no es un libro", ErrMacros)
	}
	tipos = strings.Replace(tipos, `"`+ctLibro+`"`, `"`+ctLibroVBA+`"`, 1)
	principal := partePrincipal(antes, "xl/workbook.xml")
	proyecto := proyectoVBA(antes, principal)
	if proyecto == "" {
		if macrosXlsx(antes) {
			return nil, ErrMacros
		}
		// Ya no tiene: un .xlsm sin macros es un .xlsm.
		files["[Content_Types].xml"] = []byte(tipos)
		return zipPackageBytes(files)
	}
	if !macrosDevolubles(antes, principal) {
		return nil, ErrMacros
	}
	const libro = "xl/workbook.xml"
	quedan := codigosDeHojas(files, libro)
	for c := range codigosDeHojas(antes, principal) {
		if !quedan[c] {
			return nil, fmt.Errorf("%w: ya no está la hoja %s", ErrMacros, c)
		}
	}
	// El proyecto, y de él sus firmas, que son de sus bytes y no del libro: siguen valiendo.
	partes := map[string]string{proyecto: ctVBA}
	for _, r := range parseRelsTyped(antes[relsPath(proyecto)]) {
		if firma := destinoRel(proyecto, r.Target); len(antes[firma]) > 0 {
			partes[firma] = tipoDeLaParte(antes, firma)
		}
	}
	if rels := relsPath(proyecto); len(antes[rels]) > 0 {
		files[rels] = antes[rels]
	}
	overrides := ""
	for _, p := range slices.Sorted(maps.Keys(partes)) {
		if _, hay := files[p]; hay || partes[p] == "" {
			return nil, ErrMacros
		}
		files[p] = antes[p]
		overrides += `<Override PartName="/` + xmlEscape(p) + `" ContentType="` + xmlEscape(partes[p]) + `"/>`
	}
	files["[Content_Types].xml"] = []byte(strings.Replace(tipos, `</Types>`, overrides+`</Types>`, 1))
	destino := "/" + proyecto
	if junto, ok := strings.CutPrefix(proyecto, "xl/"); ok {
		destino = junto // como lo escribe Excel
	}
	files[relsPath(libro)] = bytes.Replace(files[relsPath(libro)], []byte(`</Relationships>`),
		[]byte(`<Relationship Id="rIdMacros" Type="`+relVBA+`" Target="`+xmlEscape(destino)+`"/></Relationships>`), 1)
	return zipPackageBytes(files)
}

// tipoDeLaParte es el tipo de contenido que un paquete le da a una de sus partes.
func tipoDeLaParte(files map[string][]byte, parte string) string {
	var t struct {
		Porque []struct {
			Extension string `xml:"Extension,attr"`
			Tipo      string `xml:"ContentType,attr"`
		} `xml:"Default"`
		Una []struct {
			Parte string `xml:"PartName,attr"`
			Tipo  string `xml:"ContentType,attr"`
		} `xml:"Override"`
	}
	_ = xml.Unmarshal(files["[Content_Types].xml"], &t)
	for _, x := range t.Una {
		if strings.EqualFold(strings.TrimPrefix(x.Parte, "/"), parte) {
			return x.Tipo
		}
	}
	for _, x := range t.Porque {
		if strings.EqualFold("."+x.Extension, path.Ext(parte)) {
			return x.Tipo
		}
	}
	return ""
}
