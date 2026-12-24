package cssa_test

import (
	"bytes"
	"encoding/base64"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

const credID = "00112233445566778899aabbccddeeff"

func credSecret() string {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(0x40 + i)
	}
	return base64.RawURLEncoding.EncodeToString(k)
}

// TestCredentialFromEnvUnsets is row A2 (and Q1): MCP_CSSA_CREDENTIAL is read
// once and unset, a well-formed value parses, a malformed one is an error that
// never echoes the value, and the secret prints [REDACTED] in every form.
func TestCredentialFromEnvUnsets(t *testing.T) {
	t.Run("well-formed", func(t *testing.T) {
		t.Setenv(cssa.EnvCredential, credID+"."+credSecret())
		c, ok, err := cssa.CredentialFromEnv()
		if err != nil || !ok {
			t.Fatalf("FAIL well-formed: ok=%v err=%v", ok, err)
		}
		if _, still := os.LookupEnv(cssa.EnvCredential); still {
			t.Errorf("FAIL well-formed: %s still set after the read", cssa.EnvCredential)
		}
		want, _ := base64.RawURLEncoding.DecodeString(credSecret())
		if c.ID != credID || !bytes.Equal(c.Secret.Key(), want) {
			t.Errorf("FAIL well-formed: parsed %q and a different key", c.ID)
		}
		if _, ok, _ := cssa.CredentialFromEnv(); ok {
			t.Errorf("FAIL well-formed: a second read found the variable")
		}
	})
	malformed := map[string]string{
		"no dot":            credID + credSecret(),
		"short id":          credID[:31] + "." + credSecret(),
		"upper-case id":     strings.ToUpper(credID) + "." + credSecret(),
		"padded secret":     credID + "." + credSecret() + "=",
		"std alphabet":      credID + "." + strings.Repeat("+", 43),
		"secret of 31 byte": credID + "." + base64.RawURLEncoding.EncodeToString(make([]byte, 31)),
	}
	for name, v := range malformed {
		t.Run(name, func(t *testing.T) {
			t.Setenv(cssa.EnvCredential, v)
			_, ok, err := cssa.CredentialFromEnv()
			if err == nil || !ok || !errors.Is(err, cssa.ErrInvalid) {
				t.Fatalf("FAIL %s: ok=%v err=%v, want present and ErrInvalid", name, ok, err)
			}
			if _, still := os.LookupEnv(cssa.EnvCredential); still {
				t.Errorf("FAIL %s: %s still set after a malformed read", name, cssa.EnvCredential)
			}
			_, secret, _ := strings.Cut(v, ".")
			for _, part := range []string{v, secret, v[:16]} {
				if part != "" && strings.Contains(err.Error(), part) {
					t.Errorf("FAIL %s: the error %q echoes the value", name, err.Error())
				}
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		t.Setenv(cssa.EnvCredential, "")
		os.Unsetenv(cssa.EnvCredential)
		if _, ok, err := cssa.CredentialFromEnv(); ok || err != nil {
			t.Errorf("FAIL absent: ok=%v err=%v", ok, err)
		}
	})
	t.Run("secret redacts itself", func(t *testing.T) {
		c, err := cssa.ParseCredential(credID + "." + credSecret())
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "cred", c, "secret", c.Secret)
		js, _ := jsonv2.Marshal(c)
		forms := map[string]string{
			"%v": fmt.Sprintf("%v", c), "%+v": fmt.Sprintf("%+v", c), "%#v": fmt.Sprintf("%#v", c),
			"%s": fmt.Sprintf("%s", c.Secret), "%q": fmt.Sprintf("%q", c.Secret), "%x": fmt.Sprintf("%x", c.Secret),
			"slog": buf.String(), "json": string(js),
		}
		raw := string(c.Secret.Key())
		for form, s := range forms {
			if strings.Contains(s, credSecret()) || strings.Contains(s, raw) || strings.Contains(s, fmt.Sprintf("%x", c.Secret.Key())) {
				t.Errorf("FAIL %s prints the secret: %s", form, s)
			}
			if !strings.Contains(s, "[REDACTED]") {
				t.Errorf("FAIL %s does not print [REDACTED]: %s", form, s)
			}
		}
	})
}

// unsetForTest unsets name for the test, restoring it afterwards.
func unsetForTest(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

// TestExporterOptionsFromEnvNeedsBoth is row A30 (record pass 25): the
// endpoint without the credential, or the credential without the endpoint, is
// ErrInvalid naming both variables, with nil options and false, so nothing is
// exported; a lone credential is still unset first (A2). Both present is the
// control.
func TestExporterOptionsFromEnvNeedsBoth(t *testing.T) {
	cases := []struct {
		name               string
		endpoint, cred, ok bool
	}{
		{"endpoint without credential", true, false, false},
		{"credential without endpoint", false, true, false},
		{"both (control)", true, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			unsetForTest(t, cssa.EnvEndpoint)
			unsetForTest(t, cssa.EnvCredential)
			unsetForTest(t, cssa.EnvLogLevel)
			if c.endpoint {
				t.Setenv(cssa.EnvEndpoint, "test-endpoint")
			}
			if c.cred {
				t.Setenv(cssa.EnvCredential, credID+"."+credSecret())
			}
			o, ok, err := cssa.ExporterOptionsFromEnv()
			if _, still := os.LookupEnv(cssa.EnvCredential); still {
				t.Errorf("FAIL %s: %s still set after the read (A2)", c.name, cssa.EnvCredential)
			}
			if c.ok {
				if err != nil || !ok || o == nil || o.Endpoint != "test-endpoint" || o.Credential.ID != credID {
					t.Errorf("FAIL %s: options %+v, ok=%v, err=%v", c.name, o, ok, err)
				}
				return
			}
			if !errors.Is(err, cssa.ErrInvalid) {
				t.Fatalf("FAIL %s: err=%v, want ErrInvalid", c.name, err)
			}
			if o != nil || ok {
				t.Errorf("FAIL %s: options %+v and ok=%v beside the error, want nil and false", c.name, o, ok)
			}
			for _, v := range []string{cssa.EnvEndpoint, cssa.EnvCredential} {
				if !strings.Contains(err.Error(), v) {
					t.Errorf("FAIL %s: the error %q does not name %s", c.name, err.Error(), v)
				}
			}
			if strings.Contains(err.Error(), credSecret()) {
				t.Errorf("FAIL %s: the error echoes the secret", c.name)
			}
		})
	}
}
