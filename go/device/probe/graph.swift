// The probe's SwiftUI view graph, read with Mirror.
//
// `makeViewDebugData` builds the graph and then JSON-encodes it, and the encoder
// traps on some values (a SwiftData @Query inside a NavigationStack or TabView,
// every time), taking the app down. Building the graph is safe; only encoding
// is not. So this reads the same `_ViewDebug.Data` values that
// `_viewDebugData()` returns, walks them with Mirror, and writes the JSON shape
// `makeViewDebugData` would have: nodes of `properties` (id 0 type, 1 value,
// 3 position, 4 size) and `children`, and values as `name` / `type` /
// `readableType` / `value` / `subattributes`. Package device reads that shape.
//
// It relies on the private layout of `_ViewDebug.Data` (stored properties
// `data`, a dictionary keyed by `_ViewDebug.Property`, and `childData`, an
// array of the same type), so a new iOS can break it. It then reports what it
// found instead (`lastError`), the dump carries that, and the session tells the
// user what broke and how to work around it; it never guesses.
import Foundation
import SwiftUI
import UIKit

private protocol DebugDataHost {
  func _viewDebugData() -> [_ViewDebug.Data]
}

extension _UIHostingView: DebugDataHost {}

@objc(SightmapViewGraph)
public final class SightmapViewGraph: NSObject {
  /// The host's view graph as JSON, or nil when `view` is not a hosting view
  /// or the graph's layout is not the one this reader knows.
  @objc(jsonForView:)
  @MainActor public static func json(for view: UIView) -> Data? {
    lastError = nil
    truncated = false
    guard let host = view as? DebugDataHost else {
      lastError = "\(Swift.type(of: view)) is not a _UIHostingView, so it has no _viewDebugData()"
      return nil
    }
    var budget = Budget()
    var nodes: [Any] = []
    for data in host._viewDebugData() {
      guard let n = node(data, &budget) else { return nil }
      nodes.append(n)
    }
    truncated = budget.truncated
    do {
      return try JSONSerialization.data(withJSONObject: nodes)
    } catch {
      lastError = "the probe could not write the view graph as JSON: \(error.localizedDescription)"
      return nil
    }
  }

  /// Why the last `json(for:)` returned nil: which assumption about SwiftUI's
  /// private layout no longer holds, and what was there instead.
  @MainActor @objc public static var lastError: String?

  /// Whether the last `json(for:)` hit a size limit, so some values (an app
  /// view's fields, in a large value) were left out.
  @MainActor @objc public static var truncated = false

  /// The layout this reader expects, for error messages.
  static let expected = "_ViewDebug.Data { data: [_ViewDebug.Property: Any], childData: [_ViewDebug.Data] }"

  /// What a value's stored properties are, as "name: Type", for error messages.
  private static func describeFields(_ v: Any) -> String {
    let m = Mirror(reflecting: v)
    let fields = m.children.map { "\($0.label ?? "_"): \(String(reflecting: Swift.type(of: $0.value)))" }
    return "\(String(reflecting: Swift.type(of: v))) { \(fields.joined(separator: ", ")) }"
  }

  /// Bounds the walk: values can be large (a model array) or cyclic (class
  /// references), and only a few kinds of value are ever read.
  struct Budget {
    var attrs = 0
    var truncated = false
    static let maxAttrs = 200_000
    static let maxDepth = 10
    static let maxValueAttrs = 400
  }

  private static func node(_ data: Any, _ budget: inout Budget) -> [String: Any]? {
    var dict: [AnyHashable: Any]?
    var kids: [Any]?
    for c in Mirror(reflecting: data).children {
      switch c.label {
      case "data": dict = c.value as? [AnyHashable: Any]
      case "childData": kids = c.value as? [Any]
      default: break
      }
    }
    guard let dict, let kids else {
      MainActor.assumeIsolated {
        lastError = "SwiftUI's view debug data no longer has the layout the probe reads. Expected \(expected); found \(describeFields(data))"
      }
      return nil
    }
    if let key = dict.keys.first, !(key.base is _ViewDebug.Property) {
      MainActor.assumeIsolated {
        lastError = "SwiftUI's view debug data is keyed by \(String(reflecting: Swift.type(of: key.base))), not _ViewDebug.Property. Expected \(expected)"
      }
      return nil
    }
    var properties: [[String: Any]] = []
    var typeName = ""
    for (key, v) in dict {
      switch "\(key)" {
      case "type":
        if let t = v as? Any.Type {
          typeName = String(reflecting: t)
          properties.append(["id": 0, "attribute": ["type": typeName, "readableType": readable(typeName)]])
        }
      case "position":
        // A NaN or infinite coordinate can't be written as JSON; leave the
        // geometry out rather than lose the host.
        if let p = v as? CGPoint, p.x.isFinite, p.y.isFinite {
          properties.append(["id": 3, "attribute": ["value": [Double(p.x), Double(p.y)]]])
        }
      case "size":
        if let s = v as? CGSize, s.width.isFinite, s.height.isFinite {
          properties.append(["id": 4, "attribute": ["value": [Double(s.width), Double(s.height)]]])
        }
      default: break
      }
    }
    // Keys are matched by their description. Every node SwiftUI records has a
    // type, so a node without one means a key was renamed.
    if typeName.isEmpty {
      MainActor.assumeIsolated {
        lastError = "a SwiftUI view debug node has no `type` property; its keys are \(dict.keys.map { "\($0)" }.sorted())"
      }
      return nil
    }
    if let v = dict.first(where: { "\($0.key)" == "value" })?.value, wantsValue(typeName, v) {
      var left = Budget.maxValueAttrs
      if let a = attr(v, name: nil, depth: 0, left: &left, &budget) {
        properties.append(["id": 1, "attribute": a])
      }
    }
    var children: [Any] = []
    for k in kids {
      guard let n = node(k, &budget) else { return nil }
      children.append(n)
    }
    var out: [String: Any] = ["properties": properties]
    if !children.isEmpty { out["children"] = children }
    return out
  }

  /// Only these values are read: a Text's storage, an accessibility
  /// attachment's identifier, and an app view's stored fields (on its own node,
  /// or as a field of a link's or button's value). Skipping the rest keeps the
  /// walk cheap.
  private static func wantsValue(_ typeName: String, _ v: Any) -> Bool {
    // SwiftUI's encoder writes a ModifiedContent as its type alone; its content
    // and modifier are the node's children.
    if typeName.hasPrefix("SwiftUI.ModifiedContent<") { return false }
    if typeName == "SwiftUI.Text" || typeName.hasPrefix("SwiftUI.AccessibilityAttachmentModifier") || isAppType(typeName) {
      return true
    }
    for c in Mirror(reflecting: v).children where isAppType(String(reflecting: Swift.type(of: unwrapped(c.value)))) {
      return true
    }
    return false
  }

  /// An optional's payload (the encoder writes an optional as its payload).
  private static func unwrapped(_ v: Any) -> Any {
    let m = Mirror(reflecting: v)
    if m.displayStyle == .optional, let some = m.children.first { return unwrapped(some.value) }
    return v
  }

  private static let appleModules: Set<Substring> = [
    "SwiftUI", "SwiftUICore", "Swift", "Foundation", "UIKit", "CoreGraphics", "CoreFoundation", "Combine",
    "Observation", "_Concurrency", "ObjectiveC", "AttributeGraph", "CoreText", "QuartzCore", "__C",
  ]

  private static func isAppType(_ qualified: String) -> Bool {
    guard let dot = qualified.firstIndex(of: ".") else { return false }
    let module = qualified[..<dot]
    return !module.isEmpty && !appleModules.contains(module) && !module.contains(where: { "<(".contains($0) })
  }

  private static func attr(_ v: Any, name: String?, depth: Int, left: inout Int, _ budget: inout Budget) -> [String: Any]? {
    let m = Mirror(reflecting: v)
    // An optional is its payload, and a nil one is left out, as the encoder does.
    if m.displayStyle == .optional {
      guard let some = m.children.first else { return nil }
      return attr(some.value, name: name, depth: depth, left: &left, &budget)
    }
    guard left > 0, budget.attrs < Budget.maxAttrs else {
      budget.truncated = true
      return nil
    }
    left -= 1
    budget.attrs += 1
    let typeName = String(reflecting: Swift.type(of: v))
    var a: [String: Any] = ["type": typeName, "readableType": readable(typeName)]
    if let name { a["name"] = name }
    if let scalar = scalar(v) {
      a["value"] = scalar
      return a
    }
    // SwiftUI writes a Foundation format style as its JSON encoding, which is
    // where a formatted Text's currency code lives. Only Foundation's format
    // styles, which are plain data; other values (an app's own Codable types
    // among them) are walked, never encoded, since encoding is what traps.
    if typeName.hasPrefix("Foundation."), typeName.contains("FormatStyle"), let e = v as? Encodable,
      let data = try? JSONEncoder().encode(AnyEncodable(e)),
      let obj = try? JSONSerialization.jsonObject(with: data, options: [.fragmentsAllowed])
    {
      a["value"] = obj
      return a
    }
    switch m.displayStyle {
    case .collection?, .dictionary?, .set?:
      a["value"] = String(String(describing: v).prefix(200))
      return a
    default: break
    }
    if m.children.isEmpty || m.displayStyle == .class && !isAppType(typeName) && !typeName.hasPrefix("SwiftUI.") {
      // A case without a payload, an opaque value, or a framework object (a
      // lock, a URL session), which the encoder also writes as its
      // description. SwiftUI's own classes (a Text's storage) are walked.
      a["value"] = String(String(describing: v).prefix(200))
      return a
    }
    // Not counted as truncation: the values read (a Text's storage, an
    // identifier, an app view's fields) sit well above this depth, and what
    // reaches it is a whole view held as a value (a navigation destination).
    guard depth < Budget.maxDepth else { return a }
    var sub: [[String: Any]] = []
    for (i, c) in m.children.enumerated() {
      if let s = attr(c.value, name: c.label ?? "\(i)", depth: depth + 1, left: &left, &budget) {
        sub.append(s)
      }
    }
    if !sub.isEmpty { a["subattributes"] = sub }
    return a
  }

  private struct AnyEncodable: Encodable {
    let value: Encodable
    init(_ value: Encodable) { self.value = value }
    func encode(to encoder: Encoder) throws { try value.encode(to: encoder) }
  }

  private static func scalar(_ v: Any) -> Any? {
    switch v {
    case let s as String: return s
    case let s as Substring: return String(s)
    case let b as Bool: return b
    case let n as Int: return n
    case let n as Int8: return n
    case let n as Int16: return n
    case let n as Int32: return n
    case let n as Int64: return n
    case let n as UInt: return n
    case let n as UInt8: return n
    case let n as UInt16: return n
    case let n as UInt32: return n
    case let n as UInt64: return n
    case let n as Double: return n.isFinite ? n : nil
    case let n as Float: return n.isFinite ? Double(n) : nil
    case let n as CGFloat: return n.isFinite ? Double(n) : nil
    case let d as Decimal: return NSDecimalNumber(decimal: d)
    default: return nil
    }
  }

  /// A type's name without module qualifiers, as SwiftUI's `readableType`:
  /// `SwiftUI.ModifiedContent<SwiftUI.Text, Burrito.Card>` reads
  /// `ModifiedContent<Text, Card>`, and a nested type keeps its outer type
  /// (`SwiftUI.Text.Storage` reads `Text.Storage`). Like SwiftUI, it drops
  /// `(unknown context at $…)` and `(extension in M):` segments, and an
  /// extension's nested type keeps only its last component
  /// (`(extension in SwiftUI):SwiftUI.Image.Resolved` reads `Resolved`).
  static func readable(_ qualified: String) -> String {
    var s = qualified
    // "(extension in SwiftUI):SwiftUI.Image.Resolved" names Resolved.
    while let r = s.range(of: "(extension in ") {
      guard let colon = s[r.upperBound...].firstIndex(of: ":") else { break }
      var end = s.index(after: colon)
      var lastDot: String.Index?
      while end < s.endIndex, !"<>, ".contains(s[end]) {
        if s[end] == "." { lastDot = end }
        end = s.index(after: end)
      }
      let name = lastDot.map { s[s.index(after: $0)..<end] } ?? s[s.index(after: colon)..<end]
      s.replaceSubrange(r.lowerBound..<end, with: name)
    }
    while let r = s.range(of: "(unknown context at ") {
      guard let close = s[r.upperBound...].firstIndex(of: ")") else { break }
      var end = s.index(after: close)
      if end < s.endIndex, s[end] == "." { end = s.index(after: end) }
      s.removeSubrange(r.lowerBound..<end)
    }
    // SwiftUI spells the empty tuple Void and drops tuple element labels.
    s = s.replacingOccurrences(of: "<()", with: "<Void").replacingOccurrences(of: "()>", with: "Void>")
      .replacingOccurrences(of: "(), ", with: "Void, ").replacingOccurrences(of: ", ()", with: ", Void")
    s = s.replacingOccurrences(of: #"([(,] ?)[A-Za-z_][A-Za-z0-9_]*: "#, with: "$1", options: .regularExpression)
    var out = ""
    var i = s.startIndex
    var atNameStart = true
    while i < s.endIndex {
      if atNameStart {
        // Every name in String(reflecting:) output starts with its module
        // (`SwiftUI.Text.Storage`, `__C.CGSize`); drop it.
        var j = i
        while j < s.endIndex, s[j].isLetter || s[j].isNumber || s[j] == "_" { j = s.index(after: j) }
        if j < s.endIndex, s[j] == ".", j > i {
          i = s.index(after: j)
        }
        atNameStart = false
        continue
      }
      let ch = s[i]
      out.append(ch)
      if "<(, ".contains(ch) { atNameStart = true }
      i = s.index(after: i)
    }
    return out
  }

}
