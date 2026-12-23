// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que cada persona deja a su gusto en la portada: el orden de las apps y las que no
// quiere ver, lo que fija o quita de «Reciente», sus últimas búsquedas y los relojes de
// otras zonas. Es `lib/personal.ts` del portal, con la misma forma y las mismas reglas
// (los dos leen `testdata/portada.json`). Se guarda en este equipo, por persona Y
// organización: no viaja a ningún servidor.

// Las claves de cada cajón. Con guiones y no con puntos: un texto con puntos parece una
// clave de catálogo sin traducir.
const (
	cajonApps      = "portada-apps"
	cajonReciente  = "portada-reciente"
	cajonBusquedas = "portada-busquedas"
	cajonRelojes   = "portada-relojes"
)

// Los topes de la web.
const (
	MaxFijados   = 10
	MaxQuitados  = 200
	MaxBusquedas = 8
	MaxRelojes   = 4
	maxOrden     = 100
)

// Guardado son las preferencias de quien ha entrado, por persona y organización. Lo
// cumple `sesion.PorPersona`; sin nadie dentro no lee ni guarda nada.
type Guardado interface {
	Leer(clave string) string
	Poner(clave, valor string)
	// Persona identifica la cuenta (persona y organización), o "" sin nadie dentro.
	Persona() string
}

// Personal es lo guardado de la persona en este equipo. El cero no guarda nada.
type Personal struct {
	Guardado Guardado
	// Prefs son las de la app, sin dueño: ahí van las búsquedas, que hay que poder borrar
	// cuando ya no hay nadie dentro. Sujeto es de quién son.
	Prefs  fyne.Preferences
	Sujeto func() string
}

func leerCajon[T any](p Personal, clave string) (v T) {
	if p.Guardado != nil {
		_ = json.Unmarshal([]byte(p.Guardado.Leer(clave)), &v)
	}
	return v
}

func (p Personal) poner(clave string, v any) {
	if p.Guardado == nil {
		return
	}
	if b, err := json.Marshal(v); err == nil {
		p.Guardado.Poner(clave, string(b))
	}
}

func hasta[T any](v []T, tope int) []T { return v[:min(len(v), tope)] }

// ---- Las apps del lanzador ----

// OrdenDeApps es el orden elegido y lo que no se quiere ver. Una app que no esté en Orden
// es nueva y va detrás.
type OrdenDeApps struct {
	Orden   []string `json:"orden"`
	Ocultas []string `json:"ocultas"`
}

// Orden es lo guardado.
func (p Personal) Orden() OrdenDeApps {
	v := leerCajon[OrdenDeApps](p, cajonApps)
	return OrdenDeApps{Orden: hasta(v.Orden, maxOrden), Ocultas: hasta(v.Ocultas, maxOrden)}
}

// PonerOrden lo guarda.
func (p Personal) PonerOrden(v OrdenDeApps) { p.poner(cajonApps, v) }

// OrdenarApps son las apps en el orden de la persona. Las que no están en él —una nueva,
// o una que antes no se desplegaba— salen detrás en el suyo de siempre: un orden guardado
// no esconde nada.
func OrdenarApps(claves, orden []string) []string {
	out := make([]string, 0, len(claves))
	for _, lista := range [][]string{orden, claves} {
		for _, k := range lista {
			if slices.Contains(claves, k) && !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// MoverApp cambia `clave` de sitio con la de al lado; en un extremo, la lista igual.
func MoverApp(claves []string, clave string, paso int) []string {
	out := slices.Clone(claves)
	i := slices.Index(out, clave)
	if j := i + paso; i >= 0 && j >= 0 && j < len(out) {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// ---- Lo reciente ----

// Fijado es un elemento fijado: solo lo que hace falta para enseñarlo y abrirlo, nada de
// su contenido.
type Fijado struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	// EnLaApp: vino del repositorio privado de este equipo y se abre en la app de su
	// producto (api.HubHit.DelDispositivo). La web no lee de ahí y no lo tiene.
	EnLaApp bool `json:"en_la_app,omitempty"`
}

func (f Fijado) hit() api.HubHit {
	return api.HubHit{ID: f.ID, Source: f.Source, Title: f.Title, URL: f.URL, DelDispositivo: f.EnLaApp}
}

// RecientesMios es lo que la persona ha hecho con «Reciente».
type RecientesMios struct {
	Fijados []Fijado `json:"fijados"`
	// Quitados son los que ha quitado de la lista, por ClaveReciente.
	Quitados []string `json:"quitados"`
}

// esPagina es el filtro de la web: de lo guardado solo se abre lo que es una página.
var esPagina = regexp.MustCompile(`^(https?://|/[^/]|/$)`)

// ClaveReciente identifica un elemento: el mismo id en dos productos son dos.
func ClaveReciente(source, id string) string { return source + ":" + id }

// Recientes es lo guardado, sin lo que no encaje.
func (p Personal) Recientes() RecientesMios {
	v := leerCajon[RecientesMios](p, cajonReciente)
	v.Fijados = slices.DeleteFunc(v.Fijados, func(f Fijado) bool {
		return f.ID == "" || f.Source == "" || !esPagina.MatchString(f.URL)
	})
	v.Fijados, v.Quitados = hasta(v.Fijados, MaxFijados), hasta(v.Quitados, MaxQuitados)
	return v
}

// PonerRecientes lo guarda.
func (p Personal) PonerRecientes(v RecientesMios) { p.poner(cajonReciente, v) }

func (r RecientesMios) sinFijar(clave string) []Fijado {
	return slices.DeleteFunc(slices.Clone(r.Fijados), func(f Fijado) bool {
		return ClaveReciente(f.Source, f.ID) == clave
	})
}

func sin(lista []string, clave string) []string {
	return slices.DeleteFunc(slices.Clone(lista), func(x string) bool { return x == clave })
}

// EstaFijado dice si lo está.
func (r RecientesMios) EstaFijado(h api.HubHit) bool {
	return len(r.sinFijar(ClaveReciente(h.Source, h.ID))) < len(r.Fijados)
}

// AlternarFijado fija un elemento (el último, el primero) o, si ya lo estaba, lo suelta.
func (r RecientesMios) AlternarFijado(h api.HubHit) RecientesMios {
	clave := ClaveReciente(h.Source, h.ID)
	resto := r.sinFijar(clave)
	if len(resto) < len(r.Fijados) {
		return RecientesMios{Fijados: resto, Quitados: r.Quitados}
	}
	nuevo := Fijado{ID: h.ID, Source: h.Source, Title: h.Title, URL: h.URL, EnLaApp: h.DelDispositivo}
	return RecientesMios{
		Fijados:  hasta(append([]Fijado{nuevo}, resto...), MaxFijados),
		Quitados: sin(r.Quitados, clave),
	}
}

// Quitar saca un elemento de la lista. Al elemento no le pasa nada: solo deja de salir
// aquí.
func (r RecientesMios) Quitar(h api.HubHit) RecientesMios {
	clave := ClaveReciente(h.Source, h.ID)
	return RecientesMios{
		Fijados:  r.sinFijar(clave),
		Quitados: hasta(append([]string{clave}, sin(r.Quitados, clave)...), MaxQuitados),
	}
}

// Devolver es lo contrario de Quitar, sobre lo que haya AHORA: «Deshacer» un aviso no se
// lleva por delante lo que se haya quitado o fijado después.
func (r RecientesMios) Devolver(h api.HubHit, fijado bool) RecientesMios {
	if fijado && !r.EstaFijado(h) {
		return r.AlternarFijado(h)
	}
	return RecientesMios{Fijados: r.Fijados, Quitados: sin(r.Quitados, ClaveReciente(h.Source, h.ID))}
}

// Componer es lo que se enseña: los fijados delante —con el título y la fecha de ahora si
// el Hub los trae—, y detrás lo reciente sin repetirlos ni enseñar lo quitado. El número
// es cuántos de estos se han quitado.
func (r RecientesMios) Componer(recientes []api.HubHit) (fijados, resto []api.HubHit, quitados int) {
	porClave := make(map[string]api.HubHit, len(recientes))
	for _, h := range recientes {
		porClave[ClaveReciente(h.Source, h.ID)] = h
	}
	ya := make(map[string]bool, len(r.Fijados))
	for _, f := range r.Fijados {
		clave := ClaveReciente(f.Source, f.ID)
		ya[clave] = true
		h, ok := porClave[clave]
		if !ok {
			h = f.hit()
		}
		fijados = append(fijados, h)
	}
	for _, h := range recientes {
		clave := ClaveReciente(h.Source, h.ID)
		if slices.Contains(r.Quitados, clave) {
			quitados++
		} else if !ya[clave] {
			resto = append(resto, h)
		}
	}
	return fijados, resto, quitados
}

// ---- Las búsquedas recientes ----

// busquedasDe es cómo se guardan: de quién son y, por cuenta, la lista. Lo que se ha
// buscado dice mucho de quien busca, así que no va con lo demás: en `PorPersona` solo lo
// puede borrar su dueño con la sesión abierta, y esto hay que borrarlo al cerrarla.
type busquedasDe struct {
	De     string              `json:"de"`
	Listas map[string][]string `json:"listas"`
}

func (p Personal) busquedas() (b busquedasDe, cuenta string) {
	if p.Prefs == nil || p.Guardado == nil || p.Sujeto == nil {
		return b, ""
	}
	cuenta = p.Guardado.Persona()
	if cuenta == "" {
		return b, ""
	}
	crudo := p.Prefs.String(cajonBusquedas)
	if json.Unmarshal([]byte(crudo), &b) != nil || b.De != p.Sujeto() {
		if crudo != "" {
			// De otra persona que cerró la app sin salir: no se queda en este equipo.
			p.OlvidarBusquedas()
		}
		b = busquedasDe{De: p.Sujeto()}
	}
	return b, cuenta
}

// Busquedas son las últimas de esta persona en esta organización.
func (p Personal) Busquedas() []string {
	b, cuenta := p.busquedas()
	return hasta(b.Listas[cuenta], MaxBusquedas)
}

// PonerBusquedas las guarda.
func (p Personal) PonerBusquedas(v []string) {
	b, cuenta := p.busquedas()
	if cuenta == "" {
		return
	}
	if b.Listas == nil {
		b.Listas = map[string][]string{}
	}
	if b.Listas[cuenta] = v; len(v) == 0 {
		delete(b.Listas, cuenta)
	}
	if crudo, err := json.Marshal(b); err == nil {
		p.Prefs.SetString(cajonBusquedas, string(crudo))
	}
}

// OlvidarBusquedas borra las de cualquiera: al cerrar sesión, la siguiente persona que
// entre en este equipo no las encuentra.
func (p Personal) OlvidarBusquedas() {
	if p.Prefs != nil {
		p.Prefs.RemoveValue(cajonBusquedas)
	}
}

// ConBusqueda es la lista con una búsqueda más, la primera; la misma sin acentos ni
// mayúsculas no se repite.
func ConBusqueda(lista []string, escrita string) []string {
	q := strings.Join(strings.Fields(escrita), " ")
	if n := len([]rune(q)); n < 2 || n > 120 {
		return lista
	}
	out := []string{q}
	for _, x := range lista {
		if buscar.Plegar(x) != buscar.Plegar(q) {
			out = append(out, x)
		}
	}
	return hasta(out, MaxBusquedas)
}

// ---- Los relojes ----

// Relojes son las zonas elegidas que existen.
func (p Personal) Relojes() []string {
	return hasta(slices.DeleteFunc(leerCajon[[]string](p, cajonRelojes), func(z string) bool {
		_, ok := DesfaseDeDia(z, time.Unix(0, 0))
		return !ok
	}), MaxRelojes)
}

// PonerRelojes las guarda.
func (p Personal) PonerRelojes(v []string) { p.poner(cajonRelojes, v) }

// CiudadDe es la ciudad de una zona IANA: «America/Argentina/Buenos_Aires» → «Buenos
// Aires».
func CiudadDe(zona string) string {
	return strings.ReplaceAll(zona[strings.LastIndexByte(zona, '/')+1:], "_", " ")
}

// DesfaseDeDia es -1, 0 o 1: si allí es ayer, hoy o mañana respecto a la zona de `ahora`.
// ok es falso si la zona no existe.
func DesfaseDeDia(zona string, ahora time.Time) (dia int, ok bool) {
	if zona == "" {
		return 0, false // "" es UTC para LoadLocation, y aquí no es ninguna
	}
	z, err := time.LoadLocation(zona)
	if err != nil {
		return 0, false
	}
	return strings.Compare(ahora.In(z).Format(time.DateOnly), ahora.Format(time.DateOnly)), true
}

// ---- Buscar en lo cargado ----

// CasaConTodo es el `casaConTodo` de `lib/bandeja.ts`: todos los términos están en
// alguno de los textos, sin acentos ni mayúsculas. Sin consulta, casa.
func CasaConTodo(q string, textos ...string) bool {
	pajar := buscar.Plegar(strings.Join(textos, "\n"))
	for _, t := range buscar.Terminos(q) {
		if !strings.Contains(pajar, buscar.Plegar(t)) {
			return false
		}
	}
	return true
}

// Periodo es «Cuándo» en la búsqueda y en la actividad; "" es siempre.
type Periodo string

// Periodos son los de los dos desplegables, en su orden: el `PERIODOS` de la web.
var Periodos = []Periodo{"", "dia", "semana", "mes", "ano"}

var diasDelPeriodo = map[Periodo]int{"dia": 1, "semana": 7, "mes": 30, "ano": 365}

// Desde es el instante en que empieza: las últimas 24 horas, 7 días… El cero sin periodo.
func (p Periodo) Desde(ahora time.Time) time.Time {
	dias, ok := diasDelPeriodo[p]
	if !ok {
		return time.Time{}
	}
	return ahora.Add(-time.Duration(dias) * 24 * time.Hour)
}

// clave es la de su texto en el catálogo.
func (p Periodo) clave() string {
	if p == "" {
		return "search.when.any"
	}
	return "search.when." + string(p)
}

// FiltrarActividad es la actividad que casa con el texto y el periodo, de la YA cargada:
// el Hub no busca en `/recent`. Con periodo, lo que no trae fecha no sale: no se sabe si
// es de esos días. El detalle se busca como se enseña en el idioma `l`.
func FiltrarActividad(items []api.HubHit, l i18n.Locale, q string, p Periodo, ahora time.Time) []api.HubHit {
	desde := p.Desde(ahora)
	var out []api.HubHit
	for _, h := range items {
		if CasaConTodo(q, h.Title, ui.DetalleHit(l, h)) &&
			(desde.IsZero() || (h.Timestamp != nil && !h.Timestamp.Before(desde))) {
			out = append(out, h)
		}
	}
	return out
}

// ---- Los avisos repetidos ----

// AgruparRepetidos junta los avisos que se repiten: el mismo tipo, del mismo producto y
// organización, sobre el mismo elemento (su enlace). Sin enlace no se sabe si hablan de
// lo mismo, así que solo se juntan los de título idéntico. Conserva el orden: cada grupo
// sale donde su aviso más nuevo.
func AgruparRepetidos(avisos []api.HubNotification) [][]api.HubNotification {
	var out [][]api.HubNotification
	donde := map[[5]string]int{}
	for _, n := range avisos {
		clave := [5]string{n.Source, n.Type, n.Organization, "", n.URL}
		if n.URL == "" {
			clave[3] = n.Title
		}
		if i, ok := donde[clave]; ok {
			out[i] = append(out[i], n)
			continue
		}
		donde[clave] = len(out)
		out = append(out, []api.HubNotification{n})
	}
	return out
}

// SinLeerPorProducto son los avisos sin leer de cada producto: el número de la esquina de
// su tesela.
func SinLeerPorProducto(avisos []api.HubNotification) map[string]int {
	out := map[string]int{}
	for _, n := range avisos {
		if !n.Read {
			out[n.Source]++
		}
	}
	return out
}
