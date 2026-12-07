// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fototeca

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// # Lo que queda de lo borrado para siempre
//
// «Borrar para siempre» (Purgar) quitaba la foto de la galería y sus ficheros del disco,
// pero su fila se quedaba entera en `fototeca.sqlite`: el nombre, la descripción, las
// etiquetas, el texto que se busca, la posición del GPS, la cámara, la ruta de un
// original enlazado y las fechas. secure_delete no podía con eso, porque no se borraba
// nada. Lo mismo un álbum borrado, con su título.
//
// Ahora la fila se queda como LÁPIDA: solo lo que hace falta para reconocer lo borrado
// otra vez, y lo demás se sobrescribe (y, con secure_delete, se pone a ceros en la base;
// en el diario, al vaciarlo: vaciado.go). De una foto:
//
//   - su id: «Importar» dos veces el mismo trabajo no la resucita (yaImportada da
//     ErrConflict) y lo que se pida de ella sigue diciendo que no está (ErrNotFound);
//   - la huella de su original: lo que «Importar», las carpetas vigiladas y el «Traer»
//     del Hub ya no vuelven a traer (HuellasConocidas, `local/traer`), y HuellaOriginal,
//     que el juego de pruebas de las dos ediciones pide también de una purgada
//     (`photos/contrato`);
//   - cuándo se purgó, y que está en la papelera (`borrada`): todas las consultas de la
//     galería la dejan fuera por eso, y la migración la cuenta por `purgada`.
//
// Las demás columnas NOT NULL se quedan vacías o a cero, y las fechas que no pueden
// faltar, en la de la purga. De un álbum borrado (no se puede deshacer) quedan su id, su
// origen —lo que vino de Sytue y la persona borró no vuelve al traerlo otra vez
// (AlbumesPorOrigen)— y cuándo se borró; su título y su portada se vacían y sus miembros
// se van.
//
// La conectada (`nucleo/photos`, en el almacén de registros) no guarda así: su motor
// tiene historial y lo de antes sigue en él hasta compactar. Lo que las dos dejan VER de
// una purgada es lo mismo —su huella y nada más— y lo comprueba el contrato.

// lapidaDeFoto es el SET que deja en lápida una fila de fotos que ya tiene `purgada`.
const lapidaDeFoto = `nombre = '', tipo = '', bytes = 0, ancho = 0, alto = 0, orientacion = 0,
	tomada = NULL, subida = purgada, fecha = purgada, anyo = CAST(substr(purgada, 1, 4) AS INTEGER), mes_dia = 0,
	camara = '', objetivo = '', favorita = 0, descripcion = '', etiquetas = '[]', texto = '',
	lat = NULL, lon = NULL, duracion_ms = 0, retenido = 0, ruta = '', modificado = NULL,
	borrada = purgada, creada = purgada, editada = purgada`

// lapidaDeAlbum es el SET que deja en lápida una fila de albumes que ya tiene `borrado`.
// `editado` no se toca: es la revisión con que se compara al migrar (migrar.go).
const lapidaDeAlbum = `titulo = '', portada = NULL, creado = borrado`

// enterrarFoto deja en lápida, en tx, la foto id, ya marcada como purgada.
func enterrarFoto(ctx context.Context, tx *sql.Tx, id string) error {
	_, err := tx.ExecContext(ctx, `UPDATE fotos SET `+lapidaDeFoto+` WHERE id = ? AND purgada IS NOT NULL`, id)
	return err
}

// enterrarAlbum deja en lápida, en tx, el álbum id, ya marcado como borrado, sin sus
// miembros.
func enterrarAlbum(ctx context.Context, tx *sql.Tx, id string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE albumes SET `+lapidaDeAlbum+` WHERE id = ? AND borrado IS NOT NULL`, id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM album_fotos WHERE album = ?`, id)
	return err
}

// claveLapidas es la versión de las lápidas que ya tienen las filas de la base.
const (
	claveLapidas   = "lapidas"
	versionLapidas = "1"
)

// lapidasAlDia deja en lápida, una sola vez, lo que se borró para siempre antes de que
// hubiera lápidas (hasta entonces la fila se quedaba entera) y después rehace la base
// (VACUUM). Lo segundo es porque la fototeca nació SIN secure_delete: lo que se
// sustituyó o se borró entonces —la fila de antes de cada purga, cada descripción
// cambiada— sigue en el espacio libre de sus páginas, y sobrescribir ahora la fila no
// lo toca; rehacer la base sí. Con 50.000 fotos y 300.000 derivadas (160 MiB) tarda 1 s,
// una vez, y el diario que deja (la base entera) se vacía al poco. Si no se puede (otra
// app escribe, no hay sitio), Photos se abre igual y se intenta la próxima vez.
func (f *Fototeca) lapidasAlDia(ctx context.Context) error {
	if v, err := meta(ctx, f.db, claveLapidas); err != nil || v == versionLapidas {
		return err
	}
	err := f.tx(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`UPDATE fotos SET ` + lapidaDeFoto + ` WHERE purgada IS NOT NULL`,
			`UPDATE albumes SET ` + lapidaDeAlbum + ` WHERE borrado IS NOT NULL`,
			`DELETE FROM album_fotos WHERE album IN (SELECT id FROM albumes WHERE borrado IS NOT NULL)`,
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	inicio := time.Now()
	if _, err := f.db.ExecContext(ctx, `VACUUM`); err != nil {
		slog.Warn("fototeca: no se pudo rehacer la base para quitar lo borrado antes; otra vez será", "error", err)
		return nil
	}
	slog.Info("fototeca: base rehecha sin lo borrado antes", "tarda", time.Since(inicio).Round(time.Millisecond))
	return f.tx(ctx, func(tx *sql.Tx) error { return ponerMeta(ctx, tx, claveLapidas, versionLapidas) })
}
