// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// Sytue Mail nativo sobre la bóveda directa (ADR 0087, entrega 5: clientes
// nativos), como la web (`almacenCorreo.ts`, `openVaultMailPrivate`):
//
//   - Se elige por la autoridad del correo que sirve Rooms, la misma lectura y la
//     misma regla de la duda que la web (ElegirAlmacenCorreo, elegirDestinoCorreo
//     y `almacenCorreo.ts`).
//   - En la bóveda, el módulo de correo de siempre (mail/application) abre en modo
//     de bóveda: su almacén es la bóveda (con su capa de ficheros), sus secretos
//     de entrada son registros de la bóveda y sus acciones de entrada las firma la
//     clave de la bóveda (storage/vaultingress). Sin nada de Matrix.
//   - El traspaso desde Matrix (vaciar y pasar a la bóveda) lo lleva el anfitrión
//     (aplicacion_correo.go).

import (
	"context"
	"errors"
	"net/http"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/application"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/vaultingress"
)

// AlmacenCorreo es dónde vive el correo privado de una cuenta, según la
// autoridad del correo que sirve Rooms (una por ámbito).
type AlmacenCorreo uint8

const (
	// CorreoEnBoveda: la autoridad es de la bóveda (`…:sytue-vault`), o no hay
	// ninguna todavía (cuenta nueva).
	CorreoEnBoveda AlmacenCorreo = iota + 1
	// CorreoEnMatrix: autoridad de Matrix confirmada. Su correo está cifrado con el
	// sistema anterior: se le ofrece pasarlo a la bóveda (vaciándolo) o seguir.
	CorreoEnMatrix
	// CorreoDudoso: cualquier otra respuesta (red, 5xx, respuesta rara, sin
	// organización). Se va por Matrix, el camino de siempre, sin proponer vaciar;
	// salvo que Rooms ya dijera que Matrix está retirada (elegirDestinoCorreo).
	CorreoDudoso
	// CorreoRetirado: Rooms ya no honra la autoridad de Matrix del correo (ADR
	// 0087, entrega 5) y la cuenta no tiene otra: solo queda pasar a la bóveda.
	CorreoRetirado
	// CorreoSinAcceso: Rooms dice que la cuenta no tiene acceso ahora (el 403
	// `storage_access_denied`: Sytue ID no la da por activa en una organización
	// activa). No es una duda: se explica, sin abrir nada y sin proponer vaciar.
	CorreoSinAcceso
)

// codeRootEnrollmentRequired es el 409 de Rooms cuando el correo aún no tiene
// autoridad: una cuenta nueva.
const codeRootEnrollmentRequired = "storage_root_enrollment_required"

// codeMatrixRetired es el 409 de Rooms con la autoridad de Matrix del correo
// retirada (SYTUE_MAIL_SIN_MATRIX en Rooms): la cuenta tiene que pasar a la bóveda.
const codeMatrixRetired = "storage_matrix_retired"

// codeAccessDenied es el 403 de Rooms cuando la cuenta no tiene acceso: Sytue ID
// no la da por activa en una organización activa. Un 403 sin él sigue siendo duda.
const codeAccessDenied = "storage_access_denied"

// LectorAutoridad es lo que se lee de Rooms para elegir (*api.Rooms).
type LectorAutoridad interface {
	MatrixStorageAuthority(context.Context, storage.Scope) (matrixproof.Authority, error)
}

// ElegirAlmacenCorreo es `elegirAlmacenCorreo` de la web. Elegir la bóveda, o
// proponer vaciar, sin saber qué hay podría dejar a alguien sin el correo que ya
// tiene: por eso cualquier duda es CorreoDudoso y nunca un error.
func ElegirAlmacenCorreo(ctx context.Context, rooms LectorAutoridad, scope storage.Scope) AlmacenCorreo {
	almacen, _ := ElegirAlmacenCorreoConAutoridad(ctx, rooms, scope)
	return almacen
}

// ElegirAlmacenCorreoConAutoridad devuelve además la autoridad leída de Rooms cuando
// confirmó CorreoEnBoveda, para que NuevoCorreoBoveda la reutilice sin repetir la llamada.
func ElegirAlmacenCorreoConAutoridad(ctx context.Context, rooms LectorAutoridad, scope storage.Scope) (AlmacenCorreo, *matrixproof.Authority) {
	if rooms == nil || scope.Product != "mail" || scope.Tenant == "" || !scope.Valid() {
		return CorreoDudoso, nil
	}
	authority, err := rooms.MatrixStorageAuthority(ctx, scope)
	if err != nil {
		var failure *api.Error
		switch {
		case !errors.As(err, &failure):
		case failure.Status == http.StatusConflict && failure.Code() == codeRootEnrollmentRequired:
			return CorreoEnBoveda, nil
		case failure.Status == http.StatusConflict && failure.Code() == codeMatrixRetired:
			return CorreoRetirado, nil
		case failure.Status == http.StatusForbidden && failure.Code() == codeAccessDenied:
			return CorreoSinAcceso, nil
		}
		return CorreoDudoso, nil
	}
	if vaultproof.IsAuthority(authority) {
		return CorreoEnBoveda, &authority
	}
	return CorreoEnMatrix, nil
}

// destinoCorreo es lo que el anfitrión hace con una cuenta (`DestinoCorreo` de la
// web).
type destinoCorreo uint8

const (
	correoSinDecidir destinoCorreo = iota
	// correoBoveda: abrir la bóveda que hay.
	correoBoveda
	// correoMatrix: el correo de Matrix de siempre.
	correoMatrix
	// correoTraspaso: abrir una bóveda NUEVA y registrar su clave con la marca de
	// traspaso (vaciar y pasar a la bóveda).
	correoTraspaso
	// correoElegir: la pantalla que ofrece pasar el correo a la bóveda o seguir.
	correoElegir
	// correoPasar: la misma pantalla con Matrix retirada: solo pasar a la bóveda.
	correoPasar
	// correoSinComprobar: la duda que no puede ir por Matrix: «Reintentar», sin
	// abrir Matrix ni vaciar.
	correoSinComprobar
	// correoMatrixDudoso: la duda, por Matrix, pero SIN la salida de vaciar.
	correoMatrixDudoso
	// correoSinAcceso: la cuenta no tiene acceso; se explica, con «Reintentar».
	correoSinAcceso
)

// elegirDestinoCorreo: la bóveda gana SIEMPRE (con el traspaso hecho, o sin
// Matrix, se abre la que hay y nunca se vacía otra vez); sin acceso, se explica.
//
// Una respuesta dudosa nunca lleva a vaciar: puede ocultar una bóveda que ya es
// la autoridad y tiene correo (un traspaso ya registrado, o la autoridad que un
// fallo de red no dejó leer). Así que la duda va por Matrix SIN la salida de
// vaciar; y si Matrix no abriría (Rooms ya dijo que está retirada) o hay un
// traspaso pedido a medias, «Reintentar» (`correoSinComprobar`), que vuelve a
// preguntar en vez de vaciar a ciegas.
//
// Con una respuesta clara: un traspaso pedido se hace; con Matrix retirada solo
// se ofrece pasar; con autoridad de Matrix confirmada se ofrece elegir, salvo que
// en esta ejecución se eligiera seguir.
func elegirDestinoCorreo(almacen AlmacenCorreo, traspasoPedido, seguirConMatrix, matrixRetirada bool) destinoCorreo {
	switch {
	case almacen == CorreoEnBoveda:
		return correoBoveda
	case almacen == CorreoSinAcceso:
		return correoSinAcceso
	case almacen == CorreoDudoso && (matrixRetirada || traspasoPedido):
		return correoSinComprobar
	case almacen == CorreoDudoso:
		return correoMatrixDudoso
	case traspasoPedido:
		return correoTraspaso
	case almacen == CorreoRetirado:
		return correoPasar
	case almacen == CorreoEnMatrix && !seguirConMatrix:
		return correoElegir
	default:
		return correoMatrix
	}
}

// CorreoBovedaConfig son los servicios del correo de una cuenta (Suite.URL).
type CorreoBovedaConfig struct {
	MailURL, DriveURL, RoomsURL string
	// Authority, si ya se leyó en ElegirAlmacenCorreoConAutoridad, evita repetir
	// GET /matrix/storage/mail/authority; si no cuadra con la bóveda, se relee en vivo.
	Authority *matrixproof.Authority
}

// RepositorioCorreoBoveda es el correo privado de una cuenta sobre la bóveda: el
// mismo MailApplicationRepository que en Matrix, en modo de bóveda, con el ciclo
// de preparación compartido.
type RepositorioCorreoBoveda struct {
	app   *MailApplicationRepository
	ciclo *RepositoryCycle[*MailApplicationRepository]
}

// NuevoCorreoBoveda monta el correo sobre los recursos de la bóveda del correo.
// La autoridad del correo de Rooms tiene que ser la de ESTA bóveda (su identidad,
// su raíz y activa); si es la de Matrix, este no es el camino. No prepara nada:
// eso es Initialize, fuera del hilo de la interfaz.
func NuevoCorreoBoveda(ctx context.Context, recursos *RecursosBoveda, cfg CorreoBovedaConfig) (*RepositorioCorreoBoveda, error) {
	if recursos == nil || recursos.PrivateStorageScope().Product != "mail" || cfg.MailURL == "" || cfg.DriveURL == "" || cfg.RoomsURL == "" {
		return nil, ErrPrivateResources
	}
	if err := recursos.Revalidate(ctx); err != nil {
		return nil, err
	}
	device, err := vaultingress.New(recursos.Store)
	if err != nil {
		return nil, err
	}
	scope := recursos.PrivateStorageScope()
	rooms := api.NewRooms(cfg.RoomsURL, recursos.HTTP(), nil)
	var authority matrixproof.Authority
	if cfg.Authority != nil && device.RequireStorageAuthority(*cfg.Authority) == nil {
		authority = *cfg.Authority
	} else {
		var err error
		authority, err = rooms.MatrixStorageAuthority(ctx, scope)
		if err != nil {
			return nil, err
		}
		if err := device.RequireStorageAuthority(authority); err != nil {
			return nil, err
		}
	}
	gateway := api.NewDrive(cfg.DriveURL, recursos.HTTP(), nil)
	source := api.NewMail(cfg.MailURL, recursos.HTTP(), nil)
	life := recursos.Context()
	//nolint:contextcheck // El correo vive lo que la cuenta (recursos.Context), no esta petición.
	app, err := application.New(life, recursos, application.Config{
		Gateway: gateway, Source: source, Control: source.PrivateIngress(),
		Metadata: source, Usage: gateway, Rooms: rooms, Authority: authority,
		Journal: recursos.Journal, Isolated: device, Vault: true, Invalid: ErrPrivateResources,
	})
	if err != nil {
		return nil, err
	}
	cycle, err := NewRepositoryCycle(recursos, RepositoryConfig[*MailApplicationRepository]{ //nolint:contextcheck // El ciclo retiene la vida de la cuenta, no esta petición.
		Create:  func(context.Context) (*MailApplicationRepository, error) { return app, nil },
		Prepare: func(ctx context.Context, repository *MailApplicationRepository) error { return repository.Prepare(ctx) },
	})
	if err != nil {
		app.Close() //nolint:contextcheck // La construcción no ha empezado ninguna E/S: solo cancela su vida.
		return nil, err
	}
	return &RepositorioCorreoBoveda{app: app, ciclo: cycle}, nil
}

// Initialize prepara el correo (época del servidor, alta de la clave de entrada,
// importación directa y receptor) y lo inicializa.
func (r *RepositorioCorreoBoveda) Initialize(ctx context.Context) error { return r.ciclo.Open(ctx) }

// Application es el correo ya preparado, el que monta la vista.
func (r *RepositorioCorreoBoveda) Application() *MailApplicationRepository { return r.app }

// Close retira el correo conservando su diario: lo pendiente se reanuda en la
// siguiente apertura. No cierra la bóveda: eso es RecursosBoveda.Close.
//
//nolint:contextcheck // Limpieza desligada: espera al trabajo cancelado y nunca descarta el diario.
func (r *RepositorioCorreoBoveda) Close() {
	ctx := context.Background()
	if _, err := r.ciclo.RetirePreservingWork(ctx); err != nil {
		return
	}
	_ = r.app.Retire(ctx)
}

// AbrirCorreoBoveda junta FabricaBoveda.Abrir y NuevoCorreoBoveda: lo que hace la
// app con la bóveda del correo que le entrega la puerta, ya con su clave de firma
// activa en Sytue ID. Si falla, nada queda abierto.
func AbrirCorreoBoveda(ctx context.Context, fabrica FabricaBoveda, cfg CorreoBovedaConfig, vault *pqvault.Vault) (*RecursosBoveda, *RepositorioCorreoBoveda, error) {
	if vault != nil && vault.SigningStatus() != pqvault.SigningRegistered {
		vault.Close()
		return nil, nil, pqvault.ErrSigningKey
	}
	recursos, err := fabrica.Abrir(ctx, vault)
	if err != nil {
		return nil, nil, err
	}
	repository, err := NuevoCorreoBoveda(ctx, recursos, cfg)
	if err != nil {
		recursos.Close()
		return nil, nil, err
	}
	return recursos, repository, nil
}
