package sys

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/ports"
)

type SystemTunnelMonitor struct {
	executor CommandExecutor
}

func NewSystemTunnelMonitor(executor CommandExecutor) ports.TunnelMonitor {
	return &SystemTunnelMonitor{executor: executor}
}

func (m *SystemTunnelMonitor) CountActiveSessions(username string) (int, error) {
	sshCount, err := m.countSSH(username)
	if err != nil {
		sshCount = 0
	}

	vpnCount, err := m.countOpenVPN(username)
	if err != nil {
		vpnCount = 0
	}

	return sshCount + vpnCount, nil
}

func (m *SystemTunnelMonitor) countSSH(username string) (int, error) {
	out, err := m.executor.Run(context.Background(), "ps", "-u", username)
	if err != nil {
		return 0, err
	}

	lines := strings.Split(out, "\n")
	count := 0
	for _, line := range lines {
		if strings.Contains(line, "sshd") {
			count++
		}
	}
	return count, nil
}

func (m *SystemTunnelMonitor) countOpenVPN(username string) (int, error) {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:7505", 2*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	_, err = conn.Write([]byte("status\n"))
	if err != nil {
		return 0, err
	}

	buf := make([]byte, 4096)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := conn.Read(buf)
	if err != nil {
		return 0, err
	}
	output := string(buf[:n])

	count := strings.Count(output, username)
	if count > 0 {
		return count / 2, nil
	}
	return 0, nil
}
