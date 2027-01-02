package githubapi

import (
	"context"
	"log/slog"

	"github.com/google/go-github/v71/github"
)

func closeIssue(event *github.IssueCommentEvent, client *github.Client, logger *slog.Logger) {
	setIssueState("closed", event, client, logger)
}

func reopenIssue(event *github.IssueCommentEvent, client *github.Client, logger *slog.Logger) {
	setIssueState("open", event, client, logger)
}

func setIssueState(state string, event *github.IssueCommentEvent, client *github.Client, logger *slog.Logger) {
	ctx := context.Background()
	owner := event.GetRepo().GetOwner().GetLogin()
	repo := event.GetRepo().GetName()
	number := event.GetIssue().GetNumber()

	req := &github.IssueRequest{State: github.Ptr(state)}
	if _, _, err := client.Issues.Edit(ctx, owner, repo, number, req); err != nil {
		logger.Error("failed to update issue state", slog.String("state", state), slog.Int("number", number), slog.String("error", err.Error()))
		return
	}
	logger.Info("updated issue state", slog.String("state", state), slog.Int("number", number))
}
