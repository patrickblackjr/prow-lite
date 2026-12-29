package githubapi

import (
	"log/slog"
	"strings"

	"github.com/google/go-github/v71/github"
)

const holdLabel = "do-not-merge/hold"

func hold(command string, event *github.IssueCommentEvent, client *github.Client, logger *slog.Logger) {
	if strings.TrimSpace(command) != "/hold" {
		logger.Warn("invalid hold command", slog.String("command", command))
		return
	}
	addLabel(holdLabel, event, client, logger)
}

func unhold(command string, event *github.IssueCommentEvent, client *github.Client, logger *slog.Logger) {
	if strings.TrimSpace(command) != "/unhold" {
		logger.Warn("invalid unhold command", slog.String("command", command))
		return
	}
	deleteLabel(holdLabel, event, client, logger)
}
