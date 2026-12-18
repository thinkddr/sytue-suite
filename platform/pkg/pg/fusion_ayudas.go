// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	_ "embed"
	"io/fs"
)

// LAS AYUDAS DE LOS GANCHOS DE FUSIÓN SE IMPORTAN, NO SE COPIAN (tercera revisión de
// D2, 2026-12-13).
//
// Cada servicio que crea solo filas con una clave única por organización (el
// calendario y la libreta por defecto, el equipo «general» de Rooms, la presencia
// del Hub, las marcas de aviso de Cloud) tiene un gancho platform_merge_prepare que
// las junta. Escritos uno a uno, Calendar y Contacts eran la misma función con otra
// tabla, y Rooms y el Hub repetían el mismo bucle de renombrado y el mismo «vale la
// del destino»: un arreglo en una (el recorte de longitud, el sufijo, cómo se elige
// el «-n») no llegaba a las otras.
//
// Un servicio las pide escribiendo MarcadorFusionAyudas en la migración de su gancho
// (y MarcadorFusionAyudasBajada en la de bajada) y envolviendo sus migraciones con
// WithFusionAyudasDDL POR FUERA de las demás envolturas: cada una comprueba al abrir
// un fichero que no le queden marcadores `-- sytue:private-` sin expandir, y por
// dentro de las otras vería los suyos todavía sin expandir. Cada base es
// independiente, así que cada una se instala sus propias funciones;
// TestLasAyudasDeFusionSeExpandenDondeSePiden (migcheck) para la migración que
// escribe el marcador sin envolver.

//go:embed fusion_ayudas_v1.sql
var fusionAyudasV1 []byte

//go:embed fusion_ayudas_down_v1.sql
var fusionAyudasDownV1 []byte

const (
	// MarcadorFusionAyudas: la línea que instala las ayudas en una migración de subida.
	MarcadorFusionAyudas = "-- sytue:fusion-ayudas-v1"
	// MarcadorFusionAyudasBajada: la que las retira en la de bajada.
	MarcadorFusionAyudasBajada = "-- sytue:fusion-ayudas-down-v1"
)

// WithFusionAyudasDDL expande los dos marcadores en las migraciones de un servicio.
func WithFusionAyudasDDL(source fs.FS) fs.FS {
	return withMigrationDDL(source,
		migrationDDLFragment{marker: MarcadorFusionAyudas, sql: fusionAyudasV1},
		migrationDDLFragment{marker: MarcadorFusionAyudasBajada, sql: fusionAyudasDownV1, suffix: ".down.sql"})
}
