package graph

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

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

func userFromAuth(user auth.User) *model.User {
	return &model.User{
		ID:    user.ID,
		Email: user.Email,
		Role:  model.Role(user.Role),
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
		DeveloperID:   jsonIDPtr(game.DeveloperID),
		PublisherID:   jsonIDPtr(game.PublisherID),
		Developer:     companyRefFromNest(game.Developer),
		Publisher:     companyRefFromNest(game.Publisher),
		Genres:        genres,
		Platforms:     platforms,
		AverageRating: game.AverageRating,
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

func serviceUserFromNest(user nest.ServiceUser) *model.ServiceUser {
	return &model.ServiceUser{
		ID:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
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
