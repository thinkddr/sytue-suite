// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func sinTesseract() (string, bool) { return "", false }

func TestPalabrasDeTSV(t *testing.T) {
	tsv := "level\tpage_num\tblock_num\tpar_num\tline_num\tword_num\tleft\ttop\twidth\theight\tconf\ttext\n" +
		"1\t1\t0\t0\t0\t0\t0\t0\t800\t600\t-1\t\n" +
		"5\t1\t1\t1\t1\t1\t36\t92\t120\t30\t96.5\tContrato\n" +
		"5\t1\t1\t1\t1\t2\t170\t92\t60\t30\t91\tde\n" +
		"5\t1\t1\t1\t1\t3\t240\t92\t0\t30\t-1\t \n"
	got := palabrasDeTSV([]byte(tsv))
	if len(got) != 2 || got[0] != (PDFPalabra{Texto: "Contrato", X: 36, Y: 92, Ancho: 120, Alto: 30, Confianza: 96.5}) || got[1].Texto != "de" {
		t.Fatalf("%+v", got)
	}
}

// sistemaFalso es el OCR del sistema de mentira (el de Windows, en las pruebas).
type sistemaFalso struct {
	esta     bool
	idiomas  []string
	palabras []PDFPalabra
	err      error
	pedidos  []string
}

func (s *sistemaFalso) Disponible() bool           { return s.esta }
func (s *sistemaFalso) Idiomas() ([]string, error) { return s.idiomas, s.err }
func (s *sistemaFalso) Reconocer(_ context.Context, _ []byte, idiomas string) ([]PDFPalabra, error) {
	s.pedidos = append(s.pedidos, idiomas)
	return s.palabras, s.err
}

// respaldoFalso es lo que pone Sytue Office detrás (su IA): sin nada que ofrecer contesta
// ErrOCRNoDisponible, como el de verdad sin modelo.
type respaldoFalso struct {
	hay     bool
	usado   int
	palabra string
}

func (r *respaldoFalso) Idiomas(context.Context) ([]string, error) {
	if !r.hay {
		return nil, ErrOCRNoDisponible
	}
	return nil, nil
}

func (r *respaldoFalso) Reconocer(context.Context, []byte, string, string) ([]PDFPalabra, error) {
	if !r.hay {
		return nil, ErrOCRNoDisponible
	}
	r.usado++
	return []PDFPalabra{{Texto: r.palabra}}, nil
}

// Sin tesseract, el OCR del sistema va antes que el respaldo; si falla, el respaldo; sin
// respaldo que valga, el error del sistema; y sin ninguno, no se ofrece.
//
// VISTO EN ROJO (2026-12-06): con el respaldo probado antes que el sistema en Reconocer,
// falló con «[{Línea uno 0 0 0 0}] <nil> 1 []»; devolviendo siempre lo del respaldo, con
// «sin respaldo, el error del sistema: api: no hay reconocimiento de texto en este equipo».
func TestElOCRDelEquipoEligeElSistemaYDespuesElRespaldo(t *testing.T) {
	s := &sistemaFalso{esta: true, idiomas: []string{"spa", "eng"}, palabras: []PDFPalabra{{Texto: "Contrato"}}}
	ia := &respaldoFalso{hay: true, palabra: "Línea uno"}
	r := &PDFOCRDelEquipo{Buscar: sinTesseract, Sistema: s, Respaldo: ia}
	if idiomas, err := r.Idiomas(t.Context()); err != nil || !slices.Equal(idiomas, []string{"spa", "eng"}) {
		t.Fatal(idiomas, err)
	}
	got, err := r.Reconocer(t.Context(), []byte("png"), "image/png", "spa+eng")
	if err != nil || len(got) != 1 || got[0].Texto != "Contrato" || ia.usado != 0 || !slices.Equal(s.pedidos, []string{"spa+eng"}) {
		t.Fatal(got, err, ia.usado, s.pedidos)
	}
	if r.Donde() != "sistema" {
		t.Fatal(r.Donde())
	}

	roto := errors.New("RecognizeAsync: HRESULT 0x80004005")
	s.err = roto
	got, err = r.Reconocer(t.Context(), []byte("png"), "image/png", "")
	if err != nil || len(got) != 1 || got[0].Texto != "Línea uno" || ia.usado != 1 {
		t.Fatal("con el respaldo detrás:", got, err, ia.usado)
	}
	if idiomas, err := r.Idiomas(t.Context()); err != nil || len(idiomas) != 0 {
		t.Fatal("idiomas que fallan: los del respaldo", idiomas, err)
	}
	ia.hay = false
	if _, err := r.Reconocer(t.Context(), []byte("png"), "image/png", ""); !errors.Is(err, roto) {
		t.Fatal("sin respaldo, el error del sistema:", err)
	}
	sinRespaldo := &PDFOCRDelEquipo{Buscar: sinTesseract, Sistema: s}
	if _, err := sinRespaldo.Reconocer(t.Context(), []byte("png"), "image/png", ""); !errors.Is(err, roto) {
		t.Fatal("sin respaldo puesto, el error del sistema:", err)
	}

	s.esta = false
	if _, err := r.Idiomas(t.Context()); !errors.Is(err, ErrOCRNoDisponible) {
		t.Fatal("sin el OCR del sistema ni respaldo no se ofrece:", err)
	}
	if _, err := r.Reconocer(t.Context(), nil, "", ""); !errors.Is(err, ErrOCRNoDisponible) {
		t.Fatal(err)
	}
	if r.Donde() != "" {
		t.Fatal(r.Donde())
	}
}

// El de verdad, fuera de Windows, no está y no cambia nada.
func TestElOCRDeWindowsFueraDeWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows depende de los idiomas instalados")
	}
	r := &PDFOCRDelEquipo{Buscar: sinTesseract, Sistema: OCRDeWindows{}}
	if r.delSistema() != nil {
		t.Fatal("el OCR de Windows fuera de Windows")
	}
	if _, err := r.Idiomas(t.Context()); !errors.Is(err, ErrOCRNoDisponible) {
		t.Fatal(err)
	}
}

// tesseractDeMentira deja en el PATH un tesseract que dice sus idiomas, apunta sus
// argumentos y «reconoce» CONTRATO en la imagen que le llegue.
func tesseractDeMentira(t *testing.T) (argumentos string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el tesseract de mentira es un guion de sh")
	}
	dir := t.TempDir()
	argumentos = filepath.Join(dir, "argumentos")
	guion := "#!/bin/sh\n" +
		"if [ \"$1\" = --list-langs ]; then\n" +
		"  printf 'List of available languages in \"/usr/share/tessdata/\" (2):\\neng\\nspa\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"echo \"$@\" > " + argumentos + "\n" +
		"cat > /dev/null\n" +
		"printf 'level\\tpage_num\\tblock_num\\tpar_num\\tline_num\\tword_num\\tleft\\ttop\\twidth\\theight\\tconf\\ttext\\n'\n" +
		"printf '5\\t1\\t1\\t1\\t1\\t1\\t20\\t20\\t200\\t40\\t95\\tCONTRATO\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, "tesseract"), []byte(guion), 0o755); err != nil { //nolint:gosec // G306: un ejecutable de prueba en su carpeta temporal
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return argumentos
}

// Con el Drive en la bóveda, el escaneo se reconoce en el equipo: el motor ofrece la
// herramienta con los idiomas de tesseract y escribe la capa sin que salga una sola
// petición. Sin tesseract ni el OCR del sistema no se ofrece, y no hay respaldo que mande
// la imagen a ninguna parte.
//
// VISTO EN ROJO (2026-12-06): sin el Reconocedor en PDFLocalDeLaBoveda falló con «la
// bóveda sin el OCR del equipo, o con respaldo: <nil>»; con un respaldo puesto, con lo
// mismo y «&{Buscar:… Sistema:{} Respaldo:…}»; y con el OCR del equipo sin buscar
// tesseract, con «estado en la bóveda {"disponible":false,"paginas_sin_texto":[0],"total":1}».
func TestLaBovedaReconoceElEscaneoEnElEquipo(t *testing.T) {
	argumentos := tesseractDeMentira(t)
	pdf, err := NewPDF("https://docs.invalid", "https://drive.invalid", nil, sinRed(t)).WithPrivateDrive(&privatePDFDataFixture{})
	if err != nil {
		t.Fatal(err)
	}
	conf := PDFLocalDeLaBoveda("https://docs.invalid", nil)
	if r, ok := conf.Reconocedor.(*PDFOCRDelEquipo); !ok || r.Respaldo != nil {
		t.Fatalf("la bóveda sin el OCR del equipo, o con respaldo: %+v", conf.Reconocedor)
	}
	pdf.ConLocal(conf)

	var foto bytes.Buffer
	hoja := image.NewRGBA(image.Rect(0, 0, 400, 300))
	draw.Draw(hoja, image.Rect(20, 20, 220, 60), image.Black, image.Point{}, draw.Src) // en blanco no hay nada que reconocer
	if err := png.Encode(&foto, hoja); err != nil {
		t.Fatal(err)
	}
	escaneo, err := pdf.Motor(t.Context(), "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, PDFFichero{Nombre: "hoja.png", Datos: foto.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	doc := PDFFichero{Nombre: "escaneo.pdf", Datos: escaneo.Datos}
	r, err := pdf.Motor(t.Context(), "/pdf/ocr", map[string]string{"op": "estado"}, nil, doc)
	if err != nil || !strings.Contains(string(r.Datos), `"disponible":true`) || !strings.Contains(string(r.Datos), `"idiomas":["eng","spa"]`) {
		t.Fatal("estado en la bóveda", string(r.Datos), err)
	}
	r, err = pdf.Motor(t.Context(), "/pdf/ocr", map[string]string{"op": "reconocer", "idiomas": "spa"}, nil, doc)
	if err != nil || r.Cabecera.Get("X-Sytue-Ocr-Paginas") != "1" {
		t.Fatal("reconocer en la bóveda", err)
	}
	if a, _ := os.ReadFile(argumentos); strings.TrimSpace(string(a)) != "stdin stdout -l spa tsv" { //nolint:gosec // G304: la ruta es de la carpeta temporal de la prueba
		t.Fatalf("argumentos de tesseract: %q", a)
	}
	leido, err := localpdf.LeerPDF(r.Datos)
	if err != nil {
		t.Fatal(err)
	}
	if texto, err := leido.TextoPlano(0); err != nil || !strings.Contains(texto, "CONTRATO") {
		t.Fatalf("la capa no tiene lo reconocido: %q %v", texto, err)
	}

	if runtime.GOOS != "windows" {
		t.Setenv("PATH", t.TempDir())
		r, err = pdf.Motor(t.Context(), "/pdf/ocr", map[string]string{"op": "estado"}, nil, doc)
		if err != nil || !strings.Contains(string(r.Datos), `"disponible":false`) {
			t.Fatal("sin tesseract ni el OCR del sistema se ofrecía", string(r.Datos), err)
		}
	}
}
