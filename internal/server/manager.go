package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type Manager struct {
	cmd     *exec.Cmd
	logFile *os.File
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Start(modelDir, host string, port int, logPath string) error {
	f, err := os.Create(logPath)
	if err != nil {
		return err
	}
	m.logFile = f

	args := []string{
		"-m", "sglang.launch_server",
		"--model-path", modelDir,
		"--host", host,
		"--port", fmt.Sprintf("%d", port),
		"--attention-backend", "fa3",
		"--mem-fraction-static", "0.8",
		"--context-length", "32768",
		"--enable-custom-logit-processor",
	}

	m.cmd = exec.Command("python3", args...)
	m.cmd.Stdout = f
	m.cmd.Stderr = f
	m.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	return m.cmd.Start()
}

func (m *Manager) WaitForHealth(url string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	healthURL := fmt.Sprintf("%s/health", url)
	client := &http.Client{Timeout: 2 * time.Second}

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("server start timeout")
		default:
			resp, err := client.Get(healthURL)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					return nil
				}
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func (m *Manager) Stop() {
	if m.cmd != nil && m.cmd.Process != nil {
		syscall.Kill(-m.cmd.Process.Pid, syscall.SIGKILL)
		m.cmd.Wait()
	}
	if m.logFile != nil {
		m.logFile.Close()
	}
}
