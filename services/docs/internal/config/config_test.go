// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package config

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/brainpool"
)

// clearDocsEnv limpia todas las variables que Load puede leer, para que los
// tests sean deterministas frente al entorno del CI.
func clearDocsEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"SYTUE_DOCS_ENV", "SYTUE_DOCS_HTTP_ADDR", "SYTUE_DOCS_LOG_LEVEL",
		"SYTUE_DOCS_LOG_FORMAT", "SYTUE_DOCS_SHUTDOWN_TIMEOUT", "SYTUE_DOCS_VERSION",
		"SYTUE_DOCS_DATABASE_URL", "SYTUE_DOCS_OIDC_ISSUER", "SYTUE_DOCS_OIDC_JWKS_URL",
		"SYTUE_DOCS_OIDC_AUDIENCE", "SYTUE_DOCS_S3_ENDPOINT", "SYTUE_DOCS_S3_REGION",
		"SYTUE_DOCS_S3_ACCESS_KEY", "SYTUE_DOCS_S3_SECRET_KEY", "SYTUE_DOCS_S3_USE_SSL",
		"SYTUE_DOCS_S3_BUCKET", "SYTUE_DOCS_SNAPSHOT_INLINE_LIMIT",
		"SYTUE_DOCS_SECRET_ENC_KEY", "SYTUE_DOCS_DRAGONFLY_URL",
		"SYTUE_DOCS_INTEGRATIONS_URL",
		"SYTUE_DOCS_RESOURCE_SOURCE_SECRET", "SYTUE_DOCS_RESOURCE_SESSION_SECRET",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error inesperado: %v", err)
	}
	if cfg.Base.ServiceName != "sytue-docs" {
		t.Errorf("ServiceName = %q", cfg.Base.ServiceName)
	}
	if cfg.Base.HTTPAddr != ":8083" {
		t.Errorf("HTTPAddr default = %q, want :8083", cfg.Base.HTTPAddr)
	}
	if cfg.DatabaseURL != "postgres://localhost/docs" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.OIDCIssuer != "https://id.sytue.eu" {
		t.Errorf("OIDCIssuer default = %q", cfg.OIDCIssuer)
	}
	if cfg.OIDCAudience != "sytue-docs" {
		t.Errorf("OIDCAudience default = %q", cfg.OIDCAudience)
	}
	if cfg.S3Region != "fr-par" {
		t.Errorf("S3Region default = %q", cfg.S3Region)
	}
	if cfg.S3Bucket != "docs-blobs" {
		t.Errorf("S3Bucket default = %q", cfg.S3Bucket)
	}
	if cfg.S3UseSSL {
		t.Error("S3UseSSL default debe ser false")
	}
	if cfg.SnapshotInlineLimit != 256*1024 {
		t.Errorf("SnapshotInlineLimit default = %d", cfg.SnapshotInlineLimit)
	}
	if cfg.IntegrationsURL != "http://integrations:8093" {
		t.Errorf("IntegrationsURL default = %q", cfg.IntegrationsURL)
	}
	if cfg.S3Configured() {
		t.Error("S3Configured debe ser false sin credenciales")
	}
}

func TestLoadOverrides(t *testing.T) {
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://db/docs")
	t.Setenv("SYTUE_DOCS_HTTP_ADDR", ":9000")
	t.Setenv("SYTUE_DOCS_OIDC_ISSUER", "https://id.example.com")
	t.Setenv("SYTUE_DOCS_OIDC_JWKS_URL", "https://id.example.com/jwks")
	t.Setenv("SYTUE_DOCS_S3_ENDPOINT", "https://s3.example.com")
	t.Setenv("SYTUE_DOCS_S3_ACCESS_KEY", "ak")
	t.Setenv("SYTUE_DOCS_S3_SECRET_KEY", "sk")
	t.Setenv("SYTUE_DOCS_S3_USE_SSL", "true")
	t.Setenv("SYTUE_DOCS_SNAPSHOT_INLINE_LIMIT", "1024")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error inesperado: %v", err)
	}
	if cfg.Base.HTTPAddr != ":9000" {
		t.Errorf("HTTPAddr override = %q, want :9000", cfg.Base.HTTPAddr)
	}
	if cfg.OIDCJWKSURL != "https://id.example.com/jwks" {
		t.Errorf("OIDCJWKSURL = %q", cfg.OIDCJWKSURL)
	}
	if !cfg.S3UseSSL {
		t.Error("S3UseSSL debe ser true")
	}
	if cfg.SnapshotInlineLimit != 1024 {
		t.Errorf("SnapshotInlineLimit = %d", cfg.SnapshotInlineLimit)
	}
	if !cfg.S3Configured() {
		t.Error("S3Configured debe ser true con endpoint+credenciales")
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	clearDocsEnv(t)
	if _, err := Load(); err == nil {
		t.Fatal("Load() debe fallar sin DATABASE_URL")
	}
}

func TestLoadSecretEncKey(t *testing.T) {
	// Sin la variable: SecretEncKey nil (cifrado deshabilitado, arranque OK).
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() sin clave: %v", err)
	}
	if cfg.SecretEncKey != nil {
		t.Errorf("SecretEncKey debe ser nil sin la variable, got %d bytes", len(cfg.SecretEncKey))
	}

	// Clave válida (base64 estándar de 32 bytes) → 32 bytes decodificados.
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	t.Setenv("SYTUE_DOCS_SECRET_ENC_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAEE=")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() con clave válida: %v", err)
	}
	if len(cfg.SecretEncKey) != 32 {
		t.Fatalf("SecretEncKey = %d bytes, want 32", len(cfg.SecretEncKey))
	}

	// Longitud incorrecta tras decodificar (16 bytes) → error de configuración.
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	t.Setenv("SYTUE_DOCS_SECRET_ENC_KEY", "AAAAAAAAAAAAAAAAAAAAAA==") // 16 bytes
	if _, err := Load(); err == nil {
		t.Fatal("Load() debe fallar con clave de longitud != 32")
	}

	// Base64 inválido → error de configuración.
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	t.Setenv("SYTUE_DOCS_SECRET_ENC_KEY", "no-es-base64-válido!!!")
	if _, err := Load(); err == nil {
		t.Fatal("Load() debe fallar con base64 inválido")
	}
}

func TestResourceSourceCredentialsArePairedAndCanonical(t *testing.T) {
	for _, test := range []struct {
		name, source, session string
		wantOK                bool
	}{
		{"off", "", "", true},
		{"source-only", strings.Repeat("a", 64), "", false},
		{"session-only", "", strings.Repeat("b", 64), false},
		{"invalid-source", "invalid", strings.Repeat("b", 64), false},
		{"invalid-session", strings.Repeat("a", 64), strings.Repeat("B", 64), false},
		{"configured", strings.Repeat("a", 64), strings.Repeat("b", 64), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			clearDocsEnv(t)
			t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
			t.Setenv("SYTUE_DOCS_RESOURCE_SOURCE_SECRET", test.source)
			t.Setenv("SYTUE_DOCS_RESOURCE_SESSION_SECRET", test.session)
			got, err := Load()
			if (err == nil) != test.wantOK {
				t.Fatal("resource source configuration state", test.name, err)
			}
			if err == nil && (got.ResourceSourceSecret != test.source || got.ResourceSessionSecret != test.session) {
				t.Fatal("canonical prefixed source credentials were not loaded")
			}
		})
	}
}

// TestRevocacionEnLineaApagadaPorDefecto: preguntar al emisor sale a la red y le
// dice qué certificado se mira; solo se hace si quien despliega lo pide (ADR 0093).
func TestRevocacionEnLineaApagadaPorDefecto(t *testing.T) {
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	t.Setenv("SYTUE_DOCS_FIRMA_REVOCACION_EN_LINEA", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error inesperado: %v", err)
	}
	if cfg.FirmaRevocacionEnLinea {
		t.Fatal("la revocación en línea viene encendida sin pedirla")
	}
	t.Setenv("SYTUE_DOCS_FIRMA_REVOCACION_EN_LINEA", "true")
	if cfg, err = Load(); err != nil || !cfg.FirmaRevocacionEnLinea {
		t.Fatalf("pedida, no se enciende: %v", err)
	}
}

// TestAnclasEnCurvaBrainpool: AppendCertsFromPEM de x509 se salta un certificado
// cuya curva no conoce, y con una autoridad alemana en brainpool el servicio no
// arrancaba («no trae ningún certificado PEM»).
func TestAnclasEnCurvaBrainpool(t *testing.T) {
	clearDocsEnv(t)
	t.Setenv("SYTUE_DOCS_DATABASE_URL", "postgres://localhost/docs")
	ancla, err := os.ReadFile("../../../../apps/nucleo/brainpool/testdata/autoridad-p384.crt")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYTUE_DOCS_FIRMA_ANCLAS", string(ancla))
	t.Setenv("SYTUE_DOCS_SELLO_ANCLAS", string(ancla))
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error inesperado: %v", err)
	}
	b, err := os.ReadFile("../../../../apps/nucleo/brainpool/testdata/firmante-p256.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloque, _ := pem.Decode(b)
	firmante, err := brainpool.ParseCertificate(bloque.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	for _, pool := range []*x509.CertPool{cfg.FirmaAnclas, cfg.SelloAnclas} {
		if _, err := firmante.Verify(x509.VerifyOptions{Roots: pool}); err != nil {
			t.Fatalf("la autoridad brainpool no hace de ancla: %v", err)
		}
	}
}
