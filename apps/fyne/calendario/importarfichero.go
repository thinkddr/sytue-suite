// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Importar un .ics de un fichero (`ImportarIcs.tsx`): se elige, se ve cuántos eventos trae,
// se dice a qué calendario van y se guardan. No es «Suscribirse»: son eventos propios, que
// luego se editan. Lo que ya estaba (mismo UID en ese calendario) no se pisa ni se duplica,
// así que repetir una importación que se cortó a medias la termina.

// hayFicheros: en el navegador no hay ni selector del sistema ni carpeta de descargas; ahí
// se usa la web, que tiene las dos cosas.
const hayFicheros = runtime.GOOS != "js"

var extensionesICS = []string{".ics", ".ical"}

// errMuyGrande: el fichero pasa de MaxICSImportado y no se ha leído.
var errMuyGrande = errors.New("calendario: el fichero es demasiado grande")

// elegirICS abre el selector del sistema y lee lo elegido, hasta el tope. Cancelar no
// avisa.
func elegirICS(extensiones []string, listo func(nombre string, datos []byte, err error)) {
	go func() {
		rutas, err := ficheros.Elegir()
		if err != nil {
			slog.Warn("calendar: el selector de ficheros ha fallado", "error", err)
			return
		}
		if len(rutas) == 0 {
			return
		}
		ruta := rutas[0]
		if i := slices.IndexFunc(rutas, func(r string) bool { return slices.Contains(extensiones, strings.ToLower(filepath.Ext(r))) }); i >= 0 {
			ruta = rutas[i]
		}
		datos, err := leerHasta(ruta, MaxICSImportado)
		fyne.Do(func() { listo(filepath.Base(ruta), datos, err) })
	}()
}

func leerHasta(ruta string, tope int64) ([]byte, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: la ruta la acaba de elegir la persona en el selector del sistema.
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, tope+1))
	if err == nil && int64(len(datos)) > tope {
		return nil, errMuyGrande
	}
	return datos, err
}

// dialogoImportar es el diálogo y lo que lleva: el fichero elegido, sus eventos y a qué
// calendario van.
type dialogoImportar struct {
	a                          *App
	d                          *ui.Dialogo
	cuerpo                     *fyne.Container
	selector                   *ui.Selector
	cuenta                     *ui.Parrafo
	importar, cancelar, elegir *ui.Boton

	destino           string
	eventos           []EventoDeFichero
	ilegibles, hechos int
	nombre, fallo     string
	importando        bool
}

// importarICS abre el diálogo.
func (a *App) importarICS() {
	lienzo := a.lienzo()
	destinos := a.destinos()
	if lienzo == nil || a.P.SinConexion || len(destinos) == 0 {
		return
	}
	p := a.P
	p.cajonAbierto = false
	a.pintar()

	x := &dialogoImportar{a: a, destino: p.calendarioNuevos(destinos), cuerpo: container.New(ui.Columna{Hueco: tema.Espacio(4)})}
	titulos := make([]string, len(destinos))
	for i, c := range destinos {
		titulos[i] = c.Title()
	}
	x.selector = ui.NuevoSelector(titulos, func(i int) { x.destino = destinos[i].ID })
	x.selector.Rotulo = p.t("import.target", nil)
	x.selector.Elegida = max(slices.IndexFunc(destinos, func(c api.Calendar) bool { return c.ID == x.destino }), 0)
	x.elegir = ui.NuevoBoton(p.t("import.choose", nil), func() { a.elegirFichero(extensionesICS, x.leer) }).
		Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Subir, 16)
	x.cancelar = ui.NuevoBoton(p.t("common.cancel", nil), func() { x.d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	x.importar = ui.NuevoBoton(p.t("import.action", nil), x.guardar).Con(ui.Primario, ui.TallaMD)
	x.armar()
	x.d = ui.NuevoDialogo(p.t("import.title", nil), x.cuerpo).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, x.cancelar, x.importar))
	x.d.RotuloCerrar = p.t("common.close", nil)
	// A medias no se cierra: dejaría de verse cuántos van.
	x.d.AlCerrar = func() {
		if !x.importando {
			x.d.Cerrar()
		}
	}
	a.mostrarDialogo(x.d, lienzo)
}

// textoCuenta es cuántos trae el fichero o, mientras se guardan, cuántos van.
func (x *dialogoImportar) textoCuenta() string {
	if x.importando {
		return strconv.Itoa(x.hechos) + " / " + strconv.Itoa(len(x.eventos))
	}
	return x.a.P.t("import.found", i18n.Vars{"count": len(x.eventos)})
}

func (x *dialogoImportar) armar() {
	p := x.a.P
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fichero := []fyne.CanvasObject{encajar(x.elegir)}
	if x.nombre != "" {
		// Debajo: uno largo no cabe al lado del botón, y no suele llevar espacios.
		n := ui.NuevoParrafo(x.nombre, tema.TextoSM, ui.Normal, "text-muted", v)
		n.PartirPalabras = true
		fichero = append(fichero, n)
	}
	hijos := []fyne.CanvasObject{container.New(ui.Columna{Hueco: espacio2}, fichero...)}
	if x.fallo != "" {
		hijos = append(hijos, ui.NuevoParrafo(x.fallo, tema.TextoSM, ui.Normal, "danger-text", v))
	}
	if len(x.eventos) > 0 {
		x.cuenta = ui.NuevoParrafo(x.textoCuenta(), tema.TextoSM, ui.Medio, "text", v)
		hijos = append(hijos, x.cuenta, ui.GrupoCampo(p.t("import.target", nil), false, x.selector, "", ""))
	}
	hijos = append(hijos, ui.NuevoParrafo(p.t("import.noGuests", nil), tema.TextoXS, ui.Normal, "text-muted", v))
	x.cuerpo.Objects = hijos
	x.cuerpo.Refresh()
	x.importar.Inerte = len(x.eventos) == 0
	x.importar.Cargando, x.elegir.Inerte, x.cancelar.Inerte = x.importando, x.importando, x.importando
	x.selector.Inerte(x.importando)
	for _, b := range []*ui.Boton{x.importar, x.elegir, x.cancelar} {
		b.Refresh()
	}
	if x.d != nil {
		x.d.Recolocar()
	}
}

// leer es lo elegido en el selector del sistema.
func (x *dialogoImportar) leer(nombre string, datos []byte, err error) {
	if x.a.vida.Err() != nil || x.importando {
		return
	}
	x.nombre, x.eventos, x.ilegibles, x.fallo = nombre, nil, 0, ""
	if err == nil {
		x.eventos, x.ilegibles = EventosDeFichero(string(datos))
	}
	switch {
	case errors.Is(err, errMuyGrande):
		x.fallo = x.a.P.t("import.tooBig", nil)
	case len(x.eventos) == 0 && x.ilegibles > 0:
		// Sí tiene, pero ninguno se entiende (una zona horaria propia, por ejemplo).
		x.fallo = x.a.P.t("import.failed", i18n.Vars{"count": x.ilegibles})
	case len(x.eventos) == 0:
		x.fallo = x.a.P.t("import.empty", nil)
	}
	x.armar()
}

func (x *dialogoImportar) guardar() {
	if x.importando || len(x.eventos) == 0 {
		return
	}
	x.importando, x.hechos = true, 0
	x.armar()
	x.a.guardarImportados(x.destino, x.eventos, func() {
		x.hechos++
		x.cuenta.Texto = x.textoCuenta()
		x.cuenta.Refresh()
	}, func(nuevos, yaEstaban int, fallidos []EventoDeFichero) {
		x.importando = false
		x.a.avisarImportados(nuevos, yaEstaban, len(fallidos)+x.ilegibles)
		x.ilegibles = 0
		if nuevos > 0 {
			x.a.Recargar()
		}
		if len(fallidos) == 0 {
			x.d.Cerrar()
			return
		}
		// Se queda abierto con los que faltan: «Importar» los reintenta.
		x.eventos = fallidos
		x.armar()
	})
}

// avisarImportados dice cuántos han entrado y, si no todos, cuántos no y por qué.
func (a *App) avisarImportados(nuevos, yaEstaban, fallidos int) {
	var detalle []string
	if yaEstaban > 0 {
		detalle = append(detalle, a.P.t("import.skipped", i18n.Vars{"count": yaEstaban}))
	}
	tono := ui.AvisoExito
	if fallidos > 0 {
		tono = ui.AvisoAdvertencia
		detalle = append(detalle, a.P.t("import.failed", i18n.Vars{"count": fallidos}))
	}
	a.avisos.Notificar(ui.NuevoAviso(tono, a.P.t("import.done", i18n.Vars{"count": nuevos}), strings.Join(detalle, " · ")))
}

// guardarImportados los guarda por tandas. `uno` se llama según terminan y `listo` al
// final, los dos en el hilo de la interfaz.
func (a *App) guardarImportados(destino string, eventos []EventoDeFichero, uno func(), listo func(nuevos, yaEstaban int, fallidos []EventoDeFichero)) {
	importar := a.ImportarObjeto
	if importar == nil {
		importar = func(ctx context.Context, cal, ics string) (bool, error) { return importarPorAPI(ctx, a.Cal, cal, ics) }
	}
	a.lanzar(func(vida context.Context) {
		ya := make(chan struct{}, len(eventos))
		hechos, fallidos := ui.EnTandas(eventos, func(e EventoDeFichero) error {
			ctx, parar := context.WithTimeout(vida, plazo)
			defer parar()
			estaba, err := importar(ctx, destino, e.ICS)
			if err == nil && estaba {
				ya <- struct{}{}
			}
			a.enUI(uno)
			return err
		}, ui.EnParalelo)
		a.enUI(func() { listo(len(hechos)-len(ya), len(ya), fallidos) })
	})
}

// importarPorAPI crea por la API del servicio lo que trae un VCALENDAR de un solo UID. El
// maestro va con ese UID: si ya está (409), no se toca nada.
//
// La API no crea excepciones de una serie, así que cada una se quita del maestro (EXDATE)
// y entra como evento suelto. Su UID sale del de la serie y de la fecha que sustituye: al
// reintentar tras un corte no se duplica. Si alguna no entra, se quita también la serie:
// a medias parecería importada y le faltaría una reunión.
func importarPorAPI(ctx context.Context, cals *api.Calendars, cal, ics string) (yaEstaba bool, err error) {
	obj, err := ical.DecodeCalendarObject(ics, "")
	if err != nil {
		return false, err
	}
	maestro := entradaImportada(obj.Master)
	maestro.UID = obj.UID
	if r := ical.Recordatorios(ics); len(r) > 0 {
		maestro.Reminders = &r
	}
	for _, o := range obj.Overrides {
		if o.RecurrenceID != nil {
			maestro.ExDate = append(maestro.ExDate, *o.RecurrenceID)
		}
	}
	creado, err := cals.CreateEvent(ctx, cal, maestro)
	if yaExiste(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	for _, o := range obj.Overrides {
		if o.RecurrenceID == nil || o.Status == event.StatusCancelled {
			continue
		}
		suelto := entradaImportada(o)
		suelto.UID = obj.UID + "-" + o.RecurrenceID.UTC().Format("20060102T150405Z")
		suelto.RRule, suelto.RDate, suelto.ExDate, suelto.Reminders = "", nil, nil, maestro.Reminders
		if _, err := cals.CreateEvent(ctx, cal, suelto); err != nil && !yaExiste(err) {
			return false, errors.Join(err, cals.DeleteEvent(ctx, creado.ID))
		}
	}
	return false, nil
}

func yaExiste(err error) bool {
	var e *api.Error
	return errors.Is(err, event.ErrConflict) || (errors.As(err, &e) && e.Status == http.StatusConflict)
}

// entradaImportada es el evento leído, listo para crearlo. Sin invitados ni organizador
// (EventosDeFichero ya los ha quitado) y sin Send: importar no escribe a nadie.
func entradaImportada(in event.Input) api.EventInput {
	return api.EventInput{
		Summary: in.Summary, Description: in.Description, Location: in.Location,
		Start: in.DTStart, End: in.DTEnd, TZID: in.TZID, AllDay: in.AllDay,
		Status: string(in.Status), Classification: string(in.Classification), Transparency: string(in.Transparency),
		Color: in.Color, ConferenceURL: in.ConferenceURL,
		RRule: in.RRule, RDate: slices.Clone(in.RDate), ExDate: slices.Clone(in.ExDate),
	}
}
