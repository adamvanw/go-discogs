package discogs

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type MarketplaceListing struct {
	Id          int    `json:"listing_id"`
	ResourceUrl string `json:"resource_url"`
}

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
	CatalogNumber string `json:"catalog_number"`
	ResourceUrl   string `json:"resource_url"`
	Year          int    `json:"year"`
	Id            int    `json:"id"`
	Description   string `json:"description"`
	Artist        string `json:"artist,omitempty"`
	Title         string `json:"title"`
	Format        string `json:"format"`
	Thumbnail     string `json:"thumbnail"`

	// Listing owner attributes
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

	// Listing owner attributes
	Quantity int    `json:"quantity,omitempty"`
	Location string `json:"location,omitempty"`
}

type InventoryListings struct {
	Pagination Page               `json:"pagination"`
	Items      []InventoryListing `json:"listings"`
}

type inventoryService struct {
	request requestFunc
	write   writeFunc
	url     string
}

type InventoryService interface {
	// Returns the list of listings in a user's inventory.
	// Authentication is required.
	Inventory(ctx context.Context, username string, status string, pagination *Pagination) (*InventoryListings, error)
	// Adds a Marketplace listing to a user's invetory.
	// Authentication as the account owner is required.
	NewInventoryListing(ctx context.Context, releaseId int, mediaCondition string, price float32,
		status string, options ListingOptions) (*MarketplaceListing, error)
}

func newInventoryService(req requestFunc, write writeFunc, url string) InventoryService {
	return &inventoryService{
		request: req,
		write:   write,
		url:     url,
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

type ListingOptions struct {
	SleeveCondition string
	Comments        string
	AllowOffers     bool
	Quantity        int
	ExternalId      string
	Location        string
	Weight          float32
	FormatQuantity  float32
}

func (s *inventoryService) NewInventoryListing(ctx context.Context, releaseId int, mediaCondition string,
	price float32, status string, options ListingOptions) (*MarketplaceListing, error) {

	if releaseId <= 0 {
		return nil, ErrInvalidReleaseID
	}

	if price <= 0 {
		return nil, ErrInvalidPrice
	}

	if status != "For Sale" && status != "Draft" {
		return nil, &Error{"invalid status"}
	}

	payload := map[string]interface{}{
		"release_id": releaseId,
		"condition":  mediaCondition,
		"price":      price,
		"status":     status,
	}

	// Optional fields
	if options.AllowOffers {
		payload["allow_offers"] = true
	}
	if len(options.Comments) > 0 {
		payload["comments"] = options.Comments
	}
	if len(options.Location) > 0 {
		payload["location"] = options.Location
	}
	if len(options.SleeveCondition) > 0 {
		payload["sleeve_condition"] = options.SleeveCondition
	}
	if len(options.ExternalId) > 0 {
		payload["external_id"] = options.ExternalId
	}
	if options.Quantity > 1 {
		payload["quantity"] = options.Quantity
	}
	if options.FormatQuantity > 0.0 {
		payload["format_quantity"] = options.FormatQuantity
	}
	if options.Weight > 0.0 {
		payload["weight"] = options.Weight
	}

	uri := s.url + "/marketplace/listings"

	var resp *MarketplaceListing
	e := s.write(ctx, uri, "POST", url.Values{}, payload, &resp, http.StatusCreated)

	return resp, e
}
