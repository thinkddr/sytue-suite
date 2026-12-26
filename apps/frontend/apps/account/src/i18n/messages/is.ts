/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const is: AppCatalog<typeof en> = {
  'app.title': 'Reikningurinn minn',
  'app.description': 'Reikningurinn minn — prófíll, öryggi og aðgangur að Sytue-reikningnum þínum.',
  'app.lead':
    'Prófíllinn þinn, hvernig þú skráir þig inn og verndar reikninginn og hvar hann er opinn.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Öryggisskoðun',
  'checkup.all_good': 'Allt í lagi: reikningurinn þinn er vel varinn.',
  'checkup.dos_pasos': 'Tveggja þrepa staðfesting er óvirk: lykilorðið eitt opnar reikninginn.',
  'checkup.recuperacion':
    'Án aðgangslykils eða endurheimtarnetfangs utan Sytue getur gleymt lykilorð læst þig úti: Sytue-pósthólf opnast ekki fyrr en þú hefur skráð þig inn. Bættu öðru hvoru við; með aðgangslykli skráir þú þig inn án lykilorðs.',
  'checkup.sesiones': 'Opnar lotur á öðrum tækjum: {count}',
  'checkup.contrasenas_app': 'Forritalykilorð ónotuð í 90 daga: {count}',
  'checkup.dispositivos': 'Traust tæki ekki séð í 90 daga: {count}',
  'checkup.turn_on': 'Kveikja',
  'checkup.add': 'Bæta við',
  'checkup.review': 'Yfirfara',

  'profile.title': 'Prófíll',
  'profile.name': 'Birtingarnafn',
  'profile.name.hint': 'Hvernig þú birtist í öllum pakkanum.',
  'profile.username': 'Notandanafn',
  'profile.username.hint':
    'Fólk í öðrum stofnunum á Sytue One notar það til að finna þig, skrifa þér eða hringja í þig.',
  'profile.email': 'Netfang',
  'profile.email.hint': 'Staðfest. Að breyta því er sérstakt ferli.',
  'profile.save': 'Vista breytingar',
  'profile.saving': 'Vistar…',
  'profile.saved': 'Breytingar vistaðar.',
  'profile.failed': 'Ekki tókst að vista breytingarnar. Reyndu aftur.',
  'profile.avatarChange': 'Breyta auðkennismynd',
  'profile.avatarAdd': 'Bæta við auðkennismynd',
  'profile.avatarPresets': 'Forstillt litir',
  'profile.avatarUpload': 'Hlaða upp mynd…',
  'profile.avatarRemove': 'Fjarlægja auðkennismynd',
  'photo.errorFormat': 'Óstutt snið. Notaðu JPEG, PNG, WebP eða GIF.',
  'photo.errorProcess': 'Ekki tókst að vinna myndina.',
  'photo.errorTooLarge': 'Myndin er of stór, jafnvel eftir bestun.',
  'photo.errorRead': 'Ekki tókst að lesa myndina.',
  'sessions.title': 'Opnar lotur',
  'sessions.current': 'Þetta tæki',
  'sessions.signed_in': 'Innskráð {time}',
  'sessions.close_one': 'Loka þessari lotu',
  'sessions.close_named': 'Loka lotunni á {device}',
  'sessions.close_one_confirm':
    '{device} verður skráð út og þarf að skrá sig inn aftur til að nota aðganginn þinn.',
  'sessions.close_others': 'Loka öllum setum',
  'sessions.close_others_note': 'Þessari líka: þú þarft að skrá þig inn aftur.',
  'sessions.close_all_confirm':
    'Öllum lotum verður lokað, líka þessari. Þú þarft að skrá þig inn aftur á hverju tæki.',
  'sessions.empty': 'Engar aðrar lotur eru opnar.',
  'sessions.failed': 'Ekki tókst að sækja loturnar þínar.',
  'common.loading': 'Hleður…',
  'common.retry': 'Reyna aftur',
  'devices.title': 'Tæki',
  'devices.current': 'Þetta tæki',
  'devices.trusted': 'Treyst',
  'devices.trust': 'Merkja sem treyst',
  'devices.forget': 'Gleyma þessu tæki',
  'devices.forget_named': 'Gleyma {device}',
  'devices.forget_confirm':
    '{device} verður ekki lengur þekkt og missir stöðu sína sem traust tæki. Ný innskráning þaðan telst nýtt tæki.',
  'devices.empty': 'Engin tæki hafa verið þekkt enn.',
  'devices.failed': 'Ekki tókst að sækja tækin þín.',
  'signature.title': 'Vistuð undirskrift',
  'signature.help':
    'Undirskriftin sem þú baðst CertiPDF að muna þegar þú undirritaðir í höndunum. Hún er geymd dulkóðuð á reikningnum þínum.',
  'signature.empty':
    'Þú átt enga vistaða undirskrift. Þegar þú undirritar í höndunum í CertiPDF skaltu haka við «Muna undirskriftina mína».',
  'signature.failed': 'Ekki tókst að hlaða vistuðu undirskriftinni.',
  'signature.preview': 'Vistaða undirskriftin þín',
  'signature.saved_on': 'Vistuð {date}',
  'signature.delete': 'Eyða vistaðri undirskrift',
  'signature.delete_confirm':
    'Vistuðu undirskriftinni þinni verður eytt. Skjöl sem þú hefur þegar undirritað halda henni; næst þegar þú undirritar í höndunum þarftu að teikna hana aftur.',
  'security.title': 'Öryggi',
  'security.failed': 'Eitthvað fór úrskeiðis. Reyndu aftur.',
  'security.too_many': 'Of margar tilraunir. Bíddu í nokkrar mínútur og reyndu aftur.',
  'security.password.not_valid':
    'Nýja lykilorðið uppfyllir ekki kröfurnar. Skoðaðu listann og reyndu aftur.',
  'security.mfa.not_verified': 'Kóðinn eða lykilorðið er ekki rétt.',
  'security.mfa.already_on':
    'Þegar er kveikt á auðkenningarforritinu. Slökktu á því áður en þú setur það upp aftur.',
  'security.mfa.code_wrong':
    'Þessi kóði er ekki réttur. Athugaðu klukkuna í tækinu og reyndu aftur.',
  'security.mfa.no_setup': 'Engin uppsetning er í gangi. Byrjaðu aftur.',
  'security.mfa.not_on': 'Ekki er kveikt á auðkenningarforritinu.',
  'security.session_expired': 'Lotunni þinni er lokið. Skráðu þig inn aftur til að halda áfram.',
  'security.passkeys.only_way_in':
    'Reikningurinn þinn er ekki með lykilorð, svo þessi aðgangslykill er eina leiðin þín til að skrá þig inn. Bættu við öðrum aðgangslykli áður en þú fjarlægir þennan.',
  'security.mfa.required_by_org':
    'Fyrirtækið þitt krefst tveggja þrepa staðfestingar, svo þú þarft alltaf að hafa leið til að ljúka henni: auðkenningarforritið eða aðgangslykil.',
  'security.passkeys.last_unlocks':
    'Ef það er þessi lykill sem opnar dulkóðuðu gögnin þín hætta þau að opnast í tækjum þar sem þau eru ekki þegar opin.',
  'security.passkeys.remove_last_confirm':
    'Þú getur ekki lengur skráð þig inn með {name}. Þetta er síðasti aðgangslykillinn þinn og þú notar ekki auðkenningarforrit, svo slökkt verður á tveggja þrepa staðfestingu og lykilorðið eitt dugir aftur til að opna reikninginn.',
  'security.mfa.passkeys_off_hint':
    'Til að slökkva á henni skaltu fjarlægja aðgangslyklana þína hér fyrir neðan. Án þeirra dugir lykilorðið eitt aftur til að opna reikninginn.',
  'security.mfa.disable_app_title': 'Fjarlægja auðkenningarforritið?',
  'security.mfa.disable_warning_passkeys':
    'Endurheimtarkóðarnir hætta að virka. Áfram verður kveikt á tveggja þrepa staðfestingu með aðgangslyklunum þínum. Fyrir aðgerðir sem biðja þig að staðfesta að þetta sért þú, eins og að eyða reikningnum, þarftu lykil sem biður um PIN-númer, fingrafar eða andlit.',
  'security.password.title': 'Lykilorð',
  'security.password.warning': 'Að breyta því skráir þig út alls staðar, líka hér.',
  'security.password.current': 'Núverandi lykilorð',
  'security.password.new': 'Nýtt lykilorð',
  'security.password.requirements': 'Kröfur til nýja lykilorðsins:',
  'security.password.req_length': {
    one: 'Að minnsta kosti {count} stafur',
    other: 'Að minnsta kosti {count} stafir',
  },
  'security.password.req_complexity': 'Bókstafir og að minnsta kosti einn tölustafur',
  'security.password.req_different': 'Annað en núverandi lykilorð',
  'security.password.req_met': 'Uppfyllt',
  'security.password.req_pending': 'Ekki enn',
  'security.password.submit': 'Breyta lykilorði',
  'security.password.done': 'Lykilorði breytt. Öllum lotum var lokað, þar á meðal þessari.',
  'security.password.signin_again': 'Skrá inn aftur',
  'security.mfa.title': 'Tveggja þrepa staðfesting',
  'security.mfa.off': 'Ekki sett upp. Lykilorðið eitt og sér opnar reikninginn.',
  'security.mfa.required':
    'Þessi aðgerð krefst tveggja þrepa staðfestingar. Settu hana upp hér að neðan og skráðu þig svo inn aftur.',
  'security.mfa.on': 'Kveikt. Kóða er krafist við innskráningu.',
  'security.mfa.on_passkeys':
    'Kveikt með aðgangslyklunum þínum. Þú getur líka sett upp auðkenningarforrit.',
  'security.mfa.enable': 'Setja upp',
  'security.mfa.scan': 'Skannaðu þetta með auðkenningarforritinu þínu.',
  'security.mfa.qr_alt': 'QR-kóði til að setja upp tveggja þrepa staðfestingu',
  'security.mfa.manual': 'Eða sláðu þennan lykil inn handvirkt:',
  'security.mfa.code': 'Kóði úr forritinu',
  'security.mfa.confirm': 'Kveikja',
  'security.mfa.disable': 'Slökkva',
  'security.mfa.disable_hint': 'Til að slökkva skaltu gefa upp gildan kóða eða lykilorðið þitt.',
  'security.mfa.code_or_password': 'Kóði úr forritinu',
  'security.mfa.new_codes': 'Nýir endurheimtarkóðar',
  'security.mfa.reautenticar':
    'Aðeins er hægt að kveikja á tveggja þrepa staðfestingu eða búa til nýja endurheimtarkóða skömmu eftir innskráningu. Skráðu þig inn aftur og reyndu aftur.',
  'security.codes.title': 'Endurheimtarkóðar',
  'security.codes.once':
    'Sýndir einu sinni. Geymdu þá á öruggum stað: hver virkar aðeins einu sinni.',
  'security.codes.saved': 'Ég hef vistað þá',
  'security.codes.regenerate_confirm':
    'Núverandi endurheimtarkóðar hætta strax að virka, líka þeir sem þú hefur prentað út eða vistað.',
  'security.codes.replaced':
    'Þeir koma í stað endurheimtarkóðanna sem þú varst með: þeir fyrri virka ekki lengur, ekki heldur þeir sem þú hefur prentað út eða vistað.',
  'security.mfa.step.need': 'Áður en þú byrjar',
  'security.mfa.step.need.heading': 'Það sem þú þarft',
  'security.mfa.step.need.desc':
    'Auðkenningarforrit í símanum. Það sýnir nýjan sex stafa kóða á 30 sekúndna fresti.',
  'security.mfa.step.need.apps_title': 'Hvaða auðkenningarforrit sem er virkar',
  'security.mfa.step.need.apps':
    'Til dæmis: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Ef þú átt ekkert slíkt skaltu setja það upp áður en þú heldur áfram.',
  'security.mfa.step.need.next': 'Byrja',
  'security.mfa.step.scan': 'Skanna',
  'security.mfa.step.scan.heading': 'Bættu reikningnum þínum við forritið',
  'security.mfa.key_label': 'Uppsetningarlykill',
  'security.mfa.step.code': 'Kóði',
  'security.mfa.step.code.heading': 'Sláðu inn kóðann úr forritinu',
  'security.mfa.step.code.desc':
    'Þannig er gengið úr skugga um að forritið og reikningurinn passi saman áður en kveikt er á þessu.',
  'security.mfa.code.hint':
    'Sex tölustafir. Ef hann breytist á meðan þú skrifar skaltu nota þann nýja.',
  'security.mfa.step.codes.heading': 'Vistaðu endurheimtarkóðana',
  'security.codes.copy': 'Afrita alla',
  'security.codes.copied': 'Kóðar afritaðir.',
  'security.codes.copy_failed': 'Ekki tókst að afrita. Veldu kóðana og afritaðu þá handvirkt.',
  'security.codes.download': 'Sækja .txt',
  'security.codes.file_title': 'Endurheimtarkóðar Sytue',
  'security.codes.file_account': 'Reikningur: {account}',
  'security.codes.file_date': 'Búið til: {date}',
  'security.codes.file_note':
    'Hver kóði virkar einu sinni. Geymdu skrána á öruggum stað, fjarri símanum.',
  'security.mfa.step.done': 'Lokið',
  'security.mfa.step.done.heading': 'Kveikt er á tveggja þrepa staðfestingu',
  'security.mfa.step.done.desc': 'Næst þegar þú skráir þig inn verður beðið um kóða úr forritinu.',
  'security.mfa.passkey_tip.title': 'Bættu líka við aðgangslykli',
  'security.mfa.passkey_tip':
    'Með aðgangslykli skráir þú þig inn með fingrafari, andliti eða skjálás, án þess að slá inn kóða.',
  'security.mfa.passkey_tip.action': 'Bæta við aðgangslykli',
  'security.mfa.close': 'Loka',
  'security.mfa.disable_title': 'Slökkva á tveggja þrepa staðfestingu?',
  'security.mfa.disable_warning': 'Þá dugir lykilorðið eitt aftur til að opna reikninginn.',
  'common.cancel': 'Hætta við',
  'profile.given_name': 'Fornafn',
  'profile.family_name': 'Eftirnafn',
  'profile.job_title': 'Starfsheiti',
  'profile.department': 'Deild',
  'profile.location': 'Staðsetning',
  'profile.locale': 'Tungumál',
  'profile.locale.hint': 'Notað í öllu Sytue og í skilaboðunum sem við sendum þér.',
  'security.passkeys.title': 'Aðgangslyklar',
  'security.passkeys.remove': 'Fjarlægja',
  'security.passkeys.remove_named': 'Fjarlægja {name}',
  'security.passkeys.remove_confirm': 'Þú getur ekki lengur skráð þig inn með {name}.',
  'security.passkeys.unnamed': 'Ónefndur lykill',
  'app_passwords.title': 'Forritalykilorð',
  'app_passwords.hint':
    'Fyrir póstforrit sem biðja um lykilorð. Hvert þeirra virkar sjálfstætt og hægt er að afturkalla það án þess að snerta hin.',
  'app_passwords.label': 'Til hvers er það',
  'app_passwords.label.hint': 'Til dæmis: póstur á fartölvu, sími.',
  'app_passwords.create': 'Búa til lykilorð',
  'app_passwords.revoke': 'Afturkalla',
  'app_passwords.revoke_named': 'Afturkalla {label}',
  'app_passwords.revoke_confirm':
    'Forrit sem nota {label} geta ekki lengur skráð sig inn. Ekki er hægt að afturkalla þetta.',
  'app_passwords.empty': 'Engin forritalykilorð enn.',
  'app_passwords.failed': 'Ekki tókst að sækja forritalykilorðin þín.',
  'app_passwords.unnamed': 'Ónefnt',
  'app_passwords.once':
    'Sýnt einu sinni. Afritaðu það í forritið núna: ekki er hægt að sjá það aftur.',
  'app_passwords.saved': 'Ég hef afritað það',
  'app_passwords.never_used': 'Aldrei notað',
  'app_passwords.last_used': 'Síðast notað {date}',
  'app_passwords.reautenticar':
    'Aðeins er hægt að búa til forritalykilorð innan fimm mínútna frá innskráningu. Skráðu þig inn aftur og reyndu aftur.',
  'profile.apple': 'Setja upp Mail og Dagatal á Apple-tækjum',
  'profile.apple.hint': 'Sækir stillingarsnið fyrir iPhone, iPad og Mac.',
  'security.passkeys.hint':
    'Skráðu þig inn með fingrafari, andliti eða öryggislykli, án þess að slá inn lykilorð.',
  'security.passkeys.add': 'Bæta við aðgangslykli',
  'security.passkeys.adding': 'Bíður eftir tækinu þínu…',
  'security.passkeys.name': 'Gefðu honum nafn',
  'security.passkeys.name.hint': 'Til dæmis: þessi fartölva, USB-lykill.',
  'security.passkeys.duplicada': 'Þessi lykill er þegar skráður á þennan reikning.',
  'security.passkeys.no_soportado': 'Þessi vafri styður ekki aðgangslykla.',
  'security.passkeys.error': 'Ekki tókst að bæta aðgangslyklinum við. Reyndu aftur.',
  'security.passkeys.reautenticar':
    'Aðeins er hægt að bæta við eða fjarlægja aðgangslykil innan fimm mínútna frá innskráningu. Skráðu þig inn aftur og reyndu aftur.',
  'security.passkeys.sin_prf':
    'Aðgangslykli bætt við. Hann dugar til innskráningar en getur ekki opnað dulkóðuðu gögnin þín: þessi auðkenningarbúnaður eða þessi vafri styður það ekki. Bættu öðrum við; sá sem er í þessu tæki dugar yfirleitt.',
  'security.passkeys.codes':
    'Fyrsta aðgangslyklinum þínum fylgja endurheimtarkóðar. Ef þú týnir aðgangslyklunum þínum skaltu slá inn einn þeirra þegar Sytue ID biður þig að staðfesta að þetta sért þú. Þeir opna ekki dulkóðuðu gögnin þín.',
  'security.passkeys.codes.continue': 'Halda áfram',
  'plan.title': 'Áskrift og geymslurými',
  'plan.loading': 'Sækir áskriftina þína…',
  'plan.free': 'Ókeypis áskrift',
  'plan.pro': 'Pro-áskrift · 200 GB',
  'plan.enterprise': 'Enterprise-áskrift · 1 TB · Úrvalsþjónusta',
  'plan.storage': 'Notað geymslurými',
  'plan.externalNote': 'Tengd geymsla eykur geymslurýmið þitt í Sytue.',
  'plan.externalCapacity': 'Tengd geymsla bætir við {capacity}.',
  'plan.externalUnknown': 'Þjónustuveitan gefur ekki upp geymslurýmið.',
  'plan.baseUsage': 'Sytue: {used} af {total}',
  'plan.paidUntil': 'Greitt til',
  'plan.upgrade': 'Fá meira pláss',
  'plan.upgrade.hint':
    '200 GB fyrir 5 €/Notanda/Mánuð (Pro) eða 1 TB með úrvalsþjónustu fyrir 25 €/Notanda/Mánuð (Enterprise), fyrir póst, skrár, myndir og skjöl. Segðu upp hvenær sem þú vilt.',
  'plan.upgrade.soon': 'Greiddar áskriftir koma fljótlega; ekki er hægt að kaupa þær enn.',
  'plan.unavailable': 'Greiðslur eru ekki í boði í þessari uppsetningu enn.',
  'plan.error': 'Ekki tókst að sækja áskriftina þína. Reyndu aftur eftir smástund.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Innskráning og endurheimt',
  'recovery.hint':
    'Þú getur skráð þig inn með @notandanafninu, Sytue-netfanginu, farsímanúmerinu eða endurheimtarnetfanginu, alltaf með sama lykilorðinu. Endurheimtarnetfangið fær líka tengilinn til að endurstilla það.',
  'recovery.phone': 'Farsímanúmer',
  'recovery.phone.hint': 'Staðfest með SMS þegar reikningurinn var stofnaður.',
  'recovery.email': 'Endurheimtarnetfang',
  'recovery.new': 'Nýtt endurheimtarnetfang',
  'recovery.send': 'Senda staðfestingartengil',
  'recovery.sent': 'Tengill sendur. Opnaðu hann úr því pósthólfi til að staðfesta netfangið.',
  'recovery.remove': 'Fjarlægja',
  'recovery.removed': 'Endurheimtarnetfangið var fjarlægt.',
  'recovery.invalid': 'Ekki er hægt að nota þetta netfang: það þarf að vera gilt og utan Sytue.',
  'recovery.wrong_password': 'Lykilorðið er ekki rétt.',
  'recovery.failed': 'Ekki tókst að vista. Reyndu aftur eftir smástund.',
  'recovery.password.hint':
    'Núverandi lykilorðið þitt þarf fyrir allar breytingar á þessu spjaldi.',
  'recovery.username.new': 'Nýtt notandanafn',
  'recovery.username.hint':
    'Það sem þú hættir að nota er frátekið fyrir þig í 30 daga og þú getur breytt því einu sinni á 30 daga fresti.',
  'recovery.username.change': 'Breyta notandanafni',
  'recovery.username.changed': 'Notandanafni breytt.',
  'recovery.username.invalid':
    'Þetta notandanafn er ógilt: notaðu 3 til 64 bókstafi, tölustafi, punkta eða bandstrik.',
  'recovery.username.taken': 'Þetta notandanafn er ekki laust.',
  'recovery.username.recent': 'Þú breyttir notandanafninu fyrir minna en 30 dögum.',
  'recovery.username.is_address':
    'Notandanafnið þitt er Sytue-netfangið þitt og ekki tókst að flytja pósthólfið, svo ekkert breyttist.',
  'recovery.username.address_hint':
    'Notandanafnið þitt er Sytue-netfangið þitt: ef þú breytir því breytist netfangið. Póstur á gamla netfangið berst þér áfram og enginn annar getur tekið það. Þú getur breytt því einu sinni á 30 daga fresti.',
  'recovery.username.address_changed':
    'Netfangið þitt er nú {address}. Póstur á gamla netfangið berst þér enn.',
  'recovery.phone.none':
    'Ekkert farsímanúmer ennþá: bættu einu við til að skrá þig líka inn með því.',
  'recovery.phone.new': 'Nýtt farsímanúmer',
  'recovery.phone.format': 'Með landsnúmeri, til dæmis +354 600 0000.',
  'recovery.phone.send': 'Senda kóða',
  'recovery.phone.sent': 'Við sendum kóða með SMS í {phone}.',
  'recovery.phone.code': 'Kóði',
  'recovery.phone.confirm': 'Staðfesta',
  'recovery.phone.changed': 'Farsímanúmer vistað.',
  'recovery.phone.invalid': 'Þetta númer er ógilt: skrifaðu það með landsnúmeri.',
  'recovery.phone.same': 'Þetta er nú þegar farsímanúmerið þitt.',
  'recovery.phone.wait': 'Bíddu í mínútu áður en þú biður um nýjan kóða.',
  'recovery.phone.limit': 'Of margir kóðar beðnir um. Reyndu aftur síðar.',
  'recovery.phone.code_wrong': 'Kóðinn er ekki réttur.',
  'recovery.phone.code_expired': 'Kóðinn er útrunninn. Biddu um nýjan.',
  'recovery.phone.has_account': 'Þetta farsímanúmer tilheyrir nú þegar öðrum aðgangi.',
  'recovery.phone.unavailable': 'Ekki er hægt að senda SMS núna. Reyndu aftur síðar.',
  'delete.title': 'Eyða reikningnum mínum',
  'delete.hint':
    'Innskráningarupplýsingunum þínum og öllu sem er aðeins þitt er eytt; það sem tilheyrir fyrirtækinu þínu verður þar áfram. Í 30 daga er hægt að endurheimta reikninginn.',
  'delete.link': 'Sjá hverju er eytt og halda áfram',
  'common.copy': 'Afrita',
  'common.save': 'Vista',
  'common.copied': 'Afritað.',
  'common.copy_failed': 'Ekki tókst að afrita. Veldu textann og afritaðu hann handvirkt.',
  'security.passkeys.added_on': 'Bætt við {date}',
  'security.passkeys.last_used': 'Síðast notað {time}',
  'security.passkeys.never_used': 'Ekki notað enn',
  'security.passkeys.rename': 'Endurnefna',
  'security.passkeys.rename_named': 'Endurnefna {name}',
  'security.passkeys.rename_label': 'Nýtt heiti',
  'security.passkeys.rename_failed': 'Ekki tókst að breyta heitinu. Reyndu aftur.',
  'security.codes.print': 'Prenta',
  'security.password.suggest': 'Stinga upp á sterku lykilorði',
  'security.password.suggested':
    'Vistaðu það í lykilorðaumsjón áður en þú breytir: þú þarft það til að skrá þig inn.',
  'activity.title': 'Nýleg virkni',
  'activity.hint':
    'Innskráningar og öryggisbreytingar á reikningnum síðustu {days} daga, nýjast fyrst.',
  'activity.empty': 'Ekkert síðustu {days} daga.',
  'activity.failed': 'Ekki tókst að hlaða inn nýlegri virkni.',
  'activity.more': 'Sýna allt',
  'activity.not_you': 'Kannastu ekki við eitthvað? Breyttu lykilorðinu og lokaðu opnum lotum.',
  'activity.change_password': 'Breyta lykilorði',
  'activity.see_sessions': 'Skoða opnar lotur',
  'activity.kind.signin': 'Innskráning',
  'activity.kind.signin_locked': 'Innskráning læst eftir misheppnaðar tilraunir',
  'activity.kind.password_changed': 'Lykilorði breytt',
  'activity.kind.mfa_enabled': 'Tveggja þrepa staðfesting virkjuð',
  'activity.kind.mfa_disabled': 'Tveggja þrepa staðfesting gerð óvirk',
  'activity.kind.recovery_codes': 'Nýir endurheimtarkóðar',
  'activity.kind.passkey_added': 'Aðgangslykli bætt við',
  'activity.kind.passkey_removed': 'Aðgangslykill fjarlægður',
  'activity.kind.passkey_renamed': 'Aðgangslykill endurnefndur',
  'activity.kind.app_password_created': 'Forritslykilorð búið til',
  'activity.kind.app_password_revoked': 'Forritslykilorð afturkallað',
  'activity.kind.sessions_closed': 'Lotum lokað',
  'activity.kind.device_trusted': 'Tæki merkt sem traust',
  'activity.kind.device_removed': 'Tæki gleymt',
  'activity.kind.recovery_changed': 'Endurheimtarvalkostum breytt',
  'activity.kind.username_changed': 'Notandanafni breytt',
  'activity.kind.other': 'Breyting á reikningi',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Í lagi: {ok} af {total}',
  'checkup.unknown': 'Ekki tókst að athuga: {what}',
  'checkup.ok.recuperacion': 'Þú kemst aftur inn ef þú gleymir lykilorðinu',
  'checkup.ok.sesiones': 'Engar setur í öðrum tækjum',
  'checkup.ok.contrasenas_app': 'Engin forritalykilorð ónotuð í 90 daga',
  'checkup.ok.dispositivos': 'Engin traust tæki sem hafa ekki sést í 90 daga',

  // --- Buscador del índice ---
  'search.label': 'Finna stillingu',
  'search.empty': 'Engin stilling passar.',
  'search.results': 'Stillingar sem fundust: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Sýna: {field}',
  'password.caps': 'Kveikt er á Caps Lock.',
  'password.unset':
    'Þessi reikningur er ekki með lykilorð: þú skráir þig inn með aðgangslykli eða í gegnum fyrirtækið þitt.',
  'password.unknown':
    'Við vitum ekki hvort lykilorðinu var breytt. Prófaðu að skrá þig inn með því nýja áður en þú reynir aftur.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Óvistaðar breytingar',
  'profile.discard': 'Henda breytingum',
  'profile.email.hint_plain': 'Að breyta því er sérstakt ferli.',
  'verify.pending':
    'Þetta netfang er ekki staðfest enn: opnaðu tengilinn í póstinum sem við sendum þér.',
  'verify.send': 'Senda tengilinn aftur',
  'verify.sent': 'Tengill sendur. Opnaðu hann úr því pósthólfi og endurhlaðaðu síðuna.',
  'verify.failed': 'Ekki tókst að senda tengilinn. Reyndu aftur síðar.',
  'verify.unknown':
    'Við vitum ekki hvort tengillinn var sendur. Athugaðu pósthólfið áður en þú biður um nýjan.',

  // --- Tarjeta de contacto ---
  'card.title': 'Nafnspjaldið þitt',
  'card.hint': 'Skrá með nafni þínu, starfsheiti og netfangi, til að gefa hverjum sem þú vilt.',
  'card.phone': 'Hafa farsímanúmerið mitt með: {phone}',
  'card.download': 'Sækja .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Skera myndina til',
  'crop.hint': 'Dragðu myndina eða notaðu sleðana, sem færast líka með örvalyklunum.',
  'crop.zoom': 'Stækkun',
  'crop.x': 'Lárétt staða',
  'crop.y': 'Lóðrétt staða',
  'crop.use': 'Nota myndina',

  // --- Organizaciones ---
  'orgs.title': 'Fyrirtækin þín',
  'orgs.hint': 'Umsjón hvers fyrirtækis sér um að bæta við fólki og taka það út.',
  'orgs.in_use': 'Í notkun',
  'orgs.not_active': 'Ekki virkt',
  'orgs.personal': 'Persónulegur reikningur',
  'orgs.switch': 'Skipta',
  'orgs.switch_named': 'Skipta yfir í {org}',
  'orgs.switch_failed': 'Ekki tókst að skipta um fyrirtæki. Reyndu aftur.',
  'orgs.failed': 'Ekki tókst að sækja fyrirtækin þín.',
  'orgs.empty': 'Þessi reikningur tilheyrir engu fyrirtæki.',
  'orgs.role.owner': 'Eigandi',
  'orgs.role.admin': 'Umsjón',
  'orgs.role.member': 'Meðlimur',
  'orgs.role.billing': 'Innheimta',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Geymslupláss',
  'storage.org_hint': 'Plássið tilheyrir öllu fyrirtækinu og umsjón þess stýrir því.',
  'storage.failed': 'Ekki tókst að sækja notað pláss.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Nánar',
  'sessions.close_rest': 'Loka hinum setunum',
  'sessions.close_rest_confirm':
    'Opnar setur: {total}. Öllum er lokað nema þeirri sem þú ert að nota núna.',
  'sessions.close_rest_done': 'Búið: hinum setunum hefur verið lokað.',
  'sessions.close_rest_failed': 'Þeim var ekki lokað. Aðrar setur sem eru enn opnar: {count}',
  'sessions.maybe_this': 'Lítur út fyrir að vera þessi vafri',
  'sessions.how': 'Innskráning með',
  'sessions.amr.org': 'Fyrirtækið þitt',
  'sessions.expires': 'Rennur út',
  'sessions.browser': 'Vafri',
  'devices.first_seen': 'Sást fyrst',
  'devices.last_seen': 'Sást síðast',
  'devices.forget_old': 'Gleyma þeim sem hafa ekki sést í 90 daga',
  'devices.forget_old_confirm':
    'Tæki sem verða gleymd: {count}. Þau verða ekki lengur traust og biðja aftur um tveggja þrepa staðfestingu.',
  'devices.forget_old_kept': 'Haldið eftir því þau líkjast þessum vafra: {device}',
  'cleanup.working': 'Í vinnslu: {done} af {total}',
  'cleanup.done': 'Fjarlægt: {done}',
  'cleanup.partial': 'Fjarlægt: {done}. Eftir: {left}.',
  'cleanup.wait': 'Of margar beiðnir í röð: þú getur haldið áfram eftir {seconds} sek.',
  'cleanup.unknown': 'Ekkert svar barst og við vitum ekki hvort þetta var gert.',
  'cleanup.check': 'Athuga aftur',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Afturkalla þau sem eru ónotuð í 90 daga',
  'app_passwords.revoke_old_confirm':
    'Lykilorð sem verða afturkölluð: {count}. Forritin sem nota þau hætta að tengjast.',
  'connect.title': 'Tengiupplýsingar',
  'connect.hint': 'Það sem forritið biður um auk lykilorðsins. Báðir póstþjónarnir nota SSL/TLS.',
  'connect.failed': 'Ekki tókst að sækja tengiupplýsingarnar.',
  'connect.user': 'Netfangið þitt (notandanafn)',
  'connect.imap_host': 'Móttökuþjónn (IMAP)',
  'connect.imap_port': 'Móttökugátt',
  'connect.smtp_host': 'Sendiþjónn (SMTP)',
  'connect.smtp_port': 'Sendigátt',
  'connect.caldav': 'Dagatal (CalDAV)',
  'connect.carddav': 'Tengiliðir (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Endurheimtarkóðar eftir: {count}',
  'security.codes.low': 'Biddu um nýja áður en þeir klárast.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Sía eftir tegund',
  'activity.filter.all': 'Allt',
  'activity.new_ip': 'IP-tala sem hefur ekki sést áður í þessum lista',
  'activity.export_hint': 'Línur: {count}, með dagsetningu, atburði og IP-tölu.',
  'activity.csv.date': 'Dagsetning',
  'activity.csv.event': 'Atburður',
  'activity.export': 'Sækja .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Þetta var ekki ég',
  'notme.sessions': 'Byrjaðu hér: hver sem komst inn er skráður út og aðeins þín seta er opin.',
  'notme.devices':
    'Merktu við þau sem þú kannast ekki við: traust tæki sleppir tveggja þrepa staðfestingu.',
  'notme.apps':
    'Merktu við þau sem þú kannast ekki við: þau opna póstinn þinn án tveggja þrepa staðfestingar og nýtt lykilorð afturkallar þau ekki.',
  'notme.second':
    'Athugaðu hvort kveikt sé á tveggja þrepa staðfestingu og hvort allt sem sést hér sé þitt.',
  'notme.elsewhere':
    'Þú fjarlægir eða breytir í viðkomandi hluta. Þegar þú kemur til baka heldurðu áfram frá þessu skrefi.',
  'notme.password': 'Geymdu þetta þar til síðast: breytingin lokar öllum setum, líka þessari.',
  'notme.remove': 'Fjarlægja merkt',
};
