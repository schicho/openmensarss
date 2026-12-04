# OpenMensaRSS

[![OpenMensaRSS Logo](rss/omrss.gif)](https://schicho.github.io/openmensarss/)

OpenMensa RSS library and feed generation in Go.

## Library Usage

This library provides package-level functions to query OpenMensa using [go-openmensa](https://github.com/j0hax/go-openmensa) for a canteen, returning a [`gorilla/feeds` Feed](https://github.com/gorilla/feeds). These functions use `openmensarss.DefaultClient`.

For custom feed metadata, create a client. Each client keeps its own metadata, so multiple configurations can be used independently:

```go
client := openmensarss.NewClient(openmensarss.Metadata{
    Description: "My canteen feeds",
    Author:      feeds.Author{Name: "Example", Email: "rss@example.com"},
    Link:        feeds.Link{Href: "https://example.com/feeds"},
    Image:       feeds.Image{Url: "https://example.com/feed.png", Title: "Example", Link: "https://example.com"},
})

feed, err := client.FeedForCanteenID(1098, time.Now())
if err != nil {
    return err
}
```

The returned feed structs can subsequently be modified and exported as RSS or Atom. Feed metadata objects are copied into each generated feed, so modifying a feed does not change the client's configuration.

## Automatic RSS Feed Generation

This repository also implements automatic RSS feed generation.
The feeds are generated daily and subsequently published on GitHub pages.

The published RSS feeds use the same IDs as OpenMensa, e.g. the TU Wien canteen is served at https://schicho.github.io/openmensarss/1098.xml.

More feeds can be found at https://schicho.github.io/openmensarss/.

##  How to Use the RSS Feeds

You can subscribe to any canteen's RSS feed using Tuwel (TU Wien's Moodle platform) or your preferred RSS reader. Just copy the feed URL and add it to your dashboard or reader to receive menu updates directly from OpenMensa.

On Tuwel, enable edit mode (top right), add a new RSS block, and paste the feed URL. Enable item descriptions to see prices and allergen details.
