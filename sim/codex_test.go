package sim

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

func TestTheCodexSeesABossMoveAsItWindsUp(t *testing.T) {
	r := bossRun(t, only(content.MoveBackflow))
	if len(r.Codex().BossMoves) != 0 {
		t.Fatalf("the codex saw %v before the boss moved", r.Codex().BossMoves)
	}
	for range 6 * StepRate {
		r.Step(Input{})
	}
	if got := r.Codex().BossMoves; !slices.Equal(got, []string{"tide_bell/backflow"}) {
		t.Fatalf("the codex holds boss moves %v, want the backflow", got)
	}
}

func TestTheCodexMeetsAnEnhancedEnemyAsTheOneItEnhancesAndFindsRelics(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	place(t, r, "sand_flea"+content.EnhancedSuffix, 3, 3)
	give(t, r, c.Relics[0].ID)
	r.Step(Input{})
	cx := r.Codex()
	if !slices.Contains(cx.Enemies, "sand_flea") || slices.Contains(cx.Enemies, "sand_flea"+content.EnhancedSuffix) {
		t.Fatalf("the codex met %v, want sand_flea for its enhanced one", cx.Enemies)
	}
	if !slices.Equal(cx.Relics, []string{c.Relics[0].ID}) {
		t.Fatalf("the codex found %v, want %s", cx.Relics, c.Relics[0].ID)
	}
}

func TestTheProfileKeepsWhatEveryRunSawForTheCodex(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	give(t, r, c.Relics[1].ID)
	var p Profile
	p.Codex.Add(CodexEnemy, "sand_flea")
	p.Record(c, r)
	if !p.Codex.Has(CodexRelic, c.Relics[1].ID) || !p.Codex.Has(CodexEnemy, "sand_flea") {
		t.Fatalf("the profile's codex is %+v after the run", p.Codex)
	}
	if p.Codex.Add(CodexRelic, c.Relics[1].ID) || p.Codex.Add("weapon", "pole") {
		t.Fatal("the codex added an entry it holds or of no kind")
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back Profile
	if err := json.Unmarshal(b, &back); err != nil || !back.Codex.Has(CodexRelic, c.Relics[1].ID) {
		t.Fatalf("the codex does not read back: %v, %+v", err, back.Codex)
	}
	var old Profile
	if err := json.Unmarshal([]byte(`{"memories":3,"runs":2}`), &old); err != nil || len(old.Codex.Enemies)+len(old.Codex.Relics) != 0 {
		t.Fatalf("a profile from before the codex reads %v, %+v", err, old.Codex)
	}
}
