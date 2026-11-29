package sim

// gain adds n parts, raised by the relics that raise parts, and returns how many whole parts that came to; the fractions carry over to the next gain.
func (r *Run) gain(n float64) int {
	before := int(r.partsExact)
	r.partsExact += n * (1 + r.build.sum("parts_gain"))
	got := int(r.partsExact) - before
	r.parts += got
	return got
}

// earnRoom gives the parts of a beaten room, base parts of the economy table times its zone's incomeScale, such as combatParts for a combat room.
func (r *Run) earnRoom(base int) {
	if n := r.gain(float64(base) * r.Zone().IncomeScale); n > 0 {
		r.events = append(r.events, Event{Kind: EventParts, Parts: n})
	}
}
