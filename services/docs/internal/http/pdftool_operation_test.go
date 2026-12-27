// SPDX-License-Identifier: Apache-2.0
package http

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pdfsimple"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

func TestPDFToolsHTTPPreserveCompressionSummaryAndRejectInvalidMargins(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("preserved contract", "F1", 12)
	raw := w.Bytes()
	response := httptest.NewRecorder()
	(&Handler{}).pdfHerramientas(response, formOperationRequest(t, raw, map[string]string{"op": "comprimir", "nivel": "sin-perdida"}, nil))
	if response.Code != http.StatusOK || response.Header().Get("X-Sytue-Bytes-Antes") != strconv.Itoa(len(raw)) || response.Header().Get("X-Sytue-Bytes-Despues") != strconv.Itoa(response.Body.Len()) {
		t.Fatal("HTTP compression contract changed", response.Code, response.Header())
	}
	if _, err := domain.LeerPDF(response.Body.Bytes()); err != nil {
		t.Fatal(err)
	}
	for _, margins := range []string{"NaN,0,0,0", "0,Inf,0,0"} {
		response = httptest.NewRecorder()
		(&Handler{}).pdfHerramientas(response, formOperationRequest(t, raw, map[string]string{"op": "recortar", "margenes": margins}, nil))
		if response.Code != http.StatusBadRequest {
			t.Fatal("HTTP accepted non-finite margins", response.Code)
		}
	}
}

func TestPDFToolsHTTPListTheMarkedText(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("marked words", "F1", 12)
	doc, err := domain.LeerPDF(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	marked, err := domain.AnadirAnotacionesPDF(doc, []domain.Anotacion{{Tipo: domain.AnotResaltado, Rect: [4]float64{0, 0, 595, 842}, Autor: "Ana"}})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	(&Handler{}).pdfHerramientas(response, formOperationRequest(t, marked, map[string]string{"op": "texto-marcado", "formato": "csv", "rotulos": `{"columna-autor":"Autor"}`}, nil))
	var list struct {
		Cuantos int
		Texto   string
	}
	if err := json.Unmarshal(response.Body.Bytes(), &list); response.Code != http.StatusOK || err != nil {
		t.Fatal(response.Code, response.Body, err)
	}
	if list.Cuantos != 1 || !strings.Contains(list.Texto, "marked words") || !strings.Contains(list.Texto, "Autor") || !strings.Contains(list.Texto, "Ana") {
		t.Fatalf("%+v", list)
	}
}

// Sin título, la copia para imprenta se llama como el fichero que llega, y no como diga un campo.
func TestPDFToolsHTTPNameThePressCopyAfterTheFile(t *testing.T) {
	w := httptest.NewRecorder()
	imagen := pdfsimple.Nuevo().Bytes()
	(&Handler{}).pdfHerramientas(w, formOperationRequest(t, imagen, map[string]string{"op": "imprenta", "nombre": "otro.pdf"}, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), ">form</rdf:li>") {
		t.Fatal(w.Code, w.Body.String()[:min(300, w.Body.Len())])
	}
}

// Las planchas de una página llegan en una respuesta, y lo que no se entiende se dice.
func TestPDFToolsHTTPSeparateTheInks(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("black text", "F1", 12)
	raw := w.Bytes()
	for _, c := range []struct {
		campos map[string]string
		estado int
	}{
		{map[string]string{"pagina": "1", "escala": "0.5", "condicion": "fogra47", "sobreimpresion": "0"}, http.StatusOK},
		{map[string]string{"pagina": "2"}, http.StatusBadRequest},
		{map[string]string{"pagina": "1", "perfil": "bm8="}, http.StatusUnprocessableEntity},
	} {
		c.campos["op"] = "tintas"
		response := httptest.NewRecorder()
		(&Handler{}).pdfHerramientas(response, formOperationRequest(t, raw, c.campos, nil))
		if response.Code != c.estado {
			t.Fatal(c.campos, response.Code, response.Body)
		}
		if c.estado != http.StatusOK {
			continue
		}
		var page struct {
			Ancho, Alto int
			Tope        float64
			Tintas      []struct{ Nombre, Plano string }
		}
		if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(err, response.Header())
		}
		if page.Ancho != 298 || page.Alto != 421 || page.Tope != 300 || len(page.Tintas) != 4 || page.Tintas[3].Nombre != "Black" || page.Tintas[3].Plano == "" {
			t.Errorf("%dx%d, %g %%, %v", page.Ancho, page.Alto, page.Tope, page.Tintas)
		}
	}
}

// Una cartera se arma con ficheros de cualquier tipo, sin abrirlos como PDF, y
// cada uno en la carpeta que dice `carpetas`.
func TestPDFToolsHTTPCreatesAPortfolio(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("informe", "F1", 12)
	informe := w.Bytes()
	peticion := func(ficheros [][2]string, campos map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		var cuerpo bytes.Buffer
		form := multipart.NewWriter(&cuerpo)
		for _, f := range ficheros {
			parte, err := form.CreateFormFile("file", f[0])
			if err != nil {
				t.Fatal(err)
			}
			_, _ = parte.Write([]byte(f[1]))
		}
		for k, v := range campos {
			_ = form.WriteField(k, v)
		}
		_ = form.Close()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/tools", &cuerpo)
		r.Header.Set("Content-Type", form.FormDataContentType())
		r = r.WithContext(authn.Into(r.Context(), authn.Claims{Subject: "owner", Tenant: "acme"}))
		res := httptest.NewRecorder()
		(&Handler{}).pdfHerramientas(res, r)
		return res
	}
	res := peticion([][2]string{{"informe.pdf", string(informe)}, {"foto.png", "no es una imagen"}},
		map[string]string{"op": "cartera", "carpetas": `["", "Anexos"]`, "inicial": "1", "titulo": "Expediente"})
	if res.Code != http.StatusOK {
		t.Fatal(res.Code, res.Body)
	}
	d, err := domain.LeerPDF(res.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	p := d.PortfolioDelDocumento()
	if p == nil || p.Inicial != "informe.pdf" || !slices.Equal(p.Carpetas, []string{"", "Anexos"}) {
		t.Fatalf("%+v", p)
	}
	adjuntos := d.AdjuntosDelDocumento()
	lista := make([]string, 0, len(adjuntos))
	for _, a := range adjuntos {
		lista = append(lista, a.Carpeta+"/"+a.Nombre)
	}
	if !slices.Equal(lista, []string{"Anexos/foto.png", "/informe.pdf"}) {
		t.Errorf("%q", lista)
	}
	if got, _ := d.ExtraerAdjunto("informe.pdf", 0); !bytes.Equal(got, informe) {
		t.Error("el PDF no entró tal cual")
	}

	// Un texto suelto tampoco es un PDF: se escribe en uno nuevo, y se dice si algo no se ha podido.
	for texto, perdidas := range map[string]string{"una línea\ny otra": "", "con esto 🎉": "true"} {
		res = peticion([][2]string{{"texto.txt", texto}}, map[string]string{"op": "texto-a-pdf"})
		d, err := domain.LeerPDF(res.Body.Bytes())
		if err != nil || d.NumPaginas() != 1 || res.Header().Get("X-Sytue-Letras-Perdidas") != perdidas {
			t.Errorf("%q: %d %v %v", texto, res.Code, err, res.Header())
		}
	}
	for texto, codigo := range map[string]int{"": http.StatusUnprocessableEntity, "مرحبا": http.StatusBadRequest} {
		if res = peticion([][2]string{{"texto.txt", texto}}, map[string]string{"op": "texto-a-pdf"}); res.Code != codigo {
			t.Errorf("%q: %d %s", texto, res.Code, res.Body)
		}
	}

	// El resumen de comentarios es otro documento: no dice nada del PDF/A del que se resume.
	var foto bytes.Buffer
	if err := png.Encode(&foto, image.NewGray(image.Rect(0, 0, 99, 99))); err != nil {
		t.Fatal(err)
	}
	conNotas, err := domain.ImagenesAPDF([]domain.ImagenAPagina{{Datos: foto.Bytes(), Nombre: "foto.png"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, paso := range []func(*domain.PDFDoc) ([]byte, error){
		func(d *domain.PDFDoc) ([]byte, error) {
			return domain.AnadirAnotacionesPDF(d, []domain.Anotacion{{Tipo: domain.AnotNota, Rect: [4]float64{9, 9, 30, 30}, Texto: "ojo"}})
		},
		func(d *domain.PDFDoc) ([]byte, error) {
			return domain.PrepararArchivoPDF(d, domain.OpcionesArchivo{Idioma: "es"})
		},
	} {
		d, err := domain.LeerPDF(conNotas)
		if err != nil {
			t.Fatal(err)
		}
		if conNotas, err = paso(d); err != nil {
			t.Fatal(err)
		}
	}
	if d, err := domain.LeerPDF(conNotas); err != nil || d.DeclaraPDFA() == "" {
		t.Fatal("la prueba necesita un PDF/A", err)
	}
	res = peticion([][2]string{{"a.pdf", string(conNotas)}}, map[string]string{"op": "resumir-comentarios", "rotulos": `{"titulo":"Mis notas"}`, "conpaginas": "1"})
	if res.Code != http.StatusOK || res.Header().Get("X-Sytue-PDFA") != "" || !strings.Contains(res.Header().Get("Content-Disposition"), "comentarios.pdf") {
		t.Fatal(res.Code, res.Header())
	}

	// En grises es otra copia: si la original está firmada se pregunta, y lo que no se ha
	// sabido convertir va en una cabecera.
	const conTres = "1 0 0 rg 0 0 9 9 re f"
	tres := "%PDF-1.7\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n2 0 obj << /Type /Pages /Kids [3 0 R 3 0 R 5 0 R] /Count 3 >> endobj\n" +
		"3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 90 90] /Contents 4 0 R /Annots [<< /Type /Annot /Subtype /3D /Rect [0 0 9 9] >>] >> endobj\n" +
		"4 0 obj << /Length " + strconv.Itoa(len(conTres)) + " >> stream\n" + conTres + "\nendstream endobj\n" +
		"5 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 90 90] /Contents 4 0 R >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF"
	res = peticion([][2]string{{"a.pdf", tres}}, map[string]string{"op": "grises"})
	if res.Code != http.StatusOK || res.Header().Get("X-Sytue-Con-Color") != "1-2" || !strings.Contains(res.Header().Get("Content-Disposition"), "grises.pdf") {
		t.Fatal(res.Code, res.Header(), res.Body)
	}
	firmado, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if res = peticion([][2]string{{"a.pdf", string(firmado)}}, map[string]string{"op": "grises"}); res.Code != http.StatusConflict {
		t.Fatal("un firmado, sin preguntar:", res.Code)
	}
	if res = peticion([][2]string{{"a.pdf", string(firmado)}}, map[string]string{"op": "grises", "invalidar_firmas": "1"}); res.Code != http.StatusOK || res.Header().Get("X-Sytue-Con-Color") != "" {
		t.Fatal(res.Code, res.Header())
	}

	// Un escaneo de un bit con una mota: se dice qué páginas lo son y qué se les ha hecho, y
	// si no hay nada que mejorar no se da una copia igual.
	pix := bytes.Repeat([]byte{0xff}, 25*200)
	pix[25*100+12] = 0xef
	escaneo := "%PDF-1.7\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n2 0 obj << /Type /Pages /Kids [3 0 R 6 0 R 3 0 R] /Count 3 >> endobj\n" +
		"3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 90 90] /Contents 4 0 R /Resources << /XObject << /I 5 0 R >> >> >> endobj\n" +
		"4 0 obj << /Length 25 >> stream\nq 90 0 0 90 0 0 cm /I Do Q\nendstream endobj\n" +
		"5 0 obj << /Type /XObject /Subtype /Image /Width 200 /Height 200 /ColorSpace /DeviceGray /BitsPerComponent 1 /Length 5000 >> stream\n" + string(pix) +
		"\nendstream endobj\n6 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 90 90] >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF"
	res = peticion([][2]string{{"a.pdf", escaneo}}, map[string]string{"op": "escaneos", "enderezar": "1", "motas": "1", "papel": "2"})
	if res.Code != http.StatusOK || res.Header().Get("X-Sytue-Escaneadas") != "1,3" || res.Header().Get("X-Sytue-Limpias") != "1,3" ||
		res.Header().Get("X-Sytue-Enderezadas") != "" || !strings.Contains(res.Header().Get("Content-Disposition"), "escaneo.pdf") {
		t.Fatal(res.Code, res.Header(), res.Body)
	}
	for _, c := range []struct {
		campos map[string]string
		estado int
		codigo string
	}{
		{map[string]string{"motas": "1", "paginas": "2"}, http.StatusUnprocessableEntity, "pdf_scans_none"},
		{map[string]string{"enderezar": "1"}, http.StatusUnprocessableEntity, "pdf_scans_fine"},
		{map[string]string{}, http.StatusBadRequest, "Choose what"},
		{map[string]string{"papel": "4"}, http.StatusBadRequest, "from 0 to 3"},
		{map[string]string{"motas": "-1"}, http.StatusBadRequest, "from 0 to 3"},
		{map[string]string{"motas": "1", "paginas": "9"}, http.StatusBadRequest, ""},
	} {
		c.campos["op"] = "escaneos"
		if res = peticion([][2]string{{"a.pdf", escaneo}}, c.campos); res.Code != c.estado || !strings.Contains(res.Body.String(), c.codigo) {
			t.Errorf("%v: %d %s", c.campos, res.Code, res.Body)
		}
	}

	// A otro papel también es una copia: el documento mide 90 x 90.
	for _, c := range []struct {
		doc    string
		campos map[string]string
		estado int
		dice   string
	}{
		{escaneo, map[string]string{"papel": "180,180"}, http.StatusOK, "/MediaBox [0 0 180 180]"},
		{escaneo, map[string]string{"papel": "90,90", "contenido": "igual"}, http.StatusUnprocessableEntity, "pdf_size_same"},
		{escaneo, map[string]string{"papel": "90"}, http.StatusBadRequest, ""},
		{string(firmado), map[string]string{"papel": "180,180"}, http.StatusConflict, ""},
	} {
		c.campos["op"] = "tamano"
		if res = peticion([][2]string{{"a.pdf", c.doc}}, c.campos); res.Code != c.estado || !strings.Contains(res.Body.String(), c.dice) {
			t.Errorf("%v: %d %.300s", c.campos, res.Code, res.Body)
		}
		if res.Code == http.StatusOK && !strings.Contains(res.Header().Get("Content-Disposition"), "tamano.pdf") {
			t.Error(res.Header())
		}
	}

	for _, c := range []struct {
		ficheros [][2]string
		campos   map[string]string
	}{
		{nil, map[string]string{"op": "cartera"}},
		{nil, map[string]string{"op": "texto-a-pdf"}},
		{[][2]string{{"a.txt", "a"}}, map[string]string{"op": "cartera", "carpetas": `["", "de más"]`}},
		{[][2]string{{"a.txt", "a"}}, map[string]string{"op": "cartera", "inicial": "2"}},
	} {
		if res := peticion(c.ficheros, c.campos); res.Code != http.StatusBadRequest {
			t.Errorf("%v: %d %s", c.campos, res.Code, res.Body)
		}
	}
}

func TestPDFToolsHTTPTemplatesAndTextPages(t *testing.T) {
	sinFichero := func(campos map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		var cuerpo bytes.Buffer
		form := multipart.NewWriter(&cuerpo)
		for k, v := range campos {
			if err := form.WriteField(k, v); err != nil {
				t.Fatal(err)
			}
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodPost, "/api/v1/pdf/tools", &cuerpo)
		r.Header.Set("Content-Type", form.FormDataContentType())
		r = r.WithContext(authn.Into(r.Context(), authn.Claims{Subject: "owner", Tenant: "acme"}))
		res := httptest.NewRecorder()
		(&Handler{}).pdfHerramientas(res, r)
		return res
	}

	// Todas las 8 plantillas funcionan sin PDF de entrada.
	for _, id := range domain.PlantillasPDF() {
		res := sinFichero(map[string]string{
			"op":        "plantilla",
			"plantilla": id,
			"paginas":   "2",
			"titulo":    "Cabecera " + id,
		})
		if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "application/pdf" {
			t.Fatalf("plantilla %q: %d %s", id, res.Code, res.Body)
		}
		d, err := domain.LeerPDF(res.Body.Bytes())
		if err != nil || d.NumPaginas() != 2 {
			t.Fatalf("plantilla %q ilegible: %v (%d)", id, err, d.NumPaginas())
		}
	}

	// JSON completo en el campo `plantilla` y extracción posterior con `op=texto-paginas`.
	res := sinFichero(map[string]string{
		"op":        "plantilla",
		"plantilla": `{"plantilla":"factura","tamano":"carta","horizontal":true,"paginas":2,"titulo":"Factura HTTP","etiquetas":{"total":"Importe Final"}}`,
	})
	if res.Code != http.StatusOK {
		t.Fatalf("plantilla JSON: %d %s", res.Code, res.Body)
	}
	txtRes := httptest.NewRecorder()
	(&Handler{}).pdfHerramientas(txtRes, formOperationRequest(t, res.Body.Bytes(), map[string]string{"op": "texto-paginas"}, nil))
	if txtRes.Code != http.StatusOK || txtRes.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("texto-paginas: %d %s", txtRes.Code, txtRes.Body)
	}
	var paginas struct {
		Paginas []string `json:"paginas"`
	}
	if err := json.Unmarshal(txtRes.Body.Bytes(), &paginas); err != nil || len(paginas.Paginas) != 2 ||
		!strings.Contains(paginas.Paginas[0], "Factura HTTP") || !strings.Contains(paginas.Paginas[0], "Importe Final") {
		t.Fatalf("paginas = %+v (%v)", paginas, err)
	}

	// Plantilla desconocida devuelve 400.
	if bad := sinFichero(map[string]string{"op": "plantilla", "plantilla": "inventada"}); bad.Code != http.StatusBadRequest {
		t.Errorf("plantilla inventada: %d %s", bad.Code, bad.Body)
	}
}
