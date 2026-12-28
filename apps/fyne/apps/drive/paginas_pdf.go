// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// # «Organizar páginas», sin pantalla
//
// Qué se le pide al motor con lo que hay en el diálogo (organizar.go): las páginas
// escritas, su orden y la línea que dice qué va a salir. Es la parte de cuentas de
// `OrganizePdfDialog` (FileBrowser.tsx) y de PdfPageOrder.tsx.

// Las operaciones que no tienen constante en `api`: reordenar no existe en el motor —es
// extraer todas las páginas en otro orden— y el resto son sus capas de texto.
const (
	pdfReordenar  = "reordenar"
	pdfMarcaAgua  = "marca-agua"
	pdfNumerar    = "numerar"
	pdfBates      = "bates"
	pdfEncabezado = "encabezado"
	pdfPie        = "pie"
)

// operacionesPDF es OPS_PDF: las que se ofrecen, en su orden.
var operacionesPDF = []string{
	api.PDFExtraer, pdfReordenar, api.PDFBorrar, api.PDFRotar,
	pdfMarcaAgua, pdfNumerar, pdfBates, pdfEncabezado, pdfPie,
}

// ejemploCapaPDF es PLACEHOLDER_CAPA: enseñar el formato ahorra explicarlo.
var ejemploCapaPDF = map[string]string{
	pdfMarcaAgua: "BORRADOR", pdfNumerar: "{pagina} / {total}", pdfBates: "ACME-",
	pdfEncabezado: "Confidencial", pdfPie: "Confidencial",
}

// expandirPaginas es la de PdfPageOrder.tsx: «1,3,5-8» → [1 3 5 6 7 8], con la gramática
// del motor («8-5» son esas páginas del revés) pero sin rechazar nada. Es para enseñar lo
// elegido mientras se escribe: lo que se sale del documento o no se entiende no cuenta, y
// si es una errata ya lo dice el motor al enviar.
//
// Conserva el orden y las repeticiones, que al extraer significan algo.
func expandirPaginas(escritas string, total int) []int {
	var out []int
	for trozo := range strings.SplitSeq(escritas, ",") {
		a, b, rango := strings.Cut(strings.TrimSpace(trozo), "-")
		desde, err := strconv.ParseUint(a, 10, 31)
		if err != nil {
			continue
		}
		hasta := desde
		if rango {
			if hasta, err = strconv.ParseUint(b, 10, 31); err != nil {
				continue
			}
		}
		// Recortado al documento ANTES de contar: «1-2000000000» no da dos mil millones de
		// vueltas por cada tecla.
		var tramo []int
		for p := max(int(min(desde, hasta)), 1); p <= min(int(max(desde, hasta)), total); p++ {
			tramo = append(tramo, p)
		}
		if hasta < desde {
			slices.Reverse(tramo)
		}
		if out = append(out, tramo...); len(out) >= motor.MaxSelectedPages {
			return out[:motor.MaxSelectedPages]
		}
	}
	return out
}

// escribirPaginas es la lista como la lee el motor: «3,1,2».
func escribirPaginas(paginas []int) string {
	var b strings.Builder
	for i, p := range paginas {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(p))
	}
	return b.String()
}

// alternarPagina pone o quita una página de lo escrito. La nueva va al final: el orden en
// que se pulsan es el orden en que quedan. Quitar una que estaba dentro de un rango
// escribe el resto suelto.
func alternarPagina(escritas string, n, total int) string {
	if puestas := expandirPaginas(escritas, total); slices.Contains(puestas, n) {
		return escribirPaginas(slices.DeleteFunc(puestas, func(p int) bool { return p == n }))
	}
	if escritas = strings.Trim(escritas, ", "); escritas == "" {
		return strconv.Itoa(n)
	}
	return escritas + "," + strconv.Itoa(n)
}

// moverPagina lleva la de la posición `desde` a la `hasta`; fuera de la lista, la deja igual.
func moverPagina(orden []int, desde, hasta int) []int {
	out := slices.Clone(orden)
	if desde == hasta || min(desde, hasta) < 0 || max(desde, hasta) >= len(out) {
		return out
	}
	p := out[desde]
	return slices.Insert(slices.Delete(out, desde, desde+1), hasta, p)
}

// encargoPDF es lo que hay en el diálogo: la operación y sus campos, tal y como se han
// escrito.
type encargoPDF struct {
	op, paginas, texto, desde, digitos string
	grados, total                      int
}

// capa dice si superpone texto a TODAS las páginas en vez de tocar cuáles hay.
func (e encargoPDF) capa() bool { return motor.IsLayerOperation(e.op) }

// orden son las páginas elegidas, en el orden en que van a salir. Reordenar sin haber
// elegido nada parte del documento entero: es cambiar el orden de lo que hay.
func (e encargoPDF) orden() []int {
	out := expandirPaginas(e.paginas, e.total)
	if e.op == pdfReordenar && len(out) == 0 {
		for p := range min(e.total, motor.MaxSelectedPages) {
			out = append(out, p+1)
		}
	}
	return out
}

// completo dice si ya se puede pedir: páginas o, en una capa, texto. Numerar y Bates
// traen formato por defecto.
func (e encargoPDF) completo() bool {
	if e.capa() {
		return e.op == pdfNumerar || e.op == pdfBates || strings.TrimSpace(e.texto) != ""
	}
	return strings.TrimSpace(e.paginas) != "" || len(e.orden()) > 0
}

// campos es lo que se le manda al motor (`/pdf/pages`).
func (e encargoPDF) campos() map[string]string {
	if e.capa() {
		out := map[string]string{"op": e.op, "texto": strings.TrimSpace(e.texto)}
		if e.op == pdfBates {
			out["desde"], out["digitos"] = soloNumero(e.desde), soloNumero(e.digitos)
		}
		return out
	}
	out := map[string]string{"op": e.op, "paginas": cmp.Or(strings.TrimSpace(e.paginas), escribirPaginas(e.orden()))}
	switch e.op {
	case pdfReordenar:
		out["op"] = api.PDFExtraer
	case api.PDFRotar:
		out["grados"] = strconv.Itoa(e.grados)
	}
	return out
}

// soloNumero es el número escrito, o "" —el de serie del motor— si no lo es.
func soloNumero(s string) string {
	if n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 31); err == nil {
		return strconv.FormatUint(n, 10)
	}
	return ""
}

// previa es la clave y los datos de la línea que cuenta el resultado ANTES de crearlo, o
// "" si aún no se puede decir: sin saber cuántas páginas hay, media cuenta es peor que
// ninguna.
func (e encargoPDF) previa() (clave string, vars i18n.Vars) {
	if e.total == 0 {
		return "", nil
	}
	if e.capa() {
		return "pdf.preview.capa", i18n.Vars{"count": e.total}
	}
	orden := e.orden()
	if len(orden) == 0 {
		return "", nil
	}
	// Las repetidas cuentan una vez al decidir: borrar dos veces la 3 borra una página.
	distintas := slices.Clone(orden)
	slices.Sort(distintas)
	n := len(slices.Compact(distintas))
	switch e.op {
	case pdfReordenar:
		return "pdf.preview.reordenar", i18n.Vars{"count": len(orden)}
	case api.PDFExtraer:
		return "pdf.preview.extraer", i18n.Vars{"count": len(orden), "total": e.total}
	case api.PDFBorrar:
		return "pdf.preview.borrar", i18n.Vars{"count": n, "resto": e.total - n, "total": e.total}
	}
	return "pdf.preview.rotar", i18n.Vars{"count": n, "total": e.total}
}
