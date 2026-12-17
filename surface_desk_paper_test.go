package widgetstyle

import (
	"strings"
	"testing"
)

func TestPaperIsWhiteWithoutBorderAndDeskIsAMidGrey(t *testing.T) {
	paper := strings.Join(rule{hasSurface: true, surface: Paper}.surfaceDecls(), " ")
	for _, want := range []string{"background-color: #ffffff;", "color: #1f1e26;", "border: 0;"} {
		if !strings.Contains(paper, want) {
			t.Errorf("Paper must emit %q, got %s", want, paper)
		}
	}
	desk := strings.Join(rule{hasSurface: true, surface: Desk}.surfaceDecls(), " ")
	if !strings.Contains(desk, "background-color: #7d7c85;") || strings.Contains(desk, "border:") {
		t.Errorf("Desk must be the mid grey and draw no border, got %s", desk)
	}
}

func TestCenterContentNeverPushesTallContentPastTheTop(t *testing.T) {
	decls := strings.Join(rule{centerContent: true}.placementDecls(0), " ")
	if !strings.Contains(decls, "justify-content: safe center;") || !strings.Contains(decls, "align-items: safe center;") {
		t.Fatalf("CenterContent must centre safely, got %s", decls)
	}
}
