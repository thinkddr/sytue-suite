// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"math"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// `text-align: justify`, `letter-spacing` y `word-spacing` ponen cada palabra donde Chromium.
//
// VISTO EN ROJO: el texto justificado iba a la izquierda y las letras, juntas.
func TestElTextoSeparadoYJustificado(t *testing.T) {
	for _, c := range []casoMedido{
		{
			"justificado", 230, `<p style="text-align:justify;margin:0">Un párrafo con <b>negrita en medio</b> y un <a href="https://example.org/a">enlace</a> que da la vuelta y acaba aquí.</p>`,
			72, "Un 0 11.5, párrafo 24 11.5, con 78.2 11.5, negrita 108 11.5, en 163.6 11.5, medio 186.3 11.5, y 0 35.5, un 15.7 35.5, enlace 41 35.5, que 93.8 35.5, da 127.5 35.5, la 152.5 35.5, vuelta 172.8 35.5, y 222.5 35.5, acaba 0 59.5, aquí. 43.8 59.5",
		},
		{
			"con salto", 230, `<p style="text-align:justify;margin:0">Uno dos<br>tres cuatro cinco seis siete ocho nueve diez</p>`,
			72, "Uno 0 11.5, dos 30.6 11.5, tres 0 35.5, cuatro 32.8 35.5, cinco 82.5 35.5, seis 124.7 35.5, siete 157.8 35.5, ocho 197.1 35.5, nueve 0 59.5, diez 44.2 59.5",
		},
		{
			"sin blancos", 230, `<p style="text-align:justify;margin:0">otorrinolaringológicamente electroencefalografista</p>`,
			48, "otorrinolaringológicamente 0 11.5, electroencefalografista 0 35.5",
		},
		{
			"separadas", 230, `<div style="letter-spacing:4px">Rótulo <span style="letter-spacing:normal">junto</span> otro</div>`,
			24, "Rótulo 0 11.5, junto 75.6 11.5, otro 117.5 11.5",
		},
		{
			"apenas", 230, `<div style="letter-spacing:.2px">Un cuerpo de letra apenas separado que sigue</div>`,
			48, "Un 0 11.5, cuerpo 22.8 11.5, de 74.7 11.5, letra 95.8 11.5, apenas 131.5 11.5, separado 0 35.5, que 68.1 35.5, sigue 97.9 35.5",
		},
		{
			"apretadas", 230, `<div style="letter-spacing:-.05em;font-size:28px">Titular apretado</div>`,
			44.8, "Titular 0 21.5, apretado 77 21.5",
		},
		{
			"palabras", 230, `<div style="word-spacing:10px">Dos palabras&nbsp;más</div>`,
			24, "Dos 0 11.5, palabras 39.3 11.5, más 111.1 11.5",
		},
		{
			"al centro", 230, `<div style="text-align:center;letter-spacing:3px">Ver ahora</div>`,
			24, "Ver 69.3 11.5, ahora 107.3 11.5",
		},
	} {
		c.comprobar(t)
	}
}

// Lo que se pinta cae donde se mide, que es donde caen el cursor y la selección: letra a letra si
// se nota la separación, y si no, por palabras.
//
// VISTO EN ROJO con el trozo en un solo texto.
func TestLasPiezasDeUnTrozoSeparado(t *testing.T) {
	textos := func(html string) (LineaProsa, Trozo, []*canvas.Text) {
		m := correoA(html, 230, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		l, z := m.Lineas[0], m.Lineas[0].Trozos[0]
		var out []*canvas.Text
		for _, o := range pintarTrozo(l, z, tema.Claro) {
			if x, ok := o.(*canvas.Text); ok {
				out = append(out, x)
			}
		}
		return l, z, out
	}
	l, _, xs := textos(`<div style="letter-spacing:4px">Ró́ a</div>`)
	if len(xs) != 3 || xs[1].Text != "ó́" || xs[2].Text != "a" {
		t.Fatalf("la separada sale en %d", len(xs))
	}
	casi(t, "la última letra", xs[2].Position().X, l.XDe(4))

	l, z, xs := textos(`<div style="letter-spacing:.3px">apenas separado</div>`)
	if len(xs) != 2 || xs[1].Text != "separado" {
		t.Fatalf("la que apenas se separa sale en %d", len(xs))
	}
	casi(t, "la segunda palabra", xs[1].Position().X, l.XDe(7))
	casi(t, "el final de la segunda", xs[1].Position().X+xs[1].MinSize().Width, z.X+z.Ancho)

	l, z, xs = textos(`<p style="text-align:justify;margin:0">Una línea justificada que da la vuelta</p>`)
	casi(t, "el borde derecho", xs[len(xs)-1].Position().X+xs[len(xs)-1].MinSize().Width, 230)
	for pos := range len([]rune(strings.TrimRight(z.Texto, " "))) {
		if es := l.PosEn(l.XDe(pos)); es != pos {
			t.Errorf("la letra %d se pulsa como la %d", pos, es)
		}
	}
}

// Una separación disparatada no saca el correo de sus casillas.
func TestUnaSeparacionDisparatada(t *testing.T) {
	texto := strings.Repeat("palabra y otra ", 2000)
	for _, v := range []string{"1e30px", "-1e30px", "NaNpx", "Infpx", "calc(", "-3px", "50em", "80%", ""} {
		empieza := time.Now()
		m := correoA(`<p style="text-align:justify;letter-spacing:`+v+`;word-spacing:`+v+`">`+texto+`</p>`, 326, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		if d := time.Since(empieza); d > 5*time.Second {
			t.Errorf("%q: tarda %v", v, d)
		}
		if math.IsNaN(float64(m.Alto)) || math.IsInf(float64(m.Alto), 0) || m.Alto <= 0 {
			t.Errorf("%q: mide %v", v, m.Alto)
		}
		for _, l := range m.Lineas[:min(len(m.Lineas), 5)] {
			for _, z := range l.Trozos {
				if z.Ancho < 0 || math.IsNaN(float64(z.Ancho)) {
					t.Errorf("%q: un trozo mide %v", v, z.Ancho)
				}
				pintarTrozo(l, z, tema.Claro)
			}
		}
	}
}
