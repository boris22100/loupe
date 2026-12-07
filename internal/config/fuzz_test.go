package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func FuzzValiderConfigYAML(f *testing.F) {
	f.Add([]byte("general:\n  nom: Loupe\n  intervalle: 30s\ngroupes:\n  - nom: Web\n    sondes:\n      - id: s1\n        nom: Site\n        type: http\n        url: https://example.org\n"))
	f.Add([]byte("general:\n  intervalle: 0s\ngroupes: []\n"))
	f.Add([]byte("groupes:\n  - nom: Mail\n    sondes:\n      - id: m1\n        type: smtp\n        cible: mail.local:587\n        starttls: true\n"))
	f.Add([]byte(":::invalide:::["))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, brut []byte) {
		if len(brut) > 64*1024 {
			return
		}
		var cfg Config
		if err := yaml.Unmarshal(brut, &cfg); err != nil {
			return
		}
		finaliser(&cfg)
		_ = validerConfig(&cfg)
	})
}
