// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package erp es Sytue ERP de Sytue Office: la misma pantalla de la suite, con los datos
// de la empresa en este equipo y en claro, sin cuenta y sin servidor.
//
// Comparado con `cmd/erp`: no hay `sesion.Abrir` (ni OIDC ni llavero de sesión) ni
// `cifrado.NewPrivateApplication` (ni Matrix ni dispositivo verificado). `api.ERP` va
// sobre un transporte EN PROCESO (`apps/nucleo/local/erp`, D-10) que atiende `/api/v1`
// con un SQLite de la carpeta de datos; ninguna petición sale del proceso. Lo que aún no
// se sirve contesta 501 `no_disponible_local`, que la pantalla dice con su texto.
//
// Las facturas se emiten SIN VERI*FACTU (D-29), y una franja fija lo dice.
package erp

import (
	"context"
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/apps/erp"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	localerp "git.sytue.eu/sytue/one/apps/nucleo/local/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

func Ejecutar(a fyne.App) error {
	l, err := local.Abrir(a, "erp")
	if err != nil {
		return err
	}
	tema.ElegirCromo(tema.CromoPapel)
	idioma := l.Idioma()
	t, err := erp.Traductor(idioma)
	if err != nil {
		return err
	}

	w := a.NewWindow(a.Metadata().Name)
	w.SetPadded(false)
	ventana.Recordar(w, ventana.Principal, fyne.NewSize(1280, 800))
	ventana.Teclas(w)

	svc, err := abrirERP(l)
	if err != nil {
		slog.Error("erp: no se pudo abrir el almacén", "error", err)
		w.SetContent(l.Montar(w, iconos.ERP, widget.NewLabel(err.Error())))
		l.Fallo(w, err)
		w.ShowAndRun()
		return nil
	}

	// La IA del ERP (informes, fichas) es la que la persona configure en Ajustes; se vuelve
	// a enchufar cada vez que la cambia, y sin ella las rutas contestan 503.
	svc.PonerIA(l.Asistir())
	l.AlCambiarIA(func() { svc.PonerIA(l.Asistir()) })
	// La factura sale por correo con las cuentas de Sytue Mail de este equipo (factura.go).
	svc.PonerCorreo(correoDeMail(l))

	fachada := api.NewERP(localerp.Base, nil, svc.Cliente(), string(idioma))
	p := erp.NuevaPantalla(t, fachada, nil)
	p.ElegirFicheros = elegirFicheros
	p.OcultarSinVerbo = true
	p.Salida = salidaFactura(l)
	// «Comprobar en VIES» el NIF-IVA de un contacto o de la propuesta de Sytue AI (vies.go).
	p.ComprobarVIES = comprobarVIES(l)
	// «Comprobar la web y el correo» de un contacto o de la propuesta de Sytue AI
	// (webcorreo.go).
	p.ComprobarWebCorreo = comprobarWebCorreo(l)
	p.Yo = func() string { return localerp.Persona }
	p.Recuerdos = l.Personal() // vistas guardadas, columnas elegidas…
	p.AbrirApp = func(producto, ruta string) {
		if producto == "erp" {
			return
		}
		_ = api.AbrirEnlace(a, espacio.Esquema(producto)+":"+ruta)
	}
	// Las ventas aparcadas van al diario sellado de esta edición, como los borradores de Notepads.
	if diario, err := almacen.AbrirDiario(context.Background(), l.Espacio.Rutas.Producto("erp")); err == nil {
		p.AparcadasTPV = erp.NuevasAparcadasTPV(diario, func() string { return localerp.Persona })
	} else {
		slog.Warn("erp: sin almacén para las ventas aparcadas", "error", err)
	}
	p.Atajos(w.Canvas(), nil)
	if n := l.Espacio.Perfil.Nombre; n != "" {
		p.PonerNombre(n)
	}

	w.SetContent(l.Montar(w, iconos.ERP, conFranjaVerifactu(string(idioma), p.Objeto())))
	local.GuardarAlCerrar(w, p.AntesDeCerrar)
	p.Arrancar()
	// Una vista del ERP (`?clase=vista&id=tareas`), como el aviso de una tarea asignada.
	l.AlAbrirElemento(func(clase, id string) {
		if clase == "vista" {
			p.IrA(id)
		}
	})
	l.Widget(t, fachada)
	w.ShowAndRun()
	return nil
}

// abrirERP abre el almacén de la carpeta de datos y el servidor en proceso. El almacén
// se cierra al cerrar la ventana.
func abrirERP(l *local.App) (*localerp.Servidor, error) {
	cat, obl, err := localerp.Cargar()
	if err != nil {
		return nil, err
	}
	alm, err := localerp.Abrir(l.Espacio.Rutas.Producto("erp"), cat)
	if err != nil {
		return nil, err
	}
	l.AlCerrar(func() {
		if err := alm.Cerrar(); err != nil {
			slog.Warn("erp: cerrar el almacén", "error", err)
		}
	})
	// La copia de seguridad copia la base abierta en caliente (§5.13).
	l.AlCerrar(l.Copia.BaseAbierta(alm.Ruta(), alm.CopiarEnCaliente))
	s := localerp.NuevoServidor(cat, obl, alm)
	s.Nombre = l.Espacio.Perfil.Nombre
	return s, nil
}

// conFranjaVerifactu reserva al aviso las líneas que ocupa al ancho actual.
// Una altura fija solaparía el menú del ERP al girar el teléfono.
func conFranjaVerifactu(idioma string, contenido fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	texto := ui.NuevoParrafo(localerp.AvisoVerifactu(idioma), tema.TextoSM, ui.Normal, "warning-text", v)
	icono := container.NewPadded(widget.NewIcon(theme.WarningIcon()))
	franja := container.NewPadded(container.NewBorder(nil, nil, icono, nil, texto))
	return ui.PilaBloques(
		ui.Bloque{Obj: franja, Alto: func(ancho float32) float32 {
			pad := theme.Padding()
			disponible := max(ancho-icono.MinSize().Width-3*pad, 1)
			return max(icono.MinSize().Height, ui.AltoParrafo(texto, disponible)) + 2*pad
		}},
		ui.Bloque{Obj: widget.NewSeparator()},
		ui.Bloque{Obj: contenido, Llenar: true, Alto: func(float32) float32 { return 0 }},
	)
}

// elegirFicheros abre el selector del sistema —bloquea, así que va aparte— y le pasa a
// `listo` lo elegido en el hilo de la interfaz. Cancelar no hace nada.
func elegirFicheros(listo func([]string)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			if !errors.Is(err, ficheros.ErrNoDisponible) {
				slog.Warn("erp: el selector de ficheros ha fallado", "error", err)
			}
			return
		}
		if len(rutas) > 0 {
			fyne.Do(func() { listo(rutas) })
		}
	}()
}
