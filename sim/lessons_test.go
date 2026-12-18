package sim

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

func TestTheFirstRunOpensWithTheTutorialSegmentsInPlaceOfTheWarmUp(t *testing.T) {
	c := content.Default()
	for seed := uint64(1); seed <= 5; seed++ {
		warm, err := Route(c, seed)
		if err != nil {
			t.Fatal(err)
		}
		first, err := RouteFor(c, seed, true)
		if err != nil {
			t.Fatal(err)
		}
		if warm[0].Kind != RoomStart || warm[0].Layout != c.Layouts[content.LayoutHub] {
			t.Fatalf("seed %d sets out from %v, want the starting place", seed, warm[0].Kind)
		}
		if first[0].Kind != RoomLevel || first[0].Zone != 0 {
			t.Fatalf("seed %d opens with %v, want the coast's level", seed, first[0].Kind)
		}
		var lessons, rest []string
		for i, s := range first[0].Level.Segments {
			switch {
			case s.Lesson != nil:
				if i != len(lessons)+1 {
					t.Fatalf("seed %d teaches %s in segment %d, want the tutorial straight past the entrance", seed, s.Lesson.ID, i)
				}
				lessons = append(lessons, s.Lesson.ID)
			default:
				rest = append(rest, s.Chunk)
			}
		}
		if !slices.Equal(lessons, []string{"move", "dodge", "skill"}) {
			t.Errorf("the tutorial teaches %v, want move, dodge and skill in turn", lessons)
		}
		var warmChunks []string
		for _, s := range warm[1].Level.Segments {
			warmChunks = append(warmChunks, s.Chunk)
		}
		if !slices.Equal(rest, warmChunks) || len(first[0].Level.Groups) != len(warm[1].Level.Groups) || len(first[0].Level.Places) != len(warm[1].Level.Places) {
			t.Errorf("seed %d: past the tutorial the level differs from the later runs'", seed)
		}
		if !slices.Equal(routeKeys(first[1:]), routeKeys(warm[2:])) {
			t.Errorf("seed %d: past the coast the route differs from the later runs'", seed)
		}
	}
}

func TestOnlyAProfileWithoutARunPlaysTheTutorial(t *testing.T) {
	c := content.Default()
	var p Profile
	if !p.Unlocks(c).Tutorial {
		t.Fatal("a new profile's first run skips the tutorial")
	}
	r, err := StartWith(c, 1, p.Unlocks(c))
	if err != nil {
		t.Fatal(err)
	}
	p.Record(c, r)
	if p.Unlocks(c).Tutorial {
		t.Fatal("the second run plays the tutorial again")
	}
}

// walkIntoLesson stands the hero at the start of the first tutorial segment and walks it right until a lesson is under way.
func walkIntoLesson(t *testing.T, r *Run) Lesson {
	t.Helper()
	s := r.Level().Segments[1]
	r.standAt(s.X0+1, r.Content().Chunks[s.Chunk].Entry)
	for range 10 * StepRate {
		if l, ok := r.Lesson(); ok {
			return l
		}
		r.Step(Input{MoveX: 1})
	}
	t.Fatal("no lesson started walking right")
	return Lesson{}
}

func TestALessonOpensItsGateOnceItsGoalsAreDone(t *testing.T) {
	r, err := StartWith(content.Default(), 1, Unlocks{Tutorial: true})
	if err != nil {
		t.Fatal(err)
	}
	if l, ok := r.Lesson(); !ok || l.ID != "move" || !r.Practising() {
		t.Fatal("the run sets out outside the move lesson, or not practising, want the first lesson shown from the entrance")
	}
	if l := walkIntoLesson(t, r); l.ID != "move" {
		t.Fatalf("the first segment teaches %s, want move", l.ID)
	}
	gate := r.Level().Gates[0]
	if r.GateOpen(gate.Cols[0], gate.Rows[0]) {
		t.Fatal("the move lesson's gate is open before its goals")
	}
	var done []string
	collect := func() {
		for _, e := range r.Events() {
			if e.Kind == EventPractise {
				done = append(done, e.Target)
			}
		}
	}
	for i := range StepRate {
		r.Step(Input{Jump: i == 0})
		collect()
	}
	for i := range StepRate {
		r.Step(Input{MoveY: 1, Attack: i == 0})
		collect()
	}
	if r.GateOpen(gate.Cols[0], gate.Rows[0]) {
		t.Fatal("the gate opened before the bounce")
	}
	aloftOver(r, bounceGap)
	if _, ok := downUntilBounce(r); !ok {
		t.Fatal("the down strike did not bounce")
	}
	collect()
	if !slices.Equal(done, []string{content.GoalJump, content.GoalUpStrike, content.GoalBounce}) || !r.GateOpen(gate.Cols[0], gate.Rows[0]) {
		t.Fatalf("practised %v with the gate open %v, want each goal once and the gate open", done, r.GateOpen(gate.Cols[0], gate.Rows[0]))
	}
	if r.grid.TileFlagsAt(gate.Cols[0], gate.Rows[0]) != 0 {
		t.Fatal("the open gate still blocks the hero")
	}
	r.Step(Input{})
	if l, _ := r.Lesson(); l.ID != "dodge" {
		t.Fatalf("past the move lesson the prompts show %s, want the dodge lesson next", l.ID)
	}
}

func TestPracticeRoomsNeitherEndTheRunNorPayAndTheRunSetsOutWhole(t *testing.T) {
	r, err := Start(content.Default(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Practising() || !r.ExitOpen() {
		t.Fatalf("the run sets out practising %v with the exit open %v, want the open starting place", r.Practising(), r.ExitOpen())
	}
	r.strike(Attack{Damage: 1000, Source: "test"})
	r.Step(Input{})
	if r.State() != Playing || r.Hero().Health != 1 {
		t.Fatalf("a killing hit in the starting place left the run %v at %d health, want playing at 1", r.State(), r.Hero().Health)
	}
	e := place(t, r, "sand_flea", 60, 15)
	r.defeat(e, "test")
	if ev, _ := eventOf(r.Events(), EventDefeat); ev.Parts != 0 || r.Parts() != 0 {
		t.Fatalf("beating a flea in the starting place paid %d parts, want none", ev.Parts)
	}
	if err := r.enter(1); err != nil {
		t.Fatal(err)
	}
	if h := r.Hero(); r.Practising() || h.Health != h.MaxHealth {
		t.Fatalf("the first room past the starting place starts at %d of %d health, practising %v; want full health", h.Health, h.MaxHealth, r.Practising())
	}
}

// leaveTutorial stands the hero just past the tutorial and steps once, which ends it.
func leaveTutorial(t *testing.T, r *Run) {
	t.Helper()
	l := r.Level()
	end := 0
	for _, s := range l.Segments {
		if s.Lesson != nil {
			end = s.X1 + 1
		}
	}
	if end == 0 {
		t.Fatal("the level has no tutorial")
	}
	r.standAt(end+1, r.Content().Chunks[l.Segments[0].Chunk].Exit)
	r.Step(Input{})
}

func TestTheTutorialNeitherEndsTheRunNorLetsItSetOutHurt(t *testing.T) {
	r, err := StartWith(content.Default(), 2, Unlocks{Tutorial: true})
	if err != nil {
		t.Fatal(err)
	}
	r.strike(Attack{Damage: 1000, Source: "test"})
	r.Step(Input{})
	if r.State() != Playing || r.Hero().Health != 1 {
		t.Fatalf("a killing hit in the tutorial left the run %v at %d health, want playing at 1", r.State(), r.Hero().Health)
	}
	leaveTutorial(t, r)
	if _, ok := eventOf(r.Events(), EventCheckpoint); !ok {
		t.Fatal("leaving the tutorial saved no checkpoint")
	}
	if h := r.Hero(); r.Practising() || h.Health != h.MaxHealth {
		t.Fatalf("past the tutorial the hero has %d of %d health, practising %v; want full health", h.Health, h.MaxHealth, r.Practising())
	}
}

func TestAResumedTutorialRunResumesPastTheTutorialOnceLeft(t *testing.T) {
	c := content.Default()
	r, err := StartWith(c, 4, Unlocks{Tutorial: true})
	if err != nil {
		t.Fatal(err)
	}
	leaveTutorial(t, r)
	s, ok := r.Save()
	if !ok {
		t.Fatal("no save")
	}
	back, err := Resume(c, roundTrip(t, s))
	if err != nil {
		t.Fatal(err)
	}
	if back.Practising() || back.Hero().Box != r.Hero().Box {
		t.Fatalf("the resumed run stands at %+v practising %v, want %+v past the tutorial", back.Hero().Box, back.Practising(), r.Hero().Box)
	}
	for _, g := range back.Level().Gates {
		if g.Lesson != "" && !back.GateOpen(g.Cols[0], g.Rows[0]) {
			t.Fatalf("the resumed run shut the gate of %s again", g.Lesson)
		}
	}
}
