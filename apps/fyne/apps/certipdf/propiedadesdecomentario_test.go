// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

var azul = &[3]float64{0, 0, 1}

// Qué se le cambia a cada uno y cómo se pide; `PropiedadesDeComentarios.test.tsx` mira lo mismo.
func TestQueSeCambiaDeCadaComentario(t *testing.T) {
	t.Parallel()
	caja, texto := AnotacionLeida{Tipo: "Square"}, AnotacionLeida{Tipo: "FreeText"}
	lapiz, linea := AnotacionLeida{Tipo: "Ink", Grosor: 3}, AnotacionLeida{Tipo: "Line", Grosor: 2}
	llena := caja
	llena.Relleno = azul
	for i, x := range []struct{ sale, quiero any }{
		{grosorMinimo(texto), 0.0},
		{grosorMinimo(caja), 0.1},
		{grosorMinimo(llena), 0.0},
		{grosorMinimo(lapiz), 0.1},
		{conGrosor(caja, 4), map[string]any{"borde": 4.0}},
		{conGrosor(texto, 0), map[string]any{"borde": 0.0}},
		{conGrosor(linea, 4), map[string]any{"grosor": 4.0}},
		{ponerLineaA(linea, conGuiones), map[string]any{"guiones": []float64{8, 4}}},
		{ponerLineaA(lapiz, conPuntos), map[string]any{"guiones": []float64{3, 6}}},
		{ponerLineaA(caja, seguida), map[string]any{"guiones": []float64{}, "nube": 0}},
		{ponerLineaA(caja, enNube), map[string]any{"guiones": []float64{}, "nube": 1}},
		{ponerLineaA(caja, conGuiones), map[string]any{"guiones": []float64{4, 2}, "nube": 0}},
		{lineaDe(linea), seguida},
		{lineaDe(AnotacionLeida{Grosor: 2, Guiones: []float64{8, 4}}), conGuiones},
		{lineaDe(AnotacionLeida{Grosor: 2, Guiones: []float64{3}}), conPuntos},
		{lineaDe(AnotacionLeida{Guiones: []float64{4, 2}}), conGuiones},
		{lineaDe(AnotacionLeida{Nube: 2, Guiones: []float64{4, 2}}), enNube},
		{opacidadDe(caja), 100.0},
		{opacidadDe(AnotacionLeida{Opacidad: 0.404}), 40.0},
		{rellenoPuesto(caja), "no"},
		{rellenoPuesto(llena), "#0000ff"},
		{puntasDe(linea), [2]string{"None", "None"}},
		{puntasDe(AnotacionLeida{Puntas: &[2]string{"Butt", "Slash"}}), [2]string{"Butt", "Slash"}},
	} {
		if !reflect.DeepEqual(x.sale, x.quiero) {
			t.Errorf("%d: sale %v; quería %v", i, x.sale, x.quiero)
		}
	}
}

// Dibujar otros igual que uno.
func TestLoDeUnComentarioParaLosProximos(t *testing.T) {
	t.Parallel()
	ambar := new(ColoresAnotacion[0].Hex)
	flecha := &[2]string{"None", "OpenArrow"}
	for _, x := range []struct {
		a      AnotacionLeida
		con    Herramienta
		quiero cambioDeTrazo
	}{
		{AnotacionLeida{Tipo: "Highlight", Opacidad: 0.4, Color: azul}, Resaltar, cambioDeTrazo{Color: new("#0000ff"), Opacidad: new(40)}},
		{
			AnotacionLeida{Tipo: "Square", Grosor: 20, Guiones: []float64{80, 40}},
			Rectangulo,
			cambioDeTrazo{Color: ambar, Opacidad: new(100), Relleno: new(""), Linea: new(conGuiones), Grosor: new(12)},
		},
		{
			AnotacionLeida{Tipo: "Circle", Relleno: azul, Nube: 1},
			Elipse,
			cambioDeTrazo{Color: ambar, Opacidad: new(100), Relleno: new("#0000ff"), Linea: new(enNube), Borde: new(0.0)},
		},
		{
			AnotacionLeida{Tipo: "Polygon", Grosor: 0.3, Nube: 2},
			Nube,
			cambioDeTrazo{Color: ambar, Opacidad: new(100), Relleno: new(""), Linea: new(seguida), Grosor: new(1)},
		},
		{
			AnotacionLeida{Tipo: "Line", Grosor: 2.4, Puntas: flecha, Relleno: azul},
			Flecha,
			cambioDeTrazo{Color: ambar, Opacidad: new(100), Linea: new(seguida), Grosor: new(2), Puntas: flecha},
		},
		{AnotacionLeida{Tipo: "Ink", Opacidad: 0.001}, Lapiz, cambioDeTrazo{Color: ambar, Opacidad: new(1), Linea: new(seguida)}},
		{
			AnotacionLeida{Tipo: "FreeText", Grosor: 0.5, Tamano: 9, Alineacion: 2},
			TextoLibre,
			cambioDeTrazo{Color: ambar, Opacidad: new(100), Relleno: new(""), Linea: new(seguida), Borde: new(0.5), Tamano: new(9.0), Alineacion: new(2)},
		},
	} {
		h := herramientaDe(x.a)
		if h != x.con {
			t.Errorf("%s se dibuja con %s", x.a.Tipo, h.clave())
		}
		sale := comoTrazo(x.a, h)
		if !reflect.DeepEqual(sale, x.quiero) {
			t.Errorf("%s: sale %+v; quería %+v", x.a.Tipo, sale, x.quiero)
		}
		ts := trazos{}
		if ts.yaDibuja(h, sale) || len(ts) != 0 {
			t.Errorf("%s: ya lo dibuja así, %v", x.a.Tipo, ts)
		}
		ts.cambiar(h, sale)
		if !ts.yaDibuja(h, sale) {
			t.Errorf("%s: no lo dibuja así", x.a.Tipo)
		}
	}
	if trazos(nil).yaDibuja(Rectangulo, cambioDeTrazo{Grosor: new(9)}) {
		t.Error("sin nada elegido ya dibuja a 9")
	}
	for _, tipo := range []string{"Stamp", "FileAttachment"} {
		if h := herramientaDe(AnotacionLeida{Tipo: tipo}); h != Mano {
			t.Errorf("%s se dibuja con %s", tipo, h.clave())
		}
	}
}

// Las tablas son las de la web.
func TestElAspectoEsElDeLaWeb(t *testing.T) {
	t.Parallel()
	const web = "apps/frontend/packages/office/src/pdf/"
	trazo, aspecto := webref.Read(t, web+"trazoDeHerramienta.ts"), webref.Read(t, web+"aspectoDeComentario.ts")
	panel, barra := webref.Read(t, web+"PropiedadesDeComentarios.tsx"), webref.Read(t, web+"Barra.tsx")
	palabras := func(fuente, desde, hasta string) (out []string) {
		_, resto, hay := strings.Cut(fuente, desde)
		bloque, _, cierra := strings.Cut(resto, hasta)
		if !hay || !cierra {
			t.Fatalf("la web ya no tiene %q", desde)
		}
		for _, m := range regexp.MustCompile(`'([A-Za-z]+)'`).FindAllStringSubmatch(bloque, -1) {
			out = append(out, m[1])
		}
		return out
	}
	claveDe := map[string]string{}
	for _, m := range regexp.MustCompile(`id: '([a-z]+)', clave: '([^']+)'`).FindAllStringSubmatch(barra, -1) {
		claveDe[m[1]] = m[2]
	}
	valores := func(ops []opcion) (out []string) {
		for _, o := range ops {
			out = append(out, o.valor)
		}
		return out
	}
	claves := func(hs []Herramienta) (out []string) {
		for _, h := range hs {
			out = append(out, h.clave())
		}
		return out
	}
	deLaWeb := func(ids []string) (out []string) {
		for _, id := range ids {
			out = append(out, claveDe[id])
		}
		return out
	}
	rizan := palabras(trazo, "SE_RIZAN = [", "]")
	for nombre, x := range map[string][2][]string{
		"estilos":     {valores(estilosDeLinea), palabras(trazo, "ESTILOS = [", "]")},
		"puntas":      {valores(puntasDeLinea), palabras(trazo, "PUNTAS = [", "\n];")},
		"se rizan":    {claves(seRizan), deLaWeb(rizan)},
		"se rellenan": {claves(seRellenan), deLaWeb(palabras(trazo, "SE_RELLENAN = [", "]"))},
		"con línea":   {claves(conLinea), deLaWeb(append(rizan, palabras(trazo, "...SE_RIZAN,", "\n];")...))},
	} {
		if len(x[1]) == 0 || !slices.Equal(x[0], x[1]) {
			t.Errorf("%s: aquí %v; en la web %v", nombre, x[0], x[1])
		}
	}

	_, suyas, _ := strings.Cut(aspecto, "LA_SUYA")
	suyas, _, _ = strings.Cut(suyas, "};")
	pares := regexp.MustCompile(`(\w+): '([a-z]+)'`).FindAllStringSubmatch(suyas, -1)
	if len(pares) != len(herramientaDeTipo)-1 { // la línea va aparte
		t.Errorf("la web da herramienta a %d tipos", len(pares))
	}
	for _, m := range pares {
		if h := herramientaDeTipo[m[1]]; h.clave() != claveDe[m[2]] {
			t.Errorf("un %s se dibuja con %s; en la web, con %s", m[1], h.clave(), claveDe[m[2]])
		}
	}
	for _, x := range puntasDeLinea {
		quiero := "pdf.ending." + x.valor
		if propio := regexp.MustCompile(x.valor + `: '([^']+)'`).FindStringSubmatch(panel); len(propio) > 1 {
			quiero = propio[1]
		}
		if x.clave != quiero {
			t.Errorf("%s se llama %s; en la web, %s", x.valor, x.clave, quiero)
		}
	}
}

// loQueDice es lo que ofrece el panel, de arriba abajo.
func loQueDice(o fyne.CanvasObject) (out []string) {
	todos(o, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Rotulo:
			out = append(out, x.Texto)
		case *casillaNativa:
			out = append(out, x.AccessibilityLabel())
		case *Accion:
			out = append(out, x.Texto)
		}
	})
	return out
}

// abrirPropiedades elige esos y abre las suyas.
func abrirPropiedades(t *testing.T, p *Pantalla, w fyne.Window, cuales ...int) fyne.CanvasObject {
	t.Helper()
	p.elegirComentarios(cuales)
	h := p.hojas[p.Contenido.Anotaciones[cuales[0]].Pagina]
	pulsarOpcion(t, h.marco, p.t("drawing.properties"))
	if p.propiedades == nil || w.Canvas().Overlays().Top() == nil {
		t.Fatal("no se abren")
	}
	return p.propiedades.panel
}

func documentoVestido() *Contenido {
	c := documentoComentado()
	caja := Rect{100, 600, 200, 700}
	c.Anotaciones = []AnotacionLeida{
		{Tipo: "Square", Rect: caja, Grosor: 2, Color: azul, Relleno: azul, Opacidad: 0.5},
		{Tipo: "Line", Rect: caja, Puntos: [][2]float64{{100, 600}, {200, 700}}, Grosor: 4, Puntas: &[2]string{"None", "OpenArrow"}},
		{Tipo: "FreeText", Rect: caja, Grosor: 0, Tamano: 11.456, Alineacion: 1, Color: azul},
		{Tipo: "Ink", Rect: caja, Grosor: 1},
		{Tipo: "Highlight", Rect: caja},
		{Tipo: "Stamp", Rect: caja},
		{Tipo: "Circle", Rect: caja, Grosor: 0, Relleno: azul, Bloqueado: true, SoloLectura: true},
		{Tipo: "Circle", Rect: caja, Grosor: 2, Bloqueado: true},
		{Tipo: "Circle", Rect: caja, Grosor: 0, Relleno: azul},
		{Tipo: "PolyLine", Rect: caja, Puntos: [][2]float64{{100, 600}, {200, 700}}, Grosor: 4},
	}
	return c
}

// Se ofrece lo que admiten todos los elegidos.
func TestQueOfrecenLasPropiedades(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoVestido(), PanelPaginas)
	defer w.Close()
	const color, relleno, opacidad, grosor, linea, candado, proximos = "Color", "Relleno", "Opacidad (%)", "Grosor", "Estilo", "Bloqueado", "Usar para los próximos"
	for _, x := range []struct {
		cuales []int
		quiero []string
	}{
		{[]int{0}, []string{color, relleno, opacidad, grosor, linea, candado, proximos}},
		{[]int{1}, []string{color, relleno, opacidad, grosor, linea, "Inicio de la línea", "Final de la línea", candado, proximos}},
		{[]int{2}, []string{color, relleno, opacidad, grosor, linea, "Tamaño de fuente", "Alineación", candado, proximos}},
		{[]int{3}, []string{color, opacidad, grosor, linea, candado, proximos}},
		{[]int{4}, []string{color, opacidad, candado, proximos}},
		{[]int{5}, []string{opacidad, candado}},
		{[]int{0, 1}, []string{color, relleno, opacidad, grosor, linea, candado}},
		{[]int{0, 4}, []string{color, opacidad, candado}},
	} {
		panel := abrirPropiedades(t, p, w, x.cuales...)
		if dice := loQueDice(panel); !slices.Equal(dice, x.quiero) {
			t.Errorf("%v: ofrece %v; quería %v", x.cuales, dice, x.quiero)
		}
		if panel.(*ui.Emergente).Rotulo != "Propiedades" {
			t.Error("el panel no dice qué es")
		}
		if m, es := w.Canvas().Focused().(*ui.MuestraColor); es != (x.quiero[0] == color) || es && m.Nombre[:5] != color {
			t.Errorf("%v: se empieza por %T", x.cuales, w.Canvas().Focused())
		}
		p.propiedades.panel.Cerrar()
		if p.propiedades != nil {
			t.Fatal("cerrado, sigue ahí")
		}
	}
}

// valoresDe es lo que dice cada mando: los colores, los números y lo elegido.
func valoresDe(o fyne.CanvasObject) (out []string) {
	todos(o, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.MuestraColor:
			out = append(out, x.Nombre+" "+hexDe(x.Color))
		case *ui.Entrada:
			out = append(out, x.Texto())
		case *ui.Selector:
			if x.Elegida < 0 {
				out = append(out, "")
			} else {
				out = append(out, x.Opciones[x.Elegida])
			}
		}
	})
	return out
}

// Se ve lo de todos, y de lo que no coincide, que no es uno solo. Bloqueado, solo el candado.
func TestLoQueDicenLasPropiedades(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoVestido(), PanelPaginas)
	defer w.Close()
	for _, x := range []struct {
		cuales []int
		quiero []string
	}{
		{[]int{0}, []string{"Color #0000ff", "Relleno #0000ff", "50", "2", "Continua"}},
		{[]int{1}, []string{"Color #f9b923", "Relleno: Sin relleno #ffffff", "100", "4", "Continua", "Ninguna", "Flecha abierta"}},
		{[]int{2}, []string{"Color #0000ff", "Relleno: Sin relleno #ffffff", "100", "0", "Continua", "11.46", "Centrar"}},
		{[]int{0, 1}, []string{"Color: Varios colores #ffffff", "Relleno: Varios colores #ffffff", "", "", "Continua"}},
		{[]int{1, 9}, []string{"Color #f9b923", "Relleno: Sin relleno #ffffff", "100", "4", "Continua", "Ninguna", ""}},
	} {
		panel := abrirPropiedades(t, p, w, x.cuales...)
		if dice := valoresDe(panel); !slices.Equal(dice, x.quiero) {
			t.Errorf("%v: dice %q; quería %q", x.cuales, dice, x.quiero)
		}
		p.propiedades.panel.Cerrar()
	}

	for _, x := range []struct {
		cuales           []int
		quieto, marcado  bool
		fijo, sinRelleno bool
	}{
		{[]int{0}, false, false, false, false},
		{[]int{7}, true, true, false, true},
		{[]int{0, 7}, true, false, false, true},
		{[]int{6, 7}, true, true, true, true},
		{[]int{8}, false, false, false, true}, // sin borde, se quedaría en nada
	} {
		panel := abrirPropiedades(t, p, w, x.cuales...)
		todos(panel, func(o fyne.CanvasObject) {
			switch y := o.(type) {
			case *ui.MuestraColor:
				if y.Inerte != x.quieto {
					t.Errorf("%v: el color, %v", x.cuales, y.Inerte)
				}
			case *ui.BotonIcono:
				if y.Inerte != x.sinRelleno {
					t.Errorf("%v: sin relleno, %v", x.cuales, y.Inerte)
				}
			case *ui.Entrada:
				if y.Disabled() != x.quieto {
					t.Errorf("%v: el campo, %v", x.cuales, y.Disabled())
				}
			case *ui.Selector:
				if y.Disabled() != x.quieto {
					t.Errorf("%v: la lista, %v", x.cuales, y.Disabled())
				}
			case *casillaNativa:
				if y.marcada != x.marcado || y.Inerte != x.fijo {
					t.Errorf("%v: el candado %v, apagado %v", x.cuales, y.marcada, y.Inerte)
				}
			}
		})
		p.propiedades.panel.Cerrar()
	}
}

// Cada cosa se guarda al cambiarla, y el panel sigue abierto con lo que hay ahora.
func TestCambiarLasPropiedades(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	hacer := func(f func()) {
		t.Helper()
		antes := p.Contenido
		fyne.DoAndWait(f)
		hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
		if p.Error != "" {
			t.Fatal(p.Error)
		}
	}
	rojo := [3]float64{1, 0, 0}
	hacer(func() {
		p.comentar([]AnotacionNueva{
			{Tipo: "rectangulo", Rect: &Rect{100, 600, 200, 700}, Color: rojo, Grosor: 2},
			{Tipo: "linea", Puntos: [][2]float64{{100, 400}, {300, 450}}, Color: rojo, Grosor: 2},
			{Tipo: "texto", Rect: &Rect{100, 200, 300, 260}, Texto: "Hola", Color: rojo, Tamano: 12},
		})
	})
	a := func(n int) AnotacionLeida { return p.Contenido.Anotaciones[n] }
	panel := abrirPropiedades(t, p, w, 0)
	deEl := func(rotulo string) *ui.Entrada { return entradaLlamada(objetosDe(panel), rotulo) }
	escribir := func(rotulo, valor string) func() {
		return func() {
			c := deEl(rotulo)
			w.Canvas().Focus(c)
			c.PonerTexto(valor)
			c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}
	}
	poner := func(rotulo, valor string) func() {
		return func() {
			s := selectorLlamado(t, objetosDe(panel), rotulo)
			i := slices.Index(s.Opciones, valor)
			s.Elegida = i
			s.AlElegir(i)
		}
	}
	colorear := func(nombre, hex string) func() {
		return func() {
			unoDe(t, panel, func(m *ui.MuestraColor) bool { return strings.HasPrefix(m.Nombre, nombre) }).AlPulsar()
			campo := campoDe(t, w.Canvas().Overlays().Top())
			campo.PonerTexto(hex)
			campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		}
	}
	sigue := func(quiero ...string) {
		t.Helper()
		if p.propiedades == nil || w.Canvas().Overlays().Top() == nil || p.propiedades.guardando {
			t.Fatal("el panel no sigue abierto")
		}
		if dice := valoresDe(panel); !slices.Equal(dice, quiero) {
			t.Errorf("dice %q; quería %q", dice, quiero)
		}
	}

	hacer(escribir("Opacidad (%)", "40"))
	if o := a(0).Opacidad; o != 0.4 {
		t.Errorf("la opacidad queda en %v", o)
	}
	sigue("Color #ff0000", "Relleno: Sin relleno #ffffff", "40", "2", "Continua")
	if w.Canvas().Focused() != fyne.Focusable(deEl("Opacidad (%)")) {
		t.Errorf("el teclado se va a %T", w.Canvas().Focused())
	}
	hacer(poner("Estilo", "Nube"))
	hacer(colorear("Relleno", "#00ff00"))
	hacer(colorear("Color", "#0000ff"))
	hacer(escribir("Grosor", "0"))
	if x := a(0); x.Nube != 1 || x.Grosor != 0 || x.Relleno == nil || *x.Relleno != [3]float64{0, 1, 0} || *x.Color != *azul {
		t.Errorf("queda %+v", x)
	}
	sigue("Color #0000ff", "Relleno #00ff00", "40", "0", "Nube")
	hacer(escribir("Grosor", "3"))
	sin := unoDe(t, panel, func(*ui.BotonIcono) bool { return true })
	hacer(func() { sin.Tapped(nil) })
	if a(0).Relleno != nil || !sin.Pulsado {
		t.Error("sigue relleno")
	}
	guardadas := p.Contenido
	fyne.DoAndWait(func() { sin.Tapped(nil) })
	if p.Trabajando || p.propiedades.guardando || p.Contenido != guardadas {
		t.Error("quita el relleno a quien no lo lleva")
	}

	// Sin relleno, el borde no se puede quitar; lo que no vale vuelve a como estaba.
	for _, mal := range []string{"0", "101", "ancho", ""} {
		fyne.DoAndWait(escribir("Grosor", mal))
		if dice := deEl("Grosor").Texto(); dice != "3" || p.Trabajando {
			t.Errorf("con %q dice %q", mal, dice)
		}
	}

	// Lo que se dibuje después, igual.
	proximos := accionDe(t, panel, "Usar para los próximos")
	piezas := func() int { return len(test.WidgetRenderer(proximos).Objects()) }
	antes := piezas()
	if proximos.Fondo != "" {
		t.Error("ya lo dibuja así")
	}
	fyne.DoAndWait(proximos.AlPulsar)
	if piezas() != antes+1 || proximos.Size().Width < proximos.MinSize().Width {
		t.Error("no se ve la marca")
	}
	if e := p.barra.trazos.de(Rectangulo); proximos.Fondo != "selected" || proximos.Icono != iconos.Tic || e.color != "#0000ff" || e.linea != enNube || e.opacidad != 40 || e.grosor != 3 {
		t.Errorf("dibujará con %+v", e)
	}

	// Escape deja el campo como estaba y cierra.
	fyne.DoAndWait(func() {
		c := deEl("Grosor")
		w.Canvas().Focus(c)
		c.PonerTexto("9")
		c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	})
	if p.propiedades != nil || w.Canvas().Overlays().Top() != nil || p.Trabajando || a(0).Grosor != 3 {
		t.Error("Escape guarda, o no cierra")
	}

	panel = abrirPropiedades(t, p, w, 1)
	hacer(poner("Final de la línea", "Flecha cerrada"))
	hacer(poner("Inicio de la línea", "Círculo"))
	hacer(poner("Estilo", "Punteada"))
	hacer(escribir("Grosor", "4"))
	if x := a(1); x.Grosor != 4 || lineaDe(x) != conPuntos || puntasDe(x) != [2]string{"Circle", "ClosedArrow"} {
		t.Errorf("la línea queda %+v, con %v", x, puntasDe(x))
	}
	p.propiedades.panel.Cerrar()

	panel = abrirPropiedades(t, p, w, 2)
	hacer(escribir("Tamaño de fuente", "18"))
	hacer(poner("Alineación", "Alinear a la derecha"))
	hacer(escribir("Grosor", "1.5"))
	if x := a(2); x.Tamano != 18 || x.Alineacion != 2 || x.Grosor != 1.5 {
		t.Errorf("el texto queda %+v", x)
	}
	candado := unoDe(t, panel, func(*casillaNativa) bool { return true })
	hacer(func() { candado.Tapped(nil) })
	if !a(2).Bloqueado || !candado.marcada || !deEl("Tamaño de fuente").Disabled() {
		t.Error("no se bloquea")
	}
	hacer(func() { candado.Tapped(nil) })
	if a(2).Bloqueado || candado.marcada || deEl("Tamaño de fuente").Disabled() {
		t.Error("no se suelta")
	}
	// Al salir del campo también se guarda, y con otro documento se cierra sin guardar.
	hacer(func() {
		c := deEl("Tamaño de fuente")
		w.Canvas().Focus(c)
		c.PonerTexto("20")
		w.Canvas().Unfocus()
	})
	if n := a(2).Tamano; n != 20 {
		t.Errorf("queda a %v", n)
	}
	fyne.DoAndWait(func() { p.dejarDocumento() })
	if p.propiedades != nil || w.Canvas().Overlays().Top() != nil {
		t.Error("el panel sigue abierto sin su documento")
	}
}

// Cada cambio rehace la página y sus botones: al cerrar, el foco vuelve al de ahora.
func TestAlCerrarLasPropiedadesSeVuelveASuBoton(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	p.comentar([]AnotacionNueva{{Tipo: "rectangulo", Rect: &Rect{100, 600, 200, 700}, Grosor: 2}})
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == 1 })
	p.elegirComentario(0)
	boton := func() *ui.BotonIcono {
		return unoDe(t, p.hojas[0].marco.opciones, func(b *ui.BotonIcono) bool { return b.Rotulo == p.t("drawing.properties") })
	}
	antes := boton()
	fyne.DoAndWait(func() {
		w.Canvas().Focus(antes)
		antes.AlPulsar()
		linea := selectorLlamado(t, objetosDe(p.propiedades.panel), "Estilo")
		linea.Elegida = 1
		linea.AlElegir(1)
	})
	hasta(t, func() bool { return !p.Trabajando && boton() != antes })
	fyne.DoAndWait(p.propiedades.panel.Cerrar)
	if w.Canvas().Focused() != fyne.Focusable(boton()) {
		t.Errorf("el foco se va a %T", w.Canvas().Focused())
	}
}

// Si no se guarda, se ve lo que hay de verdad.
func TestLasPropiedadesQueNoSeGuardan(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	p.comentar([]AnotacionNueva{
		{Tipo: "rectangulo", Rect: &Rect{100, 600, 200, 700}, Grosor: 2},
		{Tipo: "nota", Rect: &Rect{100, 300, 120, 320}, Texto: "nota"},
	})
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == 2 })
	panel := abrirPropiedades(t, p, w, 0)
	linea := selectorLlamado(t, objetosDe(panel), "Estilo")
	guiones := func() { linea.Elegida = 1; linea.AlElegir(1) }

	// Mientras se guarda otra cosa no se pide nada.
	p.Trabajando = true
	guiones()
	if p.Trabajando = false; linea.Elegida != 0 || p.propiedades.guardando {
		t.Error("cambia mientras se guarda")
	}
	guiones()
	guiones()
	hasta(t, func() bool { return !p.Trabajando && linea.Elegida == 1 && !p.propiedades.guardando })

	p.doc.datos = []byte("roto")
	fyne.DoAndWait(func() { linea.Elegida = 2; linea.AlElegir(2) })
	hasta(t, func() bool { return !p.Trabajando })
	if p.Error == "" || p.propiedades == nil || linea.Elegida != 1 || p.propiedades.guardando {
		t.Errorf("con el fallo %q dice %d", p.Error, linea.Elegida)
	}

	// Ya no son los elegidos: se cierra.
	p.comentarios = []int{1}
	p.PonerContenido(p.Contenido)
	if p.propiedades != nil {
		t.Error("el panel es de otro")
	}
}

// Con el dedo todo mide 44 px, y en ningún idioma se sale del teléfono.
func TestLasPropiedadesConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	idiomas := i18n.Locales
	if testing.Short() {
		idiomas = idiomas[:2]
	}
	for _, idioma := range idiomas {
		tr, err := i18n.New(idioma, i18n.Common(), catalogos.Docs())
		if err != nil {
			t.Fatal(err)
		}
		p := NuevaPantalla(tr.T)
		w := ventanaSinRelleno(p.Objeto())
		w.Resize(fyne.NewSize(390, 844))
		p.PonerContenido(documentoVestido())
		for _, cual := range []int{1, 2} {
			p.elegirComentario(cual)
			pulsarOpcion(t, p.hojas[0].marco, p.t("drawing.properties"))
			panel := p.propiedades.panel
			for _, o := range objetosDe(panel) {
				switch x := o.(type) {
				case *fyne.Container:
					if _, fila := x.Layout.(aLosLados); fila && x.MinSize().Width > x.Size().Width+0.1 {
						t.Errorf("%s: una fila pide %g y tiene %g", idioma, x.MinSize().Width, x.Size().Width)
					}
				case *ui.BotonIcono, *ui.Entrada, *ui.Selector, *dianaMuestra, *Accion, *casillaNativa:
					if s := o.Size(); s.Height < 44 || s.Width < 44 {
						t.Errorf("%s: %T mide %v", idioma, o, s)
					}
				}
			}
			panel.Cerrar()
		}
		w.Close()
	}
}

// En la franja, el grosor es de las líneas y las formas, y las propiedades, de todos.
func TestLaFranjaDeUnComentario(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoVestido(), PanelPaginas)
	defer w.Close()
	p.Contenido.Anotaciones[2].Grosor = 1
	p.Contenido.Anotaciones[4].Grosor = 1
	for cual, grosor := range []bool{true, true, false, true, false, false, false, false, false, true} {
		p.elegirComentario(cual)
		var listas, engranajes int
		todos(p.hojas[0].marco.opciones, func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Selector:
				listas++
			case *ui.BotonIcono:
				if x.Rotulo == "Propiedades" {
					engranajes++
				}
			}
		})
		if listas > 0 != grosor || engranajes != 1 {
			t.Errorf("%d: %d listas, %d botones", cual, listas, engranajes)
		}
	}
}

// Si falla guardar el grosor en la franja de un comentario o el estado en el panel, los selectores
// vuelven al valor guardado anteriormente (y tampoco se desincronizan si ya se está guardando).
func TestSelectorGrosorYEstadoRevierteSiFalla(t *testing.T) {
	p, _, caja, listo := abrirConMotor(t, paginasDeTexto(1, "nota"))
	caja.falla = errors.New("fallo al guardar")
	c := *p.Contenido
	c.Anotaciones = []AnotacionLeida{
		{Tipo: "Square", Pagina: 0, Rect: Rect{50, 50, 150, 120}, Grosor: 2, Color: azul, Estado: "None"},
	}
	p.PonerContenido(&c)
	p.elegirComentario(0)
	var selGrosor *ui.Selector
	todos(p.hojas[0].marco.opciones, func(o fyne.CanvasObject) {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == p.t("pdf.thickness") {
			selGrosor = s
		}
	})
	if selGrosor == nil || selGrosor.Elegida != 1 {
		t.Fatalf("selector de grosor = %v (elegida=%v)", selGrosor, selGrosor.Elegida)
	}
	// Estando ocupado revierte al instante.
	p.Trabajando = true
	selGrosor.Elegida = 3
	selGrosor.AlElegir(3)
	if selGrosor.Elegida != 1 {
		t.Errorf("estando ocupado queda en %d; quería 1", selGrosor.Elegida)
	}
	p.Trabajando = false
	// Al fallar el guardado revierte al valor previo.
	selGrosor.Elegida = 3
	selGrosor.AlElegir(3)
	esperarQue(t, listo, "fallar grosor", func() bool { return p.Error != "" && !p.Trabajando })
	if selGrosor.Elegida != 1 {
		t.Errorf("tras fallar el grosor queda en %d; quería 1", selGrosor.Elegida)
	}
	// Igual con el selector de estado de revisión en el panel «Comentarios».
	p.Error = ""
	p.abrirPanel(PanelComentarios)
	var selEstado *ui.Selector
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == p.t("pdf.comments.state.label") {
			selEstado = s
		}
	})
	if selEstado == nil || selEstado.Elegida != 0 {
		t.Fatalf("selector de estado = %v", selEstado)
	}
	selEstado.Elegida = 1
	selEstado.AlElegir(1)
	esperarQue(t, listo, "fallar estado", func() bool { return p.Error != "" && !p.Trabajando })
	if selEstado.Elegida != 0 {
		t.Errorf("tras fallar el estado queda en %d; quería 0", selEstado.Elegida)
	}
}
