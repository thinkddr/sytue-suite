// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

import Foundation
#if canImport(Glibc)
import Glibc
#else
import Darwin
#endif

@main
struct WidgetProjectTests {
    static func main() throws {
        let root = URL(fileURLWithPath: CommandLine.arguments[1])
        let xcode = root.appendingPathComponent("apps/fyne/xcode")
        func plist(_ url: URL) throws -> [String: Any] {
            guard let value = try PropertyListSerialization.propertyList(from: Data(contentsOf: url), options: [], format: nil) as? [String: Any] else {
                throw CocoaError(.propertyListReadCorrupt)
            }
            return value
        }
        var checks = 0
        func require(_ condition: Bool, _ message: String) {
            checks += 1
            if !condition {
                FileHandle.standardError.write(Data(("not ok - " + message + "\n").utf8))
                exit(1)
            }
        }
        func quoted(_ key: String, _ source: String) -> String {
            let expression = try! NSRegularExpression(pattern: "(?m)^\\s*" + NSRegularExpression.escapedPattern(for: key) + "\\s*=\\s*\"([^\"]*)\"")
            guard let match = expression.firstMatch(in: source, range: NSRange(source.startIndex..., in: source)),
                  let range = Range(match.range(at: 1), in: source) else { return "" }
            return String(source[range])
        }

        let project = try plist(xcode.appendingPathComponent("Sytue.xcodeproj/project.pbxproj"))
        let objects = project["objects"] as! [String: [String: Any]]
        let targets = objects.filter { $0.value["isa"] as? String == "PBXNativeTarget" }
        var parents = [String: String]()
        for (id, object) in objects {
            if let children = object["children"] as? [String] {
                for child in children { parents[child] = id }
            }
        }
        func sourcePath(_ id: String, seen: Set<String> = []) -> URL? {
            guard !seen.contains(id), let object = objects[id] else { return nil }
            let tree = object["sourceTree"] as? String ?? "<group>"
            if tree == "BUILT_PRODUCTS_DIR" { return nil }
            guard tree == "<group>" || tree == "SOURCE_ROOT" else { return nil }
            var base = xcode
            if tree == "<group>", let parent = parents[id] {
                guard let directory = sourcePath(parent, seen: seen.union([id])) else { return nil }
                base = directory
            }
            if let path = object["path"] as? String { return base.appendingPathComponent(path).standardizedFileURL }
            return base
        }
        for (id, object) in objects where object["isa"] as? String == "PBXFileReference" && object["sourceTree"] as? String != "BUILT_PRODUCTS_DIR" {
            let path = sourcePath(id)
            require(path != nil && FileManager.default.fileExists(atPath: path!.path), "project source exists: " + (object["path"] as? String ?? id))
        }
        func target(_ name: String) -> (String, [String: Any]) {
            let found = targets.filter { $0.value["name"] as? String == name }
            require(found.count == 1, "exactly one target " + name)
            return found.first!
        }
        func settings(_ target: [String: Any]) -> [[String: Any]] {
            let list = objects[target["buildConfigurationList"] as! String]!
            return (list["buildConfigurations"] as! [String]).map { objects[$0]!["buildSettings"] as! [String: Any] }
        }
        func embeds(_ host: [String: Any], _ name: String, _ product: String) -> Bool {
            let phases = (host["buildPhases"] as! [String]).compactMap { objects[$0] }
            guard let phase = phases.first(where: { $0["name"] as? String == name }) else { return false }
            return (phase["files"] as! [String]).contains { id in
                let file = objects[id]!
                let attributes = (file["settings"] as? [String: Any])?["ATTRIBUTES"] as? [String] ?? []
                return file["fileRef"] as? String == product && attributes.contains("CodeSignOnCopy")
            }
        }

        // El interruptor único (Sytue.xcconfig): apagado, los targets existen pero ningún
        // host los lleva dentro ni pide el App Group.
        let xcconfig = try String(contentsOf: xcode.appendingPathComponent("Sytue.xcconfig"), encoding: .utf8)
        let switches = xcconfig.components(separatedBy: "\n").filter { $0.hasPrefix("SYTUE_WIDGETS_APPLE = ") }
        require(switches.count == 1 && ["SYTUE_WIDGETS_APPLE = YES", "SYTUE_WIDGETS_APPLE = NO"].contains(switches[0]),
                "Sytue.xcconfig declares one SYTUE_WIDGETS_APPLE switch")
        let enabled = switches.first == "SYTUE_WIDGETS_APPLE = YES"
        require(xcconfig.components(separatedBy: "\n").contains("TARGETED_DEVICE_FAMILY = 1,2"),
                "widgets and hosts retain iPhone and iPad device families")
        func resources(_ target: [String: Any]) -> [String] {
            (target["buildPhases"] as! [String]).compactMap { objects[$0] }
                .filter { $0["isa"] as? String == "PBXResourcesBuildPhase" }
                .flatMap { ($0["files"] as! [String]).compactMap { objects[$0]?["fileRef"] as? String } }
                .compactMap { objects[$0]?["path"] as? String }
        }

        let groupSource = try String(contentsOf: root.appendingPathComponent("apps/nucleo/ajustes/grupo_apple.go"), encoding: .utf8)
        let group = quoted("const GrupoContenedorSuite", groupSource)
        let team = String(quoted("const GrupoSuite", groupSource).prefix(10))
        let keychain = quoted("const GrupoSuite", groupSource)
        require(group.hasPrefix("group.") && team.count == 10, "canonical Apple group is declared")
        let (bridgeID, bridge) = target("SytueWidgetBridge")
        require(bridge["productType"] as? String == "com.apple.product-type.framework", "public Swift bridge is a framework")
        require(settings(bridge).allSatisfy { $0["LD_DYLIB_INSTALL_NAME"] as? String == "@rpath/$(EXECUTABLE_PATH)" }, "bridge install name resolves inside the host bundle")
        var widgetApps = 0
        var products = Set<String>()
        var widgetProducts = Set<String>()
        let commands = root.appendingPathComponent("apps/fyne/cmd")
        // Sytue One en las tiendas de Apple: el anfitrión de cada app que va dentro
        // (`conjunto_apple` de su FyneApp.toml), que allí no tiene target de app propio.
        var metadataOf = [String: String]()
        for directory in try FileManager.default.contentsOfDirectory(at: commands, includingPropertiesForKeys: nil) {
            if directory.lastPathComponent == "demo" { continue }
            if let metadata = try? String(contentsOf: directory.appendingPathComponent("FyneApp.toml"), encoding: .utf8) {
                metadataOf[directory.lastPathComponent] = metadata
            }
        }
        var hostOf = [String: String]()
        var sectionsOf = [String: [String]]()
        for (app, metadata) in metadataOf {
            let sections = quoted("conjunto_apple", metadata).components(separatedBy: ",").filter { !$0.isEmpty }
            sectionsOf[app] = sections
            for section in sections {
                require(metadataOf[section] != nil && hostOf[section] == nil, "contained app exists and has one host " + section)
                hostOf[section] = app
            }
        }
        // Un target de app de las tiendas: su sesión, su App Group y la extensión de widgets
        // que lleva dentro. La de un conjunto es `<app>-widgets-conjunto`, con los widgets de
        // sus secciones; la suya de siempre queda para el .dmg de Developer ID.
        func checkHost(app: String, metadata: String, widgetID: String, product: String) throws {
            let bundle = quoted("ID", metadata)
            let scheme = quoted("esquema", metadata)
            let actions = quoted("widget_acciones", metadata)
            let (_, host) = target(app)
            require(settings(host).allSatisfy { $0["CODE_SIGN_ENTITLEMENTS[sdk=iphoneos*]"] as? String == app + "/ios.entitlements" },
                    "every iOS host signs its shared session rights " + app)
            let hostRights = try plist(xcode.appendingPathComponent(app + "/ios.entitlements"))
            if enabled {
                require(settings(host).allSatisfy { $0["ALWAYS_EMBED_SWIFT_STANDARD_LIBRARIES"] as? String == "YES" },
                        "host embeds the runtime used by its Swift widget and public bridge " + app)
                require((hostRights["com.apple.security.application-groups"] as? [String])?.contains(group) == true,
                        "host and widget use the same snapshot container " + app)
            } else {
                require(settings(host).allSatisfy { $0["ALWAYS_EMBED_SWIFT_STANDARD_LIBRARIES"] == nil },
                        "switched-off host signs exactly as before widgets " + app)
                require(hostRights["com.apple.security.application-groups"] == nil,
                        "switched-off host requests no unregistered App Group " + app)
            }
            let access = hostRights["keychain-access-groups"] as? [String] ?? []
            require(access.first == team + "." + bundle && access.contains(keychain),
                    "host keeps original and suite session Keychain access " + app)
            let dependencies = (host["dependencies"] as! [String]).compactMap { objects[$0]?["target"] as? String }
            var embedded = product
            var embeddedID = widgetID
            let sections = sectionsOf[app] ?? []
            if !sections.isEmpty {
                let (setID, set) = target(app + "-widgets-conjunto")
                embedded = set["productReference"] as! String
                embeddedID = setID
                require(products.insert(objects[embedded]!["path"] as! String).inserted, "unique set appex output for " + app)
                require(set["productType"] as? String == "com.apple.product-type.app-extension", "set widget product type " + app)
                require(settings(set).allSatisfy { $0["PRODUCT_BUNDLE_IDENTIFIER"] as? String == bundle + ".widgets" },
                        "set widget keeps the host widget identifier " + app)
                require(settings(set).allSatisfy { $0["CODE_SIGN_ENTITLEMENTS[sdk=iphoneos*]"] as? String == app + "/widgets/ios.entitlements"
                            && $0["CODE_SIGN_ENTITLEMENTS[sdk=macosx*]"] as? String == app + "/widgets/macos.entitlements" },
                        "set widget signs with the host widget rights " + app)
                require(resources(set).contains("PrivacyInfo.xcprivacy"), "set widget ships its privacy manifest " + app)
                let info = try plist(xcode.appendingPathComponent(app + "/widgets-conjunto/Info.plist"))
                require(info["SytueWidgetBundle"] as? String == bundle && info["SytueWidgetScheme"] as? String == scheme
                            && info["SytueWidgetGroup"] as? String == group,
                        "set widget metadata matches its host " + app)
                let entries = info["SytueWidgetSecciones"] as? [[String: Any]] ?? []
                var expected = Set(actions.components(separatedBy: ",").filter { $0 != "open" }.map { "SYTUE_WIDGET_ACTION_" + $0.uppercased() })
                expected.insert("SYTUE_WIDGET_CONJUNTO")
                var described = [String]()
                for section in sections {
                    let sectionMetadata = metadataOf[section] ?? ""
                    let sectionActions = quoted("widget_acciones", sectionMetadata).components(separatedBy: ",").filter { !$0.isEmpty }
                    if sectionActions.isEmpty { continue }
                    let sectionScheme = quoted("esquema", sectionMetadata)
                    let key = String(sectionScheme.dropFirst("sytue-".count))
                    described.append(key)
                    let entry = entries.first { $0["product"] as? String == key } ?? [:]
                    require(sectionScheme == "sytue-" + key && entry["scheme"] as? String == sectionScheme
                                && entry["name"] as? String == quoted("Name", sectionMetadata)
                                && entry["actions"] as? [String] == sectionActions,
                            "set widget describes section " + section + " of " + app)
                    widgetProducts.insert(key)
                    expected.insert("SYTUE_WIDGET_SECCION_" + key.uppercased())
                    if sectionActions.contains(where: { $0 != "open" }) {
                        expected.insert("SYTUE_WIDGET_SECCION_" + key.uppercased() + "_ACCION")
                    }
                }
                require(entries.compactMap { $0["product"] as? String } == described, "set widget lists exactly its sections " + app)
                require(!described.isEmpty && described.count <= 10, "set widget sections fit one builder block " + app)
                require(settings(set).allSatisfy {
                    let declared = ($0["SWIFT_ACTIVE_COMPILATION_CONDITIONS"] as? String ?? "").components(separatedBy: " ")
                    return declared.contains("$(inherited)") && Set(declared.filter { $0.hasPrefix("SYTUE_WIDGET_") }) == expected
                }, "set widget exports the host and section widgets their TOMLs declare " + app)
                require(!dependencies.contains(widgetID) && !embeds(host, "Embed WidgetKit", product),
                        "store host neither builds nor embeds its Developer ID widget " + app)
            }
            require((dependencies.contains(embeddedID) && dependencies.contains(bridgeID)) == enabled, "host builds widget and bridge only when enabled " + app)
            require(embeds(host, "Embed WidgetKit", embedded) == enabled, "host embeds signed widget only when enabled " + app)
            require(embeds(host, "Embed WidgetKit Bridge", bridge["productReference"] as! String) == enabled, "host embeds signed public bridge only when enabled " + app)
        }
        for directory in try FileManager.default.contentsOfDirectory(at: commands, includingPropertiesForKeys: nil) {
            if directory.lastPathComponent == "demo" { continue }
            guard let metadata = try? String(contentsOf: directory.appendingPathComponent("FyneApp.toml"), encoding: .utf8) else { continue }
            let actions = quoted("widget_acciones", metadata)
            if actions.isEmpty { continue }
            // «Buscar» se quitó de los widgets (2026-11-24); Mail aún lo declara en su
            // FyneApp.toml (otra rama) y tools/internal/catalogo lo ignora.
            require(!actions.components(separatedBy: ",").contains("search") || directory.lastPathComponent == "mail",
                    "no search widget declared for " + directory.lastPathComponent)
            widgetApps += 1
            let app = directory.lastPathComponent
            let bundle = quoted("ID", metadata)
            let scheme = quoted("esquema", metadata)
            let (widgetID, widget) = target(app + "-widgets")
            let product = widget["productReference"] as! String
            if let host = hostOf[app] {
                // Va dentro de su anfitrión en las tiendas: sin target de app; su extensión
                // sigue, para el .dmg de Developer ID, pero ningún host la lleva dentro.
                require(targets.filter { $0.value["name"] as? String == app }.isEmpty, "contained app has no app target " + app + " in " + host)
                require(!FileManager.default.fileExists(atPath: xcode.appendingPathComponent(app + "/ios.entitlements").path),
                        "contained app has no host rights " + app)
                for (_, other) in targets where other["productType"] as? String == "com.apple.product-type.application" {
                    require(!embeds(other, "Embed WidgetKit", product), "no store host embeds the separate widget of " + app)
                }
            } else {
                try checkHost(app: app, metadata: metadata, widgetID: widgetID, product: product)
            }
            require(products.insert(objects[product]!["path"] as! String).inserted, "unique appex output for " + app)
            require(widget["productType"] as? String == "com.apple.product-type.app-extension", "widget product type " + app)
            require(settings(widget).allSatisfy { $0["PRODUCT_BUNDLE_IDENTIFIER"] as? String == bundle + ".widgets" }, "widget identifier from TOML " + app)
            require(settings(widget).allSatisfy { $0["APPLICATION_EXTENSION_API_ONLY"] as? String == "YES" }, "extension safe API mode " + app)
            let expectedFlags = Set(actions.components(separatedBy: ",").filter { $0 != "open" }.map { "SYTUE_WIDGET_ACTION_" + $0.uppercased() })
            require(settings(widget).allSatisfy {
                let declared = ($0["SWIFT_ACTIVE_COMPILATION_CONDITIONS"] as? String ?? "").components(separatedBy: " ")
                return declared.contains("$(inherited)") && Set(declared.filter { $0.hasPrefix("SYTUE_WIDGET_ACTION_") }) == expectedFlags
            }, "bundle exports only action widgets declared by the containing app " + app)
            require(resources(widget).contains("PrivacyInfo.xcprivacy"), "widget ships its privacy manifest " + app)
            let info = try plist(xcode.appendingPathComponent(app + "/widgets/Info.plist"))
            let widgetProduct = info["SytueWidgetProduct"] as? String ?? ""
            require(!widgetProduct.isEmpty && scheme == "sytue-" + widgetProduct, "widget product matches the host URL scheme " + app)
            widgetProducts.insert(widgetProduct)
            require(info["SytueWidgetBundle"] as? String == bundle && info["SytueWidgetScheme"] as? String == scheme,
                    "widget metadata matches containing app " + app)
            require(info["SytueWidgetActions"] as? [String] == actions.components(separatedBy: ","), "actions come from TOML " + app)
            require(info["SytueWidgetGroup"] as? String == group, "widget reads canonical group " + app)
            require((info["NSExtension"] as? [String: String])?["NSExtensionPointIdentifier"] == "com.apple.widgetkit-extension", "WidgetKit extension point " + app)
            for platform in ["ios", "macos"] {
                let entitlements = try plist(xcode.appendingPathComponent(app + "/widgets/" + platform + ".entitlements"))
                require(entitlements["com.apple.security.application-groups"] as? [String] == [group], "only shared snapshot group " + app + " " + platform)
                require(entitlements["keychain-access-groups"] == nil && entitlements["com.apple.security.network.client"] == nil && entitlements["com.apple.security.network.server"] == nil,
                        "widget has no keychain or network permission " + app + " " + platform)
                let key = platform == "ios" ? "application-identifier" : "com.apple.application-identifier"
                require(entitlements[key] as? String == team + "." + bundle + ".widgets", "exact extension signing identifier " + app + " " + platform)
                if platform == "ios" {
                    require(entitlements["com.apple.developer.default-data-protection"] as? String == "NSFileProtectionComplete", "private while locked " + app)
                } else {
                    require(entitlements["com.apple.security.app-sandbox"] as? Bool == true, "widget sandbox " + app)
                }
            }
        }
        require(widgetApps > 0, "widget catalogue is not empty")
        for directory in try FileManager.default.contentsOfDirectory(at: xcode.appendingPathComponent("widgets/locales"), includingPropertiesForKeys: nil) {
            guard directory.pathExtension == "lproj" else { continue }
            let strings = try plist(directory.appendingPathComponent("Localizable.strings"))
            require(strings["widgets.storage"] is String && strings["widgets.create"] is String && strings["search.label"] == nil,
                    "storage and action labels translated, no search label, in " + directory.lastPathComponent)
            for app in widgetProducts {
                require(strings["app." + app + ".description"] is String,
                        "gallery and private-state description translated for " + app + " in " + directory.lastPathComponent)
            }
        }
        require(targets.filter { ($0.value["name"] as? String)?.hasSuffix("-widgets") == true }.count == widgetApps,
                "one widget target per declaring TOML, no second application table")
        require(checks >= widgetApps * 20, "project contract executes every app")
        print("ok - \(checks) WidgetKit project checks across \(widgetApps) apps")
    }
}
