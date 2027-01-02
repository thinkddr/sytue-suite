// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// boletinDePrueba y facturaDePrueba son la maqueta corriente de un boletín y la de una factura.
const (
	boletinDePrueba = `<table width="100%" cellpadding="0" cellspacing="0" style="background:#f3f4f6"><tr><td align="center" style="padding:24px">` +
		`<table width="600" cellpadding="0" cellspacing="0" style="background:#ffffff;border-radius:8px">` +
		`<tr><td style="background:#0f766e;padding:24px;text-align:center"><h1 style="margin:0;color:#ffffff;font-size:24px">Cuaderno</h1></td></tr>` +
		`<tr><td style="padding:24px;font-size:16px;line-height:24px;color:#111827"><h2 style="margin:0 0 16px">Tres cosas</h2>` +
		`<p style="margin:0 0 16px">Hola, Ada.</p>` +
		`<div style="text-align:center"><a href="https://example.org/ver" style="background:#0f766e;color:#ffffff;padding:12px 24px;display:inline-block">Ver</a></div>` +
		`</td></tr></table></td></tr></table>`
	facturaDePrueba = `<p>Adjuntamos la factura.</p>` +
		`<table border="1" cellpadding="6" style="border-collapse:collapse"><tr style="background:#f3f4f6"><th align="left">Concepto</th><th>Uds.</th><th align="right">Importe</th></tr>` +
		`<tr><td>Alojamiento, septiembre</td><td align="center">1</td><td align="right">120,00 €</td></tr></table>` +
		`<p style="color:#b91c1c">Vence el 30 de septiembre.</p>`
)

func correoA(html string, ancho float32, v tema.Variante, o OpcionesCorreo, letra ...Letra) *Maquetado {
	return Maquetar(LeerCorreo(html, o), ancho, v, letra...)
}

// lineaCon es la línea que lleva ese texto.
func lineaCon(t *testing.T, m *Maquetado, texto string) (LineaProsa, Trozo) {
	t.Helper()
	for _, l := range m.Lineas {
		for _, z := range l.Trozos {
			if strings.Contains(z.Texto, texto) {
				return l, z
			}
		}
	}
	t.Fatalf("no sale %q", texto)
	return LineaProsa{}, Trozo{}
}

func casi(t *testing.T, que string, es, debe float32) {
	t.Helper()
	if math.Abs(float64(es-debe)) > 0.6 {
		t.Errorf("%s: %.1f y es %.1f", que, es, debe)
	}
}

// Las medidas de estas pruebas son las de Chromium con el documento que arma `HtmlBody` en la
// web (`font: 15px/1.6`) y la misma letra.

func TestElBoletinVaConSusCajas(t *testing.T) {
	m := correoA(boletinDePrueba, 720, tema.Claro, OpcionesCorreo{ColoresPropios: true})
	// La tabla de fuera centra la de 600 px; el texto de dentro no lo hereda: va a la izquierda.
	h2, letra := lineaCon(t, m, "Tres cosas")
	casi(t, "la x del título", letra.X, 84)
	casi(t, "el cuerpo del título", letra.estilo.escalon.Tam, 24)
	casi(t, "la línea del título", h2.Alto, 24)
	_, h1 := lineaCon(t, m, "Cuaderno")
	casi(t, "el centro del rótulo", h1.X+h1.Ancho/2, 360)
	if h1.estilo.tinta != (color.NRGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Errorf("el rótulo va de %v", h1.estilo.tinta)
	}
	p, _ := lineaCon(t, m, "Hola, Ada.")
	casi(t, "del título al párrafo", p.Y-h2.Y, 40)

	// El botón se pulsa entero, con su relleno.
	_, ver := lineaCon(t, m, "Ver")
	casi(t, "el centro del botón", ver.X+ver.Ancho/2, 360)
	hay := false
	for _, z := range m.zonas {
		if z.href == "https://example.org/ver" {
			hay = true
			casi(t, "el alto del botón", z.al, 48)
			casi(t, "el ancho del botón", z.an, ver.Ancho+48)
		}
	}
	if !hay {
		t.Error("el botón no se pulsa por su relleno")
	}
}

// Una tabla sin `width` mide lo que su contenido, un `<th>` sin `align` va centrado y los
// bordes de `border="1"` son de la tinta del texto.
func TestLaTablaDeUnaFacturaSeAjustaASuContenido(t *testing.T) {
	m := correoA(facturaDePrueba, 720, tema.Claro, OpcionesCorreo{ColoresPropios: true})
	var tabla zonaCorreo
	for _, z := range m.zonas {
		if z.an > tabla.an {
			tabla = z
		}
	}
	casi(t, "el ancho de la tabla", tabla.an, 299.5)
	th := correoA(`<table cellpadding="0" cellspacing="0" width="200"><tr><th>Uds.</th></tr></table>`, 720, tema.Claro, OpcionesCorreo{})
	_, uds := lineaCon(t, th, "Uds.")
	casi(t, "el centro de un `<th>`", uds.X+uds.Ancho/2, 100)
	hay := false
	for _, a := range m.Adornos {
		if a.Tipo != adornoCorreo {
			continue
		}
		for _, b := range a.correo.borde {
			hay = hay || b.an > 0 && b.c == tintaSobreBlanco
		}
		hay = hay || a.correo.fondo == tintaSobreBlanco
	}
	if !hay {
		t.Error("los bordes no son de la tinta del texto")
	}
	vence, roja := lineaCon(t, m, "Vence")
	if roja.estilo.tinta != (color.NRGBA{0xb9, 0x1c, 0x1c, 0xff}) {
		t.Errorf("«Vence…» va de %v", roja.estilo.tinta)
	}
	casi(t, "el margen de un párrafo tras la tabla", vence.Y-(tabla.y+tabla.al), 15)
	casi(t, "el cuerpo de serie", roja.estilo.escalon.Tam, 15)
}

// De noche, al correo con sus colores se le da la vuelta a la luz, como el `filter` de la web, y
// el que trae su tema oscuro se queda como está.
func TestElCorreoDeNoche(t *testing.T) {
	const h = `<table bgcolor="#ffffff"><tr><td><span style="color:#111827">Hola</span> <a href="https://example.org">mira</a></td></tr></table>`
	fondo := tema.Color("surface", tema.Oscuro)
	for _, c := range []struct {
		nom    string
		o      OpcionesCorreo
		vuelta bool
	}{
		{"con sus colores", OpcionesCorreo{ColoresPropios: true}, true},
		{"con su tema oscuro", OpcionesCorreo{ColoresPropios: true, TemaOscuro: true}, false},
	} {
		m := correoA(h, 600, tema.Oscuro, c.o)
		_, z := lineaCon(t, m, "Hola")
		if dado := z.estilo.tinta != (color.NRGBA{0x11, 0x18, 0x27, 0xff}); dado != c.vuelta {
			t.Errorf("%s: el texto va de %v", c.nom, z.estilo.tinta)
		}
		if !c.vuelta {
			continue
		}
		if r := contraste(z.estilo.tinta, fondo); r < 7 {
			t.Errorf("%s: el texto se lee a %.1f", c.nom, r)
		}
		if _, a := lineaCon(t, m, "mira"); contraste(a.estilo.tinta, fondo) < 4.5 {
			t.Errorf("%s: el enlace se lee a %.1f", c.nom, contraste(a.estilo.tinta, fondo))
		}
	}
	// El corriente, sin colores, va con los del tema.
	_, z := lineaCon(t, correoA(`<p>Hola</p>`, 600, tema.Oscuro, OpcionesCorreo{}), "Hola")
	if z.estilo.tinta != tema.Color("text", tema.Oscuro) {
		t.Errorf("sin colores va de %v", z.estilo.tinta)
	}
}

func contraste(a, b color.NRGBA) float64 {
	luz := func(c color.NRGBA) float64 {
		canal := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*canal(c.R) + 0.7152*canal(c.G) + 0.0722*canal(c.B)
	}
	x, y := luz(a), luz(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// Un boletín más ancho que el lector se encoge entero, y el tamaño elegido agranda también los
// títulos y lo que trae su propio cuerpo.
func TestElCorreoSeEncogeYSeAgranda(t *testing.T) {
	m := correoA(boletinDePrueba, 326, tema.Claro, OpcionesCorreo{ColoresPropios: true})
	_, h2 := lineaCon(t, m, "Tres cosas")
	casi(t, "el título en el teléfono", h2.estilo.escalon.Tam, 24*326/648)
	for _, l := range m.Lineas {
		if l.X1 > 326 {
			t.Errorf("la línea de y=%.0f se sale: llega a %.0f", l.Y, l.X1)
		}
	}
	m = correoA(facturaDePrueba+`<h2>Total</h2><p style="font-size:20px">Gracias</p>`, 720, tema.Claro, OpcionesCorreo{}, Letra{Factor: 1.5})
	for texto, tam := range map[string]float32{"Vence": 22.5, "Total": 33.75, "Gracias": 30} {
		_, z := lineaCon(t, m, texto)
		casi(t, "«"+texto+"» al 150 %", z.estilo.escalon.Tam, tam)
	}
}

// Las celdas que un `@media` pasa a bloque se apilan.
func TestLasCeldasEnBloqueSeApilan(t *testing.T) {
	const h = `<table width="100%" cellpadding="0" cellspacing="0"><tr><td style="display:block;width:100%">Una</td><td style="display:block;width:100%">Otra</td></tr></table>`
	m := correoA(h, 326, tema.Claro, OpcionesCorreo{})
	una, a := lineaCon(t, m, "Una")
	otra, b := lineaCon(t, m, "Otra")
	if otra.Y < una.Y+una.Alto || a.X != b.X {
		t.Errorf("van en (%.0f, %.0f) y (%.0f, %.0f)", a.X, una.Y, b.X, otra.Y)
	}
}

// Una imagen que falta deja su texto; una sin `alt`, su hueco, y la decorativa, nada.
func TestLaImagenQueFalta(t *testing.T) {
	m := correoA(`<p><img src="x" alt="Zapatos rojos" width="200" height="100"></p>`, 600, tema.Claro, OpcionesCorreo{})
	if len(m.Lineas) != 1 || m.Lineas[0].Trozos[0].img == nil || !m.Lineas[0].Trozos[0].img.rota {
		t.Fatalf("no deja nada: %+v", m.Lineas)
	}
	if alto := m.Lineas[0].Alto; alto > 30 {
		t.Errorf("reserva %.0f px de alto y la web deja solo el texto", alto)
	}
	m = correoA(`<img src="x" alt="" width="200" height="100">`, 600, tema.Claro, OpcionesCorreo{})
	if m.Alto > 0 {
		t.Errorf("la decorativa ocupa %.0f px", m.Alto)
	}
}

// Lo que se elige y se copia sale en el orden del correo, y su tabla de datos, como tabla.
func TestDelCorreoSeCopiaElTexto(t *testing.T) {
	d := LeerCorreo(facturaDePrueba, OpcionesCorreo{})
	fin := len(d.Bloques) - 1
	todo := Pos{fin, largo(d.Bloques[fin])}
	if texto := d.TextoEntre(Pos{}, todo); !strings.HasPrefix(texto, "Adjuntamos la factura.\nConcepto\nUds.") || !strings.HasSuffix(texto, "Vence el 30 de septiembre.") {
		t.Errorf("el texto copiado es %q", texto)
	}
	if h := d.fragmentoHTML(Pos{}, todo); strings.Count(h, "<tr>") != 2 || strings.Count(h, "<th") != 3 {
		t.Errorf("la tabla se copia como %q", h)
	}
}

// Un correo viene de fuera: ni las tablas anidadas ni un `colspan` disparatado lo cuelgan.
func TestUnCorreoRetorcidoNoCuelga(t *testing.T) {
	hondo := strings.Repeat(`<table><tr><td>`, 150) + "fondo" + strings.Repeat(`</td></tr></table>`, 150)
	casos := map[string]string{
		"anidado":  hondo,
		"colspan":  `<table><tr><td colspan="99999999" rowspan="99999999">a</td><td>b</td></tr></table>`,
		"negativo": `<table width="-5" cellpadding="-9"><tr height="-2"><td style="padding:-9px;width:-4px;font-size:-3px;line-height:-2">a</td></tr></table>`,
		"enorme":   `<div style="width:1e30px;margin:1e30px;font-size:1e30px">a</div>`,
		// VISTO EN ROJO apuntando casilla a casilla lo que ocupa un `rowspan`: sin acabar.
		"rowspan": `<table>` + strings.Repeat(`<tr><td rowspan="1000" colspan="1000">a</td></tr>`, 60) + `</table>`,
		"lista":   `<ol>` + strings.Repeat(`<li>a</li>`, 20000) + `</ol>`,
		"vacío":   ``,
		"roto":    `</td><table><td><table></table><div style="border:;padding:;margin:a b c d e">x`,
	}
	for nom, h := range casos {
		empieza := time.Now()
		m := correoA(h, 326, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		if d := time.Since(empieza); d > 5*time.Second && !conRaza {
			t.Errorf("%s: tarda %v", nom, d)
		}
		if math.IsNaN(float64(m.Alto)) || math.IsInf(float64(m.Alto), 0) || m.Alto < 0 {
			t.Errorf("%s: mide %v", nom, m.Alto)
		}
	}
}

// Una celda con `rowspan` quita su sitio a las de debajo, y solo dentro de su sección; un
// `<ol>` sigue contando desde el `start` y desde el `value` de quien lo lleve.
//
// VISTO EN ROJO: el `rowspan` de la cabecera bajaba al cuerpo, y tras un `value` la cuenta
// volvía atrás.
func TestElSitioDeUnRowspanYLaCuentaDeUnaLista(t *testing.T) {
	d := LeerCorreo(`<table><thead><tr><th rowspan="9">c</th><th>d</th></tr></thead><tbody>
		<tr><td rowspan="2" colspan="2">a</td><td>b</td></tr><tr><td>e</td></tr><tr><td>f</td></tr></tbody></table>`, OpcionesCorreo{})
	tabla := d.correo.raiz.hijos[0].tabla
	got := make([][4]int, 0, len(tabla.celdas))
	for _, x := range tabla.celdas {
		got = append(got, [4]int{x.fila, x.col, x.filas, x.cols})
	}
	if quiero := [][4]int{{0, 0, 1, 1}, {0, 1, 1, 1}, {1, 0, 2, 2}, {1, 2, 1, 1}, {2, 2, 1, 1}, {3, 0, 1, 1}}; !slices.Equal(got, quiero) {
		t.Errorf("las celdas van en %v y tocaba %v", got, quiero)
	}
	d = LeerCorreo(`<ol start="4"><li>a</li><li value="9">b</li><li>c</li></ol>`, OpcionesCorreo{})
	items := d.correo.raiz.hijos[0].hijos
	marcas := make([]string, 0, len(items))
	for _, li := range items {
		marcas = append(marcas, li.marca)
	}
	if quiero := []string{"4.", "9.", "10."}; !slices.Equal(marcas, quiero) {
		t.Errorf("la lista cuenta %q y tocaba %q", marcas, quiero)
	}
}
