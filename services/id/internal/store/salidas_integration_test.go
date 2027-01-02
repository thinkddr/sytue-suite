// SPDX-License-Identifier: Apache-2.0

//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// salidaAnotada es la salida anotada de una persona en una organización, si hay.
func salidaAnotada(ctx context.Context, t *testing.T, st *store.Store, orgID, userID string) *time.Time {
	t.Helper()
	var en *time.Time
	err := st.DB().QueryRow(ctx, `SELECT (SELECT removed_at FROM membership_departures WHERE org_id=$1 AND user_id=$2)`,
		orgID, userID).Scan(&en)
	if err != nil {
		t.Fatalf("salida de %s en %s: %v", userID, orgID, err)
	}
	return en
}

// Quitar a alguien de una organización anota cuándo (D6: la gracia se cuenta desde
// ahí), y lo que lee la suelta lo ve; volver a darle membresía lo borra. Quitar a
// quien no es miembro no anota nada.
func TestQuitarUnaMembresiaAnotaLaSalida(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	acme, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	ada := seedUser(ctx, t, st, "ada@acme.example")
	nadie := seedUser(ctx, t, st, "nadie@acme.example")
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: acme.ID, UserID: ada.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}

	antes := time.Now().Add(-time.Minute)
	if err := st.RemoveMembership(ctx, nil, acme.ID, ada.ID); err != nil {
		t.Fatal(err)
	}
	en := salidaAnotada(ctx, t, st, acme.ID, ada.ID)
	if en == nil || en.Before(antes) {
		t.Fatalf("RemoveMembership no anotó la salida: %v", en)
	}
	sit, err := st.SituacionDeDuena(ctx, nil, "acme", ada.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if sit.Miembro || sit.SalidaEn == nil || !sit.SalidaEn.Equal(*en) || sit.SalidasDesde == nil {
		t.Fatalf("SituacionDeDuena tras quitarla: %+v", sit)
	}
	varias, err := st.SituacionesDeDuenas(ctx, "acme", []string{ada.ID})
	if err != nil {
		t.Fatal(err)
	}
	if s := varias[ada.ID]; s.SalidaEn == nil || !s.SalidaEn.Equal(*en) || s.SalidasDesde == nil {
		t.Fatalf("SituacionesDeDuenas tras quitarla: %+v", s)
	}

	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: acme.ID, UserID: ada.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	if en := salidaAnotada(ctx, t, st, acme.ID, ada.ID); en != nil {
		t.Fatalf("reinvitarla no borró la salida: %v", en)
	}
	if sit, err := st.SituacionDeDuena(ctx, nil, "acme", ada.ID, false); err != nil || !sit.Miembro || sit.SalidaEn != nil {
		t.Fatalf("SituacionDeDuena tras reinvitarla: %+v %v", sit, err)
	}

	if err := st.RemoveMembership(ctx, nil, acme.ID, nadie.ID); err != nil {
		t.Fatal(err)
	}
	if en := salidaAnotada(ctx, t, st, acme.ID, nadie.ID); en != nil {
		t.Fatalf("quitar a quien no es miembro anotó una salida: %v", en)
	}
	// Sin fila, la gracia se cuenta desde que se anotan las salidas.
	if sit, err := st.SituacionDeDuena(ctx, nil, "acme", nadie.ID, false); err != nil || sit.SalidaEn != nil || sit.SalidasDesde == nil {
		t.Fatalf("sin salida anotada: %+v %v", sit, err)
	}
}

// La fusión vacía la organización absorbida: quien sale de ella queda anotado, y
// quien entra en el destino deja de tener allí una salida anotada.
func TestLaFusionAnotaYBorraSalidas(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	origen, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "huerfana", Name: "Huérfana"})
	if err != nil {
		t.Fatal(err)
	}
	destino, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "corporate", Name: "Corporate"})
	if err != nil {
		t.Fatal(err)
	}
	ada := seedUser(ctx, t, st, "ada@huerfana.example")
	for _, o := range []domain.Organization{origen, destino} {
		if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: o.ID, UserID: ada.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
	}
	// Se la quitó del destino; sigue en el origen, que se fusiona en él.
	if err := st.RemoveMembership(ctx, nil, destino.ID, ada.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.MergeIdentity(ctx, origen.ID, destino.ID); err != nil {
		t.Fatal(err)
	}
	if en := salidaAnotada(ctx, t, st, destino.ID, ada.ID); en != nil {
		t.Fatalf("vuelve al destino con la fusión y conserva la salida: %v", en)
	}
	if en := salidaAnotada(ctx, t, st, origen.ID, ada.ID); en == nil {
		t.Fatal("sale del origen con la fusión sin salida anotada")
	}
}

// La purga de una cuenta borrada se lleva sus salidas: no vuelve, y la purga está
// para romper el vínculo entre la persona y sus organizaciones.
func TestLaPurgaBorraLasSalidas(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	acme, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	beta, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "beta", Name: "Beta"})
	if err != nil {
		t.Fatal(err)
	}
	ada := seedUser(ctx, t, st, "ada@acme.example")
	for _, o := range []domain.Organization{acme, beta} {
		if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: o.ID, UserID: ada.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RemoveMembership(ctx, nil, acme.ID, ada.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.BorrarCuentaPropia(ctx, st.DB(), ada.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.MarcarDatosPersonalesBorrados(ctx, ada.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PurgarCuentaPropia(ctx, ada.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, o := range []domain.Organization{acme, beta} {
		if en := salidaAnotada(ctx, t, st, o.ID, ada.ID); en != nil {
			t.Fatalf("la purga dejó una salida en %s: %v", o.Slug, en)
		}
	}
}
