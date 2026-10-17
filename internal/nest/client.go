package nest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"game-rate-gateway/internal/auth"
	"game-rate-gateway/internal/services"
)

type JSONID string

func (id *JSONID) UnmarshalJSON(data []byte) error {
	var number int64
	if err := json.Unmarshal(data, &number); err == nil {
		*id = JSONID(strconv.FormatInt(number, 10))
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*id = JSONID(value)
	return nil
}

func (id JSONID) String() string {
	return string(id)
}

type Identity struct {
	UserID string
	Role   auth.Role
}

type Client struct {
	gameService         *services.Client
	gameLanguageService *services.Client
}

func NewClient(registry *services.Registry) (*Client, error) {
	gameService, err := registry.Service(services.GameService)
	if err != nil {
		return nil, err
	}
	gameLanguageService, err := registry.Service(services.GameLanguageService)
	if err != nil {
		return nil, err
	}

	return &Client{
		gameService:         gameService,
		gameLanguageService: gameLanguageService,
	}, nil
}

type Game struct {
	ID            JSONID            `json:"id"`
	Title         string            `json:"title"`
	ReleaseDate   *string           `json:"release_date"`
	Description   *string           `json:"description"`
	DeveloperID   *JSONID           `json:"developer_id"`
	PublisherID   *JSONID           `json:"publisher_id"`
	Developer     *CompanyRef       `json:"developer"`
	Publisher     *CompanyRef       `json:"publisher"`
	Genres        []GameGenreRef    `json:"genres"`
	Platforms     []GamePlatformRef `json:"platforms"`
	AverageRating *float64          `json:"averageRating"`
	CreatedAt     *string           `json:"created_at"`
	UpdatedAt     *string           `json:"updated_at"`
}

type GamePage = page[Game]

type CompanyRef struct {
	ID   JSONID `json:"id"`
	Name string `json:"name"`
}

type GameGenreRef struct {
	ID        JSONID   `json:"id"`
	IsPrimary bool     `json:"is_primary"`
	Genre     NamedRef `json:"genre"`
}

type GamePlatformRef struct {
	ID          JSONID   `json:"id"`
	ReleaseDate *string  `json:"release_date"`
	Platform    NamedRef `json:"platform"`
}

type NamedRef struct {
	ID   JSONID `json:"id"`
	Name string `json:"name"`
}

type Developer struct {
	ID          JSONID  `json:"id"`
	Name        string  `json:"name"`
	FoundedYear *int    `json:"founded_year"`
	Bio         *string `json:"bio"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

type DeveloperPage = page[Developer]

type Publisher struct {
	ID          JSONID  `json:"id"`
	Name        string  `json:"name"`
	FoundedYear *int    `json:"founded_year"`
	Bio         *string `json:"bio"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
}

type PublisherPage = page[Publisher]

type ServiceUser struct {
	ID        JSONID  `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Bio       *string `json:"bio"`
	AvatarURL *string `json:"avatar_url"`
	CreatedAt *string `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
}

type ServiceUserPage = page[ServiceUser]

type page[T any] struct {
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Data  []T `json:"data"`
}

type GameLanguage struct {
	ID       JSONID `json:"id"`
	GameID   JSONID `json:"gameId"`
	Language string `json:"language"`
	Title    string `json:"title"`
}

type CreateGameInput struct {
	Title       string  `json:"title"`
	ReleaseDate *string `json:"release_date,omitempty"`
	Description *string `json:"description,omitempty"`
	DeveloperID *int64  `json:"developer_id,omitempty"`
	PublisherID *int64  `json:"publisher_id,omitempty"`
}

type UpdateGameInput struct {
	Title       *string `json:"title,omitempty"`
	ReleaseDate *string `json:"release_date,omitempty"`
	Description *string `json:"description,omitempty"`
	DeveloperID *int64  `json:"developer_id,omitempty"`
	PublisherID *int64  `json:"publisher_id,omitempty"`
}

type CreateDeveloperInput struct {
	Name        string  `json:"name"`
	FoundedYear *int    `json:"founded_year,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type UpdateDeveloperInput struct {
	Name        *string `json:"name,omitempty"`
	FoundedYear *int    `json:"founded_year,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type CreatePublisherInput struct {
	Name        string  `json:"name"`
	FoundedYear *int    `json:"founded_year,omitempty"`
	Bio         *string `json:"bio,omitempty"`
}

type UpdatePublisherInput struct {
	Name        *string `json:"name,omitempty"`
	FoundedYear *int    `json:"founded_year,omitempty"`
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
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type UpdateServiceUserPasswordInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (c *Client) GameByID(ctx context.Context, id string) (Game, error) {
	var game Game
	err := c.gameService.Do(ctx, "GET", "/games/"+url.PathEscape(id), nil, nil, &game)
	return game, err
}

func (c *Client) Games(ctx context.Context, page, limit int) (GamePage, error) {
	path := fmt.Sprintf("/games?page=%d&limit=%d", page, limit)
	var games GamePage
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &games)
	return games, err
}

func (c *Client) CreateGame(ctx context.Context, identity Identity, input CreateGameInput) (Game, error) {
	var game Game
	err := c.gameService.Do(ctx, "POST", "/games", toServiceIdentity(identity), input, &game)
	return game, err
}

func (c *Client) UpdateGame(ctx context.Context, identity Identity, id string, input UpdateGameInput) (Game, error) {
	var game Game
	err := c.gameService.Do(ctx, "POST", "/games/"+url.PathEscape(id), toServiceIdentity(identity), input, &game)
	return game, err
}

func (c *Client) DeleteGame(ctx context.Context, identity Identity, id string) (Game, error) {
	var game Game
	err := c.gameService.Do(ctx, "DELETE", "/games/"+url.PathEscape(id), toServiceIdentity(identity), nil, &game)
	return game, err
}

func (c *Client) DeveloperByID(ctx context.Context, id string) (Developer, error) {
	var developer Developer
	err := c.gameService.Do(ctx, "GET", "/developers/"+url.PathEscape(id), nil, nil, &developer)
	return developer, err
}

func (c *Client) Developers(ctx context.Context, pageValue, limit int) (DeveloperPage, error) {
	path := fmt.Sprintf("/developers?page=%d&limit=%d", pageValue, limit)
	var developers DeveloperPage
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &developers)
	return developers, err
}

func (c *Client) CreateDeveloper(ctx context.Context, identity Identity, input CreateDeveloperInput) (Developer, error) {
	var developer Developer
	err := c.gameService.Do(ctx, "POST", "/developers", toServiceIdentity(identity), input, &developer)
	return developer, err
}

func (c *Client) UpdateDeveloper(ctx context.Context, identity Identity, id string, input UpdateDeveloperInput) (Developer, error) {
	var developer Developer
	err := c.gameService.Do(ctx, "POST", "/developers/"+url.PathEscape(id), toServiceIdentity(identity), input, &developer)
	return developer, err
}

func (c *Client) DeleteDeveloper(ctx context.Context, identity Identity, id string) (Developer, error) {
	var developer Developer
	err := c.gameService.Do(ctx, "DELETE", "/developers/"+url.PathEscape(id), toServiceIdentity(identity), nil, &developer)
	return developer, err
}

func (c *Client) PublisherByID(ctx context.Context, id string) (Publisher, error) {
	var publisher Publisher
	err := c.gameService.Do(ctx, "GET", "/publishers/"+url.PathEscape(id), nil, nil, &publisher)
	return publisher, err
}

func (c *Client) Publishers(ctx context.Context, pageValue, limit int) (PublisherPage, error) {
	path := fmt.Sprintf("/publishers?page=%d&limit=%d", pageValue, limit)
	var publishers PublisherPage
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &publishers)
	return publishers, err
}

func (c *Client) CreatePublisher(ctx context.Context, identity Identity, input CreatePublisherInput) (Publisher, error) {
	var publisher Publisher
	err := c.gameService.Do(ctx, "POST", "/publishers", toServiceIdentity(identity), input, &publisher)
	return publisher, err
}

func (c *Client) UpdatePublisher(ctx context.Context, identity Identity, id string, input UpdatePublisherInput) (Publisher, error) {
	var publisher Publisher
	err := c.gameService.Do(ctx, "POST", "/publishers/"+url.PathEscape(id), toServiceIdentity(identity), input, &publisher)
	return publisher, err
}

func (c *Client) DeletePublisher(ctx context.Context, identity Identity, id string) (Publisher, error) {
	var publisher Publisher
	err := c.gameService.Do(ctx, "DELETE", "/publishers/"+url.PathEscape(id), toServiceIdentity(identity), nil, &publisher)
	return publisher, err
}

func (c *Client) ServiceUserByID(ctx context.Context, id string) (ServiceUser, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "GET", "/users/"+url.PathEscape(id), nil, nil, &user)
	return user, err
}

func (c *Client) ServiceUsers(ctx context.Context, pageValue, limit int) (ServiceUserPage, error) {
	path := fmt.Sprintf("/users?page=%d&limit=%d", pageValue, limit)
	var users ServiceUserPage
	err := c.gameService.Do(ctx, "GET", path, nil, nil, &users)
	return users, err
}

func (c *Client) CreateServiceUser(ctx context.Context, identity Identity, input CreateServiceUserInput) (ServiceUser, error) {
	avatarURL := input.AvatarURL
	input.AvatarURL = nil

	var user ServiceUser
	err := c.gameService.Do(ctx, "POST", "/users", toServiceIdentity(identity), input, &user)
	if err != nil || avatarURL == nil {
		return user, err
	}

	return c.UpdateServiceUser(ctx, identity, user.ID.String(), UpdateServiceUserInput{
		AvatarURL: avatarURL,
	})
}

func (c *Client) UpdateServiceUser(ctx context.Context, identity Identity, id string, input UpdateServiceUserInput) (ServiceUser, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "POST", "/users/"+url.PathEscape(id), toServiceIdentity(identity), input, &user)
	return user, err
}

func (c *Client) UpdateServiceUserPassword(ctx context.Context, identity Identity, id string, input UpdateServiceUserPasswordInput) (ServiceUser, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "POST", "/users/"+url.PathEscape(id)+"/password", toServiceIdentity(identity), input, &user)
	return user, err
}

func (c *Client) DeleteServiceUser(ctx context.Context, identity Identity, id string) (ServiceUser, error) {
	var user ServiceUser
	err := c.gameService.Do(ctx, "DELETE", "/users/"+url.PathEscape(id), toServiceIdentity(identity), nil, &user)
	return user, err
}

func (c *Client) LanguagesByGame(ctx context.Context, gameID string) ([]GameLanguage, error) {
	path := "/games/" + url.PathEscape(gameID) + "/languages"
	var languages []GameLanguage
	err := c.gameLanguageService.Do(ctx, "GET", path, nil, nil, &languages)
	return languages, err
}

func toServiceIdentity(identity Identity) *services.Identity {
	return &services.Identity{
		UserID: identity.UserID,
		Role:   identity.Role,
	}
}
