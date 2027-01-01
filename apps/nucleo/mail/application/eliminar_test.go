// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package application_test

// Eliminar del todo un mensaje (ADR 0097) sobre la bóveda de verdad: qué contenido se va
// del servidor, qué se queda, y que otro dispositivo de la misma persona, sin nada en
// memoria, abre, lista, recibe y envía como siempre.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	"git.sytue.eu/sytue/one/apps/nucleo/ingress"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/application"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultingress"
)

// entremedias deja que otro dispositivo haga algo justo cuando este va a leer la versión de
// la bóveda, a borrar, o a dar por buena una escritura.
type entremedias struct {
	*vaultingress.Device
	alPreguntar, alBorrar, alEscribir func()
	// trasEscribir corre una vez, cuando la próxima escritura ya está guardada.
	trasEscribir func()
	// recortar deja fuera de un borrado algunos objetos, como si se hubiera cortado.
	recortar func(pqvault.EraseObject) bool
	// perder: la próxima escritura se guarda y su respuesta no llega. sinRed: ni se guarda.
	perder, sinRed bool
	// ilegible es el objeto cuyo contenido no se puede leer.
	ilegible string
}

func (d *entremedias) ReadStorageRecord(ctx context.Context, ref storage.Reference, object, role string) (storage.Record, error) {
	if object == d.ilegible && role != "index" {
		return storage.Record{}, storage.ErrRecord
	}
	return d.Device.ReadStorageRecord(ctx, ref, object, role)
}

func (d *entremedias) Version(ctx context.Context) (int64, error) {
	if hacer := d.alPreguntar; hacer != nil {
		d.alPreguntar = nil
		hacer()
	}
	return d.Device.Version(ctx)
}

func (d *entremedias) EraseObjects(ctx context.Context, version int64, s storage.AtomicCatalogSnapshot, objetos []pqvault.EraseObject) error {
	if d.alBorrar != nil {
		d.alBorrar()
	}
	if d.recortar != nil {
		if objetos = slices.DeleteFunc(slices.Clone(objetos), d.recortar); len(objetos) == 0 {
			return nil
		}
	}
	return d.Device.EraseObjects(ctx, version, s, objetos)
}

func (d *entremedias) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	if hacer := d.alEscribir; hacer != nil {
		d.alEscribir = nil
		hacer()
	}
	if d.sinRed {
		d.sinRed = false
		return storage.ObjectVersion{}, errors.New("sin red")
	}
	version, err := d.Device.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
	if hacer := d.trasEscribir; hacer != nil && err == nil {
		d.trasEscribir = nil
		hacer()
	}
	if d.perder && err == nil {
		d.perder = false
		return storage.ObjectVersion{}, errors.New("se perdió la respuesta")
	}
	return version, err
}

type buzon struct {
	*privateMail.Repository
	banco *banco
	app   *application.Application
	paso  *entremedias
}

// abrir abre el correo de `b` y, si hace falta, lo prepara.
func (b *banco) abrir(t *testing.T) *buzon {
	t.Helper()
	paso, ok := b.device.(*entremedias)
	if !ok {
		paso = &entremedias{Device: b.device.(*vaultingress.Device)}
		b.device = paso
	}
	app := b.app(t)
	if err := app.Prepare(t.Context()); err != nil {
		t.Fatal("el correo no abre:", err)
	}
	repo, err := app.ReadyRepository(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return &buzon{Repository: repo, banco: b, app: app, paso: paso}
}

// conCarpetas es el banco con las carpetas que piden los borradores y los envíos.
func conCarpetas(t *testing.T) *banco {
	t.Helper()
	b := nuevoBanco(t)
	for _, id := range []string{"drafts", "sent"} {
		raw := []byte(`{"id":"` + id + `","name":"` + id + `","role":"` + id + `","parent_id":null,"uid_next":1}`)
		sum := sha256.Sum256(raw)
		b.correo.filas = append(b.correo.filas, storage.StreamSourceRow{Kind: "mailbox", ID: id, Size: int64(len(raw)), SHA256: hex.EncodeToString(sum[:])})
		b.correo.cuerpos[storage.LegacySourceCursor{Kind: "mailbox", ID: id}] = raw
	}
	slices.SortFunc(b.correo.filas, func(a, b storage.StreamSourceRow) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.ID, b.ID))
	})
	return b
}

// otro es otro dispositivo de la misma persona: la misma bóveda y el mismo servidor, con
// su diario y su memoria vacíos.
func (b *banco) otro(t *testing.T) *banco {
	t.Helper()
	vault, device := abrirBoveda(t, b.drive, b.cuenta)
	diario, err := offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	return &banco{fake: b.fake, vault: vault, device: device, drive: b.drive, cuenta: b.cuenta, rooms: b.rooms, correo: b.correo, diario: diario}
}

// guardado dice, de cada objeto («tipo/id»), cuántos contenidos suyos siguen en el
// servidor y si consta como eliminado. Comprueba de paso lo que la v4.0.44 exige para
// abrir: una sola cabeza por objeto y la cabecera de siempre.
func (b *banco) guardado(t *testing.T) (contenidos map[string]int, eliminados map[string]bool) {
	t.Helper()
	vault, _ := abrirBoveda(t, b.drive, b.cuenta)
	s, err := storage.LoadAtomicCatalog(t.Context(), vault, ambito)
	if err != nil {
		t.Fatal("el catálogo no abre:", err)
	}
	nombre := func(v storage.ObjectVersion) string {
		var h struct{ Kind, Type, ID string }
		decoder := json.NewDecoder(bytes.NewReader(v.Commit.Metadata))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&h); err != nil || h.Kind == "" || h.Type == "" || h.ID == "" {
			t.Fatalf("una cabecera que las apps publicadas no leen: %s", v.Commit.Metadata)
		}
		return h.Type + "/" + h.ID
	}
	contenidos, eliminados = map[string]int{}, map[string]bool{}
	for _, cabeza := range s.Heads {
		clave := nombre(cabeza)
		if _, dos := eliminados[clave]; dos {
			t.Errorf("%s tiene dos cabezas", clave)
		}
		eliminados[clave] = cabeza.Commit.State == "deleted"
	}
	vistos := map[storage.Reference]bool{}
	for _, version := range s.History {
		clave := nombre(version)
		contenidos[clave] += 0
		if version.Commit.Content == nil || vistos[version.Commit.Content.Reference] {
			continue
		}
		vistos[version.Commit.Content.Reference] = true
		sigue, err := vault.RecordStored(t.Context(), version.Commit.Content.Reference)
		if err != nil {
			t.Fatal(err)
		}
		if sigue {
			contenidos[clave]++
		}
	}
	return contenidos, eliminados
}

func (b *banco) seFue(t *testing.T, claves ...string) {
	t.Helper()
	contenidos, eliminados := b.guardado(t)
	for _, clave := range claves {
		if quedan, esta := contenidos[clave]; !esta || quedan != 0 || !eliminados[clave] {
			t.Errorf("%s: en la bóveda %v, eliminado %v, con %d contenidos en el servidor", clave, esta, eliminados[clave], quedan)
		}
	}
}

func (b *banco) sigue(t *testing.T, claves ...string) {
	t.Helper()
	contenidos, eliminados := b.guardado(t)
	for _, clave := range claves {
		if contenidos[clave] == 0 || eliminados[clave] {
			t.Errorf("%s tenía que seguir: eliminado %v, %d contenidos", clave, eliminados[clave], contenidos[clave])
		}
	}
}

func fuente(tipo, id string) string {
	sum := sha256.Sum256([]byte(tipo + "\x00" + id))
	return "source/" + hex.EncodeToString(sum[:])
}

func mensaje(asunto string, relleno int) []byte {
	return []byte("From: persona@example.test\r\nTo: alguien@example.test\r\nSubject: " + asunto + "\r\nMessage-ID: <" + asunto + "@example.test>\r\n\r\nHola\r\n" + strings.Repeat("0123456789abcde\n", relleno/16))
}

func (m *buzon) borrador(t *testing.T, id string, raw []byte) string {
	t.Helper()
	guardado, err := m.SaveDraft(t.Context(), id, "persona@example.test", raw)
	if err != nil {
		t.Fatal("no se guardó el borrador:", err)
	}
	return guardado.ID
}

func (m *buzon) ids(t *testing.T) []string {
	t.Helper()
	buzones, err := m.Mailboxes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, uno := range buzones {
		mensajes, _, err := m.Messages(t.Context(), uno.ID, "", 50)
		if err != nil {
			t.Fatal("el buzón no se lista:", err)
		}
		for _, mensaje := range mensajes {
			out = append(out, mensaje.ID)
		}
	}
	slices.Sort(out)
	return out
}

func (m *buzon) quedan(t *testing.T, ids ...string) {
	t.Helper()
	slices.Sort(ids)
	if got := m.ids(t); !slices.Equal(got, ids) {
		t.Errorf("mensajes en el buzón: %v y tenían que ser %v", got, ids)
	}
}

func (m *buzon) mime(t *testing.T, id string) []byte {
	t.Helper()
	body, err := m.Raw(t.Context(), id)
	if err != nil {
		t.Fatalf("%s no abre: %v", id, err)
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func (m *buzon) recibir(t *testing.T) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	var fallo error
	if err := m.app.RunReceiver(ctx, func(result ingress.PollResult, err error) {
		if fallo == nil {
			fallo = err
		}
		if result.Completed > 0 || err != nil {
			cancel()
		}
	}); !errors.Is(err, context.Canceled) {
		t.Fatal("receptor:", err)
	}
	return fallo
}

// Un mensaje importado son varios objetos: el mensaje, su MIME, las filas de las que
// salieron, su hilo si se queda vacío y las del envío que hizo el servidor. Se van todos los
// que solo eran suyos, y con ellos no se rompe nada de lo que lee el recibo de la
// importación, tampoco con la fuente ya retirada del servidor.
func TestEliminarUnImportadoSeLlevaTodoLoSuyo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	b.correo.ponerEnvioDe("salio", "sent", "", "retenido")
	b.correo.ponerEnvioDe("a_medias", "queued", "", "retenido")
	b.correo.ponerEnvioDe("rebotado_de_otro", "bounced", "", "otro")
	b.correo.ponerEnvio("programado", "queued", "scheduled")
	m := b.abrir(t)
	respuesta := m.borrador(t, "", []byte("From: persona@example.test\r\nSubject: Re: Del servidor\r\nIn-Reply-To: <retenido@example.test>\r\n\r\n> original\r\n"))
	b.sigue(t, "message/retenido", "mime/retenido", fuente("message", "retenido"), fuente("thread", "hilo"), fuente("outbound", "salio"), fuente("mime_outbound", "salio"))

	if err := m.Delete(t.Context(), "retenido"); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/retenido", "mime/retenido", fuente("message", "retenido"), fuente("outbound", "salio"), fuente("mime_outbound", "salio"))
	// La respuesta está en el mismo hilo: su fila se queda mientras quede un mensaje.
	b.sigue(t, "message/"+respuesta, "mime/"+respuesta, fuente("thread", "hilo"), "mailbox/inbox", fuente("mailbox", "inbox"), fuente("account", "account"),
		fuente("outbound", "a_medias"), fuente("mime_outbound", "a_medias"),
		fuente("outbound", "programado"), fuente("mime_outbound", "programado"), fuente("outbound", "rebotado_de_otro"), fuente("mime_outbound", "rebotado_de_otro"))
	if err := m.Delete(t.Context(), "retenido"); !errors.Is(err, privateMail.ErrNotFound) {
		t.Error("eliminar lo que ya no está:", err)
	}

	b.correo.retirar()
	for nombre, buzon := range map[string]*buzon{"el que lo eliminó": m, "el mismo, abierto otra vez": b.abrir(t), "otro dispositivo": b.otro(t).abrir(t)} {
		t.Run(nombre, func(t *testing.T) {
			buzon.quedan(t, respuesta)
			if !bytes.Contains(buzon.mime(t, respuesta), []byte("> original")) {
				t.Error("la respuesta no abre entera")
			}
			if _, err := buzon.Raw(t.Context(), "retenido"); !errors.Is(err, privateMail.ErrNotFound) {
				t.Error("el eliminado se sigue abriendo:", err)
			}
			enviados, err := buzon.RetainedOutbounds(t.Context())
			if err != nil || len(enviados) != 2 || enviados[0].Source.ID != "a_medias" || enviados[1].Source.ID != "programado" {
				t.Errorf("«Del servidor, sin enviar»: %+v %v", enviados, err)
			}
			pagina, err := buzon.RetainedSourcePage(t.Context(), storage.LegacySourceCursor{}, 50)
			if err != nil {
				t.Fatal("la lista de lo importado no abre:", err)
			}
			for _, fila := range pagina.Rows {
				if fila.ID == "retenido" || fila.ID == "salio" {
					t.Errorf("sigue en la lista de lo importado: %+v", fila)
				}
			}
			for _, fila := range b.correo.capturadas {
				archivo, err := buzon.OpenRetainedSource(t.Context(), fila)
				if fila.ID == "retenido" || fila.ID == "salio" {
					if !errors.Is(err, privateMail.ErrNotFound) {
						t.Errorf("%s/%s: %v", fila.Kind, fila.ID, err)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s/%s no abre: %v", fila.Kind, fila.ID, err)
				}
				_ = archivo.Close()
			}
		})
	}
	if err := m.Delete(t.Context(), respuesta); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, fuente("thread", "hilo"))
	b.otro(t).abrir(t).quedan(t)
}

// Un mensaje que no se puede leer puede ser de cualquier hilo: mientras lo haya, la fila de
// un hilo que parece vacío no se elimina, que no se podría deshacer.
//
// VISTO EN ROJO (2026-12-24), sin mirar los apartados en fuentesDeEliminados:
// «source/… tenía que seguir: eliminado true, 0 contenidos».
func TestEliminarConAlgoIlegibleNoSeLlevaSuHilo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	respuesta := m.borrador(t, "", []byte("From: persona@example.test\r\nSubject: Re: Del servidor\r\nIn-Reply-To: <retenido@example.test>\r\n\r\n> original\r\n"))
	s, err := storage.LoadAtomicCatalog(t.Context(), m.paso, ambito)
	if err != nil {
		t.Fatal(err)
	}
	for _, cabeza := range s.Heads {
		if bytes.Contains(cabeza.Commit.Metadata, []byte(`"type":"message","id":"`+respuesta+`"`)) {
			m.paso.ilegible = cabeza.ObjectID
		}
	}
	otro := b.abrir(t) // sin nada recordado
	otro.quedan(t, "retenido")
	if n, err := otro.Ilegibles(t.Context()); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err := otro.Delete(t.Context(), "retenido"); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/retenido", "mime/retenido")
	b.sigue(t, "message/"+respuesta, "mime/"+respuesta, fuente("thread", "hilo"))

	m.paso.ilegible = ""
	otro.quedan(t, respuesta)
	if err := otro.Delete(t.Context(), respuesta); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, fuente("thread", "hilo"))
}

// Quien vacía la bóveda con la fuente ya retirada empieza con las carpetas y sin correo.
func TestUnaBovedaVaciadaTrasLaRetiradaEmpiezaSinCorreo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	b.correo.ponerEnvio("programado", "queued", "scheduled")
	b.correo.retirar()
	m := b.abrir(t)
	m.quedan(t)
	if buzones, err := m.Mailboxes(t.Context()); err != nil || len(buzones) != 3 {
		t.Fatal(buzones, err)
	}
	if enviados, err := m.RetainedOutbounds(t.Context()); err != nil || len(enviados) != 1 {
		t.Fatalf("«Del servidor, sin enviar»: %+v %v", enviados, err)
	}
}

// Con un adjunto grande y varias revisiones se va el contenido de todas: los trozos
// cifrados, los manifiestos y las fichas.
func TestEliminarUnBorradorConAdjuntosGrandesYVariasRevisiones(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	otro := m.borrador(t, "", mensaje("otro", 9<<20))
	antes := len(b.fake.Blobs.Data)
	id := m.borrador(t, "", mensaje("grande", 17<<20))
	m.borrador(t, id, mensaje("mas-grande", 18<<20))
	m.borrador(t, id, mensaje("pequeno", 100))
	if err := m.SetFlagMany(t.Context(), []string{id}, api.MailFlagFlagged, true); err != nil {
		t.Fatal(err)
	}
	if contenidos, _ := b.guardado(t); contenidos["mime/"+id] != 3 || contenidos["message/"+id] != 4 || len(b.fake.Blobs.Data) < antes+6 {
		t.Fatalf("la prueba no tiene lo que dice: %v, %d trozos", contenidos, len(b.fake.Blobs.Data)-antes)
	}
	if err := m.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/"+id, "mime/"+id)
	if len(b.fake.Blobs.Data) != antes {
		t.Errorf("quedan %d trozos cifrados del borrador", len(b.fake.Blobs.Data)-antes)
	}
	segundo := b.otro(t).abrir(t)
	segundo.quedan(t, otro, "retenido")
	if !bytes.Equal(segundo.mime(t, otro), mensaje("otro", 9<<20)) {
		t.Error("el otro borrador no abre entero")
	}
}

// Vaciar es una sola operación del servidor por tanda. Lo que ya no estaba cuenta como
// hecho y no impide lo demás.
func TestEliminarVariosDeUnaVez(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	ids, claves := make([]string, 0, 7), make([]string, 0, 10)
	for i := range 5 {
		id := m.borrador(t, "", mensaje(fmt.Sprintf("b%d", i), 0))
		ids, claves = append(ids, id), append(claves, "message/"+id, "mime/"+id)
	}
	queda := m.borrador(t, "", mensaje("queda", 0))
	if err := m.Delete(t.Context(), ids[0]); err != nil {
		t.Fatal(err)
	}
	antes := len(b.fake.Erases)
	hechos, err := m.DeleteMany(t.Context(), append(ids, ids[1], "nunca-existio"))
	if err != nil || hechos != len(ids)+1 {
		t.Fatal(hechos, err)
	}
	if peticiones := len(b.fake.Erases) - antes; peticiones != 1 {
		t.Errorf("%d peticiones de borrado y tenía que ser una", peticiones)
	}
	b.seFue(t, claves...)
	m.quedan(t, queda, "retenido")
	b.otro(t).abrir(t).quedan(t, queda, "retenido")
}

// Lo que se eliminó con una versión anterior solo se marcó. El siguiente borrado se lleva
// su contenido, sin volver a preguntar por ello en los de después. Sin `/erase` se queda la
// marca, como hasta ahora.
func TestEliminarLimpiaLoQueSeEliminoAntes(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	viejo, nuevo, queda := m.borrador(t, "", mensaje("viejo", 0)), m.borrador(t, "", mensaje("nuevo", 0)), m.borrador(t, "", mensaje("queda", 0))
	b.fake.NoErase = true
	if hechos, err := m.DeleteMany(t.Context(), []string{viejo}); hechos != 1 || err != nil {
		t.Fatal("con un servidor anterior:", hechos, err)
	}
	if err := m.Delete(t.Context(), "retenido"); err != nil {
		t.Fatal("con un servidor anterior:", err)
	}
	m.quedan(t, nuevo, queda)
	if contenidos, eliminados := b.guardado(t); !eliminados["message/"+viejo] || contenidos["message/"+viejo] != 1 || contenidos["mime/"+viejo] != 1 || len(b.fake.Erases) != 0 {
		t.Fatalf("no quedó como lo deja una versión anterior: %v %v", contenidos, eliminados)
	}
	b.fake.NoErase = false
	segundo := b.otro(t).abrir(t)
	if err := segundo.Delete(t.Context(), nuevo); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/"+viejo, "mime/"+viejo, "message/"+nuevo, "mime/"+nuevo, "message/retenido", "mime/retenido", fuente("message", "retenido"), fuente("thread", "hilo"))
	peticiones := len(b.fake.Erases)
	if hechos, err := segundo.DeleteMany(t.Context(), []string{viejo}); hechos != 1 || err != nil || len(b.fake.Erases) != peticiones {
		t.Errorf("limpiar otra vez lo limpio: %d, %v, %d peticiones", hechos, err, len(b.fake.Erases)-peticiones)
	}
	m.quedan(t, queda)
	if !bytes.Equal(m.mime(t, queda), mensaje("queda", 0)) {
		t.Error("lo que queda no abre")
	}
}

// Si la limpieza no se puede hacer, lo que la persona pidió ya está hecho.
func TestEliminarNoDependeDeLaLimpieza(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	viejo, nuevo := m.borrador(t, "", mensaje("viejo", 0)), m.borrador(t, "", mensaje("nuevo", 0))
	b.fake.NoErase = true
	if err := m.Delete(t.Context(), viejo); err != nil {
		t.Fatal(err)
	}
	b.fake.NoErase = false
	veces := 0
	m.paso.alBorrar = func() {
		veces++
		if veces > 1 {
			b.fake.LegalHold = true
		}
	}
	if err := m.Delete(t.Context(), nuevo); err != nil {
		t.Fatal("la limpieza impidió lo que se pidió:", err)
	}
	if veces != 2 {
		t.Fatalf("no se intentó limpiar: %d borrados", veces)
	}
	b.seFue(t, "message/"+nuevo, "mime/"+nuevo)
}

// En retención legal, con una copia en curso o si la bóveda no para de cambiar no se borra
// nada: el mensaje sigue donde estaba, entero, y se dice.
func TestEliminarSiNoSePuedeNoTocaNada(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("intacto", 0))
	segundo := b.otro(t).abrir(t)
	cambios := 0
	for nombre, caso := range map[string]struct {
		poner, quitar func()
		es            func(error) bool
	}{
		"retención legal": {func() { b.fake.LegalHold = true }, func() { b.fake.LegalHold = false }, func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultLegalHold) }},
		"copia en curso": {func() {
			b.fake.Copy = &api.PQVaultCopy{ID: "copia", Active: true, ExpiresAt: time.Now().Add(time.Hour)}
		}, func() { b.fake.Copy = nil }, func(err error) bool { return api.IsPQVaultCode(err, api.CodePQVaultCopyInProgress) }},
		"la bóveda cambia siempre": {func() {
			m.paso.alBorrar = func() {
				cambios++
				if err := segundo.SetSignature(t.Context(), fmt.Sprintf("firma %d", cambios)); err != nil {
					t.Error(err)
				}
			}
		}, func() { m.paso.alBorrar = nil }, func(err error) bool { return errors.Is(err, pqvault.ErrChanged) }},
	} {
		t.Run(nombre, func(t *testing.T) {
			antes := len(b.fake.Erases)
			caso.poner()
			err := m.Delete(t.Context(), id)
			hechos, varios := m.DeleteMany(t.Context(), []string{id, "retenido"})
			caso.quitar()
			if !caso.es(err) || !caso.es(varios) || hechos != 0 {
				t.Fatalf("no lo dijo: %v / %v (%d hechos)", err, varios, hechos)
			}
			if len(b.fake.Erases) != antes {
				t.Error("se borró algo")
			}
			b.sigue(t, "message/"+id, "mime/"+id, "message/retenido", "mime/retenido")
			m.quedan(t, id, "retenido")
			if !bytes.Equal(m.mime(t, id), mensaje("intacto", 0)) {
				t.Error("el mensaje no abre entero")
			}
		})
	}
	if cambios != 6 {
		t.Errorf("se decidió %d veces y tenían que ser tres por petición", cambios)
	}
}

// Otro dispositivo cambia el mensaje, o entra correo nuevo, justo cuando este va a borrar:
// se vuelve a decidir con lo que hay, y lo nuevo se queda.
func TestEliminarMientrasOtroCambiaOEntraCorreo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("a-eliminar", 0))
	segundo := b.otro(t).abrir(t)
	epoch := b.correo.estado.Epoch
	plan, _ := b.correo.vigente(epoch)
	llegado := mensaje("nuevo", 200<<10)
	m.paso.alBorrar = func() {
		m.paso.alBorrar = nil
		if err := segundo.SetFlagMany(t.Context(), []string{id}, api.MailFlagFlagged, true); err != nil {
			t.Error("el otro no pudo marcarlo:", err)
		}
		b.correo.entregar(t, plan, "entrega", llegado)
		if err := segundo.recibir(t); err != nil {
			t.Error("el otro no pudo recibir:", err)
		}
	}
	if err := m.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/"+id, "mime/"+id)
	for nombre, buzon := range map[string]*buzon{"el que lo eliminó": m, "el que lo marcó": segundo, "otro más": b.otro(t).abrir(t)} {
		t.Run(nombre, func(t *testing.T) {
			buzon.quedan(t, "msg_entrega", "retenido")
			if !bytes.Equal(buzon.mime(t, "msg_entrega"), llegado) {
				t.Error("el correo que entró no abre entero")
			}
		})
	}
}

// Lo que otro publica antes de que se lea la versión tiene que estar en el catálogo con el
// que se decide: el servidor ya no lo rechazaría.
func TestEliminarDecideConUnCatalogoPosteriorALaVersion(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("a-eliminar", 0))
	segundo := b.otro(t).abrir(t)
	m.paso.alPreguntar = func() { segundo.borrador(t, id, mensaje("escrito-a-la-vez", 0)) }
	if err := m.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if n := len(b.fake.Erases); n != 1 {
		t.Errorf("%d peticiones: no se decidió con lo último y lo tuvo que recoger la limpieza", n)
	}
	b.seFue(t, "message/"+id, "mime/"+id)
}

// Al revés: este dispositivo está guardando un cambio cuando otro elimina el mensaje.
// «Eliminado» gana en los dos, el buzón se sigue abriendo y el siguiente borrado se lleva
// lo que el cambio dejó en el servidor.
func TestEliminadoGanaAUnCambioQueLlegaDespues(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id, otro := m.borrador(t, "", mensaje("disputado", 0)), m.borrador(t, "", mensaje("otro", 0))
	segundo := b.otro(t).abrir(t)
	eliminar := func() {
		if err := segundo.Delete(t.Context(), id); err != nil {
			t.Error(err)
		}
	}
	m.paso.alEscribir = eliminar
	if err := m.SetFlagMany(t.Context(), []string{id}, api.MailFlagFlagged, true); !errors.Is(err, privateMail.ErrNotFound) {
		t.Error("el cambio de lo eliminado no dice que no está:", err)
	}
	m.quedan(t, otro, "retenido")
	segundo.quedan(t, otro, "retenido")
	// Guardarlo otra vez a propósito sí lo devuelve, y lo que quedó suelto no estorba.
	segundo.borrador(t, id, mensaje("a-proposito", 0))
	segundo.quedan(t, id, otro, "retenido")
	if err := segundo.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	tercero := b.otro(t).abrir(t)
	tercero.quedan(t, otro, "retenido")
	if err := tercero.Delete(t.Context(), otro); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/"+id, "mime/"+id, "message/"+otro, "mime/"+otro)
	m.quedan(t, "retenido")
}

// La respuesta del borrado se pierde: se mira el catálogo y no se repite a ciegas.
func TestEliminarConLaRespuestaPerdida(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("perdido", 0))
	b.fake.LoseErase = true
	if err := m.Delete(t.Context(), id); err != nil {
		t.Fatal("se borró y dice que no:", err)
	}
	if len(b.fake.Erases) != 1 {
		t.Errorf("%d peticiones de borrado", len(b.fake.Erases))
	}
	b.seFue(t, "message/"+id, "mime/"+id)
	m.quedan(t, "retenido")
}

// La entrega ya estaba guardada y su recibo se perdió. Si la persona elimina el mensaje
// antes de que se repita, el recibo se da igual y el mensaje no vuelve a aparecer.
func TestUnaEntregaEliminadaAntesDeSuReciboNoVuelve(t *testing.T) {
	t.Parallel()
	for _, caso := range []string{"en este dispositivo", "en otro dispositivo"} {
		t.Run(caso, func(t *testing.T) {
			b := conCarpetas(t)
			m := b.abrir(t)
			plan, _ := b.correo.vigente(b.correo.estado.Epoch)
			b.correo.entregar(t, plan, "entrega", mensaje("fugaz", 0))
			b.correo.perderRecibo = true
			if err := m.recibir(t); err == nil {
				t.Fatal("la prueba no perdió el recibo")
			}
			m.quedan(t, "msg_entrega", "retenido")
			quien := m
			if caso == "en otro dispositivo" {
				quien = b.otro(t).abrir(t)
			}
			if err := quien.Delete(t.Context(), "msg_entrega"); err != nil {
				t.Fatal(err)
			}
			if err := m.recibir(t); err != nil {
				t.Fatal("la entrega ya no termina:", err)
			}
			if b.correo.tarea("entrega").recibo == nil {
				t.Error("el servidor se quedó sin recibo")
			}
			b.seFue(t, "message/msg_entrega", "mime/msg_entrega")
			m.quedan(t, "retenido")
			b.otro(t).abrir(t).quedan(t, "retenido")
		})
	}
}

// Un enviado se lleva también el trabajo de su envío. Uno que aún no ha salido no pierde lo
// que se va a enviar: se va cuando termina.
func TestEliminarUnEnviado(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	b.correo.envios = &relevo{acepta: true, recibos: map[string]model.SubmissionReceipt{}}
	m := b.abrir(t)
	enviar := func(asunto string, cuando time.Time) api.MailOutgoingAttempt {
		t.Helper()
		attempt, err := m.PrepareOutbound(t.Context(), api.MailOutgoing{Operation: uuid.NewString(), From: "persona@example.test", Recipients: []string{"alguien@example.test"}, MIME: mensaje(asunto, 0), Consent: model.SMTPConsent, ReleaseAt: cuando})
		if err != nil {
			t.Fatal(err)
		}
		status, err := m.CommitOutbound(t.Context(), attempt)
		if err != nil || status.Queued == status.Receipt.Accepted() {
			t.Fatalf("%s no salió ni quedó programado: %+v %v", asunto, status, err)
		}
		return attempt
	}
	ya, luego := enviar("ya", time.Time{}), enviar("luego", time.Now().Add(time.Hour))
	enviado, programado := api.MailOutboundMessageID(ya.Operation), api.MailOutboundMessageID(luego.Operation)
	if hechos, err := m.DeleteMany(t.Context(), []string{enviado, programado}); hechos != 2 || err != nil {
		t.Fatal(hechos, err)
	}
	b.seFue(t, "message/"+enviado, "mime/"+enviado, "outbound/"+ya.Operation, "message/"+programado)
	b.sigue(t, "mime/"+programado, "outbound/"+luego.Operation)
	if err := m.CancelPrivateOutbound(t.Context(), luego); err != nil {
		t.Fatal("el envío del mensaje eliminado no se puede acabar:", err)
	}
	if _, err := m.DeleteMany(t.Context(), []string{"retenido"}); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "mime/"+programado, "outbound/"+luego.Operation)
	m.quedan(t)
	enviar("despues", time.Time{})
}

// Guardar un borrador que otro dispositivo eliminó no lo resucita a medias: dice que no
// está. La revisión que estaba preparada se suelta y no se queda como trabajo pendiente.
func TestGuardarUnBorradorEliminadoEnOtroDispositivo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("editado", 0))
	revision := api.MailDraftRevision{Editor: uuid.NewString(), Revision: uuid.NewString(), ID: id, From: "persona@example.test", MIME: mensaje("editado-2", 0)}
	attempt, err := m.PrepareDraftRevision(t.Context(), revision)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.otro(t).abrir(t).Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := m.CommitDraftRevision(t.Context(), attempt); !errors.Is(err, privateMail.ErrNotFound) {
		t.Fatal("se guardó encima de lo eliminado:", err)
	}
	if pendientes, err := m.PendingDraftRevisions(t.Context()); err != nil || len(pendientes) != 0 {
		t.Error("queda como trabajo pendiente:", pendientes, err)
	}
	m.quedan(t, "retenido")
	b.otro(t).abrir(t).quedan(t, "retenido")

	// El redactor sigue abierto con lo escrito: guardar otra vez lo mismo sí lo guarda, y
	// la limpieza de lo eliminado no se lo lleva.
	if attempt, err = m.PrepareDraftRevision(t.Context(), revision); err != nil {
		t.Fatal(err)
	}
	limpiador, limpio := b.otro(t).abrir(t), false
	m.paso.alEscribir = func() { // el MIME; el mensaje es la siguiente
		m.paso.alEscribir = func() {
			limpio = true
			if err := limpiador.Delete(t.Context(), "retenido"); err != nil {
				t.Error(err)
			}
		}
	}
	guardado, err := m.CommitDraftRevision(t.Context(), attempt)
	if !limpio {
		t.Fatal("la prueba no limpió entre el MIME y su mensaje")
	}
	if err != nil {
		t.Fatal("lo escrito ya no se puede guardar:", err)
	}
	segundo := b.otro(t).abrir(t)
	otro := segundo.borrador(t, "", mensaje("otro", 0))
	if err := segundo.Delete(t.Context(), otro); err != nil {
		t.Fatal(err)
	}
	for _, buzon := range []*buzon{m, segundo} {
		buzon.quedan(t, guardado.ID)
		if !bytes.Equal(buzon.mime(t, guardado.ID), mensaje("editado-2", 0)) {
			t.Error("el borrador vuelto a guardar no abre entero")
		}
	}
	if err := m.Delete(t.Context(), guardado.ID); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "message/"+guardado.ID, "mime/"+guardado.ID)
}

// Un borrador eliminado cuyo contenido no se llegó a borrar se guarda otra vez justo cuando
// otro dispositivo limpia lo suyo: no queda un mensaje sin contenido. Se dice, y a la
// siguiente se guarda entero.
func TestGuardarUnBorradorMientrasSeLimpia(t *testing.T) {
	t.Parallel()
	for _, caso := range []string{"antes de publicar el mensaje", "nada más publicar su MIME"} {
		t.Run(caso, func(t *testing.T) {
			b := conCarpetas(t)
			m := b.abrir(t)
			id := m.borrador(t, "", mensaje("eliminado-a-medias", 0))
			limpiador := b.otro(t).abrir(t)
			limpiar := func() {
				if err := limpiador.Delete(t.Context(), "retenido"); err != nil {
					t.Error(err)
				}
			}
			trasElMIME := caso == "nada más publicar su MIME"
			b.fake.NoErase = !trasElMIME // una versión anterior: solo la marca
			m.paso.recortar = func(o pqvault.EraseObject) bool { return !bytes.Contains(o.Metadata, []byte(`"message"`)) }
			if err := m.Delete(t.Context(), id); err != nil {
				t.Fatal(err)
			}
			b.fake.NoErase, m.paso.recortar = false, nil
			if trasElMIME {
				m.paso.trasEscribir = limpiar
			} else {
				m.paso.alEscribir = func() { m.paso.alEscribir = limpiar }
			}
			editor := uuid.NewString()
			guardar := func() error {
				attempt, err := m.PrepareDraftRevision(t.Context(), api.MailDraftRevision{Editor: editor, Revision: uuid.NewString(), ID: id, From: "persona@example.test", MIME: mensaje("otra-vez", 0)})
				if err != nil {
					t.Fatal(err)
				}
				_, err = m.CommitDraftRevision(t.Context(), attempt)
				return err
			}
			if err := guardar(); !errors.Is(err, privateMail.ErrNotFound) {
				t.Error("se dio por guardado un borrador sin contenido:", err)
			}
			m.quedan(t)
			if err := guardar(); err != nil {
				t.Fatal(err)
			}
			otro := b.otro(t).abrir(t)
			for _, buzon := range []*buzon{m, otro} {
				buzon.quedan(t, id)
				if !bytes.Equal(buzon.mime(t, id), mensaje("otra-vez", 0)) {
					t.Error("el borrador no abre entero")
				}
			}
			// Y otro dispositivo, que nunca vio lo eliminado, sigue escribiéndolo.
			attempt, err := otro.PrepareDraftRevision(t.Context(), api.MailDraftRevision{Editor: uuid.NewString(), Revision: uuid.NewString(), ID: id, From: "persona@example.test", MIME: mensaje("desde-otro", 0)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := otro.CommitDraftRevision(t.Context(), attempt); err != nil {
				t.Fatal("otro dispositivo no puede seguir el borrador:", err)
			}
			otro.quedan(t, id)
		})
	}
}

// Lo escrito llegó a la vez que otro dispositivo eliminaba el borrador, y además se perdió la
// respuesta. Al repetirlo no se da por guardado algo que no está a la vista.
func TestRepetirUnGuardadoDeUnBorradorEliminado(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("primero", 0))
	segundo := b.otro(t).abrir(t)
	attempt, err := m.PrepareDraftRevision(t.Context(), api.MailDraftRevision{Editor: uuid.NewString(), Revision: uuid.NewString(), ID: id, From: "persona@example.test", MIME: mensaje("cambiado", 0)})
	if err != nil {
		t.Fatal(err)
	}
	m.paso.alEscribir = func() { // el MIME; el mensaje es la siguiente
		m.paso.alEscribir = func() {
			if err := segundo.Delete(t.Context(), id); err != nil {
				t.Error(err)
			}
			m.paso.perder = true
		}
	}
	if _, err := m.CommitDraftRevision(t.Context(), attempt); err == nil || errors.Is(err, privateMail.ErrNotFound) {
		t.Fatal("la prueba no perdió la respuesta:", err)
	}
	for vez := range 2 { // la segunda, ya sin su captura
		if _, err := m.CommitDraftRevision(t.Context(), attempt); !errors.Is(err, privateMail.ErrNotFound) {
			t.Errorf("repetición %d: se dio por guardado un borrador que no se ve: %v", vez+1, err)
		}
	}
	m.quedan(t, "retenido")
}

// Marcar un mensaje en un dispositivo mientras otro le pone una etiqueta: valen las dos, el
// buzón abre —también en un dispositivo nuevo— y el mensaje se puede eliminar.
//
// VISTO EN ROJO (2026-12-24), sin unirCambios: «el buzón no abre: mail: concurrent private
// revisions require resolution», y DeleteMany no eliminaba nada.
func TestDosEdicionesALaVezNoCierranElBuzon(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("disputado", 0))
	segundo := b.otro(t).abrir(t)
	m.paso.alEscribir = func() {
		if err := segundo.SetFlagMany(t.Context(), []string{id}, "otra", true); err != nil {
			t.Error(err)
		}
	}
	if err := m.SetFlagMany(t.Context(), []string{id}, api.MailFlagFlagged, true); err != nil {
		t.Fatal(err)
	}
	for nombre, dispositivo := range func(yield func(string, *buzon) bool) {
		// El nuevo se abre después: abrir ya une, y taparía lo que ven los otros.
		_ = yield("el primero", m) && yield("el segundo", segundo) && yield("uno nuevo", b.otro(t).abrir(t))
	} {
		if _, err := dispositivo.Mailboxes(t.Context()); err != nil {
			t.Fatalf("%s: el buzón no abre: %v", nombre, err)
		}
		mensajes, _, err := dispositivo.Messages(t.Context(), "drafts", "", 50)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(mensajes, func(v api.MailMessage) bool { return v.ID == id })
		if i < 0 || !mensajes[i].Has("otra") || !mensajes[i].Has(api.MailFlagFlagged) {
			t.Fatalf("%s: se perdió uno de los dos cambios: %+v", nombre, mensajes)
		}
	}
	if hechos, err := m.DeleteMany(t.Context(), []string{id}); hechos != 1 || err != nil {
		t.Fatalf("no se pudo eliminar: %d, %v", hechos, err)
	}
}

// Una carpeta vacía deja de estarlo mientras se elimina: se queda, con lo que entró.
func TestEliminarUnaCarpetaEnLaQueEntraAlgo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("movido", 0))
	carpeta, err := m.CreateMailbox(t.Context(), "Vacía")
	if err != nil {
		t.Fatal(err)
	}
	segundo := b.otro(t).abrir(t)
	m.paso.alPreguntar = func() {
		if err := segundo.MoveMany(t.Context(), []string{id}, carpeta.ID); err != nil {
			t.Error(err)
		}
	}
	if rechazo, err := m.DeleteMailbox(t.Context(), carpeta.ID); err != nil || rechazo != "mailboxHasEmail" || len(b.fake.Erases) != 0 {
		t.Fatalf("eliminó una carpeta con algo dentro: %q, %v", rechazo, err)
	}
	m.quedan(t, id, "retenido")
}

// Etiquetas, carpetas, reglas y plantillas también se eliminan del todo. La fila de la que
// se importó una regla se queda: las apps publicadas la leen en cada apertura.
func TestEliminarEtiquetasCarpetasReglasYPlantillas(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	m := b.abrir(t)
	etiqueta, err := m.CreateLabel(t.Context(), "Etiqueta", "red")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.UpdateLabel(t.Context(), etiqueta.ID, "Otro nombre", "red"); err != nil {
		t.Fatal(err)
	}
	carpeta, err := m.CreateMailbox(t.Context(), "Carpeta")
	if err != nil {
		t.Fatal(err)
	}
	regla, err := m.CreateFilter(t.Context(), api.MailFilter{Name: "Regla", MatchFrom: "fuera@example.org", MarkRead: true})
	if err != nil {
		t.Fatal(err)
	}
	plantilla, err := m.SaveTemplate(t.Context(), "", "Secreta", "texto que se elimina")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.SaveTemplate(t.Context(), "", "Se queda", "texto que se queda"); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteLabel(t.Context(), etiqueta.ID); err != nil {
		t.Fatal(err)
	}
	if rechazo, err := m.DeleteMailbox(t.Context(), "inbox"); err != nil || rechazo != "forbidden" {
		t.Fatal("se pudo eliminar la Entrada:", rechazo, err)
	}
	if rechazo, err := m.DeleteMailbox(t.Context(), carpeta.ID); err != nil || rechazo != "" {
		t.Fatal(rechazo, err)
	}
	if err := m.DeleteFilter(t.Context(), regla.ID); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteTemplate(t.Context(), plantilla.ID); err != nil {
		t.Fatal(err)
	}
	b.seFue(t, "label/"+etiqueta.ID, "mailbox/"+carpeta.ID, "filter/"+regla.ID)
	if contenidos, _ := b.guardado(t); contenidos["templates/templates"] != 1 || contenidos["mailbox/inbox"] == 0 {
		t.Errorf("la plantilla eliminada sigue en %d versiones guardadas", contenidos["templates/templates"]-1)
	}
	for nombre, buzon := range map[string]*buzon{"este": m, "otro": b.otro(t).abrir(t)} {
		plantillas, err := buzon.Templates(t.Context())
		if err != nil || len(plantillas) != 1 || plantillas[0].Name != "Se queda" {
			t.Errorf("%s: plantillas %+v %v", nombre, plantillas, err)
		}
		if etiquetas, err := buzon.Labels(t.Context()); err != nil || len(etiquetas) != 0 {
			t.Errorf("%s: etiquetas %+v %v", nombre, etiquetas, err)
		}
		if reglas, err := buzon.Filters(t.Context()); err != nil || len(reglas) != 0 {
			t.Errorf("%s: reglas %+v %v", nombre, reglas, err)
		}
		if _, err := buzon.SaveTemplate(t.Context(), "", "Desde "+nombre, "nueva"); err != nil {
			t.Errorf("%s: no se guarda otra plantilla: %v", nombre, err)
		}
		if err := buzon.DeleteTemplate(t.Context(), plantilla.ID); err == nil {
			t.Errorf("%s: se eliminó dos veces la misma", nombre)
		}
		// La que se acaba de crear sobra para la vuelta siguiente.
		for _, una := range must(buzon.Templates(t.Context()))(t) {
			if una.Name != "Se queda" {
				if err := buzon.DeleteTemplate(t.Context(), una.ID); err != nil {
					t.Error(err)
				}
			}
		}
	}
}

func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

// Lo eliminado se olvida también en el dispositivo: ni el diario ni la memoria guardan su
// asunto.
func TestLoEliminadoSeOlvidaEnElDispositivo(t *testing.T) {
	t.Parallel()
	b := conCarpetas(t)
	b.correo.ponerPelado("pelado", mensaje("asunto-que-se-olvida", 0))
	m := b.abrir(t)
	id := m.borrador(t, "", mensaje("otro-que-se-olvida", 0))
	m.paso.perder = true
	if err := m.SetFlagMany(t.Context(), []string{id}, api.MailFlagFlagged, true); err == nil {
		t.Fatal("la prueba no perdió la respuesta")
	}
	m.paso.sinRed = true
	if err := m.SetFlagMany(t.Context(), []string{"pelado"}, api.MailFlagFlagged, true); err == nil {
		t.Fatal("la prueba no se quedó sin red")
	}
	m.quedan(t, id, "pelado", "retenido")
	dueno := ambito.Tenant + "\x00" + ambito.Subject + "\x00" + ambito.Product
	diario := func(espacios ...string) (filas int) {
		for _, espacio := range espacios {
			lista, err := b.diario.List(dueno, espacio)
			if err != nil {
				t.Fatal(err)
			}
			for _, fila := range lista {
				if strings.Contains(string(fila.Value), id) || strings.Contains(string(fila.Value), `"id":"pelado"`) || strings.Contains(string(fila.Value), "que-se-olvida") {
					filas++
				}
			}
		}
		return filas
	}
	if diario(storage.MailWriteHistoryNamespace) == 0 || diario("mail-private-sobres-v1") == 0 || diario("mail-private-writes-v1") == 0 {
		t.Fatal("la prueba no mira donde el dispositivo lo recuerda")
	}
	if hechos, err := m.DeleteMany(t.Context(), []string{id, "pelado"}); hechos != 2 || err != nil {
		t.Fatal(hechos, err)
	}
	if filas := diario("mail-private-writes-v1", storage.MailWriteHistoryNamespace, "mail-private-ingest-v1", "mail-private-sobres-v1", storage.PendingUploadsNamespace); filas != 0 {
		t.Errorf("el diario del dispositivo guarda %d filas de lo eliminado", filas)
	}
	b.otro(t).abrir(t).quedan(t, "retenido")
	m.quedan(t, "retenido")
}
