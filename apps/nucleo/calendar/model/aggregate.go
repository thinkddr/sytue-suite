// SPDX-License-Identifier: Apache-2.0
package model

import (
	"maps"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/jsonleer"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Aggregate publishes one Calendar domain revision. An object and all its
// normalized events, attendees and reminders are committed together. Retained
// source rows stay immutable; a calendar tombstone hides its whole descendant
// graph without requiring a partially observable multi-object delete.
type Aggregate struct {
	Version   int           `json:"v"`
	Scope     storage.Scope `json:"scope"`
	Kind      string        `json:"kind"`
	ID        string        `json:"id"`
	Rows      []Row         `json:"rows"`
	DeletedAt *time.Time    `json:"deleted_at,omitempty"`
}

func aggregatePrimary(kind string) string {
	switch kind {
	case "calendar_state":
		return "calendar"
	case "object_state":
		return "object"
	default:
		return ""
	}
}

func (a Aggregate) Validate(scope storage.Scope) error {
	_, err := a.validar(scope)
	return err
}

// validar es Validate, y da lo descodificado de cada fila por su clave: WithAggregates
// lo guarda en la instantánea en vez de volver a descodificarlas.
func (a Aggregate) validar(scope storage.Scope) (map[string]*relation, error) {
	primary := aggregatePrimary(a.Kind)
	if a.Version != 1 || a.Scope != scope || !scope.Valid() || scope.Product != "calendar" || primary == "" || !canonicalUUID(a.ID) {
		return nil, ErrSnapshot
	}
	all := make(map[string]*relation, len(a.Rows))
	for _, row := range a.Rows {
		rel, err := decodeRow(scope, row)
		if err != nil {
			return nil, err
		}
		key := rowKey(row.Kind, row.ID)
		if _, exists := all[key]; exists {
			return nil, ErrSnapshot
		}
		all[key] = &rel
	}
	root, found := all[rowKey(primary, a.ID)]
	if !found {
		return nil, ErrSnapshot
	}
	if !sameDeletion(a.DeletedAt, root.DeletedAt) {
		return nil, ErrSnapshot
	}
	if primary == "calendar" {
		if len(all) != 1 || root.Owner != scope.Subject {
			return nil, ErrSnapshot
		}
		return all, nil
	}
	return all, validateObjectAggregate(scope, a.ID, root, all)
}

func validateObjectAggregate(scope storage.Scope, id string, root *relation, all map[string]*relation) error {
	for _, rel := range all {
		switch rel.kind {
		case "object":
			if rel.ID != id {
				return ErrSnapshot
			}
		case "event":
			if rel.Object != id || rel.Calendar != root.Calendar || rel.UID != root.UID {
				return ErrSnapshot
			}
		case "attendee":
			if _, ok := all[rowKey("event", rel.Event)]; !ok {
				return ErrSnapshot
			}
		case "reminder":
			event, ok := all[rowKey("event", rel.Event)]
			if !ok || rel.Object != id || rel.Calendar != root.Calendar || rel.Owner != scope.Subject || rel.UID != event.UID {
				return ErrSnapshot
			}
		default:
			return ErrSnapshot
		}
	}
	return nil
}

func sameDeletion(a, b *time.Time) bool {
	return a == nil && b == nil || a != nil && b != nil && !a.IsZero() && a.Equal(*b)
}

// filasDelAgregado son las claves de las filas del agregado kind/id en s: la de su
// raíz y, si es un objeto, sus eventos, recordatorios y asistentes (propiosDe).
func (s *Snapshot) filasDelAgregado(primary, id string) map[string]bool {
	owned := map[string]bool{rowKey(primary, id): true}
	if primary == "object" {
		for _, key := range s.propiosDe(id) {
			owned[key] = true
		}
	}
	return owned
}

func (s *Snapshot) Edit(kind, id string) (Aggregate, error) {
	primary := aggregatePrimary(kind)
	if primary == "" {
		return Aggregate{}, ErrSnapshot
	}
	root, ok := s.rels[rowKey(primary, id)]
	if !ok {
		return Aggregate{}, ErrSnapshot
	}
	owned := s.filasDelAgregado(primary, id)
	keys := make([]string, 0, len(owned))
	for key := range owned {
		if _, exists := s.rows[key]; exists {
			keys = append(keys, key)
		}
	}
	// En el orden de Rows: por su clave.
	slices.SortFunc(keys, strings.Compare)
	a := Aggregate{Version: 1, Scope: s.scope, Kind: kind, ID: id, DeletedAt: root.DeletedAt}
	for _, key := range keys {
		row := s.rows[key]
		row.JSON = slices.Clone(row.JSON)
		a.Rows = append(a.Rows, row)
	}
	return a, a.Validate(s.scope)
}

// WithAggregates composes selected authenticated revisions over the immutable
// source. Revisions cannot claim another object's rows or silently omit an
// original event: invitations and processed outbox may still refer to it.
//
// Las filas que se quedan de s comparten sus buffers, que no cambian nunca, y lo ya
// descodificado de ellas: solo se descodifican las filas de los cambios. Las filas de
// cada objeto se toman de s (filasDelAgregado) y no de lo ya compuesto con los cambios
// anteriores: un cambio solo trae filas de su objeto, ni se lleva las de otro, así que
// las de un objeto que aún no ha cambiado son las mismas en s que tras los anteriores.
//
// Si todos los cambios son de objetos, se valida solo lo que pueden haber cambiado
// (validarObjetos); si alguno es de un calendario, todo, como al leer el catálogo.
func (s *Snapshot) WithAggregates(changes []Aggregate) (*Snapshot, error) {
	// Validar cada agregado (descodificar sus filas) no depende de los demás: al abrir
	// son todos los del catálogo, y se reparten (paralelo.Repartir).
	validados := make([]map[string]*relation, len(changes))
	fallos := make([]error, len(changes))
	paralelo.Repartir(len(changes), func(i int) { validados[i], fallos[i] = changes[i].validar(s.scope) })
	return s.withAggregates(changes, validados, fallos)
}

// withAggregates es WithAggregates con lo descodificado de cada cambio (validados[i],
// de validar) o el error de validarlo (fallos[i], si lo hay), que se
// da al llegar a él: el mismo error que cuando se validaban uno a uno.
func (s *Snapshot) withAggregates(changes []Aggregate, validados []map[string]*relation, fallos []error) (*Snapshot, error) {
	s.propiosDe("") // los de la nueva se derivan de los de s
	rows, rels, propios, cabe := s.mapasPara(changes)
	seen := make(map[string]bool, len(changes))
	quitadas := map[string]*relation{}
	puestas := make([]string, 0, cabe)
	soloObjetos := true
	for i, a := range changes {
		if i < len(fallos) && fallos[i] != nil {
			return nil, fallos[i]
		}
		nuevas := validados[i]
		key := rowKey(a.Kind, a.ID)
		if seen[key] {
			return nil, ErrSnapshot
		}
		seen[key] = true
		primary := aggregatePrimary(a.Kind)
		soloObjetos = soloObjetos && primary == "object"
		owned := s.filasDelAgregado(primary, a.ID)
		replacement := map[string]bool{}
		for _, row := range a.Rows {
			replacement[rowKey(row.Kind, row.ID)] = true
		}
		for key := range owned {
			if _, exists := rows[key]; exists {
				if !replacement[key] {
					return nil, ErrSnapshot
				}
				quitadas[key] = rels[key]
			}
			delete(rows, key)
			delete(rels, key)
		}
		var suyas []string
		for _, row := range a.Rows {
			key := rowKey(row.Kind, row.ID)
			if _, collision := rows[key]; collision {
				return nil, ErrSnapshot
			}
			row.JSON = slices.Clone(row.JSON)
			rows[key], rels[key] = row, nuevas[key]
			puestas = append(puestas, key)
			if key != rowKey(primary, a.ID) {
				suyas = append(suyas, key)
			}
		}
		if primary == "object" {
			// Todas las filas de un cambio de objeto son suyas (validateObjectAggregate).
			propios[a.ID] = suyas
		}
	}
	if !soloObjetos {
		return compose(s.scope, rows, rels)
	}
	next, err := s.validarObjetos(rows, rels, quitadas, puestas)
	if err != nil {
		return nil, err
	}
	next.propiosUna.Do(func() { next.propios = propios })
	return next, nil
}

// mapasPara son copias de las filas, relaciones y propios de s donde van a entrar las
// filas de changes, y cuántas son.
func (s *Snapshot) mapasPara(changes []Aggregate) (map[string]Row, map[string]*relation, map[string][]string, int) {
	filas := 0
	for _, a := range changes {
		filas += len(a.Rows)
	}
	if filas <= len(s.rows) {
		// En una escritura, clonar los de s es más rápido que volver a meterlo todo.
		return maps.Clone(s.rows), maps.Clone(s.rels), maps.Clone(s.propios), filas
	}
	// Al abrir entra el calendario entero sobre una instantánea casi vacía: los mapas con
	// su tamaño desde el principio, en vez de crecer a saltos (rehacerlos era la tercera
	// parte de componer con 20.000 eventos, §5.6).
	rows := make(map[string]Row, len(s.rows)+filas)
	maps.Copy(rows, s.rows)
	rels := make(map[string]*relation, len(s.rels)+filas)
	maps.Copy(rels, s.rels)
	propios := make(map[string][]string, len(s.propios)+len(changes))
	maps.Copy(propios, s.propios)
	return rows, rels, propios, filas
}

// validarObjetos es compose cuando solo cambian objetos: rows y rels son las de s sin
// las filas quitadas y con las puestas. Valida las puestas y las invitaciones y avisos
// (las únicas de fuera de un objeto que apuntan a sus eventos: un evento solo es de su
// objeto, y un asistente o un recordatorio, del objeto de su evento), y las claves únicas
// de las puestas contra las de s sin las de las quitadas. Las demás filas no apuntan a
// ninguna que haya cambiado y siguen valiendo; compose lo comprobaría todo.
func (s *Snapshot) validarObjetos(rows map[string]Row, rels, quitadas map[string]*relation, puestas []string) (*Snapshot, error) {
	if len(rels) != len(rows) {
		return nil, ErrSnapshot
	}
	for _, key := range puestas {
		if err := validateRelation(s.scope, rels[key], rels); err != nil {
			return nil, err
		}
	}
	for key := range s.aux {
		rel, ok := rels[key]
		if !ok {
			return nil, ErrSnapshot
		}
		if err := validateRelation(s.scope, rel, rels); err != nil {
			return nil, err
		}
	}
	unicas := maps.Clone(s.unicas)
	for row, rel := range quitadas {
		for _, key := range rel.unicas {
			if unicas[key] == row {
				delete(unicas, key)
			}
		}
	}
	for _, row := range puestas {
		for _, key := range rels[row].unicas {
			if otra, repetida := unicas[key]; repetida && otra != row {
				return nil, ErrSnapshot
			}
			unicas[key] = row
		}
	}
	return &Snapshot{scope: s.scope, rows: rows, rels: rels, unicas: unicas, aux: s.aux}, nil
}

func (s *Snapshot) Row(kind, id string) (Row, bool) {
	row, ok := s.rows[rowKey(kind, id)]
	row.JSON = slices.Clone(row.JSON)
	return row, ok
}

// Deleted reports effective visibility, including a calendar/object tombstone.
// Hidden rows remain part of the validated graph and exact retained inventory.
func (s *Snapshot) Deleted(row Row) bool {
	rel, err := s.relacion(row)
	if err != nil {
		return true
	}
	return s.borrada(rel)
}

// borrada es Deleted sobre lo ya descodificado de una fila. Las filas de s se
// descodificaron enteras al componerla: el deleted_at de cada una es el de su relación.
func (s *Snapshot) borrada(rel *relation) bool {
	if rel.DeletedAt != nil {
		return true
	}
	if rel.kind == "attendee" {
		parent, ok := s.rels[rowKey("event", rel.Event)]
		return !ok || s.borrada(parent)
	}
	if rel.Calendar != "" {
		if parent, ok := s.rels[rowKey("calendar", rel.Calendar)]; ok && parent.DeletedAt != nil {
			return true
		}
	}
	if rel.Object != "" {
		if parent, ok := s.rels[rowKey("object", rel.Object)]; ok && parent.DeletedAt != nil {
			return true
		}
	}
	return false
}

// Validado es un agregado validado entero (ValidarAgregado), con lo descodificado de sus
// filas: WithValidados no lo vuelve a descodificar. Abrir 20.000 eventos descodificaba
// cada objeto dos veces —una al validar el motor la fila, otra al componer la
// instantánea— y era casi la mitad de lo que tardaba (la prueba de carga del almacén,
// §5.6). Lo de dentro no se toca desde fuera, así que lo descodificado sigue siendo lo de
// esas filas.
type Validado struct {
	a    Aggregate
	rels map[string]*relation
}

// ValidarAgregado descodifica y valida entero el agregado raw de esa clase e id.
func ValidarAgregado(scope storage.Scope, kind, id string, raw []byte) (Validado, error) {
	var a Aggregate
	if jsonleer.Leer(raw, &a) != nil || a.Kind != kind || a.ID != id {
		return Validado{a: a}, ErrSnapshot
	}
	rels, err := a.validar(scope)
	if err != nil {
		return Validado{a: a}, err
	}
	return Validado{a: a, rels: rels}, nil
}

// Borrado dice si el agregado está en la papelera: su calendario u objeto tiene
// deleted_at.
func (v Validado) Borrado() bool {
	root := v.rels[rowKey(aggregatePrimary(v.a.Kind), v.a.ID)]
	return root != nil && root.DeletedAt != nil
}

// Soltar borra los bytes de sus filas, cuando ya no hacen falta.
func (v Validado) Soltar() {
	for _, row := range v.a.Rows {
		clear(row.JSON)
	}
}

// WithValidados es WithAggregates con agregados ya validados.
func (s *Snapshot) WithValidados(vs []Validado) (*Snapshot, error) {
	changes := make([]Aggregate, len(vs))
	validados := make([]map[string]*relation, len(vs))
	for i, v := range vs {
		if v.rels == nil {
			return nil, ErrSnapshot
		}
		changes[i], validados[i] = v.a, v.rels
	}
	return s.withAggregates(changes, validados, nil)
}
