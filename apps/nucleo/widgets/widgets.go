// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package widgets supplies bounded, non-secret snapshots to native OS widget
// extensions. Providers never receive tokens, message text or arbitrary links: a row
// carries at most an opaque route INSIDE its own app (Item.Route), never a URL.
package widgets

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"math/bits"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const (
	// Version is shared with the WidgetKit, Android and desktop providers. La 2 (del
	// 2026-11-06) lleva en `generation` la ÉPOCA de identidad, no la marca de sesión, y
	// vive hasta 24 h. La 3 (2026-11-24) añade a cada fila su ruta opaca dentro de la
	// app (`route`): los lectores solo aceptan la 3 (ADR 0078, enmiendas). Un snapshot 2
	// que siga en disco no se enseña: lo de Drive salía del servidor congelado.
	Version = 3
	// MaxAge es la caducidad máxima: pasado un día el widget se oculta. Los quince
	// widgets enseñan «lo de hoy», y pasado un día enseñarían el hoy de ayer como si fuera
	// el de hoy; es también el horizonte en que el sistema concede varias rondas en
	// segundo plano a una app usada, y acota lo que enseña un teléfono olvidado. Por
	// debajo, el lector enseña el último dato con «Actualizado hace X» (Rancio).
	MaxAge = 24 * time.Hour
	// Vigencia es la caducidad de lo que publica el Publicador: la máxima. Con la app
	// viva su latido (10 min) lo renueva; con la app parada, el widget enseña el último
	// dato con su antigüedad hasta MaxAge.
	Vigencia = MaxAge
	// Fresco: por debajo de esto el dato se considera vivo y el lector no dice de cuándo
	// es. A partir de aquí es Rancio y lo dice.
	Fresco = 15 * time.Minute
	// RenovarTras: un payload idéntico, con la misma época, no se reescribe si el
	// anterior tiene menos de esto. Pasado, se reescribe aunque no cambie nada, para
	// que `updated_at` diga cuándo se comprobó (y el «Actualizado hace X» no mienta).
	// Va con el latido del Publicador: una app abierta y quieta reescribe cada 10 min.
	RenovarTras = 10 * time.Minute
	// vidaParaReusar: tampoco se deja sin reescribir un snapshot que caducaría antes
	// de la siguiente ronda del Publicador —su latido, más lo que puede esperar un
	// aviso y lo que puede tardar la ronda—.
	vidaParaReusar   = LatidoWidget + EsperaMaxWidget + PlazoWidget
	MaxItems         = 8
	MaxTitleBytes    = 120
	MaxSubtitleBytes = 160
	MaxBadgeBytes    = 24
	// MaxRouteBytes acota la ruta de una fila: la de un fichero de Drive lleva su nombre
	// escapado (tres bytes por cada uno que no sea ASCII sin reservar).
	MaxRouteBytes = 512
	maxTimestamp  = 10_000_000_000
	maxFileBytes  = 16 << 10
)

var (
	// ErrPrivate means the session changed, is closed or has OS unlock enabled.
	ErrPrivate = errors.New("widgets: private session")
	// ErrInvalid means an unsupported snapshot or malformed widget identifier.
	ErrInvalid    = errors.New("widgets: invalid snapshot")
	bundlePattern = regexp.MustCompile(`^eu\.sytue\.[a-z][a-z0-9]*$`)
	// Installed during platform initialization, before any snapshot is written.
	notifyPlatform = func(string) {}
	// ErrSinLector: en esta plataforma o en este paquete no hay ningún widget nativo que
	// lea el snapshot, así que no se escribe. Quien publica lo ignora.
	ErrSinLector = errors.New("widgets: no native widget reader on this platform")
	// lector dice si hay un proveedor nativo que lea los snapshots. Lo fija la
	// plataforma en su init: Android siempre (AppWidgetProvider del propio APK); iOS y
	// macOS solo si el host cargó el puente de WidgetKit, que empaquetar.sh enlaza
	// únicamente con SYTUE_WIDGETS_APPLE encendido. Windows y Linux, nunca: no hay una
	// superficie de widgets que leer (ADR 0078 en docs/decisions.md).
	lector = func() bool { return false }
)

// Disponible dice si escribir un snapshot sirve de algo aquí. Sin lector no se escribe
// ni se borra nada: ni ficheros que nadie lee ni el cerrojo de la suite en cada cambio.
func Disponible() bool { return hayLector() }

// lectorSimulado es lo que fija SimularLector: 0, nada (manda `lector`); 1, sí; 2, no.
// Es atómico porque se restaura al acabar un test mientras aún puede correr un borrado
// lanzado en segundo plano (ClearIf desde la suite), y `lector` no se toca después del
// init de la plataforma.
var lectorSimulado atomic.Int32

func hayLector() bool {
	switch lectorSimulado.Load() {
	case 1:
		return true
	case 2:
		return false
	}
	return lector()
}

// SimularLector es SOLO para tests de otros paquetes: hace como si hubiera un widget
// nativo, para probar la publicación en Linux. Devuelve cómo dejarlo como estaba.
func SimularLector(activo bool) (restaurar func()) {
	v := int32(2)
	if activo {
		v = 1
	}
	anterior := lectorSimulado.Swap(v)
	return func() { lectorSimulado.Store(anterior) }
}

// Notify asks the OS to reload its widgets; an empty bundle reloads the suite.
// Rendering is scheduled by the OS. File-watching providers need no extra call.
func Notify(bundle string) {
	if bundle == "" || bundlePattern.MatchString(bundle) {
		notifyPlatform(bundle)
	}
}

// Counter deliberately cannot contain names, subjects, event titles or message
// snippets. Kind is one of the small, stable categories below.
type Counter struct {
	Kind  string `json:"kind"`
	Value int64  `json:"value"`
}

// StoragePercent describes a complete quota already fetched by the app. It never
// exposes capacity or identifiers. Saturation also covers an exceeded quota;
// multiplication uses 128 bits so a valid large capacity cannot wrap around.
func StoragePercent(used, capacity int64) (Counter, bool) {
	if used < 0 || capacity <= 0 {
		return Counter{}, false
	}
	percent := uint64(100)
	if used < capacity {
		hi, lo := bits.Mul64(uint64(used), 100)
		percent, _ = bits.Div64(hi, lo, uint64(capacity))
	}
	return Counter{Kind: "storage_percent", Value: int64(percent)}, true
}

// Snapshot is a disposable view of counters and bounded visual items fetched by
// an authenticated app. generation is the opaque identity epoch (ajustes.MarcarIdentidad;
// en Android con el broker, su marca de widgets), never a subject, email or token.
type Snapshot struct {
	Version    int           `json:"version"`
	Product    string        `json:"product"`
	Generation string        `json:"generation"`
	UpdatedAt  int64         `json:"updated_at"`
	ExpiresAt  int64         `json:"expires_at"`
	Active     bool          `json:"active"`
	Counters   []Counter     `json:"counters"`
	Items      []Item        `json:"items,omitempty"`
	Calendar   *CalendarGrid `json:"calendar,omitempty"`
	// CalendarNext es la rejilla del mes siguiente, solo cuando el snapshot puede seguir
	// a la vista ya en él (Rejilla): sin ella, el día 1 amanecía sin un punto.
	CalendarNext *CalendarGrid `json:"calendar_next,omitempty"`
	// SoloConLaApp (`app_only`): lo publicado salió del repositorio privado del
	// dispositivo (el Drive de la bóveda o de Matrix, una app de registros en Matrix), que
	// solo se puede releer con la app abierta: sin ella no hay clave (fuentes.Privada). Ya
	// rancio, el lector lo dice («Se actualiza con la app abierta», PideAbrir) en vez de
	// dejar que envejezca sin explicación. Un booleano y nada más: ni qué ni de dónde.
	SoloConLaApp bool `json:"app_only,omitempty"`
}

// Item is a compact, sanitized visual entry already loaded by an authenticated
// app (for example an upcoming calendar event, inbox conversation header, recent
// file or task). It never contains tokens, ciphertext ("enc:v1:"), message bodies
// or arbitrary URLs.
//
// Route (formato 3) es a dónde lleva tocar la fila: la ruta y la consulta de un enlace
// del esquema de LA PROPIA app (`/edit?id=…`, `/contacts/<id>`), las mismas que ya
// atienden sus receptores (`sesion.AlAbrirURL`). El lector le antepone el esquema que
// tiene firmado (`sytue-<producto>:`), así que una ruta no puede llevar a otra app, a la
// web ni a otra cuenta. Lleva identificadores y, en Drive, el nombre que ya es el
// título; nunca un token. Su forma la fija ValidRoute, la misma en Swift y en Java.
//
// Ref y Action (los dos o ninguno) dicen que el widget puede PEDIR algo sobre la fila sin
// abrir la app: Ref es su identificador opaco y Action una de Acciones. El lector lo
// apunta y lo hace la app con su sesión (acciones.go, ADR 0096).
type Item struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Badge    string `json:"badge,omitempty"`
	Color    string `json:"color,omitempty"`
	StartAt  int64  `json:"start_at,omitempty"`
	EndAt    int64  `json:"end_at,omitempty"`
	AllDay   bool   `json:"all_day,omitempty"`
	Unread   bool   `json:"unread,omitempty"`
	Done     bool   `json:"done,omitempty"`
	Route    string `json:"route,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Action   string `json:"action,omitempty"`
}

// CalendarGrid describes the displayed month's busy days and accent colors so
// native widgets can draw a graphical month grid with event indicators.
type CalendarGrid struct {
	Year      int               `json:"year"`
	Month     int               `json:"month"`
	BusyDays  []int             `json:"busy_days,omitempty"`
	DayColors map[string]string `json:"day_colors,omitempty"`
}

// Detail groups bounded counters with optional visual items and a calendar grid.
// SoloConLaApp dice que se leyó del repositorio privado (Snapshot.SoloConLaApp).
type Detail struct {
	Counters     []Counter
	Items        []Item
	Calendar     *CalendarGrid
	CalendarNext *CalendarGrid
	SoloConLaApp bool
}

// SanitizeText collapses whitespace, drops E2E ciphertext markers ("enc:v1:"),
// and truncates on a UTF-8 rune boundary to at most maxBytes.
func SanitizeText(raw string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	cleaned := strings.Join(strings.Fields(strings.ReplaceAll(raw, "\x00", " ")), " ")
	if cleaned == "" || containsCiphertext(cleaned) {
		return ""
	}
	if len(cleaned) <= maxBytes {
		return cleaned
	}
	const ellipsis = "…"
	if maxBytes <= len(ellipsis) {
		out := ""
		for _, r := range cleaned {
			if len(out)+utf8.RuneLen(r) > maxBytes {
				break
			}
			out += string(r)
		}
		return out
	}
	limit := maxBytes - len(ellipsis)
	for len(cleaned) > limit {
		_, size := utf8.DecodeLastRuneInString(cleaned)
		if size <= 0 {
			break
		}
		cleaned = cleaned[:len(cleaned)-size]
	}
	cleaned = strings.TrimRight(cleaned, " ")
	if cleaned == "" {
		return ""
	}
	return cleaned + ellipsis
}

// SanitizeColor normalizes a #RGB or #RRGGBB hex color to lowercase #rrggbb,
// returning "" for any non-hex input.
func SanitizeColor(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if len(s) == 4 && s[0] == '#' && isHexDigits(s[1:]) {
		return "#" + string([]byte{s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	if isHexColor(s) {
		return s
	}
	return ""
}

// SanitizeItem prepares a single visual item for widget publication. Items with
// empty or encrypted titles or out-of-range timestamps are rejected.
func SanitizeItem(in Item) (Item, bool) {
	title := SanitizeText(in.Title, MaxTitleBytes)
	if title == "" || in.StartAt < 0 || in.EndAt < 0 || in.StartAt > maxTimestamp || in.EndAt > maxTimestamp {
		return Item{}, false
	}
	endAt := in.EndAt
	if endAt > 0 && in.StartAt > 0 && endAt < in.StartAt {
		endAt = in.StartAt
	}
	ref, action := in.Ref, in.Action
	if !accionValida(ref, action) {
		ref, action = "", ""
	}
	return Item{
		Title:    title,
		Subtitle: SanitizeText(in.Subtitle, MaxSubtitleBytes),
		Badge:    SanitizeText(in.Badge, MaxBadgeBytes),
		Color:    SanitizeColor(in.Color),
		StartAt:  in.StartAt,
		EndAt:    endAt,
		AllDay:   in.AllDay,
		Unread:   in.Unread,
		Done:     in.Done,
		Route:    SanitizeRoute(in.Route),
		Ref:      ref,
		Action:   action,
	}, true
}

// Escapar es un segmento o un valor de una ruta de fila: todo lo que no sea una letra o
// una cifra ASCII, `-`, `.`, `_` o `~` va como `%XX` (en mayúsculas), también la barra,
// el espacio y el `+`. Así lo que lee el receptor (url.Parse, `Query`) es el original.
func Escapar(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if esSinReservar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// Ruta compone la ruta de una fila: `camino` ya escapado (cada trozo variable con
// Escapar) y, detrás, los pares clave-valor de la consulta, escapados aquí. Un valor
// vacío no se pone. "" si el resultado no es una ruta válida (ValidRoute): la fila se
// queda sin destino propio y abre la app.
func Ruta(camino string, pares ...string) string {
	if len(pares)%2 != 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(camino)
	sep := "?"
	for i := 0; i+1 < len(pares); i += 2 {
		if pares[i+1] == "" {
			continue
		}
		b.WriteString(sep + Escapar(pares[i]) + "=" + Escapar(pares[i+1]))
		sep = "&"
	}
	return SanitizeRoute(b.String())
}

// SanitizeRoute devuelve la ruta si es válida (ValidRoute) y "" si no.
func SanitizeRoute(r string) string {
	if !ValidRoute(r) {
		return ""
	}
	return r
}

// ValidRoute es la forma de la ruta de una fila, la misma que comprueban
// `SytueWidgetSnapshot.isValidRoute` (Swift) y `WidgetSnapshot.validRoute` (Java), y
// que testdata/contrato.tsv prueba en los tres: vacía (sin ruta), o de 1 a
// MaxRouteBytes bytes que empiezan por UNA barra (`//` sería una autoridad), solo con
// letras y cifras ASCII, `-._~/?=&` y escapes `%XX` en mayúsculas, y sin el marcador de
// cifrado (`enc:v1:` escapado). Nada de `:`, `#`, `@`, espacios ni `+`.
func ValidRoute(r string) bool {
	if r == "" {
		return true
	}
	if len(r) > MaxRouteBytes || r[0] != '/' || strings.HasPrefix(r, "//") ||
		strings.Contains(strings.ToUpper(r), "ENC%3AV1%3A") {
		return false
	}
	for i := 0; i < len(r); i++ {
		c := r[i]
		switch {
		case esSinReservar(c), c == '/', c == '?', c == '=', c == '&':
		case c == '%':
			if i+2 >= len(r) || !esHexMayuscula(r[i+1]) || !esHexMayuscula(r[i+2]) {
				return false
			}
			i += 2
		default:
			return false
		}
	}
	return true
}

func esSinReservar(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

func esHexMayuscula(c byte) bool { return '0' <= c && c <= '9' || 'A' <= c && c <= 'F' }

// SanitizeItems returns up to MaxItems sanitized visual entries.
func SanitizeItems(in []Item) []Item {
	if len(in) == 0 {
		return nil
	}
	out := make([]Item, 0, min(len(in), MaxItems))
	for _, raw := range in {
		item, ok := SanitizeItem(raw)
		if !ok {
			continue
		}
		out = append(out, item)
		if len(out) == MaxItems {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// BuildCalendarGrid normalizes a month calendar summary with sorted unique busy
// days and valid #rrggbb per-day accent colors.
func BuildCalendarGrid(year int, month time.Month, busyDays []int, dayColors map[int]string) *CalendarGrid {
	m := int(month)
	if year < 1970 || year > 2200 || m < 1 || m > 12 {
		return nil
	}
	maxDay := daysInMonth(year, m)
	var days []int
	for _, d := range busyDays {
		if d >= 1 && d <= maxDay {
			days = append(days, d)
		}
	}
	slices.Sort(days)
	days = slices.Compact(days)
	var colors map[string]string
	for d, rawColor := range dayColors {
		if d < 1 || d > maxDay {
			continue
		}
		if c := SanitizeColor(rawColor); c != "" {
			if colors == nil {
				colors = make(map[string]string)
			}
			colors[strconv.Itoa(d)] = c
		}
	}
	return &CalendarGrid{
		Year:      year,
		Month:     m,
		BusyDays:  days,
		DayColors: colors,
	}
}

func containsCiphertext(s string) bool {
	return strings.Contains(strings.ToLower(s), "enc:v1:")
}

func isHexDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if (b < '0' || b > '9') && (b < 'a' || b > 'f') {
			return false
		}
	}
	return s != ""
}

func isHexColor(s string) bool {
	return len(s) == 7 && s[0] == '#' && isHexDigits(s[1:])
}

func daysInMonth(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// Scope is captured BEFORE fetching data. Publishing after a user switch, logout
// or lock change fails closed, even when an older request finishes later.
//
// Lo que guarda es la ÉPOCA de identidad (ajustes.MarcarIdentidad), no la marca de
// sesión: la marca cambia en cada renovación del token y dejaba sin publicar todo lo
// capturado antes de renovar (ADR 0078, enmienda del 2026-11-06).
type Scope struct{ generation string }

// Capture binds a pending fetch to the identity epoch adopted by the app.
// Pass Estado.EpocaSesion, never a fresh settings read: the disk epoch can
// change before another process has adopted the corresponding identity.
func Capture(adoptedEpoch string) Scope { return Scope{generation: adoptedEpoch} }

// vigente: la época capturada es la que el entorno deja enseñar (Entorno.generacion).
func (s Scope) vigente(e Entorno) bool {
	return s.generation != "" && s.generation == e.generacion()
}

// Entorno es lo que un lector comprueba FUERA del snapshot antes de enseñarlo. Es el
// mismo contrato en Go, en Swift (Snapshot.swift) y en Java (WidgetSnapshot.java), y
// los tres lo prueban contra testdata/contrato.tsv.
type Entorno struct {
	// Epoca es la época de identidad actual (primera línea de `sesion.epoca`; en
	// Android con el broker, su `marca_widgets`).
	Epoca string
	// Confirmada es la marca de sesión con la que se escribió esa época (cuarta línea
	// de `sesion.epoca`). Marca es la `sesion.marca` actual. Si no coinciden, la última
	// sesión la cambió una compilación que no conoce la época: no se enseña nada.
	Confirmada, Marca string
	// Cerrada: hay algún `*.cerrada` en la carpeta (AlmacenSesion: un cierre de sesión).
	Cerrada bool
	// Bloqueo: la persona pidió el bloqueo de la suite.
	Bloqueo bool
	// Equipo es la época de este equipo sin cuenta (`equipo.epoca`), "" con cuenta. Si la
	// hay, manda ella y lo de la sesión no cuenta: sin cuenta no hay marca que confirmar ni
	// cierre, y el bloqueo de la suite, que es de la sesión, no lo tienen esas apps.
	Equipo string
}

// generacion es la única época cuyos snapshots se pueden enseñar, "" si ninguno.
func (e Entorno) generacion() string {
	switch {
	case e.Equipo != "":
		return e.Equipo
	case !e.Bloqueo && !e.Cerrada && e.Marca != "" && e.Confirmada == e.Marca:
		return e.Epoca
	}
	return ""
}

// entornoActual lee el entorno del disco (y, en Android con el broker, del broker).
func entornoActual() (Entorno, error) {
	dir, err := ajustes.Carpeta()
	if err != nil {
		return Entorno{}, err
	}
	state := ajustes.Leer()
	return Entorno{
		Epoca: state.Epoca, Confirmada: state.EpocaConfirmada, Marca: state.Sesion,
		Cerrada: hayCierre(dir), Bloqueo: state.Bloqueo, Equipo: state.Equipo,
	}, nil
}

// hayCierre: algún `*.cerrada` en la carpeta de la suite. Si no se puede listar, como
// si lo hubiera: falla cerrado.
func hayCierre(dir string) bool {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	for _, e := range entradas {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".cerrada") {
			return true
		}
	}
	return false
}

// View binds a pending data request to one app and its adopted session. It
// contains no token, identity, network client or configurable destination.
type View struct {
	scope           Scope
	bundle, product string
	// seccion es la sección del conjunto cuyo snapshot escribe (FicheroSnapshot); vacía,
	// el producto principal del binario.
	seccion string
}

// NewView captures the app metadata alongside a previously adopted scope.
// Call it before requesting the data whose counters will be published.
func NewView(bundle, product string, scope Scope) View {
	return View{scope: scope, bundle: bundle, product: product}
}

// NewViewSeccion es NewView de la sección `seccion` de un conjunto (secciones.go): su
// producto es la sección y publica en `<bundle>.<seccion>.json`.
func NewViewSeccion(bundle, seccion string, scope Scope) View {
	return View{scope: scope, bundle: bundle, product: seccion, seccion: seccion}
}

// Source supplies the current view without coupling an app to the session UI.
// An absent source keeps standalone and signed-out screens private.
type Source func() View

// View captures the current session before fetching data. A nil source returns
// a private view, so consumers never need a fallback to a fresh disk marker.
func (s Source) View() View {
	if s == nil {
		return View{}
	}
	return s()
}

func validCounters(counters []Counter) bool {
	if len(counters) > 12 {
		return false
	}
	seen := make(map[string]bool, len(counters))
	for _, c := range counters {
		switch c.Kind {
		case "unread", "files", "events", "documents", "contacts", "notes", "rows", "pending", "channels", "photos", "episodes", "apps", "calendars", "address_books":
		case "storage_percent":
			if c.Value > 100 {
				return false
			}
		default:
			return false
		}
		if c.Value < 0 || c.Value > 1_000_000_000_000 || seen[c.Kind] {
			return false
		}
		seen[c.Kind] = true
	}
	return true
}

func validTextField(s string, maxBytes int) bool {
	if len(s) > maxBytes || !utf8.ValidString(s) || containsCiphertext(s) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return false
		}
	}
	return true
}

func validItems(items []Item) bool {
	if len(items) > MaxItems {
		return false
	}
	for _, it := range items {
		if strings.TrimSpace(it.Title) == "" ||
			!validTextField(it.Title, MaxTitleBytes) ||
			!validTextField(it.Subtitle, MaxSubtitleBytes) ||
			!validTextField(it.Badge, MaxBadgeBytes) {
			return false
		}
		if it.Color != "" && !isHexColor(it.Color) {
			return false
		}
		if it.StartAt < 0 || it.StartAt > maxTimestamp || it.EndAt < 0 || it.EndAt > maxTimestamp {
			return false
		}
		if it.EndAt > 0 && it.StartAt > 0 && it.EndAt < it.StartAt {
			return false
		}
		if !ValidRoute(it.Route) || it.Ref+it.Action != "" && !accionValida(it.Ref, it.Action) {
			return false
		}
	}
	return true
}

func validCalendar(cal *CalendarGrid) bool {
	if cal == nil {
		return true
	}
	if cal.Year < 1970 || cal.Year > 2200 || cal.Month < 1 || cal.Month > 12 {
		return false
	}
	maxDay := daysInMonth(cal.Year, cal.Month)
	if len(cal.BusyDays) > 31 || len(cal.DayColors) > 31 {
		return false
	}
	prev := 0
	for _, d := range cal.BusyDays {
		if d < 1 || d > maxDay || d <= prev {
			return false
		}
		prev = d
	}
	for k, v := range cal.DayColors {
		d, err := strconv.Atoi(k)
		if err != nil || strconv.Itoa(d) != k || d < 1 || d > maxDay || !isHexColor(v) {
			return false
		}
	}
	return true
}

func cloneCalendar(cal *CalendarGrid) *CalendarGrid {
	if cal == nil {
		return nil
	}
	out := &CalendarGrid{
		Year:  cal.Year,
		Month: cal.Month,
	}
	if len(cal.BusyDays) > 0 {
		out.BusyDays = slices.Clone(cal.BusyDays)
	}
	if len(cal.DayColors) > 0 {
		out.DayColors = maps.Clone(cal.DayColors)
	}
	return out
}

func equalCalendar(a, b *CalendarGrid) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Year == b.Year &&
		a.Month == b.Month &&
		slices.Equal(a.BusyDays, b.BusyDays) &&
		maps.Equal(a.DayColors, b.DayColors)
}

// path es la ruta del snapshot del producto principal de `bundle`.
func path(bundle string) (string, error) { return rutaSnapshot(bundle, "") }

// rutaSnapshot es la ruta del snapshot de la sección `seccion` del binario `bundle`
// (vacía, la del producto principal): FicheroSnapshot dentro de la carpeta de widgets.
func rutaSnapshot(bundle, seccion string) (string, error) {
	return rutaEn("", bundle, seccion)
}

// rutaEn es el fichero que se llama como el snapshot en la subcarpeta `sub` de la de
// widgets (vacía, la de los propios snapshots), con la carpeta creada.
func rutaEn(sub, bundle, seccion string) (string, error) {
	nombre, err := FicheroSnapshot(bundle, seccion)
	if err != nil {
		return "", err
	}
	dir, err := ajustes.Carpeta()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "widgets", sub)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, nombre), nil
}

// PublishDetail atomically replaces one app's snapshot (counters, visual items
// and optional calendar grid) under the existing suite lock. Writers share the
// same settings directory as native providers through the OS App Group on Apple;
// Android providers use their own app's private directory.
//
// Solo lo llama el Publicador (publicador.go): ninguna pantalla publica
// (TestNadiePublicaWidgetsDesdeLaVista, en apps/fyne/sesion).
//
// La captura es de la ÉPOCA, y la época es lo que se escribe en `generation` (v2). Exige
// lo mismo que el lector (Entorno): sin bloqueo, sin cierre y la época confirmada con la
// marca actual. Una sesión cambiada por una compilación que no conoce la época falla
// cerrado hasta que otra la adopte. Renovar el token no cambia la época: no invalida ni
// la captura ni lo ya publicado.
func PublishDetail(ctx context.Context, bundle, product string, scope Scope, detail Detail, age time.Duration) error {
	return publishDetail(ctx, bundle, "", product, scope, detail, age)
}

// publishDetail es PublishDetail en el snapshot de la sección `seccion` del binario
// (FicheroSnapshot; vacía, el del producto principal).
func publishDetail(ctx context.Context, bundle, seccion, product string, scope Scope, detail Detail, age time.Duration) error {
	escrito, err := escribirDetalle(ctx, bundle, seccion, product, scope, detail, age)
	if escrito {
		Notify(bundle)
	}
	return err
}

// escribirDetalle es publishDetail sin avisar al sistema: dice si ha escrito, y avisa
// quien lo llama.
func escribirDetalle(ctx context.Context, bundle, seccion, product string, scope Scope, detail Detail, age time.Duration) (escrito bool, err error) {
	if !hayLector() {
		return false, ErrSinLector
	}
	if !api.EsProducto(product) || age <= 0 || age > MaxAge ||
		!validCounters(detail.Counters) || !validItems(detail.Items) ||
		!validCalendar(detail.Calendar) || !validCalendar(detail.CalendarNext) {
		return false, ErrInvalid
	}
	destination, err := rutaSnapshot(bundle, seccion)
	if err != nil {
		return false, err
	}
	release, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	entorno, err := entornoActual()
	if err != nil {
		return false, err
	}
	if !scope.vigente(entorno) {
		return false, ErrPrivate
	}
	now := time.Now()
	// Real-time deltas and repeated list refreshes can return the same payload.
	// Skipping the write saves WidgetKit's reload budget, but only for RenovarTras
	// and only under the same epoch: after that the snapshot is rewritten so
	// updated_at («Actualizado hace X») and the expiry move forward.
	if previous, err := readFile(destination); err == nil && previous.reusable(product, entorno, detail, now, age) {
		return false, nil
	}
	s := Snapshot{
		Version:    Version,
		Product:    product,
		Generation: scope.generation,
		UpdatedAt:  now.Unix(),
		ExpiresAt:  now.Add(age).Unix(),
		Active:     true,
		Counters:   append([]Counter{}, detail.Counters...),
		Items:      slices.Clone(detail.Items),
		Calendar:   cloneCalendar(detail.Calendar),

		CalendarNext: cloneCalendar(detail.CalendarNext),
		SoloConLaApp: detail.SoloConLaApp,
	}
	data, err := json.Marshal(s)
	if err != nil {
		return false, err
	}
	if err := ajustes.EscribirEntero(destination, data); err != nil {
		return false, err
	}
	return true, nil
}

// reusable is called after validating the current session lock under the suite
// lock. It cannot preserve another identity, stale data or an excessive lifetime.
func (s Snapshot) reusable(product string, e Entorno, detail Detail, now time.Time, age time.Duration) bool {
	return s.Product == product && s.Visible(e, now) &&
		slices.Equal(s.Counters, detail.Counters) &&
		slices.Equal(s.Items, detail.Items) &&
		equalCalendar(s.Calendar, detail.Calendar) &&
		equalCalendar(s.CalendarNext, detail.CalendarNext) &&
		s.SoloConLaApp == detail.SoloConLaApp &&
		s.ExpiresAt <= now.Add(age).Unix() &&
		s.UpdatedAt > now.Add(-RenovarTras).Unix() &&
		s.ExpiresAt > now.Add(vidaParaReusar).Unix()
}

// Visible is also the contract implemented by native providers (testdata/contrato.tsv).
// Counters and items are hidden for expired, future-dated, locked, closed, unconfirmed,
// mismatched or oversized snapshots.
func (s Snapshot) Visible(e Entorno, now time.Time) bool {
	return s.Generation != "" && s.Generation == e.generacion() &&
		s.Active && s.Version == Version && api.EsProducto(s.Product) &&
		s.UpdatedAt <= now.Unix()+5 && s.UpdatedAt > 0 &&
		s.ExpiresAt > now.Unix() && s.ExpiresAt > s.UpdatedAt &&
		s.ExpiresAt-s.UpdatedAt <= int64(MaxAge/time.Second) &&
		validCounters(s.Counters) && validItems(s.Items) &&
		validCalendar(s.Calendar) && validCalendar(s.CalendarNext)
}

// Rancio dice si el lector tiene que decir de cuándo es el dato («Actualizado hace X»):
// lleva Fresco o más sin comprobarse.
func (s Snapshot) Rancio(now time.Time) bool {
	return now.Unix()-s.UpdatedAt >= int64(Fresco/time.Second)
}

// PideAbrir dice si el lector añade «Se actualiza con la app abierta»
// (`widgets.openToUpdate`): un dato ya Rancio que salió del repositorio privado
// (SoloConLaApp). Con la app al fondo o cerrada nadie lo puede releer —ni el refresco de
// iOS ni el de Android tienen la clave— y, sin esto, envejecía sin que el widget dijera
// por qué. La misma regla en Swift y en Java (testdata/contrato.tsv, casos `abrir`).
func (s Snapshot) PideAbrir(now time.Time) bool {
	return s.SoloConLaApp && s.Rancio(now)
}

// ContadoresVigentes son los contadores que se pueden enseñar a `now`: todos menos los
// eventos de hoy (`events`, de One) cuando hoy ya es otro día. Los de ayer no dicen nada de
// hoy, y sin él tampoco se puede decir «Nada en la agenda para hoy». La misma regla en Swift
// y en Java (testdata/contrato.tsv, casos `contador`).
func (s Snapshot) ContadoresVigentes(now time.Time) []Counter {
	if diaCivil(time.Unix(s.UpdatedAt, 0).In(now.Location())) == diaCivil(now) {
		return s.Counters
	}
	return slices.DeleteFunc(slices.Clone(s.Counters), func(c Counter) bool { return c.Kind == "events" })
}

// Rejilla es la del mes de `now`: la del mes en que se publicó o la del siguiente
// (CalendarNext); nil si no es ninguna, y el mes se pinta sin puntos. La misma regla en
// Swift y en Java (testdata/contrato.tsv, casos `mes`).
func (s Snapshot) Rejilla(now time.Time) *CalendarGrid {
	for _, g := range []*CalendarGrid{s.Calendar, s.CalendarNext} {
		if g != nil && g.Year == now.Year() && g.Month == int(now.Month()) {
			return g
		}
	}
	return nil
}

// Vigentes son los elementos que siguen valiendo a `now`, en el orden en que se enseñan,
// para un snapshot ya Visible. Solo Calendar los cambia: quita los eventos que ya
// terminaron y ordena los demás por día —lo que empezó antes de hoy cuenta como de hoy— y,
// dentro del día, primero lo que tiene hora y después lo Largo. Por inicio a secas, unas
// vacaciones empezadas hace una semana iban siempre delante de la reunión de dentro de un
// rato. Se ordena al leer y no solo al publicar porque a medianoche cambia. Es la regla con
// que publica la Fuente de Calendar (fuentes/calendar.go), y la misma en Swift
// (SytueWidgetTimeline.currentItems) y en Java (WidgetSnapshot.conVigentes), que la prueban
// contra testdata/contrato.tsv. En las demás apps los elementos no caducan solos.
func Vigentes(items []Item, product string, now time.Time) []Item {
	if product != "calendar" {
		return items
	}
	var out []Item
	for _, it := range items {
		if vigente(it, now) {
			out = append(out, it)
		}
	}
	hoy := diaCivil(now)
	slices.SortStableFunc(out, func(a, b Item) int {
		return cmp.Or(
			cmp.Compare(max(a.dia(now.Location()), hoy), max(b.dia(now.Location()), hoy)),
			compararBool(a.Largo(), b.Largo()),
			cmp.Compare(a.StartAt, b.StartAt),
			cmp.Compare(a.EndAt, b.EndAt),
		)
	})
	return out
}

// Largo: lo que no es «a una hora»: un evento de día completo, uno de 24 horas o más (un
// congreso de tres días) o uno sin fecha.
func (it Item) Largo() bool {
	return it.AllDay || it.StartAt == 0 || it.EndAt-it.StartAt >= int64(24*time.Hour/time.Second)
}

// dia es el día en que empieza, contado desde 1970: el local o, en uno de día completo, que
// es flotante, el suyo.
func (it Item) dia(zona *time.Location) int64 {
	if it.AllDay {
		zona = time.UTC
	}
	return diaCivil(time.Unix(it.StartAt, 0).In(zona))
}

// diaCivil numera el día de `t` en su zona; dos instantes son del mismo día si coincide.
func diaCivil(t time.Time) int64 {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

func compararBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// vigente: un evento con hora vale mientras no haya terminado (o no haya empezado). Uno
// de día completo es FLOTANTE —el servicio lo guarda a medianoche UTC, y cae el mismo
// día en cualquier zona (api.Instance.Day)—: vale hasta la medianoche LOCAL que sigue a
// su último día, con el final exclusivo. Sin fechas, vale siempre.
func vigente(it Item, now time.Time) bool {
	if it.StartAt == 0 && it.EndAt == 0 {
		return true
	}
	if !it.AllDay {
		return it.EndAt > now.Unix() || it.StartAt >= now.Unix()
	}
	ultimo := it.StartAt
	if it.EndAt > it.StartAt {
		ultimo = it.EndAt - 1
	}
	d := time.Unix(ultimo, 0).UTC()
	return now.Before(time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, now.Location()))
}

// Read loads a widget snapshot only when the reader would show it (Visible).
// Native extensions implement the same checks without opening the keychain.
func Read(bundle string) (Snapshot, error) { return ReadSeccion(bundle, "") }

// ReadSeccion es Read del snapshot de la sección `seccion` de un conjunto
// (FicheroSnapshot); vacía, el del producto principal, que es Read.
func ReadSeccion(bundle, seccion string) (Snapshot, error) {
	filename, err := rutaSnapshot(bundle, seccion)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := readFile(filename)
	if err != nil {
		return Snapshot{}, err
	}
	entorno, err := entornoActual()
	if err != nil {
		return Snapshot{}, err
	}
	if !s.Visible(entorno, time.Now()) {
		return Snapshot{}, ErrPrivate
	}
	return s, nil
}

func readFile(filename string) (Snapshot, error) {
	f, err := os.Open(filename)
	if err != nil {
		return Snapshot{}, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || info.Size() > maxFileBytes {
		return Snapshot{}, ErrInvalid
	}
	var s Snapshot
	decoder := json.NewDecoder(io.LimitReader(f, maxFileBytes+1))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return Snapshot{}, ErrInvalid
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return Snapshot{}, ErrInvalid
	}
	return s, nil
}

// Clear removes every cached counter at logout or when OS unlock is enabled.
// Providers still check the marker and lock flag, so a failed removal cannot
// make a stale snapshot visible to the next account.
//
// «Every» incluye los de las secciones de un conjunto (`<bundle>.<producto>.json`,
// SnapshotDeFichero), no solo los `<bundle>.json`.
func Clear(ctx context.Context) error {
	return clearSnapshots(ctx, nil, "", "")
}

// ClearIf removes snapshots only while the adopted identity epoch is still current.
// A late logout/lock callback must not erase a freshly connected account's data.
// Como Clear, también los de las secciones.
func ClearIf(ctx context.Context, adoptedEpoch string) error {
	return clearSnapshots(ctx, &adoptedEpoch, "", "")
}

// ClearBundleIf borra solo el snapshot de UNA app, con la misma condición que ClearIf.
// Es lo que hace el Publicador cuando el servidor rechaza la sesión de esa app: no se
// rota la época de las quince por un rechazo puntual de una. Es el del producto principal
// del binario; el de una sección es ClearSeccionIf.
func ClearBundleIf(ctx context.Context, bundle, adoptedEpoch string) error {
	return ClearSeccionIf(ctx, bundle, "", adoptedEpoch)
}

// ClearSeccionIf es ClearBundleIf del snapshot de la sección `seccion` de un conjunto
// (FicheroSnapshot; vacía, el del producto principal): el rechazo de la sesión en el
// widget de una sección no borra el de las otras.
func ClearSeccionIf(ctx context.Context, bundle, seccion, adoptedEpoch string) error {
	nombre, err := FicheroSnapshot(bundle, seccion)
	if err != nil {
		return err
	}
	return clearSnapshots(ctx, &adoptedEpoch, bundle, nombre)
}

// clearSnapshots borra los snapshots de la carpeta de widgets que sean de la suite
// (SnapshotDeFichero: el principal de cada binario y los de sus secciones); con
// `onlyFile`, solo ese. `onlyBundle` es el binario al que se avisa (vacío, todos).
func clearSnapshots(ctx context.Context, expected *string, onlyBundle, onlyFile string) error {
	if !hayLector() {
		return nil
	}
	dir, err := ajustes.Carpeta()
	if err != nil {
		return err
	}
	release, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return err
	}
	defer func() { release(); Notify(onlyBundle) }()
	// Una época que no se deja leer sale vacía en ajustes.Leer, igual que sin sesión, y
	// coincidiría con la de quien no tiene sesión: lanzada por iOS con el teléfono
	// bloqueado, la app borraba así los widgets de las quince. Sin poder leerla no se
	// sabe quién ha entrado, y no se borra nada.
	if expected != nil && (ajustes.EpocaLegible() != nil || epocaEnCurso() != *expected) {
		return ErrPrivate
	}
	entries, err := os.ReadDir(filepath.Join(dir, "widgets"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	failures := borrarAnejos(filepath.Join(dir, "widgets"), onlyFile)
	for _, entry := range entries {
		if _, _, deLaSuite := SnapshotDeFichero(entry.Name()); entry.IsDir() || !deLaSuite ||
			onlyFile != "" && entry.Name() != onlyFile {
			continue
		}
		if err := os.Remove(filepath.Join(dir, "widgets", entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// borrarAnejos quita lo que acompaña a los snapshots, que se va con ellos: las acciones
// pedidas (la de una sesión no se hace con la siguiente) y el lienzo (una imagen no
// sobrevive a sus datos). `onlyFile` es el snapshot cuyos anejos se quitan; vacío, todos.
func borrarAnejos(dir, onlyFile string) []error {
	stem := strings.TrimSuffix(onlyFile, ".json")
	var failures []error
	for _, anejo := range []string{
		filepath.Join(carpetaAcciones, onlyFile), filepath.Join(carpetaLienzos, stem),
	} {
		if err := os.RemoveAll(filepath.Join(dir, anejo)); err != nil {
			failures = append(failures, err)
		}
	}
	return failures
}
