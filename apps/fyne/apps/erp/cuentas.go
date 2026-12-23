// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/erp/dominio"
)

// # Las cuentas que hace la interfaz (`lib/cuentas.ts`)
//
// El cambio, el arqueo, los tramos de lo pendiente, la previsión y los resultados, en
// céntimos enteros y con fechas `YYYY-MM-DD`. Las dos versiones pasan los mismos casos:
// `testdata/cuentas.json`.

// Billetes son los que se ofrecen de un toque al cobrar en efectivo, en céntimos.
var Billetes = []int64{1000, 2000, 5000}

// BilletesPara son los que cubren `total`; el importe exacto va aparte.
func BilletesPara(total int64) []int64 {
	out := []int64{}
	for _, b := range Billetes {
		if total > 0 && b > total {
			out = append(out, b)
		}
	}
	return out
}

// CambioDe es el cambio de una entrega en efectivo; false si lo recibido no llega.
func CambioDe(recibido, total int64) (int64, bool) {
	if recibido < total {
		return 0, false
	}
	return recibido - total, true
}

// DescuadreDe es lo contado menos lo que debería haber: positivo sobra, negativo falta.
func DescuadreDe(contado, fondo, efectivo int64) int64 { return contado - (fondo + efectivo) }

// diaUTC lee un `YYYY-MM-DD`; false si no es un día de verdad.
func diaUTC(texto string) (time.Time, bool) {
	t, err := time.Parse(time.DateOnly, texto)
	return t, err == nil
}

// diasEntre son los días de calendario de `desde` a `hasta`.
func diasEntre(desde, hasta string) int {
	d, _ := diaUTC(desde)
	h, _ := diaUTC(hasta)
	return int(h.Sub(d) / (24 * time.Hour))
}

func sumarDias(dia string, n int) string {
	d, _ := diaUTC(dia)
	return d.AddDate(0, 0, n).Format(time.DateOnly)
}

// Abierta es una factura abierta, con lo justo para repartirla.
type Abierta struct {
	Vencimiento string `json:"vencimiento"`
	Fecha       string `json:"fecha"`
	Total       int64  `json:"total"`
}

// abiertaDe saca lo de `Abierta` de un registro.
func abiertaDe(r Registro) Abierta {
	v, _ := r.Data["vencimiento"].(string)
	f, _ := r.Data["fecha"].(string)
	total, _ := entero(r.Data["total"])
	return Abierta{Vencimiento: v, Fecha: f, Total: total}
}

// DiaDePago es el día en que toca cobrarla o pagarla: su vencimiento o, si no lo tiene,
// su fecha. Es la regla de `Antiguedad` del servicio: los tramos se abren con esto.
func DiaDePago(f Abierta, hoy string) string {
	if _, ok := diaUTC(f.Vencimiento); ok {
		return f.Vencimiento
	}
	if _, ok := diaUTC(f.Fecha); ok {
		return f.Fecha
	}
	return hoy
}

// TramoDe es el tramo de antigüedad de una factura abierta, con los cortes del servicio.
func TramoDe(f Abierta, hoy string) string {
	switch dias := diasEntre(DiaDePago(f, hoy), hoy); {
	case dias <= 0:
		return "al_dia"
	case dias <= 30:
		return "1_30"
	case dias <= 60:
		return "31_60"
	case dias <= 90:
		return "61_90"
	}
	return "mas_90"
}

// SemanasPrevision son las que enseña la previsión, contando la que corre.
const SemanasPrevision = 8

// FilaPrevision es una fila de la previsión: lo ya vencido, una semana o lo de después.
// Acumulado es el neto de esta fila y de las de antes.
type FilaPrevision struct {
	Tramo     string `json:"tramo"`
	Desde     string `json:"desde"`
	Cobros    int64  `json:"cobros"`
	Pagos     int64  `json:"pagos"`
	Neto      int64  `json:"neto"`
	Acumulado int64  `json:"acumulado"`
}

// Prevision reparte por su vencimiento las facturas emitidas que siguen abiertas: lo ya
// vencido, las próximas semanas (de lunes a domingo; la primera, desde hoy) y lo de después.
func Prevision(cobros, pagos []Abierta, hoy string) []FilaPrevision {
	d, _ := diaUTC(hoy)
	lunes := sumarDias(hoy, -(int(d.Weekday())+6)%7)
	filas := make([]FilaPrevision, SemanasPrevision+2)
	filas[0].Tramo, filas[SemanasPrevision+1].Tramo = "vencido", "despues"
	for i := range SemanasPrevision {
		filas[i+1].Tramo, filas[i+1].Desde = "semana", sumarDias(lunes, 7*i)
	}
	filas[1].Desde = hoy
	cual := func(f Abierta) *FilaPrevision {
		dia := DiaDePago(f, hoy)
		if dia < hoy {
			return &filas[0]
		}
		return &filas[min(diasEntre(lunes, dia)/7, SemanasPrevision)+1]
	}
	for _, f := range cobros {
		cual(f).Cobros += f.Total
	}
	for _, f := range pagos {
		cual(f).Pagos += f.Total
	}
	var acumulado int64
	for i := range filas {
		filas[i].Neto = filas[i].Cobros - filas[i].Pagos
		acumulado += filas[i].Neto
		filas[i].Acumulado = acumulado
	}
	return filas
}

// ImporteCuenta es una cuenta con lo que suma.
type ImporteCuenta struct {
	Cuenta  string `json:"cuenta"`
	Importe int64  `json:"importe"`
}

// GrupoCuentas son las cuentas de un grupo del plan (su primera cifra; «otros» si no
// empieza por ninguna) con lo que suman.
type GrupoCuentas struct {
	Grupo   string          `json:"grupo"`
	Importe int64           `json:"importe"`
	Cuentas []ImporteCuenta `json:"cuentas"`
}

// Resultados son los ingresos (grupo 7, el haber en positivo), los gastos (grupo 6, el debe
// en positivo) y su diferencia. Regularizado avisa de que hay movimiento en la 129: un
// asiento de regularización lleva allí el resultado y deja los grupos 6 y 7 a cero.
type Resultados struct {
	Ingresos     *GrupoCuentas `json:"ingresos"`
	Gastos       *GrupoCuentas `json:"gastos"`
	Resultado    int64         `json:"resultado"`
	Regularizado bool          `json:"regularizado"`
}

// Situacion es el activo y el pasivo por grupos. TotalPasivo lleva el resultado dentro.
type Situacion struct {
	Activo      []GrupoCuentas `json:"activo"`
	Pasivo      []GrupoCuentas `json:"pasivo"`
	TotalActivo int64          `json:"total_activo"`
	TotalPasivo int64          `json:"total_pasivo"`
	Resultado   int64          `json:"resultado"`
}

func agrupar(filas []ImporteCuenta) []GrupoCuentas {
	out := []GrupoCuentas{}
	for _, f := range filas {
		if f.Importe == 0 {
			continue
		}
		grupo := "otros"
		if f.Cuenta != "" && f.Cuenta[0] >= '1' && f.Cuenta[0] <= '9' {
			grupo = f.Cuenta[:1]
		}
		i := slices.IndexFunc(out, func(g GrupoCuentas) bool { return g.Grupo == grupo })
		if i < 0 {
			i = len(out)
			out = append(out, GrupoCuentas{Grupo: grupo})
		}
		out[i].Importe += f.Importe
		out[i].Cuentas = append(out[i].Cuentas, f)
	}
	slices.SortFunc(out, func(a, b GrupoCuentas) int { return cmp.Compare(a.Grupo, b.Grupo) })
	return out
}

// ResultadosDe son los del período: `saldos` es el sumas y saldos de ESE período.
func ResultadosDe(saldos []api.ERPSaldoCuenta) Resultados {
	var ingresos, gastos []ImporteCuenta
	out := Resultados{}
	for _, s := range saldos {
		switch {
		case strings.HasPrefix(s.Cuenta, "7"):
			ingresos = append(ingresos, ImporteCuenta{s.Cuenta, s.Haber - s.Debe})
		case strings.HasPrefix(s.Cuenta, "6"):
			gastos = append(gastos, ImporteCuenta{s.Cuenta, s.Debe - s.Haber})
		case strings.HasPrefix(s.Cuenta, "129"):
			out.Regularizado = out.Regularizado || s.Debe != 0 || s.Haber != 0
		}
	}
	if g := agrupar(ingresos); len(g) > 0 {
		out.Ingresos, out.Resultado = &g[0], g[0].Importe
	}
	if g := agrupar(gastos); len(g) > 0 {
		out.Gastos = &g[0]
		out.Resultado -= g[0].Importe
	}
	return out
}

// SituacionDe es la situación a una fecha: `saldos` es el sumas y saldos DESDE EL PRINCIPIO
// hasta ella. Los grupos 2 y 3 son activo aunque alguna cuenta reste (la amortización); el 1
// es patrimonio o deuda; en el 4 y el 5 manda el signo de cada cuenta. Lo que no encaja se
// enseña igual, por su signo. Con el libro cuadrado, los dos totales salen iguales.
func SituacionDe(saldos []api.ERPSaldoCuenta) Situacion {
	var activo, pasivo []ImporteCuenta
	out := Situacion{}
	for _, s := range saldos {
		saldo, grupo := s.Debe-s.Haber, ""
		if s.Cuenta != "" {
			grupo = s.Cuenta[:1]
		}
		switch {
		case grupo == "6" || grupo == "7":
			out.Resultado -= saldo
		case grupo == "2" || grupo == "3" || (grupo != "1" && saldo > 0):
			activo = append(activo, ImporteCuenta{s.Cuenta, saldo})
			out.TotalActivo += saldo
		default:
			pasivo = append(pasivo, ImporteCuenta{s.Cuenta, -saldo})
			out.TotalPasivo -= saldo
		}
	}
	out.TotalPasivo += out.Resultado
	out.Activo, out.Pasivo = agrupar(activo), agrupar(pasivo)
	return out
}

var correoEscrito = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)

// FormasDe son las formas con las que un NIF o un correo puede estar guardado: el servicio
// los guarda como se escribieron y busca por igualdad exacta, así que se pregunta por lo
// escrito y por sus formas normales.
func FormasDe(campo, escrito, pais string) []string {
	texto := strings.TrimSpace(escrito)
	out := []string{}
	poner := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if campo == "correo" {
		if correoEscrito.MatchString(texto) {
			poner(texto)
			poner(strings.ToLower(texto))
		}
		return out
	}
	formas := dominio.VariantesNIF(texto)
	// Con menos de siete no es un NIF de ningún país: se está escribiendo.
	if len(formas) == 0 || len(formas[0]) < 7 {
		return out
	}
	poner(texto)
	for _, f := range formas {
		poner(f)
	}
	if len(formas) == 1 && pais != "" {
		poner(dominio.PrefijoIVA(pais) + formas[0])
	}
	return out
}
