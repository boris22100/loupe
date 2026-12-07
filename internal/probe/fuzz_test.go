package probe

import "testing"

func FuzzAnalyserBlueprintPangolin(f *testing.F) {
	f.Add([]byte("# org: bowiz\nproxy-resources:\n  app:\n    name: App\n    full-domain: app.example.org\n    protocol: http\n    ssl: true\n    targets:\n      - site: srv1\n        method: http\n        hostname: 127.0.0.1\n        port: 8080\n"))
	f.Add([]byte("proxy-resources:\n  raw:\n    protocol: tcp\n    targets: []\n"))
	f.Add([]byte("---\n{invalid yaml"))
	f.Add([]byte(""))

	f.Fuzz(func(t *testing.T, brut []byte) {
		if len(brut) > 128*1024 {
			return
		}
		_, _ = AnalyserBlueprintPangolin(brut)
	})
}
