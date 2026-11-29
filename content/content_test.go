package content

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/game/pkg/platformer"
	"github.com/oneo-me/game-test-02/data"
)

func TestDefaultContentLoads(t *testing.T) {
	c := Default()
	if c.Room == nil || c.Hero.Width == 0 || c.Movement.RunSpeed == 0 {
		t.Fatalf("Default() = %+v, want every table loaded", c)
	}
}

// TestDataFilesAreCanonical checks that each table is in the form its encoder writes, so a review shows only real edits.
func TestDataFilesAreCanonical(t *testing.T) {
	c := Default()
	for _, tc := range []struct {
		file string
		enc  func() ([]byte, error)
	}{
		{RoomFile, func() ([]byte, error) { return EncodeRoom(c.Room) }},
		{HeroFile, func() ([]byte, error) { return EncodeHero(c.Hero) }},
		{MovementFile, func() ([]byte, error) { return platformer.EncodeConfig(c.Movement) }},
	} {
		raw, err := fs.ReadFile(data.FS, tc.file)
		if err != nil {
			t.Fatal(err)
		}
		got, err := tc.enc()
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		if !bytes.Equal(raw, got) {
			t.Errorf("data/%s is not canonical; want:\n%s", tc.file, got)
		}
	}
}

func TestParseRoomRefusesBrokenRooms(t *testing.T) {
	const head = "version: 1\nname: Test\ntileSize: 60\ntiles: |\n"
	for name, tiles := range map[string]string{
		"no start":       "  #..E#\n  #####\n",
		"no exit":        "  #P..#\n  #####\n",
		"two starts":     "  #PPE#\n  #####\n",
		"floating start": "  #P.E#\n  #.###\n",
		"ragged rows":    "  #P.E#\n  ####\n",
		"unknown tile":   "  #P?E#\n  #####\n",
	} {
		if _, err := ParseRoom([]byte(head + tiles)); err == nil {
			t.Errorf("%s: ParseRoom accepted it", name)
		}
	}
	if _, err := ParseRoom([]byte(head + "  #P.E#\n  #####\n")); err != nil {
		t.Errorf("a valid room was refused: %v", err)
	}
	if _, err := ParseRoom([]byte(head + "  #P.E#\n  #####\nextra: 1\n")); err == nil {
		t.Error("ParseRoom accepted an unknown field")
	}
}

func TestLoadRefusesAHeroTooBigForTheRoom(t *testing.T) {
	fsys := fstest.MapFS{}
	for _, f := range []string{RoomFile, HeroFile, MovementFile} {
		b, err := fs.ReadFile(data.FS, f)
		if err != nil {
			t.Fatal(err)
		}
		fsys[f] = &fstest.MapFile{Data: b}
	}
	fsys[HeroFile] = &fstest.MapFile{Data: []byte("version: 1\nwidth: 60\nheight: 84\n")}
	if _, err := Load(fsys); err == nil || !strings.Contains(err.Error(), "gap") {
		t.Fatalf("Load = %v, want the hero refused as too wide", err)
	}
}

func FuzzParseRoom(f *testing.F) {
	raw, _ := fs.ReadFile(data.FS, RoomFile)
	f.Add(raw)
	f.Add([]byte("version: 1\nname: x\ntileSize: 60\ntiles: |\n  P.E\n  ###\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := ParseRoom(b)
		if err != nil {
			return
		}
		enc, err := EncodeRoom(r)
		if err != nil {
			t.Fatalf("a parsed room does not encode: %v", err)
		}
		again, err := ParseRoom(enc)
		if err != nil || *again != *r {
			t.Fatalf("the encoded room does not read back: %v", err)
		}
	})
}
