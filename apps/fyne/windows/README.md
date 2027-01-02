<!--
SPDX-License-Identifier: Apache-2.0
Copyright (c) 2026 Daniel Delgado Ramos
-->

# Microsoft Store (Win32) y WinGet: las siete apps de Windows

Publicación en producción en **Microsoft Store** (paquete Win32 NSIS ya firmado con
**Azure Artifact Signing**) y en **Windows Package Manager (`winget`)** con la misma
agrupación de **siete aplicaciones** que en Apple, Linux y Android ([ADR 0099](../../../docs/decisions.md#0099),
[ADR 0101](../../../docs/decisions.md#0101)):

| App            | `appid` (ARP `ProductCode`) | WinGet `PackageIdentifier` | Instalador NSIS firmado                             |
| -------------- | --------------------------- | -------------------------- | --------------------------------------------------- |
| Sytue One      | `eu.sytue.one`              | `Sytue.SytueOne`           | `sytue-hub-windows-tienda-amd64-installer.exe`      |
| Sytue Mail     | `eu.sytue.mail`             | `Sytue.SytueMail`          | `sytue-mail-windows-tienda-amd64-installer.exe`     |
| Sytue Calendar | `eu.sytue.calendar`         | `Sytue.SytueCalendar`      | `sytue-calendar-windows-tienda-amd64-installer.exe` |
| Sytue Notepads | `eu.sytue.notes`            | `Sytue.SytueNotepads`      | `sytue-notes-windows-tienda-amd64-installer.exe`    |
| Sytue Drive    | `eu.sytue.drive`            | `Sytue.SytueDrive`         | `sytue-drive-windows-tienda-amd64-installer.exe`    |
| Sytue Photos   | `eu.sytue.photos`           | `Sytue.SytuePhotos`        | `sytue-photos-windows-tienda-amd64-installer.exe`   |
| Sytue Rooms    | `eu.sytue.rooms`            | `Sytue.SytueRooms`         | `sytue-rooms-windows-tienda-amd64-installer.exe`    |

## Qué garantiza cada instalador

Cada instalador que produce `apps/fyne/scripts/empaquetar.sh windows-tienda`:

1. **Firma Authenticode con Azure Artifact Signing** (`O=Sytue Projects, S.L.`) + sello de
   tiempo RFC 3161 + verificación `osslsigncode` con CRL de Microsoft en el `.exe` de la app,
   el desinstalador (`Desinstalar.exe`) y el instalador NSIS final.
2. **Instalación por usuario sin UAC** (`RequestExecutionLevel user`, `%LOCALAPPDATA%\Programs\<App>`),
   con modo silencioso (`/S`) y desinstalación silenciosa (`/S`), requisito obligatorio de
   Microsoft Store Win32 y WinGet.
3. **Entrada ARP completa** bajo `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\<appid>`:
   `DisplayName`, `Publisher = Sytue Projects, S.L.`, `DisplayVersion`, `DisplayIcon`,
   `InstallLocation`, `UninstallString`, `QuietUninstallString`, `URLInfoAbout`, `NoModify = 1`,
   `NoRepair = 1`.
4. **Esquemas URL y asociaciones**: `Sytue One` registra sus secciones (`sytue-docs`, `sytue-sheets`,
   `sytue-slides`, `sytue-pdf`, `sytue-cast`, `sytue-bases`, `sytue-erp`) y tipos de documento;
   `Sytue Mail` registra `sytue-contacts` y `mailto:`.
5. **OpenGL de respaldo (Mesa)**: embebido para superar la certificación en entornos virtuales
   sin GPU dedicada.

## Metadatos y generación

- **Fichas en 24 idiomas** (`apps/fyne/windows/<app>/<idioma>/*.txt`): las genera
  `bun apps/fyne/play/generar.ts` desde el catálogo de `www` (guardado en CI por
  `apps/frontend/apps/www/src/i18n/fichas-tiendas.test.ts`).
- **Validación local/CI**: `go run ./tools/tiendas-escritorio validar`.
- **Generación automática al cortar versión**: `publicar-tiendas.yml` (encadenado por
  `imagenes-produccion.yml` o con `make publicar-tiendas TAG=vX.Y.Z`) lanza
  `tiendas-escritorio-publicar.yml` con `modo=todo`, que compila y firma los 7 NSIS, genera
  `SHA256SUMS-tiendas`, produce los manifiestos WinGet 1.9.0 y los paquetes Partner Center Win32,
  y refleja los 21 binarios públicos en la release `vX.Y.Z` de `thinkddr/sytue-suite`
  (`SYTUE_SUITE_TOKEN`). Manual:
  `gh workflow run tiendas-escritorio-publicar.yml --ref main -f modo=todo -f ref=vX.Y.Z`.
- **Países**: todos salvo los excluidos en [`apps/fyne/scripts/paises.json`](../scripts/paises.json)
  (Francia, China continental y países sancionados por la UE).

## Alta inicial en Partner Center (una sola vez, dueño)

1. Iniciar sesión en [Microsoft Partner Center](https://partner.microsoft.com/en-us/dashboard/apps-and-games/overview)
   con la cuenta de empresa **Sytue Projects, S.L.** (verificada como comerciante UE / DSA).
2. Reservar los **7 nombres** en _Apps and games → New product → Win32 / EXE or MSI app_:
   `Sytue One`, `Sytue Mail`, `Sytue Calendar`, `Sytue Notepads`, `Sytue Drive`,
   `Sytue Photos` y `Sytue Rooms`.
3. Copiar el `ProductId` (12 caracteres, p. ej. `9N…`) de cada app en `apps/fyne/windows/ficha.json`
   (`msstore_product_id`).
4. Completar una vez el cuestionario IARC, privacidad (`https://sytue.eu/privacidad`), política de
   mercados (excluir `paises.json`) y credenciales de acceso de prueba (cuenta demo de Sytue ID).
5. Para automatizar envíos desde `tiendas-escritorio-publicar.yml` (`modo=publicar-msstore`):
   registrar una aplicación de Microsoft Entra ID con acceso a Partner Center y guardar en
   GitHub Actions Secrets `MSSTORE_TENANT_ID`, `MSSTORE_CLIENT_ID`, `MSSTORE_CLIENT_SECRET` y
   `MSSTORE_SELLER_ID`.
6. Para WinGet (`modo=publicar-winget`): guardar `WINGET_GITHUB_TOKEN` (PAT con permiso de fork/PR
   a `microsoft/winget-pkgs`), o abrir la PR a mano con el artefacto de `modo=manifiestos`.
