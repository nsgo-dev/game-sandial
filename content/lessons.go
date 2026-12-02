package content

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/game/pkg/loaderr"
)

// LessonsFile holds the tutorial rooms a player's first run opens with, in the order it plays them.
const LessonsFile = "lessons.yaml"

// LayoutWarmup is the room every run after the first sets out from, whose exit stands by the start so the warm-up behind it can be skipped.
const LayoutWarmup = "warmup"

// The goals a lesson sets, each done by doing it once in its room.
const (
	GoalJump     = "jump"
	GoalUpStrike = "up_strike"
	GoalBounce   = "bounce"
	GoalDodge    = "dodge"
	GoalSkill    = "skill"
)

// Goals are the goals a lesson may set, in the order its prompts list them.
var Goals = []string{GoalJump, GoalUpStrike, GoalBounce, GoalDodge, GoalSkill}

// Lesson is a row of data/lessons.yaml: a tutorial room whose exit opens once the player has done each of its goals as often as it lists them.
type Lesson struct {
	ID string `table:"id"`
	// Layout names the room of data/rooms/ the lesson is played in.
	Layout string `table:"layout"`
	// Goals lists each goal once for every time it must be done.
	Goals []string `table:"goals"`
}

func (s *Lesson) id() string { return s.ID }

func (s *Lesson) validate() error {
	if err := checkID(s.ID); err != nil {
		return err
	}
	if s.Layout == "" {
		return cellf("layout", "name a room of data/rooms/", "layout is empty")
	}
	if len(s.Goals) == 0 {
		return cellf("goals", "list what the lesson asks the player to do", "goals is empty")
	}
	for _, g := range s.Goals {
		if !slices.Contains(Goals, g) {
			return cellf("goals", fmt.Sprintf("use one of %v", Goals), "no goal %q", g)
		}
	}
	return nil
}

// checkLessons refuses a lesson played in a room data/rooms/ lacks, and a warm-up room without its layout.
func (c *Content) checkLessons(l *loader) error {
	if _, err := index(l, LessonsFile, c.Lessons, (*Lesson).id); err != nil {
		return err
	}
	for i := range c.Lessons {
		if c.Layouts[c.Lessons[i].Layout] == nil {
			return l.locate(LessonsFile, i, cellf("layout", "add the room to data/rooms/ or name one there", "no room %q", c.Lessons[i].Layout))
		}
	}
	if c.Layouts[LayoutWarmup] == nil {
		return &loaderr.Error{File: dataPath(LayoutsDir + "/" + LayoutWarmup + ".yaml"), Problem: "missing", Expected: "the layout of the warm-up room", Fix: "add the room table"}
	}
	return nil
}
