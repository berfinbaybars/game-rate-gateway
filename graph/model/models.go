package model

import "github.com/99designs/gqlgen/graphql"

type AuthPayload struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

type User struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Role      Role    `json:"role"`
	Username  string  `json:"username"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type Game struct {
	ID            string             `json:"id"`
	Title         string             `json:"title"`
	ReleaseDate   *string            `json:"releaseDate,omitempty"`
	Description   *string            `json:"description,omitempty"`
	CoverURL      *string            `json:"coverUrl,omitempty"`
	DeveloperID   *string            `json:"developerId,omitempty"`
	PublisherID   *string            `json:"publisherId,omitempty"`
	Developer     *GameCompanyRef    `json:"developer,omitempty"`
	Publisher     *GameCompanyRef    `json:"publisher,omitempty"`
	Genres        []*GameGenreRef    `json:"genres"`
	Platforms     []*GamePlatformRef `json:"platforms"`
	ReviewCount   int                `json:"reviewCount"`
	AverageRating *float64           `json:"averageRating,omitempty"`
	CreatedAt     *string            `json:"createdAt,omitempty"`
	UpdatedAt     *string            `json:"updatedAt,omitempty"`
}

type GamePage struct {
	Total           int     `json:"total"`
	Page            int     `json:"page"`
	Limit           int     `json:"limit"`
	TotalPages      int     `json:"totalPages"`
	HasNextPage     bool    `json:"hasNextPage"`
	HasPreviousPage bool    `json:"hasPreviousPage"`
	Data            []*Game `json:"data"`
}

type Developer struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
	UpdatedAt   *string `json:"updatedAt,omitempty"`
}

type DeveloperPage struct {
	Total           int          `json:"total"`
	Page            int          `json:"page"`
	Limit           int          `json:"limit"`
	TotalPages      int          `json:"totalPages"`
	HasNextPage     bool         `json:"hasNextPage"`
	HasPreviousPage bool         `json:"hasPreviousPage"`
	Data            []*Developer `json:"data"`
}

type Publisher struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
	UpdatedAt   *string `json:"updatedAt,omitempty"`
}

type PublisherPage struct {
	Total           int          `json:"total"`
	Page            int          `json:"page"`
	Limit           int          `json:"limit"`
	TotalPages      int          `json:"totalPages"`
	HasNextPage     bool         `json:"hasNextPage"`
	HasPreviousPage bool         `json:"hasPreviousPage"`
	Data            []*Publisher `json:"data"`
}

type ServiceUser struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	Email     *string `json:"email,omitempty"`
	Bio       *string `json:"bio,omitempty"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
	CreatedAt *string `json:"createdAt,omitempty"`
	UpdatedAt *string `json:"updatedAt,omitempty"`
}

type ServiceUserPage struct {
	Total           int            `json:"total"`
	Page            int            `json:"page"`
	Limit           int            `json:"limit"`
	TotalPages      int            `json:"totalPages"`
	HasNextPage     bool           `json:"hasNextPage"`
	HasPreviousPage bool           `json:"hasPreviousPage"`
	Data            []*ServiceUser `json:"data"`
}

type GameCompanyRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type GameGenreRef struct {
	ID        string    `json:"id"`
	IsPrimary bool      `json:"isPrimary"`
	Genre     *NamedRef `json:"genre"`
}

type GamePlatformRef struct {
	ID          string    `json:"id"`
	ReleaseDate *string   `json:"releaseDate,omitempty"`
	Platform    *NamedRef `json:"platform"`
}

type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type GameLanguage struct {
	ID       string `json:"id"`
	GameID   string `json:"gameId"`
	Language string `json:"language"`
	Title    string `json:"title"`
}

type SignupInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Username string `json:"username"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateGameInput struct {
	Genres      []*GameGenreAssignmentInput    `json:"genres,omitempty"`
	Platforms   []*GamePlatformAssignmentInput `json:"platforms,omitempty"`
	Title       string                         `json:"title"`
	ReleaseDate *string                        `json:"releaseDate,omitempty"`
	Description *string                        `json:"description,omitempty"`
	CoverURL    *string                        `json:"coverUrl,omitempty"`
	DeveloperID *string                        `json:"developerId,omitempty"`
	PublisherID *string                        `json:"publisherId,omitempty"`
}

type UpdateGameInput struct {
	Genres      []*GameGenreAssignmentInput    `json:"genres,omitempty"`
	Platforms   []*GamePlatformAssignmentInput `json:"platforms,omitempty"`
	Title       graphql.Omittable[*string]     `json:"title,omitempty"`
	ReleaseDate graphql.Omittable[*string]     `json:"releaseDate,omitempty"`
	Description graphql.Omittable[*string]     `json:"description,omitempty"`
	CoverURL    graphql.Omittable[*string]     `json:"coverUrl,omitempty"`
	DeveloperID graphql.Omittable[*string]     `json:"developerId,omitempty"`
	PublisherID graphql.Omittable[*string]     `json:"publisherId,omitempty"`
}

type CreateDeveloperInput struct {
	Name        string  `json:"name"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type UpdateDeveloperInput struct {
	Name        *string `json:"name,omitempty"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type CreatePublisherInput struct {
	Name        string  `json:"name"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type UpdatePublisherInput struct {
	Name        *string `json:"name,omitempty"`
	FoundedYear *int    `json:"foundedYear,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type CreateServiceUserInput struct {
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Password  string  `json:"password"`
	Bio       *string `json:"bio,omitempty"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type UpdateServiceUserInput struct {
	Username  *string `json:"username,omitempty"`
	Bio       *string `json:"bio,omitempty"`
	AvatarURL *string `json:"avatarUrl,omitempty"`
}

type UpdateServiceUserPasswordInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type Role string

const (
	RoleUser  Role = "USER"
	RoleAdmin Role = "ADMIN"
)

type Genre struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
	UpdatedAt   *string `json:"updatedAt,omitempty"`
}

type GenrePage struct {
	Total           int      `json:"total"`
	Page            int      `json:"page"`
	Limit           int      `json:"limit"`
	TotalPages      int      `json:"totalPages"`
	HasNextPage     bool     `json:"hasNextPage"`
	HasPreviousPage bool     `json:"hasPreviousPage"`
	Data            []*Genre `json:"data"`
}

type CreateGenreInput struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type UpdateGenreInput struct {
	Name        graphql.Omittable[*string] `json:"name,omitempty"`
	Description graphql.Omittable[*string] `json:"description,omitempty"`
}

type Platform struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Manufacturer *string `json:"manufacturer,omitempty"`
	ReleaseYear  *int    `json:"releaseYear,omitempty"`
	PlatformType *string `json:"platformType,omitempty"`
	CreatedAt    *string `json:"createdAt,omitempty"`
	UpdatedAt    *string `json:"updatedAt,omitempty"`
}

type PlatformPage struct {
	Total           int         `json:"total"`
	Page            int         `json:"page"`
	Limit           int         `json:"limit"`
	TotalPages      int         `json:"totalPages"`
	HasNextPage     bool        `json:"hasNextPage"`
	HasPreviousPage bool        `json:"hasPreviousPage"`
	Data            []*Platform `json:"data"`
}

type CreatePlatformInput struct {
	Name         string  `json:"name,omitempty"`
	Manufacturer *string `json:"manufacturer,omitempty"`
	ReleaseYear  *int    `json:"releaseYear,omitempty"`
	PlatformType *string `json:"platformType,omitempty"`
}

type UpdatePlatformInput struct {
	Name         graphql.Omittable[*string] `json:"name,omitempty"`
	Manufacturer graphql.Omittable[*string] `json:"manufacturer,omitempty"`
	ReleaseYear  graphql.Omittable[*int]    `json:"releaseYear,omitempty"`
	PlatformType graphql.Omittable[*string] `json:"platformType,omitempty"`
}

type GameGenreAssignmentInput struct {
	GenreID   string `json:"genreId"`
	IsPrimary *bool  `json:"isPrimary,omitempty"`
}
type GamePlatformAssignmentInput struct {
	PlatformID  string  `json:"platformId"`
	ReleaseDate *string `json:"releaseDate,omitempty"`
}

type UpdateReviewInput struct {
	Rating  graphql.Omittable[*int]    `json:"rating,omitempty"`
	Content graphql.Omittable[*string] `json:"content,omitempty"`
}
