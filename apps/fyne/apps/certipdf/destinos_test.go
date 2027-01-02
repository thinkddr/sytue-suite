// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// conDestinosLlanos son tres páginas con esos nombres; un enlace de la primera y un marcador van a
// «dos», en el que se abre el documento.
func conDestinosLlanos(dests string) []byte {
	pagina := func(mas string) string {
		return "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] " + mas + " >>"
	}
	return pdfDeObjetos([]string{
		"<< /Type /Catalog /Pages 2 0 R /Dests << " + dests + " >> /OpenAction /dos /Outlines 7 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>",
		pagina("/Annots [6 0 R]"), pagina(""), pagina(""),
		"<< /Type /Annot /Subtype /Link /Rect [100 700 200 720] /Dest /dos >>",
		"<< /Type /Outlines /First 8 0 R /Last 8 0 R /Count 1 >>",
		"<< /Title (Segundo) /Parent 7 0 R /Dest /dos >>",
	})
}

const tresDestinos = "/dos [4 0 R /XYZ 0 642 1.5] /Anexo [5 0 R /Fit] /perdido [99 0 R /Fit]"

func conPanelDeDestinos(t *testing.T, datos []byte) (*Pantalla, *panelDestinos, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, datos)
	fyne.DoAndWait(func() {
		p.abrirPanel(PanelIndice)
		x := p.panel.destinosP
		x.mandos.puestos["cabeza"].(*detalles).AlPulsar()
	})
	x := p.panel.destinosP
	x.leido(t, nil)
	return p, x, d, w
}

func (x *panelDestinos) leido(t *testing.T, antes *Contenido) {
	t.Helper()
	p := x.l.pant
	hasta(t, func() bool {
		return p.Contenido != antes && !p.Trabajando && x.de == p.Contenido && !x.leyendo || p.Error != ""
	})
	if x.leidos == nil || p.Error != "" || x.fallo != "" {
		t.Fatalf("no se lee: %q %q", p.Error, x.fallo)
	}
}

// lista es lo que se ve de cada uno: el nombre, la página y el detalle; el que no lleva a ninguna
// parte, con un «-».
func (x *listaPlegada) lista() (r []string) {
	todos(x.vista, func(o fyne.CanvasObject) {
		if f, es := o.(*filaIndice); es {
			s := strings.TrimSpace(f.m.Titulo+" "+f.alFinal()) + "|" + f.detalle
			if f.Inerte {
				s = "-" + s
			}
			r = append(r, s)
		}
	})
	return r
}

func (x *listaPlegada) menuDe(t *testing.T, nombre string) *ui.BotonIcono {
	t.Helper()
	for _, o := range x.mandos.puestos {
		if b, es := o.(*ui.BotonIcono); es && strings.HasSuffix(b.Rotulo, " «"+nombre+"»") {
			return b
		}
	}
	t.Fatalf("no hay «%s»: %q", nombre, x.lista())
	return nil
}

func (x *listaPlegada) elegir(t *testing.T, w fyne.Window, nombre, que string) {
	t.Helper()
	b := x.menuDe(t, nombre)
	fyne.DoAndWait(func() {
		w.Canvas().Focus(b)
		b.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		var opcion *ui.ElementoMenu
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			if e, es := o.(*ui.ElementoMenu); es && e.Texto == que {
				opcion = e
			}
		})
		if opcion == nil || opcion.Inerte {
			t.Errorf("no se ofrece «%s»", que)
			return
		}
		opcion.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	})
}

// responderNombre escribe en la pregunta abierta y la acepta; vacío no escribe nada.
func responderNombre(t *testing.T, w fyne.Window, antes, texto string) {
	t.Helper()
	fyne.DoAndWait(func() {
		dialogo := w.Canvas().Overlays().Top()
		var campo *ui.Entrada
		todos(dialogo, func(o fyne.CanvasObject) {
			if x, es := o.(*ui.Entrada); es {
				campo = x
			}
		})
		if campo == nil || campo.Texto() != antes {
			t.Fatalf("se pregunta con %v", campo)
		}
		if texto != "" {
			campo.PonerTexto(texto)
		}
		botonDeDialogo(t, dialogo, "Guardar").AlPulsar()
	})
}

func TestLosDestinosConNombre(t *testing.T) {
	p, x, d, w := conPanelDeDestinos(t, conDestinosLlanos(tresDestinos))
	antes := p.Contenido
	mira := func(que string, quiero ...string) {
		t.Helper()
		if hay := x.lista(); !slices.Equal(hay, quiero) {
			t.Fatalf("%s: %q; se espera %q", que, hay, quiero)
		}
	}
	cambia := func() {
		t.Helper()
		x.leido(t, antes)
		antes = p.Contenido
	}
	usado := "150 % · Enlaces: 1 · Marcadores: 1 · El documento se abre aquí"
	mira("al abrir", "Anexo 3|Ajustar a la página", "dos 2|"+usado, "-perdido|No lleva a ninguna página")
	if f := x.mandos.puestos["ir dos"].(*filaIndice); f.Nombre != "dos. Página 2. "+usado {
		t.Errorf("se anuncia %q", f.Nombre)
	}
	if c := x.mandos.puestos["cabeza"].(*detalles); c.Nombre != "Destinos con nombre 3" {
		t.Errorf("la sección se llama %q", c.Nombre)
	}

	// Pulsar uno lleva a su altura, y de ahí se puede volver.
	fyne.DoAndWait(func() {
		p.CambiarZoom(1 - p.Zoom)
		p.irSinApuntar(1)
		x.mandos.puestos["ir Anexo"].(*filaIndice).AlPulsar()
		if len(p.rastro.atras) != 1 {
			t.Error("no se puede volver")
		}
		x.mandos.puestos["ir dos"].(*filaIndice).AlPulsar()
	})
	hasta(t, func() bool { return p.desplazar.Offset.Y == p.arriba(2)-margenIrA+200 && p.PaginaActual == 2 })

	// Lo que se ve es donde se ha ido, y ahí se pone uno nuevo.
	fyne.DoAndWait(x.mandos.puestos["poner"].(*Accion).AlPulsar)
	p.PaginaActual = 1 // lo que se mueva después ya no cuenta
	responderNombre(t, w, "", " Aquí ")
	cambia()
	mira("al poner", "Anexo 3|Ajustar a la página", "Aquí 2|", "dos 2|"+usado, "-perdido|No lleva a ninguna página")
	if a := x.leidos.Destinos[1]; a.Altura == nil || *a.Altura != 200 {
		t.Errorf("queda %+v", a)
	}

	x.elegir(t, w, "dos", "Renombrar")
	responderNombre(t, w, "dos", "Zócalo")
	cambia()
	mira("al renombrar", "Anexo 3|Ajustar a la página", "Aquí 2|", "-perdido|No lleva a ninguna página", "Zócalo 2|"+usado)
	if w.Canvas().Focused() != fyne.Focusable(x.menuDe(t, "Zócalo")) {
		t.Errorf("el foco no sigue al que cambia de nombre: %T", w.Canvas().Focused())
	}
	x.elegir(t, w, "Zócalo", "Renombrar")
	responderNombre(t, w, "Zócalo", "")
	if p.Trabajando {
		t.Error("se guarda sin haber cambiado nada")
	}

	fyne.DoAndWait(func() { p.irSinApuntar(1) })
	x.elegir(t, w, "perdido", "Cambiarlo a lo que se ve ahora")
	cambia()
	mira("al cambiar de sitio", "Anexo 3|Ajustar a la página", "Aquí 2|", "perdido 1|", "Zócalo 2|"+usado)
	x.elegir(t, w, "perdido", "Quitar el destino")
	cambia()
	if w.Canvas().Focused() != fyne.Focusable(x.menuDe(t, "Zócalo")) {
		t.Error("el foco no pasa al que queda en su sitio")
	}

	// Antes de quitar uno que se usa, se dice.
	x.elegir(t, w, "Zócalo", "Quitar el destino")
	var dice string
	fyne.DoAndWait(func() {
		dialogo := w.Canvas().Overlays().Top()
		todos(dialogo, func(o fyne.CanvasObject) {
			if q, es := o.(*ui.Parrafo); es {
				dice = q.Texto
			}
		})
		botonDeDialogo(t, dialogo, "Quitar el destino").AlPulsar()
	})
	if dice != "¿Quitar «Zócalo»? Lo que va a él se quedará sin ir a ningún sitio. Enlaces: 1 · Marcadores: 1. El documento se abre aquí." {
		t.Errorf("se avisa con %q", dice)
	}
	cambia()
	for range 2 {
		x.elegir(t, w, x.leidos.Destinos[0].Nombre, "Quitar el destino")
		cambia()
	}
	// Sin ninguno la sección sigue, y el foco está en añadir.
	mira("sin ninguno")
	if w.Canvas().Focused() != fyne.Focusable(x.mandos.puestos["poner"].(*Accion)) {
		t.Errorf("el foco está en %T", w.Canvas().Focused())
	}
	if d.versiones(d.ficheros[0].ID) < 2 || len(d.nombres()) != 1 {
		t.Error("no se guarda en el mismo documento")
	}
}

func TestMuchosDestinosSeBuscanYSeOrdenan(t *testing.T) {
	var b strings.Builder
	for i := range 230 {
		fmt.Fprintf(&b, "/s%d [%d 0 R /XYZ 0 %d null] ", i, 5-i/100, 700-(50*i)%600)
	}
	_, x, _, _ := conPanelDeDestinos(t, conDestinosLlanos(b.String()))
	dice := func() (s string) {
		todos(x.vista, func(o fyne.CanvasObject) {
			if p, es := o.(*ui.Parrafo); es {
				s = p.Texto
			}
		})
		return s
	}
	if hay := x.lista(); len(hay) != 200 || hay[2] != "s2 3|" || dice() != "Se enseñan 200 de 230: busca por nombre para ver los demás." {
		t.Errorf("se ven %d y se dice %q", len(hay), dice())
	}
	orden := x.mandos.puestos["orden"].(*ui.Selector)
	fyne.DoAndWait(func() { orden.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) })
	// Los de la primera página, y de esos el que está más arriba.
	if hay := x.lista(); hay[0] != "s204 1|" || orden != x.mandos.puestos["orden"] {
		t.Errorf("por página empieza %q", hay[0])
	}
	fyne.DoAndWait(func() { x.campo.PonerTexto(" S12") })
	if hay := x.lista(); len(hay) != 11 || hay[0] != "s120 2|" || strings.HasPrefix(dice(), "Se enseñan") {
		t.Errorf("al buscar: %q %q", hay, dice())
	}
	fyne.DoAndWait(func() { x.campo.PonerTexto("zz") })
	if hay := x.lista(); len(hay) != 0 || dice() != "Ninguno se llama así." {
		t.Errorf("sin ninguno: %q %q", hay, dice())
	}
}

// Sin destinos la sección solo sale al editar el índice; mientras se lee otro documento, los que se
// ven no se tocan, y un nombre que ya está no vale.
func TestLaSeccionDeDestinos(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, capitulos(2))
	fyne.DoAndWait(func() { p.abrirPanel(PanelIndice) })
	if p.panel.destinosP != nil {
		t.Error("sale sin destinos")
	}
	fyne.DoAndWait(func() { p.panel.editarIndice(p.Contenido.Indice, nil) })
	if x := p.panel.destinosP; x == nil || x.mandos.puestos["cabeza"].(*detalles).Nombre != "Destinos con nombre" {
		t.Error("no sale al editar el índice")
	}

	p, x, _, w := conPanelDeDestinos(t, conDestinosLlanos(tresDestinos))
	fyne.DoAndWait(func() {
		x.leyendo = true
		x.rehacer()
		if !x.mandos.puestos["poner"].(*Accion).Inerte || !x.menu(x.filaDe(x.leidos.Destinos[0], 0), true).Elementos[0].(*ui.ElementoMenu).Inerte {
			t.Error("se deja tocar mientras se lee")
		}
		x.leyendo = false
		x.rehacer()
	})
	x.elegir(t, w, "Anexo", "Renombrar")
	responderNombre(t, w, "Anexo", "dos")
	if p.Trabajando || w.Canvas().Overlays().Top() == nil {
		t.Error("vale un nombre que ya está")
	}
}

// Los artículos van debajo: al abrir y cerrar los destinos se apartan, en vez de quedarse encima.
func TestAlAbrirLosDestinosLosArticulosSeApartan(t *testing.T) {
	p, x, _, w := conPanelDeDestinos(t, conDestinosLlanos(tresDestinos))
	fyne.DoAndWait(func() { p.panel.editarIndice(p.Contenido.Indice, nil) })
	w.Canvas().Capture()
	d := fyne.CurrentApp().Driver()
	mirar := func(como string) {
		t.Helper()
		fyne.DoAndWait(func() {
			acaba := d.AbsolutePositionForObject(p.panel.destinosP.vista).Y + p.panel.destinosP.vista.MinSize().Height
			hueco := d.AbsolutePositionForObject(p.panel.articulosP.vista).Y - acaba
			if hueco < 0 || hueco > tema.Espacio(6) {
				t.Errorf("%s, los artículos empiezan a %v de donde acaban los destinos", como, hueco)
			}
		})
	}
	mirar("abiertos")
	for _, como := range []string{"cerrados", "abiertos otra vez"} {
		fyne.DoAndWait(func() { x.mandos.puestos["cabeza"].(*detalles).AlPulsar() })
		mirar(como)
	}
}

func TestLaAlturaQueSeVe(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, capitulos(3))
	fyne.DoAndWait(func() {
		p.CambiarZoom(2 - p.Zoom)
		p.irSinApuntar(2)
	})
	en := func(y float32) string {
		var s *motor.SitioDeDestino
		fyne.DoAndWait(func() { p.desplazar.ScrollToOffset(fyne.NewPos(0, y)); s = p.sitioQueSeVe() })
		if s.Altura == nil {
			return strconv.Itoa(s.Pagina) + " -"
		}
		return fmt.Sprintf("%d %g", s.Pagina, *s.Altura)
	}
	arriba := p.arriba(2) - margenIrA
	if hay := en(arriba + 100); hay != "1 50" {
		t.Errorf("a 100 píxeles, el doble de grande: %s", hay)
	}
	if hay := en(arriba - 5); hay != "1 0" && hay != "0 "+strconv.FormatFloat(p.Contenido.Paginas[0].Alto, 'g', -1, 64) {
		t.Errorf("justo encima: %s", hay)
	}
	fyne.DoAndWait(p.girarVista)
	if hay := en(p.arriba(2) + 100); !strings.HasSuffix(hay, " -") {
		t.Errorf("girada, la altura no dice nada: %s", hay)
	}
}

// Un enlace puede ir a uno: se elige de los que hay, y se guarda por su nombre.
func TestUnEnlaceVaAUnDestinoConNombre(t *testing.T) {
	p, d, w := abrirDeVerdad(t, conDestinosLlanos(tresDestinos))
	fyne.DoAndWait(func() { p.cambiarEnlace(0, p.Contenido.Enlaces[0]) })
	hasta(t, func() bool { return w.Canvas().Overlays().Top() != nil })
	fyne.DoAndWait(func() {
		dialogo := w.Canvas().Overlays().Top()
		var campo *ui.Entrada
		var elegir *ui.Selector
		todos(dialogo, func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Entrada:
				campo = x
			case *ui.Selector:
				elegir = x
			}
		})
		if campo.Texto() != "#dos" || !slices.Equal(elegir.Opciones, []string{"", "#Anexo", "#dos", "#perdido"}) || elegir.Elegida != 2 {
			t.Fatalf("se pregunta con %q entre %q (%d)", campo.Texto(), elegir.Opciones, elegir.Elegida)
		}
		elegir.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
		if campo.Texto() != "#Anexo" {
			t.Errorf("al elegir se escribe %q", campo.Texto())
		}
		botonDeDialogo(t, dialogo, "Guardar").AlPulsar()
	})
	hasta(t, func() bool { return d.versiones(d.ficheros[0].ID) == 2 && !p.Trabajando })
	_, doc := d.ultimo(t)
	if e := doc.EnlacesDelDocumento(); len(e) != 1 || e[0].Nombrado != "Anexo" || e[0].Destino != 2 {
		t.Errorf("queda %+v", e)
	}
}

func TestLaPreguntaDeUnEnlaceConMuchosDestinos(t *testing.T) {
	var b strings.Builder
	for i := range 201 {
		fmt.Fprintf(&b, "/s%d [3 0 R /Fit] ", i)
	}
	p, _, w := abrirDeVerdad(t, conDestinosLlanos(b.String()))
	fyne.DoAndWait(func() { p.enlazar(0, Rect{0, 0, 9, 9}) })
	hasta(t, func() bool { return w.Canvas().Overlays().Top() != nil })
	var elegir *ui.Selector
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if x, es := o.(*ui.Selector); es {
			elegir = x
		}
	})
	if elegir == nil || len(elegir.Opciones) != 201 || elegir.Rotulo != "Destinos con nombre (200 / 201)" {
		t.Errorf("se ofrece %+v", elegir)
	}
}

// Los enlaces que se escriben con # van por su nombre; los demás, como siempre.
func TestConAlmohadillaEsUnDestino(t *testing.T) {
	t.Parallel()
	c, hay := documentoDePrueba(), []motor.DestinoConNombre{{ID: "x", Nombre: "a", Pagina: 3}, {ID: "y", Nombre: "2"}, {Nombre: "sin ID"}}
	if e := destinoEscrito(" #a ", c, hay); e["nombrado"] != motor.IDDeDestino("x") || e["destino"] != 3 {
		t.Errorf("queda %v", e)
	}
	for texto, quiero := range map[string]any{"2": 1, "#b": -1} {
		if e := destinoEscrito(texto, c, hay); e["destino"] != quiero || e["nombrado"] != nil {
			t.Errorf("%q queda %v", texto, e)
		}
	}
	if s := comoSeEscribe(Enlace{Destino: 3}, c, hay); s != "4" {
		t.Errorf("uno sin nombre se escribe %q", s)
	}
}

func TestSiNoSeLeenLosDestinosSeDice(t *testing.T) {
	p, x, _, _ := conPanelDeDestinos(t, conDestinosLlanos(tresDestinos))
	fyne.DoAndWait(func() {
		p.doc.datos, p.leidos, x.de, x.leidos = []byte("no es un PDF"), destinosLeidos{}, nil, nil
		x.leida = false
		x.leer()
	})
	hasta(t, func() bool { return !x.leyendo })
	if x.fallo == "" || !x.mandos.puestos["poner"].(*Accion).Inerte {
		t.Errorf("se dice %q", x.fallo)
	}
}

// El marcador que va por un nombre lo sigue haciendo al guardar el índice.
func TestGuardarElIndiceConservaElNombre(t *testing.T) {
	p, _, d, _ := conPanelDeDestinos(t, conDestinosLlanos(tresDestinos))
	fyne.DoAndWait(func() {
		p.panel.editarIndice(p.Contenido.Indice, nil)
		p.panel.indiceP.borrador[0].Titulo = "Otro"
		p.panel.indiceP.guardar()
	})
	hasta(t, func() bool { return p.panel.indiceP == nil || p.Error != "" })
	_, doc := d.ultimo(t)
	if ms := doc.IndiceDelDocumento(); len(ms) != 1 || ms[0].Titulo != "Otro" || ms[0].Nombrado != "dos" {
		t.Errorf("queda %+v", ms)
	}
}
