// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command hub abre Sytue Hub, la puerta de entrada de la suite, en una ventana de
// verdad.
//
// Lo que monta es la sección de `secciones/hub`; lo que es de la app suelta (sesión,
// ventana, barra de la suite y bucle) lo pone `conjunto.SoloCon`, igual para todos los
// `cmd`. Aquí queda lo que solo puede hacer el `main`: traer la copia que ya estaba
// abierta y salir (`sesion.Traer`), y elegir entre el Hub de siempre y Sytue One.
//
// # Sytue One en las tiendas de Apple
//
// Con la etiqueta `conjunto` (solo en las tiendas de Apple, `conjunto.go`) este binario
// es Sytue One: el Hub como sección principal, Inicio, y los productos de `secciones` al
// lado (`conjunto.Ejecutar`). Sin ella (Android, el .dmg, Linux y Windows) no hay
// ninguna y es el Hub de siempre.
//
// Para VERLO hace falta una máquina con pantalla; el piloto no la tiene. Lo que sí
// corre en cualquier sitio, sin CGO y sin servidor gráfico, es
// `go test ./apps/hub/...`, que pinta las mismas pantallas con el pintor de software y
// comprueba los píxeles.
//
// # La barra de la suite, y lo que pone el menú de la ventana
//
// Arriba a la derecha van las tres piezas transversales —buscador, avisos y cuenta—,
// que es la barra de `ui.BarraSuite` (§13.6, corregido por el dueño el 2026-09-22).
// Lo que NO lleva es el selector de aplicaciones: ir de un producto a otro es cosa del
// sistema, no de una ventana. Aquí lo que la web pone en ese selector lo pone el MENÚ
// de la ventana, que es lo que un usuario de escritorio espera.
// paridad-web: apps/frontend/apps/portal/src/pages/auth/matrix/callback.astro
package main

import (
	"os"
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/conjunto"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/secciones/hub"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/sincuenta"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

func main() {
	escritorio.EsperarRelevo() // si se acaba de cerrar para volver a abrirse, no es otra copia
	a := local.NuevaApp("")
	// El Hub vive en la bandeja: abrirlo otra vez trae la ventana de la copia viva, en
	// vez de poner una segunda (`sesion.Traer`). Los enlaces los reenvía `sesion.Abrir`. Sin
	// cuenta no hay sesión que traer: ese Hub tiene su propia copia única (ADR 0116).
	if !sincuenta.Toca() && !slices.ContainsFunc(os.Args[1:], sesion.EsEnlaceDeLaSuite) && sesion.Traer(a) {
		return
	}
	// Sin secciones (sin la etiqueta `conjunto`, o con su lista aún vacía) es el Hub
	// suelto de siempre, con todos los productos en Inicio.
	if len(secciones) == 0 {
		conjunto.SoloCon(a, hub.Seccion)
		return
	}
	// Sytue One: Inicio enseña solo lo que lleva dentro.
	conjunto.Ejecutar(conjunto.Config{App: a, Principal: hub.Nueva(productosDe(secciones)), Secciones: secciones})
}

// productosDe son las claves de producto de las secciones, en su orden.
func productosDe(secciones []conjunto.Seccion) []string {
	out := make([]string, 0, len(secciones))
	for _, s := range secciones {
		out = append(out, s.Producto)
	}
	return out
}
