// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestCadaHerramientaDibujaConLoSuyo(t *testing.T) {
	ts := trazos{}
	ts.cambiar(Rectangulo, cambioDeTrazo{Color: new("#ef4444"), Grosor: new(6)})
	ts.cambiar(Rectangulo, cambioDeTrazo{Opacidad: new(30), Relleno: new("#ffff00")})
	ts.cambiar(Rectangulo, cambioDeTrazo{Color: new("#ef4444")})
	ts.cambiar(PonerAspa, cambioDeTrazo{Color: new("#2563eb")})
	ambar := ColoresAnotacion[0].Hex
	for h, quiero := range map[Herramienta]estiloDeTrazo{
		Rectangulo: {color: "#ef4444", relleno: "#ffff00", grosor: 6, opacidad: 30, linea: seguida},
		Elipse:     {color: ambar, grosor: GrosorPorDefecto, opacidad: 100, linea: seguida},
		Resaltar:   {color: ambar, grosor: GrosorPorDefecto, opacidad: 40, linea: seguida},
		PonerAspa:  {color: "#2563eb", grosor: GrosorPorDefecto, opacidad: 100, linea: seguida},
		PonerAro:   {color: "#2563eb", grosor: GrosorPorDefecto, opacidad: 100, linea: seguida},
	} {
		if e := ts.de(h); e != quiero {
			t.Errorf("%s dibuja con %+v; se esperaba %+v", h.clave(), e, quiero)
		}
	}

	// El fondo que ya trae lo dibujado es suyo.
	suyo := [3]float64{1, 0, 0}
	if a := ts.de(Rectangulo).conEstilo(Rectangulo, AnotacionNueva{Tipo: "elipse", ColorInterior: &suyo}); *a.ColorInterior != suyo {
		t.Errorf("se rellena de %v", *a.ColorInterior)
	}

	// Lo elegido con la mano es para la próxima, y una sola vez.
	ts.cambiar(Mano, cambioDeTrazo{Color: new("#000000")})
	if ts.coger(Mano) || !ts.coger(Elipse) || ts.coger(Rectangulo) {
		t.Error("lo elegido con la mano no pasa a la primera que se coge")
	}
	if a, b := ts.de(Elipse).color, ts.de(Rectangulo).color; a != "#000000" || b != "#ef4444" {
		t.Errorf("la elipse dibuja en %s y el rectángulo en %s", a, b)
	}
}

func TestLoRecordadoQueNoValeSeDescarta(t *testing.T) {
	for _, roto := range []string{"", "null", "[]", `{"pdf.tool.rect":3}`} {
		if ts := leerTrazos(roto); ts == nil || len(ts) != 0 {
			t.Errorf("%q se lee %+v", roto, ts)
		}
	}
	ts := leerTrazos(`{"pdf.tool.rect":{"color":"rojo","relleno":"rojo","grosor":13,"opacidad":0},
		"pdf.tool.ellipse":{"color":"#EF4444","relleno":"","grosor":0,"opacidad":101},
		"pdf.tool.line":{"color":"#ef4444","relleno":"#ffffff","grosor":12,"opacidad":1}}`)
	quiero := trazos{
		"pdf.tool.rect": {}, "pdf.tool.ellipse": {Relleno: new("")},
		"pdf.tool.line": {Color: new("#ef4444"), Relleno: new("#ffffff"), Grosor: new(12), Opacidad: new(1)},
	}
	if !reflect.DeepEqual(ts, quiero) {
		t.Errorf("queda %+v", ts)
	}
}

// Lo de un comentario ya puesto se recuerda con los nombres de la web.
func TestLoTomadoDeOtroSeRecuerda(t *testing.T) {
	const suyo = `{"pdf.tool.arrow":{"estilo":"puntos","puntas":["None","Butt"],"borde":0,"tamano":2000,"alineacion":2}}`
	quiero := cambioDeTrazo{Linea: new(conPuntos), Puntas: &[2]string{"None", "Butt"}, Borde: new(0.0), Tamano: new(2000.0), Alineacion: new(2)}
	ts := leerTrazos(suyo)
	if !reflect.DeepEqual(ts, trazos{"pdf.tool.arrow": quiero}) {
		t.Errorf("se lee %+v", ts["pdf.tool.arrow"])
	}
	if j, err := json.Marshal(ts); err != nil || string(j) != suyo {
		t.Errorf("se guarda %s", j)
	}
	for _, roto := range []string{
		`"estilo":"rayas","puntas":["None","Otra"],"borde":-1,"tamano":0.5,"alineacion":-1`,
		`"estilo":"","puntas":["Otra","None"],"borde":100.5,"tamano":2001,"alineacion":3`,
	} {
		if ts := leerTrazos(`{"x":{` + roto + `}}`); !reflect.DeepEqual(ts, trazos{"x": {}}) {
			t.Errorf("de %s queda %+v", roto, ts["x"])
		}
	}
}

func TestConLoTomadoDeOtroSeDibuja(t *testing.T) {
	ts := trazos{}
	ts.cambiar(Rectangulo, cambioDeTrazo{Borde: new(0.0), Relleno: new("#ffffff"), Linea: new(enNube)})
	ts.cambiar(Rectangulo, cambioDeTrazo{Opacidad: new(50)})
	if a := ts.de(Rectangulo).conEstilo(Rectangulo, AnotacionNueva{Grosor: 2}); a.Borde == nil || *a.Borde != 0 || a.Nube != 1 || len(a.Guiones) != 0 {
		t.Errorf("sale %+v", a)
	}
	for _, c := range []cambioDeTrazo{{Grosor: new(4)}, {Relleno: new("")}} {
		otros := maps.Clone(ts)
		otros.cambiar(Rectangulo, c)
		if otros.de(Rectangulo).borde != nil {
			t.Errorf("con %+v sigue sin borde", c)
		}
	}
	ts.cambiar(Rectangulo, cambioDeTrazo{Borde: new(3.0)})
	ts.cambiar(Rectangulo, cambioDeTrazo{Grosor: new(4)})
	if ts.de(Rectangulo).borde == nil {
		t.Error("pierde el borde que lleva")
	}

	todo := estiloDeTrazo{linea: conGuiones, puntas: &[2]string{"None", "Butt"}, tamano: 9, alineacion: 1}
	a := todo.conEstilo(Lapiz, AnotacionNueva{Tipo: "tinta", Grosor: 3})
	if !slices.Equal(a.Guiones, []float64{12, 6}) || a.Puntas == nil || a.Tamano != 9 || a.Alineacion != 1 {
		t.Errorf("sale %+v", a)
	}
	todo.linea, todo.tamano = conPuntos, 0
	if a := todo.conEstilo(TextoLibre, AnotacionNueva{Grosor: 3, Tamano: 12}); len(a.Guiones) != 0 || a.Tamano != 12 {
		t.Errorf("el texto sale %+v", a)
	}
	// Lo que ya lleva, si no se ha tomado de otro, se queda.
	suya := AnotacionNueva{Guiones: []float64{1}, Puntas: todo.puntas, Borde: new(1.0), Tamano: 7, Alineacion: 2, Opacidad: 1}
	if a := (estiloDeTrazo{opacidad: 100, linea: seguida}).conEstilo(Flecha, suya); !reflect.DeepEqual(a, suya) {
		t.Errorf("queda %+v", a)
	}
	todo.linea = enNube
	if a := todo.conEstilo(Linea, AnotacionNueva{Grosor: 3}); a.Nube != 0 {
		t.Error("se riza una línea")
	}
}

// El estilo de línea se elige en la cinta, y con él se dibuja.
func TestElEstiloDeLineaDeLaCinta(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	p.barra.Elegir(PestAnotar)
	lista := func() (out *ui.Selector) {
		todos(w.Content(), func(o fyne.CanvasObject) {
			if s, ok := o.(*ui.Selector); ok && s.Rotulo == "Estilo" {
				out = s
			}
		})
		return out
	}
	for h, cuantos := range map[Herramienta]int{Rectangulo: 4, Nube: 3, Lapiz: 3, Linea: 3, TextoLibre: 0, Resaltar: 0} {
		p.barra.coger(h)
		if s := lista(); s == nil && cuantos > 0 || s != nil && (len(s.Opciones) != cuantos || s.Elegida != 0) {
			t.Errorf("%s ofrece %+v", h.clave(), s)
		}
	}
	p.barra.coger(Lapiz)
	lista().AlElegir(1)
	if lista().Elegida != 1 {
		t.Error("no se ve elegida")
	}
	p.comentar([]AnotacionNueva{{Tipo: "tinta", Trazos: [][][2]float64{{{100, 100}, {200, 100}}}, Grosor: 2}})
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == 1 })
	if a := p.Contenido.Anotaciones[0]; !slices.Equal(a.Guiones, []float64{8, 4}) {
		t.Errorf("se dibuja con %v", a.Guiones)
	}
}

// Lo elegido se queda con quien lo elige: al abrir otro documento, y otro día.
func TestLoElegidoParaDibujarSeRecuerda(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	guarda := memoriaDePrueba{}
	p.Almacen = guarda
	p.barra.Elegir(PestAnotar)
	coger := func(clave string) { mandoDeCinta(t, w.Content(), p.t(clave)).Tapped(nil) }
	coger("pdf.tool.rect")
	p.barra.ponerTrazo(cambioDeTrazo{Color: new("#ef4444"), Grosor: new(6)})
	coger("pdf.tool.ellipse")
	if c := p.barra.trazo().color; c != ColoresAnotacion[0].Hex {
		t.Errorf("la elipse dibuja en %s", c)
	}
	p.barra.coger(Mano)
	p.barra.ponerTrazo(cambioDeTrazo{Color: new("#000000")})
	if got := guarda[claveTrazos]; got != `{"pdf.tool.rect":{"color":"#ef4444","grosor":6}}` {
		t.Errorf("se guarda %s", got)
	}
	coger("pdf.tool.ellipse")
	if got := guarda[claveTrazos]; got != `{"pdf.tool.ellipse":{"color":"#000000"},"pdf.tool.rect":{"color":"#ef4444","grosor":6}}` {
		t.Errorf("al cogerla se guarda %s", got)
	}
	guarda[claveTrazos] = ""
	p.barra.trazos = trazos{}
	p.barra.guardarTrazos()
	if got := guarda[claveTrazos]; got != "" {
		t.Errorf("sin nada elegido se guarda %s", got)
	}
	guarda[claveTrazos] = `{"pdf.tool.rect":{"color":"#ef4444","grosor":6}}`
	p.barra.reiniciar()
	if p.barra.Herramienta != Mano {
		t.Error("se empieza con la mano")
	}
	coger("pdf.tool.rect")
	if e := p.barra.trazo(); e.color != "#ef4444" || e.grosor != 6 {
		t.Errorf("al volver a abrir dibuja con %+v", e)
	}
}

// Lo que se pulsa y se escribe en la cinta es para la herramienta puesta, y la cinta lo enseña.
func TestElegirElTrazoEnLaCinta(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	guarda := memoriaDePrueba{}
	p.Almacen = guarda
	p.barra.Elegir(PestAnotar)
	mandoDeCinta(t, w.Content(), p.t("pdf.tool.rect")).Tapped(nil)
	muestra := func(nombre string) *ui.MuestraColor {
		for _, o := range objetosDe(w.Content()) {
			if m, ok := o.(*ui.MuestraColor); ok && m.AccessibilityLabel() == nombre {
				return m
			}
		}
		t.Fatalf("no hay muestra %q", nombre)
		return nil
	}
	escribirColor := func(nombre, hex string) {
		t.Helper()
		muestra(nombre).Tapped(nil)
		dialogo := objetosDe(w.Canvas().Overlays().Top())
		entradaLlamada(dialogo, nombre).PonerTexto(hex)
		botonDeDialogo(t, w.Canvas().Overlays().Top(), p.t("pdf.apply")).AlPulsar()
	}
	sinRelleno := func() *ui.BotonIcono { return mandoDeCinta(t, w.Content(), p.t("pdf.fill.none")) }
	opacidad := func() *ui.Entrada { return entradaLlamada(objetosDe(w.Content()), p.t("pdf.opacity")) }

	if !sinRelleno().Pulsado || muestra(p.t("group.fill")).Elegida || muestra(p.t("pdf.color.other")).Elegida {
		t.Error("de fábrica va sin relleno y con un color de la paleta")
	}
	escribirColor(p.t("pdf.color.other"), "#123456")
	escribirColor(p.t("group.fill"), "#fedcba")
	for _, o := range objetosDe(w.Content()) {
		if d, ok := o.(*ui.Deslizador); ok && d.Max == GrosorMax {
			d.AlCambiar(7)
		}
	}
	if sinRelleno().Pulsado || !muestra(p.t("group.fill")).Elegida || !muestra(p.t("pdf.color.other")).Elegida {
		t.Error("la cinta no enseña los colores elegidos")
	}
	for escrito, queda := range map[string]int{"250": 100, "-3": 1, "": 100, "35": 35} {
		campo := opacidad()
		campo.PonerTexto(escrito)
		if opacidad() != campo {
			t.Fatal("al escribir se pierde el campo")
		}
		campo.AlEnfocar(false)
		if got := p.barra.trazo().opacidad; got != queda || campo.Texto() != strconv.Itoa(queda) {
			t.Errorf("con %q se dibuja al %d y el campo dice %s", escrito, got, campo.Texto())
		}
	}
	opacidad().PonerTexto("35")
	if e, quiero := p.barra.trazo(), (estiloDeTrazo{color: "#123456", relleno: "#fedcba", grosor: 7, opacidad: 35, linea: seguida}); e != quiero {
		t.Errorf("se dibuja con %+v", e)
	}
	if got := leerTrazos(guarda[claveTrazos]).de(Rectangulo); got != p.barra.trazo() {
		t.Errorf("se recuerda %+v", got)
	}
	sinRelleno().Tapped(nil)
	if p.barra.trazo().relleno != "" || !sinRelleno().Pulsado {
		t.Error("no se quita el relleno")
	}
}

func TestLaHerramientaSigueOSeVuelveALaMano(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	guarda := memoriaDePrueba{}
	p.Almacen = guarda
	p.barra.Elegir(PestAnotar)
	chincheta := func() *ui.BotonIcono { return mandoDeCinta(t, w.Content(), p.t("pdf.tool.keep")) }
	comentar := func(h Herramienta, a AnotacionNueva) Herramienta {
		p.barra.coger(h)
		van := len(p.Contenido.Anotaciones)
		p.comentar([]AnotacionNueva{a})
		hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == van+1 })
		abierto(t, p)
		return p.barra.Herramienta
	}
	caja := AnotacionNueva{Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Grosor: 2}
	raya := AnotacionNueva{Tipo: "tinta", Trazos: [][][2]float64{{{100, 100}, {200, 100}}}, Grosor: 2}
	p.barra.coger(Rectangulo)
	if !chincheta().Pulsado {
		t.Error("de fábrica sigue puesta")
	}
	if h := comentar(Rectangulo, caja); h != Rectangulo {
		t.Errorf("queda %s", h.clave())
	}
	chincheta().Tapped(nil)
	if chincheta().Pulsado || guarda[claveSeguir] != sinSeguir {
		t.Errorf("soltarla guarda %q", guarda[claveSeguir])
	}
	if h := comentar(Rectangulo, caja); h != Mano {
		t.Errorf("suelta, queda %s", h.clave())
	}
	if h := comentar(Lapiz, raya); h != Lapiz {
		t.Error("con el lápiz se sigue escribiendo")
	}
	// Si mientras se guarda se coge otra, esa se queda.
	p.barra.coger(Rectangulo)
	van := len(p.Contenido.Anotaciones)
	p.comentar([]AnotacionNueva{caja})
	p.barra.coger(Elipse)
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == van+1 })
	abierto(t, p)
	if p.barra.Herramienta != Elipse {
		t.Errorf("la que se coge mientras se guarda acaba en %s", p.barra.Herramienta.clave())
	}
	// Lo que pone el panel no suelta la que se tiene en la mano.
	p.barra.coger(Rectangulo)
	van = len(p.Contenido.Anotaciones)
	p.anotar([]AnotacionNueva{caja}, nil)
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones) == van+1 })
	if p.barra.Herramienta != Rectangulo {
		t.Error("poner algo desde el panel suelta la herramienta")
	}
	// Si no se guarda, sigue puesta.
	p.doc.datos = []byte("roto")
	p.comentar([]AnotacionNueva{caja})
	hasta(t, func() bool { return !p.Trabajando })
	if p.Error == "" || p.barra.Herramienta != Rectangulo {
		t.Errorf("con el fallo %q queda %s", p.Error, p.barra.Herramienta.clave())
	}
	p.barra.reiniciar()
	if !p.barra.suelta {
		t.Error("no se recuerda")
	}
	p.barra.coger(Rectangulo)
	chincheta().Tapped(nil)
	if guarda[claveSeguir] != "" || p.barra.suelta {
		t.Error("lo de fábrica no se guarda")
	}
}

// mandoDeCinta es el botón de icono con ese nombre.
func mandoDeCinta(t *testing.T, raiz fyne.CanvasObject, nombre string) *ui.BotonIcono {
	t.Helper()
	for _, o := range objetosDe(raiz) {
		if b, ok := o.(*ui.BotonIcono); ok && b.AccessibilityLabel() == nombre {
			return b
		}
	}
	t.Fatalf("no hay botón %q", nombre)
	return nil
}
