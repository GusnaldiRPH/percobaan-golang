package main

import (
	"net/http/httptest"
	"testing"
)

func TestAlamatDasar(t *testing.T) {
	tests := []struct {
		nama    string
		baseURL string
		target  string
		ingin   string
	}{
		{
			nama:    "base url dengan path",
			baseURL: "http://localhost:8080/antrean",
			target:  "http://localhost:8080/petugas",
			ingin:   "http://localhost:8080",
		},
		{
			nama:    "base url tanpa skema",
			baseURL: "192.168.1.13:8080",
			target:  "http://localhost:8080/petugas",
			ingin:   "http://192.168.1.13:8080",
		},
		{
			nama:    "base url dengan slash penutup",
			baseURL: "https://contoh.test/",
			target:  "http://localhost:8080/petugas",
			ingin:   "https://contoh.test",
		},
		{
			nama:    "base url tidak valid",
			baseURL: "http://",
			target:  "http://contoh.test/petugas",
			ingin:   "http://contoh.test",
		},
		{
			nama:   "host non-lokal",
			target: "https://antrean.test/petugas",
			ingin:  "https://antrean.test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			t.Setenv("BASE_URL", tt.baseURL)
			r := httptest.NewRequest("GET", tt.target, nil)
			if got := alamatDasar(r); got != tt.ingin {
				t.Fatalf("alamatDasar() = %q, ingin %q", got, tt.ingin)
			}
		})
	}
}
