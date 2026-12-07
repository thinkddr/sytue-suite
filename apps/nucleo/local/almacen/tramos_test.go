// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almacen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El diario se descodifica por tramos repartidos entre los núcleos y se aplica en su
// orden: el resultado es el de leerlo línea a línea aunque una referencia se reescriba en
// otro tramo (manda la última), una línea dañada esté en un tramo posterior (las de antes
// quedan aplicadas y leido, justo antes de ella) o la última esté cortada (no se aplica).
//
// VISTO EN ROJO: aplicando cada tramo al revés («orden [{… $r2} {… $r1} {… $r0} …]»),
// sin aplicar el último tramo a medias («8 referencias en vez de 10»), y contando como
// leída la línea dañada («leido 1525 en vez de 1500»).
func TestElDiarioPorTramosEsElDeLineaALinea(t *testing.T) {
	antes := lineasPorTramo
	lineasPorTramo = 3
	t.Cleanup(func() { lineasPorTramo = antes })
	scope := storage.Scope{Tenant: "local", Subject: "persona", Product: "notes"}
	linea := func(ref, version string) []byte {
		raw, err := json.Marshal(linea{Tipo: "registro", Ref: storage.Reference{RoomID: "!local:notes", EventID: "$" + ref}, Registro: &storage.Record{Version: 1, Scope: scope, ObjectID: ref, RevisionID: version, Role: "index", Payload: []byte(`{}`)}})
		if err != nil {
			t.Fatal(err)
		}
		return append(raw, '\n')
	}
	nuevo := func() *Puerto {
		return &Puerto{scope: scope, records: map[storage.Reference]storage.Record{}, txns: map[string]storage.Reference{}, ficheros: map[storage.Reference]fichero{}, trabajos: map[string]storage.Reference{}}
	}
	// 11 líneas: r0…r9 y, en la octava (otro tramo), r1 otra vez.
	var lineas [][]byte
	for i := range 10 {
		lineas = append(lineas, linea(fmt.Sprint("r", i), fmt.Sprint("v", i)))
		if i == 7 {
			lineas = append(lineas, linea("r1", "v8"))
		}
	}
	diario := bytes.Join(lineas, nil)

	p := nuevo()
	if err := p.leerDesde(bytes.NewReader(diario), "prueba"); err != nil {
		t.Fatal(err)
	}
	if len(p.orden) != 10 {
		t.Fatalf("%d referencias en vez de 10", len(p.orden))
	}
	if v := p.records[storage.Reference{RoomID: "!local:notes", EventID: "$r1"}].RevisionID; v != "v8" {
		t.Fatalf("r1: versión %s en vez de v8", v)
	}
	if !slices.IsSortedFunc(p.orden, func(a, b storage.Reference) int { return strings.Compare(a.EventID, b.EventID) }) || p.reescritos != 1 || p.leido != int64(len(diario)) {
		t.Fatalf("orden %v, %d reescritos, leido %d de %d", p.orden, p.reescritos, p.leido, len(diario))
	}

	// Una línea dañada en el tercer tramo: las seis de antes quedan aplicadas.
	dañado := slices.Clone(lineas)
	dañado[6] = []byte("{\"t\":\"registro\",\"ref\":5}\n")
	p = nuevo()
	err := p.leerDesde(bytes.NewReader(bytes.Join(dañado, nil)), "prueba")
	if err == nil || !strings.Contains(err.Error(), "dañado") {
		t.Fatalf("con una línea dañada: %v", err)
	}
	if want := int64(len(bytes.Join(dañado[:6], nil))); p.leido != want || len(p.orden) != 6 {
		t.Fatalf("leido %d en vez de %d, %d referencias en vez de 6", p.leido, want, len(p.orden))
	}

	// La última, cortada: no se aplica ni cuenta como leída.
	p = nuevo()
	cortado := append(slices.Clone(diario), linea("r10", "v10")[:20]...)
	if err := p.leerDesde(bytes.NewReader(cortado), "prueba"); err != nil || p.leido != int64(len(diario)) || len(p.orden) != 10 {
		t.Fatalf("con la última cortada: %v, leido %d de %d, %d referencias", err, p.leido, len(diario), len(p.orden))
	}
}

// lectorVigilado da el diario de 64 en 64 bytes y despacio, como un disco lento, y
// apunta si alguien lo lee después de que leerDesde haya vuelto (devuelto). Con falloTras,
// leer falla al llegar a ese byte.
type lectorVigilado struct {
	r         *bytes.Reader
	devuelto  atomic.Bool
	tarde     atomic.Bool
	falloTras int
	leidos    int
}

var errLecturaDePrueba = errors.New("el disco falló a mitad")

func (l *lectorVigilado) Read(b []byte) (int, error) {
	if l.devuelto.Load() {
		l.tarde.Store(true)
	}
	time.Sleep(100 * time.Microsecond)
	if len(b) > 64 {
		b = b[:64]
	}
	if l.falloTras > 0 && l.leidos+len(b) > l.falloTras {
		b = b[:l.falloTras-l.leidos]
		if len(b) == 0 {
			return 0, errLecturaDePrueba
		}
	}
	n, err := l.r.Read(b)
	l.leidos += n
	return n, err
}

// El tramo siguiente se lee del disco mientras se aplica el de ahora (leerDesde, en otra
// goroutine): aun así, cuando leerDesde vuelve nadie sigue leyendo f —quien la llama la
// cierra en cuanto vuelve—, también si vuelve antes de tiempo por una línea dañada; y un
// error al leer se devuelve, con lo de antes de él aplicado.
//
// VISTO EN ROJO (2026-12-06): sin esperar a la goroutine que lee al volver («se leyó f
// después de que leerDesde volviera»), y sin devolver el error de leer del tramo en que
// se paró («error <nil> en vez de el disco falló a mitad»).
func TestLeerDesdeNoSigueLeyendoAlVolver(t *testing.T) {
	antes := lineasPorTramo
	lineasPorTramo = 3
	t.Cleanup(func() { lineasPorTramo = antes })
	scope := storage.Scope{Tenant: "local", Subject: "persona", Product: "notes"}
	lineas := make([][]byte, 0, 40)
	for i := range 40 {
		raw, err := json.Marshal(linea{Tipo: "registro", Ref: storage.Reference{RoomID: "!local:notes", EventID: fmt.Sprint("$r", i)}, Registro: &storage.Record{Version: 1, Scope: scope, ObjectID: fmt.Sprint("r", i), RevisionID: "v1", Role: "index", Payload: []byte(`{}`)}})
		if err != nil {
			t.Fatal(err)
		}
		lineas = append(lineas, append(raw, '\n'))
	}
	nuevo := func() *Puerto {
		return &Puerto{scope: scope, records: map[storage.Reference]storage.Record{}, txns: map[string]storage.Reference{}, ficheros: map[storage.Reference]fichero{}, trabajos: map[string]storage.Reference{}}
	}

	// Una línea dañada en el primer tramo: vuelve con el error, y nadie lee después.
	dañado := slices.Clone(lineas)
	dañado[1] = []byte("{\"t\":\"registro\",\"ref\":5}\n")
	l := &lectorVigilado{r: bytes.NewReader(bytes.Join(dañado, nil))}
	err := nuevo().leerDesde(l, "prueba")
	l.devuelto.Store(true)
	if err == nil || !strings.Contains(err.Error(), "dañado") {
		t.Fatalf("con una línea dañada: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if l.tarde.Load() {
		t.Fatal("se leyó f después de que leerDesde volviera")
	}

	// El disco falla a mitad de la quinta línea: las cuatro de antes quedan aplicadas.
	cuatro := len(bytes.Join(lineas[:4], nil))
	l = &lectorVigilado{r: bytes.NewReader(bytes.Join(lineas, nil)), falloTras: cuatro + 10}
	p := nuevo()
	err = p.leerDesde(l, "prueba")
	if !errors.Is(err, errLecturaDePrueba) {
		t.Fatalf("error %v en vez de %v", err, errLecturaDePrueba)
	}
	if p.leido != int64(cuatro) || len(p.orden) != 4 {
		t.Fatalf("leido %d en vez de %d, %d referencias en vez de 4", p.leido, cuatro, len(p.orden))
	}
}

// Una línea cortada a la que se pegó la siguiente se lee como la siguiente sola: nada de
// lo que llegó a descodificarse del trozo cortado pasa a ella. Si pasara su txn, una
// transacción que nunca se completó quedaría apuntando al registro de la siguiente.
//
// VISTO EN ROJO (2026-12-06): sin poner l a cero antes del segundo intento de
// leerLinea (jsonleer.Leer puede dejarla a medio rellenar al fallar), la línea pegada
// sale con «Txn:T-cortada Trabajo:W-cortado».
func TestLeerLineaNoArrastraNadaDelTrozoCortado(t *testing.T) {
	scope := storage.Scope{Tenant: "local", Subject: "persona", Product: "notes"}
	entera, err := json.Marshal(linea{Tipo: "registro", Ref: storage.Reference{RoomID: "!local:notes", EventID: "$r1"}, Registro: &storage.Record{Version: 1, Scope: scope, ObjectID: "r1", RevisionID: "v1", Role: "index", Payload: []byte(`{}`)}})
	if err != nil {
		t.Fatal(err)
	}
	sola, ok := leerLinea(entera)
	if !ok {
		t.Fatal("no se entiende la línea entera")
	}
	cortada := []byte(`{"t":"registro","txn":"T-cortada","trabajo":"W-cortado","ref":{"room_id":"!x`)
	pegada, ok := leerLinea(append(cortada, entera...))
	if !ok || !reflect.DeepEqual(pegada, sola) {
		t.Fatalf("la línea pegada sale %+v (%v) en vez de %+v", pegada, ok, sola)
	}
}
