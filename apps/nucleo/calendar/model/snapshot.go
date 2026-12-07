// SPDX-License-Identifier: Apache-2.0
// Package model validates retained Calendar rows as a complete graph while
// preserving their exact JSON, including iCalendar and auxiliary state.
package model

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
	calendarical "git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
	"git.sytue.eu/sytue/one/apps/nucleo/jsonleer"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const MaxRowBytes = 8 << 20

var ErrSnapshot = errors.New("calendar: invalid or incomplete private snapshot")

// Row retains original columns without passing them through a UI projection.
type Row struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	JSON []byte `json:"json"`
}

// Snapshot owns independent copies of every row in a validated source graph.
//
// Una Snapshot no cambia nunca una vez compuesta, ni los buffers JSON de sus filas: las
// que derivan de ella (WithAggregates) comparten las filas que no cambian, y con ellas lo
// ya descodificado de cada una, así que componer una descodifica solo las filas nuevas.
// Antes cada instantánea volvía a descodificar todas las filas —con el iCalendar de cada
// objeto— y, por cada cambio, recorría y descodificaba todas las demás para saber cuáles
// eran suyas: con 150 eventos, guardar uno costaba ya 95 ms y crecía con el cuadrado
// (la prueba de carga del almacén, PLAN-EDICION-LOCAL §5.6).
type Snapshot struct {
	scope storage.Scope
	rows  map[string]Row
	// rels tiene, de cada fila, lo que decodeRow leyó de ese mismo buffer JSON, ya
	// validado, y sus claves únicas: lo que miran validateRelation, validateUnique,
	// Deleted y la propiedad de cada objeto. Las relaciones no se tocan nunca: las
	// instantáneas derivadas comparten los punteros.
	rels map[string]*relation
	// unicas es, de cada clave única de una fila viva, la fila que la tiene.
	unicas map[string]string
	// aux son las filas invitation y outbox: las únicas de fuera de un objeto que apuntan
	// a sus eventos, así que las que hay que volver a validar cuando solo cambian objetos.
	aux map[string]bool

	// propios son las filas de cada objeto (sus eventos, recordatorios y asistentes),
	// por su id: lo que daba objectRows recorriendo todas. Se calculan una vez, la
	// primera que hacen falta.
	propiosUna sync.Once
	propios    map[string][]string
}

type relation struct {
	ID           string          `json:"id"`
	Tenant       string          `json:"tenant"`
	Owner        string          `json:"owner_sub"`
	Calendar     string          `json:"calendar_id"`
	Object       string          `json:"object_id"`
	Event        string          `json:"event_id"`
	UID          string          `json:"uid"`
	Subject      string          `json:"sujeto"`
	RecipientSub string          `json:"recipient_sub"`
	Resource     string          `json:"resource_id"`
	CreatedBy    string          `json:"created_by"`
	Managers     []string        `json:"managers"`
	Payload      json.RawMessage `json:"payload"`
	DeletedAt    *time.Time      `json:"deleted_at"`
	kind         string
	// unicas son las claves que la fila no puede repetir con otra viva (validateUnique);
	// nil si está borrada. Las pone decodeRow (clavesDe).
	unicas []string
	// evento y asistente son lo que validateEventRow y validateAttendeeRow leyeron de
	// una fila event o attendee: lo que dan Evento y Eventos sin volver a descodificarla.
	// No se tocan nunca; quien los da, da copias.
	evento    *event.Event
	asistente *event.Attendee
	// plegado es su parte del texto en el que busca Calendar, ya plegado
	// (buscar.Plegar): de un evento, su título, descripción, lugar y organizador; de un
	// asistente, su correo y su nombre. Se pliega al descodificar la fila, una vez: la
	// relación se comparte entre instantáneas, y buscar plegaba los 20.000 eventos en
	// cada búsqueda (la prueba de carga del almacén, §5.6).
	plegado string
}

func rowKey(kind, id string) string { return kind + "\x00" + id }

func SourceKind(kind string) bool {
	switch kind {
	case "calendar", "object", "event", "attendee", "invitation", "reminder", "subscription", "share", "request", "resource", "outbox":
		return true
	default:
		return false
	}
}

func canonicalUUID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

// RequestID routes a composite request key without putting a subject or slash
// in a URL. Canonical UUID length and the separator keep tuple boundaries exact;
// the original, unnormalized subject remains inside the retained encrypted JSON.
func RequestID(calendar, subject string) (string, error) {
	if !canonicalUUID(calendar) || subject == "" || !utf8.ValidString(subject) {
		return "", ErrSnapshot
	}
	sum := sha256.Sum256([]byte(calendar + ":" + subject))
	return hex.EncodeToString(sum[:]), nil
}

// decodeRow descodifica y valida row, con sus claves únicas (unicas). La relación y los
// campos que solo miran las claves (camposDeClaves) salen de la misma pasada sobre el
// JSON: antes las claves lo volvían a descodificar entero, una tercera vez por fila, y
// al abrir 20.000 eventos era la octava parte de validarlos (prueba de carga del almacén,
// §5.6). Una fila con uno de esos campos de otro tipo se rechaza igual que entonces,
// aunque no sea de las que lo usan.
func decodeRow(scope storage.Scope, row Row) (relation, error) {
	var v struct {
		relation
		camposDeClaves
	}
	if !scope.Valid() || scope.Product != "calendar" || !SourceKind(row.Kind) || len(row.JSON) == 0 || len(row.JSON) > MaxRowBytes || jsonleer.Leer(row.JSON, &v) != nil || v.Tenant != scope.Tenant {
		return v.relation, ErrSnapshot
	}
	out := v.relation
	out.kind = row.Kind
	if row.Kind == "request" {
		expected, err := RequestID(out.Calendar, out.Subject)
		if err != nil || row.ID != expected {
			return out, ErrSnapshot
		}
		out.ID = row.ID
	} else if !canonicalUUID(row.ID) || row.ID != out.ID {
		return out, ErrSnapshot
	}
	for _, id := range []string{out.Calendar, out.Object, out.Event, out.Resource} {
		if id != "" && !canonicalUUID(id) {
			return out, ErrSnapshot
		}
	}
	if err := validateContents(scope, row, &out); err != nil {
		return out, err
	}
	out.unicas = clavesDe(row.Kind, &out, v.camposDeClaves)
	return out, nil
}

func validateContents(scope storage.Scope, row Row, out *relation) error {
	rel := *out
	switch row.Kind {
	case "calendar":
		return validateCalendarRow(row, rel)
	case "object":
		return validateObjectRow(row, rel)
	case "event":
		return validateEventRow(row, out)
	case "attendee":
		return validateAttendeeRow(row, out)
	case "invitation":
		return validateInvitationRow(row, rel)
	case "reminder":
		return validateReminderRow(rel)
	case "subscription":
		return validateSubscriptionRow(row, rel)
	case "share":
		return validateShareRow(row, rel)
	case "request":
		return validateRequestRow(rel)
	case "resource":
		return validateResourceRow(scope, row, rel)
	case "outbox":
		return validateOutboxRow(rel)
	default:
		return ErrSnapshot
	}
}

func validateCalendarRow(row Row, rel relation) error {
	var v event.Calendar
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Owner == "" || !event.ValidName(v.Name) || v.SyncToken < 1 || v.CTag == uuid.Nil {
		return ErrSnapshot
	}
	return nil
}

func validateObjectRow(row Row, rel relation) error {
	var v struct {
		event.CalendarObject
		Data string `json:"data"`
	}
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Calendar == "" || rel.UID == "" || v.ResourceName == "" || v.ETag == uuid.Nil || v.SizeBytes != len(v.Data) || v.Data == "" || (v.Component != "VEVENT" && v.Component != "VTODO" && v.Component != "VJOURNAL") {
		return ErrSnapshot
	}
	if v.Component == "VEVENT" {
		parsed, err := calendarical.DecodeCalendarObject(v.Data, rel.Calendar)
		if err != nil || parsed.UID != rel.UID {
			return ErrSnapshot
		}
	}
	return nil
}

func validateEventRow(row Row, rel *relation) error {
	var v event.Event
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Calendar == "" || rel.Object == "" || rel.UID == "" || v.DTEnd.Before(v.DTStart) || !event.ValidStatus(v.Status) || !event.ValidClassification(v.Classification) || !event.ValidTransparency(v.Transparency) {
		return ErrSnapshot
	}
	rel.evento = &v
	rel.plegado = buscar.Plegar(v.Summary + " " + v.Description + " " + v.Location + " " + v.Organizer)
	return nil
}

func validateAttendeeRow(row Row, rel *relation) error {
	var v event.Attendee
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Event == "" || v.Email == "" || !event.ValidPartStat(v.PartStat) {
		return ErrSnapshot
	}
	rel.asistente = &v
	rel.plegado = buscar.Plegar(" " + v.Email + " " + v.CommonName)
	return nil
}

func validateInvitationRow(row Row, rel relation) error {
	var v event.Invitation
	if jsonleer.Leer(row.JSON, &v) != nil || rel.UID == "" || v.Recipient == "" || !event.ValidMethod(v.Method) {
		return ErrSnapshot
	}
	return nil
}

func validateReminderRow(rel relation) error {
	if rel.Calendar == "" || rel.Object == "" || rel.Event == "" || rel.UID == "" || rel.Owner == "" {
		return ErrSnapshot
	}
	return nil
}

func validateSubscriptionRow(row Row, rel relation) error {
	var v event.Subscription
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Calendar == "" || !event.ValidSubscriptionURL(v.URL) || v.RefreshInterval <= 0 {
		return ErrSnapshot
	}
	return nil
}

func validateShareRow(row Row, rel relation) error {
	var v event.CalendarShare
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Calendar == "" || !event.ValidSharePermission(v.Permission) || (v.GranteeSub == "" && v.GranteeEmail == "") {
		return ErrSnapshot
	}
	return nil
}

func validateRequestRow(rel relation) error {
	if rel.Calendar == "" || rel.Subject == "" {
		return ErrSnapshot
	}
	return nil
}

func validateResourceRow(scope storage.Scope, row Row, rel relation) error {
	var v event.Resource
	if jsonleer.Leer(row.JSON, &v) != nil || rel.Calendar == "" || !event.ValidResourceKind(v.Kind) || v.Name == "" || v.Capacity < 0 || (v.CreatedBy != scope.Subject && !slices.Contains(v.Managers, scope.Subject)) {
		return ErrSnapshot
	}
	return nil
}

func validateOutboxRow(rel relation) error {
	var payload map[string]json.RawMessage
	if json.Unmarshal(rel.Payload, &payload) != nil || payload == nil {
		return ErrSnapshot
	}
	return nil
}

// ValidateRow checks per-row scope, identity and table constraints. NewSnapshot
// additionally checks ownership and every reference against the full inventory.
func ValidateRow(scope storage.Scope, row Row) error { _, err := decodeRow(scope, row); return err }

func NewSnapshot(scope storage.Scope, rows []Row) (*Snapshot, error) {
	if !scope.Valid() || scope.Product != "calendar" {
		return nil, ErrSnapshot
	}
	all := make(map[string]Row, len(rows))
	for _, row := range rows {
		key := rowKey(row.Kind, row.ID)
		if _, found := all[key]; found {
			return nil, ErrSnapshot
		}
		row.JSON = slices.Clone(row.JSON)
		all[key] = row
	}
	return compose(scope, all, map[string]*relation{})
}

// compose es NewSnapshot sobre un mapa de filas, descodificando solo las que no tienen
// su relación en rels. La instantánea nueva se queda con rows y rels: cada relación
// tiene que salir del mismo buffer JSON de su fila (o de uno igual byte a byte), y rels
// no tiene claves que no estén en rows. Como NewSnapshot, valida todas las relaciones y
// que ninguna clave única se repita.
func compose(scope storage.Scope, rows map[string]Row, rels map[string]*relation) (*Snapshot, error) {
	if !scope.Valid() || scope.Product != "calendar" {
		return nil, ErrSnapshot
	}
	// Descodificar una fila no depende de las demás: se reparten entre los núcleos
	// (paralelo.Repartir). Con las 40.000 filas de 20.000 eventos que Sytue Office lee
	// de su base al abrir (local/almanaque), 0,55 s en uno y 0,2 en cuatro.
	pendientes := make([]string, 0, len(rows)-len(rels))
	for key := range rows {
		if _, found := rels[key]; !found {
			pendientes = append(pendientes, key)
		}
	}
	nuevas := make([]relation, len(pendientes))
	fallos := make([]error, len(pendientes))
	paralelo.Repartir(len(pendientes), func(i int) { nuevas[i], fallos[i] = decodeRow(scope, rows[pendientes[i]]) })
	for _, err := range fallos {
		if err != nil {
			return nil, err
		}
	}
	for i, key := range pendientes {
		rels[key] = &nuevas[i]
	}
	if len(rels) != len(rows) {
		return nil, ErrSnapshot
	}
	aux := map[string]bool{}
	for key, rel := range rels {
		if err := validateRelation(scope, rel, rels); err != nil {
			return nil, err
		}
		if rel.kind == "invitation" || rel.kind == "outbox" {
			aux[key] = true
		}
	}
	unicas, err := validateUnique(rels)
	if err != nil {
		return nil, err
	}
	return &Snapshot{scope: scope, rows: rows, rels: rels, unicas: unicas, aux: aux}, nil
}

func validateRelation(scope storage.Scope, rel *relation, all map[string]*relation) error {
	calendar := func(id string) (*relation, bool) { v, ok := all[rowKey("calendar", id)]; return v, ok }
	switch rel.kind {
	case "calendar":
		if rel.Owner != scope.Subject {
			id := strings.TrimPrefix(rel.Owner, "resource:")
			resource, ok := all[rowKey("resource", id)]
			if !ok || resource.Calendar != rel.ID || rel.Owner != "resource:"+resource.ID {
				return ErrSnapshot
			}
		}
	case "object", "subscription", "share", "request":
		if _, ok := calendar(rel.Calendar); !ok {
			return ErrSnapshot
		}
	case "event":
		object, ok := all[rowKey("object", rel.Object)]
		if !ok || object.Calendar != rel.Calendar || object.UID != rel.UID {
			return ErrSnapshot
		}
	case "attendee":
		if _, ok := all[rowKey("event", rel.Event)]; !ok {
			return ErrSnapshot
		}
	default:
		return validateAuxRelation(scope, rel, all)
	}
	return nil
}

func validateAuxRelation(scope storage.Scope, rel *relation, all map[string]*relation) error {
	calendar := func(id string) (*relation, bool) { v, ok := all[rowKey("calendar", id)]; return v, ok }
	switch rel.kind {
	case "invitation":
		value, own := all[rowKey("event", rel.Event)]
		if own && value.UID != rel.UID {
			return ErrSnapshot
		}
		if !own && rel.RecipientSub != scope.Subject {
			return ErrSnapshot
		}
	case "reminder":
		value, ok := all[rowKey("event", rel.Event)]
		owner, found := calendar(rel.Calendar)
		if !ok || !found || value.Calendar != rel.Calendar || value.Object != rel.Object || value.UID != rel.UID || rel.Owner != owner.Owner {
			return ErrSnapshot
		}
	case "resource":
		owner, ok := calendar(rel.Calendar)
		if !ok || owner.Owner != "resource:"+rel.ID {
			return ErrSnapshot
		}
	case "outbox":
		return validateOutboxRoute(scope, rel, all)
	default:
		return ErrSnapshot
	}
	return nil
}

func validateOutboxRoute(scope storage.Scope, rel *relation, all map[string]*relation) error {
	var route struct {
		Owner      string `json:"owner_sub"`
		Calendar   string `json:"calendar_id"`
		Event      string `json:"event_id"`
		Invitation string `json:"invitation_id"`
		Resource   string `json:"resource_id"`
	}
	if json.Unmarshal(rel.Payload, &route) != nil || (route.Owner != "" && route.Owner != scope.Subject) {
		return ErrSnapshot
	}
	own := route.Owner == scope.Subject
	for kind, id := range map[string]string{"calendar": route.Calendar, "event": route.Event, "invitation": route.Invitation, "resource": route.Resource} {
		if id != "" {
			if _, ok := all[rowKey(kind, id)]; ok {
				own = true
			} else {
				return ErrSnapshot
			}
		}
	}
	if !own {
		return ErrSnapshot
	}
	return nil
}

func (s *Snapshot) Scope() storage.Scope { return s.scope }

// Rows returns deterministic, independent copies, never references to the source.
func (s *Snapshot) Rows() []Row {
	rows := make([]Row, 0, len(s.rows))
	for _, row := range s.rows {
		row.JSON = slices.Clone(row.JSON)
		rows = append(rows, row)
	}
	slices.SortFunc(rows, func(a, b Row) int { return strings.Compare(rowKey(a.Kind, a.ID), rowKey(b.Kind, b.ID)) })
	return rows
}

// camposDeClaves son los campos de una fila que solo miran sus claves únicas
// (clavesDe), con los nombres y tipos de siempre; los demás están en su relación.
type camposDeClaves struct {
	Name         string     `json:"name"`
	Resource     string     `json:"resource_name"`
	Email        string     `json:"email"`
	GranteeEmail string     `json:"grantee_email"`
	GranteeSub   string     `json:"grantee_sub"`
	Default      bool       `json:"is_default"`
	RecurrenceID *time.Time `json:"recurrence_id"`
}

// clavesDe son las claves que una fila de esa clase no puede repetir con otra fila viva:
// el nombre de un calendario de su dueño y su calendario por defecto, el UID y el recurso
// de un objeto en su calendario, cada ocurrencia de un evento, cada asistente de un
// evento… nil si la fila está borrada. rel y campos son lo descodificado de la fila.
func clavesDe(kind string, rel *relation, campos camposDeClaves) []string {
	if rel.DeletedAt != nil {
		return nil
	}
	keys := []string{}
	switch kind {
	case "calendar":
		keys = append(keys, "calendar-name\x00"+rel.Owner+"\x00"+strings.ToLower(campos.Name))
		if campos.Default {
			keys = append(keys, "calendar-default\x00"+rel.Owner)
		}
	case "object":
		keys = append(keys, "object-uid\x00"+rel.Calendar+"\x00"+rel.UID, "object-resource\x00"+rel.Calendar+"\x00"+campos.Resource)
	case "event":
		instance := "master"
		if campos.RecurrenceID != nil {
			instance = campos.RecurrenceID.UTC().Format(time.RFC3339Nano)
		}
		keys = append(keys, "event-instance\x00"+rel.Object+"\x00"+instance)
	case "attendee":
		keys = append(keys, "attendee\x00"+rel.Event+"\x00"+strings.ToLower(campos.Email))
	case "subscription":
		keys = append(keys, "subscription\x00"+rel.Calendar)
	case "share":
		keys = append(keys, "share\x00"+rel.Calendar+"\x00"+campos.GranteeEmail+"\x00"+campos.GranteeSub)
	case "resource":
		keys = append(keys, "resource\x00"+rel.Calendar)
	}
	return keys
}

// validateUnique comprueba que ninguna clave única de una fila viva se repita, y da de
// cada una la fila que la tiene.
func validateUnique(rels map[string]*relation) (map[string]string, error) {
	seen := make(map[string]string, len(rels)) // casi todas las filas vivas tienen una
	for row, rel := range rels {
		for _, key := range rel.unicas {
			if _, repetida := seen[key]; repetida {
				return nil, ErrSnapshot
			}
			seen[key] = row
		}
	}
	return seen, nil
}

// relacion es lo ya descodificado de row si es la fila de s byte a byte; si no, la
// descodifica.
func (s *Snapshot) relacion(row Row) (*relation, error) {
	key := rowKey(row.Kind, row.ID)
	if rel, found := s.rels[key]; found && bytes.Equal(s.rows[key].JSON, row.JSON) {
		return rel, nil
	}
	rel, err := decodeRow(s.scope, row)
	return &rel, err
}

// propiosDe son las filas del objeto id (sus eventos y recordatorios, y los asistentes de
// esos eventos), sin la del objeto: lo que daba objectRows recorriendo y descodificando
// todas las filas cada vez.
func (s *Snapshot) propiosDe(id string) []string {
	s.propiosUna.Do(func() {
		propios := map[string][]string{}
		objetoDe := map[string]string{}
		for key, rel := range s.rels {
			if rel.kind == "event" || rel.kind == "reminder" {
				propios[rel.Object] = append(propios[rel.Object], key)
			}
			if rel.kind == "event" {
				objetoDe[rel.ID] = rel.Object
			}
		}
		for key, rel := range s.rels {
			if rel.kind != "attendee" {
				continue
			}
			if objeto, ok := objetoDe[rel.Event]; ok {
				propios[objeto] = append(propios[objeto], key)
			}
		}
		s.propios = propios
	})
	return s.propios[id]
}
