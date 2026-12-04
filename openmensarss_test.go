package openmensarss

import (
	"testing"
	"time"

	"github.com/gorilla/feeds"
	"github.com/j0hax/go-openmensa"
)

func TestFeedMetadataIsIndependentBetweenFeeds(t *testing.T) {
	client := NewClient(Metadata{
		Description: "Custom description",
		Author:      feeds.Author{Name: "Custom author"},
		Link:        feeds.Link{Href: "https://example.com"},
		Image:       feeds.Image{Url: "https://example.com/image.png"},
	})
	canteen := &openmensa.Canteen{Name: "Example canteen"}
	menu := &openmensa.Menu{}
	date := time.Date(2026, time.December, 4, 0, 0, 0, 0, time.UTC)

	first := client.feedForMenu(canteen, menu, date)
	first.Link.Href = "https://changed.example.com"
	first.Author.Name = "Changed author"
	first.Image.Url = "https://changed.example.com/image.png"

	second := client.feedForMenu(canteen, menu, date)
	if second.Link.Href != "https://example.com" {
		t.Errorf("second feed link = %q, want %q", second.Link.Href, "https://example.com")
	}
	if second.Author.Name != "Custom author" {
		t.Errorf("second feed author = %q, want %q", second.Author.Name, "Custom author")
	}
	if second.Image.Url != "https://example.com/image.png" {
		t.Errorf("second feed image URL = %q, want %q", second.Image.Url, "https://example.com/image.png")
	}
	if client.metadata.Link.Href != "https://example.com" {
		t.Errorf("client link = %q, want %q", client.metadata.Link.Href, "https://example.com")
	}
}
