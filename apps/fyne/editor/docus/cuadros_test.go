// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

const cuadroDePrueba = `<div data-marco="" style="float:right;width:240px;margin-left:16px;margin-bottom:8px;border:1px solid #64748b;padding:8px 10px;">`

// TestElTextoRodeaElCuadro: el cuadro va en su caja, a la derecha, y no ocupa: el párrafo de debajo
// empieza a su altura, con las líneas cortadas a su izquierda hasta que se acaba.
func TestElTextoRodeaElCuadro(t *testing.T) {
	f := folioCon(t, `<p>antes</p>`+cuadroDePrueba+`<p>uno</p><p>dos</p></div><p>`+strings.Repeat("palabra ", 150)+`</p>`)
	q := f.cajas[1].recuadro
	if q == nil || q != f.cajas[2].recuadro || f.cajas[3].recuadro != nil {
		t.Fatal("los dos párrafos del cuadro comparten su caja, y el de fuera no la lleva")
	}
	ancho := f.cajas[3].ancho
	if abs(q.x+q.ancho-ancho) > .01 || q.ancho != 240 {
		t.Errorf("la caja va de %g a %g y el texto mide %g", q.x, q.x+q.ancho, ancho)
	}
	if c := f.cajas[1]; abs(c.izq-(q.x+11)) > .01 || abs(c.y-(q.y+9)) > .01 || c.ancho != 240-22 {
		t.Errorf("el primero está en %g,%g y mide %g; la caja, en %g,%g", c.izq, c.y, c.ancho, q.x, q.y)
	}
	if ult := f.cajas[2]; abs(ult.y+ult.alto+9-(q.y+q.alto)) > .01 {
		t.Errorf("el último acaba en %g y la caja en %g", ult.y+ult.alto, q.y+q.alto)
	}
	p := f.cajas[3]
	if abs(p.y-q.y) > .01 {
		t.Errorf("el párrafo empieza en %g y el cuadro en %g", p.y, q.y)
	}
	for i, l := range p.lineas {
		u := l.piezas[len(l.piezas)-1]
		fin := p.izq + l.x0 + u.x + u.ancho
		if al := p.y + l.y; al < q.y+q.alto+8 && fin > q.x-16+8 {
			t.Errorf("la línea %d pisa el cuadro: acaba en %g y él empieza en %g", i, fin, q.x)
		}
	}
	if u := p.lineas[len(p.lineas)-2].piezas; u[len(u)-1].x+u[len(u)-1].ancho < q.x {
		t.Error("por debajo del cuadro las líneas vuelven a su ancho")
	}
}

// TestElClicEnUnCuadro: dentro de la caja se escribe en ella, también en su relleno; a su lado, en el
// párrafo que la rodea.
func TestElClicEnUnCuadro(t *testing.T) {
	f := folioCon(t, cuadroDePrueba+`<p>uno</p><p>dos</p></div><p>fuera</p><p>otro</p>`)
	q := f.cajas[0].recuadro
	for _, c := range []struct {
		que  string
		x, y float32
		b    int
	}{
		{"el primero", q.x + 20, q.y + 15, 0},
		{"el relleno de abajo", q.x + 20, q.y + q.alto - 2, 1},
		{"a su izquierda", 10, q.y + 5, 2},
		{"debajo", q.x + 20, q.y + q.alto + 60, 3},
	} {
		if got := f.enMaqueta(c.x, c.y).b; got != c.b {
			t.Errorf("%s: el bloque %d, y se esperaba el %d", c.que, got, c.b)
		}
	}
}

// TestElCuadroPorPaginas: los mismos repartos que la web: el cuadro no se parte, y al bajar se lleva el
// texto que lo rodea.
func TestElCuadroPorPaginas(t *testing.T) {
	alto := cuadroDePrueba + strings.Repeat(`<p>dentro</p>`, 8) + `</div>`
	centrado := strings.ReplaceAll(strings.ReplaceAll(alto, "float:right;", ""), "margin-left:16px;", "margin-left:auto;margin-right:auto;")
	for _, c := range []struct {
		que, html string
		primero   int // el primer bloque del cuadro
		conel     int // los que bajan con él
	}{
		{"a la derecha", parrafos(26) + alto + parrafos(10), 26, 1},
		{"dos seguidos", parrafos(26) + alto + strings.Replace(alto, "right", "left", 1) + parrafos(10), 26, 9},
		{"centrado", parrafos(26) + centrado + parrafos(10), 26, 1},
	} {
		f := folioCon(t, c.html)
		m := f.pagina.margenes()
		q := f.cajas[c.primero].recuadro
		h := &f.hojas[f.hojaEn(q.y)]
		if y := float64(q.y + m[0]); f.hojaEn(q.y) != 1 || y < h.Y+h.Arriba-.01 || y+float64(q.alto) > h.Y+h.Alto-h.Abajo {
			t.Errorf("%s: el cuadro va de %g a %g en la página %d", c.que, y, y+float64(q.alto), f.hojaEn(q.y)+1)
		}
		for i := c.primero; i < c.primero+8+c.conel; i++ {
			if f.hojaEn(f.cajas[i].y) != 1 {
				t.Errorf("%s: el bloque %d se queda en la página %d", c.que, i, f.hojaEn(f.cajas[i].y)+1)
			}
		}
		if dentro := f.cajas[c.primero]; abs(dentro.y-(q.y+9)) > .01 {
			t.Errorf("%s: su texto no baja con la caja: %g y %g", c.que, dentro.y, q.y)
		}
		if f.hojaEn(f.cajas[c.primero-1].y) != 0 {
			t.Errorf("%s: el párrafo de delante se queda en la primera", c.que)
		}
	}
}

// TestLasOrdenesDelCuadro: del botón a deshacer, con el cursor donde toca.
func TestLasOrdenesDelCuadro(t *testing.T) {
	f := folioCon(t, `<p>hola</p>`)
	f.mover(punto{0, 2}, false)
	f.Mandar(editor.InsertarCuadroTexto, "")
	f.escribir("nota")
	if got := f.Serializar(); got != cuadroDePrueba+`<p>nota</p></div><p>hola</p>` {
		t.Fatalf("insertar y escribir: %s", got)
	}
	if q := f.Formato().Cuadro; q != (editor.CuadroTexto{Lado: "right", Ancho: 240, Borde: "#64748b"}) {
		t.Errorf("el formato: %+v", q)
	}
	f.Mandar(editor.LadoDeCuadro, "center")
	f.Mandar(editor.AnchoDeCuadro, "300")
	f.Mandar(editor.FondoDeCuadro, "#FEF08A")
	f.Mandar(editor.BordeDeCuadro, "transparent")
	if got := f.Serializar(); got != `<div data-marco="" style="width:300px;margin-left:auto;margin-right:auto;margin-bottom:8px;padding:8px 10px;background-color:#FEF08A;"><p>nota</p></div><p>hola</p>` {
		t.Errorf("cambiarlo: %s", got)
	}
	pasos := len(f.hist.atras)
	f.Mandar(editor.AnchoDeCuadro, "7")
	if len(f.hist.atras) != pasos {
		t.Error("un ancho que no vale no deja paso que deshacer")
	}
	f.Mandar(editor.QuitarCuadroTexto, "")
	if got := f.Serializar(); got != `<p>nota</p><p>hola</p>` || f.cur != (punto{0, 4}) {
		t.Errorf("quitarlo: %s, con el cursor en %v", got, f.cur)
	}
	for len(f.hist.atras) > 0 {
		f.deshacer()
	}
	if got := f.Serializar(); got != `<p>hola</p>` {
		t.Errorf("deshacer todo: %s", got)
	}
}

// TestLasFlechasEntranYSalenDelCuadro: arriba y abajo cruzan su borde.
func TestLasFlechasEntranYSalenDelCuadro(t *testing.T) {
	centrado := `<div data-marco="" style="width:300px;margin-left:auto;margin-right:auto;border:1px solid #64748b;padding:8px 10px;">`
	f := folioCon(t, `<p>arriba</p>`+centrado+`<p>uno</p><p>dos</p></div><p>abajo</p>`)
	f.mover(punto{0, 1}, false)
	visto := make([]int, 0, 4)
	for range 4 {
		visto = append(visto, f.cur.b)
		f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	}
	if visto[0] != 0 || !slices.Contains(visto, 1) || visto[3] != 3 {
		t.Errorf("bajando: %v", visto)
	}
	visto = visto[:0]
	for range 4 {
		visto = append(visto, f.cur.b)
		f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	}
	if visto[3] != 0 {
		t.Errorf("subiendo: %v", visto)
	}
}

// TestLasFlechasCruzanElMargen: el hueco entre dos párrafos no devuelve el cursor al renglón del que
// sale, y en el primero ↑ va al principio.
func TestLasFlechasCruzanElMargen(t *testing.T) {
	f := folioCon(t, `<p>uno</p><h1>Dos</h1><hr><p>tres</p>`)
	f.mover(punto{3, 1}, false)
	visto := make([]int, 0, 3)
	for range 3 {
		visto = append(visto, f.cur.b)
		f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	}
	if !slices.Equal(visto, []int{3, 1, 0}) || f.cur != (punto{0, 0}) {
		t.Errorf("subiendo: %v, y acaba en %v", visto, f.cur)
	}
}

// TestUnCuadroBajadoDejaEnteroLoDeEncima: el margen de encima lo baja a él, no estrecha los renglones de
// antes; y al cambiar de página, su párrafo y él siguen a la misma distancia.
//
// VISTO EN ROJO: con el margen entero en el hueco, el primer renglón ya se cortaba a su lado.
func TestUnCuadroBajadoDejaEnteroLoDeEncima(t *testing.T) {
	const bajado = `<div data-marco="" style="float:right;width:240px;margin-left:16px;margin-right:60px;margin-top:100px;"><p>uno</p></div>`
	f := folioCon(t, bajado+`<p>`+strings.Repeat("palabra ", 150)+`</p>`)
	q, p := f.cajas[0].recuadro, f.cajas[1]
	if abs(q.y-p.y-100) > .01 || abs(q.x+q.ancho+60-p.ancho) > .01 {
		t.Fatalf("el cuadro va en %g,%g y mide %g; el párrafo, en %g y mide %g", q.x, q.y, q.ancho, p.y, p.ancho)
	}
	anchas, estrechas := 0, 0
	for i, l := range p.lineas[:len(p.lineas)-1] {
		u := l.piezas[len(l.piezas)-1]
		fin, al := p.izq+l.x0+u.x+u.ancho, p.y+l.y
		switch {
		case al+l.alto <= q.y-16:
			anchas++
			if fin < q.x {
				t.Errorf("la línea %d, encima del cuadro, se corta en %g", i, fin)
			}
		case al+l.alto > q.y && al < q.y+q.alto:
			estrechas++
			if fin > q.x-16+8 {
				t.Errorf("la línea %d pisa el cuadro: acaba en %g y él empieza en %g", i, fin, q.x)
			}
		}
	}
	if anchas < 2 || estrechas < 1 {
		t.Fatalf("%d renglones encima y %d a su lado", anchas, estrechas)
	}
	f = folioCon(t, strings.Repeat(`<p>relleno</p>`, 34)+bajado+`<p>`+strings.Repeat("palabra ", 60)+`</p>`)
	n := len(f.cajas)
	q, p = f.cajas[n-2].recuadro, f.cajas[n-1]
	if len(f.hojas) != 2 || p.y < float32(f.hojas[1].Y) || abs(q.y-p.y-100) > 1 {
		t.Errorf("en %d páginas, el párrafo va en %g y el cuadro en %g", len(f.hojas), p.y, q.y)
	}
}

// TestArrastrarUnCuadro: por su tirador, a cualquier punto; en un solo paso de deshacer.
func TestArrastrarUnCuadro(t *testing.T) {
	largo := `<p>` + strings.Repeat("palabra ", 80) + `</p>`
	f := folioCon(t, cuadroDePrueba+`<p>nota</p></div>`+largo+largo)
	antes := f.Serializar()
	f.mover(punto{0, 2}, false)
	f.pag.FocusGained()
	arrastrar := func(x, y float32) {
		t.Helper()
		q := f.cajas[f.cur.b].recuadro
		ox, oy := f.pag.origen()
		de := fyne.NewPos(ox+q.x+q.ancho/2, oy+q.y)
		f.pag.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: de}, Button: desktop.MouseButtonPrimary})
		a := fyne.NewPos(de.X+x-q.x, de.Y+y-q.y)
		f.pag.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: a, AbsolutePosition: a}, Dragged: fyne.NewDelta(a.X-de.X, a.Y-de.Y)})
		f.pag.DragEnd()
	}
	en := func(que string, x, y float32) {
		t.Helper()
		if q := f.cajas[f.cur.b].recuadro; abs(q.x-x) > 1 || abs(q.y-y) > 1 {
			t.Errorf("%s: está en %g,%g y se soltó en %g,%g\n%s", que, q.x, q.y, x, y, f.Serializar())
		}
	}
	pasos := len(f.hist.atras)
	y := f.cajas[2].y + 50
	arrastrar(40, y)
	en("junto al segundo párrafo", 40, y)
	if got := f.Serializar(); !strings.HasPrefix(got, largo+`<div data-marco="" style="float:left;width:240px;margin-left:40px;margin-right:16px;margin-top:`) {
		t.Errorf("queda %s", got)
	}
	if len(f.hist.atras) != pasos+1 || f.cur.p != 2 || f.bloques[f.cur.b].Marco == nil {
		t.Errorf("%d pasos y el cursor en %v", len(f.hist.atras)-pasos, f.cur)
	}
	arrastrar(300, f.cajas[0].y+3) // hacia la derecha y pegado al principio
	en("junto al primero", 300, f.cajas[1].y)
	f.deshacer()
	f.deshacer()
	if got := f.Serializar(); got != antes {
		t.Errorf("deshacerlo: %s", got)
	}
	// Una pulsación en el tirador no lo mueve.
	f.mover(punto{0, 2}, false)
	arrastrar(f.cajas[0].recuadro.x, f.cajas[0].recuadro.y)
	if got := f.Serializar(); got != antes {
		t.Errorf("sin moverlo: %s", got)
	}
}

// TestUnCuadroCambiaDePaginaConSuParrafo: si el que lo rodea no cabe en lo que queda, se van los dos.
//
// VISTO EN ROJO: el cuadro, que sí cabía, se quedaba solo al pie de la primera página.
func TestUnCuadroCambiaDePaginaConSuParrafo(t *testing.T) {
	f := folioCon(t, strings.Repeat(`<p>relleno</p>`, 24)+cuadroDePrueba+`<p>nota</p></div><p>`+strings.Repeat("palabra ", 150)+`</p>`)
	n := len(f.cajas)
	q, p := f.cajas[n-2].recuadro, f.cajas[n-1]
	if len(f.hojas) != 2 || p.y < f.hojas[1].desde || abs(q.y-p.y) > 1 {
		t.Errorf("en %d páginas, el párrafo va en %g y el cuadro en %g", len(f.hojas), p.y, q.y)
	}
}
