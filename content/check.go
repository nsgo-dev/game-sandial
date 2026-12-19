package content

import (
	"fmt"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo-game/pkg/loot"
)

// The design's relic rules: per tag, six commons and two rares with only that tag, and set tiers at two, four and six relics.
const (
	tagCommons = 6
	tagRares   = 2
)

var designTiers = []int{2, 4, 6}

// check refuses content that breaks a rule spanning rows or tables.
func (c *Content) check(l *loader) error {
	weapons, err := index(l, WeaponsFile, c.Weapons, (*Weapon).id)
	if err != nil {
		return err
	}
	enemies, err := index(l, EnemiesFile, c.Enemies, (*Enemy).id)
	if err != nil {
		return err
	}
	bosses, err := index(l, BossesFile, c.Bosses, (*Boss).id)
	if err != nil {
		return err
	}
	tags, err := index(l, TagsFile, c.Tags, (*Tag).id)
	if err != nil {
		return err
	}
	if _, err := index(l, RelicsFile, c.Relics, (*Relic).id); err != nil {
		return err
	}
	zones, err := index(l, ZonesFile, c.Zones, (*Zone).id)
	if err != nil {
		return err
	}
	if _, err := index(l, EncountersFile, c.Encounters, (*Encounter).id); err != nil {
		return err
	}
	if _, ok := weapons[c.Player.StartWeapon]; !ok {
		return l.locate(PlayerFile, 0, cellf("startWeapon", "name a weapon of weapons.yaml", "no weapon %q", c.Player.StartWeapon))
	}
	dummies, err := index(l, DummiesFile, c.Dummies, (*Dummy).id)
	if err != nil {
		return err
	}
	for _, id := range []string{DummyTraining, DummySparring} {
		if _, ok := dummies[id]; !ok {
			return &loaderr.Error{File: dataPath(DummiesFile), Field: "rows", Problem: fmt.Sprintf("no dummy %q, which rooms place", id), Fix: "add a row with that id"}
		}
	}
	for _, g := range EnemyGlyphs() {
		id, _ := EnemyFor(g)
		i, ok := enemies[id]
		if !ok {
			return &loaderr.Error{File: dataPath(EnemiesFile), Field: "rows", Problem: fmt.Sprintf("no enemy %q, which rooms place", id), Fix: "add a row with that id"}
		}
		if c.Enemies[i].Behavior == "" {
			return c.locateEnemy(l, i, cellf("behavior", "give it a behavior", "%s is placed by rooms but has no behavior", id))
		}
	}
	if err := c.checkHops(l); err != nil {
		return err
	}
	if err := c.checkHeroFits(l); err != nil {
		return err
	}
	if err := c.checkRelics(l, tags); err != nil {
		return err
	}
	if err := c.checkSets(l, tags); err != nil {
		return err
	}
	// A boss's claws count toward the enemies its zone sends, so the bosses are checked first.
	if err := c.checkBosses(l, bosses); err != nil {
		return err
	}
	if err := c.checkZones(l, enemies); err != nil {
		return err
	}
	if err := c.checkPalettes(l, zones); err != nil {
		return err
	}
	if err := c.checkLayouts(); err != nil {
		return err
	}
	if l.reach {
		if err := c.checkReach(l); err != nil {
			return err
		}
	}
	if err := c.checkChunks(l, zones); err != nil {
		return err
	}
	if err := c.checkLessons(l); err != nil {
		return err
	}
	if err := c.checkPassages(l, zones); err != nil {
		return err
	}
	if err := c.checkEncounters(l, zones, enemies); err != nil {
		return err
	}
	if err := c.checkCharges(l); err != nil {
		return err
	}
	if err := c.checkSummons(l, enemies); err != nil {
		return err
	}
	if err := c.checkEvents(l, zones); err != nil {
		return err
	}
	if err := c.checkUnlocks(l, weapons, zones); err != nil {
		return err
	}
	if err := c.checkDifficulty(l); err != nil {
		return err
	}
	if err := c.checkMoves(l); err != nil {
		return err
	}
	return c.checkRewards(l)
}

// index maps each row's id to its row number, refusing a repeated id.
func index[T any](l *loader, file string, rows []T, id func(*T) string) (map[string]int, error) {
	m := make(map[string]int, len(rows))
	for i := range rows {
		k := id(&rows[i])
		if j, dup := m[k]; dup {
			return nil, l.locate(file, i, cellf("id", "give each row its own id", "id %q repeats row %d", k, j+1))
		}
		m[k] = i
	}
	return m, nil
}

// checkHeroFits refuses a hero that cannot pass through a gap one tile wide or stand under a ledge two tiles above the floor.
func (c *Content) checkHeroFits(l *loader) error {
	tile := c.Room.TileSize
	if c.Player.Width >= tile {
		return l.locate(PlayerFile, 0, cellf("width", "keep it below the room's tileSize", "width %d does not fit through a %d-point gap of %s", c.Player.Width, tile, dataPath(RoomFile)))
	}
	if c.Player.Height >= 2*tile {
		return l.locate(PlayerFile, 0, cellf("height", "keep it below two of the room's tiles", "height %d does not fit under a ledge two %d-point tiles up in %s", c.Player.Height, tile, dataPath(RoomFile)))
	}
	return nil
}

// checkHops refuses a boomerang or vault whose hop the hero's run could not hold, and a boomerang whose blade could not catch up with the running hero on its way back.
func (c *Content) checkHops(l *loader) error {
	for i, w := range c.Weapons {
		if w.Skill != SkillBoomerang && w.Skill != SkillPoleVault {
			continue
		}
		if w.SkillHopX > c.Player.RunSpeed {
			return l.locate(WeaponsFile, i, cellf("skillHopX", "keep it within the runSpeed of player.yaml", "skillHopX %v is faster than runSpeed %v, which a hop cannot hold", w.SkillHopX, c.Player.RunSpeed))
		}
		if w.Skill == SkillBoomerang && w.SkillSpeed <= c.Player.RunSpeed {
			return l.locate(WeaponsFile, i, cellf("skillSpeed", "make it faster than the runSpeed of player.yaml", "skillSpeed %v cannot catch a hero running at %v", w.SkillSpeed, c.Player.RunSpeed))
		}
	}
	return nil
}

func (c *Content) checkRelics(l *loader, tags map[string]int) error {
	commons := make([]int, len(c.Tags))
	rares := make([]int, len(c.Tags))
	for i := range c.Relics {
		r := &c.Relics[i]
		bad := func(field, fix, format string, args ...any) error {
			return l.locate(RelicsFile, i, cellf(field, fix, format, args...))
		}
		for j, t := range r.Tags {
			if _, ok := tags[t]; !ok {
				return bad("tags", "name tags of relictags.yaml", "no tag %q", t)
			}
			if slices.Index(r.Tags, t) != j {
				return bad("tags", "name each tag once", "tag %q repeats", t)
			}
		}
		switch {
		case len(r.Tags) == 0 || len(r.Tags) > 2:
			return bad("tags", "give a relic one tag, or two for a cross-tag or merge relic", "%d tags", len(r.Tags))
		case r.Rarity == Legendary && r.Kind != MergeTags:
			return bad("rarity", "keep legendary for merge relics", "a legendary relic must merge two tags, not %s", r.Kind)
		case r.Kind == MergeTags && r.Rarity != Legendary:
			return bad("rarity", "make merge relics legendary", "a merge relic is %s", r.Rarity)
		case r.Rarity == Legendary && len(r.Tags) != 2:
			return bad("tags", "name the two tags the relic merges", "a merge relic has %d tags", len(r.Tags))
		case len(r.Tags) == 2 && r.Rarity != Rare && r.Rarity != Legendary:
			return bad("rarity", "make cross-tag relics rare", "a cross-tag relic is %s", r.Rarity)
		case r.Initial && (r.Rarity != Common || len(r.Tags) != 1):
			return bad("initial", "start runs with single-tag commons only", "an initial relic is a %s with %d tags", r.Rarity, len(r.Tags))
		}
		if len(r.Tags) != 1 {
			continue
		}
		t := tags[r.Tags[0]]
		count, want := &commons[t], tagCommons
		if r.Rarity == Rare {
			count, want = &rares[t], tagRares
		}
		if *count++; *count > want {
			return bad("rarity", fmt.Sprintf("keep %d commons and %d rares per tag", tagCommons, tagRares), "tag %s has more than %d %s relics", r.Tags[0], want, r.Rarity)
		}
	}
	for t := range c.Tags {
		if commons[t] != tagCommons || rares[t] != tagRares {
			return l.locate(TagsFile, t, cellf("id", fmt.Sprintf("give the tag %d commons and %d rares in relics.yaml", tagCommons, tagRares),
				"tag %s has %d commons and %d rares of its own in %s, want %d and %d", c.Tags[t].ID, commons[t], rares[t], dataPath(RelicsFile), tagCommons, tagRares))
		}
	}
	return nil
}

// checkSets refuses a tag whose set tiers are not the design's.
func (c *Content) checkSets(l *loader, tags map[string]int) error {
	tiers := make([][]int, len(c.Tags))
	for i, s := range c.Sets {
		t, ok := tags[s.Tag]
		if !ok {
			return l.locate(SetsFile, i, cellf("tag", "name a tag of relictags.yaml", "no tag %q", s.Tag))
		}
		if !slices.Contains(designTiers, s.Pieces) || slices.Contains(tiers[t], s.Pieces) {
			return l.locate(SetsFile, i, cellf("pieces", fmt.Sprintf("give each tag one tier at each of %v pieces", designTiers), "tag %s has a tier at %d pieces", s.Tag, s.Pieces))
		}
		tiers[t] = append(tiers[t], s.Pieces)
	}
	for t := range c.Tags {
		if len(tiers[t]) != len(designTiers) {
			return l.locate(TagsFile, t, cellf("id", fmt.Sprintf("give the tag a tier at each of %v pieces in sets.yaml", designTiers), "tag %s has tiers at %v in %s", c.Tags[t].ID, tiers[t], dataPath(SetsFile)))
		}
	}
	return nil
}

// checkZones refuses a zone that sends an enemy enemies.yaml lacks, or an elite as a regular enemy, and an enemy no zone sends, which its boss's claws count as.
func (c *Content) checkZones(l *loader, enemies map[string]int) error {
	used := make([]bool, len(c.Enemies))
	for i, z := range c.Zones {
		for _, list := range []struct {
			field string
			ids   []string
			elite bool
		}{{"enemies", z.Enemies, false}, {"elites", z.Elites, true}} {
			for j, id := range list.ids {
				e, ok := enemies[id]
				switch {
				case !ok:
					return l.locate(ZonesFile, i, cellf(list.field, "name enemies of enemies.yaml", "no enemy %q", id))
				case c.Enemies[e].Elite != list.elite:
					return l.locate(ZonesFile, i, cellf(list.field, "list elites under elites and the others under enemies", "%s is in %s but its elite is %v", id, list.field, c.Enemies[e].Elite))
				case slices.Index(list.ids, id) != j:
					return l.locate(ZonesFile, i, cellf(list.field, "list each enemy once", "%s repeats", id))
				}
				used[e] = true
			}
		}
		// A boss's claws come only from its split.
		if b := c.Boss(z.Boss); b != nil {
			if e, ok := enemies[b.Claw]; ok {
				used[e] = true
			}
		}
	}
	for e, ok := range used {
		if !ok {
			return c.locateEnemy(l, e, cellf("id", "add the enemy to a zone of zones.yaml, or remove it", "no zone sends %s", c.Enemies[e].ID))
		}
	}
	return nil
}

// checkLayouts refuses a route without the layouts of its shop, camp, boss, chest and event rooms, and a layout on another tile size than the room a run sets out from, which the hero is checked to fit.
func (c *Content) checkLayouts() error {
	for _, name := range []string{LayoutShop, LayoutCamp, LayoutBoss, LayoutChest, LayoutEvent} {
		if c.Layouts[name] == nil {
			return &loaderr.Error{File: dataPath(LayoutsDir + "/" + name + ".yaml"), Problem: "missing", Expected: "the layout of every " + name + " room", Fix: "add the room table"}
		}
	}
	for name, r := range c.Layouts {
		if r.TileSize != c.Room.TileSize {
			return &loaderr.Error{File: dataPath(LayoutsDir + "/" + name + ".yaml"), Field: "tileSize", Problem: fmt.Sprintf("tileSize %d differs from %d of %s", r.TileSize, c.Room.TileSize, dataPath(RoomFile)), Fix: "use the same tile size in every room"}
		}
	}
	return nil
}

// checkEncounters refuses an encounter of an unknown zone, on a layout without spawn points, or sending an enemy its zone does not send or that cannot be placed yet.
func (c *Content) checkEncounters(l *loader, zones, enemies map[string]int) error {
	for i := range c.Encounters {
		e := &c.Encounters[i]
		bad := func(field, fix, format string, args ...any) error {
			return l.locate(EncountersFile, i, cellf(field, fix, format, args...))
		}
		z, ok := zones[e.Zone]
		if !ok {
			return bad("zone", "name a zone of zones.yaml", "no zone %q", e.Zone)
		}
		if r := c.Layouts[e.Layout]; r == nil {
			return bad("layout", "name a room of data/rooms/ without its extension", "no layout %q", e.Layout)
		} else if cols, _ := r.FindAll(GlyphSpawn); len(cols) == 0 {
			return bad("layout", "mark where waves arrive with x in the layout", "layout %q has no spawn point", e.Layout)
		}
		elites := 0
		for w, wave := range e.Waves() {
			field := fmt.Sprintf("wave%d", w+1)
			for _, id := range wave {
				j, ok := enemies[id]
				switch {
				case !ok:
					return bad(field, "name enemies of enemies.yaml", "no enemy %q", id)
				case !slices.Contains(c.Zones[z].Enemies, id) && !slices.Contains(c.Zones[z].Elites, id):
					return bad(field, "send only enemies the zone lists in zones.yaml", "%s does not send %s", e.Zone, id)
				case c.Enemies[j].Behavior == "":
					return bad(field, "give the enemy a behavior in enemies.yaml first", "%s has no behavior", id)
				case c.Enemies[j].Behavior == BehaviorMirror && !waterSpawn(c.Layouts[e.Layout]):
					return bad("layout", "stand a spawn point (x) on water (~) for the mirror shade", "%s sends %s but layout %q has no spawn point on water", e.ID, id, e.Layout)
				}
				if c.Enemies[j].Elite {
					elites++
				}
			}
		}
		if elites > 1 {
			return bad("wave1", "send one elite; design.md's elite room is one elite and a few regulars", "%d elites", elites)
		}
	}
	for i := range c.Zones {
		z := &c.Zones[i]
		regular, elite := 0, 0
		for _, e := range c.ZoneEncounters(z.ID) {
			if c.Elite(e) {
				elite++
			} else {
				regular++
			}
		}
		if regular > 0 && z.EliteRooms > 0 && elite == 0 {
			return l.locate(ZonesFile, i, cellf("eliteRooms", "add an encounter sending one of its elites to encounters.yaml", "%s has %d elite rooms but no elite encounter", z.ID, z.EliteRooms))
		}
	}
	return nil
}

// waterSpawn reports whether a spawn point of r stands on water.
func waterSpawn(r *Room) bool {
	rows := r.Rows()
	cols, ys := r.FindAll(GlyphSpawn)
	for i := range cols {
		if ys[i]+1 < len(rows) && rows[ys[i]+1][cols[i]] == GlyphWater {
			return true
		}
	}
	return false
}

// checkSummons refuses a captain or brood calling an enemy that is missing, elite, a caller itself or without a behavior to place it by.
func (c *Content) checkSummons(l *loader, enemies map[string]int) error {
	for i := range c.Enemies {
		e := &c.Enemies[i]
		if e.Behavior != BehaviorCaptain && e.Behavior != BehaviorBrood {
			continue
		}
		j, ok := enemies[e.Summon]
		switch {
		case !ok:
			return c.locateEnemy(l, i, cellf("summon", "name an enemy of enemies.yaml", "no enemy %q", e.Summon))
		case c.Enemies[j].Elite || c.Enemies[j].Behavior == BehaviorCaptain || c.Enemies[j].Behavior == BehaviorBrood:
			return c.locateEnemy(l, i, cellf("summon", "call a regular enemy; design.md's elite room is one elite", "%s is an elite or a caller", e.Summon))
		case c.Enemies[j].Behavior == "":
			return c.locateEnemy(l, i, cellf("summon", "give the enemy a behavior in enemies.yaml first", "%s has no behavior", e.Summon))
		}
	}
	return nil
}

// checkCharges refuses a charge, ram, swoop, dart, lunge or copied dash the hero could not dodge: one that takes longer to pass through the hero than a dodge stays invulnerable.
func (c *Content) checkCharges(l *loader) error {
	p := &c.Player
	for i := range c.Enemies {
		e := &c.Enemies[i]
		switch e.Behavior {
		case BehaviorCharge, BehaviorRam, BehaviorSwoop, BehaviorSwarm, BehaviorAmbush, BehaviorCopy:
		default:
			continue
		}
		pass := time.Duration(float64(e.Width+p.Width) / float64(e.LungeX) * float64(time.Second))
		if pass >= p.DodgeInvulnerable {
			return c.locateEnemy(l, i, cellf("lungeX", "make the charge fast enough to pass the hero within a dodge", "the charge takes %v to pass the hero, not less than the %v a dodge avoids hits", pass.Round(time.Millisecond), p.DodgeInvulnerable))
		}
	}
	return nil
}

// checkRewards refuses a rewards document without a table for each room that rolls one, or with an item the game cannot give.
func (c *Content) checkRewards(l *loader) error {
	data := l.files[RewardsFile]
	fail := func(path, fix, format string, args ...any) error {
		return loaderr.Locate(loaderr.Errorf(path, fix, format, args...), dataPath(RewardsFile), data, fix)
	}
	for _, name := range rewardTables {
		if !c.RewardLibrary.Has(name) {
			return fail("tables", fmt.Sprintf("add a table named %s", name), "no table %q, which a %s room rolls", name, name)
		}
	}
	for i, t := range c.Rewards.Tables {
		for _, list := range []struct {
			field   string
			entries []loot.Entry
		}{{"guaranteed", t.Guaranteed}, {"entries", t.Entries}} {
			for j, e := range list.entries {
				if e.Item != "" && !rewardItems[e.Item] {
					return fail(loaderr.Path("tables", i, list.field, j, "item"), "use a reward the game gives, such as relic_choice", "table %s: unknown reward %q", t.Name, e.Item)
				}
			}
		}
	}
	return nil
}

// checkBosses refuses a zone whose boss bosses.yaml lacks, a boss no zone ends with, a boss fought in a room without exactly one place for it, and a boss move the hero has no way to avoid: a shockwave too tall to jump, sand or a laser that falls before the hero can run out from under it, a scan that outruns the hero or finds no pillar to hide behind, gates with no ledge above them left in the second phase, a sweep too tall to jump, and the sundial's moves checkSundial refuses; the reach check keeps every pillar of a boss room within the hero's jumps.
func (c *Content) checkBosses(l *loader, bosses map[string]int) error {
	used := make([]bool, len(c.Bosses))
	for i, z := range c.Zones {
		b, ok := bosses[z.Boss]
		if !ok {
			return l.locate(ZonesFile, i, cellf("boss", "name a boss of bosses.yaml by its id", "no boss %q", z.Boss))
		}
		used[b] = true
	}
	for b, ok := range used {
		if !ok {
			return l.locate(BossesFile, b, cellf("id", "name the boss in a zone of zones.yaml, or remove it", "no zone ends with %s", c.Bosses[b].ID))
		}
	}
	if cols, _ := c.Layouts[LayoutBoss].FindAll(GlyphBoss); len(cols) != 1 {
		return &loaderr.Error{File: dataPath(LayoutsDir + "/" + LayoutBoss + ".yaml"), Field: "tiles", Problem: fmt.Sprintf("%d boss places (B)", len(cols)), Expected: "one B where the boss stands", Fix: "mark the boss's place with one B"}
	}
	p := &c.Player
	jump := p.JumpSpeed * p.JumpSpeed / (2 * p.Gravity)
	// runOut is the windup the hero needs to run out from under a strike width points wide.
	runOut := func(width int) time.Duration {
		return time.Duration(float64(float32(width+p.Width)/2/p.RunSpeed) * float64(time.Second))
	}
	for i := range c.Bosses {
		b := &c.Bosses[i]
		room := c.Layouts[b.Layout()]
		if room == nil {
			return l.locate(BossesFile, i, cellf("room", "name a room of data/rooms/ without its extension", "no layout %q", b.Layout()))
		}
		if b.Behavior == "" {
			continue
		}
		if cols, _ := room.FindAll(GlyphBoss); len(cols) != 1 {
			return l.locate(BossesFile, i, cellf("room", "mark the boss's place in its room with one B", "layout %q has %d boss places (B)", b.Layout(), len(cols)))
		}
		switch b.Behavior {
		case BossSurveyor:
			if err := c.checkSurveyor(l, i, room, runOut); err != nil {
				return err
			}
			continue
		case BossFloodgate:
			if err := c.checkFloodgate(l, i, room, runOut, jump); err != nil {
				return err
			}
			continue
		case BossCanopy:
			if err := c.checkCanopy(l, i, runOut, jump); err != nil {
				return err
			}
			continue
		case BossSundial:
			if err := c.checkSundial(l, i, room, runOut, jump); err != nil {
				return err
			}
			continue
		}
		if float32(b.WaveHeight) >= jump {
			return l.locate(BossesFile, i, cellf("waveHeight", "keep it below the hero's jump", "a %d-point shockwave is not lower than the hero's %.0f-point jump", b.WaveHeight, jump))
		}
		if need := runOut(b.PourWidth); b.BackflowWindup <= need {
			return l.locate(BossesFile, i, cellf("backflowWindup", "make it longer than the run out from under a pour", "backflowWindup %v is not longer than the %v the hero takes to run out of a %d-point pour", b.BackflowWindup, need.Round(time.Millisecond), b.PourWidth))
		}
		if err := c.checkPeal(l, i, jump); err != nil {
			return err
		}
	}
	return nil
}

// checkPeal refuses a tide bell row i whose peal the hero could not avoid: high waves a jump clears, which would make them low ones, high waves a dodge cannot pass within its invulnerability, and high waves coming before a dodge spent on the last one is back.
func (c *Content) checkPeal(l *loader, i int, jump float32) error {
	b := &c.Bosses[i]
	p := &c.Player
	if !b.Uses(MovePeal) {
		return nil
	}
	bad := func(field, fix, format string, args ...any) error {
		return l.locate(BossesFile, i, cellf(field, fix, format, args...))
	}
	if float32(b.HighWaveHeight) < jump {
		return bad("highWaveHeight", "make it at least the hero's jump, so the high waves call for a dodge", "a %d-point high wave is lower than the hero's %.0f-point jump", b.HighWaveHeight, jump)
	}
	if pass := time.Duration(float64(b.WaveWidth+p.Width) / float64(b.WaveSpeed) * float64(time.Second)); pass >= p.DodgeInvulnerable {
		return bad("waveWidth", "make the waves narrower or faster, so a dodge passes a high one", "a high wave takes %v to pass the hero, not less than the %v a dodge avoids hits", pass.Round(time.Millisecond), p.DodgeInvulnerable)
	}
	if 2*b.PealGap <= p.DodgeCooldown {
		return bad("pealGap", "make two gaps longer than the player's dodgeCooldown, so a dodge is back for each high wave", "high waves %v apart come within the %v dodge cooldown", 2*b.PealGap, p.DodgeCooldown)
	}
	return nil
}

// checkFloodgate refuses a floodgate row i whose moves the hero could not avoid in room: a slam that lands before the hero can run out from under it, gates a jump from the ground clears, which the design leaves to the upper ledges alone, or no ledge above the gates once the second phase drops the highest row of them.
func (c *Content) checkFloodgate(l *loader, i int, room *Room, runOut func(int) time.Duration, jump float32) error {
	b := &c.Bosses[i]
	bad := func(field, fix, format string, args ...any) error {
		return l.locate(BossesFile, i, cellf(field, fix, format, args...))
	}
	if c.Enemy(b.Summon) == nil {
		return bad("summon", "name an enemy of enemies.yaml by its id", "no enemy %q", b.Summon)
	}
	if need := runOut(b.SlamWidth); b.SlamWindup <= need {
		return bad("slamWindup", "make it longer than the run out from under an arm", "slamWindup %v is not longer than the %v the hero takes to run out of a %d-point arm", b.SlamWindup, need.Round(time.Millisecond), b.SlamWidth)
	}
	if b.Uses(MoveClap) {
		// Between claps the arms rest on the ground for the first third of the windup, which may stand in the way out.
		if need := runOut(b.SlamWidth); b.ClapWindup*2/3 <= need {
			return bad("clapWindup", "make two thirds of it longer than the run out from under an arm", "clapWindup %v leaves %v once the arms rise, not longer than the %v the hero takes to run out of a %d-point arm", b.ClapWindup, b.ClapWindup*2/3, need.Round(time.Millisecond), b.SlamWidth)
		}
		if b.ClapApart-b.SlamWidth <= c.Player.Width {
			return bad("clapApart", "set the arms further apart than slamWidth and the hero's width", "arms %d wide coming down %d apart leave no room for the %d-point hero between them", b.SlamWidth, b.ClapApart, c.Player.Width)
		}
		if floor := (len(room.Rows()[0]) - 2) * room.TileSize; b.ClapApart+b.SlamWidth > floor {
			return bad("clapApart", "set the arms closer, so both come down inside the room", "arms %d apart do not both fit the %d-point floor", b.ClapApart, floor)
		}
	}
	if float32(b.GateHeight) <= jump {
		return bad("gateHeight", "make it taller than the hero's jump so only the upper ledges clear it", "%d-point gates are no taller than the hero's %.0f-point jump", b.GateHeight, jump)
	}
	_, by, _ := room.Find(GlyphBoss)
	// top is the lowest row whose ledge the hero stands on above the gates.
	top := by + 1 - (b.GateHeight+room.TileSize-1)/room.TileSize
	rows := room.LedgeRows()
	if len(rows) < 2 || rows[1] > top {
		return bad("gateHeight", "lower the gates, or lay two rows of ledges (=) above them", "layout %q keeps no row of ledges above %d-point gates once its highest row falls", b.Layout(), b.GateHeight)
	}
	return nil
}

// flyers are the behaviors that keep to the air, as the canopy's claws must.
var flyers = []string{BehaviorDive, BehaviorShoot, BehaviorSwoop}

// checkCanopy refuses a canopy row i whose moves the hero could not avoid: a sweep too tall to jump, roots or machines that land before the hero can run out from under their shadows, a scatter of an enemy that cannot be placed, and claws that do not fly.
func (c *Content) checkCanopy(l *loader, i int, runOut func(int) time.Duration, jump float32) error {
	b := &c.Bosses[i]
	bad := func(field, fix, format string, args ...any) error {
		return l.locate(BossesFile, i, cellf(field, fix, format, args...))
	}
	if float32(b.SweepHeight) >= jump {
		return bad("sweepHeight", "keep it below the hero's jump", "a %d-point sweep is not lower than the hero's %.0f-point jump", b.SweepHeight, jump)
	}
	if need := runOut(b.RootWidth); b.RootWindup <= need {
		return bad("rootWindup", "make it longer than the run out from under a root", "rootWindup %v is not longer than the %v the hero takes to run out of a %d-point root", b.RootWindup, need.Round(time.Millisecond), b.RootWidth)
	}
	if need := runOut(b.ScatterWidth); b.ScatterWindup <= need {
		return bad("scatterWindup", "make it longer than the run out from under a falling machine", "scatterWindup %v is not longer than the %v the hero takes to run out of a %d-point landing", b.ScatterWindup, need.Round(time.Millisecond), b.ScatterWidth)
	}
	switch e := c.Enemy(b.Scatter); {
	case e == nil:
		return bad("scatter", "name an enemy of enemies.yaml by its id", "no enemy %q", b.Scatter)
	case e.Behavior == "" || e.Elite:
		return bad("scatter", "drop a regular enemy with a behavior", "%s is an elite or has no behavior", b.Scatter)
	}
	switch e := c.Enemy(b.Claw); {
	case e == nil:
		return bad("claw", "name an enemy of enemies.yaml by its id", "no enemy %q", b.Claw)
	case !slices.Contains(flyers, e.Behavior):
		return bad("claw", "name an enemy that flies: "+joinMoves(flyers), "%s does not fly", b.Claw)
	}
	return nil
}

// checkSundial refuses a sundial row i whose moves the hero could not avoid in room: a gnomon too tall to jump, a shadow that outruns the hero, lit spots or gaps between pillars of light too narrow to stand in, light that falls before the hero can run out from under it, a stop of time signalled too briefly for a dodge spent as it shows to come back, platforms that turn out of the room or into the ground, and grades naming no palette stop.
func (c *Content) checkSundial(l *loader, i int, room *Room, runOut func(int) time.Duration, jump float32) error {
	b := &c.Bosses[i]
	p := &c.Player
	bad := func(field, fix, format string, args ...any) error {
		return l.locate(BossesFile, i, cellf(field, fix, format, args...))
	}
	if float32(b.GnomonHeight) >= jump {
		return bad("gnomonHeight", "keep it below the hero's jump", "a %d-point gnomon is not lower than the hero's %.0f-point jump", b.GnomonHeight, jump)
	}
	if b.ShadeSpeed >= p.RunSpeed {
		return bad("shadeSpeed", "keep it below the hero's runSpeed so the hero can walk out of the shadow", "a shadow at %v outruns the hero's %v", b.ShadeSpeed, p.RunSpeed)
	}
	if b.LitWidth <= p.Width {
		return bad("litWidth", "make the lit spots wider than the hero", "%d-point lit spots cannot hold the %d-point hero", b.LitWidth, p.Width)
	}
	if b.LightSpacing-b.LightWidth <= p.Width {
		return bad("lightSpacing", "leave more than the hero's width between pillars of light", "pillars %d wide and %d apart leave no room for the %d-point hero", b.LightWidth, b.LightSpacing, p.Width)
	}
	if need := runOut(b.LightWidth); b.LightWindup <= need {
		return bad("lightWindup", "make it longer than the run out from under a pillar of light", "lightWindup %v is not longer than the %v the hero takes to run out of a %d-point pillar", b.LightWindup, need.Round(time.Millisecond), b.LightWidth)
	}
	if b.StopWindup <= p.DodgeCooldown {
		return bad("stopWindup", "make it longer than the player's dodgeCooldown, so a dodge spent as it shows is back in time", "stopWindup %v is not longer than the %v dodge cooldown", b.StopWindup, p.DodgeCooldown)
	}
	for _, id := range b.Grades {
		if c.PaletteStop(id) == nil {
			return bad("grades", "name stops of palettes.yaml by their id", "no palette stop %q", id)
		}
	}
	bx, by, _ := room.Find(GlyphBoss)
	rows := room.Rows()
	tile := float32(room.TileSize)
	floor := float32(by+1) * tile
	cx, cy := (float32(bx)+0.5)*tile, floor-float32(b.Aloft)-float32(b.Height)/2
	r, w := float32(b.DialRadius), float32(b.PlatformWidth)
	if cy-r < tile || cy+r > floor-float32(p.Height)-tile/2 || cx-r-w/2 < tile || cx+r+w/2 > float32(len(rows[0])-1)*tile {
		return bad("dialRadius", "keep the turning platforms inside the room and a hero's height over the ground", "platforms %v from the dial's middle leave the room or graze the ground", b.DialRadius)
	}
	return nil
}

// checkSurveyor refuses a surveyor row i whose moves the hero could not avoid in room.
func (c *Content) checkSurveyor(l *loader, i int, room *Room, runOut func(int) time.Duration) error {
	b := &c.Bosses[i]
	p := &c.Player
	bad := func(field, fix, format string, args ...any) error {
		return l.locate(BossesFile, i, cellf(field, fix, format, args...))
	}
	if b.ScanSpeed >= p.RunSpeed {
		return bad("scanSpeed", "keep it below the hero's runSpeed so the hero can reach cover ahead of it", "a scan at %v outruns the hero's %v", b.ScanSpeed, p.RunSpeed)
	}
	if need := runOut(b.TriangulateWidth); b.TriangulateWindup <= need {
		return bad("triangulateWindup", "make it longer than the run out from under the laser", "triangulateWindup %v is not longer than the %v the hero takes to run out of a %d-point laser", b.TriangulateWindup, need.Round(time.Millisecond), b.TriangulateWidth)
	}
	if need := runOut(b.StompWidth); b.StompWindup <= need {
		return bad("stompWindup", "make it longer than the run out from under the foot", "stompWindup %v is not longer than the %v the hero takes to run out of a %d-point foot", b.StompWindup, need.Round(time.Millisecond), b.StompWidth)
	}
	if cols, _ := room.FindAll(GlyphPillar); len(cols) == 0 && b.Uses(MoveScan) {
		return bad("room", "stand salt pillars (I) in the room to hide behind", "layout %q has no pillar to hide from the scan behind", b.Layout())
	}
	if b.Uses(MoveCross) && !room.pillarsApart(p.Width) {
		return bad("room", "stand two salt pillars (I) on the ground with more than the hero's width between them", "layout %q has no two pillars to hide from the cross between", b.Layout())
	}
	return nil
}
