// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// carteraFalsa contesta lo que el ERP de este dispositivo no calcula: la antigüedad de los
// dos lados y `bajos` productos por debajo de su mínimo.
func (c *taller) carteraFalsa(bajos int) {
	productos := make([]string, bajos)
	for i := range productos {
		productos[i] = fmt.Sprintf(`{"id":"p%d","nombre":"Pieza %d","stock":"%d","minimo":"20","unidad":"ud"}`, i+1, i+1, i)
	}
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/cobros/antiguedad") && r.URL.Query().Get("tipo") == SaldoPagos:
			return contesta(http.StatusOK, `{"tramos":[{"tramo":"al_dia","centimos":0},{"tramo":"1_30","centimos":5000}],"total":5000,"vencido":5000}`), nil
		case strings.HasSuffix(r.URL.Path, "/cobros/antiguedad"):
			return contesta(http.StatusOK, `{"tramos":[{"tramo":"al_dia","centimos":30000},{"tramo":"1_30","centimos":10000}],"total":40000,"vencido":10000}`), nil
		case strings.HasSuffix(r.URL.Path, "/inventario/bajo-minimo"):
			return contesta(http.StatusOK, `{"productos":[`+strings.Join(productos, ",")+`]}`), nil
		}
		return seguir()
	}
}

// enlace es el texto pulsable con ese nombre, o nil.
func (c *taller) enlace(nombre string) *ui.Enlace {
	var e *ui.Enlace
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Enlace); ok && x.Nombre == nombre {
			e = x
		}
	})
	return e
}

func (c *taller) pulsarEnlace(nombre string) {
	c.t.Helper()
	e := c.enlace(nombre)
	if e == nil {
		c.t.Fatalf("no hay enlace «%s»; dice: %s", nombre, strings.Join(textosDe(c.encima()), " "))
	}
	test.Tap(e)
}

// TestLaAntiguedadMiraCobrosYPagos es `AntiguedadCartera`: con las facturas de proveedor
// encendidas se cambia de lado, y el tramo que se abre es el del lado que se mira.
//
// VISTO EN ROJO: abriendo siempre las facturas de cliente, el tramo de los pagos dice que no
// hay nada pendiente.
func TestLaAntiguedadMiraCobrosYPagos(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Suministros Ana", "tipo": "organizacion"})
	compra := c.crear(api.ERPFacturaCompra, map[string]any{
		"proveedor": ana.ID, "fecha": "2026-08-14", "vencimiento": "2026-09-13", "base": 4132, "iva": 868, "total": 5000,
	})
	m, _ := c.p.modeloPorClave(api.ERPFacturaCompra)
	i := slices.IndexFunc(m.Estados, func(e api.ERPOpcion) bool { return slices.Contains(estadosAbiertos, e.Valor) })
	if i < 0 {
		t.Fatalf("las facturas de proveedor no tienen estado abierto: %+v", m.Estados)
	}
	c.estado(api.ERPFacturaCompra, compra.ID, m.Estados[i].Valor)
	c.carteraFalsa(0)
	c.p.Abrir(Modelo{})
	c.p.cargarPortada()
	c.dice(c.p.t("aging.receivables"), c.p.t("aging.overdue", i18n.Vars{"amount": i18n.FormatCurrency("es", 10_000)}))

	grupo := c.p.inicio.saldos
	if grupo == nil || !c.p.inicio.ConPagos {
		t.Fatal("no se pueden mirar los pagos")
	}
	grupo.Elegir(1)
	c.dice(c.p.t("aging.overdue", i18n.Vars{"amount": i18n.FormatCurrency("es", 5_000)}))
	if c.p.inicio.saldos != grupo || grupo.Elegida != 1 {
		t.Error("al repintar se rehízo el conmutador, y perdería el foco")
	}
	c.pulsarEnlace(c.p.t("aging.show", i18n.Vars{"name": c.p.t("aging.days1to30")}))
	c.dice(m.Etiqueta, "Suministros Ana", i18n.FormatCurrency("es", 5_000))
	c.p.lienzo.Overlays().Remove(c.p.lienzo.Overlays().Top())

	// Apagar la facturación se lleva su tarjeta sin recargar la portada.
	facturacion := c.p.Catalogo.Modulos[slices.IndexFunc(c.p.Catalogo.Modulos, func(x Modulo) bool { return x.Clave == "facturacion" })]
	c.p.cambiarModulo(facturacion, false)
	c.calla(c.p.t("aging.title"))
	c.p.cambiarModulo(facturacion, true)
	c.dice(c.p.t("aging.title"))
}

// TestLasBarrasDeLaAntiguedad: cada tramo llena la parte que es del total, la más corta aún
// se ve, y sin facturas de proveedor no se ofrece mirar los pagos.
//
// VISTO EN ROJO: sin el mínimo del 2 %, la de un céntimo se queda en nada.
func TestLasBarrasDeLaAntiguedad(t *testing.T) {
	for _, x := range []struct {
		centimos, total int64
		quiere          float32
	}{{0, 100, 0}, {5, 0, 0}, {1, 1_000_000, 0.02}, {1, 3, 0.33}, {100, 100, 1}} {
		if got := anchoDeTramo(x.centimos, x.total); got != x.quiere {
			t.Errorf("%d de %d llena %v; quiero %v", x.centimos, x.total, got, x.quiere)
		}
	}
	b := NuevaBienvenida(traductor(t))
	b.Antiguedad = &api.ERPAntiguedad{Total: 40000, Vencido: 10000, Tramos: []api.ERPTramoAntiguedad{
		{Tramo: "al_dia", Centimos: 30000}, {Tramo: "mas_90", Centimos: 10000},
	}}
	o, alto := b.tarjetaAntiguedad(tema.Claro, 600)
	o.Resize(fyne.NewSize(600, alto))
	var carriles, llenas []*canvas.Rectangle
	recorrer(o, func(x fyne.CanvasObject) {
		r, ok := x.(*canvas.Rectangle)
		if !ok || r.Size().Height != tema.Espacio(2) {
			return
		}
		if r.FillColor == tema.Color("bg-subtle", tema.Claro) {
			carriles = append(carriles, r)
		} else {
			llenas = append(llenas, r)
		}
	})
	if len(carriles) != 2 || len(llenas) != 2 {
		t.Fatalf("%d carriles y %d barras", len(carriles), len(llenas))
	}
	cerca(t, "la barra de más de 90 días", llenas[1].Size().Width, carriles[1].Size().Width/4)
	if llenas[0].FillColor != tema.Color("success", tema.Claro) || llenas[1].FillColor != tema.Color("danger", tema.Claro) {
		t.Error("lo que no vence y lo más viejo no llevan su color")
	}
	if b.saldos != nil {
		t.Error("ofrece mirar los pagos sin facturas de proveedor")
	}
}

// TestBajoMinimoLlevaATodosLosProductos es el «Ver todos (+N)» de `BajoMinimo`: la tarjeta
// cuenta los que faltan, enseña seis y lleva al resto.
//
// VISTO EN ROJO: sin el enlace no hay adónde ir desde la tarjeta.
func TestBajoMinimoLlevaATodosLosProductos(t *testing.T) {
	c := nuevoTaller(t, "productos", "inventario")
	c.carteraFalsa(8)
	c.p.Abrir(Modelo{})
	c.p.cargarPortada()
	mas := c.p.t("stock.more", i18n.Vars{"count": 2})
	c.dice(c.p.t("stock.title"), "Pieza 6", c.p.t("stock.levels", i18n.Vars{"stock": "5 ud", "min": "20"}), mas)
	c.calla("Pieza 7")
	var cuenta bool
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Insignia); ok && x.Texto == "8" {
			cuenta = true
		}
	})
	if !cuenta {
		t.Error("no dice cuántos faltan en total")
	}
	c.pulsarEnlace(mas)
	if c.p.lista.Modelo.Clave != "producto" {
		t.Errorf("lleva a %q", c.p.lista.Modelo.Clave)
	}

	c.carteraFalsa(6)
	c.p.Abrir(Modelo{})
	c.p.cargarPortada()
	c.dice("Pieza 6")
	if c.enlace(c.p.t("stock.more", i18n.Vars{"count": 0})) != nil {
		t.Error("con los seis a la vista no hay más que ver")
	}
}

// TestElEstadoDeCuentaAbreSusFacturas es `EstadoCuentaContacto`: cada factura dice su
// estado con el nombre del catálogo, lleva el importe a la derecha y se abre al pulsarla.
//
// VISTO EN ROJO: sin AlAbrirDocumento no hay fila que pulsar.
func TestElEstadoDeCuentaAbreSusFacturas(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	f := c.factura(ana.ID, "2026-09-02", "2026-10-02", 12_100)
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		if !strings.HasSuffix(r.URL.Path, "/estado-cuenta") {
			return seguir()
		}
		return contesta(http.StatusOK, `{"ventas":{"facturado":12100,"pendiente":12100},"documentos":[{"id":"`+f.ID+
			`","modelo":"factura_venta","ref":"`+f.Ref+`","fecha":"2026-09-02","estado":"confirmado","total":12100}]}`), nil
	}
	c.p.abrirRegistro("contacto", ana.ID)
	m, _ := c.p.modeloPorClave(api.ERPFacturaVenta)
	estado, total := RotuloEstado(m, "confirmado"), i18n.FormatCurrency("es", 12_100)
	if estado == "confirmado" {
		t.Fatal("el catálogo no le pone nombre a «confirmado»; la prueba no vale")
	}
	c.dice(c.p.t("account.title"), estado)
	fecha := diaLegible(c.p.ficha.loc, "2026-09-02")
	c.pulsarFila(strings.Join([]string{f.Ref, fecha, estado, total}, " "))
	if c.p.ficha == nil || c.p.ficha.Registro == nil || c.p.ficha.Registro.ID != f.ID {
		t.Error("pulsar la factura no la abre")
	}

	fila, _ := filaDocumentoCuenta(tema.Claro, f.Ref, fecha, estado, ui.InsigniaNeutra, total, 700)
	fila.Resize(fila.MinSize().Max(fyne.NewSize(700, 0)))
	recorrer(fila, func(o fyne.CanvasObject) {
		if x, ok := o.(*canvas.Text); ok && x.Text == total {
			cerca(t, "el borde derecho del importe", x.Position().X+ui.Medir(total, tema.TextoSM, ui.Normal).Width, 700-HuecoUno)
		}
	})
}

// TestEncenderUnAreaPreguntaAntes es `abrirModeloDeArea`: abrir un modelo de un área apagada
// la enciende para toda la organización, así que se pregunta, y no se abre hasta que está.
//
// VISTO EN ROJO: encendiendo sin preguntar, como antes, se abre el área y no sale el diálogo.
func TestEncenderUnAreaPreguntaAntes(t *testing.T) {
	c := nuevoTaller(t)
	c.p.Abrir(Modelo{})
	i := slices.IndexFunc(c.p.Catalogo.Modulos, func(x Modulo) bool { return x.Clave == "eventos" })
	area := c.p.Catalogo.Modulos[i]
	pulsar := func() {
		t.Helper()
		var chip *Chip
		recorrer(c.encima(), func(o fyne.CanvasObject) {
			if x, ok := o.(*Chip); ok && x.Rotulo == area.Modelos[0].Etiqueta {
				chip = x
			}
		})
		if chip == nil {
			t.Fatalf("no hay «%s» en la portada", area.Modelos[0].Etiqueta)
		}
		test.Tap(chip)
	}
	pulsar()
	c.dice(c.p.t("welcome.enableConfirmTitle", i18n.Vars{"module": area.Etiqueta}))
	c.pulsar("ui.cancel")
	if c.red.con("POST modulos/eventos") != 0 || c.p.lista.Modelo.Clave == "evento" {
		t.Fatal("se encendió el área sin que nadie dijera que sí")
	}
	pulsar()
	c.pulsar("welcome.enable")
	if !slices.Contains(c.p.Catalogo.Activos, "eventos") || c.p.lista.Modelo.Clave != "evento" {
		t.Errorf("activos %v, abierto %q", c.p.Catalogo.Activos, c.p.lista.Modelo.Clave)
	}
	enciende := slices.IndexFunc(c.red.pedidas, func(s string) bool { return strings.HasPrefix(s, "POST modulos/eventos") })
	lista := slices.IndexFunc(c.red.pedidas, func(s string) bool { return strings.HasPrefix(s, "GET evento/?") })
	if enciende < 0 || lista < enciende {
		t.Errorf("la lista se pidió (%d) antes de encender el área (%d)", lista, enciende)
	}

	mods := []Modulo{
		{Clave: "a", Dependencias: []string{"b"}},
		{Clave: "b", Etiqueta: "B", Dependencias: []string{"c", "a"}},
		{Clave: "c", Etiqueta: "C"},
	}
	if got := arrastradas(mods[0], mods, []string{"b"}); !slices.Equal(got, []string{"C"}) {
		t.Errorf("arrastra %v; lo que necesita lo que necesita también cuenta", got)
	}
}

// TestLosBotonesDeFicherosSeExplican: el `title` de «Añadir avisos a mi calendario» y el de
// «Importar» dicen lo que el rótulo no.
//
// VISTO EN ROJO: sin la pista, ninguno de los tres se explica.
func TestLosBotonesDeFicherosSeExplican(t *testing.T) {
	c := nuevoTaller(t)
	ayudas := func() (out []string) {
		recorrer(c.encima(), func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Pista); ok {
				out = append(out, x.Rotulo)
			}
		})
		return out
	}
	c.p.ElegirFicheros = func(func([]string)) {}
	for modelo, clave := range map[string]string{"contacto": "list.importHint", api.ERPFacturaCompra: "list.importInvoicesHint"} {
		c.abrir(modelo)
		if as := ayudas(); !slices.Contains(as, c.p.t(clave)) {
			t.Errorf("%s no explica «Importar»: %q", modelo, as)
		}
	}
	c.p.IrA(VistaObligaciones)
	if as := ayudas(); !slices.Contains(as, c.p.t("obligations.icsHint")) {
		t.Errorf("el calendario no se explica: %q", as)
	}
}
