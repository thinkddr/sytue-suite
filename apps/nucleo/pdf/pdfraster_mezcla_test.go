// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"testing"
)

// Un rectángulo fundido sobre otro negro: la mitad izquierda cae sobre el negro
// y la derecha sobre lo que no se ha pintado. En «normal» el de encima tapa al de
// debajo, que es lo que hacía el PNG con un subrayado (/Highlight en /Multiply):
// borraba la letra. Sobre lo no pintado, cada modo deja el color tal cual: la
// página se compone sobre transparente y el papel se pone al final, como en
// Acrobat y Poppler (con «Diferencia» sobre el papel, la figura no sale
// invertida).
func TestModosDeFusionEnPNG(t *testing.T) {
	amarillo := color.RGBA{255, 255, 0, 255}
	rojo := color.RGBA{255, 0, 0, 255}
	casos := []struct {
		modo, color string
		sobreNegro  color.RGBA
		sobreNada   color.RGBA
	}{
		// Amarillo multiplicado: el negro sigue negro.
		{"Multiply", "1 1 0 rg", color.RGBA{0, 0, 0, 255}, amarillo},
		// Trama: el negro toma el color.
		{"Screen", "1 1 0 rg", amarillo, amarillo},
		// Diferencia: |negro − amarillo| = amarillo.
		{"Difference", "1 1 0 rg", amarillo, amarillo},
		// Aclarar: el máximo, canal a canal.
		{"Lighten", "1 1 0 rg", amarillo, amarillo},
		// Color (no separable): tono del rojo con la luminosidad de debajo; sobre
		// el negro sale negro.
		{"Color", "1 0 0 rg", color.RGBA{0, 0, 0, 255}, rojo},
		// Un modo desconocido es «normal» (§11.3.5): pinta tal cual.
		{"Inventado", "1 0 0 rg", rojo, rojo},
	}
	for _, c := range casos {
		t.Run(c.modo, func(t *testing.T) {
			d, err := LeerPDF(pdfConContenido(t,
				"0 g 0 0 50 100 re f /G0 gs "+c.color+" 0 30 100 40 re f",
				`/Resources << /ExtGState << /G0 << /BM /`+c.modo+` >> >> >>`))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if p := img.RGBAAt(25, 50); !cercaRGBA(p, c.sobreNegro) {
				t.Errorf("sobre el negro: %v, se esperaba %v", p, c.sobreNegro)
			}
			if p := img.RGBAAt(75, 50); !cercaRGBA(p, c.sobreNada) {
				t.Errorf("sobre lo no pintado: %v, se esperaba %v", p, c.sobreNada)
			}
			// Fuera del rectángulo fundido no cambia nada.
			if p := img.RGBAAt(25, 10); !cercaRGBA(p, color.RGBA{0, 0, 0, 255}) {
				t.Errorf("el negro de fuera cambió: %v", p)
			}
			if p := img.RGBAAt(75, 10); !cercaRGBA(p, color.RGBA{255, 255, 255, 255}) {
				t.Errorf("el papel de fuera cambió: %v", p)
			}
		})
	}
}

func cercaRGBA(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 3 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

// Un grupo de transparencia se compone ENTERO (§11.4): con /ca 0,5, dos
// rectángulos opacos solapados dejan ver el papel a medias, y el de encima tapa
// al de debajo. Pintándolos uno a uno con la opacidad de fuera, como antes, el
// solape mezclaba los dos colores.
func TestGrupoDeTransparenciaConOpacidad(t *testing.T) {
	img := pintarConFormulario(t, "/GA gs /F0 Do", "/I false",
		"1 0 0 rg 0 0 60 100 re f 0 0 1 rg 40 0 60 100 re f")
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{127, 127, 255, 255}) {
		t.Errorf("solape: %v, se esperaba el azul a media opacidad", p)
	}
	if p := img.RGBAAt(20, 50); !cercaRGBA(p, color.RGBA{255, 127, 127, 255}) {
		t.Errorf("solo rojo: %v", p)
	}
}

// Dentro de un grupo AISLADO lo de debajo no existe: un /Multiply se funde con lo
// transparente y deja su color. En uno no aislado se funde con la página.
func TestGrupoAisladoNoVeLoDeDebajo(t *testing.T) {
	contenido := "/GM gs 1 1 0 rg 0 0 100 100 re f"
	img := pintarConFormulario(t, "0 g 0 0 100 100 re f /F0 Do", "/I true", contenido)
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{255, 255, 0, 255}) {
		t.Errorf("aislado: %v, se esperaba el amarillo", p)
	}
	img = pintarConFormulario(t, "0 g 0 0 100 100 re f /F0 Do", "/I false", contenido)
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{0, 0, 0, 255}) {
		t.Errorf("no aislado: %v, se esperaba el negro", p)
	}
}

// Un grupo no aislado con opacidad funde lo de dentro con la página y luego se
// mezcla a medias: amarillo en /Multiply sobre azul da negro, y a 0,5 queda un
// azul oscuro. Como si fuera aislado saldría gris.
func TestGrupoNoAisladoConOpacidadSeFundeConLaPagina(t *testing.T) {
	img := pintarConFormulario(t, "0 0 1 rg 0 0 100 100 re f /GA gs /F0 Do", "/I false",
		"/GM gs 1 1 0 rg 0 0 100 100 re f")
	if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{0, 0, 127, 255}) {
		t.Errorf("%v, se esperaba azul oscuro", p)
	}
}

// pintarConFormulario pinta una página cuyo /F0 es un formulario con /Group de
// transparencia. /GA pone /ca 0,5 y /GM el modo /Multiply.
func pintarConFormulario(t *testing.T, pagina, grupo, formulario string) *image.RGBA {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, pagina,
		`/Resources << /XObject << /F0 5 0 R >> /ExtGState << /GA << /ca 0.5 >> /GM << /BM /Multiply >> >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency "+grupo+" >> "+
			"/Resources << /ExtGState << /GM << /BM /Multiply >> >> >> /Length "+
			strconv.Itoa(len(formulario))+" >>\nstream\n"+formulario+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// En SVG, el grupo va en un <g> aislado con la opacidad de fuera, y lo de dentro
// sin ella: con `fill-opacity` en cada figura, el solape se oscurecería.
func TestGrupoDeTransparenciaEnSVG(t *testing.T) {
	contenido := "1 0 0 rg 0 0 60 100 re f"
	svg := renderizar(t, pdfConContenido(t, "/GA gs /F0 Do",
		`/Resources << /XObject << /F0 5 0 R >> /ExtGState << /GA << /ca 0.5 /BM /Multiply >> >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /I true >> /Length "+
			strconv.Itoa(len(contenido))+" >>\nstream\n"+contenido+"\nendstream"))
	if !strings.Contains(svg, `<g style="isolation:isolate;mix-blend-mode:multiply" opacity="0.5">`) {
		t.Errorf("falta el grupo aislado con opacidad y modo:\n%s", svg)
	}
	if dibujo := despuesDeDefs(svg); strings.Contains(dibujo, "fill-opacity") || strings.Count(dibujo, "mix-blend-mode") != 1 {
		t.Errorf("lo de dentro del grupo hereda la opacidad o el modo de fuera:\n%s", svg)
	}
}

// En un grupo de extracción (/K true, §11.4.6.3) cada objeto se compone con el
// fondo con el que empezó el grupo y sustituye a lo pintado donde cae: dos
// rectángulos al 50 % no se oscurecen al solaparse. Los colores son los de
// pdftocairo (Poppler con Cairo), que lo implementa; con Splash, que no, sale
// el solape mezclado, como con /K false.
func TestGrupoDeExclusion(t *testing.T) {
	rojo, solape := color.RGBA{255, 127, 127, 255}, color.RGBA{127, 127, 255, 255}
	mezclado := color.RGBA{127, 63, 191, 255}
	type punto struct {
		x, y int
		c    color.RGBA
	}
	casos := []struct {
		nombre, pagina, grupo, contenido string
		puntos                           []punto
		anidado                          string // lo que pinta /F1; vacío, dos rectángulos al 50 %
		grupoAnidado                     string // el /Group de /F1; vacío, aislado
	}{
		{
			"aislado", "/F0 Do", "/I true /K true",
			"/GA gs 1 0 0 rg 0 0 60 100 re f 0 0 1 rg 40 0 60 100 re f",
			[]punto{{50, 50, solape}, {20, 50, rojo}, {80, 50, solape}},
			"", "",
		},
		// En el píxel que el azul cubre a medias, la mitad es rojo y la otra mitad
		// el azul con su opacidad entera, no la de ese píxel: (191, 127, 191). El
		// azul es un pentágono y no un `re`, que se encajaría en píxeles enteros
		// como en PDFium (rectanguloAlPixel) y no dejaría ningún píxel a medias.
		{
			"borde a medio píxel", "/F0 Do", "/I true /K true",
			"/GA gs 1 0 0 rg 0 0 60 100 re f 0 0 1 rg 40.5 0 m 100.5 0 l 100.5 100 l 40.5 100 l 40.5 50 l h f",
			[]punto{{40, 50, color.RGBA{191, 127, 191, 255}}, {50, 50, solape}},
			"", "",
		},
		{
			"aislado sin extracción", "/F0 Do", "/I true /K false",
			"/GA gs 1 0 0 rg 0 0 60 100 re f 0 0 1 rg 40 0 60 100 re f",
			[]punto{{50, 50, mezclado}, {20, 50, rojo}},
			"", "",
		},
		// No aislado: el fondo inicial es la página verde, y el azul se compone
		// con ella y no con el negro que el grupo acaba de pintar.
		{
			"no aislado", "0 1 0 rg 0 0 100 100 re f /F0 Do", "/I false /K true",
			"0 g 0 0 100 100 re f /GA gs 0 0 1 rg 40 0 60 100 re f",
			[]punto{{70, 50, color.RGBA{0, 127, 127, 255}}, {20, 50, color.RGBA{0, 0, 0, 255}}},
			"", "",
		},
		{
			"no aislado sin extracción", "0 1 0 rg 0 0 100 100 re f /F0 Do", "/I false /K false",
			"0 g 0 0 100 100 re f /GA gs 0 0 1 rg 40 0 60 100 re f",
			[]punto{{70, 50, color.RGBA{0, 0, 127, 255}}},
			"", "",
		},
		// Un grupo dentro de uno de extracción es un solo objeto, y su forma es la
		// unión de las de lo que pinta, sin la opacidad: el amarillo desaparece
		// bajo todo él, también donde sus rectángulos al 50 % no se cruzan. Por el
		// alfa, ahí la forma saldría de 0,67 y quedaría amarillo.
		{
			"grupo anidado", "/F0 Do", "/I true /K true",
			"1 1 0 rg 0 0 100 100 re f /F1 Do",
			[]punto{{20, 75, rojo}, {50, 75, mezclado}, {90, 75, solape}, {50, 25, color.RGBA{255, 255, 0, 255}}},
			"", "",
		},
		// Lo mismo si el de dentro no es aislado: no ve el amarillo que acaba de
		// pintar el de extracción, sino su fondo inicial, y aun sin opacidad ni
		// modo se compone entero.
		{
			"grupo anidado no aislado", "/F0 Do", "/I true /K true",
			"1 1 0 rg 0 0 100 100 re f /F1 Do",
			[]punto{{20, 75, rojo}, {50, 75, mezclado}, {90, 75, solape}, {50, 25, color.RGBA{255, 255, 0, 255}}},
			"", "/I false",
		},
		// Dos veces el mismo grupo, que toma el color de fuera: el segundo, azul,
		// empieza a medio píxel, y en ese píxel su forma es 0,5 aunque el primero,
		// rojo, lo cubriera entero. Otra vez un pentágono, que no se encaja.
		{
			"dos grupos seguidos", "/F0 Do", "/I true /K true",
			"1 1 0 rg 0 0 100 100 re f 1 0 0 rg /F1 Do 0 0 1 rg q 1 0 0 1 50.5 0 cm /F1 Do Q",
			[]punto{{50, 75, color.RGBA{191, 127, 191, 255}}, {70, 75, solape}, {20, 75, rojo}},
			"/GA gs 0 0 m 100 0 l 100 50 l 0 50 l 0 25 l h f", "",
		},
		// Dentro de ese grupo, otro no aislado con opacidad, que se pinta sobre una
		// copia de lo de debajo: su forma son sus dos rectángulos, no su caja, y el
		// amarillo de entre ellos se queda.
		{
			"no aislado dentro del anidado", "/F0 Do", "/I true /K true",
			"1 1 0 rg 0 0 100 100 re f /F1 Do",
			[]punto{{15, 75, rojo}, {50, 75, color.RGBA{255, 255, 0, 255}}, {85, 75, solape}},
			"/GA gs /F2 Do", "",
		},
		// La máscara suave da opacidad, no forma (/AIS false): el azul enmascarado
		// a la mitad tapa igual el rojo opaco.
		{
			"máscara suave", "/F0 Do", "/I true /K true",
			"1 0 0 rg 0 0 60 100 re f /GS gs 0 0 1 rg 40 0 60 100 re f",
			[]punto{{50, 50, solape}, {20, 50, color.RGBA{255, 0, 0, 255}}},
			"", "",
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			anidado := c.anidado
			if anidado == "" {
				anidado = "/GA gs 1 0 0 rg 0 0 60 50 re f 0 0 1 rg 40 0 60 50 re f"
			}
			grupoAnidado := c.grupoAnidado
			if grupoAnidado == "" {
				grupoAnidado = "/I true"
			}
			mascara := "0.5 g 0 0 100 100 re f"
			separados := "1 0 0 rg 0 0 30 50 re f 0 0 1 rg 70 0 30 50 re f"
			d, err := LeerPDF(pdfConContenido(t, c.pagina,
				`/Resources << /XObject << /F0 5 0 R >> >>`,
				"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency "+c.grupo+" >> "+
					"/Resources << /XObject << /F1 6 0 R >> /ExtGState << /GA << /ca 0.5 >> "+
					"/GS << /SMask << /S /Luminosity /G 7 0 R >> >> >> >> /Length "+
					strconv.Itoa(len(c.contenido))+" >>\nstream\n"+c.contenido+"\nendstream",
				"<< /Type /XObject /Subtype /Form /BBox [-100 -100 200 200] /Group << /S /Transparency "+grupoAnidado+" >> "+
					"/Resources << /XObject << /F2 8 0 R >> /ExtGState << /GA << /ca 0.5 >> >> >> /Length "+
					strconv.Itoa(len(anidado))+" >>\nstream\n"+anidado+"\nendstream",
				"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /CS /DeviceGray >> /Length "+
					strconv.Itoa(len(mascara))+" >>\nstream\n"+mascara+"\nendstream",
				"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /I false >> /Length "+
					strconv.Itoa(len(separados))+" >>\nstream\n"+separados+"\nendstream"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range c.puntos {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.c) {
					t.Errorf("(%d, %d): %v, se esperaba %v", p.x, p.y, got, p.c)
				}
			}
		})
	}
}

// Un camino que se rellena y se traza con transparencia (`B`, `b*`) se compone
// como un grupo de extracción (§11.7.4.4): donde el trazo cae sobre el relleno,
// sale el trazo sobre lo de antes, no sobre el relleno. Rojo y azul al 50 % sobre
// verde: el borde es el azul sobre el verde, (0, 128, 127), como en PDFium; antes
// salía también el rojo, (63, 64, 127), como en Poppler. Con el trazo a /CA 0,
// PDFium ni lo pinta ni quita relleno.
func TestRellenoYTrazoTransparentesNoSeMezclan(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, gs, op string
		borde          color.RGBA
	}{
		{"B", "<< /CA 0.5 /ca 0.5 >>", "B", color.RGBA{0, 128, 127, 255}},
		{"b*", "<< /CA 0.5 /ca 0.5 >>", "b*", color.RGBA{0, 128, 127, 255}},
		{"trazo invisible", "<< /CA 0 /ca 1 >>", "B", color.RGBA{255, 0, 0, 255}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d, err := LeerPDF(pdfConContenido(t,
				"0 1 0 rg 0 0 100 100 re f /G0 gs 1 0 0 rg 0 0 1 RG 20 w 30 30 40 40 re "+c.op,
				"/Resources << /ExtGState << /G0 "+c.gs+" >> >>"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if p := img.RGBAAt(34, 50); !cercaRGBA(p, c.borde) {
				t.Errorf("borde sobre el relleno: %v, se esperaba %v", p, c.borde)
			}
			if c.gs == "<< /CA 0.5 /ca 0.5 >>" {
				if p := img.RGBAAt(25, 50); !cercaRGBA(p, c.borde) {
					t.Errorf("borde fuera del relleno: %v, se esperaba %v", p, c.borde)
				}
				if p := img.RGBAAt(50, 50); !cercaRGBA(p, color.RGBA{127, 128, 0, 255}) {
					t.Errorf("relleno: %v, se esperaba el rojo sobre el verde", p)
				}
			}
		})
	}
}

// En SVG, lo mismo es la opacidad de la figura entera: el trazo opaco dentro y
// el relleno con la proporción que le falta (0,3 / 0,6 = 0,5).
func TestRellenoYTrazoTransparentesEnSVG(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "/G0 gs 1 0 0 rg 0 0 1 RG 20 w 30 30 40 40 re B",
		"/Resources << /ExtGState << /G0 << /CA 0.6 /ca 0.3 >> >> >>"))
	if !strings.Contains(svg, `fill-opacity="0.5"`) || !strings.Contains(svg, `opacity="0.6"`) ||
		strings.Contains(svg, "stroke-opacity") {
		t.Errorf("el borde deja ver el relleno: %s", svg)
	}
}
