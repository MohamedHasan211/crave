package ui

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The page is one big script. A stray apostrophe inside a single-quoted string
// does not break one line: it breaks the whole file, and every screen renders
// blank. That happened once and reached a screenshot, so it is a test now.
func TestPageScriptParses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed here")
	}
	page := IndexPage()
	start := strings.Index(page, "<script>")
	end := strings.LastIndex(page, "</script>")
	if start < 0 || end < 0 || end <= start {
		t.Fatal("no script block in the page")
	}
	js := page[start+len("<script>") : end]

	tmp := t.TempDir() + "/page.js"
	if err := os.WriteFile(tmp, []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, "--check", tmp).CombinedOutput()
	if err != nil {
		t.Fatalf("the page script does not parse: %v\n%s", err, out)
	}
}

// Every screen the player can reach must draw something. These are the render
// functions; each one has to exist and to put text into the page.
func TestEveryScreenRendersText(t *testing.T) {
	page := IndexPage()
	screens := []string{
		"renderStart", "renderLead", "renderCard", "renderMenu", "renderHow",
		"renderCat", "renderRoom", "renderCards", "renderEditor", "renderPhotos",
	}
	for _, name := range screens {
		i := strings.Index(page, "function "+name+"(")
		if i < 0 {
			t.Errorf("%s is missing from the page", name)
			continue
		}
		body := page[i:]
		if j := strings.Index(body, "\nfunction "); j > 0 {
			body = body[:j]
		}
		if len(strings.TrimSpace(body)) < 80 {
			t.Errorf("%s is too small to draw a screen", name)
		}
		if !strings.Contains(body, "innerHTML") {
			t.Errorf("%s never writes to the page", name)
		}
	}
}

// No screen may claim something the game does not do, and nothing may still
// describe the model of the night that was removed.
func TestNoLeftoverClaims(t *testing.T) {
	page := strings.ToLower(IndexPage())
	banned := []string{
		"by chapter",
		"has chapters",
		"three chapters",
		"five chapters",
		"no ready cards",
		"every card is written by the two of you",
		"two doors",
		"the door you take",
		"which of the four endings",
		"no warm-up at all",
	}
	for _, b := range banned {
		if strings.Contains(page, b) {
			t.Errorf("the page still says %q", b)
		}
	}
}
