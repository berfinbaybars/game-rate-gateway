package graph

import (
	"context"
	"strings"
	"unicode/utf8"

	"game-rate-gateway/graph/model"
	"game-rate-gateway/internal/nest"
)

// validateShortLimit checks limits of unpaginated lists (search groups, related games).
func validateShortLimit(limit *int, fallback int) (int, error) {
	value := valueOr(limit, fallback)
	if value < 1 || value > 20 {
		return 0, badUserInput("limit must be between 1 and 20")
	}
	return value, nil
}

func (r *Resolver) catalogStats(ctx context.Context, resource nest.CatalogResource, id string) (*model.CatalogStats, error) {
	stats, err := r.nest.CatalogStats(ctx, resource, id)
	if err != nil {
		return nil, err
	}
	return &model.CatalogStats{GameCount: stats.GameCount, ReviewCount: stats.ReviewCount, AverageRating: stats.AverageRating}, nil
}

func (r *Resolver) search(ctx context.Context, query string, limit *int) (*model.SearchResults, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, badUserInput("query must not be empty")
	}
	if utf8.RuneCountInString(query) > maxSearchQueryLength {
		return nil, badUserInput("query must be at most 100 characters")
	}
	limitValue, err := validateShortLimit(limit, 5)
	if err != nil {
		return nil, err
	}
	results, err := r.nest.Search(ctx, query, limitValue)
	if err != nil {
		return nil, err
	}
	games := make([]*model.Game, 0, len(results.Games.Data))
	for _, game := range results.Games.Data {
		games = append(games, gameFromNest(game))
	}
	developers := make([]*model.Developer, 0, len(results.Developers.Data))
	for _, developer := range results.Developers.Data {
		developers = append(developers, developerFromNest(developer))
	}
	publishers := make([]*model.Publisher, 0, len(results.Publishers.Data))
	for _, publisher := range results.Publishers.Data {
		publishers = append(publishers, publisherFromNest(publisher))
	}
	return &model.SearchResults{
		Query:      results.Query,
		Games:      &model.SearchGames{Total: results.Games.Total, Data: games},
		Developers: &model.SearchDevelopers{Total: results.Developers.Total, Data: developers},
		Publishers: &model.SearchPublishers{Total: results.Publishers.Total, Data: publishers},
	}, nil
}
