# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`copafutbol` is a Go REST API (Echo + GORM + PostgreSQL) for running amateur football championships: tournaments, enrollment, payments, fixtures, live match events, standings, suspensions and audit logs. Module path `github.com/baldomerocho/copafutbol`. Single binary; the Angular frontend lives in a separate repo (`~/Projects/js/angular/copafutbol`, GitHub `baldomerocho/angular_copafutbol`).

The dev API is exposed to the internet through a cloudflared tunnel at **https://app-dev-clubfutbol.server.gt**, which points at whatever is serving `localhost:8022`. Keep `air` running there so the tunnel always serves current code. Cloudflare sits in front of it and rejects non-browser user agents with error 1010 — scripted clients must send a browser `User-Agent` (see `scripts/smoke.py`).

## Commands

```bash
air                                              # dev loop on :8022 — regenerates swagger, rebuilds, restarts
go run ./cmd/api                                 # run without hot reload (skips swagger regeneration)
go build -o ./tmp/main ./cmd/api/main.go         # build
swag init -g cmd/api/main.go --parseDependency   # regenerate docs/ after changing swagger annotations
gofmt -l . && go vet ./... && go test ./...      # what CI runs
go test ./internal/api/handlers -run TestFoo     # single test, once tests exist

# Development data
go run ./cmd/seed -admin                         # create/reset the administrator
go run ./cmd/seed -demo                          # load the example championship (only if the DB has no tournaments)
go run ./cmd/seed -reset -demo -force            # wipe competition data and reload it; users and settings survive

python3 scripts/smoke.py                         # end-to-end API check against localhost:8022
python3 scripts/smoke.py https://app-dev-clubfutbol.server.gt
```

`air`, `swag` and `golangci-lint` are installed in `~/go/bin`. Swagger UI is at `/swagger/index.html`; `/health` reports API and database status.

Config comes from `.env` via viper (`internal/config`), with defaults for every key so the app boots without it: `PORT`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`, `JWT_SECRET`, `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `SEED_DEMO`, `REDIS_URL`. `.env` is gitignored. A reachable PostgreSQL is required — `db.InitDB()` calls `log.Fatalf` on connection failure.

## Architecture

Startup order in `cmd/api/main.go` matters: `config.LoadConfig()` → `db.InitDB()` (AutoMigrate) → `db.Seed()` → `seeder.RunDemo()` → `notifications.Init()` → routes. The notification service reads its providers from the `settings` table at boot, so it must run after seeding.

```
cmd/api ─→ internal/api/routes.go ─→ internal/api/handlers/*  ─→ internal/db (global DB)
cmd/seed                                     ↕                 ─→ internal/models
                                      internal/mappers          ─→ internal/services/tournament
                                             ↕                  ─→ internal/services/notifications
                                      internal/api/dtos         ─→ internal/services/roster
                                                                ─→ internal/services/cache
                                                                ─→ internal/utils

internal/seeder ─→ db + services/tournament   (kept out of internal/db to avoid an import cycle)
```

Handlers hold the HTTP logic and query the package-level `db.DB` GORM handle directly — there is no repository layer. What *is* factored out is the competition engine: `internal/services/tournament` owns standings and fixture generation so the handlers and the demo seeder compute them the same way, and `internal/services/roster` owns who may be registered so the eligibility rules cannot drift between the API and the seeder.

### Club, entry, lineup — three layers, three questions

A **Club** is the institution. **ClubPlayer** is its books: the fifty-odd people it can draw on, and the layer that *persists*. A **Team** is the club's entry in one tournament in one division, and its roster (**TeamPlayer**) freezes there — which is what makes "who was in the squad three tournaments ago" answerable, and why a club can enter two tournaments at once as two entries from one pool. A **MatchLineup** is who actually played. A **Player** is a person, identified by `Document` (the DPI), a nullable unique so rows without one stay legal and a transfer is a roster change rather than a new record.

Entering a tournament copies from the pool (`ClubPoolHandler.CopyToTeam`) rather than retyping the squad. Shirt numbers belong to the entry, not the person: the same player can wear 10 in the league and 7 in the cup.

Everything is soft-deleted, so `db.Backfill()` rebuilds the unique indexes as Postgres **partial** indexes over live rows — otherwise deleting a club burns its name forever and taking a player off a squad locks their shirt number out of it permanently.

### Eligibility is a policy, not a switch

Squad rules are `EligibilityPolicy` values — `allowed`, `requires_approval`, `blocked` — because most of them are not prohibitions but decisions an organizer wants case by case. `Tournament.PolicyFor(rule)` reads them; an empty policy means allowed, never blocked.

`roster.Check` returns `Findings` rather than an error: blocked rules reject, `requires_approval` rules file a `RegistrationWaiver` and register the player with `Eligible = false`. They stay on the squad list and are refused by the lineup handler, so a delegate is never forced to resolve paperwork just to file a list.

Approving may charge. **The fee is copied onto the waiver when it is raised**, so editing the rate card later does not rewrite what a delegate was quoted. Whether approval frees the player immediately follows the tournament's own `AllowLatePayment` — the same rule that governs team enrollment, so money policy is configured once. A player is only freed when *every* waiver against them is settled.

### Money is per tournament

`Tournament.Currency` and `TournamentFee` (the rate card). **The fee code is the join**: a waiver looks up its charge by the rule's own name, `Payment.FeeCode` records the line it settles, and the delinquency report matches by code instead of guessing from the amount — which got it wrong whenever two lines cost the same. `MandatoryFees()` is what a team owes to enter; everything else is charged only when it applies.

**Never put a `default:` tag on a bool.** GORM reads a bool's zero value as unset and writes the column default instead, so `false` never reaches the database. That would have made every pending player eligible and every optional fee mandatory. Both were caught by the smoke test, not the compiler — as was a `Preload` naming a field that no longer existed, which fails the whole query at runtime.

### Pagination and cache

`?page` and `?per_page` are optional on every list endpoint: absent means the whole list, so a caller that never paged keeps working. Handlers wire them with the three helpers in `handlers/paging.go` (`pagingFrom` → `applyPaging` → `finishPaging`), and the page count lands in `BaseResponse.meta`.

**Paging a list means moving its search to the server too.** Once the browser holds one page, a client-side filter searches that page and quietly reports that nothing else matched — so every endpoint behind a screen with a search box takes `?search`, and where the box searches a column from another table (a team's club, a payment's team) the filter reaches through with a subquery.

**Aggregates over a paged list have to be computed by the API.** `/payments/summary` exists because summing the fifteen rows on screen would understate the money without looking wrong. Listing and summary share `paymentFilters` so the two can never describe different sets.

Frontend screens use `pages/shared/server-table.ts`. It holds the page state, debounces the search box and returns to page one on any filter change. Two rules it encodes: the `[lazy]` p-table's `onLazyLoad` is the *only* thing that loads data — a screen that also calls `load()` in `ngOnInit` fetches the first page twice — and deleting the last row of the last page steps back a page rather than leaving the table empty. The roster and the delinquency report stay client-side on purpose: both are bounded by the tournament's own limits.

`internal/services/cache` is a `Store` interface with two backends: an in-process map by default, Redis when `REDIS_URL` is set. `cache.Remember` wraps the expensive reads (standings), and `invalidateTournament` drops a tournament's whole key prefix whenever a result changes. Nothing requires Redis — it is a swap, not a dependency.

### The tournament is the configuration

Every rule that differs between a league, a cup and a hybrid lives on the `Tournament` row, not in code: points per result, the ordered tiebreaker chain, fair-play penalties, card thresholds and suspension lengths, squad limits, match day, kickoff hour, match duration, slot spacing and days between rounds. Adding a rule means adding a column plus a knob in the frontend's tournament form — never a branch on tournament name or type.

- `Tournament.TiebreakerList()` parses the comma-separated chain, falling back to `models.DefaultTiebreakers`.
- `Tournament.PointsFor(goalsFor, goalsAgainst)` is the single place that awards points.
- `Tournament.MatchDuration()` backs the field-overlap check.

### Response envelope

Every response — success or error — goes through `dtos.NewResponse[T](data, message, meta)`, producing `{"data": ..., "message": ..., "meta": ...}`. Errors use the nil-data form and an explicit HTTP status; there is no error-handling middleware:

```go
return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
```

GORM models are never serialized directly — `internal/mappers` converts model ⇄ DTO (`ToXModel` / `ToXResponse` / `ToXResponseList`). Handlers that need names the model does not carry (event team/player names, lineup player names) batch the lookups themselves rather than doing it per row; see `buildEventResponses` and `buildLineupResponses`.

### Auth and route groups

JWT HS256 signed with `JWTSecret`, 72h expiry, claims `{user_id, role}`. `middleware.JWTMiddleware` stores the raw `jwt.MapClaims` under context key `"user"`. **Read claims through the helpers in `internal/api/handlers/context.go`** (`currentUserID`, `currentRole`, `isManager`, `isStaffOrAdmin`) — a bare `c.Get("user").(jwt.MapClaims)` panics on any route not behind the middleware.

`routes.go` uses a `groupSet` helper so one capability can be mounted under several role prefixes at once. The frontend builds every URL as `/<role-prefix>/<resource>`, so an endpoint staff and admin may both call has to exist under both prefixes — registering it under `/admin` only is what used to produce silent 404s for staff.

| Prefix | Middleware | Notes |
|---|---|---|
| `/register`, `/login`, `/health` | none | registration always creates a `manager`, whatever the payload says |
| `/public/*` | none | tournaments, standings, matches, brackets, player stats, suspensions, settings |
| `/profile*` | JWT | any authenticated user |
| `/manager/*` | JWT + `RoleMiddleware(manager, staff, admin)` | `everyone` group set |
| `/staff/*` | JWT + `RoleMiddleware(staff, admin)` | `organizers` group set |
| `/admin/*` | JWT + `RoleMiddleware(admin)` | plus platform administration |

**Route-level roles are only half the check.** Handlers re-inspect the role to scope rows: `TeamHandler.scopeToOwnedTeams` narrows every team query to `manager_id = user_id` for managers, and `PaymentHandler` does the same for payments. When adding an endpoint managers can reach, reuse `scopeToOwnedTeams`/`loadOwnedTeam` rather than writing the branch again.

### Persistence and seeding

`db.InitDB()` AutoMigrates an explicit model list — **a new model is not migrated until it is added to that slice**. There are no migration files.

`db.Seed()` (in `internal/db`) is idempotent: platform settings, notification-provider placeholders, the Spanish catalogs, and a bootstrap administrator when no admin exists. `catalogs` is rewritten whenever its content differs from `catalogsJSON`, so **adding an enum constant in `models` means adding its Spanish label to `seeder.go`** — the frontend renders every enum from that payload and gets new values without a release.

`internal/seeder` holds the demo championship: 8 teams with squads, two groups, a generated calendar with the earlier matchdays already played (scores, cards, the suspensions those cards imply) and payments in mixed states. It refuses to run when a tournament already exists; `cmd/seed -reset` clears competition data first while leaving users and settings alone.

### Notifications

`internal/services/notifications` defines a `NotificationProvider` interface (`GetName`/`Send`/`Configure`). At boot each provider is enabled only if a `settings` row with its name exists and its metadata is neither `""` nor `"{}"`; `LoggerProvider` is always enabled. Calls go through `notifications.GlobalService.Notify(userID, message)`, which fans out and writes a `NotificationLog` row per attempt. Only `LoggerProvider` actually delivers today — `WhatsAppProvider` is a stub. User-facing copy is Spanish.

### Where the domain logic lives

- **Standings** — `internal/services/tournament/standings.go`. One calculator for the whole app: the public table, the dashboards and knockout seeding all call `tournament.Calculate` / `tournament.Tables`, so a ranking change cannot leave a caller behind. Points come from `Tournament.PointsFor`; ties break through the configured chain, including a real head-to-head comparison over the matches between the two teams; fair play subtracts the configured penalty per card.
- **Fixtures** — `internal/services/tournament/fixtures.go`. Circle-method round robin with a bye slot for odd counts, venues alternating per round, and the mirrored second half appended when `DoubleRound` is set. **Slots are handed out per matchday across every group at once** — scheduling each group independently puts two groups on the same field at the same hour.
- **Knockout** — `MatchHandler.GenerateKnockout` seeds from the group tables (every group's 1st, then every 2nd…) and pairs best against worst. Once a round is fully played it advances the winners instead of re-seeding from the groups. `KnockoutLegs = 2` lays out a return leg with the venues swapped, and `tieWinners` resolves ties on aggregate — reading a single leg would name the wrong winner. The final is always one match; `ThirdPlaceMatch` adds a match between the semi-final losers alongside it.
- **Live match** — `MatchEventHandler.Create` moves the scoreboard when the event is a goal, and applies the tournament's discipline rules: a red card suspends for `RedSuspensionGames`; yellows suspend on every full multiple of `YellowCardThreshold`. `MatchEventHandler.Delete` reverses both. Finishing a match (`MatchHandler.Update`) serves one game of every active suspension of the two teams involved.
- **Lineups** — `LineupHandler` refuses players who belong to another team or are serving a suspension. Managers may only set their own team's lineup.
- **Payments** — `PaymentHandler.Create` records everything as `pending`, but auto-rejects enrollment payments once `PaymentDeadline` has passed or `MaxTeams` is reached. Approving a `fine` payment sets `is_paid` on the linked `MatchEvent`. `TeamHandler.Enroll` requires `RegistrationOpen`, plus an approved enrollment payment and one approved payment per `ExtraPrice` unless `AllowLatePayment` is set.

## Conventions

- Handlers are stateless empty structs (`type XHandler struct{}`) instantiated in `RegisterRoutes`.
- Every handler method carries a swaggo doc block; `docs/` is **generated** — never hand-edit it. Run `swag init` (or just `air`) and commit the regenerated `docs/docs.go`, `swagger.json`, `swagger.yaml`. CI fails when `docs/` is stale. The frontend keeps a copy of `swagger.json` at its repo root; refresh it when the contract changes.
- The security definition in `main.go` is named `Bearer` to match the `@Security Bearer` annotations on the handlers — keep them aligned or the Swagger Authorize button stops attaching the header.
- Commit messages: Conventional Commits, English, sentence-case description. CI reads `[change major|minor|patch]` / `[skip version]` markers from the push commit to decide the release tag.
- Code, identifiers and comments in English; catalog labels and user-facing notification copy in Spanish.

## Testing

`internal/services/tournament` and the knockout resolver have unit tests that need no database — the ranking function was split into `Calculate` (reads the DB) and `CalculateFrom` (pure) precisely so the rules can be tested directly. `scripts/smoke.py` drives the whole product over HTTP: a tournament with custom points and tiebreakers, groups, a generated calendar, a live match with goals, cards and suspensions, the standings, and a full cup from group stage to two-legged semis, final and third-place match. Run it against a local API or the tunnel before shipping anything that touches the engine.

## Still open

- `MatchEvent.Minute` is not validated against the tournament's `MatchDurationMinutes`.
- A level tie is resolved by `Tournament.KnockoutTiebreakList()` (away goals, extra time, penalties, fair play, higher seed). When the chain resolves nothing, `tieWinners` still refuses to guess and returns an explanatory error rather than picking a side — the organizer has to record the shootout.
- Handler coverage is thin: two unit tests plus `scripts/smoke.py`, which is where most of the behaviour is actually pinned.
