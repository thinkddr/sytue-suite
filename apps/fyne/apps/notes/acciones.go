// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Paridad web: las escrituras de NotesApp.tsx —`crearNota`, `editarNota`, `moverNota`,
// `borrarNota`, `moverACuaderno`, `duplicarNota`, `guardarCuaderno`— y el menú «…» de
// NoteCard.tsx.
//
// # Cómo corren
//
// Cada escritura es una función que corre FUERA del hilo de la interfaz: lee el estado y
// pinta el cambio con `fyne.DoAndWait` —actualización OPTIMISTA, como la web: arrastrar
// una nota y verla volver medio segundo después es peor que no arrastrarla—, habla con
// el servicio, y deja el resultado con `enHilo`. Si el servicio dice que no, se vuelve a
// lo de antes y se avisa.
//
// Son funciones que corren en su rutina, y no manejadores del hilo de la interfaz, por
// el historial: la inversa de «crear» es «eliminar», y deshacer la llama desde la
// rutina que ya está hablando con el servicio.

// Parche es lo que cambia de una nota: el `ParcheDeNota` de la web. Un nil es «no lo
// toques».
type Parche struct {
	// Tipo convierte una línea de texto en tarea o al revés (convertir.go).
	Tipo      *string
	Titulo    *string
	Contenido *string
	Marcada   *bool
	// Cancelada cancela (true) o reactiva (false) una tarea. Cancelar la desmarca.
	Cancelada *bool
	Fijada    *bool
	Plegada   *bool
	Datos     json.RawMessage
	// Enlaces sustituye los `links[]` de la nota (nil: no se tocan). Al guardar el texto
	// van los enlaces a otras notas que hay en él, que es lo que alimenta «qué apunta
	// aquí» (`sincronizarEnlaces` de la web).
	Enlaces []api.NoteLink
}

// sobre devuelve la nota con el parche aplicado, sin tocar la de entrada.
func (pa Parche) sobre(n api.Note) api.Note {
	if pa.Tipo != nil {
		n.Kind = *pa.Tipo
	}
	if pa.Titulo != nil {
		n.Title = *pa.Titulo
	}
	if pa.Contenido != nil {
		n.Content = *pa.Contenido
	}
	if pa.Marcada != nil {
		n.Checked = *pa.Marcada
		if n.Checked {
			n.CancelledAt = nil
		}
	}
	if pa.Cancelada != nil {
		n.CancelledAt = nil
		if *pa.Cancelada {
			ahora := time.Now()
			n.CancelledAt, n.Checked = &ahora, false
		}
	}
	if pa.Fijada != nil {
		n.Pinned = *pa.Fijada
	}
	if pa.Plegada != nil {
		n.Collapsed = *pa.Plegada
	}
	if pa.Datos != nil {
		n.Data = pa.Datos
	}
	if pa.Enlaces != nil {
		n.Links = pa.Enlaces
	}
	return n
}

// previo es el parche que devuelve la nota a como estaba: lo que se registra para
// deshacer una edición.
func previo(n api.Note) Parche {
	enlaces := n.Links
	if enlaces == nil {
		enlaces = []api.NoteLink{}
	}
	return Parche{
		Titulo: &n.Title, Contenido: &n.Content, Marcada: &n.Checked, Cancelada: new(n.CancelledAt != nil),
		Fijada: &n.Pinned, Plegada: &n.Collapsed, Datos: n.Data, Enlaces: enlaces,
	}
}

// lanzar corre una escritura en su rutina. El error ya lo ha avisado ella misma
// (`fallo`); aquí solo se descarta, que es lo que el `void` hace en la web.

// errSinRed es el fallo de crear sin intentarlo: no hay red, o el cuaderno es un día
// que aún no existe. Con almacén, la nota va a la cola.
var errSinRed = errors.New("notes: sin conexión")

// nota es la del cuaderno abierto con ese ID.
func (p *Pantalla) nota(id string) (Nota, bool) {
	for _, n := range p.notas {
		if n.ID == id {
			return n, true
		}
	}
	return Nota{}, false
}

// ponerNotas cambia las notas del cuaderno abierto y mueve la fase entre «vacío» y
// «éxito», que es lo único que una escritura puede cambiar: crear la primera nota no es
// volver a cargar.
func (p *Pantalla) ponerNotas(ns []Nota) {
	p.notas = ns
	switch {
	case p.lienzo.Fase == Vacia && len(ns) > 0:
		p.lienzo.Fase = Exito
	case p.lienzo.Fase == Exito && len(ns) == 0:
		p.lienzo.Fase = Vacia
	}
}

// reemplazar pone la versión nueva de una nota en su sitio.
func (p *Pantalla) reemplazar(n Nota) {
	ns := slices.Clone(p.notas)
	for i := range ns {
		if ns[i].ID == n.ID {
			ns[i] = n
		}
	}
	p.notas = ns
}

// quitar saca una nota de la lista, si está.
func (p *Pantalla) quitar(id string) {
	p.ponerNotas(slices.DeleteFunc(slices.Clone(p.notas), func(n Nota) bool { return n.ID == id }))
	if p.lienzo.Seleccionada == id {
		p.lienzo.Seleccionada = ""
	}
}

// añadir mete una nota al final si no estaba ya: deshacer un borrado la devuelve con el
// mismo ID, y dos «rehacer» seguidos no la pueden duplicar. Solo si es del cuaderno
// abierto: el «Deshacer» de un aviso o Ctrl+Z pueden llegar con otro ya en pantalla, y
// la nota vuelve al suyo, no a este (en la web, `borrarNota` mira `activeId`).
func (p *Pantalla) añadir(n Nota) {
	if n.Cuaderno != "" && n.Cuaderno != p.activo.ID {
		return
	}
	if _, ya := p.nota(n.ID); !ya {
		p.ponerNotas(append(slices.Clone(p.notas), n))
	}
}

// fallo avisa de una escritura que no ha salido. En el hilo de la interfaz.
func (p *Pantalla) fallo(clave string, err error) {
	p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, p.tr.T(clave, nil), p.motivo(err)))
}

// puedeEscribir son las condiciones de TODA escritura: servicio, red y cuaderno abierto.
func (p *Pantalla) puedeEscribir() bool {
	return p.vigente() && !p.migrando && p.svc != nil && p.hayRed() && p.activo.ID != "" && !p.activo.Crudo.ReadOnly
}

// baseNueva completa una nota nueva como la web: en la siguiente columna y, en el lienzo
// libre, escalonada para que no se apile todo en la esquina superior izquierda. Lo que
// traiga `in` manda, que es el `...extras` de la web.
func baseNueva(in api.NoteInput, cuantas int) api.NoteInput {
	if in.Kind == "" {
		in.Kind = "text"
	}
	if in.Col == nil {
		in.Col = new(cuantas % NumColumnas)
	}
	paso := 24 + (cuantas%6)*PasoCascada
	if in.X == nil {
		in.X = new(paso)
	}
	if in.Y == nil {
		in.Y = new(paso)
	}
	return in
}

// alFinal pone la nota nueva detrás de todas las del cuaderno abierto, si se han leído. El
// servicio cuenta solo las de su columna, y en una lista ordenada a mano la nueva salía en medio.
func (p *Pantalla) alFinal(in api.NoteInput) api.NoteInput {
	if in.Position != nil || p.cuadernoLeido != p.activo.ID {
		return in
	}
	fin := 0
	for i := range p.notas {
		fin = max(fin, p.notas[i].Posicion)
	}
	in.Position = new(fin + 1)
	return in
}

// crear es el `crearNota` de la web: la nota nace en el cuaderno abierto, queda
// seleccionada y se puede deshacer.
func (p *Pantalla) crear(in api.NoteInput) error { return p.crearCon(in, nil) }

func (p *Pantalla) crearCon(in api.NoteInput, despues func()) error {
	return p.crearEn(in, "", despues)
}

func (p *Pantalla) crearEn(in api.NoteInput, cuaderno string, despues func()) error {
	return p.crearEnConOriginal(in, cuaderno, despues, "")
}

func (p *Pantalla) crearEnConOriginal(in api.NoteInput, cuaderno string, despues func(), original string) error {
	return p.crearNota(in, cuaderno, original, despues, nil)
}

// crearNota crea en el cuaderno abierto y se va a ella; con `aparte` se queda donde está y se
// la da a quien la pidió. Esa no espera en la cola sin red: quien la pide necesita su ID.
func (p *Pantalla) crearNota(in api.NoteInput, cuaderno, original string, despues func(), aparte func(Nota)) error {
	var c Cuaderno
	var fallo error
	var epoch uint64
	var generacion string
	listo := false
	p.enHiloEsperar(func() {
		// `creando` corta el doble clic: dos «Nueva nota» seguidos eran dos notas.
		if p.bloqueado && p.puedeEscribir() {
			// Escribir en un cuaderno cerrado pide antes su contraseña, como la web.
			p.desbloquear()
			return
		}
		if !p.puedeCapturar() || p.creando || cuaderno != "" && p.activo.ID != cuaderno {
			return
		}
		p.creando, c, listo = true, p.activo, true
		epoch, generacion = p.cryptoEpoch, p.generacionCrypto()
		in = p.alFinal(baseNueva(in, len(p.notas)))
		if fallo = p.cifrarConOriginal(&in, original); fallo != nil {
			p.creando, listo = false, false
			p.fallo("note.saveFailed", fallo)
		}
	})
	if !listo {
		return fallo
	}
	defer p.creandoAlgo()()
	// La nota lleva SIEMPRE un `client_id` NUEVO, haya almacén o no: si la red cae con la
	// petición ya enviada, el reintento de la cola no la duplica (cola.go); y una copia
	// (duplicar) no hereda el del original, que el servicio deduplicaría devolviendo el
	// original.
	in = in.ConClientID(nuevoClientID())
	var nueva api.Note
	var err error
	if !p.hayRed() || esProvisional(c.ID) {
		err = errSinRed
	} else {
		ctx, cancelar := p.ctx()
		defer cancelar()
		nueva, err = p.svc.CreateNote(ctx, c.ID, in)
	}
	p.enHilo(func() {
		if !p.cryptoVigente(epoch, generacion) {
			return
		}
		p.creando = false
		if p.Almacen != nil && esFalloDeRed(err) && aparte == nil {
			p.dejarEnCola(in, c, despues)
			return
		}
		if err != nil {
			p.fallo("note.saveFailed", err)
			return
		}
		if despues != nil {
			despues()
		}
		if p.activo.ID != c.ID {
			return // se ha cambiado de cuaderno mientras tanto: ya no se ve aquí
		}
		n := p.deNota(nueva)
		p.añadir(n)
		if aparte == nil {
			p.lienzo.Seleccionada, p.porVer = n.ID, n.ID
		}
		p.hist.Registrar(Accion{
			Etiqueta: p.tr.T("history.create", nil),
			Deshacer: func() error { return p.llamar(n.ID, p.svc.DeleteNote, func() { p.quitar(n.ID) }) },
			Rehacer:  func() error { return p.llamar(n.ID, p.svc.RestoreNote, func() { p.añadir(n) }) },
		}, "")
		p.Repintar()
		if aparte != nil {
			aparte(n)
			return
		}
		p.escribirSiVacia(n.ID)
	})
	return err
}

// dejarEnCola es crear sin red: a la cola, y fuera del campo como si hubiera salido.
func (p *Pantalla) dejarEnCola(in api.NoteInput, c Cuaderno, despues func()) {
	if err := p.encolar(in, c); err != nil {
		p.fallo("note.saveFailed", err)
		return
	}
	llamar0(despues)
	p.Repintar()
}

// llamar hace una llamada de un solo ID y, si sale, aplica el cambio en el hilo de la
// interfaz. Es lo que tienen en común las inversas de crear y de borrar.
func (p *Pantalla) llamar(id string, f func(context.Context, string) error, despues func()) error {
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := f(ctx, id); err != nil {
		return err
	}
	p.enHilo(func() { despues(); p.Repintar() })
	return nil
}

// editar es el `editarNota` de la web.
func (p *Pantalla) editar(id string, pa Parche, conHistorial bool) error {
	return p.editarCon(id, pa, conHistorial, "")
}

// editarCon es `editar` con la `fusion` del historial: los guardados de una misma sesión
// del editor son UN paso de deshacer, y deshacerlo devuelve la nota a como estaba antes
// de abrirla.
func (p *Pantalla) editarCon(id string, pa Parche, conHistorial bool, fusion string) error {
	ctx, cancel := p.ctx()
	defer cancel()
	_, err := p.editarConEntrada(ctx, id, pa, conHistorial, fusion)
	return err
}

func (p *Pantalla) editarConEntrada(ctx context.Context, id string, pa Parche, conHistorial bool, fusion string) (api.Note, error) {
	var g *cambioNota
	fallo := errNoSeGuarda
	//nolint:contextcheck // Rendering installs future actions that use the retained presenter lifetime.
	p.enHiloEsperar(func() {
		if ctx.Err() != nil || (autorizacion.RequestAuthorizationIntent(ctx) != nil && !p.suiteSigueVigente(ctx)) {
			fallo = autorizacion.ErrAuthorizationChanged
			return
		}
		g, fallo = p.pintarCambio(id, pa, nil)
		p.decirPorQueNo(fallo)
	})
	if errors.Is(fallo, errNoSeGuarda) {
		return api.Note{}, nil // no se puede cambiar, y ya se sabe por qué
	}
	if fallo != nil {
		return api.Note{}, fallo
	}
	hecha, err := p.mandarPintado(ctx, g, conHistorial, fusion)
	if errors.Is(err, errEnConflicto) || errors.Is(err, errDescartado) {
		return api.Note{}, nil // se pregunta, o ya se ha contestado
	}
	return hecha, err
}

// decirPorQueNo avisa de un cambio que no se ha podido ni pintar. Que el cuaderno no se deje
// escribir no se dice: sus botones ya están apagados.
func (p *Pantalla) decirPorQueNo(err error) {
	switch {
	case errors.Is(err, errProtegida):
		p.avisarProtegida()
	case err != nil && !errors.Is(err, errNoSeGuarda):
		p.fallo("note.saveFailed", err)
	}
}

// mandarPintado guarda un cambio que ya está en pantalla. Fuera del hilo.
func (p *Pantalla) mandarPintado(ctx context.Context, g *cambioNota, conHistorial bool, fusion string) (api.Note, error) {
	actualizada, otra, err := p.guardarAlTurno(ctx, g, func(ctx context.Context, in api.NoteInput) (api.Note, error) {
		return p.svc.UpdateNote(ctx, g.id, g.cuaderno, in)
	})
	return p.acabarGuardado(ctx, g, actualizada, otra, err, conHistorial, fusion)
}

// acabarGuardado deja en pantalla cómo ha ido y trae lo que el servicio haya cambiado de paso.
func (p *Pantalla) acabarGuardado(ctx context.Context, g *cambioNota, actualizada api.Note, otra *api.Note, err error, conHistorial bool, fusion string) (api.Note, error) {
	p.terminarCambio(ctx, g, actualizada, otra, err, conHistorial, fusion)
	if err != nil {
		return api.Note{}, err
	}
	if otra != nil {
		return api.Note{}, errEnConflicto
	}
	// Una tarea que repite, recién hecha (o deshecha): el servicio ha creado (o retirado)
	// la siguiente y le ha mudado los recordatorios, sean de quien sean. Se traen las dos
	// cosas, como la web.
	if actualizada.RepeatedInto != nil {
		p.releerNotas(ctx)
		p.cargarRecordatoriosConContexto(ctx)
	}
	return actualizada, nil
}

// baseEnClaro es la nota de la que parte una escritura: la del servicio, con el título y
// el cuerpo EN CLARO si estaba cifrada y se ha abierto (en `Crudo` viajan vacíos).
func baseEnClaro(n Nota) api.Note {
	b := n.Crudo
	if b.ContentCipher != "" && !n.Cifrada {
		b.Title, b.Content, b.Data, b.ContentCipher = n.Titulo, n.Contenido, n.Datos, ""
	}
	return b
}

// colocar es el `moverNota` de la web: cambia de sitio una nota DENTRO de su cuaderno
// —otra columna, otra posición, otro grupo—.
func (p *Pantalla) colocar(id string, pos api.NotePosition, conHistorial bool) error {
	return p.colocarVarias([]posicionNota{{id, pos}}, conHistorial)
}

type posicionNota struct {
	id  string
	pos api.NotePosition
}

func (p *Pantalla) ponerPosiciones(destinos []posicionNota) {
	for _, d := range destinos {
		n, ok := p.nota(d.id)
		if !ok {
			continue
		}
		n.X, n.Y, n.Col, n.Posicion = d.pos.X, d.pos.Y, d.pos.Col, d.pos.Position
		n.Grupo = ""
		if d.pos.GroupID != nil {
			n.Grupo = *d.pos.GroupID
		}
		n.Crudo = enPosicion(n.Crudo, d.pos)
		p.reemplazar(n)
	}
}

// colocarVarias pinta el gesto completo antes de hablar con la red. La API conserva
// una posición por nota; si alguna falla se revierten las ya escritas y la pantalla. Dos gestos
// seguidos se mandan uno detrás de otro: cruzados en la red, quedaría el primero.
func (p *Pantalla) colocarVarias(destinos []posicionNota, conHistorial bool) error {
	var (
		inversas []posicionNota
		c        string
		listo    bool
		epoch    uint64
		turno    *turno
	)
	p.enHiloEsperar(func() {
		if !p.puedeEscribir() || len(destinos) == 0 {
			return
		}
		for _, d := range destinos {
			n, ok := p.nota(d.id)
			if !ok {
				return
			}
			inversas = append(inversas, posicionNota{d.id, posicionDe(n.Crudo)})
		}
		c, listo, epoch = p.activo.ID, true, p.cryptoEpoch
		turno = p.colocaciones.pedirTurno("")
		p.apuntarMovimiento(destinos)
		p.ponerPosiciones(destinos)
		p.Repintar()
	})
	if !listo {
		return nil
	}
	defer turno.soltar()
	trabajo, _ := p.contextoTrabajo()
	if err := turno.esperar(trabajo); err != nil {
		return err
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	var err error
	for i, d := range destinos {
		if err = p.svc.MoveNote(ctx, d.id, d.pos); err != nil {
			err = errors.Join(err, p.restaurarPosiciones(inversas[:i+1]))
			break
		}
	}
	p.enHilo(func() {
		p.soltarMovimiento(destinos)
		aqui := p.activo.ID == c && p.cryptoEpoch == epoch
		if err != nil {
			if aqui {
				// Las que ha movido otro gesto desde entonces se quedan donde las dejó.
				p.ponerPosiciones(slices.DeleteFunc(slices.Clone(inversas), func(d posicionNota) bool {
					_, otro := p.enMovimiento[d.id]
					return otro
				}))
			}
			p.fallo("note.saveFailed", err)
			p.Repintar()
			return
		}
		if conHistorial && aqui {
			p.hist.Registrar(Accion{
				Etiqueta: p.tr.T("history.move", nil),
				Deshacer: func() error { return p.colocarVarias(inversas, false) },
				Rehacer:  func() error { return p.colocarVarias(destinos, false) },
			}, "")
			p.Repintar()
		}
	})
	return err
}

// apuntarMovimiento recuerda a dónde van las notas mientras se manda: la respuesta de un
// guardado, que trae la posición de antes, no las devuelve a su sitio (vistaDe).
func (p *Pantalla) apuntarMovimiento(destinos []posicionNota) {
	if p.enMovimiento == nil {
		p.enMovimiento = map[string]api.NotePosition{}
	}
	for _, d := range destinos {
		p.enMovimiento[d.id] = d.pos
	}
}

func (p *Pantalla) soltarMovimiento(destinos []posicionNota) {
	for _, d := range destinos {
		if p.enMovimiento[d.id] == d.pos {
			delete(p.enMovimiento, d.id)
		}
	}
}

func (p *Pantalla) restaurarPosiciones(inversas []posicionNota) error {
	// El plazo de la petición que falló puede haberse agotado. Restaurar usa otro,
	// e incluye la escritura cuyo resultado pudo perderse tras llegar al servidor.
	ctx, cancelar := p.ctx()
	defer cancelar()
	var err error
	for _, inversa := range slices.Backward(inversas) {
		err = errors.Join(err, p.svc.MoveNote(ctx, inversa.id, inversa.pos))
	}
	return err
}

// posicionDe es dónde está una nota ahora, como punto de partida de un movimiento.
func posicionDe(n api.Note) api.NotePosition {
	return api.NotePosition{X: n.X, Y: n.Y, Col: n.Col, Position: n.Position, GroupID: n.GroupID}
}

func enPosicion(n api.Note, pos api.NotePosition) api.Note {
	n.X, n.Y, n.Col, n.Position, n.GroupID = pos.X, pos.Y, pos.Col, pos.Position, pos.GroupID
	return n
}

// borrar es el `borrarNota` de la web: a la papelera, y deshacer la saca de ella con el
// mismo ID y en el mismo sitio.
func (p *Pantalla) borrar(id string, conHistorial bool) error {
	var (
		n     Nota
		antes []Nota
		c     string
		t     *turno
	)
	p.enHiloEsperar(func() {
		var ok bool
		if n, ok = p.nota(id); !ok || !p.puedeEscribir() {
			return
		}
		if n.Protegida() {
			p.avisarProtegida()
			return
		}
		// Lo que se estaba escribiendo se va con ella a la papelera, y vuelve con ella.
		if !p.soltarEditorDe(map[string]bool{id: true}) {
			return
		}
		n, _ = p.nota(id)
		antes, c, t = p.notas, p.activo.ID, p.versiones.pedirTurno(id)
		p.quitar(id)
		p.Repintar()
	})
	if t == nil {
		return nil
	}
	defer t.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	err := t.esperar(ctx) // detrás de lo que falte por guardar
	if err == nil {
		err = p.svc.DeleteNote(ctx, id)
	}
	p.enHilo(func() {
		if p.activo.ID != c {
			if err != nil {
				p.fallo("note.saveFailed", err)
			}
			return
		}
		if err != nil {
			p.reponer(antes, map[string]bool{id: true})
			p.fallo("note.saveFailed", err)
			p.Repintar()
			return
		}
		if conHistorial {
			paso := p.hist.Registrar(Accion{
				Etiqueta: p.tr.T("history.delete", nil),
				Deshacer: func() error { return p.llamar(id, p.svc.RestoreNote, func() { p.añadir(n) }) },
				Rehacer:  func() error { return p.borrar(id, false) },
			}, "")
			p.avisarConDeshacer(p.tr.T("note.trashed", nil), paso)
			p.Repintar()
		}
	})
	return err
}

// soltarEditorDe cierra el editor si lo abierto es una de esas notas, y lo guarda. Falso si no
// se puede soltar: lo escrito no ha llegado ni a su diario.
func (p *Pantalla) soltarEditorDe(cuales map[string]bool) bool {
	if p.edicion != nil && cuales[p.edicion.nota] {
		p.cerrarEditor()
		return p.edicion == nil
	}
	return true
}

// reponer devuelve a su sitio las notas `cuales` que se habían quitado: detrás de la que
// tenían delante en `antes`. Las demás se quedan como estén AHORA.
func (p *Pantalla) reponer(antes []Nota, cuales map[string]bool) {
	ns := slices.Clone(p.notas)
	donde := func(id string) int { return slices.IndexFunc(ns, func(n Nota) bool { return n.ID == id }) }
	sitio := 0
	for _, n := range antes {
		if i := donde(n.ID); i >= 0 {
			sitio = i + 1
		} else if cuales[n.ID] {
			ns = slices.Insert(ns, sitio, n)
			sitio++
		}
	}
	p.ponerNotas(ns)
}

// familia son la nota y todo lo agrupado bajo ella, a cualquier nivel: lo que viaja
// junto al cambiar de cuaderno.
func familia(notas []Nota, raiz string) map[string]bool {
	f := map[string]bool{raiz: true}
	for cambio := true; cambio; {
		cambio = false
		for _, n := range notas {
			if n.Grupo != "" && f[n.Grupo] && !f[n.ID] {
				f[n.ID], cambio = true, true
			}
		}
	}
	return f
}

// moverACuaderno es el `moverACuaderno` de la web: la nota y sus agrupadas desaparecen
// de aquí en el acto y el servidor las coloca al final del destino.
func (p *Pantalla) moverACuaderno(id string, destino Cuaderno, conHistorial bool) error {
	var (
		origen Cuaderno
		antes  []Nota
		fam    map[string]bool
		turnos turnosDeNotas
	)
	p.enHiloEsperar(func() {
		if _, ok := p.nota(id); !ok || !p.puedeEscribir() {
			return
		}
		fam = familia(p.notas, id)
		if !p.soltarEditorDe(fam) {
			return
		}
		origen, antes = p.activo, p.notas
		// Detrás de lo que falte por guardar: un guardado dice de qué cuaderno es la nota, y
		// llegando después del traslado la devolvía al de antes.
		turnos = p.versiones.pedirTurnos(fam)
		p.ponerNotas(slices.DeleteFunc(slices.Clone(p.notas), func(n Nota) bool { return fam[n.ID] }))
		p.contar(origen.ID, -len(fam))
		p.contar(destino.ID, len(fam))
		p.Repintar()
	})
	if len(turnos) == 0 {
		return nil
	}
	defer turnos.soltar()
	ctx, cancelar := p.ctx()
	defer cancelar()
	err := turnos.esperar(ctx)
	if err == nil {
		err = p.svc.MoveNoteToNotebook(ctx, id, destino.ID)
	}
	p.enHilo(func() {
		if err != nil {
			if p.activo.ID == origen.ID {
				p.reponer(antes, fam)
			}
			p.contar(origen.ID, len(fam))
			p.contar(destino.ID, -len(fam))
			p.fallo("move.failed", err)
			p.Repintar()
			return
		}
		hecho := p.tr.T("move.done", i18n.Vars{"name": destino.Titulo})
		if !conHistorial {
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, hecho, ""))
		} else {
			paso := p.hist.Registrar(Accion{
				Etiqueta: p.tr.T("history.move", nil),
				Deshacer: func() error { return p.devolver(id, origen.ID, antes, fam) },
				Rehacer:  func() error { return p.moverACuaderno(id, destino, false) },
			}, "")
			p.avisarConDeshacer(hecho, paso)
		}
		p.Repintar()
	})
	return err
}

// devolver deshace un traslado: la nota vuelve a su cuaderno, con las suyas.
func (p *Pantalla) devolver(id, origen string, antes []Nota, fam map[string]bool) error {
	return p.llamar(id, func(ctx context.Context, id string) error {
		return p.svc.MoveNoteToNotebook(ctx, id, origen)
	}, func() {
		if p.activo.ID != origen {
			return
		}
		for _, n := range antes {
			if fam[n.ID] {
				p.añadir(n)
			}
		}
	})
}

// apuntarCuenta deja en el árbol las notas que tiene el cuaderno abierto, si se han leído: al
// abrir otro enseña esas y no las que dijo el servidor al cargar la lista.
func (p *Pantalla) apuntarCuenta() {
	if i := slices.IndexFunc(p.cuadernos, func(c Cuaderno) bool { return c.ID == p.activo.ID }); i >= 0 && p.cuadernoLeido == p.activo.ID {
		p.cuadernos[i].Notas = len(p.notas)
	}
}

// contar suma al contador de un cuaderno del árbol. El del abierto se deriva de las
// notas cargadas (`Lateral.cuantas`); este es el de los demás.
func (p *Pantalla) contar(id string, delta int) {
	for i := range p.cuadernos {
		if p.cuadernos[i].ID == id {
			p.cuadernos[i].Notas = max(0, p.cuadernos[i].Notas+delta)
		}
	}
}

// duplicar es el `duplicarNota` de la web: una copia al lado, con sus datos y enlaces.
func (p *Pantalla) duplicar(n Nota) error {
	c := baseEnClaro(n)
	// La copia se hace para cambiarla: no nace protegida, ni es otra plantilla.
	datos, err := sinMarcas(c.Data)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return err
	}
	return p.crearEnConOriginal(api.NoteInput{
		Kind: c.Kind, Title: c.Title, Content: c.Content, Data: datos, Links: c.Links,
		Col: new(c.Col), X: new(c.X + 20), Y: new(c.Y + 20),
	}, "", nil, n.Crudo.ContentCipher)
}

// nuevaDentro crea una nota agrupada bajo otra (`tree.newInside`).
func (p *Pantalla) nuevaDentro(padre Nota) error {
	return p.crear(api.NoteInput{Kind: "text", GroupID: new(padre.ID)})
}

// sacar saca una nota de su grupo sin moverla de sitio (`tree.unnest`).
func (p *Pantalla) sacar(n Nota) error {
	pos := posicionDe(n.Crudo)
	pos.GroupID = nil
	return p.colocar(n.ID, pos, true)
}

// menuNota es el «…» de una nota, con las entradas, el orden y las secciones de
// NoteCard.tsx; con `enArbol`, el de la fila de NoteTree.tsx, que es el mismo con
// «Renombrar» en su clave del árbol, sin convertir y sin adjuntar.
//
// Tres secciones separadas por una raya y el borrado aparte: lo de cada día arriba
// (fijar, recordar, la tarea y las etiquetas), organizar en medio (renombrar, duplicar,
// colgar, mover y el icono) y lo que sale de la nota al final (calendario, compartir,
// exportar, adjuntar, información y copiar). Veinte entradas seguidas no se leían.
//
//nolint:gocognit,gocyclo // Las entradas del menú en el orden de NoteCard.tsx y NoteTree.tsx, cada una con su condición.
func (p *Pantalla) menuNota(n Nota, enArbol bool) *ui.Menu {
	t := p.tr.T
	var el []fyne.CanvasObject
	enSeccion := 0
	poner := func(e *ui.ElementoMenu) *ui.ElementoMenu {
		el = append(el, e)
		enSeccion++
		return e
	}
	entrada := func(clave string, f func()) *ui.ElementoMenu {
		return poner(ui.NuevoElementoMenu(t(clave, nil), iconos.Ninguno, f))
	}
	// cortar cierra la sección con su raya; una sección sin nada no deja dos seguidas.
	cortar := func() {
		if enSeccion > 0 {
			el = append(el, ui.NuevoSeparadorMenu())
		}
		enSeccion = 0
	}

	// Lo de cada día.
	fijar := "note.pin"
	if n.Fijada {
		fijar = "note.unpin"
	}
	entrada(fijar, func() { p.lanzar(func() error { return p.editar(n.ID, Parche{Fijada: new(!n.Fijada)}, true) }) })
	if p.hayRed() && p.svc != nil {
		entrada("reminder.set", func() { p.dialogoRecordatorio(n) })
	}
	p.entradasDeTarea(n, enArbol, func(clave string, f func()) { entrada(clave, f) })
	entrada("tags.apply", func() { p.aplicarEtiquetas(n) })
	cortar()

	// Organizar.
	// Una protegida no cambia de nombre ni de icono, ni se borra, hasta quitárselo (marcas.go).
	protegida := n.Protegida()
	if enArbol {
		entrada("tree.rename", func() { p.renombrarEnArbol(n) }).Inerte = protegida
	} else if !protegida {
		entrada("note.rename", func() { p.renombrar(n) })
	}
	// Duplicar y crear dentro escriben TEXTO, y en un cuaderno cifrado y cerrado no
	// hay con qué cifrarlo: la web pide la contraseña, y aquí no se puede abrir.
	entrada("note.duplicate", func() { p.lanzar(func() error { return p.duplicar(n) }) }).Inerte = p.bloqueado
	entrada("tree.newInside", func() { p.lanzar(func() error { return p.nuevaDentro(n) }) }).Inerte = p.bloqueado
	if n.Grupo != "" {
		entrada("tree.unnest", func() { p.lanzar(func() error { return p.sacar(n) }) })
	}
	// Mover y exportar no se ofrecen en un cuaderno cifrado —la clave no viaja al
	// destino ni al fichero— ni, mover, si no hay otro cuaderno al que ir.
	if !p.activo.Cifrado && len(p.cuadernos) > 1 {
		entrada("note.moveTo", func() { p.dialogoMover(n) })
	}
	if !protegida {
		entrada("note.setIcon", func() { p.dialogoIcono(n) })
	}
	if !enArbol {
		p.entradasDeMarcas(n, entrada)
	}
	if p.puedeDividir(n) {
		entrada("note.split", func() { p.dividir(n) })
	}
	if p.puedePasarCasillas(n) {
		entrada("note.boxesToTasks", func() { p.pasarCasillas(n) })
	}
	cortar()

	// Lo que sale de la nota. «Añadir al calendario», como NoteCard.tsx: fuera de un
	// cifrado, con escritura y con Calendar a mano.
	if p.permiteEnviarContenidoExterno(p.activo.ID, n) && p.puedeEscribir() && p.Suite != nil && p.Suite.Calendar != nil {
		entrada("event.create", func() { p.crearEvento(n) })
	} else if p.CrearEventoFuera != nil && p.permiteEnviarContenidoExterno(p.activo.ID, n) {
		entrada("event.create", func() { p.crearEventoFuera(n) })
	}
	if p.puedeCompartirNota(n) {
		entrada("sharePeople.open", func() { p.compartirNota(n) })
	}
	// «Compartir en Rooms», tras compartir con personas y antes de exportar, si hay con
	// qué (suite.go).
	if p.permiteEnviarContenidoExterno(p.activo.ID, n) && p.ofreceCompartir() {
		entrada("share.toRoom", func() { p.compartirEnSala(n) })
	}
	if !p.activo.Cifrado {
		entrada("note.export", func() { p.dialogoExportarNota(n) })
	}
	if !enArbol && !protegida {
		entrada("note.attach", func() { p.adjuntar(n) })
	}
	// «Volver a cargar la imagen» (Sytue Office, imagen_url.go): la de una dirección que
	// ya está dentro, por si ha cambiado en su sitio. Mientras baja, no se repite.
	if p.puedeRecargarImagen(n) {
		poner(ui.NuevoElementoMenu(textoImagenURL(p.tr.Locale(), "recargar"), iconos.Ninguno, func() { p.recargarImagenRemota(n) })).Inerte = p.bajandoImagen[n.ID]
	}
	entrada("note.info", func() { p.dialogoInformacion(n) })
	// Copiar sin abrir nada, tras «Información» como en NoteCard.tsx: el ENLACE a la
	// nota (solo ids, el de la búsqueda de la suite) y su TEXTO, para pegarlo fuera. El
	// texto, solo con la nota legible.
	if enlace := p.enlaceANota(p.activo.ID, n.ID); enlace != "" {
		entrada("note.copyLink", func() { p.copiarNota(enlace, "note.linkCopied") })
	}
	if !p.bloqueado {
		entrada("note.copyText", func() { p.copiarNota(TextoParaCopiar(n), "note.textCopied") })
		if !enArbol {
			entrada("note.copyMarkdown", func() { p.copiarNota(MarkdownParaCopiar(n), "note.markdownCopied") })
		}
	}
	// «Historial de versiones», como en NoteCard.tsx y NoteTree.tsx: detrás de copiar y
	// solo a quien puede escribir, que volver a una versión es guardar. En la bóveda no
	// hay historial que pedir (versiones.go).
	if p.svc.ConVersiones() && p.puedeEscribir() && !protegida {
		entrada("note.versions", func() { p.dialogoVersiones(n) })
	}
	entrada("backlinks.title", func() { p.dialogoRetroenlaces(n) })
	cortar()

	borrar := entrada("note.delete", func() { p.lanzar(func() error { return p.borrar(n.ID, true) }) })
	borrar.Peligro, borrar.Inerte = true, protegida

	m := ui.NuevoMenu(el...)
	m.Rotulo = t("common.more", nil)
	return m
}

// entradasDeMarcas son las que cambian algo de `data`: proteger, guardar como plantilla y el
// ancho de lectura, como en NoteCard.tsx; la fila del árbol no las lleva. Una nota cerrada no se
// puede reescribir sin la clave.
func (p *Pantalla) entradasDeMarcas(n Nota, entrada func(clave string, f func()) *ui.ElementoMenu) {
	elegir := func(puesta bool, si, no string) string {
		if puesta {
			return si
		}
		return no
	}
	cerrada := p.bloqueado || n.Cifrada
	if !cerrada {
		entrada(elegir(n.Protegida(), "note.unprotect", "note.protect"),
			func() { p.lanzar(func() error { return p.alternarMarca(n.ID, claveProtegida) }) })
		if n.Tipo == "text" {
			entrada(elegir(marcada(n.Datos, clavePlantilla), "template.unsave", "template.save"), func() { p.alternarPlantilla(n) })
		}
	}
	// Solo en la HOJA del árbol (`hoja` de NoteCard.tsx): una tarjeta o una línea del diario
	// ya tienen su ancho.
	if p.lienzo.Llenar {
		entrada(elegir(anchoLectura(n.Datos), "note.fullWidth", "note.readingWidth"),
			func() { p.lanzar(func() error { return p.alternarAnchoLectura(n.ID) }) }).Inerte = cerrada
	}
}

// entradasDeTarea son las del «…» que van con el tipo: posponer y cancelar (o reactivar)
// una tarea y, justo detrás, «Convertir en tarea» o «Convertir en texto», como en
// NoteCard.tsx. La fila del árbol (NoteTree.tsx) no convierte.
func (p *Pantalla) entradasDeTarea(n Nota, enArbol bool, entrada func(clave string, f func())) {
	if n.Tipo == "todo" {
		if !n.Terminada() && !p.activo.Cifrado {
			entrada("task.postpone", func() { p.dialogoPosponer(n.Crudo) })
		}
		cancelar := "task.cancel"
		if n.Cancelada {
			cancelar = "task.reopen"
		}
		entrada(cancelar, func() {
			p.lanzar(func() error { return p.editar(n.ID, Parche{Cancelada: new(!n.Cancelada)}, true) })
		})
	}
	if !enArbol && p.puedeConvertir(n) {
		convertir := "note.toTodo"
		if n.Tipo == "todo" {
			convertir = "note.toText"
		}
		entrada(convertir, func() { p.convertir(n.ID) })
	}
}

// renombrar abre el campo del título en la tarjeta: Intro o salir guardan, Escape
// descarta. Un título vacío SÍ vale aquí —es quitarlo—, como en la web.
func (p *Pantalla) renombrar(n Nota) {
	c := NuevoCampoEnLinea(n.Titulo, p.tr.T("note.titlePlaceholder", nil), PYCampoTarjeta, "surface", TopeTitulo)
	cerrar := func() {
		p.lienzo.Renombrando, p.lienzo.CampoTitulo = "", nil
		p.Repintar()
	}
	c.AlConfirmar = func(s string) {
		nuevo := strings.TrimSpace(s)
		cerrar()
		if nuevo != n.Titulo {
			p.lanzar(func() error { return p.editar(n.ID, Parche{Titulo: &nuevo}, true) })
		}
	}
	c.AlCancelar = cerrar
	p.lienzo.Renombrando, p.lienzo.CampoTitulo = n.ID, c
	p.Repintar()
	p.enfocar(c.Editor())
}

// renombrarEnArbol es lo mismo en la fila del árbol, donde el campo trae el rótulo que
// se ve —«Nueva nota» si no tiene— todo marcado, y un título en blanco NO se guarda: la
// fila volvería a decir «Nueva nota» y parecería que se ha perdido.
func (p *Pantalla) renombrarEnArbol(n Nota) {
	actual := n.Titulo
	if actual == "" {
		actual = p.tr.T("note.new", nil)
	}
	c := NuevoCampoEnLinea(actual, "", PYCampoArbol, "bg", 0)
	cerrar := func() {
		p.arbol.Renombrando, p.arbol.Campo = "", nil
		p.Repintar()
	}
	c.AlConfirmar = func(s string) {
		nuevo := strings.TrimSpace(s)
		cerrar()
		if nuevo != "" && nuevo != actual {
			p.lanzar(func() error { return p.editar(n.ID, Parche{Titulo: &nuevo}, true) })
		}
	}
	c.AlCancelar = cerrar
	p.arbol.Renombrando, p.arbol.Campo = n.ID, c
	p.Repintar()
	p.enfocar(c.Editor())
	c.SeleccionarTodo()
}

// enfocar da el foco a algo de la ventana, si la hay.
func (p *Pantalla) enfocar(f fyne.Focusable) {
	if p.win != nil {
		p.win.Canvas().Focus(f)
	}
}

// exportar baja el cuaderno —o una nota, con `nota`— en un formato.
//
// En la web es navegar a la URL: el navegador deja el fichero en Descargas. Aquí es lo
// mismo con `ficheros`, que sabe cuál es la carpeta de descargas de cada sistema y no
// pisa lo que ya haya. Ver el PDF lo abre con la aplicación del sistema, que es el
// proceso aparte que en la web es el visor del navegador.
func (p *Pantalla) exportar(cuaderno, nota, formato string, ver bool) {
	if p.svc == nil || cuaderno == "" {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	cuerpo, nombre, err := p.svc.ExportNotebook(ctx, cuaderno, nota, formato)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), Motivo(err))
		return
	}
	defer func() { _ = cuerpo.Close() }()
	if !ver {
		p.descargar(nombre, cuerpo)
		return
	}
	// Carpeta NUEVA y solo de quien la crea: con un nombre fijo en el /tmp compartido,
	// otra cuenta del equipo la preparaba antes y leía lo exportado (NAT-13).
	dir, err := os.MkdirTemp("", "sytue-notepads-")
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), "")
		return
	}
	ruta, err := ficheros.Guardar(dir, nombre, cuerpo)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), "")
		return
	}
	// ponytail: en móvil `ficheros.Abrir` no está (ErrNoDisponible) y el PDF se queda en
	// la carpeta temporal; toca el visor del sistema de cada móvil.
	_ = ficheros.Abrir(ruta)
}

// descargar deja un fichero en la carpeta de descargas, sin pisar nada, y dice cómo ha
// quedado: es lo que el navegador hace con una descarga.
func (p *Pantalla) descargar(nombre string, cuerpo io.Reader) {
	carpeta, err := ficheros.Carpeta()
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), "")
		return
	}
	ruta, err := ficheros.Guardar(carpeta, nombre, cuerpo)
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), "")
		return
	}
	if ui.EsMovil() { // en el teléfono se comparte, y no hay fichero que abrir
		p.avisar(ui.AvisoExito, filepath.Base(ruta), "")
		return
	}
	p.enHilo(func() {
		p.avisarConAccion(p.tr.T("file.downloaded", i18n.Vars{"name": filepath.Base(ruta)}), "common.open", func() {
			p.iniciar(func() {
				if ficheros.Abrir(ruta) != nil {
					p.avisar(ui.AvisoPeligro, p.tr.T("error.loadFailed", nil), "")
				}
			})
		})
	})
}

// guardarCuaderno es el `guardarCuaderno` de la web: crea (`id` vacío) o cambia, vuelve
// a cargar el árbol y abre el cuaderno guardado.
func (p *Pantalla) guardarCuaderno(id string, in api.NotebookInput) (Cuaderno, error) {
	return p.guardarCuadernoCon(id, in, "note.saveFailed", true)
}

// guardarCuadernoCon es guardarCuaderno con la clave del aviso si falla: «Mover
// cuaderno a…» dice `move.failed`, como en la web, y no «no se ha podido guardar».
//
// `abrir` es si el guardado, cuando NO es el abierto, pasa a serlo. Mover no abre: desde
// el «…» del árbol se mueve uno que no está abierto, y la web (`aplicarPlanDeCuadernos`)
// solo recoloca el árbol y deja abierto el que estaba.
func (p *Pantalla) guardarCuadernoCon(id string, in api.NotebookInput, fallo string, abrir bool) (Cuaderno, error) {
	if p.svc == nil || !p.hayRed() {
		return Cuaderno{}, nil
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	var (
		nb  api.Notebook
		err error
	)
	if id == "" {
		nb, err = p.svc.CreateNotebook(ctx, in)
	} else {
		nb, err = p.svc.UpdateNotebook(ctx, id, in)
	}
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T(fallo, nil), p.motivo(err))
		return Cuaderno{}, err
	}
	c := DeCuaderno(nb)
	p.enHilo(func() {
		if c.ID == p.activo.ID {
			// El MISMO cuaderno: se cambian sus ajustes sin volver a cargar sus notas,
			// que es lo que hace la web (su efecto de carga mira `activo.id`).
			cambia := c.Cifrado != p.activo.Cifrado || !bytes.Equal(c.Crudo.Crypto, p.activo.Crudo.Crypto)
			p.activo = c
			if cambia {
				p.cifradoCambiado()
			}
			p.Repintar()
			return
		}
		if abrir {
			p.abrirCuaderno(c)
		}
	})
	p.cargarCuadernos()
	return c, nil
}

// borrarCuaderno manda el cuaderno y su rama a la papelera, y abre el primero que quede.
func (p *Pantalla) borrarCuaderno(c Cuaderno) {
	if p.svc == nil || !p.hayRed() {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	if err := p.svc.DeleteNotebook(ctx, c.ID); err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), p.motivo(err))
		return
	}
	var ids map[string]bool
	p.enHiloEsperar(func() {
		ids = ramaDe(p.cuadernos, c.ID)
		if p.eliminados == nil {
			p.eliminados = map[string]bool{}
		}
		for id := range ids {
			p.eliminados[id] = true
		}
		p.olvidarRama(ids)
		p.cuadernos = slices.DeleteFunc(slices.Clone(p.cuadernos), func(x Cuaderno) bool { return ids[x.ID] })
		if ids[p.activo.ID] {
			p.olvidarClaveActiva()
			if p.edicion != nil {
				p.descartarEdicion(p.edicion.nota) // se ha ido con el cuaderno: no hay dónde guardarlo
			}
			p.activo, p.notas, p.lienzo.Seleccionada = Cuaderno{}, nil, ""
		}
		p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito,
			p.tr.T("notebook.deleted", i18n.Vars{"title": cmp.Or(c.Titulo, p.tr.T("notebook.untitled", nil))}), ""))
	})
	for id := range ids {
		p.olvidarRecordada(id)
	}
	p.cargarCuadernos()
}

// deshacer y rehacer son los botones de la barra y Ctrl+Z / Ctrl+Mayús+Z.
func (p *Pantalla) deshacer() { p.historia(p.hist.Deshacer, "history.undone") }
func (p *Pantalla) rehacer()  { p.historia(p.hist.Rehacer, "history.redone") }

// avisarConDeshacer es el aviso de éxito con «Deshacer», que deshace ESE paso del
// historial (Historial.DeshacerEsta) y no el último: entre el aviso y la pulsación puede
// haber pasado otra cosa.
func (p *Pantalla) avisarConDeshacer(titulo string, paso uint64) {
	p.avisarConAccion(titulo, "history.undo", func() {
		p.iniciar(func() {
			p.historia(func() (string, error) { return p.hist.DeshacerEsta(paso) }, "history.undone")
		})
	})
}

// avisarConAccion es un aviso de éxito con su botón: «Deshacer» de lo que no es del cuaderno
// abierto —y por eso no entra en el historial—, o «Abrir» donde ha caído algo.
func (p *Pantalla) avisarConAccion(titulo, rotulo string, f func()) {
	a := ui.NuevoAviso(ui.AvisoExito, titulo, "")
	a.RotuloAccion, a.AlPulsarAccion = p.tr.T(rotulo, nil), f
	p.avisos.Notificar(a)
}

func (p *Pantalla) historia(f func() (string, error), hecho string) {
	etiqueta, err := f()
	p.enHilo(func() {
		switch {
		case err != nil:
			p.fallo("note.saveFailed", err)
		case etiqueta != "":
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito,
				p.tr.T(hecho, i18n.Vars{"action": etiqueta}), ""))
		}
		p.Repintar()
	})
}
