package graph

import (
	"net/http"
	"strings"
	"testing"
)

const reviewJSON = `{"id":3,"game_id":1,"user_id":7,"rating":9,"content":"Great","vote_score":2,"user":{"id":7,"username":"author","avatar_url":null},"game":{"id":1,"title":"Game"},"viewer_vote":"LIKE","created_at":"2026-10-18T00:00:00Z","updated_at":"2026-10-18T00:00:00Z"}`

func TestGameListArgumentsReachTheService(t *testing.T) {
	cases := []struct{ query, path string }{
		{
			`{ games(page:2,limit:5,filter:{query:"  zel da ",genreId:"2",platformId:"3",developerId:"4",publisherId:"5",releasedFrom:"2020-01-01",releasedTo:"2020-12-31",minReviews:3},sort:AVERAGE_RATING,order:DESC) { total } }`,
			"/games?page=2&limit=5&developer_id=4&genre_id=2&min_reviews=3&order=desc&platform_id=3&publisher_id=5&q=zel+da&released_from=2020-01-01&released_to=2020-12-31&sort=average_rating",
		},
		{`{ games { total } }`, "/games?page=1&limit=20"},
		{`{ games(sort:TITLE) { total } }`, "/games?page=1&limit=20&sort=title"},
		{`{ genreGames(id:"1",sort:REVIEW_COUNT,order:ASC) { total } }`, "/genres/1/games?page=1&limit=20&order=asc&sort=review_count"},
		{`{ platformGames(id:"2",filter:{query:"x"}) { total } }`, "/platforms/2/games?page=1&limit=20&q=x"},
		{`{ developerGames(id:"4",sort:RELEASE_DATE) { total } }`, "/developers/4/games?page=1&limit=20&sort=release_date"},
		{`{ publisherGames(id:"5",limit:3) { total } }`, "/publishers/5/games?page=1&limit=3"},
	}
	for _, tc := range cases {
		body, calls := runGraphQL(t, tc.query, "", respondJSON(`{"total":0,"page":1,"limit":20,"data":[]}`))
		if strings.Contains(body, `"errors"`) || len(calls) != 1 || calls[0].path != tc.path {
			t.Errorf("%s\n got %s (%+v)\nwant %s", tc.query, body, calls, tc.path)
		}
	}
}

func TestGameListArgumentValidation(t *testing.T) {
	for _, query := range []string{
		`{ games(filter:{releasedFrom:"2020-13-01"}) { total } }`,
		`{ games(filter:{releasedTo:"yesterday"}) { total } }`,
		`{ games(filter:{genreId:"abc"}) { total } }`,
		`{ games(filter:{minReviews:-1}) { total } }`,
		`{ games(filter:{query:"` + strings.Repeat("x", 101) + `"}) { total } }`,
		`{ games(limit:101) { total } }`,
		`{ developerGames(id:"x") { total } }`,
		`{ reviews(filter:{userId:"0"}) { total } }`,
	} {
		body, calls := runGraphQL(t, query, "", respondJSON(`{}`))
		if !strings.Contains(body, "BAD_USER_INPUT") || len(calls) != 0 {
			t.Errorf("%s: expected BAD_USER_INPUT without upstream calls, got %s (%d calls)", query, body, len(calls))
		}
	}
}

func TestReviewFeedForwardsViewerAndMapsFields(t *testing.T) {
	query := `{ reviews(filter:{gameId:"1",userId:"7"},sort:VOTE_SCORE) { total data { id game { id title } viewerVote voteScore } } }`
	page := `{"total":1,"page":1,"limit":20,"data":[` + reviewJSON + `]}`

	body, calls := runGraphQL(t, query, testToken(t, "42", 0), respondJSON(page))
	if len(calls) != 1 || calls[0].path != "/reviews?page=1&limit=20&game_id=1&sort=vote_score&user_id=7" || calls[0].userID != "42" {
		t.Fatalf("unexpected upstream calls: %+v", calls)
	}
	for _, want := range []string{`"game":{"id":"1","title":"Game"}`, `"viewerVote":"LIKE"`, `"voteScore":2`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}

	_, calls = runGraphQL(t, `{ gameReviews(id:"1",sort:RATING,order:ASC) { total } }`, "", respondJSON(page))
	if len(calls) != 1 || calls[0].path != "/games/1/reviews?page=1&limit=20&order=asc&sort=rating" || calls[0].userID != "" {
		t.Fatalf("anonymous reads must not forward an identity: %+v", calls)
	}
}

func TestReviewVotes(t *testing.T) {
	body, calls := runGraphQL(t, `mutation { voteReview(id:"3",type:DISLIKE) { id viewerVote } }`, testToken(t, "42", 0), respondJSON(reviewJSON))
	if strings.Contains(body, `"errors"`) || len(calls) != 1 {
		t.Fatalf("vote failed: %s", body)
	}
	if c := calls[0]; c.method != "POST" || c.path != "/reviews/3/vote" || c.userID != "42" || c.body["vote_type"] != "DISLIKE" {
		t.Errorf("unexpected vote call: %+v", c)
	}

	_, calls = runGraphQL(t, `mutation { clearReviewVote(id:"3") { id } }`, testToken(t, "42", 0), respondJSON(reviewJSON))
	if len(calls) != 1 || calls[0].method != "DELETE" || calls[0].path != "/reviews/3/vote" {
		t.Errorf("unexpected clear call: %+v", calls)
	}

	for _, query := range []string{
		`mutation { voteReview(id:"3",type:LIKE) { id } }`,
		`mutation { clearReviewVote(id:"3") { id } }`,
	} {
		body, calls := runGraphQL(t, query, "", respondJSON(reviewJSON))
		if !strings.Contains(body, "UNAUTHENTICATED") || len(calls) != 0 {
			t.Errorf("%s: expected UNAUTHENTICATED, got %s", query, body)
		}
	}

	body, _ = runGraphQL(t, `mutation { voteReview(id:"3",type:LIKE) { id } }`, testToken(t, "42", 0), func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"You cannot vote on your own review"}`))
	})
	if !strings.Contains(body, "FORBIDDEN") {
		t.Errorf("self-vote should surface as FORBIDDEN: %s", body)
	}
}

func TestGameDetailFields(t *testing.T) {
	respond := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/games/1":
			_, _ = w.Write([]byte(`{"id":1,"title":"Game","review_count":1,"average_rating":9}`))
		case "/games/1/rating-distribution":
			_, _ = w.Write([]byte(`[{"rating":1,"count":0},{"rating":9,"count":1}]`))
		case "/reviews":
			_, _ = w.Write([]byte(`{"total":1,"page":1,"limit":1,"data":[` + reviewJSON + `]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
	query := `{ game(id:"1") { id ratingDistribution { rating count } viewerReview { id rating } } }`

	body, calls := runGraphQL(t, query, testToken(t, "42", 0), respond)
	if strings.Contains(body, `"errors"`) {
		t.Fatal(body)
	}
	if !strings.Contains(body, `{"rating":9,"count":1}`) || !strings.Contains(body, `"viewerReview":{"id":"3","rating":9}`) {
		t.Errorf("unexpected body: %s", body)
	}
	var reviewCall *upstreamCall
	for i := range calls {
		if strings.HasPrefix(calls[i].path, "/reviews?") {
			reviewCall = &calls[i]
		}
	}
	if reviewCall == nil || reviewCall.path != "/reviews?page=1&limit=1&game_id=1&user_id=42" || reviewCall.userID != "42" {
		t.Errorf("viewerReview must look up the viewer's own review: %+v", calls)
	}

	body, calls = runGraphQL(t, query, "", respond)
	if !strings.Contains(body, `"viewerReview":null`) || len(calls) != 2 {
		t.Errorf("anonymous viewerReview must be null without a lookup: %s (%+v)", body, calls)
	}
}

func TestMeIncludesProfileFields(t *testing.T) {
	body, calls := runGraphQL(t, `{ me { id username avatarUrl role } }`, testToken(t, "42", 0), respondJSON(`{}`))
	if !strings.Contains(body, `"me":{"id":"42","username":"player","avatarUrl":null,"role":"USER"}`) || len(calls) != 0 {
		t.Errorf("unexpected me: %s (%d calls)", body, len(calls))
	}
}
