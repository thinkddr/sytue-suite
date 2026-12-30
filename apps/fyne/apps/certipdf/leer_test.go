// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"

	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/voz"
)

// TestLeerEnVozAltaUsaLaVozDelSistema: el texto de la página que se mira, en orden de
// lectura, va a la voz del sistema en el idioma de la interfaz; el botón queda pulsado;
// pulsarlo otra vez calla; y sin voz en el sistema se DICE en vez de callarse.
func TestLeerEnVozAltaUsaLaVozDelSistema(t *testing.T) {
	var leido, idioma string
	callada := false
	antes := lectura.HablarCon
	defer func() { lectura.HablarCon = antes }()
	lectura.HablarCon = func(texto, id, _ string, _ float64, _ func()) (func(), error) {
		leido, idioma = texto, id
		return func() { callada = true }, nil
	}

	p, _, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.Idioma = "es-ES"
	p.leer()
	esperarRed(t, listo) // el texto del documento
	if leido != "Estimado cliente" || idioma != "es-ES" {
		t.Fatalf("se ha leído %q en %q", leido, idioma)
	}
	if !p.barra.Leyendo {
		t.Error("mientras lee, «Leer en voz alta» no está pulsado")
	}
	p.leer()
	if !callada || p.barra.Leyendo {
		t.Error("pulsar otra vez no calla")
	}

	lectura.HablarCon = func(string, string, string, float64, func()) (func(), error) { return nil, voz.ErrNoDisponible }
	p.leer()
	if p.barra.Leyendo || p.Aviso != "Este navegador no sabe leer en voz alta." {
		t.Errorf("sin voz queda Leyendo=%v y el aviso %q", p.barra.Leyendo, p.Aviso)
	}
}

// TestElFirmadoVuelveSolo: el vigilante no entrega el original ni un fichero que no sea
// PDF, espera a que el firmado deje de crecer y lo entrega una sola vez.
func TestElFirmadoVuelveSolo(t *testing.T) {
	antes := pasoFirmado
	pasoFirmado = 10 * time.Millisecond
	defer func() { pasoFirmado = antes }()
	dir := t.TempDir()
	original := filepath.Join(dir, "contrato.pdf")
	_ = os.WriteFile(original, []byte("%PDF-original"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "registro.txt"), []byte("no"), 0o600)
	llego := make(chan string, 2)
	go vigilarFirmado(dir, original, func(r string) { llego <- r })
	firmado := filepath.Join(dir, "contrato_signed.pdf")
	if err := os.WriteFile(firmado, []byte("%PDF-firmado"), 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-llego:
		if r != firmado {
			t.Errorf("ha vuelto %q y el firmado es %q", r, firmado)
		}
	case <-time.After(plazoDeEspera):
		t.Fatal("el firmado no ha vuelto")
	}
}

// TestElSaltoDePaginaDuraLoQueEnChromium: la raíz de lo que se mueve entre 60 —las tres
// medidas del arnés— con tope de tres segundos, y la curva empieza y acaba donde debe.
func TestElSaltoDePaginaDuraLoQueEnChromium(t *testing.T) {
	for _, c := range []struct {
		delta float32
		ms    int64
	}{{1436, 631}, {-1427, 629}, {2854, 890}, {13553, 1940}, {1e7, 3000}} {
		if got := ui.DuracionDesplazamiento(c.delta).Milliseconds(); got < c.ms-2 || got > c.ms+2 {
			t.Errorf("mover %g dura %d ms; en Chromium, %d", c.delta, got, c.ms)
		}
	}
	if ui.CurvaDesplazamiento(0) != 0 || ui.CurvaDesplazamiento(1) != 1 || ui.CurvaDesplazamiento(1.0/6) < 0.4 {
		t.Error("la curva no arranca en 0, no acaba en 1 o no va por delante como la medida")
	}
}

// TestLaTiraQueSeDeslizaSeDifuminaMientrasQuede: `MASCARA_SCROLL_X` —los últimos 24 px
// hacia el fondo— solo mientras quede contenido a la derecha; al llegar al final se
// apaga.
func TestLaTiraQueSeDeslizaSeDifuminaMientrasQuede(t *testing.T) {
	relleno := canvas.NewRectangle(color.Black)
	relleno.SetMinSize(fyne.NewSize(500, 20))
	d, s := deslizableCon(relleno)
	caja := conMascara(d, s, "surface")
	w := ventanaSinRelleno(caja)
	defer w.Close()
	w.Resize(fyne.NewSize(200, 20))
	degradado := caja.(*fyne.Container).Objects[1]
	if !degradado.Visible() || degradado.Position().X != 176 || degradado.Size().Width != 24 {
		t.Fatalf("con 300 px por ver, el degradado está visible=%v en x=%g de %g", degradado.Visible(), degradado.Position().X, degradado.Size().Width)
	}
	// Como la rueda o el arrastre con el dedo: avisa a `AlDesplazar`.
	s.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-150, 0)})
	if s.X() != 150 || !degradado.Visible() {
		t.Fatalf("a mitad de la tira: x=%g, degradado visible=%v", s.X(), degradado.Visible())
	}
	s.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-150, 0)})
	if s.X() != 300 {
		t.Fatalf("la tira no ha llegado al final: x=%g", s.X())
	}
	if degradado.Visible() {
		t.Error("al final de la tira el degradado sigue anunciando más")
	}
}

// TestLaSombraDelPapelEsLaDeShadowSm: fuera del papel, pegado al borde de abajo, la
// sombra de `shadow-sm` —rgb(14,26,20) en dos capas, al 6 % y al 8 %, un píxel hacia
// abajo— y nada a seis píxeles; a un lado apenas asoma y arriba, con el desplazamiento,
// menos que abajo.
func TestLaSombraDelPapelEsLaDeShadowSm(t *testing.T) {
	capas := tema.Sombra(tema.SombraSM, tema.Claro)
	abajo := AlfaSombra(capas, 100, 100, 50, 100.5)
	arriba := AlfaSombra(capas, 100, 100, 50, -0.5)
	lejos := AlfaSombra(capas, 100, 100, 50, 106)
	if abajo.A < 10 || abajo.A > 30 || arriba.A >= abajo.A || lejos.A > 1 {
		t.Errorf("alfa abajo %d, arriba %d, a seis píxeles %d", abajo.A, arriba.A, lejos.A)
	}
	if abajo.R != 14 || abajo.G != 26 || abajo.B != 20 {
		t.Errorf("la sombra es %v y el tinte de la hoja es rgb(14,26,20)", abajo)
	}
}

// TestLaSombraDelPapelNoCambiaConElTema: el papel lleva `shadow-sm`, la UTILIDAD
// (PdfApp.tsx :1703), y en oscuro Chromium 158 la sigue calculando `rgba(14, 26, 20,
// 0.06) 0px 1px 2px, rgba(14, 26, 20, 0.08) 0px 1px 3px`; el token `var(--shadow-sm)`
// pasa al negro al 40 y al 30 %. Pegado al borde de abajo de un papel de 100×100, en
// (50; 100,5), a mano:
//
//	capa 1, σ = 1, un px abajo: (1 + erf(0,5/√2))/2 = (1 + 0,3829)/2 = 0,6915 → 15/255 · 0,6915 = 0,0407
//	capa 2, σ = 1,5:            (1 + erf(0,5/(1,5·√2)))/2 = (1 + 0,2611)/2 = 0,6306 → 20/255 · 0,6306 = 0,0495
//	juntas: 0,0407 + 0,0495 · (1 − 0,0407) = 0,0881 → ·255 = 22,47 → 22, con la tinta (14,26,20)
//
// Sobre el `bg-bg-subtle` del visor, (42,47,49) en oscuro: 42 − 0,0863·28 = 39,6 → 40;
// 47 − 0,0863·21 = 45,2 → 45; 49 − 0,0863·29 = 46,5 → 46. Chromium, en la fila de
// debajo: (38,44,45) —su desenfoque no es la gaussiana exacta—. Con el token salía el
// negro con alfa 0,4144 → 106: (25,27,29), y Chromium (24,27,28). En claro las dos son
// la misma: (217,220,220), Chromium (215,219,219).
//
// VISTO EN ROJO (2026-12-14, `go test -overlay`) con Colocar tomando las capas de
// `tema.Sombra` en la variante de la app, como antes: sale (0,0,0,106).
func TestLaSombraDelPapelNoCambiaConElTema(t *testing.T) {
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir("") })
	s := nuevaSombraPapel()
	s.Colocar(100, 100)
	want := color.NRGBA{R: 14, G: 26, B: 20, A: 22}
	if got := AlfaSombra(s.capas, 100, 100, 50, 100.5); got != want {
		t.Errorf("en oscuro, bajo el papel, la sombra es %v y la utilidad `shadow-sm` es %v", got, want)
	}
}

// TestElRecorteEsLaZonaYVaAlPortapapeles: de la página dibujada a escala 2 sale justo la
// zona marcada (en puntos por dos), sobre blanco; y si el portapapeles la acepta, el
// aviso es el de «copiado» y no se descarga nada.
func TestElRecorteEsLaZonaYVaAlPortapapeles(t *testing.T) {
	pagina := image.NewRGBA(image.Rect(0, 0, 200, 100))
	draw.Draw(pagina, image.Rect(40, 20, 60, 30), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	datos, err := recorteEnPNG(pagina, CajaSVG{X: 20, Y: 10, Ancho: 10, Alto: 5}, 2)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 20 || b.Dy() != 10 {
		t.Fatalf("el recorte mide %v y la zona son 20×10 píxeles", b)
	}
	if r, g, _, _ := img.At(10, 5).RGBA(); r>>8 != 255 || g != 0 {
		t.Error("el recorte no es la zona roja de la página")
	}
	var copiado []byte
	antes := copiarImagen
	defer func() { copiarImagen = antes }()
	copiarImagen = func(b []byte) error { copiado = b; return nil }
	if aviso := llevarRecorte(datos, "recorte-1.png"); aviso != "pdf.snapshot.copied" || !bytes.Equal(copiado, datos) {
		t.Errorf("aviso %q, %d bytes en el portapapeles", aviso, len(copiado))
	}
}
