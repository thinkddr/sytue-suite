// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// Montar pone la barra de Sytue Office encima de contenido: la marca de la app y, a la
// derecha, Nube y Ajustes. No hay buscador global, campana ni cuenta: no hay cuenta ni
// servicio que los atienda (D-28).
func (l *App) Montar(w fyne.Window, p iconos.Producto, contenido fyne.CanvasObject) fyne.CanvasObject {
	marca := iconos.Marca(p, 24, tema.De(l.A.Settings().ThemeVariant())).Objeto()
	nombre := NombreDeBarra(rotuloDe(p))
	var nube *ui.Boton
	nube = BotonDeBarra(l.T("nube"), iconos.Nube, func() { l.MenuNube(w, nube) })
	barra := container.NewHBox(container.NewCenter(marca), container.NewCenter(nombre))
	if otras := l.botonDeApps(); otras != nil {
		barra.Add(otras)
	}
	barra.Add(layout.NewSpacer())
	barra.Add(l.botonDeNovedades(barra))
	barra.Add(nube)
	barra.Add(BotonDeBarra(l.T("ajustes"), iconos.Ajustes, func() { l.MostrarAjustes(w) }))
	w.SetOnClosed(l.Cerrar)
	l.PonerMenu(w)
	return container.NewBorder(container.NewVBox(ui.NuevaBarraVentana(MargenDeBarra(barra)), widget.NewSeparator()), nil, nil, nil, contenido)
}

// NombreDeBarra vuelve a tomar el color de texto cuando el sistema
// comunica el tema después de crear la ventana, como en Android.
func NombreDeBarra(nombre string) *ui.Parrafo {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := ui.Medir(nombre, tema.TextoBase, ui.SemiNegrita).Width
	return ui.NuevoParrafo(nombre, tema.TextoBase, ui.SemiNegrita, "text", v).A(ancho).Recortado(1)
}

// MargenDeBarra alinea la marca y la última acción con el interior de
// los paneles. En el teléfono se reserva todo el ancho para los controles.
func MargenDeBarra(barra fyne.CanvasObject) *fyne.Container {
	if Tactil() {
		return container.NewPadded(barra)
	}
	return (&ui.EnCaja{Margen: ui.MargenXY(tema.Espacio(5), tema.Espacio(2))}).Contenedor(barra)
}

// rotuloDe es el nombre de la app en su barra: el de la edición lleva «Office»; una app de
// siempre que trabaja sin cuenta se llama como siempre.
func rotuloDe(p iconos.Producto) string {
	if espacio.Incrustada() {
		return p.Nombre()
	}
	return p.Nombre() + " · Office"
}

// Conectar ofrece pasar esta app, y las demás de la suite, a trabajar con la cuenta de
// Sytue (ADR 0116). Solo en las apps de siempre: Sytue Office no tiene con qué (R-SIN-SYTUE).
func (l *App) Conectar(w fyne.Window) {
	ui.CambiarDeModo(l.A, w.Canvas(), l.Idioma(), ajustes.ModoCuenta)
}

// PonerMenu pone la barra de menús de macOS, con los Ajustes de la edición. Va después de
// Traductor: sus acciones rápidas salen del catálogo de la app.
func (l *App) PonerMenu(w fyne.Window) {
	t, err := l.Traductor(l.catalogos...)
	if err != nil {
		return // sin él se queda el de siempre, en inglés
	}
	ui.PonerMenuDelSistema(ui.MenuDeLaApp{
		T: t, Acciones: ventana.AccionesRapidas(l.Producto, true, t), Ajustes: func() { l.MostrarAjustes(w) },
	})
}

// GuardarAlCerrar no deja que la ventana se cierre con algo sin guardar: `antes` lo guarda y dice si
// ya se puede (AntesDeCerrar de Docus, Calcus y Diapos); cuando termina, repite el gesto.
func GuardarAlCerrar(w fyne.Window, antes func(seguir func()) bool) {
	var cerrar func()
	cerrar = func() {
		if antes(cerrar) {
			w.SetCloseIntercept(nil)
			w.Close()
		}
	}
	w.SetCloseIntercept(cerrar)
	ventana.AntesDeSalir(func(salir func()) {
		var intentar func()
		intentar = func() {
			if antes(intentar) {
				salir()
			}
		}
		intentar()
	})
}

// BotonDeBarra es un botón de la barra de la edición (Nube, Ajustes; en el Hub también
// Traer y Exportar): el fantasma atenuado de `ui` con su glifo, `text-muted` en reposo y
// `text` sobre `bg-subtle` con el puntero, en talla `sm` (TestLaBarraDeLaEdicionUsaLosBotonesDeUI).
func BotonDeBarra(rotulo string, glifo iconos.Icono, alPulsar func()) *ui.Boton {
	b := ui.NuevoBoton(rotulo, alPulsar).Con(ui.Fantasma, ui.TallaSM).ConIcono(glifo, 0)
	b.Atenuado = true
	if Tactil() {
		// El lector de pantalla conserva el nombre aunque en la barra
		// estrecha solo quepa el icono con su área táctil completa.
		b.SoloIcono, b.Rotulo, b.Texto = true, rotulo, ""
	}
	return b
}

// MenuNube despliega, colgado del botón Nube de la barra (disparador), lo que se puede
// hacer con la nube desde esta app: el `Menu` de `ui` (el Dropdown de la web, en su
// capa, alineado con el borde derecho del botón) con sus `ElementoMenu`, y no un diálogo
// con botones de Fyne. «Guardar en la nube…» solo sale si la app sabe exportar lo que
// tiene abierto (AlExportar). Devuelve el menú abierto.
func (l *App) MenuNube(w fyne.Window, disparador fyne.CanvasObject) *ui.Menu {
	elementos := []fyne.CanvasObject{
		ui.NuevoElementoMenu(l.T("nube.abrir"), iconos.Descargar, func() { l.ExplorarNube(w, false, "", nil) }),
	}
	l.mu.Lock()
	exportar := l.exportar
	l.mu.Unlock()
	if exportar != nil {
		elementos = append(elementos, ui.NuevoElementoMenu(l.T("nube.guardar"), iconos.Subir, func() {
			go func() {
				nombre, datos, err := exportar()
				fyne.Do(func() {
					if err != nil {
						l.Fallo(w, err)
						return
					}
					l.ExplorarNube(w, true, nombre, datos)
				})
			}()
		}))
	}
	elementos = append(elementos, ui.NuevoSeparadorMenu())
	if espacio.Incrustada() {
		elementos = append(elementos, ui.NuevoElementoMenu(ui.TextoModo(l.Idioma(), "conectar")+"…", iconos.Usuario, func() { l.Conectar(w) }))
	}
	elementos = append(elementos,
		ui.NuevoElementoMenu(l.T("ajustes")+"…", iconos.Ajustes, func() { l.MostrarAjustes(w) }))
	m := ui.NuevoMenu(elementos...)
	m.Rotulo = l.T("nube")
	m.Mostrar(disparador)
	return m
}
