// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Bases es el cliente de Sytue Bases (services/bases, ADR 0068): bases, tablas, campos
// tipados, registros con enlaces, vistas guardadas, permisos y exportación. Es el
// espejo de `packages/api-clients/src/bases/index.ts`, ruta a ruta; el cable va en
// snake_case.
//
// El permiso lo decide SIEMPRE el servicio: el rol que devuelve sirve para pintar la
// interfaz, no para autorizar.
type Bases struct {
	c       *Client
	private BasesData
}

// NewBases crea el cliente sobre la raíz del servicio (ServiceURL(apex, "bases")).
func NewBases(servicio string, s Session, h *http.Client) *Bases {
	return &Bases{c: New(strings.TrimRight(servicio, "/")+"/api/v1", s, h)}
}

// Los roles de una base o de una tabla. Vacío en `BasesBase.Role` es «solo accede a
// alguna de sus tablas».
const (
	BasesOwner     = "owner"
	BasesEditor    = "editor"
	BasesCommenter = "commenter"
	BasesViewer    = "viewer"
)

// Los tipos de campo.
const (
	BasesKindText        = "text"
	BasesKindNumber      = "number"
	BasesKindDate        = "date"
	BasesKindCheckbox    = "checkbox"
	BasesKindSelect      = "select"
	BasesKindMultiselect = "multiselect"
	BasesKindLink        = "link"
	BasesKindFormula     = "formula"
	BasesKindAttachment  = "attachment"
	BasesKindURL         = "url"
	BasesKindEmail       = "email"
	BasesKindPhone       = "phone"
	BasesKindCurrency    = "currency"
	BasesKindRating      = "rating"
)

// Los tipos de vista.
const (
	BasesGrid    = "grid"
	BasesKanban  = "kanban"
	BasesForm    = "form"
	BasesGallery = "gallery"
)

// BasesBase es una base.
type BasesBase struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	OwnerSub    string `json:"owner_sub"`
	Role        string `json:"role"`
	// HostOrg es la organización que aloja una base compartida desde fuera; vacía en
	// las propias.
	HostOrg   string    `json:"host_org,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BasesField es un campo de una tabla.
type BasesField struct {
	ID          string   `json:"id"`
	TableID     string   `json:"table_id"`
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Choices     []string `json:"choices,omitempty"`
	LinkTableID string   `json:"link_table_id,omitempty"`
	// Formula y Result solo en un campo de fórmula: la expresión (referencias por id) y
	// el tipo de su resultado (`number` o `text`).
	Formula string `json:"formula,omitempty"`
	Result  string `json:"result,omitempty"`
	// Currency solo en un campo de moneda: su código ISO 4217 (EUR, USD…).
	Currency string `json:"currency,omitempty"`
	// Default es el valor con el que nace un registro que no trae este campo; en una
	// fecha puede ser BasesDefaultToday, el día de cada alta. nil = sin defecto.
	Default  any `json:"default,omitempty"`
	Position int `json:"position"`
}

// BasesDefaultToday es el defecto de una fecha que vale el día de cada alta.
const BasesDefaultToday = "today"

// BasesTable es una tabla con sus campos.
type BasesTable struct {
	ID       string       `json:"id"`
	BaseID   string       `json:"base_id"`
	Name     string       `json:"name"`
	Position int          `json:"position"`
	Role     string       `json:"role,omitempty"`
	Fields   []BasesField `json:"fields"`
}

// BasesAttachment es la ficha de un fichero adjunto; los bytes se piden aparte.
type BasesAttachment struct {
	ID        string    `json:"id"`
	RecordID  string    `json:"record_id"`
	FieldID   string    `json:"field_id"`
	Name      string    `json:"name"`
	Mime      string    `json:"mime"`
	Size      int64     `json:"size"`
	HasThumb  bool      `json:"has_thumb"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// BasesRecord es un registro. Data lleva lo que viaja por celda: string, float64, bool,
// []any (de cadenas) o nil.
type BasesRecord struct {
	ID          string                       `json:"id"`
	TableID     string                       `json:"table_id"`
	Data        map[string]any               `json:"data"`
	Links       map[string][]string          `json:"links"`
	Attachments map[string][]BasesAttachment `json:"attachments,omitempty"`
	Rev         int                          `json:"rev"`
	CreatedBy   string                       `json:"created_by"`
	UpdatedBy   string                       `json:"updated_by"`
	CreatedAt   time.Time                    `json:"created_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
}

// BasesRecordPage es una página de registros. NextCursor vacío = no hay más.
type BasesRecordPage struct {
	Fields        []BasesField  `json:"fields"`
	Records       []BasesRecord `json:"records"`
	Role          string        `json:"role"`
	NextCursor    string        `json:"next_cursor,omitempty"`
	Recalculating bool          `json:"recalculating,omitempty"`
}

// BasesFilter es una condición de una vista.
type BasesFilter struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

// BasesSort es un criterio de orden de una vista (`asc` o `desc`).
type BasesSort struct {
	Field string `json:"field"`
	Dir   string `json:"dir"`
}

// BasesViewConfig es lo que una vista guarda.
type BasesViewConfig struct {
	Filters []BasesFilter `json:"filters,omitempty"`
	Sort    []BasesSort   `json:"sort,omitempty"`
	GroupBy string        `json:"group_by,omitempty"`
	Fields  []string      `json:"fields,omitempty"`
	// Required son los campos del formulario que hay que rellenar para enviarlo.
	Required []string `json:"required,omitempty"`
}

// BasesFieldSummary es el resumen de una columna en el pie de la rejilla. Filled cuenta
// los registros con valor; Sum, Avg, Min y Max solo vienen en los numéricos con valor.
type BasesFieldSummary struct {
	Filled int64    `json:"filled"`
	Sum    *float64 `json:"sum,omitempty"`
	Avg    *float64 `json:"avg,omitempty"`
	Min    *float64 `json:"min,omitempty"`
	Max    *float64 `json:"max,omitempty"`
}

// BasesSummary es el pie de la rejilla: lo que pasa la vista ENTERA, no lo cargado.
type BasesSummary struct {
	Count  int64                        `json:"count"`
	Fields map[string]BasesFieldSummary `json:"fields"`
}

// BasesView es una vista guardada de una tabla.
type BasesView struct {
	ID        string          `json:"id"`
	TableID   string          `json:"table_id"`
	Name      string          `json:"name"`
	Kind      string          `json:"kind"`
	Config    BasesViewConfig `json:"config"`
	CreatedBy string          `json:"created_by"`
}

// BasesPermission es un acceso concedido. PrincipalKind: `user`, `group`, `tenant` o
// `external` (alguien de otra organización).
type BasesPermission struct {
	ID             string    `json:"id"`
	TableID        string    `json:"table_id,omitempty"`
	PrincipalKind  string    `json:"principal_kind"`
	PrincipalID    string    `json:"principal_id"`
	PrincipalLabel string    `json:"principal_label,omitempty"`
	Role           string    `json:"role"`
	CreatedBy      string    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
}

// BasesAuditEntry es una entrada de la traza de una base (`GET /bases/{id}/audit`, solo
// el propietario). Before y After son lo que guardó el servicio para esa acción: un
// objeto con `name`, una lista de ids, un valor… se leen según Action.
type BasesAuditEntry struct {
	ID       int64           `json:"id"`
	TableID  string          `json:"table_id,omitempty"`
	RecordID string          `json:"record_id,omitempty"`
	FieldID  string          `json:"field_id,omitempty"`
	Actor    string          `json:"actor"`
	Action   string          `json:"action"`
	Before   json.RawMessage `json:"before,omitempty"`
	After    json.RawMessage `json:"after,omitempty"`
	At       time.Time       `json:"at"`
}

// BasesConsumers son los productos a los que se concede una conexión (`BASES_CONSUMERS`).
// Solo Calcus lee una tabla entera; los demás, una vista.
var BasesConsumers = []string{"calcus", "drive", "erp", "web"}

// BasesConnection es una conexión de solo lectura hacia un consumidor. Token solo viene al
// crearla o al rotarla: el servicio guarda su huella.
type BasesConnection struct {
	ID         string     `json:"id"`
	TableID    string     `json:"table_id"`
	ViewID     string     `json:"view_id,omitempty"`
	Name       string     `json:"name"`
	Consumer   string     `json:"consumer"`
	Version    int        `json:"version"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	Reads      int64      `json:"reads"`
	LastReadAt *time.Time `json:"last_read_at,omitempty"`
	Token      string     `json:"token,omitempty"`
}

// BasesNewConnection es lo que se manda al crearla. ViewID vacío: la tabla entera.
type BasesNewConnection struct {
	Name     string `json:"name"`
	ViewID   string `json:"view_id,omitempty"`
	Days     int    `json:"days"`
	Consumer string `json:"consumer"`
}

// BasesGrant es lo que se manda al conceder: a una persona por `Email`, a un grupo por
// `PrincipalID`, a alguien de fuera por `Query` (su @usuario o su dirección).
type BasesGrant struct {
	PrincipalKind string `json:"principal_kind"`
	Role          string `json:"role"`
	PrincipalID   string `json:"principal_id,omitempty"`
	Email         string `json:"email,omitempty"`
	Query         string `json:"query,omitempty"`
	TableID       string `json:"table_id,omitempty"`
}

// BasesFormLink es un enlace público a un formulario. Token solo viene al crearlo.
type BasesFormLink struct {
	ID           string     `json:"id"`
	ViewID       string     `json:"view_id"`
	MaxResponses int        `json:"max_responses"`
	Responses    int        `json:"responses"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	CreatedBy    string     `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	Token        string     `json:"token,omitempty"`
}

// BasesNewField es un campo por crear.
type BasesNewField struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Choices     []string `json:"choices,omitempty"`
	LinkTableID string   `json:"link_table_id,omitempty"`
	Formula     string   `json:"formula,omitempty"`
	Result      string   `json:"result,omitempty"`
	// Currency solo en un campo de moneda; sin él, el servicio pone EUR.
	Currency string `json:"currency,omitempty"`
}

// BasesCell es una operación de celda: el valor (o los enlaces) y lo que se veía.
type BasesCell struct {
	Value    any      `json:"value,omitempty"`
	Links    []string `json:"links,omitempty"`
	Expected any      `json:"expected,omitempty"`
	// IfUnchanged: si la celda ya no es Expected, no se escribe.
	IfUnchanged bool `json:"-"`
}

// BasesCellResult es lo que contesta una operación de celda. Conflict: había un valor que
// quien escribe no había visto. Se ha pisado (gana el último), salvo que Rejected diga que
// no se ha escrito nada (IfUnchanged): Record es entonces lo que hay.
type BasesCellResult struct {
	Record   BasesRecord `json:"record"`
	Conflict bool        `json:"conflict"`
	Rejected bool        `json:"rejected"`
	Replayed bool        `json:"replayed"`
}

// BasesComment es un comentario de un registro. Los hilos son de un nivel: una respuesta
// lleva el `ParentID` de su raíz. Una raíz borrada que tiene respuestas llega como
// lápida (`Deleted`), sin texto ni autor. `CanDelete` solo decide si se PINTA el botón:
// el borrado lo vuelve a autorizar el servicio.
type BasesComment struct {
	ID         string    `json:"id"`
	RecordID   string    `json:"record_id"`
	ParentID   string    `json:"parent_id,omitempty"`
	AuthorSub  string    `json:"author_sub"`
	AuthorName string    `json:"author_name,omitempty"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	CanDelete  bool      `json:"can_delete"`
	Deleted    bool      `json:"deleted,omitempty"`
}

// BasesRealtimeVersion es la versión del contrato de tiempo real que habla este cliente.
const BasesRealtimeVersion = 1

func (b *Bases) enviar(ctx context.Context, metodo, ruta string, cuerpo any) (*http.Response, error) {
	r := Request{Method: metodo, Path: ruta}
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			return nil, err
		}
		r.Body, r.Header = datos, http.Header{"Content-Type": {"application/json"}}
	}
	return b.c.Do(ctx, r)
}

func (b *Bases) sinCuerpo(ctx context.Context, metodo, ruta string, cuerpo any) error {
	resp, err := b.enviar(ctx, metodo, ruta, cuerpo)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func basesJSON[T any](ctx context.Context, b *Bases, metodo, ruta string, cuerpo any) (T, error) {
	var out T
	resp, err := b.enviar(ctx, metodo, ruta, cuerpo)
	if err != nil {
		return out, err
	}
	defer func() { _ = resp.Body.Close() }()
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}

type nombreYDescripcion struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListBases son las bases a las que se tiene acceso.
func (b *Bases) ListBases(ctx context.Context) ([]BasesBase, error) {
	if b.private != nil {
		return b.private.ListBases(ctx)
	}
	return basesJSON[[]BasesBase](ctx, b, http.MethodGet, "/bases", nil)
}

// CreateBase crea una base, de la que quien llama es propietario.
func (b *Bases) CreateBase(ctx context.Context, nombre string) (BasesBase, error) {
	if b.private != nil {
		return b.private.CreateBase(ctx, nombre)
	}
	return basesJSON[BasesBase](ctx, b, http.MethodPost, "/bases", nombreYDescripcion{Name: nombre})
}

// GetBase lee una base. Quien solo accede a alguna tabla recibe un 404.
func (b *Bases) GetBase(ctx context.Context, id string) (BasesBase, error) {
	if b.private != nil {
		return b.private.GetBase(ctx, id)
	}
	return basesJSON[BasesBase](ctx, b, http.MethodGet, "/bases/"+url.PathEscape(id), nil)
}

// UpdateBase cambia el nombre y la descripción (solo el propietario).
func (b *Bases) UpdateBase(ctx context.Context, id, nombre, descripcion string) error {
	if b.private != nil {
		return b.private.UpdateBase(ctx, id, nombre, descripcion)
	}
	return b.sinCuerpo(ctx, http.MethodPatch, "/bases/"+url.PathEscape(id), nombreYDescripcion{nombre, descripcion})
}

// DeleteBase borra la base con sus tablas y registros (solo el propietario).
func (b *Bases) DeleteBase(ctx context.Context, id string) error {
	if b.private != nil {
		return b.private.DeleteBase(ctx, id)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/bases/"+url.PathEscape(id), nil)
}

// ListTables son las tablas de una base que quien llama puede leer.
func (b *Bases) ListTables(ctx context.Context, base string) ([]BasesTable, error) {
	if b.private != nil {
		return b.private.ListTables(ctx, base)
	}
	return basesJSON[[]BasesTable](ctx, b, http.MethodGet, "/bases/"+url.PathEscape(base)+"/tables", nil)
}

// CreateTable crea una tabla (solo el propietario).
func (b *Bases) CreateTable(ctx context.Context, base, nombre string) (BasesTable, error) {
	if b.private != nil {
		return b.private.CreateTable(ctx, base, nombre)
	}
	return basesJSON[BasesTable](ctx, b, http.MethodPost, "/bases/"+url.PathEscape(base)+"/tables", map[string]string{"name": nombre})
}

// RenameTable renombra una tabla.
func (b *Bases) RenameTable(ctx context.Context, tabla, nombre string) error {
	if b.private != nil {
		return b.private.RenameTable(ctx, tabla, nombre)
	}
	return b.sinCuerpo(ctx, http.MethodPatch, "/tables/"+url.PathEscape(tabla), map[string]string{"name": nombre})
}

// DeleteTable borra una tabla y sus registros.
func (b *Bases) DeleteTable(ctx context.Context, tabla string) error {
	if b.private != nil {
		return b.private.DeleteTable(ctx, tabla)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/tables/"+url.PathEscape(tabla), nil)
}

// CreateField añade un campo a una tabla.
func (b *Bases) CreateField(ctx context.Context, tabla string, campo BasesNewField) (BasesField, error) {
	if b.private != nil {
		return b.private.CreateField(ctx, tabla, campo)
	}
	return basesJSON[BasesField](ctx, b, http.MethodPost, "/tables/"+url.PathEscape(tabla)+"/fields", campo)
}

// RenameField renombra un campo.
func (b *Bases) RenameField(ctx context.Context, campo, nombre string) error {
	if b.private != nil {
		return b.private.RenameField(ctx, campo, nombre)
	}
	return b.sinCuerpo(ctx, http.MethodPatch, "/fields/"+url.PathEscape(campo), map[string]string{"name": nombre})
}

// SetFieldFormula cambia la expresión de un campo de fórmula (referencias por id, como
// la guarda el servicio, que la valida y recalcula la tabla). El tipo del resultado no
// cambia: el servicio no lo deja cambiar por aquí.
func (b *Bases) SetFieldFormula(ctx context.Context, campo, formula string) error {
	if d, ok := b.private.(BasesSchemaData); ok {
		return d.SetFieldFormula(ctx, campo, formula)
	}
	return b.sinCuerpo(ctx, http.MethodPatch, "/fields/"+url.PathEscape(campo), map[string]string{"formula": formula})
}

// SetFieldChoices sustituye las opciones de un campo de selección, en ese orden. Una
// opción que se quita no se borra de los registros: se queda como «retirada».
func (b *Bases) SetFieldChoices(ctx context.Context, campo string, opciones []string) error {
	if d, ok := b.private.(BasesSchemaData); ok {
		return d.SetFieldChoices(ctx, campo, opciones)
	}
	return b.sinCuerpo(ctx, http.MethodPatch, "/fields/"+url.PathEscape(campo), map[string][]string{"choices": opciones})
}

// ReorderFields fija el orden de TODOS los campos de una tabla. Si no son exactamente
// los de la tabla (otra persona añadió o borró uno), el servicio contesta 409.
func (b *Bases) ReorderFields(ctx context.Context, tabla string, campos []string) error {
	if d, ok := b.private.(BasesSchemaData); ok {
		return d.ReorderFields(ctx, tabla, campos)
	}
	return b.sinCuerpo(ctx, http.MethodPut, "/tables/"+url.PathEscape(tabla)+"/field-order", map[string][]string{"fields": campos})
}

// SetFieldDefault fija el valor por defecto de un campo (solo el propietario); nil lo
// quita. La clave viaja siempre: un `null` es «quítalo», no «no lo toques».
func (b *Bases) SetFieldDefault(ctx context.Context, campo string, valor any) error {
	return b.sinCuerpo(ctx, http.MethodPatch, "/fields/"+url.PathEscape(campo), map[string]any{"default": valor})
}

// DeleteField borra un campo y sus valores.
func (b *Bases) DeleteField(ctx context.Context, campo string) error {
	if b.private != nil {
		return b.private.DeleteField(ctx, campo)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/fields/"+url.PathEscape(campo), nil)
}

// ListRecords pide UNA página de registros (nunca la tabla entera): `cursor` es el
// `NextCursor` de la anterior, `vista` una vista guardada (su filtro y su orden los
// ejecuta el servicio) y `limite` el tamaño de página. Vacíos o cero, no se mandan.
func (b *Bases) ListRecords(ctx context.Context, tabla, vista, cursor string, limite int) (BasesRecordPage, error) {
	return b.ListRecordsCon(ctx, tabla, vista, cursor, limite, BasesLectura{})
}

// BasesLectura es lo que una lectura pide además de la vista SIN guardarlo en ella: una
// búsqueda libre (`q`) y un orden (`sort`, `campo:asc|desc` separados por comas) que
// sustituye al de la vista. Los resuelve el servicio sobre la tabla entera.
type BasesLectura struct {
	Q, Sort string
	// Today es el día de quien mira (AAAA-MM-DD), para los filtros relativos a hoy.
	Today string
}

// consulta es la lectura como parámetros de la URL; lo vacío no se manda.
func (l BasesLectura) consulta(vista string) url.Values {
	q := url.Values{}
	for k, v := range map[string]string{"q": l.Q, "sort": l.Sort, "today": l.Today, "view": vista} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return q
}

// ListRecordsCon es ListRecords con búsqueda y orden de un momento; lo vacío no se manda.
func (b *Bases) ListRecordsCon(ctx context.Context, tabla, vista, cursor string, limite int, l BasesLectura) (BasesRecordPage, error) {
	if d, ok := b.private.(BasesQueryData); ok {
		return d.ListRecordsCon(ctx, tabla, vista, cursor, limite, l)
	}
	if b.private != nil {
		// La búsqueda y el orden de un momento los resuelve el servicio sobre la tabla
		// en claro; los datos privados no salen del dispositivo para eso.
		if l.Q != "" || l.Sort != "" {
			return BasesRecordPage{}, ErrPrivateBasesOperation
		}
		return b.private.ListRecords(ctx, tabla, vista, cursor, limite)
	}
	q := l.consulta(vista)
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if limite > 0 {
		q.Set("limit", strconv.Itoa(limite))
	}
	return JSON[BasesRecordPage](ctx, b.c, Request{Path: "/tables/" + url.PathEscape(tabla) + "/records", Query: q})
}

// CreateRecord crea un registro. Lleva el día del dispositivo (`?today=`): es el de un
// campo con defecto «hoy», que con el del servidor saldría ayer cada noche en Europa.
func (b *Bases) CreateRecord(ctx context.Context, tabla string, datos map[string]any, enlaces map[string][]string) (BasesRecord, error) {
	if b.private != nil {
		return b.private.CreateRecord(ctx, tabla, datos, enlaces)
	}
	if datos == nil {
		datos = map[string]any{}
	}
	cuerpo := map[string]any{"data": datos}
	if enlaces != nil {
		cuerpo["links"] = enlaces
	}
	cuerpoJSON, err := json.Marshal(cuerpo)
	if err != nil {
		return BasesRecord{}, err
	}
	return JSON[BasesRecord](ctx, b.c, Request{
		Method: http.MethodPost, Path: "/tables/" + url.PathEscape(tabla) + "/records",
		Query: url.Values{"today": {time.Now().Format(time.DateOnly)}}, Body: cuerpoJSON,
		Header: http.Header{"Content-Type": {"application/json"}},
	})
}

// DuplicateRecord copia un registro (sus valores y enlaces; los adjuntos no) en uno
// nuevo de su tabla y lo devuelve.
func (b *Bases) DuplicateRecord(ctx context.Context, registro string) (BasesRecord, error) {
	return basesJSON[BasesRecord](ctx, b, http.MethodPost, "/records/"+url.PathEscape(registro)+"/duplicate", nil)
}

// Summary es el pie de la rejilla: cuántos registros pasan la vista y la lectura del
// momento, y las cifras de cada columna, calculadas por el servicio sobre todos ellos.
func (b *Bases) Summary(ctx context.Context, tabla, vista string, l BasesLectura) (BasesSummary, error) {
	return JSON[BasesSummary](ctx, b.c, Request{Path: "/tables/" + url.PathEscape(tabla) + "/summary", Query: l.consulta(vista)})
}

// GetRecord lee un registro.
func (b *Bases) GetRecord(ctx context.Context, registro string) (BasesRecord, error) {
	if b.private != nil {
		return b.private.GetRecord(ctx, registro)
	}
	return basesJSON[BasesRecord](ctx, b, http.MethodGet, "/records/"+url.PathEscape(registro), nil)
}

// WriteCell escribe UN campo sin pedir la versión del registro: dos personas en celdas
// distintas no se estorban; en la misma gana quien escribe después y `Conflict` lo
// dice, o no se escribe si se pide `IfUnchanged`. `op` (UUID) hace la operación idempotente.
func (b *Bases) WriteCell(ctx context.Context, registro, campo string, celda BasesCell, op string) (BasesCellResult, error) {
	if b.private != nil {
		return b.private.WriteCell(ctx, registro, campo, celda, op)
	}
	// `expected` viaja SIEMPRE, también cuando es null: es lo que se veía en la celda.
	cuerpo := map[string]any{"expected": celda.Expected}
	if celda.Links != nil {
		cuerpo["links"] = celda.Links
	} else {
		cuerpo["value"] = celda.Value
	}
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return BasesCellResult{}, err
	}
	consulta := url.Values{"v": {strconv.Itoa(BasesRealtimeVersion)}}
	if celda.IfUnchanged {
		consulta.Set("on_conflict", "reject")
	}
	return JSON[BasesCellResult](ctx, b.c, Request{
		Method: http.MethodPut,
		Path:   "/records/" + url.PathEscape(registro) + "/cells/" + url.PathEscape(campo),
		Query:  consulta,
		Body:   datos,
		Header: http.Header{"Content-Type": {"application/json"}, "Idempotency-Key": {op}},
	})
}

// DeleteRecord borra un registro. `forzar` quita además los enlaces que apuntan a él
// (solo el propietario); sin él, un registro enlazado contesta 409 `referenced`.
func (b *Bases) DeleteRecord(ctx context.Context, registro string, forzar bool) error {
	if b.private != nil {
		return b.private.DeleteRecord(ctx, registro, forzar)
	}
	ruta := "/records/" + url.PathEscape(registro)
	if forzar {
		ruta += "?force=true"
	}
	return b.sinCuerpo(ctx, http.MethodDelete, ruta, nil)
}

// ListComments son los comentarios de un registro, planos y en orden (los lee quien lee
// el registro).
func (b *Bases) ListComments(ctx context.Context, registro string) ([]BasesComment, error) {
	if d, ok := b.private.(BasesCommentData); ok {
		return d.ListComments(ctx, registro)
	}
	return basesJSON[[]BasesComment](ctx, b, http.MethodGet, "/records/"+url.PathEscape(registro)+"/comments", nil)
}

// CreateComment comenta un registro (rol comentarista o superior). `padre` no vacío
// responde a un comentario raíz.
func (b *Bases) CreateComment(ctx context.Context, registro, cuerpo, padre string) (BasesComment, error) {
	if d, ok := b.private.(BasesCommentData); ok {
		return d.CreateComment(ctx, registro, cuerpo, padre)
	}
	pedido := map[string]string{"body": cuerpo}
	if padre != "" {
		pedido["parent_id"] = padre
	}
	return basesJSON[BasesComment](ctx, b, http.MethodPost, "/records/"+url.PathEscape(registro)+"/comments", pedido)
}

// DeleteComment borra un comentario: quien lo escribió o quien modera.
func (b *Bases) DeleteComment(ctx context.Context, comentario string) error {
	if d, ok := b.private.(BasesCommentData); ok {
		return d.DeleteComment(ctx, comentario)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/comments/"+url.PathEscape(comentario), nil)
}

// ListViews son las vistas guardadas de una tabla.
func (b *Bases) ListViews(ctx context.Context, tabla string) ([]BasesView, error) {
	if b.private != nil {
		return b.private.ListViews(ctx, tabla)
	}
	return basesJSON[[]BasesView](ctx, b, http.MethodGet, "/tables/"+url.PathEscape(tabla)+"/views", nil)
}

// CreateView guarda una vista.
func (b *Bases) CreateView(ctx context.Context, tabla, nombre, tipo string, cfg BasesViewConfig) (BasesView, error) {
	if b.private != nil {
		return b.private.CreateView(ctx, tabla, nombre, tipo, cfg)
	}
	return basesJSON[BasesView](ctx, b, http.MethodPost, "/tables/"+url.PathEscape(tabla)+"/views",
		map[string]any{"name": nombre, "kind": tipo, "config": cfg})
}

// UpdateView cambia el nombre y la configuración de una vista guardada. El tipo no se
// cambia (el servicio no lo admite): de él cuelgan los enlaces de formulario y las conexiones.
func (b *Bases) UpdateView(ctx context.Context, vista, nombre string, cfg BasesViewConfig) (BasesView, error) {
	if d, ok := b.private.(BasesSchemaData); ok {
		return d.UpdateView(ctx, vista, nombre, cfg)
	}
	return basesJSON[BasesView](ctx, b, http.MethodPatch, "/views/"+url.PathEscape(vista),
		map[string]any{"name": nombre, "config": cfg})
}

// DeleteView borra una vista.
func (b *Bases) DeleteView(ctx context.Context, vista string) error {
	if b.private != nil {
		return b.private.DeleteView(ctx, vista)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/views/"+url.PathEscape(vista), nil)
}

// ListFormLinks son los enlaces públicos de una vista de formulario.
func (b *Bases) ListFormLinks(ctx context.Context, vista string) ([]BasesFormLink, error) {
	if b.private != nil {
		return b.private.ListFormLinks(ctx, vista)
	}
	return basesJSON[[]BasesFormLink](ctx, b, http.MethodGet, "/views/"+url.PathEscape(vista)+"/form-links", nil)
}

// CreateFormLink crea un enlace público (solo el propietario). Su `Token` no se puede
// volver a leer. `maximo` cero deja el del servicio.
func (b *Bases) CreateFormLink(ctx context.Context, vista string, maximo int) (BasesFormLink, error) {
	if b.private != nil {
		return b.private.CreateFormLink(ctx, vista, maximo)
	}
	cuerpo := map[string]int{}
	if maximo > 0 {
		cuerpo["max_responses"] = maximo
	}
	return basesJSON[BasesFormLink](ctx, b, http.MethodPost, "/views/"+url.PathEscape(vista)+"/form-links", cuerpo)
}

// RevokeFormLink cierra un enlace público al instante.
func (b *Bases) RevokeFormLink(ctx context.Context, enlace string) error {
	if b.private != nil {
		return b.private.RevokeFormLink(ctx, enlace)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/form-links/"+url.PathEscape(enlace), nil)
}

// ListPermissions es quién tiene acceso a la base (solo el propietario).
func (b *Bases) ListPermissions(ctx context.Context, base string) ([]BasesPermission, error) {
	if b.private != nil {
		return b.private.ListPermissions(ctx, base)
	}
	return basesJSON[[]BasesPermission](ctx, b, http.MethodGet, "/bases/"+url.PathEscape(base)+"/permissions", nil)
}

// GrantPermission concede acceso. 422 `not_a_member` si la dirección no es de la
// organización; 422 `is_member` si el «externo» resulta ser de la propia.
func (b *Bases) GrantPermission(ctx context.Context, base string, g BasesGrant) (BasesPermission, error) {
	if b.private != nil {
		return b.private.GrantPermission(ctx, base, g)
	}
	return basesJSON[BasesPermission](ctx, b, http.MethodPost, "/bases/"+url.PathEscape(base)+"/permissions", g)
}

// RevokePermission retira un acceso.
func (b *Bases) RevokePermission(ctx context.Context, base, permiso string) error {
	if b.private != nil {
		return b.private.RevokePermission(ctx, base, permiso)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/bases/"+url.PathEscape(base)+"/permissions/"+url.PathEscape(permiso), nil)
}

// Las conexiones de solo lectura las concede el propietario. Una base privada no las tiene:
// quien lee es otro servicio, y no puede abrirla.

// ListConnections son las conexiones de la base, también las revocadas y caducadas.
func (b *Bases) ListConnections(ctx context.Context, base string) ([]BasesConnection, error) {
	if b.private != nil {
		return nil, ErrPrivateBasesOperation
	}
	return basesJSON[[]BasesConnection](ctx, b, http.MethodGet, "/bases/"+url.PathEscape(base)+"/connections", nil)
}

// CreateConnection concede la lectura de una tabla, o de una vista, a un producto.
func (b *Bases) CreateConnection(ctx context.Context, tabla string, c BasesNewConnection) (BasesConnection, error) {
	if b.private != nil {
		return BasesConnection{}, ErrPrivateBasesOperation
	}
	return basesJSON[BasesConnection](ctx, b, http.MethodPost, "/tables/"+url.PathEscape(tabla)+"/connections", c)
}

// RotateConnection cambia el token y lo devuelve: el anterior deja de valer en el acto.
func (b *Bases) RotateConnection(ctx context.Context, conexion string) (string, error) {
	if b.private != nil {
		return "", ErrPrivateBasesOperation
	}
	r, err := basesJSON[BasesConnection](ctx, b, http.MethodPost, "/connections/"+url.PathEscape(conexion)+"/rotate", nil)
	return r.Token, err
}

// RevokeConnection la cierra al instante.
func (b *Bases) RevokeConnection(ctx context.Context, conexion string) error {
	if b.private != nil {
		return ErrPrivateBasesOperation
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/connections/"+url.PathEscape(conexion), nil)
}

// ListAudit es la traza de la base, de la más reciente a la más antigua (solo el
// propietario). antes > 0 pide las anteriores a esa entrada; limite <= 0 deja el del
// servicio.
func (b *Bases) ListAudit(ctx context.Context, base string, antes int64, limite int) ([]BasesAuditEntry, error) {
	if b.private != nil {
		// La traza la escribe el servicio sobre las bases en claro: una base privada no
		// tiene allí ni registros ni traza que enseñar. Salvo la que lleve el dispositivo
		// (Sytue Office, B-06).
		if d, ok := b.private.(BasesAuditData); ok {
			return d.ListAudit(ctx, base, antes, limite)
		}
		return nil, ErrPrivateBasesOperation
	}
	q := url.Values{}
	if antes > 0 {
		q.Set("before", strconv.FormatInt(antes, 10))
	}
	if limite > 0 {
		q.Set("limit", strconv.Itoa(limite))
	}
	resp, err := b.c.Do(ctx, Request{Path: "/bases/" + url.PathEscape(base) + "/audit", Query: q})
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var out []BasesAuditEntry
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}

// MyGroups son los grupos de quien llama, para ofrecerlos al compartir.
func (b *Bases) MyGroups(ctx context.Context) ([]string, error) {
	if b.private != nil {
		return b.private.MyGroups(ctx)
	}
	r, err := basesJSON[struct {
		Groups []string `json:"groups"`
	}](ctx, b, http.MethodGet, "/groups", nil)
	return r.Groups, err
}

// TransferBase da la propiedad a otra persona de la organización, por su dirección.
// Quien llama queda como editor.
func (b *Bases) TransferBase(ctx context.Context, base, email string) error {
	if b.private != nil {
		return b.private.TransferBase(ctx, base, email)
	}
	return b.sinCuerpo(ctx, http.MethodPost, "/bases/"+url.PathEscape(base)+"/transfer", map[string]string{"email": email})
}

// Export baja una tabla entera en `csv` o `json`. Cerrar el cuerpo es cosa de quien
// llama. Los campos de enlace salen con sus valores, no con ids.
func (b *Bases) Export(ctx context.Context, tabla, formato string) (io.ReadCloser, error) {
	return b.ExportCon(ctx, tabla, formato, "", BasesLectura{})
}

// ExportCon exporta lo que se ve: los registros que pasan la vista y la lectura del
// momento, en su orden (sin vista ni lectura, la tabla entera).
func (b *Bases) ExportCon(ctx context.Context, tabla, formato, vista string, l BasesLectura) (io.ReadCloser, error) {
	if b.private != nil {
		// El dispositivo exporta la tabla entera que guarda, como hasta ahora: los
		// filtros de una vista los ejecuta el servicio sobre los datos en claro.
		return b.private.Export(ctx, tabla, formato)
	}
	q := l.consulta(vista)
	q.Set("format", formato)
	resp, err := b.c.Do(ctx, Request{Path: "/tables/" + url.PathEscape(tabla) + "/export", Query: q})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// MaxBytesAdjuntoBases es lo más que pesa un adjunto (`MAX_BYTES_ADJUNTO` de la web):
// el servicio rechaza uno mayor con un 413, y así se avisa antes de subirlo.
const MaxBytesAdjuntoBases = 20 << 20

// MaxBytesCSVBases es lo más que pesa un CSV que se importa (`MAX_BYTES_CSV`).
const MaxBytesCSVBases = 5 << 20

// UploadAttachment sube un fichero a un campo de adjuntos de un registro. El tipo lo
// decide el servicio por el contenido, no por la extensión ni por quien sube.
func (b *Bases) UploadAttachment(ctx context.Context, registro, campo, nombre string, datos []byte) (BasesAttachment, error) {
	if d, ok := b.private.(BasesAttachmentData); ok {
		return d.UploadAttachment(ctx, registro, campo, nombre, datos)
	}
	var out BasesAttachment
	resp, err := b.c.Do(ctx, Request{
		Method: http.MethodPost, Path: "/records/" + url.PathEscape(registro) + "/attachments",
		Query:  url.Values{"field": {campo}, "name": {nombre}},
		Header: http.Header{"Content-Type": {"application/octet-stream"}}, Body: datos,
	})
	if err != nil {
		return out, err
	}
	defer func() { _ = resp.Body.Close() }()
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}

// DownloadAttachment baja un adjunto. Cerrar el cuerpo es cosa de quien llama.
func (b *Bases) DownloadAttachment(ctx context.Context, registro, adjunto string) (io.ReadCloser, error) {
	if d, ok := b.private.(BasesAttachmentData); ok {
		return d.DownloadAttachment(ctx, registro, adjunto)
	}
	resp, err := b.c.Do(ctx, Request{Path: "/records/" + url.PathEscape(registro) + "/attachments/" + url.PathEscape(adjunto)})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// DownloadThumb baja la miniatura de un adjunto de imagen (la portada de una tarjeta de
// galería): nunca el original, que puede pesar 20 MB. Cerrar el cuerpo es cosa de quien llama.
func (b *Bases) DownloadThumb(ctx context.Context, registro, adjunto string) (io.ReadCloser, error) {
	if d, ok := b.private.(BasesAttachmentData); ok {
		return d.DownloadThumb(ctx, registro, adjunto)
	}
	resp, err := b.c.Do(ctx, Request{Path: "/records/" + url.PathEscape(registro) + "/attachments/" + url.PathEscape(adjunto) + "/thumb"})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// DeleteAttachment borra un adjunto de un registro.
func (b *Bases) DeleteAttachment(ctx context.Context, registro, adjunto string) error {
	if d, ok := b.private.(BasesAttachmentData); ok {
		return d.DeleteAttachment(ctx, registro, adjunto)
	}
	return b.sinCuerpo(ctx, http.MethodDelete, "/records/"+url.PathEscape(registro)+"/attachments/"+url.PathEscape(adjunto), nil)
}

// ImportCSV crea una tabla nueva a partir de un CSV con fila de cabecera (solo el
// propietario). Devuelve la tabla creada.
func (b *Bases) ImportCSV(ctx context.Context, base, nombre string, csv []byte) (BasesTable, error) {
	if d, ok := b.private.(BasesImportData); ok {
		return d.ImportCSV(ctx, base, nombre, csv)
	}
	var out BasesTable
	resp, err := b.c.Do(ctx, Request{
		Method: http.MethodPost, Path: "/bases/" + url.PathEscape(base) + "/import",
		Query:  url.Values{"name": {nombre}},
		Header: http.Header{"Content-Type": {"text/csv"}}, Body: csv,
	})
	if err != nil {
		return out, err
	}
	defer func() { _ = resp.Body.Close() }()
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}
