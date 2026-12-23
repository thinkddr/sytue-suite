// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"context"
	"errors"
	"log/slog"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Lo que hacen las etiquetas y las libretas: crearlas, cambiarles el nombre y
// eliminarlas (`LabelModal`, `AddressBookModal`, `LabelActions` y `BookActions`).

// engancharEtiquetasYLibretas conecta los callbacks de etiquetas y libretas.
func (a *App) engancharEtiquetasYLibretas() {
	p := a.Pantalla
	p.AlCrearEtiqueta = func() { a.dialogoEtiqueta(nil) }
	p.AlRenombrarEtiqueta = func() {
		if g := a.etiquetaActiva(); g != nil {
			a.dialogoEtiqueta(g)
		}
	}
	p.AlBorrarEtiqueta = a.borrarEtiqueta
	p.AlCrearLibreta = func() { a.dialogoLibreta(nil) }
	p.alCrearEnCuenta = func(g GrupoCuenta) { a.dialogoLibretaEnCuenta(g.CrearLibreta) }
	p.AlRenombrarLibreta = func() {
		if p.Activa != nil {
			b := *p.Activa
			a.dialogoLibreta(&b)
		}
	}
	p.AlBorrarLibreta = a.borrarLibreta
}

func (a *App) etiquetaActiva() *api.ContactGroup {
	for _, g := range a.Pantalla.Etiquetas {
		if g.ID == a.Pantalla.EtiquetaActiva {
			return &g
		}
	}
	return nil
}

// peticion lanza `hacer` en segundo plano con su plazo y trae el resultado al hilo de
// la interfaz: avisa del éxito o del fallo con esas claves (el fallo, con la frase de
// `pista`) y llama a `listo`.
func (a *App) peticion(scope cargaContacts, hacer func(context.Context) error, exito, fallo, pista string, listo func(error)) {
	a.programarEn(scope, func(scope cargaContacts) {
		ctx, fin := context.WithTimeout(scope.ctx, a.Plazo)
		err := hacer(ctx)
		fin()
		fyne.Do(func() {
			if !a.vigente(scope) {
				return
			}
			if err != nil {
				slog.Warn("contactos: "+fallo, "error", err)
				a.avisar(ui.AvisoPeligro, fallo, pista)
			} else {
				a.avisar(ui.AvisoExito, exito, "")
			}
			if listo != nil {
				listo(err)
			}
		})
	})
}

// errSinPoner: la etiqueta se ha creado y no se ha podido poner.
var errSinPoner = errors.New("contactos: la etiqueta está creada y sin poner")

// dialogoEtiqueta es LabelModal: alta (nil) o cambio de nombre. Al renombrar se
// reenvían SUS miembros: el PUT sustituye la pertenencia y mandar [] la vaciaría. `para`
// son los contactos a los que se les pone la recién creada («Crear etiqueta…» desde una
// ficha o la selección).
func (a *App) dialogoEtiqueta(g *api.ContactGroup, para ...api.Contact) *ui.Dialogo {
	lienzo, p := a.lienzo(), a.Pantalla
	if lienzo == nil || a.svc == nil || p.Activa == nil {
		return nil
	}
	scope := a.capturar()
	libreta := p.Activa.ID
	titulo, inicial := "label.newTitle", ""
	if g != nil {
		titulo, inicial = "label.renameTitle", g.Name
	}
	d := p.dialogoNombre(lienzo, titulo, "label.namePlaceholder", "label.nameRequired", inicial,
		func(nombre string, listo func(error)) {
			if g == nil && len(para) > 0 {
				a.crearEtiquetaPara(scope, libreta, nombre, para, listo)
				return
			}
			exito, fallo := "label.created", "label.createFailed"
			hacer := func(ctx context.Context) error {
				_, err := a.svc.CreateGroup(ctx, libreta, nombre)
				return err
			}
			if g != nil {
				exito, fallo = "label.renamed", "label.renameFailed"
				hacer = func(ctx context.Context) error {
					_, err := a.svc.RenameGroup(ctx, g.ID, nombre, g.Members)
					return err
				}
			}
			a.peticion(scope, hacer, exito, fallo, "common.tryAgainSoon", func(err error) {
				listo(err)
				if err == nil {
					a.programarEn(scope, a.cargarEtiquetasEn)
				}
			})
		})
	a.mostrarEscritura("etiqueta", d, lienzo)
	return d
}

// crearEtiquetaPara crea la etiqueta y se la pone a esos contactos. Si lo segundo falla la
// etiqueta YA existe: se dice que no se pudo poner, no que no se pudo crear, o quien
// reintenta acaba con dos.
func (a *App) crearEtiquetaPara(scope cargaContacts, libreta, nombre string, para []api.Contact, listo func(error)) {
	uids := make([]string, len(para))
	for i, c := range para {
		uids[i] = api.CleanUID(c.UID)
	}
	a.programarEn(scope, func(scope cargaContacts) {
		ctx, fin := context.WithTimeout(scope.ctx, a.Plazo)
		nueva, err := a.svc.CreateGroup(ctx, libreta, nombre)
		if err == nil {
			if e := a.svc.BatchGroupMembers(ctx, nueva.ID, uids, true); e != nil {
				err = errors.Join(errSinPoner, e)
			}
		}
		fin()
		fyne.Do(func() {
			if !a.vigente(scope) {
				return
			}
			creada := err == nil || errors.Is(err, errSinPoner)
			switch {
			case err == nil:
				a.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, a.Pantalla.t("batch.addedTo", i18n.Vars{"label": nombre}), ""))
			case creada:
				slog.Warn("contactos: etiqueta sin poner", "error", err)
				a.avisar(ui.AvisoPeligro, "detail.labelFailed", "common.tryAgainSoon")
			default:
				slog.Warn("contactos: no se pudo crear la etiqueta", "error", err)
				a.avisar(ui.AvisoPeligro, "label.createFailed", "common.tryAgainSoon")
			}
			if !creada {
				listo(err)
				return
			}
			listo(nil) // cierra el diálogo: volver a «Crear» haría otra igual
			a.programarEn(scope, a.cargarEtiquetasEn)
		})
	})
}

// borrarEtiqueta pregunta antes: no hay papelera de etiquetas.
func (a *App) borrarEtiqueta() {
	lienzo, p, g := a.lienzo(), a.Pantalla, a.etiquetaActiva()
	if lienzo == nil || a.svc == nil || g == nil {
		return
	}
	scope := a.capturar()
	id := g.ID
	p.confirmar(lienzo, p.t("label.delete", nil), p.t("label.deleteConfirm", i18n.Vars{"label": g.Name}),
		p.t("label.delete", nil), func() {
			a.peticion(scope, func(ctx context.Context) error { return a.svc.DeleteGroup(ctx, id) },
				"label.deleted", "label.deleteFailed", "common.tryAgainSoon", func(err error) {
					if err == nil {
						p.EtiquetaActiva = ""
						a.repintar()
						a.programarEn(scope, a.cargarEtiquetasEn)
					}
				})
		})
}

// dialogoLibreta es AddressBookModal. Al terminar se vuelven a cargar las libretas,
// como hace la web (`setBooksAttempt`).
func (a *App) dialogoLibreta(b *api.AddressBook) {
	lienzo, p := a.lienzo(), a.Pantalla
	if lienzo == nil || a.svc == nil {
		return
	}
	scope := a.capturar()
	titulo, inicial := "book.newTitle", ""
	if b != nil {
		titulo, inicial = "book.renameTitle", nombreLibreta(*b)
	}
	d := p.dialogoNombre(lienzo, titulo, "book.namePlaceholder", "book.nameRequired", inicial,
		func(nombre string, listo func(error)) {
			exito, fallo := "book.created", "book.createFailed"
			hacer := func(ctx context.Context) error {
				_, err := a.svc.CreateAddressBook(ctx, nombre)
				return err
			}
			if b != nil {
				exito, fallo = "book.renamed", "book.renameFailed"
				hacer = func(ctx context.Context) error {
					_, err := a.svc.RenameAddressBook(ctx, b.ID, nombre)
					return err
				}
			}
			a.peticion(scope, hacer, exito, fallo, "common.tryAgainSoon", func(err error) {
				listo(err)
				if err == nil {
					a.programarEn(scope, a.cargarEn)
				}
			})
		})
	a.mostrarEscritura("libreta", d, lienzo)
}

// dialogoLibretaEnCuenta es «Nueva libreta» en la sección de una cuenta (Sytue Office):
// el mismo diálogo, que la crea en la cuenta. Aparece aquí con la sincronización, que
// quien la crea pide; mientras, la lista se vuelve a cargar.
func (a *App) dialogoLibretaEnCuenta(crear func(ctx context.Context, nombre string) error) {
	lienzo, p := a.lienzo(), a.Pantalla
	if lienzo == nil || crear == nil {
		return
	}
	scope := a.capturar()
	d := p.dialogoNombre(lienzo, "book.newTitle", "book.namePlaceholder", "book.nameRequired", "",
		func(nombre string, listo func(error)) {
			a.peticion(scope, func(ctx context.Context) error { return crear(ctx, nombre) },
				"book.created", "book.createFailed", "common.tryAgainSoon", func(err error) {
					listo(err)
					if err == nil {
						a.programarEn(scope, a.cargarEn)
					}
				})
		})
	a.mostrarEscritura("libreta", d, lienzo)
}

// borrarLibreta pregunta antes: se lleva sus contactos y no se puede deshacer.
func (a *App) borrarLibreta() {
	lienzo, p := a.lienzo(), a.Pantalla
	if lienzo == nil || a.svc == nil || p.Activa == nil || p.Activa.IsDefault {
		return
	}
	scope := a.capturar()
	b := *p.Activa
	p.confirmar(lienzo, p.t("book.delete", nil), p.t("book.deleteConfirm", i18n.Vars{"book": nombreLibreta(b)}),
		p.t("book.delete", nil), func() {
			a.peticion(scope, func(ctx context.Context) error { return a.svc.DeleteAddressBook(ctx, b.ID) },
				"book.deleted", "book.deleteFailed", "common.tryAgainSoon", func(err error) {
					if err == nil {
						a.programarEn(scope, a.cargarEn)
					}
				})
		})
}
