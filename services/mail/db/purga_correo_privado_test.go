// SPDX-License-Identifier: Apache-2.0

package db

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// Comprobaciones del TEXTO de la 0047, no de lo que hace (eso lo prueban las de
// integración de internal/store y de Sytue ID, que necesitan PostgreSQL).

const purgaCorreo = MigrationsDir + "/0047_purga_correo_privado"

func leer(t *testing.T, fsys fs.FS, nombre string) string {
	t.Helper()
	b, err := fs.ReadFile(fsys, nombre)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// funcionDePurga es el cuerpo de mail_private_purge en la subida.
func funcionDePurga(t *testing.T) string {
	t.Helper()
	f := regexp.MustCompile(`(?s)CREATE FUNCTION mail_private_purge\(t text.*?\nEND;`).FindString(leer(t, migrationFiles, purgaCorreo+".up.sql"))
	if f == "" {
		t.Fatal("la 0047 ya no crea mail_private_purge")
	}
	return f
}

// La entrada privada de Mail la abre la puerta común (platform/pkg/pg,
// private_ingress_purge_v1.sql): su subida se expande en la 0047 antes de
// mail_private_purge, y su bajada en la bajada. Mail no pone en esas tablas
// políticas suyas, que sumarían una segunda puerta a la misma entrada con otra
// llave.
//
// VISTO EN ROJO (2026-12-14): con la 0047 de H1, que abría las nueve tablas con sus
// propias políticas (mail_private_purge_read/_delete, product='mail') y no llevaba
// el marcador: ni la función de la puerta en la subida ni su bajada.
func TestLaEntradaDeMailSeAbreConLaPuertaComun(t *testing.T) {
	up := leer(t, Migrations, purgaCorreo+".up.sql")
	puerta := strings.Index(up, "CREATE OR REPLACE FUNCTION sytue_private_ingress_purging(")
	purga := strings.Index(up, "CREATE FUNCTION mail_private_purge(")
	if puerta < 0 || purga < 0 || puerta > purga {
		t.Errorf("la puerta común no se expande antes de mail_private_purge: puerta %d, purga %d", puerta, purga)
	}
	if down := leer(t, Migrations, purgaCorreo+".down.sql"); !strings.Contains(down, "DROP FUNCTION IF EXISTS sytue_private_ingress_purging(text,text,text);") {
		t.Error("la bajada no cierra la puerta común de la entrada")
	}
	// Las tablas a las que la 0047 pone sus propias políticas de purga.
	conPolitica := regexp.MustCompile(`(?s)FOREACH tab IN ARRAY ARRAY\[([^\]]*)\] LOOP\s*EXECUTE format\('CREATE POLICY mail_private_purge_`).
		FindAllStringSubmatch(leer(t, migrationFiles, purgaCorreo+".up.sql"), -1)
	if len(conPolitica) == 0 {
		t.Fatal("no se encontraron las políticas propias de Mail: ¿cambió la forma de la 0047?")
	}
	var tablas []string
	for _, m := range conPolitica {
		for tabla := range strings.SplitSeq(m[1], ",") {
			tablas = append(tablas, strings.Trim(strings.TrimSpace(tabla), "'"))
		}
	}
	slices.Sort(tablas)
	quiero := []string{"mail_private_storage_source", "mail_private_storage_states", "mail_private_submission_recipients", "mail_private_submissions"}
	if !slices.Equal(tablas, quiero) {
		t.Errorf("la 0047 pone políticas propias en %v; solo deben ir en %v", tablas, quiero)
	}
}

// mail_private_purge arma la llave común con la versión que acepta el SQL de la
// puerta y que arma pg.LlaveDePurgaDeEntradaPrivada, con el producto `mail`; la arma
// con la fusión apagada, que es como la puerta abre; no vuelve a encender la fusión
// hasta después de borrar; la desarma antes de encenderla para cancelar la cola, y
// la deja como estaba en cada salida que vuelve, igual que su propia llave.
//
// VISTO EN ROJO (2026-12-14): con la versión de la llave cambiada a «-v2» en la
// función; y aparte, sin restaurar la llave común en la salida de «no hay nada».
func TestLaPurgaDelCorreoArmaLaLlaveComunYLaDeja(t *testing.T) {
	f := funcionDePurga(t)
	guc := regexp.QuoteMeta(pg.PurgaDeEntradaPrivadaSettingKey)
	m := regexp.MustCompile(`set_config\('app\.merge','off',true\),\s*set_config\('app\.mail_private_purge',[^;]*?set_config\('` + guc +
		`',jsonb_build_array\('([^']+)','([^']+)',t,o\)::text,true\);`).FindStringSubmatchIndex(f)
	if m == nil {
		t.Fatalf("mail_private_purge no arma %s con la fusión apagada", pg.PurgaDeEntradaPrivadaSettingKey)
	}
	llave, err := pg.LlaveDePurgaDeEntradaPrivada("mail", "acme", "ana")
	if err != nil {
		t.Fatal(err)
	}
	var enGo []any
	if err := json.Unmarshal([]byte(llave), &enGo); err != nil {
		t.Fatal(err)
	}
	if version, producto := f[m[2]:m[3]], f[m[4]:m[5]]; version != enGo[0] || producto != enGo[1] {
		t.Errorf("la función arma [%q, %q, …]; pg arma [%q, %q, …]", version, producto, enGo[0], enGo[1])
	}
	armada := m[1]
	borrar := strings.Index(f, "DELETE FROM")
	desarmar := strings.Index(f, "set_config('"+pg.PurgaDeEntradaPrivadaSettingKey+"','',true)")
	encender := strings.Index(f[armada:], "set_config('app.merge','on',true)")
	switch {
	case borrar < armada || desarmar < borrar:
		t.Errorf("orden: armada %d, borrado %d, desarmada %d", armada, borrar, desarmar)
	case encender < 0 || armada+encender < desarmar:
		t.Errorf("la fusión se enciende con la llave común armada: armada %d, encendida %d, desarmada %d", armada, armada+encender, desarmar)
	}
	propia := strings.Count(f, "set_config('app.mail_private_purge',prev_key,true)")
	comun := strings.Count(f, "set_config('"+pg.PurgaDeEntradaPrivadaSettingKey+"',prev_entrada,true)")
	if propia < 2 || comun != propia {
		t.Errorf("la llave propia se restaura en %d salidas y la común en %d", propia, comun)
	}
}

// Con la admisión del tenant cerrada o retirada no se borra nada: mail_private_purge
// lo mira después de las retenciones legales (que mandan) y antes del primer DELETE,
// y se niega con el mismo error que daría la puerta común, que es el que Sytue ID y
// la purga del tenant ya saben leer.
//
// VISTO EN ROJO (2026-12-14): con la lectura de la admisión movida detrás del bucle
// de DELETE; y aparte, con el mensaje cambiado a «mail_private_purge_scope_not_open».
func TestLaPurgaDelCorreoMiraLaAdmisionAntesDeBorrar(t *testing.T) {
	f := funcionDePurga(t)
	retencion := strings.Index(f, "FROM public.legal_holds")
	admision := strings.Index(f, "FROM public.private_scope_admission_control")
	borrar := strings.Index(f, "DELETE FROM")
	if retencion < 0 || admision < 0 || borrar < 0 || retencion > admision || admision > borrar {
		t.Fatalf("orden: retención %d, admisión %d, borrado %d", retencion, admision, borrar)
	}
	const negativa = "ERRCODE='55000',MESSAGE='private_ingress_purge_scope_not_open'"
	if !strings.Contains(f[admision:borrar], negativa) {
		t.Errorf("con la admisión cerrada, mail_private_purge no da %s", negativa)
	}
	up := leer(t, Migrations, purgaCorreo+".up.sql")
	if puerta, _, _ := strings.Cut(up, "CREATE FUNCTION mail_private_purge("); !strings.Contains(puerta, negativa) {
		t.Errorf("la puerta común ya no da %s: Sytue ID lo traduce a ErrCorreoPrivadoAmbitoNoAbierto", negativa)
	}
}

// literalDeFormat devuelve, ya sin duplicar las comillas, el literal que abre
// `format('` en la posición i de src: lo que PostgreSQL ejecutará.
func literalDeFormat(src string, i int) string {
	var b strings.Builder
	for j := i; j < len(src); j++ {
		if src[j] != '\'' {
			b.WriteByte(src[j])
			continue
		}
		if j+1 < len(src) && src[j+1] == '\'' {
			b.WriteByte('\'')
			j++
			continue
		}
		break
	}
	return b.String()
}

// Las dos políticas de purga de las cuatro tablas de Mail se abren solo con su
// llave puesta y para las filas que esa llave nombra. Se comparan con lo que
// PostgreSQL ejecutará, ya sin duplicar las comillas del format(): si el texto
// pierde un par de comillas, la expresión deja de ser SQL y la 0047 no se aplica,
// con lo que Mail no arranca.
//
// VISTO EN ROJO (2026-12-14): con la 0047 de 45bac5340, que había perdido las
// comillas duplicadas del format() en las dos políticas y dejaba
// «coalesce(current_setting('app.mail_private_purge',true),)<> AND …».
func TestLasPoliticasDeMailSeAbrenSoloConSuLlave(t *testing.T) {
	up := leer(t, migrationFiles, purgaCorreo+".up.sql")
	const quiero = "coalesce(current_setting('app.mail_private_purge',true),'')<>'' AND public.mail_private_purge_open(tenant,owner_sub)"
	vistas := map[string]bool{}
	for _, m := range regexp.MustCompile(`EXECUTE format\('`).FindAllStringIndex(up, -1) {
		sql := literalDeFormat(up, m[1])
		politica := regexp.MustCompile(`^CREATE POLICY (mail_private_purge_\w+) ON public\.%I FOR (?:SELECT|DELETE) USING \((.*)\)$`).FindStringSubmatch(sql)
		if politica == nil {
			continue
		}
		vistas[politica[1]] = true
		if politica[2] != quiero {
			t.Errorf("%s se abre con\n\t%s\nquiero\n\t%s", politica[1], politica[2], quiero)
		}
	}
	if !vistas["mail_private_purge_read"] || !vistas["mail_private_purge_delete"] {
		t.Errorf("no se encontraron las dos políticas de purga de Mail: %v", vistas)
	}
}

// mail_private_purge no copia las condiciones con las que abre la puerta común de la
// entrada: se lo pregunta a ella (sytue_private_ingress_purging, con el producto de
// su llave), con las llaves ya armadas y antes de mirar si hay algo. Si la puerta
// ganara una condición y Mail tuviera su copia, con ella cerrada la entrada no se
// vería —sin error— y la purga borraría solo lo demás: la cuenta cerrada a medias, y
// en una supresión, dada por terminada.
//
// VISTO EN ROJO (2026-12-14): con la función de 2349cb4bc, que copiaba en su primera
// comprobación el mantenimiento, app.merge_source y app.merge_target de la puerta y
// no le preguntaba.
func TestLaPurgaDelCorreoPreguntaALaPuertaComun(t *testing.T) {
	f := funcionDePurga(t)
	armada := strings.Index(f, "set_config('"+pg.PurgaDeEntradaPrivadaSettingKey+"',jsonb_build_array(")
	pregunta := regexp.MustCompile(`IF NOT public\.sytue_private_ingress_purging\('mail',t,coalesce\(o,''\)\) THEN\s*RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='mail_private_purge_scope_invalid'`).FindStringIndex(f)
	mirar := strings.Index(f, "IF NOT hay THEN")
	switch {
	case pregunta == nil:
		t.Fatal("mail_private_purge no pregunta a la puerta común si abre")
	case armada < 0 || mirar < 0 || armada > pregunta[0] || pregunta[1] > mirar:
		t.Errorf("orden: llave armada %d, pregunta %v, «¿hay algo?» %d", armada, pregunta, mirar)
	}
	for _, copia := range []string{"app.merge_source", "app.merge_target"} {
		if strings.Contains(f, copia) {
			t.Errorf("mail_private_purge copia la condición %s de la puerta común en vez de preguntarle", copia)
		}
	}
}
