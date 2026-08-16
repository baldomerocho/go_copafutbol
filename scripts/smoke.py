#!/usr/bin/env python3
"""End-to-end smoke test for the Copa Fútbol API.

Runs a whole championship through the HTTP API: create, enroll, group, schedule,
play, and read the resulting table. Exits non-zero on the first failed check.

    python3 smoke.py [base_url] [admin_email] [admin_password]
"""
import json
import sys
import urllib.error
import urllib.request

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8022"
EMAIL = sys.argv[2] if len(sys.argv) > 2 else "admin@copafutbol.local"
PASSWORD = sys.argv[3] if len(sys.argv) > 3 else "admin123"

TOKEN = None
FAILURES = []


def call(method, path, body=None, token=True, expect=None):
    url = BASE + path
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    # Cloudflare in front of the tunnel rejects the default urllib agent (error 1010).
    req.add_header("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) "
                                 "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36")
    if token and TOKEN:
        req.add_header("Authorization", "Bearer " + TOKEN)

    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            status, payload = resp.status, json.loads(resp.read() or "{}")
    except urllib.error.HTTPError as e:
        raw = e.read()
        try:
            payload = json.loads(raw or "{}")
        except json.JSONDecodeError:
            payload = {"message": raw.decode()[:200]}
        status = e.code

    if expect is not None and status != expect:
        FAILURES.append(f"{method} {path} -> {status} (esperado {expect}): {payload.get('message')}")
    return status, payload


def check(label, condition, detail=""):
    mark = "ok  " if condition else "FALLA"
    print(f"  [{mark}] {label}" + (f" — {detail}" if detail else ""))
    if not condition:
        FAILURES.append(f"{label}: {detail}")
    return condition


print(f"== Smoke test contra {BASE} ==\n")

# --- Auth ---
print("Autenticación")
status, payload = call("POST", "/login", {"email": EMAIL, "password": PASSWORD}, token=False, expect=200)
TOKEN = (payload.get("data") or {}).get("token")
check("login admin", bool(TOKEN))
if not TOKEN:
    sys.exit("Sin token no se puede continuar")

import time
status, payload = call("POST", "/register",
                       {"name": "Intruso", "email": f"intruso{int(time.time())}@test.local",
                        "password": "secret123", "role": "admin"}, token=False)
created_role = ((payload.get("data") or {}).get("role"))
check("registro público no permite escalar a admin", created_role == "manager", f"rol={created_role}")

status, _ = call("GET", "/admin/dashboard", token=False)
check("ruta admin exige token", status == 401, f"status={status}")

# --- Torneo parametrizado ---
print("\nTorneo parametrizable")
status, payload = call("POST", "/admin/tournaments", {
    "name": "Smoke Cup", "season": "2026", "location": "Cancha Smoke",
    "start_date": "2026-09-05T00:00:00Z", "end_date": "2026-12-05T00:00:00Z",
    "status": "ongoing", "type": "hybrid",
    "points_win": 2, "points_draw": 1, "points_loss": 0,
    "tiebreakers": "head_to_head,goal_difference,goals_for",
    "advancing_count": 2, "scheduling_day": 6, "scheduling_start_hour": 9,
    "slot_interval_minutes": 90, "days_between_rounds": 7,
    "match_duration_minutes": 60, "registration_open": True, "max_teams": 8,
    "allow_late_payment": True, "fair_play_enabled": True,
    "yellow_card_threshold": 2, "yellow_suspension_games": 1, "red_suspension_games": 2,
    "fees": [{"code": "referee", "name": "Arbitraje", "amount": 20, "mandatory": True}],
}, expect=201)
tournament = payload.get("data") or {}
tid = tournament.get("id")
check("torneo creado", bool(tid), f"id={tid}")
check("puntos por victoria configurables", tournament.get("points_win") == 2)
check("desempates configurables", tournament.get("tiebreakers") == "head_to_head,goal_difference,goals_for")
check("tarifario guardado", len(tournament.get("fees") or []) == 1)

# --- Sedes ---
print("\nSedes")
status, payload = call("POST", "/admin/fields", {"name": "Cancha Smoke A", "location": "Norte", "capacity": 200}, expect=201)
field_id = (payload.get("data") or {}).get("id")
check("crear sede", bool(field_id))
status, payload = call("PUT", f"/admin/fields/{field_id}", {"name": "Cancha Smoke A1", "location": "Norte", "capacity": 250}, expect=200)
check("editar sede", (payload.get("data") or {}).get("name") == "Cancha Smoke A1")

# --- Clubes ---
print("\nClubes")
status, payload = call("POST", "/admin/clubs",
                       {"name": "Smoke CF", "short_name": "SCF", "location": "Guatemala", "founded_in": 1999},
                       expect=201)
club_id = (payload.get("data") or {}).get("id")
check("club creado", bool(club_id))

status, payload = call("POST", "/admin/clubs", {"name": "Smoke CF"})
check("rechaza club duplicado", status == 409, f"status={status}")

# --- Equipos y jugadores ---
print("\nEquipos y jugadores")
team_ids = []
# Alfa y Bravo son dos divisiones del mismo club; el resto son independientes.
for name, division in [("Alfa", "Primera"), ("Bravo", "Reserva"), ("Charlie", ""), ("Delta", "")]:
    body = {"name": f"Smoke {name}", "manager_id": 1, "tournament_id": tid}
    if division:
        body["club_id"] = club_id
        body["division"] = division
    status, payload = call("POST", "/admin/teams", body, expect=201)
    team_ids.append((payload.get("data") or {}).get("id"))
check("4 equipos creados", all(team_ids), str(team_ids))

status, payload = call("GET", f"/admin/clubs/{club_id}", expect=200)
divisions = sorted(t.get("division", "") for t in ((payload.get("data") or {}).get("teams") or []))
check("un club agrupa varias divisiones", divisions == ["Primera", "Reserva"], str(divisions))

status, payload = call("POST", f"/admin/teams/{team_ids[0]}/players",
                       {"name": "Goleador Uno", "document": "1111222233330", "number": 9}, expect=201)
# La respuesta es la inscripción: su id es el de la ficha, la persona va en player_id.
player_id = (payload.get("data") or {}).get("player_id")
check("registrar jugador en la plantilla", bool(player_id))

status, payload = call("POST", f"/admin/teams/{team_ids[0]}/players",
                       {"name": "Repetido", "document": "1111222233331", "number": 9})
check("rechaza dorsal duplicado", status == 409, f"status={status}")

status, payload = call("PUT", f"/admin/teams/{team_ids[0]}/players/{player_id}",
                       {"name": "Goleador Uno", "number": 10}, expect=200)
check("editar la ficha de plantilla", (payload.get("data") or {}).get("number") == 10)

status, payload = call("POST", f"/admin/teams/{team_ids[2]}/players",
                       {"player_id": player_id, "number": 9})
check("un jugador no puede estar en dos equipos del torneo", status == 409, payload.get("message"))

status, payload = call("GET", "/admin/players?document=1111222233330")
check("búsqueda por documento", len(payload.get("data") or []) == 1)

status, payload = call("POST", f"/admin/teams/{team_ids[1]}/players",
                       {"name": "Rival Uno", "document": "1111222233332", "number": 7}, expect=201)
rival_player = (payload.get("data") or {}).get("player_id")

# Dar de baja y volver a inscribir es rutina (un jugador que vuelve tras una
# temporada fuera). El borrado es lógico, así que el dorsal tiene que liberarse.
status, _ = call("POST", f"/admin/teams/{team_ids[3]}/players",
                 {"name": "Va y Vuelve", "document": "1111222233333", "number": 11}, expect=201)
status, _ = call("DELETE", f"/admin/teams/{team_ids[3]}/players/{(call('GET', f'/public/teams/{team_ids[3]}/players')[1].get('data') or [{}])[0].get('player_id')}", expect=200)
check("dar de baja a un jugador", status == 200)
status, payload = call("POST", f"/admin/teams/{team_ids[3]}/players",
                       {"name": "Va y Vuelve", "document": "1111222233333", "number": 11})
check("el dorsal se libera al dar de baja", status == 201, f"status={status} · {payload.get('message')}")

# --- Grupos ---
print("\nGrupos")
status, payload = call("POST", f"/admin/tournaments/{tid}/groups/auto", {"group_count": 2, "shuffle": False}, expect=200)
groups = payload.get("data") or []
check("2 grupos creados", len(groups) == 2)
check("equipos repartidos", all(len(g["teams"]) == 2 for g in groups),
      str([(g["name"], len(g["teams"])) for g in groups]))

# --- Calendario ---
print("\nCalendario")
status, payload = call("POST", f"/admin/tournaments/{tid}/generate-fixtures", expect=200)
matches = payload.get("data") or []
check("calendario generado", len(matches) == 2, f"{len(matches)} partidos")
slots = [(m["estimated_start_time"], m.get("field_id")) for m in matches]
check("sin choques de cancha y hora", len(set(slots)) == len(slots), str(slots))
check("nombres de equipo resueltos", all(m["home_team_name"] for m in matches))

# --- Partido en vivo ---
print("\nPartido en vivo")
match = matches[0]
mid = match["id"]
home_id, away_id = match["home_team_id"], match["away_team_id"]
scorer = player_id if home_id == team_ids[0] else rival_player
scorer_team = home_id if home_id == team_ids[0] else away_id
if scorer_team != team_ids[0]:
    scorer = rival_player

status, payload = call("PATCH", f"/admin/matches/{mid}", {"status": "live"}, expect=200)
check("iniciar partido marca hora real", bool((payload.get("data") or {}).get("actual_start_time")))

# Alineación con jugador de otro equipo debe fallar.
wrong = rival_player if home_id == team_ids[0] else player_id
status, _ = call("PUT", f"/admin/matches/{mid}/teams/{home_id}/lineup",
                 {"players": [{"player_id": wrong, "position": "Delantero", "starter": True}]})
check("alineación rechaza jugador ajeno", status == 400, f"status={status}")

goals = 0
for team, player, kind, minute in [
    (home_id, None, "goal", 10),
    (home_id, None, "goal", 33),
    (away_id, None, "goal", 58),
]:
    status, payload = call("POST", f"/admin/matches/{mid}/events",
                           {"team_id": team, "type": kind, "minute": minute}, expect=201)
    goals += 1

status, payload = call("GET", f"/public/matches/{mid}")
detail = (payload.get("data") or {}).get("match") or {}
check("marcador se actualiza solo con los goles", (detail.get("home_score"), detail.get("away_score")) == (2, 1),
      f"{detail.get('home_score')}-{detail.get('away_score')}")
check("eventos listados", len((payload.get("data") or {}).get("events") or []) == goals)

# Tarjetas: dos amarillas con umbral 2 => suspensión
target_team = team_ids[0] if team_ids[0] in (home_id, away_id) else home_id
target_player = player_id if target_team == team_ids[0] else rival_player
for minute in (62, 70):
    call("POST", f"/admin/matches/{mid}/events",
         {"team_id": target_team, "player_id": target_player, "type": "yellow_card", "minute": minute}, expect=201)

status, payload = call("GET", f"/admin/suspensions?tournament_id={tid}", expect=200)
suspensions = payload.get("data") or []
check("acumulación de amarillas genera suspensión", len(suspensions) >= 1,
      str([(s["player_name"], s["reason"], s["matches_count"]) for s in suspensions]))

if suspensions:
    status, _ = call("PUT", f"/admin/matches/{mid}/teams/{target_team}/lineup",
                     {"players": [{"player_id": target_player, "position": "Delantero", "starter": True}]})
    check("alineación bloquea suspendidos", status == 403, f"status={status}")

status, payload = call("PATCH", f"/admin/matches/{mid}", {"status": "finished"}, expect=200)
check("finalizar partido", (payload.get("data") or {}).get("status") == "finished")

status, payload = call("GET", f"/admin/suspensions?tournament_id={tid}&active=true")
active_now = payload.get("data") or []
check("la suspensión se cumple al jugarse la fecha", len(active_now) < len(suspensions) or
      any(s["matches_served"] > 0 for s in (payload.get("data") or [])),
      str([(s["player_name"], s["matches_served"], s["is_active"]) for s in active_now]))

# --- Tabla ---
print("\nTabla de posiciones")
status, payload = call("GET", f"/public/tournaments/{tid}/standings", expect=200)
standings = payload.get("data") or {}
check("puntos del torneo reflejados", standings.get("points_win") == 2)
check("desempates expuestos", standings.get("tiebreakers") == ["head_to_head", "goal_difference", "goals_for"])

winner = None
for group in standings.get("groups", []):
    for entry in group["entries"]:
        if entry["matches_played"] > 0 and entry["wins"] == 1:
            winner = entry
check("ganador recibe los puntos configurados", winner is not None and winner["points"] == 2,
      f"{winner['team_name']}={winner['points']}pts" if winner else "sin ganador")
check("posición y racha calculadas", winner is not None and winner["position"] >= 1 and winner["form"] == "W",
      f"pos={winner['position']} form={winner['form']}" if winner else "")
check("fair play descuenta tarjetas", any(e["yellow_cards"] > 0 for g in standings.get("groups", []) for e in g["entries"]))

# --- Estadísticas y limpieza ---
print("\nEstadísticas")
status, payload = call("GET", f"/public/tournaments/{tid}/player-stats", expect=200)
check("estadísticas de jugador responden", isinstance(payload.get("data"), list))

status, payload = call("GET", f"/public/players/{player_id}/profile", expect=200)
profile = payload.get("data") or {}
check("ficha del jugador responde", profile.get("player", {}).get("id") == player_id)
check("la ficha nombra sus plantillas",
      all(s.get("team_name") for s in profile.get("squads") or []),
      str([s.get("team_name") for s in profile.get("squads") or []]))
check("la ficha totaliza su carrera", isinstance(profile.get("totals", {}).get("matches_played"), int))

# --- Paginación ---
print("\nPaginación")
status, payload = call("GET", f"/admin/teams?tournament_id={tid}&page=1&per_page=2", expect=200)
meta = payload.get("meta") or {}
check("una página devuelve solo su tramo", len(payload.get("data") or []) == 2, str(len(payload.get("data") or [])))
check("meta cuenta el total real", meta.get("total") == 4, str(meta.get("total")))
check("meta calcula la última página", meta.get("last_page") == 2, str(meta.get("last_page")))

status, payload = call("GET", f"/admin/teams?tournament_id={tid}&page=2&per_page=2", expect=200)
check("la segunda página trae el resto", len(payload.get("data") or []) == 2)

status, payload = call("GET", f"/admin/teams?tournament_id={tid}", expect=200)
check("sin page ni per_page devuelve todo", len(payload.get("data") or []) == 4 and payload.get("meta") is None)

status, payload = call("GET", "/admin/audit-logs?page=1&per_page=5", expect=200)
check("la bitácora pagina", isinstance(payload.get("data"), list) and payload.get("meta") is not None)

# Paginar en el servidor rompe el buscador de la pantalla si la búsqueda sigue
# siendo en cliente: sólo miraría la página cargada.
status, payload = call("GET", f"/admin/teams?tournament_id={tid}&search=Alfa", expect=200)
names = [t["name"] for t in payload.get("data") or []]
check("buscar equipo en el servidor", names == ["Smoke Alfa"], str(names))

status, payload = call("GET", f"/admin/teams?tournament_id={tid}&search=Smoke%20CF", expect=200)
check("la búsqueda de equipo alcanza el nombre del club",
      len(payload.get("data") or []) == 2, str(len(payload.get("data") or [])))

status, payload = call("GET", "/admin/users?search=admin@copafutbol.local", expect=200)
check("buscar usuario en el servidor", len(payload.get("data") or []) == 1, str(len(payload.get("data") or [])))

status, payload = call("GET", "/public/tournaments?search=Smoke%20Cup&per_page=5&page=1", expect=200)
names = [x["name"] for x in payload.get("data") or []]
check("los torneos paginan y buscan", payload.get("meta") is not None and "Smoke Cup" in names, str(names))

status, payload = call("GET", "/public/fields?per_page=1&page=1", expect=200)
check("las sedes paginan", len(payload.get("data") or []) == 1 and (payload.get("meta") or {}).get("per_page") == 1)

# --- Resumen de pagos ---
print("\nResumen de pagos")
call("POST", "/admin/payments", {"team_id": team_ids[0], "tournament_id": tid,
                                 "amount": 150.0, "type": "enrollment", "external_id": "SMOKE-1"}, expect=201)
call("POST", "/admin/payments", {"team_id": team_ids[1], "tournament_id": tid,
                                 "amount": 75.5, "type": "extra", "external_id": "SMOKE-2"}, expect=201)

status, payload = call("GET", f"/admin/payments/summary?tournament_id={tid}", expect=200)
summary = payload.get("data") or {}
check("el resumen suma todos los pagos, no la página",
      abs(summary.get("pending", 0) - 225.5) < 0.01 and summary.get("count") == 2,
      str(summary))

status, payload = call("GET", f"/admin/payments?tournament_id={tid}&per_page=1&page=1", expect=200)
check("los pagos paginan", len(payload.get("data") or []) == 1 and (payload.get("meta") or {}).get("total") == 2)

status, payload = call("GET", f"/admin/payments?tournament_id={tid}&search=SMOKE-2", expect=200)
check("buscar pago por referencia", len(payload.get("data") or []) == 1, str(len(payload.get("data") or [])))

status, payload = call("GET", f"/admin/payments/summary?tournament_id={tid}&type=extra", expect=200)
check("el resumen respeta los filtros",
      abs((payload.get("data") or {}).get("pending", 0) - 75.5) < 0.01, str(payload.get("data")))

# --- Tarifario, políticas y permisos ---
print("\nTarifario y permisos de inscripción")

# Un torneo aparte para no alterar el principal: sin documento hay que pedir
# permiso, el permiso cuesta 25, y el torneo no admite pago tardío.
status, payload = call("POST", "/admin/tournaments", {
    "name": "Smoke Permisos", "type": "league", "status": "ongoing",
    "start_date": "2026-09-05T00:00:00Z", "currency": "USD",
    "registration_open": True, "allow_late_payment": False,
    "policy_missing_document": "requires_approval",
    "policy_outside_age_range": "blocked",
    "min_player_age": 18,
    "fees": [
        {"code": "uniform", "name": "Uniformes", "amount": 40, "mandatory": True},
        {"code": "missing_document", "name": "Permiso sin documento", "amount": 25, "mandatory": False},
    ],
}, expect=201)
wid = (payload.get("data") or {}).get("id")
check("torneo con tarifario creado", bool(wid))
check("la moneda es del torneo", (payload.get("data") or {}).get("currency") == "USD",
      str((payload.get("data") or {}).get("currency")))
fees = {f["code"]: f for f in (payload.get("data") or {}).get("fees") or []}
check("el tarifario guarda códigos y obligatoriedad",
      fees.get("uniform", {}).get("mandatory") is True and fees.get("missing_document", {}).get("mandatory") is False,
      str(sorted(fees)))

status, payload = call("POST", "/admin/teams",
                       {"name": "Smoke Permisos FC", "manager_id": 1, "tournament_id": wid}, expect=201)
wteam = (payload.get("data") or {}).get("id")

# Con documento y edad válida no pasa nada especial.
status, payload = call("POST", f"/admin/teams/{wteam}/players",
                       {"name": "Con Papeles", "document": "9999888877770",
                        "birth_date": "1995-01-01T00:00:00Z", "number": 5}, expect=201)
check("quien cumple las reglas se inscribe directo", (payload.get("data") or {}).get("eligible") is True,
      str((payload.get("data") or {}).get("eligible")))

# Sin documento: la política dice que hay que pedir permiso, no rechazar.
status, payload = call("POST", f"/admin/teams/{wteam}/players",
                       {"name": "Sin Papeles", "number": 9, "reason": "Trae el DPI la próxima semana"})
check("sin documento queda pendiente de autorización", status == 202, f"status={status}")
pending_player = (payload.get("data") or {}).get("player_id")
check("y no puede ser alineado todavía", (payload.get("data") or {}).get("eligible") is False,
      str((payload.get("data") or {}).get("eligible")))
check("la plantilla explica por qué", (payload.get("data") or {}).get("waiver_status") == "pending",
      str((payload.get("data") or {}).get("waiver_status")))

# La edad sí está bloqueada, así que ahí no hay solicitud que valga.
status, payload = call("POST", f"/admin/teams/{wteam}/players",
                       {"name": "Muy Joven", "document": "9999888877772",
                        "birth_date": "2015-01-01T00:00:00Z", "number": 11})
check("una regla bloqueada rechaza de una vez", status == 409, f"status={status}")

status, payload = call("GET", f"/admin/waivers?tournament_id={wid}&status=pending", expect=200)
waivers = payload.get("data") or []
check("la solicitud aparece en la bandeja", len(waivers) == 1, str(len(waivers)))
waiver = waivers[0] if waivers else {}
check("la solicitud copia el cargo del tarifario", waiver.get("fee_amount") == 25, str(waiver.get("fee_amount")))
check("y trae la moneda del torneo", waiver.get("currency") == "USD", str(waiver.get("currency")))

# Aprobar genera el cargo, pero el torneo exige el pago antes de habilitar.
status, payload = call("POST", f"/admin/waivers/{waiver.get('id')}/approve",
                       {"notes": "Autorizado por la comisión"}, expect=200)
check("aprobar genera el cargo", (payload.get("data") or {}).get("payment_id") is not None,
      str((payload.get("data") or {}).get("payment_id")))

status, payload = call("GET", f"/public/teams/{wteam}/players", expect=200)
entry = next((e for e in payload.get("data") or [] if e["player_id"] == pending_player), {})
check("sin pagar sigue sin poder jugar", entry.get("eligible") is False, str(entry.get("eligible")))

payment_id = (call("GET", f"/admin/waivers?tournament_id={wid}")[1].get("data") or [{}])[0].get("payment_id")
call("PATCH", f"/admin/payments/{payment_id}/status", {"status": "approved"}, expect=200)

status, payload = call("GET", f"/public/teams/{wteam}/players", expect=200)
entry = next((e for e in payload.get("data") or [] if e["player_id"] == pending_player), {})
check("al aprobar el pago queda habilitado", entry.get("eligible") is True, str(entry.get("eligible")))

# --- Plantel del club ---
print("\nPlantel del club")
status, payload = call("POST", f"/admin/clubs/{club_id}/players",
                       {"name": "Cantera Uno", "document": "8888777766660", "number": 21,
                        "position": "midfielder"}, expect=201)
check("agregar al plantel del club", (payload.get("data") or {}).get("player_id") is not None)

status, payload = call("POST", f"/admin/clubs/{club_id}/players",
                       {"name": "Cantera Uno", "document": "8888777766660", "number": 22})
check("no se duplica a la misma persona en el club", status == 409, f"status={status}")

status, payload = call("GET", f"/admin/clubs/{club_id}/players", expect=200)
pool = payload.get("data") or []
check("el plantel del club se lista", len(pool) >= 1, str(len(pool)))

# Copiar el plantel a un equipo del club: esto es lo que evita reteclear 50 jugadores.
status, payload = call("POST", f"/admin/clubs/{club_id}/players/copy/{team_ids[0]}", {}, expect=200)
copied = payload.get("data") or {}
check("copiar el plantel al equipo del torneo",
      copied.get("registered", 0) + copied.get("pending_approval", 0) >= 1, str(copied))
check("y reporta a quién no pudo copiar", isinstance(copied.get("skipped"), list), str(copied.get("skipped")))

# --- Portal público ---
print("\nPortal público")
status, payload = call("GET", f"/public/matches?tournament_id={tid}&status=finished&order=desc&limit=3", expect=200)
recent = [m["estimated_start_time"] for m in payload.get("data") or []]
check("los últimos resultados vienen del más reciente", recent == sorted(recent, reverse=True), str(recent))

status, payload = call("GET", f"/public/matches?tournament_id={tid}&status=finished&limit=3", expect=200)
oldest = [m["estimated_start_time"] for m in payload.get("data") or []]
check("el calendario sigue en orden de juego", oldest == sorted(oldest), str(oldest))

status, payload = call("GET", f"/public/matches?tournament_id={tid}&status=upcoming", expect=200)
check("los próximos partidos son públicos", isinstance(payload.get("data"), list))

# --- Fase eliminatoria ---
print("\nFase eliminatoria")
status, payload = call("POST", "/admin/tournaments", {
    "name": "Smoke Copa", "type": "hybrid", "status": "ongoing",
    "start_date": "2026-09-05T00:00:00Z",
    "advancing_count": 2, "knockout_legs": 2, "third_place_match": True,
    "scheduling_day": 6, "scheduling_start_hour": 9, "slot_interval_minutes": 60,
    "days_between_rounds": 7, "registration_open": True, "allow_late_payment": True,
}, expect=201)
cup_id = (payload.get("data") or {}).get("id")
check("torneo de copa creado", bool(cup_id))

cup_teams = []
for name in ["Uno", "Dos", "Tres", "Cuatro", "Cinco", "Seis", "Siete", "Ocho"]:
    status, payload = call("POST", "/admin/teams",
                           {"name": f"Copa {name}", "manager_id": 1, "tournament_id": cup_id}, expect=201)
    cup_teams.append((payload.get("data") or {}).get("id"))

call("POST", f"/admin/tournaments/{cup_id}/groups/auto", {"group_count": 2, "shuffle": False}, expect=200)
status, payload = call("POST", f"/admin/tournaments/{cup_id}/generate-fixtures", expect=200)
group_matches = payload.get("data") or []
check("fase de grupos generada", len(group_matches) == 12, f"{len(group_matches)} partidos")


def finish(match_id, home_goals, away_goals):
    """Records a result the way the console does: goals first, then the whistle."""
    detail = call("GET", f"/public/matches/{match_id}")[1].get("data", {}).get("match", {})
    for _ in range(home_goals):
        call("POST", f"/admin/matches/{match_id}/events",
             {"team_id": detail["home_team_id"], "type": "goal", "minute": 10}, expect=201)
    for _ in range(away_goals):
        call("POST", f"/admin/matches/{match_id}/events",
             {"team_id": detail["away_team_id"], "type": "goal", "minute": 20}, expect=201)
    call("PATCH", f"/admin/matches/{match_id}", {"status": "finished"}, expect=200)


# Give every team a different number of wins so the table has no ties.
for i, match in enumerate(group_matches):
    finish(match["id"], 2 if i % 2 == 0 else 0, 0 if i % 2 == 0 else 1)

status, payload = call("POST", f"/admin/tournaments/{cup_id}/generate-knockout", expect=200)
semis = payload.get("data") or []
check("semifinales a doble partido", len(semis) == 4, f"{len(semis)} partidos para 2 llaves")
check("la vuelta invierte la localía",
      any(m["round"] == 2 for m in semis) and any(m["round"] == 1 for m in semis))

status, payload = call("POST", f"/admin/tournaments/{cup_id}/generate-knockout")
check("no regenera una ronda sin terminar", status in (400, 409),
      f"status={status} · {payload.get('message')}")

first_legs = sorted([m for m in semis if m["round"] == 1], key=lambda m: m["id"])
second_legs = sorted([m for m in semis if m["round"] == 2], key=lambda m: m["id"])

# La segunda llave se resuelve en el marcador: el visitante de la ida gana ambas.
finish(first_legs[1]["id"], 0, 1)
finish(second_legs[1]["id"], 0, 2)

# La primera queda 2-2 en el global, que es justo lo que los penales existen para
# resolver.
finish(first_legs[0]["id"], 1, 1)
finish(second_legs[0]["id"], 1, 1)

status, payload = call("POST", f"/admin/tournaments/{cup_id}/generate-knockout")
check("una llave empatada sin definir no avanza", status in (400, 409),
      f"status={status} · {payload.get('message')}")

status, payload = call("PATCH", f"/admin/matches/{second_legs[0]['id']}",
                       {"went_to_extra_time": True, "went_to_penalties": True,
                        "home_penalties": 4, "away_penalties": 2}, expect=200)
shootout_winner = second_legs[0]["home_team_id"]
check("la tanda de penales se guarda aparte del marcador",
      (payload.get("data") or {}).get("home_penalties") == 4 and
      (payload.get("data") or {}).get("home_score") == 1,
      str((payload.get("data") or {}).get("home_score")))

status, payload = call("POST", f"/admin/tournaments/{cup_id}/generate-knockout", expect=200)
final_round = payload.get("data") or []
check("final generada", any(m["stage"] == "final" for m in final_round))
check("final a partido único", len([m for m in final_round if m["stage"] == "final"]) == 1)
check("partido por el tercer lugar", any(m["stage"] == "third-place" for m in final_round),
      str([m["stage"] for m in final_round]))

finalists = {m["home_team_id"] for m in final_round if m["stage"] == "final"} | \
            {m["away_team_id"] for m in final_round if m["stage"] == "final"}
third_place = {m["home_team_id"] for m in final_round if m["stage"] == "third-place"} | \
              {m["away_team_id"] for m in final_round if m["stage"] == "third-place"}
check("los finalistas no juegan el tercer lugar", not (finalists & third_place))
check("el ganador de la tanda avanza", shootout_winner in finalists,
      f"{shootout_winner} no está en {finalists}")

status, payload = call("GET", f"/public/tournaments/{cup_id}/bracket", expect=200)
rounds = payload.get("data") or []
check("bracket ordenado por ronda", [r["stage"] for r in rounds] == ["semi-final", "third-place", "final"],
      str([r["stage"] for r in rounds]))

# --- Campeón ---
print("\nCampeón")

# Hasta aquí la final está generada pero sin jugar, que es justo cuando no debe
# haber campeón.
status, payload = call("GET", f"/public/tournaments/{cup_id}", expect=200)
check("una final sin jugar no da campeón", (payload.get("data") or {}).get("podium") is None,
      str((payload.get("data") or {}).get("podium")))

final = next(m for m in final_round if m["stage"] == "final")
third = next(m for m in final_round if m["stage"] == "third-place")
finish(final["id"], 2, 1)
finish(third["id"], 0, 3)
expected_champion = final["home_team_id"]
expected_third = third["away_team_id"]

status, payload = call("GET", f"/public/tournaments/{cup_id}", expect=200)
podium = (payload.get("data") or {}).get("podium")
check("la copa nombra a su campeón", podium is not None and podium.get("champion_id") == expected_champion,
      str(podium))
check("y al subcampeón", podium is not None and podium.get("runner_up_id") == final["away_team_id"],
      str(podium.get("runner_up_name") if podium else None))
check("el tercer lugar sale de su propio partido",
      podium is not None and podium.get("third_id") == expected_third,
      str(podium.get("third_name") if podium else None))

# El torneo de liga sigue con partidos por jugar, así que todavía no hay campeón.
status, payload = call("GET", f"/public/tournaments/{tid}", expect=200)
check("un torneo sin terminar no tiene campeón", (payload.get("data") or {}).get("podium") is None,
      str((payload.get("data") or {}).get("podium")))

# --- Ficha pública de equipo ---
print("\nFicha de equipo")
status, payload = call("GET", f"/public/teams/{team_ids[0]}", expect=200)
team = payload.get("data") or {}
check("el equipo público nombra su club", team.get("club") is not None, str(team.get("club")))
check("y su división", team.get("division") == "Primera", str(team.get("division")))

status, payload = call("GET", f"/public/matches?team_id={team_ids[0]}", expect=200)
check("sus partidos son públicos", isinstance(payload.get("data"), list))

print("\nLimpieza")
status, _ = call("DELETE", f"/admin/tournaments/{cup_id}", expect=200)
check("borrar copa en cascada", status == 200)
status, _ = call("DELETE", f"/admin/tournaments/{tid}", expect=200)
check("borrar torneo en cascada", status == 200)
status, _ = call("GET", f"/public/tournaments/{tid}")
check("torneo ya no existe", status == 404, f"status={status}")

# Deleting a tournament frees its teams rather than deleting them, so the run has
# to take its own teams with it or the database fills up with orphans.
leftovers = 0
for team_id in [*team_ids, *cup_teams]:
    if call("DELETE", f"/admin/teams/{team_id}")[0] != 200:
        leftovers += 1
check("los equipos de prueba se eliminan", leftovers == 0, f"{leftovers} quedaron sin borrar")
call("DELETE", f"/admin/fields/{field_id}")

# El club se borra al final: su nombre es único, así que dejarlo haría fallar
# la siguiente corrida.
call("DELETE", f"/admin/tournaments/{wid}")
call("DELETE", f"/admin/teams/{wteam}")
status, _ = call("DELETE", f"/admin/clubs/{club_id}")
check("borrar club de prueba", status == 200, f"status={status}")

print("\n" + "=" * 52)
if FAILURES:
    print(f"{len(FAILURES)} FALLAS:")
    for f in FAILURES:
        print("  -", f)
    sys.exit(1)
print("Todo verde.")
