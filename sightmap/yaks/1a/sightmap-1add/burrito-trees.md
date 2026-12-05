# Burrito iOS: what each tool sees

Every tree below is a verbatim excerpt of a real capture of the same five Burrito screens (sign-in, menu, orders, account, cart), unmasked, on the local stack. Long lists are truncated with `…`. UIKit chrome inside the FS trees (nav bar internals, glass and material views) is omitted from the excerpts. Raw captures are in the `matrix/` directories named below.

## The states

| | App build | `sightmap device` | FS SDK | lidar snapshot | Corpus | Captures |
|---|---|---|---|---|---|---|
| **A** | Burrito with every `accessibilityIdentifier` removed | yes | no | no | none | `A-noid-nosdk/` |
| **B** | stock Burrito (the app sets ids) | yes | no | no | none | `B-ids-nosdk/` |
| **C** | stock Burrito | yes | no | no | `#id` selectors | `C-ids-nosdk-corpus/` |
| **D** | stock Burrito, V4 wrapper + our changes | n/a | patched | yes | none | `D-v4-fs/` |
| **E** | same as D | n/a | patched | yes | the same `#id` selectors | `E-v4-fs-corpus/` |
| **F** | stock Burrito, V2 (no source change), patched SDK | n/a | patched | yes | none | `F-v2-fs/` |

A, B and C need only the app as shipped and `sightmap device`. D, E and F need the SDK. "Our changes" are the three local changes tracked on yak `sightmap-e204`: the wrapper keeps the real identifier, the SDK records SwiftUI text, and lidar keeps id-bearing SwiftUI nodes. "Patched SDK" is the SDK built from source with the text change.

C and E use the same corpus, `corpus/.sightmap/components.yaml`. It selects on ids only, never on a tag or role:

```yaml
- name: CartButton      selector: '#menu\.cart'
- name: CategoryTab     selector: '[id^="menu.tab."]'
- name: MenuList        selector: '#menu\.list'
- name: MenuCard        selector: '[id^="menu.card."]'
- name: AccountSwitch   selector: '[id^="account.switch."]'
- name: TabBarItem      selector: '[id^="tab."]'
# plus SignInEmail, SignInSubmit, GuestButton, SpiceChoice, CheckoutButton
```

## Menu screen

### A: `sightmap device`, no identifiers

What someone gets pointing `sightmap device` at an app they have not annotated. Roles and labels are all there; the only identifiers are ones the system supplies: the cart bar button is `cart` and each tab is named after its SF Symbol (`fork.knife`, …).

```
1 application "Burrito"
  2 button[identifier="cart"] "Cart"
  3 heading "🌯 Burrito Co."
  4 button "All" (selected)
  5 button "Burritos"
  6 button "Bowls"
  7 button "Tacos"
  8 button "Sides"
  9 button "Drinks" (partly off-screen)
  11 text "Classic Burrito"
  12 text "A flour tortilla stuffed with your choice of protein, rice, black beans, cheese, and salsa."
  13 text "$10.95"
  14 text "★ Popular"
  15 text "Chicken Burrito Bowl"
  16 text "Grilled chicken over cilantro-lime rice with fajita veggies, corn salsa, and sour cream."
  17 text "$11.50"
  18 text "★ Popular"
  19 text "Veggie Tacos"
  20 text "Three soft corn tortillas with sofritas, roasted chili-corn salsa, fresh guacamole, and shredded cheese."
  21 text "$9.75"
  22 text "Chips & Guacamole"
  23 text "Fresh house-made chips with creamy guacamole."
  24 text "$4.95"
  25 text "Steak Quesadilla"
  26 text "Grilled flour tortilla with marinated steak, Monterey Jack cheese, and chipotle cream."
  27 text "$13.25"
  32 other "Tab Bar"
    33 tab[identifier="fork.knife"] "Menu" value="1" (selected)
    34 tab[identifier="list.bullet.rectangle"] "Orders" value="0"
    35 tab[identifier="person.crop.circle"] "Account" value="0"
```

Coverage: `10 interactive · 0 direct T1 (0%) · 0 scoped T2 (0%) · 10 orphaned T3 ✗`

### B: `sightmap device`, identifiers set by the app

Same screen, stock Burrito. Identifiers are on the controls the accessibility tree exposes.

```
1 application "Burrito"
  2 button[identifier="menu.cart"] "Cart"
  3 heading "🌯 Burrito Co."
  4 button[identifier="menu.tab.all"] "All" (selected)
  5 button[identifier="menu.tab.burritos"] "Burritos"
  6 button[identifier="menu.tab.bowls"] "Bowls"
  7 button[identifier="menu.tab.tacos"] "Tacos"
  8 button[identifier="menu.tab.sides"] "Sides"
  9 button[identifier="menu.tab.drinks"] "Drinks" (partly off-screen)
  10 other[identifier="menu.list"]
    11 text "Classic Burrito"
    12 text "A flour tortilla stuffed with your choice of protein, rice, black beans, cheese, and salsa."
    13 text "$10.95"
    14 text "★ Popular"
    15 text "Chicken Burrito Bowl"
    16 text "Grilled chicken over cilantro-lime rice with fajita veggies, corn salsa, and sour cream."
    17 text "$11.50"
    18 text "★ Popular"
    19 text "Veggie Tacos"
    20 text "Three soft corn tortillas with sofritas, roasted chili-corn salsa, fresh guacamole, and shredded cheese."
    21 text "$9.75"
    22 text "Chips & Guacamole"
    23 text "Fresh house-made chips with creamy guacamole."
    24 text "$4.95"
    25 text "Steak Quesadilla"
    26 text "Grilled flour tortilla with marinated steak, Monterey Jack cheese, and chipotle cream."
    27 text "$13.25"
  32 other "Tab Bar"
    33 tab[identifier="tab.menu"] "Menu" value="1" (selected)
    34 tab[identifier="tab.orders"] "Orders" value="0"
    35 tab[identifier="tab.account"] "Account" value="0"
```

Coverage: `10 interactive · 0 direct T1 (0%) · 0 scoped T2 (0%) · 10 orphaned T3 ✗`. Note the card identifiers (`menu.card.*`) are not here: the app puts them on a container whose children are separate elements, and the container is not exposed as an element. Identifiers on containers do not reach this tree.

### C: `sightmap device` with the `#id` corpus

```
[No view matched]

[Guide]
CategoryTab  6
TabBarItem   3
CartButton   1
MenuList     1

1 application "Burrito"
  2 [CartButton "Cart"]
  3 heading "🌯 Burrito Co."
  4 [CategoryTab "All"] (selected)
  5 [CategoryTab "Burritos"]
  6 [CategoryTab "Bowls"]
  7 [CategoryTab "Tacos"]
  8 [CategoryTab "Sides"]
  9 [CategoryTab "Drinks"] (partly off-screen)
  10 [MenuList]
    11 text "Classic Burrito"
    12 text "A flour tortilla stuffed with your choice of protein, rice, black beans, cheese, and salsa."
    13 text "$10.95"
    14 text "★ Popular"
    15 text "Chicken Burrito Bowl"
    16 text "Grilled chicken over cilantro-lime rice with fajita veggies, corn salsa, and sour cream."
    17 text "$11.50"
    18 text "★ Popular"
    19 text "Veggie Tacos"
    20 text "Three soft corn tortillas with sofritas, roasted chili-corn salsa, fresh guacamole, and shredded cheese."
  …
```

Coverage: `10 interactive · 10 direct T1 (100%) · 0 scoped T2 (0%) · 0 orphaned T3 ✓`

### D: lidar snapshot of the FS capture

This is `review-snapshot --lens full`, which shows each node's selector as `tag#id`. The default `visible` lens shows the same nodes without selectors. The app's id is on a bare `swiftui` wrapper; the control is one or more nodes below it. Text sits on the node that draws it.

```
          [region] selector=scrollview
            [swiftui] selector=swiftui
              [swiftui] selector=swiftui[method="padding"]
                [swiftui] selector=swiftui#menu.tab.all
                  [button] selector=button
                    [modifiedcontent] "All" selector=modifiedcontent
                      [swiftui] selector=swiftui[method="background"]
                [swiftui] selector=swiftui#menu.tab.burritos
                  [button] selector=button
                    [modifiedcontent] "Burritos" selector=modifiedcontent
                      [swiftui] selector=swiftui[method="background"]
                [swiftui] selector=swiftui#menu.tab.bowls
                  [button] selector=button
                    [modifiedcontent] "Bowls" selector=modifiedcontent
                      [swiftui] selector=swiftui[method="background"]
                [swiftui] selector=swiftui#menu.tab.tacos
                  [button] selector=button
                    [modifiedcontent] "Tacos" selector=modifiedcontent
                      [swiftui] selector=swiftui[method="background"]
                [swiftui] selector=swiftui#menu.tab.sides
                  [button] selector=button
                    [modifiedcontent] "Sides" selector=modifiedcontent
                      [swiftui] selector=swiftui[method="background"]
                [swiftui] selector=swiftui#menu.tab.drinks
                  [button] selector=button
  …
```

The list and its first card:

```
          [swiftui] selector=swiftui#menu.list
            [list] selector=_uicollectionviewlistlayoutsectionbackgroundcolordecorationview
  …
            [list] selector=_uicollectionviewlistcellcontentview
              [swiftui] "🌯" selector=swiftui#menu.card.classic-burrito
                [hstack] selector=hstack
                  [text] "Classic^Burrito" selector=text
                  [text] "A^flour^tortilla^stuffed^with^your^choice^of^protein,^rice,^black^beans,^cheese,^and^salsa." selector=text
                  [vstack] selector=vstack
                    [text] "$10.95" selector=text
                    [text] "★^Popular" selector=text
            [list] selector=_uicollectionviewlistcellcontentview
              [swiftui] "🍚" selector=swiftui#menu.card.chicken-bowl
                [hstack] selector=hstack
                  [text] "Chicken^Burrito^Bowl" selector=text
                  [text] "Grilled^chicken^over^cilantro-lime^rice^with^fajita^veggies,^corn^salsa,^and^sour^cream." selector=text
                  [vstack] selector=vstack
  …
```

Tab bar. All three tab ids are present, and the selected tab is marked `selected`. The ids sit on UIKit tab buttons (`_uitabbutton#tab.menu`), the same ids the device tree reports, so UIKit-backed controls need no help from the wrapper.

```
                      [image] selector=image
            [button] "Menu" selected selector=_uitabbutton#tab.menu[label="Menu"]
              [img] "Food" selector=uiimageview#fork.knife[label="Food"]
            [button] "Orders" selector=_uitabbutton#tab.orders[label="Orders"]
              [img] "list.bullet.rectangle.fill" selector=uiimageview#list.bullet.rectangle.fill[label="list.bullet.rectangle.fill"]
            [button] "Account" selector=_uitabbutton#tab.account[label="Account"]
              [img] "account" selector=uiimageview#person.crop.circle.fill[label="account"]
```

### E: the same FS capture with the same corpus

The corpus is pushed to the review session. `[Name]` replaces the node it matched; the `swiftui` wrapper's place in the tree is unchanged.

```
    [group]
      [group]
        [swiftui]
          [region]
            [swiftui]
              [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent] "All"
                      [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent] "Burritos"
                      [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent] "Bowls"
                      [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent] "Tacos"
                      [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent] "Sides"
                      [swiftui]
                [CategoryTab]
                  [button]
                    [modifiedcontent]
                      [swiftui]
                      [swiftui]
              [navigation] "🌯^Burrito^Co."
              [img]
          [MenuList]
            [swiftui]
              [list]
              [list]
                [MenuCard]
                  [swiftui] "🌯"
                    [hstack]
                      [text] "Classic^Burrito"
                      [text] "A^flour^tortilla^stuffed^with^your^choice^of^protein,^rice,^black^beans,^cheese,^and^salsa."
                      [vstack]
                        [text] "$10.95"
  …
```

Corpus matches per screen, device (C) against FS snapshot (E), counted from the two sets of captures:

| screen | C: `sightmap device` | E: lidar snapshot |
|---|---|---|
| sign-in | GuestButton, SignInEmail, SignInSubmit | same |
| menu | CartButton, CategoryTab×6, MenuList, TabBarItem×3 | same, plus MenuCard×6 |
| orders | TabBarItem×3 | same |
| account | AccountSwitch×2, SpiceChoice×3, TabBarItem×3 | same |
| cart | CheckoutButton, TabBarItem×3 | same |

The one difference is `MenuCard`: FS sees the card ids (they are in the SDK's tags), the device tree never has them. Everything else the corpus names matches in both.

## Sign-in screen

### B: `sightmap device`

```
1 application "Burrito"
  2 text "🌯 Burrito Co."
  3 text "Sign in to order"
  4 textfield[identifier="signin.email"] value="Email"
  5 securetextfield[identifier="signin.password"] value="Password"
  6 button[identifier="signin.submit"] "Sign in" (disabled)
  7 button[identifier="signin.guest"] "Continue as guest"
```

### D: lidar snapshot, full lens

The password field is `excluded` by the SDK on purpose (secure text); it keeps no text and no id.

```
[root ]
  [application 0] selector=uiapplication
    [region] selector=scrollview
      [swiftui] selector=swiftui[method="padding"]
        [text] "🌯^Burrito^Co." selector=text
        [text] "Sign^in^to^order" selector=text
        [SignInEmail] selector=swiftui#signin.email
          [textbox] selector=textfield
            [textbox] selector=_uitextfieldroundedrectbackgroundviewneue
            [textbox] "Email" selector=uitextfieldlabel[label="Email"]
        [swiftui] selector=swiftui#signin.password
          [textbox] excluded bounds=356,222,311,30 selector=uitextfield
        [SignInSubmit] selector=swiftui#signin.submit
          [swiftui] selector=swiftui[method="buttonStyle"]
            [button] selector=button
              [swiftui] selector=swiftui
            [button] "Sign^in" selector=button
        [GuestButton] selector=swiftui#signin.guest
          [button] "Continue^as^guest" selector=button
```

## Account screen

### A: no identifiers

```
1 application "Burrito"
  2 heading "Account"
  4 text "Guest"
  5 text "Not signed in"
  6 text "0 points"
  7 heading "Preferences"
  8 switch "Pickup reminders" value="1"
  9 switch "Email receipts" value="0"
  10 text "Spice level"
  11 button "Mild"
  12 button "Medium" (selected)
  13 button "Hot"
  14 button "Delete account" (disabled)
  15 button "About"
  16 button "Rewards"
  17 button "Sign out"
  18 other "Tab Bar"
    19 tab[identifier="fork.knife"] "Menu" value="0"
    20 tab[identifier="list.bullet.rectangle"] "Orders" value="0"
    21 tab[identifier="person.crop.circle"] "Account" value="1" (selected)
```

### B: identifiers set

```
1 application "Burrito"
  2 heading "Account"
  4 text[identifier="account.name"] "Guest"
  5 text[identifier="account.email"] "Not signed in"
  6 text[identifier="account.points"] "0 points"
  7 heading "Preferences"
  8 switch[identifier="account.switch.pickupReminders"] "Pickup reminders" value="1"
  9 switch[identifier="account.switch.emailReceipts"] "Email receipts" value="0"
  10 text "Spice level"
  11 button[identifier="account.spice.mild"] "Mild"
  12 button[identifier="account.spice.medium"] "Medium" (selected)
  13 button[identifier="account.spice.hot"] "Hot"
  14 button[identifier="account.deleteAccount"] "Delete account" (disabled)
  15 button[identifier="account.about"] "About"
  16 button[identifier="account.rewards"] "Rewards"
  17 button[identifier="account.signOut"] "Sign out"
  18 other "Tab Bar"
    19 tab[identifier="tab.menu"] "Menu" value="0"
    20 tab[identifier="tab.orders"] "Orders" value="0"
    21 tab[identifier="tab.account"] "Account" value="1" (selected)
```

### D: lidar snapshot, around a toggle

The id is on a `swiftui` wrapper; the label text, the `toggle` and the `uiswitch` are below it.

```
          [list] selector=_uicollectionviewlistcellcontentview
            [section] "Preferences" selector=section
              [switch] selector=burrito.labeledswitch[package="Burrito"]
                [swiftui] "Pickup^reminders" selector=swiftui#account.switch.pickupReminders
                  [switch] "Pickup^reminders" selector=toggle
                    [switch] checked selector=uiswitch
                      [img] selector=uiimageview
          [list] selector=_uicollectionviewlistcellcontentview
            [section] "Preferences" selector=section
```

## State F: V2, no source change

This is the no-source-change path: instrument a built app and capture. SwiftUI carries no ids and no text. V2 also masks by default, which is why text shows as `*****` here; masking is a separate topic, and D and E are unmasked.

```
[root ]
  [application 0] selector=uiapplication
        [swiftui] masked selector=swiftui
          [swiftui] masked selector=swiftui
            [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
              [swiftui] masked selector=swiftui
  …
```

Identifiers anywhere in this FS tree: `AdditionalDimmingOverlay, fork.knife, list.bullet.rectangle.fill, menu.cart, person.crop.circle.fill, tab.account, tab.menu, tab.orders`. None of Burrito's SwiftUI ids (`menu.tab.*`, `menu.list`, `menu.card.*`) arrive. A corpus that selects on them matches nothing here.

## What this says about the path

**Without the SDK.** A user needs nothing in the app to get roles, labels, text and states (A). Setting identifiers (B) makes `#id` selectors work (C); the corpus then names controls and gives properties, and coverage reaches 100% on this screen. Two limits: identifiers must be on the elements the accessibility tree exposes (not containers), and with none set the only handles are role and label.

**Moving to the SDK.** Three speed bumps, in the order a user hits them:

1. *V2 (no source change)* gives structure and UIKit-backed controls only. SwiftUI ids and text do not arrive (F), so a corpus written for `sightmap device` does not carry over.
2. *V4* needs the app's sources transformed by the wrapper and linked against `FSSwiftUISelectors`. With stock V4 the device tree also *loses* the app's identifiers (the wrapper replaced `.accessibilityIdentifier`), which breaks the user's existing corpus before any capture is made. Our wrapper change fixes that.
3. *Even with V4*, lidar collapsed id-bearing wrappers and the SDK skipped SwiftUI text; with our changes both are fixed, but they are changes in code the user does not control (the SDK and lidar).

**What carries over unchanged.** A corpus of `#id` and `[id^=…]` selectors matched the same components on both trees on four of five screens (identical) and on the fifth (menu) FS had one extra match. Corpora that depend on a tag or role (`button#x`, `switch[...]`) would match on the device tree and not in FS, because the FS node carrying the id is a bare `swiftui` wrapper.

**Gaps that remain** (see yak `sightmap-423b`): masking not yet examined; UIKit Burrito, nested identifiers and other frameworks not yet covered; each of our three changes still needs review and tests before it could ship.
