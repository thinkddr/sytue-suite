// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
)

// Los textos de la primera página de conTextos, en orden de pintado.
const (
	elSuelto = iota
	elDeDos
	laLista
	elGirado
	elTitulo
	elJustificado
)

const parrafo = "Este contrato obliga a las dos partes a cumplir lo que en él se dice, con buena fe y en " +
	"el plazo que se acuerde, que no será de más de un año desde el día en que lo firme la última de " +
	"ellas.\nLo que no esté previsto se resolverá de común acuerdo."

// conTextos son dos hojas de 600×800, la segunda girada un cuarto.
func conTextos(t *testing.T) []byte {
	t.Helper()
	flujo := func(s string) string { return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(s), s) }
	fuente := func(nombre string) string {
		return `<< /Type /Font /Subtype /Type1 /BaseFont /` + nombre + ` /Encoding /WinAnsiEncoding >>`
	}
	const recursos = ` /Resources << /Font << /F1 5 0 R /F2 6 0 R /F3 7 0 R >> >> >>`
	raw := pdftest.Minimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 8 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R` + recursos,
		flujo(strings.Join([]string{
			`BT /F1 14 Tf 0 0.2 0.6 rg 60 700 Td (Madrid, 3 de mayo) Tj ET`,
			`BT /F1 12 Tf 0 g 60 660 Td (Total: ) Tj /F2 12 Tf (muy importante) Tj ET`,
			`BT /F3 12 Tf 60 420 Td (1.) Tj 18 0 Td (Primero) Tj -18 -16 Td (2.) Tj 18 0 Td (Segundo) Tj ET`,
			`BT /F1 16 Tf 0 1 -1 0 520 300 Tm (Texto girado) Tj ET`,
		}, "\n")),
		fuente("Helvetica"), fuente("Helvetica-Bold"), fuente("Times-Roman"),
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Rotate 90 /Contents 9 0 R` + recursos,
		flujo(`BT /F1 20 Tf 0 1 -1 0 100 100 Tm (En la hoja girada) Tj ET`),
	})
	for _, x := range []motor.TextoNuevo{
		{Texto: "Contrato de obra", Rect: [4]float64{100, 740, 500, 770}, Tamano: 22, Negrita: true, Alinear: "centro"},
		{Texto: parrafo, Rect: [4]float64{60, 500, 340, 600}, Tamano: 12, Fuente: "remate", Alinear: "justificado"},
	} {
		doc, err := motor.LeerPDF(raw)
		if err != nil {
			t.Fatal(err)
		}
		if raw, err = motor.PonerTextoPDF(doc, x); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

// temaDeLaSuite: Fyne reparte los renglones con el tema de la aplicación, y no con el del campo.
func temaDeLaSuite() { fyne.CurrentApp().Settings().SetTheme(tema.Sytue{}) }

func abrirParaEscribir(t *testing.T, raw []byte) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	temaDeLaSuite()
	p, w, caja, listo := abrirConMotor(t, raw)
	elegir(p, EditarTexto)
	esperarQue(t, listo, "leer los textos", func() bool { return len(p.bloques.de[0]) > 0 })
	return p, w, caja, listo
}

func conHerramientaDeTexto(t *testing.T) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	p, w, caja, listo := abrirParaEscribir(t, conTextos(t))
	if got := losTextos(p); !slices.Equal(got, []string{
		"Madrid, 3 de mayo", "Total: muy importante", "1.\tPrimero\n2.\tSegundo", "Texto girado", "Contrato de obra", parrafo,
	}) {
		t.Fatalf("la hoja tiene %q", got)
	}
	return p, w, caja, listo
}

func losTextos(p *Pantalla) (out []string) {
	for _, b := range p.bloques.de[0] {
		out = append(out, b.Texto)
	}
	return out
}

// trasGuardarTexto espera a que se guarde esa vez y se vuelvan a leer los textos.
func trasGuardarTexto(t *testing.T, p *Pantalla, caja *cajaDeFormulario, listo <-chan struct{}, veces int32) {
	t.Helper()
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		return caja.guardados.Load() == veces && !p.Trabajando && p.bloques.alLeer == nil && p.bloques.de[0] != nil
	})
	if p.Error != "" {
		t.Fatal(p.Error)
	}
}

// elMedio es el centro de ese texto, en el SVG.
func elMedio(h *Hoja, b TextoPuesto) [2]float64 {
	c := RectEnSVG(h.pagina, b.Rect)
	return [2]float64{c.X + c.Ancho/2, c.Y + c.Alto/2}
}

func pulsarEn(h *Hoja, q [2]float64, clics int) {
	h.AlGesto(h, Gesto{Desde: q, Hasta: q, Clics: clics}, true)
}

// seleccionar deja seleccionadas esas runas, con el teclado.
func seleccionar(e *escritura, desde, cuantas int) {
	e.editor.PonerCursor(desde)
	mayus := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	e.editor.KeyDown(mayus)
	for range cuantas {
		e.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	e.editor.KeyUp(mayus)
}

// conTecla hace como que se tiene pulsada, en vez de la que se pregunte.
func conTecla(t *testing.T, cual *func() bool, si bool) {
	antes := *cual
	*cual = func() bool { return si }
	t.Cleanup(func() { *cual = antes })
}

func elegido(p *Pantalla) string {
	suyos, _ := p.bloques.ahora(p.bloques.elegidas)
	out := make([]string, len(suyos))
	for i, b := range suyos {
		out[i] = b.Texto
	}
	return strings.Join(out, "|")
}

// Un clic elige el que hay, el más pequeño si hay varios, y con Mayúsculas se suman y se quitan.
func TestElegirTextos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h, suyos := p.hojas[0], p.bloques.de[0]
	pulsarEn(h, elMedio(h, suyos[elSuelto]), 0)
	if elegido(p) != "Madrid, 3 de mayo" || w.Canvas().Focused() != fyne.Focusable(h.marco) || p.escribe != nil {
		t.Fatalf("elige %q, y el teclado queda en %T", elegido(p), w.Canvas().Focused())
	}
	girado := elMedio(h, suyos[elGirado]) // va de abajo arriba
	if p.textoEn(h.pagina, alLado(girado, 0, 40)) != elGirado || p.textoEn(h.pagina, alLado(girado, 40, 0)) >= 0 {
		t.Error("el girado no está donde se ve")
	}
	conTecla(t, &mayusculas, true)
	for _, quiero := range []string{"Madrid, 3 de mayo|Contrato de obra", "Madrid, 3 de mayo", "Madrid, 3 de mayo|Contrato de obra"} {
		pulsarEn(h, elMedio(h, suyos[elTitulo]), 0)
		if elegido(p) != quiero {
			t.Fatalf("con Mayúsculas quedan %q y no %q", elegido(p), quiero)
		}
	}
	pulsarEn(h, enHoja(p, 300, 100), 0)
	if elegido(p) == "" || p.escribe != nil {
		t.Error("con Mayúsculas, un clic en un hueco los suelta o abre otro")
	}
	if got := h.marco.AccessibilityLabel(); !strings.HasPrefix(got, "Texto: Madrid, 3 de mayo, Texto: Contrato de obra. ") {
		t.Errorf("los dos se anuncian %q", got)
	}
	// El marco de los dos tapa lo que hay en medio: con un clic se quita uno.
	q := elMedio(h, suyos[elSuelto])
	h.marco.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(h.marco.Position())})
	if elegido(p) != "Contrato de obra" {
		t.Errorf("dentro del marco de varios queda %q", elegido(p))
	}
	mayusculas = func() bool { return false }

	// Los dos, a la vez.
	p.elegirTextos(elegidos{pagina: 0, ids: []string{suyos[elSuelto].ID, suyos[elTitulo].ID}})
	if n := len(h.marco.mangos()); n != 0 {
		t.Errorf("varios tienen %d tiradores", n)
	}
	h.AlGesto(h, Gesto{Desde: q, Hasta: alLado(q, 10, 20)}, true)
	trasGuardarTexto(t, p, caja, listo, 1)
	for _, k := range []int{elSuelto, elTitulo} {
		r := suyos[k].Rect
		if got := p.bloques.de[0][k].Rect; !casiRect(got, Rect{r[0] + 10, r[1] - 20, r[2] + 10, r[3] - 20}) {
			t.Errorf("%q queda en %v, y estaba en %v", suyos[k].Texto, got, r)
		}
	}
	if elegido(p) != "Madrid, 3 de mayo|Contrato de obra" {
		t.Errorf("siguen elegidos %q", elegido(p))
	}

	// Una nota al margen dentro de un párrafo: el pequeño.
	chico := p.bloques.de[0][elJustificado]
	chico.ID, chico.Ancho, chico.Alto = "chico", 30, 10
	h = p.hojas[0]
	p.bloques.de[0] = append([]TextoPuesto{chico}, p.bloques.de[0]...)
	if k := p.textoEn(h.pagina, elMedio(h, chico)); k != 0 {
		t.Errorf("de dos en el mismo sitio coge el %d", k)
	}
}

// Las zonas se ven apenas; se resalta la del puntero, y con el tabulador se llega a todas.
func TestLasZonasDeLosTextos(t *testing.T) {
	p, w, _, _ := conHerramientaDeTexto(t)
	h, suyos := p.hojas[0], p.bloques.de[0]
	encima := func() (out []int) {
		for i, o := range h.bloques {
			if o.(*enlaceHoja).Encima() {
				out = append(out, i)
			}
		}
		return out
	}
	tapa := test.WidgetRenderer(h).(*hojaRenderer).tapa
	pasar := func(q [2]float64) {
		tapa.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom))}})
	}
	for _, k := range []int{elTitulo, elGirado, elSuelto} {
		pasar(elMedio(h, suyos[k]))
		if !slices.Equal(encima(), []int{k}) {
			t.Errorf("sobre el %d se resaltan %v", k, encima())
		}
	}
	if tapa.Cursor() != desktop.TextCursor {
		t.Error("el puntero no es el de escribir")
	}
	enLaEsquina, antes := &suyos[elSuelto], suyos[elSuelto]
	enLaEsquina.Rect, enLaEsquina.Ancho, enLaEsquina.Alto = Rect{-20, 780, 20, 820}, 40, 40
	tapa.MouseOut()
	if len(encima()) != 0 {
		t.Error("al irse sigue resaltado")
	}
	*enLaEsquina = antes
	borde := func(o fyne.CanvasObject) (tinta, relleno uint32) {
		r := test.WidgetRenderer(o.(fyne.Widget)).(*enlaceHojaRenderer).fondo
		_, _, _, tinta = r.StrokeColor.RGBA()
		_, _, _, relleno = r.FillColor.RGBA()
		return tinta, relleno
	}
	z := h.bloques[elTitulo].(*enlaceHoja)
	if tinta, relleno := borde(z); tinta == 0 || tinta > 0x6000 || relleno != 0 {
		t.Errorf("sin pasar por encima se ve con %x y %x", tinta, relleno)
	}
	w.Canvas().Focus(z)
	if tinta, relleno := borde(z); tinta < 0x8000 || relleno == 0 {
		t.Errorf("con el teclado se ve con %x y %x", tinta, relleno)
	}
	if got := z.AccessibilityLabel(); got != "Texto: Contrato de obra" {
		t.Errorf("se anuncia %q", got)
	}
	if got := p.nombreDeTexto(TextoPuesto{Texto: "a\nb " + strings.Repeat("ñ", 100)}); got != "Texto: a b "+strings.Repeat("ñ", 76)+"…" {
		t.Errorf("uno largo se anuncia %q", got)
	}
	tecla(w, fyne.KeyReturn)
	if elegido(p) != "Contrato de obra" || w.Canvas().Focused() != fyne.Focusable(h.marco) {
		t.Errorf("Intro elige %q", elegido(p))
	}
	if got := h.marco.AccessibilityLabel(); !strings.HasPrefix(got, "Texto: Contrato de obra. ") || !strings.HasSuffix(got, p.t("pdf.block.keys")) {
		t.Errorf("el elegido se anuncia %q", got)
	}
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if elegido(p) != "" || p.barra.Herramienta != EditarTexto {
		t.Error("Escape suelta la herramienta antes que el texto")
	}
	pulsarEn(h, elMedio(h, suyos[elTitulo]), 0)
	if !p.atras() || elegido(p) != "" || p.barra.Herramienta != EditarTexto {
		t.Error("el atrás del sistema suelta la herramienta antes que el texto")
	}
	pulsarEn(h, elMedio(h, suyos[elTitulo]), 0)
	if !franjaDe(w, p.t("pdf.block.hint")) || !p.hayFranja() {
		t.Error("no dice qué se puede hacer")
	}
	elegir(p, Mano)
	if elegido(p) != "" || h.marco != nil || franjaDe(w, p.t("pdf.block.hint")) || slices.Contains(test.WidgetRenderer(h).Objects(), fyne.CanvasObject(z)) {
		t.Error("con la mano se siguen viendo")
	}
}

// Sobre el papel de noche, lo que se elige se marca en claro.
func TestLosContornosSobreElPapelDeNoche(t *testing.T) {
	p, _, _, _ := conHerramientaDeTexto(t)
	h := p.hojas[0]
	pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 0)
	for m, claro := range map[papel]bool{papelBlanco: false, papelNoche: true} {
		p.ponerPapel(m)
		e := abrirTexto(t, p, elTitulo)
		tintas := map[string]color.Color{"la caja": e.caja.StrokeColor}
		e.cerrar()
		tintas["la zona"] = test.WidgetRenderer(h.bloques[elTitulo].(*enlaceHoja)).(*enlaceHojaRenderer).fondo.StrokeColor
		h.marco.colocar()
		tintas["el marco"] = test.WidgetRenderer(h.marco).Objects()[0].(*canvas.Line).StrokeColor
		for que, c := range tintas {
			if q, _ := color.NRGBAModel.Convert(c).(color.NRGBA); (int(q.R)+int(q.G)+int(q.B) > 3*110) != claro {
				t.Errorf("con el papel %d, %s es %v", m, que, q)
			}
		}
	}
}

// Al llegar con el tabulador a uno que no se ve, el documento se desplaza hasta él.
func TestElTextoEnfocadoSeAsoma(t *testing.T) {
	p, w, _, _ := conHerramientaDeTexto(t)
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 0))
	z := p.hojas[0].bloques[elGirado]
	w.Canvas().Focus(z.(fyne.Focusable))
	arriba := absoluta(z).Y - absoluta(p.desplazar).Y
	if p.desplazar.Offset.Y == 0 || arriba < 0 || arriba+z.Size().Height > p.desplazar.Size().Height {
		t.Errorf("queda a %v, con el documento en %v", arriba, p.desplazar.Offset)
	}
}

// Las flechas seguidas se guardan de una vez, sigue elegido y con el teclado; si no se puede
// guardar, vuelve a donde estaba.
func TestMoverUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	defer func(f func(func())) { luego = f }(luego)
	var pendiente []func()
	luego = func(f func()) { pendiente = append(pendiente, f) }
	r := p.bloques.de[0][elDeDos].Rect
	pulsarEn(p.hojas[0], elMedio(p.hojas[0], p.bloques.de[0][elDeDos]), 0)
	for range 5 {
		tecla(w, fyne.KeyRight)
	}
	tecla(w, fyne.KeyDown)
	for _, f := range pendiente {
		f()
	}
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := p.bloques.de[0][elDeDos]; !casiRect(got.Rect, Rect{r[0] + 5, r[1] - 1, r[2] + 5, r[3] - 1}) || got.Texto != "Total: muy importante" {
		t.Errorf("queda %q en %v, y estaba en %v", got.Texto, got.Rect, r)
	}
	if p.Aviso != p.t("pdf.saved.annotated") || p.Copia != "" {
		t.Errorf("aviso %q, copia %q", p.Aviso, p.Copia)
	}
	h := p.hojas[0]
	if elegido(p) != "Total: muy importante" || h.marco == nil || w.Canvas().Focused() != fyne.Focusable(h.marco) {
		t.Errorf("queda elegido %q", elegido(p))
	}
	// El teclado vuelve una vez: si luego se va a otra cosa, no se le quita.
	w.Canvas().Unfocus()
	p.ponerPuestos()
	if w.Canvas().Focused() != nil {
		t.Error("el marco se lleva el teclado otra vez")
	}
	caja.falla = errors.New("sin sitio")
	q := elMedio(h, p.bloques.de[0][elDeDos])
	h.AlGesto(h, Gesto{Desde: q, Hasta: alLado(q, 30, 20)}, true)
	esperarQue(t, listo, "fallar", func() bool { return p.Error != "" })
	if h = p.hojas[0]; h.marco == nil || h.marco.cogido || p.bloques.alLeer != nil {
		t.Error("sin guardarse se queda donde se soltó")
	}
}

// Si al moverlo se junta con otro, lo elegido es el que queda.
func TestMoverUnTextoJuntoAOtro(t *testing.T) {
	flujo := "BT /F1 12 Tf 60 700 Td (Una linea.) Tj 0 -100 Td (Y otra.) Tj ET"
	p, _, caja, listo := abrirParaEscribir(t, pdftest.Minimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(flujo), flujo), `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}))
	h := p.hojas[0]
	q := elMedio(h, p.bloques.de[0][1])
	h.AlGesto(h, Gesto{Desde: q, Hasta: alLado(q, 0, -85)}, true)
	trasGuardarTexto(t, p, caja, listo, 1)
	if n := len(p.bloques.de[0]); n != 1 || elegido(p) != "Una linea.\nY otra." {
		t.Errorf("de %d queda elegido %q", n, elegido(p))
	}
}

// Al quitar uno que tapaba a otro no se elige el de debajo: otro Supr se lo llevaría.
func TestQuitarUnTextoEncimaDeOtro(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := func() *Hoja { return p.hojas[0] }
	for i, quitar := range []func(){
		func() { tecla(w, fyne.KeyDelete) },
		func() {
			tecla(w, fyne.KeyReturn)
			p.escribe.editor.PonerTexto("")
			p.escribe.salir(nil)
		},
	} {
		suelto, titulo := p.bloques.de[0][0], p.bloques.de[0][elTitulo-i]
		h().AlGesto(h(), Gesto{Desde: elMedio(h(), suelto), Hasta: elMedio(h(), titulo)}, true)
		trasGuardarTexto(t, p, caja, listo, int32(2*i+1))
		if elegido(p) != suelto.Texto {
			t.Fatalf("encima del título queda elegido %q", elegido(p))
		}
		quitar()
		trasGuardarTexto(t, p, caja, listo, int32(2*i+2))
		if elegido(p) != "" || slices.Contains(losTextos(p), suelto.Texto) {
			t.Errorf("tras quitarlo queda elegido %q", elegido(p))
		}
	}
}

// Los tiradores cambian el ancho de la columna y dejan quieto el otro lado, también girada.
func TestElAnchoDeUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := func() *Hoja { return p.hojas[0] }
	arrastrar := func(k int, izquierdo bool, dx, dy float64) {
		t.Helper()
		pulsarEn(h(), elMedio(h(), p.bloques.de[0][k]), 0)
		m := h().marco
		mangos := m.mangos()
		if len(mangos) != 2 {
			t.Fatalf("hay %d tiradores", len(mangos))
		}
		q := mangos[0]
		if izquierdo {
			q = mangos[1]
		}
		z := h().zoom
		d := fyne.NewDelta(float32(dx*z), float32(dy*z))
		m.Dragged(&fyne.DragEvent{Dragged: d, PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*z), float32(q[1]*z)).Subtract(m.Position()).Add(d)}})
		m.DragEnd()
	}
	antes := p.bloques.de[0][elJustificado]
	arrastrar(elJustificado, false, 60, 7)
	trasGuardarTexto(t, p, caja, listo, 1)
	b := p.bloques.de[0][elJustificado]
	if math.Abs(b.Ancho-antes.Ancho-60) > 0.5 || math.Abs(b.Rect[0]-antes.Rect[0]) > 0.5 || math.Abs(b.Rect[3]-antes.Rect[3]) > 0.5 || b.Texto != parrafo {
		t.Errorf("por la derecha pasa de %v (%v) a %v (%v)", antes.Ancho, antes.Rect, b.Ancho, b.Rect)
	}
	arrastrar(elJustificado, true, 100, 0)
	trasGuardarTexto(t, p, caja, listo, 2)
	c := p.bloques.de[0][elJustificado]
	if math.Abs(b.Ancho-c.Ancho-100) > 0.5 || math.Abs(c.Rect[2]-b.Rect[2]) > 0.5 || math.Abs(c.Rect[0]-b.Rect[0]-100) > 0.5 || elegido(p) != parrafo {
		t.Errorf("por la izquierda pasa de %v a %v", b.Rect, c.Rect)
	}

	// El girado va hacia arriba: ensancharlo es llevar el lado de arriba, y solo cuenta a lo largo.
	antes = p.bloques.de[0][elGirado]
	if antes.Giro != 270 && antes.Giro != -90 {
		t.Fatalf("va girado %v", antes.Giro)
	}
	arrastrar(elGirado, false, 25, 40) // hacia abajo, encoge
	trasGuardarTexto(t, p, caja, listo, 3)
	b = p.bloques.de[0][elGirado]
	if b.Ancho >= antes.Ancho-20 || math.Abs(b.Rect[1]-antes.Rect[1]) > 0.5 || strings.Join(strings.Fields(b.Texto), " ") != "Texto girado" {
		t.Errorf("el girado pasa de %v a %v", antes.Rect, b.Rect)
	}

	// Con Ctrl y las flechas, lo mismo.
	defer func(f func(func())) { luego = f }(luego)
	luego = func(func()) {}
	conTecla(t, &conControl, true)
	pulsarEn(h(), elMedio(h(), b), 0)
	tecla(w, fyne.KeyRight)
	tecla(w, fyne.KeyRight)
	m := h().marco
	if m.tirador != ladoDerecho || !casiIgual(m.dx, 0) || !casiIgual(m.dy, -2) {
		t.Errorf("con Ctrl lleva el tirador %d a %v, %v", m.tirador, m.dx, m.dy)
	}
	if got := m.cambio()["ancho"].(float64); math.Abs(got-b.Ancho-2) > 0.01 {
		t.Errorf("con Ctrl pasa de %v a %v", b.Ancho, got)
	}
}

// Cada opción cambia lo suyo en el PDF, y la barra enseña cómo está.
func TestLasOpcionesDeUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	elegirlo := func() *marcoMovil {
		t.Helper()
		h := p.hojas[0]
		if h.marco == nil {
			pulsarEn(h, elMedio(h, p.bloques.de[0][elSuelto]), 0)
		}
		return h.marco
	}
	veces := int32(0)
	tras := func() TextoPuesto {
		t.Helper()
		veces++
		trasGuardarTexto(t, p, caja, listo, veces)
		if elegido(p) != "Madrid, 3 de mayo" {
			t.Fatalf("queda elegido %q", elegido(p))
		}
		return p.bloques.de[0][elSuelto]
	}
	activos := func() string {
		out := []string{}
		todos(elegirlo().opciones, func(o fyne.CanvasObject) {
			if b, ok := o.(*editor.BotonCinta); ok && b.Activo {
				out = append(out, b.Rotulo)
			}
		})
		return strings.Join(out, ",")
	}
	if activos() != "Alinear a la izquierda" {
		t.Fatalf("de entrada están puestos %q", activos())
	}
	pulsarCinta(t, elegirlo().opciones, "Negrita")
	if b := tras(); !b.Negrita || activos() != "Negrita,Alinear a la izquierda" {
		t.Errorf("con negrita queda %+v y se ve %q", b.letra, activos())
	}
	pulsarCinta(t, elegirlo().opciones, "Negrita")
	if b := tras(); b.Negrita {
		t.Error("la negrita no se quita")
	}
	pulsarCinta(t, elegirlo().opciones, "Cursiva")
	if b := tras(); !b.Cursiva {
		t.Error("la cursiva no se pone")
	}
	campo := campoDe(t, elegirlo().opciones)
	if campo.Texto() != "14" {
		t.Errorf("el cuerpo es %q", campo.Texto())
	}
	w.Canvas().Focus(campo)
	campo.PonerTexto("0")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if p.Trabajando || campo.Texto() != "14" {
		t.Error("un cuerpo que no vale se guarda")
	}
	campo.PonerTexto("30")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if p.Trabajando || campo.Texto() != "14" || w.Canvas().Focused() != fyne.Focusable(elegirlo()) {
		t.Error("Escape en el cuerpo no lo deja como estaba")
	}
	w.Canvas().Focus(campo)
	campo.PonerTexto("20,5")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if b := tras(); math.Abs(b.Tamano-20.5) > 0.05 {
		t.Errorf("el cuerpo queda en %v", b.Tamano)
	}
	campo = campoDe(t, elegirlo().opciones)
	w.Canvas().Focus(campo)
	campo.PonerTexto("14")
	w.Canvas().Unfocus()
	if b := tras(); math.Abs(b.Tamano-14) > 0.05 {
		t.Errorf("al salir del campo el cuerpo queda en %v", b.Tamano)
	}
	s := unSelector(t, elegirlo().opciones)
	if !slices.Equal(s.Opciones, []string{"La suya", "Sin remates", "Con remates"}) || s.Elegida != 0 {
		t.Errorf("deja elegir %q, y está en %d", s.Opciones, s.Elegida)
	}
	s.AlElegir(2)
	if b := tras(); !b.Remate {
		t.Error("no pasa a la letra con remates")
	}
	p.cambiarTextos(p.bloques.elegidas, map[string]any{"color": "#ff0000"}, nil)
	if b := tras(); b.Color != "#ff0000" {
		t.Errorf("el color queda en %q", b.Color)
	}
	pulsarOpcion(t, elegirlo(), "Quitar")
	esperarQue(t, listo, "quitarlo", func() bool {
		return caja.guardados.Load() == veces+1 && p.bloques.alLeer == nil && len(p.bloques.de[0]) == 5
	})
	if elegido(p) != "" || slices.Contains(losTextos(p), "Madrid, 3 de mayo") {
		t.Errorf("quedan %q, y elegido %q", losTextos(p), elegido(p))
	}
	// Lo último que se puso es con lo que empieza otro.
	if u := p.ultimaLetra(); !u.Remate || !u.Cursiva || u.Negrita || u.Color != "#ff0000" || u.Tamano != 14 {
		t.Errorf("otro empezaría con %+v", u.letra)
	}
	// Supr también lo quita.
	pulsarEn(p.hojas[0], elMedio(p.hojas[0], p.bloques.de[0][0]), 0)
	tecla(w, fyne.KeyDelete)
	esperarQue(t, listo, "quitar otro", func() bool { return p.bloques.alLeer == nil && len(p.bloques.de[0]) == 4 })
}

// unoDe es el único de esa clase que hay ahí dentro y que cumple eso.
func unoDe[T fyne.CanvasObject](t *testing.T, o fyne.CanvasObject, vale func(T) bool) T {
	t.Helper()
	var suyos []T
	todos(o, func(o fyne.CanvasObject) {
		if x, ok := o.(T); ok && vale(x) {
			suyos = append(suyos, x)
		}
	})
	if len(suyos) != 1 {
		t.Fatalf("hay %d", len(suyos))
	}
	return suyos[0]
}

func pulsarCinta(t *testing.T, o fyne.CanvasObject, rotulo string) {
	t.Helper()
	test.Tap(unoDe(t, o, func(b *editor.BotonCinta) bool { return b.Rotulo == rotulo }))
}

func campoDe(t *testing.T, o fyne.CanvasObject) *ui.Entrada {
	t.Helper()
	return unoDe(t, o, func(*ui.Entrada) bool { return true })
}

func unSelector(t *testing.T, o fyne.CanvasObject) *ui.Selector {
	t.Helper()
	return unoDe(t, o, func(*ui.Selector) bool { return true })
}

// En una página sin texto —escaneada, en blanco o de solo dibujos— no hay en qué pulsar, y la
// franja lo dice; al pasar a una que sí tiene, deja de decirlo.
func TestLaFranjaDiceQueNoHayTexto(t *testing.T) {
	temaDeLaSuite()
	const recursos = ` /MediaBox [0 0 600 800] /Resources << /Font << /F1 6 0 R >> >> >>`
	flujo := func(s string) string { return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(s), s) }
	p, w, _, listo := abrirConMotor(t, pdftest.Minimo(t, `<< /Size 8 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 5 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 4 0 R` + recursos,
		flujo(`60 60 200 100 re S`),
		`<< /Type /Page /Parent 2 0 R /Contents 7 0 R` + recursos,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
		flujo(`BT /F1 14 Tf 60 700 Td (Con texto) Tj ET`),
	}))
	pista := p.t("pdf.block.hint")
	elegir(p, EditarTexto)
	esperarQue(t, listo, "leer los textos", func() bool { return p.bloques.de[0] != nil && len(p.bloques.de[1]) > 0 })
	if !franjaDe(w, pista+" "+p.t("pdf.edit.noText")) {
		t.Error("no se dice que en la página no hay texto que editar")
	}
	fyne.DoAndWait(func() { p.IrA(2) })
	if p.PaginaActual != 2 || !franjaDe(w, pista) {
		t.Errorf("en la página %d, que tiene texto, la franja no es la de siempre", p.PaginaActual)
	}
}
