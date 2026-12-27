// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
)

// Una página carta sin márgenes: las coordenadas de la plantilla son las de la
// página, y al pintar a escala 1 un punto es un píxel.
const pagina1XFA = `<pageSet><pageArea name="P"><contentArea x="0" y="0" w="8.5in" h="11in"/>` +
	`<medium short="8.5in" long="11in"/></pageArea></pageSet>`

func plantillaDeXFA(cuerpo string) string {
	return `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="f" layout="tb">` +
		pagina1XFA + cuerpo + `</subform></template>`
}

func datosDeXFA(cuerpo string) string {
	return `<xfa:datasets xmlns:xfa="http://www.xfa.org/schema/xfa-data/1.0/"><xfa:data><f>` + cuerpo +
		`</f></xfa:data></xfa:datasets>`
}

func dibujoXFA(texto, alto string) string {
	return `<draw w="3in" h="` + alto + `"><value><text>` + texto + `</text></value></draw>`
}

// conPlantillaXFA arma un XFA dinámico con esta plantilla y, si no es "", con
// estos datos.
func conPlantillaXFA(t *testing.T, plantilla, datos string) *PDFDoc {
	t.Helper()
	pre, post := flujoDe(`<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">`), flujoDe(`</xdp:xdp>`)
	if datos == "" {
		return xfaDinamico(t, `[(preamble) 5 0 R (template) 6 0 R (postamble) 7 0 R]`, pre, flujoDe(plantilla), post)
	}
	return xfaDinamico(t, `[(preamble) 5 0 R (template) 6 0 R (datasets) 7 0 R (postamble) 8 0 R]`,
		pre, flujoDe(plantilla), flujoDe(datos), post)
}

// textosDeLaVista es el texto de cada página que se enseña, con los espacios juntos.
func textosDeLaVista(t *testing.T, d *PDFDoc) []string {
	t.Helper()
	v := d.Vista()
	out := make([]string, v.NumPaginas())
	for i := range out {
		s, err := v.TextoPlano(i)
		if err != nil {
			t.Fatalf("página %d: %v", i+1, err)
		}
		out[i] = strings.Join(strings.Fields(s), " ")
	}
	return out
}

// oscuros cuenta los píxeles oscuros del PNG dentro del rectángulo.
func oscuros(t *testing.T, raw []byte, r image.Rectangle) int {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	r = r.Intersect(img.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if g, _ := color.GrayModel.Convert(img.At(x, y)).(color.Gray); g.Y < 128 {
				n++
			}
		}
	}
	return n
}

func pngDeLaVista(t *testing.T, d *PDFDoc, i int) []byte {
	t.Helper()
	raw, err := d.Vista().RenderizarPaginaPNG(i, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Lo que se pedía: un XFA dinámico enseña SUS páginas —el texto de la
// plantilla, los rótulos y los valores de los datos—, no la hoja de «espere».
// Y pintar, contar las páginas y sacar el texto van todos por ahí.
func TestXFAVistaPintaElFormulario(t *testing.T) {
	plantilla := plantillaDeXFA(dibujoXFA("Solicitud de alta", "0.5in") +
		`<field name="nombre" w="4in" h="0.4in"><ui><textEdit/></ui>` +
		`<caption reserve="1in"><value><text>Nombre:</text></value></caption></field>`)
	d := conPlantillaXFA(t, plantilla, datosDeXFA(`<nombre>Ana Pérez</nombre>`))
	original := bytes.Clone(d.buf)

	v := d.Vista()
	if v == d {
		t.Fatal("la vista de un XFA dinámico es el propio documento: se vería la hoja de «espere»")
	}
	textos := textosDeLaVista(t, d)
	if len(textos) != 1 {
		t.Fatalf("páginas = %q, quería una", textos)
	}
	for _, s := range []string{"Solicitud de alta", "Nombre:", "Ana Pérez"} {
		if !strings.Contains(textos[0], s) {
			t.Errorf("falta %q en la página: %q", s, textos[0])
		}
	}
	if pags, _ := Summary(d, 0)["paginas"].([]PageIndex); len(pags) != 1 || pags[0].Extracto == nil ||
		!strings.Contains(*pags[0].Extracto, "Solicitud de alta") {
		t.Errorf("Summary paginas = %+v", pags)
	}
	spans, err := TextSpans(context.Background(), d)
	if err != nil || len(spans) != 1 || !strings.Contains(fmt.Sprint(spans[0]), "Ana Pérez") {
		t.Errorf("TextSpans = %v, %v", spans, err)
	}
	res, err := RenderView(context.Background(), d, map[string]string{"pagina": "1", "formato": "png"})
	if err != nil {
		t.Fatal(err)
	}
	if oscuros(t, res.Data, image.Rect(0, 0, 612, 100)) == 0 {
		t.Error("RenderView pinta la página en blanco")
	}

	// El documento no cambia: ni sus bytes, ni sus páginas, ni su hoja.
	if !bytes.Equal(d.buf, original) || d.NumPaginas() != 1 {
		t.Error("pintar la vista ha cambiado el documento")
	}
	if s, _ := d.TextoPlano(0); strings.Contains(s, "Solicitud") {
		t.Errorf("la página del fichero dice %q", s)
	}
	if d.Vista() != v {
		t.Error("la vista se maqueta cada vez")
	}
}

// Rellenar escribe lo mismo se haya pintado antes o no: la vista no se guarda.
func TestXFAVistaNoCambiaLoQueSeGuarda(t *testing.T) {
	plantilla := plantillaDeXFA(`<field name="nombre" w="4in" h="0.4in"><ui><textEdit/></ui></field>`)
	datos := datosDeXFA(`<nombre>Ana</nombre>`)
	sinPintar, pintado := conPlantillaXFA(t, plantilla, datos), conPlantillaXFA(t, plantilla, datos)
	_ = pngDeLaVista(t, pintado, 0)
	campos := sinPintar.CamposDelFormulario()
	if len(campos) != 1 {
		t.Fatalf("campos = %+v", campos)
	}
	valores := map[string]string{campos[0].Nombre: "Luis"}
	a, err := RellenarFormularioPDF(sinPintar, valores)
	if err != nil {
		t.Fatal(err)
	}
	b, err := RellenarFormularioPDF(pintado, valores)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Error("rellenar después de pintar escribe otra cosa")
	}
	if got := textosDeLaVista(t, reabrir(t, b)); len(got) != 1 || !strings.Contains(got[0], "Luis") {
		t.Errorf("después de rellenar se ve %q", got)
	}
}

// Solo se maqueta un XFA dinámico: un PDF corriente y un XFA híbrido traen sus
// propias páginas, y la vista son ellas.
func TestXFAVistaSoloEnDinamicos(t *testing.T) {
	corriente := reabrir(t, pdfMinimo(t, `<< /Size 4 /Root 1 0 R >>`, nil))
	if corriente.Vista() != corriente {
		t.Error("un PDF sin XFA tiene otra vista")
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [] /XFA [(template) 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		flujoDe(plantillaDeXFA(dibujoXFA("Hola", "1in"))),
	}
	hibrido := reabrir(t, pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, objs))
	if hibrido.FormularioXFA() != XFAHibrido || hibrido.Vista() != hibrido {
		t.Errorf("un XFA %q tiene otra vista", hibrido.FormularioXFA())
	}
	// Y una plantilla que no se entiende deja la hoja que trae el fichero.
	roto := conPlantillaXFA(t, `<template><nada/></template>`, "")
	if roto.Vista() != roto {
		t.Error("una plantilla sin subformulario da otra vista")
	}
}

func TestXFAMedidas(t *testing.T) {
	casos := []struct {
		s    string
		pt   float64
		vale bool
	}{
		{"1in", 72, true},
		{"25.4mm", 72, true},
		{"2.54cm", 72, true},
		{"72pt", 72, true},
		{"1000mp", 1, true},
		{"2", 144, true},
		{" 0.5in ", 36, true},
		{"1162.mm", 1162 * 72 / 25.4, true},
		{"1e9in", maxMedidaXFA, true},
		{"-1e9in", -maxMedidaXFA, true},
		{"", 0, false},
		{"in", 0, false},
		{"abc", 0, false},
		{"NaNin", 0, false},
		{"Inf", 0, false},
	}
	for _, c := range casos {
		pt, ok := medidaXFA(c.s, 72)
		if ok != c.vale || (ok && (pt-c.pt > 1e-9 || c.pt-pt > 1e-9)) {
			t.Errorf("medidaXFA(%q) = %v, %v; quería %v, %v", c.s, pt, ok, c.pt, c.vale)
		}
	}
}

// Un subformulario que se repite sale una vez por registro de los datos, dentro
// de su <occur>; sin datos, las veces de `initial`.
func TestXFASubformulariosSegunLosDatos(t *testing.T) {
	linea := func(occur string) string {
		return `<subform name="linea" layout="tb">` + occur + dibujoXFA("Línea", "0.3in") +
			`<field name="importe" w="2in" h="0.3in"><ui><numericEdit/></ui></field></subform>`
	}
	tres := `<linea><importe>11</importe></linea><linea><importe>22</importe></linea><linea><importe>33</importe></linea>`
	casos := []struct {
		nombre, occur, datos string
		quiere               string
	}{
		{"una por registro", `<occur min="0" max="-1"/>`, datosDeXFA(tres), "Línea 11 Línea 22 Línea 33"},
		{"hasta su max", `<occur min="0" max="2"/>`, datosDeXFA(tres), "Línea 11 Línea 22"},
		{"min 0 sin registros", `<occur min="0" max="-1"/>`, datosDeXFA(`<otro>1</otro>`), "Fin"},
		{"min 2 con uno", `<occur min="2" max="-1"/>`, datosDeXFA(`<linea><importe>7</importe></linea>`), "Línea 7 Línea Fin"},
		{"sin datos, initial", `<occur min="0" max="-1" initial="2"/>`, "", "Línea Línea Fin"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := conPlantillaXFA(t, plantillaDeXFA(linea(c.occur)+dibujoXFA("Fin", "0.3in")), c.datos)
			got := textosDeLaVista(t, d)
			if len(got) != 1 || !strings.HasPrefix(got[0], c.quiere) {
				t.Fatalf("se ve %q, quería %q", got, c.quiere)
			}
			if n := strings.Count(got[0], "Línea"); n != strings.Count(c.quiere, "Línea") {
				t.Fatalf("%d líneas en %q", n, got[0])
			}
		})
	}
}

// Lo oculto, lo inactivo y lo que es solo de pantalla no se pinta.
func TestXFAOcultoNoSePinta(t *testing.T) {
	plantilla := plantillaDeXFA(dibujoXFA("Visible", "0.3in") +
		`<draw w="3in" h="0.3in" presence="hidden"><value><text>Oculto</text></value></draw>` +
		`<draw w="3in" h="0.3in" relevant="-print"><value><text>Pantalla</text></value></draw>` +
		`<subform layout="tb" presence="inactive">` + dibujoXFA("Inactivo", "0.3in") + `</subform>` +
		`<draw w="3in" h="0.3in" presence="invisible"><value><text>Invisible</text></value></draw>`)
	got := textosDeLaVista(t, conPlantillaXFA(t, plantilla, ""))
	if len(got) != 1 || got[0] != "Visible" {
		t.Fatalf("se ve %q", got)
	}
}

// Lo que no cabe sigue en la página siguiente, y un breakBefore empieza otra.
func TestXFASeRepartePorPaginas(t *testing.T) {
	var sb strings.Builder
	for i := 1; i <= 25; i++ {
		sb.WriteString(dibujoXFA(fmt.Sprintf("L%02d", i), "1in"))
	}
	got := textosDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(sb.String()), ""))
	// Once pulgadas de área: once por página.
	if len(got) != 3 || !strings.HasSuffix(got[0], "L11") || !strings.HasPrefix(got[1], "L12") ||
		!strings.HasSuffix(got[1], "L22") || got[2] != "L23 L24 L25" {
		t.Fatalf("páginas = %q", got)
	}

	salto := plantillaDeXFA(dibujoXFA("Primera", "1in") +
		`<subform layout="tb"><breakBefore targetType="pageArea"/>` + dibujoXFA("Segunda", "1in") + `</subform>`)
	if got := textosDeLaVista(t, conPlantillaXFA(t, salto, "")); len(got) != 2 || got[0] != "Primera" || got[1] != "Segunda" {
		t.Fatalf("con breakBefore = %q", got)
	}
}

// «keep intact» lleva entero a la página siguiente lo que cabe en ella; lo que
// no cabe en ninguna se parte. Y el minH de lo partido llena lo que queda de la
// página sin empujar más páginas. Es el IMM 1344 del corpus: su primera sección
// pide 1162 mm, y la página 1 salía vacía con la sección entera en la 2.
func TestXFAKeepIntactYMinH(t *testing.T) {
	seccion := func(extra string) string {
		return `<subform layout="tb" w="8.5in"` + extra + dibujoXFA("Uno", "0.5in") + dibujoXFA("Dos", "0.5in") + `</subform>`
	}
	intacto := `<keep intact="contentArea"/>`
	casos := []struct {
		nombre, cuerpo string
		quiere         []string
	}{
		{"sin keep se parte", dibujoXFA("Título", "10.5in") + seccion(">"), []string{"Título Uno", "Dos"}},
		{"keep: entero a la siguiente", dibujoXFA("Título", "10.5in") + seccion(">"+intacto), []string{"Título", "Uno Dos"}},
		{"keep que no cabe en ninguna", dibujoXFA("Título", "1in") + seccion(` minH="2000pt">`+intacto) +
			dibujoXFA("Tres", "1in"), []string{"Título Uno Dos", "Tres"}},
		{"minH que no empuja páginas", dibujoXFA("Título", "1in") + seccion(` minH="2000pt">`) +
			dibujoXFA("Tres", "1in"), []string{"Título Uno Dos", "Tres"}},
		{"dentro de un lr-tb", `<subform layout="lr-tb" w="8.5in">` + dibujoXFA("Título", "1in") +
			seccion(` minH="2000pt">`+intacto) + dibujoXFA("Tres", "1in") + `</subform>`, []string{"Título Uno Dos", "Tres"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := textosDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(c.cuerpo), ""))
			if !slices.Equal(got, c.quiere) {
				t.Fatalf("páginas = %q, quería %q", got, c.quiere)
			}
		})
	}
}

// Una casilla marcada lleva su marca, y de un grupo de opciones solo la elegida.
func TestXFACasillasYOpciones(t *testing.T) {
	plantilla := plantillaDeXFA(`<subform layout="position" w="8.5in" h="3in">` +
		`<field name="acepto" x="100pt" y="100pt" w="20pt" h="20pt"><ui><checkButton size="20pt"/></ui>` +
		`<items><text>1</text><text>0</text></items></field>` +
		`<exclGroup name="pago" x="200pt" y="100pt" w="200pt" h="20pt">` +
		`<field name="a" x="0pt" y="0pt" w="20pt" h="20pt"><ui><checkButton shape="round" size="20pt"/></ui>` +
		`<items><text>tarjeta</text></items></field>` +
		`<field name="b" x="100pt" y="0pt" w="20pt" h="20pt"><ui><checkButton shape="round" size="20pt"/></ui>` +
		`<items><text>efectivo</text></items></field></exclGroup></subform>`)
	dentro := func(x int) image.Rectangle { return image.Rect(x+4, 104, x+16, 116) }
	casos := []struct {
		datos                 string
		acepto, tarjeta, efec bool
	}{
		{`<acepto>1</acepto><pago>efectivo</pago>`, true, false, true},
		{`<acepto>0</acepto><pago>tarjeta</pago>`, false, true, false},
		{`<acepto></acepto><pago>otro</pago>`, false, false, false},
	}
	for _, c := range casos {
		raw := pngDeLaVista(t, conPlantillaXFA(t, plantilla, datosDeXFA(c.datos)), 0)
		for _, k := range []struct {
			nombre string
			x      int
			quiere bool
		}{{"acepto", 100, c.acepto}, {"tarjeta", 200, c.tarjeta}, {"efectivo", 300, c.efec}} {
			if marcada := oscuros(t, raw, dentro(k.x)) > 0; marcada != k.quiere {
				t.Errorf("%s: %s marcada = %v", c.datos, k.nombre, marcada)
			}
		}
	}
}

// Una lista enseña el texto de la opción, no lo que se guarda.
func TestXFAListaEnseñaSuTexto(t *testing.T) {
	plantilla := plantillaDeXFA(`<field name="pais" w="2in" h="0.3in"><ui><choiceList/></ui>` +
		`<items><text>Italia</text><text>Francia</text></items>` +
		`<items save="1" presence="hidden"><text>IT</text><text>FR</text></items></field>`)
	got := textosDeLaVista(t, conPlantillaXFA(t, plantilla, datosDeXFA(`<pais>FR</pais>`)))
	if len(got) != 1 || got[0] != "Francia" {
		t.Fatalf("se ve %q", got)
	}
}

// El texto fuera de WinAnsi va con la Liberation incrustada, y el rico conserva
// sus espacios entre trozos de distinta letra.
func TestXFATextoFueraDeWinAnsiYRico(t *testing.T) {
	plantilla := plantillaDeXFA(dibujoXFA("Ωmega жук €", "0.3in") +
		`<draw w="5in" h="0.3in"><value><exData contentType="text/html">` +
		`<body xmlns="http://www.w3.org/1999/xhtml"><p>Importante: <b>negrita</b> y <i>cursiva</i>.</p></body>` +
		`</exData></value></draw>`)
	got := textosDeLaVista(t, conPlantillaXFA(t, plantilla, ""))
	if len(got) != 1 || got[0] != "Ωmega жук € Importante: negrita y cursiva." {
		t.Fatalf("se ve %q", got)
	}
}

func pngCodificado(t *testing.T, img image.Image) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

// Una imagen de la plantilla se pinta; una que declara más lado del tope, no se
// decodifica siquiera.
func TestXFAImagen(t *testing.T) {
	roja := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < len(roja.Pix); i += 4 {
		roja.Pix[i], roja.Pix[i+3] = 200, 255
	}
	con := func(b64 string) *PDFDoc {
		return conPlantillaXFA(t, plantillaDeXFA(`<draw w="1in" h="1in"><value><image contentType="image/png">`+
			b64+`</image></value></draw>`), "")
	}
	d := con(pngCodificado(t, roja))
	if n := oscuros(t, pngDeLaVista(t, d, 0), image.Rect(10, 10, 60, 60)); n < 2000 {
		t.Errorf("la imagen pinta %d píxeles", n)
	}
	if n := imagenesDeLaVista(t, d); n != 1 {
		t.Errorf("%d imágenes en la vista", n)
	}
	enorme := con(pngCodificado(t, image.NewGray(image.Rect(0, 0, maxLadoImagenXFA+1, 1))))
	if n := imagenesDeLaVista(t, enorme); n != 0 {
		t.Errorf("la imagen de más está en la vista (%d)", n)
	}
}

// pixelDe es el color del píxel (x, y) del PNG.
func pixelDe(t *testing.T, raw []byte, x, y int) [3]uint8 {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
	return [3]uint8{c.R, c.G, c.B}
}

// cerca dice si dos colores se parecen, con margen para el suavizado.
func cerca(a, b [3]uint8) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d < -24 || d > 24 {
			return false
		}
	}
	return true
}

// Un <fill> puede ser un degradado, una trama o un punteado, no solo un color:
// el degradado va del color del <fill> al de su hijo; la trama son líneas del
// color del hijo, y el punteado, la mezcla de los dos. Antes todo era liso del
// color del <fill>, y el `<pattern type="crossDiagonal">` de resolve_nodes_0
// de PDFium salía como un óvalo blanco.
func TestXFARellenos(t *testing.T) {
	// Un rectángulo de 2 x 1 pulgadas arriba a la izquierda, sin bordes: a
	// escala 1, sus píxeles van de (0, 0) a (144, 72).
	rect := func(fill string) string {
		return `<draw w="2in" h="1in"><value><rectangle><edge presence="hidden"/>` + fill +
			`</rectangle></value></draw>`
	}
	pinta := func(t *testing.T, fill string) []byte {
		t.Helper()
		return pngDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(rect(fill)), ""), 0)
	}
	blanco, azul, negro := [3]uint8{255, 255, 255}, [3]uint8{0, 0, 255}, [3]uint8{0, 0, 0}
	type punto struct {
		x, y  int
		color [3]uint8
	}
	casos := []struct {
		nombre, fill string
		puntos       []punto
	}{
		{"liso", `<fill><color value="0,0,255"/></fill>`, []punto{{4, 36, azul}, {140, 36, azul}}},
		{
			"degradado hacia la derecha", `<fill><linear><color value="0,0,255"/></linear></fill>`,
			[]punto{{2, 36, blanco}, {72, 36, [3]uint8{128, 128, 255}}, {142, 36, azul}},
		},
		{
			"degradado hacia la izquierda", `<fill><linear type="toLeft"><color value="0,0,255"/></linear></fill>`,
			[]punto{{2, 36, azul}, {142, 36, blanco}},
		},
		{
			"degradado hacia abajo", `<fill><linear type="toBottom"><color value="0,0,255"/></linear></fill>`,
			[]punto{{72, 2, blanco}, {72, 70, azul}},
		},
		{
			"degradado hacia arriba", `<fill><linear type="toTop"><color value="0,0,255"/></linear></fill>`,
			[]punto{{72, 2, azul}, {72, 70, blanco}},
		},
		{
			"degradado del color del fill", `<fill><color value="0,0,255"/><linear/></fill>`,
			[]punto{{2, 36, azul}, {142, 36, negro}},
		},
		{
			"radial hacia el borde", `<fill><radial><color value="0,0,255"/></radial></fill>`,
			[]punto{{72, 36, blanco}, {1, 1, azul}},
		},
		{
			"radial hacia el centro", `<fill><radial type="toCenter"><color value="0,0,255"/></radial></fill>`,
			[]punto{{72, 36, azul}, {1, 1, blanco}},
		},
		{"punteado", `<fill><stipple rate="25"/></fill>`, []punto{{4, 36, [3]uint8{191, 191, 191}}, {140, 60, [3]uint8{191, 191, 191}}}},
		{
			"punteado a medias", `<fill><color value="0,0,255"/><stipple><color value="255,255,255"/></stipple></fill>`,
			[]punto{{72, 36, [3]uint8{128, 128, 255}}},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			raw := pinta(t, c.fill)
			for _, p := range c.puntos {
				if got := pixelDe(t, raw, p.x, p.y); !cerca(got, p.color) {
					t.Errorf("(%d, %d) = %v; quería %v", p.x, p.y, got, p.color)
				}
			}
		})
	}

	// Una trama son líneas finas del color del hijo, cada pocos puntos: ni lisa
	// ni vacía. Y cada tipo, en su dirección.
	tramas := map[string]struct{ filas, columnas bool }{
		"horizontal": {true, false}, "vertical": {false, true}, "crossHatch": {true, true}, "": {true, true},
		"diagonalLeft": {false, false}, "diagonalRight": {false, false}, "crossDiagonal": {false, false},
	}
	for tipo, quiero := range tramas {
		t.Run("trama "+tipo, func(t *testing.T) {
			attr := ""
			if tipo != "" {
				attr = ` type="` + tipo + `"`
			}
			raw := pinta(t, `<fill><pattern`+attr+`/></fill>`)
			dentro := oscuros(t, raw, image.Rect(10, 10, 134, 62))
			if total := 124 * 52; dentro < total/20 || dentro > total/2 {
				t.Fatalf("%d de %d píxeles oscuros", dentro, total)
			}
			// Una fila o una columna entera oscura es una línea recta.
			fila, columna := false, false
			for y := 10; y < 62; y++ {
				fila = fila || oscuros(t, raw, image.Rect(10, y, 134, y+1)) == 124
			}
			for x := 10; x < 134; x++ {
				columna = columna || oscuros(t, raw, image.Rect(x, 10, x+1, 62)) == 52
			}
			if fila != quiero.filas || columna != quiero.columnas {
				t.Errorf("filas %v, columnas %v; quería %+v", fila, columna, quiero)
			}
		})
	}
	t.Run("diagonales", func(t *testing.T) {
		// La de `\` baja hacia la derecha y la de `/` sube: lo oscuro de una
		// columna se repite dos filas más abajo dos columnas más allá, o dos
		// filas más arriba. Con dos y no más: a ocho está la línea de al lado.
		inclinacion := func(tipo string) (baja, sube int) {
			img, err := png.Decode(bytes.NewReader(pinta(t, `<fill><pattern type="`+tipo+`"/></fill>`)))
			if err != nil {
				t.Fatal(err)
			}
			tinta := func(x, y int) bool {
				g, _ := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
				return g.Y < 200
			}
			for y := 10; y < 60; y++ {
				if tinta(40, y) && tinta(42, y+2) {
					baja++
				}
				if tinta(40, y) && tinta(42, y-2) {
					sube++
				}
			}
			return baja, sube
		}
		for tipo, quiero := range map[string][2]bool{
			"diagonalLeft": {true, false}, "diagonalRight": {false, true}, "crossDiagonal": {true, true},
		} {
			if b, s := inclinacion(tipo); (b > 5) != quiero[0] || (s > 5) != quiero[1] {
				t.Errorf("%s: baja %d, sube %d", tipo, b, s)
			}
		}
	})
	t.Run("misma tinta en diagonal", func(t *testing.T) {
		// Las diagonales están más juntas que las rectas —ocho puntos en
		// horizontal son 5,7 de una a otra—, así que van más finas: las dos
		// tramas cruzadas manchan lo mismo, como en PDFium. Se mira a escala 4
		// porque a 1 cualquier línea fina ocupa un píxel.
		tinta := func(tipo string) int {
			d := conPlantillaXFA(t, plantillaDeXFA(rect(`<fill><pattern type="`+tipo+`"/></fill>`)), "")
			raw, err := d.Vista().RenderizarPaginaPNG(0, OpcionesRender{Escala: 4})
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			suma := 0
			for y := 40; y < 240; y++ {
				for x := 40; x < 536; x++ {
					g, _ := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
					suma += 255 - int(g.Y)
				}
			}
			return suma
		}
		if r := float64(tinta("crossDiagonal")) / float64(tinta("crossHatch")); r < 0.85 || r > 1.2 {
			t.Errorf("la trama diagonal mancha %.2f veces lo que la recta", r)
		}
	})
	t.Run("recortado a la figura", func(t *testing.T) {
		// En un óvalo, el degradado y la trama no se salen por las esquinas.
		for _, fill := range []string{
			`<fill><linear type="toLeft"><color value="0,0,255"/></linear></fill>`,
			`<fill><radial type="toCenter"><color value="0,0,0"/></radial></fill>`,
			`<fill><pattern type="crossDiagonal"/></fill>`,
		} {
			raw := pngDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(`<draw w="2in" h="1in"><value><arc>`+
				`<edge presence="hidden"/>`+fill+`</arc></value></draw>`), ""), 0)
			if got := pixelDe(t, raw, 3, 3); got != blanco {
				t.Errorf("%s: la esquina es %v", fill, got)
			}
			if n := oscuros(t, raw, image.Rect(0, 0, 12, 12)); n != 0 {
				t.Errorf("%s: %d píxeles oscuros en la esquina", fill, n)
			}
			if got := pixelDe(t, raw, 72, 36); got == blanco && !strings.Contains(fill, "pattern") {
				t.Errorf("%s: el centro está en blanco", fill)
			}
		}
	})

	t.Run("un degradado por colores", func(t *testing.T) {
		lineal := func(c string) string {
			return rect(`<fill><linear><color value="` + c + `"/></linear></fill>`)
		}
		d := conPlantillaXFA(t, plantillaDeXFA(lineal("0,0,255")+lineal("0,0,255")+lineal("255,0,0")), "")
		p, err := d.Vista().Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		recursos, _ := d.Vista().resolver(p.dict["Resources"]).(pdfDict)
		sh, _ := d.Vista().resolver(recursos["Shading"]).(pdfDict)
		if len(sh) != 2 {
			t.Fatalf("%d degradados: %v", len(sh), sh)
		}
	})
	t.Run("tope de degradados", func(t *testing.T) {
		m := nuevoMaquetadorXFA()
		for i := range maxSombrasXFA + 3 {
			r := rellenoXFA{tipo: "linear", c1: [3]float64{float64(i), 0, 0}, m: m}
			if n := m.sombra(r); (n == "") != (i >= maxSombrasXFA) {
				t.Fatalf("degradado %d: %q", i, n)
			}
		}
		var l lapizXFA
		r := rellenoXFA{tipo: "linear", c0: [3]float64{0, 0, 1}, m: m}
		r.pintar(&l, func() { l.rect(0, 0, 10, 10) }, 0, 0, 10, 10)
		if s := l.b.String(); strings.Contains(s, " sh") || !strings.Contains(s, " rg") {
			t.Errorf("sin sitio para el degradado no cae a liso: %q", s)
		}
	})
}

// Un borde `lowered` —el «cuadro hundido» que Designer pone a los campos— o
// `raised` —el de sus botones— es un marco del color del lado en la mitad de
// fuera de su grosor y, en la de dentro, un bisel como el de los widgets de
// AcroForm. Antes era una línea negra lisa, más oscura que en PDFium.
func TestXFABordesEnRelieve(t *testing.T) {
	// Una caja de 2 x 1 pulgadas arriba a la izquierda: a escala 1, de (0, 0) a
	// (144, 72). Con 8 pt, el marco va de 0 a 4 y el bisel, de 4 a 8.
	pinta := func(t *testing.T, borde string) []byte {
		t.Helper()
		return pngDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(`<draw w="2in" h="1in"><border>`+borde+
			`</border><value><text> </text></value></draw>`), ""), 0)
	}
	negro, blanco := [3]uint8{0, 0, 0}, [3]uint8{255, 255, 255}
	gris, plata, rojo := [3]uint8{128, 128, 128}, [3]uint8{191, 191, 191}, [3]uint8{255, 0, 0}
	type punto struct {
		x, y  int
		color [3]uint8
	}
	for _, c := range []struct {
		nombre, borde string
		puntos        []punto
	}{
		{"hundido", `<edge stroke="lowered" thickness="8pt"/>`, []punto{
			{72, 2, negro},
			{72, 6, gris},
			{6, 36, gris},
			{72, 66, plata},
			{138, 36, plata},
			{72, 36, blanco},
			{2, 36, negro},
			{142, 36, negro},
			{72, 70, negro},
		}},
		{
			"en relieve", `<edge stroke="raised" thickness="8pt"><color value="255,0,0"/></edge><fill><color value="0,0,255"/></fill>`,
			[]punto{{72, 2, rojo}, {72, 6, blanco}, {6, 36, blanco}, {72, 66, [3]uint8{0, 0, 128}}, {138, 36, [3]uint8{0, 0, 128}}, {72, 36, [3]uint8{0, 0, 255}}},
		},
		{"en relieve sin fondo", `<edge stroke="raised" thickness="8pt"/>`, []punto{{72, 6, blanco}, {72, 66, gris}}},
		// Un borde liso va centrado en el de la caja (`hand="even"`): la mitad
		// de dentro es lo que se ve, y la de fuera se sale de la página.
		{"liso", `<edge thickness="8pt"/>`, []punto{{72, 2, negro}, {72, 6, blanco}, {72, 70, negro}, {72, 66, blanco}}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			raw := pinta(t, c.borde)
			for _, p := range c.puntos {
				if got := pixelDe(t, raw, p.x, p.y); !cerca(got, p.color) {
					t.Errorf("(%d, %d) = %v; quería %v", p.x, p.y, got, p.color)
				}
			}
		})
	}
	t.Run("medio punto", func(t *testing.T) {
		// Con el grosor de Designer, el marco y el bisel son de un cuarto de
		// punto: se rellenan, no se trazan, y no salen como una línea negra de
		// un píxel.
		raw := pinta(t, `<edge stroke="lowered"/>`)
		for _, p := range [][2]int{{72, 0}, {0, 36}, {72, 71}, {143, 36}} {
			if got := pixelDe(t, raw, p[0], p[1]); got[0] < 150 || got[0] > 230 {
				t.Errorf("(%d, %d) = %v", p[0], p[1], got)
			}
		}
	})
}

// Designer maqueta con las fuentes que declara en el /DR del /AcroForm (la
// Myriad Pro, sin incrustar pero con sus /Widths), y con ellas se mide: medida
// con los de Helvetica, una caja ajustada al texto lo partía en dos («Tes t»,
// en resolve_nodes_0). Al pintar, cada tramo se estrecha con Tz hasta lo medido.
func TestXFAAnchosDeLasFuentesDelDocumento(t *testing.T) {
	// En la fuente del documento, cada carácter mide 400 milésimas: «Test» son
	// 16 pt a 10 pt de cuerpo, y 19,45 con los anchos de Helvetica.
	anchos := func(w string) string { return "[" + strings.Repeat(w+" ", 95) + "]" }
	fuente := func(base, encoding, w string) string {
		return `<< /Type /Font /Subtype /Type1 /BaseFont /` + base + ` /Encoding ` + encoding +
			` /FirstChar 32 /LastChar 126 /Widths ` + anchos(w) + ` >>`
	}
	normal := fuente("MyriadPro-Regular", "/WinAnsiEncoding", "400")
	helvetica := `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`
	// conDos declara dos fuentes: /Helv, que va antes al ordenar, y /MyriadPro-Regular.
	conDos := func(t *testing.T, dibujo, fuenteDR, helv string) *PDFDoc {
		t.Helper()
		pre, post := flujoDe(`<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">`), flujoDe(`</xdp:xdp>`)
		objs := []string{
			`<< /Type /Catalog /Pages 2 0 R /NeedsRendering true /AcroForm << /Fields [] ` +
				`/DR << /Font << /Helv 9 0 R /MyriadPro-Regular 8 0 R >> >> ` +
				`/XFA [(preamble) 5 0 R (template) 6 0 R (postamble) 7 0 R] >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R >>`,
			"<< /Length 0 >>\nstream\n\nendstream",
			pre, flujoDe(plantillaDeXFA(dibujo)), post,
			fuenteDR, helv,
		}
		return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	}
	con := func(t *testing.T, dibujo, fuenteDR string) *PDFDoc {
		t.Helper()
		return conDos(t, dibujo, fuenteDR, helvetica)
	}
	cajaDe := func(ancho, typeface, extra string) string {
		return `<draw w="` + ancho + `" h="1in"><font typeface="` + typeface + `" size="10pt"` + extra +
			`/><value><text>Test</text></value></draw>`
	}
	caja := func(typeface, extra string) string { return cajaDe("18pt", typeface, extra) }
	for _, c := range []struct {
		nombre, dibujo, fuente, quiero string
	}{
		{"la del documento", caja("Myriad Pro", ""), normal, "Test"},
		{"sin ella, Helvetica", caja("Myriad Pro", ""), fuente("Otra-Regular", "/WinAnsiEncoding", "400"), "Tes t"},
		{"otra familia", caja("Frutiger", ""), normal, "Tes t"},
		{"otra variante", caja("Myriad Pro", ` weight="bold"`), normal, "Tes t"},
		{"negrita con la suya", caja("Myriad Pro", ` weight="bold"`), fuente("MyriadPro-Bold", "/WinAnsiEncoding", "400"), "Test"},
		{"subconjunto", caja("Myriad Pro", ""), fuente("ABCDEF+MyriadPro-Regular", "/WinAnsiEncoding", "400"), "Tes t"},
		{"otra codificación", caja("Myriad Pro", ""), fuente("MyriadPro-Regular", "/MacRomanEncoding", "400"), "Tes t"},
		{
			"con diferencias", caja("Myriad Pro", ""),
			fuente("MyriadPro-Regular", "<< /BaseEncoding /WinAnsiEncoding /Differences [65 /B] >>", "400"), "Tes t",
		},
		{
			"WinAnsi en diccionario", caja("Myriad Pro", ""),
			fuente("MyriadPro-Regular", "<< /BaseEncoding /WinAnsiEncoding >>", "400"), "Test",
		},
		{"anchos negativos", caja("Myriad Pro", ""), fuente("MyriadPro-Regular", "/WinAnsiEncoding", "-400"), "Tes t"},
		{"Type3", caja("Myriad Pro", ""), strings.Replace(normal, "/Type1", "/Type3", 1), "Tes t"},
		{"TrueType", caja("Myriad Pro", ""), strings.Replace(normal, "/Type1", "/TrueType", 1), "Test"},
		{"primer código partido", caja("Myriad Pro", ""), strings.Replace(normal, "/FirstChar 32", "/FirstChar 32.5", 1), "Tes t"},
		{"primer código negativo", caja("Myriad Pro", ""), strings.Replace(normal, "/FirstChar 32", "/FirstChar -1", 1), "Tes t"},
		{
			// Lo que no dice, de Helvetica: T con 400 y «est» con los suyos
			// suman 17,34 pt, que no caben en 16.
			"solo algunos anchos", cajaDe("16pt", "Myriad Pro", ""),
			`<< /Type /Font /Subtype /Type1 /BaseFont /MyriadPro-Regular /Encoding /WinAnsiEncoding /FirstChar 84 /Widths [400] >>`,
			"Tes t",
		},
		{"seminegrita", caja("Myriad Pro", ""), fuente("MyriadPro-Semibold", "/WinAnsiEncoding", "400"), "Tes t"},
		{
			"campo", `<field name="c" w="18pt" h="1in"><ui><textEdit multiLine="1"/></ui><font typeface="Myriad Pro" size="10pt"/>` +
				`<value><text>Test</text></value></field>`, normal, "Test",
		},
		{
			"texto rico", `<draw w="18pt" h="1in"><value><exData contentType="text/html">` +
				`<body xmlns="http://www.w3.org/1999/xhtml"><p style="font-family:'Myriad Pro';font-size:10pt">Test</p>` +
				`</body></exData></value></draw>`, normal, "Test",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if got := textosDeLaVista(t, con(t, c.dibujo, c.fuente)); len(got) != 1 || got[0] != c.quiero {
				t.Errorf("se ve %q; quería %q", got, c.quiero)
			}
		})
	}
	t.Run("la primera no vale", func(t *testing.T) {
		// Una fuente sin un ancho que valga no tapa a la siguiente de su familia.
		d := conDos(t, caja("Myriad Pro", ""), normal, fuente("MyriadPro-Roman", "/WinAnsiEncoding", "-400"))
		if got := textosDeLaVista(t, d); len(got) != 1 || got[0] != "Test" {
			t.Errorf("se ve %q", got)
		}
	})
	t.Run("dos de la misma familia", func(t *testing.T) {
		// Manda la primera por orden de clave (/Helv), aquí con 700 milésimas:
		// en 18 pt caben dos letras.
		d := conDos(t, caja("Myriad Pro", ""), normal, fuente("MyriadPro-Roman", "/WinAnsiEncoding", "700"))
		if got := textosDeLaVista(t, d); len(got) != 1 || got[0] != "Te st" {
			t.Errorf("se ve %q", got)
		}
	})

	// Pintado, el tramo ocupa lo medido: Tz lo estrecha al 82 % (1600 / 1945),
	// sin pasar de la mitad ni del doble.
	contenido := func(t *testing.T, d *PDFDoc) string {
		t.Helper()
		v := d.Vista()
		p, err := v.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := v.contenidoDePagina(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, c := range []struct{ w, tz string }{{"400", "82.262 Tz"}, {"100", "50 Tz"}, {"2000", "200 Tz"}} {
		s := contenido(t, con(t, cajaDe("4in", "Myriad Pro", ""), fuente("MyriadPro-Regular", "/WinAnsiEncoding", c.w)))
		if !strings.Contains(s, c.tz+"\n(Test) Tj\n100 Tz") {
			t.Errorf("con anchos de %s, el tramo no va a %q:\n%s", c.w, c.tz, s)
		}
	}
	if s := contenido(t, con(t, cajaDe("4in", "Frutiger", ""), normal)); strings.Contains(s, "Tz") {
		t.Errorf("sin anchos del documento hay Tz:\n%s", s)
	}
	// Más de 3000 milésimas no es un ancho de letra: la fuente no se usa.
	if s := contenido(t, con(t, cajaDe("4in", "Myriad Pro", ""), fuente("MyriadPro-Regular", "/WinAnsiEncoding", "5000"))); strings.Contains(s, "Tz") {
		t.Errorf("con anchos de 5000 hay Tz:\n%s", s)
	}

	// Y se ve: a 40 pt, la palabra mide un 82 % de lo que mide en Helvetica.
	tinta := func(t *testing.T, typeface string) int {
		t.Helper()
		d := con(t, `<draw w="4in" h="1in"><font typeface="`+typeface+`" size="40pt"/>`+
			`<value><text>Test</text></value></draw>`, normal)
		img, err := png.Decode(bytes.NewReader(pngDeLaVista(t, d, 0)))
		if err != nil {
			t.Fatal(err)
		}
		izq, der := 1<<30, -1
		for y := 0; y < 72; y++ {
			for x := 0; x < 288; x++ {
				if g, _ := color.GrayModel.Convert(img.At(x, y)).(color.Gray); g.Y < 128 {
					izq, der = min(izq, x), max(der, x)
				}
			}
		}
		return der - izq + 1
	}
	doc, helv := tinta(t, "Myriad Pro"), tinta(t, "Frutiger")
	if r := float64(doc) / float64(helv); r < 0.77 || r > 0.87 {
		t.Errorf("la palabra mide %d px con la fuente del documento y %d con Helvetica (%.2f)", doc, helv, r)
	}
}

func TestFamiliaDeBaseFont(t *testing.T) {
	for _, c := range []struct {
		nombre, familia string
		variante        int
		ok              bool
	}{
		{"MyriadPro-Regular", "myriadpro", 0, true},
		{"MyriadPro-It", "myriadpro", 2, true},
		{"MyriadPro-BoldIt", "myriadpro", 3, true},
		{"Arial,Bold", "arial", 1, true},
		{"ArialMT", "arial", 0, true},
		{"Arial-BoldMT", "arial", 1, true},
		{"TimesNewRomanPSMT", "timesnewroman", 0, true},
		{"TimesNewRomanPS-BoldItalicMT", "timesnewroman", 3, true},
		{"Helvetica-Oblique", "helvetica", 2, true},
		{"Courier", "courier", 0, true},
		{"ABCDEF+MyriadPro-Regular", "", 0, false},
		{"MyriadPro-Semibold", "", 0, false},
		{"MyriadPro-Cond", "", 0, false},
		{"-Bold", "", 0, false},
		{"Myriad_Pro-Bold_It", "myriadpro", 3, true},
		{"", "", 0, false},
	} {
		f, v, ok := familiaDeBaseFont(c.nombre)
		if f != c.familia || v != c.variante || ok != c.ok {
			t.Errorf("%q = %q %d %v", c.nombre, f, v, ok)
		}
	}
}

// El `hand` de un borde dice dónde va el trazo respecto del borde de la caja:
// centrado (`even`, el de omisión), dentro (`right`) o fuera (`left`). PDFium lo
// centra, y antes aquí iba siempre dentro: el marco de resolve_nodes_0, de
// 2,54 mm, salía 3,6 pt más adentro que en PDFium por cada lado.
func TestXFABordeSegunLaMano(t *testing.T) {
	// La caja va de (72, 72) a (216, 144), a escala 1.
	pinta := func(t *testing.T, borde string) []byte {
		t.Helper()
		return pngDeLaVista(t, conPlantillaXFA(t, plantillaDeXFA(`<subform w="8in" h="4in">`+
			`<draw x="72pt" y="72pt" w="144pt" h="72pt"><border`+borde+`</border>`+
			`<value><text> </text></value></draw></subform>`), ""), 0)
	}
	negro, blanco, gris := [3]uint8{0, 0, 0}, [3]uint8{255, 255, 255}, [3]uint8{128, 128, 128}
	type punto struct {
		x, y  int
		color [3]uint8
	}
	for _, c := range []struct {
		nombre, borde string
		puntos        []punto
	}{
		{"centrado", `><edge thickness="8pt"/>`, []punto{
			{66, 108, blanco},
			{70, 108, negro},
			{74, 108, negro},
			{78, 108, blanco},
			{144, 66, blanco},
			{144, 70, negro},
			{144, 74, negro},
			{144, 78, blanco},
			{214, 108, negro},
			{218, 108, negro},
			{222, 108, blanco},
			{144, 146, negro},
			{144, 150, blanco},
		}},
		{"dentro", ` hand="right"><edge thickness="8pt"/>`, []punto{
			{70, 108, blanco},
			{74, 108, negro},
			{78, 108, negro},
			{82, 108, blanco},
			{144, 70, blanco},
			{144, 78, negro},
			{218, 108, blanco},
			{210, 108, negro},
		}},
		{"fuera", ` hand="left"><edge thickness="8pt"/>`, []punto{
			{62, 108, blanco},
			{66, 108, negro},
			{70, 108, negro},
			{74, 108, blanco},
			{144, 66, negro},
			{144, 74, blanco},
			{222, 108, negro},
			{214, 108, blanco},
		}},
		{
			// Con lados distintos, cada uno sale lo suyo, y el de arriba cubre
			// las esquinas de los de los lados.
			"lados distintos", `><edge thickness="8pt"/><edge thickness="2pt"/>`, []punto{
				{144, 66, blanco},
				{144, 70, negro},
				{144, 74, negro},
				{144, 78, blanco},
				{72, 108, negro},
				{69, 108, blanco},
				{75, 108, blanco},
				{216, 108, negro},
				{219, 108, blanco},
				{72, 70, negro},
			},
		},
		{
			// Un lado oculto no saca nada: el de arriba empieza en la caja.
			"lado oculto", `><edge thickness="2pt"/><edge thickness="2pt"/><edge thickness="2pt"/>` +
				`<edge thickness="8pt" presence="hidden"/>`, []punto{{69, 72, blanco}, {74, 72, negro}, {216, 72, negro}},
		},
		{
			// El relieve se queda dentro, sea cual sea la mano: así lo pinta PDFium.
			"hundido", ` hand="left"><edge stroke="lowered" thickness="8pt"/>`, []punto{
				{70, 108, blanco}, {74, 108, negro}, {78, 108, gris},
			},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			raw := pinta(t, c.borde)
			for _, p := range c.puntos {
				if got := pixelDe(t, raw, p.x, p.y); !cerca(got, p.color) {
					t.Errorf("(%d, %d) = %v; quería %v", p.x, p.y, got, p.color)
				}
			}
		})
	}
	t.Run("rayas", func(t *testing.T) {
		// Los patrones van en grosores: raya de cuatro, puntos de dos y huecos
		// de uno, que es lo que pinta PDFium.
		for trazo, quiero := range map[string]string{
			"dashDotDot": "[16 4 8 4 8 4] 0 d", "dashDot": "[16 4 8 4] 0 d",
			"dashed": "[12 12] 0 d", "dotted": "[4 4] 0 d",
		} {
			d := conPlantillaXFA(t, plantillaDeXFA(`<draw w="144pt" h="72pt"><border><edge stroke="`+trazo+
				`" thickness="4pt"/></border><value><text> </text></value></draw>`), "")
			v := d.Vista()
			p, err := v.Pagina(0)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := v.contenidoDePagina(p)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), quiero) {
				t.Errorf("%s no va a %q:\n%s", trazo, quiero, raw)
			}
		}
	})
}

// La imagen que la plantilla pide por `href` y no trae dentro se busca en el
// árbol /XFAImages del catálogo, por esa misma ruta. Antes se quedaba en blanco
// (las fotos de resolve_nodes_0).
func TestXFAImagenPorHref(t *testing.T) {
	roja := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < len(roja.Pix); i += 4 {
		roja.Pix[i], roja.Pix[i+3] = 200, 255
	}
	var b bytes.Buffer
	if err := png.Encode(&b, roja); err != nil {
		t.Fatal(err)
	}
	con := func(href, contenido string) *PDFDoc {
		pre, post := flujoDe(`<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">`), flujoDe(`</xdp:xdp>`)
		plantilla := plantillaDeXFA(`<draw w="1in" h="1in"><value><image href="` + href +
			`" contentType="image/png">` + contenido + `</image></value></draw>`)
		objs := []string{
			`<< /Type /Catalog /Pages 2 0 R /NeedsRendering true /AcroForm << /Fields [] ` +
				`/XFA [(preamble) 5 0 R (template) 6 0 R (postamble) 7 0 R] >> ` +
				`/Names << /XFAImages << /Kids [8 0 R] >> >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R >>`,
			"<< /Length 0 >>\nstream\n\nendstream",
			pre, flujoDe(plantilla), post,
			`<< /Names [(C:\\fotos\\otra.png) 10 0 R (C:\\fotos\\roja.png) 9 0 R] >>`,
			flujoDe(b.String()),
			flujoDe("no es una imagen"),
		}
		return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	}
	d := con(`C:\fotos\roja.png`, "")
	if n := oscuros(t, pngDeLaVista(t, d, 0), image.Rect(10, 10, 60, 60)); n < 2000 {
		t.Errorf("la imagen por href pinta %d píxeles", n)
	}
	if n := imagenesDeLaVista(t, d); n != 1 {
		t.Errorf("%d imágenes en la vista", n)
	}
	// Lo que trae dentro manda sobre el href; y ni una ruta que no está ni un
	// fichero que no es una imagen pintan nada.
	if n := imagenesDeLaVista(t, con(`C:\fotos\otra.png`, pngCodificado(t, roja))); n != 1 {
		t.Errorf("la imagen de dentro no se pinta (%d)", n)
	}
	for _, href := range []string{`C:\fotos\otra.png`, `C:\fotos\azul.png`, `roja.png`} {
		if n := imagenesDeLaVista(t, con(href, "")); n != 0 {
			t.Errorf("%s: %d imágenes", href, n)
		}
	}
}

func imagenesDeLaVista(t *testing.T, d *PDFDoc) int {
	t.Helper()
	p, err := d.Vista().Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	recursos, _ := d.Vista().resolver(p.dict["Resources"]).(pdfDict)
	xo, _ := d.Vista().resolver(recursos["XObject"]).(pdfDict)
	return len(xo)
}

// Todo lo que viene del fichero tiene tope: páginas, instancias, prototipos que
// se llaman a sí mismos y texto.
func TestXFAAcotado(t *testing.T) {
	t.Run("páginas", func(t *testing.T) {
		datos := datosDeXFA(strings.Repeat("<r/>", 2*maxInstanciasXFA))
		d := conPlantillaXFA(t, plantillaDeXFA(`<subform name="r" layout="tb"><occur max="-1"/>`+
			dibujoXFA("x", "5in")+`</subform>`), datos)
		if n := d.Vista().NumPaginas(); n != maxPaginasXFA {
			t.Fatalf("%d páginas", n)
		}
	})
	t.Run("instancias", func(t *testing.T) {
		pl, err := leerXML([]byte(plantillaDeXFA(`<subform name="r"><occur max="-1"/></subform>`)))
		if err != nil {
			t.Fatal(err)
		}
		ds, err := leerXML([]byte(datosDeXFA(strings.Repeat("<r/>", 5*maxInstanciasXFA))))
		if err != nil {
			t.Fatal(err)
		}
		m := nuevoMaquetadorXFA()
		m.raizDatos = ds.primero("datasets").primero("data")
		raiz := pl.primero("template").primero("subform")
		if n := len(m.fusionarHijos(raiz, nuevoAmbito(m.raizDatos.primero("f")), 0)); n != maxInstanciasXFA {
			t.Fatalf("%d instancias", n)
		}
	})
	t.Run("prototipos en bucle", func(t *testing.T) {
		plantilla := plantillaDeXFA(`<proto><subform id="p" layout="tb"><subform use="#p"/><subform use="#p"/>` +
			`<draw use="#p" w="1in" h="1pt"><value><text>p</text></value></draw></subform></proto>` +
			`<subform use="#p"/><subform id="q" use="#q"/>`)
		inicio := time.Now()
		_ = textosDeLaVista(t, conPlantillaXFA(t, plantilla, ""))
		if dt := time.Since(inicio); dt > 20*time.Second {
			t.Fatalf("ha tardado %v", dt)
		}
	})
	t.Run("texto", func(t *testing.T) {
		d := conPlantillaXFA(t, plantillaDeXFA(`<draw w="8in" minH="1pt"><value><text>`+
			strings.Repeat("ab ", 3*maxRunasXFA)+`</text></value></draw>`), "")
		var total int
		for _, s := range textosDeLaVista(t, d) {
			total += len([]rune(strings.ReplaceAll(s, " ", "")))
		}
		if total == 0 || total > maxRunasXFA {
			t.Fatalf("%d letras", total)
		}
	})
}

// FuzzXFAMaqueta: ninguna plantilla ni ningún dato hace fallar la maqueta ni pasa
// de sus topes, y lo que sale se pinta.
func FuzzXFAMaqueta(f *testing.F) {
	semillas := [][2]string{
		{plantillaXFA, datosXFA},
		{
			plantillaDeXFA(dibujoXFA("Hola", "1in") + `<field name="n" w="2in" h="1cm"><ui><textEdit multiLine="1"/></ui>` +
				`<caption placement="top"><value><text>Nombre</text></value></caption><border><edge thickness="2pt"/></border></field>`),
			datosDeXFA(`<n>Ana</n>`),
		},
		{plantillaDeXFA(`<subform name="r" layout="table" columnWidths="1in -1 2cm"><occur max="-1"/>` +
			`<subform layout="row"><draw><value><text>a</text></value></draw><field name="v" colSpan="2"><ui><textEdit/></ui></field></subform>` +
			`<breakAfter targetType="contentArea"/></subform>`), datosDeXFA(`<r><v>1</v></r><r><v>2</v></r>`)},
		{plantillaDeXFA(`<subform layout="lr-tb" w="4in"><keep intact="contentArea"/><draw w="3in" h="1in" rotate="90">` +
			`<value><arc sweepAngle="270"><fill/></arc></value></draw><field name="c" w="1in"><ui><checkButton/></ui></field>` +
			`<exclGroup name="g"><field name="x"><ui><checkButton shape="round"/></ui></field></exclGroup></subform>`), ""},
		{`<template><subform><pageSet><pageArea><contentArea w="1in" h="1in"/><medium short="1in" long="1in"/></pageArea></pageSet>` +
			`<draw><value><exData contentType="text/html"><body><p style="font-size:30pt">Ω</p></body></exData></value></draw></subform></template>`, ""},
	}
	for _, s := range semillas {
		f.Add([]byte(s[0]), []byte(s[1]))
	}
	origen, err := LeerPDF(pdftest.Minimo(f, `<< /Size 4 /Root 1 0 R >>`, nil))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, plantilla, datos []byte) {
		if len(plantilla)+len(datos) > 1<<16 {
			return
		}
		pl, err := leerXML(plantilla)
		if err != nil {
			return
		}
		var ds *nodoXML
		if a, err := leerXML(datos); err == nil {
			ds = a.primero("datasets")
		}
		mq := maquetarXFA(pl.primero("template"), ds, recursosXFA{})
		if mq == nil || len(mq.paginas) == 0 {
			return
		}
		if len(mq.paginas) > maxPaginasXFA {
			t.Fatalf("%d páginas", len(mq.paginas))
		}
		v := mq.documento(origen)
		if _, err := v.TextoPlano(0); err != nil {
			t.Fatalf("la página 1 no se lee: %v", err)
		}
		if _, err := v.RenderizarPaginaSVG(0, OpcionesRender{Escala: 0.25}); err != nil {
			t.Fatalf("la página 1 no se pinta: %v", err)
		}
	})
}

// El XFA ordena el texto de derecha a izquierda en orden visual: los números van
// a la izquierda del hebreo, los estilos siguen a su palabra, el árabe toma sus
// formas contextuales con /XV y al leer la página sale en orden lógico.
func TestXFADerechaAIzquierda(t *testing.T) {
	t.Parallel()
	t.Run("hebreo con cifras y parentesis", func(t *testing.T) {
		pl := plantillaDeXFA(`<draw w="4in" h="0.5in"><value><text>שלום (123)</text></value></draw>`)
		d := conPlantillaXFA(t, pl, "")
		got := textosDeLaVista(t, d)
		if len(got) != 1 || got[0] != "שלום (123)" {
			t.Fatalf("texto lógico = %q, quería %q", got, "שלום (123)")
		}
		v := d.Vista()
		raw, err := v.contenidoDePagina(v.paginas[0])
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		// En orden visual: "(123) " (WinAnsi, con paréntesis escapados) va a la izquierda del hebreo (/XL0).
		posNum := strings.Index(s, `(\(123\) )`)
		posXL := strings.Index(s, "/XL0 ")
		if posNum < 0 || posXL < 0 || posNum > posXL {
			t.Errorf("en orden visual los números deben ir antes que el hebreo:\n%s", s)
		}
	})

	t.Run("arabe con formas y tinta", func(t *testing.T) {
		pl := plantillaDeXFA(`<draw w="4in" h="0.6in"><font size="14pt"/><value><text>مرحبا بالعالم</text></value></draw>`)
		d := conPlantillaXFA(t, pl, "")
		got := textosDeLaVista(t, d)
		if len(got) != 1 || got[0] != "مرحبا بالعالم" {
			t.Fatalf("texto árabe = %q, quería %q", got, "مرحبا بالعالم")
		}
		v := d.Vista()
		raw, err := v.contenidoDePagina(v.paginas[0])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "/XV0 ") {
			t.Errorf("esperaba fuente de visor /XV0 en el contenido:\n%s", string(raw))
		}
		if n := oscuros(t, pngDeLaVista(t, d, 0), image.Rect(0, 0, 300, 60)); n < 20 {
			t.Errorf("árabe pintado con muy poca tinta: %d píxeles", n)
		}
	})

	t.Run("rico con estilos y dir rtl", func(t *testing.T) {
		pl := plantillaDeXFA(`<draw w="5in" h="0.5in"><value><exData contentType="text/html">` +
			`<body xmlns="http://www.w3.org/1999/xhtml" dir="rtl"><p><b>שלום</b> עולם</p></body>` +
			`</exData></value></draw>`)
		d := conPlantillaXFA(t, pl, "")
		got := textosDeLaVista(t, d)
		if len(got) != 1 || got[0] != "שלום עולם" {
			t.Fatalf("texto rico RTL = %q, quería %q", got, "שלום עולם")
		}
		v := d.Vista()
		raw, err := v.contenidoDePagina(v.paginas[0])
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		// En orden visual, «עולם» (normal, /XL0) va a la izquierda y «שלום» (negrita, /XL1) a la derecha.
		posNormal := strings.Index(s, "/XL0 ")
		posNegrita := strings.Index(s, "/XL1 ")
		if posNormal < 0 || posNegrita < 0 || posNormal > posNegrita {
			t.Errorf("en orden visual la negrita (primera palabra RTL) debe ir a la derecha:\n%s", s)
		}
		// Y con dir="rtl" en una caja de 5in (360pt), el texto queda pegado a la derecha.
		frags, err := v.TextoDePagina(0)
		if err != nil || len(frags) == 0 {
			t.Fatalf("TextoDePagina = %v, %v", frags, err)
		}
		if frags[0].X < 250 {
			t.Errorf("con dir=rtl esperaba alineación derecha (x >= 250), salió x=%v", frags[0].X)
		}
	})
}
