// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestIndiceDeTextoIncrementalYPersistencia(t *testing.T) {
	t.Parallel()
	idx := NuevoIndiceDeTexto()

	docA := reabrir(t, bytesDePrueba("Factura del Camión eléctrico", "Envío urgente a Madrid"))
	docB := reabrir(t, bytesDePrueba("Acta de la reunión anual", "Cláusula de confidencialidad"))
	docC := reabrir(t, bytesDePrueba("Informe de Frau Müller sobre la Straße"))

	// Primera indexación.
	if cambiado, err := idx.Indexar("/docs/a.pdf", "a.pdf", "h1", docA); err != nil || !cambiado {
		t.Fatalf("Indexar a.pdf: %v, %v", cambiado, err)
	}
	// Misma huella: se salta sin trabajo.
	if cambiado, err := idx.Indexar("/docs/a.pdf", "a.pdf", "h1", docA); err != nil || cambiado {
		t.Fatalf("Indexar a.pdf sin cambio: %v, %v", cambiado, err)
	}
	if _, err := idx.Indexar("/docs/b.pdf", "b.pdf", "h2", docB); err != nil {
		t.Fatal(err)
	}
	if _, err := idx.Indexar("/docs/c.pdf", "c.pdf", "h3", docC); err != nil {
		t.Fatal(err)
	}

	// Búsqueda insensible a diacríticos y mayúsculas.
	for _, caso := range []struct {
		consulta, ruta string
		pagina         int
	}{
		{"camion", "/docs/a.pdf", 0},
		{"REUNION", "/docs/b.pdf", 0},
		{"muller", "/docs/c.pdf", 0},
		{"strasse", "/docs/c.pdf", 0},
		{"envio", "/docs/a.pdf", 1},
	} {
		res := idx.Buscar(caso.consulta, OpcionesBusquedaIndice{})
		if len(res) != 1 || res[0].Ruta != caso.ruta || len(res[0].Coincidencias) != 1 || res[0].Coincidencias[0].Pagina != caso.pagina {
			t.Errorf("Buscar(%q) = %+v", caso.consulta, res)
		}
	}

	// Actualización con nueva huella sustituye los posteos antiguos.
	docA2 := reabrir(t, bytesDePrueba("Factura de bicicleta plegable", "Envío estándar a Valencia"))
	if cambiado, err := idx.Indexar("/docs/a.pdf", "a.pdf", "h1-v2", docA2); err != nil || !cambiado {
		t.Fatalf("reindexar a.pdf: %v, %v", cambiado, err)
	}
	if res := idx.Buscar("camion", OpcionesBusquedaIndice{}); len(res) != 0 {
		t.Errorf("término viejo siguió en el índice: %+v", res)
	}
	if res := idx.Buscar("bicicleta", OpcionesBusquedaIndice{}); len(res) != 1 || res[0].Ruta != "/docs/a.pdf" {
		t.Errorf("término nuevo no apareció: %+v", res)
	}

	// Persistencia JSON ida y vuelta.
	serializado, err := idx.Guardar()
	if err != nil {
		t.Fatal(err)
	}
	cargado, err := CargarIndiceDeTexto(serializado)
	if err != nil {
		t.Fatal(err)
	}
	if res := cargado.Buscar("clausula", OpcionesBusquedaIndice{}); len(res) != 1 || res[0].Ruta != "/docs/b.pdf" {
		t.Errorf("tras cargar JSON: %+v", res)
	}

	// Quitar el primero (fuerza renumeración swap-with-last) y purgar ausentes.
	if !cargado.Quitar("/docs/a.pdf") || cargado.Quitar("/docs/a.pdf") {
		t.Fatal("Quitar a.pdf falló")
	}
	if res := cargado.Buscar("bicicleta", OpcionesBusquedaIndice{}); len(res) != 0 {
		t.Errorf("documento quitado siguió apareciendo: %+v", res)
	}
	if res := cargado.Buscar("muller", OpcionesBusquedaIndice{}); len(res) != 1 || res[0].Ruta != "/docs/c.pdf" {
		t.Errorf("renumeración tras Quitar rompió c.pdf: %+v", res)
	}
	if purgados := cargado.PurgarAusentes(map[string]bool{"/docs/b.pdf": true}); purgados != 1 {
		t.Errorf("PurgarAusentes = %d, quiero 1", purgados)
	}
	if len(cargado.Documentos) != 1 || cargado.Documentos[0].Ruta != "/docs/b.pdf" {
		t.Errorf("tras PurgarAusentes quedan %+v", cargado.Documentos)
	}
}

func TestIndiceDeTextoFrasesANDMayusculasYPalabraCompleta(t *testing.T) {
	t.Parallel()
	idx := NuevoIndiceDeTexto()
	idx.IndexarPaginas("/d1.pdf", "d1.pdf", "1", []string{
		"Contrato de arrendamiento con envío\nurgente de llaves en Madrid",
		"Cláusula de sol brillante y solicitud aprobada",
	})
	idx.IndexarPaginas("/d2.pdf", "d2.pdf", "1", []string{
		"Contrato de compraventa con urgente envío en madrid",
		"Solicitud de prórroga sin cláusula especial",
	})
	idx.IndexarPaginas("/d3.pdf", "d3.pdf", "1", []string{
		"Arrendamiento de local comercial",
		"Contrato firmado aparte",
	})

	// Multi-término AND: d1 tiene ambos en página 0, d3 en páginas distintas; d1 puntúa primero.
	andRes := idx.Buscar("contrato arrendamiento", OpcionesBusquedaIndice{})
	if len(andRes) != 2 || andRes[0].Ruta != "/d1.pdf" || andRes[1].Ruta != "/d3.pdf" {
		t.Fatalf("AND = %+v", andRes)
	}

	// Frase entre comillas (incluso cruzando salto de línea): solo d1 tiene "envío urgente", no d2 ("urgente envío").
	fraseRes := idx.Buscar(`"envio urgente"`, OpcionesBusquedaIndice{})
	if len(fraseRes) != 1 || fraseRes[0].Ruta != "/d1.pdf" {
		t.Fatalf("frase = %+v", fraseRes)
	}
	if !strings.Contains(fraseRes[0].Coincidencias[0].Extracto, "urgente") {
		t.Errorf("extracto sin coincidencia: %q", fraseRes[0].Coincidencias[0].Extracto)
	}

	// Distinguir mayúsculas: "Madrid" solo en d1, no "madrid" de d2.
	mayus := idx.Buscar("Madrid", OpcionesBusquedaIndice{DistinguirMayusculas: true})
	if len(mayus) != 1 || mayus[0].Ruta != "/d1.pdf" {
		t.Fatalf("DistinguirMayusculas = %+v", mayus)
	}

	// Palabra completa: "sol" solo en d1 (no en "Solicitud" de d2); sin ella, ambos.
	completa := idx.Buscar("sol", OpcionesBusquedaIndice{PalabraCompleta: true})
	if len(completa) != 1 || completa[0].Ruta != "/d1.pdf" {
		t.Fatalf("PalabraCompleta = %+v", completa)
	}
	parcial := idx.Buscar("sol", OpcionesBusquedaIndice{PalabraCompleta: false})
	if len(parcial) != 2 {
		t.Fatalf("búsqueda parcial = %+v", parcial)
	}

	// Límite de resultados.
	limitado := idx.Buscar("contrato", OpcionesBusquedaIndice{Limite: 2})
	if len(limitado) != 2 {
		t.Fatalf("Limite = %d", len(limitado))
	}
}

func TestIndiceDeTextoCargarErrores(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		"",
		"{no-json",
		`{"version":99,"documentos":[],"terminos":{}}`,
		`{"version":1,"documentos":[],"terminos":{"hola":[{"d":0,"p":0,"f":1}]}}`,
	} {
		if _, err := CargarIndiceDeTexto([]byte(raw)); err == nil {
			t.Errorf("CargarIndiceDeTexto(%q) debería haber fallado", raw)
		}
	}
	if _, err := TextoPorPaginaPDF(nil); err == nil {
		t.Error("TextoPorPaginaPDF(nil) debería fallar")
	}
}

func TestIndiceDeTextoRendimientoEnSesentaPDFs(t *testing.T) {
	t.Parallel()
	idx := NuevoIndiceDeTexto()
	const nDocs = 60
	for i := range nDocs {
		marca := "común"
		if i%10 == 0 {
			marca = "resolución extraordinaria"
		}
		raw := bytesDePrueba(
			fmt.Sprintf("Expediente número %d del ejercicio 2026 con %s y presupuesto aprobado", i, marca),
			fmt.Sprintf("Anexo técnico %d: certificación de calidad y verificación de firmas", i),
		)
		doc := reabrir(t, raw)
		if _, err := idx.Indexar(fmt.Sprintf("/archivo/exp-%03d.pdf", i), fmt.Sprintf("exp-%03d.pdf", i), fmt.Sprintf("v-%d", i), doc); err != nil {
			t.Fatal(err)
		}
	}

	datos, err := idx.Guardar()
	if err != nil {
		t.Fatal(err)
	}
	reconstruido, err := CargarIndiceDeTexto(datos)
	if err != nil {
		t.Fatal(err)
	}

	inicio := time.Now()
	res := reconstruido.Buscar(`"resolucion extraordinaria" certificacion`, OpcionesBusquedaIndice{})
	transcurrido := time.Since(inicio)

	if len(res) != nDocs/10 {
		t.Fatalf("encontrados = %d, quiero %d", len(res), nDocs/10)
	}
	if transcurrido > 2*time.Second {
		t.Errorf("búsqueda en %d PDFs demasiado lenta: %v", nDocs, transcurrido)
	}
}
