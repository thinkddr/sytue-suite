// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

import Foundation
#if canImport(Glibc)
import Glibc
#else
import Darwin
#endif

@main
struct SnapshotContractTests {
    static func main() throws {
        let manager = FileManager.default
        let root = manager.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try manager.createDirectory(at: root.appendingPathComponent("widgets"), withIntermediateDirectories: true)
        defer { try? manager.removeItem(at: root) }
        let marker = root.appendingPathComponent("sesion.marca")
        let epochFile = root.appendingPathComponent("sesion.epoca")
        let deviceFile = root.appendingPathComponent("equipo.epoca")
        let preferences = root.appendingPathComponent("ajustes.json")
        let snapshot = root.appendingPathComponent("widgets/eu.sytue.rooms.json")
        let now: Int64 = 1_800_000_000
        // Formato 3: `generation` es la época (sesion.epoca), confirmada con la marca, y
        // cada fila puede llevar su ruta dentro de la app.
        let epoch = "0123456789abcdef0123456789abcdef"
        let valid: [String: Any] = [
            "version": 3, "product": "rooms", "generation": epoch,
            "updated_at": now - 10, "expires_at": now + 600, "active": true,
            "counters": [["kind": "unread", "value": 3]],
        ]
        var checked = 0
        var failed = 0

        // Sigue tras un fallo y los cuenta todos: el job del Mac es lento y caro, y cada
        // vuelta tiene que enseñar todo lo que falla, no solo lo primero.
        func require(_ condition: Bool, _ description: String) {
            checked += 1
            if !condition {
                failed += 1
                FileHandle.standardError.write(Data(("not ok - " + description + "\n").utf8))
            }
        }
        require(SytueWidgetLayout.fill(width: 3, fraction: 0.1, minimum: 6) == 3
                && SytueWidgetLayout.fill(width: 100, fraction: 0.5, minimum: 6) == 50
                && SytueWidgetLayout.fill(width: 50, fraction: .nan, minimum: 6) == 0,
                "progress stays in the track even in tiny widgets")
        require(SytueWidgetLayout.prefersBlack(on: "#fef08a")
                && !SytueWidgetLayout.prefersBlack(on: "#1e3a8a")
                && !SytueWidgetLayout.prefersBlack(on: ""), "event labels adapt to their background")
        require(SytueWidgetLayout.monogram("  izmir", locale: Locale(identifier: "tr")) == "İ"
                && SytueWidgetLayout.monogram("👩‍💻 Ada") == "👩‍💻"
                && SytueWidgetLayout.monogram("  ") == "•", "avatar uses one localized grapheme")
        // Docus solo tiene «create» (con su pregunta) además de abrir: ni «search», que ya no
        // es una acción, ni el «compose» de Mail, ni una URL.
        let local = SytueWidgetActions.routes(product: "docs", scheme: "sytue-docs", declared: ["open", "search", "compose", "create", "https://example.test"])
        require(local.count == 2 && local["open"]?.absoluteString == "sytue-docs:/"
                    && local["create"]?.absoluteString == "sytue-docs:/?action=create", "only this app's own open and declared routes")
        require(local["search"] == nil, "search is no longer a widget action, even if a host still declares it")
        require(SytueWidgetActions.routes(product: "docs", scheme: "https", declared: ["open"]).isEmpty, "wrong scheme cannot become an external destination")
        require(SytueWidgetActions.routes(product: "mail", scheme: "sytue-mail", declared: ["compose", "search"]).count == 1, "mail keeps compose, never search")
        require(SytueWidgetActions.routes(product: "calendar", scheme: "sytue-calendar", declared: ["create", "search"]).count == 1, "calendar keeps create, never search")
        require(SytueWidgetActions.routes(product: "mail", scheme: "sytue-mail", declared: ["create"])["create"] == nil,
                "an event action cannot be exported by Mail")
        require(SytueWidgetActions.routes(product: "calendar", scheme: "sytue-calendar", declared: ["compose"])["compose"] == nil,
                "a compose action cannot be exported by Calendar")
        require(SytueWidgetActions.order == ["open", "compose", "create", "upload"], "actions retain a predictable visual and VoiceOver order")
        require(SytueWidgetActions.routes(product: "contacts", scheme: "sytue-contacts", declared: ["open", "create"])["create"]?.absoluteString
                == "sytue-contacts:/?action=create", "contacts opens its new-contact form")
        require(SytueWidgetActions.routes(product: "notes", scheme: "sytue-notes", declared: ["create"])["create"]?.absoluteString
                == "sytue-notes:/?action=create", "notes asks for a new note")
        require(SytueWidgetActions.routes(product: "photos", scheme: "sytue-photos", declared: ["upload", "create"]).count == 1,
                "photos only exports its picker")
        require(SytueWidgetActions.routes(product: "docs", scheme: "sytue-docs", declared: ["upload"]).isEmpty,
                "an action outside the product's table is never exported")
        require(SytueWidgetActions.label(for: "create", product: "contacts") == "widgets.newContact"
                && SytueWidgetActions.label(for: "create", product: "notes") == "widgets.newNote"
                && SytueWidgetActions.label(for: "upload", product: "photos") == "widgets.addPhotos"
                && SytueWidgetActions.label(for: "create", product: "docs") == "widgets.newDocument"
                && SytueWidgetActions.label(for: "create", product: "sheets") == "widgets.newSpreadsheet"
                && SytueWidgetActions.label(for: "create", product: "slides") == "widgets.newPresentation",
                "each product names its own action")
        require(SytueWidgetActions.routes(product: "sheets", scheme: "sytue-sheets", declared: ["open", "create"])["create"]?.absoluteString
                == "sytue-sheets:/?action=create", "the office apps ask before creating a document")
        require(SytueWidgetActions.label(for: "create") == "widgets.create"
                && SytueWidgetActions.symbol(for: "create") == "calendar.badge.plus", "create has a translated name alongside its symbol")
        // Cada fila lleva a su elemento con la ruta que escribió la app (widgets.Ruta): en
        // Calendar, su día (calendario.FechaDelEnlace); en Docus, su documento. Siempre con el
        // esquema propio de la extensión.
        let day = SytueWidgetItem(title: "Daily", subtitle: nil, badge: nil, color: nil, start_at: 1_795_995_000,
                                  end_at: 1_795_998_600, all_day: nil, unread: nil, done: nil,
                                  route: "/?date=2026-11-30")
        require(SytueWidgetActions.route(of: day, product: "calendar", scheme: "sytue-calendar")?.absoluteString
                == "sytue-calendar:/?date=2026-11-30", "a calendar row opens its day")
        let document = SytueWidgetItem(title: "Plan", subtitle: nil, badge: nil, color: nil, start_at: nil,
                                       end_at: nil, all_day: nil, unread: nil, done: nil, route: "/edit?id=d1")
        require(SytueWidgetActions.route(of: document, product: "docs", scheme: "sytue-docs")?.absoluteString
                == "sytue-docs:/edit?id=d1", "a document row opens that document")
        require(SytueWidgetActions.route(of: document, product: "docs", scheme: "https") == nil,
                "a row route never takes another scheme")
        let outside = SytueWidgetItem(title: "Plan", subtitle: nil, badge: nil, color: nil, start_at: nil,
                                      end_at: nil, all_day: nil, unread: nil, done: nil, route: "//evil.example/x")
        require(SytueWidgetActions.route(of: outside, product: "docs", scheme: "sytue-docs") == nil,
                "a route with an authority opens nothing")
        let bare = SytueWidgetItem(title: "Plan", subtitle: nil, badge: nil, color: nil, start_at: nil,
                                   end_at: nil, all_day: nil, unread: nil, done: nil)
        require(SytueWidgetActions.route(of: bare, product: "docs", scheme: "sytue-docs") == nil,
                "a row without route opens the app")
        func write(_ value: [String: Any]) throws {
            try JSONSerialization.data(withJSONObject: value).write(to: snapshot, options: .atomic)
        }
        func writeEpoch(_ value: String, confirmed: String) throws {
            try Data((value + "\nhuella\nhuella-org\n" + confirmed + "\n").utf8).write(to: epochFile, options: .atomic)
        }
        func reset() throws {
            try Data("opaque-revision".utf8).write(to: marker, options: .atomic)
            try writeEpoch(epoch, confirmed: "opaque-revision")
            try Data("{}".utf8).write(to: preferences, options: .atomic)
            try? manager.removeItem(at: root.appendingPathComponent("sesion-0123.cerrada"))
            try? manager.removeItem(at: deviceFile)
            try write(valid)
        }
        func load() -> SytueWidgetSnapshot? {
            SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.rooms", product: "rooms", now: now)
        }
        func reject(_ key: String, _ value: Any) throws {
            try reset()
            var changed = valid
            changed[key] = value
            try write(changed)
            require(load() == nil, "reject invalid " + key)
        }

        // Los casos comunes con Go y Java: apps/nucleo/widgets/testdata/contrato.tsv,
        // primer argumento.
        func contract() throws {
            guard CommandLine.arguments.count == 2 else {
                return require(false, "usage: snapshot apps/nucleo/widgets/testdata/contrato.tsv")
            }
            let text = try String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8)
            var counts = [String: Int]()
            func field(_ value: String) -> String { value == "-" ? "" : value }
            func int(_ value: String) -> Int64 { Int64(value) ?? -1 }
            for line in text.components(separatedBy: "\n") where !line.isEmpty && !line.hasPrefix("#") {
                let c = line.components(separatedBy: "\t")
                counts[c[0], default: 0] += 1
                switch c[0] {
                case "visible":
                    let entorno = SytueWidgetEntorno(epoca: field(c[2]), confirmada: field(c[3]), marca: field(c[4]),
                                                     cerrada: c[5] == "1", bloqueo: c[6] == "1", equipo: field(c[7]))
                    let object: [String: Any] = [
                        "version": int(c[8]), "product": "mail", "active": c[9] == "1", "generation": field(c[10]),
                        "updated_at": int(c[11]), "expires_at": int(c[12]), "counters": [["kind": "unread", "value": 3]],
                    ]
                    let decoded = try JSONDecoder().decode(SytueWidgetSnapshot.self,
                                                           from: JSONSerialization.data(withJSONObject: object))
                    require(decoded.isVisible(product: "mail", entorno: entorno, now: int(c[13])) == (c[14] == "1"),
                            "contract visible: " + c[1])
                case "rancio":
                    let object: [String: Any] = [
                        "version": 3, "product": "mail", "active": true, "generation": "g",
                        "updated_at": int(c[2]), "expires_at": int(c[2]) + 60, "counters": [[String: Any]](),
                    ]
                    let decoded = try JSONDecoder().decode(SytueWidgetSnapshot.self,
                                                           from: JSONSerialization.data(withJSONObject: object))
                    require(decoded.isStale(now: int(c[3])) == (c[4] == "1"), "contract stale: " + c[1])
                case "abrir":
                    var object: [String: Any] = [
                        "version": 3, "product": "drive", "active": true, "generation": "g",
                        "updated_at": int(c[3]), "expires_at": int(c[3]) + 60, "counters": [[String: Any]](),
                    ]
                    if c[2] == "1" { object["app_only"] = true }
                    let decoded = try JSONDecoder().decode(SytueWidgetSnapshot.self,
                                                           from: JSONSerialization.data(withJSONObject: object))
                    require(decoded.asksToOpen(now: int(c[4])) == (c[5] == "1"), "contract asks to open: " + c[1])
                case "vigente":
                    var zone = Calendar(identifier: .gregorian)
                    guard let tz = TimeZone(identifier: c[2]) else { return require(false, "known zone " + c[2]) }
                    zone.timeZone = tz
                    let item = SytueWidgetItem(title: "x", subtitle: nil, badge: nil, color: nil, start_at: int(c[3]),
                                               end_at: int(c[4]), all_day: c[5] == "1", unread: nil, done: nil)
                    require(SytueWidgetTimeline.isCurrent(item, now: int(c[6]), calendar: zone) == (c[7] == "1"),
                            "contract current: " + c[1] + " in " + c[2])
                case "ruta":
                    let expected = c[3] == "1"
                    require(SytueWidgetSnapshot.isValidRoute(field(c[2])) == expected, "contract route: " + c[1])
                    var row: [String: Any] = ["title": "x"]
                    if !field(c[2]).isEmpty { row["route"] = field(c[2]) }
                    let object: [String: Any] = [
                        "version": 3, "product": "notes", "active": true, "generation": "e1",
                        "updated_at": Int64(1_792_500_000), "expires_at": Int64(1_792_500_120),
                        "counters": [[String: Any]](), "items": [row],
                    ]
                    let decoded = try JSONDecoder().decode(SytueWidgetSnapshot.self,
                                                           from: JSONSerialization.data(withJSONObject: object))
                    let entorno = SytueWidgetEntorno(epoca: "e1", confirmada: "m1", marca: "m1", cerrada: false, bloqueo: false)
                    require(decoded.isVisible(product: "notes", entorno: entorno, now: 1_792_500_000) == expected,
                            "contract route, snapshot: " + c[1])
                case "accion":
                    var row: [String: Any] = ["title": "x"]
                    if !field(c[2]).isEmpty { row["ref"] = field(c[2]) }
                    if !field(c[3]).isEmpty { row["action"] = field(c[3]) }
                    let object: [String: Any] = [
                        "version": 3, "product": "notes", "active": true, "generation": "e1",
                        "updated_at": Int64(1_792_500_000), "expires_at": Int64(1_792_500_120),
                        "counters": [[String: Any]](), "items": [row],
                    ]
                    let decoded = try JSONDecoder().decode(SytueWidgetSnapshot.self,
                                                           from: JSONSerialization.data(withJSONObject: object))
                    let entorno = SytueWidgetEntorno(epoca: "e1", confirmada: "m1", marca: "m1", cerrada: false, bloqueo: false)
                    require(decoded.isVisible(product: "notes", entorno: entorno, now: 1_792_500_000) == (c[4] == "1"),
                            "contract action: " + c[1])
                case "orden", "contador", "mes":
                    var zone = Calendar(identifier: .gregorian)
                    guard let tz = TimeZone(identifier: c[2]) else { return require(false, "known zone " + c[2]) }
                    zone.timeZone = tz
                    var object: [String: Any] = [
                        "version": 3, "product": "calendar", "active": true, "generation": "g",
                        "updated_at": now, "expires_at": now + 60, "counters": [[String: Any]](),
                    ]
                    func decode() throws -> SytueWidgetSnapshot {
                        try JSONDecoder().decode(SytueWidgetSnapshot.self, from: JSONSerialization.data(withJSONObject: object))
                    }
                    func date(_ value: String) -> Date { Date(timeIntervalSince1970: TimeInterval(int(value))) }
                    if c[0] == "orden" {
                        object["items"] = c[4].components(separatedBy: ",").map { row -> [String: Any] in
                            let v = row.components(separatedBy: ":")
                            return ["title": v[0], "start_at": int(v[1]), "end_at": int(v[2]), "all_day": v[3] == "1"]
                        }
                        let order = SytueWidgetTimeline.currentItems(try decode(), at: date(c[3]), calendar: zone).map { $0.title }.joined()
                        require(order == field(c[5]), "contract order: " + c[1] + ": " + order)
                    } else if c[0] == "contador" {
                        object["updated_at"] = int(c[4])
                        object["counters"] = [["kind": c[3], "value": 3]]
                        require((SytueWidgetTimeline.currentCounters(try decode(), at: date(c[5]), calendar: zone).count == 1) == (c[6] == "1"),
                                "contract counter: " + c[1])
                    } else {
                        for (key, month) in [("calendar", field(c[4])), ("calendar_next", field(c[5]))] where !month.isEmpty {
                            object[key] = ["year": int(String(month.prefix(4))), "month": int(String(month.suffix(2)))]
                        }
                        let grid = SytueWidgetTimeline.grid(try decode(), at: date(c[3]), calendar: zone)
                        require((grid.map { String(format: "%04d-%02d", $0.year, $0.month) } ?? "") == field(c[6]), "contract month: " + c[1])
                    }
                default:
                    require(false, "unknown contract case " + c[0])
                }
            }
            require((counts["visible"] ?? 0) >= 15 && (counts["rancio"] ?? 0) >= 4 && (counts["abrir"] ?? 0) >= 4
                        && (counts["vigente"] ?? 0) >= 10
                        && (counts["ruta"] ?? 0) >= 20 && (counts["accion"] ?? 0) >= 15
                        && (counts["orden"] ?? 0) >= 10 && (counts["contador"] ?? 0) >= 4 && (counts["mes"] ?? 0) >= 6,
                    "the contrato.tsv cases are all there")
        }

        try reset()
        var nextMonth = valid
        nextMonth["calendar_next"] = ["year": 2027, "month": 2, "busy_days": [3]]
        try write(nextMonth)
        require(load()?.calendar_next?.busyDays == [3], "the next month's grid is accepted")
        nextMonth["calendar_next"] = ["year": 2027, "month": 2, "busy_days": [30]]
        try write(nextMonth)
        require(load() == nil, "the next month's grid is checked like this month's")
        try reset()
        require(load()?.counters.first?.value == 3, "current bounded counter is visible")
        let instant = Date(timeIntervalSince1970: TimeInterval(now))
        require(SytueWidgetTimeline.expiry(snapshot: load(), now: instant) == instant.addingTimeInterval(600),
                "timeline precomputes the private entry at snapshot expiry")
        require(SytueWidgetTimeline.expiry(snapshot: load(), now: instant.addingTimeInterval(600)) == nil,
                "expired snapshot cannot schedule a past timeline entry")
        require(SytueWidgetTimeline.expiry(snapshot: nil, now: instant) == nil, "private timeline never invents a refresh event")
        for percent in [Int64(0), 42, 100] {
            var storage = valid
            storage["counters"] = [["kind": "storage_percent", "value": percent]]
            try write(storage)
            require(load()?.counters.first?.value == percent, "bounded storage percentage is visible: \(percent)")
        }
        require(SytueWidgetCounter(kind: "storage_percent", value: 50).localizationKey == "widgets.storage",
                "storage percentage has a category label rather than a count label")
        require(SytueWidgetCounter(kind: "unread", value: 3).localizationKey == "notifications.unread",
                "unread keeps the canonical plural translation")
        for kind in ["calendars", "address_books"] {
            var collection = valid
            collection["counters"] = [["kind": kind, "value": 2]]
            try write(collection)
            require(load()?.counters.first?.value == 2, "complete collection count is visible: " + kind)
        }
        try reset()
        try manager.removeItem(at: preferences)
        require(load() != nil, "new settings profile can omit preferences")
        try reject("generation", "previous-account")
        try reject("generation", "opaque-revision")
        try reject("product", "mail")
        try reject("version", 2)
        try reject("version", 4)
        try reject("active", false)
        try reject("updated_at", now + 6)
        try reject("expires_at", now)
        try reject("expires_at", now - 10 + 86401)
        try reset()
        var fullDay = valid
        fullDay["expires_at"] = now - 10 + 86400
        try write(fullDay)
        require(load() != nil, "a snapshot lives up to 24 h")
        try reject("counters", [["kind": "message-body", "value": 3]])
        try reject("counters", [["kind": "unread", "value": -1]])
        try reject("counters", [["kind": "unread", "value": Int64(1_000_000_000_001)]])
        try reject("counters", [["kind": "storage_percent", "value": 101]])
        try reject("counters", [["kind": "storage_percent", "value": -1]])
        try reject("counters", [["kind": "unread", "value": 1], ["kind": "unread", "value": 2]])
        try reject("counters", [["kind": "unread", "value": 1, "text": "private message"]])
        try reject("access_token", "never-display-or-open")
        var rich = valid
        rich["items"] = [[
            "title": "Reunión de diseño",
            "subtitle": "Sala Norte",
            "badge": "10:00",
            "color": "#953be7",
            "start_at": now + 1800,
            "end_at": now + 3600,
            "unread": true,
        ]]
        rich["calendar"] = [
            "year": 2026,
            "month": 11,
            "busy_days": [3, 14, 28],
            "day_colors": ["3": "#953be7", "14": "#16734d"],
        ]
        var withRoute = valid
        withRoute["items"] = [["title": "#general", "route": "/channels/c1"]]
        try write(withRoute)
        require(load()?.visualItems.first?.routeText == "/channels/c1", "a row keeps its route inside the app")
        try write(rich)
        let loadedRich = load()
        require(loadedRich?.visualItems.first?.title == "Reunión de diseño"
                && loadedRich?.calendar?.busyDays == [3, 14, 28]
                && loadedRich?.calendar?.dayColors["3"] == "#953be7",
                "rich visual items and calendar month grid are decoded")
        try reject("items", [["title": "enc:v1:secret-title"]])
        try reject("items", [["title": "Valid", "subtitle": "ENC:V1:secret-sub"]])
        try reject("items", [["title": "Valid", "url": "https://evil.example"]])
        try reject("items", [["title": "Valid", "route": "https://evil.example"]])
        try reject("items", [["title": "Valid", "route": NSNull()]])
        try reject("items", [["title": "Valid", "color": "#953BE7"]])
        try reject("items", Array(repeating: ["title": "x"], count: 9))
        try reject("calendar", ["year": 2026, "month": 2, "busy_days": [29]])
        try reject("calendar", ["year": 2026, "month": 11, "busy_days": [14, 3]])
        try reject("calendar", ["year": 2026, "month": 11, "day_colors": ["03": "#953be7"]])
        try reject("calendar", ["year": 2026, "month": 11, "secret": "nope"])
        try reset()
        try Data("another-session".utf8).write(to: marker, options: .atomic)
        require(load() == nil, "a session changed by a build that does not know the epoch stays private")
        try writeEpoch(epoch, confirmed: "another-session")
        require(load() != nil, "a renewal (same epoch, new confirmed marker) keeps the snapshot visible")
        try writeEpoch("fedcba9876543210fedcba9876543210", confirmed: "another-session")
        require(load() == nil, "reject snapshot from another identity epoch")
        try reset()
        try Data("1\n".utf8).write(to: root.appendingPathComponent("sesion-0123.cerrada"), options: .atomic)
        require(load() == nil, "a closed session marker hides every snapshot")
        try reset()
        try manager.removeItem(at: epochFile)
        require(load() == nil, "without an identity epoch nothing is shown")
        try reset()
        try Data("short\n".utf8).write(to: epochFile, options: .atomic)
        require(load() == nil, "malformed epoch stays private")
        try reset()
        try Data("{\"bloqueo\":true}".utf8).write(to: preferences, options: .atomic)
        require(load() == nil, "OS unlock preference keeps widget private")
        // Sin cuenta (ADR 0116): con `equipo.epoca` solo vale lo publicado con ella, sin
        // sesión ni marca; lo de la cuenta deja de enseñarse aunque su sesión siga ahí.
        try reset()
        let device = "00112233445566778899aabbccddeeff"
        try Data((device + "\n").utf8).write(to: deviceFile, options: .atomic)
        require(load() == nil, "without account, the account's snapshot is hidden")
        var own = valid
        own["generation"] = device
        try write(own)
        require(load() != nil, "without account, this device's snapshot is shown")
        try manager.removeItem(at: marker)
        try manager.removeItem(at: epochFile)
        require(load() != nil, "without account there is no session to confirm")
        try Data(device.utf8).write(to: deviceFile, options: .atomic)
        require(load() == nil, "a malformed device epoch stays private")
        try manager.removeItem(at: deviceFile)
        require(load() == nil, "with neither epoch nothing is shown")
        try reset()
        try write(own)
        require(load() == nil, "with an account, this device's snapshot is hidden")
        try reset()
        try Data("{\"bloqueo\":0}".utf8).write(to: preferences, options: .atomic)
        require(load() == nil, "invalid lock preference stays private")
        try Data("not-json".utf8).write(to: preferences, options: .atomic)
        require(load() == nil, "malformed settings stay private")
        try reset()
        try Data().write(to: marker, options: .atomic)
        require(load() == nil, "empty marker stays private")
        try reset()
        try Data(repeating: 32, count: 16_385).write(to: snapshot, options: .atomic)
        require(load() == nil, "oversized snapshot stays private")
        try reset()
        require(SytueWidgetSnapshots.load(directory: root, bundle: "../sesion.marca", product: "rooms", now: now) == nil,
                "untrusted bundle cannot choose another path")
        // Lo que se pide desde el widget (ADR 0096): la cola que toma la app, byte a byte la de
        // Go y Java, y solo lo que el snapshot visible ofrece.
        try reset()
        let uuid = "0b9f3c1e-6c55-4a0e-9a49-1f2b3c4d5e6f"
        var tasks = valid
        tasks["product"] = "notes"
        tasks["items"] = [["title": "Llamar", "ref": uuid, "action": "complete", "route": "/notebooks/c1?note=n1"],
                          ["title": "Escribir", "ref": "a7", "action": "complete"],
                          ["title": "Nota", "route": "/notebooks/c1?note=n2"]]
        try write(tasks)
        func press(_ ref: String, at: Int64 = now, bundle: String = "eu.sytue.rooms") -> Bool {
            SytueWidgetQueue.enqueue(directory: root, bundle: bundle, product: "notes", ref: ref, action: "complete", now: at)
        }
        func queued(_ generation: String = epoch) -> [String] {
            SytueWidgetQueue.queued(directory: root, bundle: "eu.sytue.rooms", generation: generation).map(\.ref)
        }
        require(press(uuid) && press("a7") && press("a7") && queued() == [uuid, "a7"], "a task is queued once, in order")
        require(!press("zz") && queued().count == 2, "an id the widget does not show is never queued")
        require(!press("a7", bundle: "../sesion.marca"), "an untrusted bundle cannot choose another queue")
        require(queued("fedcba9876543210fedcba9876543210").isEmpty, "a queue of another identity epoch is ignored")
        try Data("{\"bloqueo\":true}".utf8).write(to: preferences, options: .atomic)
        try? manager.removeItem(at: root.appendingPathComponent("widgets/acciones"))
        require(!press("a7") && queued().isEmpty, "with the suite locked nothing is queued")
        var full = [SytueWidgetQueue.Action]()
        for i in 0..<20 { full = SytueWidgetQueue.adding(full, .init(ref: "t\(i)", action: "complete", at: 0)) }
        require(full.count == SytueWidgetQueue.maxActions && full.last?.ref == "t15", "the queue is bounded and keeps the first ones")
        if CommandLine.arguments.count == 2 {
            let fixture = URL(fileURLWithPath: CommandLine.arguments[1]).deletingLastPathComponent().appendingPathComponent("cola.json")
            let queue = SytueWidgetQueue.encode(generation: "generation-one", actions: [
                .init(ref: uuid, action: "complete", at: 1_792_500_000), .init(ref: "a7", action: "complete", at: 1_792_500_030),
            ])
            require((try? Data(contentsOf: fixture)) == queue, "the queue is byte for byte the one Go reads and Java writes")
        }
        // El lienzo que pinta la app: solo el de este snapshot, entero y con zonas que piden lo
        // que el widget ya ofrece.
        try reset()
        try write(tasks)
        guard let shown = SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.rooms", product: "notes", now: now) else {
            return require(false, "a snapshot with tasks is visible")
        }
        require(shown.visualItems[0].isCompletable && !shown.visualItems[2].isCompletable
                    && shown.visualItems[0].markedDone().isDone && !shown.visualItems[0].markedDone().isCompletable,
                "a task can be completed once")
        let canvases = root.appendingPathComponent("widgets/lienzos/eu.sytue.rooms")
        let surface = SytueWidgetCanvases.Surface(family: "small", width: 158, height: 158, scale: 3)
        SytueWidgetCanvases.request(surface, directory: root, bundle: "eu.sytue.rooms")
        SytueWidgetCanvases.request(.init(family: "small", width: 170, height: 170, scale: 3), directory: root, bundle: "eu.sytue.rooms")
        let requested = try JSONSerialization.jsonObject(with: Data(contentsOf: canvases.appendingPathComponent("superficies.json"))) as? [String: Any]
        require((requested?["surfaces"] as? [[String: Any]])?.compactMap { $0["width"] as? Double } == [170],
                "one surface per family, the last size")
        let png = Data("png".utf8) // SHA-256 de «png», calculada fuera (shasum -a 256)
        let sum = "8f8cbb7dcf46e0bc7d53265749a6c17d116093a6ba95e442764060c76fd4a86c"
        let row: [String: Any] = ["x": 28, "y": 40, "w": 100, "h": 32, "kind": "item", "route": "/notebooks/c1?note=n1", "label": "Llamar"]
        let box: [String: Any] = ["x": 0, "y": 40, "w": 28, "h": 32, "kind": "action", "ref": uuid, "action": "complete"]
        func canvas(_ zones: [[String: Any]] = [row, box], sha: String = sum, updated: Int64 = now - 10,
                    until: Int64 = now + 600, declared: Set<String> = ["create"]) throws -> SytueWidgetCanvas? {
            let renders = ["light", "dark"].map { variant -> [String: Any] in
                ["family": "small", "width": 158, "height": 158, "scale": 3, "variant": variant, "sha256": sha, "zones": zones]
            }
            let manifest: [String: Any] = ["version": 1, "product": "notes", "generation": epoch, "updated_at": updated,
                                           "valid_until": until, "renders": renders]
            try JSONSerialization.data(withJSONObject: manifest).write(to: canvases.appendingPathComponent("manifiesto.json"))
            for variant in ["light", "dark"] { try png.write(to: canvases.appendingPathComponent("small." + variant + ".png")) }
            return SytueWidgetCanvases.load(directory: root, bundle: "eu.sytue.rooms", snapshot: shown, family: "small",
                                            declared: declared, now: now)
        }
        func zone(_ kind: String, _ extra: [String: Any] = [:]) -> [String: Any] {
            ["x": 0, "y": 0, "w": 10, "h": 10, "kind": kind].merging(extra) { _, new in new }
        }
        require(try canvas()?.light.render.zones?.count == 2, "the canvas of this snapshot is shown")
        require(try canvas([zone("open"), zone("route", ["route": "create"])]) != nil, "opening and a declared action are allowed")
        require(try canvas(sha: String(sum.reversed())) == nil, "a picture that is not the one in the manifest is not shown")
        require(try canvas(updated: now - 20) == nil, "a canvas of another snapshot is not shown")
        require(try canvas(until: now) == nil, "a canvas past its time is not shown")
        for (bad, why) in [(zone("route", ["route": "compose"]), "an undeclared action"),
                           (zone("route", ["route": "open"]), "open is not a quick action"),
                           (zone("item", ["route": "/notebooks/c9"]), "a route no row has"),
                           (zone("action", ["ref": "zz", "action": "complete"]), "an id the widget does not show"),
                           (zone("open", ["route": "https://evil.example"]), "a field its kind does not have"),
                           (zone("url"), "an unknown kind"),
                           (["x": 150, "y": 0, "w": 20, "h": 10, "kind": "open"], "a zone outside the picture")] {
            require(try canvas([bad]) == nil, "no canvas with " + why)
        }
        require(SytueWidgetCanvases.load(directory: root, bundle: "eu.sytue.rooms", section: "erp", snapshot: shown,
                                         family: "small", declared: ["create"], now: now) == nil,
                "a section never shows the main product's canvas")
        // Lo que pesa la entrada en la pila inteligente.
        func relevance(_ product: String, _ rows: [[String: Any]], unread: Int64 = 0) throws -> Float? {
            var object = valid
            object["product"] = product
            object["counters"] = [["kind": "unread", "value": unread]]
            object["items"] = rows
            try write(object)
            return SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.rooms", product: product, now: now).map {
                SytueWidgetTimeline.relevance($0, at: Date(timeIntervalSince1970: TimeInterval(now)), calendar: Calendar(identifier: .gregorian))
            }
        }
        let ongoing: [String: Any] = ["title": "Daily", "start_at": now - 60, "end_at": now + 60]
        require(try relevance("calendar", [ongoing]) == 90 && relevance("mail", [ongoing]) == 0,
                "an ongoing event weighs in Calendar, not the dates of a mail")
        require(try relevance("calendar", [["title": "Daily", "start_at": now + 600, "end_at": now + 900]]) == 70, "an event within the hour")
        require(try relevance("cast", [["title": "x", "badge": "LIVE"]]) == 80, "a live stream")
        require(try relevance("mail", [], unread: 3) == 23 && relevance("mail", [], unread: 900) == 60, "unread weighs, up to a point")

        // La línea de tiempo: precalculada, sin la entrada vacía de 24 h cuando la lectura es
        // protegida.
        try reset()
        var utc = Calendar(identifier: .gregorian)
        utc.timeZone = TimeZone(identifier: "UTC")!
        guard let current = load() else { return require(false, "fixture visible") }
        let start = Date(timeIntervalSince1970: TimeInterval(now))
        switch SytueWidgetTimeline.plan(for: .visible(current), now: start, calendar: utc) {
        case .entries(let dates, let expiry):
            // Caduca a los 10 min: ni la marca de los 15 min ni la medianoche caben.
            require(dates == [start] && expiry == start.addingTimeInterval(600),
                    "entries start now and never go past the expiry")
        default:
            require(false, "a visible snapshot gets precomputed entries")
        }
        var long = valid
        long["expires_at"] = now - 10 + 86400
        long["product"] = "calendar"
        long["items"] = [["title": "Daily", "start_at": now + 60, "end_at": now + 1200]]
        try write(long)
        if let calendarSnapshot = SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.rooms", product: "calendar", now: now),
           case .entries(let dates, _) = SytueWidgetTimeline.plan(for: .visible(calendarSnapshot), now: start, calendar: utc) {
            let updated = Date(timeIntervalSince1970: TimeInterval(now - 10))
            require(dates.count <= SytueWidgetTimeline.maxEntries - 1, "at most 40 entries with the expiry")
            require(dates.first == start && dates == dates.sorted() && Set(dates).count == dates.count, "sorted, unique, from now")
            require([15, 30, 45, 60, 120].allSatisfy { dates.contains(updated.addingTimeInterval(TimeInterval($0 * 60))) },
                    "the «updated X ago» marks: 15, 30, 45 min, then hourly")
            require(dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 1200))), "an entry when an event ends")
            require(dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 60))), "an entry when an event starts («Ahora»)")
            require(dates.contains(utc.startOfDay(for: start).addingTimeInterval(86400)), "an entry at midnight")
            require(SytueWidgetTimeline.currentItems(calendarSnapshot, at: Date(timeIntervalSince1970: TimeInterval(now + 1200)),
                                                     calendar: utc).isEmpty, "rows that ended are trimmed at their entry")
            require(SytueWidgetTimeline.currentItems(calendarSnapshot, at: start, calendar: utc).count == 1, "current rows stay")
        } else {
            require(false, "the 24 h calendar snapshot is visible")
        }
        // La agenda de One también cambia sola al empezar y al terminar cada evento con hora
        // («Ahora», y apagado al acabar); la actividad, ya pasada, no añade nada. El resto de
        // productos no mira las horas de sus filas.
        func entryDates(_ product: String, _ rows: [[String: Any]]) throws -> [Date]? {
            var object = long
            object["product"] = product
            object["items"] = rows
            try write(object)
            guard let loaded = SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.rooms", product: product, now: now),
                  case .entries(let dates, _) = SytueWidgetTimeline.plan(for: .visible(loaded), now: start, calendar: utc) else { return nil }
            return dates
        }
        let hubRows: [[String: Any]] = [
            ["title": "Daily", "start_at": now + 1800, "end_at": now + 3600, "route": "/agenda?date=2027-01-15"],
            ["title": "Plan", "badge": "Docus", "start_at": now - 600, "route": "/actividad"],
        ]
        if let dates = try entryDates("one", hubRows) {
            require(dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 1800)))
                        && dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 3600))),
                    "One gets an entry when a timed event starts and when it ends")
            let future = dates.dropFirst().allSatisfy { $0 > start }
            require(dates.first == start && future, "One's entries start now and never go back")
            require(dates == dates.sorted() && Set(dates).count == dates.count, "One's entries are sorted and unique")
            require(dates.count <= SytueWidgetTimeline.maxEntries - 1, "One stays within the entry budget")
            if let cut = utc.nextDate(after: start, matching: DateComponents(hour: 20, minute: 0, second: 0),
                                      matchingPolicy: .strict),
               cut < start.addingTimeInterval(86390) {
                require(dates.contains(cut), "One gets an entry when its greeting changes")
            }
        } else {
            require(false, "the 24 h One snapshot is visible")
        }
        if let dates = try entryDates("mail", [["title": "Re: plan", "start_at": now + 1800, "end_at": now + 3600]]) {
            require(!dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 1800)))
                        && !dates.contains(Date(timeIntervalSince1970: TimeInterval(now + 3600))),
                    "other products do not schedule entries at their rows' times")
        } else {
            require(false, "the 24 h mail snapshot is visible")
        }
        require(SytueWidgetTimeline.plan(for: .hidden, now: start, calendar: utc) == .empty, "nothing to show, no entries")
        // WidgetKit vuelve a leer a los 15 min (o en la caducidad, si llega antes).
        require(SytueWidgetTimeline.reread == 900, "rereads every 15 min, like the background refresh")
        require(SytueWidgetTimeline.rereadDate(now: start) == start.addingTimeInterval(900), "reread without expiry")
        require(SytueWidgetTimeline.rereadDate(now: start, expiry: start.addingTimeInterval(600)) == start.addingTimeInterval(600),
                "never reread after the expiry")
        // La muestra de la galería la valida la misma regla que lo publicado, en cualquier
        // día del mes, y nunca cambia lo que enseña el widget de verdad.
        let sampleEntorno = SytueWidgetEntorno(epoca: "sample", confirmada: "m", marca: "m", cerrada: false, bloqueo: false)
        for product in ["one", "mail", "calendar", "contacts", "notes", "rooms", "drive", "docs", "sheets", "slides", "bases", "photos",
                        "cast", "pdf", "erp"] {
            for days in 0..<31 {
                let day = start.addingTimeInterval(TimeInterval(days * 86400))
                let sample = SytueWidgetTimeline.sample(product: product, now: day, calendar: utc) { $0 }
                require(sample?.isVisible(product: product, entorno: sampleEntorno, now: Int64(day.timeIntervalSince1970)) == true,
                        "the gallery sample is a valid snapshot: \(product), day \(days)")
                guard product == "calendar" else { continue }
                require(SytueWidgetTimeline.currentItems(sample, at: day, calendar: utc).count == 2
                            && SytueWidgetTimeline.grid(sample, at: day, calendar: utc)?.busyDays.isEmpty == false,
                        "the calendar sample has events and busy days, day \(days)")
            }
        }
        require(SytueWidgetTimeline.sample(product: "demo", now: start, calendar: utc) { $0 } == nil, "no sample for an unknown product")
        require(SytueWidgetTimeline.blankDates(now: start, calendar: utc)
                    == [start, utc.startOfDay(for: start).addingTimeInterval(86400), utc.startOfDay(for: start).addingTimeInterval(172800)],
                "without data, today still moves at midnight")
        require(SytueWidgetTimeline.plan(for: .protected, now: start, calendar: utc) == .protected(retry: start.addingTimeInterval(300)),
                "a protected read retries in 5 min")
        try reset()
        if getuid() != 0 {
            // Lo que ve la extensión con NSFileProtectionComplete y el teléfono bloqueado.
            try manager.setAttributes([.posixPermissions: 0], ofItemAtPath: snapshot.path)
            if case .protected = SytueWidgetSnapshots.reading(directory: root, bundle: "eu.sytue.rooms", product: "rooms", now: now) {
                require(true, "an unreadable snapshot is protected, not missing")
            } else {
                // Para saber qué devuelve Foundation en este sistema si vuelve a fallar.
                let leido = SytueWidgetSnapshots.reading(directory: root, bundle: "eu.sytue.rooms", product: "rooms", now: now)
                var detalle = "se abre"
                do { try FileHandle(forReadingFrom: snapshot).close() } catch {
                    let ns = error as NSError
                    detalle = "\(type(of: error)) \(ns.domain) \(ns.code) \(String(describing: ns.userInfo[NSUnderlyingErrorKey]))"
                }
                require(false, "an unreadable snapshot is protected, not missing (\(leido); \(detalle))")
            }
            try manager.setAttributes([.posixPermissions: 0o600], ofItemAtPath: snapshot.path)
        }
        try manager.removeItem(at: snapshot)
        if case .hidden = SytueWidgetSnapshots.reading(directory: root, bundle: "eu.sytue.rooms", product: "rooms", now: now) {
            require(true, "a missing snapshot is hidden")
        } else {
            require(false, "a missing snapshot is hidden")
        }
        // Las secciones de un conjunto (Sytue One): cada una en `<bundle>.<sección>.json`
        // (widgets.FicheroSnapshot), con su propio producto; nunca el fichero de otra.
        require(SytueWidgetSnapshots.fileName(bundle: "eu.sytue.one") == "eu.sytue.one.json"
                    && SytueWidgetSnapshots.fileName(bundle: "eu.sytue.one", section: "notes") == "eu.sytue.one.notes.json",
                "the main product keeps its file; a section gets its own")
        require(SytueWidgetSnapshots.fileName(bundle: "eu.sytue.one", section: "../notes") == nil
                    && SytueWidgetSnapshots.fileName(bundle: "eu.sytue.one", section: "notes.json") == nil
                    && SytueWidgetSnapshots.fileName(bundle: "eu.sytue.one", section: "Notes") == nil
                    && SytueWidgetSnapshots.fileName(bundle: "../eu.sytue.one", section: "notes") == nil,
                "a section key cannot name another file")
        try reset()
        var section = valid
        section["product"] = "notes"
        let sectionFile = root.appendingPathComponent("widgets/eu.sytue.one.notes.json")
        try JSONSerialization.data(withJSONObject: section).write(to: sectionFile, options: .atomic)
        require(SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.one", product: "notes", section: "notes", now: now)?.counters.first?.value == 3,
                "a section reads its own snapshot")
        require(SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.one", product: "one", now: now) == nil,
                "the host does not read a section's snapshot as its own")
        require(SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.one", product: "docs", section: "docs", now: now) == nil,
                "a section does not read another section's snapshot")
        section["product"] = "docs"
        try JSONSerialization.data(withJSONObject: section).write(to: sectionFile, options: .atomic)
        require(SytueWidgetSnapshots.load(directory: root, bundle: "eu.sytue.one", product: "notes", section: "notes", now: now) == nil,
                "a section file written for another product stays hidden")
        try manager.removeItem(at: sectionFile)
        try manager.removeItem(at: snapshot)
        try contract()
        require(checked >= 40, "snapshot contract executes its cases")
        if failed > 0 {
            FileHandle.standardError.write(Data("not ok - \(failed) of \(checked) WidgetKit snapshot cases failed\n".utf8))
            exit(1)
        }
        print("ok - \(checked) WidgetKit snapshot cases")
    }
}
