// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Las facturas de un tramo y la previsión de cobros y pagos (`Cartera.tsx`)
//
// Las dos salen de las mismas facturas abiertas, leídas enteras (paginas.go). Si no se han
// podido leer todas, se dice y no se da un total: uno parcial presentado como total es peor
// que ninguno. La previsión reparte por el vencimiento y no adivina nada más —ni nóminas, ni
// impuestos, ni quién paga tarde—, y también se dice.

// verTramo enseña las facturas de un tramo de la antigüedad —las de cliente, o las de
// proveedor si se miran los pagos—, las más antiguas primero; pulsar una la abre.
func (p *Pantalla) verTramo(tramo string) {
	modelo, quien := api.ERPFacturaVenta, "cliente"
	if p.inicio.saldo() == SaldoPagos {
		modelo, quien = api.ERPFacturaCompra, "proveedor"
	}
	m, hay := p.modeloVisible(modelo)
	if p.svc == nil || p.lienzo == nil || !hay {
		return
	}
	d := p.nuevoDialogoVivo(m.Etiqueta+" · "+p.t(rotulosTramo[tramo]), ui.DialogoMD)
	var datos *Todas
	fallo := ""
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		switch {
		case fallo != "":
			return avisoEn(fallo, ui.AyudaPeligro, ancho)
		case datos == nil:
			b := ui.NuevosBloquesEsqueleto()
			return b.Con(b.BloqueFraccion(1, 8*tema.Rem))
		}
		return p.facturasDeTramo(v, *datos, tramo, quien, ancho, func(r Registro) {
			d.Cerrar()
			p.abrirRegistro(m.Clave, r.ID)
		})
	}
	d.abrir()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		t, err := TraerAbiertas(ctx, p.svc, m)
		enHilo(func() {
			if err != nil {
				fallo = MensajeDeError(err, p.tr)
			} else {
				datos = &t
			}
			d.pintar()
		})
	})
}

func (p *Pantalla) facturasDeTramo(v tema.Variante, datos Todas, tramo, quien string, ancho float32, abrir func(Registro)) fyne.CanvasObject {
	hoy, l := HoyISO(ahora()), p.tr.Locale()
	dia := func(r Registro) string { return DiaDePago(abiertaDe(r), hoy) }
	suyas := slices.DeleteFunc(slices.Clone(datos.Registros), func(r Registro) bool { return TramoDe(abiertaDe(r), hoy) != tramo })
	slices.SortStableFunc(suyas, func(a, b Registro) int { return cmp.Compare(dia(a), dia(b)) })
	var hijos []fyne.CanvasObject
	if !datos.Completo {
		hijos = append(hijos, avisoEn(p.t("data.partial", i18n.Vars{"n": len(datos.Registros)}), ui.AyudaAviso, ancho))
	}
	if len(suyas) == 0 {
		x := ui.NuevoVacio(p.t("aging.none"), "")
		x.Compacto = true
		return columna(tema.Espacio(3), append(hijos, x)...)
	}
	filas := make([]fyne.CanvasObject, len(suyas))
	var total int64
	for i, r := range suyas {
		total += abiertaDe(r).Total
		contraparte, _ := r.Data[quien].(string)
		cuando := diaLegible(l, dia(r))
		if n := diasEntre(dia(r), hoy); n > 0 {
			cuando = p.t("due.overdue", i18n.Vars{"n": n})
		}
		ref, importe := cmp.Or(r.Ref, NombreDe(r)), i18n.FormatCurrency(l, abiertaDe(r).Total)
		nombre := datos.Etiquetas[contraparte]
		f := ui.NuevaFilaPulsable(ref+" "+nombre+" "+cuando+" "+importe, extremos(ancho, func(libre float32) fyne.CanvasObject {
			return columna(0, parrafoEn(ref, tema.TextoXS, ui.Mono, "text", v, libre),
				parrafoEn(cmp.Or(nombre, SinValor), tema.TextoSM, ui.Normal, "text", v, libre),
				parrafoEn(cuando, tema.TextoXS, ui.Normal, "text-muted", v, libre))
		}, ui.NuevoRotulo(importe, tema.TextoSM, ui.Normal, "text")), func() { abrir(r) })
		f.SinRelleno, f.AltoMinimo = true, ui.SueloTactil(0)
		filas[i] = f
	}
	hijos = append(hijos, listaConFiletes(v, filas...))
	if datos.Completo {
		hijos = append(hijos, extremos(ancho, func(libre float32) fyne.CanvasObject {
			return parrafoEn(p.t("balance.total"), tema.TextoSM, ui.SemiNegrita, "text", v, libre)
		}, ui.NuevoRotulo(i18n.FormatCurrency(l, total), tema.TextoSM, ui.SemiNegrita, "text")))
	}
	return columna(tema.Espacio(3), hijos...)
}

// --- La previsión ----------------------------------------------------------------

// datosPrevision son las facturas abiertas de los dos lados.
type datosPrevision struct{ Cobros, Pagos Todas }

// cargarPrevision lee las facturas de cliente y de proveedor sin cobrar ni pagar. Sin las de
// proveedor solo se prevé lo que entra. Un fallo la deja sin pintar, como a sus vecinas.
func (p *Pantalla) cargarPrevision() {
	ventas, hay := p.modeloVisible(api.ERPFacturaVenta)
	if p.svc == nil || !hay {
		p.inicio.Prevision = nil
		return
	}
	compras, hayCompras := p.modeloVisible(api.ERPFacturaCompra)
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		d := datosPrevision{Pagos: Todas{Completo: true}}
		var err error
		if d.Cobros, err = TraerAbiertas(ctx, p.svc, ventas); err == nil && hayCompras {
			d.Pagos, err = TraerAbiertas(ctx, p.svc, compras)
		}
		enHilo(func() {
			p.inicio.Prevision = &d
			if err != nil {
				p.inicio.Prevision = nil
			}
			p.Repintar()
		})
	})
}

// tarjetaPrevision es la tarjeta de la portada, a todo el ancho; nil, sin datos.
func (b *Bienvenida) tarjetaPrevision(v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	d := b.Prevision
	if d == nil {
		return nil, 0
	}
	dentro := max(ancho-2*tema.Borde-2*TarjetaPX, 0)
	hijos := []fyne.CanvasObject{
		ui.NuevoRotulo(b.t("forecast.title"), tema.TextoXS, ui.Medio, "text-muted"),
		espacio(HuecoUno),
		parrafoEn(b.t("forecast.notice"), tema.TextoXS, ui.Normal, "text-subtle", v, dentro),
		espacio(tema.Espacio(3)),
	}
	leidas := len(d.Cobros.Registros) + len(d.Pagos.Registros)
	if leidas == 0 {
		x := ui.NuevoVacio(b.t("aging.none"), "")
		x.Compacto = true
		hijos = append(hijos, x)
	} else {
		if !d.Cobros.Completo || !d.Pagos.Completo {
			hijos = append(hijos, avisoEn(b.t("data.partial", i18n.Vars{"n": leidas}), ui.AyudaAviso, dentro), espacio(tema.Espacio(3)))
		}
		hijos = append(hijos, b.tablaPrevision(v, dentro))
	}
	o := tarjetaCon(v, columna(0, hijos...))
	return o, ui.AltoA(o, ancho)
}

// tablaPrevision es una fila por tramo con lo que entra, lo que sale, el saldo y el
// acumulado. En el teléfono no cabe y se desplaza de lado, como en la web.
func (b *Bienvenida) tablaPrevision(v tema.Variante, ancho float32) fyne.CanvasObject {
	abiertas := func(rs []Registro) []Abierta {
		out := make([]Abierta, len(rs))
		for i, r := range rs {
			out[i] = abiertaDe(r)
		}
		return out
	}
	t := &tablaCifras{v: v}
	t.fila(ui.Medio, "text-muted", b.t("tasks.due"), b.t("aging.receivables"), b.t("aging.payables"), b.t("balance.balance"), b.t("forecast.running"))
	for _, f := range Prevision(abiertas(b.Prevision.Cobros.Registros), abiertas(b.Prevision.Pagos.Registros), HoyISO(ahora())) {
		var rotulo string
		switch f.Tramo {
		case "vencido":
			rotulo = b.t("account.overdue")
		case "despues":
			rotulo = b.t("forecast.later")
		default:
			rotulo = b.t("forecast.weekOf", i18n.Vars{"date": diaLegible(b.loc, f.Desde)})
		}
		celdas := []string{rotulo}
		for i, n := range []int64{f.Cobros, f.Pagos, f.Neto, f.Acumulado} {
			if n == 0 && i < 3 {
				celdas = append(celdas, SinValor)
				continue
			}
			celdas = append(celdas, i18n.FormatCurrency(b.loc, n))
		}
		t.fila(ui.Normal, "text", celdas...)
		ultima := t.filas[len(t.filas)-1]
		for i, n := range []int64{f.Cobros, f.Pagos, f.Neto, f.Acumulado} {
			if n < 0 {
				ultima[i+1].Color = tema.Color("danger-text", v)
			}
		}
	}
	return t.objeto(ancho, b.Afuera)
}

// tablaCifras es una tabla `text-xs`: la primera columna a la izquierda y las demás, de
// cifras, a la derecha, con un filete bajo cada fila.
type tablaCifras struct {
	v       tema.Variante
	filas   [][]*canvas.Text
	filetes []fyne.CanvasObject
	anchos  []float32
}

const (
	celdaCifrasPY = 1.5 * 0.25 * tema.Rem
	celdaCifrasPX = 3 * 0.25 * tema.Rem
)

var altoFilaCifras = tema.TextoXS.Linea + 2*celdaCifrasPY + tema.Borde

func (t *tablaCifras) fila(peso ui.Peso, tinta string, celdas ...string) {
	fila := make([]*canvas.Text, len(celdas))
	if t.anchos == nil {
		t.anchos = make([]float32, len(celdas))
	}
	for i, s := range celdas {
		fila[i] = ui.Texto(s, tema.TextoXS, peso, tema.Color(tinta, t.v))
		t.anchos[i] = max(t.anchos[i], ui.Medir(s, tema.TextoXS, peso).Width+celdaCifrasPX)
	}
	t.filas = append(t.filas, fila)
	t.filetes = append(t.filetes, canvas.NewRectangle(tema.Color("border-subtle", t.v)))
}

func (t *tablaCifras) objeto(ancho float32, afuera func() Desplazador) fyne.CanvasObject {
	minimo := float32(0)
	for _, w := range t.anchos {
		minimo += w
	}
	if minimo <= ancho {
		t.anchos = RepartoERP(ancho, t.anchos, t.anchos, make([]float32, len(t.anchos)))
	}
	objs := slices.Clone(t.filetes)
	for _, f := range t.filas {
		for _, c := range f {
			objs = append(objs, c)
		}
	}
	o := container.New(t, objs...)
	if minimo > ancho {
		return nuevoDesplazaLado(o, minimo, afuera)
	}
	return o
}

func (t *tablaCifras) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, float32(len(t.filas))*altoFilaCifras)
}

func (t *tablaCifras) Layout(_ []fyne.CanvasObject, tam fyne.Size) {
	for i, f := range t.filas {
		y := float32(i) * altoFilaCifras
		x := float32(0)
		for c, texto := range f {
			x += t.anchos[c]
			izq := float32(0)
			if c > 0 {
				izq = x - texto.MinSize().Width
			}
			ui.ColocarTexto(texto, tema.TextoXS, izq, y+celdaCifrasPY)
		}
		t.filetes[i].Move(fyne.NewPos(0, y+altoFilaCifras-tema.Borde))
		t.filetes[i].Resize(fyne.NewSize(tam.Width, tema.Borde))
	}
}
