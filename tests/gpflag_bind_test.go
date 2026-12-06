package ophio_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/naja-go/gpflag"
	"github.com/naja-go/ophio"
	"github.com/naja-go/ophio/parsers/yaml"
	"github.com/naja-go/ophio/providers/file"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bindYAML = `
server:
  listen: ":9000"
  port: 9000
  timeout: 1m30s
  hosts: [a.example.com, b.example.com]
  limits: {cpu: 2, memory: 512}
  debug: true
  workers: many
`

// Ophio.Get is the getter that gpflag's BindConfig takes, and a flag reads a
// config value by the same rules as Lookup reads it.
func TestGpflagBindConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.yaml")
	require.NoError(t, os.WriteFile(path, []byte(bindYAML), 0o600))
	t.Setenv("OPHIOTEST_TIMEOUT", "5s")

	k := ophio.New(".")
	fs := gpflag.NewFlagSet("app", gpflag.ContinueOnError)

	var (
		configFile string
		listen     string
		port       uint16
		timeout    time.Duration
		hosts      []string
		limits     map[string]int
		debug      bool
		missing    string
	)
	fs.NewVar(&configFile, "config", path, "config file")
	fs.NewVar(&listen, "listen", ":8090", "").BindConfig(k.Get, "server.listen")
	portFlag := fs.NewVar(&port, "port", uint16(8080), "").BindConfig(k.Get, "server.port")
	fs.NewVar(&timeout, "timeout", time.Second, "").BindEnv("OPHIOTEST_TIMEOUT").BindConfig(k.Get, "server.timeout")
	fs.NewVar(&hosts, "host", []string{"localhost"}, "").BindConfig(k.Get, "server.hosts")
	fs.NewVar(&limits, "limit", map[string]int{"cpu": 1}, "").BindConfig(k.Get, "server.limits")
	fs.NewVar(&debug, "debug", false, "").BindConfig(k.Get, "server.debug")
	missingFlag := fs.NewVar(&missing, "missing", "default", "").BindConfig(k.Get, "server.missing")

	// The config is loaded from the file that --config names.
	fs.SetConfigLoader(func() error {
		return k.Load(file.Provider(configFile), yaml.Parser())
	})

	require.NoError(t, fs.Parse([]string{"--listen", ":1"}))

	assert.Equal(t, ":1", listen, "the command line wins")
	assert.Equal(t, 5*time.Second, timeout, "the environment was bound before the config")
	assert.Equal(t, uint16(9000), port)
	assert.Equal(t, gpflag.SourceConfig, portFlag.Source())
	assert.Equal(t, []string{"a.example.com", "b.example.com"}, hosts)
	assert.Equal(t, map[string]int{"cpu": 2, "memory": 512}, limits)
	assert.True(t, debug)
	assert.Equal(t, "default", missing)
	assert.Equal(t, gpflag.SourceDefault, missingFlag.Source())

	// A flag and Lookup agree on the same value.
	lookedUp, err := k.Lookup[uint16]("server.port")
	require.NoError(t, err)
	assert.Equal(t, lookedUp, port)

	// And they reject the same value, with the same reason.
	var workers int
	fs = gpflag.NewFlagSet("app", gpflag.ContinueOnError)
	fs.NewVar(&workers, "workers", 1, "").BindConfig(k.Get, "server.workers")
	flagErr := fs.Parse(nil)
	_, lookupErr := k.Lookup[int]("server.workers")
	require.Error(t, flagErr)
	require.Error(t, lookupErr)
	assert.Contains(t, flagErr.Error(), "must be an integer")
	assert.Contains(t, lookupErr.Error(), "must be an integer")
}

// A config file that cannot be loaded is an error from Parse.
func TestGpflagConfigLoaderError(t *testing.T) {
	k := ophio.New(".")
	fs := gpflag.NewFlagSet("app", gpflag.ContinueOnError)
	fs.New("listen", ":8090", "")
	fs.Lookup("listen").BindConfig(k.Get, "server.listen")
	fs.SetConfigLoader(func() error {
		return k.Load(file.Provider(filepath.Join(t.TempDir(), "nope.yaml")), yaml.Parser())
	})

	err := fs.Parse(nil)
	_, ok := err.(*gpflag.ConfigLoadError)
	assert.True(t, ok, "got %v", err)
}
