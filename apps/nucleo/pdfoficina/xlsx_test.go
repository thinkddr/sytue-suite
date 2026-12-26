// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"encoding/xml"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// --- Un documento a mano ---

func texto(s string, caja Caja) Pieza {
	return Pieza{Clase: Parrafo, Caja: caja, Base: caja[3] - 2, Renglones: 1, Tramos: []Tramo{{Texto: s, Letra: Letra{Familia: "Arial", Tam: 10}}}}
}

func negrita(p Pieza) Pieza {
	p.Tramos = slices.Clone(p.Tramos)
	for i := range p.Tramos {
		p.Tramos[i].Letra.Negrita = true
	}
	return p
}

// tablaDe tiene esas filas de 12 puntos de alto, con las celdas separadas por «|», y las primeras
// son su cabecera. «·» es un sitio sin celda.
func tablaDe(izq, arriba float64, anchos []float64, titulos int, filas ...string) Pieza {
	t := Pieza{Clase: Tabla, Anchos: anchos}
	y := arriba
	for f, fila := range filas {
		x := izq
		out := Fila{Alto: 12, Titulo: f < titulos}
		for c, s := range strings.Split(fila, "|") {
			caja := Caja{x, y, x + anchos[c], y + 12}
			if s != "·" {
				q := Celda{Columna: c, Filas: 1, Columnas: 1, Caja: caja}
				if s != "" {
					q.Piezas = []Pieza{texto(s, caja)}
				}
				out.Celdas = append(out.Celdas, q)
			}
			x += anchos[c]
		}
		t.Filas = append(t.Filas, out)
		y += 12
	}
	der := izq
	for _, a := range anchos {
		der += a
	}
	t.Caja = Caja{izq, arriba, der, y}
	return t
}

// pagina es una con esas piezas. Las que no dicen dónde están van una debajo de otra.
func pagina(n int, ps ...Pieza) Hoja {
	for i := range ps {
		if p := &ps[i]; p.Caja == (Caja{}) {
			y := 20 * float64(i+1)
			p.Caja, p.Base = Caja{50, y, 100, y + 12}, y+10
		}
	}
	return Hoja{Numero: n, Ancho: 600, Alto: 800, Piezas: ps}
}

// --- El fichero, de vuelta ---

type celdaLeida struct {
	Ref    string `xml:"r,attr"`
	Estilo int    `xml:"s,attr"`
	Tipo   string `xml:"t,attr"`
	Valor  string `xml:"v"`
	Texto  string `xml:"is>t"`
	Trozos []struct {
		Negrita *struct{} `xml:"rPr>b"`
		Texto   string    `xml:"t"`
	} `xml:"is>r"`
	Formula *struct{} `xml:"f"`
}

type hojaLeida struct {
	nombre  string
	crudo   string
	Alturas []struct {
		Alto   float64      `xml:"ht,attr"`
		Celdas []celdaLeida `xml:"c"`
	} `xml:"sheetData>row"`
	Celdas   []celdaLeida `xml:"-"`
	Columnas []struct {
		Ancho float64 `xml:"width,attr"`
	} `xml:"cols>col"`
	Vista struct {
		RTL   string `xml:"rightToLeft,attr"`
		Panel *struct {
			Filas int    `xml:"ySplit,attr"`
			Desde string `xml:"topLeftCell,attr"`
			Fija  string `xml:"state,attr"`
		} `xml:"pane"`
	} `xml:"sheetViews>sheetView"`
	Unidas []struct {
		Ref string `xml:"ref,attr"`
	} `xml:"mergeCells>mergeCell"`
	Enlaces []struct {
		Ref string `xml:"ref,attr"`
	} `xml:"hyperlinks>hyperlink"`
}

type libroLeido struct {
	partes map[string]string
	hojas  []hojaLeida
}

func libroDe(t *testing.T, d Documento, op Opciones) libroLeido {
	t.Helper()
	op.Formato = XLSX
	b, err := Escribir(d, op)
	if err != nil {
		t.Fatal(err)
	}
	l := libroLeido{partes: partesDe(t, b)}
	var w struct {
		Hojas []struct {
			Nombre string `xml:"name,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := xml.Unmarshal([]byte(l.partes["xl/workbook.xml"]), &w); err != nil {
		t.Fatal(err)
	}
	for i, h := range w.Hojas {
		s := l.partes["xl/worksheets/sheet"+strconv.Itoa(i+1)+".xml"]
		x := hojaLeida{nombre: h.Nombre, crudo: s}
		if err := xml.Unmarshal([]byte(s), &x); err != nil {
			t.Fatal(err)
		}
		for _, f := range x.Alturas {
			x.Celdas = append(x.Celdas, f.Celdas...)
		}
		l.hojas = append(l.hojas, x)
	}
	return l
}

func (l libroLeido) nombres() string {
	out := make([]string, len(l.hojas))
	for i, h := range l.hojas {
		out[i] = h.nombre
	}
	return strings.Join(out, "|")
}

// todo son las celdas que dicen algo: los textos entre comillas y los valores tal cual.
func (h hojaLeida) todo() string {
	var out []string
	for _, c := range h.Celdas {
		s := c.Texto
		for _, r := range c.Trozos {
			s += r.Texto
		}
		switch {
		case c.Valor != "":
			out = append(out, c.Ref+"="+c.Valor)
		case s != "":
			out = append(out, c.Ref+"="+strconv.Quote(s))
		}
	}
	return strings.Join(out, " ")
}

func (h hojaLeida) unidas() string {
	out := make([]string, len(h.Unidas))
	for i, u := range h.Unidas {
		out[i] = u.Ref
	}
	return strings.Join(out, " ")
}

func (h hojaLeida) celda(ref string) celdaLeida {
	for _, c := range h.Celdas {
		if c.Ref == ref {
			return c
		}
	}
	return celdaLeida{}
}

// estilo es el <xf> de una celda, con lo que dicen su letra, su fondo y su borde.
func (l libroLeido) estilo(t *testing.T, c celdaLeida) string {
	t.Helper()
	type crudo struct {
		XML string `xml:",innerxml"`
	}
	var e struct {
		Letras  []crudo `xml:"fonts>font"`
		Fondos  []crudo `xml:"fills>fill"`
		Bordes  []crudo `xml:"borders>border"`
		Formato []struct {
			ID     int    `xml:"numFmtId,attr"`
			Codigo string `xml:"formatCode,attr"`
		} `xml:"numFmts>numFmt"`
		Xfs []struct {
			Formato int    `xml:"numFmtId,attr"`
			Letra   int    `xml:"fontId,attr"`
			Fondo   int    `xml:"fillId,attr"`
			Borde   int    `xml:"borderId,attr"`
			XML     string `xml:",innerxml"`
		} `xml:"cellXfs>xf"`
	}
	if err := xml.Unmarshal([]byte(l.partes["xl/styles.xml"]), &e); err != nil {
		t.Fatal(err)
	}
	x := e.Xfs[c.Estilo]
	formato := strconv.Itoa(x.Formato)
	for _, f := range e.Formato {
		if f.ID == x.Formato {
			formato = f.Codigo
		}
	}
	return formato + " " + e.Letras[x.Letra].XML + e.Fondos[x.Fondo].XML + e.Bordes[x.Borde].XML + x.XML
}

func igual(t *testing.T, que, da, quiere string) {
	t.Helper()
	if da != quiere {
		t.Errorf("%s:\n  da     %s\n  quiere %s", que, da, quiere)
	}
}

// --- Las pruebas ---

func documentoConTablas() Documento {
	titulo := texto("Ventas por región", Caja{50, 40, 200, 52})
	titulo.Clase, titulo.Nivel = Titulo, 2
	return Documento{Titulo: "Informe", Idioma: "es", Hojas: []Hoja{pagina(1,
		titulo,
		tablaDe(50, 60, []float64{100, 60, 80}, 1, "Zona|2025|Importe", "Norte|12 %|1.234,50 €", "Sur|8 %|950,00 €"),
		texto("Las cifras son provisionales.", Caja{50, 120, 300, 132}),
		tablaDe(50, 140, []float64{100, 60}, 0, "CP|28013", "Fecha|25/12/2026", "Altas|28013"),
	)}}
}

func TestUnaHojaPorTabla(t *testing.T) {
	l := libroDe(t, documentoConTablas(), Opciones{})
	igual(t, "hojas", l.nombres(), "Ventas por región|Tabla 2|Texto")
	igual(t, "la primera", l.hojas[0].todo(), `A1="Zona" B1="2025" C1="Importe" A2="Norte" B2=0.12 C2=1234.5 A3="Sur" B3=0.08 C3=950`)
	igual(t, "la segunda", l.hojas[1].todo(), `A1="CP" B1="28013" A2="Fecha" B2=46381 A3="Altas" B3=28013`)
	igual(t, "el texto", l.hojas[2].todo(), `A1="Ventas por región" A2="Las cifras son provisionales."`)
	lleva(t, l.estilo(t, l.hojas[0].celda("C2")), `#,##0.00" €" `)
	lleva(t, l.estilo(t, l.hojas[1].celda("B2")), `dd\/mm\/yyyy `)
	lleva(t, l.estilo(t, l.hojas[0].celda("C2")), `horizontal="left"`) // como en la hoja, y no a la derecha
	if c := l.hojas[1].celda("B1"); !strings.HasPrefix(l.estilo(t, c), "49 ") {
		t.Errorf("el código postal no va como texto: %s", l.estilo(t, c))
	}
	codigos := libroDe(t, Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, []float64{100, 60}, 0, "CP|Altas", "28013|28013", "46001|46001"))}}, Opciones{})
	igual(t, "por su cabecera, aunque no conste que lo es", codigos.hojas[0].todo(), `A1="CP" B1="Altas" A2="28013" B2=28013 A3="46001" B3=46001`)
	igual(t, "solo las tablas", libroDe(t, documentoConTablas(), Opciones{SoloTablas: true}).nombres(), "Ventas por región|Tabla 2")

	// Los anchos y los altos de la tabla: en cifras de Calibri 11 y en puntos.
	h := l.hojas[0]
	if len(h.Columnas) != 3 || h.Columnas[0].Ancho != 19.05 || h.Columnas[1].Ancho != 11.43 || len(h.Alturas) != 3 || h.Alturas[1].Alto != 12 {
		t.Errorf("%+v %+v", h.Columnas, h.Alturas)
	}
	lleva(t, l.partes["docProps/core.xml"], "<dc:title>Informe</dc:title>")
}

func TestSinNadaQueEscribir(t *testing.T) {
	for _, op := range []Opciones{{SoloTablas: true}, {SoloTablas: true, Hojas: "pagina"}, {SoloTablas: true, Hojas: "una"}} {
		op.Formato = XLSX
		if _, err := Escribir(Documento{Hojas: []Hoja{pagina(1, texto("Hola", Caja{50, 40, 80, 52}))}}, op); !errors.Is(err, ErrVacio) {
			t.Errorf("%+v: %v", op, err)
		}
	}
}

func TestSeCongelaSoloLaCabeceraDeUnaTablaQueLaTiene(t *testing.T) {
	anchos := []float64{100, 60}
	for _, c := range []struct{ titulos, congeladas int }{{0, 0}, {1, 1}, {2, 2}, {3, 2}} {
		l := libroDe(t, Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, anchos, c.titulos, "a|b", "c|d", "e|f"))}}, Opciones{})
		p := l.hojas[0].Vista.Panel
		if c.congeladas == 0 {
			if p != nil {
				t.Errorf("sin cabecera, congela %d", p.Filas)
			}
			continue
		}
		if p == nil || p.Filas != c.congeladas || p.Desde != "A"+strconv.Itoa(c.congeladas+1) || p.Fija != "frozen" {
			t.Errorf("con %d filas de cabecera: %+v", c.titulos, p)
		}
	}
	d := Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, anchos, 0, "a|b", "c|d", "e|f"))}}
	d.Hojas[0].Piezas[0].Filas[1].Titulo = true
	if libroDe(t, d, Opciones{}).hojas[0].Vista.Panel != nil {
		t.Error("congela una de en medio")
	}
	d = Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, anchos, 1, "a|b", "c|d"))}}
	if libroDe(t, d, Opciones{Hojas: "pagina"}).hojas[0].Vista.Panel != nil {
		t.Error("en una página entera no se congela nada")
	}
}

func TestLosNombresDeLasHojas(t *testing.T) {
	titulo := func(s string) Pieza { p := texto(s, Caja{50, 40, 200, 52}); p.Clase = Titulo; return p }
	dos := negrita(texto("En negrita, y de dos renglones", Caja{50, 40, 200, 52}))
	dos.Renglones = 2
	marca := titulo("BORRADOR")
	marca.Giro = 45
	tabla := tablaDe(50, 60, []float64{100, 60}, 0, "a|b")
	otra := tablaDe(50, 60, []float64{100, 90}, 0, "a|b") // no es la misma que sigue
	encima := []Pieza{
		titulo("Ingresos: 2025/26 [neto]"), titulo("ingresos 2025 26 neto"), titulo("'History'"),
		titulo("Un título que pasa con mucho de lo que cabe"), titulo("Un título que pasa con mucho de lo que no"),
		titulo("*?"), negrita(texto("En negrita", Caja{50, 40, 200, 52})), texto("Tabla 3. Ventas", Caja{50, 40, 200, 52}),
		texto("Un párrafo cualquiera", Caja{50, 40, 200, 52}), dos, marca,
	}
	hojas := make([]Hoja, len(encima)+1)
	for i, p := range encima {
		hojas[i] = pagina(i+1, p, []Pieza{tabla, otra}[i%2])
	}
	hojas[len(encima)] = pagina(12, otra)
	l := libroDe(t, Documento{Hojas: hojas}, Opciones{SoloTablas: true})
	igual(t, "nombres", l.nombres(), "Ingresos 2025 26 neto|ingresos 2025 26 neto 2|History 2|"+
		"Un título que pasa con mucho de|Un título que pasa con mucho 2|Tabla 6|En negrita|Tabla 3. Ventas|Tabla 9|Tabla 10|Tabla 11|Tabla 12")
	cabecera := titulo("Informe")
	cabecera.Papel = Cabecera
	igual(t, "la cabecera no es su título", libroDe(t, Documento{Hojas: []Hoja{pagina(1, cabecera, tabla)}}, Opciones{SoloTablas: true}).nombres(), "Tabla 1")

	d := documentoConTablas()
	d.Hojas[0].Piezas = d.Hojas[0].Piezas[1:]
	n := Nombres{Tabla: "Table", Pagina: "Page {n}.", Texto: "Text", Documento: "Document"}
	igual(t, "en otro idioma", libroDe(t, d, Opciones{Nombres: n}).nombres(), "Table 1|Table 2|Text")
	igual(t, "por páginas", libroDe(t, d, Opciones{Nombres: n, Hojas: "pagina"}).nombres(), "Page 1.")
	igual(t, "todo en una", libroDe(t, d, Opciones{Nombres: n, Hojas: "una"}).nombres(), "Informe")
	d.Titulo = ""
	igual(t, "sin título", libroDe(t, d, Opciones{Nombres: n, Hojas: "una"}).nombres(), "Document")
}

func TestUnaTablaQueSigueEnOtraPaginaEsLaMisma(t *testing.T) {
	anchos := []float64{100, 60}
	pie := texto("Página 1", Caja{50, 780, 100, 790})
	pie.Papel = Pie
	una := tablaDe(50, 60, anchos, 1, "Fecha|Importe", "Enero|1")
	seguida := tablaDe(52, 60, []float64{101, 59}, 1, "Fecha|Importe", "Febrero|2")
	l := libroDe(t, Documento{Hojas: []Hoja{pagina(1, una, pie), pagina(2, seguida)}}, Opciones{SoloTablas: true})
	igual(t, "hojas", l.nombres(), "Tabla 1")
	igual(t, "celdas", l.hojas[0].todo(), `A1="Fecha" B1="Importe" A2="Enero" B2=1 A3="Febrero" B3=2`)
	// Sin repetir la cabecera no se quita nada.
	otra := tablaDe(50, 60, anchos, 0, "Febrero|2")
	igual(t, "sin cabecera", libroDe(t, Documento{Hojas: []Hoja{pagina(1, una), pagina(2, otra)}}, Opciones{}).hojas[0].todo(), `A1="Fecha" B1="Importe" A2="Enero" B2=1 A3="Febrero" B3=2`)
	for nombre, hojas := range map[string][]Hoja{
		"otros anchos":      {pagina(1, una), pagina(2, tablaDe(50, 60, []float64{60, 100}, 1, "Fecha|Importe", "Febrero|2"))},
		"un texto en medio": {pagina(1, una), pagina(2, texto("Otra", Caja{50, 40, 80, 52}), seguida)},
		"un texto detrás":   {pagina(1, una, texto("Total", Caja{50, 90, 80, 102})), pagina(2, seguida)},
	} {
		if n := len(libroDe(t, Documento{Hojas: hojas}, Opciones{SoloTablas: true}).hojas); n != 2 {
			t.Errorf("%s: %d hojas", nombre, n)
		}
	}
}

func TestNuncaUnaFormula(t *testing.T) {
	l := libroDe(t, Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, []float64{100, 60}, 0, "=1+1|=HYPERLINK(\"http://x.eu\")", "@SUM(A1)|+A1"))}}, Opciones{})
	h := l.hojas[0]
	igual(t, "celdas", h.todo(), `A1="=1+1" B1="=HYPERLINK(\"http://x.eu\")" A2="@SUM(A1)" B2="+A1"`)
	for _, c := range h.Celdas {
		if c.Formula != nil || c.Tipo != "inlineStr" || !strings.HasPrefix(l.estilo(t, c), "49 ") {
			t.Errorf("%+v", c)
		}
	}
}

func TestLoQueSeVeDeUnaCelda(t *testing.T) {
	d := tablaDe(50, 60, []float64{100, 60, 60}, 0, "Uno|Dos|Tres", "Uno|Dos|Tres", "a|b|c")
	raya := Borde{Grosor: 0.5, Color: "800000"}
	for f := range 2 {
		c := &d.Filas[f].Celdas[0]
		c.Fondo, c.Vertical, c.Bordes = "ffcc99", Centro, [4]Borde{raya, {}, {Grosor: 3}, {Grosor: 1.5}}
		c.Piezas[0].Alinear = Centro
		c.Piezas[0].Tramos[0].Letra = Letra{Familia: "Times New Roman", Genero: ConRemate, Tam: 9.96, Negrita: true, Cursiva: true, Subrayada: true, Tachada: true, Color: "cc0000"}
	}
	claro := &d.Filas[2].Celdas[0].Piezas[0].Tramos[0].Letra
	claro.Color = "ffffff"
	d.Filas[2].Celdas[1].Piezas[0].Tramos[0].Letra = Letra{Tam: 10, Color: "ffffff", Resaltado: "000080"}
	d.Filas[2].Celdas[2].Piezas[0].Giro = -90
	d.Filas[1].Celdas[2].Piezas[0].Giro = 90
	d.Filas[1].Celdas[1].Piezas[0].Relleno = "ddeeff"
	l := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{})
	h := l.hojas[0]
	igual(t, "el estilo entero", l.estilo(t, h.celda("A1")), `0 <b/><i/><strike/><u/><sz val="10"/><color rgb="FFCC0000"/><name val="Times New Roman"/><family val="1"/>`+
		`<patternFill patternType="solid"><fgColor rgb="FFFFCC99"/><bgColor indexed="64"/></patternFill>`+
		`<left style="medium"><color rgb="FF000000"/></left><right/><top style="thin"><color rgb="FF800000"/></top><bottom style="thick"><color rgb="FF000000"/></bottom><diagonal/>`+
		`<alignment horizontal="center" vertical="center"/>`)
	if a, b, c := h.celda("A1").Estilo, h.celda("A2").Estilo, h.celda("B1").Estilo; a != b || a == c {
		t.Errorf("los estilos se repiten o se confunden: %d %d %d", a, b, c)
	}
	if s := l.estilo(t, h.celda("A3")); strings.Contains(s, "<color") {
		t.Errorf("una letra blanca sin fondo no se ve: %s", s)
	}
	lleva(t, l.estilo(t, h.celda("B3")), `<color rgb="FFFFFFFF"/>`, `<fgColor rgb="FF000080"/>`)
	lleva(t, l.estilo(t, h.celda("C3")), `textRotation="90"`)
	lleva(t, l.estilo(t, h.celda("C2")), `textRotation="180"`)
	lleva(t, l.estilo(t, h.celda("B2")), `<fgColor rgb="FFDDEEFF"/>`)
	lleva(t, l.partes["xl/styles.xml"], `<fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>`)
}

func TestLosTextosDeUnaCelda(t *testing.T) {
	d := tablaDe(50, 60, []float64{100, 100}, 0, "x|x", "x|x", "x|x", "x|x")
	letra, gorda := Letra{Tam: 10}, Letra{Tam: 10, Negrita: true}
	poner := func(f, c int, ts ...Tramo) { d.Filas[f].Celdas[c].Piezas[0].Tramos = ts }
	poner(0, 0, Tramo{Texto: "Total ", Letra: gorda}, Tramo{Texto: "neto", Letra: letra})
	poner(0, 1, Tramo{Texto: "1.234", Letra: letra}, Tramo{Texto: "1", Letra: Letra{Tam: 10, Sube: 1}})
	poner(1, 0, Tramo{Texto: "_x0041_ <&>", Letra: letra})
	poner(1, 1, Tramo{Texto: " 12,5", Letra: gorda}, Tramo{Texto: " ", Letra: letra})
	poner(3, 0, Tramo{Texto: "x", Letra: gorda}, Tramo{Texto: " ", Letra: letra}, Tramo{Texto: "y", Letra: gorda})
	poner(2, 0, Tramo{Texto: "12", Letra: Letra{Tam: 10, Tachada: true}}, Tramo{Texto: "345", Letra: letra})
	poner(2, 1, Tramo{Texto: "sytue", Letra: letra, URL: "https://sytue.eu/a?b=1&c=2"})
	poner(0, 0, Tramo{Texto: "Total ", Letra: gorda}, Tramo{Texto: "neto", Letra: Letra{Tam: 10, Color: "ffffff", Resaltado: "000080"}})
	poner(3, 1, Tramo{Texto: "malo", Letra: letra, URL: "javascript:alert(1)"})
	elemento := texto("dos líneas", Caja{})
	elemento.Clase, elemento.Signo = Elemento, "•"
	d.Filas[3].Celdas[0].Piezas = append(d.Filas[3].Celdas[0].Piezas, elemento)
	l := libroDe(t, Documento{Idioma: "es", Hojas: []Hoja{pagina(1, d)}}, Opciones{})
	h := l.hojas[0]
	igual(t, "celdas", h.todo(), `A1="Total neto" B1="1.2341" A2="_x005F_x0041_ <&>" B2=12.5 A3="12345" B3="sytue" A4="x y\n• dos líneas" B4="malo"`)
	if c := h.celda("A1"); len(c.Trozos) != 2 || c.Trozos[0].Negrita == nil || c.Trozos[1].Negrita != nil {
		t.Errorf("%+v", c)
	}
	if strings.Contains(l.partes["xl/worksheets/sheet1.xml"], "FFFFFFFF") {
		t.Error("una celda no se resalta a trozos: el blanco no se vería")
	}
	if c := h.celda("A4"); len(c.Trozos) != 2 {
		t.Errorf("un espacio no es otra letra: %+v", c)
	}
	lleva(t, l.partes["xl/worksheets/sheet1.xml"], `vertAlign val="superscript"`)
	lleva(t, l.estilo(t, h.celda("A4")), `wrapText="1"`)
	if s := l.estilo(t, h.celda("A1")); strings.Contains(s, "wrapText") {
		t.Errorf("de un renglón: %s", s)
	}
	if len(h.Enlaces) != 1 || h.Enlaces[0].Ref != "B3" {
		t.Errorf("%+v", h.Enlaces)
	}
	lleva(t, l.partes["xl/worksheets/_rels/sheet1.xml.rels"], `Target="https://sytue.eu/a?b=1&amp;c=2" TargetMode="External"`)
}

func TestUnTextoMasLargoDeLoQueCabe(t *testing.T) {
	d := tablaDe(50, 60, []float64{100, 100}, 0, strings.Repeat("ab ", 20000)+"|b")
	if n := len(libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{}).hojas[0].celda("A1").Texto); n > maxTextoDeCelda || n < maxTextoDeCelda-1 {
		t.Errorf("%d", n)
	}
	largo := &d.Filas[0].Celdas[0].Piezas[0]
	largo.Tramos = append(largo.Tramos, Tramo{Texto: "más", Letra: Letra{Tam: 10, Negrita: true}})
	if c := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{}).hojas[0].celda("A1"); len(c.Trozos) != 0 {
		t.Error("pasa del tope con otra letra")
	}
	d.Filas[0].Alto, d.Anchos = 900, []float64{4000, 100}
	h := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{}).hojas[0]
	if h.Alturas[0].Alto != 409 || h.Columnas[0].Ancho != 255 {
		t.Errorf("%+v %+v", h.Alturas, h.Columnas)
	}
}

func TestCeldasCombinadas(t *testing.T) {
	d := tablaDe(50, 60, []float64{50, 50, 50}, 0, "a|·|c", "·|·|f", "g|h|i")
	raya := Borde{Grosor: 0.5}
	c := &d.Filas[0].Celdas[0]
	c.Filas, c.Columnas, c.Bordes = 2, 2, [4]Borde{raya, raya, raya, raya}
	l := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{})
	h := l.hojas[0]
	igual(t, "combinadas", h.unidas(), "A1:B2")
	igual(t, "celdas", h.todo(), `A1="a" C1="c" C2="f" A3="g" B3="h" C3="i"`)
	// Los de fuera van en las celdas de fuera, y dentro no hay ninguno.
	for ref, quiere := range map[string]string{
		"A1": `<left style="thin"><color rgb="FF000000"/></left><right/><top style="thin"><color rgb="FF000000"/></top><bottom/>`,
		"B2": `<left/><right style="thin"><color rgb="FF000000"/></right><top/><bottom style="thin"><color rgb="FF000000"/></bottom>`,
	} {
		lleva(t, l.estilo(t, h.celda(ref)), quiere)
	}
}

// Dos celdas en el mismo sitio, o dos combinadas que se pisan, son un fichero dañado para Excel.
func TestUnaTablaMalLeidaNoDaUnFicheroDanado(t *testing.T) {
	d := tablaDe(50, 60, []float64{50, 50, 50}, 0, "a|b|c", "d|e|f")
	d.Filas[0].Celdas[0].Columnas, d.Filas[0].Celdas[0].Filas = 9, 7
	d.Filas[0].Celdas[1].Filas = 0
	d.Filas[1].Celdas[2].Columna = 0
	for _, modo := range []string{"tabla", "pagina", "una"} {
		h := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{Hojas: modo}).hojas[0]
		vistas := map[string]bool{}
		for _, c := range h.Celdas {
			if vistas[c.Ref] {
				t.Errorf("%s: %s dos veces", modo, c.Ref)
			}
			vistas[c.Ref] = true
		}
		for _, s := range []string{`"a"`, `"b"`, `"c"`, `"d"`, `"e"`, `"f"`} {
			lleva(t, h.todo(), s)
		}
	}
	h := &hojaDeCalculo{celdas: map[sitio]*celdaDeCalculo{}}
	h.poner(celdaDeCalculo{sitio: sitio{1, 1}, tramos: []Tramo{{Texto: "x"}}})
	h.poner(celdaDeCalculo{sitio: sitio{0, 0}, filas: 3, columnas: 3, tramos: []Tramo{{Texto: "y"}}})
	if x := h.celdas[sitio{0, 0}]; x.filas != 1 || x.columnas != 3 {
		t.Errorf("%d×%d", x.filas, x.columnas)
	}
	h.poner(celdaDeCalculo{sitio: sitio{1, 0}, columnas: 2, tramos: []Tramo{{Texto: "z"}}})
	if x := h.celdas[sitio{1, 0}]; x.columnas != 1 {
		t.Errorf("tapa la de al lado: %d", x.columnas)
	}
}

func TestUnNumeroQueNoCabeEnsanchaSuColumna(t *testing.T) {
	d := tablaDe(50, 60, []float64{10, 10}, 0, "1.234.567,89|abcdefghijkl")
	h := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{}).hojas[0]
	if h.Columnas[0].Ancho < 12 || h.Columnas[1].Ancho > 2 {
		t.Errorf("%+v", h.Columnas)
	}
	d = tablaDe(50, 60, []float64{10, 200}, 0, "1.234.567,89|·")
	d.Filas[0].Celdas[0].Columnas = 2
	if h := libroDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{}).hojas[0]; h.Columnas[0].Ancho > 2 {
		t.Errorf("el de una combinada ya cabía: %+v", h.Columnas)
	}
}

// Los elementos de una hoja, en el orden de CT_Worksheet (ECMA-376, sml.xsd): en otro, Excel dice que
// el fichero está dañado.
func TestElOrdenDeLosElementosDeLaHoja(t *testing.T) {
	d := documentoConTablas()
	tabla := &d.Hojas[0].Piezas[1]
	tabla.Filas[1].Celdas[0].Filas = 2
	tabla.Filas[2].Celdas = tabla.Filas[2].Celdas[1:]
	tabla.Filas[1].Celdas[1].Piezas[0].Tramos[0].URL = "https://sytue.eu"
	tabla.Filas[1].Celdas[2].Piezas = append(tabla.Filas[1].Celdas[2].Piezas, figura(Caja{210, 72, 230, 80}))
	h := libroDe(t, d, Opciones{}).hojas[0]
	orden := []string{
		"sheetPr", "dimension", "sheetViews", "sheetFormatPr", "cols", "sheetData", "mergeCells", "hyperlinks",
		"pageMargins", "pageSetup", "ignoredErrors", "drawing",
	}
	antes := -1
	for _, e := range orden {
		i := strings.Index(h.crudo, "<"+e)
		if i <= antes {
			t.Errorf("%s no va en su sitio (%d, y el anterior en %d)", e, i, antes)
		}
		antes = i
	}
}

func figura(c Caja) Pieza {
	return Pieza{Clase: Figura, Caja: c, Alt: `Logo «A&B»`, Imagen: &Imagen{Datos: []byte("\x89PNG"), Tipo: "png", Ancho: 10, Alto: 10}}
}

func TestLasImagenes(t *testing.T) {
	d := Documento{Hojas: []Hoja{pagina(1, figura(Caja{60, 40, 160, 90}), texto("Hola", Caja{50, 100, 80, 112}), figura(Caja{60, 200, 160, 250}))}}
	for _, modo := range []string{"tabla", "pagina", "una"} {
		l := libroDe(t, d, Opciones{Hojas: modo})
		lleva(t, l.partes["xl/drawings/drawing1.xml"], `cx="1270000" cy="635000"`, `descr="Logo «A&amp;B»"`)
		if l.partes["xl/media/imagen1.png"] != "\x89PNG" || l.partes["xl/media/imagen2.png"] != "" {
			t.Errorf("%s: la imagen", modo)
		}
		lleva(t, l.partes["xl/drawings/_rels/drawing1.xml.rels"], `Target="../media/imagen1.png"`)
		lleva(t, l.partes["[Content_Types].xml"], `Extension="png"`, `/xl/drawings/drawing1.xml`)
		if l := libroDe(t, d, Opciones{Hojas: modo, SinImagenes: true}); l.partes["xl/drawings/drawing1.xml"] != "" {
			t.Errorf("%s: sin imágenes", modo)
		}
	}
	pequena := libroDe(t, Documento{Hojas: []Hoja{pagina(1, figura(Caja{0, 0, 2, 2}))}}, Opciones{Hojas: "pagina"})
	lleva(t, pequena.partes["xl/drawings/drawing1.xml"], `cx="25400" cy="25400"`)
	// La que lleva texto encima lo taparía.
	d.Hojas[0].Piezas[1].Caja = Caja{70, 50, 100, 62}
	d.Hojas[0].Piezas = d.Hojas[0].Piezas[:2]
	if l := libroDe(t, d, Opciones{Hojas: "pagina"}); l.partes["xl/drawings/drawing1.xml"] != "" || l.hojas[0].todo() != `A1="Hola"` {
		t.Error("la imagen tapa el texto")
	}
}

// --- Una página entera ---

func factura() Hoja {
	bloque := texto("Condiciones de pago a treinta días desde la fecha de la factura, por transferencia.", Caja{50, 330, 290, 354})
	bloque.Renglones = 2
	direccion := texto("Talleres Ruiz\nCalle Mayor, 3\n28013 Madrid", Caja{50, 100, 150, 136})
	direccion.Renglones = 3
	total := texto("121,00 €", Caja{490, 290, 548, 302})
	total.Tramos[0].Letra.Color, total.Relleno = "ffffff", "000080"
	rotulo := texto("Total", Caja{410, 290, 440, 302})
	rotulo.Relleno = "000080"
	return pagina(1,
		texto("FACTURA", Caja{50, 40, 120, 52}),
		direccion,
		texto("Número:", Caja{360, 100, 400, 112}), texto("2026/0001", Caja{455, 100, 520, 112}),
		texto("Fecha:", Caja{360, 113, 400, 125}), texto("25/12/2026", Caja{455, 113, 520, 125}),
		tablaDe(50, 200, []float64{250, 50, 100, 100}, 1, "Concepto|Uds.|Precio|Importe", "Revisión|2|50,00|100,00"),
		rotulo, total,
		bloque,
	)
}

func TestUnaFacturaEnUnaHoja(t *testing.T) {
	l := libroDe(t, Documento{Idioma: "es", Hojas: []Hoja{factura()}}, Opciones{Hojas: "pagina"})
	h := l.hojas[0]
	igual(t, "nombre", h.nombre, "Página 1")
	igual(t, "celdas", h.todo(), `A1="FACTURA" `+
		`A3="Talleres Ruiz" C3="Número:" D3="2026/0001" `+
		`A4="Calle Mayor, 3" C4="Fecha:" D4=46381 `+
		`A5="28013 Madrid" `+
		`A7="Concepto" B7="Uds." C7="Precio" D7="Importe" A8="Revisión" B8=2 C8=50 D8=100 `+
		`C10="Total" D10=121 `+
		`A12="Condiciones de pago a treinta días desde la fecha de la factura, por transferencia."`)
	igual(t, "la tabla no se parte", h.unidas(), "")
	lleva(t, l.estilo(t, h.celda("D10")), `0.00" €" `, `<fgColor rgb="FF000080"/>`, `<color rgb="FFFFFFFF"/>`, `horizontal="right"`)
	lleva(t, l.estilo(t, h.celda("C10")), `<fgColor rgb="FF000080"/>`)
	lleva(t, l.estilo(t, h.celda("A12")), `wrapText="1"`)
	if len(h.Columnas) != 4 || h.Columnas[0].Ancho != 47.62 {
		t.Errorf("%+v", h.Columnas)
	}
	// Lo que separa es una fila en blanco, y no la mitad de la página.
	if a := h.Alturas; a[1].Alto != 30 || a[3].Alto != 13 || a[7].Alto != 12 || a[11].Alto != 24 {
		t.Errorf("%+v", a)
	}
	if h := libroDe(t, Documento{Hojas: []Hoja{factura()}}, Opciones{Hojas: "pagina", SoloTablas: true}).hojas[0]; strings.Contains(h.todo(), "FACTURA") || h.celda("A1").Texto != "Concepto" {
		t.Errorf("solo las tablas: %s", h.todo())
	}
}

func TestUnaPaginaSinTablasVaPorColumnas(t *testing.T) {
	derecha := texto("Un párrafo de tres renglones a la derecha, al lado de otros dos.", Caja{300, 100, 500, 136})
	derecha.Renglones = 3
	h := libroDe(t, Documento{Hojas: []Hoja{pagina(1,
		texto("Nombre", Caja{50, 40, 90, 52}), texto("Ana", Caja{150, 41, 180, 53}),
		texto("Apellidos", Caja{50, 60, 100, 72}), texto("Ruiz", Caja{153, 60, 180, 72}),
		texto("uno", Caja{50, 100, 90, 112}), derecha,
		texto("dos", Caja{50, 115, 90, 127}),
	)}}, Opciones{Hojas: "pagina"}).hojas[0]
	igual(t, "celdas", h.todo(), `A1="Nombre" B1="Ana" A2="Apellidos" B2="Ruiz" A4="uno" C4="Un párrafo de tres renglones a la derecha, al lado de otros dos." A5="dos"`)
	igual(t, "el de tres renglones", h.unidas(), "C4:C6")
}

// Con las columnas de una tabla: 50–100, 100–300 y 300–400.
func TestDondeCaeUnTexto(t *testing.T) {
	listado := texto("if x {\n    y\n}", Caja{50, 200, 90, 236})
	listado.Renglones = 3
	otro := texto("uno\ndos", Caja{50, 240, 90, 276})
	otro.Renglones = 3
	elemento := texto("tres\ncuatro", Caja{50, 280, 90, 304})
	elemento.Clase, elemento.Signo, elemento.Renglones = Elemento, "•", 2
	ancho := texto("de dos renglones y dos columnas", Caja{100, 310, 390, 334})
	ancho.Renglones, ancho.Relleno = 2, "ddeeff"
	marca := texto("BORRADOR", Caja{60, 40, 390, 400})
	marca.Giro = -45
	h := pagina(1,
		texto("de lado a lado", Caja{100, 40, 298, 52}), texto("3", Caja{294, 60, 299, 72}), texto("a la derecha", Caja{200, 80, 299, 92}), marca,
		tablaDe(50, 100, []float64{50, 200, 100}, 0, "a|b|c"), listado, otro, elemento, ancho,
	)
	l := libroDe(t, Documento{Hojas: []Hoja{h}}, Opciones{Hojas: "pagina"})
	x := l.hojas[0]
	igual(t, "celdas", x.todo(), `B1="de lado a lado" B2="3" B3="a la derecha" A4="a" B4="b" C4="c" A6="if x {" A7="    y" A8="}" A9="uno\ndos" A10="• tres" A11="cuatro" B12="de dos renglones y dos columnas"`)
	igual(t, "combinadas", x.unidas(), "B12:C12")
	if s := l.estilo(t, x.celda("B1")); strings.Contains(s, "horizontal") {
		t.Errorf("el que llena su columna empieza en ella: %s", s)
	}
	lleva(t, l.estilo(t, x.celda("B3")), `horizontal="right"`)
	lleva(t, l.estilo(t, x.celda("B12")), `<fgColor rgb="FFDDEEFF"/>`)
}

// Dos cosas en la misma columna y a la misma altura: la segunda, en la siguiente.
func TestDosTextosQueCaenEnLaMismaColumna(t *testing.T) {
	h := libroDe(t, Documento{Hojas: []Hoja{pagina(1,
		texto("Pedido", Caja{50, 40, 90, 52}), texto("4567-A", Caja{120, 40, 160, 52}),
		tablaDe(50, 60, []float64{250, 100}, 0, "a|b"),
	)}}, Opciones{Hojas: "pagina"}).hojas[0]
	igual(t, "celdas", h.todo(), `A1="Pedido" B1="4567-A" A2="a" B2="b"`)
}

func TestLoQueVaSoloALaDerechaTieneSuColumna(t *testing.T) {
	lado := texto("De lado", Caja{20, 300, 32, 400})
	lado.Giro = -90
	for _, modo := range []string{"pagina", "una"} {
		h := libroDe(t, Documento{Hojas: []Hoja{pagina(1, texto("3 de mayo", Caja{400, 40, 460, 52}), texto("Estimada Ana:", Caja{50, 100, 130, 112}), lado)}}, Opciones{Hojas: modo}).hojas[0]
		igual(t, modo, h.todo(), `B1="3 de mayo" A3="Estimada Ana:" A5="De lado"`)
	}
}

func TestDosTablasConOtrasColumnas(t *testing.T) {
	h := libroDe(t, Documento{Hojas: []Hoja{pagina(1,
		tablaDe(50, 60, []float64{100, 100}, 0, "a|b"),
		tablaDe(51, 100, []float64{50, 149}, 0, "c|d"),
	)}}, Opciones{Hojas: "pagina"}).hojas[0]
	igual(t, "celdas", h.todo(), `A1="a" C1="b" A3="c" B3="d"`)
	igual(t, "combinadas", h.unidas(), "A1:B1 B3:C3")
}

func TestTodoEnUnaHoja(t *testing.T) {
	papel := func(s string, p Papel, y float64) Pieza {
		x := texto(s, Caja{50, y, 100, y + 12})
		x.Papel = p
		return x
	}
	anchos := []float64{100, 60}
	uno, dos := texto("Esto sigue en", Caja{50, 40, 210, 64}), texto("la otra.", Caja{50, 40, 210, 64})
	uno.Renglones, dos.Renglones = 2, 2
	d := Documento{Idioma: "es", Hojas: []Hoja{
		pagina(1, papel("Cabecera 1", Cabecera, 20), uno, papel("Pie 1", Pie, 780)),
		pagina(2, papel("Cabecera 2", Cabecera, 20), dos, tablaDe(50, 700, anchos, 1, "Mes|Importe", "Enero|1,5"), papel("Pie 2", Pie, 780)),
		pagina(3, papel("Cabecera 3", Cabecera, 20), tablaDe(50, 60, anchos, 1, "Mes|Importe", "Febrero|2,5"),
			texto("Total", Caja{50, 100, 90, 112}), texto("4,00 €", Caja{160, 100, 205, 112}), papel("Pie 3", Pie, 780)),
	}}
	igual(t, "en una", libroDe(t, d, Opciones{Hojas: "una"}).hojas[0].todo(),
		`A1="Cabecera 1" A2="Esto sigue en" A4="la otra." A6="Mes" B6="Importe" A7="Enero" B7=1.5 A8="Febrero" B8=2.5 A10="Total" B10=4 A12="Pie 3"`)
	l := libroDe(t, d, Opciones{})
	igual(t, "la tabla", l.hojas[0].todo(), `A1="Mes" B1="Importe" A2="Enero" B2=1.5 A3="Febrero" B3=2.5`)
	igual(t, "la de textos", l.hojas[1].todo(), `A1="Cabecera 1" A2="Esto sigue en la otra." A3="Total" B3=4 A4="Pie 3"`)
	if c := l.hojas[1].Columnas; len(c) != 2 || c[0].Ancho != 95.24 || c[1].Ancho != 19.05 {
		t.Errorf("%+v", c)
	}
	igual(t, "por páginas", libroDe(t, d, Opciones{Hojas: "pagina"}).nombres(), "Página 1|Página 2|Página 3")
	igual(t, "la segunda", libroDe(t, d, Opciones{Hojas: "pagina"}).hojas[1].todo(), `A1="Cabecera 2" A2="la otra." A4="Mes" B4="Importe" A5="Enero" B5=1.5 A7="Pie 2"`)
}

// En una hoja de derecha a izquierda, la primera columna es la de la derecha.
func TestDeDerechaAIzquierda(t *testing.T) {
	tabla := tablaDe(50, 60, []float64{100, 60, 80}, 0, "tres|dos|uno", "·|·|x")
	tabla.Filas[1].Celdas[0].Columna, tabla.Filas[1].Celdas[0].Columnas = 1, 2
	h := pagina(1, texto("suelto", Caja{240, 40, 290, 52}), tabla)
	h.RTL = true
	d := Documento{Hojas: []Hoja{h}}
	for modo, quiere := range map[string]string{
		"tabla":  `A1="uno" B1="dos" C1="tres" A2="x"`,
		"pagina": `A1="suelto" A2="uno" B2="dos" C2="tres" A3="x"`,
	} {
		l := libroDe(t, d, Opciones{Hojas: modo})
		igual(t, modo, l.hojas[0].todo(), quiere)
		if l.hojas[0].Vista.RTL != "1" {
			t.Errorf("%s: no se lee de derecha a izquierda", modo)
		}
		if l.hojas[0].Columnas[2].Ancho != 19.05 {
			t.Errorf("%s: %+v", modo, l.hojas[0].Columnas)
		}
		lleva(t, l.estilo(t, l.hojas[0].celda("A1")), `readingOrder="2"`)
	}
	if h.Piezas[1].Filas[0].Celdas[0].Columna != 0 || h.Piezas[1].Anchos[0] != 100 {
		t.Error("ha cambiado el documento")
	}
	// Una que ya viene contada desde la derecha se queda como está.
	for f := range tabla.Filas {
		cs := tabla.Filas[f].Celdas
		for i := range cs {
			cs[i].Columna = 3 - cs[i].Columna - cs[i].Columnas
		}
		slices.Reverse(cs)
	}
	tabla.Anchos = []float64{80, 60, 100}
	d.Hojas[0].Piezas[1] = tabla
	igual(t, "ya en orden", libroDe(t, d, Opciones{SoloTablas: true}).hojas[0].todo(), `A1="uno" B1="dos" C1="tres" A2="x"`)
}
