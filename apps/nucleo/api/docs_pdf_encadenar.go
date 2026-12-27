// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// PDFEncargo son los pasos de una acción y cómo se dan. Es `encadenar.ts` de la web.
type PDFEncargo struct {
	Pasos []PDFCambio
	// Clave es la de los documentos que la pidan; a los demás no se les pone.
	Clave string
	// Numeros es por qué número va cada numeración Bates, según el sitio de su paso.
	Numeros map[int]string
	// Firmados: también los firmados, que pierden sus firmas.
	Firmados bool
}

// PDFEncadenado es lo que queda tras los pasos.
type PDFEncadenado struct {
	Datos []byte
	// Hechos son los pasos que han hecho algo; con 0 no hay nada que guardar.
	Hechos int
	// Extension es la de lo que sale: «pdf», o la de lo que da exportarlo en el último.
	Extension string
	Numeros   map[int]string
	Cabecera  http.Header
}

// PDFPasoError dice qué paso no se ha podido hacer.
type PDFPasoError struct {
	Paso int
	Err  error
}

func (e *PDFPasoError) Error() string { return e.Err.Error() }
func (e *PDFPasoError) Unwrap() error { return e.Err }

// nadaQueHacer: el paso no hace falta en ese documento, y se sigue con el siguiente.
var nadaQueHacer = []string{
	"pdf_already_has_text", "pdf_ocr_empty", "pdf_scans_none", "pdf_scans_fine",
	"pdf_layers_none", "pdf_not_protected", "pdf_size_same", "pdf_actions_none",
	"pdf_pages_none", "pdf_crop_none", "pdf_no_fields",
}

func codigoDe(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code()
	}
	return ""
}

// Encadenar pasa el documento por los pasos, uno tras otro, y no guarda nada.
func (p *PDF) Encadenar(ctx context.Context, doc PDFFichero, e PDFEncargo) (PDFEncadenado, error) {
	c := cadena{pdf: p, nombre: doc.Nombre, suya: e.Clave}
	c.Datos, c.Extension, c.Numeros, c.Cabecera = doc.Datos, extensionPDF, maps.Clone(e.Numeros), http.Header{}
	if c.Numeros == nil {
		c.Numeros = map[int]string{}
	}
	for i, paso := range e.Pasos {
		if escrito, es := paso.Datos.(localpdf.Metadatos); es && reflect.ValueOf(escrito).IsZero() {
			continue // unas propiedades en las que no se ha escrito nada
		}
		campos := maps.Clone(paso.Campos)
		if campos == nil {
			campos = map[string]string{}
		}
		bates := campos["op"] == "bates"
		if n := c.Numeros[i]; bates && n != "" {
			campos["desde"] = n
		}
		if e.Firmados {
			campos["invalidar_firmas"] = "1"
		}
		paso.Campos = campos
		if o, es := paso.Datos.(pdfoficina.Opciones); es {
			o.Nombres.Documento = sinExtensionPDF(doc.Nombre)
			paso.Datos = o
		}
		hecho, err := c.dar(ctx, paso)
		if err != nil {
			return PDFEncadenado{}, &PDFPasoError{Paso: i, Err: err}
		}
		if hecho {
			c.Hechos++
			c.Extension = paso.extension(c.Cabecera)
		}
		switch {
		case bates:
			c.Numeros[i] = c.Cabecera.Get("X-Sytue-Siguiente")
		case paso.Op == "proteger-certificado" || paso.Op == "proteger" && strings.TrimSpace(campos["certificados"]) != "":
			// El PDF queda cifrado con certificado (Adobe.PubSec): ninguna clave previa
			// lo abre, así que proteger-certificado va al final del lote.
			c.clave, c.suya = "", ""
		case paso.Op == "proteger":
			c.clave = cmp.Or(campos["usuario"], campos["dueno"])
		case paso.Op == "desproteger":
			c.clave = ""
		}
	}
	return c.PDFEncadenado, nil
}

// cadena es un documento a medio pasar.
type cadena struct {
	PDFEncadenado
	pdf    *PDF
	nombre string
	// clave es la que lleva puesta, y suya, la que se le pone si la pide.
	clave, suya string
}

// motor manda el formulario con lo que hay hecho y, si el documento pide contraseña, le pone
// la suya.
func (c *cadena) motor(ctx context.Context, ruta string, campos map[string]string, partes []PDFParte) (PDFRespuesta, error) {
	for {
		campos["clave"] = c.clave
		r, err := c.pdf.Motor(ctx, ruta, campos, partes, PDFFichero{Nombre: c.nombre, Datos: c.Datos})
		if c.clave != "" || c.suya == "" || !PDFPideClave(err) && !PDFPideCertificado(err) {
			return r, err
		}
		c.clave = c.suya
	}
}

// dar da un paso sobre lo que dejó el anterior, y dice si ha hecho algo.
func (c *cadena) dar(ctx context.Context, paso PDFCambio) (hecho bool, err error) {
	tandas := []map[string]string{paso.Campos}
	if paso.Op == "reconocer-texto" && paso.Campos["paginas"] == "" {
		if tandas, err = c.tandasDeOCR(ctx, paso.Campos); err != nil {
			return false, err
		}
	}
	for _, paso.Campos = range tandas {
		op, campos, err := paso.pedido("")
		if err != nil {
			return hecho, err
		}
		r, err := c.motor(ctx, op.ruta, campos, paso.Partes)
		if slices.Contains(nadaQueHacer, codigoDe(err)) {
			continue
		}
		if err != nil {
			return hecho, err
		}
		if paso.Op == "archivo" {
			c.Cabecera.Del("X-Sytue-PDFA")
		}
		maps.Copy(c.Cabecera, r.Cabecera)
		c.Datos, hecho = r.Datos, true
	}
	return hecho, nil
}

// tandasDeOCR reparte las páginas sin texto de tantas en tantas como se reconocen de una vez.
// Con los números puestos: las que se quedan en blanco siguen sin texto, y pidiendo «las que
// falten» volverían siempre las mismas.
func (c *cadena) tandasDeOCR(ctx context.Context, campos map[string]string) ([]map[string]string, error) {
	r, err := c.motor(ctx, "/pdf/ocr", map[string]string{"op": "estado"}, nil)
	if err != nil {
		return nil, err
	}
	var estado struct {
		Faltan []int `json:"paginas_sin_texto"`
	}
	if err := json.Unmarshal(r.Datos, &estado); err != nil {
		return nil, err
	}
	var out []map[string]string
	for t := range slices.Chunk(estado.Faltan, maxPaginasOCRLocal) {
		numeros := make([]string, len(t))
		for i, n := range t {
			numeros[i] = strconv.Itoa(n + 1)
		}
		tanda := maps.Clone(campos)
		tanda["paginas"] = strings.Join(numeros, ",")
		out = append(out, tanda)
	}
	return out, nil
}
