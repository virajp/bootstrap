# Report of U5 — android and swift

The sources are at `stackgen-v9.0.0`, below `plugins/stackgen/stacks/`. A
result is one of: `kept` (lines kept as a rule of the owner in the skill named),
`pointer` (the docs give it; a Context7 id and the docs URL replace it), or
`NO SKILL`. The skills that the generator wrote in `linter`, `95octane/backend`
and `95octane/devops` have no android, compose, swift or swiftui skill, so there
is no `CANDIDATE:` line.

## framework/android → skill `android`

| Source                                       | Result                                                                                                                               |
| -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `framework/android/pack.yaml`                | pointer (metadata only)                                                                                                              |
| `framework/android/conventions.md`           | kept: AGP by alias, no Kotlin Android plugin, SDK levels in the build files, lint gate and baseline, R8, managed device `e2e`        |
| `skills/android/SKILL.md`                    | pointer (an index of the references)                                                                                                 |
| `references/build-configuration.md`          | kept: unused `buildFeatures` off, debug and release only, environment is a `buildConfigField`, pipeline sets `versionCode`           |
| `references/manifest.md`                     | pointer                                                                                                                              |
| `references/lint.md`                         | kept: `warningsAsErrors`, `abortOnError`, one root `lint.xml` with reasons, the baseline only becomes smaller                        |
| `references/r8.md`                           | kept: minify and shrink on release, one class per keep rule, `consumer-rules.pro`, a library does not minify                         |
| `references/emulator-and-managed-devices.md` | kept: `ANDROID_HOME` from mise, no Android Studio SDK, `<level>.0` from API 37, `COMPILE_SDK` and `EMULATOR_IMAGE`; rest pointer     |
| `references/library-modules.md`              | kept (conventions.md): AAR only when needed, own `namespace`, no `targetSdk`, `resourcePrefix`, credentials from the environment     |
| `references/ui-tests.md`                     | kept: a local fake server, never the backend; the flags `--connected`, `--variant` and `--device` are now the env values of the task |
| `references/form-factors.md`                 | pointer; the module per form factor is kept in the `compose` conventions                                                             |
| `references/baseline-profiles.md`            | pointer                                                                                                                              |
| `references/dynamic-features.md`             | pointer                                                                                                                              |
| `references/instant-apps.md`                 | kept: do not use Play Instant                                                                                                        |
| `bundles/android-library.md`                 | kept (conventions.md): AAR versus JVM module; rest is the stack choice, now `repo/packs.toml`                                        |

## app-framework/compose → skill `compose` (`[tools.android] skills = ["compose"]`)

| Source                                          | Result                                                                                                                                      |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `app-framework/compose/pack.yaml`               | pointer (metadata only)                                                                                                                     |
| `app-framework/compose/conventions.md`          | kept: Compose and Material 3 only, `:app` owns the graph, ViewModel with StateFlow, Hilt, Navigation, Room; goldens dropped (D12)           |
| `skills/compose/SKILL.md`                       | pointer (an index of the references)                                                                                                        |
| `skills/ux-gate/SKILL.md`                       | dropped: not in the scope of U5 (plan, "Facts", U5 row)                                                                                     |
| `references/pick-and-trade.md`                  | pointer (a stack choice)                                                                                                                    |
| `references/project-layout.md`                  | kept: `src/<set>/kotlin/`, feature modules do not depend on each other, commit Room schemas, no `local.properties`                          |
| `references/standards-and-architecture.md`      | kept: one ViewModel per screen, one StateFlow, effects as state, no `Context` or `AndroidViewModel`, Route and Screen, injected dispatchers |
| `references/state-management.md`                | pointer                                                                                                                                     |
| `references/ui-composition.md`                  | kept: theme roles, no literals, string and plurals resources; rest pointer                                                                  |
| `references/accessibility.md`                   | pointer                                                                                                                                     |
| `references/navigation.md`                      | kept: type-safe routes with ids, features get lambdas; rest pointer                                                                         |
| `references/data-and-networking.md`             | kept: repository only, Room source of truth, DataStore, WorkManager, kotlinx.serialization with `ignoreUnknownKeys`                         |
| `references/platform-interop.md`                | kept: a View only as a recorded exception at one place; rest pointer                                                                        |
| `references/build-and-variants.md`              | kept: KSP not kapt, no secret in `BuildConfig`; rest is in the `android` skill or pointer                                                   |
| `references/previews.md`                        | kept: previews and tests call the stateless screen; rest pointer                                                                            |
| `references/testing.md`                         | kept: fakes not mocks, few emulator tests; goldens dropped (D12)                                                                            |
| `references/performance.md`                     | pointer                                                                                                                                     |
| `references/glance-widgets.md`                  | pointer                                                                                                                                     |
| `references/platforms/phone-and-tablet.md`      | kept (conventions.md): one app, window size class; rest pointer                                                                             |
| `references/platforms/wear-os.md`               | kept (conventions.md): its own app module; rest pointer                                                                                     |
| `references/platforms/android-tv.md`            | kept (conventions.md): its own app module; rest pointer                                                                                     |
| `references/platforms/android-auto.md`          | kept (conventions.md): Car App Library, only beside the phone app; rest pointer                                                             |
| `references/integrations/hilt.md`               | kept: KSP, dispatcher qualifiers, `hiltViewModel()` only in the route; rest pointer                                                         |
| `references/integrations/room.md`               | kept: test each migration, never `fallbackToDestructiveMigration`; rest pointer                                                             |
| `references/integrations/navigation-compose.md` | pointer                                                                                                                                     |
| `references/integrations/datastore.md`          | kept: DataStore, not `SharedPreferences`; rest pointer                                                                                      |
| `references/integrations/workmanager.md`        | kept: WorkManager retries a sync; rest pointer                                                                                              |
| `references/integrations/paging.md`             | pointer                                                                                                                                     |
| `references/integrations/image-handling.md`     | kept (conventions.md): Coil; rest pointer                                                                                                   |
| `references/integrations/firebase-*.md` (6)     | kept: one app-owned interface for each SDK, no secret in a log or an event; rest pointer                                                    |
| `references/integrations/revenuecat.md`         | kept: one app-owned interface (billing); rest pointer                                                                                       |
| `references/integrations/credential-manager.md` | pointer                                                                                                                                     |
| `references/integrations/camerax.md`            | pointer                                                                                                                                     |
| `references/integrations/maps-and-location.md`  | pointer                                                                                                                                     |
| `references/integrations/webview.md`            | pointer                                                                                                                                     |
| `references/integrations/webrtc.md`             | pointer                                                                                                                                     |
| `references/integrations/in-app-updates.md`     | pointer                                                                                                                                     |
| `bundles/kotlin-compose.md`                     | kept (conventions.md): `auto` only beside `mobile`; rest is the stack choice                                                                |

## app-framework/swiftui → skill `swiftui` (`[tools.swift] skills = ["swiftui"]`)

| Source                                      | Result                                                                                                                             |
| ------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `app-framework/swiftui/pack.yaml`           | pointer (metadata only)                                                                                                            |
| `app-framework/swiftui/conventions.md`      | kept: one committed `.xcodeproj` made by a person, edit `project.pbxproj` only when needed, `XCODE_VERSION`; goldens dropped (D12) |
| `skills/swiftui/SKILL.md`                   | pointer (an index of the references)                                                                                               |
| `skills/ux-gate/SKILL.md`                   | dropped: "without `ux-gate`" (plan, "Facts", U5 row)                                                                               |
| `references/pick-and-trade.md`              | pointer (a stack choice)                                                                                                           |
| `references/project-layout.md`              | kept: commit all but `xcuserdata/`, shared schemes, synchronized folders                                                           |
| `references/standards-and-architecture.md`  | kept: `@MainActor` `@Observable` models, `task` modifier, clients, swift-dependencies, no feature imports a feature                |
| `references/state-management.md`            | kept: Observation for new state, one owner with `@State`; rest pointer                                                             |
| `references/ui-composition.md`              | kept: tokens in core, no literals, subview structs, String Catalogs; rest pointer                                                  |
| `references/navigation.md`                  | kept: routes with ids, the model owns the path, one router; rest pointer                                                           |
| `references/data-and-networking.md`         | kept: SwiftData with a versioned schema, secrets in the keychain; rest pointer                                                     |
| `references/platform-interop.md`            | kept: one wrapper for each UIKit or AppKit type; rest pointer                                                                      |
| `references/build-and-signing.md`           | kept: Debug and Release with `.xcconfig`, flavor as a build setting, signing secrets, CI sets the build number                     |
| `references/testing.md`                     | kept: model tests with overrides, XCUITest by identifier for journeys only; goldens dropped (D12)                                  |
| `references/performance.md`                 | pointer                                                                                                                            |
| `references/platforms/ios-ipados.md`        | pointer                                                                                                                            |
| `references/platforms/macos.md`             | pointer                                                                                                                            |
| `references/platforms/carplay.md`           | kept (conventions.md): a scene of the iOS app; rest pointer                                                                        |
| `references/platforms/watchos.md`           | pointer                                                                                                                            |
| `references/platforms/tvos.md`              | pointer                                                                                                                            |
| `references/platforms/visionos.md`          | pointer                                                                                                                            |
| `references/integrations/image-handling.md` | kept (conventions.md): Nuke; rest pointer                                                                                          |
| `references/integrations/*.md` (other 15)   | pointer                                                                                                                            |
| `bundles/swift-swiftui.md`                  | kept (conventions.md): one project for all surfaces, CarPlay only beside iOS; rest is the stack choice                             |

## The skill `swift` of today (cut)

| Source                                     | Result                                                                                      |
| ------------------------------------------ | ------------------------------------------------------------------------------------------- |
| `repo/tools/swift/.../swift/SKILL.md.tmpl` | kept, each line a choice of the owner; the last line names the tasks and the documentation  |
| `repo/tools/swift/.../conventions.md`      | the lines that repeat `SKILL.md` removed; the bootstrap tasks kept; Context7 pointers added |
| `bundles/swift-package.md`                 | pointer (the stack choice); its rules are already in the `swift` skill                      |
