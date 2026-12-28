// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La cartera (`Cartera.tsx` y `vencimiento.ts`)
//
// Lo que se debe y a quién, y lo que falta en el almacén, sobre las lecturas del servicio
// (`internal/http/cartera.go`), que cuentan TODO y no una página:
//
//   - las facturas abiertas y vencidas llevan «Vencida · N d» en la lista (en lugar del
//     estado, que una vencida siempre está emitida) y en la ficha, con «Enviar
//     recordatorio de pago»;
//   - la portada enseña la antigüedad de lo pendiente de cobro y los productos bajo su
//     stock mínimo;
//   - la ficha de un contacto lleva su estado de cuenta.

// ahora es el reloj con el que la lista y la ficha cuentan los días vencida. Variable
// para que los guardianes de medidas, tomadas en la web con las facturas del arnés del
// 2026-09-23, no cambien de ancho el día que esas facturas vencen.
var ahora = time.Now

// estadosAbiertos son los de una factura emitida y aún por cobrar o pagar
// (`ESTADOS_ABIERTOS` de la web, `store.EstadosAbiertos` del servicio).
var estadosAbiertos = []string{"confirmado", "emitida", "pendiente"}

// diasVencida es `diasVencida` de la web: cuántos días lleva vencido un documento abierto
// (0 si no lo está, sin vencimiento, o vence hoy o después). Días de calendario en el
// huso del dispositivo: el día del vencimiento aún no es «vencido».
func diasVencida(r Registro, hoy time.Time) int {
	if !slices.Contains(estadosAbiertos, r.Estado) {
		return 0
	}
	s, _ := r.Data["vencimiento"].(string)
	v, err := time.ParseInLocation(time.DateOnly, s, hoy.Location())
	if err != nil {
		return 0
	}
	d := time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, hoy.Location())
	return max(int(d.Sub(v).Hours()/24+0.5), 0)
}

// --- La portada ------------------------------------------------------------------

// rotulosTramo son los nombres de cada tramo de la antigüedad, en su orden.
var rotulosTramo = map[string]string{
	"al_dia": "aging.current", "1_30": "aging.days1to30", "31_60": "aging.days31to60",
	"61_90": "aging.days61to90", "mas_90": "aging.over90",
}

// tonoTramo es el color de su barra (`TONO_TRAMO`): lo que aún no vence no alarma; lo más
// viejo, sí.
var tonoTramo = map[string]string{
	"al_dia": "success", "1_30": "warning", "31_60": "warning", "61_90": "danger", "mas_90": "danger",
}

// Los dos lados de la antigüedad, como los llama el servicio.
const (
	SaldoCobros = "cobros"
	SaldoPagos  = "pagos"
)

// MaxBajoMinimo son los productos que caben en su tarjeta; el resto, en su lista.
const MaxBajoMinimo = 6

// anchoDeTramo es la parte de la barra que llena un tramo, de 0 a 1: en tanto por ciento
// entero y nunca menos del 2 %, que por debajo no se ve.
func anchoDeTramo(centimos, total int64) float32 {
	if total <= 0 || centimos <= 0 {
		return 0
	}
	return max(2, float32(math.Round(float64(centimos)/float64(total)*100))) / 100
}

// cargarCartera pide la antigüedad de los saldos y los productos bajo mínimo, cada una
// solo con sus modelos encendidos. Lo que falle no se pinta: la portada sigue sirviendo.
func (p *Pantalla) cargarCartera() {
	b := p.inicio
	if p.svc == nil || b == nil {
		return
	}
	p.cargarSaldos()
	if !modeloEncendido(p.Catalogo.Modulos, p.Catalogo.Activos, "producto") ||
		!modeloEncendido(p.Catalogo.Modulos, p.Catalogo.Activos, "existencia") {
		b.BajoMinimo = nil
		return
	}
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		bajo, _ := p.svc.BajoMinimo(ctx)
		enHilo(func() {
			b.BajoMinimo = bajo
			p.Repintar()
		})
	})
}

// cargarSaldos pide la antigüedad del lado elegido, cobros o pagos.
func (p *Pantalla) cargarSaldos() {
	b := p.inicio
	b.ConPagos = modeloEncendido(p.Catalogo.Modulos, p.Catalogo.Activos, api.ERPFacturaCompra)
	if !b.ConPagos {
		b.Saldo = SaldoCobros
	}
	if !conFacturasVenta(p.Catalogo.Modulos, p.Catalogo.Activos) || !p.PuedeLeer("facturacion") {
		b.Antiguedad, b.CargandoSaldos = nil, false
		return
	}
	lado, hoy := b.saldo(), b.hoy().Format(time.DateOnly)
	b.CargandoSaldos = b.Antiguedad == nil
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		a, err := p.svc.Antiguedad(ctx, lado, hoy)
		enHilo(func() {
			if b.saldo() != lado {
				return // ya se mira el otro lado
			}
			b.Antiguedad, b.CargandoSaldos = nil, false
			if err == nil {
				b.Antiguedad = &a
			}
			p.Repintar()
		})
	})
}

// ponerSaldo cambia entre lo pendiente de cobro y lo pendiente de pago.
func (p *Pantalla) ponerSaldo(lado string) {
	b := p.inicio
	if p.svc == nil || b.saldo() == lado {
		return
	}
	b.Saldo, b.Antiguedad = lado, nil
	p.cargarSaldos()
	p.Repintar()
}

// modeloEncendido dice si el modelo `clave` es de un módulo encendido.
func modeloEncendido(modulos []Modulo, activos []string, clave string) bool {
	for _, m := range modulos {
		if slices.Contains(activos, m.Clave) && slices.ContainsFunc(m.Modelos, func(x Modelo) bool { return x.Clave == clave }) {
			return true
		}
	}
	return false
}

// saldo es el lado elegido de la antigüedad; sin elegir, los cobros.
func (b *Bienvenida) saldo() string {
	if b.Saldo == "" {
		return SaldoCobros
	}
	return b.Saldo
}

// conmutadorSaldos es el `SegmentedControl` «Por cobrar / Por pagar». Es el mismo widget de
// una pintada a otra: rehacerlo le quitaría el foco a quien lo mueve con las flechas.
func (b *Bienvenida) conmutadorSaldos() *ui.Segmentado {
	if b.saldos == nil {
		b.saldos = ui.NuevoSegmentado(b.t("aging.title"), []string{b.t("aging.receivables"), b.t("aging.payables")}, func(i int) {
			if b.AlSaldo != nil {
				b.AlSaldo([]string{SaldoCobros, SaldoPagos}[i])
			}
		})
	}
	b.saldos.Elegida = 0
	if b.saldo() == SaldoPagos {
		b.saldos.Elegida = 1
	}
	return b.saldos
}

// enlaceTramo es lo que hace pulsar un tramo: enseñar sus facturas. A cero no tiene ninguna.
func (b *Bienvenida) enlaceTramo(tr api.ERPTramoAntiguedad) (nombre string, al func()) {
	if b.AlTramo == nil || tr.Centimos == 0 {
		return "", nil
	}
	return b.t("aging.show", i18n.Vars{"name": b.t(rotulosTramo[tr.Tramo])}), func() { b.AlTramo(tr.Tramo) }
}

// tarjetaAntiguedad es `AntiguedadCartera`: el total vencido y una fila por tramo con su
// barra y su importe, de los cobros o, con las facturas de proveedor encendidas, los pagos.
func (b *Bienvenida) tarjetaAntiguedad(v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	x0 := tema.Borde + TarjetaPX
	dentro := max(ancho-2*x0, 0)
	l := &lienzo{}
	titulo := b.t("aging.title")
	tt := ui.Texto(titulo, tema.TextoXS, ui.Medio, tema.Color("text-muted", v))
	ui.Truncar(tt, titulo, tema.TextoXS, ui.Medio, dentro)
	y, cabecera := x0, tema.TextoXS.Linea
	if b.ConPagos {
		// `flex-wrap justify-between gap-2`: el conmutador baja si no caben los dos.
		s := b.conmutadorSaldos()
		m := s.MinSize()
		if ui.Medir(titulo, tema.TextoXS, ui.Medio).Width+HuecoDos+m.Width <= dentro {
			cabecera = max(cabecera, m.Height)
			l.poner(s, x0+dentro-m.Width, y, m.Width, m.Height)
		} else {
			l.poner(s, x0, y+cabecera+HuecoDos, min(m.Width, dentro), m.Height)
			y += m.Height + HuecoDos
			l.texto(tt, x0, x0)
			tt = nil
		}
	}
	if tt != nil {
		l.texto(tt, x0, y+(cabecera-tema.TextoXS.Linea)/2)
	}
	y += cabecera + tema.Espacio(3)
	a := b.Antiguedad
	switch {
	case a == nil:
		alto, e := float32(7.5*tema.Rem), ui.NuevosBloquesEsqueleto()
		l.poner(e.Con(e.BloqueFraccion(1, alto)), x0, y, dentro, alto)
		return tarjetaEstirada(v, l, y+alto+x0)
	case a.Total == 0:
		x := ui.NuevoVacio(b.t("aging.none"), "")
		x.Compacto = true
		alto := ui.AltoA(x, dentro)
		l.poner(x, x0, y, dentro, alto)
		return tarjetaEstirada(v, l, y+alto+x0)
	}
	vencido := b.t("aging.overdue", i18n.Vars{"amount": i18n.FormatCurrency(b.loc, a.Vencido)})
	tv := ui.Texto(vencido, tema.TextoSM, ui.Normal, tema.Color("text", v))
	ui.Truncar(tv, vencido, tema.TextoSM, ui.Normal, dentro)
	l.texto(tv, x0, y)
	y += tema.TextoSM.Linea + tema.Espacio(3)
	for i, tr := range a.Tramos {
		if i > 0 {
			y += HuecoDos
		}
		y += b.filaTramo(l, v, tr, a.Total, x0, y, dentro)
	}
	return tarjetaEstirada(v, l, y+x0)
}

// filaTramo es `grid-cols-[8rem_1fr_auto] items-center gap-2`: el tramo, su barra y su
// importe. Devuelve lo que ocupa.
func (b *Bienvenida) filaTramo(l *lienzo, v tema.Variante, tr api.ERPTramoAntiguedad, total int64, x, y, ancho float32) float32 {
	rotulo, wRotulo := b.t(rotulosTramo[tr.Tramo]), min(8*tema.Rem, ancho)
	alto := tema.TextoXS.Linea
	nombre, al := b.enlaceTramo(tr)
	if al != nil {
		alto = ui.SueloTactil(24)
	}
	centro := func(h float32) float32 { return y + (alto-h)/2 }
	if al != nil {
		e := ui.NuevoEnlace(rotulo, tema.TextoXS, ui.Normal, "primary-text", al)
		e.Nombre, e.Boton = nombre, true
		l.poner(e, x, y, min(e.MinSize().Width, wRotulo), alto)
	} else {
		t := ui.Texto(rotulo, tema.TextoXS, ui.Normal, tema.Color("text-muted", v))
		ui.Truncar(t, rotulo, tema.TextoXS, ui.Normal, wRotulo)
		l.texto(t, x, centro(tema.TextoXS.Linea))
	}
	importe, wi := textoTabular(i18n.FormatCurrency(b.loc, tr.Centimos), tema.TextoXS, ui.Normal, tema.Color("text", v))
	l.poner(importe, x+ancho-wi, centro(tema.TextoXS.Linea), wi, tema.TextoXS.Linea)
	if w := ancho - wRotulo - wi - 2*HuecoDos; w > 0 {
		h := tema.Espacio(2)
		carril, lleno := canvas.NewRectangle(tema.Color("bg-subtle", v)), canvas.NewRectangle(tema.Color(tonoTramo[tr.Tramo], v))
		carril.CornerRadius, lleno.CornerRadius = h/2, h/2
		l.poner(carril, x+wRotulo+HuecoDos, centro(h), w, h)
		l.poner(lleno, x+wRotulo+HuecoDos, centro(h), w*anchoDeTramo(tr.Centimos, total), h)
	}
	return alto
}

// tarjetaBajoMinimo es `BajoMinimo`: cuántos productos no llegan a su mínimo, los seis más
// apurados con lo que hay y lo que debería haber, y «Ver todos (+N)» si hay más.
func (b *Bienvenida) tarjetaBajoMinimo(v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	x0 := tema.Borde + TarjetaPX
	dentro := max(ancho-2*x0, 0)
	l := &lienzo{}
	titulo, cuantos := b.t("stock.title"), strconv.Itoa(len(b.BajoMinimo))
	mi := ui.MedidaInsignia(cuantos)
	l.poner(ui.NuevaInsignia(cuantos, ui.InsigniaPeligro), x0+dentro-mi.Width, x0, mi.Width, mi.Height)
	tt := ui.Texto(titulo, tema.TextoXS, ui.Medio, tema.Color("text-muted", v))
	ui.Truncar(tt, titulo, tema.TextoXS, ui.Medio, max(dentro-mi.Width-HuecoDos, 0))
	l.texto(tt, x0, x0+1.5) // `items-baseline`, como en tarjetaKPI
	y := x0 + mi.Height + tema.Espacio(3)
	// Los dos textos por su línea base, que son de distinto tamaño.
	baja := ui.LineaBase(tema.TextoSM, ui.Normal) - ui.LineaBase(tema.TextoXS, ui.Normal)
	for i, pr := range b.BajoMinimo[:min(len(b.BajoMinimo), MaxBajoMinimo)] {
		if i > 0 {
			l.poner(canvas.NewRectangle(tema.Color("border", v)), x0, y, dentro, tema.Borde)
			y += tema.Borde
		}
		stock := pr.Stock
		if pr.Unidad != "" {
			stock += " " + pr.Unidad
		}
		niveles, wn := textoTabular(b.t("stock.levels", i18n.Vars{"stock": stock, "min": pr.Minimo}), tema.TextoXS, ui.Normal, tema.Color("text-muted", v))
		y += tema.Espacio(1.5)
		l.poner(niveles, x0+dentro-wn, y+baja, wn, tema.TextoXS.Linea)
		t := ui.Texto(pr.Nombre, tema.TextoSM, ui.Normal, tema.Color("text", v))
		ui.Truncar(t, pr.Nombre, tema.TextoSM, ui.Normal, max(dentro-wn-tema.Espacio(3), 0))
		l.texto(t, x0, y)
		y += tema.TextoSM.Linea + tema.Espacio(1.5)
	}
	if resto := len(b.BajoMinimo) - MaxBajoMinimo; resto > 0 && b.AlVerProductos != nil {
		y += HuecoDos
		e := ui.NuevoEnlace(b.t("stock.more", i18n.Vars{"count": resto}), tema.TextoXS, ui.Medio, "primary-text", b.AlVerProductos)
		e.Boton = true
		l.poner(e, x0, y, min(e.MinSize().Width, dentro), tema.TextoXS.Linea)
		y += tema.TextoXS.Linea
	}
	return tarjetaEstirada(v, l, y+x0)
}

// tarjetaEstirada pone la `Card p-4` detrás de lo colocado en `l`. El fondo se estira a la
// altura de la fila cuando va lado a lado con otra (`align-items: stretch`).
func tarjetaEstirada(v tema.Variante, l *lienzo, alto float32) (fyne.CanvasObject, float32) {
	fondo, _ := fondoTarjeta(v, bordeTarjeta(v))
	cuerpo, _ := l.objeto(alto)
	return container.New(&tarjetaEstirable{fondo: fondo, contenido: cuerpo, alto: alto}, fondo, cuerpo), alto
}

// tarjetaEstirable estira el fondo de una tarjeta al alto real de su fila en la rejilla.
type tarjetaEstirable struct {
	fondo, contenido fyne.CanvasObject
	alto             float32
}

func (e *tarjetaEstirable) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, e.alto) }

func (e *tarjetaEstirable) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	e.fondo.Move(fyne.NewPos(0, 0))
	e.fondo.Resize(t)
	e.contenido.Move(fyne.NewPos(0, 0))
	e.contenido.Resize(t)
}

// tarjetasCartera son las de la antigüedad y el bajo mínimo, si hay qué enseñar. Con las
// dos tarjetas y `>= 640px` (`sm:col-span-2` + 1 col en ErpApp.tsx), cada una se mide a
// su ancho real; si solo hay una o `< 640px`, cada una ocupa todo `ancho`.
func (b *Bienvenida) tarjetasCartera(v tema.Variante, ancho float32) []celdaRejilla {
	hayAntig, hayBajo := b.Antiguedad != nil || b.CargandoSaldos, len(b.BajoMinimo) > 0
	ladoALado := hayAntig && hayBajo && (b.Ventana == 0 || b.Ventana >= ui.CorteSM)
	wAntig, wBajo := ancho, ancho
	if ladoALado {
		wCol := max((ancho-2*HuecoTarjetas)/3, 0)
		wAntig = 2*wCol + HuecoTarjetas
		wBajo = wCol
	}
	var out []celdaRejilla
	if hayAntig {
		o, alto := b.tarjetaAntiguedad(v, wAntig)
		out = append(out, celdaRejilla{o, alto})
	}
	if hayBajo {
		o, alto := b.tarjetaBajoMinimo(v, wBajo)
		out = append(out, celdaRejilla{o, alto})
	}
	return out
}

// bloqueCartera coloca las tarjetas de cartera en la rejilla del resumen: lado a lado en
// proporción 2:1 desde `sm` (`>= 640px`, `sm:col-span-2` + 1 col) cuando están las dos, y
// apiladas a todo el ancho por debajo de `sm` o cuando solo hay una.
func (b *Bienvenida) bloqueCartera(v tema.Variante, ancho float32, cols int) (fyne.CanvasObject, float32) {
	cs := b.tarjetasCartera(v, ancho)
	switch len(cs) {
	case 0:
		return nil, 0
	case 1:
		return cs[0].o, cs[0].alto
	}
	if cols >= 3 {
		alto := max(cs[0].alto, cs[1].alto)
		return container.New(&filaCartera{izq: cs[0].o, der: cs[1].o, alto: alto}, cs[0].o, cs[1].o), alto
	}
	p := &pila{}
	p.add(cs[0].o, cs[0].alto, 0)
	p.add(cs[1].o, cs[1].alto, HuecoTarjetas)
	return p.objeto()
}

// filaCartera coloca la tarjeta de antigüedad (`sm:col-span-2`) junto a la de stock bajo
// mínimo (1 col) en la rejilla de tres columnas del resumen, estiradas a la misma altura.
type filaCartera struct {
	izq, der fyne.CanvasObject
	alto     float32
}

func (f *filaCartera) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, f.alto) }

func (f *filaCartera) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	wCol := max((t.Width-2*HuecoTarjetas)/3, 0)
	wIzq := 2*wCol + HuecoTarjetas
	f.izq.Move(fyne.NewPos(0, 0))
	f.izq.Resize(fyne.NewSize(wIzq, t.Height))
	f.der.Move(fyne.NewPos(wIzq+HuecoTarjetas, 0))
	f.der.Resize(fyne.NewSize(wCol, t.Height))
}

// --- La ficha --------------------------------------------------------------------

// vencidaFicha son los días que lleva vencida la factura de la ficha (0 si no lo está).
func (f *Ficha) vencidaFicha() int {
	if f.Registro == nil || f.EnPapelera {
		return 0
	}
	hoy := f.Hoy
	if hoy.IsZero() {
		hoy = ahora()
	}
	return diasVencida(*f.Registro, hoy)
}

// botonRecordatorio es «Enviar recordatorio de pago», solo en una factura de cliente
// vencida y para quien la puede escribir; nil en cualquier otro caso.
func (f *Ficha) botonRecordatorio() *ui.Boton {
	if f.Registro == nil || f.Modelo.Clave != api.ERPFacturaVenta || f.SoloLectura || f.AlRecordar == nil || f.vencidaFicha() == 0 {
		return nil
	}
	return ui.NuevoBoton(f.t("remind.action"), f.AlRecordar).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Campana, 14)
}

// columnasEstadoCuenta es el corte `grid-cols-2 sm:grid-cols-4` de `CifrasCuenta` en
// Cartera.tsx: dos columnas por debajo de 640 px y cuatro desde 640 px.
func columnasEstadoCuenta(ventana float32, movil bool) int {
	if ventana > 0 {
		if ventana < ui.CorteSM {
			return 2
		}
		return 4
	}
	if movil {
		return 2
	}
	return 4
}

// bloqueCifrasCuenta es `CifrasCuenta` de Cartera.tsx: el subtítulo del lado y las cuatro
// cifras (facturado, pagado, pendiente, vencido) en rejilla de 2 columnas (< 640 px) o 4
// columnas (>= 640 px) con `gap-x-4 gap-y-1`.
func (f *Ficha) bloqueCifrasCuenta(v tema.Variante, titulo string, r api.ERPResumenCuenta, cols int) (fyne.CanvasObject, float32) {
	dinero := func(c int64) string { return i18n.FormatCurrency(f.loc, c) }
	datos := [4]struct {
		clave  string
		valor  string
		alerta bool
	}{
		{"account.invoiced", dinero(r.Facturado), false},
		{"account.paid", dinero(r.Pagado), false},
		{"account.pending", dinero(r.Pendiente), false},
		{"account.overdue", dinero(r.Vencido), r.Vencido > 0},
	}
	celdas := make([]celdaCifraCuenta, 4)
	objs := make([]fyne.CanvasObject, 0, 8)
	for i, d := range datos {
		dt := ui.Texto(f.t(d.clave), tema.TextoXS, ui.Normal, tema.Color("text-subtle", v))
		peso, tinta := ui.Normal, tema.Color("text", v)
		if d.alerta {
			peso, tinta = ui.SemiNegrita, tema.Color("danger-text", v)
		}
		dd := ui.Texto(d.valor, tema.TextoSM, peso, tinta)
		celdas[i] = celdaCifraCuenta{dt: dt, dd: dd, dtTexto: f.t(d.clave), ddTexto: d.valor, peso: peso}
		objs = append(objs, dt, dd)
	}
	rej := &rejillaCifrasCuenta{cols: cols, celdas: celdas}
	cRej := container.New(rej, objs...)
	p := &pila{}
	sub := ui.Texto(titulo, tema.TextoXS, ui.Medio, tema.Color("text-muted", v))
	p.add(textoSolo(sub), tema.TextoXS.Linea, 0)
	p.add(cRej, rej.alto(), HuecoUno)
	return p.objeto()
}

type celdaCifraCuenta struct {
	dt, dd           *canvas.Text
	dtTexto, ddTexto string
	peso             ui.Peso
}

type rejillaCifrasCuenta struct {
	cols   int
	celdas []celdaCifraCuenta
}

func (g *rejillaCifrasCuenta) altoCelda() float32 { return tema.TextoXS.Linea + tema.TextoSM.Linea }

func (g *rejillaCifrasCuenta) alto() float32 {
	cols := max(g.cols, 1)
	filas := (len(g.celdas) + cols - 1) / cols
	if filas == 0 {
		return 0
	}
	return float32(filas)*g.altoCelda() + float32(filas-1)*HuecoUno
}

func (g *rejillaCifrasCuenta) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, g.alto())
}

func (g *rejillaCifrasCuenta) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	cols := max(g.cols, 1)
	gapX := tema.Espacio(4) // `gap-x-4`
	w := max((t.Width-float32(cols-1)*gapX)/float32(cols), 0)
	hc := g.altoCelda()
	for i, c := range g.celdas {
		col, fila := i%cols, i/cols
		x := float32(col) * (w + gapX)
		y := float32(fila) * (hc + HuecoUno)
		ui.Truncar(c.dt, c.dtTexto, tema.TextoXS, ui.Normal, w)
		ui.ColocarTexto(c.dt, tema.TextoXS, x, y)
		ui.Truncar(c.dd, c.ddTexto, tema.TextoSM, c.peso, w)
		ui.ColocarTexto(c.dd, tema.TextoSM, x, y+tema.TextoXS.Linea)
	}
}

// seccionEstadoCuenta es el estado de cuenta en la ficha de un contacto (`EstadoCuentaContacto`
// de Cartera.tsx): filete superior, título, rejilla 2/4 columnas de ventas y compras, y
// listado de documentos.
func (f *Ficha) seccionEstadoCuenta(v tema.Variante) (fyne.CanvasObject, float32) {
	ancho := f.anchoCampos()
	e := f.EstadoCuenta
	p := &pila{}
	filete := canvas.NewRectangle(tema.Color("border", v))
	p.add(filete, tema.Borde, 0)
	tit := ui.Texto(f.t("account.title"), tema.TextoSM, ui.SemiNegrita, tema.Color("text", v))
	p.add(textoSolo(tit), tema.TextoSM.Linea, SeguimientoPT)
	if e == nil || len(e.Documentos) == 0 {
		vacio := ui.NuevoParrafo(f.t("account.empty"), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho)
		p.add(vacio, vacio.MinSize().Height, tema.Espacio(3))
		return p.objeto()
	}
	cols := columnasEstadoCuenta(f.Ventana, f.Movil)
	sep := tema.Espacio(3)
	if e.Ventas.Facturado != 0 {
		o, h := f.bloqueCifrasCuenta(v, f.t("account.sales"), e.Ventas, cols)
		p.add(o, h, sep)
		sep = tema.Espacio(4)
	}
	if e.Compras.Facturado != 0 {
		o, h := f.bloqueCifrasCuenta(v, f.t("account.purchases"), e.Compras, cols)
		p.add(o, h, sep)
		sep = tema.Espacio(4)
	}
	dinero := func(c int64) string { return i18n.FormatCurrency(f.loc, c) }
	for i, d := range e.Documentos {
		estado, tono := d.Estado, ui.InsigniaNeutra
		if f.EtiquetaEstado != nil {
			estado = f.EtiquetaEstado(d.Modelo, d.Estado)
		}
		if d.DiasVencida > 0 {
			estado, tono = f.tr.T("due.overdue", i18n.Vars{"n": d.DiasVencida}), ui.InsigniaPeligro
		}
		ref := d.Ref
		if ref == "" {
			ref = SinValor
		}
		if i > 0 {
			p.add(canvas.NewRectangle(tema.Color("border", v)), tema.Borde, 0)
		}
		fecha := diaLegible(f.loc, diaDelLibro(d.Fecha))
		fila, h := filaDocumentoCuenta(v, ref, fecha, estado, tono, dinero(d.Total), ancho)
		if f.AlAbrirDocumento != nil {
			fp := ui.NuevaFilaPulsable(strings.Join([]string{ref, fecha, estado, dinero(d.Total)}, " "), fila,
				func() { f.AlAbrirDocumento(d.Modelo, d.ID) })
			fp.SinRelleno = true
			fila = fp
		}
		arriba := float32(0)
		if i == 0 {
			arriba = sep
		}
		p.add(fila, h, arriba)
	}
	if e.Recortado {
		rec := ui.NuevoParrafo(f.t("account.truncated"), tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho)
		p.add(rec, rec.MinSize().Height, tema.Espacio(3))
	}
	return p.objeto()
}

func filaDocumentoCuenta(v tema.Variante, ref, fecha, estado string, tono ui.Tono, total string, ancho float32) (fyne.CanvasObject, float32) {
	ps := []pieza{
		{ui.Texto(ref, tema.TextoXS, ui.Mono, tema.Color("text", v)), ui.Medir(ref, tema.TextoXS, ui.Mono).Width, tema.TextoXS.Linea, true},
		{ui.Texto(fecha, tema.TextoXS, ui.Normal, tema.Color("text-muted", v)), ui.Medir(fecha, tema.TextoXS, ui.Normal).Width, tema.TextoXS.Linea, true},
		piezaDe(ui.NuevaInsignia(estado, tono), ui.MedidaInsignia(estado)),
		{ui.Texto(total, tema.TextoSM, ui.Normal, tema.Color("text", v)), ui.Medir(total, tema.TextoSM, ui.Normal).Width, tema.TextoSM.Linea, true},
	}
	an, al := medidasDe(ps)
	dentro := max(ancho-2*HuecoUno, 0)
	pos, tam := Envolver(an, al, tema.Espacio(3), HuecoUno, dentro)
	// El `mr-auto` del estado: el importe, si cabe en su renglón, va a la derecha.
	if pos[3].X > 0 {
		pos[3].X = dentro - an[3]
	}
	l := &lienzo{}
	l.piezas(ps, pos, HuecoUno, tema.Espacio(1.5))
	return l.objeto(tam.Height + 2*tema.Espacio(1.5))
}

// cargarEstadoCuenta pide el estado de cuenta del contacto de la ficha; un fallo (sin
// permiso en facturación, servicio caído) lo deja sin pintar.
func (p *Pantalla) cargarEstadoCuenta(f *Ficha) {
	if p.svc == nil || f.Registro == nil || f.Modelo.Clave != "contacto" || f.EnPapelera {
		return
	}
	id, hoy := f.Registro.ID, time.Now().Format(time.DateOnly)
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		e, err := p.svc.EstadoDeCuenta(ctx, id, hoy)
		enHilo(func() {
			if !p.esta(f) || err != nil {
				return
			}
			f.EstadoCuenta = &e
			p.Repintar()
		})
	})
}

// --- El recordatorio de pago -------------------------------------------------------

// dialogoRecordatorio es `EnviarFactura` en modo recordatorio: la dirección de
// facturación del cliente, el asunto y el texto del recordatorio con el importe y el
// vencimiento ya escritos, y «Enviar». Sin correo saliente o sin dirección, lo dice.
func (p *Pantalla) dialogoRecordatorio(f *Ficha) {
	if p.svc == nil || f.Registro == nil || p.lienzo == nil {
		return
	}
	r := *f.Registro
	ref := r.Ref
	if ref == "" {
		ref = f.Titulo()
	}
	total, _ := numero(r.Data["total"])
	venc, _ := r.Data["vencimiento"].(string)
	if d, err := time.Parse(time.DateOnly, venc); err == nil {
		venc = i18n.FormatDayMonth(p.tr.Locale(), d) + " " + d.Format("2006")
	}
	para, asunto, mensaje := ui.NuevaEntrada(""), ui.NuevaEntrada(""), ui.NuevaAreaTexto("")
	para.Rotulo, asunto.Rotulo, mensaje.Rotulo, mensaje.Filas = p.t("send.to"), p.t("send.subject"), p.t("send.message"), 6
	asunto.PonerTexto(p.tr.T("remind.defaultSubject", i18n.Vars{"ref": ref}))
	mensaje.PonerTexto(p.tr.T("remind.defaultMessage", i18n.Vars{
		"ref": ref, "amount": i18n.FormatCurrency(p.tr.Locale(), int64(total)), "date": venc,
	}))
	fallo := ""
	var d *ui.Dialogo
	var enviar *ui.Boton
	cuerpo := func() fyne.CanvasObject {
		hijos := []fyne.CanvasObject{
			ui.GrupoCampo(p.t("send.to"), true, para, "", ""),
			ui.GrupoCampo(p.t("send.subject"), true, asunto, "", ""),
			ui.GrupoCampo(p.t("send.message"), false, mensaje, "", ""),
		}
		if fallo != "" {
			hijos = append(hijos, ui.NuevoParrafo(fallo, tema.TextoSM, ui.Normal, "danger-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
		}
		return container.New(ui.Columna{Hueco: tema.Espacio(3)}, hijos...)
	}
	cerrar := ui.NuevoBoton(p.t("action.close"), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	enviar = ui.NuevoBoton(p.t("send.submit"), func() {
		dir, as, msj := strings.TrimSpace(para.Texto()), strings.TrimSpace(asunto.Texto()), mensaje.Texto()
		if !strings.Contains(dir, "@") || as == "" {
			fallo = p.t("send.invalidTo")
			d.CambiarCuerpo(cuerpo())
			return
		}
		enviar.Inerte = true
		enviar.Refresh()
		p.fondo(func() {
			ctx, cancelar := p.ctx()
			defer cancelar()
			err := p.svc.EnviarFactura(ctx, r.ID, dir, as, msj, true)
			enHilo(func() {
				if err != nil {
					fallo = MensajeDeError(err, p.tr)
					enviar.Inerte = false
					d.CambiarCuerpo(cuerpo())
					return
				}
				d.Cerrar()
				p.avisar(ui.AvisoExito, p.tr.T("remind.sent", i18n.Vars{"to": dir}))
				if p.esta(f) {
					p.cargarSeguimiento(f)
				}
			})
		})
	}).Con(ui.Primario, ui.TallaMD).ConIcono(iconos.Correo, 14)
	d = ui.NuevoDialogo(p.tr.T("remind.title", i18n.Vars{"ref": ref}), cuerpo()).Con(ui.DialogoMD,
		container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cerrar, enviar))
	d.RotuloCerrar = p.t("ui.close")
	d.Foco = para
	d.Mostrar(p.lienzo)
	// La dirección de facturación del cliente, como en la web: llega por detrás.
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		datos, err := p.svc.DatosEnvio(ctx, r.ID)
		enHilo(func() {
			if err != nil {
				return
			}
			if para.Texto() == "" {
				para.PonerTexto(datos.Para)
			}
			switch {
			case !datos.Disponible:
				fallo = p.t("send.unavailable")
			case !datos.Enviable:
				fallo = p.t("send.notIssued")
			}
			enviar.Inerte = !datos.Disponible || !datos.Enviable
			d.CambiarCuerpo(cuerpo())
		})
	})
}
