// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

// Importación de la bóveda directa (ADR 0086, «Drive nativo sobre la bóveda»).
// Es la misma que hace la web (`migrateDriveSource`, private-drive-migration.ts)
// y el mismo código que la de Matrix: congelar la fuente del servidor con una
// época propia, copiar cada fila con su intención en el diario y, al final,
// publicar el recibo `drive_migration_<sha>`. Lo que cambia es quién puede
// reanudar una época ya congelada:
//
//   - la fuente en `legacy`: este dispositivo la congela y la importa;
//   - la fuente congelada sin recibo en la bóveda: si la congeló este
//     dispositivo (su intención `begin_` con esa época sigue en el diario), si
//     la persona eligió adoptarla (AdoptRetainedSource) o si la bóveda ya guarda,
//     sin marca de copia, una importación a medias de ESA época (la empezó la web,
//     otro dispositivo, o este y perdió su diario): se termina, como haría la web.
//     Si no, ErrNotReady: la bóveda vacía con una época ajena puede ser la de
//     Matrix, cuyos datos están allí.
//
// Así una copia a medias de otra cosa (la de Matrix a la bóveda) nunca se mezcla
// con la fuente del servidor, y la importación es idempotente y reanudable: cada
// fila lleva su intención con transacciones fijas y una fila ya publicada se
// confirma leyéndola, no se vuelve a escribir.

import (
	"context"
	"encoding/json"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const adoptPrefix = "adopt_"

type adoptWork struct {
	Scope storage.Scope `json:"scope"`
	Epoch string        `json:"epoch"`
}

func (r *Repository) initializeDirect(ctx context.Context, binding storage.Binding, state storage.LegacyMigrationState) error {
	var err error
	if state.Mode == "legacy" {
		// beginMigration deja la intención en el diario ANTES de congelar: si se
		// corta aquí, la siguiente apertura reanuda la misma época.
		state, err = r.beginMigration(ctx, binding)
		if err != nil {
			return err
		}
	}
	// Lo que dejaron dos importaciones a la vez se junta antes de mirar el recibo.
	if err := r.mergeImportCopies(ctx, binding, state.Epoch); err != nil {
		return err
	}
	found, err := r.completed(ctx, state)
	if err != nil {
		return err
	}
	if found {
		return r.finishInitialization(ctx, state)
	}
	owned, err := r.holdsEpoch(ctx, binding, state, true)
	if err != nil {
		return err
	}
	if !owned {
		return refuse("foreign_epoch", ErrNotReady)
	}
	if state.Mode != "frozen" {
		return refuse("source_mode", ErrSource)
	}
	receipt, err := r.importSnapshot(ctx, binding, state)
	if err != nil {
		return err
	}
	if err := r.mergeImportCopies(ctx, binding, state.Epoch); err != nil {
		return err
	}
	if err := r.publishCompletion(ctx, binding, receipt); err != nil {
		return err
	}
	return r.finishInitialization(ctx, state)
}

// RetainedElsewhere dice, sin escribir nada, si Initialize con DirectImport se
// pararía en «foreign_epoch» (ErrNotReady): la fuente del servidor ya no está en
// `legacy`, la bóveda no guarda el recibo de su época y esa época no es de este
// dispositivo (no la empezó él ni la adoptó la persona, ni la bóveda guarda, sin
// marca de copia, una importación a medias de ella). Es la fuente retenida: la
// congeló otro —la copia a Matrix de un dispositivo nativo— y la bóveda no tiene de
// dónde importarla. La decisión es la de Initialize (holdsEpoch), no una copia.
//
// Un recibo que no valga (o dos que no cuadren) no es «retenida»: lo dice
// Initialize, que antes junta las copias repetidas.
func (r *Repository) RetainedElsewhere(parent context.Context) (bool, error) {
	if !r.cfg.DirectImport {
		return false, ErrSource
	}
	ctx, done, err := r.start(parent)
	if err != nil {
		return false, err
	}
	defer done()
	binding, state, ctx, err := r.prepareMigrationState(ctx)
	if err != nil {
		return false, err
	}
	if state.Mode == "legacy" || len(r.versions(receiptObject(state.Epoch))) > 0 {
		return false, nil
	}
	owned, err := r.holdsEpoch(ctx, binding, state, false)
	return !owned, err
}

// holdsEpoch dice si esta bóveda puede seguir con la época de `state`, que no tiene
// recibo: la empezó este dispositivo, la persona eligió volver a ella, o —con la
// fuente congelada— la bóveda guarda una importación a medias suya
// (adoptPartialImport). Con `adopt`, esa última queda adoptada en el diario; sin él,
// solo se mira.
func (r *Repository) holdsEpoch(ctx context.Context, binding storage.Binding, state storage.LegacyMigrationState, adopt bool) (bool, error) {
	owned, err := r.ownsRetainedSource(binding, state.Epoch)
	if err != nil || owned || state.Mode != "frozen" {
		return owned, err
	}
	return r.adoptPartialImport(ctx, state.Epoch, adopt)
}

// adoptPartialImport adopta `epoch` cuando la bóveda ya tiene una importación a
// medias de exactamente esa época (lo que deja la web, otro dispositivo, o este
// sin su diario, cuando se cortan) y no lleva marca de copia. Es lo que la web
// hace siempre: terminar la importación de la fuente congelada que encuentra. Sin
// `adopt` no escribe la adopción: solo dice si la haría.
//
// Por qué no abre la puerta a nada que antes estuviera cerrado: cada fila que ya
// está en la bóveda se sigue confirmando contra la fila congelada (y su fichero
// contra el original) antes de publicar el recibo, así que una bóveda que no sea
// esa importación no llega a abrir; lo que hay son revisiones autenticadas por la
// persona, que el servidor no puede fabricar; y la copia de Matrix a la bóveda,
// lo único que podría dejar filas de esa época con datos más nuevos, lleva su
// marca en el servidor mientras copia (con ella, se sigue esperando). Una bóveda
// vacía con una época ajena tampoco se adopta: puede ser la época de Matrix.
func (r *Repository) adoptPartialImport(ctx context.Context, epoch string, adopt bool) (bool, error) {
	if !r.partialImportOf(epoch) {
		return false, nil
	}
	state, err := r.cfg.Gateway.PQVaultKeys(ctx, r.cfg.Scope)
	if err != nil {
		return false, err
	}
	if state.Copy != nil {
		return false, nil
	}
	if !adopt {
		return true, nil
	}
	if err := AdoptRetainedSource(r.cfg.Journal, r.cfg.Scope, epoch); err != nil {
		return false, err
	}
	return true, nil
}

// partialImportOf dice si TODO lo de Drive en la bóveda es una importación sin
// terminar de `epoch`: al menos una fila, todas semilla de esa época (ninguna
// editada) y ningún fichero de otra época ni recibo alguno.
func (r *Repository) partialImportOf(epoch string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows := 0
	for _, versions := range r.heads {
		for _, version := range versions {
			var meta struct {
				Kind  string `json:"kind"`
				Epoch string `json:"epoch"`
			}
			if json.Unmarshal(version.Commit.Metadata, &meta) != nil {
				return false
			}
			switch meta.Kind {
			case itemKind:
				item, err := decodeSummary(version)
				if err != nil || !item.Seed || item.Epoch != epoch || item.BaselineSHA256 != item.RawSHA256 {
					return false
				}
				rows++
			case bodyKind:
				if meta.Epoch != epoch {
					return false
				}
			case migrationKind:
				return false
			}
		}
	}
	return rows > 0
}

// ownsRetainedSource dice si este dispositivo puede seguir importando `epoch`.
func (r *Repository) ownsRetainedSource(binding storage.Binding, epoch string) (bool, error) {
	var begin beginWork
	found, err := r.cfg.Journal.Read(r.owner(), migrationNamespace, "begin_"+digest([]byte(binding.Target.DeviceID)), &begin)
	if err != nil {
		return false, err
	}
	if found && begin.Scope == r.cfg.Scope && begin.Epoch == epoch && begin.Target == binding.Target {
		return true, nil
	}
	var adopt adoptWork
	found, err = r.cfg.Journal.Read(r.owner(), migrationNamespace, adoptPrefix+digest([]byte(epoch)), &adopt)
	if err != nil {
		return false, err
	}
	return found && adopt.Scope == r.cfg.Scope && adopt.Epoch == epoch, nil
}

func journalOwner(scope storage.Scope) string {
	return scope.Tenant + "\x00" + scope.Subject + "\x00" + scope.Product
}

// AdoptRetainedSource deja en el diario de la bóveda que la persona eligió
// volver a la copia que el servidor guardó al congelar `epoch` (la salida de quien
// no puede abrir Matrix: «Vaciar y volver a los datos del servidor»). La
// siguiente apertura de la bóveda con DirectImport la importa. No borra nada: lo
// escrito en Matrix después de congelar sigue allí, aunque ya no se lea.
func AdoptRetainedSource(journal *offline.Store, scope storage.Scope, epoch string) error {
	if !journal.Encrypted() || !scope.Valid() || scope.Product != "drive" || !storage.MigrationEpoch(epoch) {
		return ErrSource
	}
	return journal.Write(journalOwner(scope), migrationNamespace, adoptPrefix+digest([]byte(epoch)), adoptWork{Scope: scope, Epoch: epoch})
}

// PendingDirectImport dice si el diario guarda una importación de la bóveda a
// medias (una intención `begin_` o una adopción). No lee nada del servidor.
func PendingDirectImport(journal *offline.Store, scope storage.Scope) (bool, error) {
	if !journal.Encrypted() || !scope.Valid() || scope.Product != "drive" {
		return false, ErrSource
	}
	ids, err := journal.RecordIDs(journalOwner(scope), migrationNamespace)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if strings.HasPrefix(id, "begin_") || strings.HasPrefix(id, adoptPrefix) {
			return true, nil
		}
	}
	return false, nil
}
