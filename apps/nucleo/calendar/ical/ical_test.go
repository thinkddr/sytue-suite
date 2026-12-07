// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ical

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
)

// DecodeCalendarObject lee con un bufio.Reader del montón (lectores), no con uno nuevo
// cada vez: cada objeto tiene que salir entero y suyo aunque el lector venga de otro —
// uno con líneas más largas que su búfer, uno que no se pudo leer y dejó bytes sin
// leer— y aunque se lean muchos a la vez, como al abrir Calendar (paralelo.Repartir).
//
// VISTO EN ROJO (2026-12-06), con un solo lector compartido en vez del montón y -race:
// «WARNING: DATA RACE … bufio.(*Reader).Reset()» y «FAIL
// git.sytue.eu/sytue/one/apps/nucleo/calendar/ical».
func TestDecodificarConLectoresReusadosDaCadaObjetoEntero(t *testing.T) {
	inicio := time.Date(2027, 3, 29, 7, 0, 0, 0, time.UTC)
	type objeto struct{ uid, titulo, descripcion, datos string }
	objetos := make([]objeto, 0, 6)
	for i := range 6 {
		o := objeto{uid: fmt.Sprintf("lector-%d", i), titulo: fmt.Sprintf("Reunión %d", i)}
		if i%2 == 1 {
			// Más larga que el búfer del lector (4 KB): go-ical la lee a trozos.
			o.descripcion = strings.TrimSpace(strings.Repeat(fmt.Sprintf("línea %d con acentos, ", i), 400))
		}
		raw, err := EncodeEvent(event.Event{UID: o.uid, Summary: o.titulo, Description: o.descripcion, DTStart: inicio, DTEnd: inicio.Add(time.Hour)}, "")
		if err != nil {
			t.Fatal(err)
		}
		o.datos = raw
		objetos = append(objetos, o)
	}
	// Corta a mitad de una línea: Decode falla y deja bytes en el búfer.
	roto := objetos[1].datos[:len(objetos[1].datos)/2]
	comprobar := func(o objeto) error {
		po, err := DecodeCalendarObject(o.datos, "")
		if err != nil {
			return fmt.Errorf("%s: %w", o.uid, err)
		}
		if po.UID != o.uid || po.Master.Summary != o.titulo || po.Master.Description != o.descripcion {
			return fmt.Errorf("%s: salió %q, %q y una descripción de %d bytes", o.uid, po.UID, po.Master.Summary, len(po.Master.Description))
		}
		return nil
	}
	for _, o := range objetos {
		if _, err := DecodeCalendarObject(roto, ""); err == nil {
			t.Fatal("un objeto cortado se lee sin error")
		}
		if err := comprobar(o); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	fallos := make(chan error, 8)
	for g := range 8 {
		wg.Go(func() {
			for i := range 40 {
				if err := comprobar(objetos[(g+i)%len(objetos)]); err != nil {
					fallos <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(fallos)
	for err := range fallos {
		t.Error(err)
	}
}
