package storage

import "testing"

// TestSetWallBase tests changed content is kept, unless no base is given.
func TestSetWallBase(t *testing.T) {
	old := Snapshot{WallContent: "old"}.WallSum()
	now := Snapshot{WallContent: "now"}.WallSum()

	for name, tt := range map[string]struct {
		base, content string
		want          bool
	}{
		"unchanged":        {now, "new", true},
		"changed":          {old, "new", false},
		"changed, clear":   {old, "", false},
		"changed, repeat":  {old, "now", true},
		"no base":          {"", "new", true},
		"meaningless base": {"x", "new", false},
	} {
		s := Storage{WallContent: "now",
			WallMeta: WallMeta{WallModifiedUser: "first"}}

		meta, ok := s.SetWall(tt.content, tt.base,
			WallMeta{WallModifiedUser: "second"}, 10)
		if ok != tt.want {
			t.Errorf("%s: saved = %v; want %v", name, ok, tt.want)
		}

		content, user := "now", "first"
		if tt.want {
			content, user = tt.content, "second"
		}

		if s.WallContent != content || meta.WallModifiedUser != user {
			t.Errorf("%s: wall = %q by %q; want %q by %q", name,
				s.WallContent, meta.WallModifiedUser, content, user)
		}
	}
}
