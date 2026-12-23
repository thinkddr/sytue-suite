// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"math"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las plantillas en el formulario (`Plantillas.tsx`): elegir una arriba, que lo rellena, y
// guardar lo escrito como plantilla al final. Se guardan en este dispositivo
// (guardados.go).

// plantillasForm es su parte del formulario; nil si no hay dónde guardarlas.
type plantillasForm struct {
	lista []Plantilla
	// puesta es la elegida en el selector; vacía, ninguna.
	puesta string
	// nombre es el campo de «Guardar como plantilla» abierto; nil, está el botón.
	nombre *ui.Entrada
	// llena es el error de no caber ninguna más, junto al campo.
	llena bool
}

func (f *formulario) construirPlantillas() {
	if f.a.Plantillas != nil && !f.e.SoloLectura {
		f.pl = &plantillasForm{lista: f.a.Plantillas()}
	}
}

// guardarLista deja la lista nueva en el formulario y en el almacén.
func (f *formulario) guardarLista(l []Plantilla) {
	f.pl.lista = l
	if f.a.GuardarPlantillas != nil {
		f.a.GuardarPlantillas(l)
	}
}

// bloqueElegirPlantilla es el selector con su papelera: solo al crear y si hay alguna.
func (f *formulario) bloqueElegirPlantilla() fyne.CanvasObject {
	if f.pl == nil || !f.nuevo || len(f.pl.lista) == 0 {
		return nil
	}
	p := f.p
	opciones := []string{p.t("templates.none", nil)}
	elegida := 0
	for i, x := range f.pl.lista {
		opciones = append(opciones, x.Nombre)
		if x.Nombre == f.pl.puesta {
			elegida = i + 1
		}
	}
	s := ui.NuevoSelector(opciones, func(i int) {
		f.pl.puesta = ""
		if i > 0 {
			f.pl.puesta = f.pl.lista[i-1].Nombre
			f.aplicarPlantilla(f.pl.lista[i-1])
		}
		f.rehacer()
	})
	s.Elegida = elegida
	s.Rotulo = p.t("templates.label", nil)
	control := fyne.CanvasObject(s)
	if elegida > 0 {
		nombre := f.pl.puesta
		quitar := ui.NuevoBotonIcono(iconos.Papelera, p.t("templates.remove", i18n.Vars{"name": nombre}), func() {
			f.pl.puesta = ""
			f.guardarLista(sinNombre(f.pl.lista, nombre))
			if f.a.Notificar != nil {
				f.a.Notificar(p.t("templates.removed", i18n.Vars{"name": nombre}))
			}
			f.rehacer()
		})
		control = container.New(filaElastica{Hueco: espacio2}, s, quitar)
	}
	return ui.GrupoCampo(p.t("templates.label", nil), false, control, "", "")
}

// aplicarPlantilla rellena el formulario. Como el asistente, lo que la plantilla no dice no
// se toca, y no guarda nada: la fecha la pone quien la usa.
func (f *formulario) aplicarPlantilla(x Plantilla) {
	f.leerFechas()
	if x.Titulo != "" {
		f.titulo.PonerTexto(x.Titulo)
		f.errTitulo, f.titulo.Invalida = "", false
	}
	f.e.TodoElDia = x.TodoElDia
	f.todoElDia.Encendido = x.TodoElDia
	f.todoElDia.Refresh()
	if x.TodoElDia {
		// En día completo el campo «Fin» dice el último día.
		f.e.Fin = f.e.Inicio.AddDate(0, 0, max(1, int(math.Round(float64(x.Duracion)/1440)))-1)
	} else {
		f.e.Fin = f.e.Inicio.Add(time.Duration(x.Duracion) * time.Minute)
	}
	f.errFin, f.fin.Invalida = "", false
	f.escribirFechas()
	if x.Lugar != "" {
		f.lugar.PonerTexto(x.Lugar)
	}
	if x.Descripcion != "" {
		f.descripcion.PonerTexto(x.Descripcion)
	}
	for _, correo := range x.Invitados {
		if !contieneCorreo(f.e.Invitados, correo) {
			f.e.Invitados = append(f.e.Invitados, correo)
		}
	}
	if len(x.Recordatorios) > 0 {
		l := slices.Clone(x.Recordatorios)
		f.e.Recordatorios = &l
		f.construirRecordatorios()
	}
	f.aviso = f.textoChoques()
	f.pedirRecursos()
}

// plantillaDe es lo que hay escrito ahora mismo, sin fecha ni repetición.
func (f *formulario) plantillaDe(nombre string) Plantilla {
	f.leerFechas()
	minutos := f.e.Fin.Sub(f.e.Inicio).Minutes()
	x := Plantilla{
		Nombre: nombre, Titulo: strings.TrimSpace(f.titulo.Texto()), TodoElDia: f.e.TodoElDia,
		Duracion: max(0, int(math.Round(minutos))), Lugar: f.e.Lugar, Descripcion: f.e.Descripcion,
		Invitados: append([]string{}, f.e.Invitados...), Recordatorios: append([]int{}, f.recordatorios()...),
	}
	if x.TodoElDia {
		x.Duracion = (max(0, diasEntre(f.e.Inicio.In(f.p.zona()), f.e.Fin.In(f.p.zona()))) + 1) * 1440
	}
	correos, _ := CorreosDe(f.correo.Texto())
	for _, c := range correos {
		if !contieneCorreo(x.Invitados, c) {
			x.Invitados = append(x.Invitados, c)
		}
	}
	return x
}

// bloqueGuardarPlantilla es el botón, o el campo del nombre con «Guardar» y «Cancelar».
func (f *formulario) bloqueGuardarPlantilla() fyne.CanvasObject {
	if f.pl == nil {
		return nil
	}
	p := f.p
	if f.pl.nombre == nil {
		return encajar(ui.NuevoBoton(p.t("templates.save", nil), f.abrirNombrePlantilla).
			Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Copias, iconos.TallaSM))
	}
	guardar := ui.NuevoBoton(p.t("common.save", nil), f.guardarPlantilla).Con(ui.Secundario, ui.TallaSM)
	guardar.Inerte = strings.TrimSpace(f.pl.nombre.Texto()) == ""
	f.pl.nombre.AlCambiar(func(s string) {
		guardar.Inerte = strings.TrimSpace(s) == ""
		guardar.Refresh()
	})
	cancelar := ui.NuevoBoton(p.t("common.cancel", nil), func() { f.pl.nombre, f.pl.llena = nil, false; f.rehacer() }).Con(ui.Fantasma, ui.TallaSM)
	fallo := ""
	if f.pl.llena {
		fallo = p.t("sets.full", nil)
	}
	botones := container.New(filaElastica{Hueco: espacio2, Elastico: -1}, guardar, cancelar)
	control := container.New(filaElastica{Hueco: espacio2}, f.pl.nombre, botones)
	if f.ventana() < ui.Estrecho {
		control = container.New(ui.Columna{Hueco: espacio2}, f.pl.nombre, encajar(botones))
	}
	return ui.GrupoCampo(p.t("templates.name", nil), false, control, "", fallo)
}

func (f *formulario) abrirNombrePlantilla() {
	f.pl.nombre = ui.NuevaEntrada("")
	f.pl.nombre.PonerTexto(recortar(strings.TrimSpace(f.titulo.Texto()), MaxNombre))
	f.pl.nombre.AlTeclear = intro(f.guardarPlantilla)
	f.rehacer()
	// Se abre para escribir en él, y el botón que lo abrió ya no está.
	if c := fyne.CurrentApp().Driver().CanvasForObject(f.pl.nombre); c != nil {
		c.Focus(f.pl.nombre)
	}
}

func (f *formulario) guardarPlantilla() {
	nombre := strings.TrimSpace(recortar(f.pl.nombre.Texto(), MaxNombre))
	if nombre == "" {
		return
	}
	l, cabe := conNombre(f.pl.lista, f.plantillaDe(nombre), MaxPlantillas)
	f.pl.llena = !cabe
	if cabe {
		f.guardarLista(l)
		f.pl.nombre = nil
		if f.a.Notificar != nil {
			f.a.Notificar(f.p.t("templates.saved", i18n.Vars{"name": nombre}))
		}
	}
	f.rehacer()
}
