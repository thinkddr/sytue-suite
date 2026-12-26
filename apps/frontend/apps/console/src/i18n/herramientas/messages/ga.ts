/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de Sytue Admin para actuar sobre varias personas, simular el acceso y
 * sacar registros: traducción del inglés (`en.ts`), que es la fuente de verdad.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const ga: AppCatalog<typeof en> = {
  'herr.elige': 'Roghnaigh…',
  'herr.recuento': '{count} as {total}',
  'herr.hechos': 'Déanta: {count} as {total}.',
  'herr.yMas': '{count} eile',
  'herr.desconocidos': 'Nach bhfuil san eagraíocht: {count}',
  'herr.sinComprobar':
    'Seoladh é, ach níorbh fhéidir linn an toradh a sheiceáil. Athlódáil an leathanach sula ndéanann tú arís é.',
  'herr.avisoCsv': 'Tá ainmneacha agus seoltaí ríomhphoist daoine sa CSV.',
  'herr.fallo.titulo': 'Nár cuireadh i bhfeidhm: {count}',
  'herr.fallo.sesion': 'Tá do sheisiún imithe in éag.',
  'herr.fallo.entrar': 'Logáil isteach arís',
  'herr.fallo.permiso': 'Níl cead agat é seo a dhéanamh.',
  'herr.fallo.noEsta': 'Níl sé ann a thuilleadh.',
  'herr.fallo.otro': 'Níor oibrigh sé. Bain triail eile as i gceann cúpla soicind.',
  'herr.suspendidaAqui':
    'Bhain eolaire na cuideachta an rochtain san eagraíocht seo amháin. Oibríonn an cuntas fós lasmuigh di.',
  'herr.baja.accion': 'Dún an cuntas',
  'herr.baja.pregunta': 'An cuntas {email} a dhúnadh?',
  'herr.baja.explica':
    'Dúntar an cuntas Sytue ar fad agus logáiltear an duine amach i ngach áit. Is féidir leat é a athchóiriú ón leathanach seo go dtí deireadh na tréimhse coinneála.',
  'herr.baja.motivo': 'Cúis',
  'herr.baja.motivoAyuda': 'Coimeádtar leis an dúnadh í, don té a athbhreithneoidh níos déanaí é.',
  'herr.baja.ultima': 'Is é seo an t-aon chuntas úinéara. Ainmnigh ceann eile ar dtús.',
  'herr.baja.otraOrg':
    'Úsáidtear an cuntas seo lasmuigh den eagraíocht seo freisin, mar sin ní féidir é a dhúnadh as seo. Is féidir leat é a bhaint den eagraíocht.',
  'herr.baja.yaCerrada':
    'Ní féidir é a dhúnadh: tá sé dúnta cheana nó is é an t-aon chuntas úinéara é.',
  'herr.baja.hecha': 'Dúnadh {email}',
  'herr.baja.hasta': 'Is féidir é a athchóiriú go dtí {when}.',
  'herr.lotes.parar': 'Stop',
  'herr.lotes.titulo': 'An gníomh bulc seo a stopadh?',
  'herr.lotes.cuerpo':
    '{action}: {done} as {total}. Fanann an méid atá déanta; ní bhaintear leis an gcuid eile.',
  'herr.lotes.pedido': 'Iarradh stopadh. Stopfaidh sé roimh an gcéad duine eile.',
  'herr.lotes.yaAcabo': 'Bhí sé críochnaithe cheana.',
  'herr.lotes.parando': 'Á stopadh…',
  'herr.lotes.hastaAqui': 'Gan aon teip i measc na {done} atá déanta, as {total}.',
  'herr.reenviar.accion': 'Seol arís',
  'herr.reenviar.titulo': 'An cuireadh a sheoladh arís?',
  'herr.reenviar.cuerpo':
    'Seolfaimid nasc nua chuig {email}, leis an ról céanna ({role}). Stopfaidh an nasc roimhe sin d’oibriú.',
  'herr.reenviar.hecha': 'Sheolamar nasc nua chuig {email}.',
  'herr.reenviar.fallo': 'Níorbh fhéidir an cuireadh a sheoladh arís',
  'herr.saml.puedeCortar':
    'Mura dtagann na sonraí seo leis na cinn atá in {name}, ní bheidh aon duine in ann logáil isteach ann.',
  'herr.actividad.titulo': 'Gníomhaíocht le déanaí',
  'herr.actividad.ultimos':
    'I measc na {count} imeacht logála isteach agus riaracháin is déanaí. Tá a ndéanann an duine i ngach aip in:',
  'herr.actividad.vacia': 'Níl aon rud taifeadta.',
  'herr.actividad.fallido': 'Theip air',
  'herr.direcciones.titulo': 'Seoltaí agus ailiasanna',
  'herr.direcciones.ayuda': 'Gach seoladh ríomhphoist san eagraíocht agus cé a fhaigheann an post.',
  'herr.direcciones.buscar': 'Cuardaigh de réir seolta nó duine',
  'herr.direcciones.alias': 'Ailias',
  'herr.direcciones.vacia': 'Níl aon seoladh ag teacht leis.',
  'herr.direcciones.masQueVer':
    'Tá an chéad {count} á dtaispeáint. Déan cuardach chun an chuid eile a aimsiú.',
  'herr.direcciones.aviso':
    'Tá gach seoladh sa CSV, le hainm agus ríomhphost an té a fhaigheann an post.',
  'herr.grupo.abrir': 'Cuir le grúpa',
  'herr.grupo.cual': 'Grúpa (daoine roghnaithe: {count})',
  'herr.grupo.sinDinamicos':
    'Níl grúpaí dinimiciúla ar an liosta: is í a riail a shocraíonn cé atá iontu.',
  'herr.grupo.ninguno': 'Níl aon ghrúpa ann ar féidir daoine a chur leis de láimh.',
  'herr.grupo.dentro': 'Anois in “{group}”: {count} as {total}.',
  'herr.uso.titulo': 'Rialacha rochtana a úsáideann é',
  'herr.uso.ninguna': 'Ní luann aon riail rochtana an grúpa seo.',
  'herr.uso.sinPermiso': 'Níl cead agat na rialacha rochtana a fheiceáil.',
  'herr.uso.incluye': 'Baineann sí leis',
  'herr.uso.exime': 'Tugann sí díolúine dó',
  'herr.uso.sinNadie':
    'Má scriosann tú an grúpa, ní bhainfidh an riail seo le haon duine a thuilleadh.',
  'herr.uso.menosGente':
    'Má scriosann tú an grúpa, ní bhainfidh an riail lena bhaill a thuilleadh.',
  'herr.uso.sinEximir': 'Má scriosann tú an grúpa, caillfidh a bhaill an díolúine.',
  'herr.bloque.abrir': 'Greamaigh liosta ríomhphost',
  'herr.bloque.lista': 'Ríomhphoist le cur leis',
  'herr.bloque.ayuda': 'Ceann in aghaidh na líne, nó scartha le camóga. Suas le {max} in éineacht.',
  'herr.bloque.demasiadas': 'Tá níos mó ná {max} ann. Roinn an liosta.',
  'herr.bloque.leidas': 'Ríomhphoist a aimsíodh: {count}.',
  'herr.bloque.ignoradas': 'Fágadh ar lár mar nach ríomhphoist iad: {count}.',
  'herr.bloque.entran': 'Daoine a chuirfear leis: {count}',
  'herr.bloque.yaEstan': 'Sa ghrúpa cheana: {count}',
  'herr.elevaciones.titulo': 'Stair',
  'herr.elevaciones.vacio': 'Níor iarr aon duine rochtain ardaithe fós.',
  'herr.elevaciones.tope': 'Níl ach an {count} is déanaí á dtaispeáint.',
  'herr.elevaciones.decidio': 'Cinneadh ag {email}',
  'herr.elevaciones.verTodas': 'Taispeáin iad uile ({count})',
  'herr.simular.titulo': 'Triail logáil isteach',
  'herr.simular.ayuda':
    'Abair cé atá ag logáil isteach, cén áit agus cathain, agus féach cén riail a shocraíonn é. Ní athraítear aon rud.',
  'herr.simular.abrir': 'Tosaigh',
  'herr.simular.persona': 'Duine',
  'herr.simular.ip': 'Seoladh IP',
  'herr.simular.ipHaceFalta': 'Tá sé de dhíth: seiceálann riail amháin ar a laghad an líonra.',
  'herr.simular.ipMala': 'Ní seoladh IP é sin.',
  'herr.simular.app': 'Aip',
  'herr.simular.appAyuda':
    'A haitheantóir cliaint. Folamh: ní chuirtear rialacha d’aipeanna áirithe san áireamh.',
  'herr.simular.cuando': 'Dáta agus am',
  'herr.simular.utc': 'In UTC, an t-am a úsáideann na rialacha.',
  'herr.simular.confianza': 'Ó ghléas iontaofa',
  'herr.simular.conApagadas':
    'Cuir rialacha atá múchta san áireamh amhail is go raibh siad ar siúl',
  'herr.simular.entra': 'Gheofaí rochtain',
  'herr.simular.bloqueada': 'Ní bhfaighfí rochtain',
  'herr.simular.pideSegundo': 'D’iarrfaí an dara fachtóir',
  'herr.simular.sinSegundo':
    'Ní bhfaighfí rochtain: tá dara fachtóir riachtanach agus níl ceann ag an duine seo',
  'herr.simular.decide': 'Is í an riail “{name}” a shocraíonn.',
  'herr.simular.ninguna': 'Níl aon riail á shrianadh.',
  'herr.simular.sinGrupos':
    'Níorbh fhéidir linn cuid de ghrúpaí an duine seo a aithint: d’fhéadfadh rialacha de réir grúpa a bheith ar iarraidh anseo.',
  'herr.simular.seCumple': 'I bhfeidhm',
  'herr.simular.no.desactivada': 'Tá sí múchta',
  'herr.simular.no.exenta': 'Tá díolúine ag an duine',
  'herr.simular.no.persona': 'Ní don duine seo í',
  'herr.simular.no.red': 'Níl an líonra ag teacht leis',
  'herr.simular.no.app': 'Is d’aipeanna eile í',
  'herr.simular.no.dispositivo': 'Tá an gléas iontaofa',
  'herr.simular.no.horario': 'Lasmuigh dá huaireanta',
  'herr.simular.limite':
    'Ní sheiceáiltear ach na rialacha, ní an pasfhocal ná an bhfuil an cuntas ar fionraí.',
  'herr.plantilla.titulo': 'Tosaigh le teimpléad',
  'herr.plantilla.ayuda':
    'Athbhreithníonn tú é sula sábhálann tú é, agus sábháiltear múchta é: is tusa a shocraíonn cathain a chuirfear ar siúl é.',
  'herr.plantilla.usar': 'Úsáid',
  'herr.plantilla.oficina': 'Dara fachtóir lasmuigh den oifig',
  'herr.plantilla.oficinaQue':
    'Iarrann sé an dara fachtóir nuair a logáiltear isteach ó líonra nach libhse é. Is tusa a chuireann isteach líonra na hoifige.',
  'herr.plantilla.dispositivo': 'Dara fachtóir ar ghléasanna nua',
  'herr.plantilla.dispositivoQue':
    'Iarrann sé an dara fachtóir nuair nach bhfuil an gléas marcáilte mar ghléas iontaofa.',
  'herr.plantilla.noche': 'Gan rochtain san oíche',
  'herr.plantilla.nocheQue':
    'Cuireann sé bac ar logáil isteach ó 22:00 go 06:00 UTC. Is féidir leat na huaireanta a athrú.',
  'herr.plantilla.finde': 'Gan rochtain ag an deireadh seachtaine',
  'herr.plantilla.findeQue':
    'Cuireann sé bac ar logáil isteach ar an Satharn agus ar an Domhnach, in UTC.',
  'herr.contrasena.generar': 'Cruthaigh pasfhocal láidir',
  'herr.contrasena.generada': 'Pasfhocal cruthaithe',
  'herr.contrasena.copiala':
    'Cóipeáil anois é: nuair a bheidh sé sábháilte, ní thaispeánfar arís é.',
  'herr.dispositivos.cualquierUso': 'Aon úsáid dheireanach',
  'herr.dispositivos.sinUso': 'Gan úsáid le {days} lá',
  'herr.dispositivos.todos': 'Roghnaigh iad uile ({count})',
  'herr.dispositivos.marcar': 'Roghnaigh {name}, {user}',
  'herr.dispositivos.revocar': 'Cúlghair ({count})',
  'herr.dispositivos.titulo': 'Na gléasanna roghnaithe a chúlghairm ({count})?',
  'herr.dispositivos.cuerpo':
    'Ní aithneofar a thuilleadh iad agus caillfidh siad a n-iontaoibh; ag an gcéad logáil isteach eile, cláraítear arís iad mar ghléasanna anaithnide. Baineann sé le: {people}.',
  'herr.estado.titulo': 'Stádas slándála',
  'herr.estado.ayuda': 'Conas atá gach socrú faoi láthair, agus cá n-athraítear é.',
  'herr.estado.bien': 'Go maith',
  'herr.estado.revisar': 'B’fhiú é a sheiceáil',
  'herr.estado.opcional': 'Gan socrú',
  'herr.estado.sinDatos': 'Gan sonraí',
  'herr.estado.cuantas': 'Daoine: {count}',
  'herr.estado.minimo': 'Fad íosta: {count}',
  'herr.estado.activos': 'Gníomhach: {count}',
  'herr.estado.envioFalla': 'Theip ar an seachadadh deireanach',
  'herr.permisos.titulo': 'Cé aige a bhfuil gach cead',
  'herr.permisos.ayuda':
    'Cé na róil a thugann é agus cé a fhaigheann é tríothu. Tá siad uile ag cuntais úinéirí agus riarthóirí, agus tá ardaithe sealadacha in Rochtain phribhléideach.',
  'herr.permisos.ningunRol': 'Ní thugann aon ról é',
  'herr.permisos.nadie': 'Níl ról ag aon duine a thugann é.',
  'herr.evento.titulo': 'Sonraí an imeachta',
  'herr.evento.copiar': 'Cóipeáil mar JSON',
  'herr.evento.noCopiado': 'Níorbh fhéidir é a chóipeáil.',
  'herr.evento.masDePersona': 'Tuilleadh ón duine seo',
  'herr.evento.masDeAccion': 'Tuilleadh den ghníomh seo',
  'herr.importar.titulo': 'Iompórtáil ó CSV',
  'herr.importar.ayuda':
    'Líonann sé an roinn, an post agus an suíomh. Ní athraíonn aon rud go dtí go ndeimhníonn tú é, agus fágann cill fholamh an méid a bhí ann. Ní mór na hainmneacha seo a bheith sa chéad líne:',
  'herr.importar.elegir': 'Roghnaigh comhad CSV',
  'herr.importar.ilegible': 'Ní féidir linn an comhad sin a léamh mar CSV.',
  'herr.importar.sinCorreo': 'Tá an colún “email” ar iarraidh.',
  'herr.importar.sinColumnas': 'Níl aon cholún ann don roinn, don phost ná don suíomh.',
  'herr.importar.vacio': 'Níl ríomhphost in aon líne.',
  'herr.importar.demasiadas': 'Tá níos mó ná {max} duine ann. Roinn an comhad.',
  'herr.importar.cambian': 'Daoine a athróidh: {count}',
  'herr.importar.deA': '{field}: {before} → {after}',
  'herr.importar.iguales': 'Cothrom le dáta cheana: {count}',
  'herr.importar.filasSin': 'Línte gan ríomhphost, fágtha ar lár: {count}',
  'herr.importar.repetidas':
    'Línte arís agus arís eile (is í an ceann deireanach a áirítear): {count}',
  'herr.importar.largos': 'Fágtha ar lár mar go bhfuil luach rófhada',
  'herr.importar.aplicar': 'Cuir i bhfeidhm ({count})',
  'herr.importar.distinto': 'Sábháladh é le hathruithe: féach ar thaifead an duine.',
  'herr.erp.copiar': 'Cóipeáil na ceadanna ó',
  'herr.erp.copiarAyuda':
    'Cuirtear sa tábla iad chun go bhféadfaidh tú iad a athbhreithniú. Ní athraíonn aon rud go dtí go sábhálann tú.',
  'herr.erp.copiados': 'Modúil a athróidh: {count}. Athbhreithnigh iad agus sábháil.',
  'herr.erp.iguales': 'Tá na ceadanna céanna ann cheana.',
  'herr.erp.sinGuardar': 'Na hathruithe a chaitheamh amach?',
  'herr.erp.sinGuardarCuerpo': 'Níor sábháladh na hathruithe do {name}.',
  'herr.registro.aviso':
    'Tá an clár iomlán sa CSV: cé lena mbaineann sé, na dátaí, na cúiseanna agus na nótaí.',
  'herr.registro.cortado': 'Níl sa chomhad ach an {count} is déanaí',
  'herr.registro.incompleto': 'Tá an comhad neamhiomlán: níor tháinig freagra ó {services}',
};
