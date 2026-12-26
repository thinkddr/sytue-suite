// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"fmt"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// fusionEnCurso es lo que el núcleo devuelve cuando una fusión tiene cerrada la
// organización: ErrFusionEnCurso con el 503 de la valla debajo (api.enFusion).
func fusionEnCurso() error {
	return fmt.Errorf("%w: %w", api.ErrFusionEnCurso, &api.Error{
		Status: 503, Body: `{"error":{"code":"private_storage_admission_closed"}}`,
	})
}

// comoFusion comprueba que la app enseña la fusión como un aviso de esperar: el texto
// de la puerta (vault.releaseMerging), sin el tono ni el código de un fallo, con
// «Reintentar» a mano y sin «Vaciar», que no arregla nada que no esté roto.
func comoFusion(t *testing.T, o any) {
	t.Helper()
	aviso, ok := o.(*ui.Desbloqueo)
	if !ok {
		t.Fatalf("la app no enseña un aviso: %T", o)
	}
	if aviso.Descripcion != "vault.releaseMerging" || aviso.Estado != ui.DesbloqueoEspera || aviso.Codigo != "" {
		t.Fatalf("la fusión sale como un fallo: dice %q, estado %v, código %q", aviso.Descripcion, aviso.Estado, aviso.Codigo)
	}
	if boton, ok := aviso.Acciones[0].(*ui.Boton); !ok || boton.Texto != "action.retry" {
		t.Fatal("la fusión no deja reintentar cuando acabe")
	}
	if aviso.Discreta != nil {
		t.Fatal("la fusión ofrece vaciar")
	}
}

// Con la bóveda ya abierta, el Drive puede no cargar porque una fusión tiene cerrada la
// organización: con la fuente aún en `legacy`, congelarla para la bóveda es lo primero
// que escribe, y el servidor contesta el 503 de la valla. No es un fallo de nadie:
// la app lo dice como la puerta (vault.releaseMerging), sin rojo ni código.
//
// VISTO EN ROJO (2026-12-14): sin el caso de la fusión en fallar, «la fusión sale como
// un fallo: título "matrix.failed", tono 1, código "source.merging"».
func TestAnfitrionDriveDuranteUnaFusionLoDiceSinError(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoBovedaFalso).inicializar = fusionEnCurso()
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.puertas[0].lista(b.banco.ctx, b.banco.abrirBoveda(t))
	b.esperar()
	comoFusion(t, b.enseña())
}

// Lo mismo en el correo: abrir el de la bóveda escribe en ella (congelar el correo para
// el traspaso, los secretos de la entrada privada) y una fusión lo para con el 503 de
// la valla. Antes salía «no se ha podido» en rojo con el código source.merging.
//
// VISTO EN ROJO (2026-12-14): sin el caso de la fusión en fallar, «la fusión sale como
// un fallo: título "matrix.failed", tono 1, código "source.merging"».
func TestAnfitrionCorreoDuranteUnaFusionLoDiceSinError(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnBoveda
	b.fallaAbrir = fusionEnCurso()
	b.host.adoptar()
	b.esperar()
	b.entregar(b.ultimaPuerta())
	b.esperar()
	comoFusion(t, b.enseña())
}
