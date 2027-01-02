package track

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func texts(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func text(title, tabs, body string) string {
	return "---\ntitle: " + title + "\ntabs: " + tabs + "\n---\n" + body
}

func TestTranslations(t *testing.T) {
	const tabs = "[{title: Shell, type: terminal, hostname: vega}]"
	dir := texts(t, map[string]string{
		"01-one/assignment.md":   text("One", tabs, "# Task 1: Look\n# Task 2: Do\n"),
		"02-two/assignment.md":   text("Two", tabs, "Two"),
		"03-three/assignment.md": text("Three", tabs, "Three"),
		"01-one/check-vega":      "#!/bin/bash\n",

		"languages/es/01-one/assignment.md":   text("Uno", "[{title: Consola, type: terminal, hostname: evil, cmd: rm}]", "# Tarea 1: Mira\n# Tarea 2: Haz\n"),
		"languages/es/02-two/assignment.md":   text("Dos", "[]", "Dos"),
		"languages/it/01-one/assignment.md":   text("Uno", tabs, "# Compito 1: Guarda\n"),
		"languages/it/03-three/assignment.md": text("Tre", tabs, "Tre"),
		"languages/fr/README.md":              "nothing translated yet",
		"languages/en/01-one/assignment.md":   text("Uno", tabs, ""),
		"languages/English/x":                 "",
		"languages/README.md":                 "",
	})
	chapters, err := Load(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	all, problems := LoadTranslations(dir, chapters)
	if len(all) != 2 || all[0].Language != "es" || all[1].Language != "it" {
		t.Fatalf("%+v", all)
	}
	one := all[0].Chapters[0]
	if one.Language != "es" || one.Title != "Uno" || !strings.Contains(one.Body, "Mira") || !one.Has(Check) {
		t.Errorf("%+v", one)
	}
	// Only the title of a tab is a text.
	if tab := one.Tabs[0]; tab.Title != "Consola" || tab.Hostname != "vega" || tab.Cmd != "" {
		t.Errorf("%+v", tab)
	}
	if chapters[0].Tabs[0].Title != "Shell" || chapters[0].Language != Original {
		t.Errorf("the original changed: %+v", chapters[0])
	}
	for _, c := range []Chapter{all[0].Chapters[1], all[0].Chapters[2], all[1].Chapters[0]} {
		if c.Language != Original || c.Title == "Uno" || c.Title == "Dos" {
			t.Errorf("not the original: %+v", c)
		}
	}
	if c := all[1].Chapters[2]; c.Language != "it" || c.Title != "Tre" {
		t.Errorf("%+v", c)
	}
	var said strings.Builder
	for _, p := range problems {
		said.WriteString(p.Error() + "\n")
	}
	for _, want := range []string{"es/02-two/assignment.md: its tabs", "es/03-three/assignment.md: open", "it/01-one/assignment.md: it has 1 steps and the original 2", "languages/en: not the code", "languages/English: not the code"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("nothing about %q in\n%s", want, said.String())
		}
	}
}

func TestATrackInOneLanguage(t *testing.T) {
	dir := texts(t, map[string]string{"01-one/assignment.md": "One"})
	if all, problems := LoadTranslations(dir, nil); all != nil || problems != nil {
		t.Error(all, problems)
	}
}
