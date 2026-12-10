package nest

import (
	"context"
	"fmt"
	"net/url"

	"game-rate-gateway/internal/services"
)

type ReviewAuthor struct {
	ID        JSONID  `json:"id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatar_url"`
}
type Review struct {
	ID         JSONID       `json:"id"`
	GameID     JSONID       `json:"game_id"`
	UserID     JSONID       `json:"user_id"`
	Rating     int          `json:"rating"`
	Content    *string      `json:"content"`
	VoteScore  int          `json:"vote_score"`
	Author     ReviewAuthor `json:"user"`
	Game       *NamedTitle  `json:"game"`
	ViewerVote *string      `json:"viewer_vote"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

type NamedTitle struct {
	ID       JSONID  `json:"id"`
	Title    string  `json:"title"`
	CoverURL *string `json:"cover_url"`
}
type ReviewPage = page[Review]

// Review reads accept an optional viewer so the service can fill in viewer_vote.

func (c *Client) ReviewByID(ctx context.Context, viewer *Identity, id string) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "GET", "/reviews/"+url.PathEscape(id), optionalIdentity(viewer), nil, &review)
	return review, err
}
func (c *Client) Reviews(ctx context.Context, viewer *Identity, params ReviewListParams) (ReviewPage, error) {
	var result ReviewPage
	err := c.gameService.Do(ctx, "GET", "/reviews?"+params.encode(), optionalIdentity(viewer), nil, &result)
	return result, err
}
func (c *Client) GameReviews(ctx context.Context, viewer *Identity, id string, params ReviewListParams) (ReviewPage, error) {
	return c.reviews(ctx, viewer, "games", id, params)
}
func (c *Client) UserReviews(ctx context.Context, viewer *Identity, id string, params ReviewListParams) (ReviewPage, error) {
	return c.reviews(ctx, viewer, "users", id, params)
}
func (c *Client) reviews(ctx context.Context, viewer *Identity, resource, id string, params ReviewListParams) (ReviewPage, error) {
	var result ReviewPage
	params.GameID, params.UserID = "", ""
	err := c.gameService.Do(ctx, "GET", fmt.Sprintf("/%s/%s/reviews?%s", resource, url.PathEscape(id), params.encode()), optionalIdentity(viewer), nil, &result)
	return result, err
}
func (c *Client) VoteReview(ctx context.Context, identity Identity, id, voteType string) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "POST", "/reviews/"+url.PathEscape(id)+"/vote", toServiceIdentity(identity), map[string]any{"vote_type": voteType}, &review)
	return review, err
}
func (c *Client) ClearReviewVote(ctx context.Context, identity Identity, id string) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "DELETE", "/reviews/"+url.PathEscape(id)+"/vote", toServiceIdentity(identity), nil, &review)
	return review, err
}

func optionalIdentity(viewer *Identity) *services.Identity {
	if viewer == nil {
		return nil
	}
	return toServiceIdentity(*viewer)
}
func (c *Client) CreateReview(ctx context.Context, identity Identity, input map[string]any) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "POST", "/reviews", toServiceIdentity(identity), input, &review)
	return review, err
}
func (c *Client) UpdateReview(ctx context.Context, identity Identity, id string, input map[string]any) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "POST", "/reviews/"+url.PathEscape(id), toServiceIdentity(identity), input, &review)
	return review, err
}
func (c *Client) DeleteReview(ctx context.Context, identity Identity, id string) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "DELETE", "/reviews/"+url.PathEscape(id), toServiceIdentity(identity), nil, &review)
	return review, err
}
