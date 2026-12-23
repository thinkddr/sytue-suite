/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de gestión de personas de Sytue Admin (acceso efectivo,
 * sesiones, bajas recuperables, lotes, export del directorio, dispositivos,
 * auditoría y roles): traducción del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fi: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Mitä hän voi tehdä ja miksi',
  'gestion.acceso.ver': 'Näytä',
  'gestion.acceso.error': 'Todellisia käyttöoikeuksia ei voitu ladata.',
  'gestion.acceso.ayuda':
    'Sytue ID laskee tämän samalla säännöllä, jolla se valtuuttaa. Jokaisen oikeuden kohdalla näkyy, mistä se tulee; jos poistat lähteen, tarkista myös muut tässä luetellut.',
  'gestion.acceso.sinPermisos': 'Ei hallintaoikeuksia.',
  'gestion.acceso.fuente.integrado': 'Sisäänrakennettu rooli: {role}',
  'gestion.acceso.fuente.rol': 'Rooli: {name}',
  'gestion.acceso.fuente.elevacion': 'Korotettu rooliin {name} {when} asti',
  'gestion.acceso.pendientes': 'Hyväksyntää odottavat korotukset',
  'gestion.acceso.pendiente': '{role}, pyydetty {when}',
  'gestion.acceso.grupos': 'Ryhmät',
  'gestion.acceso.sinGrupos': 'Ei kuulu mihinkään ryhmään.',
  'gestion.acceso.calculado': 'Laskettu {when}',
  'gestion.sesiones.titulo': 'Avoimet istunnot',
  'gestion.sesiones.ver': 'Näytä',
  'gestion.sesiones.error': 'Istuntoja ei voitu ladata.',
  'gestion.sesiones.vacia': 'Ei avoimia istuntoja.',
  'gestion.sesiones.inicio': 'kirjautui {when}',
  'gestion.sesiones.caduca': 'vanhenee {when}',
  'gestion.sesiones.mfa': 'Toinen tekijä',
  'gestion.sesiones.sinMfa': 'Vain salasana',
  'gestion.sesiones.total': 'Avoimet istunnot: {count}',
  'gestion.bajas.titulo': 'Suljetut tilit, jotka voi vielä palauttaa',
  'gestion.bajas.ayuda':
    'Suljettu tili säilyttää tietonsa {days} päivää. Palautus tuo sen takaisin jäädytettynä: aktivoi se uudelleen hakemistossa, jotta käyttö palaa.',
  'gestion.bajas.cerrada': 'suljettu {when}',
  'gestion.bajas.motivo': 'syy: {reason}',
  'gestion.bajas.quedan': 'Päiviä jäljellä: {count}',
  'gestion.bajas.restaurar': 'Palauta',
  'gestion.bajas.confirmarTitulo': 'Palautetaanko {name}?',
  'gestion.bajas.confirmar':
    'Tili palaa jäädytettynä tietoineen. Kukaan ei voi kirjautua sillä ennen kuin aktivoit sen uudelleen.',
  'gestion.bajas.restaurada': '{name} palautettu',
  'gestion.bajas.reactivar': 'Se on jäädytetty: aktivoi se hakemistossa, jotta käyttö palaa.',
  'gestion.bajas.fallo': 'Tiliä ei voitu palauttaa',
  'gestion.retenidas.titulo': 'Lähteneiden henkilöiden pidätetyt sovellukset',
  'gestion.retenidas.ayuda':
    'Kun joku siirsi sovelluksen yksityiseen holviinsa, hänen tietojensa palvelinkopio siinä jäädytettiin. Jos hän ei ole enää täällä vapauttamassa sitä, voit palauttaa sen palvelimen tietoihin. Mailia ei koskaan vapauteta täältä.',
  'gestion.retenidas.personales':
    '{drive} ja {hub} kuuluvat henkilölle: ne voi vapauttaa täällä vasta, kun tili ei voi enää palata.',
  'gestion.retenidas.situacion.former_member': 'Ei enää jäsen',
  'gestion.retenidas.situacion.deleted': 'Tili poistettu',
  'gestion.retenidas.situacion.erasing': 'Tiliä poistetaan',
  'gestion.retenidas.situacion.closed': 'Tili suljettu',
  'gestion.retenidas.situacion.restorable': 'Suljettu, vielä palautettavissa',
  'gestion.retenidas.situacion.unknown': 'Tuntematon tili',
  'gestion.retenidas.desde': 'jäädytetty {when} alkaen',
  'gestion.retenidas.noSoltable': 'ei voi vapauttaa täältä',
  'gestion.retenidas.salio': 'Poistui organisaatiosta {when}.',
  'gestion.retenidas.salioAntes': 'Poistui organisaatiosta ennen {date}.',
  'gestion.retenidas.gracia':
    'Jos henkilö palaa ennen {date}, sovellukset ovat ennallaan. Vapauttaminen nyt ei odota sitä päivää, eikä sitä voi perua.',
  'gestion.retenidas.soltar': 'Vapauta',
  'gestion.retenidas.confirmarTitulo':
    'Palautetaanko henkilön {name} sovellukset palvelimen tietoihin?',
  'gestion.retenidas.confirmar':
    'Ne palaavat palvelimen tietoihin sellaisina kuin ne olivat jäädytettäessä: {products}. Henkilölle ilmoitetaan, jos hänen tilinsä on yhä auki ja hän kuuluu toiseen organisaatioon.',
  'gestion.retenidas.entiendo':
    'Ymmärrän, että jäädytyksen jälkeen vain holviin kirjoitettu menetetään',
  'gestion.retenidas.resultado.released': 'Palautettu palvelimen tietoihin: {products}',
  'gestion.retenidas.resultado.stale':
    'Muuttunut luettelon lataamisen jälkeen; mitään ei tehty: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Ei voi vapauttaa tälle tilille: {products}',
  'gestion.retenidas.resultado.merging':
    'Organisaatiota yhdistetään; mitään ei vapautettu. Yritä uudelleen, kun yhdistäminen on valmis: {products}',
  'gestion.retenidas.resultado.error': 'Vapauttaminen epäonnistui; yritä uudelleen: {products}',
  'gestion.retenidas.nada': 'Tällä henkilöllä ei ole enää mitään pidätettynä täällä',
  'gestion.retenidas.esMiembro': 'Hän on taas jäsen: vain hän itse voi vapauttaa sovelluksensa',
  'gestion.retenidas.fallo':
    'Vapauttaminen ei päättynyt: tarkista luettelosta, mitä on yhä pidätettynä.',
  'gestion.directorio.exportar': 'Vie CSV',
  'gestion.dispositivos.buscar': 'Hae henkilöä, laitetta tai IP-osoitetta',
  'gestion.dispositivos.confianza': 'Suodata luotettavuuden mukaan',
  'gestion.dispositivos.todos': 'Kaikki laitteet',
  'gestion.dispositivos.recuento': 'Näytetään {count}/{total}',
  'gestion.dispositivos.sinResultados': 'Mikään laite ei vastaa hakua.',
  'gestion.auditoria.rango': 'Pikavalinta',
  'gestion.auditoria.hoy': 'Tänään',
  'gestion.auditoria.7d': '7 päivää',
  'gestion.auditoria.30d': '30 päivää',
  'gestion.roles.duplicar': 'Monista',
  'gestion.roles.copia': '{name} (kopio)',
  'gestion.lotes.titulo': 'Viimeisimmät joukkotoiminnot',
  'gestion.lotes.ayuda': 'Mitä tehtiin usealle henkilölle kerralla ja keille sitä ei voitu tehdä.',
  'gestion.lotes.ver': 'Näytä',
  'gestion.lotes.error': 'Joukkotoimintoja ei voitu ladata.',
  'gestion.lotes.vacio': 'Ei vielä joukkotoimintoja.',
  'gestion.lotes.progreso': '{done}/{total}',
  'gestion.lotes.accion.setRole': 'Vaihda rooli',
  'gestion.lotes.estado.ejecutando': 'Käynnissä',
  'gestion.lotes.estado.terminado': 'Valmis',
  'gestion.lotes.estado.cancelado': 'Peruttu',
  'gestion.lotes.estado.interrumpido': 'Keskeytynyt',
  'gestion.lotes.detalle': 'Tiedot',
  'gestion.lotes.todosBien': 'Tehty kaikille.',
  'gestion.lote.fallos': 'Ei tehty seuraaville',
  'gestion.lote.cerrar': 'Sulje',
  'gestion.lote.codigo.not_found': 'ei kuulu tähän organisaatioon',
  'gestion.lote.codigo.self': 'se olet sinä',
  'gestion.lote.codigo.forbidden': 'vain omistaja voi muuttaa omistajaa',
  'gestion.lote.codigo.deleted': 'tili on suljettu',
  'gestion.lote.codigo.last_owner': 'organisaation viimeinen omistaja',
  'gestion.lote.codigo.last_admin': 'organisaation viimeinen ylläpitäjä',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms ei vahvistanut sitä; mitään ei muutettu, yritä uudelleen, kun Rooms palaa',
  'gestion.lote.codigo.platform_blocked': 'Sytue on estänyt tilin; vain Sytue voi poistaa eston',
  'gestion.lote.codigo.error': 'odottamaton virhe; yritä uudelleen',
  'gestion.lote.seleccionarVisibles': 'Valitse kaikki näkyvät ({count})',
  'gestion.lote.recortado':
    'Joukkotoiminto kattaa enintään {max} henkilöä: ensimmäiset {max} näkyvää on valittu.',
};
