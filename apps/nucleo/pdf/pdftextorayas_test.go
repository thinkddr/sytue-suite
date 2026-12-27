// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// lasRayas son los trazos rectos y finos de la página: de dónde a dónde, a qué altura, lo gruesos que
// son y su color.
func lasRayas(t *testing.T, d *PDFDoc) string {
	t.Helper()
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := d.contenidoParaPintar(p)
	if err != nil {
		t.Fatal(err)
	}
	var rayas []*rayaSuelta
	d.leerTextos(p, contenido, &lectorDeTexto{rayas: &rayas})
	out := make([]string, len(rayas))
	for i, y := range rayas {
		out[i] = fmt.Sprintf("%.1f-%.1f a %.1f de %.2f %s", y.puntas[0][0], y.puntas[1][0], y.puntas[0][1], y.grosor, y.color)
	}
	slices.Sort(out)
	return strings.Join(out, " | ")
}

// rayado es el texto con lo subrayado entre «_» y lo tachado entre «~», como se lee.
func rayado(b TextoDePagina) string {
	if b.Tramos == nil {
		b.Tramos = []TramoDeTexto{{Hasta: len([]rune(b.Texto)), Subrayado: b.Subrayado, Tachado: b.Tachado}}
	}
	var out strings.Builder
	antes := 0
	for _, t := range b.Tramos {
		marca := map[bool]string{true: "_"}[t.Subrayado] + map[bool]string{true: "~"}[t.Tachado]
		out.WriteString(marca + string([]rune(b.Texto)[antes:t.Hasta]) + marca)
		antes = t.Hasta
	}
	return out.String()
}

func TestLasRayasDeUnTexto(t *testing.T) {
	t.Parallel()
	const uno = "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET "
	for _, c := range []struct{ nombre, contenido, quiere string }{
		{"un recuadro relleno, todo", uno + "50 698 58 0.5 re f", "_Uno dos tres_"},
		{"una línea, una parte", uno + "0.5 w 71.1 698.5 m 87.2 698.5 l S", "Uno _dos_ tres"},
		{"dibujada al revés", uno + "0.5 w 87.2 698.5 m 71.1 698.5 l S", "Uno _dos_ tres"},
		{"cerrada", uno + "71.1 698.5 m 87.2 698.5 l 87.2 698 l 71.1 698 l h f", "Uno _dos_ tres"},
		{"cerrada a mano", uno + "71.1 698.5 m 87.2 698.5 l 87.2 698 l 71.1 698 l 71.1 698.5 l f*", "Uno _dos_ tres"},
		{"por en medio", uno + "50 702.5 17 0.5 re f", "~Uno~ dos tres"},
		{"las dos", uno + "50 702.5 17 0.5 re 50 698 17 0.5 re f", "Uno dos tres"},
		{"las dos, cada una suya", uno + "50 702.5 17 0.5 re f 50 698 17 0.5 re f", "_~Uno_~ dos tres"},
		{"delante del texto", "50 698 58 0.5 re f " + uno, "_Uno dos tres_"},
		{"lejos, debajo", uno + "50 696 58 0.5 re f", "Uno dos tres"},
		{"lejos, encima", uno + "50 705 58 0.5 re f", "Uno dos tres"},
		{"el borde de una tabla", uno + "50 698 200 0.5 re f", "Uno dos tres"},
		{"que empieza antes", uno + "40 698 68 0.5 re f", "Uno dos tres"},
		{"gruesa", uno + "50 697 58 2.5 re f", "Uno dos tres"},
		{"torcida", uno + "0.5 w 50 699 m 108 697 l S", "Uno dos tres"},
		{"en ángulo", uno + "0.5 w 50 698 m 80 698 l 80 690 l S", "Uno dos tres"},
		{"con una curva", uno + "50 698 m 60 698 70 698 80 698 c S", "Uno dos tres"},
		{"un punto debajo de una letra", uno + "53 698 1.5 0.5 re f", "Uno dos tres"},
		{"palabra por palabra", uno + "50 698 18.3 0.5 re f 71.1 698 16.1 0.5 re f 90 698 16.7 0.5 re f", "_Uno_ _dos_ _tres_"},
		{"en cuña", uno + "50 698 m 108 698 l 108 698.5 l 50 699.5 l f", "Uno dos tres"},
		{"lejos de la pequeña, junto a una grande", "BT /F1 10 Tf 50 700 Td (Uno dos tres ) Tj /F1 16 Tf (Ya) Tj ET 50 696 58 0.5 re f", "Uno dos tres Ya"},
		{"dos renglones, sin el espacio que los une", "BT /F1 10 Tf 12 TL 50 700 Td (Uno dos tres ) Tj T* (Uno dos tres) Tj ET 50 698 58 0.5 re f 50 686 58 0.5 re f", "_Uno dos tres Uno dos tres_"},
		{"dos renglones, sin el guion que los une", "BT /F1 10 Tf 12 TL 50 700 Td (Uno sub\\255) Tj T* (rayado) Tj ET 50 698 36.5 0.5 re f 50 686 29 0.5 re f", "_Uno subrayado_"},
		{"entre dos renglones, solo del de arriba", "BT /F1 10 Tf 7 TL 50 700 Td (Uno dos tres) Tj T* (Uno dos tres) Tj ET 50 697 58 0.5 re f", "_Uno dos tres_ Uno dos tres"},
		{"rellena y con línea", uno + "50 698 58 0.5 re B", "Uno dos tres"},
		{"oculta", "/OC /Oculta BDC " + uno + "EMC /OC /Oculta BDC 50 698 58 0.5 re f EMC " + uno, "Uno dos tres"},
		{"fuera de lo que se ve", uno + "q 0 0 10 10 re W n 50 698 58 0.5 re f Q", "Uno dos tres"},
		{"un texto girado", "BT /F1 10 Tf 0 1 -1 0 300 400 Tm (Uno dos tres) Tj ET 301.5 400 0.5 58 re f", "_Uno dos tres_"},
		{"escalada", uno + "q 0.1 0 0 0.1 0 0 cm 5 w 500 6985 m 1080 6985 l S Q", "_Uno dos tres_"},
		{"el punto de una lista no cuenta", "BT /F1 10 Tf 50 700 Td (\225) Tj 20 0 Td (Uno dos) Tj ET 70 698 36 0.5 re f", "•\t_Uno dos_"},
		{"por palabras", uno + "50 698 18.3 0.5 re f 71.1 698 16.1 0.5 re f", "_Uno_ _dos_ tres"},
		{"en dos renglones", strings.ReplaceAll(renglonesMarcados(1, 12), "lon)", "lon )") + "50 698 49 0.5 re f 50 686 12.8 0.5 re f", "_Un renglon Un_ renglon"},
		{"en dos renglones, sin espacio", renglonesMarcados(1, 12) + "50 698 49 0.5 re f 50 686 12.8 0.5 re f", "_Un renglon Un_ renglon"},
		{"acaba en el renglón", strings.ReplaceAll(renglonesMarcados(1, 12), "lon)", "lon )") + "50 698 49 0.5 re f", "_Un renglon_ Un renglon"},
		{"acaba en el renglón, sin espacio", renglonesMarcados(1, 12) + "50 698 49 0.5 re f", "_Un renglon_ Un renglon"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaCon(t, "/OCProperties << /OCGs [9 0 R] /D << /OFF [9 0 R] >> >>", c.contenido, "/Properties << /Oculta 9 0 R >>", "", "<< /Type /OCG /Name (x) >>")
			if hay := rayado(unTexto(t, d)); hay != c.quiere {
				t.Errorf("hay %q y no %q; rayas: %s", hay, c.quiere, lasRayas(t, d))
			}
		})
	}
}

// Con lo que se le hace al texto, sus rayas van con él.
func TestLasRayasVanConSuTexto(t *testing.T) {
	t.Parallel()
	const uno = "1 0 0 rg BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET "
	const partida = "1 0 0 rg BT /F1 10 Tf 12 TL 50 700 Td (Un ren-) Tj T* (glon) Tj ET "
	si, no, dos := true, false, "Uno y dos tres"
	for _, c := range []struct {
		nombre, contenido string
		cambio            CambioDeTextoPuesto
		lee, rayas        string
	}{
		{"movido", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Mover: [2]float64{100, -200}}, "Uno _dos_ tres", "171.1-187.2 a 498.2 de 0.50 #ff0000"},
		{"la línea movida", uno + "0.5 w 71.1 698 m 87.2 698 l S", CambioDeTextoPuesto{Mover: [2]float64{100, -200}}, "Uno _dos_ tres", "171.1-187.2 a 498.0 de 0.50 #000000"},
		{"de otro color, con él", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Color: "#0000ff"}, "Uno _dos_ tres", "71.1-87.2 a 698.2 de 0.50 #0000ff"},
		{"la línea también", uno + "1 0 0 RG 0.5 w 71.1 698 m 87.2 698 l S", CambioDeTextoPuesto{Color: "#0000ff"}, "Uno _dos_ tres", "71.1-87.2 a 698.0 de 0.50 #0000ff"},
		{"el de una línea, sea como sea", uno + "0 1 1 0 K 0.5 w 71.1 698 m 87.2 698 l S", CambioDeTextoPuesto{Texto: &dos}, "Uno y _dos_ tres", "78.9-95.0 a 698.0 de 0.50 #ee1d23"},
		{"y con su espacio de color", uno + "/DeviceRGB CS 0 1 0 SC 0.5 w 71.1 698 m 87.2 698 l S", CambioDeTextoPuesto{Texto: &dos}, "Uno y _dos_ tres", "78.9-95.0 a 698.0 de 0.50 #00ff00"},
		{"también con el operador largo", uno + "/DeviceRGB CS 0 1 0 SCN 0.5 w 71.1 698 m 87.2 698 l S", CambioDeTextoPuesto{Texto: &dos}, "Uno y _dos_ tres", "78.9-95.0 a 698.0 de 0.50 #00ff00"},
		{"al ensancharlo, el hueco de en medio", strings.ReplaceAll(renglonesMarcados(1, 12), "lon)", "lon )") + "50 698 49 0.5 re f 50 686 12.8 0.5 re f", CambioDeTextoPuesto{Ancho: 200}, "_Un renglon Un_ renglon", "50.0-114.5 a 698.2 de 0.50 #000000"},
		{"si es de otro, no", uno + "0 1 0 rg 71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Color: "#0000ff"}, "Uno _dos_ tres", "71.1-87.2 a 698.2 de 0.50 #00ff00"},
		{"quitado", uno + "71.1 698 16.1 0.5 re f 0 0 5 0.5 re f", CambioDeTextoPuesto{Quitar: true}, "", "0.0-5.0 a 0.2 de 0.50 #ff0000"},
		{"escrito delante", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Texto: &dos}, "Uno y _dos_ tres", "78.9-95.0 a 698.2 de 0.50 #ff0000"},
		{"el doble de grande", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Tamano: 20}, "Uno _dos_ tres", "92.2-124.4 a 696.5 de 1.00 #ff0000"},
		{"poner a todo", uno, CambioDeTextoPuesto{Subrayado: &si}, "_Uno dos tres_", "50.0-106.7 a 698.7 de 0.60 #ff0000"},
		{"poner a una parte", uno, CambioDeTextoPuesto{Subrayado: &si, Desde: 4, Hasta: 7}, "Uno _dos_ tres", "71.1-87.2 a 698.7 de 0.60 #ff0000"},
		{"tachar una parte", uno, CambioDeTextoPuesto{Tachado: &si, Desde: 4, Hasta: 7}, "Uno ~dos~ tres", "71.1-87.2 a 702.7 de 0.60 #ff0000"},
		{"alargarla", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Subrayado: &si}, "_Uno dos tres_", "50.0-71.1 a 698.7 de 0.60 #ff0000 | 71.1-87.2 a 698.2 de 0.50 #ff0000 | 87.2-106.7 a 698.7 de 0.60 #ff0000"},
		{"quitar a todo", uno + "50 698 58 0.5 re f", CambioDeTextoPuesto{Subrayado: &no}, "Uno dos tres", ""},
		{"quitar a una parte", uno + "50 698 58 0.5 re f", CambioDeTextoPuesto{Subrayado: &no, Desde: 4, Hasta: 7}, "_Uno _dos_ tres_", "50.0-71.1 a 698.2 de 0.50 #ff0000 | 87.2-106.7 a 698.2 de 0.50 #ff0000"},
		{"quitar la que no hay", uno + "50 698 58 0.5 re f", CambioDeTextoPuesto{Tachado: &no}, "_Uno dos tres_", "50.0-108.0 a 698.2 de 0.50 #ff0000"},
		{"subrayar y mover", uno, CambioDeTextoPuesto{Subrayado: &si, Mover: [2]float64{10, 10}}, "_Uno dos tres_", "60.0-116.7 a 708.7 de 0.60 #ff0000"},
		{"subrayar y pintar", uno, CambioDeTextoPuesto{Subrayado: &si, Color: "#0000ff"}, "_Uno dos tres_", "50.0-106.7 a 698.7 de 0.60 #0000ff"},
		{"subrayar y pintar una parte", uno, CambioDeTextoPuesto{Subrayado: &si, Color: "#0000ff", Desde: 4, Hasta: 7}, "Uno _dos_ tres", "71.1-87.2 a 698.7 de 0.60 #0000ff"},
		{"subrayar y agrandar", uno, CambioDeTextoPuesto{Subrayado: &si, Tamano: 20}, "_Uno dos tres_", "50.0-163.4 a 697.4 de 1.20 #ff0000"},
		{"agrandar lo que ya lo está", uno + "71.1 698 16.1 0.5 re f", CambioDeTextoPuesto{Tamano: 20, Desde: 4, Hasta: 7}, "Uno _dos_ tres", "71.1-103.4 a 696.5 de 1.00 #ff0000"},
		{"subrayar y poner en negrita", uno, CambioDeTextoPuesto{Subrayado: &si, Negrita: &si, Desde: 0, Hasta: 3}, "_Uno_ dos tres", "50.0-69.4 a 698.7 de 0.60 #ff0000"},
		{"una palabra partida", partida, CambioDeTextoPuesto{Subrayado: &si}, "_Un renglon_", "50.0-68.9 a 686.7 de 0.60 #ff0000 | 50.0-83.3 a 698.7 de 0.60 #ff0000"},
		{"la primera celda de un operador", "BT /F1 10 Tf 50 700 Td [(Uno) -5000 (dos)] TJ ET", CambioDeTextoPuesto{Subrayado: &si}, "_Uno_", "50.0-68.3 a 698.7 de 0.60 #000000"},
		{"su primera parte", partida, CambioDeTextoPuesto{Subrayado: &si, Desde: 0, Hasta: 6}, "_Un ren_glon", "50.0-80.0 a 698.7 de 0.60 #ff0000"},
		{"una palabra partida, y menor", partida, CambioDeTextoPuesto{Subrayado: &si, Tamano: 9}, "_Un renglon_", "50.0-67.0 a 688.0 de 0.54 #ff0000 | 50.0-80.0 a 698.8 de 0.54 #ff0000"},
		{"una raya con su propia transformación", uno + "q 0.1 0 0 0.1 0 0 cm 5 w 711 6980 m 872 6980 l S Q", CambioDeTextoPuesto{Mover: [2]float64{100, -200}}, "Uno _dos_ tres", "171.1-187.2 a 498.0 de 0.50 #000000"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := cambiadoTexto(t, hojaDeTexto(t, c.contenido, "", ""), 0, c.cambio)
			lee := ""
			if ts := bloquesDe(t, d); len(ts) > 0 {
				lee = rayado(ts[0])
			}
			if hay := lasRayas(t, d); lee != c.lee || hay != c.rayas {
				t.Errorf("se lee %q y no %q\nrayas: %s\ny no   %s", lee, c.lee, hay, c.rayas)
			}
		})
	}
}

// El botón sale pulsado si lo está todo; los espacios y el punto de una lista no cuentan.
func TestSubrayadoEntero(t *testing.T) {
	t.Parallel()
	const entero = "50 698 58 0.5 re f "
	for _, c := range []struct {
		texto, raya string
		quiere      bool
	}{
		{"Uno dos tres", entero, true},
		{"Uno dos tres", "50 698 18.3 0.5 re f 71.1 698 16.1 0.5 re f 90 698 16.7 0.5 re f", true},
		{"Uno dos tres", "50 698 18.3 0.5 re f 71.1 698 16.1 0.5 re f", false},
		{"Uno dos tres", "", false},
		{"Uno dos tres ", entero, true},
		{"Uno dos tres ) Tj 0 -12 Td (Uno dos tres", entero, false},
		{"Uno dos tres ) Tj 0 -12 Td (Uno dos tres", entero + "50 686 58 0.5 re f", true},
	} {
		d := hojaDeTexto(t, "BT /F1 10 Tf 50 700 Td ("+c.texto+") Tj ET "+c.raya, "", "")
		if hay := unTexto(t, d).Subrayado; hay != c.quiere {
			t.Errorf("%q, %q: %v", c.texto, c.raya, hay)
		}
	}
}

// Lo que sube o baja: más pequeño, sin mover lo demás de su renglón, y vuelve a ser como era.
func TestSubirYBajarLetras(t *testing.T) {
	t.Parallel()
	si := true
	for _, c := range []struct {
		nombre, contenido string
		cambios           []CambioDeTextoPuesto
		quiere, rayas     string
	}{
		{"sube", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}}, "Uno 10/0 | dos 6/3.3 | tres 10/0", ""},
		{"baja", "", []CambioDeTextoPuesto{{Posicion: posicionSub}}, "Uno 10/0 | dos 6/-1.5 | tres 10/0", ""},
		{"sube y vuelve", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}, {Posicion: posicionNormal}}, "", ""},
		{"sube dos veces", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}, {Posicion: posicionSuper}}, "Uno 10/0 | dos 6/3.3 | tres 10/0", ""},
		{"sube y luego baja", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}, {Posicion: posicionSub}}, "Uno 10/0 | dos 6/-1.5 | tres 10/0", ""},
		{"lo normal se queda como está", "", []CambioDeTextoPuesto{{Posicion: posicionNormal}}, "", ""},
		{"lo que subió otro", "BT /F1 10 Tf 50 700 Td (Uno ) Tj /F1 7 Tf 4 Ts (dos) Tj /F1 10 Tf 0 Ts ( tres) Tj ET", []CambioDeTextoPuesto{{Posicion: posicionNormal}}, "", ""},
		{"y al bajarlo no encoge otra vez", "BT /F1 10 Tf 50 700 Td (Uno ) Tj /F1 7 Tf 4 Ts (dos) Tj /F1 10 Tf 0 Ts ( tres) Tj ET", []CambioDeTextoPuesto{{Posicion: posicionSub}}, "Uno 10/0 | dos 7/-1.5 | tres 10/0", ""},
		{"subrayado a la vez, como el renglón", "", []CambioDeTextoPuesto{{Posicion: posicionSuper, Subrayado: &si}}, "Uno 10/0 | dos 6/3.3 | tres 10/0", "71.1-80.8 a 698.7 de 0.60 #000000"},
		{"lo subrayado, al subir", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET 50 698 58 0.5 re f", []CambioDeTextoPuesto{{Posicion: posicionSuper}}, "Uno 10/0 | dos 6/3.3 | tres 10/0", "50.0-100.2 a 698.2 de 0.50 #000000"},
		{"subido, subrayar y agrandar", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}, {Subrayado: &si, Tamano: 7}}, "Uno 10/0 | dos 7/3.85 | tres 10/0", "71.1-82.4 a 698.5 de 0.70 #000000"},
		{"subido, subrayar", "", []CambioDeTextoPuesto{{Posicion: posicionSuper}, {Subrayado: &si}}, "Uno 10/0 | dos 6/3.3 | tres 10/0", "71.1-80.8 a 698.7 de 0.60 #000000"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			if c.contenido == "" {
				c.contenido = "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET"
			}
			d := hojaDeTexto(t, c.contenido, "", "")
			for _, x := range c.cambios {
				x.Desde, x.Hasta = 4, 7
				d = cambiadoTexto(t, d, 0, x)
			}
			b := unTexto(t, d)
			var partes []string
			antes := 0
			for _, x := range b.Tramos {
				if s := strings.TrimSpace(b.Texto[antes:x.Hasta]); s != "" {
					partes = append(partes, fmt.Sprintf("%s %.3g/%.3g", s, x.Tamano, x.Subida))
				}
				antes = x.Hasta
			}
			if hay, rayas := strings.Join(partes, " | "), lasRayas(t, d); hay != c.quiere || rayas != c.rayas {
				t.Errorf("hay %q y no %q; rayas %q y no %q", hay, c.quiere, rayas, c.rayas)
			}
			if b.Texto != "Uno dos tres" || b.Tamano != 10 {
				t.Errorf("queda %q, de %g", b.Texto, b.Tamano)
			}
		})
	}
}

// comoVan son los textos de la página con lo que llevan subrayado y tachado.
func comoVan(t *testing.T, d *PDFDoc) string {
	t.Helper()
	ts := bloquesDe(t, d)
	out := make([]string, len(ts))
	for i, b := range ts {
		out[i] = rayado(b)
	}
	return strings.Join(out, "|")
}

func TestLasRayasAlUnirYPartir(t *testing.T) {
	t.Parallel()
	const arriba, abajo, rayas = "Uno dos", "tres cuatro", "50 698 37.2 0.5 re f 50 648 16.7 0.5 re f"
	d := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, arriba)+lineas("F1", 10, 50, 650, 12, abajo)+rayas, "", "")
	junto := hecho(t, d, hacerUnir, nil, arriba, abajo)
	if hay := comoVan(t, junto); hay != "_Uno dos\ntres_ cuatro" {
		t.Errorf("unidos: %q", hay)
	}
	igualALaVista(t, "al unir", d, junto)
	partido := hecho(t, d, hacerPartir, []int{6}, abajo)
	if hay := comoVan(t, partido); hay != "_Uno dos_|_tres_ c|uatro" {
		t.Errorf("partido por detrás: %q", hay)
	}
	igualALaVista(t, "al partir", d, partido)
	if hay := comoVan(t, hecho(t, d, hacerPartir, []int{2}, abajo)); hay != "_Uno dos_|_tr_|_es_ cuatro" {
		t.Errorf("partido por lo subrayado: %q", hay)
	}
	// Al lado y no debajo, el segundo se lleva a su sitio con su raya.
	d = hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, arriba)+lineas("F1", 10, 250, 650, 12, abajo)+"50 698 37.2 0.5 re f 250 648 16.7 0.5 re f", "", "")
	junto = hecho(t, d, hacerUnir, nil, arriba, abajo)
	if hay := comoVan(t, junto); strings.ReplaceAll(hay, " ", "\n") != "_Uno\ndos\ntres_\ncuatro" {
		t.Errorf("unidos de lado: %q; %s", hay, lasRayas(t, junto))
	}
}

func TestLasRayasDeLosEnlazados(t *testing.T) {
	t.Parallel()
	si := true
	d := enlazados(t)
	texto := unTextoLlamado(t, d, "la tercera").Texto
	d = cambiadoEnCadena(t, d, 3, CambioDeTextoPuesto{Subrayado: &si, Desde: 3, Hasta: 10})
	quiere := strings.Replace(texto, "tercera", "_tercera_", 1)
	if hay := rayado(bloquesDe(t, d)[2]); hay != quiere {
		t.Errorf("queda %q y no %q", hay, quiere)
	}
	// Escribir en el primero empuja al último, y la raya sigue bajo la misma palabra.
	d = cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{Texto: new(bloquesDe(t, d)[0].Texto + " y algo mas")})
	if hay := comoVan(t, d); strings.Count(hay, "_") != 2 || !strings.Contains(hay, "_tercera_") {
		t.Errorf("tras escribir, %q", hay)
	}
	d = cambiadoEnCadena(t, d, 1, CambioDeTextoPuesto{Lista: "•"})
	if b := bloquesDe(t, d)[0]; !strings.HasPrefix(b.Texto, "•\t") {
		t.Errorf("en lista, el primero dice %q", b.Texto)
	}
}

func TestPonerUnTextoRayado(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "", "", "")
	out, err := PonerTextoPDF(d, TextoNuevo{Rect: [4]float64{50, 600, 300, 720}, Texto: "Uno\nDos", Tamano: 10, Color: "#ff0000", Subrayado: true, Tachado: true, Lista: "1."})
	if err != nil {
		t.Fatal(err)
	}
	b := unTexto(t, reabrir(t, out))
	if rayado(b) != "1.\t_~Uno_~\n2.\t_~Dos_~" || !b.Subrayado || !b.Tachado || b.Lista != "1." {
		t.Errorf("queda %q: %+v", rayado(b), b)
	}
	if hay := lasRayas(t, reabrir(t, out)); strings.Count(hay, "#ff0000") != 4 {
		t.Errorf("se trazan %s", hay)
	}
	if c := contenidoDe(t, reabrir(t, out)); strings.Count(c, "/Artifact BMC") != 1 {
		t.Errorf("las rayas no van como adorno: %s", c)
	}
}

// Lo que va dentro de otra cosa: su raya va en el mismo sitio, con su mismo recorte.
func TestLasRayasDentroDeOtraCosa(t *testing.T) {
	t.Parallel()
	si := true
	const texto = "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj ET"
	for _, c := range []struct{ nombre, contenido, quiere string }{
		{"con otra escala", "q 2 0 0 2 0 -700 cm " + texto + " Q", "_Uno dos tres_"},
		{"con un recorte que lo deja ver", "q 0 600 600 200 re W n " + texto + " Q", "_Uno dos tres_"},
		{"girado", "BT /F1 10 Tf 0 1 -1 0 300 400 Tm (Uno dos tres) Tj ET", "_Uno dos tres_"},
		{"del revés", "q 1 0 0 -1 0 800 cm BT /F1 10 Tf 1 0 0 -1 50 100 Tm (Uno dos tres) Tj ET Q", "_Uno dos tres_"},
		{"sin fin", "BT /F1 10 Tf 50 700 Td (Uno dos tres) Tj", ""},
	} {
		d := hojaDeTexto(t, c.contenido, "", "")
		out, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: []string{unTexto(t, d).ID}, Subrayado: &si})
		if c.quiere == "" {
			if err == nil {
				t.Errorf("%s: se subraya", c.nombre)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.nombre, err)
			continue
		}
		if hay := rayado(unTexto(t, reabrir(t, out))); hay != c.quiere {
			t.Errorf("%s: queda %q; %s", c.nombre, hay, lasRayas(t, reabrir(t, out)))
		}
	}
}

func TestLosRayadosQueNoValen(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 10 Tf 50 700 Td (Uno dos) Tj ET", "", "")
	ids := []string{unTexto(t, d).ID}
	for _, c := range []CambioDeTextoPuesto{
		{Posicion: posicionSuper},
		{Posicion: "arriba", Desde: 0, Hasta: 3},
		{Posicion: posicionSub, Desde: 0, Hasta: 3, Tamano: 8},
		{Lista: "x"},
		{Lista: "2."},
		{Lista: "1.)"},
		{Lista: "(1."},
	} {
		if c.IDs = ids; c.validar(d) == nil {
			t.Errorf("vale %+v", c)
		}
	}
	if _, err := PonerTextoPDF(d, TextoNuevo{Texto: "a", Tamano: 10, Lista: "x"}); err == nil {
		t.Error("se pone una lista que no es")
	}
}

// Las rayas de un texto no son algo que lo tape: al cambiarlo sigue en su sitio, detrás del que ya
// estaba delante de él.
func TestLoRayadoSigueEnSuOrden(t *testing.T) {
	t.Parallel()
	d := hojaDeTexto(t, "BT /F1 12 Tf 60 740 Td (Madrid, 3 de mayo) Tj ET BT /F2 12 Tf 60 700 Td (Total) Tj ET", "", "")
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Subrayado: ptr(true), Tachado: ptr(true)})
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Posicion: posicionSuper, Desde: 8, Hasta: 9})
	if got := []string{rayado(bloquesDe(t, d)[0]), bloquesDe(t, d)[1].Texto}; !slices.Equal(got, []string{"_~Madrid, _~_~3 _~_~de mayo_~", "Total"}) {
		t.Errorf("quedan %q", got)
	}
}

// Si sube o baja el texto entero conserva su cuerpo original y su subida en el tramo, sus rayas
// van con él, repetirlo es idempotente y volver a normal recupera tamaño y rayas.
func TestUnTextoQueSubeEntero(t *testing.T) {
	t.Parallel()
	for posicion, sube := range map[string]float64{posicionSuper: 3.96, posicionSub: -1.8} {
		d := hojaDeTexto(t, "BT /F1 12 Tf 60 740 Td (nota al pie) Tj ET", "", "")
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Subrayado: ptr(true), Tachado: ptr(true)})
		b := unTexto(t, d)
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Posicion: posicion, Desde: 0, Hasta: 11})
		b = unTexto(t, d)
		if rayado(b) != "_~nota al pie_~" || math.Abs(b.Tamano-12) > 0.01 || len(b.Tramos) != 1 ||
			math.Abs(b.Tramos[0].Tamano-7.2) > 0.01 || math.Abs(b.Tramos[0].Subida-sube) > 0.01 {
			t.Errorf("%s: queda %s de %v, con %+v", posicion, rayado(b), b.Tamano, b.Tramos)
		}
		if n := strings.Count(contenidoDe(t, d), " Tm ["); n != 1 {
			t.Errorf("%s: se escribe %d veces", posicion, n)
		}
		quiere := fmt.Sprintf("60.0-%.1[1]f a %.1[2]f de 0.43 #000000 | 60.0-%.1[1]f a %.1[3]f de 0.43 #000000", b.Rect[2], 740+sube-0.94, 740+sube+1.94)
		if got := lasRayas(t, d); got != quiere {
			t.Errorf("%s: las rayas quedan %s, y no %s", posicion, got, quiere)
		}
		// Dicho dos veces es el mismo (no vuelve a encoger ni a desplazar).
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Posicion: posicion, Desde: 0, Hasta: 11})
		b2 := unTexto(t, d)
		if math.Abs(b2.Tamano-12) > 0.01 || len(b2.Tramos) != 1 || math.Abs(b2.Tramos[0].Subida-sube) > 0.01 {
			t.Errorf("%s repetido: queda de %v con %+v", posicion, b2.Tamano, b2.Tramos)
		}
		// Volver a normal recupera el cuerpo de 12 sin subida y sin tramos sobrantes.
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b2.ID}, Posicion: posicionNormal, Desde: 0, Hasta: 11})
		b3 := unTexto(t, d)
		if rayado(b3) != "_~nota al pie_~" || math.Abs(b3.Tamano-12) > 0.01 || len(b3.Tramos) != 0 {
			t.Errorf("%s->normal: queda %s de %v, con %+v", posicion, rayado(b3), b3.Tamano, b3.Tramos)
		}
	}
}

func TestSubrayadoVertical(t *testing.T) {
	t.Parallel()
	fuenteVert := `<< /Type /Font /Subtype /Type0 /BaseFont /Vertical /Encoding /Identity-V /DescendantFonts [<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Vertical /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW2 [880 -1000] >>] >>`
	d := hojaDeTexto(t, "BT /F5 12 Tf 100 700 Td <004100420043> Tj ET", "", "", fuenteVert)
	b := unTexto(t, d)
	if b.Subrayado || b.Tachado {
		t.Fatalf("antes de rayar: %+v", b)
	}
	// Subrayar y tachar texto vertical completo.
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Subrayado: ptr(true), Tachado: ptr(true)})
	b = unTexto(t, d)
	if !b.Subrayado || !b.Tachado {
		t.Fatalf("después de subrayar y tachar vertical: subrayado=%v tachado=%v tramos=%+v", b.Subrayado, b.Tachado, b.Tramos)
	}
	// Quitar solo el tachado debe conservar el subrayado.
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Tachado: ptr(false)})
	b = unTexto(t, d)
	if !b.Subrayado || b.Tachado {
		t.Fatalf("tras quitar tachado vertical: subrayado=%v tachado=%v", b.Subrayado, b.Tachado)
	}
	// Mover el texto vertical debe arrastrar su subrayado.
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Mover: [2]float64{40, -20}})
	b = unTexto(t, d)
	if !b.Subrayado || math.Abs(b.Rect[0]-134) > 2 {
		t.Fatalf("tras mover vertical: subrayado=%v rect=%v", b.Subrayado, b.Rect)
	}
	// Quitar el subrayado deja el bloque limpio.
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{IDs: []string{b.ID}, Subrayado: ptr(false)})
	b = unTexto(t, d)
	if b.Subrayado {
		t.Fatalf("tras quitar subrayado vertical sigue subrayado: %+v", b)
	}
}
