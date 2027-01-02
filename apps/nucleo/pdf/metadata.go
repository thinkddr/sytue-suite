// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"time"
)

// MaxIndexedPages bounds text extraction while retaining the complete page list.
const MaxIndexedPages = 500

// PageIndex is the shared page description used by device and HTTP PDF views.
type PageIndex struct {
	// Numero es 1-based, como lo ve el usuario en su visor.
	Numero int `json:"numero"`
	// Ancho y Alto en puntos, ya con la rotación aplicada.
	Ancho float64 `json:"ancho"`
	Alto  float64 `json:"alto"`
	// Rotacion en grados, tal cual la declara el documento.
	Rotacion int `json:"rotacion"`
	// Caja es lo que se ve de la página, ordenado [x0 y0 x1 y1]: la /CropBox
	// recortada a la /MediaBox, o la /MediaBox si no hay. Lo necesita el editor para
	// pasar de las coordenadas del ratón a las del PDF: con un origen que no sea
	// (0,0) —que existe— un resaltado caería desplazado por el margen.
	Caja [4]float64 `json:"caja"`
	// Cajas son las que el documento le pone a la página además del papel, en su espacio y por
	// el nombre que les da `recortar`: recorte, corte, sangrado y arte. nil, ninguna.
	Cajas map[string][4]float64 `json:"cajas,omitempty"`
	// Extracto son las primeras palabras de la página, para reconocerla. Vacío
	// en una página que solo tiene imágenes, que también es información útil.
	// Ausente (nil) en la que no se llegó a leer: `/pdf/content` corta por tiempo
	// (presupuestoExtractos), y una página sin leer NO es una página sin texto.
	Extracto *string `json:"extracto,omitempty"`
	// Transicion es cómo entra al presentar el documento; nil, de golpe.
	Transicion *Transicion `json:"transicion,omitempty"`
	// Escala es la escala de medición principal de la página (/VP), 1:Escala; 0 si no declara ninguna.
	Escala float64 `json:"escala,omitempty"`
	// Escalas son las zonas de medición (/VP) de la página, en el orden del documento.
	Escalas []ViewportDeMedida `json:"escalas,omitempty"`
}

// IndexPages builds page metadata with a bounded text-extraction budget.
func IndexPages(doc *PDFDoc, hasta int, presupuesto time.Duration) []PageIndex {
	out, _ := indexPages(doc, hasta, plazoDe(presupuesto))
	return out
}

// plazo es hasta cuándo se lee texto. Sin plazo no se corta.
type plazo struct{ fin time.Time }

func plazoDe(presupuesto time.Duration) plazo {
	if presupuesto == 0 {
		return plazo{}
	}
	return plazo{time.Now().Add(presupuesto)}
}

func (p plazo) queda() bool { return p.fin.IsZero() || time.Now().Before(p.fin) }

// indexPages dice también qué páginas pueden llevar una dirección escrita.
func indexPages(doc *PDFDoc, hasta int, p plazo) (out []PageIndex, conDireccion []int) {
	n := min(doc.NumPaginas(), hasta)
	out = make([]PageIndex, 0, n)
	for i := range n {
		pag, err := doc.Pagina(i)
		if err != nil {
			continue
		}
		pi := doc.pageIndex(i, pag)
		pi.Transicion = doc.transicionDe(i)
		// La primera SIEMPRE: es la que dice si el documento es un escaneo sin texto.
		if i < MaxIndexedPages && (i == 0 || p.queda()) {
			texto, err := doc.TextoPlano(i)
			if err != nil {
				// Una página ilegible no invalida el índice: se devuelve con el
				// extracto vacío, que sigue permitiendo elegirla por número y tamaño.
				texto = ""
			}
			e := Excerpt(texto, 120)
			pi.Extracto = &e
			if puedeLlevarDireccion(texto) {
				conDireccion = append(conDireccion, i)
			}
		}
		out = append(out, pi)
	}
	return out, conDireccion
}

func (d *PDFDoc) pageIndex(i int, p PDFPagina) PageIndex {
	out := PageIndex{Numero: i + 1, Ancho: p.Ancho, Alto: p.Alto, Rotacion: p.Rotacion, Caja: p.Caja}
	for nombre, clave := range cajasQueSePonen {
		if c, ok := d.cajaPuesta(p, clave); ok && nombre != "" {
			if out.Cajas == nil {
				out.Cajas = map[string][4]float64{}
			}
			out.Cajas[nombre] = c
		}
	}
	if escalas := d.escalasDe(p); len(escalas) > 0 {
		out.Escalas = escalas
		out.Escala = EscalaPrincipalDeViewports(escalas)
	}
	return out
}

// pageSizes is the page list without reading any text.
func pageSizes(doc *PDFDoc) []PageIndex {
	out := make([]PageIndex, 0, doc.NumPaginas())
	for i := range doc.NumPaginas() {
		if p, err := doc.Pagina(i); err == nil {
			out = append(out, doc.pageIndex(i, p))
		}
	}
	return out
}

// Excerpt collapses whitespace and truncates on a word boundary.
func Excerpt(texto string, maxRunas int) string {
	// strings.Fields ya parte por unicode.IsSpace y colapsa los espacios seguidos:
	// es exactamente lo que hacía el FieldsFunc con su lambda.
	limpio := strings.Join(strings.Fields(texto), " ")
	if limpio == "" {
		return ""
	}
	runas := []rune(limpio)
	if len(runas) <= maxRunas {
		return limpio
	}
	corte := string(runas[:maxRunas])
	if i := strings.LastIndexByte(corte, ' '); i > maxRunas/2 {
		corte = corte[:i]
	}
	return corte + "…"
}

// Summary describes a PDF for the shared studio without persisting its contents.
// The page list is the one shown (see Vista), so it matches what RenderView draws.
func Summary(doc *PDFDoc, budget time.Duration) map[string]any {
	vista := doc.Vista()
	hasta := plazoDe(budget)
	paginas, conDireccion := indexPages(vista, vista.NumPaginas(), hasta)
	enlaces := doc.EnlacesDelDocumento()
	resumen := map[string]any{
		"paginas": paginas, "total": vista.NumPaginas(),
		"indice": doc.IndiceDelDocumento(), "enlaces": enlaces,
		"direcciones": vista.direccionesEscritas(conDireccion, enlaces, hasta),
		"adjuntos":    doc.AdjuntosDelDocumento(), "portfolio": doc.PortfolioDelDocumento(),
		"multimedia":  doc.MultimediaDelDocumento(),
		"anotaciones": doc.AnotacionesDelDocumento(),
		"campos":      conAvisos(doc.CamposDelFormulario()), "firmas": doc.FirmasDelDocumento(),
		"xfa":     doc.FormularioXFA(),
		"cifrado": doc.EstaCifrado(), "permisos": doc.PermisosDelDocumento(), "huella": doc.Huella(),
	}
	if n := len(doc.tablasDeDestinos().ids()); n > 0 {
		resumen["destinos"] = n
	}
	if n := len(doc.hilos()); n > 0 {
		resumen["articulos"] = n
	}
	if r := vista.Rotulos(); r != nil {
		resumen["rotulos"] = r
	}
	if v := doc.VistaInicial(); v != (VistaInicial{}) {
		resumen["apertura"] = v
	}
	return resumen
}

// ArchivalChange reports when an edit removes or lowers the declared PDF/A level.
func ArchivalChange(before *PDFDoc, after []byte) string {
	if before == nil {
		return ""
	}
	previous := before.DeclaraPDFA()
	if previous == "" {
		return ""
	}
	next := ""
	if doc, err := before.releer(after); err == nil {
		next = doc.DeclaraPDFA()
	}
	switch {
	case next == "":
		return "perdido"
	case strings.HasSuffix(previous, "a") && strings.HasSuffix(next, "b"):
		return "rebajado"
	default:
		return ""
	}
}
