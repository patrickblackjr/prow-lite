package githubapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-github/v71/github"
	"github.com/migueleliasweb/go-github-mock/src/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloseIssue_Success(t *testing.T) {
	var gotState string
	called := false

	c := github.NewClient(mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.PatchReposIssuesByOwnerByRepoByIssueNumber,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				var req github.IssueRequest
				require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				gotState = req.GetState()
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"number":1,"state":"closed"}`))
			}),
		),
	))

	closeIssue(makeIssueCommentEvent("owner", "repo", 1, "/close"), c, discardLogger())
	assert.True(t, called)
	assert.Equal(t, "closed", gotState)
}

func TestCloseIssue_Failure(t *testing.T) {
	called := false
	c := github.NewClient(mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.PatchReposIssuesByOwnerByRepoByIssueNumber,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				mock.WriteError(w, http.StatusInternalServerError, "boom")
			}),
		),
	))

	closeIssue(makeIssueCommentEvent("owner", "repo", 1, "/close"), c, discardLogger())
	assert.True(t, called)
}

func TestReopenIssue_Success(t *testing.T) {
	var gotState string
	called := false

	c := github.NewClient(mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.PatchReposIssuesByOwnerByRepoByIssueNumber,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				var req github.IssueRequest
				require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				gotState = req.GetState()
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"number":1,"state":"open"}`))
			}),
		),
	))

	reopenIssue(makeIssueCommentEvent("owner", "repo", 1, "/reopen"), c, discardLogger())
	assert.True(t, called)
	assert.Equal(t, "open", gotState)
}

func TestReopenIssue_Failure(t *testing.T) {
	called := false
	c := github.NewClient(mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.PatchReposIssuesByOwnerByRepoByIssueNumber,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				mock.WriteError(w, http.StatusInternalServerError, "boom")
			}),
		),
	))

	reopenIssue(makeIssueCommentEvent("owner", "repo", 1, "/reopen"), c, discardLogger())
	assert.True(t, called)
}

func TestProcessComment_CloseAndReopenCommands(t *testing.T) {
	var states []string

	c := github.NewClient(mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.PatchReposIssuesByOwnerByRepoByIssueNumber,
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req github.IssueRequest
				require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				states = append(states, req.GetState())
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"number":1}`))
			}),
		),
	))

	event := makeIssueCommentEvent("owner", "repo", 1, "/close\n/reopen")
	ProcessComment(event, c, discardLogger())
	assert.Equal(t, []string{"closed", "open"}, states)
}
