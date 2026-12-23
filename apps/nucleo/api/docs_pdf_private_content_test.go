// SPDX-License-Identifier: Apache-2.0
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

func TestPrivatePDFContentEditsStayOnDeviceAndPreserveOriginal(t *testing.T) {
	requests := 0
	data := &privatePDFDataFixture{}
	private, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, &http.Client{Transport: intentTransport(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("private content edit reached HTTP")
	})}).WithPrivateDrive(data)
	if err != nil {
		t.Fatal(err)
	}
	w := pdfsimple.Nuevo()
	w.Texto("Private original text", "F1", 12)
	raw := w.Bytes()
	before := bytes.Clone(raw)
	apply := func(body []byte, fields map[string]string, parts ...PDFParte) PDFRespuesta {
		t.Helper()
		response, err := private.Motor(t.Context(), "/pdf/edit", fields, parts, PDFFichero{Nombre: "private.pdf", Datos: body})
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	analysis := apply(raw, map[string]string{"op": "analizar"})
	var editable localpdf.AnalisisEdicion
	if err := json.Unmarshal(analysis.Datos, &editable); err != nil || len(editable.Fragmentos) == 0 {
		t.Fatal("private editable text unavailable", err)
	}
	changes, err := json.Marshal([]localpdf.CambioDeTexto{{Pagina: 0, ID: editable.Fragmentos[0].ID, Nuevo: "Private revised text"}})
	if err != nil {
		t.Fatal(err)
	}
	edited := apply(raw, map[string]string{"op": "texto", "cambios": string(changes)})
	parsed, err := localpdf.LeerPDF(edited.Datos)
	if err != nil {
		t.Fatal(err)
	}
	text, err := parsed.TextoPlano(0)
	if err != nil || !strings.Contains(text, "Private revised text") {
		t.Fatal("private text edit lost its change", err)
	}
	search := `{"buscar":"original","reemplazar":"changed"}`
	listed := apply(raw, map[string]string{"op": "buscar-reemplazar", "busqueda": search})
	var found struct {
		Matches []localpdf.Coincidencia `json:"coincidencias"`
	}
	if err := json.Unmarshal(listed.Datos, &found); err != nil || len(found.Matches) != 1 {
		t.Fatal("private replacement preview unavailable", err)
	}
	zones := apply(raw, map[string]string{"op": "buscar-zonas", "busqueda": `{"textos":["original"]}`})
	var marked localpdf.ZonasEncontradas
	if err := json.Unmarshal(zones.Datos, &marked); err != nil || len(marked.Coincidencias) != 1 || len(marked.Coincidencias[0].Zonas) != 1 {
		t.Fatal("private search for redaction unavailable", err, string(zones.Datos))
	}
	replaced := apply(raw, map[string]string{"op": "buscar-reemplazar", "busqueda": search, "aplicar": "1"})
	if replaced.Cabecera.Get("X-Sytue-Reemplazos") != "1" {
		t.Fatal("replacement count lost", replaced.Cabecera)
	}
	parsed, err = localpdf.LeerPDF(replaced.Datos)
	if err != nil {
		t.Fatal(err)
	}
	text, err = parsed.TextoPlano(0)
	if err != nil || !strings.Contains(text, "changed") {
		t.Fatal("private replacement lost", err)
	}
	bookmarked := apply(raw, map[string]string{"op": "indice", "marcadores": `[{"Titulo":"Private section","Pagina":0,"Nivel":0}]`})
	parsed, err = localpdf.LeerPDF(bookmarked.Datos)
	if err != nil || len(parsed.IndiceDelDocumento()) != 1 {
		t.Fatal("private bookmark lost", err)
	}
	removed := apply(bookmarked.Datos, map[string]string{"op": "indice"})
	parsed, err = localpdf.LeerPDF(removed.Datos)
	if err != nil || len(parsed.IndiceDelDocumento()) != 0 {
		t.Fatal("clearing bookmarks failed", err)
	}
	var imageData bytes.Buffer
	if err := png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	imagePDF, err := localpdf.ImagenesAPDF([]localpdf.ImagenAPagina{{Datos: imageData.Bytes(), Nombre: "original.png"}})
	if err != nil {
		t.Fatal(err)
	}
	images := func(pdf []byte) []localpdf.ObjetoDePagina {
		t.Helper()
		var list struct {
			Imagenes []localpdf.ObjetoDePagina `json:"imagenes"`
		}
		if err := json.Unmarshal(apply(pdf, map[string]string{"op": "imagenes", "paginas": "1"}).Datos, &list); err != nil {
			t.Fatal(err)
		}
		return list.Imagenes
	}
	placed := images(imagePDF)
	if len(placed) != 1 {
		t.Fatal("private images unavailable", placed)
	}
	removal := `{"pagina":0,"ids":["` + placed[0].ID + `"],"quitar":true}`
	if left := images(apply(imagePDF, map[string]string{"op": "imagen", "cambio": removal}).Datos); len(left) != 0 {
		t.Fatal("private image not removed", left)
	}
	var replacementData bytes.Buffer
	if err := png.Encode(&replacementData, image.NewRGBA(image.Rect(0, 0, 50, 10))); err != nil {
		t.Fatal(err)
	}
	replacement := `{"pagina":0,"ids":["` + placed[0].ID + `"]}`
	replaced = apply(imagePDF, map[string]string{"op": "imagen", "cambio": replacement}, PDFParte{Campo: "imagen", Datos: replacementData.Bytes()})
	if now := images(replaced.Datos); len(now) != 1 || now[0].Ancho != 50 || now[0].Alto != 10 {
		t.Fatal("private replacement image was not used", now)
	}
	added := apply(imagePDF, map[string]string{"op": "poner-imagen", "paginas": "1", "rect": "[10,10,60,20]"}, PDFParte{Campo: "imagen", Datos: replacementData.Bytes()})
	if now := images(added.Datos); len(now) != 2 || now[1].Ancho != 50 {
		t.Fatal("private image was not added", now)
	}
	invalid, err := private.Motor(t.Context(), "/pdf/edit", map[string]string{"op": "imagen", "cambio": replacement}, []PDFParte{{Campo: "imagen", Datos: []byte("not an image")}}, PDFFichero{Nombre: "private.pdf", Datos: imagePDF})
	if err == nil || len(invalid.Datos) != 0 {
		t.Fatal("invalid replacement image error was lost", err)
	}
	texts := func(pdf []byte) []localpdf.TextoDePagina {
		t.Helper()
		var list struct {
			Textos []localpdf.TextoDePagina `json:"textos"`
		}
		if err := json.Unmarshal(apply(pdf, map[string]string{"op": "textos", "paginas": "1"}).Datos, &list); err != nil {
			t.Fatal(err)
		}
		return list.Textos
	}
	written := apply(imagePDF, map[string]string{"op": "poner-texto", "cambio": `{"pagina":0,"rect":[1,1,200,30],"texto":"private","tamano":12}`})
	block := texts(written.Datos)
	if len(block) != 1 || block[0].Texto != "private" {
		t.Fatal("private text was not added", block)
	}
	rewritten := apply(written.Datos, map[string]string{"op": "bloque", "cambio": `{"pagina":0,"ids":["` + block[0].ID + `"],"texto":"changed"}`})
	if now := texts(rewritten.Datos); len(now) != 1 || now[0].Texto != "changed" {
		t.Fatal("private text was not rewritten", now)
	}
	tagged := apply(written.Datos, map[string]string{"op": "etiquetar", "idioma": "en"})
	tagged = apply(tagged.Datos, map[string]string{"op": "etiquetas", "cambios": `{"titulo":"Private"}`})
	var report localpdf.InformeDeAccesibilidad
	if err := json.Unmarshal(apply(tagged.Datos, map[string]string{"op": "accesibilidad"}).Datos, &report); err != nil || !report.Etiquetado || report.Idioma != "en" || report.Titulo != "Private" {
		t.Fatal("private document was not tagged", err, report)
	}
	var reflowed struct{ Paginas []localpdf.PaginaRefluida }
	if err := json.Unmarshal(apply(written.Datos, map[string]string{"op": "refluido", "paginas": "1"}).Datos, &reflowed); err != nil || len(reflowed.Paginas) != 1 || len(reflowed.Paginas[0].Bloques) == 0 {
		t.Fatal("private document was not reflowed", err, reflowed)
	}
	data.rootFailureAt = data.roots + 2
	revoked, err := private.Motor(t.Context(), "/pdf/edit", map[string]string{"op": "indice"}, nil, PDFFichero{Nombre: "private.pdf", Datos: raw})
	if err == nil || len(revoked.Datos) != 0 || requests != 0 || !bytes.Equal(raw, before) {
		t.Fatal("content edit escaped authorization or changed the source", err, requests)
	}
}

// Adjuntar y quitar un fichero en un PDF de la bóveda: el fichero va en la parte que
// pide la operación (`adjunto`), y ni la una ni la otra salen del dispositivo.
func TestPrivatePDFAttachmentsStayOnDevice(t *testing.T) {
	requests := 0
	private, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, &http.Client{Transport: intentTransport(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("private attachment edit reached HTTP")
	})}).WithPrivateDrive(&privatePDFDataFixture{})
	if err != nil {
		t.Fatal(err)
	}
	w := pdfsimple.Nuevo()
	w.Texto("Private original text", "F1", 12)
	raw := w.Bytes()
	edit := func(body []byte, fields map[string]string, parts ...PDFParte) (PDFRespuesta, error) {
		return private.Motor(t.Context(), "/pdf/edit", fields, parts, PDFFichero{Nombre: "private.pdf", Datos: body})
	}
	attached, err := edit(raw, map[string]string{"op": "adjuntar", "nombre": "notas.txt"}, PDFParte{Campo: "adjunto", Datos: []byte("hola")})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := localpdf.LeerPDF(attached.Datos)
	if err != nil {
		t.Fatal(err)
	}
	if list := parsed.AdjuntosDelDocumento(); len(list) != 1 || list[0].Nombre != "notas.txt" {
		t.Fatalf("attachments = %+v", list)
	}
	removed, err := edit(attached.Datos, map[string]string{"op": "quitar-adjunto", "nombre": "notas.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(removed.Datos, []byte("notas.txt")) {
		t.Fatal("the removed attachment is still in the file")
	}
	// The file goes in the part the operation reads: as `imagen`, or with no file, it is refused.
	for _, parts := range [][]PDFParte{{{Campo: "imagen", Datos: []byte("hola")}}, nil} {
		if _, err := edit(raw, map[string]string{"op": "adjuntar", "nombre": "x.txt"}, parts...); err == nil {
			t.Errorf("parts %v: attached anyway", parts)
		}
	}
	_, err = edit(raw, map[string]string{"op": "adjuntar", "nombre": "x.txt"}, PDFParte{Campo: "adjunto", Datos: make([]byte, localpdf.MaxAttachmentBytes+1)})
	// Over the limit it is refused like an oversized image, as the service does.
	var big *Error
	if !errors.As(err, &big) || big.Status != http.StatusBadRequest || !strings.Contains(big.Body, "too large") {
		t.Errorf("an attachment over the limit: %v; want it refused as too large", err)
	}
	if requests != 0 {
		t.Fatalf("%d requests left the device", requests)
	}
}
