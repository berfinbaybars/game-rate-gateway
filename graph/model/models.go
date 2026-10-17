package model

type AuthPayload struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  Role   `json:"role"`
}

type Game struct {
	ID            string             `json:"id"`
	Title         string             `json:"title"`
	ReleaseDate   *string            `json:"releaseDate,omitempty"`
	Description   *string            `json:"description,omitempty"`
	DeveloperID   *string            `json:"developerID,omitempty"`
	PublisherID   *string            `json:"publisherID,omitempty"`
	Developer     *GameCompanyRef    `json:"developer,omitempty"`
	Publisher     *GameCompanyRef    `json:"publisher,omitempty"`
	Genres        []*GameGenreRef    `json:"genres"`
	Platforms     []*GamePlatformRef `json:"platforms"`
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
	Email     string  `json:"email"`
	Bio       *string `json:"bio,omitempty"`
	AvatarURL *string `json:"avatarURL,omitempty"`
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
	GameID   string `json:"gameID"`
	Language string `json:"language"`
	Title    string `json:"title"`
}

type SignupInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateGameInput struct {
	Title       string  `json:"title"`
	ReleaseDate *string `json:"releaseDate,omitempty"`
	Description *string `json:"description,omitempty"`
	DeveloperID *string `json:"developerID,omitempty"`
	PublisherID *string `json:"publisherID,omitempty"`
}

type UpdateGameInput struct {
	Title       *string `json:"title,omitempty"`
	ReleaseDate *string `json:"releaseDate,omitempty"`
	Description *string `json:"description,omitempty"`
	DeveloperID *string `json:"developerID,omitempty"`
	PublisherID *string `json:"publisherID,omitempty"`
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
	AvatarURL *string `json:"avatarURL,omitempty"`
}

type UpdateServiceUserInput struct {
	Username  *string `json:"username,omitempty"`
	Bio       *string `json:"bio,omitempty"`
	AvatarURL *string `json:"avatarURL,omitempty"`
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
