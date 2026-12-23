// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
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
	const mover = "Girar 90° a la izquierda|Girar 90° a la derecha|Voltear horizontalmente|Voltear verticalmente|Traer al frente|Enviar al fondo|Alinear|"
	const enTodas = "|En todas las páginas donde está en el mismo sitio"
	for _, y := range []struct{ ids, quiero string }{
		{"cuadro", "Color de relleno: Sin relleno|Color de línea|Grosor de línea 1|" + mover + "Quitar" + enTodas},
		{"celda", "Color de relleno|Color de línea: Sin línea|" + mover + "Quitar" + enTodas},
		{"dos", "Color de relleno|Sin relleno|Color de línea|Sin línea|Grosor de línea 1|" + mover + "Quitar" + enTodas},
		{"dos celda", "Color de relleno|Color de línea|Sin línea|Grosor de línea 1|" + mover + "Quitar" + enTodas},
		{"celda fondo", "Color de relleno: Varios colores|Color de línea: Sin línea|" + mover + "Quitar" + enTodas},
		{"degradado", "Degradado|" + mover + "Quitar" + enTodas},
		{"fija", "Color de relleno|Color de línea: Sin línea|Solo se puede quitar o cambiar de color: está recortado con letras o su página está dañada.|Quitar" + enTodas},
		{"foto", mover + "Sustituir…|Quitar"},
		{"foto degradado", mover + "Quitar" + enTodas},
		{"foto foto2", mover + "Quitar"},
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
	grosor := campoDe(t, x.h().marco.opciones)
	for texto, quiero := range map[string]string{"2,5": `{"grosor":2.5}`, "0.1": `{"grosor":0.1}`} {
		grosor.PonerTexto(texto)
		grosor.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		x.esCambio(quiero, "cuadro")
		x.con()
		x.con("cuadro")
		grosor = campoDe(t, x.h().marco.opciones)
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
	p.elegirObjetos(&p.objetos, elegidos{0, []string{p.objetos.de[0][laFoto].ID}})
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
