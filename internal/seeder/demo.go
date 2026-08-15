// Package seeder fills a development database with a complete, coherent example
// championship so every screen has something real to render. It is skipped unless
// SEED_DEMO is set, and it refuses to run when a tournament already exists.
package seeder

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	tsvc "github.com/baldomerocho/copafutbol/internal/services/tournament"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const demoPassword = "demo1234"

// teamRoster pairs a club with the squad it starts with.
type teamRoster struct {
	name    string
	manager string
	players []string
}

// The demo is built for a Guatemalan league, so the clubs, the people and the
// venues are the ones a local organizer recognises on sight. Familiar data is
// read as a working system; generic data is read as a mock-up.
var demoRosters = []teamRoster{
	{"Comunicaciones", "Byron Estuardo Girón", []string{
		"Amílcar Xicará", "Selvin Chocoj", "Wílmer Tzoc", "Estuardo Caal", "Otoniel Batz",
		"Rigoberto Pop", "Elder Xol", "Marvin Sicán", "Efraín Quiej", "Aroldo Ajanel", "Filiberto Puac"}},
	{"Municipal", "Marvin Aroldo Sagastume", []string{
		"Domingo Chalí", "Nicolás Yol", "Gregorio Súchite", "Santiago Cuc", "Baldomero Us",
		"Eulalio Ixcoy", "Feliciano Cuxil", "Anastasio Mó", "Bernardino Coc", "Crisanto Chub", "Doroteo Tzul"}},
	{"Xelajú MC", "Edgar Amílcar Monzón", []string{
		"Wilson Barrientos", "Yefri Villagrán", "Kevin Orellana", "Brayan Recinos", "Elmer Ovalle",
		"Denilson Mejía", "Jonathan Escobar", "Alexander Aguilar", "Gerson Cabrera", "Jefferson Estrada", "Óscar Chávez"}},
	{"Antigua GFC", "Silvia Marisol Ixchop", []string{
		"Braulio Morales", "Cándido López", "Eleazar García", "Fidencio Pérez", "Genaro Hernández",
		"Heriberto González", "Ignacio Ramírez", "Jacinto Castillo", "Leonel De León", "Mauricio Chacón", "Norberto Girón"}},
	{"Cobán Imperial", "Rosa Elena Caal", []string{
		"Pablo Ical", "Quirino Choc", "Ramiro Maquín", "Saúl Bol", "Tomás Cucul",
		"Ubaldo Tut", "Valerio Che", "Wenceslao Rax", "Ximeno Cac", "Yovani Teni", "Zoilo Macz"}},
	{"Deportivo Malacateco", "Juan Carlos Velásquez", []string{
		"Abelardo Fuentes", "Benedicto Ramos", "Ceferino Álvarez", "Dagoberto Ruano", "Everardo Solís",
		"Fabián Guzmán", "Gilberto Marroquín", "Hermelindo Paz", "Isidro Zamora", "Joaquín Herrera", "Lisandro Mazariegos"}},
	{"Deportivo Guastatoya", "Patricia Elizabeth Alvarado", []string{
		"Melvin Sandoval", "Nery Contreras", "Obdulio Salguero", "Prudencio Aceituno", "Raúl Interiano",
		"Sergio Cordón", "Timoteo Agustín", "Ulises Portillo", "Vinicio Franco", "Walfre Argueta", "Yeison Palencia"}},
	{"Deportivo Mixco", "Mario Rolando Ochoa", []string{
		"Aníbal Suchité", "Bayron Chinchilla", "Cornelio Tobar", "Delfino Ramírez", "Emiliano Batres",
		"Faustino Colindres", "Gumercindo Lima", "Higinio Reyes", "Ismael Barrios", "Jeremías Coyoy", "Klever Guarcax"}},
}

var demoFields = []models.Field{
	{Name: "Cancha La Pedrera", Location: "Zona 6, Ciudad de Guatemala", Capacity: 1200},
	{Name: "Complejo Erick Barrondo", Location: "Zona 5, Ciudad de Guatemala", Capacity: 600},
	{Name: "Campo El Trébol", Location: "Mixco", Capacity: 400},
}

// RunDemo seeds the example championship when SEED_DEMO is enabled.
func RunDemo() {
	if !config.AppConfig.SeedDemo {
		return
	}

	var existing int64
	db.DB.Model(&models.Tournament{}).Count(&existing)
	if existing > 0 {
		log.Println("Demo seed skipped: the database already has tournaments.")
		return
	}

	log.Println("Seeding demo championship...")
	// A fixed source keeps reruns reproducible.
	rng := rand.New(rand.NewSource(20260814))

	staff := ensureUser("Operador de Torneo", "staff@copafutbol.local", models.RoleStaff)
	fields := ensureFields()
	tournament := createTournament()
	teams := createTeams(tournament, rng)
	groups := createGroups(tournament, teams)

	tournament.Groups = groups
	tournament.Teams = teams

	matches := tsvc.BuildFixtures(tournament, fields)
	if len(matches) == 0 {
		log.Println("Demo seed: no fixtures could be generated.")
		return
	}
	if err := db.DB.Create(&matches).Error; err != nil {
		log.Printf("Demo seed: could not save fixtures: %v", err)
		return
	}

	playEarlyRounds(tournament, matches, rng)
	createPayments(tournament, teams, rng)
	createClubPools(teams)
	createPendingWaiver(tournament, teams)

	log.Printf("Demo championship ready: %q, %d teams, %d matches.", tournament.Name, len(teams), len(matches))
	log.Printf("Sign in as staff: %s / %s", staff.Email, demoPassword)
	log.Printf("Sign in as a manager: %s / %s", managerEmail(demoRosters[0].manager), demoPassword)
}

func ensureUser(name, email string, role models.UserRole) models.User {
	var user models.User
	if err := db.DB.Where("email = ?", email).First(&user).Error; err == nil {
		return user
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	user = models.User{Name: name, Email: email, Password: string(hashed), Role: role}
	db.DB.Create(&user)
	return user
}

// accentFolding maps the accented letters used in the demo names to plain ASCII,
// so generated addresses stay typeable.
var accentFolding = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'Á': 'a', 'É': 'e', 'Í': 'i', 'Ó': 'o', 'Ú': 'u', 'Ü': 'u', 'Ñ': 'n',
}

func managerEmail(name string) string {
	var slug strings.Builder
	for _, r := range name {
		if folded, ok := accentFolding[r]; ok {
			r = folded
		}
		switch {
		case r >= 'A' && r <= 'Z':
			slug.WriteRune(r + 32)
		case r >= 'a' && r <= 'z':
			slug.WriteRune(r)
		case r == ' ':
			slug.WriteRune('.')
		}
	}
	return slug.String() + "@copafutbol.local"
}

func ensureFields() []models.Field {
	var fields []models.Field
	db.DB.Find(&fields)
	if len(fields) > 0 {
		return fields
	}

	fields = make([]models.Field, len(demoFields))
	copy(fields, demoFields)
	db.DB.Create(&fields)
	return fields
}

func createTournament() models.Tournament {
	// Start recently enough that the first matchdays are already played while the
	// last one is still ahead, so every screen has both results and fixtures.
	start := time.Now().AddDate(0, 0, -10)
	for start.Weekday() != time.Saturday {
		start = start.AddDate(0, 0, -1)
	}
	deadline := start.AddDate(0, 0, -7)

	tournament := models.Tournament{
		Name:        "Copa Chapina Apertura",
		Season:      fmt.Sprintf("%d", time.Now().Year()),
		Description: "Torneo de fútbol amateur con fase de grupos y eliminación directa.",
		Location:    "Ciudad de Guatemala",
		StartDate:   start,
		EndDate:     start.AddDate(0, 3, 0),
		Status:      models.TournamentOngoing,
		Type:        models.TypeHybrid,

		DoubleRound:     false,
		AdvancingCount:  2,
		KnockoutLegs:    1,
		ThirdPlaceMatch: true,

		PointsWin:   3,
		PointsDraw:  1,
		PointsLoss:  0,
		Tiebreakers: "goal_difference,goals_for,head_to_head,fair_play",

		FairPlayEnabled:       true,
		FairPlayYellowPenalty: 1,
		FairPlayRedPenalty:    3,
		YellowCardThreshold:   3,
		YellowSuspensionGames: 1,
		RedSuspensionGames:    1,

		MinPlayersPerTeam: 7,
		MaxPlayersPerTeam: 20,

		SchedulingDay:        int(time.Saturday),
		SchedulingStartHour:  9,
		MatchDurationMinutes: 90,
		SlotIntervalMinutes:  120,
		DaysBetweenRounds:    7,

		RegistrationOpen: false,
		EnrollmentPrice:  1200,
		MaxTeams:         16,
		AllowLatePayment: false,
		PaymentDeadline:  &deadline,
		Currency:         "GTQ",
		Fees: []models.TournamentFee{
			{Code: "uniform", Name: "Juego de uniformes", Amount: 350, Mandatory: true},
			{Code: "referee", Name: "Arbitraje", Amount: 250, Mandatory: true},
			// Charged only when the organizer authorises the rule of the same name.
			{Code: models.RuleOtherActiveTournament, Name: "Permiso por doble torneo", Amount: 150, Mandatory: false},
			{Code: models.RuleMissingDocument, Name: "Permiso sin documento", Amount: 100, Mandatory: false},
		},
		PolicyOtherTeamSameTournament: models.PolicyBlocked,
		PolicyOtherActiveTournament:   models.PolicyRequiresApproval,
		PolicyMissingDocument:         models.PolicyRequiresApproval,
		PolicyOutsideAgeRange:         models.PolicyBlocked,
	}

	db.DB.Create(&tournament)
	return tournament
}

// createTeams gives each club a first division enrolled in the tournament, plus a
// reserve squad that stays unenrolled — so the demo shows a club fielding more
// than one team, which is what the model is for.
func createTeams(tournament models.Tournament, rng *rand.Rand) []models.Team {
	teams := make([]models.Team, 0, len(demoRosters))
	positions := []string{"goalkeeper", "defender", "defender", "defender", "midfielder",
		"midfielder", "midfielder", "forward", "forward", "forward", "midfielder"}

	for _, squad := range demoRosters {
		manager := ensureUser(squad.manager, managerEmail(squad.manager), models.RoleManager)

		club := models.Club{
			Name:      squad.name,
			ShortName: initials(squad.name),
			Location:  "Complejo Deportivo Municipal",
			FoundedIn: 1980 + rng.Intn(40),
			ManagerID: manager.ID,
		}
		db.DB.Create(&club)

		team := models.Team{
			ClubID:       &club.ID,
			Name:         squad.name + " Primera",
			Division:     "Primera",
			ManagerID:    manager.ID,
			TournamentID: &tournament.ID,
		}
		db.DB.Create(&team)

		// A reserve squad with no tournament, to show a club with two divisions.
		reserve := models.Team{
			ClubID:    &club.ID,
			Name:      squad.name + " Reserva",
			Division:  "Reserva",
			ManagerID: manager.ID,
		}
		db.DB.Create(&reserve)

		numbers := rng.Perm(30)
		entries := make([]models.TeamPlayer, len(squad.players))
		for i, name := range squad.players {
			player := models.Player{
				Name:      name,
				Document:  documentFor(rng),
				BirthDate: birthDate(rng),
				Position:  positions[i%len(positions)],
			}
			db.DB.Create(&player)

			entries[i] = models.TeamPlayer{
				TeamID:    team.ID,
				PlayerID:  player.ID,
				Number:    numbers[i] + 1,
				Position:  player.Position,
				IsCaptain: i == 0,
				Active:    true,
				Eligible:  true,
			}
			entries[i].Player = player
		}
		db.DB.Create(&entries)

		team.Roster = entries
		team.Club = &club
		teams = append(teams, team)
	}

	return teams
}

// initials builds a short club code from its name: "Deportivo Central" -> "DC".
func initials(name string) string {
	var out strings.Builder
	for _, word := range strings.Fields(name) {
		r := []rune(word)
		if len(r) > 0 {
			out.WriteString(strings.ToUpper(string(r[0])))
		}
	}
	return out.String()
}

// documentFor invents a Guatemalan-shaped 13-digit national ID.
func documentFor(rng *rand.Rand) *string {
	doc := fmt.Sprintf("%04d%05d%04d", rng.Intn(9000)+1000, rng.Intn(90000)+10000, rng.Intn(9000)+1000)
	return &doc
}

// birthDate spreads players between 18 and 38 years old.
func birthDate(rng *rand.Rand) *time.Time {
	years := 18 + rng.Intn(21)
	born := time.Now().AddDate(-years, -rng.Intn(12), -rng.Intn(28))
	return &born
}

func createGroups(tournament models.Tournament, teams []models.Team) []models.TournamentGroup {
	const groupCount = 2
	groups := make([]models.TournamentGroup, groupCount)

	for i := range groups {
		groups[i] = models.TournamentGroup{
			TournamentID: tournament.ID,
			Name:         fmt.Sprintf("Grupo %c", 'A'+i),
		}
		db.DB.Create(&groups[i])
	}

	// Snake distribution, the same rule the auto-assign endpoint uses.
	buckets := make([][]models.Team, groupCount)
	for i, team := range teams {
		round, slot := i/groupCount, i%groupCount
		if round%2 == 1 {
			slot = groupCount - 1 - slot
		}
		buckets[slot] = append(buckets[slot], team)
	}

	for i := range groups {
		db.DB.Model(&groups[i]).Association("Teams").Replace(buckets[i])
		groups[i].Teams = buckets[i]
	}

	return groups
}

// playEarlyRounds finishes every match whose kickoff is already in the past,
// inventing plausible scores and the cards that go with them.
func playEarlyRounds(tournament models.Tournament, matches []models.Match, rng *rand.Rand) {
	now := time.Now()

	for i := range matches {
		match := &matches[i]
		if match.EstimatedStartTime.After(now) {
			continue
		}

		homeGoals := weightedGoals(rng)
		awayGoals := weightedGoals(rng)

		err := db.DB.Transaction(func(tx *gorm.DB) error {
			// A played match has a team sheet; without one nobody has any
			// appearances and every per-match average reads as zero.
			if err := fieldLineups(tx, match, rng); err != nil {
				return err
			}

			events := buildMatchEvents(tx, match, homeGoals, awayGoals, rng)
			if len(events) > 0 {
				if err := tx.Create(&events).Error; err != nil {
					return err
				}
			}

			match.HomeScore = homeGoals
			match.AwayScore = awayGoals
			match.Status = models.MatchFinished
			kickoff := match.EstimatedStartTime
			match.ActualStartTime = &kickoff
			return tx.Save(match).Error
		})
		if err != nil {
			log.Printf("Demo seed: could not play match %d: %v", match.ID, err)
			continue
		}

		applyDemoSuspensions(tournament, *match)
	}
}

// fieldLineups puts both squads on the team sheet: the first eight registered
// players start and the rest sit on the bench.
func fieldLineups(tx *gorm.DB, match *models.Match, rng *rand.Rand) error {
	const starters = 8

	for _, teamID := range []uint{match.HomeTeamID, match.AwayTeamID} {
		var entries []models.TeamPlayer
		tx.Where("team_id = ?", teamID).Order("number asc").Find(&entries)
		if len(entries) == 0 {
			continue
		}

		// Rotate who starts so appearances are not always the same eight names.
		rng.Shuffle(len(entries), func(i, j int) { entries[i], entries[j] = entries[j], entries[i] })

		lineups := make([]models.MatchLineup, len(entries))
		for i, entry := range entries {
			lineups[i] = models.MatchLineup{
				MatchID:  match.ID,
				TeamID:   teamID,
				PlayerID: entry.PlayerID,
				Position: entry.Position,
				Starter:  i < starters,
			}
		}
		if err := tx.Create(&lineups).Error; err != nil {
			return err
		}
	}
	return nil
}

// weightedGoals produces a realistic scoreline rather than a uniform one.
func weightedGoals(rng *rand.Rand) int {
	switch n := rng.Intn(100); {
	case n < 22:
		return 0
	case n < 52:
		return 1
	case n < 76:
		return 2
	case n < 90:
		return 3
	case n < 97:
		return 4
	default:
		return 5
	}
}

func buildMatchEvents(tx *gorm.DB, match *models.Match, homeGoals, awayGoals int, rng *rand.Rand) []models.MatchEvent {
	var events []models.MatchEvent

	for _, side := range []struct {
		teamID uint
		goals  int
	}{{match.HomeTeamID, homeGoals}, {match.AwayTeamID, awayGoals}} {
		var players []models.Player
		tx.Joins("JOIN team_players tp ON tp.player_id = players.id AND tp.deleted_at IS NULL").
			Where("tp.team_id = ?", side.teamID).Find(&players)
		if len(players) == 0 {
			continue
		}

		for range side.goals {
			scorer := players[rng.Intn(len(players))]
			events = append(events, models.MatchEvent{
				MatchID:     match.ID,
				TeamID:      side.teamID,
				PlayerID:    &scorer.ID,
				Type:        models.EventGoal,
				Minute:      rng.Intn(90) + 1,
				Description: "Gol de " + scorer.Name,
			})
		}

		// Roughly two yellows and an occasional red per match.
		for range rng.Intn(3) {
			booked := players[rng.Intn(len(players))]
			events = append(events, models.MatchEvent{
				MatchID:     match.ID,
				TeamID:      side.teamID,
				PlayerID:    &booked.ID,
				Type:        models.EventYellowCard,
				Minute:      rng.Intn(90) + 1,
				Description: "Juego brusco",
			})
		}
		if rng.Intn(10) == 0 {
			sent := players[rng.Intn(len(players))]
			events = append(events, models.MatchEvent{
				MatchID:     match.ID,
				TeamID:      side.teamID,
				PlayerID:    &sent.ID,
				Type:        models.EventRedCard,
				Minute:      rng.Intn(90) + 1,
				Description: "Doble amonestación",
				FineAmount:  75,
			})
		}
	}

	return events
}

// applyDemoSuspensions mirrors the discipline rules the API applies live, so the
// seeded data is consistent with what the running app would have produced.
func applyDemoSuspensions(tournament models.Tournament, match models.Match) {
	var reds []models.MatchEvent
	db.DB.Where("match_id = ? AND type = ?", match.ID, models.EventRedCard).Find(&reds)

	for _, event := range reds {
		if event.PlayerID == nil {
			continue
		}
		db.DB.Create(&models.Suspension{
			PlayerID:     *event.PlayerID,
			MatchEventID: event.ID,
			TournamentID: tournament.ID,
			Reason:       "Tarjeta roja",
			MatchesCount: tournament.RedSuspensionGames,
			IsActive:     true,
		})
	}

	var yellows []models.MatchEvent
	db.DB.Where("match_id = ? AND type = ?", match.ID, models.EventYellowCard).Find(&yellows)

	for _, event := range yellows {
		if event.PlayerID == nil {
			continue
		}
		var total int64
		db.DB.Model(&models.MatchEvent{}).
			Joins("join matches on matches.id = match_events.match_id").
			Where("matches.tournament_id = ? AND match_events.player_id = ? AND match_events.type = ?",
				tournament.ID, *event.PlayerID, models.EventYellowCard).
			Count(&total)

		if tournament.YellowCardThreshold > 0 && int(total)%tournament.YellowCardThreshold == 0 {
			db.DB.Create(&models.Suspension{
				PlayerID:     *event.PlayerID,
				MatchEventID: event.ID,
				TournamentID: tournament.ID,
				Reason:       fmt.Sprintf("Acumulación de %d tarjetas amarillas", total),
				MatchesCount: tournament.YellowSuspensionGames,
				IsActive:     true,
			})
		}
	}
}

// createPayments gives the finance screens a realistic mix: most teams paid up,
// a couple still pending, one rejected.
// createClubPools fills each club's books from the squads it fielded. This is what
// a club looks like between competitions: the people stay, the entries come and go.
func createClubPools(teams []models.Team) {
	seen := map[string]bool{}
	pool := []models.ClubPlayer{}

	for _, team := range teams {
		if team.ClubID == nil {
			continue
		}
		var roster []models.TeamPlayer
		db.DB.Where("team_id = ?", team.ID).Find(&roster)

		for _, entry := range roster {
			key := fmt.Sprintf("%d-%d", *team.ClubID, entry.PlayerID)
			if seen[key] {
				continue
			}
			seen[key] = true
			pool = append(pool, models.ClubPlayer{
				ClubID:   *team.ClubID,
				PlayerID: entry.PlayerID,
				Position: entry.Position,
				Number:   entry.Number,
				Active:   true,
			})
		}
	}

	if len(pool) > 0 {
		if err := db.DB.Create(&pool).Error; err != nil {
			log.Printf("Demo seed: could not build club squads: %v", err)
		}
	}
}

// createPendingWaiver leaves one authorisation waiting, so the organizer's inbox
// has something real in it rather than an empty state nobody can evaluate.
func createPendingWaiver(tournament models.Tournament, teams []models.Team) {
	if len(teams) == 0 {
		return
	}
	team := teams[0]

	// Someone with no document on file: the rule the demo tournament leaves to the
	// organizer's judgement.
	player := models.Player{Name: "Aroldo Chuquiej", Position: "midfielder"}
	if err := db.DB.Create(&player).Error; err != nil {
		return
	}

	entry := models.TeamPlayer{
		TeamID:   team.ID,
		PlayerID: player.ID,
		Number:   77,
		Position: player.Position,
		Active:   true,
		Eligible: false,
	}
	if err := db.DB.Create(&entry).Error; err != nil {
		return
	}

	amount, _ := tournament.FeeFor(models.RuleMissingDocument)
	db.DB.Create(&models.RegistrationWaiver{
		TournamentID: tournament.ID,
		TeamID:       team.ID,
		PlayerID:     player.ID,
		Rule:         models.RuleMissingDocument,
		Detail:       player.Name + " no tiene documento registrado",
		Reason:       "Entrega el DPI la próxima semana",
		Status:       models.WaiverPending,
		FeeAmount:    amount,
	})
}

func createPayments(tournament models.Tournament, teams []models.Team, rng *rand.Rand) {
	var payments []models.Payment

	for i, team := range teams {
		status := models.PaymentApproved
		switch {
		case i == len(teams)-1:
			status = models.PaymentRejected
		case i >= len(teams)-3:
			status = models.PaymentPending
		}

		payments = append(payments, models.Payment{
			ManagerID:    team.ManagerID,
			TeamID:       team.ID,
			TournamentID: tournament.ID,
			Amount:       tournament.EnrollmentPrice,
			ExternalID:   fmt.Sprintf("INS-%04d", rng.Intn(9000)+1000),
			Status:       status,
			Type:         models.PaymentTypeEnrollment,
		})

		if status != models.PaymentApproved {
			continue
		}
		for _, extra := range tournament.MandatoryFees() {
			payments = append(payments, models.Payment{
				ManagerID:    team.ManagerID,
				TeamID:       team.ID,
				TournamentID: tournament.ID,
				Amount:       extra.Amount,
				ExternalID:   fmt.Sprintf("EXT-%04d", rng.Intn(9000)+1000),
				Status:       models.PaymentApproved,
				Type:         models.PaymentTypeExtra,
			})
		}
	}

	// Unpaid fines from the red cards already shown.
	var fines []models.MatchEvent
	db.DB.Joins("join matches on matches.id = match_events.match_id").
		Where("matches.tournament_id = ? AND match_events.fine_amount > 0", tournament.ID).
		Find(&fines)

	for _, fine := range fines {
		var team models.Team
		if db.DB.First(&team, fine.TeamID).Error != nil {
			continue
		}
		eventID := fine.ID
		payments = append(payments, models.Payment{
			ManagerID:    team.ManagerID,
			TeamID:       team.ID,
			TournamentID: tournament.ID,
			MatchEventID: &eventID,
			Amount:       fine.FineAmount,
			ExternalID:   fmt.Sprintf("MUL-%04d", rng.Intn(9000)+1000),
			Status:       models.PaymentPending,
			Type:         models.PaymentTypeFine,
		})
	}

	if len(payments) > 0 {
		db.DB.Create(&payments)
	}
}
