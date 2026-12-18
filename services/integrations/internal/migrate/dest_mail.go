// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package migrate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SytueMail es el destino del buzón. Habla la API pública de Sytue Mail —no su
// base de datos—, así que la migración hereda sus cuotas, el indexado de hilos y
// su auditoría, y un correo importado se comporta exactamente igual que uno
// recibido.
//
// UNA llamada por mensaje: POST /api/v1/messages/import con el .eml en el cuerpo y
// la carpeta, la fecha original y el estado en la cabecera X-Sytue-Import. Antes
// eran dos (subir el blob y Email/import), y la subida dejaba el MIME en claro en
// el servidor antes de saber adónde iba: con el buzón de la persona en la bóveda
// (cifrado de extremo a extremo) eso no puede pasar, y la importación fallaba
// siempre.
//
// La pasarela NO sabe si el buzón está en la bóveda ni le hace falta: la petición
// es la misma. Sytue Mail lo decide bajo el mismo cerrojo que el correo que llega
// por SMTP: lo guarda como siempre, o lo sella para la clave de la persona y lo
// deja en su cola de entrada, de la que lo recoge un dispositivo suyo. La única
// diferencia que se ve desde aquí es 201 o 202, y las dos son «hecho».
type SytueMail struct {
	base  string
	token TokenSource
	hc    *http.Client
}

// NewSytueMail construye el cliente de Sytue Mail. hc es opcional.
func NewSytueMail(baseURL string, token TokenSource, hc *http.Client) *SytueMail {
	if hc == nil {
		hc = &http.Client{Timeout: 2 * time.Minute}
	}
	return &SytueMail{base: strings.TrimRight(baseURL, "/"), token: token, hc: hc}
}

// EnsureFolder ya no crea nada en el destino: devuelve la descripción de la
// carpeta (su papel y su nombre) que ImportMessage manda con cada mensaje, y Sytue
// Mail elige o crea la carpeta al importar. Tiene que ser así para la bóveda, donde
// el servidor ni ve las carpetas ni puede crearlas: las crea el dispositivo que
// recibe. Las carpetas con papel (bandeja, enviados…) se siguen reconociendo por el
// papel y no por el nombre, para que «Recibidos» no acabe al lado de la Entrada.
//
// Consecuencia: una carpeta VACÍA del origen ya no aparece en el destino; aparece
// con su primer mensaje.
func (s *SytueMail) EnsureFolder(_ context.Context, f MailFolder) (string, error) {
	folder := url.Values{}
	if f.Role != "" {
		folder.Set("mailboxRole", strings.ToLower(f.Role))
	}
	if f.Name != "" {
		folder.Set("mailboxName", f.Name)
	}
	if len(folder) == 0 {
		return "", fmt.Errorf("%w: la carpeta %q no tiene nombre ni papel", ErrUnimportable, f.ID)
	}
	return folder.Encode(), nil
}

// ImportMessage importa el .eml en la carpeta indicada, conservando la fecha y el
// estado que traía del origen.
func (s *SytueMail) ImportMessage(ctx context.Context, folderID string, raw []byte, m MailMessage) (string, error) {
	params, err := url.ParseQuery(folderID)
	if err != nil {
		return "", fmt.Errorf("%w: carpeta de destino ilegible", ErrUnimportable)
	}
	// En orden fijo (no un mapa): la misma petición para el mismo mensaje.
	for _, keyword := range []struct {
		name string
		on   bool
	}{{"$seen", m.Seen}, {"$flagged", m.Flagged}, {"$draft", m.Draft}} {
		if keyword.on {
			params.Add("keyword", keyword.name)
		}
	}
	if !m.ReceivedAt.IsZero() {
		params.Set("receivedAt", m.ReceivedAt.UTC().Format(time.RFC3339))
	}
	hdr := http.Header{"Content-Type": {"message/rfc822"}, "X-Sytue-Import": {params.Encode()}}
	var out struct {
		ID string `json:"id"`
	}
	err = s.call(ctx, http.MethodPost, "/api/v1/messages/import", bytes.NewReader(raw), hdr, &out)
	var se *suiteError
	if asSuiteError(err, &se) && definitiveImport(se.status) {
		// Que el destino lo rechace por el propio mensaje (no es un correo, es
		// demasiado grande, no cabe en la cuota) es definitivo: reintentarlo daría
		// lo mismo. Lo demás (503 porque ningún dispositivo de la bóveda puede
		// recibir todavía, 5xx) se reintenta en otra pasada.
		return "", fmt.Errorf("%w: Sytue Mail no acepta este mensaje: %s", ErrUnimportable, se.msg)
	}
	if err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("migrate: Sytue Mail no devolvió el identificador del mensaje importado")
	}
	return out.ID, nil
}

func definitiveImport(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusRequestEntityTooLarge || status == http.StatusInsufficientStorage
}

// call emite una petición autenticada a Sytue Mail y decodifica su JSON.
func (s *SytueMail) call(ctx context.Context, method, path string, body io.Reader, hdr http.Header, dst any) error {
	token, err := s.token(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, body)
	if err != nil {
		return err
	}
	for k, vs := range hdr {
		req.Header[k] = vs
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := s.hc.Do(req)
	if err != nil {
		return fmt.Errorf("migrate: %s %s: %w", method, redactPath(s.base+path), err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("migrate: Sytue Mail rechazó la escritura (HTTP %d): el permiso para escribir en el buzón de destino no es válido; comprueba que esa persona sigue activa y reanuda el trabajo", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &suiteError{status: resp.StatusCode, msg: strings.TrimSpace(string(msg)), service: "Sytue Mail"}
	}
	if dst == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSONBytes)).Decode(dst); err != nil {
		return fmt.Errorf("migrate: respuesta de Sytue Mail ilegible: %w", err)
	}
	return nil
}

var _ MailDestination = (*SytueMail)(nil)
