package gui

import "testing"

func TestMaskSecretsHidesSecretValues(t *testing.T) {
	cases := []struct{ name, line, want string }{
		{"json string", `  "MOSHI_TOKEN": "fake-token-1",`, `  "MOSHI_TOKEN": "••••••",`},
		{"json last field", `  "apiKey": "fake-key-2"`, `  "apiKey": "••••••"`},
		{"json password", `"password": "fake pass"`, `"password": "••••••"`},
		{"json escaped quote", `"secret": "fake\"quoted"`, `"secret": "••••••"`},
		{"json number", `"secret": 42,`, `"secret": ••••••,`},
		{"toml quoted", `api_key = "fake-sk-3"`, `api_key = "••••••"`},
		{"toml bare", `token = fake-4`, `token = ••••••`},
		{"yaml", `token: fake-5`, `token: ••••••`},
		{"yaml trailing comment", `token: fake-5 # rotate`, `token: •••••• # rotate`},
		{"env", `MOSHI_TOKEN=fake-6`, `MOSHI_TOKEN=••••••`},
		{"env export", `export ANTHROPIC_API_KEY=fake-7`, `export ANTHROPIC_API_KEY=••••••`},
		{"env quoted", `DB_PASSWORD="fake 8"`, `DB_PASSWORD="••••••"`},
		{"key with dashes", `x-api-key: fake-9`, `x-api-key: ••••••`},
		{"private key", `private_key = "fake-10"`, `private_key = "••••••"`},
		{"session key", `session_key=fake-11`, `session_key=••••••`},
		{"cookie", `"cookie": "fake=12"`, `"cookie": "••••••"`},
		{"credential", `credentials: fake-13`, `credentials: ••••••`},
		{"auth", `"auth": "fake-14"`, `"auth": "••••••"`},
		{"bearer header", `Authorization: Bearer fake.token-15`, `Authorization: Bearer ••••••`},
		{"bearer lowercase", `  -H "authorization: bearer fake-16"`, `  -H "authorization: bearer ••••••"`},
		{"bearer in json", `"Authorization": "Bearer fake-17"`, `"Authorization": "••••••"`},
		{"bearer quoted token", `Authorization: Bearer "fakeq"`, `Authorization: ••••••`},
		{"bearer token then more words", `Authorization: Bearer fakeA fakeB`, `Authorization: ••••••`},
		{"unterminated quote", `"token": "fake-18`, `"token": "••••••`},
		{"empty json value", `"token": "",`, `"token": "",`},
		{"empty env value", `TOKEN=`, `TOKEN=`},
		{"yaml multi-word value", `password: correct horse battery`, `password: ••••••`},
		{"yaml trailing comment after multi-word", `token: fake one # rotate`, `token: •••••• # rotate`},
		{"yaml basic auth", `Authorization: Basic fake1`, `Authorization: ••••••`},
		{"yaml token scheme", `Authorization: token fake-2`, `Authorization: ••••••`},
		{"header in curl", `  -H "Authorization: Basic fake3"`, `  -H "Authorization: ••••••`},
		{"bare value with comma", `password: p@ss,word`, `password: ••••••`},
		{"bare value with bracket", `password: a]b`, `password: ••••••`},
		{"env bare value with quote", `PASSWORD=ab"cd`, `PASSWORD=••••••`},
		{"yaml single quote with escaped quote", `token: 'it''s'`, `token: '••••••'`},
		{"json bare multi-word", `"token": fake pass,`, `"token": ••••••,`},
		{"json bare then another secret", `"secret": 42, "password": "fake-19"`, `"secret": ••••••, "password": "••••••"`},
		{"json bare before close brace", `{"token": 42}`, `{"token": ••••••}`},
		{"json array", `"tokens": ["fake1", "fake2"]`, `"tokens": ••••••`},
		{"json array with comma", `"tokens": ["fake1", "fake2"],`, `"tokens": ••••••,`},
		{"json nested array", `"tokens": [["fake1"], "fake2"], "x": 1`, `"tokens": ••••••, "x": 1`},
		{"json array with bracket in string", `"tokens": ["a]", "fake2"],`, `"tokens": ••••••,`},
		{"json unclosed array", `"tokens": ["fake1",`, `"tokens": ••••••`},
		{"json object under secret key", `"auth": {"user": "x", "token": "fake3"},`, `"auth": ••••••,`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maskSecrets(tc.line); got != tc.want {
				t.Errorf("maskSecrets(%q)\n got %q\nwant %q", tc.line, got, tc.want)
			}
		})
	}
}

func TestMaskSecretsLeavesOtherLinesUnchanged(t *testing.T) {
	lines := []string{
		``,
		`{`,
		`  "hooks": {`,
		`  "matcher": "Bash",`,
		`    "command": "moshi-hook claude stop",`,
		`  "model": "opus",`,
		`  "type": "command"`,
		`"Stop": [{"command": "moshi-hook claude stop"}]`,
		`"Notify": "other tool"`,
		`"Moshi": true`,
		`[auth]`,
		`auth:`,
		`token = `,
		`ANTHROPIC_BASE_URL=https://example.com`,
		`see the token docs at https://example.com/tokens`,
		`# a comment about secrets`,
	}
	for _, line := range lines {
		if got := maskSecrets(line); got != line {
			t.Errorf("maskSecrets(%q) = %q, want the line unchanged", line, got)
		}
	}
}
