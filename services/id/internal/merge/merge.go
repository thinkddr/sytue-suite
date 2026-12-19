// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package merge mueve los datos de una organización a otra en los diez
// servicios de la suite.
//
// POR QUÉ VIVE EN SYTUE ID Y NO EN CADA SERVICIO. Todas las bases lógicas
// (`id`, `mail`, `drive`, …) viven en la MISMA instancia RDB y las abre el mismo
// usuario: `02b-secretos.sh` materializa un único par de credenciales y solo
// cambia el nombre de la base en el DSN. Así que el DSN de cada servicio se
// deriva del propio de Sytue ID sin secretos nuevos, sin endpoints internos
// nuevos y sin diez despliegues coordinados. La alternativa —un endpoint de
// fusión por servicio— multiplicaba por diez el código y la superficie
// autenticada para mover exactamente las mismas filas con las mismas
// credenciales.
//
// CÓMO SOBREVIVE A RLS. Cada tabla de cada servicio lleva FORCE ROW LEVEL
// SECURITY con aislamiento por `app.tenant`. Una transacción normal NO ve las
// filas del origen, así que un UPDATE afectaría a cero filas y la fusión diría
// «hecho» sin mover nada. Por eso todo ocurre dentro de `pg.InMergeTx`
// (`app.merge='on'`) y por eso el preflight EXIGE que cada tabla con columna
// `tenant` tenga su política de fusión: sin ella el fallo sería mudo.
package merge

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/callaccess"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// Services son las bases lógicas que participan en una fusión, en el orden en
// que se recorren. El orden es estable para que un reintento repita la misma
// secuencia y el progreso guardado signifique siempre lo mismo.
//
// `analytics` va AL FINAL y no en su sitio alfabético: se incorporó después, y
// meterlo en medio habría cambiado el significado del progreso ya guardado de las
// fusiones en curso o fallidas. Añadir al final es lo único que no reescribe el
// pasado.
//
// `notes` va también AL FINAL, y por el mismo motivo: es un producto posterior y
// colocarlo en su sitio alfabético desplazaría el índice de todo lo que va detrás.
//
// Y `syphotos` detrás de todos, por lo mismo. Lo que mueve de esa base son los
// ÍNDICES —qué fotos hay, sus recetas de edición y sus álbumes—, no los ficheros:
// los originales están en Drive y se mueven con Drive, y las derivadas son caché
// regenerable que no hay que mover a ninguna parte.
//
// Y `syerp` el último, por la misma regla de no reescribir el pasado. Es el que
// más pesa de la lista: se lleva el ERP entero de la organización absorbida,
// incluido SU LIBRO DIARIO. Los asientos son inmutables, pero esa inmutabilidad
// prohíbe cambiarles diario, referencia, fecha o moneda —no el tenant—, así que
// pasan enteros sin reescribir contabilidad. Uno que se quedara atrás
// desaparecería del balance de la organización resultante.
var Services = []string{
	"mail", "drive", "docs", "calendar", "contacts", "rooms", "hub", "integrations", "cloud",
	"analytics", "notes", "syphotos", "syerp",
	// Sytue Cast va AL FINAL, no en su sitio «natural»: el progreso de una fusión
	// se guarda por posición en esta lista, y meterlo en medio reescribiría el de
	// las fusiones a medias. Entró cuando existió su primera tabla por tenant
	// (`videos`, migración 0001 de services/cast), que es lo que exige el test.
	"cast",
	// Sytue Web, detrás de Cast por la misma razón: entró con `sites`, su
	// primera tabla por tenant (migración 0001 de services/pages).
	"pages",
	// Sytue Bases, al final por la misma regla: entró con `bases`, su primera tabla por
	// tenant (migración 0001 de services/bases). Sus claves foráneas compuestas
	// (tenant, id) van DIFERIDAS (migración 0004) para que este bucle, que reescribe
	// tabla a tabla, no rompa una hija antes de llegar a su padre.
	"bases",
}

// ServiceResult es el resultado de mover un servicio.
type ServiceResult struct {
	Service string         `json:"service"`
	Rows    map[string]int `json:"rows"`
	Total   int            `json:"total"`
	// Prepared es lo que el gancho de la base decidió antes de mover, en prosa y
	// vacío si no hizo nada. Se registra en el log y en el progreso de la fusión:
	// descartar material de un cliente en silencio es exactamente lo que no se
	// puede hacer, aunque descartarlo sea lo correcto.
	Prepared string `json:"prepared,omitempty"`
	// Joined son, por tabla de estado, las filas `legacy` sin historia que se han
	// retirado porque la persona ya tenía fila en la otra organización
	// (pg.JuntarEstadoSinHistoria). No llevan nada de nadie, pero se cuentan y se
	// auditan igual: que no se pierda nada no quiere decir que no haya pasado nada.
	Joined map[string]int `json:"joined,omitempty"`
	// Purged es lo que la purga de lo muerto ha borrado del origen antes de mover
	// (pg.PurgeDeadScopeBound): por tabla, cuántas filas y de cuántas personas, sin
	// quiénes. Son capturas de una época que nadie puede leer ya, y aun así se
	// cuentan y se auditan.
	Purged []pg.PurgedRows `json:"purged,omitempty"`
	// Releases son, por tabla de estado, cuántas entradas de la historia de soltar
	// viajan al destino con las filas movidas. Solo el número: la historia va entera
	// en su fila y no se copia a ningún otro sitio.
	Releases map[string]int `json:"releases,omitempty"`
}

// PrepareFunc es el gancho OPCIONAL que una base puede definir para arreglar,
// dentro de la propia transacción de fusión, lo que un simple `UPDATE tenant` no
// sabe resolver. Recibe (origen, destino) y devuelve una frase para el operador,
// o NULL si no tocó nada.
//
// Existe porque hay conflictos que no son ambiguos: una organización que
// desaparece deja material que NO tiene sentido mover, y moverlo choca con una
// restricción. El caso que lo motivó es la autoridad S/MIME de Sytue Mail, con
// PRIMARY KEY (tenant): si las dos organizaciones tienen la suya, el UPDATE
// aborta la fusión entera, y la respuesta correcta —descartar la del origen, que
// ya no firma nada y cuyo ancla nadie tiene instalado— es criptografía de Mail,
// no del motor de fusión.
//
// El gancho lo declara CADA BASE en una migración suya, junto a las tablas que
// conoce, y este paquete solo pregunta si existe. Así el motor sigue sin saber
// nada de ningún servicio, que es la razón por la que puede vivir en Sytue ID
// (ver el encabezado del paquete): ni endpoints nuevos, ni credenciales nuevas,
// ni un despliegue coordinado para cambiar una regla de un solo servicio.
const PrepareFunc = "platform_merge_prepare"

const (
	// La firma se comprueba con to_regprocedure, que devuelve NULL —sin error— si
	// la función no existe. Una base sin gancho no paga nada.
	prepareExistsSQL = `SELECT to_regprocedure('` + PrepareFunc + `(text,text)') IS NOT NULL`
	prepareCallSQL   = `SELECT ` + PrepareFunc + `($1, $2)`
)

// prepare ejecuta el gancho de la base, si lo hay, dentro de la transacción de
// fusión y ANTES de mover nada: lo suyo es justamente quitar de en medio lo que
// haría fallar al UPDATE.
func prepare(ctx context.Context, tx pgx.Tx, source, target string) (string, error) {
	var existe bool
	if err := tx.QueryRow(ctx, prepareExistsSQL).Scan(&existe); err != nil {
		return "", fmt.Errorf("merge: buscar %s: %w", PrepareFunc, err)
	}
	if !existe {
		return "", nil
	}
	var nota *string
	if err := tx.QueryRow(ctx, prepareCallSQL, source, target).Scan(&nota); err != nil {
		return "", fmt.Errorf("merge: %s: %w", PrepareFunc, err)
	}
	if nota == nil {
		return "", nil
	}
	return *nota, nil
}

// DSNForDatabase deriva el DSN de la base lógica de `service` a partir del DSN de
// Sytue ID cambiando ÚNICAMENTE el nombre de la base. Devuelve error si el DSN de
// partida no es una URL con base: construir a mano una cadena de conexión a
// partir de trozos es como se acaba apuntando a la base equivocada.
//
// El nombre de la base se deduce del de la PROPIA base de ID, no se supone: cada
// despliegue nombra las suyas de una forma y las nombra todas igual. Scaleway las
// llama como el servicio (`id`, `mail`: deploy/production/02b-secretos.sh) y el
// piloto les antepone `sytue_` (`sytue_id`, `sytue_mail`:
// deploy/helm/bin/deploy.sh). Suponer el primero dejó la fusión de
// organizaciones y «Borrar mi cuenta» sin conectar en el piloto; leer el prefijo
// de la base de ID sirve en los dos sin una segunda opción que pueda discrepar.
func DSNForDatabase(idDSN, service string) (string, error) {
	if !identSafe(service) {
		return "", fmt.Errorf("merge: nombre de servicio no seguro: %q", service)
	}
	u, err := url.Parse(idDSN)
	if err != nil {
		return "", fmt.Errorf("merge: DSN ilegible: %w", err)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", fmt.Errorf("merge: el DSN no es postgres://: %q", u.Scheme)
	}
	idBase := strings.Trim(u.Path, "/")
	if idBase == "" {
		return "", errors.New("merge: el DSN no indica base de datos")
	}
	prefijo, ok := strings.CutSuffix(idBase, "id")
	if !ok {
		return "", fmt.Errorf("merge: la base de Sytue ID (%q) no termina en «id»: no se sabe cómo se llaman las de los demás servicios", idBase)
	}
	database := prefijo + service
	if !identSafe(database) {
		return "", fmt.Errorf("merge: nombre de base no seguro: %q", database)
	}
	u.Path = "/" + database
	return u.String(), nil
}

// identSafe replica la validación de pg para nombres de base: solo minúsculas,
// dígitos y guion bajo. Los nombres vienen de Services, no del usuario, pero la
// comprobación evita que un cambio futuro abra una inyección por el DSN.
func identSafe(s string) bool {
	if s == "" || len(s) > 63 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c == '_', c >= '0' && c <= '9':
		default:
			return false
		}
	}
	return s[0] < '0' || s[0] > '9'
}

// MoveService reescribe el tenant de todas las tablas de UNA base lógica, en una
// sola transacción: o se mueve el servicio entero o no se mueve nada de él. Es
// idempotente porque el criterio es `tenant = origen`: repetirlo tras un éxito
// mueve cero filas.
//
// Las colisiones de unicidad NO se resuelven en silencio. Si el destino ya tiene
// una fila que chocaría (misma dirección de correo, mismo nombre de grupo…), la
// transacción falla y la fusión queda en `failed` con la tabla y la restricción
// en el error. Inventar una desambiguación —renombrar, descartar, sufijar— sería
// perder datos de un cliente sin que nadie lo decidiera.
//
// Lo que SÍ puede resolverse es lo que no es ambiguo, y para eso está el gancho
// PrepareFunc: cada base declara en una migración suya qué hacer con el material
// que no tiene sentido mover, lo dice en prosa (ServiceResult.Prepared) y ocurre
// en esta misma transacción. La decisión la escribe quien conoce esos datos, no
// este bucle.
//
// UNA CLAVE REPETIDA SE REINTENTA, DOS VECES COMO MUCHO. Mientras dura la fusión las
// dos organizaciones siguen en uso, y hay filas que los servicios crean solos (la
// cuota y la raíz de Drive, el calendario por defecto, la presencia del Hub). Si una
// nace entre el gancho y el UPDATE, el UPDATE choca con 23505 y el servicio entero
// vuelve atrás. Repetirlo vuelve a pasar por el gancho, que es quien sabe juntarla.
// Una colisión de verdad (dos ficheros con el mismo nombre en la misma carpeta)
// falla igual las tres veces y sale con su error, como siempre.
func MoveService(ctx context.Context, pool pg.Database, source, target string, revokers ...callaccess.Revoker) (ServiceResult, error) {
	var (
		res ServiceResult
		err error
	)
	for intento := 1; intento <= intentosPorServicio; intento++ {
		res, err = moverServicio(ctx, pool, source, target, revokers...)
		if !esClaveRepetida(err) || ctx.Err() != nil {
			break
		}
	}
	return res, err
}

// intentosPorServicio: el primero y dos más. Una fila que nace en la ventana de
// microsegundos entre el gancho y el UPDATE no vuelve a nacer en la siguiente.
const intentosPorServicio = 3

// esClaveRepetida: el servidor rechazó una sentencia por una clave única (23505). Es
// un PgError, así que la transacción del servicio se deshizo entera.
func esClaveRepetida(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505"
}

func moverServicio(ctx context.Context, pool pg.Database, source, target string, revokers ...callaccess.Revoker) (ServiceResult, error) {
	res := ServiceResult{Rows: map[string]int{}}
	if source == target {
		return res, nil
	}
	err := pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		// Adopt the fixed binary contract before hooks or writes. It is harmless
		// in other service databases and never inferred from their name or data.
		if err := notesdb.MarkWriteTransaction(ctx, tx); err != nil {
			return fmt.Errorf("merge: notes write contract: %w", err)
		}
		if err := recorrerPasos(pasosEnLaBase(ctx, tx, source, target), &res); err != nil {
			return err
		}
		return callaccess.Flush(ctx, tx, "", firstCallRevoker(revokers))
	})
	return res, err
}

// pasosDeServicio son los pasos de MoveService en la base de un servicio, por
// separado para poder probar su orden sin base de datos.
type pasosDeServicio struct {
	inventario   func() (pg.TenantMergeInventory, error)
	inspeccionar func(pg.TenantMergeInventory) (pg.ScopeMergeInspection, error)
	purgar       func(pg.ScopeMergeInspection) ([]pg.PurgedRows, error)
	preparar     func() (string, error)
	mover        func(res *ServiceResult, table string, estado bool) error
}

func pasosEnLaBase(ctx context.Context, tx pgx.Tx, source, target string) pasosDeServicio {
	return pasosDeServicio{
		inventario: func() (pg.TenantMergeInventory, error) { return pg.ConsultaInventarioDeFusion(ctx, tx) },
		inspeccionar: func(inventory pg.TenantMergeInventory) (pg.ScopeMergeInspection, error) {
			return pg.InspectScopeBoundMerge(ctx, tx, inventory, source, target)
		},
		purgar: func(inspection pg.ScopeMergeInspection) ([]pg.PurgedRows, error) {
			return pg.PurgeDeadScopeBound(ctx, tx, inspection, source, target)
		},
		preparar: func() (string, error) { return prepare(ctx, tx, source, target) },
		mover: func(res *ServiceResult, table string, estado bool) error {
			return moverTabla(ctx, tx, res, table, estado, source, target)
		},
	}
}

// recorrerPasos es el orden de MoveService dentro de la transacción del servicio:
//
//  1. inventario, y si falta el contrato de alguna tabla, nada más;
//  2. lo que bloquea, en las dos organizaciones: si hay algo vivo, nada más;
//  3. la purga de las capturas muertas del origen (lo muerto no bloquea, D2 tanda
//     2): su FK sin cascada no deja mover la fila de estado si se quedan;
//  4. el gancho platform_merge_prepare de la base;
//  5. tabla a tabla, juntar las filas de estado sin historia y reetiquetar.
//
// La purga va DESPUÉS de la comprobación y ANTES del gancho: con algo vivo no se
// borra nada, y el gancho ya ve el origen sin lo muerto. Juntar las filas de estado
// sigue justo antes de cada UPDATE (pg.JuntarEstadoSinHistoria explica por qué).
// Todo en una transacción: si un paso falla, lo borrado vuelve.
func recorrerPasos(p pasosDeServicio, res *ServiceResult) error {
	inventory, err := p.inventario()
	if err != nil {
		return err
	}
	if len(inventory.Missing) > 0 {
		return fmt.Errorf("merge: sin política de fusión en %s: la reescritura sería muda",
			tablasSinPolitica(inventory))
	}
	inspection, err := p.inspeccionar(inventory)
	if err != nil {
		return err
	}
	if len(inspection.Blockers) > 0 {
		return &pg.ScopeBoundError{Blockers: inspection.Blockers}
	}
	if res.Purged, err = p.purgar(inspection); err != nil {
		return err
	}
	if res.Prepared, err = p.preparar(); err != nil {
		return err
	}
	for _, table := range inventory.Movable {
		if err := p.mover(res, table, slices.Contains(inventory.PrivateStates, table)); err != nil {
			return err
		}
	}
	return nil
}

// moverTabla reetiqueta una tabla y lo anota en el resultado. Si es de estado,
// antes deja una sola fila por persona (pg.JuntarEstadoSinHistoria): justo antes del
// UPDATE, para que una fila nacida durante la fusión (un aviso del Hub) no lo haga
// chocar con los servicios anteriores ya confirmados.
func moverTabla(ctx context.Context, tx pgx.Tx, res *ServiceResult, table string, estado bool, source, target string) error {
	if estado {
		n, err := pg.JuntarEstadoSinHistoria(ctx, tx, table, source, target)
		if err != nil {
			return err
		}
		if n > 0 {
			if res.Joined == nil {
				res.Joined = map[string]int{}
			}
			res.Joined[table] = n
		}
		historia, err := historiaQueViaja(ctx, tx, table, source)
		if err != nil {
			return err
		}
		if historia > 0 {
			if res.Releases == nil {
				res.Releases = map[string]int{}
			}
			res.Releases[table] = historia
		}
	}
	// El nombre de tabla viene del catálogo del propio esquema y se cita con
	// pgx.Identifier; los valores de tenant van SIEMPRE parametrizados.
	sql := fmt.Sprintf("UPDATE %s SET tenant = $1 WHERE tenant = $2",
		pgx.Identifier{table}.Sanitize())
	tag, err := tx.Exec(ctx, sql, target, source)
	if err != nil {
		return fmt.Errorf("merge: %s: %w", table, err)
	}
	if n := int(tag.RowsAffected()); n > 0 {
		res.Rows[table] = n
		res.Total += n
	}
	return nil
}

// historiaQueViaja cuenta las entradas de `releases` de las filas de estado del
// origen que el UPDATE va a llevar al destino. Sin la columna (Mail no suelta), cero.
func historiaQueViaja(ctx context.Context, tx pgx.Tx, table, source string) (int, error) {
	sql := fmt.Sprintf("SELECT coalesce(sum(jsonb_array_length(coalesce(to_jsonb(s)->'releases','[]'::jsonb))),0) FROM %s s WHERE s.tenant = $1",
		pgx.Identifier{table}.Sanitize())
	var n int64
	if err := tx.QueryRow(ctx, sql, source).Scan(&n); err != nil {
		return 0, fmt.Errorf("merge: historia de soltar en %s: %w", table, err)
	}
	return int(n), nil
}

// Leftover es una fila que TODAVÍA pertenece al origen después de mover.
type Leftover struct {
	Service string `json:"service"`
	Table   string `json:"table"`
	Rows    int    `json:"rows"`
}

// Verify cuenta lo que sigue siendo del origen tras mover los servicios. Devuelve
// la lista vacía cuando no quedó nada, que es el caso normal.
//
// POR QUÉ NO BASTA CON QUE MoveService NO DIERA ERROR. Ese bucle recorre las
// tablas que el catálogo listaba AL EMPEZAR su transacción, y declara el servicio
// movido si ningún UPDATE falló. Eso no es lo mismo que «no queda nada del
// origen»: una escritura que entrara entre el UPDATE de una tabla y el COMMIT del
// servicio —el origen sigue vivo y sus usuarios siguen trabajando hasta que se
// mueve la identidad— vuelve a dejar filas suyas detrás. Ninguna alarma salta,
// porque nada falló.
//
// La consulta va dentro de InMergeTx por la misma razón que la reescritura: sin
// `app.merge` la RLS filtra las filas del origen y el recuento sale cero. Un
// verificador que se salte eso no comprueba nada, y además CONFIRMA la fusión —es
// el peor resultado posible, porque convierte «no lo he mirado» en «está limpio».
func Verify(ctx context.Context, idDSN, source string) ([]Leftover, error) {
	return verify(ctx, idDSN, nil, source)
}

func VerifyOwned(ctx context.Context, owner *Ownership, source string) ([]Leftover, error) {
	if owner == nil {
		return nil, fmt.Errorf("merge: missing ownership")
	}
	return verify(ctx, "", owner, source)
}

func verify(ctx context.Context, idDSN string, owner *Ownership, source string) ([]Leftover, error) {
	var restos []Leftover
	for _, svc := range Services {
		pool, closeDatabase, err := serviceDatabase(ctx, idDSN, owner, svc)
		if err != nil {
			return nil, err
		}
		delSvc, err := LeftoversIn(ctx, pool, svc, source)
		closeDatabase()
		if err != nil {
			return nil, fmt.Errorf("merge: verificar %s: %w", svc, err)
		}
		restos = append(restos, delSvc...)
	}
	return restos, nil
}

// LeftoversIn cuenta lo que sigue siendo del origen en UNA base. Está separada de
// Verify porque es la parte que se puede probar: un test levanta un esquema real
// y comprueba que una fila rezagada se ve, mientras que Verify solo repite esto
// diez veces sobre DSN que en un test no existen.
func LeftoversIn(ctx context.Context, pool pg.Database, service, source string) ([]Leftover, error) {
	var restos []Leftover
	err := pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		for _, table := range inventory.Tables {
			sql := consultaDeRestos(table, slices.Contains(inventory.PrivateStates, table))
			var n int
			if err := tx.QueryRow(ctx, sql, source).Scan(&n); err != nil {
				return fmt.Errorf("merge: contar %s: %w", table, err)
			}
			if n > 0 {
				restos = append(restos, Leftover{Service: service, Table: table, Rows: n})
			}
		}
		return nil
	})
	return restos, err
}

// consultaDeRestos es el recuento de LeftoversIn en una tabla: el nombre del
// catálogo, citado, y el tenant siempre parametrizado.
//
// LO VACÍO QUE RENACE NO ES UN RESTO (decisión D2, cabos de la tanda 9). En una
// tabla de estado (PrivateStates) no cuenta la fila en `legacy` y sin historia
// (pg.EstadoVacio): no lleva nada de nadie, y el Hub la vuelve a crear en el origen
// con cada aviso, Docs al abrir, Drive con cada escritura. Contarla dejaba un aviso
// `platform.merge.leftover` por ronda del barrido y, con alguien conectado, paraba
// la fusión tras la última ronda (LeftoversError) por una fila vacía. Mientras siga
// vacía se queda con el nombre retirado del origen, como la entrada muerta del Hub;
// con historia o fuera de `legacy` cuenta, y lo que cuelgue de ella (capturas,
// entradas, avisos) cuenta en su propia tabla.
func consultaDeRestos(table string, deEstado bool) string {
	sql := fmt.Sprintf("SELECT count(*) FROM %s r WHERE r.tenant = $1", pgx.Identifier{table}.Sanitize())
	if deEstado {
		sql += " AND NOT " + pg.EstadoVacio("r")
	}
	return sql
}

// LeftoversError describe los restos en una frase para el operador y para el
// campo de fallo de `org_merges`, que es lo que se ve en la consola.
func LeftoversError(restos []Leftover) error {
	partes := make([]string, 0, len(restos))
	total := 0
	for _, r := range restos {
		partes = append(partes, fmt.Sprintf("%s.%s (%d)", r.Service, r.Table, r.Rows))
		total += r.Rows
	}
	return fmt.Errorf("quedan %d filas del origen tras mover: %s", total, strings.Join(partes, ", "))
}

// Preflight comprueba, ANTES de mover nada, que las diez bases son alcanzables y
// que ninguna tabla se quedaría fuera por falta de política. Una fusión a medias
// es cara de deshacer; descubrir en el servicio noveno que falta una política lo
// sería mucho más.
func Preflight(ctx context.Context, idDSN, source, target string) error {
	return preflight(ctx, idDSN, nil, source, target)
}

func PreflightOwned(ctx context.Context, owner *Ownership, source, target string) error {
	if owner == nil {
		return fmt.Errorf("merge: missing ownership")
	}
	return preflight(ctx, "", owner, source, target)
}

// preflight devuelve *PreflightError con TODOS los bloqueos y problemas (bloqueos.go). Aquí,
// dentro de la admisión, no se separa a las personas sin cuenta: eso lo hace el
// informe completo (ComprobarFusion), que se pide antes de la firma.
func preflight(ctx context.Context, idDSN string, owner *Ownership, source, target string) error {
	// Lo muerto no se dice aquí: no bloquea, y el informe completo ya lo enseñó
	// antes de pedir la firma.
	bloqueos, problemas, _ := recorrer(ctx, idDSN, owner, source, target)
	if len(bloqueos)+len(problemas) > 0 {
		return &PreflightError{nuevoInforme(bloqueos, problemas)}
	}
	return nil
}
