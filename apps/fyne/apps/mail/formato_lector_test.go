// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	pngenc "image/png"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// TestElLectorConFormatoBloqueaLasRemotas: con formato, el HTML saneado se pinta con
// la prosa de Notepads; las imágenes remotas no se piden hasta que la persona las deja
// ver, y entonces la tarjeta se rehace. Sin ConFormato, la misma tarjeta es de texto.
func TestElLectorConFormatoBloqueaLasRemotas(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	tr := traductor(t)
	l := NuevoLector(tr, "es")
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@ejemplo.eu", To: []string{"yo@ejemplo.eu"}})
	html := SanearHTML(`<p>Hola <b>Ana</b></p><img src="https://img.ejemplo.eu/a.png"><script>x()</script>`)
	l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{Texto: "Hola Ana", HTML: html, ConFormato: true}, true }

	sin := nuevaTarjetaMensaje(l, m, true)
	if sin.conFormato() != nil {
		t.Fatal("sin ConFormato la tarjeta debe seguir en texto")
	}

	var pedidas []string
	visibles := false
	l.Imagen = func(_ Mensaje, src string, remotas bool) image.Image {
		if remotas {
			pedidas = append(pedidas, src)
		}
		return nil
	}
	l.ImagenesVisibles = func(Mensaje) bool { return visibles }
	l.AlVerImagenes = func(Mensaje, bool) { visibles = true; l.VersionImagenes++ }
	c := nuevaTarjetaMensaje(l, m, true)
	f := c.conFormato()
	if f == nil || f.prosa == nil || !f.remotas || strings.Contains(html, "script") {
		t.Fatalf("formato: %+v · %s", f, html)
	}
	aviso, _, _, _, alto := c.medidaCuerpo(600)
	if len(aviso) == 0 || alto <= 0 || !strings.Contains(strings.Join(aviso, " "), "imágenes remotas") {
		t.Fatalf("aviso de imágenes bloqueadas: %q %v", aviso, alto)
	}
	f.prosa.AltoPara(500)
	if len(pedidas) != 0 {
		t.Fatalf("se pidieron remotas sin permiso: %v", pedidas)
	}
	f.ver.AlPulsar()
	f2 := c.conFormato()
	if f2 == f || f2.remotas {
		t.Fatal("tras «Mostrar imágenes» la tarjeta se rehace sin el aviso")
	}
	f2.prosa.AltoPara(500)
	if !slices.Contains(pedidas, "https://img.ejemplo.eu/a.png") {
		t.Fatalf("la imagen remota no se pidió: %v", pedidas)
	}
	if got := RemotasDe(html); len(got) != 1 {
		t.Fatalf("RemotasDe: %v", got)
	}
}

// TestSinServicioDeImagenesRemotasNoHayBoton: si el servicio no sabe traer imágenes
// remotas (`ImagenesRemotas`), el lector con formato dice que están bloqueadas pero no
// ofrece «Mostrar imágenes».
//
// VISTO EN ROJO (2026-12-05): ConFormato enganchaba siempre «Mostrar imágenes» y ningún
// servicio implementa `ImagenesRemotas`. Pulsarlo quitaba el aviso y no llegaba ninguna
// imagen. Y sin el botón, el aviso tampoco salía.
func TestSinServicioDeImagenesRemotasNoHayBoton(t *testing.T) {
	b, _ := buzonDePrueba(t, &servicioFalso{})
	b.ConFormato()
	l := b.P.Lector
	if l.Imagen == nil {
		t.Fatal("ConFormato no enciende el lector con formato")
	}
	if l.AlVerImagenes != nil || l.ImagenesVisibles != nil {
		t.Fatal("sin un servicio que traiga imágenes remotas, «Mostrar imágenes» no haría nada")
	}
	m := MensajeDe(api.MailMessage{ID: "m1", From: "boletin@ejemplo.eu", To: []string{"yo@ejemplo.eu"}})
	html := SanearHTML(`<p>Hola</p><img src="https://img.ejemplo.eu/a.png">`)
	l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{Texto: "Hola", HTML: html, ConFormato: true}, true }
	c := nuevaTarjetaMensaje(l, m, true)
	f := c.conFormato()
	if f == nil || f.prosa == nil {
		t.Fatal("el cuerpo con HTML no se pinta con formato")
	}
	if f.ver != nil || f.siempre != nil || slices.Contains(f.objetos(), nil) {
		t.Fatal("hay botones de «Mostrar imágenes» sin servicio que las traiga")
	}
	if aviso, _, _, _, _ := c.medidaCuerpo(600); !strings.Contains(strings.Join(aviso, " "), "imágenes remotas") {
		t.Fatalf("sin el botón, el aviso de las imágenes bloqueadas también falta: %q", aviso)
	}
}

// TestLaTarjetaDeInvitacion: con invitación, encima del cuerpo va su resumen y
// Sí/Quizá/No; contestar llama con el PARTSTAT.
func TestLaTarjetaDeInvitacion(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	tr := traductor(t)
	l := NuevoLector(tr, "es")
	m := MensajeDe(api.MailMessage{ID: "m1", From: "luis@ejemplo.eu"})
	l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{Texto: "Te invito."}, true }
	inv := &ResumenInvitacion{Resumen: "Revisión", Organizador: "luis@ejemplo.eu", Contestable: true}
	var dicho string
	l.Invitacion = func(Mensaje) (*ResumenInvitacion, string, bool, string) { return inv, dicho, false, "" }
	l.AlContestar = func(_ Mensaje, r string) { dicho = r }
	c := nuevaTarjetaMensaje(l, m, true)
	f := c.conFormato()
	if f == nil || f.invitacion == nil || f.prosa != nil {
		t.Fatalf("invitación: %+v", f)
	}
	_, lineas, _, _, alto := c.medidaCuerpo(600)
	if len(lineas) != 1 || alto < f.invitacion.MinSize().Height {
		t.Fatalf("el texto va debajo de la invitación: %v %v", lineas, alto)
	}
	l.AlContestar(m, "ACCEPTED")
	if dicho != "ACCEPTED" || c.conFormato() == f {
		t.Fatalf("contestar: %q", dicho)
	}
}

// TestLaCajaDeLaInvitacionComponeSuBorde: InvitacionCalendario.tsx (:89) es
// `border-border bg-surface-raised rounded-lg border p-4`; el borde se pinta sobre el
// propio `surface-raised`. A mano, desde colors.css, source-over en sRGB con el alfa del
// borde en un byte (.14 → 36/255 = .1412):
//
//	claro   relleno surface-raised (255,255,255); Chromium (255,255,255)
//	        borde   255 − .1412·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	                Chromium (221,223,224)
//	oscuro  relleno surface-raised #24292b (36,41,43); Chromium (36,41,43)
//	        borde   (36,41,43) + .1412·(193,194,193) = (63,25 68,39 70,25) → (63,68,70);
//	                Chromium (62,68,69)
//
// Medido en Chromium 158 (Playwright, deviceScaleFactor 1) con esas clases compiladas
// contra theme.css de este árbol, en el canto izquierdo a media altura y en el de arriba.
// Tolerancia, 4 sumando los tres canales.
//
// VISTO EN ROJO (2026-12-14, `go test -overlay` con el `canvas.Rectangle` y su trazo de
// antes): los cantos salen (238,239,240) y (46,51,53), el trazo centrado en el canto y a
// media fuerza, y a 8 del canto ya hay texto: el relleno era el `Padding` del tema y no
// el `p-4`.
func TestLaCajaDeLaInvitacionComponeSuBorde(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	t.Cleanup(func() { tema.Elegir("") })
	for _, caso := range []struct {
		tema           string
		relleno, borde [3]uint8
	}{
		{"claro", [3]uint8{255, 255, 255}, [3]uint8{221, 223, 224}},
		{"oscuro", [3]uint8{36, 41, 43}, [3]uint8{63, 68, 70}},
	} {
		tema.Elegir(caso.tema)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		l := NuevoLector(traductor(t), "es")
		m := MensajeDe(api.MailMessage{ID: "m1", From: "luis@ejemplo.eu"})
		l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{Texto: "Te invito."}, true }
		inv := &ResumenInvitacion{Resumen: "Revisión", Organizador: "luis@ejemplo.eu"}
		l.Invitacion = func(Mensaje) (*ResumenInvitacion, string, bool, string) { return inv, "", false, "" }
		f := nuevaTarjetaMensaje(l, m, true).conFormato()
		if f == nil || f.invitacion == nil {
			t.Fatal("sin invitación")
		}
		tam := fyne.NewSize(400, f.invitacion.MinSize().Height)
		// Detrás, el `surface` de la tarjeta del mensaje, que es lo que dejaría ver un
		// trazo a medias.
		w := test.NewWindow(container.NewStack(canvas.NewRectangle(tema.Color("surface", v)), container.NewWithoutLayout(f.invitacion)))
		w.SetPadded(false)
		w.Resize(tam)
		f.invitacion.Move(fyne.NewPos(0, 0))
		f.invitacion.Resize(tam)
		img := w.Canvas().Capture()
		w.Close()
		escala := float32(img.Bounds().Dx()) / tam.Width
		for _, p := range []struct {
			que  string
			x, y float32
			rgb  [3]uint8
		}{
			{"el relleno", 8, tam.Height / 2, caso.relleno}, // dentro del `p-4`, sin texto
			{"el canto izquierdo", 0, tam.Height / 2, caso.borde},
			{"el canto de arriba", tam.Width / 2, 0, caso.borde},
		} {
			c := color.NRGBAModel.Convert(img.At(int(p.x*escala), int(p.y*escala))).(color.NRGBA)
			dif := func(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
			if dif(c.R, p.rgb[0])+dif(c.G, p.rgb[1])+dif(c.B, p.rgb[2]) > 4 {
				t.Errorf("%s: %s en (%g,%g) pinta (%d,%d,%d); la web (%d,%d,%d)", caso.tema, p.que, p.x, p.y, c.R, c.G, c.B, p.rgb[0], p.rgb[1], p.rgb[2])
			}
		}
	}
}

// TestElCodigoDeUnCorreoLeDaLaRuedaVerticalAlHilo: un `<pre>` largo de un correo se
// desplaza de lado (notes.Prosa); la rueda vertical que cae encima es del hilo, y en el
// redactor, del cuerpo. Sin eso, encima de un bloque de código la rueda lo corría de lado
// y el hilo dejaba de bajar.
// VISTO EN ROJO sin darle a la prosa el desplazador del hilo y sin darle al editor el del
// cuerpo.
func TestElCodigoDeUnCorreoLeDaLaRuedaVerticalAlHilo(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	l := NuevoLector(traductor(t), "es")
	w := test.NewWindow(l)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 700))
	m := MensajeDe(api.MailMessage{ID: "m1", From: "dev@ejemplo.eu"})
	html := SanearHTML(`<pre>` + strings.Repeat("git diff --stat ", 40) + `</pre>`)
	l.Cuerpo = func(string) (Cuerpo, bool) { return Cuerpo{HTML: html, ConFormato: true}, true }
	l.Imagen = func(Mensaje, string, bool) image.Image { return nil }
	f := nuevaTarjetaMensaje(l, m, true).conFormato()
	if f == nil || f.prosa == nil || f.prosa.Pagina == nil || f.prosa.Pagina() != l.desplaza || l.desplaza == nil {
		t.Fatal("la prosa del correo no le pasa la rueda vertical al hilo")
	}

	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Con código", Cuerpo: strings.Repeat("una línea\n", 60)})
	rd := b.redaccion
	if rd.r.rico.Pagina == nil || rd.r.rico.Pagina() != rd.r.cuerpo || rd.r.cuerpo == nil {
		t.Fatal("el editor del redactor no le pasa la rueda vertical al cuerpo")
	}
	// Con el texto entero a la vista ahí no queda nada que desplazar: es del diálogo.
	rd.d.Cerrar()
	b.redaccion = nil
	b.abrirRedactor(Borrador{Para: "grace@example.org", Asunto: "Con código"})
	if rd = b.redaccion; rd.r.rico.Pagina() != rd.d.Desplazador() {
		t.Error("con un texto corto, la rueda vertical no pasa al diálogo")
	}
}

type proveedorImagenesFalso struct {
	datos     map[string][]byte
	confiados map[string]bool
}

func (p *proveedorImagenesFalso) ImagenRemota(_ context.Context, d string) ([]byte, error) {
	return p.datos[d], nil
}

func (p *proveedorImagenesFalso) RemitenteConfiado(_ context.Context, d string) bool {
	return p.confiados[d]
}

func (p *proveedorImagenesFalso) ConfiarRemitente(_ context.Context, d string) error {
	if p.confiados == nil {
		p.confiados = map[string]bool{}
	}
	p.confiados[d] = true
	return nil
}

// TestSanearHTMLLecturaIncrustaEstilosEImagenes: el saneador de lectura incrusta reglas
// de `<style>`, traduce `bgcolor`/`<font>`/`<center>` y color sólido de `background:`,
// omite preheaders ocultos, promueve `http://` a `https://` y conserva `data:image/*`
// rasterizadas descartando SVG y `<script>`.
func TestSanearHTMLLecturaIncrustaEstilosEImagenes(t *testing.T) {
	var png bytes.Buffer
	_ = pngenc.Encode(&png, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	dataPNG := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png.Bytes())
	crudo := `<!doctype html><html><head><style>` +
		`.cta { background: #16734d; color: #ffffff !important; font-weight: bold; text-decoration: none; }` +
		`.oculto { display: none; }` +
		`</style></head><body bgcolor="f4f4f4">` +
		`<div class="oculto">Preheader invisible</div>` +
		`<center><font color="navy" size="5">Título</font></center>` +
		`<a class="cta" href="https://sytue.eu">Abrir</a>` +
		`<img src="http://cdn.ejemplo.eu/banner.jpg"><img src="` + dataPNG + `"><img src="data:image/svg+xml;base64,PHN2Zz4=">` +
		`<script>alert(1)</script></body></html>`
	out := SanearHTMLLectura(crudo)
	for _, quiero := range []string{
		"background-color: #f4f4f4",
		"text-align: center",
		"color: navy",
		"font-size: 24px",
		"background-color: #16734d",
		"color: #ffffff",
		"font-weight: bold",
		"text-decoration: none",
		`src="https://cdn.ejemplo.eu/banner.jpg"`,
		dataPNG,
	} {
		if !strings.Contains(out, quiero) {
			t.Errorf("SanearHTMLLectura omitió %q:\n%s", quiero, out)
		}
	}
	for _, fuera := range []string{"Preheader invisible", "svg+xml", "script", "alert(1)"} {
		if strings.Contains(out, fuera) {
			t.Errorf("SanearHTMLLectura dejó %q:\n%s", fuera, out)
		}
	}

	// `imagenDe` decodifica CID sin distinguir mayúsculas/RFC 2392 y `data:image/png`.
	b, _ := buzonDePrueba(t, &servicioFalso{})
	b.ConFormato().ConImagenesRemotas(&proveedorImagenesFalso{})
	if b.P.Lector.AlVerImagenes == nil {
		t.Fatal("ConImagenesRemotas no habilitó «Mostrar imágenes»")
	}
	m := MensajeDe(api.MailMessage{ID: "m-img", From: "news@ejemplo.eu"})
	b.cuerpos[m.ID] = Cuerpo{Adjuntos: []eml.Adjunto{{CID: "logo@ejemplo.eu", Tipo: "image/png", Datos: png.Bytes()}}}
	if b.imagenDe(m, "CID:logo%40ejemplo.eu", false) == nil {
		t.Fatal("imagenDe no resolvió CID en mayúsculas y percent-encoded")
	}
	if b.imagenDe(m, dataPNG, false) == nil {
		t.Fatal("imagenDe no decodificó data:image/png")
	}
}

// TestBoletinComercialEnFyne cubre un boletín comercial real (estilo Zalando) en Fyne:
// `@media only screen`, clases múltiples (`.btn.primary`), hijo directo (`>`), `:link`,
// `background:` con color de respaldo + `url(...)`, atajo `font:`, preheaders ocultos,
// píxel espía 1×1 descartado, imagen `//` y `srcset` con comas de CDN, herencia hacia
// tablas anidadas sin rejilla forzada y filtrado de imágenes `cid:` del pie de adjuntos.
func TestBoletinComercialEnFyne(t *testing.T) {
	crudo := `<!doctype html><html><head><style>` +
		`@media only screen { .btn.primary { background: #ff6900 url(https://cdn.ejemplo.eu/grad.png) no-repeat; color: #ffffff; } }` +
		`table.hero > tbody > tr > td { font: bold 18px/24px Arial, sans-serif; color: #ffffff; }` +
		`a.cta:link { text-decoration: none; }` +
		`</style></head><body bgcolor="#eeeeee" style="color: #222222">` +
		`<div style="max-height:0px; overflow:hidden; opacity:0">Preheader invisible 1</div>` +
		`<span style="visibility:hidden">Preheader invisible 2</span>` +
		`<img src="https://clicks.ejemplo.eu/open.gif" width="1" height="1" alt="">` +
		`<table class="hero" width="100%" bgcolor="#111111"><tr><td align="center">` +
		`<table><tr><td>Renueva tu armario: hasta -50%</td></tr></table>` +
		`<img src="//img01.ztat.net/banner.jpg" width="600" height="300" alt="Campaña Zalando">` +
		`<img srcset="https://img01.ztat.net/w_600,q_auto,f_auto/look.jpg 600w, https://img01.ztat.net/w_1200,q_auto,f_auto/look.jpg 1200w" alt="Look">` +
		`<img src="cid:logo@zalando" alt="Zalando">` +
		`<a class="btn primary cta" href="https://clicks.ejemplo.eu/cta">Ver ofertas</a>` +
		`</td></tr></table></body></html>`

	out := SanearHTMLLectura(crudo)
	for _, quiero := range []string{
		`border="0"`,
		`background-color: #ff6900`,
		`font-weight: bold`,
		`font-size: 18px`,
		`text-decoration: none`,
		`src="https://img01.ztat.net/banner.jpg"`,
		`src="https://img01.ztat.net/w_600,q_auto,f_auto/look.jpg"`,
		`src="cid:logo@zalando"`,
		`Renueva tu armario: hasta -50%`,
	} {
		if !strings.Contains(out, quiero) {
			t.Errorf("SanearHTMLLectura omitió %q:\n%s", quiero, out)
		}
	}
	for _, fuera := range []string{"Preheader invisible 1", "Preheader invisible 2", "open.gif", "url("} {
		if strings.Contains(out, fuera) {
			t.Errorf("SanearHTMLLectura dejó %q:\n%s", fuera, out)
		}
	}
	remotas := RemotasDe(out)
	if len(remotas) != 2 {
		t.Fatalf("RemotasDe = %v; esperaba solo las 2 imágenes visibles (sin píxel 1×1)", remotas)
	}

	// Un HTML con solo preheader oculto no debe sustituir al texto plano por un cuerpo vacío.
	soloOculto := SanearHTMLLectura(`<div style="display:none">solo preheader</div>`)
	if tieneContenidoVisibleHTML(soloOculto) {
		t.Fatalf("HTML sin contenido visible debería devolver false: %q", soloOculto)
	}

	// Las imágenes inline `cid:` ya mostradas en el HTML no se duplican en el pie de adjuntos.
	adjuntos := []eml.Adjunto{
		{Nombre: "logo.png", Tipo: "image/png", CID: "logo@zalando", Inline: true, Datos: []byte("png")},
		{Nombre: "cupon.pdf", Tipo: "application/pdf", Datos: []byte("pdf")},
	}
	vis := VisiblesEnHTML(adjuntos, out)
	if len(vis) != 1 || vis[0].Nombre != "cupon.pdf" || vis[0].Indice != 1 {
		t.Fatalf("VisiblesEnHTML = %+v; esperaba solo cupon.pdf en índice 1", vis)
	}
}

type invitacionesFalsas struct{ leidas []string }

func (f *invitacionesFalsas) LeerInvitacion(_ context.Context, id string) (ResumenInvitacion, bool, error) {
	f.leidas = append(f.leidas, id)
	return ResumenInvitacion{Resumen: "Revisión", Organizador: "luis@ejemplo.eu", Contestable: true}, true, nil
}

func (f *invitacionesFalsas) ContestarInvitacion(context.Context, string, string) (bool, error) {
	return true, nil
}

// VISTO EN ROJO: en spam salía la tarjeta, y de una cuenta externa se pedía al buzón de Sytue
// un mensaje que no es suyo. La web no la enseña en ninguno de los dos (`!externo && !enSpam`).
func TestLaInvitacionNiEnSpamNiEnUnaCuentaExterna(t *testing.T) {
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	inv := &invitacionesFalsas{}
	b.ConFormato().ConInvitaciones(inv)
	b.carpetas = []api.Mailbox{{ID: "in", Role: "inbox"}, {ID: "sp", Role: "junk"}}
	c := Cuerpo{Adjuntos: []eml.Adjunto{{Nombre: "invite.ics", Tipo: "text/calendar"}}}
	externo := idExterno(OrigenExterno{Cuenta: "gmail", Carpeta: "INBOX", ID: "m1"})
	b.conFormatoCuerpo("m1", c, "")
	b.conFormatoCuerpo(externo, c, "")
	if !slices.Equal(inv.leidas, []string{"m1"}) {
		t.Errorf("se leyeron %q", inv.leidas)
	}
	for carpeta, quiero := range map[string]bool{"in": true, "sp": false} {
		b.carpetaID = carpeta
		if r, _, _, _ := b.invitacionDe(Mensaje{ID: "m1"}); (r != nil) != quiero {
			t.Errorf("en %s: %+v", carpeta, r)
		}
	}
}

// Un texto mandado fuera de la página con `position` no se ve en la web, y aquí tampoco; el que
// solo se mueve un poco se queda en su sitio.
//
// VISTO EN ROJO: «preheader» salía encima del correo.
func TestLoQueSeMandaFueraDeLaPaginaNoSeLee(t *testing.T) {
	const h = `<div style="position:absolute;left:-9999px">preheader</div><span style="position:fixed;top:-999em">otro</span>` +
		`<div style="left:-9999px">sin mover</div><div style="position:relative;left:-4px;top:-900%">visible</div>`
	const quiero = `<div>sin mover</div><div>visible</div>`
	if es := sanearParaPantalla(h, medioLectura{ancho: 600}); es != quiero {
		t.Errorf("queda %s", es)
	}
	if es := SanearHTMLLectura(h); es != quiero {
		t.Errorf("en el papel queda %s", es)
	}
}
