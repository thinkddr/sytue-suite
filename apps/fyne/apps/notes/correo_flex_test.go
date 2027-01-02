// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// dondeCae es dónde está cada palabra de un correo: su izquierda y su medio, en el orden de
// lectura.
func dondeCae(m *Maquetado) (palabras []string, sitios [][2]float32) {
	for _, l := range m.Lineas {
		for _, z := range l.Trozos {
			if z.img != nil {
				continue
			}
			uno, dentro := l, false
			uno.Trozos = []Trozo{z}
			for i, c := range []rune(z.Texto) {
				switch {
				case unicode.IsSpace(c):
					dentro = false
				case dentro:
					palabras[len(palabras)-1] += string(c)
				default:
					dentro = true
					palabras = append(palabras, string(c))
					sitios = append(sitios, [2]float32{uno.XDe(z.Desde + i), l.Base + z.estilo.bajar - 0.375*z.estilo.escalon.Tam})
				}
			}
		}
	}
	return palabras, sitios
}

// casoMedido es un correo con lo que mide en Chromium y dónde cae allí cada palabra.
type casoMedido struct {
	nom      string
	ancho    float32
	html     string
	alto     float32
	palabras string // «palabra x y», con comas; en el orden de lectura
}

func (c casoMedido) comprobar(t *testing.T) {
	t.Helper()
	m := correoA(c.html, c.ancho, tema.Claro, OpcionesCorreo{ColoresPropios: true})
	if math.Abs(float64(m.Alto-c.alto)) > 1 {
		t.Errorf("%s: mide %.1f y en el navegador %.1f", c.nom, m.Alto, c.alto)
	}
	palabras, sitios := dondeCae(m)
	tocan := strings.Split(c.palabras, ", ")
	if len(tocan) != len(palabras) {
		t.Errorf("%s: salen %q", c.nom, palabras)
		return
	}
	for _, toca := range tocan {
		var p string
		var x, y float32
		if _, err := fmt.Sscan(toca, &p, &x, &y); err != nil {
			t.Fatal(c.nom, toca, err)
		}
		cerca := false
		for i, s := range sitios {
			cerca = cerca || palabras[i] == p && math.Abs(float64(s[0]-x)) < 1.2 && math.Abs(float64(s[1]-y)) < 1.7
		}
		if !cerca {
			t.Errorf("%s: %q no cae en (%.1f, %.1f): %q %.1f", c.nom, p, x, y, palabras, sitios)
		}
	}
}

// Las cajas flexibles y las rejillas de un correo reparten su sitio como en el navegador. Las
// medidas son las de Chromium con el documento que arma `HtmlBody` en la web.
//
// VISTO EN ROJO: `display: flex` era una caja corriente y todo salía apilado.
func TestLasCajasFlexiblesReparten(t *testing.T) {
	for _, c := range []casoMedido{
		{
			"a los lados", 600, `<div style="display:flex;justify-content:space-between;align-items:center;height:60px"><b>Marca</b> <div>Uno <span>Dos</span></div></div>`,
			60, "Marca 0 29.5, Uno 543.6 29.5, Dos 574.2 29.5",
		},
		{
			"piezas sueltas", 600, `<div style="display:flex;gap:8px">texto suelto<b>negra</b> <i>cursiva</i></div>`,
			24, "texto 0 11.5, suelto 38 11.5, negra 87.7 11.5, cursiva 135.7 11.5",
		},
		{
			"al centro", 600, `<div style="display:flex;justify-content:center;gap:10px"><a style="padding:10px 20px">Sí</a><a style="padding:10px 20px">No</a></div>`,
			44, "Sí 259.3 21.5, No 321.7 21.5",
		},
		{
			"alrededor", 600, `<div style="display:flex;justify-content:space-around"><i>a</i><i>be</i></div>`,
			24, "a 143.8 11.5, be 440 11.5",
		},
		{
			"al pie", 600, `<div style="display:flex;align-items:flex-end;height:80px"><div style="font-size:30px;line-height:1">Grande</div><p style="align-self:flex-start;margin:4px">chica</p></div>`,
			80, "Grande 0 64.5, chica 102.7 15.5",
		},
		{
			"la misma base", 600, `<div style="display:flex;align-items:baseline"><div style="font-size:30px">Base</div><div>igual</div></div>`,
			48, "Base 0 23.5, igual 66.7 29.5",
		},
		{
			"margen auto", 600, `<div style="display:flex"><div>Aquí</div><div style="margin-left:auto">Allí</div></div>`,
			24, "Aquí 0 11.5, Allí 578.5 11.5",
		},
		{
			"del revés", 600, `<div style="display:flex;flex-direction:row-reverse"><div>uno</div><div>dos</div></div>`,
			24, "uno 574.5 11.5, dos 550.1 11.5",
		},
		{
			"en otro orden", 600, `<div style="display:flex"><div style="order:2">dos</div><div>uno</div></div>`,
			24, "dos 25.5 11.5, uno 0 11.5",
		},
		{
			"mitades", 600, `<div style="display:flex;gap:16px"><div style="flex:1;padding:10px">Una</div><div style="flex:1;padding:10px">Otra que es bastante más larga y que da la vuelta en su columna</div></div>`,
			68, "Una 10 21.5, Otra 318 21.5, que 350.9 21.5, es 379.9 21.5, bastante 399 21.5, más 461.6 21.5, larga 493.6 21.5, y 530.3 21.5, que 541.3 21.5, da 570.3 21.5, la 318 45.5, vuelta 333.6 45.5, en 378.6 45.5, su 398.9 45.5, columna 418.2 45.5",
		},
		{
			"dos y una", 600, `<div style="display:flex"><div style="flex:2">doble</div><div style="flex:1">simple</div></div>`,
			24, "doble 0 11.5, simple 400 11.5",
		},
		{
			"fija y resto", 600, `<div style="display:flex"><div style="width:200px">fija</div><div style="flex-grow:1;text-align:right">resto</div></div>`,
			24, "fija 0 11.5, resto 565.5 11.5",
		},
		{
			"encogen", 600, `<div style="display:flex"><div style="width:500px">quinientos</div><div style="width:300px">trescientos</div></div>`,
			24, "quinientos 0 11.5, trescientos 375 11.5",
		},
		{
			"con tope", 600, `<div style="display:flex"><div style="flex:1;min-width:400px">mucho</div><div style="flex:1">poco</div></div>`,
			24, "mucho 0 11.5, poco 400 11.5",
		},
		{
			"con saltos", 600, `<div style="display:flex;flex-wrap:wrap;gap:6px 12px"><div style="width:250px">1</div><div style="width:250px">2</div><div style="flex:1 0 250px;text-align:right">3</div></div>`,
			54, "1 0 11.5, 2 262 11.5, 3 591 41.5",
		},
		{
			"columna", 600, `<div style="display:flex;flex-direction:column;align-items:center;gap:12px"><h2 style="margin:0">Título</h2><p>párrafo</p><div style="align-self:flex-end">fin</div></div>`,
			138, "Título 269.4 17.5, párrafo 275.6 74.5, fin 583 125.5",
		},
		{
			"columna repartida", 600, `<div style="display:flex;flex-direction:column;justify-content:space-between;height:120px"><div>arriba</div><div>abajo</div></div>`,
			120, "arriba 0 11.5, abajo 0 107.5",
		},
		{
			"columna estirada", 600, `<div style="display:flex"><div style="flex:1;display:flex;flex-direction:column;justify-content:space-between"><i>techo</i><i>suelo</i></div><div style="flex:1">a<br>b<br>c</div></div>`,
			72, "techo 0 11.5, suelo 0 59.5, a 300 11.5, b 300 35.5, c 300 59.5",
		},
		{
			"en línea", 600, `<p>Hay <span style="display:inline-flex;gap:6px;padding:4px 10px"><b>3</b> avisos</span> hoy</p>`,
			62, "Hay 0 30.5, 3 39.6 30.5, avisos 54.6 30.5, hoy 110.2 30.5",
		},
		{
			"en una celda", 600, `<table cellpadding="0" cellspacing="0"><tr><td><div style="display:flex;gap:10px"><i>una</i><i>dos</i></div></td><td>tres</td></tr></table>`,
			24, "una 0 11.5, dos 35.7 11.5, tres 59.7 11.5",
		},
		{
			"rejilla", 600, `<div style="display:grid;grid-template-columns:1fr 2fr;gap:10px 30px"><i>a</i><i>b</i><i>c</i><i>d</i></div>`,
			58, "a 0 11.5, b 220 11.5, c 0 45.5, d 220 45.5",
		},
		{
			"rejilla de fijas", 600, `<div style="display:grid;grid-template-columns:repeat(2, 100px) auto"><i>a</i><i>b</i><i>c</i><i style="grid-column:span 2">d</i><i>e</i></div>`,
			48, "a 0 11.5, b 100 11.5, c 200 11.5, d 0 35.5, e 200 35.5",
		},
		{
			"las que quepan", 600, `<div style="display:grid;grid-template-columns:repeat(auto-fit, minmax(180px, 1fr));gap:12px"><i>a</i><i>b</i><i>c</i><i>d</i></div>`,
			60, "a 0 11.5, b 204 11.5, c 408 11.5, d 0 47.5",
		},
		{
			"rejilla sin columnas", 600, `<div style="display:grid;gap:8px;justify-items:end"><i>a</i><i>b</i></div>`,
			56, "a 591.3 11.5, b 591.4 43.5",
		},
		{
			"un dibujo que encoge", 200, `<div style="display:flex;gap:8px"><img style="width:40px;height:20px;min-width:0"><div>Un texto largo al lado de su icono</div></div>`,
			48, "Un 37.3 11.5, texto 59.5 11.5, largo 97.5 11.5, al 134.6 11.5, lado 150.2 11.5, de 182.9 11.5, su 37.3 35.5, icono 56.7 35.5",
		},
	} {
		c.comprobar(t)
	}
}

// Una pieza que se estira hasta la más alta de su fila lleva hasta allí su fondo y su enlace.
//
// VISTO EN ROJO: cada columna acababa donde su texto.
func TestLaColumnaSeEstiraHastaLaDeAlLado(t *testing.T) {
	m := correoA(`<div style="display:flex"><a href="https://example.org" style="background:#ff0000;width:100px">a</a>`+
		`<div style="background:#00ff00">b<br>c<br>d</div><div style="align-self:center;background:#0000ff">e</div></div>`,
		600, tema.Claro, OpcionesCorreo{ColoresPropios: true})
	altos := map[color.NRGBA]float32{}
	for _, a := range m.Adornos {
		if a.correo != nil {
			altos[a.correo.fondo] = a.Al
		}
	}
	casi(t, "la que se estira", altos[color.NRGBA{R: 0xff, A: 0xff}], 72)
	casi(t, "la más alta", altos[color.NRGBA{G: 0xff, A: 0xff}], 72)
	casi(t, "la que va al centro", altos[color.NRGBA{B: 0xff, A: 0xff}], 24)
	if len(m.zonas) == 0 {
		t.Fatal("el enlace no se pulsa por su caja")
	}
	casi(t, "lo que se pulsa", m.zonas[0].al, 72)
}

// Lo que llega de fuera no cuelga el reparto: ni cajas flexibles unas dentro de otras, ni miles
// de piezas, ni medidas que no lo son.
//
// VISTO EN ROJO sin maxRepasos: cada nivel de los anidados doblaba el trabajo del de dentro.
func TestUnaCajaFlexibleRetorcidaNoCuelga(t *testing.T) {
	anidar := func(estilo string, n int) string {
		return strings.Repeat(`<div style="`+estilo+`"><i>x</i>`, n) + "fondo" + strings.Repeat(`</div>`, n)
	}
	// Cada nivel estira al de dentro, que estira al suyo.
	escalera := "a"
	for i := range 60 {
		escalera = fmt.Sprintf(`<div style="display:flex">%s<i style="height:%dpx">b</i></div>`, escalera, 30*(i+1))
	}
	for nom, h := range map[string]string{
		"escalera":  escalera,
		"hondo":     anidar("display:flex", 200),
		"estirado":  anidar("display:flex;align-items:stretch;min-height:9999px", 120),
		"columnas":  anidar("display:flex;flex-direction:column;flex:1;height:9000px", 120),
		"alternado": strings.Repeat(`<div style="display:flex"><div style="display:flex;flex-direction:column;justify-content:center">`, 60) + "a" + strings.Repeat(`</div>b<br>c</div>`, 60),
		"rejillas":  anidar("display:grid;grid-template-columns:repeat(9999999,1fr)", 80),
		"muchas":    `<div style="display:flex;flex-wrap:wrap;gap:3px">` + strings.Repeat(`<i style="flex:1 1 40px">a</i>`, 6000) + `</div>`,
		"una fila":  `<div style="display:flex">` + strings.Repeat(`<i style="flex:1">ab</i>`, 6000) + `</div>`,
		"absurdas": `<div style="display:flex;gap:1e30px"><i style="flex:1e38 1e38 1e38px">a</i><i style="flex:NaN Inf -5px;order:99999999999">b</i>` +
			`<i style="flex-grow:-4;flex-shrink:-1;flex-basis:NaNpx;margin:-1e30px">c</i></div>`,
		"pistas": `<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(0,1fr)) repeat(5,repeat(5,1fr)) minmax( repeat(;gap:-1px">` +
			`<i style="grid-column:-7/99999999">a</i><i style="grid-column:40/2">b</i><i style="grid-column:span -3/span 0">c</i></div>`,
		"vacías": `<div style="display:flex"></div><div style="display:grid"></div><div style="display:flex;flex-direction:column;justify-content:space-between;height:50px"></div>`,
	} {
		empieza := time.Now()
		m := correoA(h, 326, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		d := time.Since(empieza)
		if d > 5*time.Second {
			t.Errorf("%s: tarda %v", nom, d)
		}
		if math.IsNaN(float64(m.Alto)) || math.IsInf(float64(m.Alto), 0) || m.Alto < 0 {
			t.Errorf("%s: mide %v", nom, m.Alto)
		}
	}
}
