// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/internal/nativestoragetest"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/auth/authtest"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultfiles"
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
// VISTO EN ROJO (2026-12-13): repitiendo tras api.ErrFusionEnCurso, «fusión en curso:
// no repite» daba «error <nil>, quería api: se está fusionando la organización».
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
		// Una fusión tiene cerrada la organización: ni se repite ni se pide identificarse.
		{nombre: "fusión en curso: no repite", errores: []error{api.ErrFusionEnCurso, nil}, llamadas: 1, quiere: api.ErrFusionEnCurso},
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

// Al vaciar, el Drive suelta la época que había al confirmar EN LA MISMA PETICIÓN que
// vacía (api.WithPQVaultRelease, ADR 0091 D17), y la repite tal cual al volver de
// identificarse otra vez: el servidor la compara, con lo visto de la bóveda, en una
// sola transacción. Ya en `legacy`, vacía sin soltar; sin saber la fuente, no vacía.
//
// VISTO EN ROJO (2026-12-13): vaciando sin la época en el contexto, «la época de al
// confirmar» daba «= <nil>, vació con [""]; quería <nil>, [0f8fad5b-…]»; leyendo la
// época en cada intento, «otra época al volver de identificarse» vaciaba con
// [0f8fad5b-… 6ba7b810-…]. Y (2026-12-13) repitiendo tras api.ErrFusionEnCurso, «fusión
// en curso: no repite» vaciaba dos veces con la misma época.
func TestVaciarSoltando(t *testing.T) {
	falla := errors.New("sin red")
	otra := fuenteDrive("private")
	otra.Epoch = "6ba7b810-9dad-41d1-80b4-00c04fd430c8"
	construyendo := fuenteDrive("frozen")
	construyendo.Mode = FuenteConstruyendose
	casos := []struct {
		nombre string
		// antes es el servidor al confirmar; despues, al volver de identificarse.
		antes, despues estadoDriveFalso
		// errores son las respuestas de cada vaciado, en orden.
		errores []error
		misma   bool
		vacios  []string
		quiere  error
	}{
		{nombre: "la época de al confirmar", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, errores: []error{nil}, vacios: []string{epocaDrive}},
		{nombre: "otra época al volver de identificarse", antes: estadoDriveFalso{estado: fuenteDrive("private")}, despues: estadoDriveFalso{estado: otra}, errores: []error{api.ErrReautenticacion, nil}, misma: true, vacios: []string{epocaDrive, epocaDrive}},
		{nombre: "otra cuenta al volver de identificarse", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, errores: []error{api.ErrReautenticacion}, vacios: []string{epocaDrive}, quiere: auth.ErrAuthorizationChanged},
		{nombre: "época cambiada: no repite", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, errores: []error{api.ErrFuenteCambiada, nil}, vacios: []string{epocaDrive}, quiere: api.ErrFuenteCambiada},
		{nombre: "la bóveda cambió: no repite", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, errores: []error{pqvault.ErrChanged, nil}, vacios: []string{epocaDrive}, quiere: pqvault.ErrChanged},
		// El vaciado con época durante una fusión: no repite, y la puerta lo dice
		// (TestPuertaBovedaVaciarDuranteUnaFusionLoDiceSinRepetir).
		{nombre: "fusión en curso: no repite", antes: estadoDriveFalso{estado: fuenteDrive("frozen")}, errores: []error{api.ErrFusionEnCurso, nil}, vacios: []string{epocaDrive}, quiere: api.ErrFusionEnCurso},
		{nombre: "ya en legacy: vacía sin soltar", antes: estadoDriveFalso{estado: fuenteDrive("legacy")}, errores: []error{nil}, vacios: []string{""}},
		{nombre: "sin saber la fuente: no vacía", antes: estadoDriveFalso{errEstado: falla}, quiere: falla},
		{nombre: "una fuente que no vale: no vacía", antes: estadoDriveFalso{estado: construyendo}, quiere: privateDrive.ErrSource},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			servidor := c.antes
			var vacios []string
			err := vaciarSoltando(t.Context(), &servidor, scopeDriveBoveda, func(ctx context.Context) error {
				vacios = append(vacios, api.PQVaultReleaseFrom(ctx))
				return c.errores[len(vacios)-1]
			}, func(context.Context) error {
				// Mientras la persona se identifica, el servidor cambia.
				servidor = c.despues
				return nil
			}, func() bool { return c.misma })
			if !errors.Is(err, c.quiere) || !slices.Equal(vacios, c.vacios) {
				t.Fatalf("= %v, vació con %q; quería %v, %q", err, vacios, c.quiere, c.vacios)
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

const (
	soloRaizID    = "1b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e60"
	soloCarpetaID = "1b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e61"
	soloFicheroID = "1b3c6f9e-5d1a-4c2b-9e7f-1a2b3c4d5e62"
)

var soloInforme = []byte("acta cifrada de la bóveda de Drive para One")

// fuenteSoloLecturaPrueba imita el servidor de migración de Drive y cuenta cualquier
// intento de escritura o importación.
type fuenteSoloLecturaPrueba struct {
	mu     sync.Mutex
	state  storage.LegacyMigrationState
	rows   []storage.LegacySourceRow
	begins atomic.Int32
	pages  atomic.Int32
	opens  atomic.Int32
}

func nuevaFuenteSoloLecturaPrueba(scope storage.Scope) *fuenteSoloLecturaPrueba {
	sum := sha256.Sum256(soloInforme)
	stamp := `"created_at":"2026-01-01T10:00:00Z","updated_at":"2026-01-02T10:00:00Z"`
	return &fuenteSoloLecturaPrueba{
		state: storage.LegacyMigrationState{Scope: scope, Mode: FuenteLegacy},
		rows: []storage.LegacySourceRow{
			{Kind: "file", ID: soloFicheroID, Payload: []byte(`{"id":"` + soloFicheroID + `","folder_id":"` + soloCarpetaID + `","name":"informe.txt","size_bytes":` + strconv.Itoa(len(soloInforme)) + `,"content_type":"text/plain","checksum":"` + hex.EncodeToString(sum[:]) + `","version":1,` + stamp + `}`)},
			{Kind: "folder", ID: soloRaizID, Payload: []byte(`{"id":"` + soloRaizID + `","parent_id":null,"name":"Mi unidad","is_root":true,` + stamp + `}`)},
			{Kind: "folder", ID: soloCarpetaID, Payload: []byte(`{"id":"` + soloCarpetaID + `","parent_id":"` + soloRaizID + `","name":"Documentos","is_root":false,` + stamp + `}`)},
		},
	}
}

func (f *fuenteSoloLecturaPrueba) PrivateStorageState(_ context.Context, s storage.Scope) (storage.LegacyMigrationState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope {
		return storage.LegacyMigrationState{}, privateDrive.ErrSource
	}
	return f.state, nil
}

func (f *fuenteSoloLecturaPrueba) BeginPrivateStorageMigration(_ context.Context, s storage.Scope, epoch string) (storage.LegacyMigrationState, error) {
	f.begins.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || !storage.MigrationEpoch(epoch) {
		return storage.LegacyMigrationState{}, privateDrive.ErrSource
	}
	if f.state.Mode == FuenteLegacy {
		now := time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)
		f.state = storage.LegacyMigrationState{Scope: s, Mode: "frozen", Epoch: epoch, StartedAt: &now, Rows: int64(len(f.rows)), Blobs: 1}
	}
	return f.state, nil
}

func (f *fuenteSoloLecturaPrueba) PrivateStorageSourcePage(_ context.Context, s storage.Scope, epoch string, cursor storage.LegacySourceCursor) (storage.LegacySourcePage, error) {
	f.pages.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || epoch != f.state.Epoch || cursor != (storage.LegacySourceCursor{}) {
		return storage.LegacySourcePage{}, privateDrive.ErrSource
	}
	rows := make([]storage.LegacySourceRow, len(f.rows))
	for i, row := range f.rows {
		rows[i] = storage.LegacySourceRow{Kind: row.Kind, ID: row.ID, Payload: bytes.Clone(row.Payload)}
	}
	return storage.LegacySourcePage{Scope: s, Epoch: epoch, Rows: rows}, nil
}

func (f *fuenteSoloLecturaPrueba) OpenPrivateStorageSource(_ context.Context, s storage.Scope, epoch, kind, id string, size int64) (io.ReadCloser, error) {
	f.opens.Add(1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if s != f.state.Scope || epoch != f.state.Epoch || kind != "file" || id != soloFicheroID || size != int64(len(soloInforme)) {
		return nil, privateDrive.ErrSource
	}
	return io.NopCloser(bytes.NewReader(soloInforme)), nil
}

// servidorEspiaPQVault cuenta cualquier intento de escritura o vaciado sobre la bóveda.
type servidorEspiaPQVault struct {
	base   pqvault.Server
	puts   atomic.Int32
	append atomic.Int32
	erases atomic.Int32
}

func (s *servidorEspiaPQVault) PQVaultKeys(ctx context.Context, scope storage.Scope) (api.PQVaultState, error) {
	return s.base.PQVaultKeys(ctx, scope)
}

func (s *servidorEspiaPQVault) PutPQVaultKey(ctx context.Context, scope storage.Scope, w recoverywrap.PQVaultWrapper, force bool, exp *api.PQVaultExpect) (api.PQVaultState, error) {
	s.puts.Add(1)
	return s.base.PutPQVaultKey(ctx, scope, w, force, exp)
}

func (s *servidorEspiaPQVault) AppendPQVaultRecord(ctx context.Context, scope storage.Scope, vaultID, txn string, payload json.RawMessage) (api.PQVaultRecord, error) {
	s.append.Add(1)
	return s.base.AppendPQVaultRecord(ctx, scope, vaultID, txn, payload)
}

func (s *servidorEspiaPQVault) PQVaultRecord(ctx context.Context, scope storage.Scope, vaultID, eventID string) (api.PQVaultRecord, error) {
	return s.base.PQVaultRecord(ctx, scope, vaultID, eventID)
}

func (s *servidorEspiaPQVault) PQVaultRecords(ctx context.Context, scope storage.Scope, vaultID, after string, limit int) (api.PQVaultRecordPage, error) {
	return s.base.PQVaultRecords(ctx, scope, vaultID, after, limit)
}

func (s *servidorEspiaPQVault) ErasePQVault(ctx context.Context, scope storage.Scope, req api.PQVaultErase) (api.PQVaultErased, error) {
	s.erases.Add(1)
	return s.base.ErasePQVault(ctx, scope, req)
}

// sembrarBovedaDriveMigrada crea una bóveda de Drive ya migrada con un fichero inicial
// y devuelve el repositorio de escritura para añadir ficheros después en pruebas.
func sembrarBovedaDriveMigrada(t *testing.T, scope storage.Scope, clave []byte) (*pqvaulttest.Fake, *api.Drive, *fuenteSoloLecturaPrueba, *privateDrive.Repository) {
	t.Helper()
	fake, gateway, account := pqvaulttest.New(t, scope)
	journal, err := offline.OpenWithSecrets(t.TempDir(), new(authtest.Secrets))
	if err != nil {
		t.Fatal(err)
	}
	vault, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scope, Server: gateway, Registry: account, UnlockKey: clave})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	store, err := vaultfiles.New(vault)
	if err != nil {
		t.Fatal(err)
	}
	fuente := nuevaFuenteSoloLecturaPrueba(scope)
	repo, err := privateDrive.New(privateDrive.Config{
		Context: t.Context(), Scope: scope, Crypto: store, Gateway: gateway, Source: fuente, Journal: journal, DirectImport: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	return fake, gateway, fuente, repo
}

// AbrirDriveSoloLectura lee los ficheros recientes de una bóveda ya migrada, recoge
// ficheros nuevos al refrescar, rechaza cualquier escritura sin tocar el servidor ni el
// diario y cierra y borra las claves de memoria con Close.
func TestAbrirDriveSoloLecturaLeeRecientesYRefresca(t *testing.T) {
	clave := claveBoveda(11)
	_, gateway, fuente, escritor := sembrarBovedaDriveMigrada(t, scopeDriveBoveda, clave)
	beginsAntes, pagesAntes, opensAntes := fuente.begins.Load(), fuente.pages.Load(), fuente.opens.Load()
	espia := &servidorEspiaPQVault{base: gateway}

	solo, err := AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
		Context:   t.Context(),
		Scope:     scopeDriveBoveda,
		Gateway:   gateway,
		Server:    espia,
		Source:    fuente,
		UnlockKey: clave,
	})
	if err != nil {
		t.Fatalf("AbrirDriveSoloLectura: %v", err)
	}
	defer solo.Close()

	lector := api.RecientesDeDrive(solo.Repository, api.ApexProd)
	hits, err := lector(t.Context(), 20)
	if err != nil {
		t.Fatalf("RecientesDeDrive: %v", err)
	}
	if len(hits) != 1 || hits[0].Title != "informe.txt" || hits[0].Source != "drive" || !hits[0].DelDispositivo {
		t.Fatalf("recientes iniciales = %+v; quería solo informe.txt de drive en dispositivo", hits)
	}

	// Subir un fichero desde otro repositorio y refrescar el de solo lectura.
	contenido := []byte("nuevo presupuesto 2026")
	if _, err := escritor.Upload(t.Context(), soloCarpetaID, "presupuesto.txt", "text/plain", bytes.NewReader(contenido), int64(len(contenido))); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if err := solo.Repository.Refresh(t.Context()); err != nil {
		t.Fatalf("Refresh en solo lectura: %v", err)
	}
	hits, err = lector(t.Context(), 20)
	if err != nil {
		t.Fatalf("RecientesDeDrive tras refrescar: %v", err)
	}
	titulos := make([]string, 0, len(hits))
	for _, h := range hits {
		titulos = append(titulos, h.Title)
	}
	if !slices.Contains(titulos, "presupuesto.txt") || !slices.Contains(titulos, "informe.txt") {
		t.Fatalf("tras refrescar = %v; faltan presupuesto.txt e informe.txt", titulos)
	}

	// Cualquier intento de mutación sobre el repositorio de solo lectura falla sin tocar el servidor.
	if _, err := solo.Repository.CreateFolder(t.Context(), soloRaizID, "Prohibida"); !errors.Is(err, ErrBovedaSoloLectura) {
		t.Fatalf("CreateFolder en solo lectura = %v; quería ErrBovedaSoloLectura", err)
	}
	if espia.puts.Load() != 0 || espia.append.Load() != 0 || espia.erases.Load() != 0 {
		t.Fatalf("solo lectura escribió en la bóveda: puts=%d append=%d erases=%d", espia.puts.Load(), espia.append.Load(), espia.erases.Load())
	}
	if fuente.begins.Load() != beginsAntes || fuente.pages.Load() != pagesAntes || fuente.opens.Load() != opensAntes {
		t.Fatalf("solo lectura tocó la migración: begins %d->%d pages %d->%d opens %d->%d",
			beginsAntes, fuente.begins.Load(), pagesAntes, fuente.pages.Load(), opensAntes, fuente.opens.Load())
	}

	// Close es idempotente y cierra repositorio y bóveda.
	solo.Close()
	solo.Close()
	if !solo.Vault.Closed() {
		t.Fatal("Close no cerró la bóveda")
	}
	if _, _, err := solo.Repository.Recent(t.Context(), ""); !errors.Is(err, privateDrive.ErrClosed) {
		t.Fatalf("tras Close, Recent = %v; quería ErrClosed", err)
	}
}

// AbrirDriveSoloLectura nunca crea bóveda, nunca reinicia una vacía con otra clave, nunca
// congela ni importa una cuenta legacy o a medias y nunca escribe en el servidor.
func TestAbrirDriveSoloLecturaNoCreaNiImportaNiTocaDiario(t *testing.T) {
	t.Run("legacy", func(t *testing.T) {
		_, gateway, _ := pqvaulttest.New(t, scopeDriveBoveda)
		espia := &servidorEspiaPQVault{base: gateway}
		fuente := nuevaFuenteSoloLecturaPrueba(scopeDriveBoveda)
		_, err := AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
			Scope: scopeDriveBoveda, Gateway: gateway, Server: espia, Source: fuente, UnlockKey: claveBoveda(1),
		})
		if !errors.Is(err, ErrSinBoveda) {
			t.Fatalf("legacy = %v; quería ErrSinBoveda", err)
		}
		if espia.puts.Load() != 0 || espia.append.Load() != 0 || espia.erases.Load() != 0 || fuente.begins.Load() != 0 || fuente.pages.Load() != 0 || fuente.opens.Load() != 0 {
			t.Fatal("legacy provocó escrituras o migración")
		}
	})

	t.Run("sin boveda todavia", func(t *testing.T) {
		_, gateway, _ := pqvaulttest.New(t, scopeDriveBoveda)
		espia := &servidorEspiaPQVault{base: gateway}
		fuente := nuevaFuenteSoloLecturaPrueba(scopeDriveBoveda)
		fuente.state = fuenteDrive("frozen")
		_, err := AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
			Scope: scopeDriveBoveda, Gateway: gateway, Server: espia, Source: fuente, UnlockKey: claveBoveda(1),
		})
		if !errors.Is(err, ErrSinBoveda) {
			t.Fatalf("sin bóveda = %v; quería ErrSinBoveda", err)
		}
		if espia.puts.Load() != 0 || espia.erases.Load() != 0 || fuente.begins.Load() != 0 {
			t.Fatal("sin bóveda creó o tocó el servidor")
		}
	})

	t.Run("clave incorrecta en boveda vacia no reinicia", func(t *testing.T) {
		_, gateway, account := pqvaulttest.New(t, scopeDriveBoveda)
		creada, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scopeDriveBoveda, Server: gateway, Registry: account, UnlockKey: claveBoveda(2)})
		if err != nil {
			t.Fatal(err)
		}
		creada.Close()
		espia := &servidorEspiaPQVault{base: gateway}
		fuente := nuevaFuenteSoloLecturaPrueba(scopeDriveBoveda)
		fuente.state = fuenteDrive("frozen")
		_, err = AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
			Scope: scopeDriveBoveda, Gateway: gateway, Server: espia, Source: fuente, UnlockKey: claveBoveda(3),
		})
		if !errors.Is(err, pqvault.ErrWrong) {
			t.Fatalf("clave incorrecta en bóveda vacía = %v; quería ErrWrong", err)
		}
		if espia.puts.Load() != 0 || espia.erases.Load() != 0 {
			t.Fatalf("clave incorrecta reinició la bóveda: puts=%d erases=%d", espia.puts.Load(), espia.erases.Load())
		}
	})

	t.Run("sin clave de desbloqueo", func(t *testing.T) {
		_, gateway, fuente, _ := sembrarBovedaDriveMigrada(t, scopeDriveBoveda, claveBoveda(4))
		espia := &servidorEspiaPQVault{base: gateway}
		_, err := AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
			Scope: scopeDriveBoveda, Gateway: gateway, Server: espia, Source: fuente, UnlockKey: nil,
		})
		if !errors.Is(err, pqvault.ErrSignin) {
			t.Fatalf("sin clave = %v; quería ErrSignin", err)
		}
		if espia.puts.Load() != 0 || espia.append.Load() != 0 {
			t.Fatal("sin clave tocó la bóveda")
		}
	})

	t.Run("boveda existente sin recibo no importa", func(t *testing.T) {
		_, gateway, account := pqvaulttest.New(t, scopeDriveBoveda)
		creada, err := pqvault.Open(t.Context(), pqvault.Config{Scope: scopeDriveBoveda, Server: gateway, Registry: account, UnlockKey: claveBoveda(5)})
		if err != nil {
			t.Fatal(err)
		}
		creada.Close()
		espia := &servidorEspiaPQVault{base: gateway}
		fuente := nuevaFuenteSoloLecturaPrueba(scopeDriveBoveda)
		fuente.state = fuenteDrive("frozen")
		_, err = AbrirDriveSoloLectura(t.Context(), ConfigDriveSoloLectura{
			Scope: scopeDriveBoveda, Gateway: gateway, Server: espia, Source: fuente, UnlockKey: claveBoveda(5),
		})
		if !errors.Is(err, privateDrive.ErrNotReady) {
			t.Fatalf("sin recibo = %v; quería ErrNotReady", err)
		}
		if espia.puts.Load() != 0 || espia.append.Load() != 0 || fuente.begins.Load() != 0 || fuente.pages.Load() != 0 || fuente.opens.Load() != 0 {
			t.Fatal("sin recibo intentó importar o escribir")
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// AbrirDriveSoloLecturaDeSesion usa la sesión y clave de desbloqueo del dispositivo sin
// abrir el navegador ni escribir nada: sin sesión o sin clave falla rápido; con bóveda
// migrada y clave válida devuelve los recientes y Close cierra la bóveda.
func TestAbrirDriveSoloLecturaDeSesion(t *testing.T) {
	if _, err := AbrirDriveSoloLecturaDeSesion(t.Context(), nil); !errors.Is(err, ErrPrivateResources) {
		t.Fatalf("sin suite = %v; quería ErrPrivateResources", err)
	}

	s := suiteConCuenta(t)
	// Sin clave de desbloqueo todavía (sesión bloqueada): falla sin red con ErrSignin.
	if _, err := AbrirDriveSoloLecturaDeSesion(t.Context(), s); !errors.Is(err, pqvault.ErrSignin) {
		t.Fatalf("sin clave = %v; quería ErrSignin", err)
	}

	clave := claveBoveda(12)
	fake, _, fuente, _ := sembrarBovedaDriveMigrada(t, scopeDriveBoveda, clave)
	estado, err := fuente.PrivateStorageState(t.Context(), scopeDriveBoveda)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/private-storage/migration") && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(estado)
			return
		}
		if r.Method != http.MethodGet {
			t.Errorf("petición de escritura inesperada en solo lectura: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Header.Set("Authorization", "Bearer artificial")
		fake.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	prevTransport := api.Transporte
	api.Transporte = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		clon := req.Clone(req.Context())
		clon.URL.Scheme = "http"
		clon.URL.Host = strings.TrimPrefix(srv.URL, "http://")
		return srv.Client().Transport.RoundTrip(clon)
	})
	t.Cleanup(func() { api.Transporte = prevTransport })

	tokens := auth.Tokens{
		Issuer: s.URL("id"), Cliente: auth.ClientID, Access: "tok-drive", Refresh: "r",
		Subject: "alice", Organizacion: "acme", Expiry: time.Now().Add(time.Hour),
		Desbloqueo: &auth.Desbloqueo{Clave: clave},
	}
	if err := s.Sesion.AdoptarCon(t.Context(), tokens); err != nil {
		t.Fatalf("AdoptarCon: %v", err)
	}

	solo, err := AbrirDriveSoloLecturaDeSesion(t.Context(), s)
	if err != nil {
		t.Fatalf("AbrirDriveSoloLecturaDeSesion: %v", err)
	}
	hits, err := api.RecientesDeDrive(solo.Repository, s.Apex())(t.Context(), 10)
	if err != nil || len(hits) != 1 || hits[0].Title != "informe.txt" {
		t.Fatalf("RecientesDeDrive de sesión = %+v, %v", hits, err)
	}
	solo.Close()
	if !solo.Vault.Closed() {
		t.Fatal("Close no cerró la bóveda abierta desde sesión")
	}
}

func TestFuenteDriveRetenidaConReutilizaCopiaInicialSinLlamarPQVaultKeys(t *testing.T) {
	var keysCalls int
	servidor := &estadoDriveContado{
		estado: fuenteDrive("legacy"),
		onKeys: func() { keysCalls++ },
	}
	marca := &api.PQVaultCopy{ID: "copia", Kind: api.PQVaultCopyKind}
	modo, epoca, state, err := fuenteDriveRetenidaCon(t.Context(), servidor, scopeDriveBoveda, true, marca, func(context.Context, storage.LegacyMigrationState) (bool, error) {
		t.Fatal("no debía preguntar a la bóveda en legacy")
		return false, nil
	})
	if err != nil || modo != FuenteLegacy || epoca != "" || state.Mode != FuenteLegacy {
		t.Fatalf("con copia inicial: modo=%q epoca=%q state=%+v err=%v", modo, epoca, state, err)
	}
	if keysCalls != 0 {
		t.Fatalf("llamó PQVaultKeys %d veces pese a tener copia inicial", keysCalls)
	}
}

type estadoDriveContado struct {
	estado storage.LegacyMigrationState
	onKeys func()
}

func (e *estadoDriveContado) PrivateStorageState(context.Context, storage.Scope) (storage.LegacyMigrationState, error) {
	return e.estado, nil
}

func (e *estadoDriveContado) PQVaultKeys(context.Context, storage.Scope) (api.PQVaultState, error) {
	if e.onKeys != nil {
		e.onKeys()
	}
	return api.PQVaultState{}, nil
}
