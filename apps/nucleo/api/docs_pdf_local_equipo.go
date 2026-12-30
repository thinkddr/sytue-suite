// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/ocrwindows"
)

// # El OCR que no sale del equipo
//
// [PDFOCRDelEquipo] es el reconocedor de `/pdf/ocr` en el dispositivo que no manda la
// imagen a nadie:
//
//   - si el equipo tiene `tesseract` instalado, ese: da la caja de cada palabra, así que la
//     capa de texto cae encima de lo escrito;
//   - si no, el OCR del propio sistema (hoy `Windows.Media.Ocr`, con los idiomas que ya
//     trae: `nucleo/sistema/ocrwindows`), que también da las cajas;
//   - si no hay ninguno, o el del sistema falla, el [PDFOCRDelEquipo.Respaldo] si la app
//     puso uno; sin él, [ErrOCRNoDisponible] y «reconocer texto» no se ofrece.
//
// Lo usan las dos CertiPDF que no tienen el servicio de OCR a mano. Sytue Office, con el
// modelo de IA de la persona como respaldo (`local/apps/certipdf/ocr.go`). Y la conectada
// con el Drive en la bóveda (`cmd/certipdf/private.go`), SIN respaldo: el servicio de OCR
// no puede leer un documento cifrado y la IA se oculta en la bóveda, así que en ella el
// escaneo no sale del equipo o no se reconoce.
//
// Estaba dentro de Sytue Office; salió de ahí para que la bóveda no tuviera su copia.

// PDFOCRDelSistema es el OCR que trae el sistema operativo; las pruebas ponen otro.
type PDFOCRDelSistema interface {
	Disponible() bool
	Idiomas() ([]string, error)
	Reconocer(ctx context.Context, imagen []byte, idiomas string) ([]PDFPalabra, error)
}

// PDFOCRDelEquipo elige en cada llamada: tesseract puede instalarse con la app abierta y
// el respaldo (la IA de Sytue Office) cambiar en Ajustes.
type PDFOCRDelEquipo struct {
	// Buscar encuentra tesseract; nil, ninguno.
	Buscar func() (string, bool)
	// Sistema es el OCR del sistema; nil, ninguno.
	Sistema PDFOCRDelSistema
	// Respaldo se usa sin tesseract cuando el del sistema no está o falla; nil, ninguno.
	// Un respaldo sin nada que ofrecer contesta [ErrOCRNoDisponible].
	Respaldo PDFReconocedor
}

// NuevoOCRDelEquipo es tesseract del PATH y el OCR de Windows, sin respaldo.
func NuevoOCRDelEquipo() *PDFOCRDelEquipo {
	return &PDFOCRDelEquipo{Buscar: BuscarTesseract, Sistema: OCRDeWindows{}}
}

// BuscarTesseract es el tesseract del PATH.
func BuscarTesseract() (string, bool) {
	r, err := exec.LookPath("tesseract")
	return r, err == nil
}

// OCRDeWindows es `nucleo/sistema/ocrwindows` con las palabras de la API. Fuera de
// Windows no está disponible y no se usa.
type OCRDeWindows struct{}

func (OCRDeWindows) Disponible() bool           { return ocrwindows.Disponible() }
func (OCRDeWindows) Idiomas() ([]string, error) { return ocrwindows.Idiomas() }
func (OCRDeWindows) Reconocer(ctx context.Context, imagen []byte, idiomas string) ([]PDFPalabra, error) {
	ps, err := ocrwindows.Reconocer(ctx, imagen, idiomas)
	if err != nil {
		return nil, err
	}
	out := make([]PDFPalabra, len(ps))
	for i, p := range ps {
		out[i] = PDFPalabra{Texto: p.Texto, X: p.X, Y: p.Y, Ancho: p.Ancho, Alto: p.Alto}
	}
	return out, nil
}

// Donde dice quién reconocerá ahora: «tesseract», «sistema» o "" (el respaldo, o nadie).
// Es para la nota de la herramienta.
func (r *PDFOCRDelEquipo) Donde() string {
	if _, ok := r.tesseract(); ok {
		return "tesseract"
	}
	if r.delSistema() != nil {
		return "sistema"
	}
	return ""
}

func (r *PDFOCRDelEquipo) tesseract() (string, bool) {
	if r.Buscar == nil {
		return "", false
	}
	return r.Buscar()
}

// delSistema es el OCR del sistema si lo hay y está listo.
func (r *PDFOCRDelEquipo) delSistema() PDFOCRDelSistema {
	if r.Sistema != nil && r.Sistema.Disponible() {
		return r.Sistema
	}
	return nil
}

// Idiomas son los de tesseract o, sin él, los del OCR del sistema (con los mismos
// códigos); si no, los del respaldo.
func (r *PDFOCRDelEquipo) Idiomas(ctx context.Context) ([]string, error) {
	if ruta, ok := r.tesseract(); ok {
		return idiomasDeTesseract(ctx, ruta)
	}
	if s := r.delSistema(); s != nil {
		if idiomas, err := s.Idiomas(); err == nil {
			return idiomas, nil
		}
	}
	if r.Respaldo != nil {
		return r.Respaldo.Idiomas(ctx)
	}
	return nil, ErrOCRNoDisponible
}

// Reconocer lee una imagen con tesseract o, si no hay, con el OCR del sistema y, si no
// hay o falla, con el respaldo. Sin respaldo que valga, el fallo del sistema es el error.
func (r *PDFOCRDelEquipo) Reconocer(ctx context.Context, imagen []byte, tipo, idiomas string) ([]PDFPalabra, error) {
	if ruta, ok := r.tesseract(); ok {
		return conTesseract(ctx, ruta, imagen, idiomas)
	}
	var errSistema error
	if s := r.delSistema(); s != nil {
		palabras, err := s.Reconocer(ctx, imagen, idiomas)
		if err == nil || ctx.Err() != nil {
			return palabras, err
		}
		slog.Warn("pdf: el OCR del sistema ha fallado", "error", err)
		errSistema = err
	}
	if r.Respaldo != nil {
		palabras, err := r.Respaldo.Reconocer(ctx, imagen, tipo, idiomas)
		if errSistema == nil || !errors.Is(err, ErrOCRNoDisponible) {
			return palabras, err
		}
	}
	if errSistema != nil {
		return nil, errSistema
	}
	return nil, ErrOCRNoDisponible
}

// idiomasDeTesseract lee `tesseract --list-langs`.
func idiomasDeTesseract(ctx context.Context, ruta string) ([]string, error) {
	//nolint:gosec // G204: el tesseract del PATH (BuscarTesseract) con un argumento fijo, sin intérprete de órdenes
	out, err := exec.CommandContext(ctx, ruta, "--list-langs").Output()
	if err != nil {
		return nil, err
	}
	var idiomas []string
	for l := range strings.SplitSeq(string(out), "\n") {
		l = strings.TrimSpace(l)
		// La primera línea es «List of available languages in "…" (N):».
		if l == "" || strings.ContainsAny(l, " :\"") {
			continue
		}
		idiomas = append(idiomas, l)
	}
	return idiomas, nil
}

// conTesseract pasa la imagen por la entrada estándar y lee el TSV de palabras.
func conTesseract(ctx context.Context, ruta string, imagen []byte, idiomas string) ([]PDFPalabra, error) {
	args := []string{"stdin", "stdout"}
	if idiomas != "" {
		args = append(args, "-l", idiomas)
	}
	// Con el modelo de orientación, un papel que entró de lado en el escáner se
	// endereza en vez de leerse como basura (`modoDePagina` del servicio).
	if instalados, err := idiomasDeTesseract(ctx, ruta); err == nil && slices.Contains(instalados, "osd") {
		args = append(args, "--psm", "1")
	}
	//nolint:gosec // G204: el tesseract del PATH (BuscarTesseract) con argumentos sueltos, sin intérprete de órdenes
	cmd := exec.CommandContext(ctx, ruta, append(args, "tsv")...)
	cmd.Stdin = bytes.NewReader(imagen)
	// Con sus hilos de OpenMP, tesseract se pelea consigo mismo y con la app: una página
	// pasa de un segundo a más de un minuto (medido). Uno basta para una página.
	if os.Getenv("OMP_THREAD_LIMIT") == "" {
		cmd.Env = append(os.Environ(), "OMP_THREAD_LIMIT=1")
	}
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("tesseract: %w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return palabrasDeTSV(out), nil
}

// palabrasDeTSV lee las filas de nivel 5 (palabra) del TSV de tesseract:
// level page block par line word left top width height conf text.
func palabrasDeTSV(tsv []byte) []PDFPalabra {
	var out []PDFPalabra
	s := bufio.NewScanner(bytes.NewReader(tsv))
	s.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for s.Scan() {
		c := strings.Split(s.Text(), "\t")
		if len(c) < 12 || c[0] != "5" {
			continue
		}
		texto := strings.TrimSpace(c[11])
		conf, err := strconv.ParseFloat(c[10], 64)
		if texto == "" || err != nil || conf < 0 {
			continue
		}
		n := make([]int, 4)
		ok := true
		for i := range n {
			if n[i], err = strconv.Atoi(c[6+i]); err != nil {
				ok = false
			}
		}
		if ok {
			out = append(out, PDFPalabra{Texto: texto, X: n[0], Y: n[1], Ancho: n[2], Alto: n[3], Confianza: conf})
		}
	}
	return out
}

// PDFLocalDeLaBoveda es lo que el motor del dispositivo pide fuera con el Drive en la
// bóveda (CertiPDF conectada, `cmd/certipdf/private.go`): el sello de tiempo, al servicio
// de Docs, que solo recibe el resumen de la firma; y el OCR, al propio equipo y SIN
// respaldo. El servicio de OCR no puede leer un documento cifrado y la IA se oculta en la
// bóveda, así que el escaneo se reconoce aquí o no se reconoce: sin tesseract ni el OCR
// del sistema, «Reconocer texto» no se ofrece.
func PDFLocalDeLaBoveda(docs string, s Session) PDFLocal {
	return PDFLocal{Servicio: NewPDFSelloDelServicio(docs, s, nil), Reconocedor: NuevoOCRDelEquipo()}
}
