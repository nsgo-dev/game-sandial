package content

import (
	"strings"
	"testing"
)

func TestDefaultEventsCoverKindsAndOutcomes(t *testing.T) {
	c := Default()
	if len(c.Events) < 3 {
		t.Fatalf("got %d events, want at least 3 placeholder events", len(c.Events))
	}
	kinds := map[string]bool{}
	var hasParts, hasHealth, hasRelic, hasWeapon, hasMemories bool
	for _, ev := range c.Events {
		kinds[ev.Kind] = true
		for _, ch := range ev.Choices {
			if ch.Parts != 0 {
				hasParts = true
			}
			if ch.Health != 0 {
				hasHealth = true
			}
			if ch.Relic != "" {
				hasRelic = true
			}
			if ch.Weapon {
				hasWeapon = true
			}
			if ch.Memories > 0 {
				hasMemories = true
			}
		}
	}
	for _, k := range []string{EventCharacter, EventRuin, EventStory} {
		if !kinds[k] {
			t.Errorf("no event of kind %q in data/%s", k, EventsFile)
		}
	}
	if !hasParts || !hasHealth || !hasRelic || !hasWeapon || !hasMemories {
		t.Errorf("outcomes present: parts=%v health=%v relic=%v weapon=%v memories=%v; want all true",
			hasParts, hasHealth, hasRelic, hasWeapon, hasMemories)
	}
}

func TestLoadRefusesBadEvents(t *testing.T) {
	cases := []struct {
		name     string
		old, new string
		want     string
	}{
		{
			name: "an unknown event kind",
			old:  "kind: character",
			new:  "kind: portal",
			want: "unknown kind",
		},
		{
			name: "parts above eventPartsMax",
			old:  "parts: 30",
			new:  "parts: 99",
			want: "eventPartsMax",
		},
		{
			name: "memories above eventMemoriesMax",
			old:  "memories: 1",
			new:  "memories: 5",
			want: "memories",
		},
		{
			name: "unknown relic rarity",
			old:  "relic: common",
			new:  "relic: mythic",
			want: "unknown relic",
		},
		{
			name: "every choice has a cost",
			old:  "      - text: 打个招呼后离开",
			new:  "      - text: 打个招呼后离开\n        parts: -10",
			want: "every choice has a cost",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := edited(t, EventsFile, tc.old, tc.new)
			if tc.name == "every choice has a cost" {
				// Also make choice 2 costly so wandering_tinker has no free choice.
				fsys = edited(t, EventsFile, "      - text: 帮他整理工具箱\n        parts: 30\n      - text: 打个招呼后离开", "      - text: 帮他整理工具箱\n        parts: -10\n      - text: 打个招呼后离开\n        parts: -10")
			}
			_, err := Load(fsys)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v, want %q", err, tc.want)
			}
		})
	}
}
