package render

import (
	"strings"
	"testing"

	ghrender "github.com/srz-zumix/go-gh-extension/pkg/render"
)

func TestRenderProjectDiffMarkdown(t *testing.T) {
	report := &ProjectDiffReport{
		SrcLabel: "source",
		DstLabel: "destination",
		Items: []ProjectItemDiffEntry{{
			Status:   ProjectDiffStatusSrcOnly,
			SrcTitle: "Only in source",
		}, {
			Status:   ProjectDiffStatusModified,
			SrcTitle: "Example",
			FieldDiffs: []ProjectFieldValueDiff{{
				FieldName: "Notes",
				SrcValue:  "line\n````\nlast line",
				DstValue:  "updated",
			}},
		}},
	}
	plain := ghrender.NewStringRenderer(nil)
	if err := RenderProjectDiff(&plain.Renderer, report); err != nil {
		t.Fatal(err)
	}
	if got := plain.Stdout.String(); !strings.HasPrefix(got, "--- source\n+++ destination\n") {
		t.Fatalf("unexpected plain diff:\n%s", got)
	}

	markdown := ghrender.NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	markdown.Renderer.Color = true
	if err := RenderProjectDiff(&markdown.Renderer, report); err != nil {
		t.Fatal(err)
	}
	want := "`````diff\n" + plain.Stdout.String() + "`````\n"
	if got := markdown.Stdout.String(); got != want {
		t.Errorf("Markdown diff = %q, want %q", got, want)
	}
}
