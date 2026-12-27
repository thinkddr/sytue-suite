// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// De lo copiado sale un PDF y se abre: del texto, si hay; si no, de la imagen.
func TestPegarDelPortapapeles(t *testing.T) {
	texto, imagen, docCopiado := textoCopiado, imagenCopiada, pdfCopiado
	t.Cleanup(func() { textoCopiado, imagenCopiada, pdfCopiado = texto, imagen, docCopiado })
	d := &driveDePrueba{contenido: map[string][][]byte{}}
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	var foto bytes.Buffer
	if err := png.Encode(&foto, image.NewRGBA(image.Rect(0, 0, 90, 30))); err != nil {
		t.Fatal(err)
	}
	p, w := portadaMontada(t, fyne.NewSize(1280, 800))
	t.Cleanup(func() { p.Callar(); p.dejarDocumento(); w.Close() })
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p.Atajos(c)
	pega := func() { s := &fyne.ShortcutPaste{}; c.atajos[s.ShortcutName()](s) }
	p.AlPegar = nil
	pega() // sin quien lo haga, no pasa nada
	var abiertosMu sync.Mutex
	var abiertos []string
	nombresAbiertos := func() []string {
		abiertosMu.Lock()
		defer abiertosMu.Unlock()
		return append([]string(nil), abiertos...)
	}
	pegados := 0
	p.AlPegar = func() {
		pegados++
		p.Pegar(pdf, func(ctx context.Context, f api.File) {
			abiertosMu.Lock()
			abiertos = append(abiertos, f.Name)
			abiertosMu.Unlock()
			doc, err := AbrirDocumento(ctx, pdf, "/PDF/"+f.Name)
			if err != nil {
				t.Error(err)
				return
			}
			fyne.Do(func() { p.Abrir(doc) })
		})
	}
	copia := func(escrito string, imagen []byte, fallo error) {
		textoCopiado = func() string { return escrito }
		imagenCopiada = func(context.Context) ([]byte, error) { return imagen, fallo }
		pdfCopiado = func(context.Context) (string, []byte, error) { return "", nil, portapapeles.ErrSinPDF }
	}

	noSale := func(escrito string, imagen []byte, fallo error, clave string) {
		t.Helper()
		copia(escrito, imagen, fallo)
		lee, seguir := imagenCopiada, make(chan struct{})
		imagenCopiada = func(ctx context.Context) ([]byte, error) { <-seguir; return lee(ctx) }
		fyne.DoAndWait(func() {
			p.Portada.ErrorAbrir = ""
			pega()
			if !p.Portada.Abriendo {
				t.Errorf("%q: no dice que está abriendo", escrito)
			}
			antes := pegados
			pega()
			if pegados != antes {
				t.Errorf("%q: se puede pegar otra vez mientras se abre", escrito)
			}
		})
		// Buscar el botón atiende lo pendiente: con un texto, ya podría haber acabado.
		if strings.TrimSpace(escrito) == "" && !accionDe(t, w.Content(), p.t("pdf.open.clipboard")).Inerte {
			t.Errorf("%q: el botón se puede pulsar mientras se abre", escrito)
		}
		close(seguir)
		hasta(t, func() bool { return !p.Portada.Abriendo })
		if p.Portada.ErrorAbrir != p.t(clave) {
			t.Errorf("%q: dice %q", escrito, p.Portada.ErrorAbrir)
		}
	}
	noSale(" \n", nil, portapapeles.ErrSinImagen, "pdf.open.clipboardEmpty")
	noSale("", nil, errors.New("sin pantalla"), "pdf.open.clipboardEmpty")
	noSale("", nil, nil, "pdf.open.clipboardEmpty")
	noSale("مرحبا", nil, nil, "pdf.error.letterUnavailable")
	noSale("", []byte("no es una imagen"), nil, "pdf.open.clipboardFailed")
	// Un PDF demasiado grande avisa sin subir nada.
	copia("", nil, nil)
	pdfCopiado = func(context.Context) (string, []byte, error) { return "", nil, portapapeles.ErrPDFGrande }
	fyne.DoAndWait(func() { p.Portada.ErrorAbrir = ""; pega() })
	hasta(t, func() bool { return !p.Portada.Abriendo })
	if quiero := p.mensajeDeError(api.ErrPDFGrande, ""); p.Portada.ErrorAbrir != quiero {
		t.Errorf("PDF grande dice %q; quería %q", p.Portada.ErrorAbrir, quiero)
	}
	d.mu.Lock()
	guardados := len(d.contenido)
	d.mu.Unlock()
	if got := nombresAbiertos(); len(got) != 0 || guardados != 0 {
		t.Fatalf("ha guardado %v", got)
	}

	copia("Hola 🎉", foto.Bytes(), nil)
	fyne.DoAndWait(func() {
		delante := canvas.NewRectangle(color.Black)
		w.Canvas().Overlays().Add(delante)
		pega() // con un diálogo delante, es suyo
		w.Canvas().Overlays().Remove(delante)
		p.MostrarPortada(nil, "es")
	})
	if len(nombresAbiertos()) != 0 || p.Portada.Abriendo {
		t.Error("pega con un diálogo delante")
	}
	boton := accionDe(t, w.Content(), p.t("pdf.open.clipboard"))
	fyne.DoAndWait(func() { boton.Tapped(nil) })
	hasta(t, func() bool { return p.Aviso != "" })
	abierto(t, p)
	if p.Aviso != p.t("pdf.open.clipboardLetters") || p.Contenido.Paginas[0].Alto < 800 {
		t.Errorf("del texto sale %+v, y dice %q", p.Contenido.Paginas[0], p.Aviso)
	}
	fyne.DoAndWait(pega) // con un documento abierto no es para la portada
	fyne.DoAndWait(func() { p.MostrarPortada(nil, "es"); copia("", foto.Bytes(), nil); pega() })
	hasta(t, func() bool { return len(nombresAbiertos()) == 2 })
	abierto(t, p)
	if h := p.Contenido.Paginas[0]; h.Ancho/h.Alto != 3 || p.Aviso != "" {
		t.Errorf("de la imagen sale %+v, y dice %q", h, p.Aviso)
	}
	// Un PDF copiado (p. ej. un fichero en el gestor) manda sobre el texto y conserva su nombre.
	pdfReal := paginasDeTexto(2, "copiado")
	fyne.DoAndWait(func() {
		p.MostrarPortada(nil, "es")
		copia("/tmp/contrato.pdf", nil, nil)
		pdfCopiado = func(context.Context) (string, []byte, error) { return "contrato.pdf", pdfReal, nil }
		pega()
	})
	hasta(t, func() bool { return len(nombresAbiertos()) == 3 })
	abierto(t, p)
	if p.Contenido.Total != 2 || p.Aviso != "" {
		t.Errorf("del PDF copiado salen %d páginas y aviso %q", p.Contenido.Total, p.Aviso)
	}
	if got := nombresAbiertos(); strings.Join(got, " ") != "portapapeles.pdf portapapeles (2).pdf contrato.pdf" {
		t.Errorf("se llaman %q", got)
	}
}
