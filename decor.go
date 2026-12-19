package main

import (
	"fmt"
	"hash/fnv"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// A zone's decoration kit is packed into one atlas per part, each named <zone>-decor-<part>: the second sub-biome's tiles and scene, and the pieces of each kind.
const (
	decorTiles      = "tiles"
	decorScene      = "scene"
	kindProps       = "props"
	kindBreakables  = "breakables"
	kindForeground  = "foreground"
	kindLandmarks   = "landmarks"
	decorPartPrefix = "decor-"
)

var decorParts = []string{decorTiles, decorScene, kindProps, kindBreakables, kindForeground, kindLandmarks}

// decorKit is a zone's decoration kit, from its scene in data/scenes.yaml: Biome is the sub-biome its scene and tiles draw, and Pieces what dresses the level.
type decorKit struct {
	Biome  string       `yaml:"biome"`
	Pieces []decorPiece `yaml:"pieces"`
}

// decorPiece is one piece of a kit: its file under the folder of its kind, the sub-biome it belongs to or "" for both, and its pivot in 4K pixels, with the broken heap's own for a breakable. A hanging foreground piece comes down from the top of the view; a landmark stands on Layer, its foot Base 4K pixels below the layer's top.
type decorPiece struct {
	Name    string     `yaml:"name"`
	Kind    string     `yaml:"kind"`
	Biome   string     `yaml:"biome"`
	Pivot   [2]float32 `yaml:"pivot"`
	Broken  [2]float32 `yaml:"broken"`
	Hanging bool       `yaml:"hanging"`
	Layer   string     `yaml:"layer"`
	Base    float32    `yaml:"base"`
}

// frame names the piece's frame in its kind's atlas, or its broken heap's.
func (p *decorPiece) frame(broken bool) string {
	if broken {
		return p.Name + "-broken.png"
	}
	return p.Name + ".png"
}

// checkDecor reports a piece of the scene's kit whose kind, layer or frames the atlases do not hold.
func (art *zoneArt) checkDecor(s *scene) error {
	k := s.Decor
	for _, p := range k.Pieces {
		if !slices.Contains(decorParts[2:], p.Kind) {
			return fmt.Errorf("data/%s: %s's piece %s is of kind %q, not one of %v", scenesFile, s.Zone, p.Name, p.Kind, decorParts[2:])
		}
		if (p.Kind == kindLandmarks) != (p.Layer != "") || p.Layer != "" && !slices.ContainsFunc(s.Layers, func(l sceneLayer) bool { return l.Name == p.Layer && !l.Front }) {
			return fmt.Errorf("data/%s: %s's piece %s stands on layer %q; a landmark, and only one, stands on a layer behind the play", scenesFile, s.Zone, p.Name, p.Layer)
		}
		if err := art.packed(s.Zone, decorPartPrefix+p.Kind, p.frame(false)); err != nil {
			return err
		}
		if p.Kind == kindBreakables {
			if err := art.packed(s.Zone, decorPartPrefix+p.Kind, p.frame(true)); err != nil {
				return err
			}
		}
	}
	for _, l := range s.Layers {
		if err := art.packed(s.Zone, decorPartPrefix+decorScene, l.Name+".png"); err != nil {
			return err
		}
	}
	for _, t := range tileNames {
		if err := art.packed(s.Zone, decorPartPrefix+decorTiles, t+".png"); err != nil {
			return err
		}
	}
	return nil
}

// placedPiece is a piece standing in the level: the middle of its foot at x on the floor at y in the room's game points, or a landmark's middle along its layer at x.
type placedPiece struct {
	piece *decorPiece
	x, y  float32
}

// decorLayout is where the pieces of a kit stand in one level, which presentation lays out once from the level alone so every replay dresses it alike.
type decorLayout struct {
	level  *sim.Level
	pieces []placedPiece
	// broken is whether each breakable of pieces has been struck down, by its place in pieces.
	broken []bool
}

// Of a level's segments of path, each stands a few small props and a breakable on its floor; every other one a foreground piece in front of the play, and each one a landmark on the far or the middle layer in turn.
const (
	propsPerSegment = 2
	// pieceGap is how many tiles apart pieces, places and the segment's sides stand.
	pieceGap = 3
)

// layoutDecor stands kit's pieces in lv, picking for each segment of the main path among those of its sub-biome by a hash of the level and the segment.
func layoutDecor(kit *decorKit, s *scene, lv *sim.Level, tile float32, viewW float32) *decorLayout {
	out := &decorLayout{level: lv}
	rows := lv.Room.Rows()
	key := lv.Key()
	taken := map[int]bool{}
	for _, p := range lv.Places {
		for c := p.Col - pieceGap; c <= p.Col+pieceGap; c++ {
			taken[c] = true
		}
	}
	for _, g := range lv.Gates {
		for _, c := range g.Cols {
			for k := c - 1; k <= c+1; k++ {
				taken[k] = true
			}
		}
	}
	main := 0
	for si, seg := range lv.Segments {
		if seg.Kind == content.ChunkBranch {
			continue
		}
		h := fnv.New32a()
		fmt.Fprintf(h, "%s/%d", key, si)
		roll := h.Sum32()
		next := func() uint32 {
			roll ^= roll << 13
			roll ^= roll >> 17
			roll ^= roll << 5
			return roll
		}
		of := func(kind string) []*decorPiece {
			var in []*decorPiece
			for i := range kit.Pieces {
				if p := &kit.Pieces[i]; p.Kind == kind && (p.Biome == "" || p.Biome == seg.Biome) {
					in = append(in, p)
				}
			}
			return in
		}
		// floor returns a column of the segment whose top is bare ground, and the row of its surface, or false.
		floor := func() (int, int, bool) {
			w := seg.X1 - seg.X0 + 1 - 2*pieceGap
			if w <= 0 {
				return 0, 0, false
			}
			for range 8 {
				c := seg.X0 + pieceGap + int(next()%uint32(w))
				if taken[c] {
					continue
				}
				for r := 1; r <= seg.Y1; r++ {
					if rows[r][c] == content.GlyphGround && rows[r-1][c] == content.GlyphEmpty && (r < 2 || rows[r-2][c] == content.GlyphEmpty) {
						for k := c - pieceGap + 1; k < c+pieceGap; k++ {
							taken[k] = true
						}
						return c, r, true
					}
					if rows[r][c] != content.GlyphEmpty {
						break
					}
				}
			}
			return 0, 0, false
		}
		stand := func(kind string) {
			in := of(kind)
			if len(in) == 0 {
				return
			}
			p := in[next()%uint32(len(in))]
			if c, r, ok := floor(); ok {
				out.pieces = append(out.pieces, placedPiece{piece: p, x: (float32(c) + 0.5) * tile, y: float32(r) * tile})
			}
		}
		if seg.Kind != content.ChunkEntrance && seg.Kind != content.ChunkDoor {
			stand(kindBreakables)
		}
		for range propsPerSegment {
			stand(kindProps)
		}
		mid := (float32(seg.X0+seg.X1+1) / 2) * tile
		if main%2 == 1 {
			if in := of(kindForeground); len(in) > 0 {
				out.pieces = append(out.pieces, placedPiece{piece: in[next()%uint32(len(in))], x: mid + float32(next()%200) - 100})
			}
		}
		// A landmark stands where the view centered on its segment sees the middle of its layer.
		layer := []string{"far", "middle"}[main%2]
		var marks []*decorPiece
		for _, p := range of(kindLandmarks) {
			if p.Layer == layer {
				marks = append(marks, p)
			}
		}
		if len(marks) > 0 {
			scroll := float32(1)
			for _, l := range s.Layers {
				if l.Name == layer {
					scroll = l.Scroll
				}
			}
			out.pieces = append(out.pieces, placedPiece{piece: marks[next()%uint32(len(marks))], x: (mid-viewW/2)*scroll + viewW/2})
		}
		main++
	}
	out.broken = make([]bool, len(out.pieces))
	return out
}

// decorFor returns the layout of run's level for its zone's kit, laying it out anew for a new level, or nil outside a level or without a kit.
func (z *zoneAnim) decorFor(run *sim.Run) (*decorLayout, *scene) {
	if z == nil {
		return nil, nil
	}
	lv := run.Level()
	s := z.scene(sceneOf(run))
	if lv == nil || s == nil || s.Decor == nil {
		return nil, s
	}
	if z.decor == nil || z.decor.level != lv {
		z.decor = layoutDecor(s.Decor, s, lv, float32(run.Room().TileSize), run.Content().Camera.Width)
	}
	return z.decor, s
}

// stepDecor breaks the breakables the hero's strike reaches.
func (z *zoneAnim) stepDecor(run *sim.Run) {
	l, s := z.decorFor(run)
	if l == nil {
		return
	}
	strike := run.Hero().Strike
	if strike.W <= 0 {
		return
	}
	t := z.atlas(s.Zone, decorPartPrefix+kindBreakables)
	if t == nil {
		return
	}
	for i, p := range l.pieces {
		if p.piece.Kind != kindBreakables || l.broken[i] {
			continue
		}
		fr := t.atlas.Frames[p.piece.frame(false)]
		w, h := fr.Width/t.density, fr.Height/t.density
		box := physics.Box{X: p.x - w/2, Y: p.y - h, W: w, H: h}
		if strike.X < box.Right() && box.X < strike.Right() && strike.Y < box.Bottom() && box.Y < strike.Bottom() {
			l.broken[i] = true
		}
	}
}

// drawDecor draws the small props and breakables of run's level in view, standing on its floor behind the play.
func (z *zoneAnim) drawDecor(d *core.Drawing, run *sim.Run, view physics.Box) {
	l, s := z.decorFor(run)
	if l == nil {
		return
	}
	for i, p := range l.pieces {
		if p.piece.Kind != kindProps && p.piece.Kind != kindBreakables {
			continue
		}
		t := z.atlas(s.Zone, decorPartPrefix+p.piece.Kind)
		if t == nil || p.x < view.X-view.W/2 || p.x > view.Right()+view.W/2 {
			continue
		}
		pivot := p.piece.Pivot
		if l.broken[i] {
			pivot = p.piece.Broken
		}
		z.drawSprite(d, t, t.atlas.Frames[p.piece.frame(l.broken[i])], p.x, p.y, pivot[0]/2, pivot[1]/2, 1, nil, false)
	}
}

// drawLandmarks draws the landmarks of run's level standing on layer l, its top at top, scrolled by its share of camX.
func (z *zoneAnim) drawLandmarks(d *core.Drawing, run *sim.Run, l sceneLayer, camX, top, vw float32) {
	lay, s := z.decorFor(run)
	if lay == nil {
		return
	}
	t := z.atlas(s.Zone, decorPartPrefix+kindLandmarks)
	if t == nil {
		return
	}
	for _, p := range lay.pieces {
		if p.piece.Kind != kindLandmarks || p.piece.Layer != l.Name {
			continue
		}
		x := p.x - camX*l.Scroll
		if x < -vw || x > 2*vw {
			continue
		}
		z.drawSprite(d, t, t.atlas.Frames[p.piece.frame(false)], x, top+p.piece.Base/2, p.piece.Pivot[0]/2, p.piece.Pivot[1]/2, 1, nil, false)
	}
}

// foregroundScroll is how fast the foreground pieces pass, as the near layer they stand among.
const foregroundScroll = 1.3

// drawForegroundPieces draws the foreground pieces of run's level in front of the play: rising from below the main path's floor, or hanging from the top of the view, passing faster than the play.
func (z *zoneAnim) drawForegroundPieces(d *core.Drawing, run *sim.Run, camX, camY, vw float32) {
	l, s := z.decorFor(run)
	if l == nil {
		return
	}
	t := z.atlas(s.Zone, decorPartPrefix+kindForeground)
	if t == nil {
		return
	}
	floor := run.Horizon() - camY
	for _, p := range l.pieces {
		if p.piece.Kind != kindForeground {
			continue
		}
		// The piece passes the middle of the view as the view's middle passes its spot.
		x := (p.x-camX-vw/2)*foregroundScroll + vw/2
		if x < -vw/2 || x > vw*1.5 {
			continue
		}
		y := floor + 60
		if p.piece.Hanging {
			y = -20
		}
		z.drawSprite(d, t, t.atlas.Frames[p.piece.frame(false)], x, y, p.piece.Pivot[0]/2, p.piece.Pivot[1]/2, 1, nil, false)
	}
}

// biomeShare returns how much of the view around camera column cx, vw wide, shows sub-biome biome of run's level, from 0 to 1, so the scene of one sub-biome blends into the next's as the view passes from one stretch to the other.
func biomeShare(run *sim.Run, biome string, camX, vw float32) float32 {
	lv := run.Level()
	if lv == nil || biome == "" {
		return 0
	}
	t := float32(run.Room().TileSize)
	in := float32(0)
	for _, s := range lv.Segments {
		if s.Kind == content.ChunkBranch || s.Biome != biome {
			continue
		}
		x0, x1 := max(float32(s.X0)*t, camX), min(float32(s.X1+1)*t, camX+vw)
		if x1 > x0 {
			in += x1 - x0
		}
	}
	return min(1, in/vw)
}

// biomeAt returns the sub-biome of the segment of run's level at column c and row r, or "".
func biomeAt(lv *sim.Level, c, r int) string {
	for _, s := range lv.Segments {
		if c >= s.X0 && c <= s.X1 && r >= s.Y0 && r <= s.Y1 {
			return s.Biome
		}
	}
	// Under the main path beside a branch, the ground is the main path's above it.
	for _, s := range lv.Segments {
		if s.Kind != content.ChunkBranch && c >= s.X0 && c <= s.X1 {
			return s.Biome
		}
	}
	return ""
}

// kitTile reports whether the decoration kit's tiles draw the tile of run's level lv at column c and row r: ground or a ledge in a stretch of the kit's sub-biome.
func kitTile(run *sim.Run, lv *sim.Level, biome string, c, r int) bool {
	rows := run.Room().Rows()
	if r < 0 || r >= len(rows) || c < 0 || c >= len(rows[r]) || biomeAt(lv, c, r) != biome {
		return false
	}
	switch rows[r][c] {
	case content.GlyphGround, content.GlyphHidden, content.GlyphLedge:
		return true
	}
	return false
}
