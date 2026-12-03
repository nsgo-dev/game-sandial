package sim

import (
	"slices"
	"testing"

	"github.com/oneo-me/game-test-02/content"
)

func TestTheFirstRunOpensWithTheTutorialRoomsInPlaceOfTheWarmUp(t *testing.T) {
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
		var lessons []string
		for _, s := range first[:len(c.Lessons)] {
			if s.Kind != RoomTutorial || s.Zone != 0 || s.Lesson == nil {
				t.Fatalf("seed %d opens with %+v, want the coast's tutorial rooms", seed, s)
			}
			lessons = append(lessons, s.Lesson.ID)
		}
		if !slices.Equal(lessons, []string{"move", "dodge", "skill"}) {
			t.Errorf("the tutorial teaches %v, want move, dodge and skill in turn", lessons)
		}
		if !slices.Equal(routeKeys(first[len(c.Lessons):]), routeKeys(warm[1:])) {
			t.Errorf("seed %d: past the tutorial the route differs from the later runs'", seed)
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

func TestALessonOpensTheExitOnceItsGoalsAreDone(t *testing.T) {
	r, err := StartWith(content.Default(), 1, Unlocks{Tutorial: true})
	if err != nil {
		t.Fatal(err)
	}
	if l, ok := r.Lesson(); !ok || l.ID != "move" || r.ExitOpen() {
		t.Fatalf("the first room teaches %+v, %v with the exit open %v, want move behind a shut exit", l, ok, r.ExitOpen())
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
	if r.ExitOpen() {
		t.Fatal("the exit opened before the bounce")
	}
	aloftOver(r, bounceGap)
	if _, ok := downUntilBounce(r); !ok {
		t.Fatal("the down strike did not bounce")
	}
	collect()
	if !slices.Equal(done, []string{content.GoalJump, content.GoalUpStrike, content.GoalBounce}) || !r.ExitOpen() {
		t.Fatalf("practised %v with the exit open %v, want each goal once and the exit open", done, r.ExitOpen())
	}
	if l, _ := r.Lesson(); !slices.ContainsFunc(l.Goals, LessonGoal.Done) || slices.ContainsFunc(l.Goals, func(g LessonGoal) bool { return !g.Done() }) {
		t.Fatalf("the lesson shows %+v, want every goal done", l.Goals)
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

func TestAResumedTutorialRunKeepsItsRoute(t *testing.T) {
	c := content.Default()
	r, err := StartWith(c, 4, Unlocks{Tutorial: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.enter(1); err != nil {
		t.Fatal(err)
	}
	s, ok := r.Save()
	if !ok {
		t.Fatal("no save")
	}
	back, err := Resume(c, roundTrip(t, s))
	if err != nil {
		t.Fatal(err)
	}
	if l, ok := back.Lesson(); !ok || l.ID != "dodge" || back.ExitOpen() {
		t.Fatalf("the resumed run is in lesson %+v, %v, want dodge from its start", l, ok)
	}
}
