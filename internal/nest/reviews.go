package nest

import (
	"context"
	"fmt"
	"net/url"
)

type ReviewAuthor struct {
	ID        JSONID  `json:"id"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatar_url"`
}
type Review struct {
	ID        JSONID       `json:"id"`
	GameID    JSONID       `json:"game_id"`
	UserID    JSONID       `json:"user_id"`
	Rating    int          `json:"rating"`
	Content   *string      `json:"content"`
	VoteScore int          `json:"vote_score"`
	Author    ReviewAuthor `json:"user"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
}
type ReviewPage = page[Review]

func (c *Client) ReviewByID(ctx context.Context, id string) (Review, error) {
	var review Review
	err := c.gameService.Do(ctx, "GET", "/reviews/"+url.PathEscape(id), nil, nil, &review)
	return review, err
}
func (c *Client) GameReviews(ctx context.Context, id string, page, limit int) (ReviewPage, error) {
	return c.reviews(ctx, "games", id, page, limit)
}
func (c *Client) UserReviews(ctx context.Context, id string, page, limit int) (ReviewPage, error) {
	return c.reviews(ctx, "users", id, page, limit)
}
func (c *Client) reviews(ctx context.Context, resource, id string, page, limit int) (ReviewPage, error) {
	var result ReviewPage
	err := c.gameService.Do(ctx, "GET", fmt.Sprintf("/%s/%s/reviews?page=%d&limit=%d", resource, url.PathEscape(id), page, limit), nil, nil, &result)
	return result, err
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
