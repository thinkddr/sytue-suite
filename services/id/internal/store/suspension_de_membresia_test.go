// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// txDeMembresia sigue, en orden, lo que hace suspender o reactivar a alguien en una
// organización: lo que cambia en la base y lo que sale hacia Rooms.
type txDeMembresia struct {
	pgx.Tx
	suspendida bool
	pasos      []string
}

func (t *txDeMembresia) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(sql, "pg_advisory_xact_lock"), strings.Contains(sql, "pg_notify"):
	case strings.Contains(sql, "SET suspended_at = now()"):
		t.pasos = append(t.pasos, "suspender")
	case strings.Contains(sql, "SET suspended_at = NULL"):
		if !t.suspendida {
			return pgconn.NewCommandTag("UPDATE 0"), nil
		}
		t.pasos = append(t.pasos, "reactivar")
	case strings.Contains(sql, "UPDATE sessions") && strings.Contains(sql, "org_id=$1"):
		t.pasos = append(t.pasos, "sesiones de aquí")
	case strings.Contains(sql, "UPDATE refresh_tokens") && strings.Contains(sql, "org_id = $2"):
		t.pasos = append(t.pasos, "refresh de aquí")
	case strings.Contains(sql, "INSERT INTO events_outbox"):
		t.pasos = append(t.pasos, "activación a Rooms")
	default:
		panic("sentencia inesperada: " + sql)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *txDeMembresia) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	switch {
	case strings.Contains(sql, "SELECT suspended_at IS NOT NULL"):
		return filaFalsa{t.suspendida}
	case strings.Contains(sql, "SELECT o.slug"):
		return filaFalsa{"acme"}
	case strings.Contains(sql, "nextval('matrix_access_version_seq')"):
		return filaFalsa{int64(1)}
	}
	panic("consulta inesperada: " + sql)
}

// Suspender en una organización corta Rooms, las sesiones y los refresh de ESA, y solo si
// Rooms lo confirma. Repetirlo, como hace un directorio en cada sincronización, no hace nada.
//
// VISTO EN ROJO (2026-12-22): sin la salida por «ya», «repetir: pasos [Rooms removed acme
// suspender …]; quiero ninguno», y con Rooms caído cada sincronización habría fallado.
func TestSuspenderSoloEnUnaOrganizacion(t *testing.T) {
	const org, ana = "6f1c9b8e-1d2a-4c3b-9e8f-7a6b5c4d3e2f", "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	caido := errors.New("rooms no contesta")
	for _, c := range []struct {
		nombre    string
		ya        bool
		rooms     error
		reactivar bool
		cambiada  bool
		pasos     []string
	}{
		{nombre: "suspender", cambiada: true, pasos: []string{"Rooms removed acme", "suspender", "sesiones de aquí", "refresh de aquí"}},
		{nombre: "repetir", ya: true},
		{nombre: "con Rooms caído", rooms: caido, pasos: []string{"Rooms removed acme"}},
		{nombre: "reactivar", ya: true, reactivar: true, cambiada: true, pasos: []string{"reactivar", "activación a Rooms"}},
		{nombre: "reactivar a quien no lo está", reactivar: true},
	} {
		tx := &txDeMembresia{suspendida: c.ya}
		s := &Store{}
		s.SetExternalAccessGuard(ExternalAccessGuard{Apply: func(_ context.Context, m MatrixAccessChange) error {
			tx.pasos = append(tx.pasos, "Rooms "+m.Status+" "+m.Tenant)
			return c.rooms
		}})
		accion := s.SuspenderMembresia
		if c.reactivar {
			accion = s.ReactivarMembresia
		}
		cambiada, err := accion(context.Background(), tx, org, ana)
		if !errors.Is(err, c.rooms) || cambiada != c.cambiada {
			t.Errorf("%s: cambiada=%v err=%v; quiero %v, %v", c.nombre, cambiada, err, c.cambiada, c.rooms)
		}
		if !slices.Equal(tx.pasos, c.pasos) {
			t.Errorf("%s: pasos %v; quiero %v", c.nombre, tx.pasos, c.pasos)
		}
	}
}

// sinMirarLaSuspension son las funciones que leen o escriben membresías sin preguntar si
// están suspendidas, y por qué pueden. Se compara por igualdad: una consulta nueva que dé
// acceso y se olvide de la suspensión falla aquí, y una excepción que ya no hace falta, también.
var sinMirarLaSuspension = map[string]string{
	"EffectivePasswordPolicyForUser":     "la contraseña es de la cuenta: vale la política más dura de todas",
	"IniciarSupresionRGPD":               "la cuenta de quien está suspendido en otra parte tampoco se suprime desde aquí",
	"ListManagedOrgsPage":                "la segunda consulta cuenta a los miembros, y la suspendida lo es",
	"ListOrgUsers":                       "el directorio SCIM: tiene que seguir viendo a quien suspendió",
	"MiembrosQueNoSeSueltan":             "lo de una persona suspendida no se suelta",
	"OrgInsightsFor":                     "la pone condicionFiltro",
	"OrgUserIDForKey":                    "administrar: busca la ficha",
	"OrgsSinOtroAdministrador":           "la primera es la propia: si se va, deja la organización igual de sola",
	"OrgsSinOtroAdministradorBloqueando": "solo elige qué organizaciones bloquear",
	"PurgarCuentaPropia":                 "borra las de una cuenta purgada",
	"ResetUserMFA":                       "administrar",
	"SCIMStatusForOrg":                   "cuenta a las aprovisionadas",
	"SituacionDeDuena":                   "una persona suspendida sigue siendo miembro: lo suyo se guarda",
	"SituacionesDeDuenas":                "lo mismo, para muchas",
	"TieneOtraOrganizacion":              "suspendida en otra, su cuenta sigue siendo también de la otra",
	"ClosedUsersInOrg":                   "cuentas cerradas",
	"UpsertMembership":                   "dar un rol no la reactiva: conserva la marca",
	"addDynamicMember":                   "los grupos se conservan, sin valer, hasta que vuelva",
	"loadOrgUserAttrs":                   "lo mismo",
	"listOrgsSQL":                        "la segunda lista los correos de los propietarios",
	"miembrosParaRetirar":                "retirar de Rooms a quien ya lo está no cambia nada",
	"queueExternalOrgActivation":         "queueExternalActivation la mira persona a persona",
	"quitarMembresias":                   "las borra",
	"removeExternalOrgAccess":            "retira",
}

var refMembresias = regexp.MustCompile(`(?i)\b(FROM|JOIN|INTO|UPDATE)\s+memberships\b`)

// La vigilancia de que ninguna consulta nueva abra una puerta a quien está suspendido en
// una organización: cuenta, por función, cuántas veces nombra `memberships` y cuántas
// mira `suspended_at`.
//
// VISTO EN ROJO (2026-12-22): quitando `AND m.suspended_at IS NULL` de UserByAppPassword,
// «UserByAppPassword: lee membresías sin mirar si están suspendidas».
func TestTodaConsultaDeMembresiasMiraLaSuspension(t *testing.T) {
	vistas := map[string]bool{}
	for nombre, textos := range textosPorFuncion(t) {
		var membresias, suspension int
		for _, texto := range textos {
			membresias += len(refMembresias.FindAllString(texto, -1))
			suspension += strings.Count(texto, "suspended_at")
		}
		if membresias > suspension {
			vistas[nombre] = true
		}
	}
	compararConExcepciones(t, vistas, sinMirarLaSuspension, "lee membresías sin mirar si están suspendidas")
}

// textosPorFuncion son las cadenas del código del store, sin las pruebas, por la función,
// constante o variable en que están: con eso se vigila qué consulta mira qué.
func textosPorFuncion(t *testing.T) map[string][]string {
	t.Helper()
	ficheros, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	textos := map[string][]string{}
	mirar := func(nombre string, n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				textos[nombre] = append(textos[nombre], l.Value)
			}
			return true
		})
	}
	for _, nombre := range ficheros {
		if strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), nombre, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				mirar(d.Name.Name, d)
			case *ast.GenDecl:
				for _, e := range d.Specs {
					if v, ok := e.(*ast.ValueSpec); ok {
						mirar(v.Names[0].Name, v)
					}
				}
			}
		}
	}
	return textos
}

// compararConExcepciones falla por lo que se ha visto sin excepción escrita y por la
// excepción que ya no hace falta.
func compararConExcepciones(t *testing.T, vistas map[string]bool, excepciones map[string]string, fallo string) {
	t.Helper()
	if len(vistas) == 0 {
		t.Fatal("no se ha encontrado ninguna consulta: la búsqueda está rota")
	}
	for _, nombre := range slices.Sorted(maps.Keys(vistas)) {
		if excepciones[nombre] == "" {
			t.Errorf("%s: %s", nombre, fallo)
		}
	}
	for _, nombre := range slices.Sorted(maps.Keys(excepciones)) {
		if !vistas[nombre] {
			t.Errorf("%s: ya no hace falta la excepción; quítala", nombre)
		}
	}
}

// sinMirarElBloqueo son las sentencias que cambian el estado de una cuenta sin tener en
// cuenta el bloqueo de la plataforma (mig 0138), y por qué pueden.
var sinMirarElBloqueo = map[string]string{
	"DeleteUser":   "la borra: la marca se queda, y si la restauran vuelve bloqueada",
	"cerrarCuenta": "lo mismo",
}

// El SET de un UPDATE de users, hasta su WHERE.
var setDeUsers = regexp.MustCompile(`(?is)\bUPDATE\s+users\s+SET\b(.*?)(?:\bWHERE\b|$)`)

// Toda sentencia que cambia el estado de una cuenta decide qué hace con el bloqueo de la
// plataforma. Ninguna lo levanta: eso es solo de DesbloquearDesdeLaPlataforma.
//
// VISTO EN ROJO (2026-12-22): con el `status=$9` de antes, «UpdateUser: cambia el estado de
// la cuenta sin mirar si la bloqueó la plataforma».
func TestTodoCambioDeEstadoMiraElBloqueoDeLaPlataforma(t *testing.T) {
	estado := regexp.MustCompile(`(?i)\bstatus\s*=`)
	vistas := map[string]bool{}
	for nombre, textos := range textosPorFuncion(t) {
		for _, texto := range textos {
			for _, m := range setDeUsers.FindAllStringSubmatch(texto, -1) {
				if estado.MatchString(m[1]) && !strings.Contains(texto, "platform_blocked_at") {
					vistas[nombre] = true
				}
			}
		}
	}
	compararConExcepciones(t, vistas, sinMirarElBloqueo, "cambia el estado de la cuenta sin mirar si la bloqueó la plataforma")
}

// quitaLaMarca es lo que deja la cuenta sin el bloqueo de la plataforma.
var quitaLaMarca = regexp.MustCompile(`(?i)\bplatform_blocked_at\s*=\s*(?:NULL|CASE)`)

// VISTO EN ROJO (2026-12-22): con SetUserStatus quitándola al activar, «quitan la marca de la
// plataforma [DesbloquearDesdeLaPlataforma SetUserStatus]».
func TestSoloDesbloquearQuitaLaMarcaDeLaPlataforma(t *testing.T) {
	quitan := map[string]bool{}
	for nombre, textos := range textosPorFuncion(t) {
		if quitaLaMarca.MatchString(strings.Join(textos, "\n")) {
			quitan[nombre] = true
		}
	}
	if got := slices.Sorted(maps.Keys(quitan)); !slices.Equal(got, []string{"DesbloquearDesdeLaPlataforma"}) {
		t.Errorf("quitan la marca de la plataforma %v; quiero solo DesbloquearDesdeLaPlataforma", got)
	}
}

// txDeCuenta apunta las sentencias que cambian users, con sus argumentos. Con ninguna, no
// tocan ninguna fila; bloqueada es lo que contesta a si la bloqueó la plataforma.
type txDeCuenta struct {
	pgx.Tx
	ninguna, bloqueada bool
	sql                []string
	args               [][]any
}

func (t *txDeCuenta) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "UPDATE users") {
		t.sql, t.args = append(t.sql, sql), append(t.args, args)
	}
	if t.ninguna {
		return pgconn.NewCommandTag("UPDATE 0"), nil
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (t *txDeCuenta) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, "SELECT EXISTS") {
		return filaFalsa{t.bloqueada}
	}
	t.sql, t.args = append(t.sql, sql), append(t.args, args)
	return filaSinNada{}
}

type filaSinNada struct{}

func (filaSinNada) Scan(...any) error { return pgx.ErrNoRows }

// Quien no dice nada del estado (un cambio de puesto desde el directorio) no manda ninguno:
// mandar el que leyó antes deshacía la suspensión que se cruzara. Sin correo, tampoco se toca
// el que tiene ni si está verificado. Y bloquear desde la
// plataforma suspende y marca, en ese orden y en la misma transacción.
//
// VISTO EN ROJO (2026-12-22): con `defaultStatus(u.Status)` de argumento, «con estado ""
// manda "active"»; y sin el segundo UPDATE, «quiero suspender y marcar».
func TestElEstadoQueSeEscribeEnLaCuenta(t *testing.T) {
	const ana = "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	s := &Store{}
	for _, pedido := range []domain.Status{"", domain.StatusActive, domain.StatusSuspended} {
		tx := &txDeCuenta{}
		if _, err := s.UpdateUser(context.Background(), tx, domain.User{ID: ana, Status: pedido}); !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
		if len(tx.args) != 1 || tx.args[0][8] != pedido {
			t.Errorf("con estado %q manda %q", pedido, tx.args[0][8])
		}
		for _, trozo := range []string{"email = coalesce(nullif($2,''), email)", "WHEN $2 = '' THEN email_verified"} {
			if !strings.Contains(tx.sql[0], trozo) {
				t.Errorf("UpdateUser no dice %q: sin correo, lo vacía", trozo)
			}
		}
	}

	tx := &txDeCuenta{}
	if ok, err := s.BloquearDesdeLaPlataforma(context.Background(), tx, ana); err != nil || !ok {
		t.Fatalf("bloquear: %v, %v", ok, err)
	}
	if len(tx.sql) != 2 || tx.args[0][1] != domain.StatusSuspended ||
		!strings.Contains(tx.sql[1], "SET platform_blocked_at = now()") || tx.args[1][0] != ana {
		t.Errorf("bloquear hace %v con %v; quiero suspender y marcar", tx.sql, tx.args)
	}
}

// Activar una cuenta que bloqueó la plataforma se dice con su error, esté suspendida o dada
// de baja, y solo la desbloquea la plataforma: primero la marca y después el estado. A una
// dada de baja no le quita ni la marca, para que restaurada siga bloqueada.
//
// VISTO EN ROJO (2026-12-22): sin preguntar por la marca, «activar: <nil>; quiero la cuenta
// está bloqueada por la plataforma».
func TestSoloLaPlataformaLevantaSuBloqueo(t *testing.T) {
	const ana = "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	ctx, s := context.Background(), &Store{}
	for _, c := range []struct {
		bloqueada           bool
		activar, resucitada error
	}{
		{true, ErrBloqueadaPorLaPlataforma, ErrBloqueadaPorLaPlataforma},
		{false, nil, ErrNoRecuperable},
	} {
		if ok, err := s.SetUserStatus(ctx, &txDeCuenta{ninguna: true, bloqueada: c.bloqueada}, ana, domain.StatusActive); ok || !errors.Is(err, c.activar) {
			t.Errorf("activar: %v; quiero %v", err, c.activar)
		}
		if err := s.ReactivateClosedUser(ctx, &txDeCuenta{ninguna: true, bloqueada: c.bloqueada}, ana, time.Now()); !errors.Is(err, c.resucitada) {
			t.Errorf("reactivar una dada de baja: %v; quiero %v", err, c.resucitada)
		}
	}

	tx := &txDeCuenta{}
	if ok, err := s.DesbloquearDesdeLaPlataforma(ctx, tx, ana); err != nil || !ok {
		t.Fatalf("desbloquear: %v, %v", ok, err)
	}
	if len(tx.sql) != 2 || !strings.Contains(tx.sql[0], "SET platform_blocked_at = NULL") || tx.args[1][1] != domain.StatusActive {
		t.Errorf("desbloquear hace %v con %v; quiero quitar la marca y activar", tx.sql, tx.args)
	}
	tx = &txDeCuenta{ninguna: true, bloqueada: true}
	if ok, err := s.DesbloquearDesdeLaPlataforma(ctx, tx, ana); err != nil || ok || len(tx.sql) != 1 ||
		!strings.Contains(tx.sql[0], "status <> 'deleted'") {
		t.Errorf("desbloquear una dada de baja: %v, %v, %v; quiero que no toque nada", ok, err, tx.sql)
	}
}
