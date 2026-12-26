// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strconv"
)

// La vista inicial: con qué página, a qué tamaño y con qué panel pide abrirse un documento
// (ISO 32000-2 §7.7.2, /OpenAction, /PageLayout, /PageMode y /ViewerPreferences).

// VistaInicial es lo que pide. Lo vacío lo decide el lector.
type VistaInicial struct {
	// Pagina es con la que se abre, contada desde 0.
	Pagina int `json:"pagina"`
	// Zoom es «pagina» (entera), «ancho» o un tanto por ciento: «100» es el tamaño real.
	Zoom string `json:"zoom,omitempty"`
	// Disposicion es «una», «continua», «dos», «dos-continua» y, con la primera sola,
	// «dos-portada» y «dos-portada-continua».
	Disposicion string `json:"disposicion,omitempty"`
	// Panel es «ninguno», «marcadores», «miniaturas», «adjuntos» o «capas»; «completa» es la
	// pantalla completa.
	Panel string `json:"panel,omitempty"`
	// Titulo: la ventana enseña el del documento y no el nombre del fichero.
	Titulo bool `json:"titulo,omitempty"`
	// OtraAccion: al abrirse hace algo que no es ir a una página —un programa, otro
	// fichero—. Ni se ejecuta ni se dice cuál.
	OtraAccion bool `json:"otra_accion,omitempty"`
}

var (
	disposicionesPDF = map[string]pdfName{
		"una": "SinglePage", "continua": "OneColumn", "dos": "TwoPageLeft", "dos-continua": "TwoColumnLeft",
		"dos-portada": "TwoPageRight", "dos-portada-continua": "TwoColumnRight",
	}
	panelesPDF = map[string]pdfName{
		"ninguno": "UseNone", "marcadores": "UseOutlines", "miniaturas": "UseThumbs", "adjuntos": "UseAttachments",
		"capas": "UseOC", "completa": "FullScreen",
	}
)

const (
	zoomPagina = "pagina"
	zoomAncho  = "ancho"
	// El margen del zoom de los lectores, en tanto por ciento.
	minZoomInicial, maxZoomInicial = 8, 6400
)

// VistaInicial es la que pide el documento.
func (d *PDFDoc) VistaInicial() VistaInicial {
	catalogo := d.catalogo()
	v := VistaInicial{
		Disposicion: claveDe(disposicionesPDF, d.resolver(catalogo["PageLayout"])),
		Panel:       claveDe(panelesPDF, d.resolver(catalogo["PageMode"])),
	}
	preferencias, _ := d.resolver(catalogo["ViewerPreferences"]).(pdfDict)
	v.Titulo = d.resolver(preferencias["DisplayDocTitle"]) == true
	dest, deOtra := d.destinoAlAbrir(catalogo["OpenAction"])
	v.OtraAccion = deOtra
	if n := d.paginaDeDestino(dest, d.paginaPorObjeto()); n >= 0 {
		v.Pagina = n
		v.Zoom = d.zoomDeDestino(d.destinoResuelto(dest, 0))
	}
	return v
}

// destinoAlAbrir es adónde va la /OpenAction, y si es otra cosa que ir a una página, sola o
// detrás (/Next).
func (d *PDFDoc) destinoAlAbrir(v pdfObj) (dest pdfObj, otra bool) {
	accion, ok := d.resolver(v).(pdfDict)
	if !ok {
		return v, false
	}
	if s, _ := d.resolver(accion["S"]).(pdfName); s != "GoTo" {
		return nil, true
	}
	return accion["D"], accion["Next"] != nil
}

func (d *PDFDoc) zoomDeDestino(dest pdfArray) string {
	if len(dest) < 2 {
		return ""
	}
	switch modo, _ := d.resolver(dest[1]).(pdfName); modo {
	case "Fit", "FitB":
		return zoomPagina
	case "FitH", "FitBH":
		return zoomAncho
	case "XYZ":
		if len(dest) > 4 {
			if z := math.Round(100 * comoReal(d.resolver(dest[4]))); z >= 1 {
				return strconv.Itoa(int(min(max(z, minZoomInicial), maxZoomInicial)))
			}
		}
	}
	return ""
}

// claveDe es el nombre nuestro de un valor del PDF, o vacío.
func claveDe(m map[string]pdfName, v pdfObj) string {
	for k, suyo := range m {
		if v == suyo {
			return k
		}
	}
	return ""
}

// CambiarVistaInicialPDF la escribe entera, anexada. Lo que el documento hiciera al abrirse
// que no fuera ir a una página se queda, salvo que se pida página o zoom: van en el mismo
// sitio.
func CambiarVistaInicialPDF(doc *PDFDoc, v VistaInicial) ([]byte, error) {
	if v.Pagina < 0 || v.Pagina >= doc.NumPaginas() {
		return nil, inputError(fmt.Sprintf("Page %d does not exist: the document has %d.", v.Pagina+1, doc.NumPaginas()))
	}
	if v.Disposicion != "" && disposicionesPDF[v.Disposicion] == "" {
		return nil, inputError(fmt.Sprintf("%q is not a page layout.", v.Disposicion))
	}
	if v.Panel != "" && panelesPDF[v.Panel] == "" {
		return nil, inputError(fmt.Sprintf("%q is not a panel.", v.Panel))
	}
	if n, err := strconv.Atoi(v.Zoom); v.Zoom != "" && v.Zoom != zoomPagina && v.Zoom != zoomAncho &&
		(err != nil || n < minZoomInicial || n > maxZoomInicial) {
		return nil, inputError(fmt.Sprintf("The zoom goes from %d to %d per cent.", minZoomInicial, maxZoomInicial))
	}
	doc, err := doc.paraAnexar()
	if err != nil {
		return nil, err
	}
	return doc.anexarOReescribir(func(d *PDFDoc) ([]byte, error) { return d.anexarVistaInicial(v) })
}

func (d *PDFDoc) anexarVistaInicial(v VistaInicial) ([]byte, error) {
	if d.conservaFirmas() {
		if err := admiteAnexo(d, anexoOtro); err != nil {
			return nil, err
		}
	}
	e, err := nuevoAnexo(d)
	if err != nil {
		return nil, err
	}
	ref, ok := d.trailer["Root"].(pdfRef)
	if !ok || d.catalogo() == nil {
		return nil, fmt.Errorf("%w: el /Root no es una referencia", ErrInvalidaFirmas)
	}
	catalogo := copiaLlana(d.catalogo())
	poner := func(clave, valor pdfName) {
		if valor == "" {
			delete(catalogo, clave)
		} else {
			catalogo[clave] = valor
		}
	}
	poner("PageLayout", disposicionesPDF[v.Disposicion])
	poner("PageMode", panelesPDF[v.Panel])

	preferencias, _ := d.resolver(catalogo["ViewerPreferences"]).(pdfDict)
	preferencias = copiaLlana(preferencias)
	delete(preferencias, "DisplayDocTitle")
	if v.Titulo {
		preferencias["DisplayDocTitle"] = true
	}
	delete(catalogo, "ViewerPreferences")
	if len(preferencias) > 0 {
		catalogo["ViewerPreferences"] = preferencias
	}

	if _, otra := d.destinoAlAbrir(catalogo["OpenAction"]); v.Pagina > 0 || v.Zoom != "" {
		catalogo["OpenAction"] = destinoConZoom(d.paginas[v.Pagina], v.Zoom)
	} else if !otra {
		delete(catalogo, "OpenAction")
	}
	return anexar(d, e, map[int]objetoSalida{ref.Num: {valor: catalogo}})
}

// destinoConZoom va arriba de la página, a ese tamaño.
func destinoConZoom(p PDFPagina, zoom string) pdfArray {
	switch zoom {
	case zoomPagina:
		return pdfArray{pdfRef{Num: p.num}, pdfName("Fit")}
	case zoomAncho:
		return pdfArray{pdfRef{Num: p.num}, pdfName("FitH"), p.Caja[3]}
	}
	arriba := 0.0
	dest := destinoA(p, &arriba)
	if n, err := strconv.Atoi(zoom); err == nil {
		dest[4] = float64(n) / 100
	}
	return dest
}
