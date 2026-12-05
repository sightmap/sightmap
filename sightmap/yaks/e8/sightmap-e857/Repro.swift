import SwiftData
import SwiftUI

@Model final class Item {
    var name: String
    init(_ name: String) { self.name = name }
}

@Model final class Fav {
    @Attribute(.unique) var productID: Int
    var title: String
    var price: Double
    var thumbnail: URL?
    var addedAt: Date
    init(_ id: Int) { productID = id; title = "t"; price = 1; thumbnail = nil; addedAt = .now }
}

@Observable final class Store { var n = 1 }

@main
struct ReproApp: App {
    let variant = ProcessInfo.processInfo.environment["VARIANT"] ?? "plain"
    var body: some Scene {
        WindowGroup {
            switch variant {
            case "query": QueryScreen()
            case "queryfilter": QueryFilterScreen(id: 2)
            case "context": ContextScreen()
            case "container": PlainScreen()
            case "observable": ObservableScreen().environment(Store())
            case "appstorage": AppStorageScreen()
            case "nav-plain": NavigationStack { PlainScreen() }
            case "nav-favsort": NavigationStack { FavSortScreen() }
            case "tab-favsort": TabView { Tab("a", systemImage: "heart") { FavSortScreen() } }
            case "tab-nav-favsort": TabView { Tab("a", systemImage: "heart") { NavigationStack { FavSortScreen() } } }
            case "tab-nav-favlist": TabView { Tab("a", systemImage: "heart") { NavigationStack { FavListScreen() } } }
            case "nav-query": NavigationStack { QueryScreen() }
            case "nav-favplain": NavigationStack { FavPlainScreen() }
            case "nav-context": NavigationStack { ContextScreen() }
            case "nav-model": NavigationStack { ModelValueScreen() }
            case "nav-observable": NavigationStack { ObservableScreen() }.environment(Store())
            case "nav-statearray": NavigationStack { StateArrayScreen() }
            case "favlist": FavListScreen()
            case "favsort": FavSortScreen()
            case "favpred": FavPredScreen(id: 2)
            case "favplain": FavPlainScreen()
            case "model": ModelValueScreen()
            default: PlainScreen()
            }
        }
        .modelContainer(for: [Item.self, Fav.self], inMemory: ProcessInfo.processInfo.environment["DISK"] == nil)
    }
}

struct PlainScreen: View { var body: some View { Text("plain") } }
struct QueryScreen: View {
    @Query private var items: [Item]
    var body: some View { List(items) { Text($0.name) }.overlay { Text("query \(items.count)") } }
}
struct QueryFilterScreen: View {
    @Query private var items: [Item]
    init(id: Int) { _items = Query(filter: #Predicate<Item> { $0.name.count == id }) }
    var body: some View { Text("queryfilter \(items.count)") }
}
struct ContextScreen: View {
    @Environment(\.modelContext) private var ctx
    var body: some View { Text("context \(ctx.hasChanges ? 1 : 0)") }
}
struct ObservableScreen: View {
    @Environment(Store.self) private var store
    var body: some View { Text("observable \(store.n)") }
}
struct AppStorageScreen: View {
    @AppStorage("x") private var x = 1
    var body: some View { Text("appstorage \(x)") }
}
struct ModelValueScreen: View {
    @State private var item = Item("held")
    var body: some View { Text("model \(item.name)") }
}

struct FavSortScreen: View {
    @Query(sort: \Fav.addedAt, order: .reverse) private var favs: [Fav]
    var body: some View { Text("favsort \(favs.count)") }
}
struct FavPredScreen: View {
    @Query private var favs: [Fav]
    init(id: Int) { _favs = Query(filter: #Predicate<Fav> { $0.productID == id }) }
    var body: some View { Text("favpred \(favs.count)") }
}
struct FavPlainScreen: View {
    @Query private var favs: [Fav]
    @Environment(\.modelContext) private var ctx
    var body: some View {
        Text("favplain \(favs.count)").task {
            if ProcessInfo.processInfo.environment["SEED"] != nil && favs.isEmpty { ctx.insert(Fav(7)) }
        }
    }
}

struct FavListScreen: View {
    @Query(sort: \Fav.addedAt, order: .reverse) private var favs: [Fav]
    var body: some View {
        List { ForEach(favs) { f in NavigationLink(value: f.productID) { Text(f.title) } } }
            .navigationTitle("Favs")
            .navigationDestination(for: Int.self) { _ in Text("detail") }
    }
}

struct StateArrayScreen: View {
    @State private var xs: [Fav] = [Fav(1), Fav(2)]
    var body: some View { Text("statearray \(xs.count)") }
}
