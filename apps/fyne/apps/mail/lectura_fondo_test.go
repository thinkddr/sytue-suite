// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"encoding/base64"
	"image"
	pngenc "image/png"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// De un fondo se quedan las imágenes que se admiten en un `<img>`, los degradados y los colores;
// lo demás se va sin llevarse el resto de la declaración.
//
// VISTO EN ROJO: cualquier `url(…)` se tiraba, y el `;` de una `data:` partía el estilo.
func TestElFondoConImagenPasaPorLaCriba(t *testing.T) {
	var png bytes.Buffer
	_ = pngenc.Encode(&png, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	dato := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png.Bytes())
	for _, c := range [][2]string{
		{
			`<div style="background:#111 url(http://x.eu/a.png) no-repeat center/cover">a</div>`,
			`<div style="background: #111 url(&#34;https://x.eu/a.png&#34;) no-repeat center/cover">a</div>`,
		},
		{
			`<div style="background-image:url('//x.eu/a b.png');background-size:cover;color:red">a</div>`,
			`<div style="background-image: url(&#34;https://x.eu/a%20b.png&#34;); background-size: cover; color: red">a</div>`,
		},
		{
			`<div style="background:url(` + dato + `);color:red">a</div>`,
			`<div style="background: url(&#34;` + dato + `&#34;); color: red">a</div>`,
		},
		{
			`<table background="CID:fondo@x"><tr><td background="a.gif" bgcolor="#eee">a</td></tr></table>`,
			`<table style="background-image: url(&#34;CID:fondo@x&#34;)"><tbody><tr><td style="background-color: #eee; background-image: none">a</td></tr></tbody></table>`,
		},
		{`<div background="https://x.eu/a.png">a</div>`, `<div>a</div>`},
		{
			`<div style="background:linear-gradient(90deg, #fff, rgba(0,0,0,.5)), url(file:///etc/passwd)">a</div>`,
			`<div style="background: linear-gradient(90deg, #fff, rgba(0,0,0,.5)), none">a</div>`,
		},
		{`<div style="background:url(javascript:alert(1)) red">a</div>`, `<div style="background: red">a</div>`},
		{
			`<div style="background:url(&quot;https://x.eu/a.png?&quot;;color:red;x:&quot;&quot;) #abc">a</div>`,
			`<div style="background: #abc">a</div>`,
		},
		{
			`<div style="background-image:url(https://x.eu/a\29;color:red)">a</div>`,
			`<div style="background-image: url(&#34;https://x.eu/a%5C29;color:red&#34;)">a</div>`,
		},
		{`<div style="background:expression(alert(1))">a</div>`, `<div>a</div>`},
		{`<div bgcolor="#abc" style="background:none">a</div>`, `<div style="background-color: #abc; background: none">a</div>`},
	} {
		if es := sanearParaPantalla(c[0], medioLectura{ancho: 600}); es != c[1] {
			t.Errorf("%s\n  da  %s\n  y es %s", c[0], es, c[1])
		}
	}
	// El de papel y el del redactor siguen sin llevar ninguna.
	const h = `<table background="https://x.eu/a.png"><tr><td style="background:url(https://x.eu/a.png) #abc">a</td></tr></table>`
	for _, es := range []string{SanearHTMLLectura(h), SanearHTML(h)} {
		if strings.Contains(es, "url(") {
			t.Errorf("lleva la imagen: %s", es)
		}
	}
}

// Una imagen remota de un fondo está tan bloqueada como la de un `<img>`: se avisa de ella, no se
// pide hasta que la persona la deja ver, y la que viene en el mensaje se ve desde el principio.
//
// VISTO EN ROJO: `RemotasDe` solo miraba los `<img>`, y un correo con sus imágenes en los fondos
// no ofrecía verlas.
func TestElFondoRemotoEstaBloqueado(t *testing.T) {
	var png bytes.Buffer
	_ = pngenc.Encode(&png, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	const h = `<table width="100%"><tr><td background="cid:tapa@x" style="padding:20px"><div style="background-image:url('https://img.example.org/a.png?x=1&amp;y=(2)')">Hola</div></td></tr></table>`
	l := NuevoLector(traductor(t), "es")
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@example.org"})
	b, _ := buzonDePrueba(t, &servicioFalso{})
	b.ConFormato().ConImagenesRemotas(&proveedorImagenesFalso{})
	b.cuerpos[m.ID] = Cuerpo{Adjuntos: []eml.Adjunto{{CID: "tapa@x", Tipo: "image/png", Inline: true, Datos: png.Bytes()}}}
	c := b.conFormatoCuerpo(m.ID, b.cuerpos[m.ID], h)
	l.Cuerpo = func(string) (Cuerpo, bool) { return c, true }
	visibles := false
	var vistas, pedidas []string
	l.Imagen = func(m Mensaje, src string, remotas bool) image.Image {
		if remotas {
			pedidas = append(pedidas, src)
		}
		im := b.imagenDe(m, src, remotas)
		if im != nil {
			vistas = append(vistas, src)
		}
		return im
	}
	l.ImagenesVisibles = func(Mensaje) bool { return visibles }
	l.AlVerImagenes = func(Mensaje, bool) {}
	f := nuevaTarjetaMensaje(l, m, true).conFormato()
	f.prosa.AltoPara(600)
	if !f.remotas || f.ver == nil {
		t.Error("no ofrece ver la imagen del fondo")
	}
	if len(pedidas) > 0 || len(b.formato().pedidas) > 0 {
		t.Errorf("bloqueada y pide %q %v", pedidas, b.formato().pedidas)
	}
	if !slices.Contains(vistas, "cid:tapa@x") {
		t.Errorf("la que viene en el mensaje no se ve: %q", vistas)
	}
	if vis := VisiblesEnHTML(c.Adjuntos, c.tal()); len(vis) != 0 {
		t.Errorf("la del fondo sale además como adjunto: %+v", vis)
	}

	visibles, l.VersionImagenes = true, 1
	nuevaTarjetaMensaje(l, m, true).conFormato().prosa.AltoPara(600)
	const remota = "https://img.example.org/a.png?x=1&y=(2)"
	if !slices.Contains(pedidas, remota) {
		t.Errorf("con permiso no la pide: %q", pedidas)
	}
}

// Lo que reparte una caja flexible llega a la pantalla, y un `display` escrito para otro
// navegador no pisa al bueno.
//
// VISTO EN ROJO: `flex`, `gap` y las demás se tiraban, y de la caja solo quedaba el `display`.
func TestLasCajasFlexiblesPasanLaCriba(t *testing.T) {
	for _, c := range [][2]string{
		{
			`<div style="display:flex;display:-ms-flexbox;gap:8px 12px;justify-content:space-between"><i style="flex:1 1 0%;order:2">a</i></div>`,
			`<div style="display: flex; gap: 8px 12px; justify-content: space-between"><i style="flex: 1 1 0%; order: 2">a</i></div>`,
		},
		{`<div style="display:-webkit-flex;flex-flow:row wrap">a</div>`, `<div style="display: flex; flex-flow: row wrap">a</div>`},
		{
			`<div style="display:grid;grid-template-columns:repeat(2, minmax(0,1fr))"><i style="grid-column:1 / -1">a</i></div>`,
			`<div style="display: grid; grid-template-columns: repeat(2, minmax(0,1fr))"><i style="grid-column: 1 / -1">a</i></div>`,
		},
	} {
		if es := sanearParaPantalla(c[0], medioLectura{ancho: 600}); es != c[1] {
			t.Errorf("%s\n  da  %s\n  y es %s", c[0], es, c[1])
		}
	}
	if es := SanearHTMLLectura(`<div style="display:flex;gap:8px"><i style="flex:1">a</i></div>`); strings.Contains(es, "gap") || strings.Contains(es, "flex: 1") {
		t.Errorf("en el papel queda %s", es)
	}
}
