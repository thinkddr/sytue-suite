// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

func unPNG(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, ancho, alto))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// conCuerpo monta la tarjeta desplegada de un mensaje con ese cuerpo ya bajado.
func conCuerpo(t *testing.T, c Cuerpo) (*TarjetaMensaje, *tarjetaRenderer) {
	t.Helper()
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	b.ConFormato()
	b.cuerpos["m1"] = c
	tj := nuevaTarjetaMensaje(b.P.Lector, MensajeDe(api.MailMessage{ID: "m1", From: "ana@ejemplo.eu", HasAttachment: len(c.Adjuntos) > 0}), true)
	tj.ancho = 640 // se lo da el hilo, que aquí no hay
	w := test.NewTempWindow(t, tj)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(640, 700))
	return tj, test.WidgetRenderer(tj).(*tarjetaRenderer)
}

// Las fotos de un correo de solo texto van debajo del texto (`ImagenesDelCuerpo`), encogidas a
// lo que hay, y no se repiten en «Todos los adjuntos».
//
// VISTO EN ROJO: solo se veían en la lista de adjuntos.
func TestLasFotosDeUnCorreoDeSoloTexto(t *testing.T) {
	c := Cuerpo{Texto: "Mira:", TextoPropio: true, Adjuntos: []eml.Adjunto{
		{Nombre: "a.png", Tipo: "image/png", Inline: true, Datos: unPNG(t, 100, 50)},
		{Nombre: "b.png", Tipo: "image/png", Datos: unPNG(t, 10, 10)}, // adjunta, no en línea
		{Nombre: "c.png", Tipo: "image/png", Inline: true, Datos: unPNG(t, 2000, 1000)},
		{Nombre: "rota.png", Tipo: "image/png", Inline: true, Datos: []byte("no")},
	}}
	tj, r := conCuerpo(t, c)
	if len(r.fotos) != 2 {
		t.Fatalf("se ven %d fotos", len(r.fotos))
	}
	util := tj.anchoUtilCuerpo(640)
	uno, dos := r.fotos[0].marco, r.fotos[1].marco
	if uno.Size() != fyne.NewSize(102, 52) || dos.Size().Width != util {
		t.Errorf("miden %v y %v", uno.Size(), dos.Size())
	}
	ultima := r.parrafo[len(r.parrafo)-1]
	if uno.Position().Y < ultima.Position().Y+ultima.Size().Height-2 || dos.Position().Y != uno.Position().Y+52+12 {
		t.Errorf("van en y = %v y %v", uno.Position().Y, dos.Position().Y)
	}
	if fin := dos.Position().Y + dos.Size().Height; r.fileteAdj.Position().Y < fin {
		t.Errorf("los adjuntos empiezan en %v, encima de la foto que acaba en %v", r.fileteAdj.Position().Y, fin)
	}
	if vistos := adjuntosVistos(c, true); len(vistos) != 1 || vistos[0].Nombre != "b.png" {
		t.Errorf("la lista del hilo trae %d", len(vistos))
	}
	c.HTML = "<p>Mira:</p>"
	if _, r = conCuerpo(t, c); len(r.fotos) != 0 {
		t.Error("con HTML, es él quien dice dónde van")
	}
}

// TestUnaImagenQueNoCabeNoSeDescomprime: un PNG de unos bytes puede anunciar cientos de
// millones de píxeles, y con solo abrir el correo se pedía la memoria de todos.
//
// VISTO EN ROJO con image.Decode: 400 MB.
func TestUnaImagenQueNoCabeNoSeDescomprime(t *testing.T) {
	datos := unPNG(t, 1, 1)
	const lado = 10_000
	binary.BigEndian.PutUint32(datos[16:], lado) // IHDR: ancho, alto y su CRC
	binary.BigEndian.PutUint32(datos[20:], lado)
	binary.BigEndian.PutUint32(datos[29:], crc32.ChecksumIEEE(datos[12:29]))
	if cfg, err := png.DecodeConfig(bytes.NewReader(datos)); err != nil || cfg.Width != lado {
		t.Fatalf("la cabecera no vale: %+v, %v", cfg, err)
	}
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	im := (&estadoFormato{imagenes: map[string]image.Image{}}).incrustada("m1", func() []byte { return datos })
	runtime.ReadMemStats(&despues)
	if mb := (despues.TotalAlloc - antes.TotalAlloc) >> 20; im != nil || mb > 20 {
		t.Errorf("sale %v y ha pedido %d MB", im != nil, mb)
	}
}

// TestInlineNoRasterYCIDNoInline vigila la paridad con `cid.ts`:
//   - en solo texto, un SVG/HEIC/TIFF marcado `inline` no se quita de los adjuntos (no se pinta en línea);
//   - en HTML, una parte citada por `cid:` no se duplica en adjuntos aunque no lleve `Content-Disposition: inline`.
func TestInlineNoRasterYCIDNoInline(t *testing.T) {
	c := Cuerpo{
		Texto:       "Hola",
		TextoPropio: true,
		Adjuntos: []eml.Adjunto{
			{Nombre: "foto.png", Tipo: "image/png; name=foto.png", Inline: true, Datos: unPNG(t, 4, 4)},
			{Nombre: "logo.svg", Tipo: "image/svg+xml", Inline: true, Datos: []byte("<svg/>")},
			{Nombre: "foto.heic", Tipo: "image/heic", Inline: true, Datos: []byte("heic")},
			{Nombre: "scan.tiff", Tipo: "image/tiff", Inline: true, Datos: []byte("tiff")},
		},
	}
	vistos := adjuntosVistos(c, true)
	if len(vistos) != 3 || vistos[0].Nombre != "logo.svg" || vistos[1].Nombre != "foto.heic" || vistos[2].Nombre != "scan.tiff" {
		t.Fatalf("adjuntosVistos en solo texto = %+v; esperaba conservar SVG, HEIC y TIFF", vistos)
	}

	adjHTML := []eml.Adjunto{
		{Nombre: "cabecera.png", Tipo: "image/png", CID: "<banner@sytue>", Inline: false, Datos: []byte("png")},
		{Nombre: "factura.pdf", Tipo: "application/pdf", Datos: []byte("pdf")},
	}
	visHTML := VisiblesEnHTML(adjHTML, `<p><img src="cid:banner@sytue"></p>`)
	if len(visHTML) != 1 || visHTML[0].Nombre != "factura.pdf" || visHTML[0].Indice != 1 {
		t.Fatalf("VisiblesEnHTML duplicó parte cid: sin inline: %+v", visHTML)
	}
}
