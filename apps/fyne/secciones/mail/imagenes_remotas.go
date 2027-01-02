// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"net/mail"
	"slices"
	"strings"
	"sync"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const (
	claveRemitentesConfiados = "sytue.mail.trustedSenders"
	topeImagenRemota         = 10 << 20
	topeCacheImagenes        = 256
)

// imagenesRemotasPrivadas implementa `mailUI.ImagenesRemotas` para el buzón privado
// (bóveda/Matrix): descarga imágenes remotas por HTTPS público (reutilizando el marcado
// anti-SSRF de `api.FetchPublicHTTPSImage`) y guarda los remitentes de confianza por
// persona en este dispositivo (`sesion.PorPersona`).
type imagenesRemotasPrivadas struct {
	prefs mailUI.AlmacenAjustes
	bajar func(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error)
	mu    sync.Mutex
	cache map[string][]byte
}

func nuevasImagenesRemotas(prefs mailUI.AlmacenAjustes) *imagenesRemotasPrivadas {
	return &imagenesRemotasPrivadas{
		prefs: prefs,
		bajar: api.FetchPublicHTTPSImage,
		cache: map[string][]byte{},
	}
}

func (r *imagenesRemotasPrivadas) ImagenRemota(ctx context.Context, direccion string) ([]byte, error) {
	r.mu.Lock()
	if datos, ok := r.cache[direccion]; ok {
		r.mu.Unlock()
		return datos, nil
	}
	r.mu.Unlock()
	datos, err := r.bajar(ctx, direccion, topeImagenRemota)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	if len(r.cache) >= topeCacheImagenes {
		clear(r.cache)
	}
	r.cache[direccion] = datos
	r.mu.Unlock()
	return datos, nil
}

func (r *imagenesRemotasPrivadas) RemitenteConfiado(_ context.Context, direccion string) bool {
	d := strings.ToLower(strings.TrimSpace(direccion))
	if d == "" || r.prefs == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.leerConfiados(), d)
}

func (r *imagenesRemotasPrivadas) ConfiarRemitente(_ context.Context, direccion string) error {
	d := strings.ToLower(strings.TrimSpace(direccion))
	if _, err := mail.ParseAddress(d); err != nil {
		return err
	}
	if r.prefs == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := r.leerConfiados()
	if slices.Contains(lista, d) {
		return nil
	}
	lista = append(lista, d)
	slices.Sort(lista)
	if datos, err := json.Marshal(lista); err == nil {
		r.prefs.Poner(claveRemitentesConfiados, string(datos))
	}
	return nil
}

// Confiados y DejarDeConfiar son la fila «Remitentes de confianza» de Ajustes.
func (r *imagenesRemotasPrivadas) Confiados() []string {
	if r.prefs == nil {
		return []string{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := append([]string{}, r.leerConfiados()...)
	slices.Sort(lista)
	return lista
}

func (r *imagenesRemotasPrivadas) DejarDeConfiar(direccion string) error {
	d := strings.ToLower(strings.TrimSpace(direccion))
	if r.prefs == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := slices.DeleteFunc(r.leerConfiados(), func(x string) bool { return x == d })
	datos, err := json.Marshal(append([]string{}, lista...))
	if err == nil {
		r.prefs.Poner(claveRemitentesConfiados, string(datos))
	}
	return err
}

func (r *imagenesRemotasPrivadas) leerConfiados() []string {
	var lista []string
	if crudo := r.prefs.Leer(claveRemitentesConfiados); crudo != "" {
		_ = json.Unmarshal([]byte(crudo), &lista)
	}
	return lista
}
