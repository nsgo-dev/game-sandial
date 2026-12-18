package main

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/game-sandial/camera"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEveryFrameOfTheCommonAndInterfaceArtIsPackedInEveryTier(t *testing.T) {
	c := content.Default()
	frames := map[string][]string{
		partProjectiles: {"arrow", "piercing-arrow", "hook", "chain", "shockwave-01", "shockwave-02"},
		partEffects:     {"slow", "rust-stack", "salt-shell", "quicksand", "sandstorm", "poison-fog"},
		partRooms:       roomProps(c),
		partHUD:         {"health-frame", "health-fill", "boss-frame", "skill-dial", "skill-gnomon", "skill-ready", "pip", "pip-on"},
		partTouch:       {"stick-base", "stick-knob", "button", "button-pressed"},
		partIcons:       {"parts", "memories", "health", "shell", "back", "pause"},
		partRoute:       {"main-path", "branch", "chest", "event", "challenge", "boss", "death"},
		partCards:       {"relic-common", "relic-rare", "relic-legendary", "weapon", "fork", "focus"},
		partShop:        {"shelf", "shelf-sold", "focus", "awning"},
		"ui-panel":      {"panel", "button", "button-focus", "button-disabled", "tile", "tile-owned"},
		partResults:     {"ledger", "stamp-cleared", "stamp-fallen"},
		partCodex:       {"notebook", "unknown", "corner"},
		partMenu:        {"emblem"},
	}
	for i := range 4 {
		frames[partProjectiles] = append(frames[partProjectiles], fmt.Sprintf("boomerang-%02d", i+1))
	}
	for i := range markFrames {
		frames[partEffects] = append(frames[partEffects], fmt.Sprintf("hit-spark-%02d", i+1), fmt.Sprintf("dust-%02d", i+1))
	}
	for _, r := range c.Relics {
		frames[partRelics] = append(frames[partRelics], r.ID)
	}
	for _, w := range c.Weapons {
		frames[partWeapons] = append(frames[partWeapons], w.ID)
	}
	for _, tg := range c.Tags {
		frames[partTags] = append(frames[partTags], tg.ID)
	}
	// Each touch button but pause shows its action's icon.
	for _, ctl := range loadTouchLayout().Controls {
		if ctl.Kind == "button" && ctl.ID != ActionPause {
			frames[partTouch] = append(frames[partTouch], ctl.ID)
		}
	}
	art, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	// The afterimage has a frame for each of the gnomon blade's attack, up and down frames.
	for name, cl := range art.clips {
		if name == "gnomon-up" || name == "gnomon-down" || len(name) > 13 && name[:13] == "gnomon-attack" {
			for i := range cl.MS {
				frames[partEffects] = append(frames[partEffects], afterimageDir+cl.frameName(i)[:len(cl.frameName(i))-4])
			}
		}
	}
	if err := checkKit(kit, frames); err != nil {
		t.Fatal(err)
	}
}

func TestTheTagPipsCountTowardTheNextTier(t *testing.T) {
	c := content.Default()
	for _, tc := range []struct{ count, next, on, all int }{{3, 4, 3, 4}, {1, 2, 1, 2}, {0, 2, 0, 2}, {6, 6, 6, 6}} {
		on, all := tagPips(sim.TagProgress{Tag: &c.Tags[0], Count: tc.count, Next: tc.next})
		if on != tc.on || all != tc.all {
			t.Errorf("%d of %d shows %d of %d pips on, want %d of %d", tc.count, tc.next, on, all, tc.on, tc.all)
		}
	}
}

// TestScreenshotsOfTheCommonArt saves each weapon's skill under way, the rooms' props beside Ilo, and a relic choice and a shop over the run, on a desktop's and a phone's shape, for review: go tool nsgo test -target macos -run ScreenshotsOfTheCommonArt.
func TestScreenshotsOfTheCommonArt(t *testing.T) {
	setLanguage(langZh)
	viewport, _ := Project.Viewport()
	c := content.Default()
	g := newPalettes(c).at("coast", 0.5)
	type shot struct {
		name   string
		weapon string
		steps  int
		in     func(i int) sim.Input
		over   func(d *core.Drawing, run *sim.Run, ui core.Size)
		props  bool
	}
	skill := func(i int) sim.Input { return sim.Input{Skill: i == 0} }
	shots := []shot{
		{name: "knife-boomerang", weapon: "dagger", steps: 14, in: skill},
		{name: "bow-piercing", weapon: "longbow", steps: 40, in: func(i int) sim.Input { return sim.Input{Skill: i < 30} }},
		{name: "hammer-slam", weapon: "hammer", steps: 30, in: skill},
		{name: "chain-hook", weapon: "chain", steps: 10, in: skill},
		{name: "gnomon-echo", weapon: "gnomon_blade", steps: 50, in: func(i int) sim.Input {
			// She walks off the afterimage she left, then strikes for it to repeat.
			return sim.Input{Skill: i == 0, MoveX: float32(min(max(i-2, 0), 1)) * float32(boolInt(i < 30)), Attack: i >= 44 && i%3 == 0}
		}},
		{name: "props", weapon: "dagger", steps: 1, in: func(int) sim.Input { return sim.Input{} }, props: true},
		{name: "choice", weapon: "dagger", steps: 1, in: func(int) sim.Input { return sim.Input{} }, over: func(d *core.Drawing, run *sim.Run, ui core.Size) {
			ch := sim.Choice{Title: "选择一件遗物", Options: []sim.Option{{Kind: sim.OptionRelic, Relic: c.Relic("quicksand_bell")}, {Kind: sim.OptionRelic, Relic: &c.Relics[30]}, {Kind: sim.OptionWeapon, Weapon: c.Weapon("hammer")}}, Cursor: 1, Ready: true}
			for i := range c.Relics {
				if c.Relics[i].Rarity == content.Legendary {
					ch.Options[1].Relic = &c.Relics[i]
					break
				}
			}
			drawChoice(d, ch, c.Tags, float32(ui.Width), float32(ui.Height))
		}},
		{name: "fork", weapon: "dagger", steps: 1, in: func(int) sim.Input { return sim.Input{} }, over: func(d *core.Drawing, run *sim.Run, ui core.Size) {
			ch := sim.Choice{Title: "岔路", Options: []sim.Option{{Kind: sim.OptionMainPath}, {Kind: sim.OptionBranch, BranchRevealed: true, BranchKind: sim.RoomChest}, {Kind: sim.OptionBranch}}, Ready: true}
			drawChoice(d, ch, c.Tags, float32(ui.Width), float32(ui.Height))
		}},
		{name: "shop", weapon: "dagger", steps: 1, in: func(int) sim.Input { return sim.Input{} }, over: func(d *core.Drawing, run *sim.Run, ui core.Size) {
			s := sim.Shop{Shelves: []sim.Shelf{
				{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100},
				{Kind: content.ShelfRelic, Relic: c.Relic("hourglass_shard"), Price: 100, Sold: true},
				{Kind: content.ShelfWeaponOrRare, Weapon: c.Weapon("longbow"), Price: 150},
				{Kind: content.ShelfHeal, Heal: 25, Price: 60},
			}, RerollPrice: 45, Ready: true}
			drawShop(d, s, 80, c.Tags, float32(ui.Width), float32(ui.Height))
		}},
	}
	for _, size := range []struct {
		name string
		w, h core.Points
	}{{"desktop", 1280, 720}, {"phone", 844, 390}} {
		for _, sh := range shots {
			t.Run(size.name+"-"+sh.name, func(t *testing.T) {
				run, a := heroRun(t, sh.weapon)
				played(run, a, sh.steps, sh.in)
				z := newZoneAnim(mustZoneArt(t))
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, s core.Size) {
						layout := viewport.Layout(s)
						zoom := worldZoom(&run.Content().Camera, layout, s)
						pixels := layout.ScaleX * zoom * cx.Env().PixelRatio()
						a.tier, z.tier = a.art.tier(pixels, false), tierIndex(pixels, false)
						k := uiScale(layout.ScaleX)
						kit.world, kit.face = tierIndex(pixels, false), tierIndex(layout.ScaleX*k*cx.Env().PixelRatio(), false)
						viewport.Draw(d, s, func(d *core.Drawing, virtual core.Size) {
							w, h := float32(virtual.Width), float32(virtual.Height)
							cam := camera.New(&run.Content().Camera, w/zoom, h/zoom)
							cam.Follow(run)
							view := cam.View(run)
							drawWorld(d, run, view, zoom, g, a, z, 0)
							if sh.props {
								d.Save()
								d.Scale(zoom, zoom).Translate(-view.X, -view.Y)
								hx := run.Hero().Box.X
								ground := run.Hero().Box.Bottom()
								for i, name := range []string{"shop", "camp", "chest", "chest-open", "challenge-gate", "challenge-gate-open", eventFigure(c.Events[0].ID), eventFigure(c.Events[1].ID), eventFigure(c.Events[2].ID)} {
									drawRoomProp(d, name, hx+160+float32(i%5)*240, ground-float32(i/5)*260)
								}
								d.Restore()
							}
							d.Scale(k, k)
							ui := core.Size{Width: virtual.Width / core.Points(k), Height: virtual.Height / core.Points(k)}
							drawHUD(d, run, ui, false)
							if sh.over != nil {
								sh.over(d, run, ui)
							}
						})
					}}
				}, nsgotest.Size(size.w, size.h))
				app.Screenshot("art/" + size.name + "-" + sh.name)
			})
		}
	}
}

func mustZoneArt(t *testing.T) *zoneArt {
	t.Helper()
	z, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
