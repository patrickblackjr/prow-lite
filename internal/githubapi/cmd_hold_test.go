package githubapi

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-github/v71/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type holdRequest struct {
	method string
	path   string
	body   []byte
}

type holdTransport struct {
	requests []holdRequest
}

func (t *holdTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		defer func() { _ = req.Body.Close() }()
		var err error
		body, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
	}
	t.requests = append(t.requests, holdRequest{method: req.Method, path: req.URL.Path, body: body})

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader("[]")),
		Request:    req,
	}, nil
}

func TestProcessComment_HoldCommands(t *testing.T) {
	for name, body := range map[string]string{
		"plain":               "/hold\n/unhold",
		"CRLF":                "/hold\r\n/unhold\r\n",
		"trailing whitespace": "/hold   \n/unhold  ",
	} {
		t.Run(name, func(t *testing.T) {
			transport := &holdTransport{}
			client := github.NewClient(&http.Client{Transport: transport})
			ProcessComment(makeIssueCommentEvent("owner", "repo", 7, body), client, discardLogger())

			require.Len(t, transport.requests, 2)
			add, remove := transport.requests[0], transport.requests[1]
			assert.Equal(t, http.MethodPost, add.method)
			assert.Equal(t, "/repos/owner/repo/issues/7/labels", add.path)
			assert.JSONEq(t, `["do-not-merge/hold"]`, string(add.body))

			assert.Equal(t, http.MethodDelete, remove.method)
			assert.Equal(t, "/repos/owner/repo/issues/7/labels/do-not-merge/hold", remove.path)
			assert.Empty(t, remove.body)
		})
	}
}

func TestProcessComment_HoldCommandsIgnoreLookalikes(t *testing.T) {
	transport := &holdTransport{}
	client := github.NewClient(&http.Client{Transport: transport})
	event := makeIssueCommentEvent("owner", "repo", 7, "/holder\n/unholdX\n/hold extra\n/unhold extra")
	ProcessComment(event, client, discardLogger())
	assert.Empty(t, transport.requests)
}
