// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// elMenuMas abre «Más» y da lo que ofrece y, de ello, lo que se puede, en su orden.
func elMenuMas(t *testing.T, opciones fyne.CanvasObject, w fyne.Window) (map[string]*ui.ElementoMenu, []string) {
	t.Helper()
	accionDe(t, opciones, "Más").AlPulsar()
	todosEllos, activos := map[string]*ui.ElementoMenu{}, []string{}
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok {
			if todosEllos[e.Texto] = e; !e.Inerte {
				activos = append(activos, e.Texto)
			}
		}
	})
	return todosEllos, activos
}

// elegirPuestos elige esos textos de la primera página, en ese orden.
func elegirPuestos(p *Pantalla, ks ...int) {
	e := elegidos{pagina: 0}
	for _, k := range ks {
		e.ids = append(e.ids, p.bloques.de[0][k].ID)
	}
	p.elegirTextos(e)
}

func textosElegidos(p *Pantalla) (out []string) {
	suyos, _ := p.bloques.ahora(p.bloques.elegidas)
	for _, x := range suyos {
		out = append(out, x.Texto)
	}
	return out
}

func TestLoQueCabeHacerConLosTextos(t *testing.T) {
	uno := TextoPuesto{letra: letra{Tamano: 10}, Alto: 11.5, Interlineado: 12}
	dos, suelto, otro := uno, uno, uno
	dos.Alto, dos.Cadena = 23.5, "3"
	suelto.SoloMover = "letras"
	for _, c := range []struct {
		nombre string
		de     []TextoPuesto
		quiero string
	}{
		{"uno de un renglón", []TextoPuesto{uno}, "trazar"},
		{"uno enlazado de dos", []TextoPuesto{dos}, "partir soltar trazar"},
		{"dos", []TextoPuesto{uno, otro}, "enlazar trazar unir"},
		{"dos, y el primero de dos renglones", []TextoPuesto{dos, uno}, "enlazar soltar trazar unir"},
		{"uno que no se puede reescribir", []TextoPuesto{uno, suelto}, "trazar unir"},
	} {
		var hay []string
		for que, si := range loQueCabe(c.de) {
			if si {
				hay = append(hay, que)
			}
		}
		slices.Sort(hay)
		if got := strings.Join(hay, " "); got != c.quiero {
			t.Errorf("%s: %s, quiero %s", c.nombre, got, c.quiero)
		}
	}
}

func TestUnirYPartirTextos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	elegirPuestos(p, elSuelto, elDeDos)
	p.Trabajando = true
	accionDe(t, p.hojas[0].marco.opciones, "Más").AlPulsar()
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("mientras se guarda otra cosa, el menú se abre")
	}
	p.Trabajando = false
	menu, activos := elMenuMas(t, p.hojas[0].marco.opciones, w)
	if !slices.Equal(activos, []string{"Unir en un solo texto", "Encadenar textos", "Convertir en trazados"}) || len(menu) != 5 {
		t.Fatalf("de %d se pueden %q", len(menu), activos)
	}
	menu["Unir en un solo texto"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := textosElegidos(p); !slices.Equal(got, []string{"Madrid, 3 de mayo\nTotal: muy importante"}) || len(p.bloques.de[0]) != 5 {
		t.Fatalf("unidos: %q de %q", got, losTextos(p))
	}
	menu, _ = elMenuMas(t, p.hojas[0].marco.opciones, w)
	menu["Partir en varios textos"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 2)
	if got := textosElegidos(p); !slices.Equal(got, []string{"Madrid, 3 de mayo", "Total: muy importante"}) || len(p.bloques.de[0]) != 6 {
		t.Fatalf("partidos: %q de %q", got, losTextos(p))
	}
}

func TestEnlazarTextos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := func() *Hoja { return p.hojas[0] }
	if h().cadenas != nil {
		t.Fatal("sin enlazar ya se ven números")
	}
	// En el orden en que se eligen, y no en el de la página.
	elegirPuestos(p, elDeDos, elSuelto)
	menu, _ := elMenuMas(t, h().marco.opciones, w)
	menu["Encadenar textos"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := textosElegidos(p); !slices.Equal(got, []string{"Total: muy importante", "Madrid, 3 de mayo"}) {
		t.Errorf("quedan elegidos %q", got)
	}
	nombre := func(k int) string { return h().bloques[k].(*enlaceHoja).Nombre }
	if a, b, c := nombre(elSuelto), nombre(elDeDos), nombre(laLista); !strings.HasSuffix(a, "(2 de 2 de la cadena)") || !strings.HasSuffix(b, "(1 de 2 de la cadena)") || strings.Contains(c, "cadena") {
		t.Errorf("se anuncian %q, %q y %q", a, b, c)
	}
	otra := p.bloques.de[0][laLista]
	otra.Cadena, otra.Lugar = "otra", 1
	p.bloques.de[0][laLista] = otra
	if a := p.nombreDeTexto(p.bloques.de[0][elSuelto]); !strings.HasSuffix(a, "(2 de 2 de la cadena)") {
		t.Errorf("con otra cadena en la página se anuncia %q", a)
	}
	otra.Cadena, otra.Lugar = "", 0
	p.bloques.de[0][laLista] = otra
	r := test.WidgetRenderer(h().cadenas).(*cadenasRenderer)
	if r.numeros[0].Text != "2" || r.numeros[1].Text != "1" || !r.lineas[0].Hidden || r.lineas[1].Hidden {
		t.Errorf("los números son %q y %q", r.numeros[0].Text, r.numeros[1].Text)
	}
	// Se ven encima de las zonas y debajo del marco, y la línea va de donde acaba uno a donde
	// empieza el otro.
	zonas := h().yaPuestos(EditarTexto)
	if zonas[len(zonas)-1] != fyne.CanvasObject(h().cadenas) || len(h().yaPuestos(EditarImagenes)) != 0 {
		t.Error("los números no van con los textos")
	}
	uno, dos := p.bloques.de[0][elDeDos], p.bloques.de[0][elSuelto]
	cerca := func(a fyne.Position, q [2]float64) bool {
		d := a.SubtractXY(float32(q[0]*h().zoom), float32(q[1]*h().zoom))
		return d.X*d.X+d.Y*d.Y < 0.01
	}
	if l := r.lineas[1]; !cerca(l.Position1, uno.esquinas(h().pagina)[2]) || !cerca(l.Position2, dos.esquinas(h().pagina)[0]) {
		t.Errorf("la línea va de %v a %v", l.Position1, l.Position2)
	}
	// El número, fuera de la esquina por la que empieza.
	alto := r.chapas[0].Size().Height
	medio := r.chapas[0].Position().AddXY(r.chapas[0].Size().Width/2+0.35*alto, 0.85*alto)
	if !cerca(medio, dos.esquinas(h().pagina)[0]) {
		t.Errorf("el número está en %v", medio)
	}
	for giro, quiero := range map[float64]fyne.Delta{0: {DX: -1, DY: -1}, 90: {DX: 1, DY: -1}, 180: {DX: 1, DY: 1}} {
		if d := haciaFuera(giro); math.Abs(float64(d.DX-quiero.DX))+math.Abs(float64(d.DY-quiero.DY)) > 1e-6 {
			t.Errorf("girado %v se sale hacia %v", giro, d)
		}
	}
	if c, ok := r.chapas[0].FillColor.(color.NRGBA); !ok || c.A != 255 || r.numeros[0].Color == r.chapas[0].FillColor {
		t.Error("el número no se lee")
	}
	p.ponerZoom(2 * p.Zoom)
	r = test.WidgetRenderer(h().cadenas).(*cadenasRenderer)
	if l := r.lineas[1]; !cerca(l.Position1, uno.esquinas(h().pagina)[2]) {
		t.Errorf("con más zoom la línea sale de %v", l.Position1)
	}
	// Uno suelto deja al otro sin cadena.
	elegirPuestos(p, elSuelto)
	menu, activos := elMenuMas(t, h().marco.opciones, w)
	if !slices.Contains(activos, "Soltar de la cadena") {
		t.Fatalf("se puede %q", activos)
	}
	menu["Soltar de la cadena"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 2)
	if h().cadenas != nil {
		t.Error("siguen los números")
	}
}

func TestConvertirTextosEnTrazados(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	elegirPuestos(p, elSuelto)
	menu, _ := elMenuMas(t, p.hojas[0].marco.opciones, w)
	menu["Convertir en trazados"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := losTextos(p); len(got) != 5 || got[0] != "Total: muy importante" || len(p.bloques.elegidas.ids) != 0 || p.hojas[0].marco != nil {
		t.Errorf("quedan %q y elegidos %v", got, p.bloques.elegidas)
	}
}

func TestPartirPorElCursor(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	for _, en := range []int{0, len("Madrid, 3 de mayo")} {
		e.editor.PonerCursor(en)
		if menu, activos := elMenuMas(t, e.opciones, w); len(menu) != 1 || len(activos) != 0 {
			t.Errorf("en %d, de %d se puede %q", en, len(menu), activos)
		}
	}
	// Sin nada que guardar.
	e.editor.PonerCursor(len("Madrid,"))
	menu, _ := elMenuMas(t, e.opciones, w)
	menu["Partir por el cursor"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := textosElegidos(p); !slices.Equal(got, []string{"Madrid,", "3 de mayo"}) || p.escribe != nil {
		t.Fatalf("partido: %q", got)
	}
	// Con lo que se lleve escrito.
	e = abrirTexto(t, p, slices.Index(losTextos(p), "Total: muy importante"))
	e.editor.PonerTexto("Total: 30 euros")
	e.editor.PonerCursor(len("Total:"))
	menu, _ = elMenuMas(t, e.opciones, w)
	menu["Partir por el cursor"].Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 3)
	if got := textosElegidos(p); !slices.Equal(got, []string{"Total:", "30 euros"}) || p.escribe != nil {
		t.Errorf("partido: %q de %q", got, losTextos(p))
	}
}

func TestPartirSinPoderGuardar(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Madrid, mañana")
	e.editor.PonerCursor(3)
	caja.falla = errors.New("sin sitio")
	menu, _ := elMenuMas(t, e.opciones, w)
	menu["Partir por el cursor"].Tapped(nil)
	esperarQue(t, listo, "fallar", func() bool { return p.Error != "" && !p.Trabajando })
	if p.escribe != e || e.editor.Texto() != "Madrid, mañana" {
		t.Error("se ha perdido lo escrito")
	}
	// Y al guardarlo luego, no se parte.
	caja.falla, p.Error = nil, ""
	antes := caja.guardados.Load()
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, antes+1)
	if got := losTextos(p); len(got) != 6 || got[0] != "Madrid, mañana" {
		t.Errorf("quedan %q", got)
	}
}

// Si se sigue escribiendo mientras se guarda, no se parte por donde ya no es.
func TestPartirYSeguirEscribiendo(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	e.editor.PonerTexto("Madrid, mañana")
	e.editor.PonerCursor(len("Madrid,"))
	menu, _ := elMenuMas(t, e.opciones, w)
	menu["Partir por el cursor"].Tapped(nil)
	e.editor.PonerTexto("Madrid, pasado")
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := losTextos(p); p.escribe != e || e.editor.Texto() != "Madrid, pasado" || len(got) != 6 || got[0] != "Madrid, mañana" {
		t.Errorf("se escribe %q y hay %q", e.editor.Texto(), got)
	}
}

// Dos textos de páginas distintas se pueden seleccionar juntos y enlazar, sin ofrecer «Unir» ni «Alinear».
func TestEnlazarTextosEntrePaginas(t *testing.T) {
	p, w, caja, listo := abrirParaEscribir(t, paginasDeTexto(2, "texto"))
	esperarQue(t, listo, "leer la segunda página", func() bool { return len(p.bloques.de[1]) > 0 })
	h0, h1 := p.hojas[0], p.hojas[1]
	p.pulsarTexto(h0, p.bloques.de[0][0].ID, false)
	p.pulsarTexto(h1, p.bloques.de[1][0].ID, true)
	if !p.bloques.elegidas.enVarias() || h1.marco == nil || !h1.marco.quieto {
		t.Fatalf("entre páginas queda %+v, marco=%v", p.bloques.elegidas, h1.marco)
	}
	if accionCon(h1.marco.opciones, p.t("slides.arrange.align")) != nil {
		t.Error("con textos de páginas distintas se ofrece «Alinear»")
	}
	menu, activos := elMenuMas(t, h1.marco.opciones, w)
	if slices.Contains(activos, "Unir en un solo texto") || !slices.Contains(activos, "Encadenar textos") {
		t.Fatalf("entre páginas se puede %q", activos)
	}
	menu["Encadenar textos"].Tapped(nil)
	esperarQue(t, listo, "guardar enlace entre páginas", func() bool {
		return p.Error != "" || (caja.guardados.Load() == 1 && !p.Trabajando && p.bloques.alLeer == nil && p.bloques.de[0] != nil)
	})
	if p.Error != "" {
		t.Fatalf("falló enlazar entre páginas: %s (guardados=%d)", p.Error, caja.guardados.Load())
	}
	esperarQue(t, listo, "releer las dos páginas", func() bool { return len(p.bloques.de[0]) > 0 && len(p.bloques.de[1]) > 0 })
	b0, b1 := p.bloques.de[0][0], p.bloques.de[1][0]
	if b0.Cadena == "" || b1.Cadena != b0.Cadena || b0.Lugar != 1 || b1.Lugar != 2 || b1.PaginaCadena == nil || *b1.PaginaCadena != 0 {
		t.Fatalf("cadena entre páginas: p0=%+v p1=%+v", b0, b1)
	}
	if n0, n1 := p.nombreDeTexto(b0), p.nombreDeTexto(b1); !strings.HasSuffix(n0, "(1 de 2 de la cadena)") || !strings.HasSuffix(n1, "(2 de 2 de la cadena)") {
		t.Errorf("nombres entre páginas: %q y %q", n0, n1)
	}
	// Dos cadenas con el mismo ID local pero distinto origen no dibujan línea entre ellas.
	otroOrigen := 3
	p.bloques.de[1] = append(p.bloques.de[1], TextoPuesto{
		ID: "otra-cadena", Pagina: 1, Cadena: b1.Cadena, PaginaCadena: &otroOrigen, Lugar: 3,
		Rect: Rect{10, 10, 100, 30}, Ancho: 90, Alto: 20,
	})
	cad := p.cadenasDeLaHoja(h1)
	if cad == nil || cad.eslabones[0].sigue != -1 {
		t.Errorf("enlazó dos cadenas de distinto origen: %+v", cad)
	}
}

// El menú «Alinear» mueve los bloques elegidos (uno o varios), «Más» va antes de «Quitar» y la
// holgura con poco zoom evita abrir un texto nuevo al tocar unos píxeles debajo de un renglón fino.
func TestAlinearYHolguraDeTextos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := p.hojas[0]
	elegirPuestos(p, elSuelto, elDeDos)
	// Orden canónico: «Alinear» antes de «Más» y «Más» antes de «Quitar».
	var orden []string
	todos(h.marco.opciones, func(o fyne.CanvasObject) {
		if a, ok := o.(*Accion); ok && (a.Texto == p.t("slides.arrange.align") || a.Texto == p.t("ribbon.more") || a.Texto == p.t("pdf.edit.imageRemove")) {
			orden = append(orden, a.Texto)
		}
	})
	if !slices.Equal(orden, []string{p.t("slides.arrange.align"), p.t("ribbon.more"), p.t("pdf.edit.imageRemove")}) {
		t.Errorf("orden de botones %q, quería Alinear/Más/Quitar", orden)
	}
	// Centrar horizontalmente en la página (salto común -> un solo guardado).
	accionDe(t, h.marco.opciones, p.t("slides.arrange.align")).AlPulsar()
	var centrar *ui.ElementoMenu
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok && e.Texto == p.t("pdf.align.pageH") {
			centrar = e
		}
	})
	if centrar == nil {
		t.Fatalf("falta %q en el menú Alinear", p.t("pdf.align.pageH"))
	}
	antesX := p.bloques.de[0][elSuelto].Rect[0]
	centrar.Tapped(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if nuevoX := p.bloques.de[0][elSuelto].Rect[0]; math.Abs(nuevoX-antesX) < 5 {
		t.Errorf("centrar no movió el bloque: antes=%v después=%v", antesX, nuevoX)
	}
	// Alinear a la derecha dos bloques con distinto ancho (saltos distintos -> paso a paso).
	elegirPuestos(p, elSuelto, elDeDos)
	accionDe(t, p.hojas[0].marco.opciones, p.t("slides.arrange.align")).AlPulsar()
	var der *ui.ElementoMenu
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok && e.Texto == p.t("align.right") {
			der = e
		}
	})
	if der == nil {
		t.Fatalf("falta %q", p.t("align.right"))
	}
	der.Tapped(nil)
	esperarQue(t, listo, "alinear los dos", func() bool {
		return caja.guardados.Load() >= 2 && !p.Trabajando && p.bloques.alLeer == nil && len(p.bloques.elegidas.ids) == 2
	})
	b0, b1 := p.bloques.de[0][elSuelto], p.bloques.de[0][elDeDos]
	if math.Abs(b0.Rect[2]-b1.Rect[2]) > 2 {
		t.Errorf("alinear a la derecha dejó bordes %v y %v", b0.Rect[2], b1.Rect[2])
	}
	// Poco zoom: tocar unos píxeles por debajo de un renglón fino lo elige en vez de crear uno nuevo.
	p.elegirTextos(elegidos{})
	p.ponerZoom(0.5)
	h = p.hojas[0]
	c := RectEnSVG(h.pagina, p.bloques.de[0][elSuelto].Rect)
	debajo := [2]float64{c.X + c.Ancho/2, c.Y + c.Alto + 6} // 3 px debajo a zoom 0.5 (< holgura de 24 px)
	if p.textoEn(h.pagina, debajo) >= 0 {
		t.Fatal("el punto de prueba debería quedar fuera de la caja exacta")
	}
	pulsarEn(h, debajo, 0)
	if p.escribe != nil || len(p.bloques.elegidas.ids) != 1 || p.bloques.elegidas.ids[0] != p.bloques.de[0][elSuelto].ID {
		t.Errorf("con poco zoom tocar debajo abrió editor (%v) o eligió %+v", p.escribe != nil, p.bloques.elegidas)
	}
}
