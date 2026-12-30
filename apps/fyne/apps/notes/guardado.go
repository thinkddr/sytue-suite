// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

// El guardado de una nota, de pintarse a confirmarse.
//
// El PUT del servicio sustituye la nota ENTERA y la pantalla cambia antes de que conteste.
// Con dos cambios de la misma nota cruzados —el título y, sin esperar, el texto; un
// autoguardado y una chincheta— las dos cosas juntas pierden el primero: el segundo PUT
// lleva la nota de antes del primero. Por eso:
//
//   - Cada cambio pintado se apunta (`Pantalla.cambios`) hasta que el servicio lo confirma,
//     y lo que se ve es siempre la nota del servicio con los suyos encima.
//   - Los guardados de una nota salen de uno en uno, en el orden en que se pintaron
//     (`turno`), y el cuerpo de cada uno se compone CUANDO LE TOCA, sobre la última versión.
//   - Uno que falla se quita él solo: lo de las demás notas, y lo de esta que va detrás, se
//     queda. Su TEXTO no se quita: el aviso dice «tu texto sigue aquí», y sigue; sale con el
//     siguiente cambio, al releer el cuaderno o al volver la red.
//
// Todo lo de `Pantalla.cambios` es del hilo de la interfaz.

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

var (
	// errNoSeGuarda es un cambio que no se ha llegado a pintar porque el cuaderno no se deja
	// escribir. Lo que se escribía no se puede dar por guardado.
	errNoSeGuarda = errors.New("notes: la nota no admite el cambio")
	// errNotaFuera es lo mismo cuando la nota no está en pantalla.
	errNotaFuera = errors.Join(errNoSeGuarda, errors.New("notes: la nota no está en pantalla"))
	// errProtegida es lo mismo por la protección de la nota: hay que decirlo.
	errProtegida = errors.Join(errNoSeGuarda, errors.New("notes: la nota está protegida"))
	// errDescartado es un guardado que esperaba su turno y ya no hace falta: se ha elegido
	// la versión del otro.
	errDescartado = errors.New("notes: el cambio se ha descartado")
	// errEnConflicto es un guardado que espera a que se decida entre dos versiones.
	errEnConflicto = errors.New("notes: hay otra versión de la nota")
)

// cambioNota es un cambio pintado que el servicio aún no ha confirmado.
type cambioNota struct {
	id, cuaderno string
	pa           Parche
	// n es la nota como estaba en pantalla antes del cambio; antes, la misma en claro y con
	// lo que ya tenía pendiente, que es a donde vuelve «Deshacer»; mia, con el cambio.
	n          Nota
	antes, mia api.Note
	// de es la versión del servicio sobre la que se editó. Con solo su fecha —un borrador de
	// otra sesión— no se sabe qué decía.
	de api.Note
	// in es el cuerpo como quedaba al pintar: vale si, cuando le toca, el cuaderno cifrado ya
	// se ha cerrado y no se puede volver a componer.
	in         api.NoteInput
	cifrada    bool
	epoch      uint64
	generacion string
	turno      *turno
	// fallido: no ha llegado, y lo que queda en `pa` se sigue viendo. suelto: ya no está en
	// la lista, y si le toca sale con `in`. descartado: ya no tiene que salir.
	fallido, suelto, descartado bool
	// enDiario: el texto está en el diario cifrado del equipo; cerrar la app no lo pierde.
	enDiario bool
	// callado: lo manda la ronda de cada 30 s, y un fallo suyo no se avisa cada vez.
	callado bool
	// borrador es de qué borrador del equipo sale, y revision, la que se ha pintado.
	borrador, revision string
	// hecho se cierra al terminar, bien o mal.
	hecho chan struct{}
}

// soloTexto es lo del parche que no se pierde si el guardado falla: lo que se ha escrito.
// Las marcas vuelven a como estaban, como en la web.
func (pa Parche) soloTexto() Parche {
	return Parche{Titulo: pa.Titulo, Contenido: pa.Contenido, Datos: pa.Datos, Enlaces: pa.Enlaces}
}

// escribe dice si el parche cambia lo que la nota dice, y no solo sus marcas.
func (pa Parche) escribe() bool {
	return pa.Titulo != nil || pa.Contenido != nil || pa.Datos != nil
}

// mas es el parche con otro encima.
func (pa Parche) mas(q Parche) Parche {
	for _, x := range []struct{ a, b **string }{{&pa.Tipo, &q.Tipo}, {&pa.Titulo, &q.Titulo}, {&pa.Contenido, &q.Contenido}} {
		if *x.b != nil {
			*x.a = *x.b
		}
	}
	for _, x := range []struct{ a, b **bool }{{&pa.Marcada, &q.Marcada}, {&pa.Cancelada, &q.Cancelada}, {&pa.Fijada, &q.Fijada}, {&pa.Plegada, &q.Plegada}} {
		if *x.b != nil {
			*x.a = *x.b
		}
	}
	if q.Datos != nil {
		pa.Datos = q.Datos
	}
	if q.Enlaces != nil {
		pa.Enlaces = q.Enlaces
	}
	return pa
}

// editable es la nota de la que parte una escritura: en claro y con lo que aún no se ha
// confirmado encima.
func (p *Pantalla) editable(n Nota) api.Note {
	m := baseEnClaro(n)
	for _, c := range p.cambios[n.ID] {
		m = c.pa.sobre(m)
	}
	return m
}

// vistaDe es la nota del servicio como se ve: con lo que aún no se ha confirmado encima, y
// en su sitio nuevo si se está moviendo.
func (p *Pantalla) vistaDe(n api.Note) Nota {
	if pos, ok := p.enMovimiento[n.ID]; ok {
		n = enPosicion(n, pos)
	}
	base := p.deNota(n)
	if len(p.cambios[n.ID]) == 0 {
		return base
	}
	o := DeNota(p.editable(base))
	o.Crudo, o.porMigrar = n, base.porMigrar
	return o
}

// vistasDe es el cuaderno recién leído. Una lectura que salió antes de un guardado trae la
// nota de antes: manda la que devolvió el guardado.
func (p *Pantalla) vistasDe(ns []api.Note) []Nota {
	out := make([]Nota, len(ns))
	for i, n := range ns {
		out[i] = p.vistaDe(p.versiones.masNueva(n))
	}
	return out
}

// componer es el cuerpo del PUT: la nota ENTERA con sus parches (el PUT sustituye) y, en un
// cuaderno cifrado, el título y el cuerpo dentro del criptograma. Cerrado, solo se puede
// cambiar lo que no es texto (fijar, plegar, marcar), que viaja con el criptograma que ya
// tenía; tocar el texto sin la clave es `errBloqueado`. `original` es el criptograma de la
// versión sobre la que se escribe.
//
// La posición no va: es de MoveNote. Mandarla devolvía a su sitio una nota que otro
// dispositivo había movido mientras aquí se escribía.
func (p *Pantalla) componer(base api.Note, original string, cifrada, cerrada bool, parches ...Parche) (in api.NoteInput, m api.Note, err error) {
	m = base
	var cancelada *bool
	for _, pa := range parches {
		if cerrada && pa.escribe() {
			return in, m, errBloqueado
		}
		m = pa.sobre(m)
		if pa.Cancelada != nil {
			cancelada = pa.Cancelada
		}
		if pa.Marcada != nil && *pa.Marcada {
			cancelada = nil // marcarla ya la reactiva
		}
	}
	in = sinPosicion(m.Input())
	// `Input()` no lleva la cancelación (nil = «como está»): solo viaja si se cambia.
	in.Cancelled = cancelada
	if !cifrada {
		return in, m, nil
	}
	if !cerrada {
		err = p.cifrarConOriginal(&in, original)
		return in, m, err
	}
	// Do not send new clear links or erase legacy links with an empty patch.
	if len(base.Links) != 0 || len(in.Links) != 0 {
		return in, m, api.ErrDatosCifradosNotas
	}
	in.ExpectedCrypto = bytes.Clone(p.activo.Crudo.Crypto)
	return in, m, nil
}

func sinPosicion(in api.NoteInput) api.NoteInput {
	in.X, in.Y, in.Col, in.Position, in.Width, in.GroupID = nil, nil, nil, nil, nil, nil
	return in
}

// entradaEditada es el cuerpo de guardar ahora esa nota con ese parche encima.
func (p *Pantalla) entradaEditada(n Nota, pa Parche) (api.NoteInput, error) {
	in, _, err := p.componer(p.editable(n), n.Crudo.ContentCipher, p.activo.Cifrado, n.Cifrada, pa)
	return in, err
}

// pintarCambio pone el cambio en pantalla, lo apunta y le da turno. `d`, si no es nil, es el
// borrador del equipo del que sale. Sin red, el texto se pinta igual: no saldrá, pero sigue
// en la nota. En el hilo de la interfaz.
func (p *Pantalla) pintarCambio(id string, pa Parche, d *borradorEdicion) (*cambioNota, error) {
	n, ok := p.nota(id)
	if !ok {
		return nil, errNotaFuera
	}
	if !p.puedeEscribir() && (!pa.escribe() || !p.puedeEscribirSinRed()) {
		return nil, errNoSeGuarda
	}
	if frenaProtegida(n, pa) {
		return nil, errProtegida
	}
	antes := p.editable(n)
	in, mia, err := p.componer(antes, n.Crudo.ContentCipher, p.activo.Cifrado, n.Cifrada, pa)
	if err != nil {
		return nil, err
	}
	g := &cambioNota{
		id: id, cuaderno: n.Cuaderno, pa: pa, n: n, antes: antes, mia: mia, in: in, de: n.Crudo,
		cifrada: p.activo.Cifrado, epoch: p.cryptoEpoch, generacion: p.generacionCrypto(),
		enDiario: d != nil, hecho: make(chan struct{}),
	}
	if d != nil && !d.ExpectedUpdatedAt.IsZero() && !d.ExpectedUpdatedAt.Equal(n.Crudo.UpdatedAt) {
		// Escrito sobre otra versión. Si es de las de esta sesión se sabe cuál es la última; si
		// no, el servicio dirá que choca y se preguntará.
		g.de = api.Note{ID: id, UpdatedAt: d.ExpectedUpdatedAt}
	}
	if d != nil {
		g.revision = d.Revision
	}
	if p.cambios == nil {
		p.cambios = map[string][]*cambioNota{}
	}
	if previos := p.cambios[id]; len(previos) > 0 {
		g.de = previos[0].de // lo pendiente va en este PUT: la base es la de lo más antiguo
	}
	p.cambios[id] = append(p.cambios[id], g)
	if d == nil {
		delete(p.aplazados, id)
	}
	p.apuntes++
	g.turno = p.versiones.pedirTurno(id)
	vista := DeNota(mia)
	vista.Crudo = n.Crudo
	p.reemplazar(vista)
	p.Repintar()
	return g, nil
}

// puedeEscribirSinRed es puedeEscribir cuando solo falta la red.
func (p *Pantalla) puedeEscribirSinRed() bool {
	return p.vigente() && !p.migrando && p.svc != nil && !p.hayRed() && p.activo.ID != "" && !p.activo.Crudo.ReadOnly
}

// soltarCambio saca un cambio de la lista sin confirmarlo. En el hilo de la interfaz.
func (p *Pantalla) soltarCambio(g *cambioNota) {
	g.suelto = true
	quedan := slices.DeleteFunc(slices.Clone(p.cambios[g.id]), func(c *cambioNota) bool { return c == g })
	if len(quedan) == 0 {
		delete(p.cambios, g.id)
		return
	}
	p.cambios[g.id] = quedan
}

// soltarCifrados saca los cambios de un cuaderno cifrado que se cierra: su texto en claro no
// puede quedarse en memoria. Los que esperan turno salen con el cuerpo ya cifrado.
func (p *Pantalla) soltarCifrados() {
	for _, lista := range p.cambios {
		for _, g := range lista {
			if g.cifrada {
				p.soltarCambio(g)
			}
		}
	}
}

// descartarCambios tira lo que la nota tuviera sin confirmar: se ha elegido otra cosa.
func (p *Pantalla) descartarCambios(id string) {
	for _, g := range p.cambios[id] {
		g.descartado = true
		p.soltarCambio(g)
	}
	p.quitarAvisoDeFallo(id)
}

// confirmarCambio quita de la lista el cambio que ha llegado y los de delante: el PUT llevaba
// la nota entera, con ellos. En el hilo de la interfaz.
func (p *Pantalla) confirmarCambio(g *cambioNota) {
	lista := p.cambios[g.id]
	for _, c := range lista[:slices.Index(lista, g)+1] {
		p.soltarCambio(c)
	}
	p.quitarAvisoDeFallo(g.id)
}

// falloDelCambio deja la nota como estaba, menos su texto. Los fallidos se juntan en uno.
func (p *Pantalla) falloDelCambio(g *cambioNota) {
	lista := p.cambios[g.id]
	i := slices.Index(lista, g)
	if i < 0 {
		return
	}
	// Una conversión que no llega se deshace entera: su título y su texto salen del tipo
	// nuevo, y en el de antes no se leerían como lo que eran.
	if g.pa.Tipo != nil || !g.pa.escribe() {
		p.soltarCambio(g)
		return
	}
	g.pa, g.fallido = g.pa.soloTexto(), true
	for _, c := range slices.Clone(lista[:i]) {
		if c.fallido {
			g.pa, g.de, g.enDiario = c.pa.mas(g.pa), c.de, g.enDiario && c.enDiario
			g.borrador = cmp.Or(g.borrador, c.borrador)
			p.soltarCambio(c)
		}
	}
}

// entradaAlTurno compone el cuerpo del guardado cuando le toca: la última versión del
// servicio —o `sobre`, la que se acaba de leer— con lo que falta por confirmar hasta él.
func (p *Pantalla) entradaAlTurno(g *cambioNota, sobre *api.Note) (in api.NoteInput, base api.Note, err error) {
	var mia api.Note
	base = p.versiones.base(g.de)
	if sobre != nil {
		base = *sobre
	}
	in, mia, err = g.in, g.mia, offline.ErrWorkClosed
	p.enHiloEsperar(func() {
		err = nil
		if g.descartado {
			err = errDescartado
			return
		}
		cerrada := g.n.Cifrada
		if g.cifrada && !cerrada && (!p.cryptoVigente(g.epoch, g.generacion) || p.clave == nil) {
			return // ya no se puede volver a cifrar: sale como quedaba al pintar
		}
		encima := base
		if base.NotebookID == "" {
			if g.n.ID == "" {
				return
			}
			encima = g.n.Crudo // de una versión que no se conoce: los datos, los de la pantalla
		}
		clara := encima
		if g.cifrada && !cerrada {
			abierta := p.deNota(encima)
			if abierta.Cifrada {
				return
			}
			clara = baseEnClaro(abierta)
		}
		parches := []Parche{g.pa}
		if i := slices.Index(p.cambios[g.id], g); i >= 0 {
			parches = parches[:0]
			for _, c := range p.cambios[g.id][:i+1] {
				parches = append(parches, c.pa)
			}
		}
		if nueva, m, fallo := p.componer(clara, encima.ContentCipher, g.cifrada, cerrada, parches...); fallo == nil {
			in, mia = nueva, m
			g.in, g.mia = in, mia
		}
	})
	return in, base, err
}

// guardarAlTurno espera a que salga lo anterior de la nota y manda el cambio con `mandar`. Si
// choca y lo del otro no tocó lo que se guarda —la movió—, o es de aquí y su respuesta se
// perdió, se guarda sobre la versión nueva; si lo tocó, devuelve la del otro en `otra`.
func (p *Pantalla) guardarAlTurno(ctx context.Context, g *cambioNota, mandar func(context.Context, api.NoteInput) (api.Note, error)) (actualizada api.Note, otra *api.Note, err error) {
	defer g.turno.soltar()
	if err := g.turno.esperar(ctx); err != nil {
		return api.Note{}, nil, err
	}
	var sobre *api.Note
	for intento := 0; ; intento++ {
		in, base, err := p.entradaAlTurno(g, sobre)
		if err != nil {
			return api.Note{}, nil, err
		}
		actualizada, err = mandar(ctx, conVersion(in, base))
		if err == nil {
			p.versiones.guardada(g.de, actualizada)
			return actualizada, nil, nil
		}
		if !esConflicto(err) {
			if sinRespuesta(err) {
				p.versiones.dudar(g.id, in)
			}
			return api.Note{}, nil, err
		}
		leida, ok := p.leerOtra(ctx, g.cuaderno, g.id)
		if !ok || intento == 2 {
			return api.Note{}, nil, err
		}
		if !mismoContenido(base, leida) && !p.versiones.esDeAqui(leida) && !diceLoMismo(in, leida) {
			return api.Note{}, &leida, nil
		}
		sobre = &leida
	}
}

// sinRespuesta dice si el servicio pudo guardar aunque la petición haya fallado.
func sinRespuesta(err error) bool {
	var e *api.Error
	return !errors.As(err, &e) || e.Status >= http.StatusInternalServerError
}

// terminarCambio deja en pantalla cómo ha acabado un guardado. Fuera del hilo.
func (p *Pantalla) terminarCambio(ctx context.Context, g *cambioNota, actualizada api.Note, otra *api.Note, err error, conHistorial bool, fusion string) {
	defer close(g.hecho)
	//nolint:contextcheck // Rendering installs future actions that use the retained presenter lifetime.
	p.enHilo(func() {
		if g.descartado || errors.Is(err, errDescartado) {
			return
		}
		if p.generacionCrypto() != g.generacion || autorizacion.RequestAuthorizationIntent(ctx) != nil && !p.suiteVidaVigente(ctx) {
			p.soltarCambio(g)
			return
		}
		switch {
		case otra != nil:
			p.cambioEnConflicto(g, *otra)
		case err != nil:
			p.cambioFallido(g, err)
		default:
			p.cambioHecho(g, actualizada, conHistorial, fusion)
		}
		p.Repintar()
	})
}

// delante dice si la nota del cambio es del cuaderno abierto, y misma, si además no se ha
// salido de él ni cerrado desde que se pintó.
func (p *Pantalla) delante(g *cambioNota) (aqui, misma bool) {
	aqui = p.activo.ID == g.cuaderno
	return aqui, aqui && p.cryptoEpoch == g.epoch
}

// cambioEnConflicto pregunta cuál se queda; hasta entonces lo escrito sigue en pantalla.
func (p *Pantalla) cambioEnConflicto(g *cambioNota, otra api.Note) {
	_, misma := p.delante(g)
	g.fallido = !g.suelto
	if g.callado && !misma {
		p.aplazar(g.id) // la nota no está delante: se preguntará al abrirla
		return
	}
	if !misma || !p.abrirConflicto(&conflictoAbierto{id: g.id, cuaderno: g.cuaderno, vista: g.de, in: g.in, mia: g.mia, otra: otra, hasta: g}) {
		p.avisarFalloDe(g, nil)
	}
}

func (p *Pantalla) cambioFallido(g *cambioNota, err error) {
	p.falloDelCambio(g)
	if n, ok := p.nota(g.id); ok && p.activo.ID == g.cuaderno {
		p.reemplazar(p.vistaDe(n.Crudo))
	}
	if g.callado && !sinRespuesta(err) {
		p.aplazar(g.id) // contestaría lo mismo en cada ronda
	}
	p.avisarFalloDe(g, err)
}

func (p *Pantalla) cambioHecho(g *cambioNota, actualizada api.Note, conHistorial bool, fusion string) {
	aqui, misma := p.delante(g)
	if !g.suelto {
		p.confirmarCambio(g)
	}
	delete(p.aplazados, g.id)
	if s := p.edicion; s != nil && s.nota == g.id && !s.compartida {
		s.sobre = time.Time{}
		if s.html == g.mia.Content {
			s.guardado = s.html
		}
	}
	// La confirmación de antes de cerrar un cuaderno cifrado no toca lo de ahora: al abrirlo
	// se coge la última versión (vistasDe).
	if misma || aqui && !g.cifrada {
		p.reemplazar(p.vistaDe(actualizada))
	}
	if conHistorial && misma {
		p.registrarEdicion(g, fusion)
	}
}

func (p *Pantalla) aplazar(id string) {
	if p.aplazados == nil {
		p.aplazados = map[string]bool{}
	}
	p.aplazados[id] = true
}

// registrarEdicion apunta en el historial un cambio que ya ha llegado.
func (p *Pantalla) registrarEdicion(g *cambioNota, fusion string) {
	id, vuelta, pa := g.id, previo(g.antes), g.pa
	// Una conversión se deshace con su tipo de antes: el título y el texto que vuelven son
	// los de ese tipo (`previo` de editarNota).
	if pa.Tipo != nil {
		vuelta.Tipo = &g.antes.Kind
	}
	p.hist.Registrar(Accion{
		Etiqueta: p.tr.T("history.edit", nil),
		Deshacer: func() error { return p.editar(id, vuelta, false) },
		Rehacer:  func() error { return p.editar(id, pa, false) },
	}, fusion)
}

// avisarFalloDe dice que un guardado no ha salido, una vez por nota: escribiendo sin red
// falla uno cada dos segundos. Los de la ronda de los borradores, ninguno.
func (p *Pantalla) avisarFalloDe(g *cambioNota, err error) {
	if g.callado || errors.Is(err, notas.ErrEditorPending) {
		return
	}
	p.quitarAvisoDeFallo(g.id)
	a := ui.NuevoAviso(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), p.motivo(err))
	if p.porReintentar(g.id) != nil {
		id := g.id
		a.RotuloAccion = p.tr.T("common.retry", nil)
		a.AlPulsarAccion = func() { p.reintentar(id, false) }
	}
	p.apuntarAvisoDeFallo(g.id, a)
}

func (p *Pantalla) apuntarAvisoDeFallo(id string, a *ui.Aviso) {
	if p.avisosDeFallo == nil {
		p.avisosDeFallo = map[string]*ui.Aviso{}
	}
	p.avisosDeFallo[id] = a
	p.avisos.Notificar(a)
}

func (p *Pantalla) quitarAvisoDeFallo(id string) {
	if a := p.avisosDeFallo[id]; a != nil {
		delete(p.avisosDeFallo, id)
		p.avisos.Descartar(a)
	}
}

// porReintentar es el cambio de esa nota que no llegó, si no hay ya otro detrás que lo lleva.
func (p *Pantalla) porReintentar(id string) *cambioNota {
	lista := p.cambios[id]
	if len(lista) == 0 || !lista[len(lista)-1].fallido {
		return nil
	}
	return lista[len(lista)-1]
}

// reintentar vuelve a mandar lo de una nota que no llegó. En el hilo de la interfaz.
func (p *Pantalla) reintentar(id string, callado bool) {
	s := p.edicion
	c := p.porReintentar(id)
	if s != nil && s.nota == id && !s.compartida && s.html != s.guardado && (c == nil || c.mia.Content != s.html) {
		p.guardarEdicion(s) // lleva detrás lo que no llegó
		return
	}
	if c == nil {
		return
	}
	g, err := p.pintarCambio(id, c.pa, nil)
	if err != nil {
		return
	}
	g.callado, g.enDiario = callado, c.enDiario
	borrador := c.borrador
	if borrador != "" && p.Almacen != nil {
		p.anunciarEnvio(borrador, g)
	}
	p.lanzar(func() error {
		ctx, cancelar := p.ctx()
		defer cancelar()
		if g.borrador != "" {
			return p.mandarBorrador(ctx, borrador, g, false, "")
		}
		_, err := p.mandarPintado(ctx, g, false, "")
		return err
	})
}

// reintentarFallidos lo hace con las del cuaderno abierto: al volver la red, al releerlo y
// cada tanto. Las aplazadas no: se preguntaría sin parar.
func (p *Pantalla) reintentarFallidos() {
	if !p.vigente() || p.migrando || p.conflicto != nil {
		return
	}
	for _, id := range slices.Sorted(maps.Keys(p.cambios)) {
		if _, aqui := p.nota(id); aqui && !p.aplazados[id] {
			p.reintentar(id, true)
		}
	}
	p.reintentarCompartidas()
}

// saleAlgo apunta algo que está en camino y no es un cambio de una nota: crear una, guardar una
// compartida. Cerrar la ventana lo espera. En el hilo de la interfaz.
func (p *Pantalla) saleAlgo() (hecho func()) {
	c := make(chan struct{})
	p.saliendo = append(slices.DeleteFunc(p.saliendo, func(x chan struct{}) bool { return !abierto(x) }), c)
	return sync.OnceFunc(func() { close(c) })
}

// creandoAlgo es saleAlgo para quien crea fuera del hilo: acaba cuando lo creado ya está en la
// pantalla, que es cuando deja de estar en el campo donde se escribió.
func (p *Pantalla) creandoAlgo() (acaba func()) {
	hecho := func() {}
	p.enHiloEsperar(func() { hecho = p.saleAlgo() })
	return func() {
		p.enHiloEsperar(func() {}) // lo que se haya mandado al hilo va delante
		hecho()
	}
}

func abierto(c <-chan struct{}) bool {
	select {
	case <-c:
		return false
	default:
		return true
	}
}

// ---- El orden de los guardados ----

// turno es el sitio de un guardado en la fila de su nota. Se pide en el hilo de la interfaz,
// así que la fila va en el orden en que se han pintado los cambios.
type turno struct {
	previo <-chan struct{}
	fin    chan struct{}
	una    sync.Once
}

func (v *versiones) pedirTurno(id string) *turno {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.filas == nil {
		v.filas = map[string]chan struct{}{}
	}
	t := &turno{previo: v.filas[id], fin: make(chan struct{})}
	v.filas[id] = t.fin
	return t
}

func (t *turno) esperar(ctx context.Context) error {
	if t.previo == nil {
		return ctx.Err()
	}
	select {
	case <-t.previo:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// soltar pasa el turno al siguiente. Quien se va antes de que le toque no se lo adelanta.
func (t *turno) soltar() {
	t.una.Do(func() {
		if t.previo == nil {
			close(t.fin)
			return
		}
		select {
		case <-t.previo:
			close(t.fin)
		default:
			go func() { <-t.previo; close(t.fin) }()
		}
	})
}

// turnosDeNotas son los de varias notas a la vez. Pedidos juntos en el hilo de la interfaz no
// se cruzan con los de nadie.
type turnosDeNotas []*turno

func (v *versiones) pedirTurnos(ids map[string]bool) (ts turnosDeNotas) {
	for id := range ids {
		ts = append(ts, v.pedirTurno(id))
	}
	return ts
}

func (ts turnosDeNotas) esperar(ctx context.Context) error {
	for _, t := range ts {
		if err := t.esperar(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (ts turnosDeNotas) soltar() {
	for _, t := range ts {
		t.soltar()
	}
}

// ---- Cerrar con algo sin guardar ----

// esperaAlCerrar es cuánto se espera a que salga lo pendiente al cerrar la ventana, y
// esperaConDiario, si además está en el diario cifrado del equipo: de ahí sale al volver.
const (
	esperaAlCerrar  = 10 * time.Second
	esperaConDiario = 3 * time.Second
)

var errQuedaAlgo = errors.New("notes: queda algo sin guardar")

// porCerrar es la pantalla vista por editor.Cierre, que es quien pregunta.
type porCerrar struct{ p *Pantalla }

func (porCerrar) ID() string { return "" }

// Debe dice si queda algo que el servicio no ha confirmado.
func (c porCerrar) Debe() uint64 {
	p := c.p
	s := p.edicion
	if p.renombrando() {
		return p.apuntes + 1
	}
	if p.volcado == p.apuntes+1 || len(p.cambios) == 0 && len(p.comp.pendientes) == 0 && p.enCamino() == nil && (s == nil || s.html == s.guardado) {
		return 0
	}
	return p.apuntes + 1
}

// Volcar lo manda y espera, con un tope.
func (c porCerrar) Volcar() error {
	p := c.p
	tope := esperaAlCerrar
	p.enHiloEsperar(func() {
		p.GuardarYa()
		if !p.enRiesgo() {
			tope = esperaConDiario
		}
	})
	fin := time.NewTimer(tope)
	defer fin.Stop()
	for {
		var siguiente <-chan struct{}
		p.enHiloEsperar(func() {
			// Con el texto ya en el diario, su envío lo lanza quien vigilaba el diario, y puede no
			// haber llegado: sin mandarlo aquí parecía que no quedaba nada, y el cierre volvía a
			// preguntar al verlo salir.
			if s := p.edicion; s != nil && s.esperaDurable && s.durable != nil && !abierto(s.durable.Done()) {
				p.guardarEdicion(s)
			}
			siguiente = p.enCamino()
		})
		if siguiente == nil {
			break
		}
		select {
		case <-siguiente:
			continue
		case <-fin.C:
		}
		break
	}
	queda := false
	p.enHiloEsperar(func() {
		if queda = p.enRiesgo(); !queda {
			p.volcado = p.apuntes + 1 // lo que no ha llegado está en el diario: se puede cerrar
		}
	})
	if queda {
		return errQuedaAlgo
	}
	return nil
}

// enCamino es el final de uno de los guardados que no han vuelto, o nil si no hay ninguno.
func (p *Pantalla) enCamino() <-chan struct{} {
	if s := p.edicion; s != nil && s.esperaDurable && s.durable != nil && abierto(s.durable.Done()) {
		return s.durable.Done()
	}
	for _, fin := range p.saliendo {
		if abierto(fin) {
			return fin
		}
	}
	for _, lista := range p.cambios {
		for _, g := range lista {
			if !g.fallido && abierto(g.hecho) {
				return g.hecho
			}
		}
	}
	return nil
}

// enRiesgo dice si cerrar ahora pierde algo: lo que ni ha llegado al servicio ni está en el
// diario cifrado de este equipo.
func (p *Pantalla) enRiesgo() bool {
	if s := p.edicion; s != nil && s.html != s.guardado && (p.Almacen == nil || s.compartida || s.errorBorrador != nil) {
		return true
	}
	if len(p.comp.pendientes) > 0 {
		return true
	}
	for _, lista := range p.cambios {
		if slices.ContainsFunc(lista, func(g *cambioNota) bool { return !g.enDiario }) {
			return true
		}
	}
	return false
}

// camposDeTitulo son los que puede haber a medio escribir: el de la tarjeta, el del árbol y el
// de «Compartido conmigo».
func (p *Pantalla) camposDeTitulo() (campos []*CampoEnLinea) {
	campos = append(campos, p.lienzo.CampoTitulo, p.arbol.Campo)
	if p.comp.lienzo != nil {
		campos = append(campos, p.comp.lienzo.CampoTitulo)
	}
	return slices.DeleteFunc(campos, func(c *CampoEnLinea) bool { return c == nil || c.hecho })
}

func (p *Pantalla) renombrando() bool { return len(p.camposDeTitulo()) > 0 }

// GuardarYa manda sin esperar a la pausa lo que se esté escribiendo, sin cerrar el editor: la
// app se va al fondo y el sistema puede no volver a dejarla correr. En el hilo de la interfaz.
func (p *Pantalla) GuardarYa() {
	if !p.vigente() {
		return
	}
	for _, c := range p.camposDeTitulo() {
		c.confirmar()
	}
	if s := p.edicion; s != nil {
		p.guardarEdicion(s)
	}
}

// AntesDeCerrar guarda lo que falte antes de cerrar la ventana y dice si ya se puede. Con
// false se queda abierta y, al terminar, `seguir` repite el gesto. Si algo no se ha podido
// guardar lo dice, y cerrar otra vez cierra. En el hilo de la interfaz.
func (p *Pantalla) AntesDeCerrar(seguir func()) bool {
	if !p.vigente() {
		return true
	}
	if !p.PrepararRetirada() {
		return false
	}
	if p.cierre == nil {
		p.cierre = &editor.Cierre{
			Lanzar: func(f func()) {
				if !p.iniciar(f) {
					go f() // sin admisión no hay nada que mandar, y la ventana se tiene que poder cerrar
				}
			}, Idioma: p.loc,
			Avisar: func(titulo, texto string) { p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, titulo, texto)) },
		}
		p.cierre.Vigilar(porCerrar{p})
	}
	return p.cierre.Antes(seguir)
}
