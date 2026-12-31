package telemetry

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"time"
)

// A CLI invocation may exit immediately after Start. Fill the pipe first:
// exec.Cmd's asynchronous stdin copy may otherwise die with the parent.
func start(cmd *exec.Cmd, b []byte) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	_, err = w.Write(b)
	w.Close()
	if err != nil {
		return err
	}
	cmd.Stdin = r
	// nil stdout/stderr are devnull. Do not keep the caller's output pipes open.
	configureChild(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

const deliveryArg = "--deliver"

// RunChild recognizes the private pipe protocol only on the telemetry subcommand.
func RunChild(args []string, version string) bool {
	if len(args) != 1 || args[0] != deliveryArg {
		return false
	}
	if st, err := os.Stdin.Stat(); err == nil && st.Mode()&os.ModeNamedPipe != 0 {
		deadline := time.AfterFunc(deliveryBudget, func() { os.Exit(0) })
		defer deadline.Stop()
		Deliver(os.Stdin, version)
	}
	return true
}

func launch(b []byte) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "telemetry", deliveryArg)
	// Do not carry project arguments, credentials or debugging options into the helper.
	cmd.Env = []string{}
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA", "SystemRoot", "USERPROFILE", "HTTPS_PROXY", "https_proxy", "NO_PROXY", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR", "ISOTOPO_TELEMETRY", "DO_NOT_TRACK", "DNT", "CI", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL"} {
		if v, ok := os.LookupEnv(k); ok {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	_ = start(cmd, b)
}

// Deliver accepts exactly one CLI envelope. Rebuild it with local values and
// check consent again, including after a reset while the child was starting.
func Deliver(in io.Reader, version string) {
	var e struct{ ID, Operation, Result string }
	b, err := io.ReadAll(io.LimitReader(in, 513))
	if err != nil || len(b) > 512 || json.Unmarshal(b, &e) != nil {
		return
	}
	canonical := payload(e.ID, "cli", e.Operation, e.Result, version)
	if len(canonical) == 0 || string(b) != string(canonical) {
		return
	}
	send(e.ID, canonical, deliveryBudget)
}
