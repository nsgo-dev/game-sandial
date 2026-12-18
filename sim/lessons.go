package sim

import (
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
)

// Lesson is what can be seen of a tutorial segment's lesson: its goals in the order the prompts list them, each with how often it is asked and still to do.
type Lesson struct {
	ID    string
	Goals []LessonGoal
}

// LessonGoal is one goal of a lesson, such as content.GoalJump.
type LessonGoal struct {
	Goal       string
	Left, Asks int
}

// Done reports whether every goal of the lesson is done.
func (l Lesson) Done() bool {
	for _, g := range l.Goals {
		if !g.Done() {
			return false
		}
	}
	return true
}

// Done reports whether the goal is done as often as the lesson asks.
func (g LessonGoal) Done() bool { return g.Left == 0 }

// startLesson sets the goals of lesson, which keep its segment's gate shut until they are done.
func (r *Run) startLesson(lesson *content.Lesson) {
	r.lesson = lesson
	r.goals = map[string]int{}
	for _, g := range lesson.Goals {
		r.goals[g]++
	}
}

// stepLesson counts the goals the step's events and the strike starting now did.
func (r *Run) stepLesson() {
	if r.goals == nil {
		return
	}
	if r.swing.phase(&r.weapon) != PhaseNone && r.swing.age == 0 && r.swing.aim == AimUp {
		r.practise(content.GoalUpStrike)
	}
	for i := 0; i < len(r.events); i++ {
		switch r.events[i].Kind {
		case EventBounce:
			r.practise(content.GoalBounce)
		case EventDodged, EventPerfectDodge:
			r.practise(content.GoalDodge)
		case EventSkill:
			r.practise(content.GoalSkill)
		}
	}
}

// practise counts goal done once toward the lesson, and opens its gate once every goal is done.
func (r *Run) practise(goal string) {
	if r.goals[goal] == 0 {
		return
	}
	r.goals[goal]--
	r.events = append(r.events, Event{Kind: EventPractise, Target: goal})
	for _, n := range r.goals {
		if n > 0 {
			return
		}
	}
	r.events = append(r.events, Event{Kind: EventClear, Target: r.lesson.ID})
	r.passLesson(r.lesson)
}

// Lesson returns the lesson of the tutorial segment the hero is doing, and false elsewhere.
func (r *Run) Lesson() (Lesson, bool) {
	l := r.lesson
	if l == nil || r.goals == nil {
		return Lesson{}, false
	}
	out := Lesson{ID: l.ID}
	for _, g := range content.Goals {
		if n := slices.Index(l.Goals, g); n >= 0 {
			asks := 0
			for _, h := range l.Goals {
				if h == g {
					asks++
				}
			}
			out.Goals = append(out.Goals, LessonGoal{Goal: g, Left: r.goals[g], Asks: asks})
		}
	}
	return out, true
}

// Tutorial reports whether the run opens with the tutorial segments, the player's first.
func (r *Run) Tutorial() bool { return r.unlocks.Tutorial }

// Practising reports whether the hero is in the starting place or the tutorial segments, which the run's measures leave out. A run of one room, which tests play, practises nothing.
func (r *Run) Practising() bool {
	return r.saved != nil && (practice(r.currentStop().Kind) || r.lvl != nil && r.lvl.tutorialEnd > 0)
}
