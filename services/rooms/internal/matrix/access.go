// SPDX-License-Identifier: Apache-2.0
package matrix

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// RevokeStorageAccess also covers accounts whose room provisioning did not
// commit locally. Locked users remain in enumeration, so retries and pagination
// do not skip earlier partial revocations. SSSS, cross-signing and backups remain.
func (c *Client) RevokeStorageAccess(ctx context.Context, subject, tenant string) error {
	return c.eachStorageUser(ctx, subject, tenant, func(mxid string) error { return c.setUserAccess(ctx, mxid, true, false) })
}

// AbrirCuentaHumana vuelve a abrir en Synapse la cuenta de Rooms de una persona
// (@sytue_<sub>), y solo esa: las de almacenamiento se reabren al volver a
// usarlas, bajo la puerta del espejo (EnsureStorageUser), igual que tras una
// activación. La usa el almacén al deshacer la marca de una retirada síncrona que
// llegó a cerrarla (domain.CierreEnSynapse). Abrir una cuenta que no está cerrada
// vale como hecho, también la de un administrador de Synapse.
func (c *Client) AbrirCuentaHumana(ctx context.Context, subject string) error {
	mxid, err := c.UserID(subject)
	if err != nil {
		return domain.ErrInvalidInput
	}
	return c.setUserAccess(ctx, mxid, false, false)
}

// CerrarCuentaHumana vuelve a cerrarla si, después de abrirla, la marca no se
// pudo deshacer (entró otra orden): mejor cerrada y negada que abierta en
// Synapse con el espejo negando. No anota nada: no es la orden la que cierra.
func (c *Client) CerrarCuentaHumana(ctx context.Context, subject string) error {
	mxid, err := c.UserID(subject)
	if err != nil {
		return domain.ErrInvalidInput
	}
	return c.setUserAccess(ctx, mxid, true, false)
}

func (c *Client) resumeStorageUser(ctx context.Context, mxid string) error {
	if err := c.suspendStorageUser(ctx, mxid, false); err != nil {
		return err
	}
	return c.call(ctx, http.MethodPut, "/_synapse/admin/v2/users/"+url.PathEscape(mxid), map[string]bool{"locked": false, "logout_devices": false}, nil)
}

// setUserAccess cierra (blocked) o abre una cuenta de Synapse. Con humana, y si
// la cuenta estaba abierta, anota el cierre en el contexto antes del primer PUT
// (domain.AnotarCierreEnSynapse), para que deshacer la marca de la orden sepa que
// tiene que volver a abrirla.
func (c *Client) setUserAccess(ctx context.Context, mxid string, blocked, humana bool) error {
	base := "/_synapse/admin/v2/users/" + url.PathEscape(mxid)
	var user struct {
		Name        string `json:"name"`
		Admin       *bool  `json:"admin"`
		Deactivated bool   `json:"deactivated"`
		Locked      *bool  `json:"locked"`
		Suspended   *bool  `json:"suspended"`
	}
	err := c.call(ctx, http.MethodGet, base, nil, &user)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.Name != mxid || user.Admin == nil {
		return domain.ErrConflict
	}
	if *user.Admin {
		// A un administrador de Synapse no se le toca nada: bloquearlo es un
		// conflicto, antes de cualquier PUT. Por eso desbloquear a uno que no está
		// bloqueado ni suspendido no tiene nada que deshacer y vale como hecho; si
		// no, la activación con la que Sytue ID compensa una suspensión que chocó
		// con este mismo 409 fallaba igual para siempre, y el espejo de Rooms se
		// quedaba denegado con la cuenta activa. Si está bloqueado o suspendido
		// (no fue Rooms) o Synapse no lo dice, sigue siendo un conflicto.
		if !blocked && user.Locked != nil && !*user.Locked && user.Suspended != nil && !*user.Suspended {
			return nil
		}
		return domain.ErrConflict
	}
	if user.Deactivated {
		return nil
	}
	if !blocked {
		return c.resumeStorageUser(ctx, mxid)
	}
	// Solo se anota lo que esta orden abre y cierra: una cuenta que ya estaba
	// bloqueada o suspendida (otra retirada anterior) se queda como estaba si la
	// marca se deshace. Un campo que Synapse no devuelve es que no lo soporta.
	if humana && !estaPuesto(user.Locked) && !estaPuesto(user.Suspended) {
		domain.AnotarCierreEnSynapse(ctx)
	}
	// Lock before listing devices: existing requests and new logins are refused
	// while all known device tokens are invalidated. Never deactivate an account:
	// deactivation would delete its independent recovery and cross-signing data.
	if err := c.call(ctx, http.MethodPut, base, map[string]bool{"locked": true, "logout_devices": false}, nil); err != nil {
		return err
	}
	if err := c.suspendStorageUser(ctx, mxid, true); err != nil {
		return err
	}
	return c.revokeUserDevices(ctx, base)
}

// estaPuesto dice si un indicador de Synapse (locked, suspended) está a true.
func estaPuesto(b *bool) bool { return b != nil && *b }

func (c *Client) revokeUserDevices(ctx context.Context, base string) error {
	var response struct {
		Devices *[]struct {
			ID string `json:"device_id"`
		} `json:"devices"`
		Total *int `json:"total"`
	}
	if err := c.call(ctx, http.MethodGet, base+"/devices", nil, &response); err != nil {
		return err
	}
	if response.Devices == nil || response.Total == nil || len(*response.Devices) != *response.Total {
		return domain.ErrMatrixUnavailable
	}
	ids := make([]string, 0, len(*response.Devices))
	seen := map[string]bool{}
	for _, device := range *response.Devices {
		if device.ID == "" || len(device.ID) > 512 || strings.ContainsAny(device.ID, "\x00\r\n") || seen[device.ID] {
			return domain.ErrMatrixUnavailable
		}
		seen[device.ID] = true
		ids = append(ids, device.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	return c.revokeDeviceIDs(ctx, base, ids)
}

func (c *Client) revokeDeviceIDs(ctx context.Context, base string, ids []string) error {
	return c.call(ctx, http.MethodPost, base+"/delete_devices", map[string]any{"devices": ids}, nil)
}
