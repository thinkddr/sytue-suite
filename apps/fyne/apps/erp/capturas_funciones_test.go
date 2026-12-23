// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestCapturasDeLasFunciones deja en SYTUE_CAPTURAS cada pantalla y cada diálogo de las
// funciones de la app, en claro y en oscuro, a 1280 y a 390, con el ERP local por detrás.
// Son para mirarlas: no comprueban nada por sí solas.
func TestCapturasDeLasFunciones(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	c := nuevaTienda(t)
	for _, m := range []string{"crm", "eventos", "contabilidad", "facturacion"} {
		if _, err := c.svc.CambiarModulo(t.Context(), m, true); err != nil {
			t.Fatal(err)
		}
	}
	c.p.Arrancar()
	ana := c.crear("contacto", map[string]any{"nombre": "Ferretería Óscar e Hijos, Sociedad Limitada", "tipo": "organizacion", "nif": "B12345674", "correo": "pagos@ferreteria.example.test"})
	luis := c.crear("contacto", map[string]any{"nombre": "Luis Prieto", "tipo": "persona"})
	facturas := make([]Registro, 0, 5)
	for i, x := range []struct {
		cliente, fecha, vence string
		total                 int64
	}{
		{ana.ID, "2026-05-02", "2026-06-01", 1_234_567},
		{ana.ID, "2026-07-02", "2026-08-01", 24_200},
		{luis.ID, "2026-08-10", "2026-09-10", 36_300},
		{ana.ID, "2026-09-02", "2026-10-02", 121_000},
		{luis.ID, "2026-09-12", "2026-11-28", 9_900},
	} {
		f := c.borrador(x.cliente, x.fecha, x.vence, x.total)
		if _, err := c.svc.Asentar(t.Context(), api.ERPFacturaVenta, f.ID); err != nil {
			t.Fatal(i, err)
		}
		f, _ = c.svc.Obtener(t.Context(), api.ERPFacturaVenta, f.ID)
		facturas = append(facturas, f)
	}
	gasto := c.crear(api.ERPFacturaCompra, map[string]any{"proveedor": luis.ID, "fecha": "2026-09-01", "vencimiento": "2026-10-20", "base": 50_000, "iva": 10_500, "total": 60_500})
	if _, err := c.svc.Asentar(t.Context(), api.ERPFacturaCompra, gasto.ID); err != nil {
		t.Fatal(err)
	}
	for i, n := range []string{"Reforma de la nave de Getafe", "Mantenimiento anual", "Ampliación del almacén y cambio de la instalación eléctrica"} {
		r := c.crear("oportunidad", map[string]any{"nombre": n, "cliente": ana.ID, "importe": 1_000_000 * (i + 1)})
		if i == 1 {
			c.estado("oportunidad", r.ID, "propuesta")
		}
	}
	for i := range 6 {
		c.crear("evento", map[string]any{"nombre": "Visita " + strconv.Itoa(i+1) + " a la obra", "fecha_inicio": "2026-09-10T0" + strconv.Itoa(i+1) + ":00:00Z"})
	}
	c.crear("evento", map[string]any{"nombre": "Feria del bricolaje", "fecha_inicio": "2026-09-21T09:00:00Z", "fecha_fin": "2026-09-24T18:00:00Z"})
	p := c.p

	lista := func(modelo string, modo ModoLista) *Lista {
		l := c.abrir(modelo)
		l.AlModo(modo)
		return l
	}
	alFinal := func() {
		recorrer(p.lienzo.Content(), func(o fyne.CanvasObject) {
			if s, ok := o.(*container.Scroll); ok {
				s.ScrollToBottom()
			}
		})
	}
	aTexto := func(s string) {
		recorrer(p.scrollMain.Content, func(o fyne.CanvasObject) {
			if x, ok := o.(*canvas.Text); ok && x.Text == s {
				d := fyne.CurrentApp().Driver()
				p.scrollMain.Offset.Y = d.AbsolutePositionForObject(x).Y - d.AbsolutePositionForObject(p.scrollMain.Content).Y - 40
				p.scrollMain.Refresh()
			}
		})
	}
	escenas := []struct {
		nombre string
		hacer  func()
	}{
		{"lista-filtrada", func() {
			lista(api.ERPFacturaVenta, ModoTabla)
			p.ponerFiltro(FiltroCampo{Campo: "cliente", Valor: ana.ID, Texto: "Ferretería Óscar e Hijos, Sociedad Limitada"})
		}},
		{"lista-columnas", func() {
			l := lista(api.ERPFacturaVenta, ModoTabla)
			l.Columnas = ColumnasPosibles(l.Modelo)
			p.Repintar()
		}},
		{"filtro", func() { lista(api.ERPFacturaVenta, ModoTabla); p.abrirFiltro() }},
		{"vistas", func() {
			lista(api.ERPFacturaVenta, ModoTabla)
			p.recordarEn("vistas", api.ERPFacturaVenta, []VistaGuardada{{Nombre: "Las de Ferretería Óscar sin cobrar, de mayor a menor"}, {Nombre: "Este mes"}})
			p.abrirVistas()
		}},
		{"columnas", func() { lista(api.ERPFacturaVenta, ModoTabla); p.abrirColumnas() }},
		{"tablero", func() { lista("oportunidad", ModoTablero) }},
		{"calendario", func() { lista("evento", ModoCalendario) }},
		{"recordatorios", func() {
			l := lista(api.ERPFacturaVenta, ModoTabla)
			for _, f := range facturas {
				l.Marcadas[f.ID] = true
			}
			p.recordarLote()
		}},
		{"ficha-factura", func() { lista(api.ERPFacturaVenta, ModoTabla); p.AbrirFicha(facturas[1]) }},
		{"ficha-contacto", func() {
			lista("contacto", ModoTabla)
			p.AbrirFicha(ana)
			p.ficha.Relacionados.alPlegar()
			alFinal()
		}},
		{"rectificar", func() {
			lista(api.ERPFacturaVenta, ModoTabla)
			p.AbrirFicha(facturas[1])
			p.rectificar(p.ficha)
		}},
		{"duplicado", func() {
			lista("contacto", ModoTabla)
			p.abrirFicha(nil, nil)
			p.ficha.fijar("nif", "B12345674")
			p.mirarDuplicados(p.ficha)
			p.Repintar()
		}},
		{"portada", func() {
			p.Abrir(Modelo{})
			p.cargarPortada()
			p.inicio.Antiguedad = &api.ERPAntiguedad{Total: 1_425_967, Vencido: 1_295_067, Tramos: []api.ERPTramoAntiguedad{
				{Tramo: "al_dia", Centimos: 130_900, Documentos: 2},
				{Tramo: "1_30", Centimos: 36_300, Documentos: 1},
				{Tramo: "31_60", Centimos: 24_200, Documentos: 1},
				{Tramo: "61_90"},
				{Tramo: "mas_90", Centimos: 1_234_567, Documentos: 1},
			}}
			p.Repintar()
			aTexto(p.t("aging.title"))
		}},
		{"tramo", func() { p.Abrir(Modelo{}); p.verTramo("1_30") }},
		{"resultados", func() { p.IrA(VistaResultados); p.cambiarPeriodo("todo") }},
		{"libro", func() {
			p.IrA(VistaLibro)
			p.cambiarPeriodo("propio")
			p.cambiarFechas("2026-05-01", "2026-09-30")
		}},
		{"tarea", func() { p.IrA(VistaTareas); p.nuevaTarea() }},
		{"tpv", func() {
			p.IrA(VistaTPV)
			p.tpv.Lineas = nil
			p.tpv.Medio = api.ERPMedioEfectivo
			p.tpv.Modificar(c.pan, 2)
			p.tpv.Modificar(c.cafe, 1)
			p.tpv.PonerRecibido(2000)
			p.tpv.avisosAparcada = []AvisoAparcada{{Que: "precio", Nombre: "Café", Antes: 1000, Ahora: 1100}}
			p.Repintar()
		}},
		{"tpv-cobro", func() { p.IrA(VistaTPV); p.Repintar(); alFinal() }},
		{"arqueo", func() {
			p.IrA(VistaTPV)
			p.cerrarCajaTPV()
			c.escribir("pos.openingFloat", "50")
			c.escribir("pos.countedCash", "49")
		}},
		{"aparcadas", func() {
			p.IrA(VistaTPV)
			p.tpv.Lineas = nil
			if len(p.tpv.aparcadas) == 0 {
				p.tpv.Modificar(c.pan, 2)
				p.tpv.PonerCliente(ana.ID, NombreDe(ana))
				p.aparcarTPV()
				p.tpv.Modificar(c.cafe, 3)
				p.tpv.Modificar(c.pan, 2)
				p.aparcarTPV()
			}
			p.verAparcadasTPV()
		}},
	}
	w := c.w
	apariencia := fyne.CurrentApp().Settings().Theme()
	defer func() {
		tema.Elegir("")
		fyne.CurrentApp().Settings().SetTheme(apariencia)
	}()
	for _, m := range []struct {
		nombre string
		tam    fyne.Size
		dedo   bool
	}{{"1280", fyne.NewSize(1280, 800), false}, {"390", fyne.NewSize(390, 844), true}} {
		volver := ui.TactilDePrueba(m.dedo)
		for _, variante := range []string{"claro", "oscuro"} {
			tema.Elegir(variante)
			fyne.CurrentApp().Settings().SetTheme(apariencia)
			w.Resize(m.tam)
			p.Ventana = m.tam
			for _, e := range escenas {
				p.ficha = nil
				e.hacer()
				for _, a := range p.avisos.Avisos() {
					p.avisos.Descartar(a)
				}
				fyne.DoAndWait(func() {})
				f, err := os.Create(filepath.Join(dir, e.nombre+"-"+m.nombre+"-"+variante+".png")) //nolint:gosec // la ruta la pone quien lanza el test
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, w.Canvas().Capture()); err != nil {
					t.Fatal(err)
				}
				_ = f.Close()
				for _, o := range p.lienzo.Overlays().List() {
					p.lienzo.Overlays().Remove(o)
				}
			}
		}
		volver()
	}
}
