// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import "image/color"

// ColorearBarraTitulo pinta la barra de título que dibuja el SISTEMA —la de los
// semáforos en macOS, la del aspa en Windows— del color `c`, que es el del cromo de la
// app, y le dice si ese cromo es oscuro para que el texto y los botones contrasten.
//
// `ventana` es el identificador nativo que da `driver.NativeWindow.RunNative` de Fyne:
// la `NSWindow` en macOS, el `HWND` en Windows y la `Window` de X11 en Linux. Cero no
// hace nada. Se llama desde el hilo de la interfaz y es barata de repetir, pero quien
// la llama ya recuerda lo último que puso (`apps/fyne/ui/barratitulo.go`).
//
// Lo que llega en cada sistema:
//
//   - macOS: el color EXACTO. La barra se vuelve transparente, deja ver el fondo de la
//     ventana, que es `c`, y pierde el filete que la separa del contenido.
//   - Windows 11: el color exacto (`DWMWA_CAPTION_COLOR`) y el del texto. En Windows
//     10 solo existe el modo oscuro del marco (`DWMWA_USE_IMMERSIVE_DARK_MODE`): gris
//     del sistema, claro u oscuro según `oscuro`.
//   - Linux con X11: solo la variante, con `_GTK_THEME_VARIANT`, que respetan Mutter
//     (GNOME) y los gestores que pintan con el tema de GTK. KWin no la lee —el suyo es
//     `_KDE_NET_WM_COLOR_SCHEME`, que pide un fichero de esquema— y en Wayland el marco
//     lo pinta la propia GLFW, que no admite color: ahí no hace nada.
func ColorearBarraTitulo(ventana uintptr, c color.NRGBA, oscuro bool) {
	if ventana != 0 {
		colorearBarraTitulo(ventana, c, oscuro)
	}
}

// IdentificarVentana dice al escritorio de qué app (`id`, el identificador de paquete)
// es la ventana nativa `ventana`, para que la una a su .desktop: el lanzador, la barra de
// tareas y el número de avisos van por ahí. Solo hace algo en X11 (también bajo
// XWayland): en Wayland Fyne ya pone el `app_id`, y macOS y Windows lo saben por el
// paquete.
func IdentificarVentana(ventana uintptr, id string) {
	if ventana != 0 && id != "" {
		identificarVentana(ventana, id)
	}
}

// AlternarMaximizarVentana maximiza la ventana nativa `ventana` o la devuelve a su tamaño
// anterior si ya está maximizada. Es lo que dispara pulsar dos veces sobre la zona libre
// de la barra superior de la ventana en el escritorio. Cero no hace nada; tampoco actúa
// en ventanas de tamaño fijo o a pantalla completa, ni en el móvil.
//
// Lo que llega en cada sistema:
//
//   - macOS: `[NSWindow zoom:nil]` en el hilo principal, solo si la ventana es
//     redimensionable y no está a pantalla completa.
//   - Windows: `IsZoomed` y `ShowWindow(SW_MAXIMIZE / SW_RESTORE)` si la ventana lleva
//     `WS_MAXIMIZEBOX`.
//   - Linux con X11: consulta `_NET_WM_STATE` y envía al gestor un `ClientMessage`
//     `_NET_WM_STATE_ADD` o `_NET_WM_STATE_REMOVE` sobre `_NET_WM_STATE_MAXIMIZED_VERT` y
//     `_NET_WM_STATE_MAXIMIZED_HORZ` (sin actuar en `_NET_WM_STATE_FULLSCREEN` ni en
//     ventanas con tamaño mínimo igual al máximo).
func AlternarMaximizarVentana(ventana uintptr) {
	if ventana != 0 {
		alternarMaximizarVentana(ventana)
	}
}

// ZoomAlDobleClic hace que pulsar dos veces en la franja del sistema de la ventana nativa
// `ventana` (la de los semáforos) haga siempre lo de Ventana → Zoom: maximizarla, o
// devolverla a su tamaño (dueño, 2026-12-27). macOS haría lo que diga Ajustes del Sistema →
// Escritorio y Dock, y con «Rellenar» el segundo doble clic no la devuelve.
//
// Solo hace algo en macOS. Se llama una vez por ventana, desde el hilo de la interfaz.
func ZoomAlDobleClic(ventana uintptr) {
	if ventana != 0 {
		zoomAlDobleClic(ventana)
	}
}
