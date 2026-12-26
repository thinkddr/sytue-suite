// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// maxServiceConfigValue acota cada valor de la configuración de un servicio. Un
// comando largo de verdad ocupa unos cientos de bytes; 8 KiB deja sitio al cuerpo de
// una tarea que llama a una URL.
const maxServiceConfigValue = 8 << 10

// PublicREST dice si la configuración de una base publica su API de datos en Internet.
func PublicREST(cfg map[string]string) bool {
	switch strings.ToLower(strings.TrimSpace(cfg["public_rest"])) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// serviceConfigKeys son las claves de config_json que decide el CLIENTE en cada tipo
// de servicio. Todas las demás (host, web_host, bucket, rest_url, state…) las escribe
// el aprovisionamiento.
//
// Las dos mitades viven en el mismo mapa, así que hace falta decir cuál es cuál: con
// la entrada libre, un PATCH con el `web_host` de otra organización publicaba un
// Ingress propio en la dirección de ella y se llevaba parte de su tráfico.
var serviceConfigKeys = map[ServiceKind][]string{
	ServicePostgres:  {"pvc_size", "backup_schedule", "backup_retention_days", "public_rest"},
	ServiceStorage:   {},
	ServiceAuth:      {},
	ServiceApp:       {"app_id"},
	ServiceFunctions: {"image", "command"},
	ServiceCron:      {"schedule", "url", "method", "body", "content_type", "image", "command"},
	ServiceWorker:    {"image", "command", "replicas"},
	ServiceJob: {
		"image", "command", "parallelism", "completions", "backoff_limit", "active_deadline_seconds",
	},
}

// ValidateServiceConfig comprueba la configuración que manda el cliente para un
// servicio del tipo dado: solo las claves que le tocan, y valores que se puedan
// guardar y pasar a un contenedor.
func ValidateServiceConfig(kind ServiceKind, cfg map[string]string) error {
	allowed := serviceConfigKeys[kind]
	for k, v := range cfg {
		if !slices.Contains(allowed, k) {
			if len(allowed) == 0 {
				return fmt.Errorf("%w: un servicio %s no lleva configuración (sobra %q)", ErrInvalidInput, kind, k)
			}
			return fmt.Errorf("%w: %q no se puede fijar en un servicio %s; se admiten: %s",
				ErrInvalidInput, k, kind, strings.Join(allowed, ", "))
		}
		if len(v) > maxServiceConfigValue {
			return fmt.Errorf("%w: %q es demasiado largo (máximo %d bytes)", ErrInvalidInput, k, maxServiceConfigValue)
		}
		if strings.ContainsRune(v, 0) {
			return fmt.Errorf("%w: %q lleva un carácter nulo", ErrInvalidInput, k)
		}
	}
	return nil
}

// ValidateBackupRetention comprueba los días que se conservan las copias: un entero
// entre 1 y los del plan. Vacío es válido (los del plan).
func ValidateBackupRetention(days string, maxDays int) error {
	if days == "" {
		return nil
	}
	n, err := strconv.Atoi(days)
	if err != nil || n < 1 {
		return fmt.Errorf("%w: los días de retención de copias deben ser un entero desde 1", ErrInvalidInput)
	}
	if maxDays > 0 && n > maxDays {
		return fmt.Errorf("%w: tu plan conserva las copias %d días como mucho", ErrQuotaExceeded, maxDays)
	}
	return nil
}
