// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package subida ofrece copiar a la cuenta lo que una app guardó en este equipo mientras
// trabajaba sin ella (ADR 0116). Qué hay y cómo se copia lo sabe `nucleo/local/subir`; esto es
// lo que ve la persona:
//
//   - al abrir la app con su cuenta, si hay algo que no está en ella, se le pregunta;
//   - «Ahora no» no se vuelve a preguntar hasta que haya algo nuevo, y mientras quede algo
//     hay una entrada en el menú de la cuenta;
//   - mientras se copia se ve por dónde va, se puede cancelar y se puede seguir usando la app;
//   - al acabar se dice qué se ha copiado y qué no.
//
// Nada se copia sin que lo pida, y lo del equipo se queda como está.
package subida

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strconv"
	"sync/atomic"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/subir"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Oferta es lo que una app ofrece copiar a la cuenta que tiene montada.
type Oferta struct {
	App     fyne.App
	Ventana fyne.Window
	Idioma  i18n.Locale
	// Producto es la clave de la app («contacts»); en el menú de la cuenta, la de su marca.
	Producto string
	// Memoria es donde se apunta lo copiado; vacía, Producto. Drive y CertiPDF la comparten.
	Memoria string
	// Vida es la de la cuenta montada: al salir de ella se retira todo.
	Vida context.Context //nolint:containedctx // la oferta vive lo que la cuenta
	// Alcance es la cuenta a la que se copia.
	Alcance storage.Scope
	// AlFrente dice si la app es la que se ve, en una ventana con varias; nil, siempre.
	AlFrente func() bool
	// Abrir da lo que hay guardado aquí; nil si nunca se usó sin cuenta.
	Abrir func(ctx context.Context, e *espacio.Espacio) (*subir.Lote, error)
	// AlCopiar vuelve a leer lo que se ve, en el hilo de la interfaz, cuando se ha copiado algo.
	AlCopiar func()
}

// oferta es una en marcha. Salvo lo que se dice, solo la toca el hilo de la interfaz.
type oferta struct {
	Oferta

	quitarDelMenu func()
	d             *ui.Dialogo
	// abriendo: se está mirando qué hay para enseñarlo; copiando: se está copiando.
	abriendo, copiando bool
	avance             avance
}

// espacioSinCuenta es el del equipo; las pruebas lo cambian.
var espacioSinCuenta = local.EspacioSinCuenta

// Ofrecer mira, sin entretener a nadie, si hay algo que copiar, y si lo hay pregunta.
func Ofrecer(o Oferta) {
	of := &oferta{Oferta: o}
	go func() {
		t, err := of.abrir()
		if err != nil {
			slog.Warn("subida: no se ha podido leer lo guardado sin cuenta", "app", o.Producto, "error", err)
			return
		}
		if t == nil {
			return
		}
		aplazado := t.Aplazado()
		fyne.Do(func() {
			if o.Vida.Err() != nil {
				cerrar(t)
				return
			}
			of.ponerEnMenu()
			if aplazado || !of.sitio() {
				cerrar(t)
				return
			}
			of.preguntar(t)
		})
	}()
}

// abrir es lo que falta por copiar; nil si no hay nada. Se llama fuera del hilo de la interfaz.
func (o *oferta) abrir() (*subir.Trabajo, error) {
	e, err := espacioSinCuenta(o.App)
	if err != nil || e == nil {
		return nil, err
	}
	carpeta, err := ajustes.Carpeta()
	if err != nil {
		return nil, err
	}
	nombre := o.Memoria
	if nombre == "" {
		nombre = o.Producto
	}
	m, err := subir.AbrirMemoria(filepath.Join(carpeta, "subido"), o.Alcance, nombre)
	if err != nil {
		return nil, err
	}
	l, err := o.Abrir(o.Vida, e)
	if err != nil {
		return nil, err
	}
	t := subir.Nuevo(m, l)
	if t.Pendientes() == 0 {
		t.Cerrar()
		return nil, nil //nolint:nilnil // no hay nada que copiar
	}
	return t, nil
}

func (o *oferta) tx(clave string) string { return Texto(o.Idioma, clave) }

// ponerEnMenu deja la entrada en el menú de la cuenta hasta que no quede nada o se salga.
func (o *oferta) ponerEnMenu() {
	if o.quitarDelMenu != nil {
		return
	}
	quitar := ui.PonerEnMenuDeCuenta(o.Producto, o.tx("menu"), iconos.Subir, o.desdeElMenu)
	o.quitarDelMenu = quitar
	context.AfterFunc(o.Vida, quitar)
}

func (o *oferta) quitar() {
	if o.quitarDelMenu != nil {
		o.quitarDelMenu()
		o.quitarDelMenu = nil
	}
}

// sitio dice si se puede preguntar ahora sin ponerse encima de otra cosa.
func (o *oferta) sitio() bool {
	return (o.AlFrente == nil || o.AlFrente()) && o.Ventana.Canvas().Overlays().Top() == nil
}

// desdeElMenu lo vuelve a enseñar: por dónde va, si se está copiando, o qué hay.
func (o *oferta) desdeElMenu() {
	switch {
	case o.d != nil && o.d.Abierto(), o.abriendo:
	case o.copiando:
		o.enseñarAvance()
	default:
		o.abriendo = true
		go func() {
			t, err := o.abrir()
			fyne.Do(func() {
				o.abriendo = false
				switch {
				case o.Vida.Err() != nil:
					if t != nil {
						cerrar(t)
					}
				case err != nil:
					slog.Warn("subida: no se ha podido leer lo guardado sin cuenta", "app", o.Producto, "error", err)
					o.enseñar(o.tx("titulo"), []string{o.tx("fallo")}, nil)
				case t == nil: // lo ha copiado otra app, o ya no está
					o.quitar()
					o.enseñar(o.tx("titulo"), []string{o.con("faltan", 0)}, nil)
				default:
					o.preguntar(t)
				}
			})
		}()
	}
}

// preguntar es «¿Quieres copiarlo?». Cerrarlo de cualquier otra forma es «Ahora no».
func (o *oferta) preguntar(t *subir.Trabajo) {
	contestado := false
	contestar := func() {
		contestado = true
		o.cerrarDialogo()
	}
	context.AfterFunc(o.Vida, func() { // ha salido de la cuenta sin contestar
		fyne.Do(func() {
			if !contestado {
				contestar()
				cerrar(t)
			}
		})
	})
	luego := func() {
		contestar()
		if err := t.Aplazar(); err != nil {
			slog.Warn("subida: no se ha podido apuntar que ahora no", "app", o.Producto, "error", err)
		}
		cerrar(t)
	}
	o.d = ui.Confirmacion(o.tx("titulo"), o.tx("ahora_no"), o.tx("copiar"), false,
		parrafos(o.tx("texto"), o.con("cuantos", t.Pendientes())), luego, func() {
			contestar()
			o.copiar(t)
		})
	o.d.RotuloCerrar = o.tx("cerrar")
	o.mostrar()
}

// copiar copia t y lo cuenta. t se cierra al acabar.
func (o *oferta) copiar(t *subir.Trabajo) {
	ctx, parar := context.WithCancel(o.Vida)
	o.copiando = true
	o.avance = avance{o: o, parar: parar, total: t.Pendientes()}
	clave := "subida-" + o.Producto
	// En iOS, lo que se tenga a medias al salir de la app se acaba.
	terminado := sistema.SeguirEnFondo("sytue-" + clave)
	o.enseñarAvance()
	ultimo := &atomic.Pointer[paso]{}
	go func() {
		parte, err := t.Subir(ctx, func(hechos, total int, nombre string) {
			if total > 0 {
				ventana.Progreso(clave, float64(hechos)/float64(total))
			}
			// Con miles de cosas que ya estaban, se pinta la última y no cada una.
			if ultimo.Swap(&paso{hechos, total, nombre}) == nil {
				fyne.Do(func() { o.avance.poner(*ultimo.Swap(nil)) })
			}
		})
		ventana.Progreso(clave, -1)
		terminado()
		parar()
		quedan := t.Pendientes()
		cerrar(t)
		for _, f := range parte.Fallidos {
			slog.Warn("subida: no se ha copiado", "app", o.Producto, "error", f.Err)
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("subida: la copia no ha acabado", "app", o.Producto, "error", err)
		}
		fyne.Do(func() { o.acabar(parte, quedan, err) })
	}()
}

// acabar dice cómo ha ido.
func (o *oferta) acabar(p subir.Parte, quedan int, err error) {
	o.copiando = false
	aLaVista := o.d != nil && o.d.Abierto()
	o.cerrarDialogo()
	if o.Vida.Err() != nil {
		return
	}
	if quedan == 0 {
		o.quitar()
	}
	if p.Subidos > 0 && o.AlCopiar != nil {
		o.AlCopiar()
	}
	// Quien lo ha cancelado ya lo sabe. Y si mientras tanto está con otra cosa no se le pone
	// delante: la entrada del menú sigue si queda algo.
	if (errors.Is(err, context.Canceled) && p.Subidos == 0 && len(p.Fallidos) == 0) || (!aLaVista && !o.sitio()) {
		return
	}
	titulo, lineas := o.resumen(p, quedan, err)
	var otra func()
	if quedan > 0 {
		otra = o.desdeElMenu
	}
	o.enseñar(titulo, lineas, otra)
}

// maxNombres son los que se dicen de lo que no se ha podido copiar.
const maxNombres = 5

// resumen es cómo ha ido, línea a línea.
func (o *oferta) resumen(p subir.Parte, quedan int, err error) (titulo string, lineas []string) {
	for _, l := range []struct {
		clave string
		n     int
	}{{"hecho", p.Subidos}, {"estaban", p.YaEstaban}, {"partes", p.Sin}, {"fallidos", len(p.Fallidos)}} {
		if l.n > 0 {
			lineas = append(lineas, o.con(l.clave, l.n))
		}
	}
	for i, f := range p.Fallidos {
		if i == maxNombres {
			lineas = append(lineas, "…")
			break
		}
		if f.Nombre != "" {
			lineas = append(lineas, "• "+f.Nombre)
		}
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		clave := "fallo"
		switch {
		case subir.SinSitio(err):
			clave = "sitio"
		case subir.SinRemedio(err):
			clave = "parado"
		}
		lineas = append(lineas, o.tx(clave))
	}
	if p.Faltan > 0 {
		lineas = append(lineas, o.con("faltan", p.Faltan))
	}
	if quedan > 0 {
		lineas = append(lineas, o.tx("despues"))
	}
	return o.tx("titulo"), lineas
}

func (o *oferta) con(clave string, n int) string { return conValores(o.tx(clave), strconv.Itoa(n)) }

func cerrar(t *subir.Trabajo) { go t.Cerrar() } // cerrar un almacén toca el disco
