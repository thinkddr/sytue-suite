// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import "fyne.io/fyne/v2"

// Dispositivo es una pantalla en una postura: lo que mide en unidades de Fyne (puntos de
// iOS, dp de Android) y lo que el sistema se queda en cada borde.
type Dispositivo struct {
	Nombre                            string
	Tam                               fyne.Size
	Izquierda, Arriba, Derecha, Abajo float32
}

// Util es lo que le queda a la app.
func (d Dispositivo) Util() fyne.Size {
	return d.Tam.SubtractWidthHeight(d.Izquierda+d.Derecha, d.Arriba+d.Abajo)
}

// Dispositivos son las pantallas que la suite recorre entera (docs/design.md §3.3). Cada
// una está por algo que las demás no tienen; la que mide lo mismo que otra no se repite.
//
// Las de Apple son las de sus fichas pasadas a puntos. Las franjas del iPhone Duo salen de
// una medición de terceros y no de Apple: si en uno de verdad fueran otras, se cambian aquí.
// Las de Android son los píxeles de la ficha entre la densidad que suele traer cada una, que
// el fabricante no publica y quien la usa puede cambiar.
var Dispositivos = []Dispositivo{
	// iPhone 16 Pro, 17, 17 Pro y 18 Pro. Tumbado, la cámara y su reflejo se llevan 124: la
	// pantalla pasa del corte de 768 y lo útil no.
	{Nombre: "iphone-pro", Tam: fyne.NewSize(402, 874), Arriba: 62, Abajo: 34},
	{Nombre: "iphone-pro-tumbado", Tam: fyne.NewSize(874, 402), Izquierda: 62, Derecha: 62, Abajo: 20},
	{Nombre: "iphone-pro-max", Tam: fyne.NewSize(440, 956), Arriba: 62, Abajo: 34},
	{Nombre: "iphone-pro-max-tumbado", Tam: fyne.NewSize(956, 440), Izquierda: 62, Derecha: 62, Abajo: 20},
	{Nombre: "iphone-air", Tam: fyne.NewSize(420, 912), Arriba: 68, Abajo: 34},
	{Nombre: "iphone-air-tumbado", Tam: fyne.NewSize(912, 420), Izquierda: 68, Derecha: 68, Abajo: 20},
	// El iPhone Duo reserva la franja de la cámara en un lado solo, también de pie.
	{Nombre: "iphone-duo-plegado", Tam: fyne.NewSize(466, 678), Derecha: 84, Abajo: 34},
	{Nombre: "iphone-duo-plegado-tumbado", Tam: fyne.NewSize(678, 466), Izquierda: 84, Abajo: 34},
	{Nombre: "iphone-duo-abierto", Tam: fyne.NewSize(951, 669), Derecha: 84, Abajo: 34},
	{Nombre: "iphone-duo-abierto-de-pie", Tam: fyne.NewSize(669, 951), Arriba: 82, Abajo: 34},
	{Nombre: "ipad-pro-11", Tam: fyne.NewSize(834, 1210), Arriba: 24, Abajo: 20},
	{Nombre: "ipad-pro-11-tumbado", Tam: fyne.NewSize(1210, 834), Arriba: 24, Abajo: 20},
	{Nombre: "ipad-air-11", Tam: fyne.NewSize(820, 1180), Arriba: 24, Abajo: 20},
	{Nombre: "ipad-13-tumbado", Tam: fyne.NewSize(1376, 1032), Arriba: 24, Abajo: 20},
	// Dos apps a la vez en un iPad de 11: media pantalla y la ventana más estrecha.
	{Nombre: "ipad-media-pantalla", Tam: fyne.NewSize(597, 834), Arriba: 24, Abajo: 20},
	{Nombre: "ipad-ventana-estrecha", Tam: fyne.NewSize(375, 834), Arriba: 24, Abajo: 20},
	{Nombre: "galaxy-s26", Tam: fyne.NewSize(360, 780), Arriba: 32, Abajo: 24},
	{Nombre: "galaxy-s26-ultra", Tam: fyne.NewSize(411, 891), Arriba: 32, Abajo: 24},
	{Nombre: "galaxy-s26-tumbado", Tam: fyne.NewSize(780, 360), Izquierda: 32, Abajo: 24},
	// Los plegables grandes son casi cuadrados al abrirlos.
	{Nombre: "galaxy-fold8-ultra-abierto", Tam: fyne.NewSize(859, 954), Arriba: 32, Abajo: 24},
	{Nombre: "galaxy-trifold-abierto", Tam: fyne.NewSize(1234, 905), Arriba: 32, Abajo: 24},
	{Nombre: "galaxy-tab-s11-ultra", Tam: fyne.NewSize(1480, 924), Arriba: 24, Abajo: 24},
	{Nombre: "pixel-11-pro-xl", Tam: fyne.NewSize(448, 997), Arriba: 48, Abajo: 24},
	{Nombre: "pixel-11-pro-fold-abierto", Tam: fyne.NewSize(852, 883), Arriba: 32, Abajo: 24},
	{Nombre: "huawei-mate-x7-abierto", Tam: fyne.NewSize(803, 878), Arriba: 32, Abajo: 24},
	{Nombre: "huawei-mate-x7-plegado", Tam: fyne.NewSize(360, 813), Arriba: 32, Abajo: 24},
}

// PonerDispositivo da a la ventana de pruebas el tamaño y los bordes de `d`, como los da el
// driver de un teléfono. Con un Dispositivo sin bordes se quitan.
func PonerDispositivo(w fyne.Window, d Dispositivo) {
	if c, ok := w.Canvas().(interface {
		SetInteractiveInsets(left, top, right, bottom float32)
	}); ok {
		c.SetInteractiveInsets(d.Izquierda, d.Arriba, d.Derecha, d.Abajo)
	}
	w.Resize(d.Tam)
}
