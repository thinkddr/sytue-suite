// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// DOS DISPOSITIVOS QUE CAMBIAN LO MISMO A LA VEZ.
//
// VISTO EN ROJO (2026-12-24), sin unirCambios: después de marcar un mensaje mientras otro
// dispositivo lo movía, «mail: concurrent private revisions require resolution» al listar
// las carpetas, al volver a marcarlo y al abrir el buzón en un dispositivo nuevo.

// cabeza es la única versión de un documento, y su contenido.
func (f *fixture) cabeza(t *testing.T, typ, id string) (storage.Reference, []byte) {
	t.Helper()
	s, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	versiones := heads(s, objectID(typ, id))
	if len(versiones) != 1 {
		t.Fatalf("%s/%s tiene %d cabezas", typ, id, len(versiones))
	}
	raw, err := f.repo.readDocument(t.Context(), versiones[0])
	if err != nil {
		t.Fatal(err)
	}
	return versiones[0].Reference, raw
}

// bifurcar deja el documento como lo dejan dos dispositivos que partieron de lo que hay
// ahora: con una cabeza por cada juego de campos.
func (f *fixture) bifurcar(t *testing.T, typ, id string, lados ...map[string]any) {
	t.Helper()
	antes, raw := f.cabeza(t, typ, id)
	for _, campos := range lados {
		var valor any
		if typ == "message" {
			_, doc, err := decodeMessage(raw, id)
			if err != nil {
				t.Fatal(err)
			}
			if doc.Envelope, err = patchFields(doc.Envelope, campos); err != nil {
				t.Fatal(err)
			}
			valor = doc
		} else {
			cambiado, err := patchFields(raw, campos)
			if err != nil {
				t.Fatal(err)
			}
			valor = json.RawMessage(cambiado)
		}
		f.crypto.seed(t, typ, id, valor, antes)
	}
}

func mensajeDe(t *testing.T, r *Repository, id string) api.MailMessage {
	t.Helper()
	return (&fixture{repo: r}).mensaje(t, id)
}

func TestMarcarYMoverALaVez(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	c := &aLaVez{cryptoFixture: f.crypto}
	f.repo.cfg.Crypto = c
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	for _, id := range []string{"uno", "dos"} {
		if err := f.recibir(t, id, "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
			t.Fatal(err)
		}
	}
	c.alPublicar = f.enOtroDispositivo(t, map[string]any{"mailbox_id": facturas})
	if err := f.repo.SetFlagMany(t.Context(), []string{"uno"}, api.MailFlagSeen, true); err != nil {
		t.Fatal(err)
	}
	if c.alPublicar != nil {
		t.Fatal("el otro dispositivo no llegó a escribir")
	}
	for nombre, repo := range func(yield func(string, *Repository) bool) {
		// El nuevo se abre después: abrir ya une, y taparía lo que ve el primero.
		_ = yield("el que marcó", f.repo) && yield("uno nuevo", otroDispositivo(t, f))
	} {
		if _, err := repo.Mailboxes(t.Context()); err != nil {
			t.Fatalf("%s: el buzón deja de listarse: %v", nombre, err)
		}
		if m := mensajeDe(t, repo, "uno"); m.MailboxID != facturas || !m.Has(api.MailFlagSeen) || m.Subject != "Factura" {
			t.Fatalf("%s: se perdió uno de los dos cambios: %+v", nombre, m)
		}
		if m := mensajeDe(t, repo, "dos"); m.MailboxID != "inbox" || m.Has(api.MailFlagSeen) {
			t.Fatalf("%s: %+v", nombre, m)
		}
	}
}

// Un buzón que ya se quedó sin abrir, con de todo a medias, vuelve a abrirse con lo que
// hizo cada dispositivo y sin que falte ninguna versión anterior.
//
// VISTO EN ROJO (2026-12-24), sin unirCambios en Initialize ni en runAdmitted: «el buzón
// roto no se abre: mail: concurrent private revisions require resolution».
func TestUnBuzonYaRotoVuelveAAbrirse(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas, viajes := f.carpeta(t, "Facturas"), f.carpeta(t, "Viajes")
	for _, id := range []string{"uno", "dos"} {
		if err := f.recibir(t, id, "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
			t.Fatal(err)
		}
	}
	etiqueta, err := f.repo.CreateLabel(t.Context(), "Casa", "blue")
	if err != nil {
		t.Fatal(err)
	}
	regla := f.regla(t, api.MailFilter{Name: "facturas", MatchSubject: "factura", MoveTo: facturas})
	if err := f.repo.SetSignature(t.Context(), "Un saludo"); err != nil {
		t.Fatal(err)
	}
	f.bifurcar(t, "message", "uno", map[string]any{"mailbox_id": facturas}, map[string]any{"keywords": []string{api.MailFlagSeen}}, map[string]any{"keywords": []string{api.MailFlagFlagged}})
	f.bifurcar(t, "message", "dos", map[string]any{"mailbox_id": viajes}, map[string]any{"mailbox_id": facturas})
	f.bifurcar(t, "mailbox", viajes, map[string]any{"name": "Viajes 2026"}, map[string]any{"color": "red"})
	f.bifurcar(t, "label", etiqueta.ID, map[string]any{"name": "Hogar"}, map[string]any{"color": "red"})
	f.bifurcar(t, "filter", regla.ID, map[string]any{"mark_read": true}, map[string]any{"match_subject": "recibo"})
	firma, _ := f.cabeza(t, "signature", "signature")
	f.crypto.seed(t, "signature", "signature", "Hasta luego", firma)
	f.crypto.seed(t, "signature", "signature", "Atentamente", firma)
	antes := len(f.crypto.records)
	f.repo.Close()

	repo := otroDispositivo(t, f)
	cajas, err := repo.Mailboxes(t.Context())
	if err != nil {
		t.Fatalf("el buzón roto no se abre: %v", err)
	}
	if i := slices.IndexFunc(cajas, func(b api.Mailbox) bool { return b.ID == viajes }); i < 0 || cajas[i].Name != "Viajes 2026" {
		t.Fatalf("%+v", cajas)
	}
	if m := mensajeDe(t, repo, "uno"); m.MailboxID != facturas || !m.Has(api.MailFlagSeen) || !m.Has(api.MailFlagFlagged) {
		t.Fatalf("%+v", m)
	}
	if m := mensajeDe(t, repo, "dos"); m.MailboxID != viajes && m.MailboxID != facturas {
		t.Fatalf("%+v", m)
	}
	if etiquetas, err := repo.Labels(t.Context()); err != nil || !slices.ContainsFunc(etiquetas, func(l api.MailLabel) bool { return l.Name == "Hogar" && l.Color == "red" }) {
		t.Fatalf("%+v %v", etiquetas, err)
	}
	if reglas, err := repo.Filters(t.Context()); err != nil || len(reglas) != 1 || reglas[0].MarkRead == (reglas[0].MatchSubject == "recibo") {
		t.Fatalf("una regla que no escribió nadie: %+v %v", reglas, err)
	}
	if firma, err := repo.Signature(t.Context()); err != nil || firma != "Hasta luego" && firma != "Atentamente" {
		t.Fatalf("%q %v", firma, err)
	}
	if len(f.crypto.records) <= antes {
		t.Fatal("unir no puede quitar ningún registro")
	}
	// Ya unido, abrir otra vez no escribe nada, y quien llegue ve lo mismo.
	antes = len(f.crypto.records)
	if m, n := mensajeDe(t, otroDispositivo(t, f), "dos"), mensajeDe(t, repo, "dos"); m.MailboxID != n.MailboxID || len(f.crypto.records) != antes {
		t.Fatalf("%+v %+v, %d registros de más", m, n, len(f.crypto.records)-antes)
	}
}

// Llevado a dos sitios, un mensaje se queda donde menos arriesga perderse.
//
// VISTO EN ROJO (2026-12-24), con pesos.elegir devolviendo lados[0]: el mensaje rescatado
// acababa en la papelera en uno de los dos órdenes.
func TestMoverADosSitiosNoAcabaEnLaPapelera(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.crypto.seed(t, "mailbox", "trash", api.Mailbox{ID: "trash", Name: "Papelera", Role: "trash"})
	f.crypto.seed(t, "mailbox", "junk", api.Mailbox{ID: "junk", Name: "Spam", Role: "junk"})
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	for _, caso := range []struct{ id, uno, otro, queda string }{
		{"a", "trash", facturas, facturas},
		{"b", facturas, "trash", facturas},
		{"c", "junk", "trash", "junk"},
		{"d", "ya-no-esta", "trash", "trash"},
	} {
		if err := f.recibir(t, caso.id, "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
			t.Fatal(err)
		}
		f.bifurcar(t, "message", caso.id, map[string]any{"mailbox_id": caso.uno}, map[string]any{"mailbox_id": caso.otro})
		if m := f.mensaje(t, caso.id); m.MailboxID != caso.queda {
			t.Errorf("%s: %q y %q quedan en %q", caso.id, caso.uno, caso.otro, m.MailboxID)
		}
	}
}

// Quitar una marca en un dispositivo y poner otra en el otro: las dos cosas.
func TestMarcasDeDosDispositivos(t *testing.T) {
	t.Parallel()
	base := json.RawMessage(`["\\Seen","casa","viaje"]`)
	lados := []json.RawMessage{json.RawMessage(`["\\Seen","viaje","\\Flagged"]`), json.RawMessage(`["casa","viaje","trabajo"]`), json.RawMessage(`["\\seen","casa","viaje","\\flagged"]`)}
	got, err := unirMarcas(base, lados)
	if err != nil || string(got) != `["viaje","\\Flagged","trabajo"]` {
		t.Fatalf("%s %v", got, err)
	}
}

// Un borrador escrito en dos sitios a la vez: están los dos textos, cada uno en el suyo.
//
// VISTO EN ROJO (2026-12-24), sin apartarTexto: «quedan ["Hola desde el teléfono"]».
func TestUnBorradorEscritoEnDosSitios(t *testing.T) {
	t.Parallel()
	f := setupDrafts(t)
	if err := f.repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	texto := func(quien string) []byte {
		return []byte("From: alice@example.test\r\nTo: bea@example.test\r\nSubject: Cena\r\nMessage-ID: <cena@example.test>\r\nDate: Thu, 24 Dec 2026 10:00:00 +0000\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHola desde " + quien)
	}
	borrador, err := f.repo.SaveDraft(t.Context(), "", "", texto("casa"))
	if err != nil {
		t.Fatal(err)
	}
	otro := otroDispositivo(t, &fixture{repo: f.repo})
	cruce := &alEscribir{cryptoFixture: f.crypto, objeto: objectID("message", borrador.ID)}
	f.repo.cfg.Crypto = cruce
	cruce.antes = func() {
		if _, err := otro.SaveDraft(t.Context(), borrador.ID, "", texto("el teléfono")); err != nil {
			t.Error(err)
		}
	}
	if _, err := f.repo.SaveDraft(t.Context(), borrador.ID, "", texto("el ordenador")); err != nil {
		t.Fatal(err)
	}
	if cruce.antes != nil {
		t.Fatal("el otro dispositivo no llegó a escribir")
	}
	for nombre, repo := range map[string]*Repository{"ordenador": f.repo, "teléfono": otro} {
		var quedan []string
		for _, m := range todos(t, repo) {
			if !m.Has(`\Draft`) {
				continue
			}
			if m.MailboxID != "drafts" || m.Subject != "Cena" {
				t.Fatalf("%+v", m)
			}
			cuerpo, err := repo.Raw(t.Context(), m.ID)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := io.ReadAll(cuerpo)
			_ = cuerpo.Close()
			if err != nil {
				t.Fatal(err)
			}
			quedan = append(quedan, string(raw[strings.LastIndex(string(raw), "\n")+1:]))
		}
		slices.Sort(quedan)
		if !slices.Equal(quedan, []string{"Hola desde el ordenador", "Hola desde el teléfono"}) {
			t.Fatalf("%s: quedan %q", nombre, quedan)
		}
	}
	// Y se puede seguir escribiendo en los dos.
	if _, err := f.repo.SaveDraft(t.Context(), borrador.ID, "", texto("el sofá")); err != nil {
		t.Fatal(err)
	}
}

func todos(t *testing.T, r *Repository) []api.MailMessage {
	t.Helper()
	var out []api.MailMessage
	if err := r.conSobres(t.Context(), func(_ context.Context, _ storage.AtomicCatalogSnapshot, values []api.MailMessage) error {
		out = slices.Clone(values)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// alEscribir corre antes justo antes de que se publique la siguiente versión de objeto.
type alEscribir struct {
	*cryptoFixture
	objeto string
	antes  func()
}

func (c *alEscribir) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	if f := c.antes; f != nil && object == c.objeto {
		c.antes = nil
		f()
	}
	return c.cryptoFixture.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
}

// Las plantillas van todas en un documento: se une por plantilla, también cuando juntas no
// caben en un registro.
//
// VISTO EN ROJO (2026-12-24), eligiendo una de las dos listas: faltaba la plantilla nueva
// de uno de los dos dispositivos.
func TestPlantillasDeDosDispositivos(t *testing.T) {
	t.Parallel()
	for nombre, largo := range map[string]int{"cortas": 10, "en un fichero": 11 << 10} {
		t.Run(nombre, func(t *testing.T) {
			f := setup(t, true)
			f.open(t)
			guardar := func(id, nombre string) ReplyTemplate {
				t.Helper()
				p, err := f.repo.SaveTemplate(t.Context(), id, nombre, "un texto")
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			casa, vieja := guardar("", "Casa"), guardar("", "Vieja")
			antes, raw := f.cabeza(t, "templates", "templates")
			var lista []ReplyTemplate
			if err := json.Unmarshal(raw, &lista); err != nil {
				t.Fatal(err)
			}
			nueva := func(id, nombre string) ReplyTemplate {
				return ReplyTemplate{ID: id, Name: nombre, Body: strings.Repeat("y", largo), UpdatedAt: time.Now().UTC()}
			}
			cambiada := casa
			cambiada.Body, cambiada.UpdatedAt = "otro texto", casa.UpdatedAt.Add(time.Minute)
			uno := []ReplyTemplate{cambiada, nueva("0b4c6c53-6a3e-4b53-9d0d-6d1f7c1f0a01", "Pedido")}
			dos := []ReplyTemplate{casa, vieja, nueva("0b4c6c53-6a3e-4b53-9d0d-6d1f7c1f0a02", "pedido")}
			f.crypto.seed(t, "templates", "templates", uno, antes)
			f.crypto.seed(t, "templates", "templates", dos, antes)
			got, err := f.repo.Templates(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			s, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
			if err != nil {
				t.Fatal(err)
			}
			if clase := heads(s, objectID("templates", "templates"))[0].Commit.Content.Kind; (clase == "file") != (largo > 1<<10) {
				t.Fatalf("la lista unida va en un %q", clase)
			}
			nombres := map[string]string{}
			for _, p := range got {
				nombres[strings.ToLower(p.Name)] = p.Body
			}
			if len(got) != 3 || nombres["casa"] != "otro texto" || nombres["pedido"] == "" || nombres["pedido (2)"] == "" {
				t.Fatalf("%d plantillas: %v", len(got), slices.Sorted(func(yield func(string) bool) {
					for n := range nombres {
						if !yield(n) {
							return
						}
					}
				}))
			}
		})
	}
}

// Lo que otro dispositivo mete en una carpeta mientras se elimina no desaparece.
//
// VISTO EN ROJO (2026-12-24), sin carpetasVivas: el mensaje seguía en una carpeta que ya no
// está y no salía en ninguna.
func TestMensajeEnUnaCarpetaEliminada(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	facturas := f.carpeta(t, "Facturas")
	if err := f.recibir(t, "uno", "inbox", "From: ana@example.eu", "Subject: Factura"); err != nil {
		t.Fatal(err)
	}
	mover := f.enOtroDispositivo(t, map[string]any{"mailbox_id": facturas})
	f.crypto.eliminar(t, "mailbox", facturas)
	mover()
	pagina, _, err := f.repo.Messages(t.Context(), "inbox", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(pagina, func(m api.MailMessage) bool { return m.ID == "uno" }) {
		t.Fatalf("no está en la Entrada: %+v", pagina)
	}
}
