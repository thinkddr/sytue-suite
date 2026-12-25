// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"maps"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// hojaVariada lleva lo que se pinta aparte y se junta luego: transparencia, un degradado, una
// imagen ampliada, un trazo y letras.
func hojaVariada(t *testing.T) *PDFDoc {
	t.Helper()
	return hojaDeTexto(t, "1 0.9 0.8 rg 0 0 612 792 re f "+
		"q 100 80 300 260 re W n /D sh Q "+
		"q /T gs 0 0 1 rg 150 200 220 300 re f 1 0 0 RG 9 w 120 180 m 420 560 l S Q "+
		"q 180 0 0 150 210 330 cm /I Do Q "+refluParrafo(700),
		"/XObject << /I 9 0 R >> /ExtGState << /T << /ca 0.5 /CA 0.4 /BM /Multiply >> >> "+
			"/Shading << /D << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [100 80 400 340] /Extend [true true] "+
			"/Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 1 0] /N 1 >> >> >>", "",
		flujoPDF("/Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /ASCIIHexDecode >>",
			[]byte("FF0000 00FF00 0000FF FFFF00>")))
}

// Pintar un trozo es pintar la página entera y quedarse con él, pero sin pagar el resto. En un
// borde suavizado puede cambiar el redondeo.
func TestUnTrozoEsLoMismoQueLaPagina(t *testing.T) {
	d := hojaVariada(t)
	for _, sinTexto := range []bool{false, true} {
		entera, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1.5, SinTexto: sinTexto})
		if err != nil {
			t.Fatal(err)
		}
		if entera.Bounds().Min != (image.Point{}) || entera.Bounds().Dx() < 300 {
			t.Fatalf("la página mide %v", entera.Bounds())
		}
		todo := entera.Bounds()
		for _, trozo := range []image.Rectangle{
			image.Rect(100, 90, 420, 500), image.Rect(todo.Dx()/2, todo.Dy()/3, todo.Dx(), todo.Dy()), image.Rect(10, 40, 11, 41),
			image.Rect(200, 300, todo.Dx()+50, todo.Dy()+50),
		} {
			hay, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1.5, SinTexto: sinTexto, trozo: trozo})
			if err != nil {
				t.Fatal(err)
			}
			if quiero := trozo.Intersect(todo); hay.Bounds() != quiero {
				t.Errorf("el trozo %v mide %v", trozo, hay.Bounds())
				continue
			}
			distintos := 0
			for y := hay.Rect.Min.Y; y < hay.Rect.Max.Y; y++ {
				for x := hay.Rect.Min.X; x < hay.Rect.Max.X; x++ {
					a, b := hay.RGBAAt(x, y), entera.RGBAAt(x, y)
					if dif := func(p, q uint8) int { return max(int(p)-int(q), int(q)-int(p)) }; max(dif(a.R, b.R), dif(a.G, b.G), dif(a.B, b.B), dif(a.A, b.A)) > 1 {
						distintos++
					}
				}
			}
			if distintos > 0 {
				t.Errorf("sin texto %v, trozo %v: %d píxeles distintos", sinTexto, trozo, distintos)
			}
		}
		// Un trozo que no toca la página es no pedir ninguno.
		if hay, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1.5, SinTexto: sinTexto, trozo: image.Rect(9000, 0, 9100, 50)}); err != nil || hay.Bounds() != todo {
			t.Errorf("fuera de la página: %v %v", hay.Bounds(), err)
		}
	}
}

// Las fuentes preparadas sirven para la página siguiente, y pintar sin texto ni las prepara ni deja
// en su sitio la de reserva.
func TestLasFuentesSePreparanUnaVez(t *testing.T) {
	d := hojaVariada(t)
	fuentes := map[string]*fuentePDF{}
	pinta := func(sinTexto bool) *image.RGBA {
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1, SinTexto: sinTexto, fuentes: fuentes})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	pinta(true)
	if len(fuentes) != 0 {
		t.Errorf("sin texto se prepararon %d fuentes", len(fuentes))
	}
	una := pinta(false)
	if len(fuentes) == 0 {
		t.Fatal("las fuentes no se guardan")
	}
	antes := maps.Clone(fuentes)
	otra := pinta(false)
	for k, f := range fuentes {
		if antes[k] != f {
			t.Errorf("la fuente %s se ha vuelto a preparar", k)
		}
	}
	sola, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(una.Pix, sola.Pix) || !bytes.Equal(otra.Pix, sola.Pix) {
		t.Error("con las fuentes compartidas no se pinta lo mismo")
	}
}

// Los primeros trozos de una página se pintan sueltos; si se piden más, sale todo de una pintada.
func TestTrozosSueltos(t *testing.T) {
	d := hojaVariada(t)
	l, err := d.leerPagina(0, nil)
	if err != nil {
		t.Fatal(err)
	}
	o := &lectorDeOficina{refluidor: refluidor{d: d, l: l}, fuentes: map[string]*fuentePDF{}}
	r := image.Rect(20, 30, 120, 90)
	for i := range trozosSueltos {
		if hay := o.trozoPintado(true, r); hay == nil || hay.Bounds() != r || o.vistas[1].entera != nil {
			t.Fatalf("el trozo %d no se ha pintado suelto", i)
		}
	}
	if o.vistas[0].trozos != 0 {
		t.Error("los de sin texto se cuentan con los otros")
	}
	entera := o.trozoPintado(true, r)
	if entera == nil || entera.Bounds() == r {
		t.Fatal("ya tocaba pintarla entera")
	}
	if o.trozoPintado(true, r) != entera || o.paginaPintada(true) != entera {
		t.Error("la página se ha vuelto a pintar")
	}
	if len(o.fuentes) == 0 {
		t.Error("las fuentes no se guardan para la página siguiente")
	}
}

// Cómo se llama una letra en Word se mira una vez por fuente.
func TestLaFamiliaSeMiraUnaVez(t *testing.T) {
	f := &fuentePDF{}
	o := &lectorDeOficina{refluidor: refluidor{d: hojaVariada(t)}, familias: map[*fuentePDF]string{f: "La de antes"}}
	if hay := o.familia(f); hay != "La de antes" {
		t.Errorf("la familia es %q", hay)
	}
	otra := fuenteDeReserva()
	if hay, quiero := o.familia(otra), familiaDeOficina(o.d, otra); hay != quiero || o.familias[otra] != quiero {
		t.Errorf("la de otra es %q y tenía que ser %q", hay, quiero)
	}
}

// Un documento largo se lee dos veces para no tenerlo entero, y sale lo mismo: lo que se repite en
// cada página, los títulos de varios renglones y su nivel, y las listas.
func TestEnDosVueltasSeLeeLoMismo(t *testing.T) {
	una := func(n int, resto string) string {
		return lineas("F1", 9, 50, 770, 12, "Informe de la casa") + lineas("F1", 9, 290, 30, 12, strconv.Itoa(n)) +
			"q 0 0.5 0 rg 20 100 m 20 700 l 30 700 l 40 100 l f Q\n" + resto
	}
	d := comentado(t, variasHojas(t,
		una(1, lineas("F1", 24, 50, 720, 28, "El titulo del informe", "que ocupa dos renglones")+refluParrafo(620)),
		una(2, lineas("F1", 16, 50, 720, 20, "Un apartado")+refluParrafo(620)+lineas("F1", 10, 50, 500, 12, "- Lo primero", "- Lo segundo")),
		una(3, lineas("F1", 16, 50, 720, 20, "Un titulo")+lineas("F1", 16, 300, 660, 20, "y otro lejos")+refluParrafo(600)+lineas("F1", 10, 50, 400, 12, "Un renglon corto", "y otro")),
		una(4, lineas("F1", 16, 50, 720, 20, "Otro apartado")+refluParrafo(620)+lineas("F1", 14, 50, 400, 17, "Cinco", "renglones", "cortos", "no son", "un titulo")+"q 0.5 0 0 rg 400 200 m 420 300 l 500 300 l 550 200 l f Q\n"),
	), Anotacion{Tipo: AnotNota, Rect: [4]float64{40, 60, 60, 80}, Texto: "ojo", Color: azulDeComentario})
	todo := func(x *paginasLeidas) string {
		var b strings.Builder
		var pinta func(sangra string, zs []*piezaDePagina)
		pinta = func(sangra string, zs []*piezaDePagina) {
			for _, z := range zs {
				fmt.Fprintf(&b, "%s%s %v %v %d %d %d %q\n", sangra, z.tipo, z.alPie, z.caja, len(z.ops), len(z.renglones), len(z.annots), z.texto)
				pinta(sangra+"  ", z.hijos)
			}
		}
		for i := range d.NumPaginas() {
			fmt.Fprintf(&b, "página %d\n", i+1)
			pinta("  ", x.pagina(i).piezas)
		}
		return fmt.Sprintln(b.String(), x.corriente)
	}
	entero, enDos := d.paginasLeidas(d.todas(), 4), d.paginasLeidas(d.todas(), 3)
	if len(entero.enteras) != 4 || len(enDos.enteras) != 0 {
		t.Fatalf("se guardan %d y %d", len(entero.enteras), len(enDos.enteras))
	}
	quiero, hay := todo(entero), todo(enDos)
	for _, s := range []string{"H1 false", `"El titulo del informe que ocupa dos renglones"`, "H2 false", "Artifact true", "Artifact false", "  LI ", "Annot", "Figure false"} {
		if !strings.Contains(quiero, s) {
			t.Errorf("la prueba no lleva %q:\n%s", s, quiero)
		}
	}
	if hay != quiero {
		t.Errorf("en dos vueltas\n%s\ny de una\n%s", hay, quiero)
	}
	if entero.pagina(9) != nil || enDos.pagina(9) != nil {
		t.Error("hay una página que no está")
	}
}

// De una página ya leída queda lo que hace falta: las letras, en los renglones; de cada operador, dónde
// está, con qué escribe y lo que dice su marca.
func TestLoQueQuedaDeUnaPagina(t *testing.T) {
	marcada := "/" + marcaDeRenglon + " << /Bloque 3 /Renglon 1 >> BDC " + lineas("F1", 12, 50, 700, 14, "marcado") + "EMC\n"
	for _, c := range []struct {
		contenido, texto string
		bloque           int64
	}{{lineas("F1", 12, 50, 700, 14, "corriente"), "corriente", 0}, {marcada, "marcado", 3}} {
		l, err := hojaDeTexto(t, c.contenido, "", "").leerPagina(0, nil)
		if err != nil || len(l.piezas) != 1 {
			t.Fatal(l, err)
		}
		r := l.piezas[0].renglones[0]
		if hay := textoDeLetras(r.letras); hay != c.texto {
			t.Errorf("el renglón dice %q", hay)
		}
		x := r.ops[0]
		if len(x.letras) != 1 || cap(x.letras) > 2 || x.letras[0].texto != c.texto[:1] {
			t.Errorf("%s: del operador quedan %d letras", c.texto, len(x.letras))
		}
		if x.nivel.d == nil || (len(x.nivel.ops) == 0) != (c.bloque == 0) {
			t.Errorf("%s: quedan %d operadores", c.texto, len(x.nivel.ops))
		}
		if _, props := x.apuntado(); enteroApuntado(props["Bloque"]) != c.bloque {
			t.Errorf("%s: la marca dice %v", c.texto, props)
		}
	}
}

// La fuente de varias páginas es una, y la hoja que se pide dos veces sale dos veces.
func TestLasPaginasCompartenLasFuentes(t *testing.T) {
	d := variasHojas(t, lineas("F1", 10, 50, 700, 12, "una"), lineas("F1", 10, 50, 700, 12, "otra"))
	for deUnaVez := 1; deUnaVez <= 2; deUnaVez++ {
		x := d.paginasLeidas(d.todas(), deUnaVez)
		letra := func(i int) *fuentePDF { return x.pagina(i).piezas[0].renglones[0].letras[0].estilo.fuente }
		if letra(0) != letra(1) {
			t.Errorf("leyendo %d de una vez, la segunda página ha vuelto a preparar la fuente", deUnaVez)
		}
	}
	doc, err := d.ParaOficina([]int{1, 0, 1}, pdfoficina.Opciones{Formato: pdfoficina.DOCX})
	if err != nil || len(doc.Hojas) != 3 || !reflect.DeepEqual(doc.Hojas[0], doc.Hojas[2]) {
		t.Errorf("salen %d hojas, %v", len(doc.Hojas), err)
	}
}

// A mucho aumento no caben a la vez las capas de unos grupos metidos en otros: la página se pinta
// por mitades, y sale lo mismo que a su tamaño.
func TestLasCapasQueNoCabenDeUnaVez(t *testing.T) {
	const recursos = "/XObject << /G %d 0 R >> /ExtGState << /T << /ca 0.5 >> >>"
	const grupo = "/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Group << /S /Transparency /I true >> /Resources << " + recursos + " >>"
	dentro := []byte("/T gs /G Do")
	d := hojaDeTexto(t, "/T gs /G Do", fmt.Sprintf(recursos, 9), "",
		flujoPDF(fmt.Sprintf(grupo, 10), dentro), flujoPDF(fmt.Sprintf(grupo, 11), dentro), flujoPDF(fmt.Sprintf(grupo, 12), dentro),
		flujoPDF(fmt.Sprintf(grupo, 12), []byte("1 0 0 rg 100 100 300 500 re f 0 0 1 rg 200 200 300 500 re f")))
	saca := func(escala float64) *image.RGBA {
		im, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: escala})
		if err != nil {
			t.Fatal(err)
		}
		return im
	}
	chica, grande := saca(1), saca(5)
	if b := grande.Bounds(); b.Dx() != 3000 || b.Dy() != 4000 {
		t.Fatalf("mide %v", b)
	}
	for _, p := range [][2]int{{150, 650}, {300, 399}, {300, 401}, {450, 200}, {50, 50}} {
		if a, b := chica.RGBAAt(p[0], p[1]), grande.RGBAAt(5*p[0]+2, 5*p[1]+2); a != b {
			t.Errorf("en %v: %v, y ampliada %v", p, a, b)
		}
	}
	for y := range 4000 { // sin hueco entre una mitad y otra
		if grande.RGBAAt(10, y) != (color.RGBA{255, 255, 255, 255}) {
			t.Fatalf("la fila %d no está pintada", y)
		}
	}
}
