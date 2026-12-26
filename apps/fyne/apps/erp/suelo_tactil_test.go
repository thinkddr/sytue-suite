// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los guardianes de este fichero se escribieron sin poder ejecutarlos (las pruebas van al
// CI): lo que cada uno da por ROJO sale de leer el código anterior, no de verlo fallar.

// montados devuelve los rótulos de los mandos de `o`, ya colocado, que se salen de `t` o
// pisan a otro.
func montados(o *fyne.Container, t fyne.Size) []string {
	type mando struct {
		texto string
		p     fyne.Position
		s     fyne.Size
	}
	ms := make([]mando, 0, len(o.Objects))
	var mal []string
	for _, x := range o.Objects {
		m := mando{p: x.Position(), s: x.Size()}
		switch y := x.(type) {
		case *ui.Boton:
			m.texto = y.Texto
		case *ui.Enlace:
			m.texto = y.Texto
		default:
			continue
		}
		if m.p.X < -0.5 || m.p.X+m.s.Width > t.Width+0.5 || m.p.Y+m.s.Height > t.Height+0.5 {
			mal = append(mal, m.texto+" se sale")
		}
		for _, n := range ms {
			if m.p.X < n.p.X+n.s.Width-0.5 && n.p.X < m.p.X+m.s.Width-0.5 &&
				m.p.Y < n.p.Y+n.s.Height-0.5 && n.p.Y < m.p.Y+m.s.Height-0.5 {
				mal = append(mal, m.texto+" pisa "+n.texto)
			}
		}
		ms = append(ms, m)
	}
	return mal
}

// TestLaFilaDeTareasReservaSusMandosConElDedo: a 360, los botones de 44 caben en la fila,
// no se pisan con el enlace del registro y el resumen largo se lee entero.
//
// ROJO con el `HuecoCabecera + LadoIconoSM` fijo de antes: 24 para mandos de 44, que se
// montaban en la tarea siguiente; y el resumen, cortado por el borde.
func TestLaFilaDeTareasReservaSusMandosConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	ta := NuevaTareas(traductor(t))
	ta.Ventana = 360
	a := tareasArnes()[0]
	a.Resumen = "Sube la factura firmada en PDF y manda una copia a la gestoría antes del viernes"
	o, alto := ta.fila(tema.Claro, a, "2026-09-23")
	c := o.(*fyne.Container)
	tam := fyne.NewSize(anchoUtilDe(360, AnchoContenidoLista)-2*tema.Borde, alto)
	c.Resize(tam)
	if mal := montados(c, tam); len(mal) > 0 {
		t.Errorf("en una fila de %v: %q", tam, mal)
	}
	entero := false
	for _, x := range c.Objects {
		if p, ok := x.(*ui.Parrafo); ok && p.Texto == a.Resumen {
			entero = p.Lineas == 0 && p.Size().Height > tema.TextoSM.Linea
		}
	}
	if !entero {
		t.Error("el resumen que no cabe en una línea tiene que partirse en las que haga falta")
	}
}

// TestPlanificarTareaSeApilaEnElTelefono: una etiqueta debajo de otra, a todo el ancho.
//
// ROJO con la fila de escritorio en el teléfono: al resumen, que es `flex-1`, no le
// quedaba ancho y no se veía lo que se escribía.
func TestPlanificarTareaSeApilaEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	p := nuevoPlan(traductor(t), nil)
	const ancho = 328
	o, alto := p.objeto(tema.Claro, ancho, true, func() {})
	w := test.NewTempWindow(t, o)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, alto))
	o.Resize(fyne.NewSize(ancho, alto))
	if got, quiero := p.resumen.Size().Width, ancho-2*(tema.Borde+PlanP); got != quiero {
		t.Errorf("el resumen mide %v de ancho; quiero %v", got, quiero)
	}
	if got := p.resumen.Size().Height; got < ui.SueloTactilBarra {
		t.Errorf("el resumen mide %v de alto", got)
	}
}

// TestLasPiezasDelERPLleganA44ConElDedo: lo que se pulsa y no es un botón del kit.
//
// ROJO con las medidas del ratón: 24 las píldoras y las etapas, 28 las áreas, los chips y
// «Mías · De todos», y 34 las opciones de una relación.
func TestLasPiezasDelERPLleganA44ConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	for _, c := range []struct {
		que  string
		alto float32
	}{
		{"una píldora de estado", MedidaPildora(NuevaPildora("Todos", true, nil)).Height},
		{"la etapa activa", NuevaEtapa("Borrador", true, nil).MinSize().Height},
		{"una etapa", NuevaEtapa("Confirmada", false, nil).MinSize().Height},
		{"un área del menú", MedidaCabeceraArea(NuevaCabeceraArea("Ventas", true, nil)).Height},
		{"un módulo de la bienvenida", MedidaChip(NuevoChip("Facturas", false, nil)).Height},
		{"«Mías · De todos»", NuevoConmutadorMias("", "Mías", "De todos", true, nil).MinSize().Height},
		{"una opción de relación", AltoOpcionRelacion()},
		{"el buscador de una relación", AltoBuscadorRelacion()},
	} {
		if c.alto < ui.SueloTactilBarra {
			t.Errorf("%s mide %v de alto", c.que, c.alto)
		}
	}
}

// TestLosEstadosSeVenTodosEnElTelefono: también con el dedo, los estados y la papelera van
// en dos filas y caben a lo ancho. En una tira que se desliza, «Pagado», «Anulado» y
// «Papelera» quedaban fuera de la vista: se probó y se descartó el 2026-12-24.
//
// ROJO DEDUCIDO con aquella tira.
func TestLosEstadosSeVenTodosEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Fase, l.Ventana = facturaArnes(), facturasArnes(), Exito, 390
	l.Total, l.PorEstado = 4, map[string]int{"borrador": 1, "confirmado": 1, "pagado": 1, "anulado": 1}
	const ancho = 342
	o, _ := l.filtros(tema.Claro, ancho)
	f, es := o.(*fyne.Container).Layout.(*filaFiltros)
	if !es {
		t.Fatalf("los filtros no son una filaFiltros: %T", o.(*fyne.Container).Layout)
	}
	filas := map[float32]bool{}
	for i, p := range f.piezas {
		x, es := p.obj.(*Pildora)
		if !es {
			continue
		}
		filas[f.pos[i].Y] = true
		if fin := f.pos[i].X + p.ancho; fin > ancho {
			t.Errorf("«%s» acaba en %v y la columna mide %v", x.Rotulo, fin, ancho)
		}
	}
	if len(f.piezas) != 7 || len(filas) != 2 {
		t.Errorf("%d piezas en %d filas; quiero el rótulo y seis píldoras en dos", len(f.piezas), len(filas))
	}
}

// TestElFalloLargoSeLeeEntero: la banda roja crece con su texto; lo corto sigue en una
// línea con la medida de la web.
//
// ROJO con la `banda` de una línea para todo: el motivo del fallo acababa en «…».
func TestElFalloLargoSeLeeEntero(t *testing.T) {
	const largo = "No se ha podido guardar porque otra persona ha cambiado esta factura mientras la editabas. Vuelve a abrirla y repite el cambio."
	o, alto := bandaRoja(tema.Claro, largo, 328)
	o.Resize(fyne.NewSize(328, alto))
	var p *ui.Parrafo
	recorrer(o, func(x fyne.CanvasObject) {
		if y, ok := x.(*ui.Parrafo); ok {
			p = y
		}
	})
	if p == nil || p.Texto != largo || p.Lineas != 0 {
		t.Fatalf("el fallo largo no va en un párrafo entero: %+v", p)
	}
	if quiero := ui.AltoParrafo(p, p.Size().Width); p.Size().Height < quiero || alto <= AltoBandaAviso {
		t.Errorf("el párrafo tiene %v de los %v que pide, en una banda de %v", p.Size().Height, quiero, alto)
	}
	if _, alto := bandaRoja(tema.Claro, "Sin conexión.", 328); alto != AltoBandaAviso {
		t.Errorf("un fallo corto mide %v; quiero %v", alto, AltoBandaAviso)
	}
}

// TestLaCestaDelTelefonoNoTieneSuPropioScroll: con el ticket debajo del catálogo se ven
// todas las líneas y corre la página; al lado, la cesta conserva su `max-height`.
//
// ROJO con el tope de 16rem en todas las ventanas: el dedo se quedaba atrapado dentro.
func TestLaCestaDelTelefonoNoTieneSuPropioScroll(t *testing.T) {
	tpv := NuevoTPV(traductor(t))
	for _, p := range productosTPV()[:3] {
		tpv.Modificar(p, 1)
	}
	for _, c := range []struct {
		ventana float32
		scroll  bool
	}{{360, false}, {1440, true}} {
		tpv.Ventana = c.ventana
		o, alto := tpv.lineas(tema.Claro, 296)
		o.Resize(fyne.NewSize(296, alto))
		if got := contieneTipo[*container.Scroll](o); got != c.scroll {
			t.Errorf("a %v, la cesta con scroll propio = %v (alto %v)", c.ventana, got, alto)
		}
	}
}

// TestLaCuentaDeLaTeselaVaSiempreALaDerecha: también cuando el precio la baja de renglón.
//
// ROJO con la cuenta a la izquierda al envolver: en la rejilla del teléfono bailaba de un
// lado al otro según lo largo del precio.
func TestLaCuentaDeLaTeselaVaSiempreALaDerecha(t *testing.T) {
	te := NuevaTeselaTPV(productosTPV()[0], 1, nil)
	te.Precio, te.Movil = "Configura precio e IVA", true
	const x, w = 10, 130
	if !te.envuelveAbajo(w) {
		t.Fatal("el caso no envuelve: la prueba no mira lo que dice")
	}
	r := test.WidgetRenderer(te).(*teselaTPVRenderer)
	r.colocarAbajo(x, 200, w)
	if got := r.cifra.Position().X; got < x+w-LadoCuentaTPV {
		t.Errorf("la cuenta cae en x=%v; quiero de %v en adelante", got, x+w-LadoCuentaTPV)
	}
}
