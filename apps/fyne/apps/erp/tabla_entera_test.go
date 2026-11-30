// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// listaConNombreLargo es la lista del arnés con un cliente cuyo nombre no cabe: es lo
// que hace que `table-layout: auto` encoja TODAS las columnas.
func listaConNombreLargo(t *testing.T) *Lista {
	t.Helper()
	l := NuevaLista(traductor(t))
	l.Modelo, l.Pagina, l.Fase = facturaArnes(), facturasArnes(), Exito
	l.AlDuplicar = func(Registro) {}
	l.Pagina.Etiquetas["c1"] = "Suministros Industriales del Norte, Sociedad Limitada Unipersonal y Compañía de Distribución Comarcal"
	return l
}

// TestLaTablaAnchaNoParteReferenciasNiFechas: desde 48 rem de caja (`@container` y
// `@3xl:whitespace-nowrap` en la web) la referencia, las fechas y las cifras van en una
// línea y es el nombre —lo único que se puede repartir— el que absorbe el ancho. Antes
// un solo nombre largo partía «1 sept 2026» en dos líneas y «FV-2026-00041» en dos o
// tres en TODAS las filas. Por debajo (la ficha abierta al lado) se parte como siempre.
// VISTO EN ROJO sin subir el mínimo de las columnas enteras.
func TestLaTablaAnchaNoParteReferenciasNiFechas(t *testing.T) {
	l := listaConNombreLargo(t)
	res := l.resolver(970)
	for i, c := range res.cols {
		if !c.entera {
			continue
		}
		for f := range res.celdas {
			cel := res.celdas[f][i]
			if n := len(lineasCelda(cel, res.anchos[i]-2*CeldaPX)); n != 1 {
				t.Errorf("a 970, «%s» de la columna %q va en %d líneas", cel.texto, c.clave, n)
			}
		}
	}
	// El nombre largo sí se reparte, y su fila crece con él; las demás, una línea.
	if n := len(lineasCelda(res.celdas[0][2], res.anchos[2]-2*CeldaPX)); n < 2 {
		t.Errorf("el nombre largo va en %d línea: nadie ha absorbido el ancho", n)
	}
	for f := 1; f < len(res.altos); f++ {
		if res.altos[f] != AltoFilaERP {
			t.Errorf("la fila %d mide %v; con todo en una línea, %v", f, res.altos[f], AltoFilaERP)
		}
	}
	// La tabla no desborda: las columnas suman su caja.
	var suma float32
	for _, a := range res.anchos {
		suma += a
	}
	if suma > 970.5 {
		t.Errorf("a 970 las columnas suman %.2f: la tabla desborda", suma)
	}

	// Enteras son la referencia, las dos fechas y el total; ni el nombre ni el estado.
	enteras := map[string]bool{}
	for _, c := range res.cols {
		enteras[c.clave] = c.entera
	}
	for clave, quiero := range map[string]bool{"ref": true, "fecha": true, "vencimiento": true, "total": true, "cliente": false, "estado": false} {
		if enteras[clave] != quiero {
			t.Errorf("la columna %q entera: %v; quiero %v", clave, enteras[clave], quiero)
		}
	}

	// Estrecha (la ficha abierta deja unos 700): todo en una línea no cabe y se parte.
	estrecha := l.resolver(700)
	partidas := 0
	for i, c := range estrecha.cols {
		if !c.entera {
			continue
		}
		for f := range estrecha.celdas {
			if len(lineasCelda(estrecha.celdas[f][i], estrecha.anchos[i]-2*CeldaPX)) > 1 {
				partidas++
			}
		}
	}
	if partidas == 0 {
		t.Error("a 700 nada se parte: el corte de TablaEntera no está actuando")
	}
	if !EnUnaLinea(api.ERPFecha) || !EnUnaLinea(api.ERPFechaHora) || !EnUnaLinea(api.ERPDinero) || EnUnaLinea(api.ERPRelacion) || EnUnaLinea("texto") {
		t.Error("EnUnaLinea no es la de formato.ts: cifras y fechas sí, lo demás no")
	}
}

// TestLaObligacionSeApilaEnElTelefono: por debajo de `sm` la fecha y su insignia bajan
// bajo el nombre (`max-sm:flex-col max-sm:items-stretch max-sm:gap-1.5`), y el nombre
// tiene para él todo el ancho. En una fila no encogían y a 360, con «pasada tu fecha:
// hoy es el último día», el nombre de la obligación se quedaba en nada.
// VISTO EN ROJO con la fila de escritorio a 360.
func TestLaObligacionSeApilaEnElTelefono(t *testing.T) {
	b := portadaArnes(t, 360)
	// El último día de plazo: la insignia más larga de las cuatro.
	o := b.Proximas[0]
	o.Recomendada = b.Hoy.AddDate(0, 0, -3)
	o.Limite = time.Date(b.Hoy.Year(), b.Hoy.Month(), b.Hoy.Day(), 0, 0, 0, 0, time.UTC)
	const ancho = 318 // la caja a 360: `px-5` y los dos bordes
	fila, alto := b.proxima(tema.Claro, o, ancho)
	textos := textosDe(fila)
	nombre := o.Nombre + " · " + RotuloDePeriodo(o.Periodo, b.loc, b.tr)
	if ui.Medir(nombre, tema.TextoSM, ui.Medio).Width <= ancho-2*FilaOblPX && !contiene(textos, nombre) {
		t.Errorf("a 360 el nombre no va entero: %q", textos)
	}
	// Nombre y línea, el hueco, y la fecha con su insignia en una o dos líneas.
	base := 2*ProximaPY + tema.TextoSM.Linea + tema.TextoXS.Linea + ProximaHuecoMovil
	rot := b.t("obligations.lastDay")
	ins := ui.MedidaInsignia(rot)
	una, dos := base+max(tema.TextoXS.Linea, ins.Height), base+tema.TextoXS.Linea+HuecoDos+ins.Height
	if abs := func(x float32) float32 { return max(x, -x) }; abs(alto-una) > 0.01 && abs(alto-dos) > 0.01 {
		t.Errorf("la fila apilada mide %v; quiero %v (fecha e insignia juntas) o %v (la insignia debajo)", alto, una, dos)
	}
	// En escritorio sigue siendo una fila de dos líneas.
	e := portadaArnes(t, 1280)
	if _, alto := e.proxima(tema.Claro, e.Proximas[0], 854); alto != 2*ProximaPY+tema.TextoSM.Linea+tema.TextoXS.Linea {
		t.Errorf("a 1280 la fila mide %v: no es la de dos líneas de siempre", alto)
	}
}
