// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// limitePerfil es el tamaño máximo de un perfil que se acepta de Apple.
const limitePerfil = 2 * 1024 * 1024

// compatible es la guarda común a un perfil existente y a la respuesta de
// creación: tipo de la plataforma, activo, vigente y, si se conoce, emitido para
// el certificado de la identidad importada.
func (p *Programa) compatible(api API, perfil any, plataforma, certificado string) bool {
	attrs := capacidades.Get(perfil, "attributes", pyjson.Objeto{})
	if !capacidades.Igual(capacidades.Get(attrs, "profileType", nil), tipos[plataforma]) ||
		!capacidades.Igual(capacidades.Get(attrs, "profileState", nil), "ACTIVE") ||
		!vigente(capacidades.Get(attrs, "expirationDate", nil), p.Ahora()) {
		return false
	}
	if certificado == "" {
		return true
	}
	ruta := "/v1/profiles/" + concatenar(capacidades.Item(perfil, "id")) + "/certificates?limit=200"
	encontrado := false
	for _, c := range capacidades.Debe(api.Lista(ruta)) {
		if capacidades.Igual(hashable(capacidades.Item(c, "id")), certificado) {
			encontrado = true
		}
	}
	return encontrado
}

// validos es el perfil más reciente del App ID que es compatible y autoriza los
// derechos pedidos, con su contenido; nil si no hay ninguno.
func (p *Programa) validos(api API, bundle pyjson.Objeto, r Requisito, plataforma, certificado string) (any, []byte) {
	perfiles := capacidades.Debe(api.Lista("/v1/bundleIds/" + concatenar(capacidades.Item(bundle, "id")) + "/profiles?limit=200"))
	fechas := make([]string, len(perfiles))
	for i, perfil := range perfiles {
		fechas[i], _ = capacidades.Get(capacidades.Get(perfil, "attributes", pyjson.Objeto{}), "createdDate", nil).(string)
	}
	orden := make([]int, len(perfiles))
	for i := range orden {
		orden[i] = i
	}
	sort.SliceStable(orden, func(a, b int) bool { return fechas[orden[a]] > fechas[orden[b]] })
	for _, i := range orden {
		if !p.compatible(api, perfiles[i], plataforma, certificado) {
			continue
		}
		if datos := p.validarPerfil(perfiles[i], r, plataforma, nil); datos != nil {
			return perfiles[i], datos
		}
	}
	return nil, nil
}

// validarPerfil es el contenido del perfil si el validador compartido
// (apple-perfil verificar, el de apple-firma.sh verificar-perfil-grupo) lo da
// por bueno para el requisito; si no, nil y, con motivos, el porqué.
func (p *Programa) validarPerfil(perfil any, r Requisito, plataforma string, motivos *[]string) []byte {
	var contenido any
	if o, ok := perfil.(pyjson.Objeto); ok {
		if attrs, ok := capacidades.Get(o, "attributes", nil).(pyjson.Objeto); ok {
			contenido, _ = attrs.Valor("profileContent")
		}
	}
	codificado, ok := contenido.(string)
	if !ok {
		return nil
	}
	datos, err := comopython.Base64Estricto(codificado)
	if err != nil || len(datos) == 0 || len(datos) > limitePerfil {
		return nil
	}
	derechos := capacidades.Debe(plist.Escribir(r.derechos))
	tmp := capacidades.Debe(os.MkdirTemp("", "sytue-profile-check-"))
	defer os.RemoveAll(tmp) //nolint:errcheck // el directorio temporal propio; nada que hacer si no se borra.
	ruta, rutaDerechos := filepath.Join(tmp, "profile"), filepath.Join(tmp, "rights.plist")
	capacidades.Debe(0, os.WriteFile(ruta, datos, 0o666))            //nolint:gosec // G306: Path.write_bytes, con la umask.
	capacidades.Debe(0, os.WriteFile(rutaDerechos, derechos, 0o666)) //nolint:gosec // G306: Path.write_bytes, con la umask.
	var errores bytes.Buffer
	codigo := p.Verificar([]string{
		"verificar", ruta, r.id, plataforma, texto(r.grupo), texto(r.proteccion),
		texto(r.llavero), rutaDerechos,
	}, &errores)
	if codigo != 0 && motivos != nil {
		*motivos = append(*motivos, motivo(codigo, errores.Bytes()))
	}
	if codigo != 0 {
		return nil
	}
	return datos
}

// motivo es lo que se cuenta de un perfil rechazado: la última línea ::error::
// del validador, que es un texto fijo suyo; si no la hay (cayó antes de validar),
// su código y la cola recortada de lo que dijo.
func motivo(codigo int, salida []byte) string {
	lineas := comopython.Lineas(comopython.DecodificarUTF8(salida))
	var errores, cola []string
	for _, l := range lineas {
		if _, tras, hay := strings.Cut(l, "::error::"); hay {
			errores = append(errores, tras)
		}
		if l = recortar(l); l != "" {
			cola = append(cola, primeros(l, 160))
		}
	}
	switch {
	case len(errores) > 0:
		return primeros(errores[len(errores)-1], 200)
	case len(cola) > 0:
		return "código " + strconv.Itoa(codigo) + ": " + strings.Join(cola[max(0, len(cola)-3):], " | ")
	}
	return "código " + strconv.Itoa(codigo) + " sin salida"
}

// guardar escribe el perfil en salida/<App ID>.<extensión> (0600, de forma
// atómica) y devuelve su ruta.
func guardar(salida, identificador, plataforma string, datos []byte) string {
	capacidades.Debe(0, crearDirectorio(salida, 0o700))
	extension := ".provisionprofile"
	if plataforma == "ios" {
		extension = ".mobileprovision"
	}
	destino := unirPathlib(salida, identificador+extension)
	fichero := capacidades.Debe(os.CreateTemp(capacidades.Debe(filepath.Abs(salida)), ".profile-*"))
	temporal := fichero.Name()
	defer func() {
		if _, err := os.Lstat(temporal); err == nil { //nolint:gosec // G703: el temporal que acaba de crear CreateTemp.
			_ = os.Remove(temporal) //nolint:gosec // G703: ídem.
		}
	}()
	err := fichero.Chmod(0o600)
	if err == nil {
		_, err = fichero.Write(datos)
	}
	if err == nil {
		err = fichero.Sync()
	}
	if errCerrar := fichero.Close(); err == nil {
		err = errCerrar
	}
	capacidades.Debe(0, err)
	capacidades.Debe(0, os.Rename(temporal, destino)) //nolint:gosec // G703: del temporal propio a --salida/<App ID>.
	return destino
}

// Preparar es el resultado de un App ID: su perfil válido, reutilizado o (con
// salida y sin soloExistentes) creado para el certificado de la identidad, y
// guardado en salida; o el motivo por el que no lo hay.
//
//nolint:gocyclo // cada motivo de rechazo en el orden del guion original.
func (p *Programa) Preparar(api API, r Requisito, plataforma, certificado string, salida *string, soloExistentes bool) pyjson.Objeto {
	resultado := pyjson.O("app", r.app, "app_id", r.id, "platform", plataforma, "profile_type", tipos[plataforma],
		"profile_ready", false, "certificate_verified", certificado != "", "created", false)
	motivoFinal := func(razon string) pyjson.Objeto { return resultado.Con("reason", razon) }
	bundle := capacidades.Buscar(api, r.id)
	if bundle != nil {
		resultado = resultado.Con("registered_platform", capacidades.Get(capacidades.Get(bundle, "attributes", pyjson.Objeto{}), "platform", nil))
	}
	esperado := "MAC_OS"
	if plataforma == "ios" {
		esperado = "IOS"
	}
	if bundle == nil {
		return motivoFinal("bundle_missing_or_wrong_platform")
	}
	if registrada := capacidades.Get(capacidades.Get(bundle, "attributes", pyjson.Objeto{}), "platform", nil); !capacidades.Igual(registrada, esperado) && !capacidades.Igual(registrada, "UNIVERSAL") {
		return motivoFinal("bundle_missing_or_wrong_platform")
	}
	porTipo := capacidades.LeerCapacidades(api, bundle, r.id)
	if !porTipo.Tiene("APP_GROUPS") {
		return motivoFinal("app_group_capability_missing")
	}
	if comopython.Verdadero(r.proteccion) {
		proteccion := any(pyjson.Objeto{})
		if porTipo.Tiene("DATA_PROTECTION") {
			proteccion = porTipo.Get("DATA_PROTECTION")
		}
		if !capacidades.Completa(proteccion) {
			return motivoFinal("data_protection_complete_missing")
		}
	}
	// El despertar del widget por aviso silencioso (SYTUE_DESPERTAR_APPLE): un perfil
	// creado sin la capacidad no llevaría `aps-environment` y la firma no lo aceptaría.
	if _, push := r.derechos["aps-environment"]; push && !porTipo.Tiene("PUSH_NOTIFICATIONS") {
		return motivoFinal("push_capability_missing")
	}
	perfil, datos := p.validos(api, bundle, r, plataforma, certificado)
	if perfil == nil && soloExistentes {
		return motivoFinal("existing_profile_missing_or_invalid")
	}
	if perfil == nil && salida != nil {
		if certificado == "" {
			capacidades.Lanzar(capacidades.ErrValor, "preparar un perfil exige verificar antes la identidad importada")
		}
		suma := sha256.Sum256(append(capacidades.Debe(plist.Escribir(r.derechos)), certificado...))
		// Hasta el segundo, no el día: Apple rechaza (409) un nombre que ya existe, y un
		// perfil creado hoy que no autorizaba los derechos —el App Group se asoció
		// después— tiene la misma huella y el mismo día que su sustituto (2026-11-05).
		nombre := "Sytue suite " + r.id + " " + tipos[plataforma] + " " + hex.EncodeToString(suma[:])[:12] + " " +
			p.Ahora().UTC().Format("20060102150405")
		creado := capacidades.Debe(api.Escribir("profiles", pyjson.O("name", nombre, "profileType", tipos[plataforma]),
			pyjson.O("bundleId", pyjson.O("type", "bundleIds", "id", capacidades.Item(bundle, "id")),
				"certificates", []any{pyjson.O("type", "certificates", "id", certificado)}), ""))
		perfil = capacidades.Item(creado, "data")
		if !contiene(capacidades.Get(perfil, "attributes", pyjson.Objeto{}), "profileContent") {
			pedido := capacidades.Debe(api.Pedir(http.MethodGet, "/v1/profiles/"+concatenar(capacidades.Item(perfil, "id")), nil))
			perfil = capacidades.Item(pedido, "data")
		}
		resultado = resultado.Con("created", true)
		if !p.compatible(api, perfil, plataforma, certificado) {
			return motivoFinal("created_profile_invalid_or_wrong_certificate")
		}
		var motivos []string
		datos = p.validarPerfil(perfil, r, plataforma, &motivos)
		if len(motivos) > 0 {
			resultado = resultado.Con("detail", motivos[len(motivos)-1])
		}
	}
	if datos == nil {
		return motivoFinal("profile_does_not_authorize_requested_rights")
	}
	resultado = resultado.Con("profile_ready", true)
	if salida != nil {
		resultado = resultado.Con("path", guardar(*salida, r.id, plataforma, datos))
	}
	return resultado
}
