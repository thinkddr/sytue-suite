// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
)

// loPintado es lo que se pinta en la página: cada renglón, dónde empieza, su línea base y
// dónde acaba, a lo largo de él, y con qué letra y color va cada parte.
func loPintado(t *testing.T, d *PDFDoc, pagina int) []string {
	t.Helper()
	rs := renglonesPintados(t, d, pagina)
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		var b strings.Builder
		fmt.Fprintf(&b, "%.0f,%.0f-%.0f", r.a, r.b, r.hasta)
		antes := ""
		for _, l := range r.letras {
			e := l.estilo
			como := fmt.Sprintf(" %s %.3g %s:", sinPrefijo(e.fuente.nombreBase), e.em(), e.colorHex)
			if como != antes && !l.esEspacio() {
				b.WriteString(como)
				antes = como
			}
			b.WriteString(l.texto)
		}
		out = append(out, b.String())
	}
	return out
}

func renglonesPintados(t *testing.T, d *PDFDoc, pagina int) []*renglonDeTexto {
	t.Helper()
	p, err := d.Pagina(pagina)
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := d.contenidoParaPintar(p)
	if err != nil {
		t.Fatal(err)
	}
	return enRenglones(d.textosDe(p, contenido, nil))
}

// cambiadoTexto es el documento con el bloque n cambiado así.
func cambiadoTexto(t *testing.T, d *PDFDoc, n int, c CambioDeTextoPuesto) *PDFDoc {
	t.Helper()
	ts, err := d.TextosDeLaPagina(c.Pagina)
	if err != nil {
		t.Fatal(err)
	}
	c.IDs = append(c.IDs, ts[n].ID)
	out, err := CambiarTextoPuestoPDF(d, c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
	return reabrir(t, out)
}

// Lo mismo de las letras se puede escribir de muchas maneras. En todas, un texto ocupa lo que
// se ve de él, y al quitarlo no queda nada; con otra fuente u otro color, cada letra sigue en su
// sitio, y movido es el mismo corrido.
func TestLosTextosCambianDondeEstan(t *testing.T) {
	t.Parallel()
	const caja = "/CropBox [40 590 440 730]"
	casos := []struct {
		nombre, contenido string
		quiere            []string
	}{
		{"un renglón", "BT /F1 12 Tf 50 700 Td (Una linea) Tj ET", []string{"Una linea"}},
		{"huecos entre palabras y letras", "BT /F1 12 Tf 50 700 Td [(sin) -300 (espa) 40 (ci) -90 (os)] TJ ET", []string{"sin espacios"}},
		{"el primer ajuste", "BT /F1 12 Tf 50 700 Td [-2000 (corrido)] TJ ET", []string{"corrido"}},
		{"espaciados", "BT /F1 12 Tf 2 Tc 5 Tw 50 700 Td (con dos espacios) Tj ET", []string{"con dos espacios"}},
		{"estrecho y subido", "BT /F1 12 Tf 60 Tz 4 Ts 50 700 Td (con dos espacios) Tj ET", []string{"con dos espacios"}},
		{"del revés dos veces", "BT /F1 -12 Tf -1 0 0 -1 50 700 Tm (derecho) Tj ET", []string{"derecho"}},
		{"cabeza abajo", "BT /F1 12 Tf -1 0 0 -1 150 700 Tm (boca abajo) Tj ET", []string{"boca abajo"}},
		{"hacia arriba", "BT /F1 12 Tf 0 1 -1 0 100 620 Tm (Uno) Tj 0 -14 Td (dos) Tj ET", []string{"Uno\ndos"}},
		{"inclinado", "BT /F1 12 Tf 0.8 0.6 -0.6 0.8 100 620 Tm (cuesta) Tj 39 0 Td (arriba) Tj ET", []string{"cuesta arriba"}},
		{"deformado", "BT /F1 1 Tf 12 0 4 14 50 700 Tm (cursiva a mano) Tj ET", []string{"cursiva a mano"}},
		{"celdas", "BT /F1 12 Tf 50 700 Td [(Uno) -5000 (Dos) -5000 (Tres) -3000] TJ ET", []string{"Uno", "Dos", "Tres"}},
		{"celdas al revés", "BT /F1 -12 Tf -1 0 0 -1 50 700 Tm [(Uno) -5000 (Dos)] TJ ET", []string{"Uno", "Dos"}},
		{"espacios a los lados", "BT /F1 12 Tf 50 700 Td (   en medio   ) Tj ET", []string{"en medio"}},
		{"ajuste al final", "BT /F1 12 Tf 50 700 Td [(fin) 200] TJ ET", []string{"fin"}},
		{"trozos que se solapan", "BT /F1 12 Tf 50 700 Td (AV) Tj 14.5 0 Td (AVA) Tj ET", []string{"AVAVA"}},
		{"una letra encajada", "BT /F1 12 Tf 50 700 Td (T) Tj 5.5 -2 Td (E) Tj 6.5 2 Td (X) Tj ET", []string{"TEX"}},
		{"exponente y subíndice", "BT /F1 12 Tf 50 700 Td (x) Tj /F1 7 Tf 6 5 Td (2) Tj /F1 12 Tf 4 -5 Td (+H) Tj /F1 7 Tf 15.7 -3 Td (2) Tj /F1 12 Tf 3.9 3 Td (O) Tj ET", []string{"x2+H2O"}},
		{"un acento delante", "BT /F1 12 Tf 50 700 Td [(na\\250) 305 (ive)] TJ ET", []string{"naïve"}},
		{"un acento en otro operador", "BT /F1 12 Tf 50 700 Td (\\264) Tj -2 2.5 Td (E) Tj 8 -2.5 Td (tat) Tj ET", []string{"État"}},
		{"la sombra", "BT /F1 12 Tf 50.6 699.4 Td (Con) Tj -0.6 0.6 Td (Con) Tj 24.6 -0.6 Td (sombra) Tj -0.6 0.6 Td (sombra) Tj ET", []string{"Con sombra"}},
		{"negrita a golpes", "BT /F1 12 Tf 50 700 Td (Uno:) Tj 0.2 0 Td (Uno:) Tj 21.8 0 Td (: dos) Tj 6.7 0.2 Td (dos) Tj ET", []string{"Uno: dos"}},
		{"el espaciado como hueco", "BT /F1 12 Tf 50 700 Td (solo) Tj 27 0 Td 3 Tc (af) Tj 13 0 Td 0 Tc (ew mas) Tj ET", []string{"solo a few mas"}},
		{"y repintado", "BT /F1 12 Tf 50 700 Td (solo) Tj 27 0 Td 3 Tc (af) Tj 13 0 Td 0 Tc (ew mas) Tj -12.8 0 Td 3 Tc (af) Tj ET", []string{"solo a few mas"}},
		{"una lista", lineas("F1", 12, 70, 700, 14, "Primero", "Segundo") + lineas("F1", 9, 50, 701, 14, "\\225", "\\225"), []string{"•\tPrimero\n•\tSegundo"}},
		{"pegado a lo de delante", "BT /F1 12 Tf 14 TL 50 700 Td 1 Tc(Una )Tj 0 Tc[(l)-50(inea)]TJ T*(y otra)Tj ET", []string{"Una linea\ny otra"}},
		{"comillas", "BT /F1 12 Tf 14 TL 50 700 Td (Una) Tj (Dos) ' 3 1 (Tres y) \" ET", []string{"Una\nDos\nTres y"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", caja)
			ts := bloquesDe(t, d)
			if hay := losTextos(ts); !slices.Equal(hay, c.quiere) {
				t.Fatalf("hay %q y no %q", hay, c.quiere)
			}
			antes := pintada(t, d, 0)
			tinta, _ := tintaEn(antes, nil)
			ocupan := ts[0].Rect
			var ids []string
			for _, b := range ts {
				ocupan, ids = unirCajas(ocupan, b.Rect), append(ids, b.ID)
			}
			tinta[0], tinta[1], tinta[2], tinta[3] = tinta[0]+40, tinta[1]+590, tinta[2]+40, tinta[3]+590
			if ts[0].Giro == 0 && (math.Abs(tinta[0]-ocupan[0]) > 2.5 || math.Abs(tinta[2]-ocupan[2]) > 2.5 || tinta[1] < ocupan[1] || tinta[3] > ocupan[3]+1) {
				t.Errorf("ocupa %.1f y se ve en %.1f", ocupan, tinta)
			}
			cambiado := func(c CambioDeTextoPuesto) *image.RGBA {
				t.Helper()
				c.IDs = ids
				out, err := CambiarTextoPuestoPDF(d, c)
				if err != nil {
					t.Fatal(err)
				}
				return pintada(t, reabrir(t, out), 0)
			}
			if _, queda := tintaEn(cambiado(CambioDeTextoPuesto{Quitar: true}), nil); queda {
				t.Error("queda algo al quitarlo")
			}
			if n := muyDistintos(antes, cambiado(CambioDeTextoPuesto{Color: "#000000"}), 0, 0); n > 0 {
				t.Errorf("con otro color cambian %d píxeles", n)
			}
			if n := muyDistintos(antes, cambiado(CambioDeTextoPuesto{Mover: [2]float64{36, -20}}), 72, 40); n > 0 {
				t.Errorf("movido cambian %d píxeles", n)
			}
			if n := muyDistintos(antes, cambiado(CambioDeTextoPuesto{Hacer: hacerTrazar}), 0, 0); n > 0 {
				t.Errorf("en trazados cambian %d píxeles", n)
			}
		})
	}
}

// muyDistintos cuenta los píxeles que se ven distintos en b, corrido en dx y dy, y en a.
func muyDistintos(a, b *image.RGBA, dx, dy int) int {
	n := 0
	for y := range a.Rect.Dy() - dy {
		for x := range a.Rect.Dx() - dx {
			if p, q := a.RGBAAt(x, y), b.RGBAAt(x+dx, y+dy); max(int(p.R)-int(q.R), int(q.R)-int(p.R)) > 60 {
				n++
			}
		}
	}
	return n
}

const (
	parrafo1 = "El texto de un parrafo largo que ocupa varios"
	parrafo2 = "renglones se junta en un solo bloque aunque cada"
	parrafo3 = "uno vaya por su cuenta."
	parrafo  = parrafo1 + " " + parrafo2 + " " + parrafo3
)

func hojaConParrafo(t *testing.T) *PDFDoc {
	t.Helper()
	return hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, parrafo1, parrafo2, parrafo3), "", "")
}

// Al escribir en un párrafo se reparten otra vez sus renglones desde el que cambia, y los
// demás se quedan como estaban.
func TestReescribirUnParrafo(t *testing.T) {
	const negro = " Helvetica 12 #000000:"
	con := func(de, a string) *string { return ptr(strings.Replace(parrafo, de, a, 1)) }
	casos := []struct {
		nombre string
		c      CambioDeTextoPuesto
		quiere []string
	}{
		{
			"mover",
			CambioDeTextoPuesto{Mover: [2]float64{10, -20}},
			[]string{"60,680-299" + negro + parrafo1, "60,666-329" + negro + parrafo2, "60,652-188" + negro + parrafo3},
		},
		{
			"una palabra por otra",
			CambioDeTextoPuesto{Texto: con("junta", "une")},
			[]string{"50,700-289" + negro + parrafo1, "50,686-313" + negro + "renglones se une en un solo bloque aunque cada", "50,672-178" + negro + parrafo3},
		},
		{
			"una palabra más",
			CambioDeTextoPuesto{Texto: con("texto", "texto larguisimo")},
			[]string{
				"50,700-312" + negro + "El texto larguisimo de un parrafo largo que ocupa", "50,686-281" + negro + "varios renglones se junta en un solo bloque",
				"50,672-251" + negro + "aunque cada uno vaya por su cuenta.",
			},
		},
		{
			"una más corta, que cabe en el de arriba",
			CambioDeTextoPuesto{Texto: con("renglones se", "a ganar")},
			[]string{
				"50,700-299" + negro + parrafo1 + " a", "50,686-304" + negro + "ganar junta en un solo bloque aunque cada uno",
				"50,672-155" + negro + "vaya por su cuenta.",
			},
		},
		{
			"otra que no cabe",
			CambioDeTextoPuesto{Texto: con("renglones", "columnas")},
			[]string{"50,700-289" + negro + parrafo1, "50,686-317" + negro + "columnas se junta en un solo bloque aunque cada", "50,672-178" + negro + parrafo3},
		},
		{
			"con espacios a los lados",
			CambioDeTextoPuesto{Texto: ptr("   " + parrafo1 + "   uno      renglones largos  ")},
			[]string{"60,700-299" + negro + parrafo1, "50,686-179" + negro + "uno      renglones largos"},
		},
		{
			"un párrafo que se parte",
			CambioDeTextoPuesto{Texto: con(" se junta", "\nse junta")},
			[]string{
				"50,700-289" + negro + parrafo1, "50,686-103" + negro + "renglones", "50,672-315" + negro + "se junta en un solo bloque aunque cada uno vaya",
				"50,658-126" + negro + "por su cuenta.",
			},
		},
		{
			"una frase al final",
			CambioDeTextoPuesto{Texto: ptr(parrafo + " Y otra frase mas que no cabe en lo que queda.")},
			[]string{
				"50,700-289" + negro + parrafo1, "50,686-319" + negro + parrafo2, "50,672-309" + negro + parrafo3 + " Y otra frase mas que no",
				"50,658-169" + negro + "cabe en lo que queda.",
			},
		},
		{
			"sin el principio",
			CambioDeTextoPuesto{Texto: con("El texto de un ", "")},
			[]string{
				"50,700-314" + negro + "parrafo largo que ocupa varios renglones se junta", "50,686-306" + negro + "en un solo bloque aunque cada uno vaya por su",
				"50,672-89" + negro + "cuenta.",
			},
		},
		{"sin nada", CambioDeTextoPuesto{Texto: ptr(" \n")}, []string{}},
		{"quitar", CambioDeTextoPuesto{Quitar: true}, []string{}},
		{
			"más estrecho",
			CambioDeTextoPuesto{Ancho: 150},
			[]string{
				"50,700-195" + negro + "El texto de un parrafo largo", "50,686-197" + negro + "que ocupa varios renglones", "50,672-190" + negro + "se junta en un solo bloque",
				"50,658-192" + negro + "aunque cada uno vaya por", "50,644-105" + negro + "su cuenta.",
			},
		},
		{
			"más ancho",
			CambioDeTextoPuesto{Ancho: 400},
			[]string{"50,700-450" + negro + parrafo1 + " renglones se junta en un solo", "50,686-290" + negro + "bloque aunque cada uno vaya por su cuenta."},
		},
		{
			"centrado",
			CambioDeTextoPuesto{Alinear: alinearCentro},
			[]string{"65,700-304" + negro + parrafo1, "50,686-319" + negro + parrafo2, "120,672-248" + negro + parrafo3},
		},
		{
			"a la derecha",
			CambioDeTextoPuesto{Alinear: alinearDerecha},
			[]string{"79,700-319" + negro + parrafo1, "50,686-319" + negro + parrafo2, "191,672-319" + negro + parrafo3},
		},
		{
			"justificado",
			CambioDeTextoPuesto{Alinear: justificado},
			[]string{"50,700-319" + negro + parrafo1, "50,686-319" + negro + parrafo2, "50,672-178" + negro + parrafo3},
		},
		{
			"el doble de grande",
			CambioDeTextoPuesto{Tamano: 24},
			[]string{
				"50,700-279 Helvetica 24 #000000:El texto de un parrafo", "50,672-293 Helvetica 24 #000000:largo que ocupa varios",
				"50,644-313 Helvetica 24 #000000:renglones se junta en un", "50,616-318 Helvetica 24 #000000:solo bloque aunque cada",
				"50,588-306 Helvetica 24 #000000:uno vaya por su cuenta.",
			},
		},
		{
			"de otro color",
			CambioDeTextoPuesto{Color: "#ff0000"},
			[]string{"50,700-289 Helvetica 12 #ff0000:" + parrafo1, "50,686-319 Helvetica 12 #ff0000:" + parrafo2, "50,672-178 Helvetica 12 #ff0000:" + parrafo3},
		},
		{
			"en negrita",
			CambioDeTextoPuesto{Negrita: ptr(true)},
			[]string{
				"50,700-308 Helvetica-Bold 12 #000000:" + parrafo1, "50,686-308 Helvetica-Bold 12 #000000:renglones se junta en un solo bloque aunque",
				"50,672-218 Helvetica-Bold 12 #000000:cada " + parrafo3,
			},
		},
	}
	for _, c := range casos {
		if hay := loPintado(t, cambiadoTexto(t, hojaConParrafo(t), 0, c.c), 0); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
	}
}

// Desde y Hasta cambian la letra de una parte, y el resto del renglón le hace sitio.
func TestCambiarLaLetraDeUnaParte(t *testing.T) {
	const antes, despues = " Helvetica 12 #000000:El  ", "  Helvetica 12 #000000:de un parrafo largo que ocupa varios"
	for _, c := range []struct {
		c      CambioDeTextoPuesto
		quiere string
	}{
		{CambioDeTextoPuesto{Color: "#ff0000"}, "50,700-289" + antes + "Helvetica 12 #ff0000:texto" + despues},
		{CambioDeTextoPuesto{Negrita: ptr(true)}, "50,700-292" + antes + "Helvetica-Bold 12 #000000:texto" + despues},
		{CambioDeTextoPuesto{Cursiva: ptr(true)}, "50,700-289" + antes + "LiberationSans-Italic 12 #000000:texto" + despues},
		{CambioDeTextoPuesto{Fuente: familiaRemate}, "50,700-287" + antes + "LiberationSerif 12 #000000:texto" + despues},
		{CambioDeTextoPuesto{Tamano: 18}, "50,700-302" + antes + "Helvetica 18 #000000:texto" + despues},
	} {
		c.c.Desde, c.c.Hasta = 3, 8
		d := cambiadoTexto(t, hojaConParrafo(t), 0, c.c)
		if hay := loPintado(t, d, 0); len(hay) != 3 || hay[0] != c.quiere {
			t.Errorf("%+v:\n hay %q\n quiere %q", c.c, hay, c.quiere)
		}
		if b := unTexto(t, d); b.Texto != parrafo || len(b.Tramos) != 3 || b.Tramos[0].Hasta != 3 || b.Tramos[1].Hasta != 9 || b.Tramos[2].Hasta != len(parrafo) {
			t.Errorf("%+v: se lee %q en %+v", c.c, b.Texto, b.Tramos)
		}
	}
	if b := unTexto(t, hojaConParrafo(t)); b.Tramos != nil {
		t.Errorf("con una sola letra no hay tramos: %+v", b.Tramos)
	}
}

// Una línea sola crece hasta el borde de la hoja, y solo entonces se parte.
func TestReescribirUnaLinea(t *testing.T) {
	const larga = "Una linea que ahora dice bastante mas de lo que decia antes"
	for _, c := range []struct {
		x      float64
		c      CambioDeTextoPuesto
		quiere []string
	}{
		{50, CambioDeTextoPuesto{Texto: ptr(larga)}, []string{"50,700-376 Helvetica 12 #000000:" + larga}},
		{
			400,
			CambioDeTextoPuesto{Texto: ptr(larga)},
			[]string{"400,700-583 Helvetica 12 #000000:Una linea que ahora dice bastante", "400,686-540 Helvetica 12 #000000:mas de lo que decia antes"},
		},
		{50, CambioDeTextoPuesto{Tamano: 24}, []string{"50,700-151 Helvetica 24 #000000:Una linea"}},
	} {
		d := hojaDeTexto(t, lineas("F1", 12, c.x, 700, 14, "Una linea"), "", "")
		if hay := loPintado(t, cambiadoTexto(t, d, 0, c.c), 0); !slices.Equal(hay, c.quiere) {
			t.Errorf("%+v:\n hay %q\n quiere %q", c.c, hay, c.quiere)
		}
	}
}

// contenidoDe es el contenido de la página, sin contar los espacios de más.
func contenidoDe(t *testing.T, d *PDFDoc) string {
	t.Helper()
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(b)), " ")
}

// Lo que se cambia se escribe en su sitio, y lo que le sigue en el contenido queda igual: con
// su letra, su color, su espaciado y donde estaba.
func TestLoQueRodeaAUnTextoSigueIgual(t *testing.T) {
	const fila = "BT /F1 12 Tf 50 700 Td [(Nombre) -9000 (Edad) -9000 (Ciudad)] TJ ( sigue) Tj ET"
	hebreo := []string{
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 10 0 R >>`,
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 2 beginbfchar <41> <05D0> <42> <05D1> endbfchar")),
	}
	casos := []struct {
		nombre, contenido string
		n                 int
		c                 CambioDeTextoPuesto
		quiere            []string
		queda             string
		extra             []string
	}{
		{
			"girado y a escala", "0.5 0 0 0.5 100 100 cm BT /F1 24 Tf 0 1 -1 0 100 100 Tm (Sube) Tj ET", 0,
			CambioDeTextoPuesto{Texto: ptr("Baja"), Mover: [2]float64{10, 0}},
			[]string{"150,-160-174 Helvetica 12 #000000:Baja"},
			"0.5 0 0 0.5 100 100 cm BT /F1 24 Tf 0 1 -1 0 100 100 Tm 0 1 -1 0 120 100 Tm [<42616A61>] TJ ET", nil,
		},
		{
			"quitar deja el hueco a lo que sigue", "BT /F1 12 Tf 50 700 Td (Uno) Tj 1 0 0 rg /F1 30 Tf [-9000 (Dos)] TJ ET", 0,
			CambioDeTextoPuesto{Quitar: true},
			[]string{"342,700-395 Helvetica 30 #ff0000:Dos"},
			"BT /F1 12 Tf 50 700 Td [-1834] TJ 1 0 0 rg /F1 30 Tf [-9000 (Dos)] TJ ET", nil,
		},
		{
			"y cambiarlo también", "BT /F1 12 Tf 50 700 Td (Uno) Tj 1 0 0 rg /F1 30 Tf [-9000 (Dos)] TJ ET", 0,
			CambioDeTextoPuesto{Texto: ptr("Otro"), Mover: [2]float64{0, 50}, Color: "#00ff00"},
			[]string{"50,750-73 Helvetica 12 #00ff00:Otro", "342,700-395 Helvetica 30 #ff0000:Dos"},
			"BT /F1 12 Tf 50 700 Td 0 1 0 rg 1 0 0 1 50 750 Tm [<4F74726F>] TJ 0 g 1 0 0 1 50 700 Tm [-1834] TJ 1 0 0 rg /F1 30 Tf [-9000 (Dos)] TJ ET", nil,
		},
		{
			"comillas", `BT /F1 12 Tf 14 TL 50 700 Td (Una) Tj (Dos) ' 3 1 (Tres) " (Cua tro) ' ET`, 0,
			CambioDeTextoPuesto{Texto: ptr("Una\nDos\nTrece\nCua tro")},
			[]string{"50,700-72 Helvetica 12 #000000:Una", "50,686-71 Helvetica 12 #000000:Dos", "50,672-86 Helvetica 12 #000000:Trece", "50,658-99 Helvetica 12 #000000:Cua tro"},
			"BT /F1 12 Tf 14 TL 50 700 Td (Una) Tj (Dos) ' 3 Tw 1 Tc /SytueTexto << /Alinear /izquierda /Sigue 0 /Viene 0 >> BDC 0 Tw 1 0 0 1 50 672 Tm [<5472656365>] TJ EMC 3 Tw 1 0 0 1 50 672 Tm (Cua tro) ' ET", nil,
		},
		{
			"quitar comillas", `BT /F1 12 Tf 14 TL 50 700 Td (Una) Tj (Dos) ' 3 1 (Tres) " ET BT /F1 12 Tf 300 700 Td (Cua tro) Tj ET`, 0,
			CambioDeTextoPuesto{Quitar: true},
			[]string{"300,700-349 Helvetica 12 #000000:Cua tro"},
			"BT /F1 12 Tf 14 TL 50 700 Td T* 3 Tw 1 Tc T* ET BT /F1 12 Tf 300 700 Td (Cua tro) Tj ET", nil,
		},
		{
			"quitar una celda", fila, 1,
			CambioDeTextoPuesto{Quitar: true},
			[]string{"50,700-93 Helvetica 12 #000000:Nombre", "337,700-407 Helvetica 12 #000000:Ciudad sigue"},
			"BT /F1 12 Tf 50 700 Td 1 0 0 1 50 700 Tm [<4E6F6D627265>] TJ 1 0 0 1 336.692 700 Tm [<436975646164>] TJ 1 0 0 1 50 700 Tm [-27059] TJ ( sigue) Tj ET", nil,
		},
		{
			"mover una celda", fila, 1,
			CambioDeTextoPuesto{Mover: [2]float64{0, 30}},
			[]string{"201,730-229 Helvetica 12 #000000:Edad", "50,700-93 Helvetica 12 #000000:Nombre", "337,700-407 Helvetica 12 #000000:Ciudad sigue"},
			"", nil,
		},
		{
			"cambiar una celda", fila, 1,
			CambioDeTextoPuesto{Texto: ptr("Años")},
			[]string{"201,700-228 Helvetica 12 #000000:Años", "50,700-93 Helvetica 12 #000000:Nombre", "337,700-407 Helvetica 12 #000000:Ciudad sigue"},
			"", nil,
		},
		{
			"una letra solo perfilada", "BT 1 Tr 1 0 0 RG /F1 12 Tf 50 700 Td (Hueca) Tj ET", 0,
			CambioDeTextoPuesto{Color: "#0000ff"},
			[]string{"50,700-85 Helvetica 12 #0000ff:Hueca"},
			"BT 1 Tr 1 0 0 RG /F1 12 Tf 50 700 Td 0 0 1 rg 0 0 1 RG 1 0 0 1 50 700 Tm (Hueca) Tj 0 g 1 0 0 RG ET", nil,
		},
		{
			"con espaciado, estrechada y subida", "BT 1 Tc 2 Tw 80 Tz 3 Ts /F1 12 Tf 50 700 Td (Una cosa) Tj ET", 0,
			CambioDeTextoPuesto{Texto: ptr("Una casa")},
			[]string{"50,700-99 Helvetica 12 #000000:Una casa"},
			"BT 1 Tc 2 Tw 80 Tz 3 Ts /F1 12 Tf 50 700 Td 0 Tw 1 0 0 1 50 700 Tm [<556E6120>-166.667<63617361>] TJ 2 Tw ET", nil,
		},
		{
			"lo que solo se mueve también se pinta de otro color", "BT /F5 12 Tf 50 700 Td (AB) Tj ET", 0,
			CambioDeTextoPuesto{Color: "#ff0000", Tamano: 24},
			[]string{"50,700-82 Helvetica 24 #ff0000:אב"},
			"BT /F5 12 Tf 50 700 Td 1 0 0 rg 2 0 0 2 50 700 Tm (AB) Tj 0 g ET", hebreo,
		},
		{
			"una sombra", "BT 0.5 g /F1 12 Tf 50.6 699.4 Td (Sombra) Tj 0 g -0.6 0.6 Td (Sombra) Tj ET", 0,
			CambioDeTextoPuesto{Texto: ptr("Sol")},
			[]string{"50,700-67 Helvetica 12 #000000:Sol"},
			"BT 0.5 g /F1 12 Tf 50.6 699.4 Td 0 g -0.6 0.6 Td 1 0 0 1 50 700 Tm [<536F6C>] TJ ET", nil,
		},
		{
			"un exponente", "BT /F1 12 Tf 50 700 Td (x) Tj /F1 7 Tf 5 Ts (2) Tj 0 Ts /F1 12 Tf ( y) Tj ET", 0,
			CambioDeTextoPuesto{Texto: ptr("x23 y z"), Tamano: 24},
			[]string{"50,700-115 Helvetica 24 #000000:x Helvetica 14 #000000:23  Helvetica 24 #000000:y z"},
			"", nil,
		},
		{
			"un acento escrito aparte", `BT /F1 12 Tf 50 700 Td [(na\250) 305 (ive bien)] TJ ET`, 0,
			CambioDeTextoPuesto{Texto: ptr("naïve mal")},
			[]string{"50,700-102 Helvetica 12 #000000:naïve mal"},
			"BT /F1 12 Tf 50 700 Td 1 0 0 1 50 700 Tm [<6E61A8>305<697665206D616C>] TJ ET", nil,
		},
		{
			"un guion a final de renglón", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que se parte en una pala-", "bra y sigue."), 0,
			CambioDeTextoPuesto{Texto: ptr("El texto de un parrafo que se parte en una palabra y ya.")},
			[]string{"50,700-305 Helvetica 12 #000000:El texto de un parrafo que se parte en una pala-", "50,686-96 Helvetica 12 #000000:bra y ya."},
			"", nil,
		},
		{
			"una lista más estrecha", lineas("F1", 12, 70, 700, 14, "Primero de la lista") + lineas("F1", 12, 50, 700, 14, "\\225"), 0,
			CambioDeTextoPuesto{Ancho: 90},
			[]string{"50,700-129 Helvetica 12 #000000:•\tPrimero de", "70,686-104 Helvetica 12 #000000:la lista"},
			"", nil,
		},
	}
	for _, c := range casos {
		d := cambiadoTexto(t, hojaDeTexto(t, c.contenido, "", "", c.extra...), c.n, c.c)
		if hay := loPintado(t, d, 0); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
		if hay := contenidoDe(t, d); c.queda != "" && hay != c.queda {
			t.Errorf("%s: queda escrito\n %s\n y no\n %s", c.nombre, hay, c.queda)
		}
	}
}

// Una letra que la fuente no tiene sale de otra, y se dice cuántas.
func TestLaLetraDeUnTextoCambiado(t *testing.T) {
	casos := []struct {
		nombre, contenido string
		c                 CambioDeTextoPuesto
		quiere            string
		sustituidas       int
		extra             []string
	}{
		{
			"la negrita que ya hay en la página", "BT /F1 12 Tf 50 700 Td (Una ) Tj /F2 12 Tf (palabra) Tj ET",
			CambioDeTextoPuesto{Negrita: ptr(false)},
			"50,700-115 Helvetica 12 #000000:Una palabra", 0, nil,
		},
		{
			"griego en Helvetica", "BT /F1 12 Tf 50 700 Td (Una palabra) Tj ET",
			CambioDeTextoPuesto{Texto: ptr("Una λέξη")},
			"50,700-99 Helvetica 12 #000000:Una  LiberationSans 12 #000000:λέξη", 4, nil,
		},
		{
			"y en Times, en negrita", "BT /F3 12 Tf 50 700 Td (Una palabra) Tj ET",
			CambioDeTextoPuesto{Texto: ptr("Una λέξη"), Negrita: ptr(true)},
			"50,700-98 LiberationSerif-Bold 12 #000000:Una λέξη", 7, nil,
		},
		{
			"tipo 3", "BT /F5 1 Tf 12 0 0 12 50 700 Tm (ABAB) Tj ET",
			CambioDeTextoPuesto{Texto: ptr("BBA x")},
			"50,700-77  12 #000000:BBA  LiberationSans 12 #000000:x", 1, cuadrosType3("0.001 0 0 0.001 0 0", 500),
		},
	}
	for _, c := range casos {
		d := hojaDeTexto(t, c.contenido, "", "", c.extra...)
		c.c.IDs = []string{unTexto(t, d).ID}
		out, informe, err := cambiarTextoPuesto(d, c.c)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if hay := loPintado(t, reabrir(t, out), 0); !slices.Equal(hay, []string{c.quiere}) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
		if informe.sustituidas != c.sustituidas {
			t.Errorf("%s: dice que sustituye %d letras y no %d", c.nombre, informe.sustituidas, c.sustituidas)
		}
	}
}

// Un texto que se saca de su recorte, o de debajo de lo que se pinta después, se ve entero.
func TestSacarUnTextoDeSuSitio(t *testing.T) {
	t.Parallel()
	fuente := cuadrosType3("0.001 0 0 0.001 0 0", 1000)
	fuente = append(fuente[:1:1], "null", "null", "null", "null", fuente[1], fuente[2])
	hoja := func(contenido string) *PDFDoc {
		return paginasDe200(t, "/Font << /F5 5 0 R >>", []string{contenido}, fuente...)
	}
	const cuadroA = "BT 1 0 0 rg /F5 40 Tf 20 20 Td (A) Tj ET"
	casos := []struct{ nombre, contenido, quiere string }{
		{"recortado", "q 0 0 100 100 re W n " + cuadroA + " Q", ".R"},
		{"debajo del fondo de otra celda", cuadroA + " 0 0 1 rg 100 100 60 60 re f", ".R"},
		{"ya debajo de lo que lo tapa", cuadroA + " 0 0 1 rg 10 10 170 170 re f", "AA"},
	}
	for _, c := range casos {
		d := cambiadoTexto(t, hoja(c.contenido), 0, CambioDeTextoPuesto{Mover: [2]float64{100, 100}})
		if hay := coloresEn(t, d, 0, [2]int{40, 34}, [2]int{140, 134}); hay != c.quiere {
			t.Errorf("%s: se ve %s y no %s", c.nombre, hay, c.quiere)
		}
	}
}

// Cambiar un texto de un formulario que se pinta dos veces solo lo cambia donde se pide.
func TestCambiarElTextoDeUnFormularioRepetido(t *testing.T) {
	form := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Resources << /Font << /F1 5 0 R >> >>", []byte("BT /F1 12 Tf 50 700 Td (Dentro) Tj ET"))
	d := hojaDeTexto(t, "q 1 0 0 1 0 -100 cm /Fm Do Q q 1 0 0 1 200 0 cm /Fm Do Q", "/XObject << /Fm 10 0 R >>", "", `<< >>`, form)
	quiere := []string{"50,600-86 Helvetica 12 #000000:Dentro", "250,700-281 Helvetica 12 #000000:Fuera"}
	if hay := loPintado(t, cambiadoTexto(t, d, 1, CambioDeTextoPuesto{Texto: ptr("Fuera")}), 0); !slices.Equal(hay, quiere) {
		t.Errorf("hay %q", hay)
	}
}

// El /ActualText de lo que se reescribe diría lo de antes; al moverlo sigue diciendo la verdad.
func TestElActualTextDeUnTextoCambiado(t *testing.T) {
	d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td /Span << /ActualText (oficina) /Lang (es) >> BDC (oXcina) Tj EMC ET", "", "")
	if s := contenidoDe(t, cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Mover: [2]float64{5, 0}})); !strings.Contains(s, "/ActualText") {
		t.Errorf("movido: %s", s)
	}
	otro := cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: ptr("taller")})
	if s := contenidoDe(t, otro); strings.Contains(s, "ActualText") || !strings.Contains(s, "/Lang") {
		t.Errorf("reescrito: %s", s)
	}
	if b := unTexto(t, otro); b.Texto != "taller" {
		t.Errorf("se lee %q", b.Texto)
	}
}

// Varios bloques a la vez, de una página que no es la primera.
func TestCambiarVariosTextosALaVez(t *testing.T) {
	const dos = "BT /F1 12 Tf 20 150 Td (Uno) Tj 0 -100 Td (Dos) Tj ET"
	d := paginasDe200(t, "/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >>", []string{dos, dos})
	ts, err := d.TextosDeLaPagina(1)
	if err != nil || len(ts) != 2 {
		t.Fatal(ts, err)
	}
	c := CambioDeTextoPuesto{Pagina: 1, IDs: []string{ts[0].ID, ts[1].ID}, Color: "#0000ff", Mover: [2]float64{30, 0}}
	out, err := CambiarTextoPuestoPDF(d, c)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	if hay := loPintado(t, d, 0); !slices.Equal(hay, []string{"20,150-42 Helvetica 12 #000000:Uno", "20,50-41 Helvetica 12 #000000:Dos"}) {
		t.Errorf("en la primera: %q", hay)
	}
	if hay := loPintado(t, d, 1); !slices.Equal(hay, []string{"50,150-72 Helvetica 12 #0000ff:Uno", "50,50-71 Helvetica 12 #0000ff:Dos"}) {
		t.Errorf("en la segunda: %q", hay)
	}
}

// Un texto nuevo se pone como se ve la hoja, encima de lo que hay, y ocupa el ancho pedido.
func TestPonerUnTexto(t *testing.T) {
	const larga = "Un texto nuevo que ocupa mas de un renglon"
	casos := []struct {
		nombre, pagina string
		t              TextoNuevo
		quiere         []string
		giro           float64
	}{
		{
			"en su ancho", "",
			TextoNuevo{Rect: [4]float64{100, 600, 220, 700}, Texto: larga, Tamano: 10},
			[]string{"100,691-217 LiberationSans 10 #000000:Un texto nuevo que ocupa", "100,679-183 LiberationSans 10 #000000:mas de un renglon"},
			0,
		},
		{
			"sin ancho, hasta el borde", "",
			TextoNuevo{Rect: [4]float64{400, 700, 400, 700}, Texto: larga, Tamano: 12, Color: "#ff0000", Negrita: true, Fuente: familiaRemate},
			[]string{"400,689-588 LiberationSerif-Bold 12 #ff0000:Un texto nuevo que ocupa mas de un", "400,675-439 LiberationSerif-Bold 12 #ff0000:renglon"},
			0,
		},
		{
			"centrado y en cursiva", "",
			TextoNuevo{Rect: [4]float64{100, 600, 300, 700}, Texto: "Uno\nDos", Tamano: 10, Cursiva: true, Alinear: alinearCentro},
			[]string{"191,691-209 LiberationSans-Italic 10 #000000:Uno", "191,679-209 LiberationSans-Italic 10 #000000:Dos"},
			0,
		},
		{
			"en una hoja girada", "/Rotate 90",
			TextoNuevo{Rect: [4]float64{100, 100, 200, 400}, Texto: "Derecho", Tamano: 10},
			[]string{"100,-109-138 LiberationSans 10 #000000:Derecho"},
			0,
		},
		{
			"cabeza abajo y sin ancho", "/Rotate 180",
			TextoNuevo{Rect: [4]float64{200, 100, 200, 100}, Texto: larga, Tamano: 12},
			[]string{"-200,-111--17 LiberationSans 12 #000000:Un texto nuevo que ocupa mas de", "-200,-125--143 LiberationSans 12 #000000:un renglon"},
			0,
		},
	}
	for _, c := range casos {
		d := hojaDeTexto(t, "q 2 0 0 2 0 0 cm 1 0 0 rg", "", c.pagina)
		out, err := PonerTextoPDF(d, c.t)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		d = reabrir(t, out)
		if hay := loPintado(t, d, 0); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
		if b := unTexto(t, d); b.Giro != 0 {
			t.Errorf("%s: se ve girado %g", c.nombre, b.Giro)
		}
	}
}

// Un texto nuevo solo cambia su página, y lo demás del documento sigue entero.
func TestPonerUnTextoEnUnaDeVarias(t *testing.T) {
	d := reabrir(t, pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [7 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 /MediaBox [0 0 600 800] >>`,
		`<< /Type /Page /Parent 2 0 R >>`, `<< /Type /Page /Parent 2 0 R /Annots [7 0 R] >>`, `<< /Type /Page /Parent 2 0 R >>`,
		`<< >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (Nombre) /V (Ana) /P 4 0 R /Rect [50 50 200 70] /DA (/Helv 12 Tf 0 g) >>`,
	}))
	out, err := PonerTextoPDF(d, TextoNuevo{Pagina: 1, Rect: [4]float64{100, 600, 300, 700}, Texto: "Hola", Tamano: 10})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	for i, quiere := range []int{0, 1, 0} {
		if hay := loPintado(t, d, i); len(hay) != quiere {
			t.Errorf("página %d: %q", i+1, hay)
		}
	}
	if cs := d.CamposDelFormulario(); len(cs) != 1 || cs[0].Valor != "Ana" {
		t.Errorf("el formulario queda en %+v", cs)
	}
}

// conUnicode son una fuente con las letras y las anchuras de Helvetica que dicen ser otras: las de
// los pares, código y texto en hexadecimal. Va en el objeto n, y su tabla, en el siguiente.
func conUnicode(n int, base, mas string, pares ...string) []string {
	return []string{
		fmt.Sprintf(`<< /Type /Font /Subtype /Type1 /BaseFont /%s /ToUnicode %d 0 R %s >>`, base, n+1, mas),
		flujoPDF("", []byte(fmt.Sprintf("1 begincodespacerange <00> <ff> endcodespacerange %d beginbfchar %s endbfchar", len(pares), strings.Join(pares, " ")))),
	}
}

// El reparto de los renglones respeta por dónde se puede partir, las sangrías y las listas, y
// las letras nuevas salen de donde las haya.
func TestLoQueVaSubidoEnUnTexto(t *testing.T) {
	for _, contenido := range []string{
		"BT /F1 12 Tf 50 700 Td (nota) Tj /F1 7 Tf 5 Ts (12) Tj /F1 12 Tf 0 Ts ( y sigue) Tj ET",
		"BT /F1 12 Tf 50 700 Td (nota) Tj /F1 7 Tf 24.02 5 Td (12) Tj /F1 12 Tf 7.78 -5 Td ( y sigue) Tj ET",
	} {
		d := hojaDeTexto(t, contenido, "", "")
		for _, c := range []*CambioDeTextoPuesto{nil, {Texto: ptr("la nota12 y sigue")}} {
			delante := 0
			if c != nil {
				d, delante = cambiadoTexto(t, d, 0, *c), 3
			}
			b := unTexto(t, d)
			if len(b.Tramos) != 3 || b.Tramos[0].Subida != 0 || b.Tramos[0].Hasta != 4+delante || b.Tramos[1].Subida != 5 || b.Tramos[2].Subida != 0 {
				t.Errorf("%s: %q en %+v", contenido, b.Texto, b.Tramos)
			}
		}
	}
}

func TestRepartirElTexto(t *testing.T) {
	const h12 = " Helvetica 12 #000000:"
	chino := conUnicode(9, "Helvetica", "/FirstChar 97 /LastChar 101 /Widths [1000 1000 1000 1000 1000]", "<61> <65E5>", "<62> <672C>", "<63> <8A9E>", "<64> <3002>", "<65> <300C>")
	aMedias := conUnicode(9, "Helvetica", "/Encoding << /Differences [97 /g1 /g2 /g3] >>", "<61> <0061>", "<62> <0062>", "<63> <FFFD>")
	tipo3 := cuadrosType3("0.001 0 0 0.001 0 0", 500)
	var justas strings.Builder
	for i, x := range []string{parrafo1, parrafo2, "uno vaya por su cuenta, que es lo que", "suele pasar."} {
		tw := (270 - anchoDe(t, x)) / float64(strings.Count(x, " "))
		if i == 3 {
			tw = 0
		}
		fmt.Fprintf(&justas, "BT /F1 12 Tf %.4f Tw 50 %d Td (%s) Tj ET\n", tw, 700-14*i, x)
	}
	sangrado := lineas("F1", 12, 70, 700, 14, parrafo1) + lineas("F1", 12, 50, 686, 14, parrafo2, parrafo3)
	otro := sangrado + lineas("F1", 12, 70, 658, 14, "Otro.")
	sigue := strings.Split(justas.String(), "BT /F1 12 Tf 0.0000")[0]
	sangrados := []string{"70,700-309" + h12 + parrafo1, "50,686-319" + h12 + parrafo2, "50,672-178" + h12 + parrafo3}
	lista := lineas("F1", 12, 70, 700, 14, "Primero", "Segundo") + lineas("F1", 12, 50, 700, 14, "\\225", "\\225")
	casos := []struct {
		nombre, contenido string
		c                 CambioDeTextoPuesto
		quiere            []string
		extra             []string
	}{
		{"una palabra que no cabe", lineas("F1", 12, 50, 700, 14, "corto"), CambioDeTextoPuesto{Texto: ptr("Supercalifragilistico"), Ancho: 60}, []string{"50,700-107" + h12 + "Supercalifr", "50,686-96" + h12 + "agilistico"}, nil},
		{"un elemento más en la lista", lista, CambioDeTextoPuesto{Texto: ptr("•\tPrimero\n•\tSegundo\n•\tTercero")}, []string{"50,700-112" + h12 + "•\tPrimero", "50,686-118" + h12 + "•\tSegundo", "50,672-111" + h12 + "•\tTercero"}, nil},
		{"y uno largo", lista, CambioDeTextoPuesto{Texto: ptr("•\tPrimero de los de la lista\n•\tSegundo"), Ancho: 90}, []string{"50,700-129" + h12 + "•\tPrimero de", "70,686-139" + h12 + "los de la lista", "50,672-118" + h12 + "•\tSegundo"}, nil},
		{"una sin sangrar", lineas("F1", 12, 70, 700, 14, "Primero de los de la lista") + lineas("F1", 12, 50, 686, 14, "que hay") + lineas("F1", 12, 50, 700, 14, "\\225"), CambioDeTextoPuesto{Texto: ptr("•\tPrimero de los de la lista que ahora hay")}, []string{"50,700-201" + h12 + "•\tPrimero de los de la lista", "50,686-127" + h12 + "que ahora hay"}, nil},
		{"un tabulador que no es de una lista", lineas("F1", 12, 50, 700, 14, "corto"), CambioDeTextoPuesto{Texto: ptr("Total\tde lo que se paga"), Ancho: 90}, []string{"50,700-129" + h12 + "Total de lo que", "50,686-93" + h12 + "se paga"}, nil},
		{"chino", "BT /F5 12 Tf 50 700 Td (abcabdabc) Tj ET", CambioDeTextoPuesto{Ancho: 60}, []string{"50,700-98" + h12 + "日本語日", "50,686-110" + h12 + "本。日本語"}, chino},
		{"y más estrecho", "BT /F5 12 Tf 50 700 Td (abcabeabc) Tj ET", CambioDeTextoPuesto{Ancho: 72}, []string{"50,700-110" + h12 + "日本語日本", "50,686-98" + h12 + "「日本語"}, chino},
		{"una palabra compuesta", lineas("F1", 12, 50, 700, 14, "El eje norte-sur"), CambioDeTextoPuesto{Ancho: 80}, []string{"50,700-115" + h12 + "El eje norte-", "50,686-67" + h12 + "sur"}, nil},
		{"un guion suelto", lineas("F1", 12, 50, 700, 14, "Baja -a veces- mucho"), CambioDeTextoPuesto{Ancho: 40}, []string{"50,700-88" + h12 + "Baja -a", "50,686-85" + h12 + "veces-", "50,671-86" + h12 + "mucho"}, nil},
		{"renglones en blanco", lineas("F1", 12, 50, 700, 14, "Uno", "Dos"), CambioDeTextoPuesto{Texto: ptr("Uno\n\nDos")}, []string{"50,700-72" + h12 + "Uno", "50,672-71" + h12 + "Dos"}, nil},
		{"un espacio de no separar", lineas("F1", 12, 50, 700, 14, "10\\240km de mar"), CambioDeTextoPuesto{Texto: ptr("10 km\u00a0de\u200b mar\r\nabierto\u0007")}, []string{"50,700-123" + h12 + "10\u00a0km de mar", "50,686-87" + h12 + "abierto"}, nil},
		{"la cursiva alcanza al guion", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que se parte en una pala-", "bra y sigue."), CambioDeTextoPuesto{Cursiva: ptr(true)}, []string{"50,700-305 LiberationSans-Italic 12 #000000:El texto de un parrafo que se parte en una pala-", "50,686-112 LiberationSans-Italic 12 #000000:bra y sigue."}, nil},
		{"lo ilegible se queda", "BT /F5 12 Tf 50 700 Td (aaaacbbbb) Tj ET", CambioDeTextoPuesto{Texto: ptr("b\ufffca\ufffc\ufffcb"), Color: "#ff0000", Desde: 5, Hasta: 6}, []string{"50,700-63 Helvetica 12 #000000:ba￼ Helvetica 12 #ff0000:b"}, aMedias},
		{"media palabra sin sus letras", "BT /F5 1 Tf 12 0 0 12 50 700 Tm (AB) Tj 1.3 0 Td (BA) Tj ET", CambioDeTextoPuesto{Texto: ptr("ABz ABzxy")}, []string{"50,700-106  12 #000000:AB LiberationSans 12 #000000:z ABzxy"}, tipo3},
		{"justificado", justas.String(), CambioDeTextoPuesto{Texto: ptr(strings.Replace(parrafo, "largo", "algo largo", 1) + ", que es lo que suele pasar.")}, []string{"50,700-320" + h12 + "El texto de un parrafo algo largo que ocupa varios", "50,686-320" + h12 + "renglones se junta en un solo bloque aunque cada", "50,672-320" + h12 + "uno vaya por su cuenta., que es lo que suele pasar."}, nil},
		{"y corto", justas.String(), CambioDeTextoPuesto{Texto: ptr(parrafo1 + " tres.")}, []string{"50,700-316" + h12 + parrafo1 + " tres."}, nil},
		{"con sangría", sangrado, CambioDeTextoPuesto{Texto: ptr("Uno " + parrafo)}, []string{"70,700-299" + h12 + "Uno El texto de un parrafo largo que ocupa", "50,686-281" + h12 + "varios renglones se junta en un solo bloque", "50,672-251" + h12 + "aunque cada uno vaya por su cuenta."}, nil},
		{"y otro párrafo como él", sangrado, CambioDeTextoPuesto{Texto: ptr(parrafo + "\n" + parrafo1 + " y mas")}, append(slices.Clone(sangrados), "70,658-319"+h12+parrafo1+" y", "50,644-73"+h12+"mas"), nil},
		{"el de una línea, como los demás", otro, CambioDeTextoPuesto{Texto: ptr(parrafo + "\nOtro que ahora ya tiene mas de una linea, y no cabe.")}, append(slices.Clone(sangrados), "70,658-303"+h12+"Otro que ahora ya tiene mas de una linea, y", "50,644-96"+h12+"no cabe."), nil},
		{"justificado que sigue en otra página", sigue, CambioDeTextoPuesto{Color: "#000000"}, []string{"50,700-320" + h12 + parrafo1, "50,686-320" + h12 + parrafo2, "50,672-320" + h12 + "uno vaya por su cuenta, que es lo que"}, nil},
		{"justificado y más grande", sigue, CambioDeTextoPuesto{Tamano: 14}, []string{"50,700-320 Helvetica 14 #000000:El texto de un parrafo largo que ocupa", "50,684-320 Helvetica 14 #000000:varios renglones se junta en un solo bloque", "50,667-320 Helvetica 14 #000000:aunque cada uno vaya por su cuenta, que", "50,651-107 Helvetica 14 #000000:es lo que"}, nil},
	}
	for _, c := range casos {
		if hay := loPintado(t, cambiadoTexto(t, hojaDeTexto(t, c.contenido, "", "", c.extra...), 0, c.c), 0); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
	}
}

// Lo que se escribe se lee después igual, también lo que no se ve en un renglón suelto: que no
// caber y acabar un párrafo no es lo mismo, y cómo se alinea.
func TestLoEscritoSeVuelveALeer(t *testing.T) {
	leido := func(que string, d *PDFDoc, texto, alinear string) {
		t.Helper()
		if b := unTexto(t, d); b.Texto != texto || b.Alinear != alinear {
			t.Errorf("%s: se lee %q, %s; y era %q, %s", que, b.Texto, b.Alinear, texto, alinear)
		}
	}
	poner := func(ancho float64, texto, alinear string) *PDFDoc {
		t.Helper()
		out, err := PonerTextoPDF(hojaDeTexto(t, "", "", ""), TextoNuevo{Rect: [4]float64{60, 600, 60 + ancho, 700}, Texto: texto, Tamano: 12, Alinear: alinear})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, out)
	}
	const largos = "Los objetivos y el alcance del plan\nEl reparto y el coste de cada parte"
	for _, c := range []struct{ que, texto, alinear string }{
		{"dos párrafos cortos", "roma\namor", alinearIzquierda},
		{"tres", "roma\namor\nmora", alinearCentro},
		{"dos sin punto", largos, alinearIzquierda},
		{"justificados", "roma\namor", justificado},
		{"un título", "Acta de la junta", alinearCentro},
		{"a la derecha", "En Valencia", alinearDerecha},
		{"una viñeta", "uno\n•\tdos de la lista\n•\ttres", alinearIzquierda},
	} {
		leido(c.que, poner(300, c.texto, c.alinear), c.texto, c.alinear)
	}
	// Partido en renglones sigue siendo uno, aunque quepan o se parezcan a otro.
	leido("un párrafo estrecho", poner(32, "roma amor", ""), "roma amor", alinearIzquierda)
	leido("con una frase detrás", poner(110, "Aqui acaba uno. Aqui empieza otro.", ""), "Aqui acaba uno. Aqui empieza otro.", alinearIzquierda)
	leido("con su guion", poner(45, "El eje norte-sur", ""), "El eje norte-sur", alinearIzquierda)
	partida := hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Esta compa-", "racion vale"), "", "")
	for _, texto := range []string{"Esta comparacion salia", "Esto comparacion salia"} {
		partida = cambiadoTexto(t, partida, 0, CambioDeTextoPuesto{Texto: &texto})
		leido("con el de una palabra partida", partida, texto, alinearIzquierda)
		if b := unTexto(t, partida); b.Alto < 20 {
			t.Errorf("ya no va en dos renglones: mide %v de alto", b.Alto)
		}
	}
	leido("justificado, y no se ve", poner(300, "Corto", justificado), "Corto", alinearIzquierda)

	// El que sigue como estaba cambia también de marca.
	d := poner(32, "roma\namor", "")
	for _, texto := range []string{"roma amor", "mora\nroma amor", "mora\nroma\namor", "roma\namor", "roma"} {
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: &texto})
		leido("al juntarlo y separarlo", d, texto, alinearIzquierda)
	}
	if contenido, err := d.contenidoDePagina(d.paginas[0]); err != nil || strings.Contains(string(contenido), "EMC") {
		t.Errorf("queda alguna marca (%v)", err)
	}

	// Con unos renglones que siguen como estaban y otros nuevos.
	d = hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "roma", "mora"), "", "")
	for _, texto := range []string{"roma\namor", "roma\namor\nmora", "amor\nroma\nmora", "roma\nmora", "roma mora", "roma\nmora", "roma\nramo amor", "ramo amor"} {
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: &texto})
		leido("al escribir encima", d, texto, alinearIzquierda)
	}
	// El que cambia de sitio en el párrafo se lleva lo suyo: la marca no se acumula.
	d = poner(300, "roma\namor", alinearCentro)
	for _, texto := range []string{"roma amor", "roma\namor", "Una roma\namor", "amor"} {
		d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Texto: &texto})
		leido("al volver a cambiarlo", d, texto, alinearCentro)
	}
	contenido, err := d.contenidoDePagina(d.paginas[0])
	if n := strings.Count(string(contenido), marcaDeRenglon); err != nil || n != 1 {
		t.Errorf("quedan %d marcas (%v)", n, err)
	}
	// Ni la lleva un renglón en blanco, que después no se encontraría.
	enBlanco := poner(300, "roma\n\namor", "")
	contenido, err = enBlanco.contenidoDePagina(enBlanco.paginas[0])
	if n := strings.Count(string(contenido), marcaDeRenglon); err != nil || n != 2 {
		t.Errorf("con uno en blanco hay %d marcas (%v)", n, err)
	}
	// Otro programa pudo cambiar el texto y dejar la marca: sin guion no se quita ninguna letra.
	ajeno := fmt.Sprintf("/%s << /Sigue %d >> BDC %sEMC\n", marcaDeRenglon, saltoGuion, lineas("F1", 12, 50, 700, 14, "roma")) + lineas("F1", 12, 50, 686, 14, "amor")
	leido("sin el guion que dice", hojaDeTexto(t, ajeno, "", ""), "roma amor", alinearIzquierda)

	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Alinear: alinearDerecha})
	leido("al alinearlo", d, "amor", alinearDerecha)
	d = cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Mover: [2]float64{10, 10}, Tamano: 14})
	leido("al moverlo", d, "amor", alinearDerecha)
}

// La palabra que cabe justa se queda en su renglón: el espacio de detrás no se pinta.
func TestUnaPalabraQueCabeJusta(t *testing.T) {
	const uno, dos = "Este contrato obliga a las dos partes a cumplir lo que en él", "se dice, con buena fe"
	cabe := anchoDe(t, strings.Replace(uno, "é", "\\351", 1))
	for _, c := range []struct {
		ancho  float64
		quiere string
	}{{cabe + 0.1, uno}, {cabe - 0.1, strings.TrimSuffix(uno, " él")}} {
		out, err := PonerTextoPDF(hojaDeTexto(t, "", "", ""), TextoNuevo{Rect: [4]float64{60, 600, 60 + c.ancho, 700}, Texto: uno + " " + dos, Tamano: 12})
		if err != nil {
			t.Fatal(err)
		}
		if hay := loPintado(t, reabrir(t, out), 0); !strings.HasSuffix(hay[0], ":"+c.quiere) {
			t.Errorf("en %.2f puntos, el primer renglón es %q", c.ancho, hay[0])
		}
	}
}

func TestLosCambiosDeTextoQueNoValen(t *testing.T) {
	d := hojaConParrafo(t)
	id := []string{unTexto(t, d).ID}
	nan := math.NaN()
	for i, c := range []CambioDeTextoPuesto{
		{Pagina: 1, IDs: id, Quitar: true},
		{Pagina: -1, IDs: id, Quitar: true},
		{Quitar: true},
		{IDs: id},
		{IDs: []string{"999"}, Quitar: true},
		{IDs: []string{id[0], id[0]}, Texto: ptr("a")},
		{IDs: id, Texto: ptr(strings.Repeat("a", maxTextoNuevo+1))},
		{IDs: id, Mover: [2]float64{nan, 0}},
		{IDs: id, Mover: [2]float64{0, 1e7}},
		{IDs: id, Ancho: -1},
		{IDs: id, Ancho: math.Inf(1)},
		{IDs: id, Color: "rojo"},
		{IDs: id, Tamano: 0.5},
		{IDs: id, Tamano: 3000},
		{IDs: id, Tamano: nan},
		{IDs: id, Fuente: "comic"},
		{IDs: id, Alinear: "arriba"},
		{IDs: id, Color: "#ff0000", Desde: 5, Hasta: 2},
		{IDs: id, Color: "#ff0000", Desde: -1, Hasta: 2},
	} {
		var deEntrada *InputError
		if _, err := CambiarTextoPuestoPDF(d, c); !errors.As(err, &deEntrada) {
			t.Errorf("%d: %v", i, err)
		}
	}
	caja := [4]float64{100, 600, 220, 700}
	for i, c := range []TextoNuevo{
		{Pagina: 1, Rect: caja, Texto: "a", Tamano: 10},
		{Pagina: -1, Rect: caja, Texto: "a", Tamano: 10},
		{Rect: caja, Texto: " \n\u200b", Tamano: 10},
		{Rect: caja, Texto: "a"},
		{Rect: [4]float64{nan, 0, 10, 10}, Texto: "a", Tamano: 10},
		{Rect: caja, Texto: "a", Tamano: 10, Color: "x"},
		{Rect: caja, Texto: strings.Repeat("a", maxTextoNuevo+1), Tamano: 10},
	} {
		var deEntrada *InputError
		if _, err := PonerTextoPDF(d, c); !errors.As(err, &deEntrada) {
			t.Errorf("nuevo %d: %v", i, err)
		}
	}
	// Lo que no se puede reescribir se dice, y lo que no se puede escribir con ninguna letra, también.
	hebreo := hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (AB) Tj ET", "", "", conUnicode(9, "Helvetica", "", "<41> <05D0>", "<42> <05D1>")...)
	if _, err := CambiarTextoPuestoPDF(hebreo, CambioDeTextoPuesto{IDs: []string{unTexto(t, hebreo).ID}, Texto: ptr("a")}); !errors.Is(err, errSoloMover) {
		t.Errorf("hebreo: %v", err)
	}
	for _, texto := range []string{"漢字", "नमस्ते", "مرحبا"} {
		if _, err := CambiarTextoPuestoPDF(d, CambioDeTextoPuesto{IDs: id, Texto: &texto}); err == nil {
			t.Errorf("%s se da por escrito", texto)
		}
		if _, err := PonerTextoPDF(d, TextoNuevo{Rect: caja, Texto: texto, Tamano: 10}); err == nil {
			t.Errorf("%s nuevo se da por escrito", texto)
		}
	}
}

// Las operaciones de la edición, y lo que preguntan en un documento firmado.
func TestEditarTextosPorLaOperacion(t *testing.T) {
	hacer := func(d *PDFDoc, campos map[string]string) EditOperationResult {
		t.Helper()
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: campos})
		if err != nil {
			t.Fatalf("%v: %v", campos, err)
		}
		return r
	}
	d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td (Una palabra) Tj ET", "", "")
	var lista struct {
		Textos []TextoDePagina `json:"textos"`
	}
	leer := func(d *PDFDoc) {
		t.Helper()
		if err := json.Unmarshal(hacer(d, map[string]string{"op": "textos", "paginas": "1"}).Data, &lista); err != nil {
			t.Fatal(err)
		}
	}
	leer(d)
	if len(lista.Textos) != 1 || lista.Textos[0].Texto != "Una palabra" {
		t.Fatalf("%+v", lista)
	}
	r := hacer(d, map[string]string{"op": "bloque", "cambio": `{"pagina":0,"ids":["` + lista.Textos[0].ID + `"],"texto":"Una λέξη"}`})
	if h := EditOperationHeaders(r); h["X-Sytue-Letras-Sustituidas"] != "4" {
		t.Errorf("cabeceras: %v", h)
	}
	r = hacer(reabrir(t, r.Data), map[string]string{"op": "poner-texto", "cambio": `{"pagina":0,"rect":[50,500,300,600],"texto":"Otro","tamano":12}`})
	leer(reabrir(t, r.Data))
	if len(lista.Textos) != 2 || lista.Textos[0].Texto != "Una λέξη" || lista.Textos[1].Texto != "Otro" {
		t.Errorf("%+v", lista)
	}
	for _, campos := range []map[string]string{{"op": "bloque"}, {"op": "bloque", "cambio": `{"pagina":0} {}`}, {"op": "poner-texto", "cambio": `{"tamanyo":1}`}, {"op": "poner-texto"}} {
		if _, err := ApplyEditOperation(d, EditOperationInput{Fields: campos}); err == nil {
			t.Errorf("%v no falla", campos)
		}
	}
	vacio := reabrir(t, paginasDe200(t, "", []string{""}).buf)
	if s := string(hacer(vacio, map[string]string{"op": "textos", "paginas": "1"}).Data); strings.TrimSpace(s) != `{"textos":[]}` {
		t.Errorf("sin textos: %s", s)
	}
	firmado := reabrir(t, firmadoConFormulario(t))
	for op, pide := range map[string]bool{"textos": false, "bloque": true, "poner-texto": true} {
		_, err := ApplyEditOperation(firmado, EditOperationInput{Fields: map[string]string{"op": op, "paginas": "1"}})
		if errors.Is(err, ErrInvalidaFirmas) != pide {
			t.Errorf("%s en un firmado: %v", op, err)
		}
	}
}
