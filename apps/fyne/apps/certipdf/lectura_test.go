// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ---- 14. Leer en voz alta ----

// vozDePrueba sustituye al sistema: apunta lo que se le manda decir y acaba cuando se le dice.
type vozDePrueba struct {
	dicho    []string
	con      []float64
	quien    []string
	idiomas  []string
	calladas int
	fin      func()
}

func ponerVozDePrueba(t *testing.T, voces ...string) *vozDePrueba {
	t.Helper()
	v := &vozDePrueba{}
	a, b, c := lectura.HablarCon, lectura.Voces, lectura.FraseImposible
	t.Cleanup(func() { lectura.HablarCon, lectura.Voces, lectura.FraseImposible = a, b, c })
	lectura.HablarCon = func(texto, idioma, nombre string, velocidad float64, fin func()) (func(), error) {
		v.idiomas = append(v.idiomas, idioma)
		v.dicho, v.con, v.quien, v.fin = append(v.dicho, texto), append(v.con, velocidad), append(v.quien, nombre), fin
		return func() { v.calladas++ }, nil
	}
	lectura.Voces = func(string) []string { return voces }
	lectura.FraseImposible = 0 // aquí ninguna tarda lo que tarda una voz
	return v
}

func conVoces(p *Pantalla) bool { _, _, seSabe := p.lee.Quien(); return seSabe }

func TestLaLecturaSePausaYSigueYElVisorVaConElla(t *testing.T) {
	v := ponerVozDePrueba(t, "Mónica", "Jorge")
	a := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "Una frase corta."), func(p *Pantalla) { p.Almacen = a })
	p.leer()
	hasta(t, func() bool { return len(v.dicho) == 1 && conVoces(p) })
	v.fin()
	if len(v.dicho) != 2 || p.PaginaActual != 2 {
		t.Fatalf("tras la primera página ha dicho %q y se ve la %d", v.dicho, p.PaginaActual)
	}
	p.lee.Pausar(true)
	v.fin() // callarla también avisa de que ha acabado
	if v.calladas != 1 || len(v.dicho) != 2 || !p.lee.EnPausa() || p.franjaLectura() == nil {
		t.Errorf("en pausa ha callado %d veces y dicho %q", v.calladas, v.dicho)
	}
	p.lee.Pausar(false)
	if len(v.dicho) != 3 || v.dicho[2] != v.dicho[1] {
		t.Errorf("al seguir no repite la frase: %q", v.dicho)
	}
	p.lee.Ajustar(lectura.Ajustes{Velocidad: 1.5, Voz: "Jorge"})
	if v.con[len(v.con)-1] != 1.5 || v.quien[len(v.quien)-1] != "Jorge" || a[claveVoz] != `{"velocidad":1.5,"voz":"Jorge"}` {
		t.Errorf("lee a %v con %q y guarda %s", v.con, v.quien, a[claveVoz])
	}
	v.fin()
	v.fin()
	if p.lee.EnMarcha() || p.barra.Leyendo || p.franjaLectura() != nil {
		t.Error("al acabar el documento la lectura sigue en marcha")
	}
	// La próxima vez, con la misma voz.
	p.leer()
	hasta(t, func() bool { return len(v.quien) == 6 })
	if v.quien[5] != "Jorge" || v.con[5] != 1.5 {
		t.Errorf("la siguiente lectura va con %q a %v", v.quien[5], v.con[5])
	}
	p.dejarDocumento()
}

// Con una voz del idioma que declara el documento, aunque haya que preguntar antes si la hay; sin
// ninguna, con una de la interfaz, y se dice.
func TestSeLeeEnElIdiomaDelDocumento(t *testing.T) {
	hay := map[string][]string{"es": {"Mónica", "Jorge"}, "de-DE": {"Anna", "Markus"}}
	v := ponerVozDePrueba(t)
	lectura.Voces = func(i string) []string { return hay[i] }
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "Una frase corta."), func(p *Pantalla) {
		p.Almacen = memoriaDePrueba{claveVoz: `{"velocidad":1,"voz":"Jorge"}`}
	})
	for _, c := range []struct {
		declara, idioma, quien string
		voces                  []string
		falta                  bool
	}{
		{"", "es", "Jorge", hay["es"], false},
		// La de siempre no lee en otro idioma.
		{"de_DE", "de-DE", "", hay["de-DE"], false},
		{"ga", "es", "Jorge", hay["es"], true},
		{"x-none", "es", "Jorge", hay["es"], false},
	} {
		p.Contenido.Huella.Idioma = c.declara
		n := len(v.dicho)
		p.leer()
		hasta(t, func() bool { return len(v.dicho) > n && conVoces(p) })
		voces, falta, _ := p.lee.Quien()
		if v.idiomas[n] != c.idioma || v.quien[n] != c.quien || !slices.Equal(voces, c.voces) || falta != c.falta {
			t.Errorf("%q: lee en %q con %q, de %q", c.declara, v.idiomas[n], v.quien[n], voces)
		}
		if dice := p.franjaLectura().(*franja).texto; strings.Contains(dice, p.tv("pdf.speak.noVoice", i18n.Vars{"language": "Gaeilge"})) != c.falta {
			t.Errorf("%q: la franja dice %q", c.declara, dice)
		}
		p.Callar()
	}
}

// Una voz que acaba nada más empezar no está hablando: se para en vez de pasar el
// documento entero de golpe.
func TestUnaVozQueNoSuenaSePara(t *testing.T) {
	v := ponerVozDePrueba(t)
	lectura.FraseImposible = time.Minute
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(8, "Una frase corta."))
	p.leer()
	hasta(t, func() bool { return len(v.dicho) > 0 })
	for range 5 {
		if p.lee.EnMarcha() {
			v.fin()
		}
	}
	if p.lee.EnMarcha() || p.Aviso != p.t("pdf.speak.unsupported") || p.PaginaActual > 3 {
		t.Errorf("va por la %d y dice %q", p.PaginaActual, p.Aviso)
	}
}

// ---- 7. Los sellos ----

func TestElSelloLlevaFechaYNombreYSeRecuerda(t *testing.T) {
	a := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"), func(p *Pantalla) { p.Almacen, p.Autor = a, "Ada Lovelace" })
	var puesto string
	pedir := func() *dialogoSello {
		p.pedirSello(func(s selloPropio) { puesto = s.Texto })
		d := &dialogoSello{
			dialogoDePaginas: dialogoDePaginas{a: p.dialogo}, listo: func(s selloPropio) { puesto = s.Texto },
			ahora: time.Date(2026, 3, 9, 12, 5, 0, 0, time.UTC),
		}
		d.preparar()
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
		return d
	}
	// La muestra es lo último que se ve encima de los botones: un párrafo por renglón.
	muestra := func() (renglones []string) {
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Parrafo); ok {
				renglones = append(renglones, x.Texto)
			}
		})
		return renglones[max(0, len(renglones)-3):]
	}
	d := pedir()
	d.texto.PonerTexto(" \n ")
	d.poner()
	if puesto != "" || !p.dialogo.abierto() {
		t.Fatal("sin texto se pone")
	}
	d.texto.PonerTexto("  Recibido  \n[N.º de entrada]")
	d.con, d.recordar = selloPropio{Fecha: true, Hora: true, Nombre: true}, true
	p.dialogo.rehacer()
	debajo := "Ada Lovelace · 9 mar 2026 · 12:05"
	if s := muestra(); !slices.Equal(s, []string{"Recibido", "[N.º de entrada]", debajo}) {
		t.Errorf("la muestra dice %q", s)
	}
	d.poner()
	if puesto != "" || !p.dialogo.abierto() {
		t.Fatal("se pone sin contestar lo que pregunta")
	}
	entradaLlamada(objetosDe(w.Canvas().Overlays().Top()), "N.º de entrada").PonerTexto("1234")
	if s := muestra(); !slices.Equal(s, []string{"Recibido", "1234", debajo}) {
		t.Errorf("contestado, la muestra dice %q", s)
	}
	d.poner()
	if puesto != "Recibido\n1234\n"+debajo || p.dialogo != nil {
		t.Errorf("se pone %q", puesto)
	}
	if a[claveSellos] != `[{"texto":"Recibido\n[N.º de entrada]","fecha":true,"hora":true,"nombre":true}]` {
		t.Errorf("se guarda %s", a[claveSellos])
	}
	// El guardado vuelve con todo lo suyo menos lo contestado, y va derecho a preguntarlo.
	d = pedir()
	pulsarElDe(t, w, "Recibido [N.º de entrada]")
	campo := entradaLlamada(objetosDe(w.Canvas().Overlays().Top()), "N.º de entrada")
	if d.con != p.sellosPropios()[0] || campo.Texto() != "" || w.Canvas().Focused() != fyne.Focusable(campo) {
		t.Errorf("el guardado vuelve como %+v, y pregunta %q", d.con, campo.Texto())
	}
	// Uno de los de siempre no quita la fecha, ni sale dos veces por estar también guardado. Sin
	// pedirlo no se recuerda nada.
	entero := d.con
	p.ponerSellosPropios([]selloPropio{{Texto: p.t("pdf.stamp.paid")}, {Texto: "Uno"}, {Texto: "Dos"}})
	antes := a[claveSellos]
	p.dialogo.rehacer()
	pagado := p.t("pdf.stamp.paid")
	n := len(accionesDe(objetosDe(p.dialogo.cuerpo))[pagado])
	pulsarElDe(t, w, pagado)
	entero.Texto = pagado
	if d.con != entero || n != 1 {
		t.Errorf("sale %d veces, y queda %+v", n, d.con)
	}
	fichas := accionesDe(objetosDe(p.dialogo.cuerpo))
	if fichas[pagado][0].Fondo != "selected" || fichas["Uno"][0].Fondo == "selected" {
		t.Error("no se ve cuál está elegido")
	}
	d.poner()
	if a[claveSellos] != antes {
		t.Errorf("sin pedirlo se guarda %s", a[claveSellos])
	}
	// Se olvida el que se dice.
	d = pedir()
	d.texto.PonerTexto(" ")
	if !p.dialogo.botonAplicar.Inerte {
		t.Error("sin texto se ofrece ponerlo")
	}
	iconoDe(t, p.dialogo, p.tv("pdf.stamp.forget", i18n.Vars{"name": "Uno"})).Tapped(nil)
	if len(p.sellosPropios()) != 2 || p.sellosPropios()[1].Texto != "Dos" {
		t.Errorf("quedan %+v", p.sellosPropios())
	}
	p.ponerSellosPropios(nil)
	if a[claveSellos] != "" {
		t.Error("al olvidar el último queda algo escrito")
	}
	p.dialogo.cerrar()
}

// «Añadir una pregunta» la pone donde está el cursor, con el nombre elegido para escribir otro.
// Lo que se escribe no pasa de lo que cabe en un sello.
func TestElSelloQuePregunta(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.pedirSello(func(selloPropio) {})
	var area *ui.AreaTexto
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.AreaTexto); ok {
			area = e
		}
	})
	anadir := botonDeDialogo(t, w.Canvas().Overlays().Top(), p.t("pdf.stamp.addField"))
	w.Canvas().Unfocus()
	anadir.Tapped(nil)
	if area.Texto() != p.t("pdf.stamp.default")+"["+p.t("pdf.stamp.fieldName")+"]" || w.Canvas().Focused() != fyne.Focusable(area) {
		t.Errorf("queda %q", area.Texto())
	}
	for _, r := range "Nº" {
		area.TypedRune(r)
	}
	if area.Texto() != p.t("pdf.stamp.default")+"[Nº]" {
		t.Errorf("al escribir su nombre queda %q", area.Texto())
	}
	if entradaLlamada(objetosDe(p.dialogo.cuerpo), "Nº") == nil {
		t.Error("no se pregunta lo que se acaba de escribir")
	}
	// Con algo elegido, eso es lo que se pregunta.
	area.TypedShortcut(&fyne.ShortcutSelectAll{})
	area.Pegar("Recibido")
	area.TypedShortcut(&fyne.ShortcutSelectAll{})
	anadir.Tapped(nil)
	if area.Texto() != "[Recibido]" || area.SelectedText() != "Recibido" {
		t.Errorf("de lo elegido queda %q, con %q elegido", area.Texto(), area.SelectedText())
	}
	// Al elegir otro, el cursor queda detrás, también con varios renglones.
	p.ponerSellosPropios([]selloPropio{{Texto: "Visto\nPor "}})
	p.dialogo.rehacer()
	pulsarElDe(t, w, "Visto Por ")
	anadir = botonDeDialogo(t, w.Canvas().Overlays().Top(), p.t("pdf.stamp.addField"))
	anadir.Tapped(nil)
	if area.Texto() != "Visto\nPor ["+p.t("pdf.stamp.fieldName")+"]" {
		t.Errorf("detrás del elegido queda %q", area.Texto())
	}
	area.PonerTexto(strings.Repeat("ñ", 200))
	if n := len([]rune(area.Texto())); n != largoDeSello {
		t.Errorf("deja escribir %d letras", n)
	}
}

// Con la herramienta, el sello elegido acaba en el documento.
func TestElSelloElegidoQuedaEnElPDF(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.anotacionDeCaja(Sello, 0, Rect{50, 50, 200, 100}, ColorARGB("#ff0000"), 1, p.comentar)
	pulsarElDe(t, w, p.t("pdf.stamp.paid"))
	pulsarElDe(t, w, p.t("pdf.stamp.place"))
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 })
}

// Uno que es una imagen: el fichero se encoge y se endereza, se llama como él y acaba en el
// documento con ese nombre, sin deformarse.
func TestElSelloQueEsUnaImagen(t *testing.T) {
	a := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"), func(p *Pantalla) { p.Almacen = a })
	var foto bytes.Buffer
	if err := png.Encode(&foto, image.NewGray(image.Rect(0, 0, 2400, 600))); err != nil {
		t.Fatal(err)
	}
	nombre, datos := "Cuño de la oficina.v2.png", foto.Bytes()
	defer func(f func(string, func(string, []byte, error))) { elegirImagenDeSello = f }(elegirImagenDeSello)
	elegirImagenDeSello = func(_ string, listo func(string, []byte, error)) { listo(nombre, datos, nil) }
	capa := func() fyne.CanvasObject { return w.Canvas().Overlays().Top() }
	usar := func() { botonDeDialogo(t, capa(), p.t("pdf.stamp.useImage")).Tapped(nil) }
	muestra := func() (img image.Image) {
		todos(capa(), func(o fyne.CanvasObject) {
			if x, ok := o.(*canvas.Image); ok && x.Image != nil && x.Image.Bounds().Dx() > 1000 {
				img = x.Image
			}
		})
		return img
	}
	area := func() (hay bool) {
		todos(capa(), func(o fyne.CanvasObject) {
			_, es := o.(*ui.AreaTexto)
			hay = hay || es
		})
		return hay
	}

	p.anotacionDeCaja(Sello, 0, Rect{50, 50, 250, 250}, ColorARGB("#ff0000"), 1, p.comentar)
	if muestra() != nil || !area() {
		t.Fatal("de entrada no es de letras")
	}
	usar()
	hasta(t, func() bool { return muestra() != nil })
	if b := muestra().Bounds(); b.Dx() != 1200 || b.Dy() != 300 || area() {
		t.Errorf("se enseña de %v, y el texto sigue: %v", b, area())
	}
	campo := entradaLlamada(objetosDe(capa()), p.t("common.name"))
	if campo.Texto() != "Cuño de la oficina.v2" {
		t.Errorf("se llama %q", campo.Texto())
	}
	campo.PonerTexto("  ")
	if !p.dialogo.botonAplicar.Inerte {
		t.Error("sin nombre se ofrece ponerlo")
	}
	campo.PonerTexto(" Cuño [2] ")
	p.dialogo.rehacer()
	todos(capa(), func(o fyne.CanvasObject) {
		if x, ok := o.(*casillaNativa); ok && x.rotulo == p.t("pdf.stamp.remember") {
			x.AlCambiar(true)
		}
	})
	pulsarElDe(t, w, p.t("pdf.stamp.place"))
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	puesto := p.Contenido.Anotaciones[0]
	if puesto.Texto != "Cuño [2]" || puesto.Tipo != "Stamp" || !casiRect(puesto.Rect, Rect{50, 125, 250, 175}) {
		t.Errorf("queda %+v", puesto)
	}
	if s := p.sellosPropios(); len(s) != 1 || s[0].Texto != "Cuño [2]" || !strings.HasPrefix(s[0].Imagen, "data:image/") {
		t.Fatalf("se recuerdan %d", len(s))
	}

	// El recordado vuelve entero, y uno de los de siempre vuelve a ser de letras.
	p.pedirSello(func(selloPropio) {})
	pulsarElDe(t, w, "Cuño [2]")
	if muestra() == nil || area() {
		t.Error("el recordado no vuelve con su imagen")
	}
	pulsarElDe(t, w, p.t("pdf.stamp.paid"))
	if muestra() != nil || !area() {
		t.Error("uno de letras sigue con la imagen")
	}
	// Una que no se deja leer se dice, y se sigue con lo que había.
	datos = []byte("no es una imagen")
	usar()
	hasta(t, func() (dicho bool) {
		todos(capa(), func(o fyne.CanvasObject) {
			x, es := o.(*ui.Parrafo)
			dicho = dicho || es && x.Texto == p.t("watermark.image.readError")
		})
		return dicho
	})
	if muestra() != nil {
		t.Error("lo ilegible se enseña")
	}
	// Puede llamarse como uno de letras, y se olvida solo ella.
	pagado := p.t("pdf.stamp.paid")
	p.ponerSellosPropios([]selloPropio{{Texto: pagado}, {Texto: pagado, Imagen: "data:image/png;base64,iVBORw=="}})
	p.dialogo.rehacer()
	var salen []string
	todos(p.dialogo.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*Accion); ok && x.Texto == pagado {
			salen = append(salen, x.Fondo)
		}
	})
	if !slices.Equal(salen, []string{"selected", ""}) {
		t.Errorf("salen %q", salen)
	}
	iconoDe(t, p.dialogo, p.tv("pdf.stamp.forget", i18n.Vars{"name": pagado})).Tapped(nil)
	if s := p.sellosPropios(); len(s) != 1 || s[0].Imagen != "" {
		t.Errorf("quedan %+v", s)
	}
	p.dialogo.cerrar()
}

// Una zona se resalta como el texto: con el color de su herramienta y dejando ver lo de debajo.
func TestResaltarUnaZona(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.barra.Herramienta = ResaltarZona
	p.anotacionDeCaja(ResaltarZona, 0, Rect{50, 50, 200, 150}, ColorARGB(ColoresAnotacion[0].Hex), 2, p.comentar)
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	if a := p.Contenido.Anotaciones[0]; a.Tipo != "Highlight" || a.Rect != (Rect{50, 50, 200, 150}) || opacidadDe(a) != 40 {
		t.Errorf("queda %+v", a)
	}
	// Mientras se arrastra se ve como va a quedar, sin borde.
	img := pintarPrevia(Gesto{Desde: [2]float64{10, 10}, Hasta: [2]float64{50, 50}}, ResaltarZona, color.NRGBA{R: 255, A: 255}, 2, 40, 40)
	if _, _, _, alfa := img.At(20, 20).RGBA(); alfa>>8 != 102 {
		t.Errorf("la previa tapa %d", alfa>>8)
	}
}

// ---- 8. Con qué se dibuja ----

func TestLaOpacidadElColorYElRellenoVanConLoQueSeDibuja(t *testing.T) {
	ts := trazos{}
	if a := ts.de(Resaltar).conEstilo(Resaltar, AnotacionNueva{Tipo: "resaltado"}); a.Opacidad != 0.4 || a.ColorInterior != nil {
		t.Errorf("de fábrica se resalta %+v", a)
	}
	if a := ts.de(Lapiz).conEstilo(Lapiz, AnotacionNueva{Tipo: "tinta"}); a.Opacidad != 1 {
		t.Errorf("de fábrica el lápiz va a %v", a.Opacidad)
	}
	e := estiloDeTrazo{opacidad: 55, relleno: "#00ff00"}
	for h, relleno := range map[Herramienta]bool{
		Rectangulo: true, Elipse: true, Poligono: true, Nube: true, TextoLibre: true, Llamada: true,
		Linea: false, Lapiz: false, Resaltar: false,
	} {
		if a := e.conEstilo(h, AnotacionNueva{}); (a.ColorInterior != nil) != relleno {
			t.Errorf("%s: relleno %v", h.clave(), a.ColorInterior)
		}
	}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.barra.Herramienta = Rectangulo
	p.barra.ponerTrazo(cambioDeTrazo{Opacidad: new(50), Relleno: new("#ffff00"), Color: new("#123456")})
	if hex, _ := p.tintaElegida(); hex != "#123456" {
		t.Errorf("se dibuja en %s", hex)
	}
	p.comentar([]AnotacionNueva{{Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Color: ColorARGB("#123456"), Grosor: 2}})
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	abierto(t, p)
	// Amarillo al 50 % sobre blanco, dentro del rectángulo.
	img := p.hojas[0].imagen
	k := float64(img.Bounds().Dx()) / p.Contenido.Paginas[0].Ancho
	r, g, b, _ := img.At(int(125*k), int((p.Contenido.Paginas[0].Alto-100)*k)).RGBA()
	if r>>8 < 250 || g>>8 < 250 || math.Abs(float64(b>>8)-128) > 4 {
		t.Errorf("dentro se ve %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

func TestElColorEscritoSeEntiende(t *testing.T) {
	for s, quiero := range map[string]string{"\t#22C55E\n": "#22c55e", "22c55e": "#22c55e", "": "", "#22c55": "", "rojo": "", "#22c55g": ""} {
		if got := colorEscrito(s); got != quiero {
			t.Errorf("%q es %q", s, got)
		}
	}
	vistos := map[string]bool{}
	for _, c := range coloresOfrecidos() {
		vistos[hexDe(c)] = true
	}
	if len(vistos) != 4*columnasDeColor {
		t.Errorf("de los %d colores, hay %d distintos", 4*columnasDeColor, len(vistos))
	}
}

// ---- 12. Presentar ----

func TestPresentarPasaDePaginaYVuelveDondeSeQueda(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(4, "texto"))
	p.irSinApuntar(2)
	p.ponerPapel(papelNoche)
	p.presentar()
	x := p.presenta
	if x == nil || x.n != 2 || !x.w.FullScreen() {
		t.Fatal("no se abre a pantalla completa por la página que se mira")
	}
	if !ventanas.LaPide("presentar-certipdf") {
		t.Error("presentando, la pantalla se puede apagar")
	}
	x.w.Resize(fyne.NewSize(1280, 720))
	hasta(t, func() bool { return x.dibujos[2] != nil && x.dibujos[3] != nil })
	if c := x.dibujos[2].At(3, 3); !slices.Equal(rgbDe(c), rgbDe(ColorPapel)) {
		t.Errorf("presentada sale con el papel de la vista: %v", c)
	}
	x.tecla(fyne.KeySpace)
	x.Tapped(nil)
	x.tecla(fyne.KeyRight)
	if x.n != 4 {
		t.Errorf("va por la %d", x.n)
	}
	x.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)})
	x.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)}) // el mismo gesto
	if x.n != 3 {
		t.Errorf("con la rueda va por la %d", x.n)
	}
	x.tecla(fyne.KeyEscape)
	if p.presenta != nil || p.PaginaActual != 3 {
		t.Errorf("al salir se está en la %d", p.PaginaActual)
	}
	if ventanas.LaPide("presentar-certipdf") {
		t.Error("al salir de presentar la pantalla sigue sin poder apagarse")
	}
	// Otro documento cierra la que haya.
	p.presentar()
	p.dejarDocumento()
	if p.presenta != nil {
		t.Error("sigue presentándose un documento cerrado")
	}
}

func rgbDe(c interface{ RGBA() (r, g, b, a uint32) }) []uint32 {
	r, g, b, _ := c.RGBA()
	return []uint32{r, g, b}
}

// Lo guardado que no se entiende no rompe nada.
func TestLoGuardadoRotoSeIgnora(t *testing.T) {
	a := memoriaDePrueba{claveModo: "violeta", claveVoz: "{", claveSellos: `{"a":1}`, claveSitios: `[{"documento":"opaco-1","pagina":-3}]`}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"), func(p *Pantalla) { p.Almacen = a })
	if p.papel != papelBlanco || len(p.sellosPropios()) != 0 || p.PaginaActual != 1 {
		t.Errorf("papel %d, sellos %v, página %d", p.papel, p.sellosPropios(), p.PaginaActual)
	}
}
