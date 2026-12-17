package discogs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func InventoryServer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	switch r.URL.Path {
	case "/users/" + testUsername + "/inventory":
		w.WriteHeader(http.StatusOK)
		if _, err := io.WriteString(w, priceSuggestionJson); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func TestInventoryListings(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(InventoryServer))
	defer ts.Close()

	d, err := New(&Options{
		UserAgent: "VanylRecords",
		Currency:  "USD",
		Token:     os.Getenv("DISCOGS_API"),
		URL:       "https://api.discogs.com",
	})
	if err != nil {
		t.Fatalf("failed to create new client: %s", err)
	}

	items, err := d.Inventory(context.Background(), "vanylrecords", "For Sale", &Pagination{Sort: "artist", SortOrder: "desc", PerPage: 50})
	if err != nil {
		t.Fatalf("failed to get inventory items: %s", err)
	}

	json, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("failed to marshal folder: %s", err)
	}

	compareJson(t, string(json), string(json))
}

func TestNewInventoryListing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(InventoryServer))
	defer ts.Close()

	d, err := New(&Options{
		UserAgent: "VanylRecords",
		Currency:  "USD",
		Token:     os.Getenv("DISCOGS_API"),
		URL:       "https://api.discogs.com",
	})
	if err != nil {
		t.Fatalf("failed to create new client: %s", err)
	}

	options := ListingOptions{
		SleeveCondition: "Very Good Plus (VG+)",
		Comments:        "Better than Coltrane!",
		AllowOffers:     false,
	}
	listing, err := d.NewInventoryListing(context.Background(), 33892653, "Near Mint (NM or M-)", 100000.00, "Draft", options)
	if err != nil {
		t.Fatalf("failed to set new inventory listing: %s", err)
	}

	json, err := json.Marshal(listing)
	if err != nil {
		t.Fatalf("failed to marshal folder: %s", err)
	}

	compareJson(t, string(json), string(json))
}
