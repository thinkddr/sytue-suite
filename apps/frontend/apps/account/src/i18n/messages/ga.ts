/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const ga: AppCatalog<typeof en> = {
  'app.title': 'Mo chuntas',
  'app.description': 'Mo chuntas — próifíl, slándáil agus rochtain do chuntais Sytue.',
  'app.lead':
    'Do phróifíl, conas a shíníonn tú isteach agus a chosnaíonn tú an cuntas, agus cá bhfuil sé oscailte.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Seiceáil slándála',
  'checkup.all_good': 'Gach rud ceart: tá do chuntas cosanta go maith.',
  'checkup.dos_pasos': 'Tá fíorú dhá chéim múchta: osclaíonn do phasfhocal amháin an cuntas.',
  'checkup.recuperacion':
    'Gan pas-eochair ná ríomhphost athshlánaithe lasmuigh de Sytue, d’fhéadfadh pasfhocal dearmadta tú a fhágáil amuigh: ní osclaítear bosca poist Sytue gan logáil isteach. Cuir ceann den dá cheann leis; le pas-eochair logálann tú isteach gan pasfhocal.',
  'checkup.sesiones': 'Seisiúin oscailte ar ghléasanna eile: {count}',
  'checkup.contrasenas_app': 'Pasfhocail aipe gan úsáid le 90 lá: {count}',
  'checkup.dispositivos': 'Gléasanna iontaofa nach bhfacthas le 90 lá: {count}',
  'checkup.turn_on': 'Cas air',
  'checkup.add': 'Cuir leis',
  'checkup.review': 'Athbhreithnigh',

  'profile.title': 'Próifíl',
  'profile.name': 'Ainm taispeána',
  'profile.name.hint': 'Mar a fheictear thú ar fud na sraithe.',
  'profile.username': 'Ainm úsáideora',
  'profile.username.hint':
    'Úsáideann daoine ó eagraíochtaí eile ar Sytue One é chun teacht ort, scríobh chugat nó glaoch ort.',
  'profile.email': 'Seoladh ríomhphoist',
  'profile.email.hint': 'Fíoraithe. Is próiseas ar leith é a athrú.',
  'profile.save': 'Sábháil na hathruithe',
  'profile.saving': 'Á shábháil…',
  'profile.saved': 'Athruithe sábháilte.',
  'profile.failed': 'Níorbh fhéidir do chuid athruithe a shábháil. Bain triail eile as.',
  'profile.avatarChange': 'Athraigh abhatár',
  'profile.avatarAdd': 'Cuir abhatár leis',
  'profile.avatarPresets': 'Dathanna réamhshocraithe',
  'profile.avatarUpload': 'Uaslódáil grianghraf…',
  'profile.avatarRemove': 'Bain an t-abhatár',
  'photo.errorFormat': 'Formáid gan tacaíocht. Bain úsáid as JPEG, PNG, WebP nó GIF.',
  'photo.errorProcess': 'Níorbh fhéidir an íomhá a phróiseáil.',
  'photo.errorTooLarge': 'Tá an íomhá rómhór fiú tar éis í a bharrfheabhsú.',
  'photo.errorRead': 'Níorbh fhéidir an íomhá a léamh.',
  'sessions.title': 'Seisiúin oscailte',
  'sessions.current': 'An gléas seo',
  'sessions.signed_in': 'Logáilte isteach {time}',
  'sessions.close_one': 'Dún an seisiún seo',
  'sessions.close_named': 'Dún an seisiún ar {device}',
  'sessions.close_one_confirm':
    'Logálfar {device} amach agus beidh air logáil isteach arís chun do chuntas a úsáid.',
  'sessions.close_others': 'Dún gach seisiún',
  'sessions.close_others_note': 'An ceann seo san áireamh: beidh ort logáil isteach arís.',
  'sessions.close_all_confirm':
    'Dúnfar gach seisiún, an ceann seo san áireamh. Beidh ort logáil isteach arís ar gach gléas.',
  'sessions.empty': 'Níl aon seisiún eile oscailte.',
  'sessions.failed': 'Níorbh fhéidir do sheisiúin a lódáil.',
  'common.loading': 'Á lódáil…',
  'common.retry': 'Bain triail eile as',
  'devices.title': 'Gléasanna',
  'devices.current': 'An gléas seo',
  'devices.trusted': 'Iontaofa',
  'devices.trust': 'Marcáil mar iontaofa',
  'devices.forget': 'Déan dearmad ar an ngléas seo',
  'devices.forget_named': 'Déan dearmad ar {device}',
  'devices.forget_confirm':
    'Ní aithneofar {device} a thuilleadh agus caillfidh sé a stádas iontaofa. Áireofar logáil isteach nua uaidh mar ghléas nua.',
  'devices.empty': 'Níor aithníodh aon ghléas fós.',
  'devices.failed': 'Níorbh fhéidir do ghléasanna a lódáil.',
  'signature.title': 'Síniú sábháilte',
  'signature.help':
    'An síniú a d’iarr tú ar CertiPDF cuimhneamh air agus tú ag síniú de láimh. Stóráiltear é criptithe i do chuntas.',
  'signature.empty':
    'Níl aon síniú sábháilte agat. Agus tú ag síniú de láimh in CertiPDF, cuir tic le «Cuimhnigh ar mo shíniú».',
  'signature.failed': 'Níorbh fhéidir do shíniú sábháilte a lódáil.',
  'signature.preview': 'Do shíniú sábháilte',
  'signature.saved_on': 'Sábháilte ar {date}',
  'signature.delete': 'Scrios an síniú sábháilte',
  'signature.delete_confirm':
    'Scriosfar do shíniú sábháilte. Coinníonn na doiciméid atá sínithe agat cheana é; an chéad uair eile a shíneoidh tú de láimh, beidh ort é a tharraingt arís.',
  'security.title': 'Slándáil',
  'security.failed': 'Chuaigh rud éigin amú. Bain triail eile as.',
  'security.too_many': 'An iomarca iarrachtaí. Fan cúpla nóiméad agus bain triail eile as.',
  'security.password.not_valid':
    'Ní chomhlíonann an pasfhocal nua na riachtanais. Seiceáil an liosta agus bain triail eile as.',
  'security.mfa.not_verified': 'Níl an cód ná an pasfhocal ceart.',
  'security.mfa.already_on':
    'Tá an aip fhíordheimhnithe ar siúl cheana. Cuir as í sula socraíonn tú arís í.',
  'security.mfa.code_wrong':
    'Níl an cód sin ceart. Seiceáil clog do ghléis agus bain triail eile as.',
  'security.mfa.no_setup': 'Níl aon socrú ar siúl. Tosaigh arís.',
  'security.mfa.not_on': 'Níl an aip fhíordheimhnithe ar siúl.',
  'security.session_expired': 'Tá do sheisiún thart. Logáil isteach arís chun leanúint ar aghaidh.',
  'security.passkeys.only_way_in':
    'Níl pasfhocal ar do chuntas, mar sin is í an phas-eochair seo an t-aon bhealach atá agat chun logáil isteach. Cuir pas-eochair eile leis sula mbainfidh tú an ceann seo.',
  'security.mfa.required_by_org':
    'Éilíonn d’eagraíocht fíorú dhá chéim, mar sin caithfidh bealach a bheith agat i gcónaí lena dhéanamh: an aip fhíordheimhnithe nó pas-eochair.',
  'security.passkeys.last_unlocks':
    'Más í an phas-eochair seo a osclaíonn do shonraí criptithe, ní osclófar iad a thuilleadh ar ghléasanna nach bhfuil siad oscailte cheana orthu.',
  'security.passkeys.remove_last_confirm':
    'Ní bheidh tú in ann logáil isteach le {name} a thuilleadh. Is í seo an phas-eochair dheireanach atá agat agus ní úsáideann tú aip fíordheimhnithe, mar sin cuirfear fíorú dhá chéim as agus osclóidh do phasfhocal amháin an cuntas arís.',
  'security.mfa.passkeys_off_hint':
    'Chun é a chur as, bain do phas-eochracha thíos. Gan aon cheann, osclóidh do phasfhocal amháin an cuntas arís.',
  'security.mfa.disable_app_title': 'An mbainfear an aip fhíordheimhnithe?',
  'security.mfa.disable_warning_passkeys':
    'Ní bheidh na cóid athshlánaithe bailí níos mó. Fanfaidh fíorú dhá chéim ar siúl le do phas-eochracha. Do ghníomhartha a iarrann ort a dheimhniú gur tusa atá ann, mar shampla an cuntas a scriosadh, beidh pas-eochair uait a iarrann UAP, méarlorg nó d’aghaidh.',
  'security.password.title': 'Pasfhocal',
  'security.password.warning':
    'Má athraíonn tú é, logálfar amach thú i ngach áit, anseo san áireamh.',
  'security.password.current': 'Pasfhocal reatha',
  'security.password.new': 'Pasfhocal nua',
  'security.password.requirements': 'Riachtanais an phasfhocail nua:',
  'security.password.req_length': {
    one: '{count} charachtar ar a laghad',
    two: '{count} charachtar ar a laghad',
    few: '{count} charachtar ar a laghad',
    many: '{count} gcarachtar ar a laghad',
    other: '{count} carachtar ar a laghad',
  },
  'security.password.req_complexity': 'Litreacha agus uimhir amháin ar a laghad',
  'security.password.req_different': 'Difriúil ón bpasfhocal reatha',
  'security.password.req_met': 'Comhlíonta',
  'security.password.req_pending': 'Níl fós',
  'security.password.submit': 'Athraigh an pasfhocal',
  'security.password.done': 'Pasfhocal athraithe. Dúnadh gach seisiún, an ceann seo san áireamh.',
  'security.password.signin_again': 'Logáil isteach arís',
  'security.mfa.title': 'Fíorú dhá chéim',
  'security.mfa.off': 'Níl sé socraithe. Osclaíonn do phasfhocal amháin an cuntas.',
  'security.mfa.required':
    'Teastaíonn fíorú dhá chéim don ghníomh seo. Socraigh é thíos, ansin sínigh isteach arís.',
  'security.mfa.on': 'Ar siúl. Iarrtar cód ort agus tú ag logáil isteach.',
  'security.mfa.on_passkeys':
    'Ar siúl le do phas-eochracha. Is féidir leat aip fíordheimhnithe a shocrú freisin.',
  'security.mfa.enable': 'Socraigh',
  'security.mfa.scan': "Scan é seo le d'aip fhíordheimhnithe.",
  'security.mfa.qr_alt': 'Cód QR chun fíorú dhá chéim a shocrú',
  'security.mfa.manual': 'Nó cuir isteach an eochair seo de láimh:',
  'security.mfa.code': 'Cód ón aip',
  'security.mfa.confirm': 'Cuir ar siúl',
  'security.mfa.disable': 'Cuir as',
  'security.mfa.disable_hint': 'Chun é a chur as, tabhair cód reatha nó do phasfhocal.',
  'security.mfa.code_or_password': 'Cód ón aip',
  'security.mfa.new_codes': 'Cóid athshlánaithe nua',
  'security.mfa.reautenticar':
    'Ní féidir fíorú dhá chéim a chur ar siúl ná cóid aisghabhála nua a chruthú ach go gairid tar éis logáil isteach. Logáil isteach arís agus bain triail eile as.',
  'security.codes.title': 'Cóid athshlánaithe',
  'security.codes.once':
    'Taispeántar uair amháin iad. Sábháil in áit shábháilte iad: ní oibríonn gach ceann ach uair amháin.',
  'security.codes.saved': 'Tá siad sábháilte agam',
  'security.codes.regenerate_confirm':
    'Stopfaidh do chóid athshlánaithe reatha ag obair láithreach, fiú na cinn atá priontáilte nó sábháilte agat.',
  'security.codes.replaced':
    'Tagann siad in áit na gcód athshlánaithe a bhí agat cheana: ní oibríonn na cinn roimhe sin a thuilleadh, fiú na cinn atá priontáilte nó sábháilte agat.',
  'security.mfa.step.need': 'Sula dtosaíonn tú',
  'security.mfa.step.need.heading': 'A bhfuil uait',
  'security.mfa.step.need.desc':
    'Aip fíordheimhnithe ar do ghuthán. Taispeánann sí cód nua sé dhigit gach 30 soicind.',
  'security.mfa.step.need.apps_title': 'Oibríonn aip fíordheimhnithe ar bith',
  'security.mfa.step.need.apps':
    'Mar shampla: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Mura bhfuil ceann agat, suiteáil é sula leanann tú ar aghaidh.',
  'security.mfa.step.need.next': 'Tosaigh',
  'security.mfa.step.scan': 'Scanáil',
  'security.mfa.step.scan.heading': 'Cuir do chuntas leis an aip',
  'security.mfa.key_label': 'Eochair shocraithe',
  'security.mfa.step.code': 'Cód',
  'security.mfa.step.code.heading': 'Clóscríobh an cód ón aip',
  'security.mfa.step.code.desc':
    'Seiceálann sé seo go réitíonn an aip agus do chuntas sula gcuirtear ar siúl é.',
  'security.mfa.code.hint': 'Sé dhigit. Má athraíonn sé agus tú ag clóscríobh, úsáid an ceann nua.',
  'security.mfa.step.codes.heading': 'Sábháil do chóid athshlánaithe',
  'security.codes.copy': 'Cóipeáil iad uile',
  'security.codes.copied': 'Cóipeáladh na cóid.',
  'security.codes.copy_failed':
    'Níorbh fhéidir cóipeáil. Roghnaigh na cóid agus cóipeáil de láimh iad.',
  'security.codes.download': 'Íoslódáil .txt',
  'security.codes.file_title': 'Cóid athshlánaithe Sytue',
  'security.codes.file_account': 'Cuntas: {account}',
  'security.codes.file_date': 'Cruthaithe: {date}',
  'security.codes.file_note':
    'Oibríonn gach cód uair amháin. Coinnigh an comhad seo in áit shábháilte, i bhfad ó do ghuthán.',
  'security.mfa.step.done': 'Déanta',
  'security.mfa.step.done.heading': 'Tá fíorú dhá chéim ar siúl',
  'security.mfa.step.done.desc':
    'An chéad uair eile a shíníonn tú isteach, iarrfar cód ón aip ort.',
  'security.mfa.passkey_tip.title': 'Cuir pas-eochair leis freisin',
  'security.mfa.passkey_tip':
    'Le pas-eochair, síníonn tú isteach le méarlorg, aghaidh nó glas scáileáin, gan cóid a chlóscríobh.',
  'security.mfa.passkey_tip.action': 'Cuir pas-eochair leis',
  'security.mfa.close': 'Dún',
  'security.mfa.disable_title': 'An gcuirfear fíorú dhá chéim as?',
  'security.mfa.disable_warning': 'Osclóidh do phasfhocal amháin an cuntas arís.',
  'common.cancel': 'Cealaigh',
  'profile.given_name': 'Céadainm',
  'profile.family_name': 'Sloinne',
  'profile.job_title': 'Teideal poist',
  'profile.department': 'Roinn',
  'profile.location': 'Suíomh',
  'profile.locale': 'Teanga',
  'profile.locale.hint': 'Úsáidtear ar fud Sytue é agus sna teachtaireachtaí a sheolaimid chugat.',
  'security.passkeys.title': 'Pas-eochracha',
  'security.passkeys.remove': 'Bain',
  'security.passkeys.remove_named': 'Bain {name}',
  'security.passkeys.remove_confirm': 'Ní bheidh tú in ann logáil isteach le {name} a thuilleadh.',
  'security.passkeys.unnamed': 'Eochair gan ainm',
  'app_passwords.title': 'Pasfhocail aipe',
  'app_passwords.hint':
    "D'aipeanna ríomhphoist a iarrann pasfhocal. Oibríonn gach ceann leis féin agus is féidir é a chúlghairm gan baint leis na cinn eile.",
  'app_passwords.label': 'Cad chuige é',
  'app_passwords.label.hint': 'Mar shampla: ríomhphost ríomhaire glúine, guthán.',
  'app_passwords.create': 'Cruthaigh pasfhocal',
  'app_passwords.revoke': 'Cúlghair',
  'app_passwords.revoke_named': 'Cúlghair {label}',
  'app_passwords.revoke_confirm':
    'Ní bheidh aipeanna a úsáideann {label} in ann logáil isteach a thuilleadh. Ní féidir é seo a chealú.',
  'app_passwords.empty': 'Níl aon phasfhocal aipe fós.',
  'app_passwords.failed': 'Níorbh fhéidir do phasfhocail aipe a lódáil.',
  'app_passwords.unnamed': 'Gan ainm',
  'app_passwords.once':
    'Taispeántar uair amháin é. Cóipeáil isteach san aip anois é: ní féidir é a fheiceáil arís.',
  'app_passwords.saved': 'Tá sé cóipeáilte agam',
  'app_passwords.never_used': 'Níor úsáideadh riamh',
  'app_passwords.last_used': 'Úsáidte go deireanach {date}',
  'app_passwords.reautenticar':
    'Ní féidir pasfhocal aipe a chruthú ach laistigh de chúig nóiméad ón logáil isteach. Logáil isteach arís agus bain triail eile as.',
  'profile.apple': 'Socraigh Mail agus Féilire ar ghléasanna Apple',
  'profile.apple.hint': "Íoslódálann sé próifíl chumraíochta d'iPhone, iPad agus Mac.",
  'security.passkeys.hint':
    "Logáil isteach le do mhéarlorg, d'aghaidh nó eochair slándála, gan pasfhocal a chlóscríobh.",
  'security.passkeys.add': 'Cuir pas-eochair leis',
  'security.passkeys.adding': 'Ag fanacht le do ghléas…',
  'security.passkeys.name': 'Tabhair ainm air',
  'security.passkeys.name.hint': 'Mar shampla: an ríomhaire glúine seo, eochair USB.',
  'security.passkeys.duplicada': 'Tá an eochair sin cláraithe ar an gcuntas seo cheana.',
  'security.passkeys.no_soportado': 'Ní thacaíonn an brabhsálaí seo le pas-eochracha.',
  'security.passkeys.error': 'Níorbh fhéidir an phas-eochair a chur leis. Bain triail eile as.',
  'security.passkeys.reautenticar':
    'Ní féidir pas-eochair a chur leis nó a bhaint ach laistigh de chúig nóiméad ón logáil isteach. Logáil isteach arís agus bain triail eile as.',
  'security.passkeys.sin_prf':
    'Cuireadh an phas-eochair leis. Oibríonn sí chun logáil isteach, ach ní féidir léi do shonraí criptithe a oscailt: ní thacaíonn an fíordheimhneoir seo ná an brabhsálaí seo leis. Cuir ceann eile leis; de ghnáth oibríonn an ceann ar an ngléas seo.',
  'security.passkeys.codes':
    'Tagann cóid athshlánaithe le do chéad phas-eochair. Má chailleann tú do phas-eochracha, cuir isteach ceann acu nuair a iarrann Sytue ID ort a dhearbhú gur tusa atá ann. Ní dhíghlasálann siad do shonraí criptithe.',
  'security.passkeys.codes.continue': 'Lean ar aghaidh',
  'plan.title': 'Plean agus stóráil',
  'plan.loading': 'Do phlean á lódáil…',
  'plan.free': 'Plean saor in aisce',
  'plan.pro': 'Plean Pro · 200 GB',
  'plan.enterprise': 'Plean Enterprise · 1 TB · Tacaíocht Premium',
  'plan.storage': 'Stóráil in úsáid',
  'plan.externalNote': 'Méadaíonn stóras ceangailte d’acmhainn stórála in Sytue.',
  'plan.externalCapacity': 'Cuireann stóras ceangailte {capacity} leis.',
  'plan.externalUnknown': 'Ní thugann an soláthraí eolas faoina acmhainn stórála.',
  'plan.baseUsage': 'Sytue: {used} as {total}',
  'plan.paidUntil': 'Íoctha go dtí',
  'plan.upgrade': 'Faigh níos mó spáis',
  'plan.upgrade.hint':
    '200 GB ar €5/Úsáideoir/Mí (Pro) nó 1 TB le Tacaíocht Premium ar €25/Úsáideoir/Mí (Enterprise), do do ríomhphost, comhaid, grianghraif agus cáipéisí. Cealaigh cibé uair is mian leat.',
  'plan.upgrade.soon': 'Tá pleananna íoctha ag teacht go luath; ní féidir iad a cheannach fós.',
  'plan.unavailable': 'Níl íocaíochtaí ar fáil ar an suiteáil seo fós.',
  'plan.error': 'Níorbh fhéidir linn do phlean a lódáil. Bain triail eile as ar ball.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Logáil isteach agus athshlánú',
  'recovery.hint':
    'Is féidir leat logáil isteach le d’@ainm úsáideora, do sheoladh Sytue, d’uimhir fóin póca nó do ríomhphost athshlánaithe, i gcónaí leis an bpasfhocal céanna. Faigheann an ríomhphost athshlánaithe an nasc chun é a athshocrú freisin.',
  'recovery.phone': 'Uimhir fóin póca',
  'recovery.phone.hint': 'Deimhnithe i dteachtaireacht téacs nuair a cruthaíodh an cuntas.',
  'recovery.email': 'Ríomhphost athshlánaithe',
  'recovery.new': 'Ríomhphost athshlánaithe nua',
  'recovery.send': 'Seol nasc deimhnithe',
  'recovery.sent': 'Seoladh an nasc. Oscail é ón seoladh sin chun é a dheimhniú.',
  'recovery.remove': 'Bain',
  'recovery.removed': 'Baineadh an ríomhphost athshlánaithe.',
  'recovery.invalid':
    'Ní féidir an seoladh sin a úsáid: caithfidh sé a bheith bailí agus lasmuigh de Sytue.',
  'recovery.wrong_password': 'Níl an pasfhocal ceart.',
  'recovery.failed': 'Níorbh fhéidir é a shábháil. Bain triail eile as i gceann tamaill.',
  'recovery.password.hint':
    'Teastaíonn do phasfhocal reatha le haghaidh aon athrú ar an gcárta seo.',
  'recovery.username.new': 'Ainm úsáideora nua',
  'recovery.username.hint':
    'Coinnítear an ceann a fhágann tú in áirithe duit ar feadh 30 lá, agus is féidir é a athrú uair amháin gach 30 lá.',
  'recovery.username.change': 'Athraigh an t-ainm úsáideora',
  'recovery.username.changed': 'Athraíodh an t-ainm úsáideora.',
  'recovery.username.invalid':
    'Níl an t-ainm úsáideora sin bailí: úsáid 3 go 64 litir, uimhir, ponc nó fleasc.',
  'recovery.username.taken': 'Níl an t-ainm úsáideora sin ar fáil.',
  'recovery.username.recent': 'D’athraigh tú d’ainm úsáideora níos lú ná 30 lá ó shin.',
  'recovery.username.is_address':
    'Is é d’ainm úsáideora do sheoladh Sytue agus níorbh fhéidir a bhosca poist a bhogadh, mar sin níor athraíodh faic.',
  'recovery.username.address_hint':
    'Is é d’ainm úsáideora do sheoladh Sytue: má athraíonn tú é, athraíonn do sheoladh. Leanann an seanseoladh ag fáil do phoist agus ní féidir le haon duine eile é a thógáil. Is féidir é a athrú uair amháin gach 30 lá.',
  'recovery.username.address_changed':
    'Is é {address} do sheoladh anois. Sroicheann post chuig an seanseoladh thú fós.',
  'recovery.phone.none':
    'Níl uimhir fóin phóca agat fós: cuir ceann leis chun síniú isteach leis freisin.',
  'recovery.phone.new': 'Uimhir fóin phóca nua',
  'recovery.phone.format': 'Le cód na tíre, mar shampla +353 85 000 0000.',
  'recovery.phone.send': 'Seol cód',
  'recovery.phone.sent': 'Sheolamar cód i dteachtaireacht téacs chuig {phone}.',
  'recovery.phone.code': 'Cód',
  'recovery.phone.confirm': 'Deimhnigh',
  'recovery.phone.changed': 'Sábháladh an uimhir fóin phóca.',
  'recovery.phone.invalid': 'Níl an uimhir sin bailí: scríobh í le cód na tíre.',
  'recovery.phone.same': 'Is í sin d’uimhir fóin phóca cheana féin.',
  'recovery.phone.wait': 'Fan nóiméad sula n-iarrfaidh tú cód eile.',
  'recovery.phone.limit': 'Iarradh an iomarca cód. Bain triail eile as ar ball.',
  'recovery.phone.code_wrong': 'Níl an cód ceart.',
  'recovery.phone.code_expired': 'Tá an cód imithe in éag. Iarr ceann eile.',
  'recovery.phone.has_account': 'Baineann an uimhir fóin phóca sin le cuntas eile cheana.',
  'recovery.phone.unavailable':
    'Ní féidir teachtaireachtaí téacs a sheoladh faoi láthair. Bain triail eile as ar ball.',
  'delete.title': 'Scrios mo chuntas',
  'delete.hint':
    'Scriostar do shonraí logála isteach agus gach rud nach mbaineann ach leatsa; fanann an méid a bhaineann le d’eagraíocht inti. Is féidir an cuntas a aisghabháil ar feadh 30 lá.',
  'delete.link': 'Féach cad a scriostar agus lean ar aghaidh',
  'common.copy': 'Cóipeáil',
  'common.save': 'Sábháil',
  'common.copied': 'Cóipeáilte.',
  'common.copy_failed': 'Níorbh fhéidir é a chóipeáil. Roghnaigh é agus cóipeáil de láimh é.',
  'security.passkeys.added_on': 'Curtha leis ar {date}',
  'security.passkeys.last_used': 'Úsáidte go deireanach {time}',
  'security.passkeys.never_used': 'Gan úsáid fós',
  'security.passkeys.rename': 'Athainmnigh',
  'security.passkeys.rename_named': 'Athainmnigh {name}',
  'security.passkeys.rename_label': 'Ainm nua',
  'security.passkeys.rename_failed': 'Níorbh fhéidir an t-ainm a athrú. Bain triail eile as.',
  'security.codes.print': 'Priontáil',
  'security.password.suggest': 'Mol pasfhocal láidir',
  'security.password.suggested':
    'Sábháil i do bhainisteoir pasfhocal é sula n-athraíonn tú é: beidh sé ag teastáil uait chun síniú isteach.',
  'activity.title': 'Gníomhaíocht le déanaí',
  'activity.hint':
    'Síniú isteach agus athruithe slándála ar do chuntas le {days} lá anuas, an ceann is déanaí ar dtús.',
  'activity.empty': 'Faic le {days} lá anuas.',
  'activity.failed': 'Níorbh fhéidir an ghníomhaíocht le déanaí a lódáil.',
  'activity.more': 'Taispeáin gach rud',
  'activity.not_you':
    'Rud nach n-aithníonn tú? Athraigh do phasfhocal agus dún na seisiúin oscailte.',
  'activity.change_password': 'Athraigh an pasfhocal',
  'activity.see_sessions': 'Féach na seisiúin oscailte',
  'activity.kind.signin': 'Síniú isteach',
  'activity.kind.signin_locked': 'Síniú isteach blocáilte tar éis iarrachtaí teipthe',
  'activity.kind.password_changed': 'Pasfhocal athraithe',
  'activity.kind.mfa_enabled': 'Fíorú dhá chéim casta air',
  'activity.kind.mfa_disabled': 'Aip fhíordheimhnithe bainte',
  'activity.kind.recovery_codes': 'Cóid aisghabhála nua',
  'activity.kind.passkey_added': 'Eochair rochtana curtha leis',
  'activity.kind.passkey_removed': 'Eochair rochtana bainte',
  'activity.kind.passkey_renamed': 'Eochair rochtana athainmnithe',
  'activity.kind.app_password_created': 'Pasfhocal aipe cruthaithe',
  'activity.kind.app_password_revoked': 'Pasfhocal aipe cúlghairthe',
  'activity.kind.sessions_closed': 'Seisiúin dúnta',
  'activity.kind.device_trusted': 'Gléas marcáilte mar iontaofa',
  'activity.kind.device_removed': 'Gléas dearmadta',
  'activity.kind.recovery_changed': 'Roghanna aisghabhála athraithe',
  'activity.kind.username_changed': 'Ainm úsáideora athraithe',
  'activity.kind.other': 'Athrú ar an gcuntas',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'I gceart: {ok} as {total}',
  'checkup.unknown': 'Níorbh fhéidir a sheiceáil: {what}',
  'checkup.ok.recuperacion':
    'Is féidir leat filleadh ar an gcuntas má dhéanann tú dearmad ar do phasfhocal',
  'checkup.ok.sesiones': 'Níl aon seisiún ar ghléasanna eile',
  'checkup.ok.contrasenas_app': 'Níl aon phasfhocal aipe gan úsáid le 90 lá',
  'checkup.ok.dispositivos': 'Níl aon ghléas iontaofa nach bhfacthas le 90 lá',

  // --- Buscador del índice ---
  'search.label': 'Aimsigh socrú',
  'search.empty': 'Níl aon socrú ag teacht leis sin.',
  'search.results': 'Socruithe a aimsíodh: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Taispeáin: {field}',
  'password.caps': 'Tá Caps Lock ar siúl.',
  'password.unset':
    'Níl pasfhocal ag an gcuntas seo: logálann tú isteach le pas-eochair nó trí d’eagraíocht.',
  'password.unknown':
    'Níl a fhios againn ar athraíodh an pasfhocal. Bain triail as logáil isteach leis an gceann nua sula ndéanann tú arís é.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Athruithe gan sábháil',
  'profile.discard': 'Caith na hathruithe uait',
  'profile.email.hint_plain': 'Is próiseas ar leith é a athrú.',
  'verify.pending':
    'Níl an seoladh seo fíoraithe fós: oscail an nasc sa ríomhphost a sheolaimid chugat.',
  'verify.send': 'Seol an nasc arís',
  'verify.sent': 'Seoladh an nasc. Oscail é ón mbosca poist sin agus athlódáil an leathanach seo.',
  'verify.failed': 'Níorbh fhéidir an nasc a sheoladh. Bain triail eile as níos déanaí.',
  'verify.unknown':
    'Níl a fhios againn ar seoladh an nasc. Féach ar do bhosca isteach sula n-iarrann tú ceann eile.',

  // --- Tarjeta de contacto ---
  'card.title': 'Do chárta teagmhála',
  'card.hint':
    'Comhad le d’ainm, do theideal poist agus do sheoladh ríomhphoist, le tabhairt do cibé duine is mian leat.',
  'card.phone': 'Cuir m’uimhir fóin phóca san áireamh: {phone}',
  'card.download': 'Íoslódáil .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Frámaigh do ghrianghraf',
  'crop.hint':
    'Tarraing an grianghraf nó úsáid na sleamhnáin, a bhogann leis na saigheadeochracha freisin.',
  'crop.zoom': 'Méadú',
  'crop.x': 'Suíomh cothrománach',
  'crop.y': 'Suíomh ingearach',
  'crop.use': 'Úsáid an grianghraf',

  // --- Organizaciones ---
  'orgs.title': 'D’eagraíochtaí',
  'orgs.hint': 'Is é riarachán na heagraíochta a láimhseálann teacht isteach agus imeacht.',
  'orgs.in_use': 'In úsáid',
  'orgs.not_active': 'Neamhghníomhach',
  'orgs.personal': 'Cuntas pearsanta',
  'orgs.switch': 'Athraigh',
  'orgs.switch_named': 'Athraigh go {org}',
  'orgs.switch_failed': 'Níorbh fhéidir an eagraíocht a athrú. Bain triail eile as.',
  'orgs.failed': 'Níorbh fhéidir d’eagraíochtaí a lódáil.',
  'orgs.empty': 'Ní bhaineann an cuntas seo le haon eagraíocht.',
  'orgs.role.owner': 'Úinéir',
  'orgs.role.admin': 'Riarthóir',
  'orgs.role.member': 'Ball',
  'orgs.role.billing': 'Billeáil',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Stóras',
  'storage.org_hint':
    'Is leis an eagraíocht ar fad an spás seo, agus is é a riarachán a bhainistíonn é.',
  'storage.failed': 'Níorbh fhéidir an spás úsáidte a lódáil.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Sonraí',
  'sessions.close_rest': 'Dún na seisiúin eile',
  'sessions.close_rest_confirm':
    'Seisiúin oscailte: {total}. Dúntar iad uile ach an ceann atá in úsáid agat anois.',
  'sessions.close_rest_done': 'Déanta: tá na seisiúin eile dúnta.',
  'sessions.close_rest_failed': 'Níor dúnadh iad. Seisiúin eile atá fós oscailte: {count}',
  'sessions.maybe_this': 'Is cosúil gurb é an brabhsálaí seo é',
  'sessions.how': 'Logáladh isteach le',
  'sessions.amr.org': 'D’eagraíocht',
  'sessions.expires': 'Rachaidh in éag',
  'sessions.browser': 'Brabhsálaí',
  'devices.first_seen': 'Chonacthas den chéad uair',
  'devices.last_seen': 'Chonacthas go deireanach',
  'devices.forget_old': 'Déan dearmad orthu siúd nach bhfacthas le 90 lá',
  'devices.forget_old_confirm':
    'Gléasanna a ndéanfar dearmad orthu: {count}. Ní bheidh siad iontaofa a thuilleadh agus iarrfaidh siad an fíorú dhá chéim arís.',
  'devices.forget_old_kept':
    'Coinnithe mar go bhfuil siad cosúil leis an mbrabhsálaí seo: {device}',
  'cleanup.working': 'Ar siúl: {done} as {total}',
  'cleanup.done': 'Bainte: {done}',
  'cleanup.partial': 'Bainte: {done}. Fós le déanamh: {left}.',
  'cleanup.wait':
    'An iomarca iarratas i ndiaidh a chéile: is féidir leat leanúint ar aghaidh i gceann {seconds} s.',
  'cleanup.unknown': 'Níor tháinig freagra agus níl a fhios againn an ndearnadh é.',
  'cleanup.check': 'Seiceáil arís',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Cúlghair na cinn gan úsáid le 90 lá',
  'app_passwords.revoke_old_confirm':
    'Pasfhocail a chúlghairfear: {count}. Stopfaidh na haipeanna a úsáideann iad de bheith ag nascadh.',
  'connect.title': 'Sonraí ceangail',
  'connect.hint':
    'An méid a iarrann an aip chomh maith leis an bpasfhocal sin. Úsáideann an dá fhreastalaí ríomhphoist SSL/TLS.',
  'connect.failed': 'Níorbh fhéidir na sonraí ceangail a lódáil.',
  'connect.user': 'Do sheoladh (ainm úsáideora)',
  'connect.imap_host': 'Freastalaí isteach (IMAP)',
  'connect.imap_port': 'Port isteach',
  'connect.smtp_host': 'Freastalaí amach (SMTP)',
  'connect.smtp_port': 'Port amach',
  'connect.caldav': 'Féilire (CalDAV)',
  'connect.carddav': 'Teagmhálaithe (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Cóid athshlánaithe fágtha: {count}',
  'security.codes.low': 'Iarr cinn nua sula mbeidh siad ídithe.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Scag de réir cineáil',
  'activity.filter.all': 'Gach rud',
  'activity.new_ip': 'Seoladh IP nach bhfacthas roimhe seo sa liosta seo',
  'activity.export_hint': 'Sraitheanna: {count}, leis an dáta, an teagmhas agus an seoladh IP.',
  'activity.csv.date': 'Dáta',
  'activity.csv.event': 'Teagmhas',
  'activity.export': 'Íoslódáil .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Níorbh mise é',
  'notme.sessions':
    'Tosaigh anseo: logáiltear amach aon duine a tháinig isteach agus fágtar do sheisiún féin amháin oscailte.',
  'notme.devices':
    'Marcáil na cinn nach n-aithníonn tú: scipeálann gléas iontaofa an fíorú dhá chéim.',
  'notme.apps':
    'Marcáil na cinn nach n-aithníonn tú: osclaíonn siad do ríomhphost gan fíorú dhá chéim, agus ní chúlghaireann athrú pasfhocail iad.',
  'notme.second':
    'Seiceáil go bhfuil an fíorú dhá chéim ar siúl agus gur leatsa gach a bhfuil anseo.',
  'notme.elsewhere':
    'Baintear nó athraítear rud ina rannán féin. Nuair a fhilleann tú, leanann tú ar aghaidh ón gcéim seo.',
  'notme.password':
    'Fág é seo go deireadh: dúnann an t-athrú gach seisiún, an ceann seo san áireamh.',
  'notme.remove': 'Bain na cinn mharcáilte',
};
