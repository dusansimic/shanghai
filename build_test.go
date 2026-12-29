package shanghai

import (
	"strings"
	"testing"

	"github.com/dusansimic/shanghai/file"
	"github.com/dusansimic/shanghai/image"
	"github.com/dusansimic/shanghai/polytree"
)

func TestBuildTarget(t *testing.T) {
	tree := polytree.NewPolyTree()
	if err := tree.Add(image.NewImage("known", []string{"test"}, "", "", nil, nil)); err != nil {
		t.Fatal(err)
	}
	f := &file.File{Tree: tree, Groups: map[string][]string{"empty": {}}}

	for _, this := range []bool{false, true} {
		s := &session{f: f, this: this, dryRun: true}
		if err := s.Build("missing"); err == nil || !strings.Contains(err.Error(), "missing") {
			t.Errorf("this=%t: expected an error naming the missing image, got %v", this, err)
		}
		if err := s.Build("known"); err != nil {
			t.Errorf("this=%t: %v", this, err)
		}
	}

	s := &session{f: f, group: true, dryRun: true}
	if err := s.Build("missing"); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("expected an error naming the missing group, got %v", err)
	}
	if err := s.Build("empty"); err != nil {
		t.Errorf("expected an empty group to be valid, got %v", err)
	}
}
