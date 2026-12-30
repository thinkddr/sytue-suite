// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"image/color"
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// textosPintados son los textos de la prosa, con el color y el cuerpo con que salen.
func textosPintados(p *notes.Prosa, ancho float32) map[string]*canvas.Text {
	p.Resize(p.Size().AddWidthHeight(ancho-p.Size().Width, p.AltoPara(ancho)-p.Size().Height))
	out := map[string]*canvas.Text{}
	for _, o := range test.WidgetRenderer(p).Objects() {
		if t, ok := o.(*canvas.Text); ok {
			out[strings.TrimSpace(t.Text)] = t
		}
	}
	return out
}

// tarjetaConHTML es la de un correo con ese HTML, tal como llega.
func tarjetaConHTML(t *testing.T, original string) *TarjetaMensaje {
	t.Helper()
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	b.ConFormato()
	c := b.conFormatoCuerpo("m1", Cuerpo{Texto: "x", ConFormato: true}, original)
	b.P.Lector.Cuerpo = func(string) (Cuerpo, bool) { return c, true }
	return nuevaTarjetaMensaje(b.P.Lector, MensajeDe(api.MailMessage{ID: "m1", From: "boletin@ejemplo.eu"}), true)
}

func prosaA(t *testing.T, tj *TarjetaMensaje, ancho float32) *notes.Prosa {
	t.Helper()
	tj.medidaCuerpo(ancho)
	f := tj.conFormato()
	if f == nil || f.prosa == nil {
		t.Fatal("no se pinta con formato")
	}
	return f.prosa
}

// El cuerpo se pinta con el HTML del correo y no con el aplanado de imprimir: sus colores, su
// cuerpo de letra y su hoja de estilo.
//
// VISTO EN ROJO pintándolo con `notes.Leer`: los párrafos salían a 14 px, los de una nota.
func TestElCuerpoSePintaConSusEstilos(t *testing.T) {
	tj := tarjetaConHTML(t, `<html><head><style>.aviso{color:#b91c1c} h2{font-size:28px}</style></head><body>`+
		`<h2>Título</h2><p>Corriente</p><p class="aviso">Vence hoy</p></body></html>`)
	ts := textosPintados(prosaA(t, tj, 700), 660)
	for texto, tam := range map[string]float32{"Título": 28, "Corriente": 15, "Vence hoy": 15} {
		if ts[texto] == nil || ts[texto].TextSize != tam {
			t.Errorf("%q: %+v, y va a %v px", texto, ts[texto], tam)
		}
	}
	if c := ts["Vence hoy"]; c != nil && color.NRGBAModel.Convert(c.Color) != (color.NRGBA{0xb9, 0x1c, 0x1c, 0xff}) {
		t.Errorf("«Vence hoy» va de %v", c.Color)
	}
}

// De noche se le da la vuelta a un correo con sus colores, salvo que traiga su tema oscuro: ahí
// manda el suyo, con su `@media`.
//
// VISTO EN ROJO sin las opciones: el texto casi negro del correo quedaba sobre el fondo oscuro.
func TestElCuerpoDeNoche(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	const corriente = `<div style="color:#111111">Hola</div>`
	const suyo = `<style>@media (prefers-color-scheme: dark){.t{color:#ffd700 !important}}</style><div class="t" style="color:#111111">Hola</div>`
	tinta := func(modo, h string) color.NRGBA {
		tema.Elegir(modo)
		c := textosPintados(prosaA(t, tarjetaConHTML(t, h), 700), 660)["Hola"].Color
		return color.NRGBAModel.Convert(c).(color.NRGBA)
	}
	if c := tinta("claro", corriente); c != (color.NRGBA{0x11, 0x11, 0x11, 0xff}) {
		t.Errorf("de día va de %v", c)
	}
	if c := tinta("oscuro", corriente); c.R < 0xc0 || c.G < 0xc0 {
		t.Errorf("de noche va de %v sobre el fondo oscuro", c)
	}
	if c := tinta("claro", suyo); c != (color.NRGBA{0x11, 0x11, 0x11, 0xff}) {
		t.Errorf("el de su tema oscuro, de día, va de %v", c)
	}
	if c := tinta("oscuro", suyo); c != (color.NRGBA{0xff, 0xd7, 0, 0xff}) {
		t.Errorf("el de su tema oscuro, de noche, va de %v", c)
	}
}

// Las `@media` del correo se contestan con el ancho del lector, y vuelven a contestarse al
// cambiar.
//
// VISTO EN ROJO sin el medio: ni las de `max-width` ni las de `min-width` llegaban a ningún ancho.
func TestLasMediasMiranElAnchoDelLector(t *testing.T) {
	tj := tarjetaConHTML(t, `<style>@media only screen and (max-width:480px){.solo{display:none!important}}`+
		`@media screen and (min-width: 481px){.t{font-size:30px}}</style><p class="t">Siempre</p><p class="solo">Oculto en el teléfono</p>`)
	ancha := textosPintados(prosaA(t, tj, 700), 660)
	if ancha["Oculto en el teléfono"] == nil || ancha["Siempre"].TextSize != 30 {
		t.Errorf("a 700 no van las del ancho: %v", ancha["Siempre"])
	}
	estrecha := textosPintados(prosaA(t, tj, 390), 350)
	if estrecha["Oculto en el teléfono"] != nil || estrecha["Siempre"].TextSize != 15 {
		t.Errorf("a 390 siguen las del ancho: %v", estrecha["Siempre"])
	}
	p := tj.fmtc.prosa
	if prosaA(t, tj, 391) != p {
		t.Error("estirar un píxel, sin que ninguna cambie, vuelve a leer el correo")
	}
}

func TestLasConsultasDeUnCorreo(t *testing.T) {
	m := medioLectura{ancho: 326, oscuro: true}
	for consulta, casa := range map[string]bool{
		"screen": true, "only screen and (max-width: 600px)": true, "(max-width:600px)": true, "screen and (min-width:20em)": true,
		"print": false, "screen and (min-width:601px)": false, "print, (max-width:600px)": true, "all and (prefers-color-scheme:dark)": true,
		"(prefers-color-scheme: light)": false, "(orientation: portrait)": false, "not screen": false, "(max-device-width: 480px)": true,
	} {
		if m.casa(consulta) != casa {
			t.Errorf("%q casa=%v", consulta, !casa)
		}
	}
	if (medioLectura{}).casa("(max-width:600px)") || !(medioLectura{}).casa("screen") {
		t.Error("al imprimir y citar no se contesta a ninguna condición")
	}
}

// Un formulario, un botón y un `<noscript>` enseñan lo que llevan dentro, como en el marco de la
// web; lo que se ejecuta o se rellena, no pasa.
//
// VISTO EN ROJO: se perdían los tres con todo su texto.
func TestLoDeUnFormularioSeLee(t *testing.T) {
	h := SanearHTMLLectura(`<form action="https://malo.example"><p>Valora tu compra</p><input name="n" value="5"><button>Enviar</button></form>` +
		`<noscript><p>Ver en el navegador</p></noscript><script>x()</script><style>p{}</style>`)
	for _, s := range []string{"Valora tu compra", "Enviar", "Ver en el navegador"} {
		if !strings.Contains(h, s) {
			t.Errorf("falta %q en %s", s, h)
		}
	}
	for _, s := range []string{"malo.example", "<form", "<input", "x()", "p{}"} {
		if strings.Contains(h, s) {
			t.Errorf("sale %q en %s", s, h)
		}
	}
}

// VISTO EN ROJO sin el decodificador: la imagen salía rota.
func TestLasImagenesAVIFSeVen(t *testing.T) {
	datos, err := os.ReadFile("../../local/imagenes/testdata/foto.avif")
	if err != nil {
		t.Fatal(err)
	}
	im, tipo, err := image.Decode(strings.NewReader(string(datos)))
	if err != nil || tipo != "avif" || im.Bounds().Empty() {
		t.Fatalf("%q %v", tipo, err)
	}
	if _, ok := imagenDeDatosLectura("data:image/avif;base64,AAAA"); !ok {
		t.Error("una incrustada no pasa")
	}
}

// Una imagen que solo sale en el teléfono también cuenta para el aviso de bloqueadas.
func TestLasRemotasSonLasQueSeVen(t *testing.T) {
	c := Cuerpo{original: `<style>.m{display:none}@media (max-width:480px){.m{display:block!important}}</style><img class="m" src="https://img.example/movil.png">`}
	if _, r := c.documento(medioLectura{ancho: 326}); !slices.Equal(r, []string{"https://img.example/movil.png"}) {
		t.Errorf("en el teléfono: %q", r)
	}
	if _, r := c.documento(medioLectura{ancho: 700}); len(r) != 0 {
		t.Errorf("en ancho: %q", r)
	}
}
