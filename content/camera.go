package content

// CameraFile is the one-row table of the camera.
const CameraFile = "camera.yaml"

// Camera is the one-row table data/camera.yaml: how much of the world the view shows and how it follows the hero, in game points and game points per second.
type Camera struct {
	// Width and Height are the least of the world a desktop view shows; a screen of another shape shows more along its longer side. CompactWidth and CompactHeight are a compact screen's, one under CompactBelow view points tall, such as a phone's, which comes closer so the hero stays as easy to read.
	Width         float32 `table:"width"`
	Height        float32 `table:"height"`
	CompactWidth  float32 `table:"compactWidth"`
	CompactHeight float32 `table:"compactHeight"`
	CompactBelow  float32 `table:"compactBelow"`
	// Lead is how far ahead of the hero the view looks in the direction it travels, swinging over at LeadSpeed when it turns.
	Lead      float32 `table:"lead"`
	LeadSpeed float32 `table:"leadSpeed"`
	// DeadAbove and DeadBelow are how far the hero may rise above and drop below the view's focus in the air before the view follows, so a jump leaves the view still; on the ground the focus settles back on the hero at SettleSpeed.
	DeadAbove   float32 `table:"deadAbove"`
	DeadBelow   float32 `table:"deadBelow"`
	SettleSpeed float32 `table:"settleSpeed"`
	// TouchLift and TouchFloor bias the view while touch controls stand over the world, as shares of the view's height: the focus drops TouchLift below the hero, so the hero stands higher, and the view may pass TouchFloor below the room's bottom, so the ground stays above the controls.
	TouchLift  float32 `table:"touchLift"`
	TouchFloor float32 `table:"touchFloor"`
	// TitleDrift is how fast the scenery behind the title scene drifts by, in game points of camera travel a second, so its layers part slowly.
	TitleDrift float32 `table:"titleDrift"`
	// Placeholder marks numbers design.md leaves open, kept until play tunes them.
	Placeholder bool `table:"placeholder"`
}

func (c *Camera) validate() error {
	for _, f := range []cell{
		{"width", c.Width}, {"height", c.Height}, {"compactWidth", c.CompactWidth}, {"compactHeight", c.CompactHeight},
		{"compactBelow", c.CompactBelow}, {"leadSpeed", c.LeadSpeed}, {"settleSpeed", c.SettleSpeed},
		{"titleDrift", c.TitleDrift},
	} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %v is not positive", f.field, f.v)
		}
	}
	for _, f := range []cell{{"lead", c.Lead}, {"deadAbove", c.DeadAbove}, {"deadBelow", c.DeadBelow}} {
		if f.v < 0 {
			return cellf(f.field, "set it to zero or more", "%s %v is negative", f.field, f.v)
		}
	}
	for _, f := range []cell{{"touchLift", c.TouchLift}, {"touchFloor", c.TouchFloor}} {
		if f.v < 0 || f.v >= 0.5 {
			return cellf(f.field, "set it from 0 up to under 0.5", "%s %v is not a share of the view under half", f.field, f.v)
		}
	}
	if c.Lead*2 >= c.CompactWidth {
		return cellf("lead", "keep it under half of compactWidth so the hero stays on screen", "lead %v is half of compactWidth %v or more", c.Lead, c.CompactWidth)
	}
	if c.DeadAbove+c.DeadBelow >= c.CompactHeight/2 {
		return cellf("deadAbove", "keep deadAbove and deadBelow together under half of compactHeight", "deadAbove %v and deadBelow %v leave the hero too near the edge", c.DeadAbove, c.DeadBelow)
	}
	return nil
}
