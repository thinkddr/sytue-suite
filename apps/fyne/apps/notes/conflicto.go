// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

// Dos dispositivos editando la misma nota (ConflictoNota.tsx y client/conflicto.ts de la
// web). Cada guardado dice sobre qué versión se editó; si otro dispositivo ha guardado
// entretanto, el servicio responde 409 `note_edit_conflict` y no pisa lo suyo. Entonces
// se enseñan las dos versiones y se pregunta: quedarse con la de aquí, ver la otra (que
// pasa a ser la nota) o guardar las dos (la de aquí, como nota nueva). Si lo del otro no
// tocó nada de lo que se guarda —la movió en el lienzo—, no se pregunta.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/records"
)

// CodigoConflicto es el `code` del 409 de un guardado sobre una versión vieja.
const CodigoConflicto = "note_edit_conflict"

// esConflicto también lo es el del repositorio de este equipo —Sytue Office y las cuentas con
// el contenido cifrado—, que compara la versión igual que el servicio y no habla HTTP.
func esConflicto(err error) bool {
	var e *api.Error
	return errors.Is(err, records.ErrConflict) || errors.As(err, &e) && e.Status == http.StatusConflict && e.Code() == CodigoConflicto
}

// conVersion es el cuerpo del guardado, editado sobre la versión `base` del servidor.
func conVersion(in api.NoteInput, base api.Note) api.NoteInput {
	if !base.UpdatedAt.IsZero() {
		v := base.UpdatedAt
		in.ExpectedUpdatedAt = &v
	}
	return in
}

// mismoContenido dice si dos versiones tienen lo mismo en todo lo que reescribe un
// guardado (`mismoContenido` de la web). Mover la nota cambia su `updated_at` y no es un
// conflicto que haya que preguntar. En una cifrada se compara el criptograma tal cual.
func mismoContenido(a, b api.Note) bool {
	return a.Kind == b.Kind && a.Title == b.Title && a.Content == b.Content &&
		a.ContentCipher == b.ContentCipher && a.Checked == b.Checked &&
		(a.CancelledAt == nil) == (b.CancelledAt == nil) && a.Pinned == b.Pinned &&
		a.Collapsed == b.Collapsed && a.Visibility == b.Visibility &&
		bytes.Equal(jsonCanonico(a.Data), jsonCanonico(b.Data))
}

// jsonCanonico vuelve a escribir un JSON con las claves en orden: `jsonb` devuelve los
// objetos en otro orden que el que se mandó.
func jsonCanonico(raw json.RawMessage) []byte {
	var v any
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return raw
	}
	out, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return out
}

// datosDeCopia son los datos de la versión de aquí para la nota nueva de «Guardar las
// dos»: sin la marca de captura (el servicio devolvería la nota que ya existe) ni los
// controles de tarea que solo pone el servicio.
func datosDeCopia(raw json.RawMessage) json.RawMessage {
	var d map[string]json.RawMessage
	if json.Unmarshal(raw, &d) != nil || d == nil {
		return nil
	}
	for _, k := range []string{"client_id", "repeated_into", "carried_from", "carry_count"} {
		delete(d, k)
	}
	out, _ := json.Marshal(d)
	return out
}

// versiones es `Versiones` de la web: la versión del servidor de cada nota guardada desde
// aquí, y una fila por nota para que sus guardados salgan de uno en uno (guardado.go). Sin
// esto, el segundo autoguardado salía antes de volver el primero, con la versión de antes, y
// chocaba consigo mismo.
type versiones struct {
	mu      sync.Mutex
	ultimas map[string]versionGuardada
	filas   map[string]chan struct{}
	// dudas es lo último que se mandó y no contestó: quizá se guardó.
	dudas map[string]api.NoteInput
}

type versionGuardada struct {
	// de son las versiones de las que viene: la que se veía al empezar y las que fueron
	// dejando los guardados de aquí. Editar sobre cualquiera de ellas es editar sobre `nota`.
	de   []time.Time
	nota api.Note // lo que devolvió el servicio
}

// maxVersiones es cuántas se recuerdan de una nota: una mañana escribiendo sin parar.
const maxVersiones = 4096

// viene dice si `de` es una de sus versiones. Sin fecha no se sabe.
func (e versionGuardada) viene(de time.Time) bool {
	return !de.IsZero() && (e.nota.UpdatedAt.Equal(de) || slices.ContainsFunc(e.de, de.Equal))
}

// base es la última versión del servidor conocida para la nota que se ve (`vista`).
func (v *versiones) base(vista api.Note) api.Note {
	v.mu.Lock()
	defer v.mu.Unlock()
	if e, ok := v.ultimas[vista.ID]; ok && e.viene(vista.UpdatedAt) {
		return e.nota
	}
	return vista
}

// conocida dice si esa versión de la nota es de las que han salido de aquí.
func (v *versiones) conocida(id string, version time.Time) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	e, ok := v.ultimas[id]
	return ok && e.viene(version)
}

// masNueva es la que devolvió el último guardado, si `leida` es una de las de antes.
func (v *versiones) masNueva(leida api.Note) api.Note {
	n := v.base(leida)
	if n.NotebookID != leida.NotebookID {
		return leida
	}
	return n
}

func (v *versiones) guardada(vista, nueva api.Note) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.ultimas == nil {
		v.ultimas = map[string]versionGuardada{}
	}
	var de []time.Time
	if e, ok := v.ultimas[vista.ID]; ok && e.viene(vista.UpdatedAt) {
		de = e.de
		de = append(de, e.nota.UpdatedAt)
	}
	de = append(de, vista.UpdatedAt)
	v.ultimas[vista.ID] = versionGuardada{de: de[max(0, len(de)-maxVersiones):], nota: nueva}
	delete(v.dudas, vista.ID)
}

func (v *versiones) olvidar(id string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.ultimas, id)
	delete(v.dudas, id)
}

// dudar apunta un guardado que falló sin que se sepa si llegó.
func (v *versiones) dudar(id string, in api.NoteInput) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dudas == nil {
		v.dudas = map[string]api.NoteInput{}
	}
	v.dudas[id] = in
}

// esDeAqui dice si la versión que hay en el servicio es la de un guardado de aquí cuya
// respuesta se perdió: chocar con ella es chocar con uno mismo.
func (v *versiones) esDeAqui(leida api.Note) bool {
	v.mu.Lock()
	in, ok := v.dudas[leida.ID]
	v.mu.Unlock()
	return ok && diceLoMismo(in, leida)
}

// diceLoMismo dice si la nota ya tiene lo que lleva ese cuerpo.
func diceLoMismo(in api.NoteInput, n api.Note) bool {
	igual := func(b *bool, es bool) bool { return b == nil || *b == es }
	return (in.Kind == "" || in.Kind == n.Kind) && in.Title == n.Title && in.Content == n.Content &&
		in.ContentCipher == n.ContentCipher && igual(in.Checked, n.Checked) && igual(in.Pinned, n.Pinned) &&
		igual(in.Collapsed, n.Collapsed) && igual(in.Cancelled, n.CancelledAt != nil) &&
		bytes.Equal(jsonCanonico(in.Data), jsonCanonico(n.Data))
}

// conflictoAbierto es un guardado que ha chocado, a la espera de decidir.
type conflictoAbierto struct {
	id, cuaderno string
	// vista es la nota de pantalla sobre la que se editó; in, lo de aquí listo para
	// mandar; mia, lo de aquí en claro; otra, la versión del servidor.
	vista api.Note
	in    api.NoteInput
	mia   api.Note
	otra  api.Note
	// hasta es el cambio que ha chocado: elegir la de aquí lo confirma, con los de delante.
	hasta  *cambioNota
	dialog *ui.Dialogo
	// compartida: es una nota que me han compartido (compartidas.go), y no del cuaderno abierto.
	compartida bool
}

// leerOtra es la versión del servidor de la nota.
func (p *Pantalla) leerOtra(ctx context.Context, cuaderno, id string) (api.Note, bool) {
	lista, err := p.svc.ListNotes(ctx, cuaderno)
	if err != nil {
		return api.Note{}, false
	}
	for _, x := range lista {
		if x.ID == id {
			return x, true
		}
	}
	return api.Note{}, false
}

// abrirConflicto enseña el diálogo, o pone al día el que ya está abierto para esa nota
// (los autoguardados que siguen chocando traen lo último escrito). Falso si no puede
// preguntar ahora: hay otro abierto. En el hilo de la interfaz.
func (p *Pantalla) abrirConflicto(c *conflictoAbierto) bool {
	if a := p.conflicto; a != nil {
		if a.id == c.id {
			a.in, a.mia, a.otra, a.hasta = c.in, c.mia, c.otra, c.hasta
		}
		return a.id == c.id
	}
	if p.win == nil {
		return false
	}
	p.quitarAvisoDeFallo(c.id)
	p.conflicto = c
	t, v := p.tr.T, p.variante()
	otra := p.deNota(c.otra) // abierta, si el cuaderno está cifrado y se tiene la clave
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(3)})
	var ver *ui.Conmutador
	pintar := func() {
		cuerpo.Objects = []fyne.CanvasObject{ui.NuevoParrafo(t("conflict.body", nil), tema.TextoSM, ui.Normal, "text-muted", v), ver}
		if ver.Encendido {
			cuerpo.Add(p.cambiosDelConflicto(c.mia, p.deNota(c.otra), v))
		} else {
			cuerpo.Add(versionEnCaja(t("conflict.mine", nil), c.mia.Title, c.mia.Content, t("conflict.empty", nil), v))
			cuerpo.Add(versionEnCaja(t("conflict.theirs", nil), otra.Titulo, otra.Contenido, t("conflict.empty", nil), v))
		}
	}
	ver = interruptorCambios(p.tr, func(bool) { pintar(); cuerpo.Refresh(); c.dialog.Refresh() })
	pintar()
	var botones []*ui.Boton
	ocupado := func(si bool) {
		for _, b := range botones {
			if si {
				b.Disable()
			} else {
				b.Enable()
			}
		}
	}
	lasDos := ui.NuevoBoton(t("conflict.keepBoth", nil), func() {
		ocupado(true)
		p.guardarLasDos(c, func() { ocupado(false) })
	}).Con(ui.Fantasma, ui.TallaMD)
	laOtra := ui.NuevoBoton(t("conflict.seeTheirs", nil), func() { p.adoptarLaOtra(c) }).Con(ui.Secundario, ui.TallaMD)
	laMia := ui.NuevoBoton(t("conflict.keepMine", nil), func() {
		ocupado(true)
		p.iniciar(func() { p.quedarmeConLaMia(c, func() { ocupado(false) }) })
	})
	botones = []*ui.Boton{lasDos, laOtra, laMia}
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, lasDos, laOtra, laMia)
	if c.compartida {
		pie.Remove(lasDos) // la copia nacería en el cuaderno de otra persona
	}
	c.dialog = ui.NuevoDialogo(t("conflict.title", nil), cuerpo).Con(ui.DialogoMD, pie)
	// Cerrar no decide nada: lo escrito sigue en pantalla y el próximo guardado vuelve a
	// preguntar.
	c.dialog.AlCerrar = func() {
		if p.conflicto == c {
			p.aplazar(c.id)
			defer p.reintentarFallidos() // otra nota que chocara mientras tanto
		}
		p.cerrarConflicto(c)
	}
	p.mostrar(c.dialog)
	return true
}

// MaxExtractoConflicto es cuánto se enseña de cada versión: basta para reconocerla.
const MaxExtractoConflicto = 280

// extractoConflicto es el título y el texto plano de una versión, recortados.
func extractoConflicto(titulo, html, vacia string) string {
	partes := []string{}
	if s := strings.TrimSpace(titulo); s != "" {
		partes = append(partes, s)
	}
	if s := strings.Join(strings.Fields(htmltext.Text(html)), " "); s != "" {
		partes = append(partes, s)
	}
	texto := strings.Join(partes, " — ")
	if texto == "" {
		return vacia
	}
	if utf8.RuneCountInString(texto) > MaxExtractoConflicto {
		r := []rune(texto)
		return string(r[:MaxExtractoConflicto-1]) + "…"
	}
	return texto
}

// versionEnCaja es una versión del diálogo: `rounded-md border bg-bg-subtle p-3`, el
// rótulo en `sytue-meta font-semibold` y el extracto en `text-sm`.
func versionEnCaja(rotulo, titulo, html, vacia string, v tema.Variante) fyne.CanvasObject {
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	g := tema.Espacio(3) + tema.Borde
	dentro := container.New(ui.Columna{Hueco: tema.Espacio(1)},
		ui.NuevoParrafo(rotulo, tema.TextoXS, ui.SemiNegrita, "text-subtle", v),
		ui.NuevoParrafo(extractoConflicto(titulo, html, vacia), tema.TextoSM, ui.Normal, "text", v))
	return ui.DentroDeCaja(caja, ui.MargenXY(g, g), dentro)
}

// cambiosDelConflicto es la otra comparada con la de aquí, con cuál es cuál delante.
func (p *Pantalla) cambiosDelConflicto(mia api.Note, otra Nota, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	d := cambiosEntre(textoComparado{otra.Titulo, otra.Contenido}, textoComparado{mia.Title, mia.Content})
	piezas := []fyne.CanvasObject{cajaCambios(p.tr, d, v)}
	if len(d) > 0 {
		piezas = []fyne.CanvasObject{
			ui.NuevoParrafo("− "+t("conflict.theirs", nil), tema.TextoXS, ui.SemiNegrita, "danger-text", v),
			ui.NuevoParrafo("+ "+t("conflict.mine", nil), tema.TextoXS, ui.SemiNegrita, "success-text", v),
			piezas[0],
		}
	}
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	g := tema.Espacio(3) + tema.Borde
	return ui.DentroDeCaja(caja, ui.MargenXY(g, g), container.New(ui.Columna{Hueco: tema.Espacio(1)}, piezas...))
}

// cerrarConflicto retira el diálogo. En el hilo de la interfaz.
func (p *Pantalla) cerrarConflicto(c *conflictoAbierto) {
	if p.conflicto == c {
		p.conflicto = nil
	}
	if c.dialog != nil {
		c.dialog.Cerrar()
	}
}

// quedarmeConLaMia guarda lo de aquí sobre la versión del otro. Fuera del hilo.
func (p *Pantalla) quedarmeConLaMia(c *conflictoAbierto, listo func()) {
	ctx, cancelar := p.ctx()
	defer cancelar()
	var in api.NoteInput
	var sobre api.Note
	var hasta *cambioNota
	var t *turno
	p.enHiloEsperar(func() { in, sobre, hasta, t = c.in, c.otra, c.hasta, p.versiones.pedirTurno(c.id) })
	if t == nil {
		return
	}
	defer t.soltar()
	err := t.esperar(ctx)
	var hecha api.Note
	if err == nil {
		hecha, err = p.svc.UpdateNote(ctx, c.id, c.cuaderno, conVersion(in, sobre))
	}
	if err == nil {
		p.versiones.guardada(c.vista, hecha)
	}
	var otra api.Note
	otraLeida := false
	if esConflicto(err) {
		// Un tercero ha vuelto a guardar mientras se decidía: se pregunta por la de ahora.
		if c.compartida {
			otra, otraLeida = p.leerCompartida(ctx, c.id)
		} else {
			otra, otraLeida = p.leerOtra(ctx, c.cuaderno, c.id)
		}
	}
	p.enHilo(func() {
		listo()
		switch {
		case err == nil:
			if hasta != nil && !hasta.suelto {
				p.confirmarCambio(hasta)
			}
			// El borrador del equipo con esto mismo ya no hace falta; uno con más texto, sí.
			p.descartarBorradores(c.id, c.cuaderno, func(d borradorEdicion) bool { return d.EditorHTML() == c.mia.Content })
			delete(p.aplazados, c.id)
			p.cerrarConflicto(c)
			if c.compartida {
				p.resolverCompartida(hecha)
			}
			if p.activo.ID == c.cuaderno {
				p.reemplazar(p.vistaDe(hecha))
				p.Repintar()
			}
		case otraLeida:
			p.cerrarConflicto(c)
			c.otra, c.dialog = otra, nil
			p.abrirConflicto(c)
		default:
			p.fallo("note.saveFailed", err)
		}
	})
}

// adoptarLaOtra pone la versión del otro en la nota; lo de aquí se descarta, también lo
// que el editor tuviera abierto sin guardar. En el hilo de la interfaz.
func (p *Pantalla) adoptarLaOtra(c *conflictoAbierto) {
	p.descartarEdicion(c.id)
	p.versiones.olvidar(c.id)
	delete(p.aplazados, c.id)
	p.cerrarConflicto(c)
	if c.compartida {
		p.resolverCompartida(c.otra)
	}
	if p.activo.ID == c.cuaderno {
		p.reemplazar(p.vistaDe(c.otra))
		p.Repintar()
	}
}

// descartarEdicion cierra el editor de esa nota, si está abierto, sin mandar lo que no
// se hubiera guardado aún: lo que va a ocupar la nota es otra cosa (la versión del otro
// en un conflicto, una versión anterior del historial). Tampoco puede volver después, de lo
// que esperaba turno ni del borrador de este equipo. En el hilo de la interfaz.
func (p *Pantalla) descartarEdicion(id string) {
	defer func() {
		p.descartarCambios(id)
		p.descartarBorradores(id, p.activo.ID, func(borradorEdicion) bool { return true })
	}()
	if s := p.edicion; s != nil && s.nota == id {
		if s.reloj != nil {
			s.reloj.Stop()
		}
		s.html = s.guardado // que cerrar el editor no vuelva a mandar lo descartado
		s.borradorID, s.borrador, s.durable, s.esperaDurable = "", nil, nil, false
		s.bloqueoBorrador, s.errorBorrador = false, nil
		p.cerrarEditor()
	}
}

// guardarLasDos deja la versión del otro en la nota y crea otra con la de aquí. PRIMERO la
// copia: hasta que existe, lo de aquí no se suelta. `listo` corre si no ha salido.
func (p *Pantalla) guardarLasDos(c *conflictoAbierto, listo func()) {
	titulo := strings.TrimSpace(c.mia.Title)
	if titulo == "" {
		titulo = p.tr.T("note.untitled", nil)
	}
	tipo := c.mia.Kind
	if tipo != "todo" {
		tipo = "text"
	}
	in := api.NoteInput{
		Kind:    tipo,
		Title:   p.tr.T("conflict.copyTitle", i18n.Vars{"title": titulo}),
		Content: c.mia.Content,
		Data:    datosDeCopia(c.mia.Data),
	}
	p.iniciar(func() {
		copiada := false
		_ = p.crearEn(in, c.cuaderno, func() {
			copiada = true
			p.adoptarLaOtra(c)
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, p.tr.T("conflict.keptBoth", nil), ""))
		})
		p.enHilo(func() {
			if !copiada {
				listo()
			}
		})
	})
}
