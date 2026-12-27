// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
)

func TestComoSePintanLasFormasElegidas(t *testing.T) {
	t.Parallel()
	forma := func(relleno, trazo string, grosor float64) ObjetoPuesto {
		return ObjetoPuesto{Tipo: tipoForma, Relleno: relleno, Trazo: trazo, Grosor: grosor}
	}
	foto, degradado := ObjetoPuesto{}, ObjetoPuesto{Tipo: tipoDegradado}
	for i, x := range []struct {
		suyas  []ObjetoPuesto
		hay    bool
		quiero aspecto
	}{
		{[]ObjetoPuesto{foto, degradado}, false, aspecto{relleno: "no", trazo: "no"}},
		{[]ObjetoPuesto{foto, forma("#ff0000", "", 0), degradado}, true, aspecto{relleno: "#ff0000", trazo: "no"}},
		{[]ObjetoPuesto{forma("", "#00ff00", 0.704)}, true, aspecto{relleno: "no", trazo: "#00ff00", conLinea: true, grosor: "0.7"}},
		{[]ObjetoPuesto{forma("#ff0000", "#00ff00", 2)}, true, aspecto{relleno: "#ff0000", trazo: "#00ff00", conLinea: true, grosor: "2", sinRelleno: true, sinTrazo: true}},
		{[]ObjetoPuesto{forma("motivo", "motivo", 1)}, true, aspecto{conLinea: true, grosor: "1", sinRelleno: true, sinTrazo: true}},
		// Solo cuentan las que lo llevan; y a las que solo tienen eso no se les puede quitar.
		{[]ObjetoPuesto{forma("#ff0000", "", 0), forma("", "#00ff00", 1), forma("#ff0000", "#00ff00", 1)}, true, aspecto{relleno: "#ff0000", trazo: "#00ff00", conLinea: true, grosor: "1"}},
		{[]ObjetoPuesto{forma("#ff0000", "#00ff00", 1), forma("#ff0000", "", 0)}, true, aspecto{relleno: "#ff0000", trazo: "#00ff00", conLinea: true, grosor: "1", sinTrazo: true}},
		{[]ObjetoPuesto{forma("#ff0000", "#00ff00", 1), forma("#ff0001", "#00ff01", 2)}, true, aspecto{conLinea: true, sinRelleno: true, sinTrazo: true}},
	} {
		if got, hay := aspectoDe(x.suyas); got != x.quiero || hay != x.hay {
			t.Errorf("%d: %+v, %v", i, got, hay)
		}
	}
}

// opciones son los nombres de lo que se ofrece para lo elegido, en orden.
func (x *probador) opciones() (out []string) {
	todos(x.h().marco.opciones, func(o fyne.CanvasObject) {
		switch b := o.(type) {
		case *ui.BotonIcono:
			out = append(out, b.Rotulo)
		case *Accion:
			out = append(out, b.Texto)
		case *ui.MuestraColor:
			out = append(out, b.Nombre)
		case *ui.Entrada:
			out = append(out, b.Rotulo+" "+b.Texto())
		case *ui.Rotulo:
			out = append(out, b.Texto)
		case *ui.Parrafo:
			out = append(out, b.Texto)
		case *casillaNativa:
			out = append(out, b.rotulo)
		}
	})
	return out
}

func TestQueSeOfreceDeCadaObjeto(t *testing.T) {
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{ID: "dos", Tipo: tipoForma, Rect: Rect{200, 200, 220, 220}, Relleno: "#ff0000", Trazo: "#000000", Grosor: 1}))
	const (
		varias = "Girar 90° a la izquierda|Girar 90° a la derecha|Voltear horizontalmente|Voltear verticalmente|Traer al frente|Enviar al fondo|Alinear|Opacidad (%)|Opacidad (%) 100|"
		mover  = varias + "Recortar|"
	)
	const enTodas = "|En todas las páginas donde está en el mismo sitio"
	for _, y := range []struct{ ids, quiero string }{
		{"cuadro", "Color de relleno: Sin relleno|Color de línea|Grosor de línea 1|" + mover + "Quitar" + enTodas},
		{"celda", "Color de relleno|Color de línea: Sin línea|" + mover + "Quitar" + enTodas},
		{"dos", "Color de relleno|Sin relleno|Color de línea|Sin línea|Grosor de línea 1|" + mover + "Quitar" + enTodas},
		{"dos celda", "Color de relleno|Color de línea|Sin línea|Grosor de línea 1|" + varias + "Quitar" + enTodas},
		{"celda fondo", "Color de relleno: Varios colores|Color de línea: Sin línea|" + varias + "Quitar" + enTodas},
		{"degradado", "Degradado|" + mover + "Quitar" + enTodas},
		{"fija", "Color de relleno|Color de línea: Sin línea|Solo se puede quitar o cambiar de color: está recortado con letras o su página está dañada.|Quitar" + enTodas},
		{"foto", mover + "Sustituir…|Quitar"},
		{"foto degradado", varias + "Quitar" + enTodas},
		{"foto foto2", varias + "Quitar"},
	} {
		x.con(strings.Fields(y.ids)...)
		if got := strings.Join(x.opciones(), "|"); got != y.quiero {
			t.Errorf("de %q se ofrece\n%s, y tocaba\n%s", y.ids, got, y.quiero)
		}
	}
	x.p.Contenido.Total = 1
	x.con("cuadro")
	if slices.Contains(x.opciones(), enTodas[1:]) {
		t.Error("con una sola página se ofrece cambiarlo en todas")
	}
}

// ponerColor pulsa esa muestra y escribe el color en el diálogo.
func (x *probador) ponerColor(nombre, hex string) {
	x.t.Helper()
	test.Tap(unoDe(x.t, x.h().marco.opciones, func(d *dianaMuestra) bool { return d.muestra.Nombre == nombre }))
	d := x.w.Canvas().Overlays().Top()
	if d == nil {
		x.t.Fatalf("%q no deja elegir el color", nombre)
	}
	campo := campoDe(x.t, d)
	campo.PonerTexto(hex)
	campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
}

func TestCambiarComoSePintaUnaForma(t *testing.T) {
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{ID: "dos", Tipo: tipoForma, Rect: Rect{200, 200, 220, 220}, Relleno: "#ff0000", Trazo: "#000000", Grosor: 1}))
	x.con("cuadro", "celda")
	x.ponerColor("Color de relleno", "#aabbcc")
	x.esCambio(`{"relleno":"#aabbcc"}`, "cuadro", "celda")
	x.con("cuadro")
	x.ponerColor("Color de línea", "#112233")
	x.esCambio(`{"trazo":"#112233"}`, "cuadro")
	x.con("cuadro")
	elGrosor := func() *ui.Entrada {
		return unoDe(t, x.h().marco.opciones, func(e *ui.Entrada) bool { return e.Rotulo == "Grosor de línea" })
	}
	grosor := elGrosor()
	for texto, quiero := range map[string]string{"2,5": `{"grosor":2.5}`, "0.1": `{"grosor":0.1}`} {
		grosor.PonerTexto(texto)
		grosor.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		x.esCambio(quiero, "cuadro")
		x.con()
		x.con("cuadro")
		grosor = elGrosor()
	}
	for _, texto := range []string{"0", "1001", "1", "mucho"} {
		grosor.PonerTexto(texto)
		grosor.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		if _, cambio := x.cambia(); cambio != nil {
			t.Errorf("con %q cambia %v", texto, cambio)
		}
	}
	x.con("dos")
	pulsarOpcion(t, x.h().marco, "Sin relleno")
	x.esCambio(`{"relleno":"no"}`, "dos")
	x.con("dos")
	pulsarOpcion(t, x.h().marco, "Sin línea")
	x.esCambio(`{"trazo":"no"}`, "dos")
	x.con("dos")
	test.Tap(unoDe(t, x.h().marco.opciones, func(*casillaNativa) bool { return true }))
	pulsarOpcion(t, x.h().marco, "Quitar")
	x.esCambio(`{"en_todas":true,"quitar":true}`, "dos")
	// Mientras se guarda, no se abre el color.
	x.con("celda")
	x.p.Trabajando = true
	test.Tap(unoDe(t, x.h().marco.opciones, func(d *dianaMuestra) bool { return d.muestra.Nombre == "Color de relleno" }))
	if x.w.Canvas().Overlays().Top() != nil {
		t.Error("guardándose algo, se abre el color")
	}
	x.p.Error = "el de antes" // que otro cambio borraría
	pulsarOpcion(t, x.h().marco, "Quitar")
	if x.p.Error == "" {
		t.Error("guardándose algo, se quita")
	}
	x.p.Trabajando = false
}

// De otra versión del documento no queda nada elegido: el mismo nombre puede ser de otro.
func TestConOtroDocumentoNoQuedaNadaElegido(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	m := x.con("celda")
	x.p.objetos.de = nil
	m.llevar(-1, 5, 5)
	m.guardar(true) // lo que se movía ya no está
	if m.cogido || x.p.Trabajando {
		t.Error("el marco se queda a medias")
	}
	x.p.versionTramos++
	x.p.olvidarLoPuesto()
	x.p.pedirLoPuesto()
	esperarQue(t, x.listo, "volver a leer", func() bool { return len(x.p.objetos.de[0]) > 0 })
	if len(x.p.objetos.elegidas.ids) != 0 || x.h().marco != nil {
		t.Errorf("sigue elegido %q", x.p.objetos.elegidas.ids)
	}
	// Ni al volver a la herramienta, si se dejó antes de terminar de leer.
	x.p.objetos.alLeer = &porElegir{pagina: 0, total: len(objetosDePrueba()), puestos: []int{2}}
	elegir(x.p, Mano)
	x.p.versionTramos++
	x.p.olvidarLoPuesto()
	elegir(x.p, EditarObjetos)
	esperarQue(t, x.listo, "leerlos otra vez", func() bool { return len(x.p.objetos.de[0]) > 0 })
	if len(x.p.objetos.elegidas.ids) != 0 {
		t.Errorf("al volver está elegido %q", x.p.objetos.elegidas.ids)
	}
	x.con("celda")
	x.p.dejarDocumento()
	if len(x.p.objetos.de) != 0 || len(x.p.objetos.elegidas.ids) != 0 {
		t.Error("cerrado el documento quedan sus objetos")
	}
}

// La muestra dice sin color por qué no enseña uno.
func TestLaMuestraSinColor(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	raya := func(cual int, ids ...string) (inclinada, seVe bool) {
		x.con(ids...)
		var dianas []*dianaMuestra
		todos(x.h().marco.opciones, func(o fyne.CanvasObject) {
			if d, ok := o.(*dianaMuestra); ok {
				dianas = append(dianas, d)
			}
		})
		l := test.WidgetRenderer(dianas[cual]).(*dianaMuestraRenderer).raya
		return l.Position1.Y != l.Position2.Y, l.Visible()
	}
	if _, seVe := raya(0, "celda"); seVe {
		t.Error("con color va tachada")
	}
	if inclinada, seVe := raya(1, "celda"); !seVe || !inclinada {
		t.Error("sin color no va tachada")
	}
	if inclinada, seVe := raya(0, "celda", "fondo"); !seVe || inclinada {
		t.Error("con varios no lleva el guion")
	}
}

// Los objetos de la primera página de conFormas, en orden de pintado.
const (
	elPapel = iota
	elRecuadro
	laCelda
	laRaya
	elDegradado
	laFoto
)

// conFormas son dos hojas de 600×800, la segunda girada un cuarto.
func conFormas(t *testing.T) []byte {
	t.Helper()
	flujo := func(mas, s string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", mas, len(s), s)
	}
	return pdftest.Minimo(t, `<< /Size 9 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 5 0 R] /Count 2 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << /Shading << /S1 7 0 R >> /XObject << /I1 8 0 R >> >> >>`,
		flujo("", strings.Join([]string{
			`1 1 0.9 rg 0 0 600 800 re f`,
			`0 0 1 RG 2 w 50 500 200 200 re S`,
			`1 0 0 rg 60 600 40 20 re f`,
			`0 G 0.4 w 60 650 m 240 650 l S`,
			`q 300 500 100 100 re W n /S1 sh Q`,
			`q 100 0 0 50 300 700 cm /I1 Do Q`,
		}, "\n")),
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Rotate 90 /Contents 6 0 R >>`,
		flujo("", `0 0.5 0 rg 100 200 50 30 re f`),
		`<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [300 500 400 600] /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> /Extend [true true] >>`,
		flujo(`/Type /XObject /Subtype /Image /Width 2 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray /Filter /ASCIIHexDecode`, "00FF>"),
	})
}

func abrirLasFormas(t *testing.T, raw []byte) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	conTecla(t, &mayusculas, false)
	p, w, caja, listo := abrirConMotor(t, raw)
	elegir(p, EditarObjetos)
	esperarQue(t, listo, "leer los objetos", func() bool { return p.objetos.de[0] != nil })
	return p, w, caja, listo
}

// Con el motor: se lee cada uno como es, se cambia él solo, y sigue elegido y con el teclado.
func TestCambiarLasFormasDelDocumento(t *testing.T) {
	p, w, caja, listo := abrirLasFormas(t, conFormas(t))
	de := func() []ObjetoPuesto { return p.objetos.de[0] }
	if len(de()) != 6 {
		t.Fatalf("hay %+v", de())
	}
	for k, quiero := range []ObjetoPuesto{
		elPapel: {Tipo: tipoForma, Relleno: "#ffffe6"}, elRecuadro: {Tipo: tipoForma, Trazo: "#0000ff", Grosor: 2},
		laCelda: {Tipo: tipoForma, Relleno: "#ff0000"}, laRaya: {Tipo: tipoForma, Trazo: "#000000", Grosor: 0.4},
		elDegradado: {Tipo: tipoDegradado}, laFoto: {},
	} {
		o := de()[k]
		if o.Tipo != quiero.Tipo || o.Relleno != quiero.Relleno || o.Trazo != quiero.Trazo || !casiIgual(o.Grosor, quiero.Grosor) {
			t.Errorf("el %d es %+v", k, o)
		}
	}
	h := p.hojas[0]
	desde := enHoja(p, 80, 610)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, true)
	trasGuardar(t, p, caja, listo, 1)
	if o := de()[laCelda]; !casiRect(o.Rect, Rect{90, 580, 130, 600}) || !casiRect(de()[elRecuadro].Rect, Rect{49, 499, 251, 701}) {
		t.Errorf("la celda queda en %v, y el recuadro en %v", o.Rect, de()[elRecuadro].Rect)
	}
	if p.Aviso != "Objeto cambiado" || !slices.Equal(p.objetos.elegidas.ids, []string{de()[laCelda].ID}) {
		t.Errorf("aviso %q, elegida %q", p.Aviso, p.objetos.elegidas.ids)
	}
	esperarQue(t, listo, "tener el teclado tras guardar", func() bool {
		return p.hojas[0].marco != nil && w.Canvas().Focused() == fyne.Focusable(p.hojas[0].marco)
	})
	x := &probador{t: t, p: p, w: w}
	x.ponerColor("Color de relleno", "#00aa00")
	trasGuardar(t, p, caja, listo, 2)
	if o := de()[laCelda]; o.Relleno != "#00aa00" {
		t.Errorf("la celda queda %+v", o)
	}
	x.ponerColor("Color de línea: Sin línea", "#123456")
	trasGuardar(t, p, caja, listo, 3)
	if o := de()[laCelda]; o.Trazo != "#123456" || o.Relleno != "#00aa00" {
		t.Errorf("la celda queda %+v", o)
	}
	pulsarOpcion(t, p.hojas[0].marco, "Sin relleno")
	trasGuardar(t, p, caja, listo, 4)
	if o := de()[laCelda]; o.Relleno != "" || o.Trazo != "#123456" {
		t.Errorf("la celda queda %+v", o)
	}
	// Una forma, un degradado y una imagen, a la vez y con sus posiciones entre ellas.
	x.con(de()[laCelda].ID, de()[elDegradado].ID, de()[laFoto].ID)
	antes := slices.Clone(de())
	p.hojas[0].marco.llevar(-1, 10, 0)
	p.hojas[0].marco.guardar(true)
	trasGuardar(t, p, caja, listo, 5)
	for _, k := range []int{laCelda, elDegradado, laFoto} {
		if a, b := antes[k].Rect, de()[k].Rect; !casiRect(b, Rect{a[0] + 10, a[1], a[2] + 10, a[3]}) {
			t.Errorf("el %d pasa de %v a %v", k, a, b)
		}
	}
	if len(p.objetos.elegidas.ids) != 3 {
		t.Errorf("quedan elegidos %q", p.objetos.elegidas.ids)
	}
	pulsarOpcion(t, p.hojas[0].marco, "Quitar")
	trasGuardar(t, p, caja, listo, 6)
	if len(de()) != 3 || p.Aviso != "Objeto quitado" || p.hojas[0].marco != nil {
		t.Errorf("quedan %+v, aviso %q", de(), p.Aviso)
	}
}

// Solo imágenes: se dice lo mismo que con su herramienta.
func TestQuitarUnaImagenConLaHerramientaDeObjetos(t *testing.T) {
	p, _, caja, listo := abrirLasFormas(t, conFormas(t))
	p.elegirObjetos(&p.objetos, elegidos{pagina: 0, ids: []string{p.objetos.de[0][laFoto].ID}})
	pulsarOpcion(t, p.hojas[0].marco, "Quitar")
	trasGuardar(t, p, caja, listo, 1)
	if len(p.objetos.de[0]) != 5 || p.Aviso != "Imagen quitada" {
		t.Errorf("quedan %d, aviso %q", len(p.objetos.de[0]), p.Aviso)
	}
}

// En la hoja girada se mueve hacia donde se lleva.
func TestMoverUnaFormaDeUnaHojaGirada(t *testing.T) {
	p, _, caja, listo := abrirLasFormas(t, conFormas(t))
	h := p.hojas[1]
	c := h.objetos.cajas[0]
	if !casiIgual(c.Ancho, 30) || !casiIgual(c.Alto, 50) {
		t.Fatalf("se ve en %+v", c)
	}
	medio := [2]float64{c.X + c.Ancho/2, c.Y + c.Alto/2}
	h.AlGesto(h, Gesto{Desde: medio, Hasta: alLado(medio, 40, 10)}, true)
	trasGuardar(t, p, caja, listo, 1)
	if d := p.hojas[1].objetos.cajas[0]; !casiIgual(d.X, c.X+40) || !casiIgual(d.Y, c.Y+10) || !casiIgual(d.Ancho, 30) {
		t.Errorf("pasa de %+v a %+v", c, d)
	}
}

// En un documento firmado se pregunta antes, y con un no se queda como estaba.
func TestCambiarUnaFormaDeUnDocumentoFirmado(t *testing.T) {
	p, w, caja, listo := abrirLasFormas(t, conUnaFirma(t, conFormas(t)))
	responder := func(boton string) {
		t.Helper()
		h, desde := p.hojas[0], enHoja(p, 80, 610)
		h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, true)
		esperarQue(t, listo, "preguntar", func() bool { return w.Canvas().Overlays().Top() != nil })
		test.Tap(unoDe(t, w.Canvas().Overlays().Top(), func(b *ui.Boton) bool { return b.Texto == boton }))
	}
	responder("Cancelar")
	if h := p.hojas[0]; h.marco == nil || h.marco.cogido || caja.guardados.Load() != 0 {
		t.Fatal("con un no, se guarda o se queda donde se soltó")
	}
	responder(p.t("pdf.signatures.invalidate.apply"))
	trasGuardar(t, p, caja, listo, 1)
	if o := p.objetos.de[0][laCelda]; !casiRect(o.Rect, Rect{90, 580, 130, 600}) {
		t.Errorf("queda en %v", o.Rect)
	}
}

// Recortar mueve lo que se ve, sin pasar de lo que hay que ver.
func TestRecortarUnObjeto(t *testing.T) {
	entera := Rect{20, 260, 120, 380} // x 20–120, y 20–140; se ve hasta x 80
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{
		ID: "medio", Tipo: tipoForma, Rect: Rect{20, 260, 80, 380}, Relleno: "#ff0000", Entera: &entera, Torcida: true,
	}, ObjetoPuesto{ID: "alto", Tipo: tipoForma, Rect: Rect{20, 300, 80, 370}, Relleno: "#ff0000", Entera: &entera}))
	recortando := func() *marcoMovil {
		x.con()
		x.con("medio")
		pulsarOpcion(t, x.h().marco, "Recortar")
		return x.h().marco
	}
	m := recortando()
	if !x.p.objetos.recortando || m.entera == nil || *m.entera != entera || x.p.Trabajando {
		t.Fatalf("no se está recortando: %+v", m.cogible)
	}
	// Está dicho que recortar no borra, y no se ofrece nada más que salir o quitarlo.
	const nota = "Lo recortado sigue dentro del fichero. Para que desaparezca, usa «Censurar»."
	if got := strings.Join(x.opciones(), "|"); got != "Recortar|Quitar recorte|"+nota {
		t.Errorf("recortando se ofrece %s", got)
	}
	if !strings.HasSuffix(m.AccessibilityLabel(), nota) {
		t.Errorf("se anuncia %q", m.AccessibilityLabel())
	}
	// Lo tapado, a oscuras: el lado de la derecha.
	if velos := m.loRecortado(func(q [2]float64) fyne.Position { return fyne.NewPos(float32(q[0]), float32(q[1])) }); len(velos) != 1 ||
		velos[0].Position() != fyne.NewPos(80, 20) || velos[0].Size() != fyne.NewSize(40, 120) {
		t.Errorf("a oscuras quedan %v", velos)
	}
	for _, y := range []struct {
		a, b, hastaA, hastaB float32
		quiero               string
	}{
		{80, 80, 170, 80, "[20,260,120,380]"},  // el lado de la derecha, más allá de lo que hay
		{80, 140, 50, 120, "[20,280,50,380]"},  // una esquina, sin guardar la proporción
		{20, 20, -10, 60, "[20,260,80,340]"},   // la otra, y no se sale
		{50, 80, 70, 90, "[40,260,100,380]"},   // desde dentro se lleva entero
		{50, 80, 150, 180, "[60,260,120,380]"}, // hasta donde hay
	} {
		recortando()
		x.llevar(y.a, y.b, y.hastaA, y.hastaB)
		x.esCambio(`{"recorte":`+y.quiero+`}`, "medio")
	}
	m = recortando()
	x.llevar(50, 80, 10, 80) // ya está contra ese borde
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("sin moverse cambia %v", cambio)
	}
	// Escape deja de recortar, y otro lo suelta.
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if v := &x.p.objetos; v.recortando || len(v.elegidas.ids) != 1 || x.h().marco.entera != nil {
		t.Errorf("tras Escape, recortando %v, con %v", v.recortando, v.elegidas.ids)
	}
	if n := len(x.h().marco.mangos()); n != 4 { // recortando, sus lados también
		t.Errorf("torcida, se estira de %d sitios", n)
	}
	x.h().marco.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(x.p.objetos.elegidas.ids) != 0 {
		t.Error("el segundo Escape no lo suelta")
	}
	m = recortando()
	if n := len(m.mangos()); n != 8 {
		t.Errorf("recortando se tira de %d sitios", n)
	}
	pulsarOpcion(t, m, "Recortar")
	if x.p.objetos.recortando {
		t.Error("el mismo botón no lo deja")
	}
	pulsarOpcion(t, x.h().marco, "Quitar recorte")
	x.esCambio(`{"sin_recorte":true}`, "medio")
	// Las opciones no tapan lo que se puede destapar: van por debajo de su caja entera.
	x.con("alto")
	if y := x.h().marco.opciones.Position().Y; y != 100+margenMarco {
		t.Errorf("las opciones quedan a %v", y)
	}
	pulsarOpcion(t, x.h().marco, "Recortar")
	if y := x.h().marco.opciones.Position().Y; y != 140+margenMarco {
		t.Errorf("recortando, las opciones quedan a %v", y)
	}
	// Uno que se ve entero se recorta desde su caja.
	x.con("cuadro")
	pulsarOpcion(t, x.h().marco, "Recortar")
	x.llevar(120, 80, 100, 80)
	x.esCambio(`{"recorte":[20,260,100,380]}`, "cuadro")
}

// Se recorta uno solo que se pueda mover, y al elegir otro ya no se recorta.
func TestQueSePuedeRecortar(t *testing.T) {
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{ID: "medio", Rect: Rect{200, 200, 220, 220}, Entera: &Rect{200, 200, 240, 220}}))
	x.con("celda", "medio")
	if got := x.opciones(); slices.Contains(got, "Recortar") || !slices.Contains(got, "Quitar recorte") {
		t.Errorf("de dos, una recortada, se ofrece %q", got)
	}
	x.con("fija")
	if got := x.opciones(); slices.Contains(got, "Recortar") || slices.Contains(got, "Opacidad (%)") {
		t.Errorf("de una fija se ofrece %q", got)
	}
	x.p.recortarObjeto(&x.p.objetos, true)
	if x.h().marco.entera != nil {
		t.Error("una fija se recorta")
	}
	x.con("celda")
	x.p.recortarObjeto(&x.p.objetos, true)
	x.con("celda", "cuadro")
	x.con("celda")
	if x.p.objetos.recortando {
		t.Error("al elegir otros y volver, se sigue recortando")
	}
	// Mientras se guarda no se empieza.
	x.p.Trabajando = true
	pulsarOpcion(t, x.h().marco, "Recortar")
	x.p.Trabajando = false
	if x.p.objetos.recortando {
		t.Error("guardándose algo, se empieza a recortar")
	}
}

// Tras guardarlo se sigue recortando el mismo.
func TestSeSigueRecortandoElMismo(t *testing.T) {
	p, _, caja, listo := conHerramientaDeImagenes(t)
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{p.puestas.de[0][0].ID}})
	antes := p.puestas.de[0][0].Rect
	pulsarOpcion(t, p.hojas[0].marco, "Recortar")
	m := p.hojas[0].marco
	m.llevar(5, -20, 0) // el lado de la derecha
	m.guardar(false)
	trasGuardar(t, p, caja, listo, 1)
	im := p.puestas.de[0][0]
	if !casiRect(im.Rect, Rect{antes[0], antes[1], antes[2] - 20, antes[3]}) || im.Entera == nil || !casiRect(*im.Entera, antes) {
		t.Fatalf("queda en %v, de %v", im.Rect, im.Entera)
	}
	if !p.puestas.recortando || p.hojas[0].marco.entera == nil {
		t.Error("tras guardar ya no se recorta")
	}
	pulsarOpcion(t, p.hojas[0].marco, "Quitar recorte")
	trasGuardar(t, p, caja, listo, 2)
	if im := p.puestas.de[0][0]; !casiRect(im.Rect, antes) || im.Entera != nil {
		t.Errorf("sin el recorte queda en %v, de %v", im.Rect, im.Entera)
	}
}

func TestLaOpacidadDeLoElegido(t *testing.T) {
	poca, casi := 0.355, 0.999
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{ID: "clara", Rect: Rect{200, 200, 220, 220}, Opacidad: &poca}, ObjetoPuesto{ID: "casi", Rect: Rect{230, 200, 250, 220}, Opacidad: &casi}))
	campo := func(ids ...string) *ui.Entrada {
		x.con(ids...)
		return unoDe(t, x.h().marco.opciones, func(e *ui.Entrada) bool { return e.Rotulo == "Opacidad (%)" })
	}
	for ids, quiero := range map[string]string{"clara": "36", "clara celda": "", "celda casi foto": "100"} {
		if got := campo(strings.Fields(ids)...).Texto(); got != quiero {
			t.Errorf("de %q se enseña %q, y tocaba %q", ids, got, quiero)
		}
	}
	for texto, quiero := range map[string]string{"40": `{"opacidad":0.4}`, "0": "null", "101": "null", "1": `{"opacidad":0.01}`} {
		c := campo("clara", "celda")
		c.PonerTexto(texto)
		c.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		ids := []string{"clara", "celda"}
		if quiero == "null" {
			ids = nil
		}
		x.esCambio(quiero, ids...)
		x.con()
	}
}

// Editar puntos de trazado: muestra tiradores de vértices y controles Bézier, manda el trazado
// actualizado al motor y Escape sale dejando la forma elegida.
func TestEditarPuntosDeTrazado(t *testing.T) {
	trazado := []motor.SegmentoDeTrazado{
		{Op: "m", Puntos: [][2]float64{{20, 300}}},
		{Op: "c", Puntos: [][2]float64{{40, 360}, {100, 360}, {120, 300}}},
		{Op: "l", Puntos: [][2]float64{{120, 260}}},
		{Op: "h"},
	}
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{
		ID: "curva", Tipo: tipoForma, Rect: Rect{20, 260, 120, 360}, Trazo: "#000000", Grosor: 1, Trazado: trazado,
	}))
	for _, sin := range []string{"foto", "fija", "cuadro"} {
		x.con(sin)
		if slices.Contains(x.opciones(), x.p.t("pdf.objects.editPoints")) {
			t.Errorf("%q no debería ofrecer editar puntos", sin)
		}
	}
	x.con("curva")
	if !slices.Contains(x.opciones(), x.p.t("pdf.objects.editPoints")) {
		t.Fatalf("curva no ofrece editar puntos: %q", x.opciones())
	}
	pulsarOpcion(t, x.h().marco, x.p.t("pdf.objects.editPoints"))
	m := x.h().marco
	if !x.p.objetos.editandoPuntos || m.asas != porTrazado {
		t.Fatalf("no entró en editar puntos: editando=%v asas=%v", x.p.objetos.editandoPuntos, m.asas)
	}
	if got := strings.Join(x.opciones(), "|"); got != x.p.t("pdf.objects.editPoints")+"|"+x.p.t("pdf.objects.editPointsHint") {
		t.Errorf("opciones editando puntos = %q", got)
	}
	if n := len(m.mangos()); n != 5 {
		t.Fatalf("hay %d tiradores de trazado, esperaba 5", n)
	}
	// El renderizador pinta cuadrados para vértices, círculos para controles Bézier y líneas.
	var cuadrados, circulos, lineas int
	for _, o := range test.WidgetRenderer(m).Objects() {
		switch o.(type) {
		case *canvas.Rectangle:
			cuadrados++
		case *canvas.Circle:
			circulos++
		case *canvas.Line:
			lineas++
		}
	}
	if cuadrados < 3 || circulos != 2 || lineas < 4 {
		t.Errorf("objetos pintados: cuadrados=%d circulos=%d lineas=%d", cuadrados, circulos, lineas)
	}
	// Arrastrar sin tirador (-1) no mueve la forma entera en modo puntos.
	m.llevar(-1, 20, 20)
	if m.cogido {
		t.Error("en modo puntos, arrastrar sin tirador cogió el marco")
	}
	// Mover el primer control Bézier (índice 1) en (+10, -20) SVG → (+10, +20) PDF.
	m.llevar(1, 10, -20)
	m.guardar(false)
	ids, cambio := x.cambia()
	if !slices.Equal(ids, []string{"curva"}) {
		t.Fatalf("ids = %q", ids)
	}
	b, err := json.Marshal(cambio["trazado"])
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"op":"m","puntos":[[20,300]]},{"op":"c","puntos":[[50,380],[100,360],[120,300]]},{"op":"l","puntos":[[120,260]]},{"op":"h"}]`; string(b) != want {
		t.Fatalf("trazado enviado = %s, quiero %s", b, want)
	}
	// Escape sale del modo puntos dejando la forma elegida; un segundo Escape la suelta.
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if x.p.objetos.editandoPuntos || !slices.Equal(x.p.objetos.elegidas.ids, []string{"curva"}) {
		t.Errorf("tras primer Escape: editando=%v elegidas=%q", x.p.objetos.editandoPuntos, x.p.objetos.elegidas.ids)
	}
	x.h().marco.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(x.p.objetos.elegidas.ids) != 0 {
		t.Error("segundo Escape no soltó la forma")
	}

	// De extremo a extremo con el motor real sobre una curva Bézier.
	flujo := `0 0 1 RG 2 w 100 500 m 120 560 180 560 200 500 c S`
	raw := pdftest.Minimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(flujo), flujo),
	})
	p, _, caja, listo := abrirLasFormas(t, raw)
	if len(p.objetos.de[0]) != 1 || len(p.objetos.de[0][0].Trazado) != 2 {
		t.Fatalf("objetos leídos = %+v", p.objetos.de[0])
	}
	p.elegirObjetos(&p.objetos, elegidos{pagina: 0, ids: []string{p.objetos.de[0][0].ID}})
	pulsarOpcion(t, p.hojas[0].marco, p.t("pdf.objects.editPoints"))
	p.hojas[0].marco.llevar(1, 20, -30) // c1: (120,560) → (140,590) en PDF
	p.hojas[0].marco.guardar(false)
	trasGuardar(t, p, caja, listo, 1)
	despues := p.objetos.de[0][0].Trazado
	if len(despues) != 2 || !casiIgual(despues[1].Puntos[0][0], 140) || !casiIgual(despues[1].Puntos[0][1], 590) {
		t.Fatalf("trazado guardado en el motor = %+v", despues)
	}
	if !p.objetos.editandoPuntos {
		t.Error("tras guardar el punto se salió del modo editar puntos")
	}
}

// Los objetos recortados con letras (Tr 4..7) se seleccionan, enseñan la nota propia y dejan
// estrechar el recorte y cambiar la opacidad — sin quitar recorte ni mover ni borrar.
func TestObjetoRecortadoConTexto(t *testing.T) {
	entera := Rect{10, 250, 140, 390}
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{
		ID: "conTexto", Tipo: tipoForma, Fija: true, RecortadaConTexto: true,
		Rect: Rect{20, 260, 120, 380}, Entera: &entera, Relleno: "#ff0000",
	}))
	m := x.con("conTexto")
	opts := x.opciones()
	if !slices.Contains(opts, x.p.t("pdf.objects.textClipNote")) ||
		!slices.Contains(opts, "Opacidad (%)") ||
		!slices.Contains(opts, "Recortar") {
		t.Errorf("faltan controles en recortado con texto: %q", opts)
	}
	for _, prohibido := range []string{"Quitar recorte", "Quitar", "Sustituir…", "Girar 90° a la derecha", "Traer al frente", "Color de relleno", x.p.t("pdf.objects.editPoints")} {
		if slices.Contains(opts, prohibido) {
			t.Errorf("recortado con texto ofrece %q: %q", prohibido, opts)
		}
	}
	if !m.fijo() {
		t.Error("recortado con texto no está fijo fuera del recorte")
	}
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("Supr borró un objeto recortado con texto: %v", cambio)
	}

	// Opacidad.
	campoOp := unoDe(t, x.h().marco.opciones, func(e *ui.Entrada) bool { return e.Rotulo == "Opacidad (%)" })
	campoOp.PonerTexto("60")
	campoOp.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	x.esCambio(`{"opacidad":0.6}`, "conTexto")

	// Estrechar recorte (acotado a o.Rect, nunca o.Entera ni «Quitar recorte»).
	x.con()
	x.con("conTexto")
	pulsarOpcion(t, x.h().marco, "Recortar")
	m = x.h().marco
	if !x.p.objetos.recortando || m.fijo() || m.entera == nil || *m.entera != (Rect{20, 260, 120, 380}) {
		t.Fatalf("estado de recorte inválido: recortando=%v fijo=%v entera=%v", x.p.objetos.recortando, m.fijo(), m.entera)
	}
	if got := strings.Join(x.opciones(), "|"); got != "Recortar|"+x.p.t("pdf.objects.textClipNote") {
		t.Errorf("recortando con texto se ofrece %q", got)
	}
	// Supr tampoco borra mientras se recorta.
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("Supr borró mientras recortaba: %v", cambio)
	}
	// Estrechar el lado derecho en 20 pt.
	m.llevar(5, -20, 0)
	m.guardar(false)
	x.esCambio(`{"recorte":[20,260,100,380]}`, "conTexto")

	// De extremo a extremo con el motor real sobre una forma recortada con texto (`7 Tr`).
	flujo := `q BT /F1 40 Tf 7 Tr 10 110 Td (A) Tj ET 1 0 0 rg 0 0 120 120 re f Q`
	raw := pdftest.Minimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(flujo), flujo),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	})
	p, _, caja, listo := abrirLasFormas(t, raw)
	if len(p.objetos.de[0]) != 1 || !p.objetos.de[0][0].Fija || !p.objetos.de[0][0].RecortadaConTexto {
		t.Fatalf("objeto recortado con texto = %+v", p.objetos.de[0])
	}
	antes := p.objetos.de[0][0].Rect
	p.elegirObjetos(&p.objetos, elegidos{pagina: 0, ids: []string{p.objetos.de[0][0].ID}})
	campo := unoDe(t, p.hojas[0].marco.opciones, func(e *ui.Entrada) bool { return e.Rotulo == "Opacidad (%)" })
	campo.PonerTexto("50")
	campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	trasGuardar(t, p, caja, listo, 1)
	if o := p.objetos.de[0][0]; o.Opacidad == nil || !casiIgual(*o.Opacidad, 0.5) || !o.RecortadaConTexto {
		t.Fatalf("tras cambiar opacidad = %+v", o)
	}
	pulsarOpcion(t, p.hojas[0].marco, "Recortar")
	p.hojas[0].marco.llevar(5, -20, 0)
	p.hojas[0].marco.guardar(false)
	trasGuardar(t, p, caja, listo, 2)
	if o := p.objetos.de[0][0]; !casiRect(o.Rect, Rect{antes[0], antes[1], antes[2] - 20, antes[3]}) || !o.RecortadaConTexto {
		t.Fatalf("tras estrechar recorte = %+v (antes %v)", o, antes)
	}
}
