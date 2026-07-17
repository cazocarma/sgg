package main

import "testing"

func TestAuthRemoteURL(t *testing.T) {
	cases := []struct {
		name    string
		repoURL string
		token   string
		want    string
	}{
		{
			name:    "sin token no cambia",
			repoURL: "https://github.com/greenvic_ti/sgg.git",
			token:   "",
			want:    "https://github.com/greenvic_ti/sgg.git",
		},
		{
			name:    "token + https inyecta credencial",
			repoURL: "https://github.com/greenvic_ti/sgg.git",
			token:   "TOKEN123",
			want:    "https://x-access-token:TOKEN123@github.com/greenvic_ti/sgg.git",
		},
		{
			name:    "token + url no https no cambia",
			repoURL: "git@github.com:greenvic_ti/sgg.git",
			token:   "TOKEN123",
			want:    "git@github.com:greenvic_ti/sgg.git",
		},
	}
	for _, c := range cases {
		if got := authRemoteURL(c.repoURL, c.token); got != c.want {
			t.Errorf("%s: authRemoteURL(%q, %q)=%q want %q", c.name, c.repoURL, c.token, got, c.want)
		}
	}
}
