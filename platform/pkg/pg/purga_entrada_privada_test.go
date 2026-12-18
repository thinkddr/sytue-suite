// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Las nueve tablas que borra la supresión de una persona son las mismas nueve que
// parte la pieza, y las mismas que cuenta su bajada antes de cerrar la puerta: una
// que faltara en la purga se quedaría entera tras la supresión; una que sobrara
// haría fallar el DELETE contra el guardián que la pieza no partió; y una que
// faltara en la bajada la dejaría cerrar la puerta con filas dentro.
//
// VISTO EN ROJO (2026-12-14): quitando private_ingress_actions de
// tablasDeEntradaPrivada, «la purga de una persona borra [private_ingress_bodies …]
// y la pieza abre [private_ingress_actions private_ingress_bodies …]»; y quitándola
// de la lista de la bajada, «la bajada cuenta [private_ingress_bodies …]».
func TestLasTablasDeLaPurgaDeUnaPersonaSonLasDeLaPieza(t *testing.T) {
	pieza := tablasDelSQL(t, "la pieza", `(?s)FOREACH tabla IN ARRAY ARRAY\[(.*?)\] LOOP`, privateIngressPurgeV1)
	bajada := tablasDelSQL(t, "la bajada", `(?s)tablas text\[\]:=ARRAY\[(.*?)\];`, privateIngressPurgeDownV1)
	borra := TablasDeEntradaPrivada()
	slices.Sort(borra)
	if !slices.Equal(pieza, borra) {
		t.Fatalf("la purga de una persona borra %v y la pieza abre %v", borra, pieza)
	}
	if !slices.Equal(bajada, pieza) {
		t.Fatalf("la bajada cuenta %v y la pieza abre %v", bajada, pieza)
	}
}

// tablasDelSQL saca, ordenada, la lista de tablas entre comillas que `patron`
// captura en `sql`.
func tablasDelSQL(t *testing.T, donde, patron string, sql []byte) []string {
	t.Helper()
	m := regexp.MustCompile(patron).FindSubmatch(sql)
	if m == nil {
		t.Fatalf("no se encontró la lista de tablas de %s: ¿ha cambiado su forma?", donde)
	}
	nombres := regexp.MustCompile(`'([a-z_]+)'`).FindAllSubmatch(m[1], -1)
	out := make([]string, 0, len(nombres))
	for _, q := range nombres {
		out = append(out, string(q[1]))
	}
	slices.Sort(out)
	return out
}

// La supresión borra las hijas antes que las madres: cada FK entre las tablas de la
// entrada, sacada de la DDL compartida, va de una tabla que tablasDeEntradaPrivada
// borra antes a una que borra después. Con el orden al revés, el DELETE de la madre
// falla con 23503 (no se traduce), y toda supresión de alguien con, por ejemplo,
// cuerpos sellados fallaría en cada pasada sin terminar nunca. Las pruebas de
// integración solo siembran seis de las nueve tablas.
//
// VISTO EN ROJO (2026-12-14): con private_ingress_tasks delante de
// private_ingress_bodies en tablasDeEntradaPrivada, «private_ingress_bodies →
// private_ingress_tasks: la purga borra private_ingress_tasks antes».
func TestLaPurgaDeUnaPersonaBorraLasHijasAntes(t *testing.T) {
	cabecera := regexp.MustCompile(`(?:CREATE TABLE(?:\s+IF NOT EXISTS)?|ALTER TABLE)\s+(?:public\.)?(private_ingress_[a-z_]+)`)
	referencia := regexp.MustCompile(`REFERENCES\s+(?:public\.)?(private_ingress_[a-z_]+)`)
	orden := map[string]int{}
	for i, tabla := range tablasDeEntradaPrivada {
		orden[tabla] = i
	}
	fks := 0
	for nombre, sql := range map[string][]byte{
		"private_ingress_v1.sql": privateIngressV1, "private_ingress_authorization_v1.sql": privateIngressAuthorizationV1,
		"private_ingress_bodies_v1.sql": privateIngressBodiesV1, "private_ingress_handoff_v1.sql": privateIngressHandoffV1,
		"private_ingress_rejections_v1.sql": privateIngressRejectionsV1, "private_ingress_epoch_v1.sql": privateIngressEpochV1,
		"private_ingress_pq_v1.sql": privateIngressPQV1, "private_ingress_rotation_v1.sql": privateIngressRotationV1,
	} {
		cabeceras := cabecera.FindAllSubmatchIndex(sql, -1)
		for _, r := range referencia.FindAllSubmatchIndex(sql, -1) {
			// La FK es de la última tabla que se creó o alteró antes de ella.
			hija := ""
			for _, c := range cabeceras {
				if c[0] < r[0] {
					hija = string(sql[c[2]:c[3]])
				}
			}
			madre := string(sql[r[2]:r[3]])
			ih, okh := orden[hija]
			im, okm := orden[madre]
			switch {
			case !okh || !okm:
				t.Errorf("%s: la FK %q → %s es de una tabla que la purga no borra", nombre, hija, madre)
			case ih > im:
				t.Errorf("%s → %s: la purga borra %s antes", hija, madre, madre)
			}
			fks++
		}
	}
	// Hoy son ocho; con menos, el recorrido ha dejado de verlas.
	if fks < 8 {
		t.Fatalf("solo %d FK entre las tablas de la entrada: ¿ha cambiado la forma de la DDL?", fks)
	}
}

// La bajada de la pieza se niega con filas en la entrada ANTES de tocar ningún
// guardián: sin la puerta, la purga del tenant las contaría como cero y la daría por
// vacía, y la supresión ya no podría borrarlas. Una comprobación del texto; que se
// niega de verdad lo prueba la de integración de Calendar (0034).
//
// VISTO EN ROJO (2026-12-14): con la bajada como estaba en la tanda 8 (sin la
// negativa), «la bajada cierra la puerta sin mirar si queda entrada dentro».
func TestLaBajadaDeLaPuertaSeNiegaConFilas(t *testing.T) {
	bajada := string(privateIngressPurgeDownV1)
	niega := strings.Index(bajada, "MESSAGE='private_ingress_purge_rows_present'")
	toca := strings.Index(bajada, "DROP TRIGGER")
	if niega < 0 || toca < 0 || niega > toca {
		t.Fatal("la bajada cierra la puerta sin mirar si queda entrada dentro")
	}
}

// txGuion contesta a QueryRow y a Query con lo que se le dio, en orden, y anota
// cada sentencia. Exec contesta «1 fila»; con `falloDelete`, el primer DELETE falla
// con él y la transacción queda abortada, como en la base: todo Exec posterior
// falla con 25P02.
type txGuion struct {
	filas       [][]any
	sujetos     []*string
	sentencias  []string
	falloDelete error
	abortada    bool
}

func (t *txGuion) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	t.sentencias = append(t.sentencias, sql)
	switch {
	case t.abortada:
		return pgconn.CommandTag{}, &pgconn.PgError{Code: "25P02", Message: "current transaction is aborted"}
	case t.falloDelete != nil && strings.HasPrefix(sql, "DELETE"):
		t.abortada = true
		return pgconn.CommandTag{}, t.falloDelete
	}
	return pgconn.NewCommandTag("DELETE 1"), nil
}

func (t *txGuion) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	t.sentencias = append(t.sentencias, sql)
	if len(t.filas) == 0 {
		return filaGuion{err: errors.New("el guion no esperaba otra consulta: " + sql)}
	}
	f := t.filas[0]
	t.filas = t.filas[1:]
	return filaGuion{valores: f}
}

func (t *txGuion) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	t.sentencias = append(t.sentencias, sql)
	return &filasGuion{sujetos: t.sujetos, i: -1}, nil
}

type filaGuion struct {
	valores []any
	err     error
}

func (f filaGuion) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}
	for i, d := range dest {
		switch p := d.(type) {
		case *bool:
			*p = f.valores[i].(bool)
		case *string:
			*p = f.valores[i].(string)
		}
	}
	return nil
}

// filasGuion son las filas de legal_holds: un sujeto por fila (nil, la
// organización entera).
type filasGuion struct {
	pgx.Rows
	sujetos []*string
	i       int
}

func (f *filasGuion) Next() bool { f.i++; return f.i < len(f.sujetos) }

func (f *filasGuion) Scan(dest ...any) error {
	*dest[0].(**string) = f.sujetos[f.i]
	return nil
}

func (f *filasGuion) Err() error { return nil }
func (f *filasGuion) Close()     {}

// borrados son las tablas de los DELETE que vio el guion, en orden.
func (t *txGuion) borrados() []string {
	var out []string
	for _, s := range t.sentencias {
		if tabla, ok := strings.CutPrefix(s, `DELETE FROM "public".`); ok {
			tabla, _, _ = strings.Cut(tabla, " ")
			out = append(out, strings.Trim(tabla, `"`))
		}
	}
	return out
}

// Lo que decide PurgarEntradaPrivadaDeUnaPersona antes de borrar, sin base: sin
// las tablas no hay nada; sin la puerta no se sabe y se dice; con la puerta cerrada
// o una retención legal no se borra nada; sin filas de la persona no se pregunta por
// retenciones; y lo que borra va en el orden de tablasDeEntradaPrivada (que las
// hijas vayan antes que las madres lo vigila TestLaPurgaDeUnaPersonaBorraLasHijasAntes).
//
// Y, desde que arma la llave, la desarma y devuelve el tenant de antes en TODAS las
// salidas: la puerta cerrada y la retención legal no son errores de SQL y no abortan
// la transacción, y quien la siguiera usando (un SAVEPOINT liberado en vez de
// deshecho) tendría la puerta abierta para esa persona y cualquier DELETE posterior
// pasaría por encima de la retención. Con la transacción abortada el desarme no
// puede ejecutarse; el error que se devuelve es el que la abortó.
//
// VISTO EN ROJO (2026-12-14), invirtiendo a mano cada guarda: sin `!puerta`, «sin
// la puerta: err = el guion no esperaba otra consulta» (siguió adelante); sin
// `!abre`, «la puerta cerrada: err = pg: mirar la entrada privada de la persona: el
// guion no esperaba otra consulta»; sin `holds.Covers`, «una retención de la
// persona: err = <nil>» y lo mismo con la de la organización; y con las retenciones
// leídas antes de mirar si hay algo, «sin nada de la persona: err = pg: buscar las
// retenciones legales: el guion no esperaba otra consulta». Con el desarme solo al
// final del camino bueno (como estaba), «la puerta cerrada: no desarmó la llave ni
// devolvió el tenant» y lo mismo con las dos retenciones y la admisión cerrada.
func TestLaPurgaDeUnaPersonaDecideAntesDeBorrar(t *testing.T) {
	ana := "ana"
	sinNada := [][]any{{true, true}, {""}, {true}, {false}}
	conTodo := [][]any{{true, true}, {"previo"}, {true}, {true}, {true}, {""}}
	admision := &pgconn.PgError{Code: "55000", Message: "private_ingress_purge_scope_not_open", Detail: "acme: closed"}
	for _, c := range []struct {
		nombre      string
		filas       [][]any
		sujetos     []*string
		falloDelete error
		quiere      error
		borra       bool
		armada      bool
	}{
		{"sin las tablas", [][]any{{false, false}}, nil, nil, nil, false, false},
		{"sin la puerta", [][]any{{false, true}}, nil, nil, ErrPrivateIngressPurgeMissing, false, false},
		{"la puerta cerrada", [][]any{{true, true}, {""}, {false}}, nil, nil, ErrPrivateIngressPurgeClosed, false, true},
		{"sin nada de la persona", sinNada, nil, nil, nil, false, true},
		{"una retención de la persona", conTodo, []*string{&ana}, nil, ErrPrivateStorageLegalHold, false, true},
		{"una retención de la organización", conTodo, []*string{nil}, nil, ErrPrivateStorageLegalHold, false, true},
		{"la admisión cerrada", conTodo, nil, admision, ErrPrivateIngressPurgeScopeNotOpen, false, true},
		{"una retención de otra persona", conTodo, []*string{new("bea")}, nil, nil, true, true},
		{"sin retenciones", conTodo, nil, nil, nil, true, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			tx := &txGuion{filas: c.filas, sujetos: c.sujetos, falloDelete: c.falloDelete}
			filas, err := PurgarEntradaPrivadaDeUnaPersona(t.Context(), tx, "hub", "acme", "ana")
			if !errors.Is(err, c.quiere) || (c.quiere == nil && err != nil) {
				t.Fatalf("err = %v; quiere %v", err, c.quiere)
			}
			ultima := tx.sentencias[len(tx.sentencias)-1]
			desarma := strings.Contains(ultima, "set_config('"+PurgaDeEntradaPrivadaSettingKey+"','',true)") && strings.Contains(ultima, "set_config('app.tenant',$1,true)")
			if c.armada != desarma {
				t.Fatalf("no desarmó la llave ni devolvió el tenant (o lo hizo sin haberla armado): %q", ultima)
			}
			borrados := tx.borrados()
			if !c.borra {
				if len(filas) > 0 || (c.falloDelete == nil && len(borrados) > 0) {
					t.Fatalf("borró %v (%v)", borrados, filas)
				}
				if c.nombre == "sin nada de la persona" && slices.ContainsFunc(tx.sentencias, func(s string) bool { return strings.Contains(s, "legal_holds") }) {
					t.Fatal("sin nada de la persona: preguntó por las retenciones")
				}
				return
			}
			if !slices.Equal(borrados, tablasDeEntradaPrivada) || len(filas) != len(tablasDeEntradaPrivada) {
				t.Fatalf("borró %v (%v); quiere %v", borrados, filas, tablasDeEntradaPrivada)
			}
		})
	}
}

// Sin un ámbito válido no se toca la base: ni producto desconocido, ni tenant mal
// formado, ni persona vacía.
//
// VISTO EN ROJO (2026-12-14): sin `!validDepartedOwner(persona)`, «("hub", "acme",
// ""): err = pg: ¿tiene la base la purga de la entrada privada?: el guion no esperaba
// otra consulta»: la persona vacía llegaba a la base.
func TestLaPurgaDeUnaPersonaExigeSuAmbito(t *testing.T) {
	for _, c := range []struct{ producto, tenant, persona string }{
		{"", "acme", "ana"}, {"otro", "acme", "ana"}, {"hub", "", "ana"}, {"hub", "Acme", "ana"}, {"hub", "acme", ""},
	} {
		tx := &txGuion{}
		if _, err := PurgarEntradaPrivadaDeUnaPersona(t.Context(), tx, c.producto, c.tenant, c.persona); !errors.Is(err, ErrPrivateStorageScope) || len(tx.sentencias) > 0 {
			t.Errorf("(%q, %q, %q): err = %v, sentencias %q", c.producto, c.tenant, c.persona, err, tx.sentencias)
		}
	}
	if _, err := PurgarEntradaPrivadaDeUnaPersona(t.Context(), nil, "hub", "acme", "ana"); !errors.Is(err, ErrPrivateStorageScope) {
		t.Errorf("sin transacción: %v", err)
	}
}

// El 55000 del disparador de la admisión se distingue del guardián que conserva la
// historia: uno es una fusión en curso o un nombre retirado (se reintenta, o lo
// decide quien administra), el otro un fallo.
//
// VISTO EN ROJO (2026-12-14): comparando solo el código, «el guardián salió como
// ámbito no abierto».
func TestElErrorDeLaAdmisionDeLaEntrada(t *testing.T) {
	admision := &pgconn.PgError{Code: "55000", Message: "private_ingress_purge_scope_not_open", Detail: "acme: closed"}
	if err := mapearErrorDePurgaDeEntrada(admision); !errors.Is(err, ErrPrivateIngressPurgeScopeNotOpen) || !strings.Contains(err.Error(), "acme: closed") {
		t.Fatalf("la admisión cerrada: %v", err)
	}
	guardian := &pgconn.PgError{Code: "55000", Message: "private ingress history is retained"}
	if err := mapearErrorDePurgaDeEntrada(guardian); errors.Is(err, ErrPrivateIngressPurgeScopeNotOpen) {
		t.Fatalf("el guardián salió como ámbito no abierto: %v", err)
	}
}
