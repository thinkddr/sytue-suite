// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgconn"
)

// La puerta de la purga a la entrada privada llega a las migraciones por el
// envoltorio de la entrada (Hub, Mail y Calendar): la subida en .up.sql y la bajada
// en .down.sql, y nunca al revés.
//
// VISTO EN ROJO (2026-12-13): sin registrar los dos fragmentos en
// WithPrivateIngressDDL, la migración con el marcador fallaba con «unexpanded
// private migration marker».
func TestLaPurgaDeLaEntradaSeExpande(t *testing.T) {
	input := fstest.MapFS{
		"migrations/0021_purga.up.sql":   &fstest.MapFile{Data: []byte(privateIngressPurgeMarkerV1 + "\n")},
		"migrations/0021_purga.down.sql": &fstest.MapFile{Data: []byte(privateIngressPurgeDownMarkerV1 + "\n")},
	}
	wrapped := WithPrivateIngressDDL(input)
	up, err := fs.ReadFile(wrapped, "migrations/0021_purga.up.sql")
	if err != nil || !bytes.Contains(up, privateIngressPurgeV1) || bytes.Contains(up, []byte("-- sytue:private-")) {
		t.Fatalf("la subida no recibió el SQL compartido: %v", err)
	}
	down, err := fs.ReadFile(wrapped, "migrations/0021_purga.down.sql")
	if err != nil || !bytes.Contains(down, privateIngressPurgeDownV1) || bytes.Contains(down, privateIngressPurgeV1) {
		t.Fatalf("la bajada no recibió su SQL: %v", err)
	}
	input["migrations/0022_mal.down.sql"] = &fstest.MapFile{Data: []byte(privateIngressPurgeMarkerV1)}
	input["migrations/0023_mal.up.sql"] = &fstest.MapFile{Data: []byte(privateIngressPurgeDownMarkerV1)}
	for _, name := range []string{"migrations/0022_mal.down.sql", "migrations/0023_mal.up.sql"} {
		if _, err := fs.ReadFile(wrapped, name); err == nil {
			t.Fatalf("un marcador de la purga de la entrada se aceptó donde no va: %s", name)
		}
	}
}

// La llave dice qué se abre: todo el tenant (PurgarTenant), un producto o una
// persona en un producto, con null donde no se acota; y el SQL lee ese mismo GUC y
// esa misma versión.
//
// VISTO EN ROJO (2026-12-13): con lo vacío convertido en "" en vez de null, la llave
// de PurgarTenant no abría nada (el SQL compara "" con el producto de cada fila).
func TestLaLlaveDeLaPurgaDeLaEntrada(t *testing.T) {
	for _, c := range []struct{ producto, tenant, persona, quiere string }{
		{"", "acme", "", `["sytue-private-ingress-purge-v1",null,"acme",null]`},
		{"mail", "acme", "", `["sytue-private-ingress-purge-v1","mail","acme",null]`},
		{"mail", "acme", "ana", `["sytue-private-ingress-purge-v1","mail","acme","ana"]`},
	} {
		got, err := LlaveDePurgaDeEntradaPrivada(c.producto, c.tenant, c.persona)
		if err != nil || got != c.quiere {
			t.Errorf("llave(%q, %q, %q) = %s, %v; quiere %s", c.producto, c.tenant, c.persona, got, err, c.quiere)
		}
	}
	for _, mal := range []string{"", "Acme", "acme/otra"} {
		if got, err := LlaveDePurgaDeEntradaPrivada("", mal, ""); err == nil {
			t.Errorf("tenant %q aceptado: %s", mal, got)
		}
	}
	if !bytes.Contains(privateIngressPurgeV1, []byte("current_setting('"+PurgaDeEntradaPrivadaSettingKey+"',true)")) {
		t.Errorf("la subida no lee %s: la purga armaría un GUC que nadie mira", PurgaDeEntradaPrivadaSettingKey)
	}
	if !bytes.Contains(privateIngressPurgeV1, []byte("'"+versionLlaveEntradaPrivada+"'")) {
		t.Errorf("la subida no acepta la versión %s de la llave", versionLlaveEntradaPrivada)
	}
}

// Una comprobación del TEXTO del SQL, no de lo que hace (eso lo prueban las de
// integración del Hub): ninguna función ni política lleva el prefijo del contrato
// ligado al ámbito (el inventario de la fusión daría la tabla por declarada a
// medias), no queda ningún marcador sin expandir y la subida no concede INSERT ni
// UPDATE.
//
// VISTO EN ROJO (2026-12-13): un comentario de la subida que nombraba
// sytue_scope_merge_* la hizo fallar.
func TestElSQLDeLaPurgaDeLaEntradaNoConcedeEscritura(t *testing.T) {
	for nombre, sql := range map[string][]byte{"subida": privateIngressPurgeV1, "bajada": privateIngressPurgeDownV1} {
		if bytes.Contains(sql, []byte("sytue_scope_merge_")) {
			t.Errorf("la %s nombra sytue_scope_merge_*: el inventario sacaría de la fusión la entrada", nombre)
		}
		if bytes.Contains(sql, []byte("-- sytue:private-")) {
			t.Errorf("la %s lleva un marcador sin expandir", nombre)
		}
	}
	for _, concesion := range []string{"FOR INSERT", "FOR UPDATE", "FOR ALL"} {
		if bytes.Contains(privateIngressPurgeV1, []byte(concesion)) {
			t.Errorf("la subida concede %s a la purga", concesion)
		}
	}
}

// txQueAnota guarda cada sentencia y sus argumentos; no devuelve filas.
type txQueAnota struct {
	Querier
	sentencias []string
	args       [][]any
}

func (t *txQueAnota) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.sentencias = append(t.sentencias, sql)
	t.args = append(t.args, args)
	return pgconn.CommandTag{}, nil
}

// La purga se arma con set_config LOCAL: si fuera de sesión, la conexión volvería al
// pool con la puerta abierta para la siguiente transacción que la tomara.
//
// VISTO EN ROJO (2026-12-13): con set_config(..., false) en ArmarPurgaDeEntradaPrivada.
func TestLaPurgaSeArmaSoloParaSuTransaccion(t *testing.T) {
	tx := &txQueAnota{}
	if err := ArmarPurgaDeEntradaPrivada(t.Context(), tx, "", "acme", ""); err != nil {
		t.Fatal(err)
	}
	if len(tx.sentencias) != 1 {
		t.Fatalf("sentencias: %q", tx.sentencias)
	}
	sql := strings.ReplaceAll(tx.sentencias[0], " ", "")
	quiere := `["sytue-private-ingress-purge-v1",null,"acme",null]`
	if sql != "SELECTset_config('"+PurgaDeEntradaPrivadaSettingKey+"',$1,true)" || len(tx.args[0]) != 1 || tx.args[0][0] != quiere {
		t.Fatalf("la purga no se armó local y con la llave del tenant: %q %v", tx.sentencias[0], tx.args[0])
	}
	if err := ArmarPurgaDeEntradaPrivada(t.Context(), tx, "", "", ""); err == nil || len(tx.sentencias) != 1 {
		t.Fatalf("sin tenant se armó la purga: %v %q", err, tx.sentencias)
	}
}

// guardianesDeLaEntrada son las funciones con que la DDL compartida protege la
// entrada privada. Una migración de servicio que las nombra está partiéndolas o
// rehaciéndolas por su cuenta.
var guardianesDeLaEntrada = regexp.MustCompile(`sytue_private_ingress_(scope|body|claim_history|handoff|rejection)_guard`)

// Los guardianes de la entrada privada se parten en UN sitio,
// private_ingress_purge_v1.sql. Una segunda pieza que los partiera para su propia
// purga exigiría la forma original que esta ya cambió —y esta, la que aquella
// cambió—: las dos no podrían convivir en una base, y la segunda que llegara
// pararía la migración. Un servicio que necesite borrar su entrada arma la llave
// (LlaveDePurgaDeEntradaPrivada), con el producto y la persona.
//
// VISTO EN ROJO (2026-12-13): con la 0047 de la rama de Mail
// (0047_purga_correo_privado.up.sql, que parte los mismos trece guardianes en
// `<nombre>_borrado` con su propia llave) copiada en services/mail/db/migrations.
func TestLaEntradaPrivadaSeParteSoloAqui(t *testing.T) {
	ficheros, err := filepath.Glob(filepath.Join(raizRepo, "services", "*", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ficheros) == 0 {
		t.Fatal("no se encontró ninguna migración: la ruta del repositorio está mal")
	}
	for _, f := range ficheros {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := guardianesDeLaEntrada.Find(b); m != nil {
			rel, _ := filepath.Rel(raizRepo, f)
			t.Errorf("%s toca el guardián %s de la entrada privada: arma la llave de "+
				"private_ingress_purge_v1.sql (pg.LlaveDePurgaDeEntradaPrivada) en vez de partirlo otra vez", rel, m)
		}
	}
}

// Cada servicio con entrada privada expande la pieza de la purga, una vez, en una
// migración posterior a la última que monta la entrada, con su bajada en el .down.sql
// de esa misma versión. Sin ella, pg.PurgarTenant arma la llave y no ve nada: la
// tabla sale con cero filas, la base se da por vacía y la entrada sobrevive a la
// organización. Es lo que le pasaba a Calendar (0018 a 0026) hasta su 0034.
//
// VISTO EN ROJO (2026-12-14): sin la 0034 de Calendar, «services/calendar/db/migrations:
// la entrada privada se monta hasta la 0026 y 0 migraciones expanden la purga ([])».
func TestCadaEntradaPrivadaLaVeLaPurga(t *testing.T) {
	carpetas, err := filepath.Glob(filepath.Join(raizRepo, "services", "*", "db", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	conEntrada := 0
	for _, carpeta := range carpetas {
		rel, _ := filepath.Rel(raizRepo, carpeta)
		ficheros, err := filepath.Glob(filepath.Join(carpeta, "*.sql"))
		if err != nil {
			t.Fatal(err)
		}
		ultimaEntrada := ""
		var purgas, bajadas []string
		for _, f := range ficheros {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			base := filepath.Base(f)
			version, _, _ := strings.Cut(base, "_")
			if strings.HasSuffix(base, ".up.sql") && montaLaEntrada(b) && version > ultimaEntrada {
				ultimaEntrada = version
			}
			if bytes.Contains(b, []byte(privateIngressPurgeMarkerV1)) {
				purgas = append(purgas, base)
			}
			if bytes.Contains(b, []byte(privateIngressPurgeDownMarkerV1)) {
				bajadas = append(bajadas, base)
			}
		}
		if ultimaEntrada == "" {
			if len(purgas)+len(bajadas) > 0 {
				t.Errorf("%s: expande la purga de la entrada privada (%v %v) sin tener entrada", rel, purgas, bajadas)
			}
			continue
		}
		conEntrada++
		if len(purgas) != 1 {
			t.Errorf("%s: la entrada privada se monta hasta la %s y %d migraciones expanden la purga (%v); tiene que ser una",
				rel, ultimaEntrada, len(purgas), purgas)
			continue
		}
		subida := purgas[0]
		if version, _, _ := strings.Cut(subida, "_"); version <= ultimaEntrada {
			t.Errorf("%s: %s expande la purga antes de la %s, que todavía monta la entrada", rel, subida, ultimaEntrada)
		}
		if quiere := strings.TrimSuffix(subida, ".up.sql") + ".down.sql"; len(bajadas) != 1 || bajadas[0] != quiere {
			t.Errorf("%s: la bajada de la purga tiene que ir en %s y solo ahí; está en %v", rel, quiere, bajadas)
		}
	}
	if conEntrada < 3 {
		t.Fatalf("solo %d servicios con entrada privada (Hub, Mail y Calendar la tienen): ¿han cambiado los marcadores?", conEntrada)
	}
}

// montaLaEntrada dice si una migración expande alguna pieza de la DDL de la entrada
// privada que no sea la de la purga.
func montaLaEntrada(sql []byte) bool {
	for linea := range bytes.SplitSeq(sql, []byte("\n")) {
		linea = bytes.TrimSpace(linea)
		if bytes.HasPrefix(linea, []byte("-- sytue:private-ingress-")) &&
			!bytes.Equal(linea, []byte(privateIngressPurgeMarkerV1)) && !bytes.Equal(linea, []byte(privateIngressPurgeDownMarkerV1)) {
			return true
		}
	}
	return false
}
