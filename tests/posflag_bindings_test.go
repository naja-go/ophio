package ophio_test

import (
	"testing"

	"github.com/naja-go/gpflag"
	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/providers/posflag"
)

// portSet builds a flag set holding one int flag, port, with a default of 8080.
// bind, when not nil, is called on the flag to give it a gpflag binding.
func portSet(t *testing.T, bind func(f *gpflag.Flag)) (*gpflag.FlagSet, *int) {
	t.Helper()

	fs := gpflag.NewFlagSet("app", gpflag.ContinueOnError)
	port := new(int)
	f := fs.NewVar(port, "port", 8080, "address to listen on")
	if bind != nil {
		bind(f)
	}
	return fs, port
}

// loadFlags parses args and loads the flag set onto a config that already holds
// values, as a config file provider would, and returns the resulting config.
func loadFlags(t *testing.T, args []string, fs *gpflag.FlagSet, cfg map[string]any) *ophio.Ophio {
	t.Helper()

	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse(%q): %v", args, err)
	}

	k := ophio.New(".")
	for key, val := range cfg {
		if err := k.Set(key, val); err != nil {
			t.Fatalf("Set(%q, %v): %v", key, val, err)
		}
	}
	if err := k.Load(posflag.Provider(fs, ".", k), nil); err != nil {
		t.Fatalf("Load: %v", err)
	}
	return k
}

// TestBoundFlagPrecedence pins how a flag resolved from a gpflag binding meets
// the values ophio already holds: the flag's value reaches ophio, because the
// flag and the flag set are one precedence system and ophio's map is another.
func TestBoundFlagPrecedence(t *testing.T) {
	tests := []struct {
		name    string
		cfg     map[string]any
		env     string
		args    []string
		bindEnv bool
		bindCfg any // non-nil to bind the flag to a config value
		want    any
		// wantFlag is the value of the flag itself where it differs from the
		// config: ophio keeps the value the flag did not override.
		wantFlag any
	}{
		{
			name:    "env binding beats the config file",
			cfg:     map[string]any{"port": 1111},
			env:     "9999",
			bindEnv: true,
			want:    9999,
		},
		{
			name:    "env binding is not a compiled-in default",
			env:     "9999",
			bindEnv: true,
			want:    9999,
		},
		{
			name:    "command line beats the config file and the environment",
			cfg:     map[string]any{"port": 1111},
			env:     "9999",
			args:    []string{"--port", "7777"},
			bindEnv: true,
			want:    7777,
		},
		{
			name:    "config binding beats the config file",
			cfg:     map[string]any{"port": 1111},
			bindCfg: 2222,
			want:    2222,
		},
		{
			name:    "config binding is not a compiled-in default",
			bindCfg: 2222,
			want:    2222,
		},
		{
			name:    "command line beats a config binding",
			cfg:     map[string]any{"port": 1111},
			args:    []string{"--port", "7777"},
			bindCfg: 2222,
			want:    7777,
		},
		{
			name:     "config file beats the default",
			cfg:      map[string]any{"port": 1111},
			want:     1111,
			wantFlag: 8080,
		},
		{
			name: "default is merged when nothing else sets the key",
			want: 8080,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("APP_PORT", tt.env)
			}

			fs, port := portSet(t, func(f *gpflag.Flag) {
				if tt.bindEnv {
					f.BindEnv("APP_PORT")
				}
				if tt.bindCfg != nil {
					val := tt.bindCfg
					f.BindConfig(func(string) any { return val }, "port")
				}
			})

			k := loadFlags(t, tt.args, fs, tt.cfg)

			if got := k.Get("port"); got != tt.want {
				t.Errorf("Get(port) = %v, want %v", got, tt.want)
			}
			wantFlag := tt.want
			if tt.wantFlag != nil {
				wantFlag = tt.wantFlag
			}
			if got := any(*port); got != wantFlag {
				t.Errorf("flag port = %v, want %v", got, wantFlag)
			}
		})
	}
}

// sourceStub reports the keys a config already holds, like ophio.Ophio.Exists.
type sourceStub map[string]bool

func (s sourceStub) Exists(key string) bool { return s[key] }

// TestReadSource pins what Read puts in the conf map on its own, so the map a
// caller merges is right whether or not it passes an ophio instance.
func TestReadSource(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		bindEnv bool
		want    bool
	}{
		{name: "bound flag is read", env: "9999", bindEnv: true, want: true},
		{name: "default flag is not read", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("APP_PORT", tt.env)
			}

			fs, _ := portSet(t, func(f *gpflag.Flag) {
				if tt.bindEnv {
					f.BindEnv("APP_PORT")
				}
			})
			if err := fs.Parse(nil); err != nil {
				t.Fatalf("Parse: %v", err)
			}

			for _, op := range []posflag.OphioIntf{nil, sourceStub{"port": true}} {
				mp, err := posflag.Provider(fs, ".", op).Read()
				if err != nil {
					t.Fatalf("Read: %v", err)
				}
				if got := mp["port"] != nil; got != tt.want {
					t.Errorf("op=%v: port in map = %v, want %v", op, got, tt.want)
				}
			}
		})
	}
}

// TestReadCallback pins that a bound flag reaches the callbacks too: the
// binding check comes before the callbacks' results are merged, not after.
func TestReadCallback(t *testing.T) {
	t.Setenv("APP_PORT", "9999")

	fs, _ := portSet(t, func(f *gpflag.Flag) { f.BindEnv("APP_PORT") })
	if err := fs.Parse(nil); err != nil {
		t.Fatalf("Parse: %v", err)
	}

	op := sourceStub{"port": true}

	withValue, err := posflag.ProviderWithValue(fs, ".", op, func(key, value string) (string, any) {
		return key, value
	}).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := withValue["port"]; got != "9999" {
		t.Errorf("ProviderWithValue: port = %v, want %q", got, "9999")
	}

	withFlag, err := posflag.ProviderWithFlag(fs, ".", op, func(f *gpflag.Flag) (string, any) {
		return f.Name, posflag.FlagVal(f)
	}).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := withFlag["port"]; got != 9999 {
		t.Errorf("ProviderWithFlag: port = %v, want %v", got, 9999)
	}
}
