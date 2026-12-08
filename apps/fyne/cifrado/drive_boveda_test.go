// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/internal/nativestoragetest"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

// Desde el 2026-12-06 el Drive de las apps nativas va siempre por la bóveda: ni
// lo pendiente en Matrix ni una copia de Matrix a medias la mandan allí.
//
// VISTO EN ROJO (2026-12-06): con ElegirAlmacenDrive devolviendo 0 (lo que era «sin
// decidir»), «eligió 0, no la bóveda».
func TestElegirAlmacenDrive(t *testing.T) {
	if got := ElegirAlmacenDrive(); got != DriveEnBoveda {
		t.Fatalf("eligió %d, no la bóveda", got)
	}
}

var scopeDriveBoveda = storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}

const duenoDriveBoveda = "acme\x00alice\x00drive"

// bancoDriveBoveda: la sesión de la app de verdad (testigo, arrendamiento y HTTP),
// el servidor falso de la bóveda y dos diarios en directorios distintos, el de
// Matrix y el de la bóveda.
type bancoDriveBoveda struct {
	fake           *pqvaulttest.Fake
	gateway        *api.Drive
	account        *api.Account
	fabrica        FabricaBoveda
	ctx            context.Context
	matrix, boveda *offline.Store
}

func nuevoBancoDriveBoveda(t *testing.T) *bancoDriveBoveda {
	t.Helper()
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	ctx := session.WithAuthorizationIntent(t.Context())
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	t.Setenv("HOME", configDir)
	ports, err := nativestoragetest.NewSessionPorts(ctx, session, "sesion-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", func(offline.PrivateWork, auth.TestigoTrabajo) (func(), error) { return func() {}, nil })
	if err != nil {
		t.Fatal(err)
	}
	factory := Factory[*factoryDevice]{Product: "drive", CaptureWork: ports.CaptureWork, RegisterWork: ports.RegisterWork, CurrentIdentity: ports.CurrentIdentity, BindHTTP: ports.BindHTTP}
	b := &bancoDriveBoveda{ctx: ctx}
	b.matrix, err = offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	b.boveda, err = offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	b.fake, b.gateway, b.account = pqvaulttest.New(t, scopeDriveBoveda)
	b.fabrica = FabricaBoveda{
		Capturar: factory.Capture,
		Diario: func(ctx context.Context, witness auth.TestigoTrabajo) (*offline.Store, error) {
			if err := witness.Validar(); err != nil {
				return nil, err
			}
			return b.boveda, ctx.Err()
		},
	}
	return b
}

func (b *bancoDriveBoveda) abrirBoveda(t *testing.T) *pqvault.Vault {
	t.Helper()
	vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scopeDriveBoveda, Server: b.gateway, Registry: b.account, UnlockKey: claveBoveda(9)})
	if err != nil {
		t.Fatal(err)
	}
	return vault
}

// Un fichero va y vuelve por la bóveda con los recursos de la app: cifrado en el
// servidor, su intención en el diario de la bóveda y nunca en el de Matrix.
func TestVaultResourcesRoundTripFileWithTheirOwnJournal(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	recursos, err := b.fabrica.Abrir(b.ctx, b.abrirBoveda(t))
	if err != nil {
		t.Fatal(err)
	}
	defer recursos.Close()
	if recursos.Journal != b.boveda || recursos.PrivateStorageScope() != scopeDriveBoveda {
		t.Fatal("los recursos no llevan el diario de la bóveda o su cuenta")
	}
	ctx := recursos.Context()
	data := bytes.Repeat([]byte("informe cifrado "), 512)
	request := storage.FileRequest{ObjectID: "file_1", RevisionID: "rev_1", SizeBytes: int64(len(data)), Metadata: []byte(`{"name":"informe.txt"}`)}
	ref, err := recursos.Store.UploadStorageFileAt(ctx, b.gateway, recursos.Journal, "job_1", recursos.Store.PublicationTarget(), request, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, blob := range b.fake.Blobs.Data {
		if bytes.Contains(blob, []byte("informe cifrado")) {
			t.Fatal("el servidor ve el fichero en claro")
		}
	}
	var out bytes.Buffer
	if _, err := recursos.Store.DownloadStorageFile(ctx, b.gateway, ref, "file_1", "rev_1", &out); err != nil || !bytes.Equal(out.Bytes(), data) {
		t.Fatal("el fichero no vuelve igual", err)
	}
	if n, _ := b.boveda.CountOwner(duenoDriveBoveda, storage.PendingUploadsNamespace); n != 1 {
		t.Fatal("la subida sin confirmar no quedó en el diario de la bóveda", n)
	}
	if n, _ := b.matrix.CountOwner(duenoDriveBoveda, storage.PendingUploadsNamespace); n != 0 {
		t.Fatal("la subida de la bóveda tocó el diario de Matrix", n)
	}
	if err := recursos.Revalidate(ctx); err != nil {
		t.Fatal(err)
	}
	recursos.Close()
	if err := recursos.Check(ctx); !errors.Is(err, pqvault.ErrClosed) {
		t.Fatal("una bóveda cerrada sigue dando servicio", err)
	}
}

// La fábrica no se queda una bóveda de otra cuenta ni la deja abierta si falla.
func TestVaultFactoryRejectsForeignVaultAndClosesIt(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	otra := storage.Scope{Tenant: "acme", Subject: "bob", Product: "drive"}
	_, gateway, account := pqvaulttest.New(t, otra)
	ajena, err := pqvault.Open(t.Context(), pqvault.Config{Scope: otra, Server: gateway, Registry: account, UnlockKey: claveBoveda(4)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.fabrica.Abrir(b.ctx, ajena); !errors.Is(err, ErrPrivateResources) {
		t.Fatal("se aceptó la bóveda de otra cuenta", err)
	}
	if !ajena.Closed() {
		t.Fatal("la bóveda rechazada quedó abierta")
	}
	b.fabrica.Diario = func(context.Context, auth.TestigoTrabajo) (*offline.Store, error) {
		return nil, offline.ErrEncryptedStore
	}
	propia := b.abrirBoveda(t)
	if _, err := b.fabrica.Abrir(b.ctx, propia); err == nil || !propia.Closed() {
		t.Fatal("sin diario de la bóveda no se abre nada, y la bóveda se cierra", err)
	}
}

// Antes de vaciar la bóveda de Drive se suelta la fuente del servidor: con una
// reautenticación (misma cuenta) se reintenta una vez; con otra cuenta tras entrar, no
// se suelta nada; con la época cambiada, tampoco, ni se repite.
//
// VISTO EN ROJO (2026-12-06): repitiendo tras api.ErrFuenteCambiada, «época cambiada:
// no repite» daba «error <nil>, quería api: la fuente del servidor ha cambiado».
func TestSoltarFuenteAntesDeVaciar(t *testing.T) {
	falla := errors.New("sin red")
	casos := []struct {
		nombre   string
		errores  []error
		misma    bool
		entrar   error
		llamadas int
		entradas int
		quiere   error
	}{
		{nombre: "suelta", errores: []error{nil}, llamadas: 1},
		{nombre: "reautentica", errores: []error{api.ErrReautenticacion, nil}, misma: true, llamadas: 2, entradas: 1},
		{nombre: "otra cuenta", errores: []error{api.ErrReautenticacion}, llamadas: 1, entradas: 1, quiere: auth.ErrAuthorizationChanged},
		{nombre: "no entra", errores: []error{api.ErrReautenticacion}, entrar: falla, llamadas: 1, entradas: 1, quiere: falla},
		{nombre: "época cambiada: no repite", errores: []error{api.ErrFuenteCambiada, nil}, llamadas: 1, quiere: api.ErrFuenteCambiada},
		{nombre: "falla", errores: []error{falla}, llamadas: 1, quiere: falla},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			llamadas, entradas := 0, 0
			err := soltarFuenteAntesDeVaciar(t.Context(), func(context.Context) error {
				llamadas++
				return c.errores[llamadas-1]
			}, func(context.Context) error {
				entradas++
				return c.entrar
			}, func() bool { return c.misma })
			if !errors.Is(err, c.quiere) && (err != nil || c.quiere != nil) {
				t.Fatalf("error %v, quería %v", err, c.quiere)
			}
			if llamadas != c.llamadas || entradas != c.entradas {
				t.Fatalf("soltó %d veces y entró %d", llamadas, entradas)
			}
		})
	}
}

// estadoDriveFalso es lo que fuenteDriveRetenida pregunta al servidor de Drive.
type estadoDriveFalso struct {
	estado    storage.LegacyMigrationState
	errEstado error
	llaves    api.PQVaultState
	errLlaves error
}

func (e *estadoDriveFalso) PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error) {
	return e.estado, e.errEstado
}

func (e *estadoDriveFalso) PQVaultKeys(context.Context, storage.Scope) (api.PQVaultState, error) {
	return e.llaves, e.errLlaves
}

const epocaDrive = "0f8fad5b-d9cb-469f-a165-70867728950e"

// fuenteDrive es el estado de la fuente de Drive en `modo`, con su época si la tiene.
func fuenteDrive(modo string) storage.LegacyMigrationState {
	if modo == FuenteLegacy {
		return storage.LegacyMigrationState{Scope: scopeDriveBoveda, Mode: modo}
	}
	empezo := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	return storage.LegacyMigrationState{Scope: scopeDriveBoveda, Mode: modo, Epoch: epocaDrive, StartedAt: &empezo}
}

// La fuente retenida de Drive, caso por caso. Con la fuente fuera de `legacy` decide
// la bóveda (la decisión de Initialize), y la marca de una copia de Matrix no gana a
// su recibo: soltar vaciaría un Drive completo. Con la fuente en `legacy`, solo la
// marca la retiene. Ninguna rama pide una clave.
//
// VISTO EN ROJO (2026-12-06): con la marca ganando en cualquier modo (lo que hacía el
// primer borrador), «congelada con su recibo, aunque quede la marca» daba
// «= "frozen", <nil>; quería "", <nil>». Sin mirar la marca en `legacy`, «legacy con
// la marca de una copia de Matrix» daba «= "", <nil>; quería "legacy", <nil>».
// Devolviendo la época vacía, «congelada por otro» daba «enseña la época "";
// quería "0f8fad5b-d9cb-469f-a165-70867728950e"».
func TestFuenteDriveRetenida(t *testing.T) {
	falla := errors.New("sin red")
	marca := &api.PQVaultCopy{ID: "copia", Kind: api.PQVaultCopyKind}
	otra := &api.PQVaultCopy{ID: "otra", Kind: "otra-cosa"}
	construyendo := fuenteDrive("frozen")
	construyendo.Mode = FuenteConstruyendose
	casos := []struct {
		nombre    string
		servidor  estadoDriveFalso
		retenida  bool
		errBoveda error
		quiero    string
		falla     error
		pregunta  bool
	}{
		{nombre: "legacy sin marca: la importa como la web", servidor: estadoDriveFalso{estado: fuenteDrive("legacy")}},
		{nombre: "legacy con la marca de una copia de Matrix", servidor: estadoDriveFalso{estado: fuenteDrive("legacy"), llaves: api.PQVaultState{Copy: marca}}, quiero: "legacy"},
		{nombre: "legacy con una marca que no es de Matrix", servidor: estadoDriveFalso{estado: fuenteDrive("legacy"), llaves: api.PQVaultState{Copy: otra}}},
		{nombre: "congelada por otro", servidor: estadoDriveFalso{estado: fuenteDrive("frozen")}, retenida: true, quiero: "frozen", pregunta: true},
		{nombre: "privada por otro", servidor: estadoDriveFalso{estado: fuenteDrive("private")}, retenida: true, quiero: "private", pregunta: true},
		{nombre: "congelada con su recibo, aunque quede la marca", servidor: estadoDriveFalso{estado: fuenteDrive("frozen"), llaves: api.PQVaultState{Copy: marca}}, pregunta: true},
		{nombre: "sin saber la fuente", servidor: estadoDriveFalso{errEstado: falla}, falla: falla},
		{nombre: "una fuente que no vale", servidor: estadoDriveFalso{estado: construyendo}, falla: privateDrive.ErrSource},
		{nombre: "sin saber si hay marca", servidor: estadoDriveFalso{estado: fuenteDrive("legacy"), errLlaves: falla}, falla: falla},
		{nombre: "sin saber qué dice la bóveda", servidor: estadoDriveFalso{estado: fuenteDrive("frozen")}, errBoveda: falla, falla: falla, pregunta: true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			preguntada := false
			modo, epoca, err := fuenteDriveRetenida(t.Context(), &c.servidor, scopeDriveBoveda, func(context.Context) (bool, error) {
				preguntada = true
				return c.retenida, c.errBoveda
			})
			if modo != c.quiero || !errors.Is(err, c.falla) {
				t.Fatalf("= %q, %v; quería %q, %v", modo, err, c.quiero, c.falla)
			}
			// La época que enseña es la que soltará Soltar (soltarVista).
			if quiere := c.servidor.estado.Epoch; modo != "" && epoca != quiere || modo == "" && epoca != "" {
				t.Fatalf("enseña la época %q; quería %q", epoca, quiere)
			}
			if preguntada != c.pregunta {
				t.Fatalf("preguntó a la bóveda: %v", preguntada)
			}
		})
	}
}

// Antes de vaciar, el Drive suelta la época que había al confirmar, y la repite tal cual
// al volver de identificarse otra vez: el servidor la compara en el mismo paso que suelta.
// Antes leía la época en cada intento y, tras identificarse (minutos), soltaba la de ese
// momento, que podía haber empezado otro dispositivo. Y antes de cada intento mira que la
// bóveda siga como se vio: si alguien escribió en ella, no suelta nada (soltar es
// irreversible, y el vaciado de detrás se negaría). Ya en `legacy`, nada que soltar.
//
// VISTO EN ROJO (2026-12-06): leyendo la época en cada intento, «otra época al volver
// de identificarse» daba «= <nil>, soltó [0f8fad5b-d9cb-469f-a165-70867728950e
// 6ba7b810-9dad-41d1-80b4-00c04fd430c8]; quería <nil>, [0f8fad5b-d9cb-469f-a165-70867728950e
// 0f8fad5b-d9cb-469f-a165-70867728950e]». Sin mirar la bóveda, «la bóveda cambió: no
// suelta» daba «= <nil>, soltó [0f8fad5b-d9cb-469f-a165-70867728950e]; quería pqvault:
// la bóveda cambió desde que se vio; no se vació, []», y «la bóveda cambió al volver de
// identificarse», «= <nil>, soltó [0f8fad5b-d9cb-469f-a165-70867728950e
// 0f8fad5b-d9cb-469f-a165-70867728950e]; quería pqvault: la bóveda cambió desde que se
// vio; no se vació, [0f8fad5b-d9cb-469f-a165-70867728950e]».
func TestSoltarAntesDeVaciar(t *testing.T) {
	falla := errors.New("sin red")
	otra := fuenteDrive("private")
	otra.Epoch = "6ba7b810-9dad-41d1-80b4-00c04fd430c8"
	visto := api.PQVaultExpect{VaultID: "!pqv_1:sytue.eu", Version: 7}
	escrita := api.PQVaultState{VaultID: visto.VaultID, Version: visto.Version + 1}
	casos := []struct {
		nombre string
		// antes es el servidor al confirmar; despues, al volver de identificarse.
		antes, despues estadoDriveFalso
		reautentica    bool
		sueltas        []string
		quiere         error
	}{
		{nombre: "la época de al confirmar", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, sueltas: []string{epocaDrive}},
		{nombre: "otra época al volver de identificarse", antes: estadoDriveFalso{estado: fuenteDrive("private")}, despues: estadoDriveFalso{estado: otra}, reautentica: true, sueltas: []string{epocaDrive, epocaDrive}},
		{nombre: "ya en legacy: nada que soltar", antes: estadoDriveFalso{estado: fuenteDrive("legacy")}},
		{nombre: "sin saber la fuente: no suelta", antes: estadoDriveFalso{errEstado: falla}, quiere: falla},
		{nombre: "la bóveda cambió: no suelta", antes: estadoDriveFalso{estado: fuenteDrive("frozen"), llaves: escrita}, quiere: pqvault.ErrChanged},
		{nombre: "la bóveda cambió al volver de identificarse", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, despues: estadoDriveFalso{estado: fuenteDrive("frozen"), llaves: escrita}, reautentica: true, sueltas: []string{epocaDrive}, quiere: pqvault.ErrChanged},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			servidor := c.antes
			if servidor.llaves.VaultID == "" {
				servidor.llaves = api.PQVaultState{VaultID: visto.VaultID, Version: visto.Version}
			}
			if c.despues.llaves.VaultID == "" {
				c.despues.llaves = servidor.llaves
			}
			var sueltas []string
			err := soltarAntesDeVaciar(t.Context(), &servidor, scopeDriveBoveda, visto, func(_ context.Context, epoca string) error {
				sueltas = append(sueltas, epoca)
				if c.reautentica && len(sueltas) == 1 {
					return api.ErrReautenticacion
				}
				return nil
			}, func(context.Context) error {
				// Mientras la persona se identifica, el servidor cambia.
				servidor = c.despues
				return nil
			}, func() bool { return true })
			if !errors.Is(err, c.quiere) || !slices.Equal(sueltas, c.sueltas) {
				t.Fatalf("= %v, soltó %v; quería %v, %v", err, sueltas, c.quiere, c.sueltas)
			}
		})
	}
}

// Soltar la fuente retenida va en orden: el servidor, lo de Matrix de este
// dispositivo y, al final, si quedan restos que vaciar. Si soltar falla no se
// descarta nada: la fuente sigue retenida y lo de Matrix, donde estaba.
//
// VISTO EN ROJO (2026-12-06): olvidando antes de soltar, «soltar falla: no se
// descarta nada» daba «pasos [olvidar soltar], quería [soltar]».
func TestSoltarDriveRetenido(t *testing.T) {
	falla := errors.New("sin red")
	casos := []struct {
		nombre                  string
		soltar, olvidar, restos error
		hayRestos               bool
		pasos                   []string
		vaciar                  bool
		quiere                  error
	}{
		{nombre: "suelta, olvida y vacía los restos", hayRestos: true, pasos: []string{"soltar", "olvidar", "restos"}, vaciar: true},
		{nombre: "sin restos no vacía", pasos: []string{"soltar", "olvidar", "restos"}},
		{nombre: "soltar falla: no se descarta nada", soltar: falla, hayRestos: true, pasos: []string{"soltar"}, quiere: falla},
		{nombre: "olvidar falla: no se abre", olvidar: falla, hayRestos: true, pasos: []string{"soltar", "olvidar"}, quiere: falla},
		{nombre: "sin saber si hay restos: no se abre", restos: falla, pasos: []string{"soltar", "olvidar", "restos"}, quiere: falla},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var pasos []string
			paso := func(nombre string, err error) func(context.Context) error {
				return func(context.Context) error {
					pasos = append(pasos, nombre)
					return err
				}
			}
			vaciar, err := soltarDriveRetenido(t.Context(), paso("soltar", c.soltar), paso("olvidar", c.olvidar), func(context.Context) (bool, error) {
				pasos = append(pasos, "restos")
				return c.hayRestos, c.restos
			})
			if !errors.Is(err, c.quiere) || vaciar != c.vaciar {
				t.Fatalf("= %v, %v; quería %v, %v", vaciar, err, c.vaciar, c.quiere)
			}
			if !slices.Equal(pasos, c.pasos) {
				t.Fatalf("pasos %v, quería %v", pasos, c.pasos)
			}
		})
	}
}

// Olvidar lo de Matrix al soltar borra el diario de Matrix de Drive y, solo si este
// dispositivo tiene un plan de copia de Matrix a la bóveda, esa copia. Su borrado se
// lleva también las subidas pendientes de la bóveda (storage.PendingUploadsNamespace),
// que comparten espacio de nombres con las de Photos, PDF o un adjunto: sin plan,
// ninguna es de la copia, y borrarlas perdía ficheros que la persona había subido.
//
// VISTO EN ROJO (2026-12-06): «sin plan de copia: no toca las subidas» daba «pasos
// [diario copia], quería [diario planes]».
func TestOlvidarMatrixDeDrive(t *testing.T) {
	falla := errors.New("sin disco")
	casos := []struct {
		nombre                string
		planes                int
		diario, contar, copia error
		pasos                 []string
		quiere                error
	}{
		{nombre: "sin plan de copia: no toca las subidas", pasos: []string{"diario", "planes"}},
		{nombre: "con plan de copia: la descarta", planes: 1, pasos: []string{"diario", "planes", "copia"}},
		{nombre: "el diario de Matrix falla: nada más", diario: falla, planes: 1, pasos: []string{"diario"}, quiere: falla},
		{nombre: "sin saber si hay plan: no se borra nada", contar: falla, planes: 1, pasos: []string{"diario", "planes"}, quiere: falla},
		{nombre: "descartar la copia falla", planes: 2, copia: falla, pasos: []string{"diario", "planes", "copia"}, quiere: falla},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var pasos []string
			paso := func(nombre string, err error) func(context.Context) error {
				return func(context.Context) error {
					pasos = append(pasos, nombre)
					return err
				}
			}
			err := olvidarMatrixDeDrive(t.Context(), paso("diario", c.diario), func(context.Context) (int, error) {
				pasos = append(pasos, "planes")
				return c.planes, c.contar
			}, paso("copia", c.copia))
			if !errors.Is(err, c.quiere) {
				t.Fatalf("= %v, quería %v", err, c.quiere)
			}
			if !slices.Equal(pasos, c.pasos) {
				t.Fatalf("pasos %v, quería %v", pasos, c.pasos)
			}
		})
	}
}

// Tras soltar, la importación desde `legacy` solo empieza en una bóveda vacía: una
// marca de copia (aunque haya caducado) o un registro son restos que vaciar.
//
// VISTO EN ROJO (2026-12-06): mirando solo los registros, «la marca de una copia
// caducada no cuenta como restos false <nil>».
func TestRestosEnBoveda(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	if restos, err := restosEnBoveda(t.Context(), b.gateway, scopeDriveBoveda); err != nil || restos {
		t.Fatal("una bóveda que no existe tiene restos", restos, err)
	}
	b.fake.Copy = &api.PQVaultCopy{ID: "copia", Kind: api.PQVaultCopyKind, ExpiresAt: time.Now().Add(-time.Minute)}
	if restos, err := restosEnBoveda(t.Context(), b.gateway, scopeDriveBoveda); err != nil || !restos {
		t.Fatal("la marca de una copia caducada no cuenta como restos", restos, err)
	}
	b.fake.Copy = nil
	vault := b.abrirBoveda(t)
	if _, err := vault.Put(t.Context(), "txn_copia", storage.Record{Version: 1, Scope: scopeDriveBoveda, ObjectID: "obj_copia", RevisionID: "rev_copia", Role: "content", Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	vault.Close()
	if restos, err := restosEnBoveda(t.Context(), b.gateway, scopeDriveBoveda); err != nil || !restos {
		t.Fatal("un registro sin recibo no cuenta como restos", restos, err)
	}
}

// driveRetenido pregunta con un repositorio de un solo uso y no se queda la bóveda:
// la puerta la entrega después, así que tiene que seguir abierta.
//
// VISTO EN ROJO (2026-12-06): preguntando con FabricaBoveda.Abrir y cerrando sus
// recursos al terminar (lo que hace quien sí toma la bóveda), la segunda pregunta ya
// encontraba la bóveda cerrada: «una época ajena con la bóveda vacía está retenida
// false pqvault: la bóveda está cerrada».
func TestDriveRetenidoNoSeQuedaLaBoveda(t *testing.T) {
	b := nuevoBancoDriveBoveda(t)
	var mu sync.Mutex
	estado := fuenteDrive("legacy")
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/private-storage/migration") && r.Method == http.MethodGet {
			mu.Lock()
			defer mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(estado)
			return
		}
		// El resto es la bóveda, que pide su propio token.
		r.Header.Set("Authorization", "Bearer artificial")
		b.fake.ServeHTTP(w, r)
	}))
	t.Cleanup(servidor.Close)
	vault := b.abrirBoveda(t)
	defer vault.Close()

	if retenida, err := b.fabrica.driveRetenido(b.ctx, vault, servidor.URL); err != nil || retenida {
		t.Fatal("con la fuente en legacy la bóveda importa: no está retenida", retenida, err)
	}
	mu.Lock()
	estado = fuenteDrive("frozen")
	mu.Unlock()
	if retenida, err := b.fabrica.driveRetenido(b.ctx, vault, servidor.URL); err != nil || !retenida {
		t.Fatal("una época ajena con la bóveda vacía está retenida", retenida, err)
	}
	if vault.Closed() {
		t.Fatal("preguntar cerró la bóveda que la puerta va a entregar")
	}
}
