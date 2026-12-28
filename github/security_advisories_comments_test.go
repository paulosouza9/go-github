// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func testRepoAdvisoryComment() *RepoAdvisoryComment {
	date := &Timestamp{time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC)}
	return &RepoAdvisoryComment{
		ID:                new(int64(1)),
		NodeID:            new("n"),
		URL:               new("https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1"),
		HTMLURL:           new("https://github.com/o/r/security/advisories/GHSA-abcd-1234-efgh#advisory-comment-1"),
		AdvisoryURL:       new("https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh"),
		Body:              new("Looks good"),
		User:              &User{Login: new("octocat")},
		CreatedAt:         date,
		UpdatedAt:         date,
		AuthorAssociation: new("MEMBER"),
	}
}

func TestSecurityAdvisoriesService_ListRepositorySecurityAdvisoryComments(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"since": "2026-01-01T00:00:00Z", "page": "2", "per_page": "35"})
		fmt.Fprint(w, `[{
			"id": 1,
			"node_id": "n",
			"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1",
			"html_url": "https://github.com/o/r/security/advisories/GHSA-abcd-1234-efgh#advisory-comment-1",
			"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh",
			"body": "Looks good",
			"user": {"login": "octocat"},
			"created_at": "2026-01-02T15:04:05Z",
			"updated_at": "2026-01-02T15:04:05Z",
			"author_association": "MEMBER"
		}]`)
	})

	opts := &ListRepoAdvisoryCommentsOptions{
		Since:       new(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)),
		ListOptions: ListOptions{Page: 2, PerPage: 35},
	}
	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "o", "r", "GHSA-abcd-1234-efgh", opts)
	if err != nil {
		t.Errorf("SecurityAdvisories.ListRepositorySecurityAdvisoryComments returned error: %v", err)
	}

	want := []*RepoAdvisoryComment{testRepoAdvisoryComment()}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.ListRepositorySecurityAdvisoryComments mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListRepositorySecurityAdvisoryComments"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "\n", "\n", "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "o", "r", "GHSA-abcd-1234-efgh", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_CreateRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RepoAdvisoryCommentRequest{Body: "Looks good"}

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"body": "Looks good"}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{
			"id": 1,
			"node_id": "n",
			"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1",
			"html_url": "https://github.com/o/r/security/advisories/GHSA-abcd-1234-efgh#advisory-comment-1",
			"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh",
			"body": "Looks good",
			"user": {"login": "octocat"},
			"created_at": "2026-01-02T15:04:05Z",
			"updated_at": "2026-01-02T15:04:05Z",
			"author_association": "MEMBER"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", input)
	if err != nil {
		t.Errorf("SecurityAdvisories.CreateRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := testRepoAdvisoryComment()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.CreateRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_GetRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 1,
			"node_id": "n",
			"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1",
			"html_url": "https://github.com/o/r/security/advisories/GHSA-abcd-1234-efgh#advisory-comment-1",
			"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh",
			"body": "Looks good",
			"user": {"login": "octocat"},
			"created_at": "2026-01-02T15:04:05Z",
			"updated_at": "2026-01-02T15:04:05Z",
			"author_association": "MEMBER"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", 1)
	if err != nil {
		t.Errorf("SecurityAdvisories.GetRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := testRepoAdvisoryComment()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.GetRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", 1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", 1)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_UpdateRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RepoAdvisoryCommentRequest{Body: "Looks good"}

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"body": "Looks good"}`)
		fmt.Fprint(w, `{
			"id": 1,
			"node_id": "n",
			"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh/comments/1",
			"html_url": "https://github.com/o/r/security/advisories/GHSA-abcd-1234-efgh#advisory-comment-1",
			"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-abcd-1234-efgh",
			"body": "Looks good",
			"user": {"login": "octocat"},
			"created_at": "2026-01-02T15:04:05Z",
			"updated_at": "2026-01-02T15:04:05Z",
			"author_association": "MEMBER"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", 1, input)
	if err != nil {
		t.Errorf("SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := testRepoAdvisoryComment()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", 1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-abcd-1234-efgh", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
