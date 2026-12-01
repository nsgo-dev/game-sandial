package sim

import (
	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
)

// plant sets the surveyor's stomping foot down under the middle of its tripod, or the canopy's roots at the foot of its trunk; the other bosses have none.
func (b *boss) plant() {
	if b.row.Behavior == content.BossCanopy {
		w := b.tower.W / 2
		b.foot = physics.Box{X: b.x - w/2, Y: b.floor - w/4, W: w, H: w / 4}
		return
	}
	if b.row.Behavior != content.BossSurveyor {
		return
	}
	w := float32(b.row.StompWidth) / 2
	b.foot = physics.Box{X: b.x - w/2, Y: b.floor - w/3, W: w, H: w / 3}
}

// survey advances the surveyor's moves by a step: each windup marks where its move will land, the scan's and the falling laser's from its lens and the stomp's from its foot raised over the spot. After a stomp its head kneels for kneel, open to hits.
func (r *Run) survey() {
	b := r.boss
	b.age++
	row := b.row
	switch b.phase {
	case EnemyIdle:
		if b.age < b.wait {
			return
		}
		if b.move = r.nextSurvey(); b.move == "" {
			b.rest()
			return
		}
		b.setPhase(EnemyWindup)
		b.spots = []physics.Box{r.surveyZone(b.move)}
		if b.move == content.MoveStomp {
			z := b.spots[0]
			b.foot.X = z.X + (z.W-b.foot.W)/2
			b.foot.Y = z.Y - b.foot.H
		}
	case EnemyWindup:
		if b.age < b.windup(b.move) {
			return
		}
		zone := b.spots[0]
		b.spots = nil
		switch b.move {
		case content.MoveScan:
			w, h := float32(row.ScanWidth), float32(row.ScanHeight)
			// The laser comes in from the left wall, its front at the wall's inner face.
			b.hazards = append(b.hazards, hazard{
				box: physics.Box{X: r.tile - w, Y: b.floor - h, W: w, H: h}, dir: 1, speed: row.ScanSpeed,
				damage: row.ScanDamage, lingers: true, source: b.source(content.MoveScan),
			})
			b.setPhase(EnemyAttack)
		case content.MoveTriangulate:
			b.hazards = append(b.hazards, hazard{box: zone, left: steps(row.LaserTime), damage: row.TriangulateDamage, source: b.source(content.MoveTriangulate)})
			for p := range r.pillars {
				if r.pillars[p].health > 0 && overlaps(zone, r.pillars[p].box) {
					r.hitPillar(p)
				}
			}
			b.setPhase(EnemyAttack)
		case content.MoveStomp:
			if overlaps(r.body.Bounds(), zone) {
				r.hurt(Attack{Damage: row.StompDamage, Source: b.source(content.MoveStomp)})
			}
			fx := zone.X + zone.W/2
			r.collapse(fx-float32(row.Collapse), fx+float32(row.Collapse))
			r.stepTo(fx)
			b.sink()
			b.setPhase(EnemyRecover)
		}
	case EnemyAttack:
		if len(b.hazards) > 0 {
			return
		}
		b.rest()
	case EnemyRecover:
		if b.age >= steps(row.Kneel) {
			b.raise()
			b.rest()
		}
	}
}

// nextSurvey returns the next move of the pattern, passing over a scan while no pillar stands that it cannot shatter, which would leave nowhere to hide, or "" for a pattern of nothing else.
func (r *Run) nextSurvey() string {
	b := r.boss
	for range b.row.Pattern {
		move := b.row.Pattern[b.next]
		b.next = (b.next + 1) % len(b.row.Pattern)
		if move != content.MoveScan || r.scanStop() >= 0 {
			return move
		}
	}
	return ""
}

// surveyZone returns the ground move will strike: for a scan, from the left wall to the pillar that will stop it; for a laser or a stomp, the ground about the hero, kept inside the room's walls.
func (r *Run) surveyZone(move string) physics.Box {
	b := r.boss
	row := b.row
	rw, _ := r.Size()
	if move == content.MoveScan {
		h := float32(row.ScanHeight)
		end := rw - r.tile
		if p := r.scanStop(); p >= 0 {
			end = r.pillars[p].box.X
		}
		return physics.Box{X: r.tile, Y: b.floor - h, W: end - r.tile, H: h}
	}
	w, h := float32(row.TriangulateWidth), b.floor
	if move == content.MoveStomp {
		w, h = float32(row.StompWidth), float32(row.StompHeight)
	}
	hx, _ := r.body.Bounds().Center()
	x := max(r.tile+w/2, min(hx, rw-r.tile-w/2))
	return physics.Box{X: x - w/2, Y: b.floor - h, W: w, H: h}
}

// scanStop returns the pillar a scan would stop at, the leftmost standing on the boss's floor that a hit leaves standing, or -1 when the scan would shatter every one in its way.
func (r *Run) scanStop() int {
	b := r.boss
	at := -1
	for i, p := range r.pillars {
		if p.health > 1 && p.box.Bottom() == b.floor && (at < 0 || p.box.X < r.pillars[at].box.X) {
			at = i
		}
	}
	return at
}

// stepTo moves the tripod, its head and its foot so its middle stands over x, kept inside the room's walls.
func (r *Run) stepTo(x float32) {
	b := r.boss
	rw, _ := r.Size()
	half := b.tower.W / 2
	x = max(r.tile+half, min(x, rw-r.tile-half))
	dx := x - b.x
	b.x = x
	b.tower = b.tower.Translated(dx, 0)
	b.core.body.Body.Translate(dx, 0)
	b.plant()
}

// collapse cracks every whole slab of crust between x0 and x1, which then gives way as crust the hero stands on does.
func (r *Run) collapse(x0, x1 float32) {
	for i := range r.slabs {
		s := &r.slabs[i]
		if s.age < 0 && s.gone == 0 && s.box.X < x1 && x0 < s.box.Right() {
			s.age = 0
		}
	}
}
