// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Varios a la vez
//
// Los lotes van elemento a elemento, como en la web (`porLotes` de PrivateFileBrowser), y
// no con las operaciones de lote del servicio: el repositorio cifrado no las tiene, y así
// se ve por dónde van, se pueden parar y lo que no salió se cuenta aparte. Uno detrás de
// otro y no en paralelo: en la bóveda cada cambio reescribe el mismo árbol.

// conID es lo de una selección que la papelera sabe devolver: lo que tiene id.
func conID(sel []Elemento) []Elemento {
	out := make([]Elemento, 0, len(sel))
	for _, el := range sel {
		if el.ID != "" {
			out = append(out, el)
		}
	}
	return out
}

// resultadoLote es cómo fue un lote: lo que salió, cuántos fallaron, el primer fallo y
// cuántos no llegaron a intentarse porque se paró.
type resultadoLote[T any] struct {
	hechos          []T
	fallos, parados int
	err             error
}

// porLotes hace `hacer` con cada uno, con su franja y su «Cancelar» si son varios. false:
// no empezó, porque había otra operación en curso. Corre fuera de la interfaz.
func porLotes[T any](p *Pantalla, items []T, hacer func(context.Context, T) error) (resultadoLote[T], bool) {
	var r resultadoLote[T]
	if len(items) == 0 || p.svc == nil || !p.ocupar() {
		return r, false
	}
	defer p.soltar()
	// Cancelar para entre uno y otro; el que está en marcha termina, que cortarlo por la
	// mitad no lo deshace.
	seguir, parar := context.WithCancel(p.vida())
	defer parar()
	prog := NuevoProgreso(len(items))
	if len(items) > 1 {
		prog.Clave, prog.Cancelar = "files.batch.progress", parar
		defer p.conFranja(prog)()
	}
	r.hechos, _ = ui.EnTandas(items, func(x T) error {
		if err := seguir.Err(); err != nil {
			r.parados++
			return err
		}
		ctx, cancelar := p.ctx()
		defer cancelar()
		err := hacer(ctx, x) //nolint:contextcheck // parar el lote no corta el que está en marcha: a medias no se deshace
		prog.Terminar()
		if err != nil {
			r.fallos++
			if r.err == nil {
				r.err = err
			}
		}
		return err
	}, 1)
	return r, true
}

// avisarLote dice lo que se hizo, lo que no y, si se puede, cómo deshacerlo.
func avisarLote[T any](p *Pantalla, r resultadoLote[T], hecho, fallo string, deshacer func()) {
	var lineas []string
	if len(r.hechos) > 0 {
		lineas = append(lineas, hecho)
	}
	if r.parados > 0 {
		lineas = append(lineas, p.tr.T("files.batch.stopped", i18n.Vars{"count": r.parados}))
	}
	if r.fallos > 0 && len(r.hechos)+r.parados > 0 {
		lineas = append(lineas, p.tr.T("files.batch.notDone", i18n.Vars{"count": r.fallos}))
	}
	if len(r.hechos) == 0 {
		deshacer = nil
	}
	switch {
	case r.fallos > 0:
		if len(lineas) == 0 {
			lineas = append(lineas, motivo(r.err))
		}
		p.avisarCon(ui.AvisoPeligro, fallo, strings.Join(lineas, " "), deshacer)
	case r.parados > 0:
		p.avisarCon(ui.AvisoInfo, lineas[0], strings.Join(lineas[1:], " "), deshacer)
	default:
		p.avisarCon(ui.AvisoExito, hecho, "", deshacer)
	}
}

// avisarCon apila un aviso con «Deshacer», que dura lo suyo; nil, sin él.
func (p *Pantalla) avisarCon(tono ui.TonoAviso, titulo, descripcion string, deshacer func()) {
	enHilo(func() {
		a := ui.NuevoAviso(tono, titulo, descripcion)
		if deshacer != nil {
			a.Duracion = ui.DuracionDeshacer
			a.RotuloAccion = p.tr.T("files.delete.undo", nil)
			a.AlPulsarAccion = func() { p.enSegundoPlano(deshacer) }
		}
		a.RotuloCerrar = p.tr.T("ui.close", nil)
		p.avisos.Notificar(a)
	})
}

// mandarAPapelera manda la selección a la papelera. Corre en su propia rutina.
func (p *Pantalla) mandarAPapelera(sel []Elemento) {
	r, ok := porLotes(p, conID(sel), func(ctx context.Context, el Elemento) error {
		return p.svc.Delete(ctx, claseDe(el), el.ID)
	})
	if !ok {
		return
	}
	var deshacer func()
	// Lo de una nube está en la papelera del proveedor, que aquí no se toca.
	if devolver := slices.DeleteFunc(slices.Clone(r.hechos), p.esRemoto); len(devolver) > 0 {
		deshacer = func() { p.deshacerLote(devolver) }
	}
	avisarLote(p, r, p.tr.T("files.batch.trashDone", i18n.Vars{"count": len(r.hechos)}),
		p.tr.T("files.batch.trashFailed", nil), deshacer)
	p.recargarVista()
}

// deshacerLote devuelve a su sitio lo que acaba de ir a la papelera en lote. Corre en su
// propia rutina.
func (p *Pantalla) deshacerLote(els []Elemento) {
	p.esperarTurno()
	r, ok := porLotes(p, els, func(ctx context.Context, el Elemento) error {
		return p.svc.Restore(ctx, claseDe(el), el.ID)
	})
	if !ok {
		return
	}
	p.avisarRestaurados(r)
	p.recargarVista()
}

// avisarRestaurados dice cuántos volvieron de la papelera y cuántos siguen en ella.
func (p *Pantalla) avisarRestaurados(r resultadoLote[Elemento]) {
	if n := r.fallos + r.parados; n > 0 {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.batch.restorePartial", i18n.Vars{"count": n}), "")
		return
	}
	p.avisar(ui.AvisoExito, p.tr.T("files.batch.restored", i18n.Vars{"count": len(r.hechos)}), "")
}

// ---- Mover y renombrar, con vuelta atrás ----

// cambio es lo que se le hizo a un elemento: de qué nombre a cuál y de qué carpeta a cuál
// (vacíos los dos, eso no cambió).
type cambio struct {
	el                  Elemento
	nombreDe, nombreA   string
	carpetaDe, carpetaA string
}

// errCambiado: alguien tocó el elemento después; deshacer lo pisaría.
var errCambiado = errors.New("drive: el elemento cambió después")

// revertir lo deja como estaba, salvo que después lo haya cambiado alguien.
func (p *Pantalla) revertir(ctx context.Context, c cambio) error {
	nombre, carpeta, err := p.dondeEsta(ctx, c.el)
	if err != nil {
		return err
	}
	if (c.nombreA != "" && nombre != c.nombreA) || (c.carpetaA != "" && carpeta != c.carpetaA) {
		return errCambiado
	}
	if c.nombreA != "" {
		if err := p.svc.Rename(ctx, claseDe(c.el), c.el.ID, c.nombreDe); err != nil {
			return err
		}
	}
	if c.carpetaA != "" {
		return p.svc.Move(ctx, claseDe(c.el), c.el.ID, c.carpetaDe)
	}
	return nil
}

// dondeEsta da el nombre y la carpeta que tiene un elemento ahora.
func (p *Pantalla) dondeEsta(ctx context.Context, el Elemento) (nombre, carpeta string, err error) {
	if !el.Carpeta {
		f, err := p.svc.File(ctx, el.ID)
		return f.Name, f.FolderID, err
	}
	f, err := p.svc.Folder(ctx, el.ID)
	if f.ParentID != nil {
		carpeta = *f.ParentID
	}
	return f.Name, carpeta, err
}

// alDeshacer es el «Deshacer» de unos cambios; nil si no hay ninguno que se pueda.
func (p *Pantalla) alDeshacer(cambios ...cambio) func() {
	cambios = slices.DeleteFunc(cambios, func(c cambio) bool {
		return c.el.ID == "" || (c.nombreA != "" && c.nombreDe == "") || (c.carpetaA != "" && c.carpetaDe == "")
	})
	if len(cambios) == 0 {
		return nil
	}
	return func() { p.deshacer(cambios) }
}

// deshacer devuelve lo movido o renombrado, empezando por lo último: en una cadena de
// nombres, el sitio de cada uno lo ocupa el siguiente. Corre en su propia rutina.
func (p *Pantalla) deshacer(cambios []cambio) {
	p.esperarTurno()
	cambios = slices.Clone(cambios)
	slices.Reverse(cambios)
	r, ok := porLotes(p, cambios, p.revertir)
	if !ok {
		return
	}
	hecho := p.tr.T("files.undo.done", i18n.Vars{"count": len(r.hechos)})
	if n := r.fallos + r.parados; n > 0 {
		if len(r.hechos) == 0 {
			hecho = ""
		}
		p.avisar(ui.AvisoAdvertencia, p.tr.T("files.undo.partial", i18n.Vars{"count": n}), hecho)
	} else {
		p.avisar(ui.AvisoExito, hecho, "")
	}
	p.recargarVista()
}

// esperarTurno espera a que acabe lo que esté en curso: un «Deshacer» pulsado mientras
// tanto no se puede perder, que su aviso ya se fue.
func (p *Pantalla) esperarTurno() {
	for p.ocupado.Load() && !p.cerrada.Load() {
		time.Sleep(50 * time.Millisecond)
	}
}

// padreDe es la carpeta en la que está un elemento, si se sabe. Va en la rutina de la
// interfaz, que es la dueña de `padres`.
func (p *Pantalla) padreDe(el Elemento) string {
	if el.Padre != "" {
		return el.Padre
	}
	return p.padres[el.ID]
}

// moverVarios lleva los elementos a una carpeta y lo dice con su «Deshacer». Se llama en
// la rutina de la interfaz.
func (p *Pantalla) moverVarios(els []Elemento, destino string, hecho func(n int) string) {
	de := make(map[string]string, len(els))
	for _, el := range els {
		de[el.ID] = p.padreDe(el)
	}
	clear(p.explor.Seleccion)
	p.ancla = -1
	p.enSegundoPlano(func() {
		r, ok := porLotes(p, conID(els), func(ctx context.Context, el Elemento) error {
			if de[el.ID] == "" {
				// «Recientes», «Favoritos» y la búsqueda no dicen su carpeta: se pregunta antes
				// de moverlo, o no habría a dónde deshacer. Sin respuesta se mueve igual.
				_, de[el.ID], _ = p.dondeEsta(ctx, el)
			}
			return p.svc.Move(ctx, claseDe(el), el.ID, destino)
		})
		if !ok {
			return
		}
		cambios := make([]cambio, 0, len(r.hechos))
		for _, el := range r.hechos {
			cambios = append(cambios, cambio{el: el, carpetaDe: de[el.ID], carpetaA: destino})
		}
		fallo := "files.batch.moveFailed"
		if codigo(r.err) == http.StatusConflict {
			fallo = "files.batch.moveConflict"
		}
		avisarLote(p, r, hecho(len(r.hechos)), p.tr.T(fallo, nil), p.alDeshacer(cambios...))
		p.recargarVista()
	})
}

// ---- Favoritos ----

// favoritosLote pone la estrella a lo marcado o, si ya la llevan todos, se la quita. Se
// llama en la rutina de la interfaz.
func (p *Pantalla) favoritosLote() {
	sel := conID(p.seleccionados())
	poner := !p.todosFavoritos(sel)
	lote := slices.DeleteFunc(sel, func(el Elemento) bool { return p.favoritos[el.ID] == poner })
	if len(lote) == 0 || p.explor.Ocupado {
		return
	}
	p.explor.limpiarSeleccion()
	p.enSegundoPlano(func() {
		r, ok := porLotes(p, lote, func(ctx context.Context, el Elemento) error {
			return p.svc.SetFavorite(ctx, claseDe(el), el.ID, poner)
		})
		if !ok {
			return
		}
		enHilo(func() { p.ponerFavoritos(r.hechos, poner) })
		clave := "files.favorite.removed"
		if poner {
			clave = "files.favorite.added"
		}
		avisarLote(p, r, p.tr.T(clave, i18n.Vars{"count": len(r.hechos)}), p.tr.T("files.favorite.failed", nil), nil)
	})
}

func (p *Pantalla) todosFavoritos(sel []Elemento) bool {
	return len(sel) > 0 && !slices.ContainsFunc(sel, func(el Elemento) bool { return !p.favoritos[el.ID] })
}

// ---- El árbol ----

// idCarpeta es el id de una carpeta; vacío es la raíz, que se pregunta.
func (p *Pantalla) idCarpeta(ctx context.Context, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	raiz, err := p.svc.Root(ctx)
	return raiz.ID, err
}

// hijosDe es todo lo que hay en una carpeta, página a página (las carpetas vienen en cada
// una: sin repetir).
func (p *Pantalla) hijosDe(ctx context.Context, id string) ([]Elemento, error) {
	var out []Elemento
	vistos := map[string]bool{}
	for cursor := ""; ; {
		h, err := p.svc.Children(ctx, id, cursor)
		if err != nil {
			return nil, err
		}
		for _, el := range DeHijos(h) {
			if !vistos[el.ID] {
				vistos[el.ID] = true
				el.Padre = id
				out = append(out, el)
			}
		}
		if h.NextCursor == "" || h.NextCursor == cursor {
			return out, nil
		}
		cursor = h.NextCursor
	}
}

// recorrerArbol da todo lo que cuelga de una carpeta, de arriba abajo, con su ruta desde
// `ruta` (la de la propia carpeta: «» es la raíz).
func (p *Pantalla) recorrerArbol(ctx context.Context, id, ruta string) ([]Elemento, error) {
	hijos, err := p.hijosDe(ctx, id)
	if err != nil {
		return nil, err
	}
	var out []Elemento
	for _, el := range hijos {
		el.Ruta = ruta + "/" + el.Nombre
		out = append(out, el)
		if !el.Carpeta {
			continue
		}
		dentro, err := p.recorrerArbol(ctx, el.ID, el.Ruta)
		if err != nil {
			return nil, err
		}
		out = append(out, dentro...)
	}
	return out, nil
}

// nombresDe son los nombres de unos elementos, para saber cuál está cogido.
func nombresDe(els []Elemento) map[string]bool {
	out := make(map[string]bool, len(els))
	for _, el := range els {
		out[el.Nombre] = true
	}
	return out
}

// copiarArbol copia una carpeta entera junto a la original donde el servicio no sabe
// hacerlo: los ficheros se descifran y se vuelven a subir aquí. Si se para o falla a
// medias, lo copiado va a la papelera: media carpeta con nombre de copia entera engaña.
func (p *Pantalla) copiarArbol(ctx context.Context, el Elemento, prog *Progreso) error {
	uno, err := p.svc.Folder(ctx, el.ID)
	if err != nil {
		return err
	}
	if uno.ParentID == nil {
		return api.ErrPrivateDriveOperation
	}
	hermanos, err := p.hijosDe(ctx, *uno.ParentID)
	if err != nil {
		return err
	}
	// Antes de crear nada: así la copia no se encuentra a sí misma.
	dentro, err := p.recorrerArbol(ctx, el.ID, "")
	if err != nil {
		return err
	}
	total := 0
	for _, x := range dentro {
		if !x.Carpeta {
			total++
		}
	}
	prog.PonerTotal(total)
	copia, err := p.svc.CreateFolder(ctx, *uno.ParentID,
		nombreLibre(p.tr.T("files.copy.name", i18n.Vars{"name": uno.Name}), nombresDe(hermanos)))
	if err != nil {
		return err
	}
	ids := map[string]string{el.ID: copia.ID}
	hechos := 0
	for _, x := range dentro {
		if err = ctx.Err(); err != nil {
			break
		}
		if x.Carpeta {
			var f api.Folder
			if f, err = p.svc.CreateFolder(ctx, ids[x.Padre], x.Nombre); err != nil {
				break
			}
			ids[x.ID] = f.ID
			continue
		}
		prog.Empezar(hechos, x.Nombre)
		if err = p.copiarFichero(ctx, x, ids[x.Padre], x.Nombre, prog); err != nil {
			break
		}
		hechos++
		prog.Terminar()
	}
	if err != nil {
		limpiar, fin := context.WithTimeout(context.WithoutCancel(ctx), p.Plazo)
		defer fin()
		_ = p.svc.Delete(limpiar, api.DriveFolder, copia.ID)
	}
	return err
}

// copiarFichero deja en `carpeta` una copia del contenido, con ese nombre.
func (p *Pantalla) copiarFichero(ctx context.Context, el Elemento, carpeta, nombre string, prog *Progreso) error {
	r, err := p.svc.Download(ctx, el.ID)
	if err != nil {
		return err
	}
	return subirUno(ctx, p.svc, carpeta, Entrada{Flujo: r, Nombre: nombre, Tamano: el.Tamano, Tipo: el.Tipo}, prog)
}
