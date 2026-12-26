// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfilcms

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// Los mensajes y motivos esperados son los de apps/fyne/scripts/apple_perfil.py,
// comparados con él caso a caso antes de retirarlo (9258 combinaciones de perfil,
// derechos y argumentos con el doble de pruebas, y los CMS reales de
// tools/pruebasfyne/apple_perfil_test.go): misma salida, mismo código.

func motivo(err error) string {
	var inv *Invalido
	if errors.As(err, &inv) {
		return inv.Motivo
	}
	return ""
}

// der es un elemento DER con la longitud en forma corta o larga mínima.
func der(etiqueta byte, contenido ...[]byte) []byte {
	cuerpo := bytes.Join(contenido, nil)
	n := len(cuerpo)
	switch {
	case n < 128:
		return append([]byte{etiqueta, byte(n)}, cuerpo...)
	case n < 256:
		return append([]byte{etiqueta, 0x81, byte(n)}, cuerpo...)
	default:
		return append([]byte{etiqueta, 0x82, byte(n >> 8), byte(n)}, cuerpo...)
	}
}

// signedData es un ContentInfo SignedData con el contenido adjunto dado.
func signedData(contenido []byte, firmantes int, extra ...[]byte) []byte {
	infos := make([][]byte, 0, firmantes)
	for range firmantes {
		infos = append(infos, der(0x30, der(0x02, []byte{1})))
	}
	cuerpo := make([][]byte, 0, 4+len(extra))
	cuerpo = append(cuerpo, der(0x02, []byte{1}), der(0x31), der(0x30, der(0x06, oidData), der(0xa0, der(0x04, contenido))))
	cuerpo = append(cuerpo, extra...)
	cuerpo = append(cuerpo, der(0x31, infos...))
	return der(0x30, der(0x06, oidSignedData), der(0xa0, der(0x30, cuerpo...)))
}

func TestContenidoFirmadoExigeUnSignedDataEstricto(t *testing.T) {
	bueno := signedData([]byte("payload"), 1)
	if c, err := ContenidoFirmado(bueno); err != nil || string(c) != "payload" {
		t.Fatalf("CMS mínimo: %q, %v", c, err)
	}
	if c, err := ContenidoFirmado(signedData([]byte("p"), 1, der(0xa0), der(0xa1))); err != nil || string(c) != "p" {
		t.Fatalf("con certificados y CRL: %q, %v", c, err)
	}
	muchos := make([][]byte, 17)
	for i := range muchos {
		muchos[i] = der(0x05)
	}
	largo := signedData(bytes.Repeat([]byte("x"), 300), 1)
	for _, c := range []struct {
		que, motivo string
		datos       []byte
	}{
		{"vacío", "cms_der_invalid", nil},
		{"longitud indefinida", "cms_der_invalid", []byte{0x30, 0x80, 0, 0}},
		{"longitud larga con cero delante", "cms_der_nonminimal", []byte{0x30, 0x82, 0x00, 0x01, 0}},
		{"longitud larga para menos de 128", "cms_der_nonminimal", []byte{0x30, 0x81, 0x05, 1, 2, 3, 4, 5}},
		{"más largo que los datos", "cms_der_invalid", largo[:len(largo)-1]},
		{"datos detrás", "cms_content_info_invalid_or_trailing", append(append([]byte{}, bueno...), 0)},
		{"no es una secuencia", "cms_content_info_invalid_or_trailing", der(0x31)},
		{"más de 16 elementos", "cms_der_too_many_elements", der(0x30, muchos...)},
		{"otro tipo de contenido", "cms_signed_data_required", der(0x30, der(0x06, oidData), der(0xa0, der(0x30)))},
		{"SignedData vacío", "cms_signed_data_invalid", der(0x30, der(0x06, oidSignedData), der(0xa0, der(0x30)))},
		{"dos firmantes", "cms_exactly_one_signer_required", signedData([]byte("p"), 2)},
		{"sin firmantes", "cms_exactly_one_signer_required", signedData([]byte("p"), 0)},
		{"extra desconocido", "cms_signed_data_invalid", signedData([]byte("p"), 1, der(0xa2))},
		{"contenido vacío", "cms_attached_content_invalid", signedData(nil, 1)},
	} {
		if _, err := ContenidoFirmado(c.datos); motivo(err) != c.motivo {
			t.Errorf("%s: %v, quiero %s", c.que, err, c.motivo)
		}
	}
	separado := der(0x30, der(0x06, oidSignedData), der(0xa0, der(0x30, der(0x02, []byte{1}), der(0x31),
		der(0x30, der(0x06, oidData)), der(0x31, der(0x30)))))
	if _, err := ContenidoFirmado(separado); motivo(err) != "cms_attached_content_required" {
		t.Errorf("firma separada: %v", err)
	}
}

func TestLeerLimitadoSoloFicherosRegulares(t *testing.T) {
	dir := t.TempDir()
	escribir := func(n string, b []byte) string {
		ruta := filepath.Join(dir, n)
		if err := os.WriteFile(ruta, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return ruta
	}
	bueno := escribir("bueno", []byte("abc"))
	if b, err := LeerLimitado(bueno, 3); err != nil || string(b) != "abc" {
		t.Fatalf("%q, %v", b, err)
	}
	enlace := filepath.Join(dir, "enlace")
	if err := os.Symlink(bueno, enlace); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		que, ruta, motivo string
		limite            int64
	}{
		{"vacío", escribir("vacio", nil), "profile_input_invalid", 10},
		{"más del límite", bueno, "profile_input_invalid", 2},
		{"FIFO sin escritor (no bloquea)", fifo, "profile_input_invalid", 10},
		// Python: ELOOP, IsADirectoryError y FileNotFoundError, sin motivo.
		{"enlace simbólico", enlace, "", 10},
		{"directorio", dir, "", 10},
		{"no existe", filepath.Join(dir, "no"), "", 10},
	} {
		_, err := LeerLimitado(c.ruta, c.limite)
		if err == nil || motivo(err) != c.motivo {
			t.Errorf("%s: %v, quiero motivo %q", c.que, err, c.motivo)
		}
	}
}

func correr(t *testing.T, leer Lector, args ...string) (int, string, string) {
	t.Helper()
	var salida, errores bytes.Buffer
	codigo := Principal(args, &salida, &errores, leer)
	return codigo, salida.String(), errores.String()
}

func TestPrincipalArgumentosYMensajesComoApplePerfil(t *testing.T) {
	nunca := func(string, string) (any, error) {
		t.Fatal("no debía leer el perfil")
		return nil, errors.New("inalcanzable")
	}
	for _, c := range []struct {
		args  []string
		error string
	}{
		{nil, "profile_command_required"},
		{[]string{"otro"}, "profile_command_invalid"},
		{[]string{"decodificar", "a"}, "profile_decode_arguments_invalid"},
		{[]string{"decodificar", "a", "b", "c"}, "profile_decode_arguments_invalid"},
		{[]string{"verificar", "a", "b", "c"}, "profile_verify_arguments_invalid"},
		{[]string{"verificar", "a", "b", "c", "d", "e", "f", "g", "h"}, "profile_verify_arguments_invalid"},
	} {
		codigo, salida, errores := correr(t, nunca, c.args...)
		if codigo != 1 || salida != "" || errores != "::error::perfil CMS o derechos no válidos: "+c.error+"\n" {
			t.Errorf("%q: %d %q %q", c.args, codigo, salida, errores)
		}
	}
	falla := func(err error) Lector { return func(string, string) (any, error) { return nil, err } }
	if _, _, e := correr(t, falla(&Invalido{"openssl3_required"}), "decodificar", "f", "ios"); e != "::error::se requiere OpenSSL 3 existente\n" {
		t.Errorf("sin OpenSSL 3: %q", e)
	}
	// Un error ajeno (de OpenSSL, del fichero…) nunca publica su detalle.
	if _, _, e := correr(t, falla(errors.New("/ruta/secreta: BEGIN CERTIFICATE")), "decodificar", "f", "ios"); e != "::error::perfil CMS o derechos no válidos\n" {
		t.Errorf("error ajeno: %q", e)
	}
	fecha := time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC)
	perfil := map[string]any{"UUID": "u", "ExpirationDate": fecha, "DeveloperCertificates": []any{[]byte{1, 2}}}
	var vistos []string
	leer := func(ruta, plataforma string) (any, error) {
		vistos = append(vistos, ruta+" "+plataforma)
		return perfil, nil
	}
	codigo, salida, errores := correr(t, leer, "decodificar", "f.mobileprovision", "ios")
	if codigo != 0 || salida != plist.Texto(perfil) || errores != "" || vistos[0] != "f.mobileprovision ios" {
		t.Errorf("decodificar: %d %q %q %q", codigo, salida, errores, vistos)
	}
}

// perfilValido es un perfil de iOS de Calendar que autoriza el grupo de la
// suite y el Keychain del equipo de grupo_apple.go.
func perfilValido(derechos map[string]any) map[string]any {
	ents := map[string]any{
		"application-identifier":                "VHC5QW7BZ3.eu.sytue.calendar",
		"com.apple.security.application-groups": []any{"group.eu.sytue.suite"},
		"keychain-access-groups":                []any{"VHC5QW7BZ3.*"},
	}
	for k, v := range derechos {
		ents[k] = v
	}
	return map[string]any{
		"TeamIdentifier": []any{"VHC5QW7BZ3"}, "Platform": []any{"iOS"}, "ProvisionsAllDevices": false,
		"ExpirationDate": time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC), "Entitlements": ents,
	}
}

func fyneDelRepositorio(t *testing.T) string {
	t.Helper()
	fyne, err := DirFyne()
	if err != nil {
		t.Fatal(err)
	}
	return fyne
}

func solicitados(t *testing.T, derechos map[string]any) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "derechos.plist")
	if err := os.WriteFile(ruta, []byte(plist.Texto(derechos)), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// SYTUE_DESPERTAR_APPLE: `aps-environment` en los derechos del host solo se
// firma si el perfil lo autoriza. Visto en rojo sin la guarda: se aceptaba un
// perfil sin Push.
func TestApsEnvironmentExigeElPerfilConPush(t *testing.T) {
	fyne := fyneDelRepositorio(t)
	validar := func(perfil, pedidos map[string]any) error {
		derechos := map[string]any{
			"com.apple.security.application-groups": []any{"group.eu.sytue.suite"},
			"keychain-access-groups":                []any{"VHC5QW7BZ3.eu.sytue.calendar", "VHC5QW7BZ3.eu.sytue.suite"},
		}
		for k, v := range pedidos {
			derechos[k] = v
		}
		return ValidarDerechos(perfil, "eu.sytue.calendar", "ios", "group.eu.sytue.suite", "",
			"VHC5QW7BZ3.eu.sytue.suite", solicitados(t, derechos), fyne)
	}
	if err := validar(perfilValido(nil), nil); err != nil {
		t.Errorf("sin aps-environment ni Push: %v", err)
	}
	if err := validar(perfilValido(map[string]any{"aps-environment": "production"}), map[string]any{"aps-environment": "production"}); err != nil {
		t.Errorf("Push de producción autorizado: %v", err)
	}
	for _, c := range []struct {
		que            string
		perfil, pedido string
	}{
		{"perfil sin Push, pedido production", "", "production"},
		{"perfil development, pedido production", "development", "production"},
		{"perfil development, pedido development", "development", "development"},
	} {
		perfil := perfilValido(nil)
		if c.perfil != "" {
			perfil = perfilValido(map[string]any{"aps-environment": c.perfil})
		}
		if err := validar(perfil, map[string]any{"aps-environment": c.pedido}); !strings.Contains(motivo(err), "avisos") {
			t.Errorf("%s: %v", c.que, err)
		}
	}
}

// El proveedor de archivos sale del catálogo real: TODOS los FyneApp.toml se
// leen (uno ilegible tumbaría la validación de los 31 perfiles, como el python3
// sin tomllib del Mac propio el 2026-11-05) y solo Drive lo declara.
func TestElProveedorDeArchivosSaleDelCatalogo(t *testing.T) {
	fyne := fyneDelRepositorio(t)
	proveedor := func(host string) map[string]any {
		p := perfilValido(map[string]any{
			"application-identifier":                      "VHC5QW7BZ3." + host + ".archivos",
			"com.apple.security.application-groups":       []any{"group." + host, "group.eu.sytue.suite"},
			"com.apple.developer.default-data-protection": "NSFileProtectionComplete",
		})
		return p
	}
	pedidos := func(host string) string {
		return solicitados(t, map[string]any{
			"com.apple.security.application-groups": []any{"group." + host, "group.eu.sytue.suite"},
			"keychain-access-groups":                []any{"VHC5QW7BZ3." + host + ".shared"},
		})
	}
	if err := ValidarDerechos(proveedor("eu.sytue.drive"), "eu.sytue.drive.archivos", "ios", "group.eu.sytue.drive",
		"NSFileProtectionComplete", "VHC5QW7BZ3.eu.sytue.drive.shared", pedidos("eu.sytue.drive"), fyne); err != nil {
		t.Errorf("Drive declara su proveedor: %v", err)
	}
	if err := ValidarDerechos(proveedor("eu.sytue.rooms"), "eu.sytue.rooms.archivos", "ios", "group.eu.sytue.rooms",
		"NSFileProtectionComplete", "VHC5QW7BZ3.eu.sytue.rooms.shared", pedidos("eu.sytue.rooms"), fyne); motivo(err) != "el catálogo no declara este proveedor de archivos" {
		t.Errorf("Rooms no declara proveedor: %v", err)
	}
}

func TestDerechosRechazadosConSuMotivo(t *testing.T) {
	fyne := fyneDelRepositorio(t)
	llavero := "VHC5QW7BZ3.eu.sytue.suite"
	for _, c := range []struct {
		que    string
		perfil any
		appid  string
		modo   string
		motivo string
	}{
		{"AppID fuera de la suite", perfilValido(nil), "com.otro", "ios", "AppID o plataforma no admitidos"},
		{"plataforma desconocida", perfilValido(nil), "eu.sytue.calendar", "tvos", "AppID o plataforma no admitidos"},
		{"equipo ajeno", func() any { p := perfilValido(nil); p["TeamIdentifier"] = []any{"ABCDE12345"}; return p }(), "eu.sytue.calendar", "ios", "el equipo no es el de la suite"},
		{"AppID con comodín", perfilValido(map[string]any{"application-identifier": "VHC5QW7BZ3.eu.sytue.*"}), "eu.sytue.calendar", "ios", "el AppID no coincide exactamente"},
		{"caducado", func() any {
			p := perfilValido(nil)
			p["ExpirationDate"] = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
			return p
		}(), "eu.sytue.calendar", "ios", "el perfil ha caducado"},
		{"depuración", perfilValido(map[string]any{"get-task-allow": true}), "eu.sytue.calendar", "ios", "se requiere distribución, sin dispositivos de desarrollo"},
		{"Developer ID con perfil de tienda", func() any {
			p := perfilValido(map[string]any{"com.apple.application-identifier": "VHC5QW7BZ3.eu.sytue.calendar"})
			p["Platform"] = []any{"OSX"}
			return p
		}(), "eu.sytue.calendar", "developerid", "el tipo de distribución no coincide"},
		{"Keychain de otro equipo", perfilValido(map[string]any{"keychain-access-groups": []any{"ABCDE12345.*"}}), "eu.sytue.calendar", "ios", "el perfil no autoriza el grupo de Keychain de la sesión"},
		{"un perfil que no es un diccionario", []any{1}, "eu.sytue.calendar", "ios", "el perfil o la configuración no son válidos"},
		{"sin fecha de caducidad", func() any { p := perfilValido(nil); delete(p, "ExpirationDate"); return p }(), "eu.sytue.calendar", "ios", "el perfil o la configuración no son válidos"},
	} {
		err := ValidarDerechos(c.perfil, c.appid, c.modo, "group.eu.sytue.suite", "", llavero, "", fyne)
		if motivo(err) != c.motivo {
			t.Errorf("%s: %v, quiero %q", c.que, err, c.motivo)
		}
	}
	// Un XML mal formado en los derechos pedidos no era un ValueError de plistlib:
	// acaba en el mensaje genérico, sin motivo.
	roto := filepath.Join(t.TempDir(), "roto.plist")
	if err := os.WriteFile(roto, []byte("<plist><dict>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidarDerechos(perfilValido(nil), "eu.sytue.calendar", "ios", "group.eu.sytue.suite", "", llavero, roto, fyne); err == nil || motivo(err) != "" {
		t.Errorf("XML roto: %v", err)
	}
	if err := ValidarDerechos(perfilValido(nil), "eu.sytue.calendar", "ios", "group.eu.sytue.suite", "", llavero, filepath.Join(fyne, "no-existe"), fyne); motivo(err) != "el perfil o la configuración no son válidos" {
		t.Errorf("derechos que no existen: %v", err)
	}
}
