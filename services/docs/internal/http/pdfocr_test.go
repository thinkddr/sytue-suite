// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
	"git.sytue.eu/sytue/one/services/docs/internal/ocr"
)

// `disponible` decide si Sytue PDF ENSEÑA la herramienta de reconocer texto, y
// se responde preguntándole al servicio, no mirando si hay una URL puesta.
//
// El caso que lo motiva es el perfil piloto: allí Sytue OCR no se despliega
// —`ocr.enabled: false`, 2×512 MiB que ese hardware no tiene— pero el chart de
// docs pasa `SYTUE_DOCS_OCR_URL` igualmente, así que el cliente existe y apunta
// a un Service que no. Antes eso se traducía en un botón que solo fallaba al
// pulsarlo; ahora la herramienta se apaga sola y el resto del estudio sigue.

func TestOcrVivo_SinClienteNoHayHerramienta(t *testing.T) {
	t.Parallel()
	if vivo, idiomas := ocrVivo(context.Background(), nil, ""); vivo || idiomas != nil {
		t.Errorf("= (%v, %v), quiero (false, nil) sin cliente", vivo, idiomas)
	}
}

func TestOcrVivo_ServicioQueRespondeTraeSusIdiomas(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/languages" {
			t.Errorf("ruta consultada = %q", r.URL.Path)
		}
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"idiomas":["spa","eng"]}`))
	}))
	defer srv.Close()

	vivo, idiomas := ocrVivo(context.Background(), ocr.Nuevo(srv.URL, time.Second), "")
	if !vivo || len(idiomas) != 2 {
		t.Fatalf("= (%v, %v), quiero (true, [spa eng])", vivo, idiomas)
	}
}

// El caso del piloto: hay cliente porque hay URL, pero al otro lado no hay nadie.
//
// El puerto se queda tomado mientras dura la prueba, por alguien que cuelga cada
// conexión sin contestar. Antes se abría un servidor y se cerraba para usar su
// puerto vacío, y otra prueba en paralelo podía heredarlo y contestar por él: VISTO
// EN ROJO así en `ci-integration` (run 47548636286), «un servicio que no responde
// no puede contar como disponible», sin que nada hubiera cambiado. Con el puerto
// tomado, sigue en rojo si el sondeo no mira el error.
func TestOcrVivo_ServicioAusenteApagaLaHerramienta(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	if vivo, _ := ocrVivo(context.Background(), ocr.Nuevo("http://"+ln.Addr().String(), time.Second), ""); vivo {
		t.Error("un servicio que no responde no puede contar como disponible")
	}
}

// Un OCR que contesta mal tampoco vale: enseñar el botón para que falle al
// pulsarlo es peor que no enseñarlo.
func TestOcrVivo_ErrorDelServicioApagaLaHerramienta(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	if vivo, _ := ocrVivo(context.Background(), ocr.Nuevo(srv.URL, time.Second), ""); vivo {
		t.Error("un 500 del servicio no puede contar como disponible")
	}
}

// Y un OCR COLGADO no puede dejar el panel esperando: el sondeo tiene su propio
// tope, más corto que el de la petición entera.
func TestOcrVivo_ServicioColgadoNoBloqueaElPanel(t *testing.T) {
	t.Parallel()
	libre := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-libre:
		case <-r.Context().Done():
		}
	}))
	defer close(libre)
	defer srv.Close()

	// El cliente se construye con un tope mayor que el del sondeo, para que lo
	// que corte sea el sondeo y no el cliente.
	inicio := time.Now()
	vivo, _ := ocrVivo(context.Background(), ocr.Nuevo(srv.URL, time.Minute), "")
	if vivo {
		t.Error("un servicio colgado no puede contar como disponible")
	}
	if tardanza := time.Since(inicio); tardanza > sondeoOCR+2*time.Second {
		t.Errorf("el sondeo tardó %s; su tope es %s", tardanza, sondeoOCR)
	}
}

// Apagar el botón cubre el caso normal, pero NO cubre a quien pide reconocer de
// todas formas: la pestaña que llevaba abierta desde antes, la app de
// escritorio, un reintento. Ahí el fallo de red tiene que salir por la MISMA
// puerta que apagó el botón —503 `ocr_not_configured`— y no como un 502 con la
// dirección interna del clúster dentro del mensaje, que es lo que el BFF reenvía
// tal cual al navegador.

func TestErrorDeOCR_ServicioAusenteEsNoDisponible(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close() // «configurado pero no desplegado», igual que en el piloto

	_, err := ocr.Nuevo(url, time.Second).Reconocer(context.Background(), []byte("x"), "", "")
	if err == nil {
		t.Fatal("un servicio cerrado tiene que fallar")
	}
	var api *httpx.Error
	if !errors.As(errorDeOCR(err), &api) {
		t.Fatalf("errorDeOCR(%v) no devolvió un *httpx.Error", err)
	}
	if api.Status != http.StatusServiceUnavailable || api.Code != "ocr_not_configured" {
		t.Errorf("= %d/%s, quiero 503/ocr_not_configured", api.Status, api.Code)
	}
	if strings.Contains(api.Message, url) {
		t.Errorf("el mensaje que ve el usuario lleva la URL interna: %q", api.Message)
	}
}

func TestErrorDeOCR_NoFiltraElFalloCrudo(t *testing.T) {
	t.Parallel()
	// Lo que responda el otro servicio es para el REGISTRO, no para la pantalla de
	// quien está firmando un contrato.
	crudo := "http://sytue-ocr.interno.svc:8080 se ha roto"
	var api *httpx.Error
	if !errors.As(errorDeOCR(errors.New(crudo)), &api) {
		t.Fatal("errorDeOCR no devolvió un *httpx.Error")
	}
	if api.Status != http.StatusBadGateway || api.Code != "ocr_failed" {
		t.Errorf("= %d/%s, quiero 502/ocr_failed", api.Status, api.Code)
	}
	if strings.Contains(api.Message, crudo) {
		t.Errorf("el mensaje al cliente repite el fallo crudo: %q", api.Message)
	}
	// Y sigue estando para quien lea los registros: `httpx.Fail` registra
	// `apiErr.Error()`, que arrastra la causa envuelta.
	if !strings.Contains(api.Error(), crudo) {
		t.Errorf("la causa se perdió por el camino: %q", api.Error())
	}
}

// Una capa de texto se escribe con el documento entero: uno firmado se pregunta antes.
func TestLaCapaDeTextoPreguntaSiEstaFirmado(t *testing.T) {
	t.Parallel()
	firmado, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "apps", "nucleo", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	campos := map[string]string{"op": "capa", "textos": `{"0":[{"texto":"x","rect":[10,10,100,30]}]}`}
	for _, quiere := range []int{http.StatusConflict, http.StatusOK} {
		res := httptest.NewRecorder()
		(&Handler{}).pdfOCR(res, formOperationRequest(t, firmado, campos, nil))
		if res.Code != quiere {
			t.Fatalf("%v: %d %s", campos, res.Code, res.Body)
		}
		campos["invalidar_firmas"] = "1"
	}
}

// Lo que el reconocedor no ve claro se queda apuntado en el documento, se repasa y se
// corrige palabra a palabra.
func TestLoDudosoDelOCRSeRepasa(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"palabras":[{"texto":"Zaragqza","x":10,"y":10,"ancho":80,"alto":14,"confianza":41.2},
			{"texto":"marzo","x":100,"y":10,"ancho":50,"alto":14,"confianza":96}]}`))
	}))
	defer srv.Close()
	hoja := image.NewGray(image.Rect(0, 0, 200, 100))
	draw.Draw(hoja, image.Rect(10, 10, 90, 24), image.White, image.Point{}, draw.Src)
	var foto bytes.Buffer
	if err := png.Encode(&foto, hoja); err != nil {
		t.Fatal(err)
	}
	escaneo, err := domain.ImagenesAPDF([]domain.ImagenAPagina{{Datos: foto.Bytes(), Nombre: "s.png"}})
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{ocr: ocr.Nuevo(srv.URL, time.Second)}
	pedir := func(raw []byte, campos map[string]string, quiere int) *httptest.ResponseRecorder {
		t.Helper()
		res := httptest.NewRecorder()
		h.pdfOCR(res, formOperationRequest(t, raw, campos, nil))
		if res.Code != quiere {
			t.Fatalf("%v: %d %s", campos, res.Code, res.Body)
		}
		return res
	}
	leido := pedir(escaneo, map[string]string{"op": "reconocer"}, http.StatusOK).Body.Bytes()
	if r := pedir(leido, map[string]string{"op": "repasar"}, http.StatusOK).Body.String(); !strings.Contains(r, `"n":0,"texto":"Zaragqza","confianza":41`) || strings.Contains(r, "marzo") {
		t.Errorf("se repasa %s", r)
	}
	bien := pedir(leido, map[string]string{"op": "corregir", "cambios": `[{"pagina":0,"n":0,"era":"Zaragqza","texto":"Zaragoza"}]`}, http.StatusOK)
	if bien.Header().Get("Content-Type") != "application/pdf" {
		t.Error("corregir no da un PDF")
	}
	if r := pedir(bien.Body.Bytes(), map[string]string{"op": "repasar", "paginas": "1", "todas": "1"}, http.StatusOK).Body.String(); !strings.Contains(r, `"texto":"Zaragoza"`) || strings.Contains(r, "confianza") {
		t.Errorf("tras corregir, %s", r)
	}
	if r := pedir(pedir(leido, map[string]string{"op": "corregir", "buenas": "1"}, http.StatusOK).Body.Bytes(), map[string]string{"op": "repasar"}, http.StatusOK).Body.String(); !strings.Contains(r, `"paginas":[]`) {
		t.Errorf("tras darla por buena, %s", r)
	}
	if r := pedir(bien.Body.Bytes(), map[string]string{"op": "corregir", "cambios": `[{"pagina":0,"n":0,"era":"Zaragqza","texto":"x"}]`}, http.StatusConflict).Body.String(); !strings.Contains(r, "pdf_ocr_changed") {
		t.Errorf("lo que ya no dice eso: %s", r)
	}
}
