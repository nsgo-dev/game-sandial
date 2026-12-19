package main

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo/core"
)

// The languages the game is written in. The content tables are written in Chinese, so English reads their text through content.en.yaml, which is keyed by the Chinese text itself.
const (
	langZh = "zh-Hans"
	langEn = "en"
)

// l10nDir holds the string tables: the interface's in every language, keyed by name, and the content tables' English, keyed by their Chinese.
const l10nDir = "l10n"

// catalog holds every string table under data/l10n/.
var catalog = loadCatalog()

// lang is the language the game shows, langZh or langEn.
var lang = langZh

// loadCatalog parses the string tables, which the tests keep valid.
func loadCatalog() *l10n.Catalog {
	c, err := parseCatalog(data.FS)
	if err != nil {
		panic(err)
	}
	return c
}

func parseCatalog(fsys fs.FS) (*l10n.Catalog, error) {
	cat := l10n.NewCatalog(langZh)
	files, err := fs.Glob(fsys, l10nDir+"/*.yaml")
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		t, err := l10n.ParseYAML(raw)
		if err != nil {
			return nil, loaderr.WithFile(err, path.Join("data", name))
		}
		for k, v := range t.Strings {
			cat.Set(t.Locale, k, v)
		}
	}
	return cat, nil
}

// setLanguage shows the game in l, langZh or langEn, and sets the fonts to shape its script.
func setLanguage(l string) {
	if l != langEn {
		l = langZh
	}
	lang = l
	font := "zh-CN"
	if l == langEn {
		font = "en"
	}
	for _, f := range []*core.Font{&smallFont, &titleFont, &hudFont, &zoneFont} {
		f.Language = font
	}
}

// systemLanguage returns the language closest to the device's preferred locale: Chinese for a Chinese locale, English otherwise.
func systemLanguage(env *core.Env) string {
	if strings.HasPrefix(strings.ToLower(env.Locale()), "zh") {
		return langZh
	}
	return langEn
}

// tr returns the interface string key in the language shown, filling each placeholder {name} from args given as name, value pairs.
func tr(key string, args ...any) string {
	var params []l10n.Arg
	for i := 0; i+1 < len(args); i += 2 {
		params = append(params, l10n.Param(fmt.Sprint(args[i]), args[i+1]))
	}
	return catalog.T(lang, key, params...)
}

// tx returns text from the content tables in the language shown: the text itself in Chinese, and its row of content.en.yaml in English. An enhanced enemy's name is its base name with a mark.
func tx(text string) string {
	if lang == langZh || text == "" {
		return text
	}
	if base, ok := strings.CutSuffix(text, content.EnhancedNameSuffix); ok {
		return tx(base) + tr("enemy.enhanced")
	}
	if catalog.Has(langEn, text) {
		return catalog.T(langEn, text)
	}
	return text
}

// describe returns what relic r does in the language shown, its numbers filled in.
func describe(r *content.Relic) string {
	return r.DescribeText(tx(r.Text))
}

// contentTexts returns every text of c that the game shows, which content.en.yaml must translate.
func contentTexts(c *content.Content) []string {
	var out []string
	add := func(s ...string) { out = append(out, s...) }
	for _, z := range c.Zones {
		add(z.Name, z.BossHint)
	}
	for _, p := range c.Passages {
		add(p.Story...)
	}
	for _, b := range c.Bosses {
		add(b.Name)
	}
	for _, e := range c.Enemies {
		if base, ok := strings.CutSuffix(e.Name, content.EnhancedNameSuffix); ok {
			add(base)
			continue
		}
		add(e.Name)
	}
	for _, d := range c.Dummies {
		add(d.Name)
	}
	for _, t := range c.Tags {
		add(t.Name)
	}
	for _, u := range c.Unlocks {
		add(u.Name)
	}
	for _, w := range c.Weapons {
		add(w.Name, w.Text)
	}
	for _, r := range c.Relics {
		add(r.Name, r.Text)
	}
	for _, ev := range c.Events {
		add(ev.Name, ev.Text)
		for _, ch := range ev.Choices {
			add(ch.Text)
		}
	}
	return out
}

// wrap breaks text into lines no wider than width: between words where the text has spaces, as English breaks, and between any two characters otherwise, as Chinese breaks.
func wrap(d *core.Drawing, text string, width float32, font core.Font) []string {
	if strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) }) || !strings.Contains(text, " ") {
		return wrapRunes(d, text, width, font)
	}
	var lines []string
	cur := ""
	for _, w := range strings.Fields(text) {
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if cur != "" && d.MeasureText(next, font) > width {
			lines = append(lines, cur)
			next = w
		}
		cur = next
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// wrapGuess breaks text as wrap does, judging each character's width from its script instead of measuring it, for layouts made without a drawing: a Chinese character a full em, anything else a little over half of one, a guess that errs wide.
func wrapGuess(text string, width float32, font core.Font) []string {
	guess := func(s string) float32 {
		w := float32(0)
		for _, r := range s {
			if unicode.Is(unicode.Han, r) || r >= 0xff00 || unicode.IsPunct(r) && r > 0x2e00 {
				w += float32(font.Size)
			} else {
				w += float32(font.Size) * 0.58
			}
		}
		return w
	}
	var lines []string
	cur := ""
	spaced := !strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) })
	for _, part := range splitWrap(text, spaced) {
		next := cur + part
		if cur != "" && guess(strings.TrimSpace(next)) > width {
			lines = append(lines, strings.TrimSpace(cur))
			next = strings.TrimLeft(part, " ")
		}
		cur = next
	}
	if cur = strings.TrimSpace(cur); cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// splitWrap splits text where a line may break: before each word where spaced, and between any two characters otherwise.
func splitWrap(text string, spaced bool) []string {
	if !spaced {
		var out []string
		for _, r := range text {
			out = append(out, string(r))
		}
		return out
	}
	var out []string
	for i, w := range strings.Fields(text) {
		if i > 0 {
			w = " " + w
		}
		out = append(out, w)
	}
	return out
}

func wrapRunes(d *core.Drawing, text string, width float32, font core.Font) []string {
	var lines []string
	var cur []rune
	for _, c := range text {
		// Punctuation stays at the end of the line it closes rather than opening the next.
		if len(cur) > 0 && !strings.ContainsRune("，。、；：！？）」』,.;:!?)", c) && d.MeasureText(string(append(cur, c)), font) > width {
			lines = append(lines, string(cur))
			cur = cur[:0]
		}
		cur = append(cur, c)
	}
	if len(cur) > 0 {
		lines = append(lines, string(cur))
	}
	return lines
}
