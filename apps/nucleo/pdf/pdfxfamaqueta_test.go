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
		mq := maquetarXFA(pl.primero("template"), ds)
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
