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
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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
	// TipoCopia: copias retenidas de una fuente, que se guardan al congelarla y se
	// quedan aunque la persona la suelte. Esta versión no sabe retirarlas (tanda 2).
	TipoCopia = "copia"
	// TipoEnLasDos: la misma persona tiene fila de estado con historia de soltar en
	// las dos organizaciones. Sin historia en alguna de las dos no bloquea: MoveService
	// se queda con una (pg.JuntarEstadoSinHistoria).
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
	// Releasable: fuente del DESTINO en un producto cuyas capturas no están ligadas
	// al ámbito (Notes, Contacts, Calendar, Drive). Si la persona la suelta, sus
	// capturas se quedan en el destino sin estorbar y esta línea deja de bloquear. En
	// el origen nunca: las capturas se quedan y bloquean como «copia».
	Releasable bool `json:"releasable"`
	// Tables son los nombres internos de las tablas, para quien diagnostica.
	Tables []string `json:"tables"`

	subjects map[string]struct{}
}

// Problema es lo que impide comprobar un servicio: no responde, le falta el
// contrato de fusión en alguna tabla o la comprobación falló.
type Problema struct {
	Service string `json:"service"`
	// Kind: "sin_conexion", "sin_politica" o "error".
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}

// Informe es la respuesta completa. OK solo si no hay ni bloqueos ni problemas: lo
// que no se ha podido comprobar no se da por bueno.
type Informe struct {
	OK       bool       `json:"ok"`
	Blockers []Bloqueo  `json:"blockers"`
	Problems []Problema `json:"problems"`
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
	TipoEnLasDos:   "la misma persona con historia de soltar en las dos organizaciones",
	TipoBoveda:     "bóveda cifrada",
	TipoEntrada:    "entrada privada cifrada",
	TipoMatrix:     "Matrix de Rooms",
	TipoDocumentos: "documentos cifrados de extremo a extremo",
	TipoChoque:     "clave repetida en las dos organizaciones",
	TipoOtro:       "datos ligados a la organización",
}

// queHacer es lo que puede hacer el operador, en una frase. Para «fuente» NO se le
// manda pedir que suelten: en el origen soltar deja las copias y la fusión sigue
// bloqueada, así que alguien perdería en el servidor lo escrito desde que congeló
// para nada. En el destino de algunos productos sí desbloquea (queHacerSoltable).
// Quien ya no tiene cuenta no puede hacer nada en ningún tipo.
var queHacer = map[string]string{
	TipoFuente:     "solo cada persona puede soltarla, y en esta versión soltar no desbloquea la fusión porque las copias se quedan",
	TipoCopia:      "se quedan aunque la persona haya soltado la fuente; esta versión no sabe retirarlas",
	TipoEnLasDos:   "juntar dos historias de soltar de una misma persona no está soportado todavía",
	TipoBoveda:     "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoEntrada:    "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoMatrix:     "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoDocumentos: "no soportado: el cifrado incluye la organización y el servidor no puede rehacerlo",
	TipoChoque:     "no soportado: el motor no elige cuál de las dos se queda, y moverlo fallaría a mitad de la fusión",
	TipoOtro:       "no soportado: el motor de fusión no sabe mover estos datos",
}

// queHacerSoltable es el de una fuente del destino que, soltada, deja de bloquear.
// Sigue sin mandar soltar: es decisión de cada persona y tiene un coste para ella.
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
	fmt.Fprintf(&s, " [%s]", strings.Join(b.Tables, ", "))
	return s.String()
}

func (p Problema) resumen() string {
	switch p.Kind {
	case "sin_conexion":
		return fmt.Sprintf("%s: sin conexión (%s)", p.Service, p.Detail)
	case "sin_politica":
		return fmt.Sprintf("%s: sin política de fusión en %s", p.Service, p.Detail)
	}
	return fmt.Sprintf("%s: %s", p.Service, p.Detail)
}

// Texto es el informe para `id rename-org`: una línea por bloqueo con qué puede
// hacer el operador, y otra por problema.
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

// tipoDe clasifica una tabla bloqueante por su familia. Las familias son las de
// `sytue_scope_merge_register` en las migraciones y las del almacenamiento privado;
// lo que no encaja en ninguna sale como TipoOtro, nunca se omite.
func tipoDe(b pg.ScopeBoundBlocker) string {
	t := b.Table
	switch {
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
// `soltables` son las tablas de estado del servicio cuya fuente, en el destino, deja
// de bloquear al soltarla (soltarDesbloqueaEnDestino).
func agregar(bloqueos []Bloqueo, service string, found []pg.ScopeBoundBlocker, soltables map[string]bool) []Bloqueo {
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
		if f.Reason == pg.BlockState && f.Org == "target" && soltables[f.Table] {
			b.Releasable = true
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

// recorrer comprueba los dieciséis servicios y junta bloqueos y problemas. No
// para en el primero: el operador tiene que ver el problema entero.
func recorrer(ctx context.Context, idDSN string, owner *Ownership, source, target string) ([]Bloqueo, []Problema) {
	var bloqueos []Bloqueo
	var problemas []Problema
	for _, svc := range Services {
		pool, closeDatabase, err := serviceDatabase(ctx, idDSN, owner, svc)
		if err != nil {
			problemas = append(problemas, Problema{Service: svc, Kind: "sin_conexion", Detail: err.Error()})
			continue
		}
		var sinPolitica []string
		var found []pg.ScopeBoundBlocker
		var soltables map[string]bool
		var errChoques error
		err = pool.InTx(ctx, func(tx pgx.Tx) error {
			inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
			if err != nil {
				return err
			}
			sinPolitica = inventory.Missing
			if len(sinPolitica) > 0 {
				return nil
			}
			soltables = soltarDesbloqueaEnDestino(inventory)
			var bound *pg.ScopeBoundError
			switch err := pg.CheckScopeBoundMerge(ctx, tx, inventory, source, target); {
			case errors.As(err, &bound):
				found = append(found, bound.Blockers...)
			case err != nil:
				return err
			}
			// Si esto falla, lo ya encontrado se enseña igual: el operador tiene que
			// ver los bloqueos aunque una parte no se haya podido comprobar.
			choques, err := clavesQueChocarian(ctx, tx, inventory, source, target)
			found = append(found, choques...)
			errChoques = err
			return nil
		})
		closeDatabase()
		switch {
		case err != nil:
			problemas = append(problemas, Problema{Service: svc, Kind: "error", Detail: err.Error()})
		case len(sinPolitica) > 0:
			sort.Strings(sinPolitica)
			problemas = append(problemas, Problema{Service: svc, Kind: "sin_politica", Detail: strings.Join(sinPolitica, ", ")})
		default:
			bloqueos = agregar(bloqueos, svc, found, soltables)
			if errChoques != nil {
				problemas = append(problemas, Problema{Service: svc, Kind: "error", Detail: errChoques.Error()})
			}
		}
	}
	return bloqueos, problemas
}

// clavesQueChocarian ensaya lo que MoveService hace antes del primer UPDATE —la
// fusión encendida, el contrato de escritura de Notes y el gancho
// platform_merge_prepare de la base— dentro de un savepoint que SIEMPRE se deshace,
// y cuenta entonces las claves únicas que chocarían (pg.ClavesRepetidas). El gancho
// va antes porque es quien resuelve las colisiones que tienen solución (la
// autoridad S/MIME de Mail, la política de firmas de Docs, la de contacto externo
// de Rooms): contarlas sin él bloquearía fusiones que salen bien. Y si el gancho
// falla aquí, fallaría igual al mover: mejor saberlo ahora.
//
// No escribe nada: lo que el gancho borra o cambia se deshace con el savepoint, y
// con él los ajustes de la transacción.
func clavesQueChocarian(ctx context.Context, tx pgx.Tx, inventory pg.TenantMergeInventory, source, target string) (_ []pg.ScopeBoundBlocker, err error) {
	ensayo, err := tx.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("merge: abrir el ensayo de claves: %w", err)
	}
	defer func() {
		if rb := ensayo.Rollback(ctx); rb != nil && !errors.Is(rb, pgx.ErrTxClosed) {
			err = errors.Join(err, rb)
		}
	}()
	if err := pg.SetMerge(ctx, ensayo); err != nil {
		return nil, err
	}
	if err := notesdb.MarkWriteTransaction(ctx, ensayo); err != nil {
		return nil, err
	}
	if _, err := prepare(ctx, ensayo, source, target); err != nil {
		return nil, err
	}
	return pg.ClavesRepetidas(ctx, ensayo, movibles(inventory), source, target)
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

// soltarDesbloqueaEnDestino son las tablas de estado cuya fuente, en el DESTINO,
// deja de bloquear si la persona la suelta: tienen «soltar» (Releasable) y ninguna
// tabla de capturas de su producto está ligada al ámbito. Las capturas ligadas
// (Bases, Cast, Hub, ERP, Photos, Docs) bloquean en las dos organizaciones, y las
// demás solo en el origen. Mail no suelta nunca.
func soltarDesbloqueaEnDestino(inventory pg.TenantMergeInventory) map[string]bool {
	out := map[string]bool{}
	for _, state := range inventory.Releasable {
		prefijo := strings.TrimSuffix(state, "_private_storage_states") + "_private_storage_"
		ligadas := slices.ContainsFunc(inventory.ScopeBound, func(t string) bool { return strings.HasPrefix(t, prefijo) })
		if !ligadas {
			out[state] = true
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
	bloqueos, problemas := recorrer(ctx, idDSN, owner, source, target)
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
	return nuevoInforme(bloqueos, problemas), nil
}

func nuevoInforme(bloqueos []Bloqueo, problemas []Problema) Informe {
	// Nunca null en el JSON: la consola recorre las dos listas sin comprobarlo.
	if bloqueos == nil {
		bloqueos = []Bloqueo{}
	}
	if problemas == nil {
		problemas = []Problema{}
	}
	return Informe{OK: len(bloqueos)+len(problemas) == 0, Blockers: bloqueos, Problems: problemas}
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
