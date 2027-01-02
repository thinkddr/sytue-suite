// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"context"
	"errors"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// plazoConsulta es lo que se espera a un origen. El servicio corta a los veinte segundos y
// lo dice mejor que un plazo agotado aquí.
const plazoConsulta = 45 * time.Second

// botonesActualizar son «Actualizar» y «Actualizar todo» del grupo de datos externos: las
// tablas traídas de fuera y las dinámicas. Con el ancla en una, esa; todas, todas las de la
// hoja, y primero las de fuera, que pueden ser el origen de una dinámica.
func (lz *Lienzo) botonesActualizar(c *editor.Contexto) [2]*editor.BotonCinta {
	uno := editor.NuevoBotonCinta(iconos.EdActualizar, c.Traducir("data.refreshCurrent"), func() { lz.actualizarActual(c) })
	todos := editor.NuevoBotonCinta(iconos.EdActualizarTodo, c.Traducir("data.refreshAll"), func() {
		lz.actualizarExternas(lz.externasQueSePueden(), func() {
			if len(lz.Libro.Dinamicas()) > 0 {
				c.Mandar(CmdDinamicaAct, "")
			}
		})
	})
	hay := len(lz.externasQueSePueden())+len(lz.Libro.Dinamicas()) > 0
	uno.Inerte = !hay || lz.actualizando || c.SoloLectura
	todos.Inerte = uno.Inerte
	return [2]*editor.BotonCinta{uno, todos}
}

// externasQueSePueden son las de la hoja si hay servicio al que pedirlas; un libro que solo
// vive en el dispositivo no lo tiene.
func (lz *Lienzo) externasQueSePueden() []consulta.TablaExterna {
	if !lz.Externos.HayConectores() {
		return nil
	}
	return lz.Libro.Externas()
}

func (lz *Lienzo) actualizarActual(c *editor.Contexto) {
	s := lz.Rejilla.sel
	if d := lz.Libro.DinamicaEn(s.C, s.F); d != nil {
		c.Mandar(CmdDinamicaAct, d.Name)
		return
	}
	e, ok := lz.Libro.ExternaEn(s.C, s.F)
	if !ok || !lz.Externos.HayConectores() {
		if lz.AlAviso != nil {
			lz.AlAviso(ui.AvisoInfo, lz.t("data.refresh.noTable", nil), "")
		}
		return
	}
	lz.actualizarExternas([]consulta.TablaExterna{e}, nil)
}

// actualizarExternas vuelve a pedir esas tablas de la hoja activa y las escribe, de una en
// una para no topar con el límite de consultas del servicio. Al acabar lo cuenta y llama a
// `despues`, en el hilo de la interfaz.
func (lz *Lienzo) actualizarExternas(lista []consulta.TablaExterna, despues func()) {
	acabar := func() {
		if despues != nil {
			despues()
		}
	}
	if lz.actualizando || lz.Rejilla.SoloLectura {
		return
	}
	if len(lista) == 0 {
		acabar()
		return
	}
	if lz.Libro.vetado(CmdDatosExternos) {
		lz.avisarProtegida(lz.Rejilla.sel)
		return
	}
	// La hoja se busca por su nombre al contestar el origen: mientras tanto se ha podido
	// cambiar de pestaña, o borrarla.
	svc, hoja := lz.Externos, lz.Libro.Hoja()
	lz.enActualizacion(true)
	lz.lanzar(func() {
		bien, fallo := 0, ""
		for _, e := range lista {
			datos, err := traer(svc, e.Conexion, e.Spec)
			fyne.DoAndWait(func() {
				if err == nil && lz.escribirExterna(hoja, e.Tabla, datos, nil) {
					bien++
				} else if fallo == "" {
					fallo = lz.falloExterno(err, e.Spec.Clase())
				}
			})
		}
		fyne.Do(func() {
			lz.enActualizacion(false)
			lz.contarActualizacion(bien, len(lista), fallo)
			acabar()
		})
	})
}

// traer pide los datos. Va fuera del hilo de la interfaz.
func traer(svc *api.Docs, conexion string, s consulta.Spec) (consulta.Resultado, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazoConsulta)
	defer cancelar()
	return svc.EjecutarConsulta(ctx, conexion, s)
}

// escribirExterna escribe lo que ha contestado el origen en la tabla, si sigue ahí. `pasos`
// son los nuevos de su consulta; nil, los que tenga.
func (lz *Lienzo) escribirExterna(hoja, tabla string, datos consulta.Resultado, pasos *[]consulta.Paso) bool {
	for i, h := range lz.Libro.f.hojas {
		if h.nombre != hoja {
			continue
		}
		for _, x := range h.externas {
			if x.Tabla == tabla {
				if pasos != nil {
					x.Pasos = *pasos
				}
				ancla, _ := celdaDe(x.Ancla)
				return lz.ponerExterna(i, DatosDeFuera{
					Tabla: x.Tabla, Ancla: ancla, Conexion: x.Conexion, Spec: x.Spec, Pasos: x.Pasos, Datos: datos,
				})
			}
		}
	}
	return false
}

// enActualizacion enciende o apaga los dos botones mientras se espera.
func (lz *Lienzo) enActualizacion(si bool) {
	lz.actualizando = si
	if ctx := lz.Rejilla.Contexto; ctx != nil && ctx.Refrescar != nil {
		ctx.Refrescar()
	}
}

func (lz *Lienzo) contarActualizacion(bien, total int, fallo string) {
	if lz.AlAviso == nil {
		return
	}
	switch {
	case bien == 0:
		lz.AlAviso(ui.AvisoPeligro, lz.t("data.refresh.failed", nil), fallo)
	case bien < total:
		lz.AlAviso(ui.AvisoAdvertencia, lz.t("data.refresh.partial", i18n.Vars{"ok": bien, "total": total}), fallo)
	default:
		lz.AlAviso(ui.AvisoExito, lz.t("data.refresh.done", i18n.Vars{"count": bien}), "")
	}
}

// consejoExterno es qué ha pasado y qué hacer con una consulta que ha fallado.
func (lz *Lienzo) consejoExterno(err error, clase string) (titulo, accion string, arreglo consulta.Arreglo) {
	var e *api.Error
	var c consulta.Consejo
	switch {
	case errors.Is(err, api.ErrNoEsTabla):
		c = consulta.Consejo{Titulo: "extdata.advice.notTable.title", Accion: "extdata.advice.notTable.action", Arreglo: consulta.ArregloConsulta}
	case errors.As(err, &e):
		c = consulta.ConsejoDe(e.Code(), e.Message(), e.Status, clase)
	default:
		c = consulta.Consejo{Titulo: "extdata.advice.offline.title", Accion: "extdata.advice.offline.action", Arreglo: consulta.ArregloReintentar}
	}
	titulo = c.Dicho
	if titulo == "" {
		titulo = lz.t(c.Titulo, nil)
	}
	if c.Accion != "" {
		accion = lz.t(c.Accion, nil)
	}
	return titulo, accion, c.Arreglo
}

// falloExterno es lo mismo en una línea; sin error, que no se han podido escribir.
func (lz *Lienzo) falloExterno(err error, clase string) string {
	switch {
	case err == nil:
		return lz.t("data.refresh.error", nil)
	case errors.Is(err, api.ErrNoEsTabla):
		return lz.t("data.refresh.notATable", nil)
	}
	titulo, accion, _ := lz.consejoExterno(err, clase)
	return strings.TrimSpace(titulo + " " + accion)
}

// claveOrigen es el rótulo de cada clase de origen, el del asistente.
var claveOrigen = map[string]string{
	consulta.OrigenBases: "extdata.bases", consulta.OrigenREST: "extdata.api",
	consulta.OrigenPostgres: "extdata.postgres", consulta.OrigenPasarela: "extdata.connectedApp",
}

// marcaOrigen son los que se llaman igual en todos los idiomas.
var marcaOrigen = map[string]string{
	consulta.OrigenMySQL: "MySQL / MariaDB", consulta.OrigenSQLServer: "SQL Server / Azure SQL",
}

// nombreOrigen es cómo se llama esa clase de origen.
func (lz *Lienzo) nombreOrigen(clase string) string {
	if m := marcaOrigen[clase]; m != "" {
		return m
	}
	return lz.t(claveOrigen[clase], nil)
}

// fichaExterna dice en el panel de la tabla que sus datos vienen de fuera, y de dónde. En la
// web solo se ve abriendo los pasos; quien va a escribir encima tiene que saberlo antes: al
// actualizar se pierde lo escrito.
func (lz *Lienzo) fichaExterna(e consulta.TablaExterna, v tema.Variante) fyne.CanvasObject {
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(lz.t("group.externalData", nil)+": "+lz.nombreOrigen(e.Spec.Clase()), tema.Texto2XS, ui.Normal, "text-muted", v),
	}
	if e.Procedencia != nil {
		filas = append(filas, ui.NuevoParrafo(lz.t("extdata.bases.provenance", nil)+": "+lz.textoProcedencia(*e.Procedencia), tema.Texto2XS, ui.Normal, "text-subtle", v))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)
}

// textoProcedencia es `textoDeProcedencia`: base, tabla (vista), quién la concedió y cuándo.
func (lz *Lienzo) textoProcedencia(p consulta.Procedencia) string {
	oRaya := func(s string) string {
		if s == "" {
			return "—"
		}
		return s
	}
	tabla, fecha := p.Tabla, ""
	if p.Vista != "" {
		tabla += " (" + lz.t("extdata.bases.provenanceView", i18n.Vars{"view": p.Vista}) + ")"
	}
	if d, err := time.Parse(time.RFC3339, p.Cuando); err == nil {
		fecha = i18n.FormatDate(i18n.Locale(region.Idioma), d.Local())
	}
	return lz.t("extdata.bases.provenanceValue", i18n.Vars{
		"base": p.Base, "table": tabla, "who": oRaya(p.Quien), "date": oRaya(fecha), "version": consulta.Texto(p.Version),
	})
}
