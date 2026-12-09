package sdk

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// RunPluginUnixServer listens on a Unix domain socket (or TCP addr if listenAddr starts with ":" or contains ":")
// and gracefully shuts down on SIGINT/SIGTERM, removing the socket file on exit.
func RunPluginUnixServer(socketPath string, handler http.Handler) error {
	if strings.TrimSpace(socketPath) == "" {
		return errors.New("socket path is required")
	}

	var ln net.Listener
	var err error
	isUnix := !strings.Contains(socketPath, ":")

	if isUnix {
		if err := os.MkdirAll(filepath.Dir(socketPath), 0755); err != nil {
			return fmt.Errorf("mkdir socket dir: %w", err)
		}
		_ = os.Remove(socketPath)
		ln, err = net.Listen("unix", socketPath)
		if err != nil {
			return fmt.Errorf("listen unix %s: %w", socketPath, err)
		}
		_ = os.Chmod(socketPath, 0660)
		defer os.Remove(socketPath)
	} else {
		ln, err = net.Listen("tcp", socketPath)
		if err != nil {
			return fmt.Errorf("listen tcp %s: %w", socketPath, err)
		}
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	errCh := make(chan error, 1)
	go func() {
		log.Printf("plugin backend listening on %s", socketPath)
		errCh <- srv.Serve(ln)
	}()

	select {
	case sig := <-sigCh:
		log.Printf("received signal %v, shutting down plugin backend...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// RunBashScript executes a bash script with standard PATH and extra env vars, returning combined output.
func RunBashScript(ctx context.Context, scriptPath string, extraEnv []string, args ...string) (string, error) {
	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.CommandContext(ctx, "/bin/bash", cmdArgs...)
	cmd.Env = append(os.Environ(),
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
