package main

import (
	"bytes"
	_ "bytes"
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html/charset"

	"github.com/google/uuid"
	"github.com/nazwadi/gator/internal/database"
)

type RSS1Feed struct { // RSS 1.0(RDF)
	XMLName xml.Name `xml:"RDF"`

	Channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
	} `xml:"channel"`

	Items []RSSItem `xml:"item"`
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	DCDate      string `xml:"date"` // for <dc:date> (Local name is "date")
}

type AtomFeed struct {
	Title string      `xml:"title"`
	Link  string      `xml:"link"`
	Entry []AtomEntry `xml:"entry"`
}

type AtomEntry struct {
	Title string `xml:"title"`
	Link  struct {
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Summary   string `xml:"summary"`
	Content   string `xml:"content"`
	Published string `xml:"published"`
	Updated   string `xml:"updated"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{}
	req.Header.Set("User-Agent", "gator")
	resp, err := (*client).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Detect RSS vs Atom format via root element
	type Root struct {
		XMLName xml.Name
	}
	var r Root
	dec := xml.NewDecoder(bytes.NewReader(respBody))
	dec.CharsetReader = charset.NewReaderLabel
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}

	switch r.XMLName.Local {
	case "rss":
		rss := RSSFeed{}
		dec := xml.NewDecoder(bytes.NewReader(respBody))
		dec.CharsetReader = charset.NewReaderLabel
		err = dec.Decode(&rss)
		if err != nil {
			log.Printf("Error unmarshalling RSS feed: %v", err)
			return nil, err
		}
		return &rss, nil
	case "feed":
		atom := AtomFeed{}
		dec := xml.NewDecoder(bytes.NewReader(respBody))
		dec.CharsetReader = charset.NewReaderLabel
		err = dec.Decode(&atom)
		if err != nil {
			log.Printf("Error unmarshalling Atom feed: %v", err)
			return nil, err
		}
		rss := RSSFeed{}
		rss.Channel.Title = atom.Title
		for _, entry := range atom.Entry {
			rss.Channel.Item = append(rss.Channel.Item, RSSItem{
				Title:       entry.Title,
				Link:        entry.Link.Href,
				Description: entry.Summary,
				PubDate:     entry.Published,
			})
		}
		return &rss, nil
	case "RDF":
		rss1 := RSS1Feed{}
		dec := xml.NewDecoder(bytes.NewReader(respBody))
		dec.CharsetReader = charset.NewReaderLabel
		err = dec.Decode(&rss1)
		if err != nil {
			log.Printf("Error unmarshalling RSS 1.0 feed: %v", err)
			return nil, err
		}
		rss := RSSFeed{}
		rss.Channel.Title = rss1.Channel.Title
		for _, item := range rss1.Items {
			dateStr := item.PubDate
			if dateStr == "" {
				dateStr = item.DCDate
			}
			rss.Channel.Item = append(rss.Channel.Item, RSSItem{
				Title:       item.Title,
				Link:        item.Link,
				Description: item.Description,
				PubDate:     dateStr,
			})
		}
		return &rss, nil
	default:
		// unknown
	}
	return nil, fmt.Errorf("unexpected feed type: %q", r.XMLName.Local)
}

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Println("Couldn't get next feed to fetch:", err)
		return
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Println("Couldn't mark feed to fetch:", err)
		return
	}

	data, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Println("Couldn't fetch feed:", err)
		return
	}

	for _, item := range data.Channel.Item {
		var publishedAt sql.NullTime
		layouts := []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC3339Nano}
		for _, layout := range layouts {
			if t, err := time.Parse(layout, item.PubDate); err == nil {
				publishedAt = sql.NullTime{Time: t, Valid: true}
				break
			}
		}
		//publishedAt = sql.NullTime{Time: tmp, Valid: true}
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		})
		if err != nil {
			if strings.Contains(err.Error(), "unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
		}
	}
}
