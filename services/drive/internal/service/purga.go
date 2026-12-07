// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// EL ALMACÉN PROPIO DE UNA ORGANIZACIÓN PURGADA (ADR 0054, enmienda del
// 2026-12-04). Lo que guardaba en su propio almacén se queda allí: es suyo. Lo
// que se desmonta es el túnel de su NAS, que es del proxy de la plataforma: el
// gancho de la base (mig. 0045) lo anota como `tunel-nas:<slug>:<sitio>:<recurso>`.

// PrefijoTunelNAS es la forma de la clave que el gancho anota por el túnel.
const PrefijoTunelNAS = "tunel-nas:"

// AlmacenDePurga es el almacén del trabajador de purga de Drive: los objetos van
// a `objetos` y el túnel del NAS, al proxy de la plataforma.
func (s *Service) AlmacenDePurga(objetos purgatenant.Almacen) purgatenant.Almacen {
	a := almacenDePurga{Almacen: objetos}
	if s.router != nil {
		a.tunel = s.router.tunnel
	}
	return a
}

type almacenDePurga struct {
	purgatenant.Almacen
	tunel *tunnelClient
}

// BorrarClave desmonta el túnel si la clave es `tunel-nas:`, y si no borra el
// objeto. Sin llave del proxy un túnel anotado no se da por desmontado: existía
// cuando se anotó, y la orden se queda abierta hasta que alguien lo mire.
func (a almacenDePurga) BorrarClave(ctx context.Context, clave string) error {
	resto, esTunel := strings.CutPrefix(clave, PrefijoTunelNAS)
	if !esTunel {
		return a.Almacen.BorrarClave(ctx, clave)
	}
	partes := strings.Split(resto, ":")
	if len(partes) != 3 {
		return fmt.Errorf("drive: clave de túnel mal formada: %q", clave)
	}
	t, err := tenancy.New(partes[0])
	sitio, err1 := strconv.Atoi(partes[1])
	recurso, err2 := strconv.Atoi(partes[2])
	if err != nil || err1 != nil || err2 != nil || sitio < 0 || recurso < 0 {
		return fmt.Errorf("drive: clave de túnel mal formada: %q", clave)
	}
	if a.tunel == nil {
		return fmt.Errorf("drive: el túnel del NAS de %s sigue montado y no hay llave del proxy para desmontarlo", t.Slug)
	}
	return a.tunel.desmontarDePurga(ctx, t.Slug, sitio, recurso)
}

// desmontarDePurga desmonta el túnel del NAS de una organización purgada. Los
// ids son del proxy: antes de borrar comprueba que el sitio y el recurso se
// siguen llamando `nas-<slug>`, como los creó ConnectNAS, para no llevarse
// nunca el túnel de otra organización si el proxy hubiera reutilizado un id. El
// que ya no existe, o ya no es suyo, cuenta como desmontado.
func (c *tunnelClient) desmontarDePurga(ctx context.Context, slug string, sitio, recurso int) error {
	nombre := "nas-" + slug
	suyo := func(ruta string, id int) (int, error) {
		if id <= 0 {
			return 0, nil
		}
		var obj struct {
			Name string `json:"name"`
		}
		err := c.do(ctx, http.MethodGet, fmt.Sprintf("%s/%d", ruta, id), nil, &obj)
		switch {
		case esNoEncontrado(err):
			return 0, nil
		case err != nil:
			return 0, err
		case obj.Name != nombre:
			return 0, nil
		}
		return id, nil
	}
	recurso, errR := suyo("/resource", recurso)
	sitio, errS := suyo("/site", sitio)
	if err := errors.Join(errR, errS); err != nil {
		return err
	}
	return c.borrar(ctx, sitio, recurso)
}
