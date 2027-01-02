// SPDX-License-Identifier: Apache-2.0
package http

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

func TestSharedPDFContentHTTPPreservesReplacementContract(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("Private original text", "F1", 12)
	raw := w.Bytes()
	response := httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, map[string]string{"op": "buscar-reemplazar", "busqueda": `{"buscar":"original","reemplazar":"changed"}`, "aplicar": "1"}, nil))
	if response.Code != http.StatusOK || response.Header().Get("X-Sytue-Reemplazos") != "1" {
		t.Fatal("HTTP replacement contract changed", response.Code, response.Header())
	}
	doc, err := domain.LeerPDF(response.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	text, err := doc.TextoPlano(0)
	if err != nil || !strings.Contains(text, "changed") {
		t.Fatal("HTTP replacement lost", err)
	}
	response = httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, map[string]string{"op": "buscar-zonas", "busqueda": `{"textos":["original"]}`}, nil))
	if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, `"texto":"original","zonas":[[`) {
		t.Fatal("HTTP search for redaction lost", response.Code, body)
	}
	response = httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, map[string]string{"op": "capas-puestas"}, nil))
	if body := response.Body.String(); response.Code != http.StatusOK || strings.TrimSpace(body) != `{"capas":[]}` {
		t.Fatal("HTTP list of layers lost", response.Code, body)
	}
	response = httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, map[string]string{"op": "texto", "cambios": "[] {}"}, nil))
	if response.Code != http.StatusBadRequest {
		t.Fatal("HTTP accepted more than one JSON request", response.Code)
	}
}

// Los rótulos de las páginas se escriben y salen en el contenido del documento.
func TestPDFPageLabelsOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("cover", "F1", 12)
	response := httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, writer.Bytes(), map[string]string{"op": "rotulos", "tramos": `[{"desde":1,"estilo":"r","primero":4}]`}, nil))
	if response.Code != http.StatusOK {
		t.Fatal(response.Code, response.Body)
	}
	doc, err := domain.LeerPDF(response.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	labels, _ := domain.Summary(doc, 0)["rotulos"].(*domain.RotulosDelDocumento)
	if labels == nil || len(labels.Paginas) != 1 || labels.Paginas[0] != "iv" {
		t.Fatalf("%+v", labels)
	}
}

// Un documento sin etiquetas dice lo que le falta, se etiqueta y se corrige lo que salió.
func TestPDFTagsOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("tagged", "F1", 12)
	source := writer.Bytes()
	edit := func(raw []byte, fields map[string]string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, formOperationRequest(t, raw, fields, nil))
		return response
	}
	read := func(raw []byte) (report domain.InformeDeAccesibilidad) {
		t.Helper()
		response := edit(raw, map[string]string{"op": "accesibilidad"})
		if err := json.Unmarshal(response.Body.Bytes(), &report); response.Code != http.StatusOK || err != nil {
			t.Fatal(response.Code, response.Body, err)
		}
		return report
	}
	if before := read(source); before.Etiquetado || len(before.Problemas) == 0 {
		t.Fatalf("%+v", before)
	}
	changes := map[string]string{"op": "etiquetas", "cambios": `{"elementos":[{"id":"0.0","tipo":"H1"}]}`}
	if response := edit(source, changes); response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "pdf_not_tagged") {
		t.Fatal(response.Code, response.Body)
	}
	tagged := edit(source, map[string]string{"op": "etiquetar", "idioma": "en"})
	if tagged.Code != http.StatusOK {
		t.Fatal(tagged.Code, tagged.Body)
	}
	if again := edit(tagged.Body.Bytes(), map[string]string{"op": "etiquetar"}); again.Code != http.StatusConflict || !strings.Contains(again.Body.String(), "pdf_already_tagged") {
		t.Fatal(again.Code, again.Body)
	}
	if again := edit(tagged.Body.Bytes(), map[string]string{"op": "etiquetar", "rehacer": "1"}); again.Code != http.StatusOK {
		t.Fatal(again.Code, again.Body)
	}
	corrected := edit(tagged.Body.Bytes(), changes)
	if after := read(corrected.Body.Bytes()); !after.Etiquetado || after.Idioma != "en" || len(after.Elementos) != 2 || after.Elementos[1].Tipo != "H1" || after.Elementos[1].Texto != "tagged" {
		t.Fatalf("%+v", after)
	}
}

// La vista refluida es una lectura de las páginas que se piden.
func TestPDFReflowOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("first", "F1", 12)
	writer.NuevaPagina()
	writer.Texto("second", "F1", 12)
	response := httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, writer.Bytes(), map[string]string{"op": "refluido", "paginas": "2"}, nil))
	var reflowed struct {
		Paginas []domain.PaginaRefluida `json:"paginas"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &reflowed); response.Code != http.StatusOK || err != nil {
		t.Fatal(response.Code, response.Body, err)
	}
	if p := reflowed.Paginas; len(p) != 1 || p[0].Pagina != 1 || len(p[0].Bloques) != 1 || p[0].Bloques[0].Trozos[0].Texto != "second" {
		t.Fatalf("%+v", p)
	}
}

// Contar las palabras lee las páginas que se piden, y lo seleccionado.
func TestPDFWordCountOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("first page", "F1", 12)
	writer.NuevaPagina()
	writer.Texto("second", "F1", 12)
	response := httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, formOperationRequest(t, writer.Bytes(), map[string]string{"op": "contar", "paginas": "2", "texto": "three se-\nlected words"}, nil))
	var counted map[string]map[string]int
	if err := json.Unmarshal(response.Body.Bytes(), &counted); response.Code != http.StatusOK || err != nil {
		t.Fatal(response.Code, response.Body, err)
	}
	if counted["paginas"]["palabras"] != 1 || counted["paginas"]["paginas"] != 1 || counted["seleccion"]["palabras"] != 3 {
		t.Fatalf("%+v", counted)
	}
}

// Las imágenes de la página: se ponen, se leen con su sitio y se cambian con el fichero de la
// parte `imagen`.
func TestPDFImagesOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("images", "F1", 12)
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewGray(image.Rect(0, 0, 20, 10))); err != nil {
		t.Fatal(err)
	}
	run := func(raw []byte, fields map[string]string, files map[string][]byte) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, editRequest(t, raw, fields, files))
		if response.Code != http.StatusOK {
			t.Fatal(fields, response.Code, response.Body)
		}
		return response
	}
	images := func(raw []byte) []domain.ObjetoDePagina {
		t.Helper()
		var body struct {
			Imagenes []domain.ObjetoDePagina `json:"imagenes"`
		}
		if err := json.Unmarshal(run(raw, map[string]string{"op": "imagenes", "paginas": "1"}, map[string][]byte{}).Body.Bytes(), &body); err != nil || body.Imagenes == nil {
			t.Fatal(body, err)
		}
		return body.Imagenes
	}
	if list := images(writer.Bytes()); len(list) != 0 {
		t.Fatal(list)
	}
	added := run(writer.Bytes(), map[string]string{"op": "poner-imagen", "paginas": "1", "rect": "[100,100,140,120]"}, map[string][]byte{"imagen": picture.Bytes()})
	list := images(added.Body.Bytes())
	if len(list) != 1 || list[0].Ancho != 20 || list[0].Rect != [4]float64{100, 100, 140, 120} {
		t.Fatalf("puesta: %+v", list)
	}
	changed := run(added.Body.Bytes(), map[string]string{"op": "imagen", "cambio": `{"pagina":0,"ids":["` + list[0].ID + `"],"rect":[10,10,50,30]}`}, map[string][]byte{})
	if list = images(changed.Body.Bytes()); changed.Header().Get("X-Sytue-Reemplazos") != "1" || len(list) != 1 || list[0].Rect != [4]float64{10, 10, 50, 30} {
		t.Fatalf("movida: %+v %v", list, changed.Header())
	}
}

// The text blocks of a page are listed, rewritten in place and added over HTTP.
func TestPDFTextBlocksOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("some words", "F1", 12)
	run := func(raw []byte, fields map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		(&Handler{}).pdfEditar(response, editRequest(t, raw, fields, map[string][]byte{}))
		if response.Code != http.StatusOK {
			t.Fatal(fields, response.Code, response.Body)
		}
		return response
	}
	blocks := func(raw []byte) []domain.TextoDePagina {
		t.Helper()
		var body struct {
			Textos []domain.TextoDePagina `json:"textos"`
		}
		if err := json.Unmarshal(run(raw, map[string]string{"op": "textos", "paginas": "1"}).Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Textos
	}
	list := blocks(writer.Bytes())
	if len(list) != 1 || list[0].Texto != "some words" {
		t.Fatalf("listed: %+v", list)
	}
	changed := run(writer.Bytes(), map[string]string{"op": "bloque", "cambio": `{"pagina":0,"ids":["` + list[0].ID + `"],"texto":"other λ words"}`})
	if list = blocks(changed.Body.Bytes()); changed.Header().Get("X-Sytue-Letras-Sustituidas") != "1" || len(list) != 1 || list[0].Texto != "other λ words" {
		t.Fatalf("rewritten: %+v %v", list, changed.Header())
	}
	added := run(changed.Body.Bytes(), map[string]string{"op": "poner-texto", "cambio": `{"pagina":0,"rect":[50,50,300,100],"texto":"more","tamano":12}`})
	if list = blocks(added.Body.Bytes()); len(list) != 2 || list[1].Texto != "more" {
		t.Fatalf("added: %+v", list)
	}
	response := httptest.NewRecorder()
	(&Handler{}).pdfEditar(response, editRequest(t, writer.Bytes(), map[string]string{"op": "bloque", "cambio": `{"pagina":0,"ids":["99999"],"quitar":true}`}, map[string][]byte{}))
	if response.Code < 400 || response.Code >= 500 {
		t.Fatal("a missing block is not the server's fault", response.Code, response.Body)
	}
}

func TestPDFPageScaleAndInterlacedPNGOverHTTP(t *testing.T) {
	writer := pdfsimple.Nuevo()
	writer.Texto("scale test", "F1", 12)
	raw := writer.Bytes()

	// op=escala-pagina escribe /VP y Summary lo devuelve.
	res := httptest.NewRecorder()
	(&Handler{}).pdfEditar(res, formOperationRequest(t, raw, map[string]string{
		"op":     "escala-pagina",
		"pagina": "1",
		"escala": `{"escala":100,"unidad":"m","nombre":"Planta"}`,
	}, nil))
	if res.Code != http.StatusOK {
		t.Fatalf("escala-pagina: %d %s", res.Code, res.Body.String())
	}
	doc, err := domain.LeerPDF(res.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	paginas, _ := domain.Summary(doc, 0)["paginas"].([]domain.PageIndex)
	if len(paginas) != 1 || paginas[0].Escala != 100 || len(paginas[0].Escalas) != 1 || paginas[0].Escalas[0].Nombre != "Planta" {
		t.Fatalf("Summary paginas = %+v", paginas)
	}

	// op=exportar con formato=png y entrelazado=true devuelve PNG Adam7 (byte 28 == 1).
	exp := httptest.NewRecorder()
	(&Handler{}).pdfEditar(exp, formOperationRequest(t, raw, map[string]string{
		"op":       "exportar",
		"paginas":  "1",
		"exportar": `{"formato":"png","ppp":72,"entrelazado":true}`,
	}, nil))
	if exp.Code != http.StatusOK || exp.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("exportar png entrelazado: %d %v %s", exp.Code, exp.Header(), exp.Body.String())
	}
	pngBytes := exp.Body.Bytes()
	if len(pngBytes) < 33 || pngBytes[28] != 1 {
		t.Fatalf("PNG no es Adam7: len=%d byte28=%d", len(pngBytes), pngBytes[28])
	}
	if _, err := png.Decode(bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
}

func TestPDFEditHTTPPathPointsAndTextClippedObject(t *testing.T) {
	// Crear una plantilla rayado (contiene líneas vectoriales) y verificar `op=objetos` → `trazado` → `op=imagen`.
	raw, err := domain.CrearDesdePlantillaPDF(domain.OpcionesPlantilla{Plantilla: "rayado"})
	if err != nil {
		t.Fatal(err)
	}
	resObjs := httptest.NewRecorder()
	(&Handler{}).pdfEditar(resObjs, formOperationRequest(t, raw, map[string]string{"op": "objetos", "paginas": "1"}, nil))
	if resObjs.Code != http.StatusOK {
		t.Fatalf("op=objetos: %d %s", resObjs.Code, resObjs.Body)
	}
	var listado struct {
		Objetos []domain.ObjetoDePagina `json:"objetos"`
	}
	if err := json.Unmarshal(resObjs.Body.Bytes(), &listado); err != nil || len(listado.Objetos) == 0 || len(listado.Objetos[0].Trazado) < 2 {
		t.Fatalf("objetos sin trazado: %+v (%v)", listado.Objetos, err)
	}
	primero := listado.Objetos[0]
	editado := append([]domain.SegmentoDeTrazado(nil), primero.Trazado...)
	editado[1] = domain.SegmentoDeTrazado{Op: "l", Puntos: [][2]float64{{300, editado[1].Puntos[0][1]}}}
	cambioJSON, err := json.Marshal(domain.CambioDeObjeto{
		Pagina:  0,
		IDs:     []string{primero.ID},
		Trazado: editado,
	})
	if err != nil {
		t.Fatal(err)
	}
	resEdit := httptest.NewRecorder()
	(&Handler{}).pdfEditar(resEdit, formOperationRequest(t, raw, map[string]string{"op": "imagen", "cambio": string(cambioJSON)}, nil))
	if resEdit.Code != http.StatusOK {
		t.Fatalf("op=imagen con trazado: %d %s", resEdit.Code, resEdit.Body)
	}
	doc, err := domain.LeerPDF(resEdit.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if despues := doc.ObjetosDeLasPaginas([]int{0}); len(despues) == 0 || len(despues[0].Trazado) < 2 || despues[0].Trazado[1].Puntos[0][0] != 300 {
		t.Fatalf("trazado tras editar por HTTP = %+v", despues[0].Trazado)
	}
}
