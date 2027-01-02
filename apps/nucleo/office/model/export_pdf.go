// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// Motor PDF clean-room MÍNIMO (solo stdlib) para exportar un documento a PDF.
//
// Elección documentada: en vez de embeber un motor de render AGPL (PDF.js,
// wkhtmltopdf, LibreOffice headless) generamos PDF 1.4 a mano con las 14 fuentes
// estándar (Helvetica normal/negrita/cursiva) y codificación WinAnsi. Es un PDF
// de TEXTO fluido (con paginación y ajuste de línea) del contenido del modelo:
// suficiente para "descargar como PDF" sin dependencias ni licencias virales.
// Limitaciones asumidas (ponytail): el formato inline (negrita/cursiva dentro de
// un párrafo) se aplana al estilo de bloque; scripts no latinos caen a '?'. La fidelidad PLENA vive en
// las rutas OOXML/ODF; el PDF es de lectura. Una hoja y una presentación no pasan por aquí:
// salen con pdfdoc (export_pdf_ua.go y pdf_diapos.go).

// El ESCRITOR vive ahora en platform/pkg/pdfsimple: Sytue Notepads exporta a PDF
// exactamente igual —texto paginado— y dos copias del ensamblado de objetos,
// xref y trailer serían dos sitios donde se desalinea un offset. Aquí se queda
// lo que SÍ es de Sytue Docs: cómo se convierte un documento en llamadas a ese
// escritor.
// Las fuentes se reexportan porque otros ficheros del paquete las nombran; las
// métricas de página no, que solo las usaba el escritor.
const (
	fontRegular = pdfsimple.FuenteNormal
	fontBold    = pdfsimple.FuenteNegrita
	fontItalic  = pdfsimple.FuenteCursiva
)

func exportPDF(kind Kind, title string, s *State) ([]byte, string, string, error) {
	w := pdfsimple.Nuevo()
	switch kind {
	case KindDocument:
		blocks := documentBlocks(s)
		if piezaDe(blocks) != nil { // unas etiquetas o un sobre: aplanados no caen en su sitio
			data, _, err := ExportPDFAccesible(kind, title, "", s)
			return data, "application/pdf", "pdf", err
		}
		pdfDocument(w, title, blocks)
	case KindSpreadsheet, KindPresentation:
		// Una hoja es su rejilla y una presentación, sus diapositivas: también sin pedir el PDF
		// accesible.
		data, _, err := ExportPDFAccesible(kind, title, "", s)
		return data, "application/pdf", "pdf", err
	default:
		return nil, "", "", ErrInvalidKind
	}
	return w.Bytes(), "application/pdf", "pdf", nil
}

// --- contenido por tipo ---

func pdfDocument(w *pdfsimple.Escritor, title string, blocks []xblock) {
	if title != "" {
		w.Texto(title, fontBold, 22)
		w.Hueco(8)
	}
	for _, blk := range blocks {
		switch {
		case blk.para != nil:
			pdfParagraph(w, *blk.para)
		case blk.table != nil:
			pdfTable(w, blk.table)
		case blk.hr:
			w.Texto(strings.Repeat("—", 24), fontRegular, 11)
			w.Hueco(4)
		case blk.hoja > 0:
			w.NuevaPagina()
		}
	}
}

func pdfParagraph(w *pdfsimple.Escritor, p xpara) {
	text := strings.TrimSpace(p.plain())
	if text == "" {
		w.Hueco(8)
		return
	}
	font, size := fontRegular, 11.0
	switch {
	case p.style == "Heading1":
		font, size = fontBold, 20
	case p.style == "Heading2":
		font, size = fontBold, 16
	case p.style == "Heading3":
		font, size = fontBold, 14
	case strings.HasPrefix(p.style, "Heading"):
		font, size = fontBold, 12
	case p.style == "Title":
		font, size = fontBold, 24
	case p.style == "Subtitle":
		size = 14
	case p.style == "Quote":
		font = fontItalic
	}
	prefix := strings.Repeat("    ", p.level)
	switch {
	case p.casilla != "":
		// Las catorce fuentes estándar no tienen casillas: la marca de Markdown.
		prefix += map[bool]string{false: "[ ] ", true: "[x] "}[p.casilla == "1"]
	case p.list == "bullet":
		prefix += "• "
	case p.rotulo() != "":
		prefix += p.rotulo() + " "
	case p.list == "number":
		prefix += "- "
	}
	w.Texto(prefix+text, font, size)
	if strings.HasPrefix(p.style, "Heading") {
		w.Hueco(4)
	}
}

func pdfTable(w *pdfsimple.Escritor, t *xtable) {
	for _, row := range t.rows {
		cells := make([]string, 0, len(row))
		for _, c := range row {
			if c.covered {
				continue
			}
			var parts []string
			for _, p := range c.paras {
				if txt := strings.TrimSpace(p.plain()); txt != "" {
					parts = append(parts, txt)
				}
			}
			cells = append(cells, strings.Join(parts, " "))
		}
		w.Texto(strings.Join(cells, "  |  "), fontRegular, 11)
	}
	w.Hueco(6)
}
