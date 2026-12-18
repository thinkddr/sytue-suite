// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"bytes"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	maildb "git.sytue.eu/sytue/one/services/mail/db"
)

// mailPurgaSQL es la función de mail 0047 que llama PurgarCorreoPrivadoEn.
func mailPurgaSQL(t *testing.T) []byte {
	t.Helper()
	b, err := fs.ReadFile(maildb.Migrations, maildb.MigrationsDir+"/0047_purga_correo_privado.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// La lista cerrada de motivos es la misma en Go y en la base de Mail: en la función
// que borra y en la llave que abre las políticas y los guardianes. Si una cambiara
// sin la otra, Go dejaría pasar un motivo que la base rechaza o, peor, la base
// aceptaría uno que Go no conoce (la baja propia).
//
// VISTO EN ROJO (2026-12-13): añadiendo 'account_purged' a la lista de la función
// en el SQL, y aparte a la de la llave.
func TestLosMotivosDeLaPurgaDelCorreoSonLosDelSQL(t *testing.T) {
	sql := mailPurgaSQL(t)
	quiero := slices.Sorted(slices.Values(motivosDePurgaDeCorreo))
	m := regexp.MustCompile(`motivo NOT IN \(([^)]*)\)`).FindSubmatch(sql)
	if m == nil {
		t.Fatal("la función ya no comprueba el motivo con NOT IN")
	}
	valores := strings.Split(string(m[1]), ",")
	funcion := make([]string, 0, len(valores))
	for _, v := range valores {
		funcion = append(funcion, strings.Trim(strings.TrimSpace(v), "'"))
	}
	slices.Sort(funcion)
	if !slices.Equal(funcion, quiero) {
		t.Errorf("la función acepta %v; Go %v", funcion, quiero)
	}
	enLaLlave := regexp.MustCompile(`k->>3='([a-z_]+)'`).FindAllSubmatch(sql, -1)
	llave := make([]string, 0, len(enLaLlave))
	for _, m := range enLaLlave {
		llave = append(llave, string(m[1]))
	}
	slices.Sort(llave)
	if !slices.Equal(llave, quiero) {
		t.Errorf("la llave abre con %v; Go %v", llave, quiero)
	}
}

// Con una retención legal activa no se borra nada: la consulta a legal_holds va
// después de bloquear las filas de estado y antes de leer las claves de los objetos
// y del primer DELETE, y cubre a la persona y a la organización entera. Las claves
// de los objetos se leen antes de borrar las tareas, que son lo único que lleva a
// ellas.
//
// VISTO EN ROJO (2026-12-13): moviendo la consulta a legal_holds detrás del bucle de
// DELETE, y aparte quitando «h.subject IS NULL» (la retención de la organización).
func TestLaPurgaDelCorreoMiraLasRetencionesAntesDeBorrar(t *testing.T) {
	sql := mailPurgaSQL(t)
	funcion := regexp.MustCompile(`(?s)CREATE FUNCTION mail_private_purge\(t text.*?\nEND;`).Find(sql)
	if funcion == nil {
		t.Fatal("no está mail_private_purge")
	}
	bloqueo := bytes.Index(funcion, []byte("FOR UPDATE"))
	retencion := bytes.Index(funcion, []byte("FROM public.legal_holds h WHERE h.tenant=t AND h.released_at IS NULL\n   AND (o IS NULL OR h.subject IS NULL OR h.subject=o)"))
	claves := bytes.Index(funcion, []byte("FROM public.private_ingress_tasks x"))
	borrar := bytes.Index(funcion, []byte("DELETE FROM"))
	switch {
	case bloqueo < 0 || retencion < 0 || claves < 0 || borrar < 0:
		t.Fatalf("falta algo: bloqueo %d, retención %d, claves %d, borrado %d", bloqueo, retencion, claves, borrar)
	case bloqueo >= retencion || retencion >= claves || claves >= borrar:
		t.Fatalf("orden equivocado: bloqueo %d, retención %d, claves %d, borrado %d", bloqueo, retencion, claves, borrar)
	}
}
