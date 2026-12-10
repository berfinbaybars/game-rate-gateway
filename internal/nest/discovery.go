package nest

import (
	"context"
	"fmt"
	"net/url"
)

// CatalogStats are totals across a genre, platform, developer or publisher's games.
type CatalogStats struct {
	GameCount     int      `json:"game_count"`
	ReviewCount   int      `json:"review_count"`
	AverageRating *float64 `json:"average_rating"`
}

// UserStats summarize one author's reviews.
type UserStats struct {
	ReviewCount   int      `json:"review_count"`
	AverageRating *float64 `json:"average_rating"`
	VoteScore     int      `json:"vote_score"`
}

type SearchGroup[T any] struct {
	Total int `json:"total"`
	Data  []T `json:"data"`
}

type SearchResults struct {
	Query      string                 `json:"query"`
	Games      SearchGroup[Game]      `json:"games"`
	Developers SearchGroup[Developer] `json:"developers"`
	Publishers SearchGroup[Publisher] `json:"publishers"`
}

// CatalogResource names the collections that expose /:id/stats.
type CatalogResource string

const (
	GenresResource     CatalogResource = "genres"
	PlatformsResource  CatalogResource = "platforms"
	DevelopersResource CatalogResource = "developers"
	PublishersResource CatalogResource = "publishers"
)

func (c *Client) Search(ctx context.Context, query string, limit int) (SearchResults, error) {
	var results SearchResults
	path := fmt.Sprintf("/search?q=%s&limit=%d", url.QueryEscape(query), limit)
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &results)
	return results, err
}

func (c *Client) RelatedGames(ctx context.Context, gameID string, limit int) ([]Game, error) {
	var games []Game
	path := fmt.Sprintf("/games/%s/related?limit=%d", url.PathEscape(gameID), limit)
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &games)
	return games, err
}

func (c *Client) CatalogStats(ctx context.Context, resource CatalogResource, id string) (CatalogStats, error) {
	var stats CatalogStats
	err := c.gameService.Do(ctx, "GET", fmt.Sprintf("/%s/%s/stats", resource, url.PathEscape(id)), nil, nil, &stats)
	return stats, err
}

func (c *Client) UserStats(ctx context.Context, userID string) (UserStats, error) {
	var stats UserStats
	err := c.gameService.Do(ctx, "GET", "/users/"+url.PathEscape(userID)+"/stats", nil, nil, &stats)
	return stats, err
}
