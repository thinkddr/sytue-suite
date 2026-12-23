// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/correo"
	localerp "git.sytue.eu/sytue/one/apps/nucleo/local/erp"
)

// Las pruebas de estas funciones van contra el ERP de la edición local, que cumple el mismo
// contrato que el servicio: filtra, asienta, cierra cajas y rectifica de verdad, en una
// carpeta temporal. El correo es de mentira: se apunta y no sale nada.

// correoDeMentira apunta a quién se mandó; falla es lo que contesta el servidor de correo.
type correoDeMentira struct {
	mandados []string
	falla    func(para string) error
}

func (c *correoDeMentira) Cuentas() ([]correo.Cuenta, error) {
	return []correo.Cuenta{{ID: "c1", Direccion: "taller@example.test"}}, nil
}

func (c *correoDeMentira) Enviar(_ context.Context, _ string, para []string, _ []byte) error {
	if c.falla != nil {
		if err := c.falla(para[0]); err != nil {
			return err
		}
	}
	c.mandados = append(c.mandados, para...)
	return nil
}

// pinchazo va delante del ERP local: apunta lo pedido y puede contestar por él.
type pinchazo struct {
	base    http.RoundTripper
	mu      sync.Mutex
	pedidas []string
	// antes contesta en su lugar; nil, que siga.
	antes func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error)
}

func (x *pinchazo) RoundTrip(r *http.Request) (*http.Response, error) {
	x.mu.Lock()
	x.pedidas = append(x.pedidas, r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/v1/")+"?"+r.URL.RawQuery)
	x.mu.Unlock()
	seguir := func() (*http.Response, error) { return x.base.RoundTrip(r) }
	if x.antes != nil {
		if resp, err := x.antes(r, seguir); resp != nil || err != nil {
			if resp != nil {
				resp.Request = r
			}
			return resp, err
		}
	}
	return seguir()
}

func (x *pinchazo) con(prefijo string) (n int) {
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, p := range x.pedidas {
		if strings.HasPrefix(p, prefijo) {
			n++
		}
	}
	return n
}

func contesta(estado int, cuerpo string) *http.Response {
	return &http.Response{
		StatusCode: estado, Status: strconv.Itoa(estado), Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(cuerpo)),
	}
}

type recuerdosDePrueba map[string]string

func (r recuerdosDePrueba) Leer(k string) string { return r[k] }
func (r recuerdosDePrueba) Poner(k, v string)    { r[k] = v }

// taller es una empresa entera: su pantalla, su servicio, su correo y sus recuerdos.
type taller struct {
	t      *testing.T
	p      *Pantalla
	w      fyne.Window
	svc    *api.ERP
	red    *pinchazo
	correo *correoDeMentira
}

func nuevoTaller(t *testing.T, modulos ...string) *taller {
	t.Helper()
	cat, obl, err := localerp.Cargar()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	alm, err := localerp.Abrir(dir, cat)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = alm.Cerrar() })
	srv := localerp.NuevoServidor(cat, obl, alm)
	c := &taller{t: t, correo: &correoDeMentira{}}
	srv.PonerCorreo(c.correo)
	c.red = &pinchazo{base: srv.Cliente().Transport}
	c.svc = api.NewERP(localerp.Base, nil, &http.Client{Transport: c.red}, "es")
	ctx := t.Context()
	if _, err := c.svc.GuardarOrganizacion(ctx, api.ERPOrganizacion{Nombre: "Taller Ruiz", NIF: "B12345678", Pais: "ES", Forma: "sl", CP: "28013"}); err != nil {
		t.Fatal(err)
	}
	for _, m := range append([]string{"facturacion", "contactos"}, modulos...) {
		if _, err := c.svc.CambiarModulo(ctx, m, true); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
	diario, err := almacen.AbrirDiario(ctx, filepath.Join(dir, "caja"))
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductor(t), c.svc, nil)
	p.fondo = func(f func()) { f() }
	p.Recuerdos = recuerdosDePrueba{}
	p.AparcadasTPV = NuevasAparcadasTPV(diario, func() string { return "ana" })
	p.Yo = func() string { return localerp.Persona }
	w := test.NewWindow(p.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 800))
	t.Cleanup(w.Close)
	p.lienzo, p.Ventana = w.Canvas(), fyne.NewSize(1280, 800)
	c.p, c.w = p, w
	p.Arrancar()
	return c
}

func (c *taller) crear(modelo string, data map[string]any) Registro {
	c.t.Helper()
	r, err := c.svc.Crear(c.t.Context(), modelo, data)
	if err != nil {
		c.t.Fatalf("crear %s: %v", modelo, err)
	}
	return r
}

func (c *taller) estado(modelo, id, estado string) {
	c.t.Helper()
	if _, err := c.svc.CambiarEstado(c.t.Context(), modelo, id, estado); err != nil {
		c.t.Fatalf("%s a %s: %v", modelo, estado, err)
	}
}

// borrador crea una factura a ese cliente, y factura la deja emitida.
func (c *taller) borrador(cliente, fecha, vence string, total int64) Registro {
	c.t.Helper()
	return c.crear(api.ERPFacturaVenta, map[string]any{
		"cliente": cliente, "fecha": fecha, "vencimiento": vence, "base": total * 100 / 121, "iva": total - total*100/121, "total": total,
	})
}

func (c *taller) factura(cliente, fecha, vence string, total int64) Registro {
	c.t.Helper()
	r := c.borrador(cliente, fecha, vence, total)
	c.estado(api.ERPFacturaVenta, r.ID, "confirmado")
	r, err := c.svc.Obtener(c.t.Context(), api.ERPFacturaVenta, r.ID)
	if err != nil {
		c.t.Fatal(err)
	}
	return r
}

func (c *taller) abrir(modelo string) *Lista {
	c.t.Helper()
	m, ok := c.p.modeloPorClave(modelo)
	if !ok {
		c.t.Fatalf("no hay %s", modelo)
	}
	c.p.Abrir(m)
	return c.p.lista
}

// encima es la capa de delante: el diálogo abierto, o la pantalla.
func (c *taller) encima() fyne.CanvasObject {
	if o := c.p.lienzo.Overlays().Top(); o != nil {
		return o
	}
	return c.p.lienzo.Content()
}

// sinHuecos quita los espacios: un texto tabular se pinta letra a letra, y un párrafo,
// línea a línea.
func sinHuecos(s string) string { return strings.Join(strings.Fields(s), "") }

func (c *taller) dice(textos ...string) {
	c.t.Helper()
	todo := strings.Join(textosDe(c.encima()), " ")
	for _, s := range textos {
		if !strings.Contains(sinHuecos(todo), sinHuecos(s)) {
			c.t.Errorf("no dice «%s»; dice: %s", s, todo)
		}
	}
}

func (c *taller) calla(s string) {
	c.t.Helper()
	if strings.Contains(sinHuecos(strings.Join(textosDe(c.encima()), "")), sinHuecos(s)) {
		c.t.Errorf("dice «%s» y no debe", s)
	}
}

// pulsar toca el botón de delante con ese texto (o ese nombre), que tiene que poderse.
func (c *taller) pulsar(clave string, vars ...i18n.Vars) {
	c.t.Helper()
	c.pulsarTexto(c.p.t(clave, vars...))
}

func (c *taller) pulsarTexto(texto string) {
	c.t.Helper()
	var b *ui.Boton
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Boton); ok && x.Visible() && (x.Texto == texto || x.Rotulo == texto) {
			b = x
		}
	})
	if b == nil {
		c.t.Fatalf("no hay botón «%s»; dice: %s", texto, strings.Join(textosDe(c.encima()), " "))
	}
	if b.Inerte {
		c.t.Fatalf("«%s» no se puede pulsar", texto)
	}
	test.Tap(b)
}

// pulsarFila toca una fila de una lista por su nombre.
func (c *taller) pulsarFila(nombre string) {
	c.t.Helper()
	var f *ui.FilaPulsable
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.FilaPulsable); ok && x.Nombre == nombre {
			f = x
		}
	})
	if f == nil {
		c.t.Fatalf("no hay fila «%s»; dice: %s", nombre, strings.Join(textosDe(c.encima()), " "))
	}
	test.Tap(f)
}

func (c *taller) hayBoton(clave string, vars ...i18n.Vars) bool {
	texto, hay := c.p.t(clave, vars...), false
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Boton); ok && x.Visible() && (x.Texto == texto || x.Rotulo == texto) {
			hay = true
		}
	})
	return hay
}

// --- 4, 14 y 15: filtro, vistas y columnas --------------------------------------

func TestFiltroVistasYColumnasDeLaLista(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	luis := c.crear("contacto", map[string]any{"nombre": "Luis", "tipo": "persona"})
	c.factura(ana.ID, "2026-08-01", "2026-08-31", 12_100)
	c.factura(ana.ID, "2026-08-02", "2026-08-31", 24_200)
	c.factura(luis.ID, "2026-08-03", "2026-08-31", 36_300)
	l := c.abrir(api.ERPFacturaVenta)
	c.p.ponerFiltro(FiltroCampo{Campo: "cliente", Valor: ana.ID, Texto: "Ana"})
	if len(l.registros()) != 2 || l.Total != 2 || l.Todos != 2 || l.SumaDinero != 36_300 {
		t.Fatalf("filtrada: %d filas, %d de %d, suma %d", len(l.registros()), l.Total, l.Todos, l.SumaDinero)
	}
	c.dice("Cliente: Ana")

	// Se guarda con nombre y vuelve entera, también en otra sesión.
	if !c.p.recordarEn("vistas", api.ERPFacturaVenta, []VistaGuardada{{Nombre: "Las de Ana", Filtro: l.Filtro, Orden: "total", Asc: true}}) {
		t.Fatal("no se guardó")
	}
	l.AlQuitarFiltro()
	if len(l.registros()) != 3 || l.Filtro != (FiltroCampo{}) {
		t.Fatalf("sin filtro: %d filas", len(l.registros()))
	}
	c.p.abrirVistas()
	c.pulsarFila("Las de Ana")
	if len(l.registros()) != 2 || l.Orden.Campo != "total" || l.registros()[0].Data["total"] != float64(12_100) {
		t.Fatalf("la vista: %d filas, orden %+v", len(l.registros()), l.Orden)
	}

	// Una columna que ya no está en el catálogo se ignora; las demás, en su orden.
	c.p.Recuerdos.Poner(claveRecuerdo("columnas", api.ERPFacturaVenta), `["total","ya_no_existe","ref"]`)
	l = c.abrir(api.ERPFacturaVenta)
	if got := l.columnas(); slices.Contains(got, "ya_no_existe") || !slices.Contains(got, "total") || slices.Contains(got, "cliente") {
		t.Errorf("columnas: %v", got)
	}
	c.p.Recuerdos.Poner(claveRecuerdo("columnas", api.ERPFacturaVenta), `esto no es json`)
	if got := c.abrir(api.ERPFacturaVenta).columnas(); !slices.Contains(got, "cliente") {
		t.Errorf("con el recuerdo roto, las de siempre: %v", got)
	}
}

// Con muchas columnas elegidas la tabla se desplaza de lado; no se corta.
func TestLaTablaAnchaSeDesplaza(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	c.factura(ana.ID, "2026-08-01", "2026-08-31", 12_100)
	l := c.abrir(api.ERPFacturaVenta)
	if l.lado != nil {
		t.Fatal("con las de siempre no hace falta")
	}
	l.Columnas = ColumnasPosibles(l.Modelo)
	c.p.Repintar()
	if l.lado == nil || l.lado.AnchoContenido() <= l.lado.Size().Width {
		t.Fatalf("con %d columnas no se desplaza", len(l.Columnas))
	}
}

// --- 10: anterior y siguiente ----------------------------------------------------

func TestAnteriorYSiguientePreguntanAntes(t *testing.T) {
	c := nuevoTaller(t)
	for _, n := range []string{"Ana", "Berta", "Carla"} {
		c.crear("contacto", map[string]any{"nombre": n, "tipo": "persona"})
	}
	l := c.abrir("contacto")
	l.AlOrdenar(Orden{Campo: "nombre", Asc: true})
	rs := l.registros()
	c.p.AbrirFicha(rs[0])
	if c.p.vecina(-1) != nil {
		t.Error("la primera no tiene anterior")
	}
	c.pulsar("form.next")
	if c.p.ficha.Registro.ID != rs[1].ID {
		t.Fatalf("siguiente abre %s", NombreDe(*c.p.ficha.Registro))
	}
	// Con algo escrito se pregunta, y «Seguir editando» no mueve nada.
	c.p.ficha.fijar("nombre", "Berta Ruiz")
	c.pulsar("form.next")
	c.dice(c.p.t("form.discardMessage"))
	c.pulsar("form.keepEditing")
	if c.p.ficha.Registro.ID != rs[1].ID || c.p.ficha.Valores["nombre"] != "Berta Ruiz" {
		t.Fatal("se perdió lo escrito")
	}
	c.pulsar("form.next")
	c.pulsar("form.discard")
	if c.p.ficha.Registro.ID != rs[2].ID {
		t.Fatal("descartar no pasa a la siguiente")
	}
	if c.p.vecina(1) != nil {
		t.Error("la última no tiene siguiente")
	}
}

// --- 6: rectificativa -------------------------------------------------------------

func TestRectificativaEsUnBorradorEnNegativo(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona", "correo": "ana@example.test"})
	f := c.factura(ana.ID, "2026-08-01", "2026-08-31", 12_100)
	c.abrir(api.ERPFacturaVenta)
	c.p.AbrirFicha(f)
	asientos := c.red.con("POST factura_venta/" + f.ID + "/asentar")
	c.pulsar("rectify.action")
	c.dice(c.p.t("rectify.confirm", i18n.Vars{"ref": f.Ref}))
	if c.red.con("POST factura_venta/"+f.ID+"/rectificar") != 0 {
		t.Fatal("se creó sin preguntar")
	}
	c.pulsar("rectify.create")
	r := c.p.ficha.Registro
	if r == nil || r.ID == f.ID || r.Estado != "borrador" || r.Data["rectifica"] != f.ID || r.Data["total"] != float64(-12_100) || r.Data["tipo_factura"] != f.Data["tipo_factura"] {
		t.Fatalf("no se enseña el borrador: %+v", r)
	}
	if len(c.correo.mandados) != 0 || c.red.con("POST factura_venta/"+r.ID) != 0 || c.red.con("POST factura_venta/"+f.ID+"/asentar") != asientos {
		t.Error("el borrador se envió, se confirmó o se asentó solo")
	}
	// Un borrador no se rectifica, y la segunda vez se avisa de la que hay.
	if c.hayBoton("rectify.action") {
		t.Error("un borrador se ofrece a rectificar")
	}
	c.p.AbrirFicha(f)
	c.pulsar("rectify.action")
	c.dice(c.p.t("rectify.already", i18n.Vars{"list": r.Ref}))
	c.pulsar("ui.cancel")
	if n := c.red.con("POST factura_venta/" + f.ID + "/rectificar"); n != 1 {
		t.Errorf("rectificar se pidió %d veces", n)
	}
}

// --- 7: recordatorios en lote ----------------------------------------------------

func TestRecordatoriosNoEscribenDosVeces(t *testing.T) {
	c := nuevoTaller(t)
	cliente := func(nombre, correo string) string {
		d := map[string]any{"nombre": nombre, "tipo": "persona"}
		if correo != "" {
			d["correo"] = correo
		}
		return c.crear("contacto", d).ID
	}
	ana, eva, sin := cliente("Ana", "ana@example.test"), cliente("Eva", "eva@example.test"), cliente("Sin correo", "")
	luz := cliente("Luz", "luz@example.test")
	f1 := c.factura(ana, "2026-07-01", "2026-08-01", 12_100)
	f2 := c.factura(eva, "2026-07-02", "2026-08-02", 24_200)
	f3 := c.factura(sin, "2026-07-03", "2026-08-03", 100)
	f4 := c.factura(luz, "2026-07-04", "2026-08-04", 500)
	pagada := c.factura(ana, "2026-07-05", "2026-08-05", 100)
	c.estado(api.ERPFacturaVenta, pagada.ID, "pagado")
	sinVencer := c.factura(ana, "2026-09-01", "2026-12-31", 100)

	l := c.abrir(api.ERPFacturaVenta)
	for _, f := range []Registro{f1, f2, f3, f4, pagada, sinVencer} {
		l.Marcadas[f.ID] = true
	}
	if l.reclamables() != 4 {
		t.Fatalf("se ofrecen %d; quiere 4 (ni pagadas ni sin vencer)", l.reclamables())
	}
	x := c.p.recordarLote()
	c.dice("ana@example.test", "eva@example.test", c.p.t("remind.withoutEmail", i18n.Vars{"count": 1}), c.p.t("remind.skipped", i18n.Vars{"count": 2}))
	if len(c.correo.mandados) != 0 || len(x.pendientes()) != 3 {
		t.Fatalf("abrir la lista manda %v; pendientes %d", c.correo.mandados, len(x.pendientes()))
	}
	// A Luz se la quita de la lista.
	for _, f := range x.filas {
		if f.factura.ID == f4.ID {
			f.incluida = false
		}
	}
	x.repinta()

	// Ana lo recibe pero la respuesta se pierde, y el historial tampoco contesta; a Eva no
	// se lo admite su servidor.
	cortada := true
	c.correo.falla = func(para string) error {
		if para == "eva@example.test" && cortada {
			return errors.New("550 no existe")
		}
		return nil
	}
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		if !cortada || !strings.Contains(r.URL.Path, f1.ID) {
			return seguir()
		}
		if r.Method == http.MethodPost {
			if resp, err := seguir(); err == nil {
				_ = resp.Body.Close()
			}
		}
		return nil, errors.New("connection reset")
	}
	c.pulsar("remind.batchSend", i18n.Vars{"count": 2})
	c.dice(c.p.t("remind.result", i18n.Vars{"sent": 0, "failed": 2}), c.p.t("remind.unknown"))
	if !slices.Equal(c.correo.mandados, []string{"ana@example.test"}) {
		t.Fatalf("mandados: %v", c.correo.mandados)
	}

	// Repetir: a Ana ya le llegó y no se le escribe otra vez; a Eva, sí.
	cortada = false
	c.pulsar("action.retry")
	if !slices.Equal(c.correo.mandados, []string{"ana@example.test", "eva@example.test"}) {
		t.Errorf("tras reintentar: %v", c.correo.mandados)
	}
	c.dice(c.p.t("remind.result", i18n.Vars{"sent": 2, "failed": 0}))
	if c.hayBoton("action.retry") {
		t.Error("no queda nada que reintentar y se ofrece")
	}
	c.pulsar("action.close")

	// Y abrirlo otra vez el mismo día los trae desmarcados.
	ahora, antes := time.Now, ahora
	defer func() { ponerAhora(antes) }()
	ponerAhora(ahora)
	l.Marcadas = map[string]bool{f1.ID: true, f2.ID: true}
	if x := c.p.recordarLote(); len(x.pendientes()) != 0 {
		t.Errorf("hoy ya se les escribió y siguen marcadas %d", len(x.pendientes()))
	}
	c.dice(c.p.t("remind.today"))
}

func ponerAhora(f func() time.Time) { ahora = f }

// Lo que el servidor de correo dejó a medias no se repite solo: hay que volver a marcarlo.
func TestUnRecordatorioInciertoNoSeRepiteSolo(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona", "correo": "ana@example.test"})
	f := c.factura(ana.ID, "2026-07-01", "2026-08-01", 12_100)
	l := c.abrir(api.ERPFacturaVenta)
	l.Marcadas[f.ID] = true
	c.correo.falla = func(string) error { return correo.ErrEnvioIncierto }
	x := c.p.recordarLote()
	c.pulsar("remind.batchSend", i18n.Vars{"count": 1})
	if x.filas[0].fase != recordatorioFallo || x.filas[0].incluida || c.hayBoton("action.retry") {
		t.Errorf("queda para repetirse solo: %+v", x.filas[0])
	}
}

// Un 502 sin el código del servicio es de lo que hay por medio: no dice si salió.
func TestSoloElServicioSabeQueNoSalio(t *testing.T) {
	for _, x := range []struct {
		estado int
		cuerpo string
		quiere bool
	}{
		{http.StatusUnprocessableEntity, `{"error":{"code":"factura_no_enviable"}}`, true},
		{http.StatusBadGateway, `{"error":{"code":"correo_no_enviado"}}`, true},
		{http.StatusBadGateway, `Bad Gateway`, false},
		{http.StatusBadGateway, `{"error":{"code":"correo_incierto"}}`, false},
		{http.StatusServiceUnavailable, ``, false},
	} {
		c := nuevoTaller(t)
		c.red.antes = func(*http.Request, func() (*http.Response, error)) (*http.Response, error) {
			return contesta(x.estado, x.cuerpo), nil
		}
		e, _ := errors.AsType[*api.Error](c.svc.EnviarFactura(t.Context(), uuid.NewString(), "a@example.test", "a", "b", true))
		if got := seguroQueNoSalio(e); got != x.quiere {
			t.Errorf("%d %s: %v", x.estado, x.cuerpo, got)
		}
	}
}

// --- 11 y 12: duplicados y relacionados ------------------------------------------

func TestAvisoDeContactoDuplicado(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona", "nif": "12345678Z", "correo": "ana@example.test"})
	c.abrir("contacto")
	c.p.abrirFicha(nil, nil)
	f := c.p.ficha
	f.fijar("nombre", "Otra")
	f.fijar("nif", "12.345.678-z")
	c.p.mirarDuplicados(f)
	if len(f.Duplicados.hallados) != 1 || f.Duplicados.hallados[0].r.ID != ana.ID {
		t.Fatalf("por NIF: %+v", f.Duplicados.hallados)
	}
	c.dice(c.p.t("dup.nif", i18n.Vars{"name": "Ana"}))
	f.fijar("nif", "")
	f.fijar("correo", " ANA@example.test ")
	c.p.mirarDuplicados(f)
	if len(f.Duplicados.hallados) != 1 {
		t.Errorf("por correo: %+v", f.Duplicados.hallados)
	}
	f.fijar("correo", "otra@example.test")
	c.p.mirarDuplicados(f)
	if len(f.Duplicados.hallados) != 0 {
		t.Errorf("con otro correo sigue el aviso")
	}
	if c.red.con("POST contacto") != 1 {
		t.Error("avisar no es guardar")
	}
}

func TestRelacionadosDeUnContacto(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	luis := c.crear("contacto", map[string]any{"nombre": "Luis", "tipo": "persona"})
	for i := range PorClaseRelacionados + 1 {
		c.factura(ana.ID, "2026-08-0"+strconv.Itoa(i+1), "2026-08-31", 12_100)
	}
	c.factura(luis.ID, "2026-08-01", "2026-08-31", 100)
	c.abrir("contacto")
	c.p.AbrirFicha(ana)
	x := c.p.ficha.Relacionados
	if x == nil {
		t.Fatal("un contacto no enseña lo que apunta a él")
	}
	if !x.listo {
		x.alPlegar()
	}
	if len(x.grupos) != 1 || len(x.grupos[0].registros) != PorClaseRelacionados || !x.grupos[0].hayMas {
		t.Fatalf("grupos: %+v", x.grupos)
	}
	// «Ver todos» abre la lista acotada a este contacto, con su recuento.
	c.pulsar("related.all", i18n.Vars{"name": x.grupos[0].modelo.Etiqueta})
	if l := c.p.lista; l.Modelo.Clave != api.ERPFacturaVenta || l.Filtro.Valor != ana.ID || l.Total != PorClaseRelacionados+1 {
		t.Errorf("ver todos: %s %+v, %d", l.Modelo.Clave, l.Filtro, l.Total)
	}
}

// --- 3: tarea suelta --------------------------------------------------------------

func TestTareaSuelta(t *testing.T) {
	c := nuevoTaller(t)
	c.p.IrA(VistaTareas)
	c.pulsar("tasks.plan")
	d := c.encima()
	var resumen *ui.Entrada
	recorrer(d, func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok && resumen == nil {
			resumen = e
		}
	})
	resumen.PonerTexto("Pedir cita en Hacienda")
	c.pulsar("action.save")
	tareas, err := c.svc.Actividades(t.Context(), api.ERPFiltroActividades{})
	if err != nil || len(tareas) != 1 || tareas[0].Resumen != "Pedir cita en Hacienda" || tareas[0].Modelo != "" {
		t.Fatalf("%+v %v", tareas, err)
	}
	c.dice("Pedir cita en Hacienda")
}

// --- 19: tablero ------------------------------------------------------------------

func TestTableroDevuelveLaTarjetaSiNoSePuede(t *testing.T) {
	c := nuevoTaller(t, "crm")
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	r := c.crear("oportunidad", map[string]any{"nombre": "Reforma", "cliente": ana.ID})
	l := c.abrir("oportunidad")
	l.AlModo(ModoTablero)
	if got := len(l.Tablero.columnas["nuevo"].registros); got != 1 {
		t.Fatalf("en la primera etapa hay %d", got)
	}
	c.p.moverEtapa(l.Tablero, r, "calificada")
	if o, err := c.svc.Obtener(t.Context(), "oportunidad", r.ID); err != nil || o.Estado != "calificada" {
		t.Fatalf("no se movió: %v %v", o.Estado, err)
	}
	r.Estado = "calificada"
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		if r.Method == http.MethodPost {
			return contesta(http.StatusForbidden, `{"error":{"code":"sin_permiso","message":"no"}}`), nil
		}
		return seguir()
	}
	c.p.moverEtapa(l.Tablero, r, "ganada")
	if len(l.Tablero.columnas["ganada"].registros) != 0 || len(l.Tablero.columnas["calificada"].registros) != 1 {
		t.Errorf("la tarjeta no volvió: %+v", l.Tablero.columnas)
	}
	if !strings.Contains(l.Tablero.Fallo, "Reforma") || !strings.Contains(l.Tablero.Fallo, c.p.t("error.sinPermiso")) {
		t.Errorf("no dice por qué: %q", l.Tablero.Fallo)
	}
	// Lo que asienta o envía no se arrastra.
	for _, m := range c.p.Catalogo.Modulos {
		for _, x := range m.Modelos {
			if x.Contable && ConTablero(x) {
				t.Errorf("%s tiene tablero y asienta", x.Clave)
			}
		}
	}
}

// --- 20: calendario ---------------------------------------------------------------

func TestCalendarioDiceSiFalta(t *testing.T) {
	c := nuevoTaller(t, "eventos")
	c.crear("evento", map[string]any{"nombre": "Feria", "fecha_inicio": "2026-09-10T09:00:00Z", "fecha_fin": "2026-09-12T18:00:00Z"})
	l := c.abrir("evento")
	l.AlModo(ModoCalendario)
	if l.Calendario.Mes != "2026-09" || l.Calendario.datos == nil || !l.Calendario.datos.Completo {
		t.Fatalf("%+v", l.Calendario)
	}
	c.dice("Feria")
	c.calla(c.p.t("data.partial", i18n.Vars{"n": 1}))
	l.Calendario.datos.Completo = false
	c.p.Repintar()
	c.dice(c.p.t("data.partial", i18n.Vars{"n": 1}))
	l.Calendario.AlMes("2026-10")
	c.calla("Feria")
}

// --- 13 y 18: tramos y previsión --------------------------------------------------

func TestPrevisionYTramoNoCallanLoQueFalta(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	c.factura(ana.ID, "2026-07-01", "2026-09-13", 12_100) // 10 días
	c.factura(ana.ID, "2026-07-02", "2026-06-01", 24_200) // más de 90
	c.factura(ana.ID, "2026-09-02", "2026-10-02", 30_000) // sin vencer
	c.p.cargarPortada()
	b := c.p.inicio
	if b.Prevision == nil || !b.Prevision.Cobros.Completo || len(b.Prevision.Cobros.Registros) != 3 {
		t.Fatalf("previsión: %+v", b.Prevision)
	}
	b.Prevision.Cobros.Completo = false
	c.p.Repintar()
	c.dice(c.p.t("forecast.notice"), c.p.t("data.partial", i18n.Vars{"n": 3}))

	c.p.verTramo("1_30")
	c.dice(i18n.FormatCurrency("es", 12_100))
	c.calla(i18n.FormatCurrency("es", 24_200))
}

// --- 8, 9 y 17: el libro -----------------------------------------------------------

// El diario da 200 asientos como mucho: bajarlo entero no se come ninguno ni repite, aunque
// todos sean del mismo día, y si el servicio repite página no se entrega un libro mal.
func TestElDiarioEnteroNoSeDejaNinguno(t *testing.T) {
	c := nuevoTaller(t)
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	refs := map[string]bool{}
	for range 203 {
		f := c.borrador(ana.ID, "2026-09-10", "2026-10-10", 100)
		if _, err := c.svc.Asentar(t.Context(), api.ERPFacturaVenta, f.ID); err != nil {
			t.Fatal(err)
		}
	}
	todos, err := DiarioEntero(t.Context(), c.svc, "2026-09-01", "2026-09-30")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range todos {
		refs[a.Ref] = true
	}
	if len(todos) != 203 || len(refs) != 203 || c.red.con("GET libro?") != 3 {
		t.Errorf("%d asientos, %d distintos en %d peticiones", len(todos), len(refs), c.red.con("GET libro?"))
	}
	if otro, err := DiarioEntero(t.Context(), c.svc, "2026-10-01", ""); err != nil || len(otro) != 0 {
		t.Errorf("fuera del período: %d, %v", len(otro), err)
	}
	// Solo la segunda se repite: las demás van bien y el diario se acaba.
	pagina := 0
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		pagina++
		if pagina == 2 {
			q := r.URL.Query()
			q.Del("tras")
			r.URL.RawQuery = q.Encode()
		}
		return seguir()
	}
	if _, err := DiarioEntero(t.Context(), c.svc, "", ""); !errors.Is(err, errDiarioRoto) {
		t.Errorf("con una página repetida: %v", err)
	}
}

func TestResultadosDelRangoPropio(t *testing.T) {
	c := nuevoTaller(t, "contabilidad")
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	for _, f := range []Registro{c.borrador(ana.ID, "2026-03-10", "2026-04-10", 12_100), c.borrador(ana.ID, "2026-05-10", "2026-06-10", 24_200)} {
		if _, err := c.svc.Asentar(t.Context(), api.ERPFacturaVenta, f.ID); err != nil {
			t.Fatal(err)
		}
	}
	c.p.IrA(VistaResultados)
	c.p.cambiarPeriodo("propio")
	c.p.cambiarFechas("2026-03-01", "2026-03-31")
	b := c.p.libro
	if b.Resultados == nil || b.Resultados.Resultado != 10_000 {
		t.Fatalf("de marzo: %+v", b.Resultados)
	}
	if b.Situacion.TotalActivo != 12_100 || b.Situacion.TotalPasivo != 12_100 {
		t.Errorf("a 31 de marzo: %+v", b.Situacion)
	}
	c.dice(c.p.t("results.notice"))
	// Al revés no se pide nada y se dice.
	antes := c.red.con("GET balance")
	c.p.cambiarFechas("2026-04-01", "2026-03-01")
	if c.red.con("GET balance") != antes {
		t.Error("un rango al revés se le pide al servicio")
	}
	// Las fechas valen también para el diario.
	c.p.IrA(VistaLibro)
	c.p.cambiarPeriodo("propio")
	c.p.cambiarFechas("2026-05-01", "2026-05-31")
	if n := len(c.p.libro.Asientos); n != 1 {
		t.Errorf("el diario de mayo trae %d asientos", n)
	}
}

// --- 1, 2, 5 y 16: el punto de venta ----------------------------------------------

type tienda struct {
	*taller
	pan, cafe Registro
	caja      Registro
}

func nuevaTienda(t *testing.T) *tienda {
	c := &tienda{taller: nuevoTaller(t, "tpv", "productos", "ventas", "inventario")}
	c.pan = c.crear("producto", map[string]any{"nombre": "Hogaza", "tipo": "bien", "codigo": "8400001", "precio": 240, "precio_con_iva": 250, "tipo_iva": "4"})
	c.cafe = c.crear("producto", map[string]any{"nombre": "Café", "tipo": "bien", "codigo": "8400002", "precio": 1000, "precio_con_iva": 1100, "tipo_iva": "10"})
	c.caja = c.crear(api.ERPModeloSesionTPV, map[string]any{"caja": "Mostrador", "vendedor": "Ana", "fecha_inicio": "2026-09-23T07:00:00Z"})
	c.p.Arrancar()
	c.p.IrA(VistaTPV)
	return c
}

func (c *tienda) cesta() map[string]int64 {
	out := map[string]int64{}
	for _, l := range c.p.tpv.Lineas {
		out[NombreDe(l.Producto)] = l.Cantidad
	}
	return out
}

// lector teclea un código en el buscador y acaba en Intro.
func (c *tienda) lector(codigo string) {
	c.t.Helper()
	b := c.p.tpv.buscador
	b.PonerTexto(codigo)
	if !b.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn}) {
		c.t.Fatal("el buscador no atiende Intro")
	}
}

func TestLectorDeCodigos(t *testing.T) {
	c := nuevaTienda(t)
	tp := c.p.tpv
	c.lector("8400001")
	c.lector("8400001")
	c.lector(" 8400002 ")
	if got := c.cesta(); got["Hogaza"] != 2 || got["Café"] != 1 || tp.buscador.Texto() != "" || tp.Fallo != "" {
		t.Fatalf("cesta %v, buscador %q, fallo %q", got, tp.buscador.Texto(), tp.Fallo)
	}
	// Uno que no existe se dice, no mete nada y se queda escrito para corregirlo.
	c.lector("999")
	if got := c.cesta(); len(got) != 2 || tp.Fallo != c.p.t("pos.codeUnknown", i18n.Vars{"code": "999"}) || tp.buscador.Texto() != "999" {
		t.Errorf("desconocido: %v %q %q", got, tp.Fallo, tp.buscador.Texto())
	}
	// Un trozo del código no es el código.
	c.lector("840000")
	if got := c.cesta(); got["Hogaza"] != 2 || tp.Fallo == "" {
		t.Errorf("un trozo cuela: %v", got)
	}
	// Con dos productos del mismo código no se elige por la persona.
	c.crear("producto", map[string]any{"nombre": "Hogaza integral", "tipo": "bien", "codigo": "8400001", "precio": 240, "precio_con_iva": 250, "tipo_iva": "4"})
	c.lector("8400001")
	if got := c.cesta(); got["Hogaza"] != 2 || len(got) != 2 || tp.Fallo != c.p.t("pos.codeRepeated", i18n.Vars{"code": "8400001"}) {
		t.Errorf("repetido: %v %q", got, tp.Fallo)
	}
	// Con la venta anterior a la vista, la cesta no se toca.
	tp.Venta = &api.ERPVentaTPV{}
	c.lector("8400002")
	tp.Modificar(c.pan, 1)
	if got := c.cesta(); got["Café"] != 1 || got["Hogaza"] != 2 || tp.Fallo != c.p.t("pos.startNewFirst") {
		t.Errorf("con la venta hecha: %v %q", got, tp.Fallo)
	}
}

func TestBilletesRapidos(t *testing.T) {
	c := nuevaTienda(t)
	tp := c.p.tpv
	c.lector("8400002") // 11,00 €
	tp.Medio = api.ERPMedioEfectivo
	c.p.Repintar()
	c.pulsar("pos.exact")
	if tp.efectivo() != 1100 || tp.buscador.Texto() != "" {
		t.Errorf("exacto: %d", tp.efectivo())
	}
	tp.operacion = "la-de-antes"
	tp.PonerRecibido(2000)
	if tp.efectivo() != 2000 || tp.operacion != "" {
		t.Errorf("con 20 €: %d, operación %q", tp.efectivo(), tp.operacion)
	}
	c.dice(c.p.t("pos.change") + ": " + i18n.FormatCurrency("es", 900))
	if botonDe(c.encima(), i18n.FormatCurrency("es", 1000)) != nil {
		t.Error("ofrece un billete que no llega")
	}
}

// vender cobra en efectivo por detrás, como desde otra ventana.
func (c *tienda) vender(cantidad int64) {
	c.t.Helper()
	if _, err := c.svc.CobrarTPV(c.t.Context(), api.ERPCobroTPV{
		Operacion: uuid.NewString(), Sesion: c.caja.ID, Medio: api.ERPMedioEfectivo, Recibido: 250 * cantidad,
		Lineas: []api.ERPLineaTPV{{Producto: c.pan.ID, Cantidad: cantidad, Precio: 250, TipoIVA: "4"}},
	}); err != nil {
		c.t.Fatal(err)
	}
}

func (c *tienda) escribir(rotulo, valor string) {
	c.t.Helper()
	var e *ui.Entrada
	recorrer(c.encima(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Entrada); ok && x.Rotulo == c.p.t(rotulo) {
			e = x
		}
	})
	if e == nil {
		c.t.Fatalf("no hay campo «%s»", c.p.t(rotulo))
	}
	e.PonerTexto(valor)
}

func TestCierreDeCajaConArqueo(t *testing.T) {
	c := nuevaTienda(t)
	c.vender(4) // 10,00 €
	c.pulsar("pos.closeRegister")
	// Sin contar no se cierra.
	c.pulsar("pos.closeRegister")
	c.dice(c.p.t("pos.amountInvalid"))
	c.escribir("pos.openingFloat", "50")
	c.escribir("pos.countedCash", "59,50")
	c.dice(i18n.FormatCurrency("es", 6000), c.p.t("pos.cashShort", i18n.Vars{"amount": i18n.FormatCurrency("es", 50)}))
	c.pulsar("pos.closeRegister")
	c.dice(c.p.t("pos.closeConfirm", i18n.Vars{"result": c.p.t("pos.cashShort", i18n.Vars{"amount": i18n.FormatCurrency("es", 50)})}))
	if c.red.con("POST tpv/cerrar") != 0 {
		t.Fatal("se cerró sin preguntar")
	}
	// Entre contar y cerrar entra otra venta: no se cierra con lo que ya no es.
	c.vender(2)
	c.pulsar("pos.closeRegister")
	if s, err := c.svc.Obtener(t.Context(), api.ERPModeloSesionTPV, c.caja.ID); err != nil || s.Estado != "abierto" {
		t.Fatalf("cerrada con cuentas viejas: %v %v", s.Estado, err)
	}
	c.dice(i18n.FormatCurrency("es", 6500), c.p.t("pos.cashShort", i18n.Vars{"amount": i18n.FormatCurrency("es", 550)}))
	c.escribir("pos.countedCash", "65")
	c.dice(c.p.t("balance.squares"))
	c.pulsar("pos.closeRegister")
	c.pulsar("pos.closeRegister")
	s, err := c.svc.Obtener(t.Context(), api.ERPModeloSesionTPV, c.caja.ID)
	if err != nil || s.Estado != "cerrado" {
		t.Fatalf("no se cerró: %v %v", s.Estado, err)
	}
	h, err := c.svc.Historial(t.Context(), api.ERPModeloSesionTPV, c.caja.ID)
	notas := slices.DeleteFunc(h, func(e api.ERPEntradaHistorial) bool { return e.Tipo != "nota" })
	if err != nil || len(notas) != 1 || !strings.Contains(notas[0].Texto, i18n.FormatCurrency("es", 6500)) {
		t.Errorf("el arqueo en el historial: %+v %v", notas, err)
	}
	if len(c.p.tpv.Sesiones) != 0 || c.p.tpv.Sesion != "" {
		t.Error("la caja cerrada sigue ofreciéndose")
	}
}

func TestCerrarUnaCajaYaCerrada(t *testing.T) {
	c := nuevaTienda(t)
	c.pulsar("pos.closeRegister")
	c.escribir("pos.countedCash", "0")
	if _, err := c.svc.CerrarTPV(t.Context(), api.ERPCierreTPV{Sesion: c.caja.ID, Nota: "otra persona"}); err != nil {
		t.Fatal(err)
	}
	c.pulsar("pos.closeRegister")
	c.pulsar("pos.closeRegister")
	h, _ := c.svc.Historial(t.Context(), api.ERPModeloSesionTPV, c.caja.ID)
	if n := len(slices.DeleteFunc(h, func(e api.ERPEntradaHistorial) bool { return e.Tipo != "nota" })); n != 1 {
		t.Errorf("%d arqueos", n)
	}
	if len(c.p.tpv.Sesiones) != 0 {
		t.Error("sigue abierta en pantalla")
	}
}

func TestAparcarYRecuperar(t *testing.T) {
	c := nuevaTienda(t)
	tp := c.p.tpv
	ana := c.crear("contacto", map[string]any{"nombre": "Ana", "tipo": "persona"})
	c.lector("8400001")
	c.lector("8400001")
	c.lector("8400002")
	tp.PonerCliente(ana.ID, "Ana")
	facturas := c.red.con("POST ")
	c.pulsar("park.action")
	if len(tp.Lineas) != 0 || len(tp.aparcadas) != 1 || tp.Cliente != "" || c.red.con("POST ") != facturas {
		t.Fatalf("aparcar: %d líneas, %d aparcadas", len(tp.Lineas), len(tp.aparcadas))
	}
	// Con otra venta a medias no se recupera.
	c.lector("8400001")
	c.pulsarTexto(c.p.t("park.title") + " (1)")
	c.dice(c.p.t("park.currentFirst"), "Ana")
	if b := botonDe(c.encima(), c.p.t("action.open")); b == nil || !b.Inerte {
		t.Error("se puede recuperar encima de otra cesta")
	}
	c.p.lienzo.Overlays().Top().Hide()
	for _, o := range c.p.lienzo.Overlays().List() {
		c.p.lienzo.Overlays().Remove(o)
	}
	tp.Modificar(tp.Lineas[0].Producto, -1)

	// Mientras tanto sube el café y se descataloga la hogaza.
	if _, err := c.svc.Actualizar(t.Context(), "producto", c.cafe.ID, map[string]any{"nombre": "Café", "tipo": "bien", "codigo": "8400002", "precio": 1091, "precio_con_iva": 1200, "tipo_iva": "10"}); err != nil {
		t.Fatal(err)
	}
	c.estado("producto", c.pan.ID, "pausada")
	c.p.Repintar()

	// Sin red sigue aparcada.
	c.red.antes = func(r *http.Request, seguir func() (*http.Response, error)) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/producto/") {
			return nil, errors.New("sin red")
		}
		return seguir()
	}
	c.pulsarTexto(c.p.t("park.title") + " (1)")
	c.pulsar("action.open")
	if len(tp.aparcadas) != 1 || len(tp.Lineas) != 0 {
		t.Fatal("sin red se perdió la venta aparcada")
	}
	c.red.antes = nil
	c.pulsar("action.open")
	total, _ := tp.Totales()
	if got := c.cesta(); len(got) != 1 || got["Café"] != 1 || total != 1200 || tp.Cliente != ana.ID || len(tp.aparcadas) != 0 {
		t.Fatalf("recuperada: %v total %d cliente %q", got, total, tp.Cliente)
	}
	c.dice(c.p.t("park.removed", i18n.Vars{"name": "Hogaza"}),
		c.p.t("park.priceChanged", i18n.Vars{"name": "Café", "before": i18n.FormatCurrency("es", 1100), "after": i18n.FormatCurrency("es", 1200)}))
	if tp.pendiente != nil {
		t.Error("aparcar tocó el cobro pendiente")
	}
	if crudo, _ := json.Marshal(tp.aparcadas); string(crudo) != "[]" && string(crudo) != "null" {
		t.Errorf("queda aparcada: %s", crudo)
	}
}
