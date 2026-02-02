package remark42

import (
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Comment represents a Remark42 comment structure
type Comment struct {
	ID          string                 `json:"id"`
	ParentID    string                 `json:"pid"`
	Text        string                 `json:"text"`
	Orig        string                 `json:"orig"`
	User        User                   `json:"user"`
	Locator     Locator                `json:"locator"`
	Score       int                    `json:"score"`
	Votes       map[string]bool        `json:"votes"`
	VotedIPs    map[string]VotedIPInfo `json:"voted_ips,omitempty"`
	Vote        int                    `json:"vote"`
	Controversy float64                `json:"controversy"`
	Timestamp   time.Time              `json:"time"`
	Edit        *Edit                  `json:"edit,omitempty"`
	Pin         bool                   `json:"pin"`
	Deleted     bool                   `json:"deleted"`
	Imported    bool                   `json:"imported"`
	PostTitle   string                 `json:"title,omitempty"`
}

// User represents a Remark42 user
type User struct {
	Name              string `json:"name"`
	ID                string `json:"id"`
	Picture           string `json:"picture,omitempty"`
	IP                string `json:"ip,omitempty"`
	Admin             bool   `json:"admin,omitempty"`
	Blocked           bool   `json:"block,omitempty"`
	Verified          bool   `json:"verified,omitempty"`
	EmailSubscription bool   `json:"email_subscription,omitempty"`
	SiteID            string `json:"site_id,omitempty"`
	PaidSub           bool   `json:"paid_sub,omitempty"`
}

// Locator represents post location
type Locator struct {
	SiteID string `json:"site"`
	URL    string `json:"url"`
}

// Edit represents edit metadata
type Edit struct {
	Timestamp time.Time `json:"time"`
	Summary   string    `json:"summary,omitempty"`
}

// VotedIPInfo represents vote metadata
type VotedIPInfo struct {
	Timestamp time.Time `json:"time"`
	Value     bool      `json:"val"`
}

// PostInfo represents post metadata
type PostInfo struct {
	URL       string    `json:"url"`
	Count     int       `json:"count"`
	ReadOnly  bool      `json:"read_only,omitempty"`
	FirstTS   time.Time `json:"first_time,omitempty"`
	LastTS    time.Time `json:"last_time,omitempty"`
}

// Config holds BoltDB configuration
type Config struct {
	DBPath string
	SiteID string
}

// Importer handles importing comments to Remark42 BoltDB
type Importer struct {
	db     *bolt.DB
	siteID string
	dryRun bool
}

// NewImporter creates a new Remark42 importer
func NewImporter(cfg Config, dryRun bool) (*Importer, error) {
	db, err := bolt.Open(cfg.DBPath, 0600, &bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("failed to open BoltDB: %w", err)
	}

	return &Importer{
		db:     db,
		siteID: cfg.SiteID,
		dryRun: dryRun,
	}, nil
}

// ImportComments imports comments into Remark42 BoltDB
func (i *Importer) ImportComments(comments []Comment) error {
	if i.dryRun {
		fmt.Printf("[DRY RUN] Would import %d comments\n", len(comments))
		for idx, c := range comments {
			fmt.Printf("[DRY RUN] Comment %d: ID=%s, User=%s, URL=%s, Text=%s...\n",
				idx+1, c.ID, c.User.Name, c.Locator.URL, truncate(c.Text, 50))
		}
		return nil
	}

	return i.db.Update(func(tx *bolt.Tx) error {
		// Group comments by URL for efficient insertion
		commentsByURL := make(map[string][]Comment)
		for _, c := range comments {
			commentsByURL[c.Locator.URL] = append(commentsByURL[c.Locator.URL], c)
		}

		for url, urlComments := range commentsByURL {
			if err := i.importCommentsForURL(tx, url, urlComments); err != nil {
				return fmt.Errorf("failed to import comments for URL %s: %w", url, err)
			}
		}

		return nil
	})
}

// importCommentsForURL imports all comments for a specific URL
func (i *Importer) importCommentsForURL(tx *bolt.Tx, url string, comments []Comment) error {
	// 1. Create/get "posts" bucket
	postsBucket, err := tx.CreateBucketIfNotExists([]byte("posts"))
	if err != nil {
		return fmt.Errorf("failed to create posts bucket: %w", err)
	}

	// 2. Create sub-bucket for this URL
	urlBucket, err := postsBucket.CreateBucketIfNotExists([]byte(url))
	if err != nil {
		return fmt.Errorf("failed to create URL bucket: %w", err)
	}

	// 3. Create/get "last" bucket for chronological index
	lastBucket, err := tx.CreateBucketIfNotExists([]byte("last"))
	if err != nil {
		return fmt.Errorf("failed to create last bucket: %w", err)
	}

	// 4. Create/get "users" bucket
	usersBucket, err := tx.CreateBucketIfNotExists([]byte("users"))
	if err != nil {
		return fmt.Errorf("failed to create users bucket: %w", err)
	}

	// 5. Create/get "info" bucket
	infoBucket, err := tx.CreateBucketIfNotExists([]byte("info"))
	if err != nil {
		return fmt.Errorf("failed to create info bucket: %w", err)
	}

	// Track post info
	var firstTS, lastTS time.Time
	commentCount := 0

	// Import each comment
	for _, comment := range comments {
		// Serialize comment to JSON
		commentJSON, err := json.Marshal(comment)
		if err != nil {
			return fmt.Errorf("failed to marshal comment %s: %w", comment.ID, err)
		}

		// Store in posts/<url>/<commentID>
		if err := urlBucket.Put([]byte(comment.ID), commentJSON); err != nil {
			return fmt.Errorf("failed to store comment %s: %w", comment.ID, err)
		}

		// Add to "last" bucket with timestamp key
		timestampKey := comment.Timestamp.Format("2006-01-02T15:04:05.000000000Z07:00")
		reference := fmt.Sprintf("%s!!%s", url, comment.ID)
		if err := lastBucket.Put([]byte(timestampKey), []byte(reference)); err != nil {
			return fmt.Errorf("failed to add to last bucket: %w", err)
		}

		// Add to users bucket
		userBucket, err := usersBucket.CreateBucketIfNotExists([]byte(comment.User.ID))
		if err != nil {
			return fmt.Errorf("failed to create user bucket: %w", err)
		}
		if err := userBucket.Put([]byte(timestampKey), []byte(reference)); err != nil {
			return fmt.Errorf("failed to add to user bucket: %w", err)
		}

		// Track post info
		commentCount++
		if firstTS.IsZero() || comment.Timestamp.Before(firstTS) {
			firstTS = comment.Timestamp
		}
		if lastTS.IsZero() || comment.Timestamp.After(lastTS) {
			lastTS = comment.Timestamp
		}

		fmt.Printf("Imported comment: ID=%s, User=%s, URL=%s\n", comment.ID, comment.User.Name, url)
	}

	// Update post info
	postInfo := PostInfo{
		URL:     url,
		Count:   commentCount,
		FirstTS: firstTS,
		LastTS:  lastTS,
	}
	postInfoJSON, err := json.Marshal(postInfo)
	if err != nil {
		return fmt.Errorf("failed to marshal post info: %w", err)
	}
	if err := infoBucket.Put([]byte(url), postInfoJSON); err != nil {
		return fmt.Errorf("failed to store post info: %w", err)
	}

	fmt.Printf("Imported %d comments for URL: %s\n", commentCount, url)
	return nil
}

// Close closes the BoltDB connection
func (i *Importer) Close() error {
	return i.db.Close()
}

// GetStats returns statistics about the database
func (i *Importer) GetStats() (map[string]int, error) {
	stats := make(map[string]int)

	err := i.db.View(func(tx *bolt.Tx) error {
		// Count posts
		if bucket := tx.Bucket([]byte("posts")); bucket != nil {
			stats["posts"] = bucket.Stats().BucketN - 1 // -1 for the root bucket
		}

		// Count total comments
		if bucket := tx.Bucket([]byte("last")); bucket != nil {
			stats["comments"] = bucket.Stats().KeyN
		}

		// Count users
		if bucket := tx.Bucket([]byte("users")); bucket != nil {
			stats["users"] = bucket.Stats().BucketN - 1 // -1 for the root bucket
		}

		return nil
	})

	return stats, err
}

// truncate helper function
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
