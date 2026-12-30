// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// PDF accesible (PDF/UA-1): el exportador de Docus sobre platform/pkg/pdfdoc. A diferencia del
// mínimo de export_pdf.go (catorce fuentes estándar, tablas aplanadas, sin imágenes), este
// escribe fuentes incrustadas, estructura lógica real (encabezados, listas, tablas con TH y
// Scope, figuras con /Alt, enlaces) y metadatos. La estructura no se adivina: sale del modelo
// que ya parsea el exportador a DOCX/ODT, así que el orden de lectura es el del documento.

// InformePDF resume lo que el exportador no pudo llevar al PDF, para avisar a quien descarga.
type InformePDF struct {
	ImagenesSinAlt   int          // imágenes escritas como artefacto por no tener texto alternativo
	Sustituidos      map[rune]int // caracteres sin glifo en ninguna fuente (escrituras no europeas)
	ImagenesPerdidas int          // imágenes que no se pudieron incrustar (formato, tamaño o URL externa)
}

// ExportPDFAccesible genera el PDF/UA de un documento, hoja o presentación. idioma es el BCP 47
// del documento («es», «el»…); vacío = «es».
func ExportPDFAccesible(kind Kind, title, idioma string, s *State) ([]byte, InformePDF, error) {
	return ExportPDFAccesibleA(time.Now(), kind, title, idioma, s)
}

// ExportPDFAccesibleA lo fecha en ese momento, con la hora de quien lo pide: es la que sale en el
// encabezado de una hoja.
func ExportPDFAccesibleA(ahora time.Time, kind Kind, title, idioma string, s *State) ([]byte, InformePDF, error) {
	if kind == KindPresentation {
		return ExportPDFDiapos(title, idioma, ImpresionDiapos{}, s)
	}
	idioma = cmp.Or(idioma, "es")
	d := pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: title, Idioma: idioma, Fecha: ahora})
	var inf InformePDF
	switch kind {
	case KindDocument:
		// Sin el título delante, como en los demás formatos: movería el texto de sus páginas. Va en los metadatos.
		uaDocumento(d, documentoPDF(s), &inf)
	case KindSpreadsheet:
		if err := uaHoja(d, idioma, sheetModelOrEmpty(s)); err != nil {
			return nil, inf, err
		}
	default:
		return nil, inf, ErrInvalidKind
	}
	out, err := d.Bytes()
	inf.ImagenesSinAlt, inf.Sustituidos = d.SinAlt(), d.Avisos()
	return out, inf, err
}

var tamEncabezado = [...]float64{0, 20, 16, 14, 12, 12, 12}

func uaAlineacion(a string) pdfdoc.Alineacion {
	switch a {
	case "center":
		return pdfdoc.Centro
	case "right":
		return pdfdoc.Derecha
	default: // justify: pdfdoc no justifica (Identity-H no admite Tw), se alinea a la izquierda
		return pdfdoc.Izquierda
	}
}

// uaPartes convierte un párrafo en bloques: el texto va en Parrafos y cada imagen incrustada
// corta el párrafo y va como Imagen (una imagen en línea ocupa su propia línea).
func uaPartes(p xpara, inf *InformePDF) []pdfdoc.Bloque {
	var out []pdfdoc.Bloque
	var frs []pdfdoc.Fragmento
	tam := 11.0
	rol := ""
	if n, ok := strings.CutPrefix(p.style, "Heading"); ok {
		if lvl, err := strconv.Atoi(n); err == nil && lvl >= 1 && lvl <= 6 {
			rol, tam = "H"+n, tamEncabezado[lvl]
		}
	}
	switch p.style {
	case "Title":
		tam = 24
	case "Subtitle":
		tam = 14
	}
	base := pdfdoc.Parrafo{Marca: p.rotulo(), Rol: rol, Tam: tam, Alinear: uaAlineacion(p.align), Cita: p.style == "Quote", Despues: 4}
	if rol == "" {
		base.Despues = 6
	}
	vuelca := func() {
		if len(frs) > 0 {
			pp := base
			pp.Fragmentos = frs
			out = append(out, pdfdoc.Bloque{Parrafo: &pp})
			frs = nil
		}
	}
	if soloEcuaciones(p.runs) {
		return uaEcuaciones(p.runs, base.Alinear)
	}
	for _, r := range p.runs {
		switch {
		case r.image != nil:
			if emb := r.image.embedded(); emb != nil {
				vuelca()
				out = append(out, pdfdoc.Bloque{Imagen: &pdfdoc.Imagen{
					Datos: hornear(emb.data, r.image.tono, r.image.recorte), Ancho: float64(emb.width) * 0.75, Alto: float64(emb.height) * 0.75,
					Alt: r.image.alt, Alinear: base.Alinear,
				}})
			} else {
				inf.ImagenesPerdidas++
				if r.image.alt != "" { // lo único que se puede conservar de una imagen externa
					frs = append(frs, pdfdoc.Fragmento{Texto: "[" + r.image.alt + "]", Cursiva: true})
				}
			}
		case r.brk:
			frs = append(frs, pdfdoc.Fragmento{Texto: "\n"})
		case r.text != "":
			frs = append(frs, pdfdoc.Fragmento{
				Texto: r.text, Negrita: r.b || rol != "" || p.style == "Title", Cursiva: r.i || p.style == "Quote", Subrayado: r.u, Tachado: r.strike,
				Color: r.color, Enlace: r.link, Idioma: r.lang,
			})
		}
	}
	vuelca()
	return out
}

// uaEcuaciones son las de un párrafo que no lleva otra cosa: cada una en su renglón, dibujada y con lo
// que se lee como texto alternativo.
func uaEcuaciones(runs []xrun, alinear pdfdoc.Alineacion) []pdfdoc.Bloque {
	out := make([]pdfdoc.Bloque, 0, len(runs))
	for _, r := range runs {
		if r.eq == "" {
			continue
		}
		datos, ancho, alto, _ := imagenEcuacion(r)
		out = append(out, pdfdoc.Bloque{Imagen: &pdfdoc.Imagen{Datos: datos, Ancho: ancho, Alto: alto, Alt: r.text, Alinear: alinear}})
	}
	return out
}

// marcaCasillaUA es la marca de una casilla en el PDF accesible: ☐ y ☑ no están en sus fuentes
// (Figtree y Liberation Sans) y saldrían en blanco; el cuadrado vacío y el lleno, sí.
func marcaCasillaUA(hecha bool) string {
	if hecha {
		return "■"
	}
	return "□"
}

func uaParrafoDeCelda(p xpara, inf *InformePDF) []pdfdoc.Bloque {
	if p.casilla != "" {
		p = p.conCasillaEnTexto(marcaCasillaUA(p.casilla == "1"))
	}
	if p.list != "" { // ponytail: una lista dentro de una celda sale con su viñeta en el texto, sin L/LI
		marca := "• "
		if p.list == "number" {
			marca = cmpOr(p.rotulo(), "-") + " "
		}
		p.runs = append([]xrun{{text: strings.Repeat("  ", p.level) + marca}}, p.runs...)
		p.list = ""
	}
	return uaPartes(p, inf)
}
