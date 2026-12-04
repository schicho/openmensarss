package openmensarss

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/gorilla/feeds"
	"github.com/j0hax/go-openmensa"
)

const OpenMensaRSSGenerator string = "OpenMensa RSS Generator"

// Metadata contains the general metadata used for generated feeds.
type Metadata struct {
	Description string
	Author      feeds.Author
	Link        feeds.Link
	Image       feeds.Image
}

// Client generates OpenMensa feeds using its own metadata configuration.
type Client struct {
	metadata Metadata
}

// NewClient creates a client using the supplied feed metadata.
func NewClient(metadata Metadata) *Client {
	return &Client{metadata: metadata}
}

// DefaultClient uses the standard OpenMensa RSS metadata.
var DefaultClient = NewClient(Metadata{
	Description: "Automated RSS feed using OpenMensa",
	Author:      feeds.Author{Name: OpenMensaRSSGenerator, Email: "johann.schicho@tuwien.ac.at"},
	Link:        feeds.Link{Href: "https://schicho.github.io/openmensarss/"},
	Image:       feeds.Image{Url: "https://schicho.github.io/openmensarss/omrss.gif", Title: OpenMensaRSSGenerator, Link: "https://schicho.github.io/openmensarss/"},
})

// FeedForCanteenID creates a feed of the canteen menu on a certain day.
// The id specifies the canteen from OpenMensa. The day is selected by passing a time stamp.
//
// It uses DefaultClient's metadata. Use Client.FeedForCanteenID to generate a feed
// with custom metadata.
func FeedForCanteenID(id int, date time.Time) (*feeds.Feed, error) {
	return DefaultClient.FeedForCanteenID(id, date)
}

// FeedForCanteenID creates a feed of the canteen menu on a certain day.
// The id specifies the canteen from OpenMensa. The day is selected by passing a time stamp.
//
// Returns an error if the OpenMensa API does not provide data for the specified input.
func (c *Client) FeedForCanteenID(id int, date time.Time) (*feeds.Feed, error) {
	canteen, err := openmensa.GetCanteen(id)
	if err != nil {
		return nil, err
	}

	return c.FeedForCanteen(canteen, date)
}

// FeedForCanteen creates a feed of the canteen menu on a certain day.
// The Canteen struct specifies the canteen from OpenMensa. The day is selected by passing a time stamp.
//
// It uses DefaultClient's metadata. Use Client.FeedForCanteen to generate a feed
// with custom metadata.
func FeedForCanteen(canteen *openmensa.Canteen, date time.Time) (*feeds.Feed, error) {
	return DefaultClient.FeedForCanteen(canteen, date)
}

// FeedForCanteen creates a feed of the canteen menu on a certain day using this
// client's metadata.
//
// Returns an error if the OpenMensa API does not provide data for the specified input.
func (c *Client) FeedForCanteen(canteen *openmensa.Canteen, date time.Time) (*feeds.Feed, error) {
	menu, err := canteen.MenuOn(date)
	if err != nil {
		return nil, err
	}

	return c.feedForMenu(canteen, menu, date), nil
}

func (c *Client) feedForMenu(canteen *openmensa.Canteen, menu *openmensa.Menu, date time.Time) *feeds.Feed {
	feed := &feeds.Feed{
		Title:       canteen.Name + " " + date.Format("(Mon, 02 Jan 2006)"),
		Link:        copyLink(c.metadata.Link),
		Description: c.metadata.Description,
		Author:      copyAuthor(c.metadata.Author),
		Image:       copyImage(c.metadata.Image),
		Created:     time.Now(),
	}

	feed.Items = make([]*feeds.Item, 0, len(menu.Meals))

	for _, meal := range menu.Meals {
		feed.Add(createFeedItem(meal, date, c.metadata.Link))
	}

	return feed
}

func createFeedItem(meal openmensa.Meal, date time.Time, link feeds.Link) *feeds.Item {
	prices := []string{}

	var roles = [...]string{"students", "pupils", "employees", "others"}

	for _, r := range roles {
		// null values of the OpenMensa API are unmarshalled into 0.0
		v, ok := meal.Prices[r]
		if !ok || v == 0.0 {
			continue
		}
		prices = append(prices, fmt.Sprintf("%v: %.2f", strings.Title(r), v))
	}

	priceInfo := strings.Join(prices, ", ")
	allergenInfo := fmt.Sprintf("(%v)", strings.Join(meal.Notes, ", "))

	return &feeds.Item{
		Title:       meal.Name,
		Description: fmt.Sprintf("%v %v %v", meal.Category, allergenInfo, priceInfo),
		Link:        copyLink(link),
		Id:          generateGUID(meal.Name, date),
		IsPermaLink: "false",
	}
}

func copyAuthor(author feeds.Author) *feeds.Author {
	return &feeds.Author{Name: author.Name, Email: author.Email}
}

func copyLink(link feeds.Link) *feeds.Link {
	return &feeds.Link{Href: link.Href, Rel: link.Rel, Type: link.Type}
}

func copyImage(image feeds.Image) *feeds.Image {
	return &feeds.Image{Url: image.Url, Title: image.Title, Link: image.Link}
}

func generateGUID(title string, date time.Time) string {
	content := fmt.Sprintf("%s|%s", title, date.Format("2006-01-02"))
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}
