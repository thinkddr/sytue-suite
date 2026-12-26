// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// separada separa una hoja de 200 × 200 puntos, a un píxel por punto. Tiene dos tintas directas,
// /Oro y /Laca (que va por su DeviceN con el cian), y los estados /Si, que sobreimprime, y /Si1,
// que además lleva /OPM 1.
func separada(t *testing.T, contenido, recursos string, o OpcionesDeTintas, extra ...string) *PaginaEnTintas {
	t.Helper()
	const aOro = "<< /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 0.2 0.8 0.1] /N 1 >>"
	b := pdfDe200(t, contenido, "/ColorSpace << /Oro [/Separation /Oro /DeviceCMYK "+aOro+"]"+
		" /Dos [/DeviceN [/Cyan /Laca] /DeviceCMYK << /FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1 0 1] /Length 1 >>]"+
		" /PatOro [/Pattern [/Separation /Oro /DeviceCMYK "+aOro+"]] /PatCMYK [/Pattern /DeviceCMYK] /Negro [/Separation /Black /DeviceCMYK "+aOro+"] /Registro [/Separation /All /DeviceCMYK "+aOro+"]"+
		" /Nada [/Separation /None /DeviceCMYK "+aOro+"] /Lab [/Lab << /WhitePoint [0.9642 1 0.8249] >>] >>"+
		" /ExtGState << /Si << /OP true >> /Si1 << /OP true /OPM 1 >> /SoloRelleno << /OP false /op true /OPM 1 >>"+
		" /No << /OP false >> /Multiplica << /BM /Multiply >> /Luz << /BM /Luminosity >> /Tono << /BM /Hue >> /Resta << /BM /Difference >> /Medio << /ca 0.5 >>"+
		" /Junto << /OP true /OPM 1 /BM /Multiply >> >> "+recursos, "", extra...)
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	o.Escala = 1
	p, err := SepararTintasPDF(d, 0, o)
	if err != nil {
		t.Fatal(err)
	}
	if p.Ancho != 200 || p.Alto != 200 {
		t.Fatal(p.Ancho, p.Alto)
	}
	return p
}

// enTanto dice qué tintas hay en el punto (x, y) del PDF, en tanto por ciento: «Cyan 100 Oro 50».
func (p *PaginaEnTintas) enTanto(x, y int) string {
	var out []string
	for _, t := range p.Planchas {
		if v := (int(t.Puntos[(199-y)*p.Ancho+x])*100 + 127) / 255; v > 0 {
			out = append(out, fmt.Sprint(t.Nombre, " ", v))
		}
	}
	return strings.Join(out, " ")
}

const (
	fondoCian = "1 0 0 0 k 0 0 200 200 re f\n"
	fondoOro  = "/Oro cs 1 sc 0 0 200 200 re f\n"
	encima    = " 50 50 100 100 re f"
)

func TestSepararLosColores(t *testing.T) {
	for contenido, espera := range map[string]string{
		"0 0 200 200 re f":                                        "Black 100",
		"0 0 200 200 re 20 w S":                                   "",
		"0.25 g 0 0 200 200 re f":                                 "Black 75",
		"0.1 0.2 0.3 0.4 k 0 0 200 200 re f":                      "Cyan 10 Magenta 20 Yellow 30 Black 40",
		"1 1 1 rg 0 0 200 200 re f":                               "",
		"/Oro cs 0.5 sc 0 0 200 200 re f":                         "Oro 50",
		"/Dos cs 0.3 0.6 sc 0 0 200 200 re f":                     "Cyan 30 Laca 60",
		"/Negro cs 0.7 sc 0 0 200 200 re f":                       "Black 70",
		"/Registro cs 1 sc 0 0 200 200 re f":                      "Cyan 100 Magenta 100 Yellow 100 Black 100",
		"/Oro cs 0 0 1 1 re f /Registro cs 1 sc 0 0 200 200 re f": "Cyan 100 Magenta 100 Yellow 100 Black 100 Oro 100",
		fondoCian + "/Nada cs 1 sc" + encima:                      "Cyan 100",
		"/Lab cs 100 0 0 sc 0 0 200 200 re f":                     "",
		fondoCian + "0 0 1 0 k" + encima:                          "Yellow 100",
		fondoCian + "/Oro cs 1 sc" + encima:                       "Oro 100",
		fondoOro + "0 0 1 0 k" + encima:                           "Yellow 100",
		fondoCian + "/Medio gs 0 0 1 0 k" + encima:                "Cyan 50 Yellow 50",
	} {
		if hay := separada(t, contenido, "", OpcionesDeTintas{}).enTanto(100, 100); hay != espera {
			t.Errorf("%s\n hay %q\n y no %q", contenido, hay, espera)
		}
	}
}

// La tabla del §11.7.4.3.
func TestSobreimprimir(t *testing.T) {
	const debajo = fondoCian + "/Si gs " + fondoOro // cian y oro llenos
	for contenido, espera := range map[string]string{
		"/No gs 0 0 0 1 k" + encima:           "Black 100",
		"/Si gs 0 0 0 1 k" + encima:           "Black 100 Oro 100",
		"/Si1 gs 0 0 0 1 k" + encima:          "Cyan 100 Black 100 Oro 100",
		"/Si1 gs 0.5 0 0 1 k" + encima:        "Cyan 50 Black 100 Oro 100",
		"/Si1 gs 0 0 0 0 k" + encima:          "Cyan 100 Oro 100",
		"/Si1 gs 0 g" + encima:                "Black 100 Oro 100",
		"/Si1 gs 1 1 1 rg" + encima:           "Oro 100",
		"/Si gs /Dos cs 0 0.5 sc" + encima:    "Oro 100 Laca 50",
		"/Si gs /Oro cs 0.5 sc" + encima:      "Cyan 100 Oro 50",
		"/Si gs /Negro cs 1 sc" + encima:      "Cyan 100 Black 100 Oro 100",
		"/Si gs /Registro cs 0.5 sc" + encima: "Cyan 50 Magenta 50 Yellow 50 Black 50 Oro 50",
		// Una imagen lleva sus colores: el cero de su cian se pinta aunque haya /OPM 1.
		"/Si1 gs q 200 0 0 200 0 0 cm BI /W 1 /H 1 /BPC 8 /CS /CMYK ID \x00\x00\x00\xff EI Q": "Black 100 Oro 100",
		"/Si1 gs 0 0 0 1 k q 200 0 0 200 0 0 cm BI /W 1 /H 1 /IM true ID \x00 EI Q":           "Cyan 100 Black 100 Oro 100",
		"/SoloRelleno gs 0 0 0 1 k" + encima:                                                  "Cyan 100 Black 100 Oro 100",
		"/SoloRelleno gs 0 0 0 1 K 120 w 0 100 m 200 100 l S":                                 "Black 100",
		"/Si1 gs 0 0 0 1 K 120 w 0 100 m 200 100 l S":                                         "Cyan 100 Black 100 Oro 100",
		"/Si1 gs 0 0 0 1 K 120 w 0 100 m 200 100 l S /No gs 0 0 1 0 k" + encima:               "Yellow 100",
		"q /Si1 gs Q 0 0 0 1 k" + encima:                                                      "Black 100 Oro 100",
		// Con un modo de fusión, la plancha que no toca se queda igual.
		"/Junto gs 0 0 0 0.5 k" + encima: "Cyan 100 Black 50 Oro 100",
	} {
		if hay := separada(t, debajo+contenido, "", OpcionesDeTintas{}).enTanto(100, 100); hay != espera {
			t.Errorf("%s\n hay %q\n y no %q", contenido, hay, espera)
		}
	}
	// Sin hacerla, cada color deja el papel donde no pone tinta.
	if hay := separada(t, debajo+"/Si1 gs 0 0 0 1 k"+encima, "", OpcionesDeTintas{SinSobreimprimir: true}).enTanto(100, 100); hay != "Black 100" {
		t.Error(hay)
	}
}

// Un relleno y un trazo a la vez dejan planchas distintas.
func TestSobreimprimirRellenoYTrazo(t *testing.T) {
	p := separada(t, fondoCian+"/SoloRelleno gs 0 1 0 0 k 0 0 0 1 K 20 w 50 50 100 100 re B", "", OpcionesDeTintas{})
	if dentro, borde := p.enTanto(100, 100), p.enTanto(50, 100); dentro != "Cyan 100 Magenta 100" || borde != "Black 100" {
		t.Error(dentro, "|", borde)
	}
	// El recorte de un trazado que no se ve sigue valiendo.
	p = separada(t, fondoCian+"/Si1 gs 0 0 0 0 k 50 50 100 100 re W f /No gs 0 0 0 1 k 0 0 200 200 re f", "", OpcionesDeTintas{})
	if dentro, fuera := p.enTanto(100, 100), p.enTanto(20, 20); dentro != "Black 100" || fuera != "Cyan 100" {
		t.Error(dentro, "|", fuera)
	}
}

// Los modos que mezclan tonos no saben de la negra ni de las directas (§11.3.5.3).
func TestFundirEnTintas(t *testing.T) {
	const debajo = "0.2 0.4 0.6 0.3 k 0 0 200 200 re f /Si gs /Oro cs 0.3 sc 0 0 200 200 re f /No gs "
	for contenido, espera := range map[string]string{
		"/Multiplica gs 0.5 0 0 0.5 k" + encima: "Cyan 60 Magenta 40 Yellow 60 Black 65 Oro 30",
		"/Tono gs 0 0 0 0.9 k" + encima:         "Cyan 36 Magenta 36 Yellow 36 Black 30",
		"/Luz gs 0 0 0 0.9 k" + encima:          "Black 90",
		"/Tono gs /Oro cs 0.8 sc" + encima:      "Cyan 36 Magenta 36 Yellow 36 Black 30 Oro 80",
		"/Resta gs /Oro cs 0.8 sc" + encima:     "Cyan 80 Magenta 60 Yellow 40 Black 70 Oro 80",
	} {
		if hay := separada(t, debajo+contenido, "", OpcionesDeTintas{}).enTanto(100, 100); hay != espera {
			t.Errorf("%s\n hay %q\n y no %q", contenido, hay, espera)
		}
	}
}

func TestSepararTintasPlanchas(t *testing.T) {
	p := separada(t, fondoOro, "", OpcionesDeTintas{})
	nombres := make([]string, 0, len(p.Planchas))
	for _, x := range p.Planchas {
		nombres = append(nombres, x.Nombre)
		if x.Directa != (x.Nombre == "Oro") || len(x.Pasos) != pasosDeTinta || x.Pasos[0] != [3]byte{255, 255, 255} {
			t.Error(x.Nombre, x.Directa, x.Pasos)
		}
	}
	if !slices.Equal(nombres, []string{"Cyan", "Magenta", "Yellow", "Black", "Oro"}) {
		t.Error(nombres)
	}
}

// Lo mismo que «las planchas se juntan como en el motor» (tintas.test.ts), que compone en el
// navegador: los dos tienen que dar estos colores.
const coloresDeLaWeb = "0,239,222 32,15,254 104,87,70 169,152,135 77,64,52 7,4,2"

func hojaDeTintas() *PaginaEnTintas {
	p := &PaginaEnTintas{Ancho: 3, Alto: 2, Tope: 330}
	for i := range 3 * LadoDePapel * LadoDePapel * LadoDePapel * LadoDePapel {
		p.Papel = append(p.Papel, byte(i*7919%256))
	}
	for k, puntos := range [][]byte{{0, 255, 0, 100, 13, 13}, {0, 255, 0, 20, 200, 200}, {0, 255, 0, 77, 31, 31}, {0, 255, 255, 5, 128, 128}, {0, 0, 0, 0, 90, 255}} {
		t := PlanchaDeTinta{Nombre: fmt.Sprint("t", k), Directa: k > 3, Puntos: puntos}
		for i := range pasosDeTinta {
			t.Pasos = append(t.Pasos, [3]byte{byte(255 - 15*i), byte(250 - 15*i), byte(245 - 15*i)})
		}
		p.Planchas = append(p.Planchas, t)
	}
	return p
}

func coloresDe(m *image.RGBA) string {
	var out []string
	for q := 0; q < len(m.Pix); q += 4 {
		out = append(out, fmt.Sprintf("%d,%d,%d", m.Pix[q], m.Pix[q+1], m.Pix[q+2]))
	}
	return strings.Join(out, " ")
}

func TestComponerTintasComoLaWeb(t *testing.T) {
	p := hojaDeTintas()
	if hay := coloresDe(p.Componer(VistaDeTintas{})); hay != coloresDeLaWeb {
		t.Error(hay)
	}
	marca := color.RGBA{R: 1, G: 2, B: 3, A: 255}
	for _, c := range []struct {
		quitadas []int
		tope     float64
		pasan    int
	}{{nil, 330, 1}, {nil, 400, 0}, {nil, 100, 3}, {[]int{4}, 180, 1}, {[]int{0, 1}, 199, 1}, {[]int{0, 1}, 200, 0}, {nil, 0, 0}} {
		m := p.Componer(VistaDeTintas{Quitadas: c.quitadas, Tope: c.tope, Marca: marca})
		if n := strings.Count(coloresDe(m), "1,2,3"); n != c.pasan {
			t.Error(c, n)
		}
	}
}

// Lo mismo que «cuánta tinta lleva la página» en tintas.test.ts.
func TestCargaDeTintaComoLaWeb(t *testing.T) {
	p := hojaDeTintas()
	for _, c := range []struct {
		quitadas     []int
		tope         float64
		maxima, pasa float64
	}{{nil, 330, 400, 17}, {nil, 400, 400, 0}, {nil, 100, 400, 50}, {[]int{0, 1, 2, 3}, 50, 100, 17}, {[]int{0, 1, 2, 3, 4}, 1, 0, 0}} {
		if maxima, pasa := p.Carga(c.quitadas, c.tope); math.Round(maxima) != c.maxima || math.Round(pasa) != c.pasa {
			t.Error(c, maxima, pasa)
		}
	}
}

func TestTintasViajeras(t *testing.T) {
	b := pdfDe200(t, fondoCian+"0 0 0 1 k"+encima, "", "")
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	pedir := func(campos map[string]string) (*PaginaEnTintas, error) {
		campos["op"] = "tintas"
		r, err := ApplyToolOperation(d, campos)
		if err != nil {
			return nil, err
		}
		var v TintasDeLaPagina
		if err := json.Unmarshal(r.Data, &v); err != nil || r.ContentType != "application/json" {
			t.Fatal(err, r.ContentType)
		}
		return v.Pagina()
	}
	p, err := pedir(map[string]string{"pagina": "1", "escala": "1", "condicion": "ifra26"})
	if err != nil {
		t.Fatal(err)
	}
	if p.enTanto(100, 100) != "Black 100" || p.enTanto(10, 10) != "Cyan 100" || p.Tope != 240 || p.Ancho != 200 {
		t.Error(p.enTanto(100, 100), p.enTanto(10, 10), p.Tope, p.Ancho)
	}
	esta, err := SepararTintasPDF(d, 0, OpcionesDeTintas{Escala: 1, Condicion: "ifra26"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(esta, p) {
		t.Error("no vuelve igual")
	}
	if p, err := pedir(map[string]string{"escala": "2"}); err != nil || p.Ancho != 400 || p.Tope != 330 {
		t.Error(err)
	}
	for _, malo := range []map[string]string{
		{"pagina": "2"},
		{"pagina": "0"},
		{"escala": "0"},
		{"escala": "NaN"},
		{"escala": "+Inf"},
		{"escala": "x"},
		{"condicion": "otra"},
		{"perfil": "%"},
		{"perfil": "AAAA"},
		{"anotaciones": "algunas"},
	} {
		if _, err := pedir(malo); err == nil {
			t.Error("vale", malo)
		}
	}
	// Lo que llega recortado o con otras medidas no se compone.
	for _, estropear := range []func(*TintasDeLaPagina){
		func(v *TintasDeLaPagina) { v.Ancho = 0 },
		func(v *TintasDeLaPagina) { v.Alto = -1 },
		func(v *TintasDeLaPagina) { v.Alto++ },
		func(v *TintasDeLaPagina) { v.Ancho, v.Alto = 1<<20, 1<<20 },
		func(v *TintasDeLaPagina) { v.Lado = 17 },
		func(v *TintasDeLaPagina) { v.Papel = v.Papel[1:] },
		func(v *TintasDeLaPagina) { v.Tintas = v.Tintas[:3] },
		func(v *TintasDeLaPagina) { v.Tintas[1].Pasos = v.Tintas[1].Pasos[3:] },
		func(v *TintasDeLaPagina) { v.Tintas[1].Plano = []byte("no") },
	} {
		v := p.Viajera()
		estropear(&v)
		if _, err := v.Pagina(); err == nil {
			t.Errorf("vale %d × %d", v.Ancho, v.Alto)
		}
	}
}
