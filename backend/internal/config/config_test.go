package config

import "testing"

func TestNormalizeImmichAPI(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"https://photos.example.com", "https://photos.example.com/api"},
		{"https://photos.example.com/", "https://photos.example.com/api"},
		{"https://photos.example.com/api", "https://photos.example.com/api"},
		{"https://photos.example.com/api/", "https://photos.example.com/api"},
		{"http://photos.example.com/immich", "http://photos.example.com/immich/api"},
	}
	for _, test := range tests {
		got, err := NormalizeImmichAPI(test.in)
		if err != nil {
			t.Fatalf("%s: %v", test.in, err)
		}
		if got != test.want {
			t.Fatalf("%s: got %s", test.in, got)
		}
	}

	if _, err := NormalizeImmichAPI("photos.example.com"); err == nil {
		t.Fatal("expected relative URL to fail")
	}
}
