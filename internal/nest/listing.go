package nest

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// GameListParams mirrors the game service's list query (GET /games and the per-genre,
// platform, developer and publisher game lists). Zero values are omitted.
type GameListParams struct {
	Page, Limit  int
	Query        string
	GenreID      string
	PlatformID   string
	DeveloperID  string
	PublisherID  string
	ReleasedFrom string
	ReleasedTo   string
	MinReviews   *int
	Sort         string // release_date, title, average_rating, review_count, created_at
	Order        string // asc, desc
}

func (p GameListParams) encode() string {
	values := url.Values{}
	set := func(key, value string) {
		if value != "" {
			values.Set(key, value)
		}
	}
	set("q", p.Query)
	set("genre_id", p.GenreID)
	set("platform_id", p.PlatformID)
	set("developer_id", p.DeveloperID)
	set("publisher_id", p.PublisherID)
	set("released_from", p.ReleasedFrom)
	set("released_to", p.ReleasedTo)
	if p.MinReviews != nil {
		values.Set("min_reviews", strconv.Itoa(*p.MinReviews))
	}
	set("sort", p.Sort)
	set("order", p.Order)
	return pageQuery(p.Page, p.Limit, values)
}

// ReviewListParams mirrors the review list query. GameID/UserID only apply to the feed.
type ReviewListParams struct {
	Page, Limit int
	GameID      string
	UserID      string
	Sort        string // created_at, vote_score, rating
	Order       string // asc, desc
}

func (p ReviewListParams) encode() string {
	values := url.Values{}
	for key, value := range map[string]string{
		"game_id": p.GameID, "user_id": p.UserID, "sort": p.Sort, "order": p.Order,
	} {
		if value != "" {
			values.Set(key, value)
		}
	}
	return pageQuery(p.Page, p.Limit, values)
}

// pageQuery keeps page and limit first so paths stay readable in logs and tests.
func pageQuery(page, limit int, extra url.Values) string {
	query := fmt.Sprintf("page=%d&limit=%d", page, limit)
	if encoded := extra.Encode(); encoded != "" {
		query += "&" + encoded
	}
	return query
}

type RatingBucket struct {
	Rating int `json:"rating"`
	Count  int `json:"count"`
}

func (c *Client) Games(ctx context.Context, params GameListParams) (GamePage, error) {
	return c.gameList(ctx, "/games", params)
}

func (c *Client) GenreGames(ctx context.Context, id string, params GameListParams) (GamePage, error) {
	return c.gameList(ctx, "/genres/"+url.PathEscape(id)+"/games", params)
}

func (c *Client) PlatformGames(ctx context.Context, id string, params GameListParams) (GamePage, error) {
	return c.gameList(ctx, "/platforms/"+url.PathEscape(id)+"/games", params)
}

func (c *Client) DeveloperGames(ctx context.Context, id string, params GameListParams) (GamePage, error) {
	return c.gameList(ctx, "/developers/"+url.PathEscape(id)+"/games", params)
}

func (c *Client) PublisherGames(ctx context.Context, id string, params GameListParams) (GamePage, error) {
	return c.gameList(ctx, "/publishers/"+url.PathEscape(id)+"/games", params)
}

func (c *Client) gameList(ctx context.Context, path string, params GameListParams) (GamePage, error) {
	var games GamePage
	err := c.gameService.Do(ctx, "GET", path+"?"+params.encode(), nil, nil, &games)
	return games, err
}

func (c *Client) RatingDistribution(ctx context.Context, gameID string) ([]RatingBucket, error) {
	var buckets []RatingBucket
	err := c.gameService.Do(ctx, "GET", "/games/"+url.PathEscape(gameID)+"/rating-distribution", nil, nil, &buckets)
	return buckets, err
}
