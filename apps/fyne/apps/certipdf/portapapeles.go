// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que hay en el portapapeles; las pruebas ponen lo suyo.
var (
	textoCopiado  = func() string { return fyne.CurrentApp().Clipboard().Content() }
	imagenCopiada = portapapeles.ImagenPNG
)

// Pegar hace un PDF de lo que hay copiado, y lo abre con `abrir`: el texto, si hay; si no, la
// imagen, como una hoja escaneada. En el teléfono solo se lee el texto (ver [portapapeles]).
func (p *Pantalla) Pegar(pdf *api.PDF, abrir func(context.Context, api.File)) {
	texto := textoCopiado()
	p.EstadoAbrir(true, "")
	go func() {
		ctx, parar := context.WithTimeout(context.Background(), 2*time.Minute)
		defer parar()
		var f api.File
		datos, completo, err := deLoCopiado(ctx, pdf, texto)
		if err == nil && len(datos) > 0 {
			f, err = pdf.Subir(ctx, p.t("pdf.open.clipboardName"), bytes.NewReader(datos), int64(len(datos)))
		}
		if err != nil || f.Name == "" {
			fyne.Do(func() {
				fallo := p.t("pdf.open.clipboardEmpty")
				if err != nil {
					fallo = p.mensajeDeError(err, "pdf.open.clipboardFailed")
				}
				p.EstadoAbrir(false, fallo)
			})
			return
		}
		fyne.Do(func() { p.EstadoAbrir(false, "") })
		abrir(ctx, f)
		if !completo {
			fyne.Do(func() { p.avisarDe(p.t("pdf.open.clipboardLetters")) })
		}
	}()
}

// deLoCopiado es el PDF de lo copiado, sin guardarlo; sin datos, no había nada que sirva.
func deLoCopiado(ctx context.Context, pdf *api.PDF, texto string) (datos []byte, completo bool, err error) {
	if strings.TrimSpace(texto) != "" {
		return pdf.DeTexto(ctx, texto)
	}
	imagen, err := imagenCopiada(ctx)
	if err != nil || len(imagen) == 0 {
		return nil, true, nil //nolint:nilerr // sin imagen, o sin poder leerla, no hay nada que pegar
	}
	datos, err = pdf.DeImagenes(ctx, []api.PDFFichero{{Datos: imagen}})
	return datos, true, err
}
