package graph

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"game-rate-gateway/graph/model"
	"game-rate-gateway/internal/nest"
)

const maxSearchQueryLength = 100

// gameListParams validates list arguments and maps them to the game service query.
func gameListParams(page, limit *int, filter *model.GameFilter, sort *model.GameSortField, order *model.SortOrder) (nest.GameListParams, error) {
	params := nest.GameListParams{Page: valueOr(page, 1), Limit: valueOr(limit, 20)}
	if err := validatePagination(params.Page, params.Limit); err != nil {
		return params, err
	}
	if sort != nil {
		params.Sort = strings.ToLower(string(*sort))
	}
	if order != nil {
		params.Order = strings.ToLower(string(*order))
	}
	if filter == nil {
		return params, nil
	}
	if filter.Query != nil {
		query := strings.TrimSpace(*filter.Query)
		if utf8.RuneCountInString(query) > maxSearchQueryLength {
			return params, badUserInput("query must be at most 100 characters")
		}
		params.Query = query
	}
	for _, id := range []struct {
		value  *string
		field  string
		target *string
	}{
		{filter.GenreID, "genreId", &params.GenreID},
		{filter.PlatformID, "platformId", &params.PlatformID},
		{filter.DeveloperID, "developerId", &params.DeveloperID},
		{filter.PublisherID, "publisherId", &params.PublisherID},
	} {
		parsed, err := numericID(id.value, id.field)
		if err != nil {
			return params, err
		}
		if parsed != nil {
			*id.target = *id.value
		}
	}
	for _, date := range []struct {
		value  *string
		field  string
		target *string
	}{
		{filter.ReleasedFrom, "releasedFrom", &params.ReleasedFrom},
		{filter.ReleasedTo, "releasedTo", &params.ReleasedTo},
	} {
		if date.value == nil {
			continue
		}
		if _, err := time.Parse(time.DateOnly, *date.value); err != nil {
			return params, badUserInput(date.field + " must be a date in YYYY-MM-DD format")
		}
		*date.target = *date.value
	}
	if filter.MinReviews != nil {
		if *filter.MinReviews < 0 {
			return params, badUserInput("minReviews must be zero or more")
		}
		params.MinReviews = filter.MinReviews
	}
	return params, nil
}

func reviewListParams(page, limit *int, sort *model.ReviewSortField, order *model.SortOrder) (nest.ReviewListParams, error) {
	params := nest.ReviewListParams{Page: valueOr(page, 1), Limit: valueOr(limit, 20)}
	if err := validatePagination(params.Page, params.Limit); err != nil {
		return params, err
	}
	if sort != nil {
		params.Sort = strings.ToLower(string(*sort))
	}
	if order != nil {
		params.Order = strings.ToLower(string(*order))
	}
	return params, nil
}

// optionalIdentity forwards the viewer on public reads so the service can add
// viewer-specific fields such as viewer_vote.
func optionalIdentity(ctx context.Context) *nest.Identity {
	viewer := optionalViewer(ctx)
	if viewer == nil {
		return nil
	}
	identity := viewerIdentity(viewer)
	return &identity
}

func ratingBucketsFromNest(buckets []nest.RatingBucket) []*model.RatingBucket {
	result := make([]*model.RatingBucket, 0, len(buckets))
	for _, bucket := range buckets {
		result = append(result, &model.RatingBucket{Rating: bucket.Rating, Count: bucket.Count})
	}
	return result
}
