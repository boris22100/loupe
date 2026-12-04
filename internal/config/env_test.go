package config

import "testing"

func TestEtendreEnvSecuriseEchappementDollar(t *testing.T) {
	t.Setenv("LOUPE_TEST_SECRET", "s3cr3t")
	got := etendreEnvSecurise("mot=$$brut&val=${LOUPE_TEST_SECRET}")
	want := "mot=$brut&val=s3cr3t"
	if got != want {
		t.Fatalf("attendu %q, reçu %q", want, got)
	}
}
