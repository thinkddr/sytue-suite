// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package hub es el Hub de Sytue Office («Sytue Office»), la edición local de la suite
// (apps/fyne/PLAN-EDICION-LOCAL.md §6.15): el lanzador de las demás apps de la edición,
// lo de hoy y lo reciente de todas y la búsqueda entre ellas, sin cuenta, sin cifrado y
// sin red.
//
// Comparado con `cmd/hub`: no hay sesión, ni avisos del servidor, ni actividad,
// dispositivos, descargas o «Tus datos» (HU-08). Lo que hace:
//
//   - HU-01: una tesela por cada app de la edición instalada JUNTO al Hub (su
//     `sytue-office-<app>` en la misma carpeta, o su `.app` en macOS); pulsarla la
//     lanza. No hay caída a la web.
//   - HU-03: se queda en la bandeja del sistema al cerrar la ventana, con lo de hoy y
//     las apps, y puede abrirse al iniciar sesión (residente.go). Abrirlo otra vez trae
//     la copia viva (la copia única de la cáscara, `local/instancia.go`).
//   - HU-04: «Hoy», con los eventos de Calendar, los recordatorios y tareas de Notepads
//     y el correo sin leer de Mail (hoy.go).
//   - HU-05: lo reciente de Docus, Calcus, Diapos, Notepads y Drive, y la búsqueda en
//     el contenido de los documentos, el correo, las notas, los contactos, los eventos,
//     las fotos, las bases y los ficheros, leyendo los almacenes de cada app en solo
//     lectura (`nucleo/local/indice`). Un resultado se abre en su app con
//     `sytueoffice-<producto>:/abrir?…`. En Linux la misma búsqueda sale en la de GNOME
//     y en la de Plasma (buscador.go).
//   - HU-06: en Linux, donde el sistema no guarda avisos programados, avisa los
//     recordatorios de Calendar y Notepads cuando su app está cerrada (residente.go).
//   - HU-07: «Traer desde Sytue» importa el ZIP de «Tus datos» de la edición conectada
//     (traer.go, `nucleo/local/traer`).
//   - «Exportar todo»: lo de todas las apps en formatos abiertos, de una vez y con ellas
//     cerradas, con las mismas funciones de cada una (exportar.go, `nucleo/local/exportar`).
//   - HU-02: los Ajustes de la edición, los mismos de todas las apps (`local`).
//
// En el móvil solo la suite de siempre lleva Hub, también sin cuenta (ADR 0116).
package hub

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

func Ejecutar(a fyne.App) error {
	movil := local.Tactil()
	// El Hub vive en la bandeja: abrirlo otra vez trae la ventana de la copia viva (la
	// copia única de la cáscara, en local.Abrir).
	l, err := local.Abrir(a, "one")
	if err != nil {
		return err
	}
	// Solo el catálogo común: las descripciones de las apps. Lo demás es propio.
	t, err := l.Traductor()
	if err != nil {
		return fmt.Errorf("no se pudo cargar el catálogo de idiomas: %w", err)
	}

	nombre := texto(t.Locale(), "nombre")
	if m := a.Metadata(); m.Name != "" {
		nombre = m.Name
	}
	w := a.NewWindow(nombre)
	w.SetPadded(false)
	ventana.Recordar(w, ventana.Principal, fyne.NewSize(1280, 800))
	ventana.Teclas(w)

	var apps []Instalada
	if !movil {
		exe, _ := os.Executable()
		apps = Instaladas(exe, runtime.GOOS)
	}
	lanzar := func(i Instalada, enlace string) error { return Lanzar(i, enlace, runtime.GOOS) }
	dentro := local.AppsDentro()
	if dentro != nil {
		apps, lanzar = deEsteBinario(dentro)
	}
	p := NuevaPortada(t, l.Espacio.Rutas.Datos, apps)
	p.Lanzar = lanzar
	p.AbrirSistema = func(enlace string) error { return api.AbrirEnOffice(a, enlace) }
	p.Aviso = func(titulo, cuerpo string) { local.Info(w, titulo, cuerpo) }
	traedor := NuevoTraedor(l, w, p)
	exportador := NuevoExportador(l, w)

	mostrar := func() {
		w.Show()
		w.RequestFocus()
	}
	w.SetContent(barra(l, w, nombre, p, traedor, exportador))
	l.PonerMenu(w)
	w.SetOnClosed(l.Cerrar)

	enBandeja := !movil && residente(a, w, p, nombre, AccionesBandeja{
		Mostrar: mostrar,
		Abrir:   p.AbrirHoy,
		Lanzar:  func(i Instalada) { p.abrirApp(i, "") },
	})
	// HU-06: en Linux nadie guarda los avisos programados de las apps cerradas.
	if runtime.GOOS == "linux" {
		v := &Vigia{Datos: l.Espacio.Rutas.Datos, Abierta: abierta, Avisar: avisarComo(a, p, mostrar)}
		v.Vigilar()
	}

	// Lo de hoy y lo reciente cambian mientras se usan las otras apps: se relee al volver
	// al Hub y, residente, cada cuarto de hora (la bandeja enseña lo de hoy).
	oculto := false // arrancado por la búsqueda del escritorio, sin ventana ni bandeja
	l.AlVolver(func() {
		oculto = false
		p.Recargar()
	})
	p.Recargar()
	l.AlAbrirElemento(func(clase, id string) {
		oculto = false
		mostrar()
		p.abrirElemento(w.Canvas(), clase, id)
	})
	if !p.Movil {
		// En un teléfono sin las demás apps dentro no hay almacenes que leer.
		l.Widget(t, nil)
	}
	if !movil {
		ocioso := time.AfterFunc(sinPreguntas, func() {
			fyne.Do(func() {
				if oculto {
					a.Quit()
				}
			})
		})
		servirBusqueda(a, p, mostrar, func() { ocioso.Reset(sinPreguntas) })
	}
	if enBandeja {
		go recargarCada(p)
	}
	if escritorio.ArrancadaAlEntrar() {
		// Al iniciar sesión, en la bandeja y sin ventana. Sin bandeja se enseña, salvo que no
		// sea la sesión sino D-Bus quien lo arranca: nadie ha pedido verlo.
		oculto = !enBandeja && runtime.GOOS == "linux" && !escritorio.ArrancaAlIniciarSesion(a.Metadata().ID)
		if enBandeja || oculto {
			a.Run()
			return nil
		}
	}
	w.ShowAndRun()
	return nil
}

// abrirElemento atiende lo que se pulsa en el widget de One y en su icono: un día de la agenda
// o buscar.
func (p *Portada) abrirElemento(c fyne.Canvas, clase, id string) {
	switch {
	case clase == local.ClaseDia:
		p.AbrirDia(id)
	case clase == local.ClaseAccion && id == local.AccionBuscar:
		c.Focus(p.Buscador())
	}
}

// barra es la de las apps de la edición (`local.Montar`) con el nombre de la edición y
// el buscador de todas las apps en medio.
func barra(l *local.App, w fyne.Window, nombre string, p *Portada, tr *Traedor, ex *Exportador) fyne.CanvasObject {
	marca := iconos.Marca(iconos.One, 24, tema.De(l.A.Settings().ThemeVariant())).Objeto()
	rotulo := local.NombreDeBarra(nombre)
	// Los botones de la barra de la edición (local.BotonDeBarra), como en las demás apps.
	traerB := local.BotonDeBarra(texto(l.Idioma(), "traer.boton"), iconos.Descargar, tr.Empezar)
	exportarB := local.BotonDeBarra(texto(l.Idioma(), "exportar.boton"), iconos.Subir, ex.Empezar)
	var nube *ui.Boton
	nube = local.BotonDeBarra(l.T("nube"), iconos.Nube, func() { l.MenuNube(w, nube) })
	ajustes := local.BotonDeBarra(l.T("ajustes"), iconos.Ajustes, func() { l.MostrarAjustes(w) })
	izquierda := container.NewHBox(container.NewCenter(marca), container.NewCenter(rotulo), ui.Espaciador(0))
	derecha := container.NewHBox(traerB, exportarB, nube, ajustes)
	var b *fyne.Container
	if local.Tactil() {
		// En un teléfono el buscador necesita una fila propia.
		b = container.NewVBox(container.NewBorder(nil, nil, container.NewCenter(marca), derecha), p.Buscador())
	} else {
		b = container.NewBorder(nil, nil, izquierda, derecha, p.Buscador())
	}
	derecha.Add(l.BotonDeNovedades(b))
	return container.NewBorder(container.NewVBox(ui.NuevaBarraVentana(local.MargenDeBarra(b)), widget.NewSeparator()), nil, nil, nil, p.Objeto())
}
