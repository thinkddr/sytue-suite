// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// RELLENO DE LO MUERTO DE QUIEN NO VUELVE (2026-12-13). Operación de una vez.
//
// Lo muerto de una baja propia o de una supresión se borra al borrar sus datos
// personales, al soltar sus fuentes y al anonimizarla (lo_muerto_de_bajas.go).
// Las cuentas que pasaron por esos momentos ANTES de que existiera ese borrado, o
// a las que les falló, conservan sus capturas muertas, y ningún barrido vuelve a
// por ellas: BarrerCuentasBorradas solo mira las que aún no están anonimizadas.
// Esto recorre TODAS las que no vuelven con el mismo recorrido y la misma acción
// (recorrerLoMuertoDeLaCuenta y purgarLoMuertoDeBaja): la cuenta bloqueada, la
// decisión de merge.DecidirPurgaDeLoMuerto, la retención legal de cada base. Lo
// lanza quien opera (`id purge-departed-dead`), por páginas, y se puede repetir
// sin daño: lo ya borrado no está, y lo retenido se vuelve a contar como retenido.

// loteRelleno es cuántas cuentas lee el relleno por página. Cada una cuesta, como
// mucho, una consulta por fuente: el tope es por memoria y por no tener abierta
// una consulta larga, no por la base.
const loteRelleno = 200

// ResumenLoMuerto es lo que deja el relleno, por producto.
type ResumenLoMuerto struct {
	// Seco: solo se ha contado. Fuentes dice cuántas se borrarían; Filas va a cero
	// porque qué filas están muertas solo lo decide la purga.
	Seco bool
	// Personas: cuentas que no vuelven recorridas.
	Personas int
	// Fuentes: persona y organización donde se pasó (o se pasaría) la purga de lo
	// muerto; puede que no hubiera nada muerto. Filas: lo que borró.
	Fuentes map[string]int
	Filas   map[string]int
	// Retenidas: fuentes que conserva una retención legal activa (legal_holds).
	Retenidas map[string]int
	// SinFuncion: productos cuya base aún no sabe borrar lo muerto.
	SinFuncion []string
	// Fallos: lo que no se pudo mirar o borrar. Repetir el relleno lo reintenta.
	Fallos []error
}

// RellenarLoMuerto borra (o, con `seco`, solo cuenta) lo muerto de todas las
// cuentas que no vuelven. Solo necesita el store y el DSN de Sytue ID, del que
// deriva el de cada base de servicio, como la purga de organizaciones. El error es
// el de leer las cuentas; los de cada fuente van en el resumen.
func RellenarLoMuerto(ctx context.Context, st *store.Store, idDSN string, log *slog.Logger, seco bool) (ResumenLoMuerto, error) {
	s := &Server{store: st, log: log, cfg: Config{DatabaseDSN: idDSN}}
	return s.rellenarLoMuerto(ctx, st.CuentasQueNoVuelven, seco)
}

// listarCuentasQueNoVuelven es store.CuentasQueNoVuelven, para las pruebas.
type listarCuentasQueNoVuelven func(ctx context.Context, despues string, lote int) ([]store.CuentaQueNoVuelve, error)

func (s *Server) rellenarLoMuerto(ctx context.Context, listar listarCuentasQueNoVuelven, seco bool) (ResumenLoMuerto, error) {
	accion := s.purgarLoMuertoDeBaja
	if seco {
		accion = s.contarLoMuertoDeBaja
	}
	bases := s.basesUnaVez()
	defer bases.cerrar()
	r := nuevoRecuentoLoMuerto()
	personas, err := recorrerCuentasQueNoVuelven(ctx, listar, loteRelleno, func(id string) {
		s.recorrerLoMuertoDeLaCuenta(ctx, bases, id, accion, r)
	})
	return ResumenLoMuerto{
		Seco: seco, Personas: personas,
		Fuentes: r.fuentes, Filas: r.filas, Retenidas: r.retenidas,
		SinFuncion: slices.Sorted(maps.Keys(r.sinFuncion)), Fallos: r.fallos,
	}, err
}

// recorrerCuentasQueNoVuelven pasa por todas las cuentas que lista `listar`, de
// `lote` en `lote` y con el id de la última como cursor, y llama a `cada` con las
// que DecidirPurgaDeLoMuerto acepta. La consulta ya filtra; esto es la misma regla
// que vuelve a aplicar cada borrado con la cuenta bloqueada, para que una consulta
// que se ensanche por error no se convierta en un borrado más ancho.
func recorrerCuentasQueNoVuelven(ctx context.Context, listar listarCuentasQueNoVuelven, lote int, cada func(id string)) (int, error) {
	return recorrerCuentas(ctx, listar, lote, cuentaQueNoVuelve, cada)
}

// recorrerCuentas es recorrerCuentasQueNoVuelven con la regla que se le dé: la de
// lo muerto, o la de la entrada privada (solo las supresiones) en su relleno.
func recorrerCuentas(ctx context.Context, listar listarCuentasQueNoVuelven, lote int, acepta func(store.CuentaQueNoVuelve) bool, cada func(id string)) (int, error) {
	personas := 0
	err := recorrerPaginas(ctx, listar, lote, func(c store.CuentaQueNoVuelve) string { return c.ID }, func(c store.CuentaQueNoVuelve) {
		if acepta(c) {
			personas++
			cada(c.ID)
		}
	})
	return personas, err
}

// recorrerPaginas pide a `listar` de `lote` en `lote`, con la clave de la última de
// cada página (`clave`) como cursor, y llama a `cada` con todas, hasta una página
// incompleta. Es el recorrido de los rellenos de una vez: las cuentas que no
// vuelven, las purgas de organización cerradas.
func recorrerPaginas[T any](ctx context.Context, listar func(context.Context, string, int) ([]T, error), lote int, clave func(T) string, cada func(T)) error {
	if lote < 1 {
		return errors.New("relleno: lote vacío")
	}
	despues := ""
	for {
		pagina, err := listar(ctx, despues, lote)
		if err != nil {
			return err
		}
		for _, x := range pagina {
			cada(x)
		}
		if len(pagina) < lote {
			return nil
		}
		despues = clave(pagina[len(pagina)-1])
		if err := ctx.Err(); err != nil {
			return err
		}
	}
}

// cuentaQueNoVuelve es la decisión de la purga de lo muerto con lo que dice la
// lista: una cuenta borrada por su titular o suprimida.
func cuentaQueNoVuelve(c store.CuentaQueNoVuelve) bool {
	_, ok := merge.DecidirPurgaDeLoMuerto(merge.QuienSeFue{
		CuentaExiste: true, Estado: domain.StatusDeleted,
		BajaPropia: c.BajaPropia, Supresion: c.Supresion, Purgada: c.Purgada,
	})
	return ok
}
