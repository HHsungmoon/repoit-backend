package core

import "time"

// *time.Time -> *string("YYYY-MM-DD")
func DatePtrToYMDPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}
