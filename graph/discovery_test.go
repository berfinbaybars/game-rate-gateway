package graph

import (
	"net/http"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	response := `{"query":"de","games":{"total":3,"data":[{"id":1,"title":"Deus","cover_url":"https://img.example/1.jpg","review_count":2,"average_rating":8}]},"developers":{"total":1,"data":[{"id":4,"name":"Dev"}]},"publishers":{"total":0,"data":[]}}`
	body, calls := runGraphQL(t, `{ search(query:"  de ", limit:3) { query games { total data { id coverUrl averageRating } } developers { total data { name } } publishers { total data { id } } } }`, "", respondJSON(response))
	if len(calls) != 1 || calls[0].path != "/search?q=de&limit=3" {
		t.Fatalf("unexpected calls: %+v", calls)
	}
	for _, want := range []string{
		`"games":{"total":3,"data":[{"id":"1","coverUrl":"https://img.example/1.jpg","averageRating":8}]}`,
		`"developers":{"total":1,"data":[{"name":"Dev"}]}`,
		`"publishers":{"total":0,"data":[]}`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}

	_, calls = runGraphQL(t, `{ search(query:"a&b=c") { query } }`, "", respondJSON(`{"query":"a&b=c","games":{"total":0,"data":[]},"developers":{"total":0,"data":[]},"publishers":{"total":0,"data":[]}}`))
	if len(calls) != 1 || calls[0].path != "/search?q=a%26b%3Dc&limit=5" {
		t.Errorf("query must be escaped: %+v", calls)
	}

	for _, query := range []string{
		`{ search(query:"   ") { query } }`,
		`{ search(query:"` + strings.Repeat("x", 101) + `") { query } }`,
		`{ search(query:"a", limit:21) { query } }`,
		`{ search(query:"a", limit:0) { query } }`,
	} {
		body, calls := runGraphQL(t, query, "", respondJSON(`{}`))
		if !strings.Contains(body, "BAD_USER_INPUT") || len(calls) != 0 {
			t.Errorf("%s: expected BAD_USER_INPUT, got %s", query, body)
		}
	}
}

func TestGameCoverURL(t *testing.T) {
	_, calls := runGraphQL(t, `mutation { createGame(input:{title:"G",coverUrl:"https://img.example/g.jpg"}) { id } }`, testToken(t, "1", 0), respondJSON(`{"id":1,"title":"G"}`))
	if len(calls) != 1 || calls[0].body["cover_url"] != "https://img.example/g.jpg" {
		t.Errorf("create payload: %+v", calls)
	}

	_, calls = runGraphQL(t, `mutation { updateGame(id:"1",input:{coverUrl:null}) { id } }`, testToken(t, "1", 0), respondJSON(`{"id":1,"title":"G"}`))
	if value, ok := calls[0].body["cover_url"]; len(calls) != 1 || !ok || value != nil {
		t.Errorf("explicit null must clear the cover: %+v", calls)
	}
	_, calls = runGraphQL(t, `mutation { updateGame(id:"1",input:{title:"H"}) { id } }`, testToken(t, "1", 0), respondJSON(`{"id":1,"title":"H"}`))
	if _, ok := calls[0].body["cover_url"]; ok {
		t.Errorf("omitted cover must be preserved: %+v", calls)
	}

	body, _ := runGraphQL(t, `{ review(id:"3") { game { id title coverUrl } } }`, "", respondJSON(`{"id":3,"game_id":1,"user_id":7,"rating":9,"vote_score":0,"user":{"id":7,"username":"a"},"game":{"id":1,"title":"Game","cover_url":"https://img.example/1.jpg"},"created_at":"x","updated_at":"x"}`))
	if !strings.Contains(body, `"game":{"id":"1","title":"Game","coverUrl":"https://img.example/1.jpg"}`) {
		t.Errorf("review game cover missing: %s", body)
	}
}

func TestRelatedGames(t *testing.T) {
	respond := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/games/1":
			_, _ = w.Write([]byte(`{"id":1,"title":"Game"}`))
		case "/games/1/related":
			_, _ = w.Write([]byte(`[{"id":2,"title":"Other","review_count":1,"average_rating":9}]`))
		}
	}
	body, calls := runGraphQL(t, `{ game(id:"1") { relatedGames(limit:4) { id title averageRating } } }`, "", respond)
	if !strings.Contains(body, `"relatedGames":[{"id":"2","title":"Other","averageRating":9}]`) {
		t.Errorf("unexpected body: %s", body)
	}
	if len(calls) != 2 || calls[1].path != "/games/1/related?limit=4" {
		t.Errorf("unexpected calls: %+v", calls)
	}

	body, _ = runGraphQL(t, `{ game(id:"1") { relatedGames(limit:50) { id } } }`, "", respond)
	if !strings.Contains(body, "BAD_USER_INPUT") {
		t.Errorf("limit must be validated: %s", body)
	}
}

func TestStats(t *testing.T) {
	catalogStats := `{"game_count":3,"review_count":4,"average_rating":7.5}`
	cases := []struct{ query, detailPath, detail, statsPath string }{
		{`{ developer(id:"4") { stats { gameCount reviewCount averageRating } } }`, "/developers/4", `{"id":4,"name":"Dev"}`, "/developers/4/stats"},
		{`{ publisher(id:"5") { stats { gameCount reviewCount averageRating } } }`, "/publishers/5", `{"id":5,"name":"Pub"}`, "/publishers/5/stats"},
		{`{ genre(id:"2") { stats { gameCount reviewCount averageRating } } }`, "/genres/2", `{"id":2,"name":"RPG"}`, "/genres/2/stats"},
		{`{ platform(id:"3") { stats { gameCount reviewCount averageRating } } }`, "/platforms/3", `{"id":3,"name":"PC"}`, "/platforms/3/stats"},
	}
	for _, tc := range cases {
		body, calls := runGraphQL(t, tc.query, "", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == tc.statsPath {
				_, _ = w.Write([]byte(catalogStats))
				return
			}
			_, _ = w.Write([]byte(tc.detail))
		})
		if !strings.Contains(body, `"stats":{"gameCount":3,"reviewCount":4,"averageRating":7.5}`) || len(calls) != 2 || calls[1].path != tc.statsPath {
			t.Errorf("%s: %s (%+v)", tc.query, body, calls)
		}
	}

	body, calls := runGraphQL(t, `{ serviceUser(id:"7") { username stats { reviewCount averageRating voteScore } } }`, "", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users/7/stats" {
			_, _ = w.Write([]byte(`{"review_count":2,"average_rating":null,"vote_score":-1}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":7,"username":"u","email":"u@example.com"}`))
	})
	if !strings.Contains(body, `"stats":{"reviewCount":2,"averageRating":null,"voteScore":-1}`) || len(calls) != 2 {
		t.Errorf("user stats: %s (%+v)", body, calls)
	}
}
