// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"bytes"
	"context"
	"errors"
	"io"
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

// # Resultados y balance por grupos (`Resultados.tsx`)
//
// Lo mismo que el sumas y saldos, agrupado por los siete grupos del plan. Es informativo y lo
// dice arriba: no son las cuentas anuales, que llevan reclasificaciones que aquí no hay. Si
// el período tiene el asiento de regularización —que deja a cero los ingresos y los gastos—,
// se avisa: el resultado que sale no es el del ejercicio.

// AnchoResultados es `max-w-5xl`.
const AnchoResultados float32 = 64 * tema.Rem

// rotuloGrupo es cómo se llama cada grupo del plan (`ROTULO_GRUPO`). Los que no están son
// «Otras cuentas».
var rotuloGrupo = map[string]string{
	"1": "results.group1", "2": "results.group2", "3": "results.group3", "4": "results.group4",
	"5": "results.group5", "6": "results.expenses", "7": "results.income",
}

// ObjetoResultados es la pantalla.
func (b *Libro) ObjetoResultados(v tema.Variante) fyne.CanvasObject {
	ancho := anchoUtilDe(b.Ventana, AnchoResultados)
	p := &pila{}
	poner := func(o fyne.CanvasObject, arriba float32) { p.add(o, ui.AltoA(o, ancho), arriba) }
	cab, alto := b.cabecera("nav.results", ancho)
	p.add(cab, alto, 0)
	poner(avisoEn(b.tr.T("results.notice", nil), ui.AyudaInfo, ancho), TituloLibroMB)
	switch {
	case b.pendiente(p, b.Resultados == nil || b.Situacion == nil, ancho, v):
	case !b.HayCuentas:
		o, alto := vacioLibro(b.tr, b.claveVacio(), v)
		p.add(o, alto, TituloLibroMB)
	default:
		if b.Resultados.Regularizado {
			poner(avisoEn(b.tr.T("results.closedNotice", nil), ui.AyudaAviso, ancho), TituloLibroMB)
		}
		dentro := ancho - 2*tema.Borde - 2*TarjetaPX
		poner(tarjetaCon(v, b.cuadroResultados(v, dentro)), tema.Espacio(4))
		poner(tarjetaCon(v, b.cuadroSituacion(v, dentro)), tema.Espacio(4))
	}
	o, alto := p.objeto()
	return enPagina(o, alto, AnchoResultados)
}

// tarjetaCon es la `Card p-4` con lo que se le meta.
func tarjetaCon(v tema.Variante, contenido fyne.CanvasObject) fyne.CanvasObject {
	fondo, _ := fondoTarjeta(v, bordeTarjeta(v))
	m := tema.Borde + TarjetaPX
	return container.New(encimaDe{}, fondo, container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, contenido))
}

func (b *Libro) cuadroResultados(v tema.Variante, ancho float32) fyne.CanvasObject {
	r := b.Resultados
	hijos := []fyne.CanvasObject{ui.NuevoRotulo(b.tr.T("results.ofPeriod", nil), tema.TextoSM, ui.SemiNegrita, "text"), espacio(HuecoDos)}
	for _, g := range []*GrupoCuentas{r.Ingresos, r.Gastos} {
		if g != nil {
			hijos = append(hijos, b.grupo(v, "r", *g, ancho))
		}
	}
	return columna(0, append(hijos, b.total(v, "results.result", r.Resultado, ui.SemiNegrita, ancho))...)
}

func (b *Libro) cuadroSituacion(v tema.Variante, ancho float32) fyne.CanvasObject {
	s := b.Situacion
	titulo := b.tr.T("results.situation", nil)
	if _, hasta := RangoDeCorte(b.corte(), ahora()); hasta != "" {
		titulo = b.tr.T("results.situationAt", i18n.Vars{"date": diaLegible(b.loc, hasta)})
	}
	cab := []fyne.CanvasObject{ui.NuevoRotulo(titulo, tema.TextoSM, ui.SemiNegrita, "text")}
	if s.TotalActivo != s.TotalPasivo {
		cab = append(cab, ui.NuevaInsignia(b.tr.T("balance.doesNotSquare", nil), ui.InsigniaPeligro))
	}
	cols, w := 1, ancho
	if b.Ventana >= ui.CorteMD {
		cols, w = 2, (ancho-tema.Espacio(8))/2
	}
	lado := func(clave string, grupos []GrupoCuentas, resto ...fyne.CanvasObject) fyne.CanvasObject {
		hijos := []fyne.CanvasObject{ui.NuevoRotulo(b.tr.T(clave, nil), tema.TextoXS, ui.SemiNegrita, "text-muted")}
		for _, g := range grupos {
			hijos = append(hijos, b.grupo(v, "s", g, w))
		}
		return ui.AlAncho(w, columna(0, append(hijos, resto...)...))
	}
	activo := lado("results.assets", s.Activo, b.total(v, "balance.total", s.TotalActivo, ui.SemiNegrita, w))
	// Lo ganado y aún sin repartir es de los socios: sin él no cuadraría.
	pasivo := lado("results.liabilities", s.Pasivo,
		b.total(v, "results.accumulated", s.Resultado, ui.Normal, w), fileteEn(v),
		b.total(v, "balance.total", s.TotalPasivo, ui.SemiNegrita, w))
	lados := columna(tema.Espacio(4), activo, pasivo)
	if cols == 2 {
		alto := max(ui.AltoA(activo, w), ui.AltoA(pasivo, w))
		lados = container.New(dosColumnas{Hueco: tema.Espacio(8), Alto: alto}, activo, pasivo)
	}
	return columna(HuecoDos, flujo(ancho, cab...), lados)
}

// dosColumnas reparte el ancho a medias, las dos arriba.
type dosColumnas struct{ Hueco, Alto float32 }

func (d dosColumnas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, d.Alto) }

func (d dosColumnas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	w := max((t.Width-d.Hueco)/2, 0)
	for i, o := range objs {
		o.Move(fyne.NewPos(float32(i)*(w+d.Hueco), 0))
		o.Resize(fyne.NewSize(w, t.Height))
	}
}

func fileteEn(v tema.Variante) fyne.CanvasObject {
	r := canvas.NewRectangle(tema.Color("border", v))
	r.SetMinSize(fyne.NewSize(0, tema.Borde))
	return r
}

// grupo es un grupo con sus cuentas plegadas debajo: se pulsa para verlas.
func (b *Libro) grupo(v tema.Variante, cuadro string, g GrupoCuentas, ancho float32) fyne.CanvasObject {
	clave, hay := rotuloGrupo[g.Grupo]
	if !hay {
		clave = "results.other"
	}
	rotulo := b.tr.T(clave, nil)
	if hay {
		rotulo = g.Grupo + " " + rotulo
	}
	llave := cuadro + g.Grupo
	abierto := b.Desplegados[llave]
	flecha := iconos.ChevronDerecha
	if abierto {
		flecha = iconos.ChevronAbajo
	}
	importe := i18n.FormatCurrency(b.loc, g.Importe)
	alto := ui.SueloTactil(tema.TextoSM.Linea + 2*HuecoDos)
	fila := ui.NuevaFilaPulsable(rotulo+" "+importe, conAire(alto, tema.TextoSM, extremos(ancho, func(libre float32) fyne.CanvasObject {
		glifo := float32(14)
		return container.New(ui.Fila{Hueco: HuecoDos}, iconos.Trazo(flecha, glifo, "text-muted", v).Objeto(),
			parrafoEn(rotulo, tema.TextoSM, ui.Normal, "text", v, max(libre-glifo-HuecoDos, 0)))
	}, ui.NuevoRotulo(importe, tema.TextoSM, ui.Normal, "text"))), func() {
		if b.Desplegados == nil {
			b.Desplegados = map[string]bool{}
		}
		b.Desplegados[llave] = !abierto
		if b.repintar != nil {
			b.repintar()
		}
	})
	fila.SinRelleno, fila.AltoMinimo = true, alto
	hijos := []fyne.CanvasObject{fila}
	if abierto {
		sangria := tema.Espacio(4)
		for _, c := range g.Cuentas {
			hijos = append(hijos, conSangria(sangria, extremos(ancho-sangria, func(libre float32) fyne.CanvasObject {
				return parrafoEn(c.Cuenta, tema.TextoXS, ui.Mono, "text-muted", v, libre)
			}, ui.NuevoRotulo(i18n.FormatCurrency(b.loc, c.Importe), tema.TextoXS, ui.Normal, "text-muted"))))
		}
		hijos = append(hijos, espacio(HuecoDos))
	}
	return columna(0, append(hijos, fileteEn(v))...)
}

// total es «Resultado … 1.234,00 €», en rojo si es negativo.
func (b *Libro) total(v tema.Variante, clave string, importe int64, peso ui.Peso, ancho float32) fyne.CanvasObject {
	tinta := "text"
	if importe < 0 {
		tinta = "danger-text"
	}
	return container.New(ui.Margen{Arr: HuecoDos, Abj: HuecoDos}, extremos(ancho, func(libre float32) fyne.CanvasObject {
		return parrafoEn(b.tr.T(clave, nil), tema.TextoSM, peso, "text", v, libre)
	}, ui.NuevoRotulo(i18n.FormatCurrency(b.loc, importe), tema.TextoSM, peso, tinta)))
}

// --- Lo que hablan las tres pantallas con el servicio -----------------------------

// abrirContabilidad deja el libro, el balance o los resultados como recién abiertos: cada
// pantalla empieza en su período, como en la web, que la monta de nuevo.
func (p *Pantalla) abrirContabilidad(periodo string) {
	b := p.libro
	b.Periodo, b.Desde, b.Hasta, b.fechas = periodo, "", "", [2]*ui.Entrada{}
	b.AlPeriodo, b.AlFechas, b.repintar = p.cambiarPeriodo, p.cambiarFechas, p.Repintar
	b.AlMayor, b.AlExportar, b.AlMas, b.Exportando = nil, nil, nil, false
	b.Desplegados = nil
	switch p.Vista {
	case VistaLibro:
		b.AlExportar, b.AlMas = p.exportarDiario, p.masAsientos
	case VistaBalance:
		b.AlMayor, b.AlExportar = p.verMayor, p.exportarBalance
	}
	b.vaciar()
}

// vaciar quita lo leído: lo que viene es de otro período.
func (b *Libro) vaciar() {
	b.Asientos, b.Balance, b.Resultados, b.Situacion, b.Fallo = nil, nil, nil, nil, ""
	b.HayMas, b.CargandoMas = false, false
}

// cambiarPeriodo es el `onPeriodo` de la cabecera: vuelve a pedir la pantalla abierta con el
// corte nuevo, enseñando la rueda mientras tanto. «Entre dos fechas» arranca del rango que se
// estaba mirando: lo normal es retocarlo.
func (p *Pantalla) cambiarPeriodo(periodo string) {
	b := p.libro
	desde, hasta := "", ""
	if periodo == "propio" {
		desde, hasta = RangoDeCorte(b.corte(), time.Now())
	}
	b.fechas = [2]*ui.Entrada{}
	b.Periodo = periodo
	p.cambiarFechas(desde, hasta)
}

// cambiarFechas pide el rango nuevo. Al revés no se pide nada: se dice.
func (p *Pantalla) cambiarFechas(desde, hasta string) {
	b := p.libro
	b.Desde, b.Hasta = desde, hasta
	if CorteAlReves(b.corte()) {
		p.Repintar()
		return
	}
	b.vaciar()
	p.Repintar()
	switch p.Vista {
	case VistaLibro:
		p.cargarLibro()
	case VistaBalance:
		p.cargarBalance()
	case VistaResultados:
		p.cargarResultados()
	}
}

// pedirLibro pide algo de una de las tres pantallas y lo pone en el hilo de la interfaz, si
// sigue abierta y en el mismo corte: un período que contesta tarde no pisa al que se eligió
// después.
func pedirLibro[X any](p *Pantalla, pedir func(ctx context.Context, desde, hasta string) (X, error), poner func(X)) {
	if p.svc == nil {
		return
	}
	vista, corte := p.Vista, p.libro.corte()
	desde, hasta := RangoDeCorte(corte, time.Now())
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		x, err := pedir(ctx, desde, hasta)
		enHilo(func() {
			if p.Vista != vista || p.libro.corte() != corte {
				return
			}
			if err != nil {
				p.libro.Fallo = MensajeDeError(err, p.tr)
			} else {
				poner(x)
			}
			p.Repintar()
		})
	})
}

// cargarLibro pide los últimos cincuenta asientos del período elegido.
func (p *Pantalla) cargarLibro() {
	pedirLibro(p, func(ctx context.Context, desde, hasta string) ([]api.ERPAsiento, error) {
		return p.svc.LibroEntre(ctx, LimitePagina, desde, hasta)
	}, func(as []api.ERPAsiento) {
		p.libro.Asientos, p.libro.HayMas = vacioSiFalla(as, nil), len(as) == LimitePagina
	})
}

// cargarBalance pide el sumas y saldos del período elegido.
func (p *Pantalla) cargarBalance() {
	pedirLibro(p, func(ctx context.Context, desde, hasta string) (api.ERPBalance, error) {
		return p.svc.BalanceEntre(ctx, desde, hasta)
	}, func(x api.ERPBalance) { p.libro.Balance = &x })
}

// cargarResultados pide los movimientos del período y, para la situación, los saldos DESDE EL
// PRINCIPIO: lo que se tiene no empieza en enero.
func (p *Pantalla) cargarResultados() {
	pedirLibro(p, func(ctx context.Context, desde, hasta string) ([2]api.ERPBalance, error) {
		periodo, err := p.svc.BalanceEntre(ctx, desde, hasta)
		if err != nil {
			return [2]api.ERPBalance{}, err
		}
		acumulado, err := p.svc.BalanceEntre(ctx, "", hasta)
		return [2]api.ERPBalance{periodo, acumulado}, err
	}, func(x [2]api.ERPBalance) {
		r, s := ResultadosDe(x[0].Cuentas), SituacionDe(x[1].Cuentas)
		p.libro.Resultados, p.libro.Situacion, p.libro.HayCuentas = &r, &s, len(x[1].Cuentas) > 0
	})
}

// masAsientos trae los cincuenta que siguen al último.
func (p *Pantalla) masAsientos() {
	b := p.libro
	if p.svc == nil || b.CargandoMas || len(b.Asientos) == 0 {
		return
	}
	corte, ultimo := b.corte(), b.Asientos[len(b.Asientos)-1].ID
	desde, hasta := RangoDeCorte(corte, time.Now())
	b.CargandoMas = true
	p.Repintar()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		mas, err := p.svc.LibroTras(ctx, LimitePagina, desde, hasta, ultimo)
		enHilo(func() {
			// Si entretanto se cambió el período, esta página ya no sigue a nada.
			if p.Vista != VistaLibro || b.corte() != corte || len(b.Asientos) == 0 || b.Asientos[len(b.Asientos)-1].ID != ultimo {
				return
			}
			b.CargandoMas = false
			if err != nil {
				p.avisar(ui.AvisoPeligro, MensajeDeError(err, p.tr))
			} else {
				b.Asientos, b.HayMas = append(b.Asientos, mas...), len(mas) == LimitePagina
			}
			p.Repintar()
		})
	})
}

// --- El CSV ----------------------------------------------------------------------

// nombreCSV es «libro-diario-2026-01-01-2026-03-31.csv»: el período va en el nombre.
func nombreCSV(que string, c Corte) string {
	desde, hasta := RangoDeCorte(c, time.Now())
	partes := []string{que}
	for _, d := range []string{desde, hasta} {
		if d != "" {
			partes = append(partes, d)
		}
	}
	return strings.Join(partes, "-") + ".csv"
}

func (p *Pantalla) bajarCSV(que string, c Corte, datos []byte) {
	p.fondo(func() { p.guardarYAbrir(io.NopCloser(bytes.NewReader(datos)), nombreCSV(que, c), nil) })
}

func (p *Pantalla) exportarBalance() {
	b := p.libro
	if b.Balance == nil {
		return
	}
	p.bajarCSV("sumas-y-saldos", b.corte(), CSVDelBalance([]string{
		p.t("ledger.account"), p.t("ledger.debit"), p.t("ledger.credit"), p.t("balance.balance"),
	}, *b.Balance))
}

// exportarDiario baja TODO el período y no lo que hay a la vista: se vuelve a pedir, página a
// página.
func (p *Pantalla) exportarDiario() {
	b := p.libro
	if p.svc == nil || b.Exportando {
		return
	}
	corte := b.corte()
	desde, hasta := RangoDeCorte(corte, time.Now())
	cabecera := []string{
		p.t("ledger.date"), p.t("ledger.journal"), p.t("ledger.reference"), p.t("ledger.concept"),
		p.t("list.status"), p.t("ledger.account"), p.t("ledger.debit"), p.t("ledger.credit"),
	}
	b.Exportando = true
	p.Repintar()
	p.fondo(func() {
		// Más que el plazo de una petición: pueden ser cientos de páginas.
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancelar()
		todos, err := DiarioEntero(ctx, p.svc, desde, hasta)
		enHilo(func() {
			b.Exportando = false
			if err != nil {
				texto := p.t("ledger.exportFailed")
				if !errors.Is(err, errDiarioRoto) {
					texto = MensajeDeError(err, p.tr)
				}
				p.avisar(ui.AvisoPeligro, texto)
			}
			p.Repintar()
		})
		if err == nil {
			p.guardarYAbrir(io.NopCloser(bytes.NewReader(CSVDelDiario(cabecera, todos))), nombreCSV("libro-diario", corte), nil)
		}
	})
}
