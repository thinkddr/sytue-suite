// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package noteshttp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/services/notes/internal/domain"
)

// TestLasEscriturasDeUnCuadernoAvisanAQuienesLoVen: cada ruta que escribe el contenido de
// un cuaderno o de una nota (`/notebooks/{id}`, sus notas, `/notes/{id}`…) pasa por
// quienesVen, que suma a la señal de cambios al dueño y a las personas con quien se
// compartió (ADR 0078). Quedan fuera las que no cambian lo que ven otras personas: los
// recordatorios y aplazar (de quien los pone), compartir y las peticiones de edición
// (ya avisan a quien toca), y exportar o importar. VISTO EN ROJO quitando el quienesVen
// de PUT /notes/{id}.
func TestLasEscriturasDeUnCuadernoAvisanAQuienesLoVen(t *testing.T) {
	fuente, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	ruta := regexp.MustCompile(`api\.(Post|Put|Patch|Delete)\("(/(?:notebooks|notes)/\{id\}[^"]*)", ([^\n]+)\)\n`)
	fuera := regexp.MustCompile(`/(people|edit-requests|reminder|postpone|export)`)
	vistas := 0
	for _, m := range ruta.FindAllStringSubmatch(string(fuente), -1) {
		if fuera.MatchString(m[2]) {
			continue
		}
		vistas++
		porNota := strings.HasPrefix(m[2], "/notes/")
		quiero := "h.quienesVen("
		if !strings.HasPrefix(m[3], quiero) || strings.HasSuffix(m[3], ", true)") != porNota {
			t.Errorf("%s %s no avisa a quienes ven lo escrito: %s", m[1], m[2], m[3])
		}
	}
	if vistas < 12 {
		t.Fatalf("solo %d escrituras de cuadernos y notas en server.go", vistas)
	}
}

// TestUnCuadernoDeLaOrganizacionAvisaATodaElla: crear un cuaderno de la organización, o
// dejarlo así al editarlo, suma a toda ella a la señal (2026-12-05), porque quienesVen lo
// miró antes de escribir; un cuaderno personal, a nadie más. Y las dos rutas lo llaman.
// Lo que se escribe DENTRO de un cuaderno de la organización (QuienesVenCuaderno y
// QuienesVenNota) lo cubre TestQuienesVenUnCuadernoYUnaNota, que necesita PostgreSQL.
//
// VISTO EN ROJO (2026-12-05) con avisarALaOrganizacion vacía (no avisó a nadie) y sin
// su llamada en UpdateNotebook.
func TestUnCuadernoDeLaOrganizacionAvisaATodaElla(t *testing.T) {
	for vis, quiero := range map[domain.Visibility][]string{
		domain.VisOrganization: {hubnotify.ATodaLaOrganizacion},
		domain.VisPersonal:     {},
	} {
		r := httptest.NewRequest(http.MethodPut, "/notebooks/x", http.NoBody)
		ctx, avisados := hubnotify.EscrituraDePrueba(r.Context())
		avisarALaOrganizacion(r.WithContext(ctx), domain.Notebook{Visibility: vis})
		if got := avisados(); !slices.Equal(got, quiero) {
			t.Errorf("un cuaderno %s avisa a %v; quiero %v", vis, got, quiero)
		}
	}
	fuente, err := os.ReadFile("handlers.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"CreateNotebook", "UpdateNotebook"} {
		_, cuerpo, _ := strings.Cut(string(fuente), "func (h *Handlers) "+f+"(")
		cuerpo, _, _ = strings.Cut(cuerpo, "\n}\n")
		if !strings.Contains(cuerpo, "avisarALaOrganizacion(r, nb)") {
			t.Errorf("%s no avisa a la organización", f)
		}
	}
}
