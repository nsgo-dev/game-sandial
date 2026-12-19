package content

import (
	"fmt"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
)

// LessonsFile holds the lessons of the tutorial segments a player's first run opens with, in the order it plays them.
const LessonsFile = "lessons.yaml"

// LayoutHub is the starting place every run after the first sets out from: where Ilo wakes, with a station of each kind and open ground to practise on, its exit at the right.
const LayoutHub = "hub"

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

// Lesson is a row of data/lessons.yaml: a tutorial segment, the chunk that names the lesson, whose gate opens once the player has done each of its goals as often as it lists them.
type Lesson struct {
	ID string `table:"id"`
	// Goals lists each goal once for every time it must be done.
	Goals []string `table:"goals"`
}

func (s *Lesson) id() string { return s.ID }

func (s *Lesson) validate() error {
	if err := checkID(s.ID); err != nil {
		return err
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

// checkLessons refuses a lesson no tutorial chunk teaches, or more than one does, a tutorial chunk of a lesson lessons.yaml lacks, and a starting place without its layout or without exactly one station of each kind.
func (c *Content) checkLessons(l *loader) error {
	lessons, err := index(l, LessonsFile, c.Lessons, (*Lesson).id)
	if err != nil {
		return err
	}
	taught := map[string]int{}
	for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
		ch := c.Chunks[name]
		if ch.Kind != ChunkTutorial {
			continue
		}
		if _, ok := lessons[ch.Lesson]; !ok {
			line, col := loaderr.FindField(l.files[ChunksDir+"/"+name+".yaml"], "lesson")
			return &loaderr.Error{File: chunkFile(name), Line: line, Column: col, Field: "lesson", Problem: fmt.Sprintf("no lesson %q", ch.Lesson), Fix: "name a lesson of " + dataPath(LessonsFile)}
		}
		taught[ch.Lesson]++
	}
	for i := range c.Lessons {
		if n := taught[c.Lessons[i].ID]; n != 1 {
			return l.locate(LessonsFile, i, cellf("id", "name the lesson in one tutorial chunk of "+dataPath(ChunksDir), "%d tutorial chunks teach %s", n, c.Lessons[i].ID))
		}
	}
	file := dataPath(LayoutsDir + "/" + LayoutHub + ".yaml")
	hub := c.Layouts[LayoutHub]
	if hub == nil {
		return &loaderr.Error{File: file, Problem: "missing", Expected: "the layout of the starting place", Fix: "add the room table"}
	}
	for _, g := range StationGlyphs() {
		if cols, _ := hub.FindAll(g); len(cols) != 1 {
			return &loaderr.Error{File: file, Field: "tiles", Problem: fmt.Sprintf("%d stations %q", len(cols), g), Expected: "one of each station: K, F, G and H", Fix: "place the station once"}
		}
	}
	return nil
}
