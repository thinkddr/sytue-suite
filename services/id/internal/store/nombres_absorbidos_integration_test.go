// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"context"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// renombrar cambia el slug de la organización y retira el viejo, como
// CommitOrgRename: el disparador reclama el nuevo y la reclamación del viejo se
// queda, retirada, para siempre.
func renombrar(ctx context.Context, t *testing.T, pool *pg.Pool, id, nuevo string) {
	t.Helper()
	var viejo string
	if err := pool.QueryRow(ctx, `SELECT slug FROM organizations WHERE id = $1`, id).Scan(&viejo); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE organizations SET slug = $2 WHERE id = $1`, id, nuevo); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE org_slug_claims SET retired = true WHERE slug = $1 AND org_id = $2`, viejo, id); err != nil {
		t.Fatal(err)
	}
}

// Los nombres que una organización absorbió son los de cada organización que se
// fusionó en ella, también en cadena (vieja en media, media en destino), y los que
// ella y esas retiraron al renombrarse. Los de una organización ajena, no; y una
// organización que no absorbió nada no tiene ninguno.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestNombresAbsorbidosSigueFusionesYRenombrados(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := context.Background()
	crear := func(slug string) domain.Organization {
		t.Helper()
		o, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatalf("CreateOrg(%s): %v", slug, err)
		}
		return o
	}
	vieja, media, destino, ajena := crear("vieja"), crear("media-antes"), crear("antes"), crear("ajena")
	ajenaAbsorbida := crear("de-la-ajena")
	renombrar(ctx, t, h.Pool, media.ID, "media")
	renombrar(ctx, t, h.Pool, destino.ID, "destino")
	for _, f := range [][2]string{{vieja.ID, media.ID}, {media.ID, destino.ID}, {ajenaAbsorbida.ID, ajena.ID}} {
		if _, err := st.MergeIdentity(ctx, f[0], f[1]); err != nil {
			t.Fatalf("MergeIdentity: %v", err)
		}
	}

	nombres, err := st.NombresAbsorbidos(ctx, destino.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"antes", "media", "media-antes", "vieja"}; !slices.Equal(nombres, want) {
		t.Fatalf("NombresAbsorbidos(destino) = %q, quiero %q", nombres, want)
	}
	if nombres, err := st.NombresAbsorbidos(ctx, vieja.ID); err != nil || len(nombres) != 0 {
		t.Fatalf("una organización que no absorbió nada: %q %v", nombres, err)
	}
}
