// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cloudhttp

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	pcfg "git.sytue.eu/sytue/one/platform/pkg/config"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/cloud/internal/domain"
	"git.sytue.eu/sytue/one/services/cloud/internal/runtime"
)

// wsOriginPatterns es la allowlist de hosts admitidos en el handshake del WS de
// terminal/exec. Lista cerrada de primera parte (platform/pkg/config), nunca un
// comodín de zona: bajo sytue.eu viven también los dominios donde Cloud ejecuta
// el código de sus clientes. Depende del entorno: en prod no entran los hosts
// `.localhost` de desarrollo.
func wsOriginPatterns(env pcfg.Environment) []string {
	return strings.Split(pcfg.FirstPartyWebSocketHosts(env), ",")
}

// StreamDeploymentLogs emite logs en vivo vía SSE.
func (h *Handlers) StreamDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid project id."))
		return
	}
	depID, err := uuid.Parse(chi.URLParam(r, "deploymentId"))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid deployment id."))
		return
	}

	// Sin los plazos del servidor: con su WriteTimeout el log moría a los 30 s.
	flusher, ok := httpx.AbrirSSE(w)
	if !ok {
		httpx.Fail(w, r, httpx.ErrInternal.WithMessage("Streaming is not supported."))
		return
	}

	// El flujo no vive más que la sesión con la que se abrió (COM-08): al volver a conectar,
	// la nueva dice qué puede ver la persona AHORA. En estos registros hay de todo.
	claims, _ := authn.FromContext(r.Context())
	ctx, cancel := authn.HastaQueCaduque(r.Context(), claims)
	defer cancel()
	pr, pw := io.Pipe()
	defer pr.Close()
	go func() {
		defer pw.Close()
		if err := h.svc.StreamDeploymentLogs(ctx, projectID, depID, pw); err != nil && ctx.Err() == nil {
			// El detalle es nuestro (nombres de pods, la dirección del clúster).
			log.From(ctx).Warn("stream de logs", "deployment_id", depID, "error", err)
			_, _ = io.WriteString(pw, "error: the logs of this deployment are not available right now\n")
		}
	}()

	writeLogFrames(ctx, w, flusher, pr, logKeepAlive)
}

// logKeepAlive es cada cuánto se escribe algo en un registro callado: los proxies de en
// medio cierran una conexión por la que no pasa nada, y una app que no escribe en un
// minuto es lo normal.
const logKeepAlive = 15 * time.Second

// maxLogFrame acota lo que se emite en un solo evento SSE. Los logs los escribe
// CÓDIGO DEL CLIENTE: sin tope, una app que escupiera megabytes sin un solo salto
// de línea haría crecer el búfer del control-plane sin límite. Al topar, la línea
// se parte en varios eventos —se ve fea pero se ve— en vez de tumbar el proceso.
const maxLogFrame = 8 * 1024

// writeLogFrames emite UNA LÍNEA POR EVENTO SSE, que es lo que promete el contrato
// («cada línea de log llega como `data: <línea>`») y lo que exige el protocolo.
//
// Antes se leía en bloques de 4 KiB y se envolvía el bloque entero en un
// `data: <bloque>\n\n`. Como el corte era por BYTES, cada bloque contenía muchos
// saltos de línea, y en SSE un salto dentro del evento TERMINA el campo: todas las
// líneas del bloque menos la primera quedaban sin el prefijo `data: `, y un cliente
// que siga la especificación —el `EventSource` de api-clients, sin ir más lejos—
// las descarta enteras. Es decir: se perdía casi todo el log y nadie lo notaba,
// porque el visor del dashboard traía su propio despiece a medida para compensarlo.
//
// Mientras no hay líneas manda un comentario cada `every`, que el cliente ignora.
func writeLogFrames(ctx context.Context, w io.Writer, flusher http.Flusher, r io.Reader, every time.Duration) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	frames := make(chan string)
	go func() {
		defer close(frames)
		br := bufio.NewReaderSize(r, maxLogFrame)
		for {
			line, err := br.ReadSlice('\n')
			// ErrBufferFull = línea más larga que el tope: se emite el trozo y se sigue.
			if frame := sseData(line); frame != "" {
				select {
				case frames <- frame:
				case <-ctx.Done():
					return
				}
			}
			if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
				return
			}
		}
	}()
	quiet := time.NewTicker(every)
	defer quiet.Stop()
	for {
		var out string
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-frames:
			if !ok {
				return
			}
			out = frame
			quiet.Reset(every)
		case <-quiet.C:
			out = ": keep-alive\n\n"
		}
		if _, err := io.WriteString(w, out); err != nil {
			return
		}
		flusher.Flush()
	}
}

// sseData construye el evento de una línea, o "" si no queda nada que enviar (un
// evento con data vacío no lo despacha el cliente, así que no se escribe).
//
// Se quitan TODOS los retornos de carro, no solo el del final de línea: en SSE un
// `\r` suelto también termina la línea, así que uno intercalado —los deja cualquier
// barra de progreso de npm o pip— rompería el marco y volvería a partir el evento.
func sseData(line []byte) string {
	line = bytes.TrimRight(line, "\r\n")
	if bytes.IndexByte(line, '\r') >= 0 {
		line = bytes.ReplaceAll(line, []byte("\r"), nil)
	}
	if len(line) == 0 {
		return ""
	}
	return "data: " + string(line) + "\n\n"
}

// ExecDeployment abre una sesión WS de terminal sobre el pod del deployment.
func (h *Handlers) ExecDeployment(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid project id."))
		return
	}
	depID, err := uuid.Parse(chi.URLParam(r, "deploymentId"))
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid deployment id."))
		return
	}
	if h.execSession == nil {
		httpx.Fail(w, r, httpx.ErrNotFound.WithMessage("The terminal is not available."))
		return
	}

	dep, err := h.svc.GetDeployment(r.Context(), depID)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	if dep.ProjectID != projectID {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	proj, err := h.svc.GetProject(r.Context(), projectID)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}

	// Validación de Origin por allowlist CERRADA (la misma que Rooms y docs):
	// solo el dashboard y demás orígenes de primera parte abren el terminal. Un
	// comodín de zona casaría *.apps.sytue.eu y *.preview.sytue.eu —las
	// publicaciones de clientes de este mismo servicio—, que jamás deben poder
	// abrir un exec contra un deployment.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Más el host de la propia petición —el de la organización—: ver httpx.WSOriginPatterns.
		OriginPatterns: httpx.WSOriginPatterns(r, wsOriginPatterns(h.cfg.Env)),
	})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	// Una shell en producción queda en la auditoría al abrirse y al cerrarse,
	// con su duración (CLOUD-14). El cierre usa un contexto propio: el de la
	// petición ya está cancelado cuando el cliente se va.
	abierto := time.Now()
	h.svc.AuditExec(r.Context(), projectID, depID, -1)
	defer func(ctx context.Context) {
		h.svc.AuditExec(ctx, projectID, depID, time.Since(abierto))
	}(context.WithoutCancel(r.Context()))

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	// Quien deja de ser administrador pierde también la terminal que tenía abierta. No se
	// corta al caducar la sesión, como el registro: una terminal no se puede reanudar.
	go h.watchExec(ctx, cancel, r)

	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	go func() {
		defer stdoutW.Close()
		defer stdinR.Close()
		_ = h.execSession.Run(ctx, dep, proj.Slug, stdinR, stdoutW, io.Discard)
	}()

	go func() {
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				_ = stdinW.Close()
				return
			}
			if _, err := stdinW.Write(data); err != nil {
				return
			}
		}
	}()

	copyTerminal(stdoutR, func(b []byte) error { return conn.Write(ctx, websocket.MessageText, b) })
}

// execRoles son los que pueden abrir una terminal (y seguir en ella).
var execRoles = []string{string(domain.RoleAdmin), string(domain.RoleOwner)}

// execRecheck es cada cuánto se comprueba que quien tiene una terminal abierta puede.
const execRecheck = time.Minute

func (h *Handlers) watchExec(ctx context.Context, stop context.CancelFunc, r *http.Request) {
	t := time.NewTicker(cmp.Or(h.execRecheck, execRecheck))
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !h.humanHasRole(r, execRoles...) {
				stop()
				return
			}
		}
	}
}

// copyTerminal pasa la salida de la terminal al navegador en mensajes de TEXTO, que solo
// admiten UTF-8 completo: lo que se lee corta por bytes, y una «ñ» partida entre dos
// lecturas llegaba rota —o cerraba la conexión, porque el navegador está obligado a
// hacerlo ante un mensaje de texto inválido—. Lo que sobra espera a la lectura siguiente.
func copyTerminal(r io.Reader, send func([]byte) error) {
	buf := make([]byte, 4096)
	n := 0
	for {
		k, err := r.Read(buf[n:])
		n += k
		whole := n
		if err == nil {
			whole = completeRunes(buf[:n])
		}
		if whole > 0 {
			if send(bytes.ToValidUTF8(buf[:whole], []byte("\uFFFD"))) != nil {
				return
			}
			n = copy(buf, buf[whole:n])
		}
		if err != nil {
			return
		}
	}
}

// completeRunes es cuánto de b se puede enviar sin partir su última runa.
func completeRunes(b []byte) int {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if utf8.RuneStart(b[i]) {
			if !utf8.FullRune(b[i:]) {
				return i
			}
			break
		}
	}
	return len(b)
}

// noopExecSession satisfies interface when exec is disabled.
type noopExecSession struct{}

func (noopExecSession) Run(context.Context, domain.Deployment, string, io.Reader, io.Writer, io.Writer) error {
	return fmt.Errorf("terminal no disponible")
}

var _ runtime.ExecSession = noopExecSession{}
