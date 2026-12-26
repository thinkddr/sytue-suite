// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enTelefono monta un lienzo en un Android de 360 con el dedo puesto. `escribir` teclea en la
// barra y le quita el foco, que es lo que hace Fyne en el teléfono en cuanto se toca fuera y
// antes de avisar del toque.
func enTelefono(t *testing.T) (c *Lienzo, w fyne.Window, escribir func(string)) {
	t.Helper()
	sinPreferencias(t)
	t.Cleanup(ui.TactilDePrueba(true))
	c = lienzoTraducido(t)
	w = test.NewTempWindow(t, c)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(360, 740))
	return c, w, func(s string) {
		w.Canvas().Focus(c.Barra.ed)
		for _, r := range s {
			c.Barra.ed.TypedRune(r)
		}
		w.Canvas().Unfocus()
	}
}

// TestLaBarraSigueEnEdicionAlTocarFuera: con algo escrito, la ✓, la ✕ y la lista de funciones
// siguen ahí cuando el toque le quita el foco al campo, y se van al usarlas.
//
// EN ROJO (deducido leyendo, sin ejecutar) con `enfocado = f` en el aviso de foco: las dos se
// escondían antes de que llegara la pulsación, y Fyne no se la da a lo que ya no se ve.
func TestLaBarraSigueEnEdicionAlTocarFuera(t *testing.T) {
	c, _, escribir := enTelefono(t)
	b := c.Barra
	escribir("=SU")
	if !b.confirmar.Visible() || !b.cancelar.Visible() {
		t.Fatalf("sin foco y con «=SU» sin guardar: ✓ %v, ✕ %v", b.confirmar.Visible(), b.cancelar.Visible())
	}
	if !c.sug.Visible() {
		t.Error("la lista de funciones se cierra al ir a tocarla")
	}
	test.Tap(b.cancelar)
	if b.cancelar.Visible() || b.ed.Texto() != "" {
		t.Errorf("tras la ✕ quedan los botones (%v) o el texto %q", b.cancelar.Visible(), b.ed.Texto())
	}
	escribir("=1+2")
	test.Tap(b.confirmar)
	if got := c.Rejilla.L.Crudo(0, 0); got != "=1+2" || b.confirmar.Visible() {
		t.Errorf("tras la ✓, A1 es %q y los botones siguen: %v", got, b.confirmar.Visible())
	}
}

// TestLoAMediasSeGuardaAlTocarLaHoja: sin fórmula que señalar, tocar otra celda —o la misma—
// guarda lo escrito donde se escribía, y abrir la celda lo encuentra dentro.
//
// EN ROJO sin guardarBarra en `Tapped` y en `Editar`: la misma celda se abría con lo de antes.
func TestLoAMediasSeGuardaAlTocarLaHoja(t *testing.T) {
	c, _, escribir := enTelefono(t)
	r, v := c.Rejilla, c.Rejilla.vista()
	tocar := func(col, fila int) {
		r.Tapped(&fyne.PointEvent{Position: fyne.NewPos(v.x(col)+AnchoCelda/2, v.y(fila)+AltoCelda/2)})
	}
	escribir("uno")
	tocar(1, 1)
	if a, b := r.L.Crudo(0, 0), r.L.Crudo(1, 1); a != "uno" || b != "" || c.Barra.confirmar.Visible() {
		t.Errorf("tras tocar B2, A1 es %q, B2 %q y los botones siguen: %v", a, b, c.Barra.confirmar.Visible())
	}
	escribir("dos")
	tocar(1, 1)
	if got := r.L.Crudo(1, 1); got != "dos" || c.Barra.confirmar.Visible() {
		t.Errorf("tras tocar la misma celda, B2 es %q y los botones siguen: %v", got, c.Barra.confirmar.Visible())
	}
	escribir("tres")
	r.Editar("")
	if got := r.ed.Texto(); got != r.L.Edicion(1, 1) || !strings.HasSuffix(got, "tres") {
		t.Errorf("la celda se abre con %q", got)
	}
}

// TestTocarUnaCeldaConLaFormulaAMediasLaSenala: con «=» en la barra, tocar B2 escribe B2.
//
// EN ROJO (deducido leyendo, sin ejecutar) sin señalar en `Tapped`: en el teléfono no hay
// `MouseDown`, y tocar la celda la seleccionaba y se perdía la fórmula.
func TestTocarUnaCeldaConLaFormulaAMediasLaSenala(t *testing.T) {
	c, w, escribir := enTelefono(t)
	escribir("=")
	v := c.Rejilla.vista()
	c.Rejilla.Tapped(&fyne.PointEvent{Position: fyne.NewPos(v.x(1)+AnchoCelda/2, v.y(1)+AltoCelda/2)})
	if got := c.Barra.ed.Texto(); got != "=B2" {
		t.Errorf("la barra dice %q", got)
	}
	if w.Canvas().Focused() != c.Barra.ed {
		t.Error("el foco no vuelve a la fórmula")
	}
}

// TestLaListaDeFuncionesCabeYCorreConElDedo: filas de 44, sin salirse por la derecha de un
// Android de 360, y lo que no cabe se alcanza arrastrando.
//
// EN ROJO (deducido leyendo, sin ejecutar) con las filas de 24, la lista colocada en la X de
// su celda y sin `Dragged`.
func TestLaListaDeFuncionesCabeYCorreConElDedo(t *testing.T) {
	c, w, escribir := enTelefono(t)
	escribir("=S")
	if len(c.sug.items) < 6 {
		t.Fatalf("«=S» propone %d funciones: la prueba no mira lo que cree", len(c.sug.items))
	}
	if h := c.sug.altoFila(); h < ui.SueloTactilBarra {
		t.Errorf("cada fila mide %v", h)
	}
	if fin := c.sug.Position().X + c.sug.Size().Width; c.sug.Position().X < 0 || fin > c.Size().Width {
		t.Errorf("la lista va de %v a %v en %v de pantalla", c.sug.Position().X, fin, c.Size().Width)
	}
	c.sug.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -ui.SueloTactilBarra)})
	if c.sug.desY != ui.SueloTactilBarra {
		t.Errorf("arrastrar una fila deja la lista en %v", c.sug.desY)
	}
	c.sug.DragEnd()
	if w.Canvas().Focused() != c.Barra.ed {
		t.Error("tras correr la lista, el foco no vuelve a la fórmula")
	}
	if c.sug.desY != ui.SueloTactilBarra {
		t.Errorf("devolver el foco sube la lista a %v", c.sug.desY)
	}
}

// TestLaBarraDesplegadaAlineaSuPrimeraFila: el cuadro de nombres y el ▾ de 44, a la misma
// altura, y el campo entero dentro de la barra.
//
// EN ROJO (deducido leyendo, sin ejecutar) con cada pieza bajo el `py-1`: el ▾ quedaba 10 px
// más abajo.
func TestLaBarraDesplegadaAlineaSuPrimeraFila(t *testing.T) {
	c, _, _ := enTelefono(t)
	b := c.Barra
	b.Desplegar(true)
	medio := func(o fyne.CanvasObject) float64 { return float64(o.Position().Y + o.Size().Height/2) }
	if a, z := medio(b.rend.refCaja), medio(b.boton); math.Abs(a-z) > 0.5 {
		t.Errorf("el cuadro de nombres está a %v y el ▾ a %v", a, z)
	}
	if fin := b.rend.campo.Position().Y + b.rend.campo.Size().Height; fin > b.Size().Height {
		t.Errorf("el campo acaba en %v y la barra en %v", fin, b.Size().Height)
	}
}

// TestLasFilasYLasHojasLleganA44ConElDedo: el desplegable del filtro y la pestaña de una hoja
// de nombre corto. Con el ratón, como estaban.
//
// EN ROJO (deducido leyendo, sin ejecutar) con el alto de su texto en la fila y el ancho del
// suyo en la pestaña.
func TestLasFilasYLasHojasLleganA44ConElDedo(t *testing.T) {
	medir := func() (fila, hoja float32) {
		return filaFiltro("Norte", true, func(bool) {}).MinSize().Height, MedidaPestanaHoja("Q1", false).Width
	}
	if fila, hoja := medir(); fila >= ui.SueloTactilBarra || hoja >= ui.SueloTactilBarra {
		t.Errorf("con el ratón, la fila mide %v y la pestaña %v", fila, hoja)
	}
	t.Cleanup(ui.TactilDePrueba(true))
	if fila, hoja := medir(); fila < ui.SueloTactilBarra || hoja < ui.SueloTactilBarra {
		t.Errorf("con el dedo, la fila mide %v y la pestaña %v", fila, hoja)
	}
}

// TestLaListaDeLaSegmentacionCorreConElDedo: arrastrar dentro de la lista la desplaza —también
// si el dedo acaba en la cabecera— y no mueve la tarjeta.
//
// EN ROJO (deducido leyendo, sin ejecutar) con `Dragged` solo para la cabecera: de quince
// valores se alcanzaban once.
func TestLaListaDeLaSegmentacionCorreConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	celdas := make([]string, 0, 15)
	for i := 1; i <= 15; i++ {
		celdas = append(celdas, fmt.Sprintf(`"A%d":"V%02d"`, i+1, i))
	}
	c := lienzoDePrueba()
	if !c.Cargar(`{"active":0,"sheets":[{"name":"Hoja1","cells":{"A1":"Zona",` + strings.Join(celdas, ",") +
		`},"autofilter":{"row":0,"c1":0,"c2":0,"excl":{"0":["V12"]}},"slicers":[{"id":"s1","col":0,"x":20,"y":20}]}]}`) {
		t.Fatal("no se abrió el libro de quince valores")
	}
	tarjeta := nuevaTarjetaSegmentacion(c, "s1")
	tarjeta.Resize(tarjeta.MinSize())
	antes := c.Serializar()
	for _, y := range []float32{altoCabeceraTarjeta + 20, -5} {
		tarjeta.Dragged(&fyne.DragEvent{Position: fyne.NewPos(40, y), Dragged: fyne.NewDelta(0, -30)})
	}
	if tarjeta.desY != 60 {
		t.Errorf("arrastrar 60 deja la lista en %v", tarjeta.desY)
	}
	tarjeta.DragEnd()
	if tarjeta.corriendo || c.Serializar() != antes {
		t.Error("correr la lista ha movido la tarjeta")
	}
}

// TestElEditorDelGraficoLlegaA44ConElDedo: sus campos, sus botones, la muestra de cada serie y
// las dos casillas de su fila, que van seguidas y por eso cada una tiene su caja.
//
// ROJO DEDUCIDO sin el suelo de cada pieza: campos de 24, muestras de 20 y casillas de 16.
func TestElEditorDelGraficoLlegaA44ConElDedo(t *testing.T) {
	conModo(t, "claro")
	t.Cleanup(ui.TactilDePrueba(true))
	c := lienzoDePrueba()
	if !c.Cargar(libroConGrafico) {
		t.Fatal("no se abrió el libro")
	}
	g, _ := nuevaTarjetaGrafico(c, "g1").grafico()
	ed := nuevoEditorGrafico(c, g, []string{"Ventas", "Coste"}, func(map[string]any) {}, func() {})
	ed.e.tipo, ed.e.apilado = "combo", false // las dos casillas por serie
	ed.rehacer()
	_, x := pintaEditor(t, ed)
	if len(x.muestras) != 2 || len(x.casillas) < 4 || len(x.botones) != 2 || len(x.entradas) == 0 || len(x.selectores) == 0 {
		t.Fatalf("hay %d muestras, %d casillas, %d botones, %d campos y %d selectores: la prueba no mira lo que cree",
			len(x.muestras), len(x.casillas), len(x.botones), len(x.entradas), len(x.selectores))
	}
	mira := func(que string, o fyne.CanvasObject) {
		t.Helper()
		if s := o.Size(); s.Width < ui.SueloTactilBarra || s.Height < ui.SueloTactilBarra {
			t.Errorf("%s mide %v", que, s)
		}
	}
	for _, o := range x.muestras {
		mira("la muestra de una serie", o)
	}
	for _, o := range x.casillas {
		mira("la casilla «"+o.Etiqueta+"»", o)
	}
	for _, o := range x.botones {
		mira("el botón «"+o.Texto+"»", o)
	}
	for _, o := range x.entradas {
		mira("un campo", o)
	}
	for _, o := range x.selectores {
		mira("un selector", o)
	}
}
