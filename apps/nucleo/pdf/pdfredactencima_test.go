// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
)

// tapada es una página de 200×200 con algo escrito en la zona (20, 100)–(180, 140), que es la
// que se censura.
func tapada(t *testing.T, extraPagina string) []byte {
	t.Helper()
	return pdfDe200(t, "BT /F1 12 Tf 30 115 Td (SECRETO) Tj ET BT /F1 12 Tf 30 30 Td (Queda) Tj ET",
		"/Font << /F1 5 0 R >>", extraPagina, helveticaDePrueba)
}

func laZona(x *EncimaRedaccion) AreaRedaccion {
	return AreaRedaccion{X1: 20, Y1: 100, X2: 180, Y2: 140, Encima: x}
}

// encimaDe son los fragmentos de texto que hay en la zona.
func encimaDe(t *testing.T, salida []byte) []PDFFragmento {
	t.Helper()
	fs, err := reabrir(t, salida).TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(fs, func(f PDFFragmento) bool { return strings.Contains(f.Texto, "Queda") })
}

func leidoEn(fs []PDFFragmento) (out []string) {
	for _, f := range fs {
		out = append(out, strings.TrimSpace(f.Texto))
	}
	return out
}

// Encima de lo censurado va el motivo, dentro de la zona y con los colores pedidos; lo que
// había debajo no está en el fichero.
func TestCensurarConElMotivoEncima(t *testing.T) {
	t.Parallel()
	salida := redactarOK(t, tapada(t, ""), laZona(&EncimaRedaccion{Texto: "Art. 4(1)(b)", Relleno: "#ffe080", Color: "#0000ff"}))
	sinTextos(t, salida, []string{"SECRETO"}, []string{"Queda"})
	fs := encimaDe(t, salida)
	if got := leidoEn(fs); !slices.Equal(got, []string{"Art. 4(1)(b)"}) {
		t.Fatalf("en la zona se lee %q", got)
	}
	letra := &letraAnot{f: pdffuenteDeReserva(0)}
	ancho := letra.ancho("Art. 4(1)(b)", fs[0].Tamano)
	if fs[0].Tamano != maxTamanoAjustado {
		t.Errorf("letra de %g; en una zona de sobra es de %g", fs[0].Tamano, maxTamanoAjustado)
	}
	if centro := fs[0].X + ancho/2; math.Abs(centro-100) > 0.5 {
		t.Errorf("el texto queda centrado en %g; la zona, en 100", centro)
	}
	if fs[0].Y < 100 || fs[0].Y > 125 {
		t.Errorf("la línea se apoya en y=%g, fuera del centro de la zona", fs[0].Y)
	}
	img := renderPagina(t, salida)
	escala := float64(img.Bounds().Dx()) / 200
	en := func(x, y float64) color.RGBA {
		return color.RGBAModel.Convert(img.At(int(x*escala), int((200-y)*escala))).(color.RGBA)
	}
	if c := en(24, 104); c.R != 0xff || c.G != 0xe0 || c.B != 0x80 {
		t.Errorf("el recuadro sale %v", c)
	}
	azules := 0
	for x := 20.0; x < 180; x += 0.5 {
		if c := en(x, fs[0].Y+4); c.B > 200 && c.R < 80 && c.G < 80 {
			azules++
		}
	}
	if azules == 0 {
		t.Error("la letra no sale en azul")
	}
	if c := en(24, 145); c.R != 255 || c.G != 255 {
		t.Errorf("el recuadro se sale de su zona: %v", c)
	}
}

// Sin color para la letra, el que se lea; sin relleno, el hueco; sin nada, el recuadro negro.
func TestLosColoresDeEncima(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		x       EncimaRedaccion
		fondo   [3]float64
		relleno bool
		tinta   [3]float64
	}{
		{EncimaRedaccion{}, [3]float64{}, true, [3]float64{1, 1, 1}},
		{EncimaRedaccion{Relleno: "#003366"}, [3]float64{0, 0.2, 0.4}, true, [3]float64{1, 1, 1}},
		{EncimaRedaccion{Relleno: "#ffff00"}, [3]float64{1, 1, 0}, true, [3]float64{}},
		{EncimaRedaccion{Relleno: "#ffffff", Color: "#ff0000"}, [3]float64{1, 1, 1}, true, [3]float64{1, 0, 0}},
		{EncimaRedaccion{Relleno: sinRelleno}, [3]float64{}, false, [3]float64{}},
	} {
		if f, ok := c.x.fondo(); f != c.fondo || ok != c.relleno {
			t.Errorf("%+v: fondo %v %v", c.x, f, ok)
		}
		if got := c.x.tinta(); got != c.tinta {
			t.Errorf("%+v: letra %v; quería %v", c.x, got, c.tinta)
		}
	}
	for _, c := range []struct {
		x      EncimaRedaccion
		quiere uint8
	}{{EncimaRedaccion{Relleno: sinRelleno}, 255}, {EncimaRedaccion{}, 0}} {
		img := renderPagina(t, redactarOK(t, tapada(t, ""), laZona(&c.x)))
		if got := color.RGBAModel.Convert(img.At(img.Bounds().Dx()/2, img.Bounds().Dy()*2/5)).(color.RGBA); got.R != c.quiere {
			t.Errorf("%+v: la zona sale %v", c.x, got)
		}
	}
	if colorDeRelleno([3]float64{0.5, 0.5, 0.5}) != "0.5 g" || colorDeRelleno([3]float64{1, 0, 0}) != "1 0 0 rg" {
		t.Error("un gris va en gris y un color en RGB")
	}
}

// Cada zona pide lo suyo: la que no pide nada sigue en negro, y las que se pisan no se tapan el
// texto.
func TestCadaZonaConLoSuyo(t *testing.T) {
	t.Parallel()
	salida := redactarOK(t, tapada(t, ""),
		AreaRedaccion{X1: 20, Y1: 100, X2: 100, Y2: 140, Encima: &EncimaRedaccion{Texto: "UNO", Relleno: "#ffffff"}},
		AreaRedaccion{X1: 30, Y1: 100, X2: 180, Y2: 140, Encima: &EncimaRedaccion{Texto: "DOS", Relleno: "#eeeeee", Remates: true, Negrita: true}},
		AreaRedaccion{X1: 20, Y1: 160, X2: 100, Y2: 180})
	if got := leidoEn(encimaDe(t, salida)); !slices.Equal(got, []string{"UNO DOS"}) {
		t.Fatalf("se lee %q", got)
	}
	img := renderPagina(t, salida)
	escala := float64(img.Bounds().Dx()) / 200
	if c := color.RGBAModel.Convert(img.At(int(60*escala), int(30*escala))).(color.RGBA); c.R != 0 {
		t.Errorf("la zona sin nada encima sale %v", c)
	}
	oscuros := 0
	for x := 44.0; x < 76; x += 0.25 {
		if c := color.RGBAModel.Convert(img.At(int(x*escala), int(84*escala))).(color.RGBA); c.R < 100 {
			oscuros++
		}
	}
	if oscuros == 0 {
		t.Error("el recuadro de la segunda zona tapa el texto de la primera")
	}
	var fuentes []string
	d := reabrir(t, salida)
	for n := range d.xref {
		if f, ok := d.resolver(pdfRef{Num: n}).(pdfDict); ok && f["Subtype"] == pdfName("Type0") {
			nombre, _ := f["BaseFont"].(pdfName)
			_, solo, _ := strings.Cut(string(nombre), "+")
			fuentes = append(fuentes, solo)
		}
	}
	slices.Sort(fuentes)
	if !slices.Equal(fuentes, []string{"LiberationSans", "LiberationSerif-Bold"}) {
		t.Errorf("fuentes incrustadas: %q", fuentes)
	}
}

// La letra se ajusta a la zona: entera si cabe, en varias líneas, y partida solo si no hay otra.
func TestComponerElTextoDeEncima(t *testing.T) {
	t.Parallel()
	letra := &letraAnot{f: pdffuenteDeReserva(0)}
	for _, c := range []struct {
		que         string
		x           EncimaRedaccion
		ancho, alto float64
		tam         float64 // 0, no se mira
		lineas      []string
	}{
		{"cabe de sobra", EncimaRedaccion{Texto: " (b)(6) "}, 200, 60, maxTamanoAjustado, []string{"(b)(6)"}},
		{"manda el alto", EncimaRedaccion{Texto: "(b)(6)"}, 200, 11, 9.75, []string{"(b)(6)"}},
		{"en dos líneas", EncimaRedaccion{Texto: "dato personal"}, 50, 40, 0, []string{"dato", "personal"}},
		{"la palabra no se parte", EncimaRedaccion{Texto: "confidencial"}, 40, 60, 0, []string{"confidencial"}},
		{"un tamaño dicho no cambia", EncimaRedaccion{Texto: "dato personal", Tamano: 20}, 60, 10, 20, []string{"dato", "perso", "nal"}},
		{"los saltos se guardan", EncimaRedaccion{Texto: "uno\r\ndos", Tamano: 5}, 100, 40, 5, []string{"uno", "dos"}},
		{"repetido", EncimaRedaccion{Texto: "(b)(6)", Repetir: true}, 60, 20, tamanoRepetido, []string{"(b)(6) (b)(6)", "(b)(6) (b)(6)"}},
		{"repetido en una zona baja", EncimaRedaccion{Texto: "(b)(6)", Repetir: true}, 25, 5.585, 5, []string{"(b)(6)"}},
		{"repetido por ciclos enteros", EncimaRedaccion{Texto: "dato de salud", Repetir: true, Tamano: 10}, 45, 60, 10, []string{"dato de", "salud", "dato de", "salud"}},
	} {
		tam, lineas := (textoEncima{letra: letra, ancho: c.ancho, alto: c.alto}).componer(c.x)
		if c.tam != 0 && math.Abs(tam-c.tam) > 1e-9 || !slices.Equal(lineas, c.lineas) {
			t.Errorf("%s: %g %q; quería %g %q", c.que, tam, lineas, c.tam, c.lineas)
		}
	}
	// Si las palabras caben enteras pero todas juntas no, también baja de cuatro puntos.
	if tam, lineas := (textoEncima{letra: letra, ancho: 20, alto: 8}).componer(EncimaRedaccion{Texto: "uno dos tres"}); tam >= minTamanoEntero ||
		strings.Join(lineas, " ") != "uno dos tres" || float64(len(lineas))*interlineaEncima(tam) > 8 {
		t.Errorf("en una zona pequeña: %g %q", tam, lineas)
	}
	// Donde no cabe ni a un punto, a un punto y con el texto entero.
	if tam, lineas := (textoEncima{letra: letra, ancho: 5, alto: 0.5}).componer(EncimaRedaccion{Texto: "uno dos tres"}); tam != minTamanoAjustado ||
		strings.Join(strings.Fields(strings.Join(lineas, "")), "") != "unodostres" {
		t.Errorf("sin sitio para nada: %g %q", tam, lineas)
	}
	// Repetido y más alto que la zona, lo que quepa desde el principio.
	if _, lineas := (textoEncima{letra: letra, ancho: 45, alto: 13}).componer(EncimaRedaccion{Texto: "dato de salud", Repetir: true, Tamano: 10}); !slices.Equal(lineas, []string{"dato de"}) {
		t.Errorf("repetido en una línea: %q", lineas)
	}
	// Una palabra que ni a cuatro puntos cabe entera se parte, y se encoge lo que haga falta.
	tam, lineas := (textoEncima{letra: letra, ancho: 12, alto: 12}).componer(EncimaRedaccion{Texto: "extraordinariamente"})
	if tam >= minTamanoEntero || tam < minTamanoAjustado || strings.Join(lineas, "") != "extraordinariamente" {
		t.Errorf("sin sitio: %g %q", tam, lineas)
	}
	if n := len(lineas); float64(n)*interlineaEncima(tam) > 12 {
		t.Errorf("%d líneas de %g no caben en 12", n, tam)
	}
}

// El texto se alinea y se ve derecho aunque la página esté girada.
func TestElTextoDeEncimaSeAlineaYSeVeDerecho(t *testing.T) {
	t.Parallel()
	x := func(alineacion string) float64 {
		return encimaDe(t, redactarOK(t, tapada(t, ""), laZona(&EncimaRedaccion{Texto: "A", Tamano: 10, Alineacion: alineacion})))[0].X
	}
	ancho := (&letraAnot{f: pdffuenteDeReserva(0)}).ancho("A", 10)
	for alineacion, quiere := range map[string]float64{
		"izquierda": 21, "": 100 - ancho/2, "centro": 100 - ancho/2, "derecha": 179 - ancho,
	} {
		if got := x(alineacion); math.Abs(got-quiere) > 0.02 {
			t.Errorf("%q: x=%g; quería %g", alineacion, got, quiere)
		}
	}
	for giro, cm := range map[string]string{
		"90": "q 0 1 -1 0 180 100 cm", "180": "q -1 0 0 -1 180 140 cm", "270": "q 0 -1 1 0 20 140 cm",
	} {
		salida := redactarOK(t, tapada(t, "/Rotate "+giro), laZona(&EncimaRedaccion{Texto: "AA", Tamano: 10}))
		if !bytes.Contains(todoElFichero(t, salida), []byte(cm)) {
			t.Errorf("/Rotate %s: el texto no se endereza con «%s»", giro, cm)
		}
		for _, f := range encimaDe(t, salida) {
			if f.X < 20 || f.X > 180 || f.Y < 100 || f.Y > 140 {
				t.Errorf("/Rotate %s: %q cae en (%g, %g), fuera de su zona", giro, f.Texto, f.X, f.Y)
			}
		}
	}
}

func TestLoQueNoSePuedePonerEncima(t *testing.T) {
	t.Parallel()
	censura := func(x EncimaRedaccion) error {
		_, err := RedactarPDF(reabrir(t, tapada(t, "")), []AreaRedaccion{laZona(&x)})
		return err
	}
	for _, x := range []EncimaRedaccion{
		{Relleno: "rojo"},
		{Color: "#12"},
		{Tamano: -1},
		{Tamano: 0.5},
		{Tamano: 201},
		{Tamano: math.NaN()},
		{Alineacion: "arriba"},
		{Texto: strings.Repeat("ñ", maxTextoEncima+1)},
	} {
		if err := censura(x); !esErrorDeEntrada(err) {
			t.Errorf("%.40v: %v; quería un error de quien lo pide", x, err)
		}
	}
	if err := censura(EncimaRedaccion{Texto: "漢"}); !errors.Is(err, ErrLetraSinSustituto) {
		t.Errorf("una letra que la nuestra no tiene: %v", err)
	}
	if err := censura(EncimaRedaccion{Texto: strings.Repeat("ñ", maxTextoEncima), Tamano: 200}); err != nil {
		t.Errorf("en el tope: %v", err)
	}
	// Repetido con letra de un punto en una hoja enorme, el fichero no crece sin fin.
	d := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 14400 14400] >>",
	}))
	x := &EncimaRedaccion{Texto: "i", Repetir: true, Tamano: 1}
	if _, err := RedactarPDF(d, []AreaRedaccion{{X1: 0, Y1: 0, X2: 14400, Y2: 14400, Encima: x}}); !esErrorDeEntrada(err) {
		t.Errorf("sin tope de letras: %v", err)
	}
}

func esErrorDeEntrada(err error) bool {
	var e *InputError
	return errors.As(err, &e)
}

// Dos zonas con la misma letra comparten su fuente, que lleva las de las dos. Y las líneas de una
// van una debajo de otra.
func TestVariasZonasConLaMismaLetra(t *testing.T) {
	t.Parallel()
	salida := redactarOK(t, tapada(t, ""),
		laZona(&EncimaRedaccion{Texto: "uno\ndos", Tamano: 10}),
		AreaRedaccion{X1: 100, Y1: 150, X2: 180, Y2: 180, Encima: &EncimaRedaccion{Texto: "WXYZ"}})
	fs := encimaDe(t, salida)
	if got := leidoEn(fs); !slices.Equal(got, []string{"uno", "dos", "WXYZ"}) {
		t.Fatalf("se lee %q", got)
	}
	if baja := fs[0].Y - fs[1].Y; math.Abs(baja-interlineaEncima(10)) > 0.02 {
		t.Errorf("la segunda línea baja %g", baja)
	}
	fuentes := 0
	doc := reabrir(t, salida)
	for num := range doc.xref {
		if d, ok := doc.resolver(pdfRef{Num: num}).(pdfDict); ok && d["FontFile2"] != nil {
			fuentes++
		}
	}
	if fuentes != 1 {
		t.Errorf("van %d fuentes incrustadas", fuentes)
	}
}

// Lo que se enseña antes de censurar es lo que luego se escribe: las mismas líneas, del mismo
// tamaño y en el mismo sitio.
func TestLaMuestraEsLoQueSeEscribe(t *testing.T) {
	t.Parallel()
	for _, x := range []EncimaRedaccion{
		{Texto: "Art. 4(1)(b) del Reglamento (CE) 1049/2001"},
		{Texto: "(b)(6)", Alineacion: "derecha", Remates: true, Negrita: true},
		{Texto: "uno\ndos", Alineacion: "izquierda", Tamano: 7},
		{Texto: "(b)(6)", Repetir: true, Relleno: "#ffffff"},
	} {
		m, fs := x.Muestra(160, 40), encimaDe(t, redactarOK(t, tapada(t, ""), laZona(&x)))
		if len(m.Lineas) != len(fs) || len(fs) == 0 {
			t.Fatalf("%+v: la muestra tiene %d líneas y el fichero %d", x, len(m.Lineas), len(fs))
		}
		arriba := 100 + (40+m.Interlinea*float64(len(fs)))/2
		for i, l := range m.Lineas {
			y := arriba - m.Interlinea*float64(i) - ascEncima*m.Tamano
			if f := fs[i]; f.Texto != l.Texto || f.Tamano != m.Tamano || math.Abs(f.X-20-l.X) > 0.01 || math.Abs(f.Y-y) > 0.01 {
				t.Errorf("%+v, línea %d: %+v a %g de alto; en el fichero, %+v", x, i, l, y, f)
			}
		}
	}
	if m := (EncimaRedaccion{Relleno: sinRelleno, Texto: " \n"}).Muestra(160, 40); m.ConFondo || m.Lineas != nil {
		t.Errorf("sin recuadro ni texto se enseña %+v", m)
	}
}

// En una zona estrecha un código de censura se encoge para caber entero en un solo
// renglón (incluso por debajo de 4 pt y con anchos donde tope*ancho roza el límite),
// sin partirse innecesariamente en dos renglones.
func TestCodigoDeCensuraNoSeParteEnZonaEstrecha(t *testing.T) {
	t.Parallel()
	letra := &letraAnot{f: pdffuenteDeReserva(0)}
	for _, codigo := range []string{"(b)(6)", "GDPR-6(1)", "FOIA-b7C"} {
		for _, ancho := range []float64{10, 12, 15, 18, 20, 24, 30} {
			tam, lineas := (textoEncima{letra: letra, ancho: ancho, alto: 20}).componer(EncimaRedaccion{Texto: codigo})
			if len(lineas) != 1 || lineas[0] != codigo {
				t.Errorf("%q en ancho=%g se partió en %q (tam=%g)", codigo, ancho, lineas, tam)
			}
			if w := letra.ancho(lineas[0], tam); w > ancho+1e-6 {
				t.Errorf("%q en ancho=%g ocupa %g con tam=%g", codigo, ancho, w, tam)
			}
		}
	}
	// También con dos palabras cortas no parte ninguna palabra por la mitad.
	for _, ancho := range []float64{12, 16, 20} {
		tam, lineas := (textoEncima{letra: letra, ancho: ancho, alto: 20}).componer(EncimaRedaccion{Texto: "Art. 6(1)(a)"})
		if strings.Join(lineas, " ") != "Art. 6(1)(a)" {
			t.Errorf("en ancho=%g partió palabra: %q (tam=%g)", ancho, lineas, tam)
		}
	}
}
