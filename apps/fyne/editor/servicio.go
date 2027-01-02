// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"bytes"
	"context"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Servicio son las acciones del menú Archivo y de Colaboración que solo necesitan el
// servicio de Docs —descargar, guardar una versión, el historial y restaurar—, con los
// avisos de la web. Son las mismas para los tres editores; nacieron en Docus
// (`docus.App`) y subieron aquí cuando Calcus las necesitó.
type Servicio struct {
	Svc *api.Docs
	// Dir pone nombre a los autores de la actividad; nil, sale el principio de su `sub`.
	Dir   *api.Directorio
	Plazo time.Duration
	T     func(string, i18n.Vars) string
	// Avisar enseña un aviso en la pila de la ventana; se llama en el hilo de la interfaz.
	Avisar func(tono ui.TonoAviso, titulo string)
	// Lanzar corre la petición fuera del hilo de la interfaz; nil, una rutina.
	Lanzar func(func())
	// Carpeta es dónde se dejan las descargas; nil, la del sistema.
	Carpeta func() (string, error)
	// Diapos es cómo sale el PDF de una presentación, al descargarlo y al imprimirlo
	// ([api.Docs.ExportPDFReparto]); a cero, una diapositiva por página y sin las ocultas.
	Diapos model.ImpresionDiapos
}

func (s Servicio) lanzar(f func()) {
	if s.Lanzar != nil {
		s.Lanzar(f)
		return
	}
	go f()
}

func (s Servicio) ctx() (context.Context, context.CancelFunc) {
	p := s.Plazo
	if p <= 0 {
		p = 30 * time.Second
	}
	return context.WithTimeout(context.Background(), p)
}

func (s Servicio) avisar(tono ui.TonoAviso, clave string) {
	if s.Avisar == nil {
		return
	}
	titulo := clave
	if s.T != nil {
		titulo = s.T(clave, nil)
	}
	s.Avisar(tono, titulo)
}

// FormatoImprimir es el «formato» que pide [Contexto.Imprimir] a `Exportar`: el PDF, que
// en vez de guardarse en las descargas va al diálogo de impresión del sistema. Así cada
// producto imprime con su mismo guardado previo, sin repetirlo.
const FormatoImprimir = "imprimir"

// ImprimirDatos es quien imprime; las pruebas lo cambian por un espía.
var ImprimirDatos = ficheros.ImprimirDatos

// AtajoImprimir es Ctrl/Cmd+P para el lienzo que tiene el foco (los atajos de la ventana
// no le llegan mientras lo tiene): dice si era ese atajo, y si lo era imprime.
func (c *Contexto) AtajoImprimir(s *desktop.CustomShortcut) bool {
	if s == nil || s.KeyName != fyne.KeyP || s.Modifier != fyne.KeyModifierShortcutDefault {
		return false
	}
	if c != nil && c.Imprimir != nil {
		c.Imprimir()
	}
	return true
}

// AtajoZoom es Ctrl/Cmd +, − y 0 sobre el zoom del documento (`atajosZoom.ts` de la web):
// + (o =, que es el + sin Mayús) y − de 10 en 10, y 0 vuelve al 100. Dice si era uno de
// ellos. Se admite la Mayús porque en muchos teclados el + es Mayús+=.
func (c *Contexto) AtajoZoom(s *desktop.CustomShortcut) bool {
	if s == nil || s.Modifier&^fyne.KeyModifierShift != fyne.KeyModifierShortcutDefault {
		return false
	}
	var hacer func()
	switch s.KeyName {
	case fyne.KeyPlus, fyne.KeyEqual:
		hacer = func() { c.AjustarZoom(+ZoomPaso) }
	case fyne.KeyMinus:
		hacer = func() { c.AjustarZoom(-ZoomPaso) }
	case fyne.Key0:
		hacer = func() { c.PonerZoom(100) }
	default:
		return false
	}
	if c != nil {
		hacer()
	}
	return true
}

// AtajoDelEditor son los atajos del marco que también tiene que oír el lienzo con el
// foco (Ctrl/Cmd+P, el zoom, el recuento de Docus y la hoja de atajos): dice si era uno de
// ellos, y si lo era lo hace. La hoja (`AtajosDelMarco`) los enseña: si se añade uno aquí,
// va también allí.
func (c *Contexto) AtajoDelEditor(s *desktop.CustomShortcut) bool {
	return c.AtajoImprimir(s) || c.AtajoZoom(s) || c.AtajoRecuento(s) || c.AtajoAyudaPulsado(s) ||
		c.AtajoGuardarFichero(s)
}

// AtajosDelEditor son las combinaciones que [Contexto.AtajoDelEditor] atiende, para
// engancharlas a la ventana: así responden también con el foco en la cinta o un panel.
func AtajosDelEditor() []*desktop.CustomShortcut {
	ctrl := fyne.KeyModifierShortcutDefault
	return []*desktop.CustomShortcut{
		{KeyName: fyne.KeyP, Modifier: ctrl},
		{KeyName: fyne.KeyPlus, Modifier: ctrl},
		{KeyName: fyne.KeyPlus, Modifier: ctrl | fyne.KeyModifierShift},
		{KeyName: fyne.KeyEqual, Modifier: ctrl},
		{KeyName: fyne.KeyEqual, Modifier: ctrl | fyne.KeyModifierShift},
		{KeyName: fyne.KeyMinus, Modifier: ctrl},
		{KeyName: fyne.Key0, Modifier: ctrl},
		{KeyName: fyne.KeySlash, Modifier: ctrl},
		{KeyName: fyne.KeyC, Modifier: ctrl | fyne.KeyModifierShift},
	}
}

// ClavePDFAccesible es la de la web (`exportName.ts`), con el mismo valor: «0» cuando está
// apagado y nada cuando está encendido, que es lo de siempre.
const ClavePDFAccesible = "sytue.docs.pdfAccesible"

// PDFAccesible es «PDF accesible» del menú Archivo: encendido, la descarga en PDF pide el
// etiquetado (PDF/UA-1); apagado, el simple de catorce fuentes estándar. Es preferencia de
// quien descarga en este equipo, como en la web la del navegador, y por eso va a las
// preferencias de la app y no a las de la persona: sobrevive a cerrar la app. Sin app
// —o sin preferencias— es el valor por defecto, encendido.
func PDFAccesible() bool {
	if p := preferencias(); p != nil {
		return p.String(ClavePDFAccesible) != "0"
	}
	return true
}

// FijarPDFAccesible la guarda; sin preferencias no se guarda.
func FijarPDFAccesible(activo bool) {
	p := preferencias()
	switch {
	case p == nil:
	case activo:
		p.RemoveValue(ClavePDFAccesible)
	default:
		p.SetString(ClavePDFAccesible, "0")
	}
}

func preferencias() fyne.Preferences {
	if a := fyne.CurrentApp(); a != nil {
		return a.Preferences()
	}
	return nil
}

// Descargar es «Descargar como…»: `antes` guarda lo pendiente —el servicio serializa
// desde SU estado, y un autoguardado en cola exportaría una versión anterior a lo que se
// ve—; luego pide el formato y lo deja en la carpeta de descargas sin pisar nada. `listo`
// va en el hilo de la interfaz, con el fichero o sin él.
func (s Servicio) Descargar(id, titulo string, t Tipo, formato string, antes func() error, listo func()) {
	s.descargarCon(id, titulo, t, formato, false, antes, listo)
}

// DescargarPlantilla comparte guardado, materialización y descarga con Descargar;
// solo cambia template:true y la extensión del fichero.
func (s Servicio) DescargarPlantilla(id, titulo string, t Tipo, formato string, antes func() error, listo func()) {
	s.descargarCon(id, titulo, t, formato, true, antes, listo)
}

func (s Servicio) descargarCon(id, titulo string, t Tipo, formato string, plantilla bool, antes func() error, listo func()) {
	s.lanzar(func() {
		c, cancelar := s.ctx()
		defer cancelar()
		var err error
		if antes != nil {
			err = antes()
		}
		var ruta string
		switch {
		case err != nil:
		case formato == FormatoImprimir:
			var datos []byte
			if s.Diapos != (model.ImpresionDiapos{}) {
				datos, err = s.Svc.ExportPDFReparto(c, id, s.Diapos)
			} else {
				datos, err = s.Svc.Export(c, id, "pdf")
			}
			if err == nil {
				err = ImprimirDatos(api.ExportFilename(titulo, t.Kind(), "pdf"), datos)
			}
		default:
			ruta, err = s.descargar(c, id, titulo, t, formato, plantilla)
		}
		fyne.Do(func() {
			if listo != nil {
				listo()
			}
			if err != nil {
				s.avisar(ui.AvisoPeligro, "doc.msg.exportFailed")
				return
			}
			if formato == FormatoImprimir {
				return // lo que se ve es el diálogo del sistema
			}
			// La web no dice nada: el navegador enseña la descarga. Aquí no hay barra de
			// descargas, y sin aviso no se sabría dónde ha ido a parar.
			if s.Avisar != nil {
				s.Avisar(ui.AvisoExito, filepath.Base(ruta))
			}
		})
	})
}

func (s Servicio) descargar(c context.Context, id, titulo string, t Tipo, formato string, plantilla bool) (string, error) {
	exportar, nombre := s.Svc.Export, api.ExportFilename(titulo, t.Kind(), formato)
	switch {
	case formato != "pdf":
	case s.Diapos != (model.ImpresionDiapos{}):
		exportar = func(c context.Context, id, _ string) ([]byte, error) { return s.Svc.ExportPDFReparto(c, id, s.Diapos) }
	case !PDFAccesible():
		exportar = func(c context.Context, id, _ string) ([]byte, error) { return s.Svc.ExportPDFSimple(c, id) }
	}
	if plantilla {
		exportar, nombre = s.Svc.ExportTemplate, api.ExportTemplateFilename(titulo, t.Kind(), formato)
	}
	datos, err := exportar(c, id, formato)
	if err != nil {
		return "", err
	}
	return s.guardarEnCarpeta(nombre, datos)
}

// guardarEnCarpeta deja los bytes en la carpeta de descargas con ese nombre (o uno libre).
func (s Servicio) guardarEnCarpeta(nombre string, datos []byte) (string, error) {
	carpeta := s.Carpeta
	if carpeta == nil {
		carpeta = ficheros.Carpeta
	}
	dir, err := carpeta()
	if err != nil {
		return "", err
	}
	return ficheros.Guardar(dir, nombre, bytes.NewReader(datos))
}

// GuardarLocal deja en las descargas un fichero que se ha escrito en el dispositivo, sin
// pedir nada al servicio (el CSV de una hoja), con los mismos avisos que una descarga.
func (s Servicio) GuardarLocal(nombre string, datos []byte) {
	s.lanzar(func() {
		ruta, err := s.guardarEnCarpeta(nombre, datos)
		fyne.Do(func() {
			if err != nil {
				s.avisar(ui.AvisoPeligro, "doc.msg.exportFailed")
				return
			}
			if s.Avisar != nil {
				s.Avisar(ui.AvisoExito, filepath.Base(ruta))
			}
		})
	})
}

// GuardarVersion es «Guardar versión» con la etiqueta que se haya escrito; vacía, el
// servicio la guarda sin nombre, como la web con `label || undefined`.
func (s Servicio) GuardarVersion(id, etiqueta string) {
	s.lanzar(func() {
		c, cancelar := s.ctx()
		defer cancelar()
		_, err := s.Svc.CreateVersion(c, id, etiqueta)
		fyne.Do(func() {
			if err != nil {
				s.avisar(ui.AvisoPeligro, "versions.saveError")
				return
			}
			s.avisar(ui.AvisoExito, "versions.saved")
		})
	})
}

// Versiones pide el historial (`loadVersions`); un fallo deja la lista vacía, como en
// la web, que la trata como informativa.
func (s Servicio) Versiones(id string, listo func([]api.DocVersion)) {
	s.lanzar(func() {
		c, cancelar := s.ctx()
		defer cancelar()
		vs, _ := s.Svc.Versions(c, id)
		fyne.Do(func() { listo(vs) })
	})
}

// Actividad pide una página de la auditoría (solo el propietario) con los nombres de sus
// autores; un fallo llega a `listo` como error, que el panel dice, y no como una lista
// vacía.
func (s Servicio) Actividad(id string, antesDe int64, listo func(api.PaginaActividad, error)) {
	s.lanzar(func() {
		c, cancelar := s.ctx()
		defer cancelar()
		pag, err := s.Svc.Actividad(c, id, antesDe)
		if err == nil && s.Dir != nil {
			pag.Nombres = s.Dir.Nombres(c, api.Autores(pag.Entradas))
		}
		fyne.Do(func() { listo(pag, err) })
	})
}

// RestaurarVersion devuelve el documento a esa versión y, si sale, llama a `luego` para
// volver a leerlo. No destruye nada: el servicio añade las operaciones que llevan hasta
// ella.
func (s Servicio) RestaurarVersion(id string, v api.DocVersion, luego func()) {
	s.lanzar(func() {
		c, cancelar := s.ctx()
		defer cancelar()
		err := s.Svc.RestoreVersion(c, id, v.ID)
		fyne.Do(func() {
			if err != nil {
				s.avisar(ui.AvisoPeligro, "versions.restoreError")
				return
			}
			s.avisar(ui.AvisoExito, "versions.restored")
			if luego != nil {
				luego()
			}
		})
	})
}

// HacerCopia es «Hacer una copia» (`hacerCopia` de la web): `antes` guarda lo pendiente
// —la copia sale de lo que el servicio tiene, y sin eso le faltaría lo último escrito—,
// luego el servicio copia el original con el título traducido («Copia de …») y `abrir`
// recibe la copia en el hilo de la interfaz. Si algo falla se avisa y no se abre nada.
// `listo`, si no es nil, se llama en el hilo de la interfaz al acabar, haya salido o no:
// es lo que suelta la guarda contra la doble pulsación de quien llama.
func (s Servicio) HacerCopia(original api.Document, antes func() error, abrir func(api.Document), listo func()) {
	// Sin traductor, la clave, como en `avisar`: nada de un literal en un idioma.
	titulo := original.Title
	if s.T != nil {
		titulo = s.T("copy.title", i18n.Vars{"title": original.Title})
	}
	s.lanzar(func() {
		var err error
		if antes != nil {
			err = antes()
		}
		var copia api.Document
		if err == nil {
			c, cancelar := s.ctx()
			defer cancelar()
			copia, err = s.Svc.CreateCopy(c, original, titulo)
		}
		fyne.Do(func() {
			if listo != nil {
				listo()
			}
			if err != nil || copia.ID == "" {
				s.avisar(ui.AvisoPeligro, "copy.error")
				return
			}
			if abrir != nil {
				abrir(copia)
			}
		})
	})
}
