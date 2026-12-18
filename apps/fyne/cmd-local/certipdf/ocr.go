// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg" // las imágenes de un escaneo llegan en JPEG o PNG
	_ "image/png"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/apps/certipdf"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El OCR de la edición local (P-07). Hoy el reconocimiento de la suite es un servicio
// aparte con Tesseract; aquí no hay servicio. Lo que no sale del equipo (tesseract si está
// instalado y, si no, el OCR de Windows) es `api.PDFOCRDelEquipo`, el mismo que usa
// CertiPDF con el Drive en la bóveda. Lo propio de esta edición es su respaldo: si no hay
// ninguno de los dos, o el del sistema falla, y la persona configuró un modelo de IA con
// visión, se le manda la imagen de cada página para que la transcriba (con el aviso de
// primera vez de `avisoIA`). El modelo no da cajas: cada línea se coloca en su franja de
// la página, de arriba abajo, que basta para buscar y copiar pero no para seleccionar
// palabra a palabra. Sin nada de eso, «reconocer texto» no se ofrece.
//
// Pendiente: el OCR propio de Apple (Vision).

// nuevoReconocedor es el OCR del equipo con el modelo de la persona detrás.
func nuevoReconocedor(asistir func() func(context.Context, api.PeticionIA) (string, error)) *api.PDFOCRDelEquipo {
	r := api.NuevoOCRDelEquipo()
	r.Respaldo = modelo{asistir: asistir}
	return r
}

// modelo es el respaldo con la IA de la persona. Se pregunta en cada llamada: la IA
// puede cambiar en Ajustes con la app abierta.
type modelo struct {
	// asistir es la IA de la persona, ya con el aviso de primera vez; nil sin IA.
	asistir func() func(context.Context, api.PeticionIA) (string, error)
}

// Idiomas: con el modelo no hay ninguno que elegir; sin él, no se ofrece.
func (m modelo) Idiomas(context.Context) ([]string, error) {
	if m.asistir() == nil {
		return nil, api.ErrOCRNoDisponible
	}
	return nil, nil
}

func (m modelo) Reconocer(ctx context.Context, imagen []byte, tipo, _ string) ([]api.PDFPalabra, error) {
	f := m.asistir()
	if f == nil {
		return nil, api.ErrOCRNoDisponible
	}
	return conModelo(ctx, f, imagen, tipo)
}

// notaOCR es la nota de la herramienta, en el idioma de la app: dónde se reconoce. La de
// tesseract y la del sistema son las de la bóveda (`apps/certipdf`); la del modelo, propia.
func notaOCR(r *api.PDFOCRDelEquipo, idioma i18n.Locale) string {
	if donde := r.Donde(); donde != "" {
		return certipdf.NotaOCRDelEquipo(idioma, donde)
	}
	return propio(idioma, "ocrIA")
}

// instruccionTranscribir pide líneas, no párrafos: cada una va a su franja.
const instruccionTranscribir = "Transcribe literalmente el texto de esta página escaneada, línea a línea, de arriba abajo: una línea del papel en cada línea de tu respuesta. " +
	"No resumas, no corrijas y no completes lo que no se lea. Si la página no tiene texto, responde con una cadena vacía. Devuelve solo la transcripción."

// conModelo le pide la transcripción al modelo y reparte las líneas por la imagen.
func conModelo(ctx context.Context, asistir func(context.Context, api.PeticionIA) (string, error), imagen []byte, tipo string) ([]api.PDFPalabra, error) {
	conf, _, err := image.DecodeConfig(bytes.NewReader(imagen))
	if err != nil || conf.Width <= 0 || conf.Height <= 0 {
		return nil, errors.New("ocr: la imagen de la página no se puede leer")
	}
	texto, err := asistir(ctx, api.PeticionIA{
		Accion: "transcribir", Instruccion: instruccionTranscribir, Tipo: "pdf", Modo: "calidad",
		Imagen: imagen, ImagenTipo: tipo,
	})
	if err != nil {
		return nil, err
	}
	return lineasEnFranjas(texto, conf.Width, conf.Height), nil
}

// lineasEnFranjas coloca cada línea no vacía en una franja horizontal de la imagen, con
// un margen del 5 %: el orden de lectura se conserva y el texto cae sobre la página.
func lineasEnFranjas(texto string, ancho, alto int) []api.PDFPalabra {
	var lineas []string
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lineas = append(lineas, l)
		}
	}
	if len(lineas) == 0 {
		return nil
	}
	mx, my := ancho/20, alto/20
	franja := (alto - 2*my) / len(lineas)
	if franja < 1 {
		franja = 1
	}
	out := make([]api.PDFPalabra, 0, len(lineas))
	for i, l := range lineas {
		out = append(out, api.PDFPalabra{Texto: l, X: mx, Y: my + i*franja, Ancho: max(1, ancho-2*mx), Alto: max(1, franja*4/5)})
	}
	return out
}
