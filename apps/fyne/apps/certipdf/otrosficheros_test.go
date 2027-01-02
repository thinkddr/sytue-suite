// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Cada fichero que se combina entra con el marcador que se le ponga, o sin él; al mover su línea se
// lo lleva.
func TestCombinarMandaElMarcadorDeCadaFichero(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	o := nuevoDialogoOrganizar(p.dialogo)
	p.dialogo.pintar = o.vista
	o.op = "combinar"
	enSusCampos := func(donde fyne.CanvasObject) (r []string) {
		todos(donde, func(x fyne.CanvasObject) {
			if e, es := x.(*ui.Entrada); es {
				r = append(r, e.Rotulo+"="+e.Texto())
			}
		})
		return r
	}
	campos := func() []string { return enSusCampos(o.vista(516)) }
	if got := campos(); got != nil {
		t.Errorf("sin nada que combinar pide %q", got)
	}
	abierto := p.doc.Nombre()
	delAbierto := strings.TrimSuffix(abierto, ".pdf")
	// Al escribir un fichero sale su marcador, y se sigue escribiendo.
	fyne.DoAndWait(func() {
		p.dialogo.rehacer()
		w.Canvas().Focus(o.otros.texto)
		test.Type(o.otros.texto, "/x.pdf")
	})
	if got, q := enSusCampos(p.dialogo.cuerpo), []string{abierto + "=" + delAbierto, "x.pdf=x"}; !slices.Equal(got, q) || w.Canvas().Focused() != fyne.Focusable(o.otros.texto) {
		t.Errorf("al escribir pide %q, quería %q", got, q)
	}
	o.otros.texto.PonerTexto("/Anexos/Plano norte.PDF\n\n /Fotos/recibo.jpg \n/Fotos/recibo.jpg")
	if got, q := campos(), []string{abierto + "=" + delAbierto, "Plano norte.PDF=Plano norte", "recibo.jpg=recibo"}; !slices.Equal(got, q) {
		t.Errorf("marcadores %q, quería %q", got, q)
	}
	o.otros.marcadores["/Anexos/Plano norte.PDF"].PonerTexto("Plano")
	o.otros.marcadores["/Fotos/recibo.jpg"].PonerTexto("")
	o.otros.texto.PonerTexto("/Fotos/recibo.jpg\n/Anexos/Plano norte.PDF")
	c, ok := o.cambio()
	if !ok || !slices.Equal(c.Marcadores, []string{delAbierto, "", "Plano"}) || !slices.Equal(c.Rutas, []string{"/Fotos/recibo.jpg", "/Anexos/Plano norte.PDF"}) {
		t.Errorf("manda %+v", c)
	}
	// Los marcadores son de combinar.
	o.op, o.origen = "insertar", "files"
	if got := campos(); slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Plano") }) {
		t.Errorf("al insertar pide %q", got)
	}
	if c, _ = o.cambio(); c.Marcadores != nil || len(c.Rutas) != 2 {
		t.Errorf("insertar manda %+v", c)
	}
}

// Lo del portapapeles es un fichero más de la lista, y llega en su sitio.
func TestLoPegadoEsUnFicheroMas(t *testing.T) {
	texto, imagen, docCopiado := textoCopiado, imagenCopiada, pdfCopiado
	t.Cleanup(func() { textoCopiado, imagenCopiada, pdfCopiado = texto, imagen, docCopiado })
	d := &driveDePrueba{contenido: map[string][][]byte{}}
	pdf, err := api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil).WithPrivateDrive(d)
	if err != nil {
		t.Fatal(err)
	}
	p, w, _ := dialogoDePrueba(t, DialogoOrganizar)
	t.Cleanup(w.Close)
	p.doc.pdf = pdf
	o := nuevoDialogoOrganizar(p.dialogo)
	o.op = "combinar"
	p.dialogo.pintar = o.vista
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p.Atajos(c)
	atajo := &fyne.ShortcutPaste{Clipboard: fyne.CurrentApp().Clipboard()}
	fyne.DoAndWait(p.dialogo.rehacer)

	var foto bytes.Buffer
	if err := png.Encode(&foto, image.NewRGBA(image.Rect(0, 0, 90, 30))); err != nil {
		t.Fatal(err)
	}
	copia := func(escrito string, datos []byte, fallo error) {
		fyne.CurrentApp().Clipboard().SetContent(escrito)
		textoCopiado = func() string { return escrito }
		imagenCopiada = func(context.Context) ([]byte, error) { return datos, fallo }
		pdfCopiado = func(context.Context) (string, []byte, error) { return "", nil, portapapeles.ErrSinPDF }
	}
	// Espera a que acabe, y dice lo que hay escrito.
	pega := func(como func()) string {
		fyne.DoAndWait(como)
		hasta(t, func() bool { return !o.otros.pegando })
		return o.otros.texto.Texto()
	}
	delLienzo := func() { c.atajos[atajo.ShortcutName()](atajo) }

	copia("Hola 🎉", foto.Bytes(), nil)
	if got := pega(func() { botonDeDialogo(t, p.dialogo.cuerpo, p.t("pdf.open.clipboard")).AlPulsar() }); got != "portapapeles" || o.otros.aviso != p.t("pdf.open.clipboardLetters") {
		t.Errorf("tras el texto pone %q y dice %q", got, o.otros.aviso)
	}
	copia("", foto.Bytes(), nil)
	if got := pega(delLienzo); got != "portapapeles\nportapapeles 2" || o.otros.aviso != "" {
		t.Errorf("tras la imagen pone %q y dice %q", got, o.otros.aviso)
	}
	// Con el cursor en la lista, una imagen es otro fichero, y un texto se escribe.
	if got := pega(func() { o.otros.texto.TypedShortcut(atajo) }); got != "portapapeles\nportapapeles 2\nportapapeles 3" {
		t.Errorf("en el campo pone %q", got)
	}
	copia("/a.pdf", nil, nil)
	if got := pega(func() { o.otros.texto.PonerTexto(""); o.otros.texto.TypedShortcut(atajo) }); got != "/a.pdf" {
		t.Errorf("un texto en el campo pone %q", got)
	}
	for clave, x := range map[string]struct {
		datos []byte
		fallo error
	}{"pdf.open.clipboardEmpty": {nil, errors.New("sin pantalla")}, "pdf.open.clipboardFailed": {[]byte("no es una imagen"), nil}} {
		copia("", x.datos, x.fallo)
		if got := pega(delLienzo); got != "/a.pdf" || o.otros.aviso != p.t(clave) {
			t.Errorf("%s: pone %q y dice %q", clave, got, o.otros.aviso)
		}
	}
	if len(d.contenido) != 0 {
		t.Errorf("ha guardado en Drive lo pegado")
	}

	fyne.DoAndWait(func() { o.otros.texto.PonerTexto("portapapeles 2\n/a.pdf\nportapapeles") })
	cambio, _ := o.cambio()
	if !slices.Equal(cambio.Rutas, []string{"portapapeles 2", "/a.pdf", "portapapeles"}) || cambio.Marcadores[1] != "portapapeles 2" ||
		!bytes.HasPrefix(cambio.Pegados["portapapeles"], []byte("%PDF")) || bytes.Equal(cambio.Pegados["portapapeles"], cambio.Pegados["portapapeles 2"]) {
		t.Errorf("manda %q %q con %d pegados", cambio.Rutas, cambio.Marcadores, len(cambio.Pegados))
	}
	// Con otra operación, que no lleva ficheros, Ctrl+V no hace nada; al cerrarlo, tampoco.
	copia("Hola", nil, nil)
	fyne.DoAndWait(func() { o.op = "extraer"; p.dialogo.rehacer() })
	if got := pega(delLienzo); strings.Contains(got, "portapapeles 3") {
		t.Errorf("pega al extraer: %q", got)
	}
	fyne.DoAndWait(p.dialogo.cerrar)
	if got := pega(delLienzo); strings.Contains(got, "portapapeles 3") {
		t.Errorf("pega con el diálogo cerrado: %q", got)
	}
}
