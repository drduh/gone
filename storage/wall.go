package storage

import "github.com/drduh/gone/util"

// SetWall replaces Wall content, unless it changed since base was its sum.
func (s *Storage) SetWall(content, base string, modified WallMeta,
	limit int) (WallMeta, bool) {
	s.Lease.Lock()
	defer s.Lease.Unlock()

	if base != "" && base != util.Sum([]byte(s.WallContent)) &&
		content != s.WallContent {
		return s.WallMeta, false
	}

	s.WallContent = content
	s.WallModifiedTime = modified.WallModifiedTime
	s.WallModifiedTimeFmt = modified.WallModifiedTimeFmt
	s.WallModifiedUser = modified.WallModifiedUser
	s.countWall()
	s.wallCap(limit)

	return s.WallMeta, true
}

// WallSum identifies the Wall content a page was made with.
func (s Snapshot) WallSum() string {
	return util.Sum([]byte(s.WallContent))
}

// GetWall returns Wall content and metadata.
func (s *Storage) GetWall() (string, WallMeta) {
	s.Lease.RLock()
	defer s.Lease.RUnlock()

	return s.WallContent, s.WallMeta
}
