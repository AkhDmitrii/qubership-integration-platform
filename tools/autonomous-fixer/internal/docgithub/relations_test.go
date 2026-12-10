package docgithub

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Netcracker/qubership-integration-platform/tools/autonomous-fixer/internal/docpacket"
	"github.com/Netcracker/qubership-integration-platform/tools/autonomous-fixer/internal/fixer"
)

func TestDuplicateUsesOnlyTheVerifiedCanonicalResult(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.reason = "DUPLICATE"
	a.canonical = 10
	a.completeRelatedPublication(t, false)

	prepared, err := Prepare(t.Context(), c, 1, 12)
	if err != nil {
		t.Fatal(err)
	}
	resolution := prepared.Plan.Resolution
	if resolution == nil || resolution.Kind != "duplicate" || resolution.Canonical == nil ||
		resolution.Canonical.Issue != 10 || resolution.Canonical.CommentID != 89 {
		t.Fatalf("Prepare() resolution = %+v, want the verified review on issue #10, comment 89", resolution)
	}
	p := bindRelationshipPlan(prepared.Plan)
	for range 2 {
		result, err := Publish(t.Context(), c, p, "", PublishOptions{Actor: "alice", Apply: true})
		if err != nil || result.Status != "completed" || result.PRNumber != 0 ||
			!strings.Contains(result.IssueComment, "/issues/10#issuecomment-89") {
			t.Fatalf("Publish() = %+v, %v, want completion with the canonical result link", result, err)
		}
	}
	if a.commentCreates != 1 || a.doneCalls != 1 || a.closeCalls != 0 || a.prCreates != 0 {
		t.Errorf("writes = %d comments, %d project updates, %d issue closures, %d PRs; want 1, 1, 0, 0",
			a.commentCreates, a.doneCalls, a.closeCalls, a.prCreates)
	}
}

func TestDuplicateWaitsWhenCanonicalReviewIsUnverified(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.reason = "DUPLICATE"
	a.canonical = 10
	a.completeRelatedPublication(t, false)
	a.relatedComments[0].User = fixer.GitHubUser{Login: "another-user", ID: 11}

	_, err := Prepare(t.Context(), c, 1, 12)
	wantReviewHold(t, err, "duplicate-awaiting-canonical", []int{10}, nil)
}

func TestDuplicatePublicationStopsWhenTheCanonicalRelationshipChanges(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.reason = "DUPLICATE"
	a.canonical = 10
	a.completeRelatedPublication(t, false)
	prepared, err := Prepare(t.Context(), c, 1, 12)
	if err != nil {
		t.Fatal(err)
	}
	a.reason = "COMPLETED"
	a.canonical = 0

	_, err = Publish(t.Context(), c, bindRelationshipPlan(prepared.Plan), "", PublishOptions{Actor: "alice", Apply: true})
	if err == nil || !strings.Contains(err.Error(), "relationships changed") || a.commentCreates != 0 || a.doneCalls != 0 {
		t.Errorf("Publish() = %v, %d comments, %d project updates; want relationship change before writes", err, a.commentCreates, a.doneCalls)
	}
}

func TestParentWaitsForItsChildsOpenDocumentationPR(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.children = []int{10}
	a.completeRelatedPublication(t, true)
	a.pr.State = "open"
	a.pr.Merged = false

	_, err := Prepare(t.Context(), c, 1, 12)
	wantReviewHold(t, err, "parent-awaiting-children", []int{10}, []int{3})
}

func TestParentWithOnlyChildImplementationReachesResidualAssessment(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.children = []int{10}
	a.completeRelatedPublication(t, true)

	result, err := Prepare(t.Context(), c, 1, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Plan.ImplementingPRs) != 0 || len(result.Issue.PRs) != 0 ||
		len(result.Issue.RelatedDocumentation) != 1 || result.Issue.RelatedDocumentation[0].Issue != 10 ||
		result.Issue.RelatedDocumentation[0].PullRequest != 3 {
		t.Errorf("Prepare() issue = %+v, want verified documentation PR #3 from child #10 and no residual implementation PRs", result.Issue)
	}
}

func TestNotPlannedCompletesDocumentationWithoutClosingIssueAgain(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.reason = "NOT_PLANNED"
	a.rootImplementation = false
	prepared, err := Prepare(t.Context(), c, 1, 12)
	if err != nil {
		t.Fatal(err)
	}

	result, err := Publish(t.Context(), c, bindRelationshipPlan(prepared.Plan), "", PublishOptions{Actor: "alice", Apply: true})
	if err != nil || result.Status != "completed" || result.PRNumber != 0 || a.closeCalls != 0 ||
		a.doneCalls != 1 || !strings.Contains(result.IssueComment, "closed without plans") {
		t.Errorf("Publish() = %+v, %v, %d issue closes, %d project updates; want a recorded not-planned completion",
			result, err, a.closeCalls, a.doneCalls)
	}
}

func TestNotPlannedWithLandedImplementationNeedsMaintainerReview(t *testing.T) {
	c, a := relatedReviewFixture(t)
	a.reason = "NOT_PLANNED"

	_, err := Prepare(t.Context(), c, 1, 12)
	wantReviewHold(t, err, "not-planned-conflicting-evidence", nil, []int{2})
}

func wantReviewHold(t *testing.T, err error, reason string, issues, prs []int) {
	t.Helper()
	var hold *ReviewHold
	if !errors.As(err, &hold) || hold.Reason != reason || !slices.Equal(hold.Issues, issues) || !slices.Equal(hold.PullRequests, prs) {
		t.Errorf("Prepare() hold = %+v (%v), want %q for issues %v and PRs %v", hold, err, reason, issues, prs)
	}
}

func bindRelationshipPlan(p Plan) Plan {
	if p.Resolution != nil {
		p.PacketSHA256 = Digest(p.Resolution)
	}
	p.ID = ""
	p.ID = Digest(p)
	return p
}

type relatedReviewAPI struct {
	*publicationAPI
	reason             string
	canonical          int
	children           []int
	relatedComments    []issueComment
	rootImplementation bool
}

func relatedReviewFixture(t *testing.T) (*Client, *relatedReviewAPI) {
	t.Helper()
	a := &relatedReviewAPI{
		publicationAPI: &publicationAPI{
			plan: Plan{Repository: "org/repo", IssueTitle: "Parent request", BaseSHA: strings.Repeat("a", 40)}, state: "closed", project: "REVIEW",
			head: strings.Repeat("a", 40), viewerLogin: "agent-bot",
		},
		reason: "COMPLETED", rootImplementation: true,
	}
	server := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && strings.HasPrefix(r.URL.Path, "/repos/org/repo/issues/10") {
			t.Errorf("the documentation review changed related issue #10: %s %s", r.Method, r.URL.Path)
		}
		a.serve(w, r)
	})
	return projectClientFixture(t, "org/repo", server), a
}

func (a *relatedReviewAPI) completeRelatedPublication(t *testing.T, withPR bool) {
	t.Helper()
	p := bindRelationshipPlan(Plan{
		Version: "docs-plan-v2", Repository: "org/repo", IssueNumber: 10, IssueNodeID: "ISSUE-10",
		IssueTitle: "Child request", IssueBodyHash: Digest("Implement the child feature."), IssueState: "closed",
		DefaultBranch: "main", BaseSHA: a.head, PacketSHA256: strings.Repeat("b", 64),
		Project:         Project{Number: 12, ID: "PROJECT", ItemID: "ITEM", StatusFieldID: "FIELD", ReviewOptionID: "REVIEW", DoneOptionID: "DONE"},
		ImplementingPRs: []docpacket.PR{{Number: 2, MergeSHA: a.head, Target: "main"}},
	})
	state := Publication{
		PlanID: p.ID, Plan: &p, Decision: "no_change", Status: "completed", Applied: true,
		CandidateDigest: strings.Repeat("c", 64), IssueComment: "The current help already describes the child feature.",
	}
	if withPR {
		state.Decision = "needed"
		state.PRNumber = 3
		state.CommitSHA = strings.Repeat("d", 40)
		state.MergedHeadSHA = state.CommitSHA
		state.Branch = fmt.Sprintf("agent/docs/10/%s", p.ID[:12])
		a.pr = &pullRequest{Number: 3, State: "closed", Merged: true, ChangedFiles: 1, Body: "Related #10\n\n" + marker(p)}
		a.pr.User.Login = a.viewerLogin
		a.pr.Head.SHA = state.CommitSHA
		a.pr.Head.Ref = state.Branch
		a.pr.Head.Repo.FullName = "org/repo"
		a.pr.Base.Ref = "main"
		a.pr.Base.Repo.FullName = "org/repo"
		a.prFiles = []map[string]string{{"filename": "help/docs/readme.md"}}
		a.mergeSHA = a.head
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	a.relatedComments = []issueComment{{
		ID: 89, User: fixer.GitHubUser{Login: a.viewerLogin, ID: 99},
		Body: marker(p) + "\n" + state.IssueComment + "\n\n<!-- qip-docs-state:" + base64.StdEncoding.EncodeToString(encoded) + " -->",
	}}
}

func (a *relatedReviewAPI) serve(w http.ResponseWriter, r *http.Request) {
	write := func(value any) { _ = json.NewEncoder(w).Encode(value) }
	graph := func(value any) { write(map[string]any{"data": value}) }
	switch r.URL.Path {
	case "/repos/org/repo/issues/10":
		write(map[string]any{"number": 10, "node_id": "ISSUE-10", "title": "Child request", "body": "Implement the child feature.", "state": "closed"})
		return
	case "/repos/org/repo/issues/10/comments":
		write(a.relatedComments)
		return
	case "/repos/org/repo/actions/variables/AGENT_ORG_BOT_LOGIN":
		write(map[string]string{"value": a.viewerLogin})
		return
	case "/graphql":
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		var request struct {
			Query     string
			Variables struct {
				Number int
				Node   string
			}
		}
		_ = json.Unmarshal(body, &request)
		if strings.Contains(request.Query, "subIssues(first:") {
			ref := func(number int) map[string]any {
				node := "ISSUE"
				if number == 10 {
					node = "ISSUE-10"
				}
				return map[string]any{"id": node, "number": number, "repository": map[string]string{"nameWithOwner": "org/repo"}}
			}
			issue := ref(request.Variables.Number)
			state, reason := "CLOSED", "COMPLETED"
			nodes := []any{}
			if request.Variables.Number == 1 {
				state, reason = strings.ToUpper(a.state), a.reason
				if a.canonical > 0 {
					issue["duplicateOf"] = ref(a.canonical)
				}
				for _, child := range a.children {
					nodes = append(nodes, ref(child))
				}
			}
			issue["state"], issue["stateReason"] = state, reason
			issue["subIssues"] = map[string]any{"totalCount": len(nodes), "nodes": nodes}
			graph(map[string]any{"repository": map[string]any{"issue": issue}})
			return
		}
		if strings.Contains(request.Query, "itemTypes:[CROSS_REFERENCED_EVENT,CLOSED_EVENT]") && !a.rootImplementation && request.Variables.Number == 1 {
			graph(map[string]any{"repository": map[string]any{"issue": map[string]any{"id": "ISSUE", "timelineItems": map[string]any{"nodes": []any{}}}}})
			return
		}
		if strings.Contains(request.Query, "projectV2(number:") && request.Variables.Node == "ISSUE-10" {
			relatedProject := *a.publicationAPI
			relatedProject.project = "DONE"
			relatedProject.serve(w, r)
			return
		}
	}
	a.publicationAPI.serve(w, r)
}
