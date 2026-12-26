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

export const et: AppCatalog<typeof en> = {
  'gestion.acceso.titulo': 'Mida tohib teha ja miks',
  'gestion.acceso.ver': 'Näita',
  'gestion.acceso.error': 'Tegelikku juurdepääsu ei õnnestunud laadida.',
  'gestion.acceso.ayuda':
    'Arvutab Sytue ID sama reegliga, millega ta lubab. Iga õigus näitab, kust see tuleb; kui eemaldate selle allika, vaadake üle ka teised siin loetletud.',
  'gestion.acceso.sinPermisos': 'Haldusõigusi pole.',
  'gestion.acceso.fuente.integrado': 'Sisseehitatud roll: {role}',
  'gestion.acceso.fuente.rol': 'Roll: {name}',
  'gestion.acceso.fuente.elevacion': 'Tõstetud rolli {name} kuni {when}',
  'gestion.acceso.pendientes': 'Kinnitust ootavad tõstmised',
  'gestion.acceso.pendiente': '{role}, taotletud {when}',
  'gestion.acceso.grupos': 'Rühmad',
  'gestion.acceso.sinGrupos': 'Ei kuulu ühtegi rühma.',
  'gestion.acceso.calculado': 'Arvutatud {when}',
  'gestion.sesiones.titulo': 'Avatud seansid',
  'gestion.sesiones.ver': 'Näita',
  'gestion.sesiones.error': 'Seansse ei õnnestunud laadida.',
  'gestion.sesiones.vacia': 'Avatud seansse pole.',
  'gestion.sesiones.inicio': 'sisse logitud {when}',
  'gestion.sesiones.caduca': 'aegub {when}',
  'gestion.sesiones.mfa': 'Teine tegur',
  'gestion.sesiones.sinMfa': 'Ainult parool',
  'gestion.sesiones.total': 'Avatud seansid: {count}',
  'gestion.bajas.titulo': 'Suletud kontod, mida saab taastada',
  'gestion.bajas.ayuda':
    'Suletud konto hoiab oma andmeid {days} päeva. Taastamine toob selle tagasi peatatuna: juurdepääsu tagastamiseks aktiveeri see kataloogis uuesti.',
  'gestion.bajas.cerrada': 'suletud {when}',
  'gestion.bajas.motivo': 'põhjus: {reason}',
  'gestion.bajas.quedan': 'Päevi jäänud: {count}',
  'gestion.bajas.restaurar': 'Taasta',
  'gestion.bajas.confirmarTitulo': 'Kas taastada {name}?',
  'gestion.bajas.confirmar':
    'Konto tuleb tagasi peatatuna, koos andmetega. Keegi ei saa sellega sisse logida, kuni te selle uuesti aktiveerite.',
  'gestion.bajas.restaurada': '{name} taastatud',
  'gestion.bajas.reactivar': 'See on peatatud: juurdepääsu tagastamiseks aktiveeri see kataloogis.',
  'gestion.bajas.fallo': 'Kontot ei õnnestunud taastada',
  'gestion.retenidas.titulo': 'Lahkunud inimeste kinni hoitud rakendused',
  'gestion.retenidas.ayuda':
    'Kui keegi teisaldas rakenduse oma privaatsesse seifi, külmutati tema andmete serverikoopia selles. Kui teda pole enam siin, et see vabastada, saate selle serveri andmetele tagasi viia. Maili ei vabastata siit kunagi.',
  'gestion.retenidas.personales':
    '{drive} ja {hub} kuuluvad inimesele: neid saab siin vabastada alles siis, kui konto ei saa enam tagasi tulla.',
  'gestion.retenidas.situacion.former_member': 'Pole enam liige',
  'gestion.retenidas.situacion.deleted': 'Konto kustutatud',
  'gestion.retenidas.situacion.erasing': 'Kontot kustutatakse',
  'gestion.retenidas.situacion.closed': 'Konto suletud',
  'gestion.retenidas.situacion.restorable': 'Suletud, saab veel taastada',
  'gestion.retenidas.situacion.unknown': 'Tundmatu konto',
  'gestion.retenidas.desde': 'külmutatud alates {when}',
  'gestion.retenidas.noSoltable': 'siit ei saa vabastada',
  'gestion.retenidas.salio': 'Lahkus organisatsioonist {when}.',
  'gestion.retenidas.salioAntes': 'Lahkus organisatsioonist enne {date}.',
  'gestion.retenidas.gracia':
    'Kui inimene naaseb enne {date}, on rakendused samas seisus, nagu need jäid. Praegu vabastamine ei oota seda päeva ega ole tagasivõetav.',
  'gestion.retenidas.soltar': 'Vabasta',
  'gestion.retenidas.confirmarTitulo':
    'Kas viia kasutaja {name} rakendused serveri andmetele tagasi?',
  'gestion.retenidas.confirmar':
    'Need naasevad serveri andmetele sellisena, nagu need olid külmutamise ajal: {products}. Inimest teavitatakse, kui tema konto on veel avatud ja ta kuulub mõnda teise organisatsiooni.',
  'gestion.retenidas.entiendo':
    'Saan aru, et kaob see, mis kirjutati pärast külmutamist ainult seifi',
  'gestion.retenidas.resultado.released': 'Tagasi serveri andmetel: {products}',
  'gestion.retenidas.resultado.stale':
    'Muutunud pärast loendi laadimist; midagi ei tehtud: {products}',
  'gestion.retenidas.resultado.not_releasable': 'Selle konto jaoks ei saa vabastada: {products}',
  'gestion.retenidas.resultado.merging':
    'Organisatsiooni ühendatakse; midagi ei vabastatud. Proovige uuesti, kui see on lõppenud: {products}',
  'gestion.retenidas.resultado.error': 'Vabastamine ebaõnnestus; proovige uuesti: {products}',
  'gestion.retenidas.nada': 'Sellel inimesel pole siin enam midagi kinni hoitud',
  'gestion.retenidas.esMiembro': 'Ta on jälle liige: oma rakendusi saab vabastada ainult tema ise',
  'gestion.retenidas.fallo': 'Vabastamine ei lõppenud: vaadake loendist, mis on veel kinni hoitud.',
  'gestion.directorio.exportar': 'Ekspordi CSV',
  'gestion.dispositivos.buscar': 'Otsi isikut, seadet või IP-d',
  'gestion.dispositivos.confianza': 'Filtreeri usalduse järgi',
  'gestion.dispositivos.todos': 'Kõik seadmed',
  'gestion.dispositivos.recuento': 'Kuvatakse {count}/{total}',
  'gestion.dispositivos.sinResultados': 'Ükski seade ei vasta.',
  'gestion.auditoria.rango': 'Kiirvahemik',
  'gestion.auditoria.hoy': 'Täna',
  'gestion.auditoria.7d': '7 päeva',
  'gestion.auditoria.30d': '30 päeva',
  'gestion.roles.duplicar': 'Dubleeri',
  'gestion.roles.copia': '{name} (koopia)',
  'gestion.lotes.titulo': 'Hiljutised hulgitoimingud',
  'gestion.lotes.ayuda': 'Mida rakendati korraga mitmele inimesele ja kellele ei saanud rakendada.',
  'gestion.lotes.ver': 'Näita',
  'gestion.lotes.error': 'Hulgitoiminguid ei õnnestunud laadida.',
  'gestion.lotes.vacio': 'Hulgitoiminguid veel pole.',
  'gestion.lotes.progreso': '{done}/{total}',
  'gestion.lotes.accion.setRole': 'Muuda rolli',
  'gestion.lotes.estado.ejecutando': 'Käimas',
  'gestion.lotes.estado.terminado': 'Lõpetatud',
  'gestion.lotes.estado.cancelado': 'Tühistatud',
  'gestion.lotes.estado.interrumpido': 'Katkestatud',
  'gestion.lotes.detalle': 'Üksikasjad',
  'gestion.lotes.todosBien': 'Rakendati kõigile.',
  'gestion.lote.fallos': 'Ei rakendatud',
  'gestion.lote.cerrar': 'Sulge',
  'gestion.lote.codigo.not_found': 'ei kuulu sellesse organisatsiooni',
  'gestion.lote.codigo.self': 'see olete teie',
  'gestion.lote.codigo.forbidden': 'omanikku saab muuta ainult omanik',
  'gestion.lote.codigo.deleted': 'konto on suletud',
  'gestion.lote.codigo.last_owner': 'organisatsiooni viimane omanik',
  'gestion.lote.codigo.last_admin': 'organisatsiooni viimane administraator',
  'gestion.lote.codigo.matrix_revocation_unconfirmed':
    'Rooms ei kinnitanud seda; midagi ei muudetud, proovige uuesti, kui Rooms on tagasi',
  'gestion.lote.codigo.platform_blocked':
    'Sytue blokeeris selle konto; blokeeringu saab tühistada ainult Sytue',
  'gestion.lote.codigo.error': 'ootamatu viga; proovige uuesti',
  'gestion.lote.seleccionarVisibles': 'Vali kõik nähtavad ({count})',
  'gestion.lote.recortado':
    'Hulgitoiming hõlmab kuni {max} inimest: valitud on esimesed {max} nähtavat.',
};
