package sim

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// savedFields are the fields of Run that a Save holds or Resume rebuilds from it: what a run carries from room to room.
var savedFields = []string{
	"content", "unlocks", "locked", "seed", "saved", "route", "at", "side", "facing", "steps", "state", "held", "buffered", "vitals",
	"weapon", "skillAge", "skillClock", "aimThreshold", "gravity", "maxFall", "runSpeed", "killedBy", "parts", "partsExact",
	"build", "movement", "shells", "still", "sinceSkill", "airDodges", "airLeft", "spareDodges", "passRestored", "airJump", "airDodge", "bounceSpeed", "bounceShotReach",
	"memories", "handed", "banked", "zoneSteps", "seenEvents", "seen", "swing", "lvl",
	"waveRNG", "rewards", "relicRNG", "shopRNG", "procs", "bossRNG", "branchRNG",
}

// roomFields are the fields of Run that entering a room sets afresh, or that are only read after the move that sets them, so a Save leaves them out.
var roomFields = []string{
	"exitOpen", "waves", "wave", "nextWave", "waveGap", "spawnX", "spawnY", "room", "tile", "cols", "rows", "grid", "body", "ctrl", "exit",
	"attacks", "events", "afterimages", "blades", "arrows", "shockwaves", "hook", "echoHooks", "dash", "dashX", "dashY", "hop", "hopDir", "vaulting",
	"vaultBoost", "charging", "chargeDir", "slamming", "slamBoost", "stop", "freeze", "dummies", "signals", "dummyViews", "enemies",
	"enemyViews", "choice", "shop", "roomSkills", "passed", "pools", "echoes", "boss", "slabs", "waters", "pillars", "baskets",
	"platforms", "pulse", "roomAirShells", "storms", "trailX", "fogs", "grip", "lastMove", "hold", "challenge", "goals",
	"airJumps", "climb", "climbFrom", "climbTo", "dropFrom", "jumped", "stations", "lesson",
}

// TestEveryFieldOfARunIsSavedOrBelongsToItsRoom fails on a field added to Run without deciding whether a Save carries it, which would let a resumed run drift from the one saved.
func TestEveryFieldOfARunIsSavedOrBelongsToItsRoom(t *testing.T) {
	known := map[string]bool{}
	for _, f := range append(append([]string{}, savedFields...), roomFields...) {
		known[f] = true
	}
	rt := reflect.TypeFor[Run]()
	for i := range rt.NumField() {
		if name := rt.Field(i).Name; !known[name] {
			t.Errorf("Run.%s is in neither savedFields nor roomFields; save and resume it in save.go, or list it as set by entering a room", name)
		}
		delete(known, rt.Field(i).Name)
	}
	for f := range known {
		t.Errorf("%s is listed but Run has no such field", f)
	}
}

// roundTrip passes s through JSON, as a device keeps it.
func roundTrip(t *testing.T, s Save) Save {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var out Save
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestAResumedRunEntersItsRoomAsTheSavedRunDid walks a route through main-path and side rooms, taking what each offers, and resumes the save of every room: the resumed run must stand where the saved one did on entering it, with the same choice or shop on offer and the same save.
func TestAResumedRunEntersItsRoomAsTheSavedRunDid(t *testing.T) {
	// Built of rooms, the route has side rooms to resume in.
	c := roomsContent()
	for _, echo := range []int{0, c.MaxEcho()} {
		t.Run(fmt.Sprintf("echo %d", echo), func(t *testing.T) {
			resumeEveryRoom(t, c, Unlocks{All: true, Start: []string{"start_relic", "start_parts", "start_weapon"}, Weapon: "pole", Echo: echo})
		})
	}
}

// resumeEveryRoom walks a run of u as TestAResumedRunEntersItsRoomAsTheSavedRunDid does.
func resumeEveryRoom(t *testing.T, c *content.Content, u Unlocks) {
	r, err := StartWith(c, 5, u)
	if err != nil {
		t.Fatal(err)
	}
	sides := 0
	for rooms := 0; r.State() == Playing && rooms < 40; rooms++ {
		s, ok := r.Save()
		if !ok {
			t.Fatalf("room %d of a run has no save", r.Location().Room)
		}
		back, err := Resume(c, roundTrip(t, s))
		if err != nil {
			t.Fatalf("room %d: %v", r.Location().Room, err)
		}
		if got, _ := back.Save(); !reflect.DeepEqual(got, s) {
			t.Fatalf("room %d: resumed run saves\n%+v\nwant\n%+v", r.Location().Room, got, s)
		}
		if back.Location() != r.Location() || back.Hero() != r.Hero() || back.Parts() != r.Parts() || back.Memories() != r.Memories() || back.Weapon() != r.Weapon() {
			t.Fatalf("room %d: resumed at %+v %+v, want %+v %+v", r.Location().Room, back.Location(), back.Hero(), r.Location(), r.Hero())
		}
		if !reflect.DeepEqual(back.Relics(), r.Relics()) {
			t.Fatalf("room %d: resumed with relics %v, want %v", r.Location().Room, back.Relics(), r.Relics())
		}
		gotCh, _ := back.Choice()
		wantCh, _ := r.Choice()
		gotShop, _ := back.Shop()
		wantShop, _ := r.Shop()
		if !reflect.DeepEqual(gotCh, wantCh) || !reflect.DeepEqual(gotShop, wantShop) {
			t.Fatalf("room %d: resumed offering %+v %+v, want %+v %+v", r.Location().Room, gotCh, gotShop, wantCh, wantShop)
		}
		if gotCh, ok := back.Challenge(); ok {
			if wantCh, _ := r.Challenge(); gotCh != wantCh {
				t.Fatalf("room %d: resumed challenge %+v, want %+v", r.Location().Room, gotCh, wantCh)
			}
		}

		if k := r.Location().Kind; k == RoomCombat || k == RoomElite || k == RoomBoss || k == RoomChallenge {
			if r.choice != nil {
				// The start relics are offered on setting out, over the first room's fight.
				r.pick(0)
			}
			beatWaves(t, r)
		}
		if rooms == 0 {
			r.take(r.content.Relic("piggy_bank"))
		}
		r.parts += 40
		if r.choice != nil {
			r.pick(0)
		}
		r.shop = nil
		b, x := r.body.Bounds(), r.exit
		r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
		r.Step(Input{})
		if r.choice != nil && r.choice.branch != nil {
			r.pick(1)
			sides++
		}
	}
	if sides == 0 {
		t.Fatal("the route took no side branch to resume in")
	}
}

func TestOnlyARunInProgressAlongARouteHasASave(t *testing.T) {
	c := content.Default()
	one, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := one.Save(); ok {
		t.Error("a run of one room has a save")
	}
	r, err := Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	if s, ok := r.Save(); !ok || s.Room != 0 || s.Seed != 1 {
		t.Fatalf("a run just started saves %+v, %v; want room 0 of seed 1", s, ok)
	}
	r.end(Dead)
	if _, ok := r.Save(); ok {
		t.Error("a run that ended has a save")
	}
}

func TestResumeRefusesASaveTheContentCannotRestore(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 3)
	if err != nil {
		t.Fatal(err)
	}
	good, _ := r.Save()
	cases := map[string]func(s *Save){
		"route":  func(s *Save) { s.Route = append(s.Route[:1:1], "combat:gone") },
		"room":   func(s *Save) { s.Room = len(s.Route) },
		"side":   func(s *Save) { s.Side = true },
		"weapon": func(s *Save) { s.Weapon = "gone" },
		"relic":  func(s *Save) { s.Relics = []string{"gone"} },
		"health": func(s *Save) { s.Health = 0 },
		"stream": func(s *Save) { delete(s.Streams, "waves") },
		"echo":   func(s *Save) { s.Unlocks.Echo = 99 },
	}
	for name, spoil := range cases {
		s := roundTrip(t, good)
		spoil(&s)
		if _, err := Resume(c, s); err == nil || !strings.HasPrefix(err.Error(), "sim: ") {
			t.Errorf("%s: Resume of a spoiled save gave %v, want a sim error", name, err)
		}
	}
	if _, err := Resume(c, roundTrip(t, good)); err != nil {
		t.Fatalf("the unspoiled save: %v", err)
	}
}
