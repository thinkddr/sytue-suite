// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// Lo que se ve de una hoja y no está en sus celdas —el formato condicional, las tablas, los
// minigráficos y la escena de los gráficos— lo calcula office/aspecto, que es también con lo que
// se pinta en el papel (office/model). Aquí llevan los nombres con los que los conoce la app.
type (
	// Celda es una celda: su columna y su fila, desde 0.
	Celda = aspecto.Celda

	// ReglaCond es una regla de formato condicional, y reglaCruda, como llega del documento.
	ReglaCond  = aspecto.Regla
	reglaCruda = aspecto.ReglaCruda
	decoracion = aspecto.Decoracion

	// TablaFmt es una tabla con formato.
	TablaFmt       = aspecto.Tabla
	tablaCruda     = aspecto.TablaCruda
	tablaCompilada = aspecto.TablaCompilada
	infoTabla      = aspecto.InfoTabla

	// Minigrafico es un gráfico diminuto dentro de su celda.
	Minigrafico      = aspecto.Minigrafico
	minigraficoCrudo = aspecto.MinigraficoCrudo

	// Grafico es un gráfico sobre la hoja.
	Grafico       = aspecto.Grafico
	graficoCrudo  = aspecto.GraficoCrudo
	marca         = aspecto.Marca
	vistaGrafico  = aspecto.Vista
	datosGrafico  = aspecto.Datos
	textosGrafico = aspecto.Textos

	// EntradaFiltro es un valor distinto de una columna, para el autofiltro y la segmentación.
	EntradaFiltro = aspecto.EntradaFiltro
	tramoFechas   = aspecto.TramoFechas
	fechasEscala  = aspecto.FechasEscala
)

const (
	papelCabecera = aspecto.PapelCabecera
	papelCuerpo   = aspecto.PapelCuerpo
	papelTotal    = aspecto.PapelTotal

	escalaGrafico    = aspecto.PxPorUnidad
	anchoAreaDefecto = aspecto.AnchoArea
	altoAreaDefecto  = aspecto.AltoArea
	tintaGrafico     = aspecto.Tinta
	apagado          = aspecto.Apagado
	colorEje         = aspecto.ColorEje

	altoMini = aspecto.AltoMini

	// TopePosicion es el x o el y más lejano de una tarjeta.
	TopePosicion = aspecto.TopePosicion
	// TamanoMinGrafico y TamanoMaxGrafico son entre los que se estira un gráfico.
	TamanoMinGrafico = aspecto.TamanoMinGrafico
	TamanoMaxGrafico = aspecto.TamanoMaxGrafico
)

var (
	serialDeHoy    = aspecto.SerialDeHoy
	serialDeFecha  = aspecto.SerialDeFecha
	fechaDeSerial  = aspecto.FechaDeSerial
	estiloTablaDe  = aspecto.EstiloDe
	esFuncionTotal = aspecto.EsFuncionTotal
	compilarTablas = aspecto.CompilarTablas
	infoTablaEn    = aspecto.InfoTablaEn
	jsTrimCalc     = aspecto.Recortar
	numSVG         = aspecto.Num
	nuevoID        = aspecto.NuevoID
	rangoValido    = aspecto.RangoValido

	porPagina        = aspecto.PorPagina
	periodoDe        = aspecto.PeriodoDe
	tramoDe          = aspecto.TramoDe
	paginaDe         = aspecto.PaginaDe
	tramoEntre       = aspecto.TramoEntre
	limitesDe        = aspecto.LimitesDe
	tramoDeCondicion = aspecto.TramoDeCondicion
	tramoDeDinamica  = aspecto.TramoDeDinamica
	rotuloCorto      = aspecto.RotuloCorto
	rotuloTramo      = aspecto.RotuloTramo
	grupoPeriodo     = aspecto.GrupoPeriodo

	// numeroTecleado es `parseEsNumber`: el número que escribió una persona en es-ES. Coma
	// decimal si la hay; si no, punto decimal («1.234» se lee 1,234).
	numeroTecleado = consulta.Numero
)
