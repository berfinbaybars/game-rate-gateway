package graph

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/99designs/gqlgen/graphql"

	"game-rate-gateway/graph/model"
	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/middleware"
	"game-rate-gateway/internal/nest"
	"game-rate-gateway/internal/services"
)

func requireViewer(ctx context.Context) (*middleware.Viewer, error) {
	if err := middleware.AuthErrorFromContext(ctx); err != nil {
		return nil, err
	}
	viewer, ok := middleware.ViewerFromContext(ctx)
	if !ok {
		return nil, middleware.ErrAuthenticationRequired
	}
	return viewer, nil
}

// requireAdmin allows only viewers whose current database role is ADMIN.
func requireAdmin(ctx context.Context) (*middleware.Viewer, error) {
	viewer, err := requireViewer(ctx)
	if err != nil {
		return nil, err
	}
	if viewer.Role != auth.RoleAdmin {
		return nil, forbidden("admin role required")
	}
	return viewer, nil
}

// requireSelfOrAdmin allows the user identified by id, or any admin.
func requireSelfOrAdmin(ctx context.Context, id string) (*middleware.Viewer, error) {
	viewer, err := requireViewer(ctx)
	if err != nil {
		return nil, err
	}
	if viewer.UserID != id && viewer.Role != auth.RoleAdmin {
		return nil, forbidden("you can only change your own account")
	}
	return viewer, nil
}

// requireSelf allows only the user identified by id.
func requireSelf(ctx context.Context, id string) (*middleware.Viewer, error) {
	viewer, err := requireViewer(ctx)
	if err != nil {
		return nil, err
	}
	if viewer.UserID != id {
		return nil, forbidden("you can only change your own password")
	}
	return viewer, nil
}

// optionalViewer returns the authenticated viewer, or nil for anonymous/invalid tokens.
func optionalViewer(ctx context.Context) *middleware.Viewer {
	if middleware.AuthErrorFromContext(ctx) != nil {
		return nil
	}
	viewer, _ := middleware.ViewerFromContext(ctx)
	return viewer
}

func viewerIdentity(viewer *middleware.Viewer) nest.Identity {
	return nest.Identity{UserID: viewer.UserID, Role: viewer.Role}
}

func userFromAuth(user auth.User) *model.User {
	return &model.User{
		ID:        user.ID,
		Email:     user.Email,
		Role:      model.Role(user.Role),
		Username:  user.Username,
		AvatarURL: user.AvatarURL,
	}
}

func gameFromNest(game nest.Game) *model.Game {
	genres := make([]*model.GameGenreRef, 0, len(game.Genres))
	for _, genre := range game.Genres {
		genres = append(genres, &model.GameGenreRef{
			ID:        genre.ID.String(),
			IsPrimary: genre.IsPrimary,
			Genre: &model.NamedRef{
				ID:   genre.Genre.ID.String(),
				Name: genre.Genre.Name,
			},
		})
	}

	platforms := make([]*model.GamePlatformRef, 0, len(game.Platforms))
	for _, platform := range game.Platforms {
		platforms = append(platforms, &model.GamePlatformRef{
			ID:          platform.ID.String(),
			ReleaseDate: platform.ReleaseDate,
			Platform: &model.NamedRef{
				ID:   platform.Platform.ID.String(),
				Name: platform.Platform.Name,
			},
		})
	}

	return &model.Game{
		ID:            game.ID.String(),
		Title:         game.Title,
		ReleaseDate:   game.ReleaseDate,
		Description:   game.Description,
		CoverURL:      game.CoverURL,
		DeveloperID:   jsonIDPtr(game.DeveloperID),
		PublisherID:   jsonIDPtr(game.PublisherID),
		Developer:     companyRefFromNest(game.Developer),
		Publisher:     companyRefFromNest(game.Publisher),
		Genres:        genres,
		Platforms:     platforms,
		AverageRating: game.AverageRating,
		ReviewCount:   game.ReviewCount,
		CreatedAt:     game.CreatedAt,
		UpdatedAt:     game.UpdatedAt,
	}
}

func gameLanguageFromNest(language nest.GameLanguage) *model.GameLanguage {
	return &model.GameLanguage{
		ID:       language.ID.String(),
		GameID:   language.GameID.String(),
		Language: language.Language,
		Title:    language.Title,
	}
}

func gamePageFromNest(page nest.GamePage) *model.GamePage {
	games := make([]*model.Game, 0, len(page.Data))
	for _, game := range page.Data {
		games = append(games, gameFromNest(game))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.GamePage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: games}
}

func developerFromNest(developer nest.Developer) *model.Developer {
	return &model.Developer{
		ID:          developer.ID.String(),
		Name:        developer.Name,
		FoundedYear: developer.FoundedYear,
		Bio:         developer.Bio,
		CreatedAt:   developer.CreatedAt,
		UpdatedAt:   developer.UpdatedAt,
	}
}

func developerPageFromNest(page nest.DeveloperPage) *model.DeveloperPage {
	developers := make([]*model.Developer, 0, len(page.Data))
	for _, developer := range page.Data {
		developers = append(developers, developerFromNest(developer))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.DeveloperPage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: developers}
}

func publisherFromNest(publisher nest.Publisher) *model.Publisher {
	return &model.Publisher{
		ID:          publisher.ID.String(),
		Name:        publisher.Name,
		FoundedYear: publisher.FoundedYear,
		Bio:         publisher.Bio,
		CreatedAt:   publisher.CreatedAt,
		UpdatedAt:   publisher.UpdatedAt,
	}
}

func publisherPageFromNest(page nest.PublisherPage) *model.PublisherPage {
	publishers := make([]*model.Publisher, 0, len(page.Data))
	for _, publisher := range page.Data {
		publishers = append(publishers, publisherFromNest(publisher))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.PublisherPage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: publishers}
}

// serviceUserForViewer exposes email only to the user themselves and to admins.
func serviceUserForViewer(viewer *middleware.Viewer, user nest.ServiceUser) *model.ServiceUser {
	result := serviceUserFromNest(user)
	if viewer == nil || (viewer.UserID != result.ID && viewer.Role != auth.RoleAdmin) {
		result.Email = nil
	}
	return result
}

func serviceUserFromNest(user nest.ServiceUser) *model.ServiceUser {
	email := user.Email
	return &model.ServiceUser{
		ID:        user.ID.String(),
		Username:  user.Username,
		Email:     &email,
		Bio:       user.Bio,
		AvatarURL: user.AvatarURL,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func serviceUserPageFromNest(page nest.ServiceUserPage) *model.ServiceUserPage {
	users := make([]*model.ServiceUser, 0, len(page.Data))
	for _, user := range page.Data {
		users = append(users, serviceUserFromNest(user))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.ServiceUserPage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: users}
}

func companyRefFromNest(company *nest.CompanyRef) *model.GameCompanyRef {
	if company == nil {
		return nil
	}
	return &model.GameCompanyRef{
		ID:   company.ID.String(),
		Name: company.Name,
	}
}

func jsonIDPtr(id *nest.JSONID) *string {
	if id == nil {
		return nil
	}
	value := id.String()
	return &value
}

func valueOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

type paginationInfo struct {
	totalPages  int
	hasNext     bool
	hasPrevious bool
}

func pageInfo(total, page, limit int) paginationInfo {
	if limit <= 0 {
		return paginationInfo{}
	}
	totalPages := (total + limit - 1) / limit
	return paginationInfo{
		totalPages:  totalPages,
		hasNext:     page < totalPages,
		hasPrevious: page > 1,
	}
}

func validatePagination(page, limit int) error {
	if page < 1 {
		return badUserInput("page must be at least 1")
	}
	if limit < 1 || limit > 100 {
		return badUserInput("limit must be between 1 and 100")
	}
	return nil
}

func numericID(value *string, field string) (*int64, error) {
	if value == nil {
		return nil, nil
	}
	id, err := strconv.ParseInt(*value, 10, 64)
	if err != nil || id < 1 {
		return nil, badUserInput(fmt.Sprintf("%s must be a positive numeric ID", field))
	}
	return &id, nil
}

func isNotFound(err error) bool {
	return services.IsStatusCode(err, http.StatusNotFound)
}

func genreFromNest(value nest.Genre) *model.Genre {
	return &model.Genre{ID: value.ID.String(), Name: value.Name, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, Description: value.Description}
}

func genrePageFromNest(page nest.GenrePage) *model.GenrePage {
	genres := make([]*model.Genre, 0, len(page.Data))
	for _, genre := range page.Data {
		genres = append(genres, genreFromNest(genre))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.GenrePage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: genres}
}

func platformFromNest(value nest.Platform) *model.Platform {
	return &model.Platform{ID: value.ID.String(), Name: value.Name, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt, Manufacturer: value.Manufacturer, ReleaseYear: value.ReleaseYear, PlatformType: value.PlatformType}
}

func platformPageFromNest(page nest.PlatformPage) *model.PlatformPage {
	platforms := make([]*model.Platform, 0, len(page.Data))
	for _, platform := range page.Data {
		platforms = append(platforms, platformFromNest(platform))
	}
	pageInfo := pageInfo(page.Total, page.Page, page.Limit)
	return &model.PlatformPage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: pageInfo.totalPages, HasNextPage: pageInfo.hasNext, HasPreviousPage: pageInfo.hasPrevious, Data: platforms}
}

// updateGamePayload builds a sparse backend payload: omitted fields are left out and
// explicit nulls are sent as null so the backend clears them.
func updateGamePayload(input model.UpdateGameInput) (nest.UpdateGameInput, error) {
	payload := nest.UpdateGameInput{}
	genres, platforms, err := assignmentsToNest(input.Genres, input.Platforms)
	if err != nil {
		return nil, err
	}
	if genres != nil {
		payload["genres"] = *genres
	}
	if platforms != nil {
		payload["platforms"] = *platforms
	}
	if input.Title.IsSet() {
		if input.Title.Value() == nil {
			return nil, badUserInput("title cannot be null")
		}
		payload["title"] = *input.Title.Value()
	}
	if input.ReleaseDate.IsSet() {
		payload["release_date"] = input.ReleaseDate.Value()
	}
	if input.Description.IsSet() {
		payload["description"] = input.Description.Value()
	}
	if input.CoverURL.IsSet() {
		payload["cover_url"] = input.CoverURL.Value()
	}
	for _, relation := range []struct {
		field, key string
		value      graphql.Omittable[*string]
	}{
		{"developerId", "developer_id", input.DeveloperID},
		{"publisherId", "publisher_id", input.PublisherID},
	} {
		if !relation.value.IsSet() {
			continue
		}
		id, err := numericID(relation.value.Value(), relation.field)
		if err != nil {
			return nil, err
		}
		if id == nil {
			payload[relation.key] = nil
		} else {
			payload[relation.key] = *id
		}
	}
	return payload, nil
}

// Pointers to slices preserve explicit [] when JSON is encoded with omitempty.
func assignmentsToNest(genres []*model.GameGenreAssignmentInput, platforms []*model.GamePlatformAssignmentInput) (*[]nest.GameGenreAssignmentInput, *[]nest.GamePlatformAssignmentInput, error) {
	var gs *[]nest.GameGenreAssignmentInput
	var ps *[]nest.GamePlatformAssignmentInput
	if genres != nil {
		values := make([]nest.GameGenreAssignmentInput, 0, len(genres))
		for _, g := range genres {
			id, err := numericID(&g.GenreID, "genreId")
			if err != nil {
				return nil, nil, err
			}
			values = append(values, nest.GameGenreAssignmentInput{GenreID: *id, IsPrimary: g.IsPrimary})
		}
		gs = &values
	}
	if platforms != nil {
		values := make([]nest.GamePlatformAssignmentInput, 0, len(platforms))
		for _, p := range platforms {
			id, err := numericID(&p.PlatformID, "platformId")
			if err != nil {
				return nil, nil, err
			}
			values = append(values, nest.GamePlatformAssignmentInput{PlatformID: *id, ReleaseDate: p.ReleaseDate})
		}
		ps = &values
	}
	return gs, ps, nil
}

func validateRating(rating int) error {
	if rating < 1 || rating > 10 {
		return badUserInput("rating must be an integer from 1 to 10")
	}
	return nil
}
func reviewFromNest(review nest.Review) *model.Review {
	game := &model.ReviewGameRef{ID: review.GameID.String()}
	if review.Game != nil {
		game.Title = review.Game.Title
		game.CoverURL = review.Game.CoverURL
	}
	var viewerVote *model.ReviewVoteType
	if review.ViewerVote != nil {
		vote := model.ReviewVoteType(*review.ViewerVote)
		if vote.IsValid() {
			viewerVote = &vote
		}
	}
	return &model.Review{ID: review.ID.String(), GameID: review.GameID.String(), UserID: review.UserID.String(), Rating: review.Rating, Content: review.Content, VoteScore: review.VoteScore, Author: &model.ReviewAuthor{ID: review.Author.ID.String(), Username: review.Author.Username, AvatarURL: review.Author.AvatarURL}, Game: game, ViewerVote: viewerVote, CreatedAt: review.CreatedAt, UpdatedAt: review.UpdatedAt}
}
func reviewPageFromNest(page nest.ReviewPage) *model.ReviewPage {
	data := make([]*model.Review, 0, len(page.Data))
	for _, review := range page.Data {
		data = append(data, reviewFromNest(review))
	}
	info := pageInfo(page.Total, page.Page, page.Limit)
	return &model.ReviewPage{Total: page.Total, Page: page.Page, Limit: page.Limit, TotalPages: info.totalPages, HasNextPage: info.hasNext, HasPreviousPage: info.hasPrevious, Data: data}
}
