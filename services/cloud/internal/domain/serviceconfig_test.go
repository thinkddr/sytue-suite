// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateServiceConfig(t *testing.T) {
	for _, c := range []struct {
		name string
		kind ServiceKind
		cfg  map[string]string
		ok   bool
	}{
		{"vacía", ServiceStorage, nil, true},
		{"cron con lo suyo", ServiceCron, map[string]string{"schedule": "0 3 * * *", "url": "https://a.example/x"}, true},
		{"worker con réplicas", ServiceWorker, map[string]string{"image": "r/web:1", "replicas": "2"}, true},
		{"bucket de otro", ServiceStorage, map[string]string{"bucket": "sytue-app-ajeno"}, false},
		{"host de otro", ServiceApp, map[string]string{"web_host": "ajeno.app.apps.example"}, false},
		{"estado", ServiceJob, map[string]string{"state": "succeeded"}, false},
		{"clave de otro tipo", ServiceFunctions, map[string]string{"schedule": "0 3 * * *"}, false},
		{"carácter nulo", ServiceWorker, map[string]string{"command": "a\x00b"}, false},
		{"valor enorme", ServiceWorker, map[string]string{"command": strings.Repeat("a", maxServiceConfigValue+1)}, false},
		{"tipo desconocido", ServiceKind("x"), map[string]string{"image": "a"}, false},
	} {
		if err := ValidateServiceConfig(c.kind, c.cfg); (err == nil) != c.ok || (err != nil && !errors.Is(err, ErrInvalidInput)) {
			t.Errorf("%s: err = %v, ok = %v", c.name, err, c.ok)
		}
	}
	for _, k := range []ServiceKind{
		ServicePostgres, ServiceStorage, ServiceFunctions, ServiceCron, ServiceJob, ServiceWorker, ServiceAuth, ServiceApp,
	} {
		if _, ok := serviceConfigKeys[k]; !ok {
			t.Errorf("el tipo %s no dice qué configuración admite", k)
		}
	}
}

func TestValidateBackupRetention(t *testing.T) {
	for v, want := range map[string]error{
		"": nil, "1": nil, "14": nil, "15": ErrQuotaExceeded, "0": ErrInvalidInput, "-3": ErrInvalidInput, "siete": ErrInvalidInput,
	} {
		if err := ValidateBackupRetention(v, 14); !errors.Is(err, want) {
			t.Errorf("%q: err = %v, se esperaba %v", v, err, want)
		}
	}
}
