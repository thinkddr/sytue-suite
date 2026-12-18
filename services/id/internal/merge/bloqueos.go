// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// LO QUE IMPIDE FUSIONAR O RENOMBRAR, DICHO ANTES DE PEDIR NADA (decisión D2 del
// dueño, 2026-12-07).
//
// Hasta ahora el preflight paraba en la primera tabla ligada al ámbito y devolvía
// su nombre en un error de Go, mitad en inglés: «drive: pg: scope-bound storage
// blocks organization merge: pq_vaults». Y solo corría DESPUÉS de pedir la firma de
// otra persona (consola) o de reservar el nombre de destino (`id rename-org`). Así
// se pedía una firma para una fusión imposible y se quemaba un nombre para un
// renombrado imposible.
//
// Este informe recorre las dieciséis bases ANTES y dice, por organización, servicio,
// producto y tipo, cuántas personas hay detrás: sin nombres. Y separa a las que ya
// no tienen cuenta (baja sin vuelta atrás o purgada), porque a ellas no se les puede
// pedir que suelten nada: lo suyo bloquea hasta que Sytue sepa retirarlo. Aparte van
// las que tienen la baja todavía restaurable y los `sub` que no son cuentas.

// Tipos de bloqueo. Son estables: la consola los traduce por este nombre.
const (
	// TipoFuente: fuente privada fuera de `legacy` (congelada, copiándose o ya
	// privada). Solo la persona puede soltarla.
	TipoFuente = "fuente"
	// TipoCopia: copias retenidas de una fuente que siguen vivas: las de la época
	// vigente, las de un producto que no sabe retirarlas (Mail) o el plan de
	// importación ya aceptado de Photos. Las de una época soltada están muertas: no
	// bloquean y la fusión las borra del origen (D2, tanda 2; Informe.Dead).
	TipoCopia = "copia"
	// TipoEnLasDos: la misma persona tiene en las dos organizaciones un estado que
	// MoveService no sabe juntar en una sola fila: historia de soltar en las dos, o
	// historia en el origen y en el destino copias que nadie lee colgando de su
	// fila de estado (los preflights de Photos, que nacen en `legacy`). Sin
	// historia en ninguna de las dos no bloquea: MoveService se queda con una
	// (pg.JuntarEstadoSinHistoria).
	TipoEnLasDos = "en_las_dos"
	// TipoBoveda: la bóveda cifrada en el dispositivo (pq_vault*).
	TipoBoveda = "boveda"
	// TipoEntrada: la entrada privada (private_ingress_*) y los envíos de Mail.
	TipoEntrada = "entrada"
	// TipoMatrix: lo que Rooms guarda de Matrix.
	TipoMatrix = "matrix"
	// TipoDocumentos: documentos con cifrado de extremo a extremo (resource_e2e_*).
	TipoDocumentos = "documentos"
	// TipoChoque: una clave única que el origen y el destino ya tienen los dos (la
	// raíz del Drive de una persona que está en las dos, los ajustes de Photos de cada
	// organización…). El UPDATE de MoveService fallaría con 23505 a mitad de la
	// fusión, y el motor no elige cuál se queda.
	TipoChoque = "choque"
	// TipoRechazo: el gancho platform_merge_prepare del servicio se niega a fusionar
	// (falla en el ensayo con un error que no es pasajero). Al mover haría lo mismo,
	// así que no es «no comprobado»: es un no del propio servicio, con su motivo en
	// Detail.
	TipoRechazo = "rechazo"
	// TipoRetencion: copias que ya no lee nadie (lo muerto del origen) de una
	// persona con una retención legal activa, suya o de toda la organización. La
	// fusión las borraría; la retención manda conservarlas, así que bloquea hasta
	// que se levante (pg.BlockLegalHold).
	TipoRetencion = "retencion"
	// TipoOtro: cualquier tabla ligada al ámbito que no sea de las anteriores. Se
	// enseña igual: cerrar en caso de duda.
	TipoOtro = "otro"
)

// Bloqueo es una línea del informe: organización, servicio, producto y tipo, con
// cuántas personas y cuántas de ellas ya no tienen cuenta. Nunca lleva quiénes.
type Bloqueo struct {
	// Org es "source" (la que desaparece) o "target" (la que se queda).
	Org     string `json:"org"`
	Service string `json:"service"`
	Product string `json:"product"`
	Kind    string `json:"kind"`
	// People son las personas distintas dueñas de esas filas. Cero si las tablas no
	// dicen de quién son (los documentos E2E).
	People int `json:"people"`
	// Gone son las de People que ya no pueden actuar nunca: cuenta purgada, baja
	// propia («Borrar mi cuenta», art. 17), baja por solicitud RGPD, baja con la
	// ventana vencida, o un id que Sytue ID no conoce. Solo se rellena en el informe
	// completo (ComprobarFusion), como las dos siguientes.
	Gone int `json:"gone"`
	// Restorable son las de People con la cuenta dada de baja por un administrador y
	// todavía dentro de su ventana: si alguien la restaura, la persona puede actuar.
	// Mismas condiciones que store.RestoreUser.
	Restorable int `json:"restorable"`
	// External son los `sub` que no son un id de cuenta de Sytue ID: nunca han
	// tenido cuenta, así que no se cuentan como idos, pero tampoco pueden liberar
	// nada desde una.
	External int `json:"external"`
	Rows     int `json:"rows"`
	// Detail es el motivo que da el servicio en un TipoRechazo; vacío en los demás.
	Detail string `json:"detail,omitempty"`
	// Releasable: si la persona suelta esta fuente, la línea deja de bloquear.
	// Desde «lo muerto no bloquea» (D2, tanda 2) es así en las dos organizaciones en
	// todo producto con «soltar» cuyas capturas tienen todas su regla: las de la
	// época soltada mueren, y la fusión borra las del origen. Sin esas reglas, solo
	// en el destino de un producto cuyas capturas no están ligadas al ámbito. Mail no
	// suelta nunca.
	Releasable bool `json:"releasable"`
	// Tables son los nombres internos de las tablas, para quien diagnostica.
	Tables []string `json:"tables"`

	subjects map[string]struct{}
}

// Problema es lo que impide comprobar un servicio: no responde, le falta el
// contrato de fusión en alguna tabla, tiene un índice único que no se sabe
// comprobar o la comprobación falló.
//
// NO COMPROBADO NO ES «NO SOPORTADO» NI SIEMPRE «VUELVE A INTENTARLO» (segunda
// revisión de D2, 2026-12-07). Unos se pasan solos (ProblemaPasajero: sin conexión,
// un bloqueo, un corte) y otros dan lo mismo cada vez (sin política, un índice que
// no se sabe comprobar, un fallo que el servidor rechaza siempre igual): para esos,
// reintentar no sirve y hay que arreglarlo en el servicio. La consola y `id
// rename-org` lo dicen distinto según el tipo.
type Problema struct {
	Service string `json:"service"`
	// Kind: "sin_conexion", "error" (pasajero), "error_persistente", "sin_politica",
	// ProblemaClaveNoComprobable o ProblemaTrasRechazo.
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}

// ProblemaErrorPersistente: la comprobación falló con un error que el servidor
// devolverá igual la próxima vez (no es de conexión, de bloqueo ni de recursos).
const ProblemaErrorPersistente = "error_persistente"

// Pasajero: el problema puede desaparecer solo, y volver a comprobar tiene sentido.
func (p Problema) Pasajero() bool { return p.Kind == "sin_conexion" || p.Kind == "error" }

// problemaDeError clasifica un fallo de la comprobación (transitorio).
func problemaDeError(service string, err error) Problema {
	kind := ProblemaErrorPersistente
	if transitorio(err) {
		kind = "error"
	}
	return Problema{Service: service, Kind: kind, Detail: err.Error()}
}

// transitorio: un fallo que puede no repetirse. Lo que no es un error del servidor
// (la red, el plazo de la petición) lo es; del servidor, solo los de concurrencia
// (40001, 40P01), espera de cerrojo (55P03), cancelación (57014), conexión (08),
// recursos (53) y parada (57P). Todo lo demás —un RAISE, una tabla que falta, un
// permiso— sale igual cada vez.
func transitorio(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return true
	}
	switch c := pgErr.Code; {
	case c == "40001", c == "40P01", c == "55P03", c == "57014":
		return true
	case strings.HasPrefix(c, "08"), strings.HasPrefix(c, "53"), strings.HasPrefix(c, "57P"):
		return true
	}
	return false
}

// rechazoDelGancho: el gancho platform_merge_prepare falló en el ensayo.
//
// `pendientes` son las claves que ya chocaban ANTES del gancho (tercera revisión de
// D2, 2026-12-13). Antes se tiraban con el rechazo, y el operador que resolvía el
// motivo del rechazo se encontraba después con un choque que no había visto. Pero
// tampoco son choques seguros: el gancho se ha negado antes de llegar a juntar lo
// que sabe juntar, así que pueden desaparecer cuando deje de negarse. Se dicen
// aparte, como ProblemaTrasRechazo.
type rechazoDelGancho struct {
	err        error
	pendientes []pg.ScopeBoundBlocker
}

func (r *rechazoDelGancho) Error() string { return r.err.Error() }
func (r *rechazoDelGancho) Unwrap() error { return r.err }

// motivo es lo que dice el servicio: el mensaje del RAISE si lo hay.
func (r *rechazoDelGancho) motivo() string {
	var pgErr *pgconn.PgError
	if errors.As(r.err, &pgErr) && pgErr.Message != "" {
		return pgErr.Message
	}
	return r.err.Error()
}

// ProblemaTrasRechazo: claves únicas que el origen y el destino ya tienen las dos en
// un servicio cuyo gancho se ha negado a fusionar (TipoRechazo). No se sabe si el
// gancho las juntaría, porque se ha negado antes: se verán al volver a comprobar,
// una vez resuelto el rechazo. Reintentar sin resolverlo no cambia nada.
const ProblemaTrasRechazo = "tras_rechazo"

// ProblemaClaveNoComprobable: un índice único con `tenant` dentro de una expresión
// o del WHERE (pg.ClavesRepetidas). No se sabe si chocará al mover, así que no se da
// por bueno; lo arregla quien escribe el esquema de ese servicio, no el operador.
const ProblemaClaveNoComprobable = "clave_no_comprobable"

// Informe es la respuesta completa. OK solo si no hay ni bloqueos ni problemas: lo
// que no se ha podido comprobar no se da por bueno.
type Informe struct {
	OK       bool       `json:"ok"`
	Blockers []Bloqueo  `json:"blockers"`
	Problems []Problema `json:"problems"`
	// Dead es lo que ya no sirve a nadie y por eso no bloquea (D2, tanda 2): qué
	// borrará la fusión y qué se quedará sin estorbar. Se enseña para que el
	// operador sepa qué va a pasar antes de pedir la firma.
	Dead []Muerta `json:"dead"`
}

// Muerta es una línea de lo que no bloquea: organización, servicio, producto y
// tipo, con cuántas personas y filas. Nunca lleva quiénes.
type Muerta struct {
	Org     string `json:"org"`
	Service string `json:"service"`
	Product string `json:"product"`
	// Kind es TipoCopia (capturas de una época que ya no es la vigente) o
	// TipoEntrada (la entrada privada de una época soltada).
	Kind   string `json:"kind"`
	People int    `json:"people"`
	Rows   int    `json:"rows"`
	// Purge: la fusión las borra. Solo las copias del origen; las del destino no se
	// mueven y no estorban, y la entrada se queda con el nombre retirado.
	Purge  bool     `json:"purge"`
	Tables []string `json:"tables"`

	subjects map[string]struct{}
}

// SoloPasajeros: no hay bloqueos y todo lo que falta por comprobar puede
// desaparecer solo. Es la única situación en la que «vuelve a intentarlo» es un
// buen consejo.
func (i Informe) SoloPasajeros() bool {
	if len(i.Blockers) > 0 || len(i.Problems) == 0 {
		return false
	}
	for _, p := range i.Problems {
		if !p.Pasajero() {
			return false
		}
	}
	return true
}

// PreflightError es el informe como error, para el preflight dentro de la admisión
// y para MoveService. Su texto es el que guarda `org_merges.error` y pinta la
// pestaña Fusiones: en español y legible, con las tablas al final para quien
// diagnostica.
type PreflightError struct{ Informe }

func (e *PreflightError) Error() string {
	partes := make([]string, 0, len(e.Blockers)+len(e.Problems))
	for _, b := range e.Blockers {
		partes = append(partes, b.resumen())
	}
	for _, p := range e.Problems {
		partes = append(partes, p.resumen())
	}
	return "preflight de fusión: " + strings.Join(partes, "; ")
}

// Is: un informe con bloqueos es un ErrScopeBoundMerge, como el error de CheckScopeBoundMerge.
func (e *PreflightError) Is(target error) bool {
	return target == pg.ErrScopeBoundMerge && len(e.Blockers) > 0
}

var orgEnEspanol = map[string]string{"source": "origen", "target": "destino"}

var tipoEnEspanol = map[string]string{
	TipoFuente:     "fuente privada fuera de legacy",
	TipoCopia:      "copias retenidas de una fuente privada",
	TipoEnLasDos:   "la misma persona con un estado en las dos organizaciones que no se sabe juntar",
	TipoBoveda:     "bóveda cifrada",
	TipoEntrada:    "entrada privada cifrada",
	TipoMatrix:     "Matrix de Rooms",
	TipoDocumentos: "documentos cifrados de extremo a extremo",
	TipoChoque:     "clave repetida en las dos organizaciones",
	TipoRechazo:    "el propio servicio se niega a fusionar",
	TipoRetencion:  "copias que ya no lee nadie, conservadas por una retención legal",
	TipoOtro:       "datos ligados a la organización",
}

// queHacer es lo que puede hacer el operador, en una frase. Para «fuente» NO se le
// manda pedir que suelten: es decisión de cada persona y tiene un coste para ella.
// Donde soltar desbloquea se dice (queHacerSoltable); donde no (el correo no se
// suelta), también, para que nadie pierda en el servidor lo escrito desde que
// congeló para nada. Quien ya no tiene cuenta no puede hacer nada en ningún tipo.
var queHacer = map[string]string{
	TipoFuente:     "solo cada persona puede soltarla, y aquí no se puede asegurar que soltarla desbloquee la fusión: o no se puede soltar (el correo), o sus copias no se saben retirar, o a alguna de esas personas le quedaría otra cosa que bloquea (su estado en la otra organización, su entrada privada…)",
	TipoCopia:      "son copias de una fuente que sigue en uso, o de un producto que no sabe retirarlas; las que ya no sirven a nadie no salen aquí, porque la fusión las borra",
	TipoEnLasDos:   "juntar el estado de una misma persona de las dos organizaciones no está soportado todavía: las dos tienen historia de soltar, o una la tiene y la otra copias que nadie lee colgando de su estado",
	TipoBoveda:     "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoEntrada:    "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoMatrix:     "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoDocumentos: "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoChoque:     "no soportado: las dos organizaciones tienen la misma clave y el motor no elige cuál se queda; moverlo pararía la fusión a mitad. Desde aquí no hay nada que hacer sin perder datos: se arregla en ese servicio, enseñándole a juntarlas (su gancho platform_merge_prepare)",
	TipoRechazo:    "no soportado tal como están los datos: el motivo es el del servicio, y al mover haría lo mismo; si tiene arreglo, es en ese servicio, y luego se vuelve a comprobar",
	TipoRetencion:  "la fusión borraría estas copias, y una retención legal sobre esas personas o sobre toda la organización manda conservarlas: no se puede fusionar hasta que quien la puso la levante, y entonces se vuelve a comprobar",
	TipoOtro:       "no soportado: el motor de fusión no sabe mover estos datos",
}

// queHacerSoltable es el de una fuente que, soltada, deja de bloquear para todas
// sus personas (soltarLeDesbloquea). Sigue sin mandar soltar: es decisión de cada
// persona y tiene un coste para ella.
const queHacerSoltable = "solo cada persona puede soltarla, y es decisión suya: el servidor vuelve a lo que había al congelarla y lo escrito después se queda solo en sus aparatos; si la suelta, esta línea deja de bloquear la fusión"

func (b Bloqueo) queHacer() string {
	if b.Kind == TipoFuente && b.Releasable {
		return queHacerSoltable
	}
	return queHacer[b.Kind]
}

func (b Bloqueo) resumen() string {
	var s strings.Builder
	fmt.Fprintf(&s, "%s, %s: %s", b.Service, orgEnEspanol[b.Org], tipoEnEspanol[b.Kind])
	if b.Product != "" && b.Product != b.Service {
		fmt.Fprintf(&s, " de %s", b.Product)
	}
	switch {
	case b.People == 1:
		s.WriteString(", 1 persona")
	case b.People > 1:
		fmt.Fprintf(&s, ", %d personas", b.People)
	default:
		fmt.Fprintf(&s, ", %d filas", b.Rows)
	}
	if b.Gone > 0 {
		fmt.Fprintf(&s, " (%d sin cuenta: purgada o con la baja sin vuelta atrás)", b.Gone)
	}
	if b.Restorable > 0 {
		fmt.Fprintf(&s, " (%d con la baja aún restaurable)", b.Restorable)
	}
	if b.External > 0 {
		fmt.Fprintf(&s, " (%d que no son cuentas de Sytue ID)", b.External)
	}
	if b.Detail != "" {
		fmt.Fprintf(&s, ": «%s»", b.Detail)
	}
	fmt.Fprintf(&s, " [%s]", strings.Join(b.Tables, ", "))
	return s.String()
}

// tablasSinPolitica es el detalle de «sin_politica»: las tablas, en orden y, si lo
// que falta es que una política RESTRICTIVE deje pasar a la fusión, con su nombre.
// Sin él, quien lo lee buscaría una política de fusión permisiva que ya existe.
func tablasSinPolitica(inventory pg.TenantMergeInventory) string {
	tablas := slices.Clone(inventory.Missing)
	sort.Strings(tablas)
	for i, t := range tablas {
		if politicas := inventory.Restrictivas[t]; len(politicas) > 0 {
			tablas[i] = fmt.Sprintf("%s (política restrictiva que esconde filas a la fusión: %s)", t, strings.Join(politicas, ", "))
		}
	}
	return strings.Join(tablas, ", ")
}

func (p Problema) resumen() string {
	switch p.Kind {
	case "sin_conexion":
		return fmt.Sprintf("%s: sin conexión (%s)", p.Service, p.Detail)
	case "sin_politica":
		return fmt.Sprintf("%s: sin política de fusión en %s", p.Service, p.Detail)
	case ProblemaClaveNoComprobable:
		return fmt.Sprintf("%s: índice único que no se sabe comprobar (%s); reintentar no lo cambia", p.Service, p.Detail)
	case ProblemaErrorPersistente:
		return fmt.Sprintf("%s: la comprobación falla siempre igual (%s); reintentar no lo cambia", p.Service, p.Detail)
	case ProblemaTrasRechazo:
		return fmt.Sprintf("%s: claves repetidas en las dos organizaciones que no se sabe si el servicio juntaría, porque se ha negado antes (%s); se verán al volver a comprobar, una vez resuelto el rechazo", p.Service, p.Detail)
	case "error":
		return fmt.Sprintf("%s: la comprobación ha fallado y puede ser pasajero (%s)", p.Service, p.Detail)
	}
	return fmt.Sprintf("%s: %s", p.Service, p.Detail)
}

// Texto es el informe para `id rename-org`: una línea por bloqueo con qué puede
// hacer el operador, y otra por problema. Lo que no bloquea va aparte
// (TextoDeLoMuerto): bajo la cabecera de «no soportado», una línea de lo muerto se
// leía como un bloqueo más.
func (i Informe) Texto() string {
	var s strings.Builder
	for _, b := range i.Blockers {
		fmt.Fprintf(&s, "  · %s\n      %s", b.resumen(), b.queHacer())
		if b.Gone > 0 {
			s.WriteString("; quien ya no tiene cuenta no puede liberar nada, así que lo suyo bloquea hasta que Sytue sepa retirarlo")
		}
		if b.Restorable > 0 {
			s.WriteString("; quien tiene la baja aún restaurable no puede actuar mientras siga de baja, pero un administrador de su organización puede restaurarla dentro del plazo")
		}
		if b.External > 0 {
			s.WriteString("; lo de quien no tiene cuenta de Sytue ID no lo puede liberar nadie desde una cuenta, así que también bloquea")
		}
		s.WriteString(".\n")
	}
	for _, p := range i.Problems {
		fmt.Fprintf(&s, "  · %s\n", p.resumen())
	}
	return s.String()
}

// TextoDeLoMuerto es lo que no bloquea, una línea por organización, servicio,
// producto y tipo, con qué le pasará al fusionar. Vacío si no hay nada.
func (i Informe) TextoDeLoMuerto() string {
	var s strings.Builder
	for _, m := range i.Dead {
		fmt.Fprintf(&s, "  · %s\n", m.resumen())
	}
	return s.String()
}

// resumen de lo que no bloquea: qué es, de cuántos y qué le pasará al fusionar.
func (m Muerta) resumen() string {
	var s strings.Builder
	que := "copias de una época que ya no es la vigente"
	if m.Kind == TipoEntrada {
		que = "entrada privada de una época soltada"
	}
	fmt.Fprintf(&s, "%s, %s: %s", m.Service, orgEnEspanol[m.Org], que)
	if m.Product != "" && m.Product != m.Service {
		fmt.Fprintf(&s, " de %s", m.Product)
	}
	switch {
	case m.People == 1:
		s.WriteString(", 1 persona")
	case m.People > 1:
		fmt.Fprintf(&s, ", %d personas", m.People)
	}
	fmt.Fprintf(&s, ", %d filas: no bloquea", m.Rows)
	if m.Purge {
		s.WriteString("; la fusión las borra, porque nadie puede leerlas ya y sin borrarlas no se puede mover la fuente")
	} else {
		s.WriteString("; se quedan donde están y nadie las lee")
	}
	fmt.Fprintf(&s, " [%s]", strings.Join(m.Tables, ", "))
	return s.String()
}

// tipoDe clasifica una tabla bloqueante por su familia. Las familias son las de
// `sytue_scope_merge_register` en las migraciones y las del almacenamiento privado;
// lo que no encaja en ninguna sale como TipoOtro, nunca se omite.
func tipoDe(b pg.ScopeBoundBlocker) string {
	t := b.Table
	switch {
	case b.Reason == pg.BlockLegalHold:
		return TipoRetencion
	case b.Reason == pg.BlockKeyCollision:
		return TipoChoque
	case b.Reason == pg.BlockSharedState:
		return TipoEnLasDos
	case strings.HasSuffix(t, "_private_storage_states"):
		return TipoFuente
	case strings.Contains(t, "_private_storage_"):
		return TipoCopia
	case strings.HasPrefix(t, "pq_vault"):
		return TipoBoveda
	case strings.HasPrefix(t, "private_ingress_"), strings.HasPrefix(t, "mail_private_submission"):
		return TipoEntrada
	case strings.HasPrefix(t, "matrix_"):
		return TipoMatrix
	case strings.HasPrefix(t, "resource_e2e_"):
		return TipoDocumentos
	}
	return TipoOtro
}

// productoDe: la columna `product` si la tabla la tiene; si no, el prefijo de las
// tablas del almacenamiento privado (`sheets_private_storage_snapshot` es de
// Sheets aunque viva en la base de docs); y si tampoco, el servicio.
func productoDe(service string, b pg.ScopeBoundBlocker) string {
	if b.Product != "" {
		return b.Product
	}
	if i := strings.Index(b.Table, "_private_storage_"); i > 0 {
		return b.Table[:i]
	}
	return service
}

// agregar suma los bloqueos de un servicio al informe. Las personas se cuentan
// distintas por línea: quien tiene bóveda en tres tablas es una persona, no tres.
// `soltables` dice, por tabla de estado del servicio, dónde deja de bloquear su
// fuente al soltarla (soltarDesbloquea).
//
// UNA FUENTE ES SOLTABLE SOLO SI LO ES PARA TODAS SUS PERSONAS (revisión de la
// tanda 2 de D2, 2026-12-13). Antes bastaba con la tabla, y la consola prometía
// «si la suelta, esta línea deja de bloquear» a quien después se quedaba igual de
// bloqueado y sin lo escrito desde que congeló: con historia de soltar en la otra
// organización (al soltar, historia en las dos), o con otra cosa en el servicio que
// soltar no arregla (la entrada privada de Calendar, un preflight del destino en
// Photos). La promesa se hace solo si es verdad para todas las personas de la línea
// (soltarLeDesbloquea); en la duda, no se promete.
func agregar(bloqueos []Bloqueo, service string, found []pg.ScopeBoundBlocker, soltables map[string]string) []Bloqueo {
	noSoltable := map[int]bool{}
	for _, f := range found {
		org, kind, product := f.Org, tipoDe(f), productoDe(service, f)
		i := len(bloqueos)
		for j := range bloqueos {
			b := bloqueos[j]
			if b.Org == org && b.Service == service && b.Product == product && b.Kind == kind {
				i = j
				break
			}
		}
		if i == len(bloqueos) {
			bloqueos = append(bloqueos, Bloqueo{Org: org, Service: service, Product: product, Kind: kind, subjects: map[string]struct{}{}})
		}
		b := &bloqueos[i]
		b.Rows += f.Rows
		if kind == TipoFuente {
			if soltarLeDesbloquea(f, found, soltables) {
				b.Releasable = !noSoltable[i]
			} else {
				b.Releasable, noSoltable[i] = false, true
			}
		}
		tabla := f.Table
		if f.Constraint != "" {
			tabla += " (" + f.Constraint + ")"
		}
		if !slices.Contains(b.Tables, tabla) {
			b.Tables = append(b.Tables, tabla)
		}
		for _, s := range f.Subjects {
			b.subjects[s] = struct{}{}
		}
		b.People = len(b.subjects)
	}
	return bloqueos
}

// soltarLeDesbloquea: si cada persona de `f` (una fuente fuera de `legacy`) la
// suelta, ¿deja de bloquear todo lo suyo en este servicio? Tiene que cumplirse
// todo:
//
//   - la tabla de estado se puede soltar y desbloquea en esa organización
//     (soltarDesbloquea);
//   - ninguna está atada por lo que tiene en la otra organización (f.Tied): con
//     historia de soltar allí, o fuera de `legacy`, al soltar tendría historia en
//     las dos, y eso bloquea sin salida (TipoEnLasDos);
//   - ninguna tiene una retención legal en el origen (f.Held): al soltar, sus
//     capturas morirían y la retención las conservaría, que bloquea igual
//     (TipoRetencion);
//   - ninguna sale en otro bloqueo del servicio que soltar no quite. Soltar solo
//     mata las capturas de su producto en esa misma organización (todas con regla,
//     o soltarDesbloquea no la habría dado por buena). La entrada privada, una
//     clave repetida, una fila del destino atada a su estado (BlockSharedState) o
//     las capturas de la otra organización siguen ahí.
func soltarLeDesbloquea(f pg.ScopeBoundBlocker, found []pg.ScopeBoundBlocker, soltables map[string]string) bool {
	donde := soltables[f.Table]
	if f.Reason != pg.BlockState || len(f.Tied) > 0 || len(f.Held) > 0 ||
		(donde != soltableEnLasDos && (donde != soltableEnDestino || f.Org != "target")) {
		return false
	}
	capturas := strings.TrimSuffix(f.Table, "_private_storage_states") + "_private_storage_"
	for _, g := range found {
		if g.Table == f.Table && g.Org == f.Org && g.Reason == f.Reason {
			continue
		}
		muere := g.Org == f.Org && (g.Reason == pg.BlockScopeBound || g.Reason == pg.BlockCapture) &&
			strings.HasPrefix(g.Table, capturas) && g.Table != f.Table
		if muere {
			continue
		}
		if slices.ContainsFunc(g.Subjects, func(s string) bool { return slices.Contains(f.Subjects, s) }) {
			return false
		}
	}
	return true
}

// recorrer comprueba los dieciséis servicios y junta bloqueos y problemas. No
// para en el primero: el operador tiene que ver el problema entero.
//
// VA DE CUATRO EN CUATRO (segunda revisión de D2, 2026-12-07). Uno detrás de otro,
// el informe de una organización grande pasaba de los 30 s de la petición y nadie
// podía ni pedir ni aprobar la fusión. Cada servicio es una base distinta, así que
// no se estorban; el límite es para no pedir dieciséis conexiones de golpe. El orden
// del informe sigue siendo el de Services.
func recorrer(ctx context.Context, idDSN string, owner *Ownership, source, target string) ([]Bloqueo, []Problema, []Muerta) {
	resultados := make([]servicioComprobado, len(Services))
	turnos := make(chan struct{}, serviciosALaVez)
	var wg sync.WaitGroup
	for i, svc := range Services {
		wg.Go(func() {
			turnos <- struct{}{}
			defer func() { <-turnos }()
			resultados[i] = comprobarServicio(ctx, idDSN, owner, svc, source, target)
		})
	}
	wg.Wait()
	var bloqueos []Bloqueo
	var problemas []Problema
	var muertas []Muerta
	for i, svc := range Services {
		r := resultados[i]
		bloqueos = agregar(bloqueos, svc, r.found, r.soltables)
		bloqueos = append(bloqueos, r.rechazos...)
		problemas = append(problemas, r.problemas...)
		muertas = agregarMuertas(muertas, svc, r.dead)
	}
	return bloqueos, problemas, muertas
}

// agregarMuertas suma lo muerto de un servicio, por organización, producto y tipo,
// con las personas distintas de cada línea.
func agregarMuertas(muertas []Muerta, service string, dead []pg.DeadScopeRows) []Muerta {
	for _, d := range dead {
		kind := TipoCopia
		if d.Kind == pg.DeadIngress {
			kind = TipoEntrada
		}
		product := productoDe(service, pg.ScopeBoundBlocker{Table: d.Table, Product: d.Product})
		i := slices.IndexFunc(muertas, func(m Muerta) bool {
			return m.Org == d.Org && m.Service == service && m.Product == product && m.Kind == kind
		})
		if i < 0 {
			i = len(muertas)
			muertas = append(muertas, Muerta{Org: d.Org, Service: service, Product: product, Kind: kind, subjects: map[string]struct{}{}})
		}
		m := &muertas[i]
		m.Rows += d.Rows
		m.Purge = m.Purge || d.Purgeable()
		if !slices.Contains(m.Tables, d.Table) {
			m.Tables = append(m.Tables, d.Table)
		}
		for _, s := range d.Subjects {
			m.subjects[s] = struct{}{}
		}
		m.People = len(m.subjects)
	}
	return muertas
}

// serviciosALaVez: cuántas bases comprueba el informe a la vez.
const serviciosALaVez = 4

// servicioComprobado es lo que deja comprobarServicio para un servicio.
type servicioComprobado struct {
	found     []pg.ScopeBoundBlocker
	soltables map[string]string
	rechazos  []Bloqueo
	problemas []Problema
	// dead es lo que no bloquea porque ya no sirve a nadie.
	dead []pg.DeadScopeRows
}

func comprobarServicio(ctx context.Context, idDSN string, owner *Ownership, svc, source, target string) (r servicioComprobado) {
	pool, closeDatabase, err := serviceDatabase(ctx, idDSN, owner, svc)
	if err != nil {
		r.problemas = append(r.problemas, Problema{Service: svc, Kind: "sin_conexion", Detail: err.Error()})
		return r
	}
	var sinPolitica string
	var found []pg.ScopeBoundBlocker
	var dead []pg.DeadScopeRows
	var soltables map[string]string
	var errChoques error
	var sinComprobar []string
	err = pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		if len(inventory.Missing) > 0 {
			sinPolitica = tablasSinPolitica(inventory)
			return nil
		}
		soltables = soltarDesbloquea(inventory)
		inspection, err := pg.InspectScopeBoundMerge(ctx, tx, inventory, source, target)
		if err != nil {
			return err
		}
		found = append(found, inspection.Blockers...)
		dead = inspection.Dead
		// Si esto falla, lo ya encontrado se enseña igual: el operador tiene que
		// ver los bloqueos aunque una parte no se haya podido comprobar.
		choques, noComprobados, err := clavesQueChocarian(ctx, tx, inventory, source, target)
		found = append(found, choques...)
		sinComprobar, errChoques = noComprobados, err
		return nil
	})
	closeDatabase()
	switch {
	case err != nil:
		r.problemas = append(r.problemas, problemaDeError(svc, err))
	case sinPolitica != "":
		r.problemas = append(r.problemas, Problema{Service: svc, Kind: "sin_politica", Detail: sinPolitica})
	default:
		r = clasificarComprobacion(svc, found, soltables, sinComprobar, errChoques)
		r.dead = dead
	}
	return r
}

// clasificarComprobacion reparte lo que ha dejado la comprobación de un servicio que
// sí se ha podido leer: los bloqueos, el rechazo del gancho si lo hay, y lo que no se
// ha podido comprobar. Está aparte para probarla sin base de datos.
//
// Un rechazo NO tapa lo demás (tercera revisión de D2, 2026-12-13): los índices que
// no se saben comprobar se dicen igual, y las claves que ya chocaban antes del gancho
// salen como ProblemaTrasRechazo. El operador tiene que ver el problema entero antes
// de pedir firmas, no ir descubriéndolo un rechazo detrás de otro.
func clasificarComprobacion(svc string, found []pg.ScopeBoundBlocker, soltables map[string]string, sinComprobar []string, errChoques error) (r servicioComprobado) {
	r.found, r.soltables = found, soltables
	var rechazo *rechazoDelGancho
	switch {
	case errors.As(errChoques, &rechazo) && !transitorio(errChoques):
		// El gancho dice que no, y al mover diría lo mismo: es un bloqueo, no
		// algo «sin comprobar» que reintentar fuese a arreglar.
		r.rechazos = append(r.rechazos, Bloqueo{
			Org: "source", Service: svc, Product: svc, Kind: TipoRechazo,
			Detail: rechazo.motivo(), Tables: []string{PrepareFunc},
		})
		if len(rechazo.pendientes) > 0 {
			r.problemas = append(r.problemas, Problema{Service: svc, Kind: ProblemaTrasRechazo, Detail: clavesDe(rechazo.pendientes)})
		}
	case errChoques != nil:
		r.problemas = append(r.problemas, problemaDeError(svc, errChoques))
	}
	if len(sinComprobar) > 0 {
		r.problemas = append(r.problemas, Problema{Service: svc, Kind: ProblemaClaveNoComprobable, Detail: strings.Join(sinComprobar, "; ")})
	}
	return r
}

// clavesDe: «tabla (índice)» de cada choque, sin repetir y en orden, para el detalle
// de un problema.
func clavesDe(choques []pg.ScopeBoundBlocker) string {
	out := make([]string, 0, len(choques))
	for _, c := range choques {
		clave := c.Table
		if c.Constraint != "" {
			clave += " (" + c.Constraint + ")"
		}
		if !slices.Contains(out, clave) {
			out = append(out, clave)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// clavesQueChocarian ensaya lo que MoveService hace antes del primer UPDATE —la
// fusión encendida, el contrato de escritura de Notes y el gancho
// platform_merge_prepare de la base— dentro de un savepoint que SIEMPRE se deshace,
// y cuenta las claves únicas que chocarían (pg.ClavesRepetidas). El gancho cuenta
// porque es quien resuelve las colisiones que tienen solución (la autoridad S/MIME
// de Mail, la política de firmas de Docs, la de contacto externo de Rooms): contarlas
// sin él bloquearía fusiones que salen bien. Y si el gancho falla aquí, fallaría
// igual al mover: mejor saberlo ahora.
//
// EL GANCHO VA AL FINAL Y CON PLAZO (segunda revisión de D2, 2026-12-07). El gancho
// escribe en filas vivas —en Docs, Rooms y Mail también de terceras organizaciones—
// y esas filas quedan bloqueadas hasta deshacer el savepoint. Antes se ejecutaba
// primero y luego se contaban todas las tablas del servicio, que en una organización
// grande es mucho rato con filas ajenas bloqueadas. Ahora:
//
//  1. se cuenta todo sin el gancho, que solo lee;
//  2. el gancho corre en un savepoint propio con lock_timeout corto (si una fila
//     está ocupada, falla con 55P03, que es pasajero: no espera ni hace esperar);
//  3. se vuelven a contar SOLO las tablas que el gancho ha tocado, según los
//     contadores de la transacción (pg_stat_xact_user_tables), y ese savepoint se
//     deshace enseguida. Sin contadores (track_counts apagado) se vuelven a contar
//     todas, como antes: más lento, pero nunca da por bueno lo que no ha mirado.
//
// No escribe nada: lo que el gancho borra o cambia se deshace con el savepoint, y
// con él los ajustes de la transacción.
func clavesQueChocarian(ctx context.Context, tx pgx.Tx, inventory pg.TenantMergeInventory, source, target string) (_ []pg.ScopeBoundBlocker, sinComprobar []string, err error) {
	ensayo, err := tx.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("merge: abrir el ensayo de claves: %w", err)
	}
	defer func() {
		if rb := ensayo.Rollback(ctx); rb != nil && !errors.Is(rb, pgx.ErrTxClosed) {
			err = errors.Join(err, rb)
		}
	}()
	if err := pg.SetMerge(ctx, ensayo); err != nil {
		return nil, nil, err
	}
	if err := notesdb.MarkWriteTransaction(ctx, ensayo); err != nil {
		return nil, nil, err
	}
	tablas := movibles(inventory)
	sinGancho, sinComprobar, err := pg.ClavesRepetidas(ctx, ensayo, tablas, source, target)
	if err != nil {
		return nil, nil, err
	}
	var hayGancho bool
	if err := ensayo.QueryRow(ctx, prepareExistsSQL).Scan(&hayGancho); err != nil {
		return nil, nil, fmt.Errorf("merge: buscar %s: %w", PrepareFunc, err)
	}
	if !hayGancho {
		return sinGancho, sinComprobar, nil
	}
	conGancho, err := ensayo.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("merge: abrir el ensayo del gancho: %w", err)
	}
	defer func() {
		if rb := conGancho.Rollback(ctx); rb != nil && !errors.Is(rb, pgx.ErrTxClosed) {
			err = errors.Join(err, rb)
		}
	}()
	if _, err := conGancho.Exec(ctx, `SET LOCAL lock_timeout = '`+plazoDelGancho+`'`); err != nil {
		return nil, nil, err
	}
	antes, conContadores, err := escriturasDeLaTransaccion(ctx, conGancho)
	if err != nil {
		return nil, nil, err
	}
	if _, err := prepare(ctx, conGancho, source, target); err != nil {
		// Lo que no se ha podido comprobar no depende del gancho y se dice igual; lo
		// que chocaba antes de él va con el rechazo (ver rechazoDelGancho).
		return nil, sinComprobar, &rechazoDelGancho{err: err, pendientes: sinGancho}
	}
	despues, _, err := escriturasDeLaTransaccion(ctx, conGancho)
	if err != nil {
		return nil, nil, err
	}
	tocadas := tablas
	if conContadores {
		tocadas = slices.DeleteFunc(slices.Clone(tablas), func(t string) bool { return antes[t] == despues[t] })
	}
	tras, _, err := pg.ClavesRepetidas(ctx, conGancho, tocadas, source, target)
	if err != nil {
		return nil, nil, err
	}
	if err := conGancho.Rollback(ctx); err != nil {
		return nil, nil, err
	}
	// Lo de las tablas que el gancho no ha tocado vale tal cual; lo de las tocadas,
	// el recuento de después.
	choques := slices.DeleteFunc(sinGancho, func(b pg.ScopeBoundBlocker) bool { return slices.Contains(tocadas, b.Table) })
	return append(choques, tras...), sinComprobar, nil
}

// plazoDelGancho: lo que el gancho espera por una fila ocupada en el ensayo. Corto
// a propósito: el ensayo no debe hacer esperar a nadie, y un 55P03 sale como
// problema pasajero («vuelve a intentarlo»).
const plazoDelGancho = "2s"

// escriturasDeLaTransaccion: filas insertadas, cambiadas o borradas en esta
// transacción por tabla del esquema (las particiones, en su tabla raíz). Incluye lo
// de los savepoints vivos. `ok` es false si track_counts está apagado: entonces los
// contadores no dicen nada y hay que mirar todas las tablas.
func escriturasDeLaTransaccion(ctx context.Context, tx pgx.Tx) (_ map[string]int64, ok bool, err error) {
	if err := tx.QueryRow(ctx, `SELECT current_setting('track_counts') = 'on'`).Scan(&ok); err != nil || !ok {
		return nil, false, err
	}
	rows, err := tx.Query(ctx, `SELECT c.relname::text, sum(s.n_tup_ins + s.n_tup_upd + s.n_tup_del)::bigint
	  FROM pg_stat_xact_user_tables s
	  JOIN pg_class c ON c.oid = coalesce(pg_partition_root(s.relid), s.relid)
	 WHERE s.schemaname = current_schema()
	 GROUP BY c.relname`)
	if err != nil {
		return nil, false, fmt.Errorf("merge: escrituras de la transacción: %w", err)
	}
	out := map[string]int64{}
	for rows.Next() {
		var tabla string
		var n int64
		if err := rows.Scan(&tabla, &n); err != nil {
			rows.Close()
			return nil, false, err
		}
		out[tabla] = n
	}
	return out, true, rows.Err()
}

// movibles son las tablas que MoveService reetiqueta a ciegas: fuera las de estado,
// que junta pg.JuntarEstadoSinHistoria, y las capturas, que ya bloquean del origen.
func movibles(inventory pg.TenantMergeInventory) []string {
	out := make([]string, 0, len(inventory.Movable))
	for _, table := range inventory.Movable {
		if slices.Contains(inventory.PrivateStates, table) || slices.Contains(inventory.Captures, table) {
			continue
		}
		out = append(out, table)
	}
	return out
}

// Dónde deja de bloquear una fuente si la persona la suelta (soltarDesbloquea).
const (
	soltableEnDestino = "target"
	soltableEnLasDos  = "both"
)

// soltarDesbloquea dice, por tabla de estado con «soltar» (Releasable), dónde deja
// de bloquear su fuente si la persona la suelta:
//
//   - en las dos organizaciones, si todas las capturas de su producto tienen regla
//     de «lo muerto no bloquea» (D2, tanda 2): las de la época soltada mueren, no
//     cuentan en ninguna de las dos y la fusión borra las del origen;
//   - solo en el destino, si alguna no tiene regla pero ninguna está ligada al
//     ámbito: en el destino no se mueven y no estorban; en el origen bloquean;
//   - en ninguna, si alguna ligada al ámbito no tiene regla: bloquea en las dos.
//
// Mail no suelta nunca y no está en Releasable.
func soltarDesbloquea(inventory pg.TenantMergeInventory) map[string]string {
	out := map[string]string{}
	for _, state := range inventory.Releasable {
		prefijo := strings.TrimSuffix(state, "_private_storage_states") + "_private_storage_"
		delProducto := func(t string) bool { return t != state && strings.HasPrefix(t, prefijo) }
		sinRegla := func(t string) bool { return delProducto(t) && inventory.DeadRules[t] != pg.DeadCapture }
		switch {
		case !slices.ContainsFunc(inventory.ScopeBound, sinRegla) && !slices.ContainsFunc(inventory.Captures, sinRegla):
			out[state] = soltableEnLasDos
		case !slices.ContainsFunc(inventory.ScopeBound, sinRegla):
			out[state] = soltableEnDestino
		}
	}
	return out
}

// ComprobarFusion es el informe completo para la consola: recorre los servicios y
// separa a las personas sin cuenta. Abre una conexión por base, así que solo lo
// pide la administración de plataforma y antes de una operación rara.
//
// `bajasDesde` es el comienzo de la ventana en la que una baja todavía se puede
// deshacer (el mismo límite que reciben store.RestoreUser y ReactivateClosedUser):
// una baja posterior cuenta como restaurable, no como ida.
func ComprobarFusion(ctx context.Context, idDSN, source, target string, bajasDesde time.Time) (Informe, error) {
	return comprobar(ctx, idDSN, nil, source, target, bajasDesde)
}

// ComprobarFusionOwned es lo mismo sobre las sesiones del trabajo (`id rename-org`).
func ComprobarFusionOwned(ctx context.Context, owner *Ownership, source, target string, bajasDesde time.Time) (Informe, error) {
	if owner == nil {
		return Informe{}, fmt.Errorf("merge: missing ownership")
	}
	return comprobar(ctx, "", owner, source, target, bajasDesde)
}

func comprobar(ctx context.Context, idDSN string, owner *Ownership, source, target string, bajasDesde time.Time) (Informe, error) {
	bloqueos, problemas, muertas := recorrer(ctx, idDSN, owner, source, target)
	if len(bloqueos) > 0 {
		identity, closeDatabase, err := serviceDatabase(ctx, idDSN, owner, "id")
		if err != nil {
			return Informe{}, fmt.Errorf("merge: abrir Sytue ID para el informe: %w", err)
		}
		err = clasificarCuentas(ctx, identity, bloqueos, bajasDesde)
		closeDatabase()
		if err != nil {
			return Informe{}, err
		}
	}
	informe := nuevoInforme(bloqueos, problemas)
	if muertas != nil {
		informe.Dead = muertas
	}
	return informe, nil
}

func nuevoInforme(bloqueos []Bloqueo, problemas []Problema) Informe {
	// Nunca null en el JSON: la consola recorre las listas sin comprobarlo.
	if bloqueos == nil {
		bloqueos = []Bloqueo{}
	}
	if problemas == nil {
		problemas = []Problema{}
	}
	return Informe{OK: len(bloqueos)+len(problemas) == 0, Blockers: bloqueos, Problems: problemas, Dead: []Muerta{}}
}

// Lo que una persona puede hacer hoy con su cuenta, según Sytue ID. La tercera,
// «ida», no hace falta nombrarla: es todo lo que no sea una de estas dos.
const (
	cuentaViva        = "viva"
	cuentaRestaurable = "restaurable"
)

// cuentasSQL: el `sub` de las bases de servicio es el id de la cuenta en Sytue ID.
//
//   - «viva»: no está dada de baja. Una suspendida cuenta como viva, porque un
//     administrador puede reactivarla y entonces sí puede actuar.
//   - «restaurable»: dada de baja por un administrador y todavía dentro de su
//     ventana. Son las MISMAS condiciones que store.restaurarComo (baja ajena, sin
//     solicitud RGPD detrás, dentro del plazo) más no estar purgada.
//   - «ida»: todo lo demás. Purgada, «Borrar mi cuenta» (closed_by = la cuenta, que
//     es el art. 17 y no la deshace un administrador), baja por solicitud RGPD o
//     con la ventana vencida.
const cuentasSQL = `SELECT id::text,
	CASE WHEN status <> 'deleted' THEN 'viva'
	     WHEN purged_at IS NULL AND closed_by IS DISTINCT FROM id AND erasure_request_id IS NULL
	          AND (closed_at IS NULL OR closed_at >= $2) THEN 'restaurable'
	     ELSE 'ida' END
	FROM users WHERE id = ANY($1::uuid[])`

// clasificarCuentas rellena Gone, Restorable y External de cada línea. Un id que
// Sytue ID no conoce cuenta como ido; un `sub` que no es un id de cuenta (un
// destinatario por correo, un cliente OAuth) nunca tuvo cuenta y va aparte.
func clasificarCuentas(ctx context.Context, q pg.Querier, bloqueos []Bloqueo, bajasDesde time.Time) error {
	canon := map[string]string{}
	var ids []string
	for _, b := range bloqueos {
		for s := range b.subjects {
			if _, visto := canon[s]; visto {
				continue
			}
			id, err := uuid.Parse(s)
			if err != nil {
				canon[s] = ""
				continue
			}
			canon[s] = id.String()
			ids = append(ids, id.String())
		}
	}
	estados := map[string]string{}
	if len(ids) > 0 {
		rows, err := q.Query(ctx, cuentasSQL, ids, bajasDesde)
		if err != nil {
			return fmt.Errorf("merge: clasificar cuentas del informe: %w", err)
		}
		for rows.Next() {
			var id, estado string
			if err := rows.Scan(&id, &estado); err != nil {
				rows.Close()
				return err
			}
			estados[id] = estado
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	contarCuentas(bloqueos, canon, estados)
	return nil
}

// contarCuentas está separada de la consulta para poder probarla sin base de datos.
func contarCuentas(bloqueos []Bloqueo, canon, estados map[string]string) {
	for i := range bloqueos {
		b := &bloqueos[i]
		b.Gone, b.Restorable, b.External = 0, 0, 0
		for s := range b.subjects {
			id := canon[s]
			switch {
			case id == "":
				b.External++
			case estados[id] == cuentaViva:
			case estados[id] == cuentaRestaurable:
				b.Restorable++
			default:
				// «ida», o un id que Sytue ID no conoce: nadie puede actuar por él.
				b.Gone++
			}
		}
	}
}
