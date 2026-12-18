// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almacen

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"time"
)

// # El diario de una base que sustituye al almacén
//
// Las bases que sustituyen al almacén (`local/libreta`, `local/almanaque`) escriben en
// modo WAL con `secure_delete`: lo que se borra o se reescribe se sobrescribe con ceros en
// la base, pero la página de antes sigue en el diario (`<base>-wal`) hasta que se vuelca
// y se vacía. El almacén lo resolvía compactando en el acto al borrar; aquí se vacía el
// diario poco después de escribir (Vaciado.Pronto: muchas escrituras seguidas se juntan
// en un vaciado), sin esperar a cerrar la app; al cerrar, SQLite lo vacía solo. Si otra
// app está leyendo justo entonces, el diario no se puede vaciar del todo y se vuelve a
// intentar, unas pocas veces.
//
// Era el vaciado de la libreta (Contacts); Calendar lo necesita igual y es este.

// EsperaVaciar es cuánto se espera tras escribir para vaciar el diario; las pruebas la
// acortan.
var EsperaVaciar = 500 * time.Millisecond

// intentosDeVaciar es cuántas veces se vuelve a intentar un vaciado que encontró a otra
// app leyendo, antes de dejarlo para la próxima escritura o el cierre.
const intentosDeVaciar = 20

// Vaciado es el vaciado pendiente del diario de una base. El valor cero sirve.
type Vaciado struct {
	mu      sync.Mutex
	reloj   *time.Timer
	parado  bool
	intento int
	turno   uint64
	enCurso sync.WaitGroup
}

var (
	vaciadosMu      sync.Mutex
	vaciadosActivos int
	vaciadosLibre   = sync.NewCond(&vaciadosMu)
)

func sumarVaciado(delta int) {
	vaciadosMu.Lock()
	vaciadosActivos += delta
	if vaciadosActivos == 0 {
		vaciadosLibre.Broadcast()
	}
	vaciadosMu.Unlock()
}

// EsperarVaciados espera a que terminen todos los vaciados de diario pendientes o en
// curso, o a que se cancele ctx. Pensado para pruebas que miran el disco tras escribir.
func EsperarVaciados(ctx context.Context) error {
	stop := context.AfterFunc(ctx, func() {
		vaciadosMu.Lock()
		vaciadosLibre.Broadcast()
		vaciadosMu.Unlock()
	})
	defer stop()
	vaciadosMu.Lock()
	defer vaciadosMu.Unlock()
	for vaciadosActivos > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		vaciadosLibre.Wait()
	}
	return nil
}

// Pronto vacía el diario con vaciar dentro de EsperaVaciar, una sola vez para varias
// peticiones seguidas. vaciar dice si lo consiguió del todo (VaciarDiario).
func (v *Vaciado) Pronto(ctx context.Context, vaciar func(context.Context) bool) {
	ctx = context.WithoutCancel(ctx) // va después de la escritura que lo pidió
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.parado {
		return
	}
	// Se suma antes de detener el anterior para que el contador no pase por cero
	// mientras se sustituye un temporizador por otro.
	sumarVaciado(1)
	if v.reloj != nil && v.reloj.Stop() {
		sumarVaciado(-1)
	}
	v.turno++
	turno := v.turno
	v.intento = 0
	v.reloj = time.AfterFunc(EsperaVaciar, func() { v.intentar(ctx, turno, vaciar) })
}

func (v *Vaciado) intentar(ctx context.Context, turno uint64, vaciar func(context.Context) bool) {
	defer sumarVaciado(-1)
	v.mu.Lock()
	if v.parado || turno != v.turno {
		v.mu.Unlock()
		return
	}
	v.enCurso.Add(1)
	v.mu.Unlock()
	ok := vaciar(ctx)
	v.enCurso.Done()
	if ok {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.parado || turno != v.turno || v.intento >= intentosDeVaciar {
		if turno == v.turno {
			v.intento = 0
		}
		return
	}
	v.intento++
	sumarVaciado(1)
	v.reloj = time.AfterFunc(EsperaVaciar, func() { v.intentar(ctx, turno, vaciar) })
}

// Parar deja de vaciar y espera a que acabe cualquier vaciado en curso antes de devolver
// el control: así `db.Close()` nunca compite con un `wal_checkpoint` todavía abierto.
func (v *Vaciado) Parar() {
	v.mu.Lock()
	v.parado = true
	v.turno++
	if v.reloj != nil && v.reloj.Stop() {
		sumarVaciado(-1)
	}
	v.reloj = nil
	v.mu.Unlock()
	v.enCurso.Wait()
}

// VaciarDiario vuelca el diario de db a la base y lo deja vacío. Dice si lo consiguió
// del todo: no, si otra conexión estaba leyendo.
func VaciarDiario(ctx context.Context, db *sql.DB, quien string) bool {
	if db == nil {
		return true
	}
	var ocupado, paginas, volcadas int
	if err := db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&ocupado, &paginas, &volcadas); err != nil {
		slog.Debug(quien+": no se pudo vaciar el diario", "error", err)
		return false
	}
	return ocupado == 0
}
