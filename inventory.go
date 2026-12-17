package discogs

import (
	"context"
	"time"
)

type Price struct {
	Currency string  `json:"currency"`
	Value    float32 `json:"value"`
}

type Seller struct {
	Username    string `json:"username"`
	ResourceUrl string `json:"resource_url"`
	Id          int    `json:"id"`
}

type InventoryRelease struct {
	CatalogNumber  string  `json:"catalog_number"`
	ResourceUrl    string  `json:"resource_url"`
	Year           int     `json:"year"`
	Id             int     `json:"id"`
	Description    string  `json:"description"`
	Artist         string  `json:"artist,omitempty"`
	Title          string  `json:"title"`
	Format         string  `json:"format"`
	Thumbnail      string  `json:"thumbnail"`
	Weight         float32 `json:"weight,omitempty"`
	FormatQuantity int     `json:"format_quantity,omitempty"`
	ExternalId     string  `json:"external_id,omitempty"`
}

type InventoryListing struct {
	Id          int       `json:"id"`
	Status      string    `json:"status"`
	Price       Price     `json:"price"`
	AllowOffers bool      `json:"allow_offers"`
	Condition   string    `json:"condition"`
	DatePosted  time.Time `json:"posted"`
	ShipsFrom   string    `json:"ships_from"`
	Uri         string    `json:"uri"`
	Comments    string    `json:"comments"`
	Seller      Seller    `json:"seller"`
	Release     Release   `json:"release"`
	ResourceUrl string    `json:"resource_url"`
	Audio       bool      `json:"audio"`

	// Authenticated endpoints
	// TODO: Verify endpoints
	Quantity int    `json:"quantity,omitempty"`
	Location string `json:"location,omitempty"`
}

type InventoryListings struct {
	Pagination Page               `json:"pagination"`
	Items      []InventoryListing `json:"listings"`
}

type inventoryService struct {
	request  requestFunc
	url      string
	currency string
}

type InventoryService interface {
	// Returns the list of listings in a user's inventory.
	Inventory(ctx context.Context, username string, status string, pagination *Pagination) (*InventoryListings, error)
}

func newInventoryService(req requestFunc, url string, cur string) InventoryService {
	return &inventoryService{
		request:  req,
		url:      url,
		currency: cur,
	}
}

func (s *inventoryService) Inventory(ctx context.Context, username string, status string, pagination *Pagination) (*InventoryListings, error) {
	if username == "" {
		return nil, ErrInvalidUsername
	}
	if pagination != nil {
		if _, ok := validItemsByFolderSort[pagination.Sort]; !ok {
			return nil, ErrInvalidSortKey
		}
	}
	var items *InventoryListings
	err := s.request(ctx, s.url+"/users/"+username+"/inventory", pagination.params(), &items)
	return items, err
}
