// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/archivos"
	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

func sinTesseract() (string, bool) { return "", false }

// conModeloDetras es el reconocedor de la app sin tesseract, con el OCR del sistema que
// se dé y la IA que devuelva asistir.
func conModeloDetras(sistema api.PDFOCRDelSistema, ia func(context.Context, api.PeticionIA) (string, error)) *api.PDFOCRDelEquipo {
	r := nuevoReconocedor(func() func(context.Context, api.PeticionIA) (string, error) { return ia })
	r.Buscar = sinTesseract
	r.Sistema = sistema
	return r
}

func TestSinOCRNiIANoSeOfreceReconocer(t *testing.T) {
	r := conModeloDetras(nil, nil)
	if _, err := r.Idiomas(t.Context()); !errors.Is(err, api.ErrOCRNoDisponible) {
		t.Fatal(err)
	}
	if _, err := r.Reconocer(t.Context(), nil, "", ""); !errors.Is(err, api.ErrOCRNoDisponible) {
		t.Fatal(err)
	}
}

func pngDe(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestElModeloTranscribeYLasLineasVanEnSuFranja(t *testing.T) {
	var pedida api.PeticionIA
	ia := func(_ context.Context, q api.PeticionIA) (string, error) {
		pedida = q
		return "Primera línea\n\n  Segunda  \n", nil
	}
	r := conModeloDetras(nil, ia)
	if idiomas, err := r.Idiomas(t.Context()); err != nil || len(idiomas) != 0 {
		t.Fatal("con el modelo se ofrece, sin idiomas que elegir", idiomas, err)
	}
	got, err := r.Reconocer(t.Context(), pngDe(t, 1000, 2000), "image/png", "spa")
	if err != nil || len(got) != 2 || pedida.ImagenTipo != "image/png" || len(pedida.Imagen) == 0 || pedida.Accion != "transcribir" {
		t.Fatal(got, err)
	}
	if got[0].Texto != "Primera línea" || got[1].Texto != "Segunda" || got[0].Y >= got[1].Y || got[0].X != 50 || got[0].Ancho != 900 {
		t.Fatalf("franjas: %+v", got)
	}
	if !strings.Contains(notaOCR(r, "es"), "se le envía la imagen") {
		t.Fatal("la nota dice que la imagen sale hacia el modelo")
	}
}

// sistemaListo es un OCR del sistema que está y reconoce una palabra.
type sistemaListo struct{}

func (sistemaListo) Disponible() bool           { return true }
func (sistemaListo) Idiomas() ([]string, error) { return []string{"spa"}, nil }
func (sistemaListo) Reconocer(context.Context, []byte, string) ([]api.PDFPalabra, error) {
	return []api.PDFPalabra{{Texto: "Contrato"}}, nil
}

// Con el OCR del sistema, el modelo no se toca y la nota dice que nada sale del equipo, en
// el idioma de la app (las notas del equipo son las de la bóveda, en `apps/certipdf`).
//
// VISTO EN ROJO (2026-12-06): con notaOCR sin mirar Donde, falló con la nota del modelo
// («El texto se añade como capa invisible. Lo transcribe el modelo de IA…»).
func TestConElOCRDelSistemaElModeloNoSeUsa(t *testing.T) {
	usado := false
	r := conModeloDetras(sistemaListo{}, func(context.Context, api.PeticionIA) (string, error) { usado = true; return "x", nil })
	if got, err := r.Reconocer(t.Context(), pngDe(t, 10, 10), "image/png", "spa"); err != nil || len(got) != 1 || usado {
		t.Fatal(got, err, usado)
	}
	if nota := notaOCR(r, "es"); !strings.Contains(nota, "OCR de Windows") || !strings.Contains(nota, "no sale") {
		t.Fatal(nota)
	}
	if nota := notaOCR(r, "en"); !strings.Contains(nota, "Windows OCR") {
		t.Fatal(nota)
	}
}

// TestTesseractReconoceUnEscaneoYQuedaLaCapa es de punta a punta: un escaneo de verdad
// (una página con texto dibujada a PNG y vuelta a PDF), reconocido por el tesseract del
// equipo a través del motor local, con la capa de texto escrita encima.
func TestTesseractReconoceUnEscaneoYQuedaLaCapa(t *testing.T) {
	ruta, ok := api.BuscarTesseract()
	if !ok {
		t.Skip("tesseract no está instalado")
	}
	// El de Homebrew trae solo el inglés.
	if idiomas, err := exec.CommandContext(t.Context(), ruta, "--list-langs").Output(); err != nil || !strings.Contains(string(idiomas), "spa") {
		t.Skip("tesseract no tiene el español")
	}
	disco, err := archivos.Abrir(filepath.Join(t.TempDir(), "Drive"), archivos.Opciones{Instalacion: "prueba"})
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := api.NewPDF("https://sin-servidor.invalid", "https://sin-servidor.invalid", nil, nil).WithPrivateDrive(disco)
	if err != nil {
		t.Fatal(err)
	}
	r := nuevoReconocedor(func() func(context.Context, api.PeticionIA) (string, error) { return nil })
	pdf.ConLocal(api.PDFLocal{Reconocedor: r})

	w := pdfsimple.Nuevo()
	w.Texto("CONTRATO DE ARRENDAMIENTO", "F1", 24)
	paginas, err := pdf.Dibujar(t.Context(), api.PDFFichero{Nombre: "t.pdf", Datos: w.Bytes()}, "1", 3, "")
	if err != nil || paginas[1] == nil {
		t.Fatal("no se dibujó la página", err)
	}
	var hoja bytes.Buffer
	if err := png.Encode(&hoja, paginas[1]); err != nil {
		t.Fatal(err)
	}
	escaneo, err := pdf.Motor(t.Context(), "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, api.PDFFichero{Nombre: "hoja.png", Datos: hoja.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	doc := api.PDFFichero{Nombre: "escaneo.pdf", Datos: escaneo.Datos}
	estado, err := pdf.Motor(t.Context(), "/pdf/ocr", map[string]string{"op": "estado"}, nil, doc)
	if err != nil || !strings.Contains(string(estado.Datos), `"disponible":true`) || !strings.Contains(string(estado.Datos), `"spa"`) {
		t.Fatal("estado", string(estado.Datos), err)
	}
	res, err := pdf.Motor(t.Context(), "/pdf/ocr", map[string]string{"op": "reconocer", "idiomas": "spa"}, nil, doc)
	if err != nil || res.Cabecera.Get("X-Sytue-Ocr-Paginas") != "1" {
		t.Fatal("reconocer", err)
	}
	leido, err := localpdf.LeerPDF(res.Datos)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := leido.TextoPlano(0)
	if err != nil || !strings.Contains(strings.ToUpper(texto), "ARRENDAMIENTO") {
		t.Fatalf("la capa no tiene el texto reconocido: %q %v", texto, err)
	}
}
