// SPDX-License-Identifier: Apache-2.0
package validation

import "strings"

// CSVSafe neutraliza la inyección de fórmulas CSV (CWE-1236): si una celda
// empieza por un carácter que Excel, LibreOffice o Google Sheets interpretarían
// como el comienzo de una fórmula, la prefija con una comilla simple para que la
// hoja de cálculo la trate como texto. Sin esto, un valor de usuario guardado en
// la base de datos (el nombre de un contacto, la descripción de un evento) se
// ejecuta al abrir el CSV exportado: =HYPERLINK(...) exfiltra, +cmd|... llega a
// ejecutar en Windows.
//
// Es el saneado de SALIDA de toda exportación CSV de la suite (registros de
// auditoría, contactos, gobernanza). El round-trip se revierte quitando la
// comilla sólo si protege uno de estos caracteres (CSVUnsafe).
func CSVSafe(s string) string {
	if s != "" && strings.IndexByte(formulaCSV, s[0]) >= 0 {
		return "'" + s
	}
	return s
}

const formulaCSV = "=+-@\t\r"

// CSVUnsafe deshace CSVSafe al leer un CSV: lo que se importa es solo texto.
func CSVUnsafe(s string) string {
	if len(s) > 1 && s[0] == '\'' && strings.IndexByte(formulaCSV, s[1]) >= 0 {
		return s[1:]
	}
	return s
}
