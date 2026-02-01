package sys

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/domain"
	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/ports"
)

type LinuxSubscriberRepository struct {
	executor CommandExecutor
}

func NewLinuxSubscriberRepository(executor CommandExecutor) ports.SubscriberRepository {
	return &LinuxSubscriberRepository{executor: executor}
}

func (r *LinuxSubscriberRepository) GetByUsername(ctx context.Context, username string) (*domain.Subscriber, error) {
	idStr, _ := r.executor.Run(ctx, "id", "-u", username)
	id, _ := strconv.Atoi(idStr)

	expiry, err := r.getExpirationDate(ctx, username)
	if err != nil {
		expiry = time.Now().Add(time.Hour * 24 * 31)
	}

	limit := r.getConnectionLimit(ctx, username)

	return &domain.Subscriber{
		ID:              id,
		Username:        username,
		ExpiryDate:      expiry,
		ConnectionLimit: limit,
	}, nil
}

func (r *LinuxSubscriberRepository) getExpirationDate(ctx context.Context, username string) (time.Time, error) {
	output, err := r.executor.Run(ctx, "chage", "-l", username)
	if err != nil {
		return time.Time{}, err
	}

	re := regexp.MustCompile(`Account expires\s*:\s*(.*)`)
	matches := re.FindStringSubmatch(output)
	if len(matches) < 2 {
		return time.Time{}, fmt.Errorf("expiry date not found")
	}

	if strings.TrimSpace(matches[1]) == "never" {
		return time.Now().AddDate(100, 0, 0), nil
	}

	return time.Parse("Jan 02, 2006", matches[1])
}

func (r *LinuxSubscriberRepository) getConnectionLimit(ctx context.Context, username string) int {
	limit := 1

	out, err := r.executor.Run(ctx, "vps", "view", "-u", username)
	if err == nil {
		re := regexp.MustCompile(`connection_limit:\s*(\d+)`)
		matches := re.FindStringSubmatch(out)
		if len(matches) > 1 {
			if n, err := strconv.Atoi(matches[1]); err == nil {
				return n
			}
		}
	}

	out, err = r.executor.Run(ctx, "php", "/opt/DragonCore/menu.php", "printlim2", username)
	if err == nil {
		re := regexp.MustCompile(`\|\s*(\d+)`)
		matches := re.FindStringSubmatch(out)
		if len(matches) > 1 {
			if n, err := strconv.Atoi(matches[1]); err == nil {
				return n
			}
		}
	}

	data, err := os.ReadFile("/root/usuarios.db")
	if err == nil {
		re := regexp.MustCompile(fmt.Sprintf(`%s\s+(\d+)`, regexp.QuoteMeta(username)))
		matches := re.FindStringSubmatch(string(data))
		if len(matches) > 1 {
			if n, err := strconv.Atoi(matches[1]); err == nil {
				return n
			}
		}
	}

	return limit
}
