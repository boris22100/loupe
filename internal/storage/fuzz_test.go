package storage

import "testing"

func FuzzParseDateSQLite(f *testing.F) {
	f.Add("2026-12-07T10:00:00Z", int64(1796637600))
	f.Add("2026-12-07 10:00:00.123456789+01:00", int64(1796637600000))
	f.Add("1796637600", int64(0))
	f.Add("1796637600123", int64(-1))
	f.Add("", int64(9223372036854775807))
	f.Add("pas-une-date", int64(-9223372036854775808))

	f.Fuzz(func(t *testing.T, s string, n int64) {
		if len(s) > 1024 {
			s = s[:1024]
		}
		_, _ = parseDateString(s)
		_, _ = parseDateSQLite(s)
		_, _ = parseDateSQLite([]byte(s))
		_, _ = parseDateSQLite(n)
		_, _ = parseDateSQLite(float64(n))
	})
}
