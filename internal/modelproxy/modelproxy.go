// Package modelproxy runs the proxy through which the agent reaches the model (docs/sandbox.md,
// "The model proxy"): Envoy, outside the agent's container, on a Unix socket that is mounted into
// it. The proxy adds the model credential, so the agent never holds it.
package modelproxy

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"text/template"
	"time"
)

// image is Envoy's official image without a shell, v1.40.2, public, pinned by digest. It runs as
// user 65532.
const image = "docker.io/envoyproxy/envoy@sha256:09ca6f2140a61ad8df11779a4a30d52b48433d444466328494f9188c9c35eded"

//go:embed envoy.yaml
var configuration string

// filter decides which requests are forwarded.
//
//go:embed filter.lua
var filter string

// dkjson is the JSON decoder for filter: Lua has none. It is version 2.6 as published
// (http://dkolf.de/src/dkjson-lua.fsl/), under the MIT license in it.
//
//go:embed dkjson.lua
var dkjson string

// Proxy is the model proxy.
type Proxy struct {
	// Token is the model credential: the subscription's OAuth token (ADR 0003).
	Token string
	// Address is where api.anthropic.com answers, as host:port. Empty means there, port 443.
	Address string
	// CA is a PEM file of the authorities that may vouch for it. Empty means the public ones.
	CA string
}

// Running is a proxy that accepts requests.
type Running struct {
	// Socket is the path of its socket on the host.
	Socket string

	dir     string
	process *os.Process
	stopped chan error // gets the proxy's end
}

// AgentSocket is where Claude Code in the agent's container finds the proxy's socket.
const AgentSocket = "/run/proxy/model.sock"

// AgentEnv are the variables that Claude Code needs to reach the model through AgentSocket
// (docs/sandbox.md, "The model proxy").
var AgentEnv = []string{
	"ANTHROPIC_UNIX_SOCKET=" + AgentSocket,
	// In plain HTTP, which the proxy can read. The name is never looked up.
	"ANTHROPIC_BASE_URL=http://model.gateway",
	// Without a login it sends nothing. The proxy puts the real one in its place.
	"CLAUDE_CODE_OAUTH_TOKEN=placeholder",
	// It has no way to anything but the model.
	"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
	"DISABLE_AUTOUPDATER=1",
}

// Pull pulls the proxy's image. Podman's output goes to out.
func Pull(out io.Writer) error {
	cmd := exec.Command("podman", "pull", image)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pulling the model proxy's image: %w", err)
	}
	return nil
}

// Start starts the proxy and returns once it accepts requests. Its log, a line per request among
// it, goes to log until Stop.
func (p Proxy) Start(log io.Writer) (r *Running, err error) {
	if p.Token == "" {
		return nil, errors.New("the model proxy has no credential: the organization secret CLAUDE_CODE_OAUTH_TOKEN isn't given to this job")
	}
	config, err := p.config()
	if err != nil {
		return nil, err
	}
	// Only this user gets into dir; anyone may write the folder in it, so that Envoy's user, an id
	// that no account here has, can make the socket and this user can remove it.
	dir, err := os.MkdirTemp("", "model-proxy-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	sockets := filepath.Join(dir, "sockets")
	if err := errors.Join(os.Mkdir(sockets, 0o777), os.Chmod(sockets, 0o777)); err != nil {
		return nil, err
	}
	secret := "model-token-" + strings.ToLower(rand.Text())
	if err := podman(p.Token, "secret", "create", secret, "-"); err != nil {
		return nil, fmt.Errorf("handing the model proxy its credential: %w", err)
	}
	// Podman gave the container a copy by the time it runs.
	defer func() { err = errors.Join(err, podman("", "secret", "rm", secret)) }()
	args := []string{
		"run", "--rm",
		"--pull", "never",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only",
		"--secret", secret + ",target=/run/model-token,uid=65532,mode=0400",
		"--mount", "type=bind,src=" + sockets + ",dst=/run/proxy",
	}
	if p.CA != "" {
		// In place of the image's own.
		args = append(args, "--mount", "type=bind,src="+p.CA+",dst=/etc/ssl/certs/ca-certificates.crt,ro")
	}
	args = append(args, image, "--config-yaml", config,
		"--concurrency", "1", "--disable-hot-restart",
		// Envoy's main component warns at every start and stop.
		"--log-level", "warning", "--component-log-level", "main:error")
	cmd := exec.Command("podman", args...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	r = &Running{Socket: filepath.Join(sockets, "model.sock"), dir: dir, process: cmd.Process, stopped: make(chan error, 1)}
	go func() { r.stopped <- cmd.Wait() }()
	for {
		if conn, err := net.Dial("unix", r.Socket); err == nil {
			conn.Close()
			return r, nil
		}
		select {
		case err := <-r.stopped:
			return nil, fmt.Errorf("the model proxy stopped before it accepted requests: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Stop stops the proxy and removes its socket.
func (r *Running) Stop() error {
	// Podman passes the signal on to Envoy, which then stops in an orderly way.
	err := r.process.Signal(syscall.SIGTERM)
	return errors.Join(err, <-r.stopped, os.RemoveAll(r.dir))
}

// config is Envoy's configuration for the proxy.
func (p Proxy) config() (string, error) {
	if p.Address == "" {
		p.Address = "api.anthropic.com:443"
	}
	host, port, err := net.SplitHostPort(p.Address)
	if err != nil {
		return "", err
	}
	// A JSON string is a YAML string too.
	script, err := json.Marshal("local json = (function()\n" + dkjson + "\nend)()\n" + filter)
	if err != nil {
		return "", err
	}
	var config strings.Builder
	err = template.Must(template.New("envoy.yaml").Parse(configuration)).Execute(&config,
		struct{ Host, Port, Filter string }{host, port, string(script)})
	return config.String(), err
}

// podman runs podman with stdin as its standard input. The error holds its own message.
func podman(stdin string, args ...string) error {
	var message bytes.Buffer
	cmd := exec.Command("podman", args...)
	cmd.Stdin, cmd.Stderr = strings.NewReader(stdin), &message
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("podman %s: %w: %s", args[0], err, strings.TrimSpace(message.String()))
	}
	return nil
}
