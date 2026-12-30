// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// El título de un evento puede venir de un .ics ajeno: ni sus comillas ni un `$(…)`
// llegan a PowerShell como órdenes, y la etiqueta solo lleva lo que admite.
func TestElToastProgramadoVaEscapado(t *testing.T) {
	titulo := `Reunión ’$(Remove-Item C:\ -Recurse)' "x" <b>`
	g := guionToastProgramado("eu.sytue.office.calendar", "sytueoffice-calendar:/abrir?evento=1&x=2", titulo, "l’après", "ab12'; rm", time.Date(2026, 11, 23, 9, 30, 0, 0, time.UTC))
	for linea := range strings.SplitSeq(g, "\n") {
		// Cada cadena literal de PowerShell va entre comillas rectas, y dentro no queda
		// ninguna comilla simple que la cierre antes de tiempo.
		if i := strings.Index(linea, "('"); i >= 0 {
			dentro := linea[i+2 : strings.LastIndex(linea, "')")]
			if strings.ContainsAny(strings.ReplaceAll(dentro, "''", ""), "'‘’‚‛") {
				t.Errorf("comilla sin escapar en %q", linea)
			}
		}
	}
	if !strings.Contains(g, "$s.Tag = 'ab12rm'") {
		t.Errorf("etiqueta: %s", g)
	}
	if !strings.Contains(g, "2026-11-23T09:30:00Z") || !strings.Contains(g, "&amp;x=2") {
		t.Errorf("hora o enlace: %s", g)
	}
	// «Posponer» lo hace Windows, también con la app cerrada; sin `content` no se enseña nada.
	if strings.Count(g, posponerXML+"</toast>") != 1 {
		t.Errorf("sin posponer: %s", g)
	}
	if !strings.Contains(guionCancelarToast("eu.sytue.office.calendar", "ab12"), "@('ab12') -contains $s.Tag") {
		t.Error("cancelar no busca la etiqueta")
	}
	// Varias a la vez, en un solo PowerShell; y quitar uno ya enseñado va por etiqueta y grupo,
	// los mismos con los que se puso.
	if !strings.Contains(guionCancelarToast("x", "ab12", "cd'34"), "@('ab12', 'cd34') -contains") {
		t.Error("cancelar varias no las busca todas")
	}
	puesto := guionToast("eu.sytue.mail", "ab12", "sytue-mail:/x", "a", "b")
	quitado := guionRetirarToast("eu.sytue.mail", []string{"ab12"})
	if !strings.Contains(puesto, "$t.Tag = 'ab12'\n$t.Group = 'sytue'") || !strings.Contains(quitado, "$h.Remove('ab12', 'sytue', 'eu.sytue.mail')") {
		t.Errorf("retirar no casa con poner:\n%s\n%s", puesto, quitado)
	}
}

// Los de un mes caben en unos pocos PowerShell y no cambian de orden: quitar uno y ponerlo con
// otro título tiene que acabar con el nuevo puesto.
func TestLosGuionesDeAvisosVanJuntosYEnOrden(t *testing.T) {
	guiones := make([]string, 0, 96)
	for i := range 48 {
		etiqueta := "a" + strconv.Itoa(i)
		guiones = append(guiones, guionCancelarToast("eu.sytue.calendar", etiqueta),
			guionToastProgramado("eu.sytue.calendar", "sytue-calendar:/abrir?id=1", "Reunión 🗓", "09:30", etiqueta, time.Now()))
	}
	var todo strings.Builder
	veces := 0
	for quedan := guiones; len(quedan) > 0; veces++ {
		var g string
		g, quedan = juntarGuiones(quedan)
		if n := len(codificado(g)); n > 32000 {
			t.Errorf("la tanda %d no cabe en una línea de órdenes: %d", veces, n)
		}
		todo.WriteString(g)
	}
	if veces > 10 {
		t.Errorf("%d PowerShell para 48 recordatorios", veces)
	}
	if quiero := "& {\n" + strings.Join(guiones, "}\n& {\n") + "}\n"; todo.String() != quiero {
		t.Error("falta alguno o han cambiado de orden")
	}
	if g, quedan := juntarGuiones([]string{strings.Repeat("x", 2*maximoGuion), "y"}); len(quedan) != 1 || !strings.Contains(g, "xx") {
		t.Errorf("uno que no cabe va solo; quedan %d", len(quedan))
	}
}
