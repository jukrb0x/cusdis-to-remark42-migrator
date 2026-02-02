package transformer

import (
	"crypto/sha1"
	"fmt"
	"strings"
	"time"

	"cusdis-to-remark42-migrator/pkg/cusdis"
	"cusdis-to-remark42-migrator/pkg/remark42"

	"github.com/google/uuid"
)

// Config holds transformation configuration
type Config struct {
	SiteID           string
	URLMapping       map[string]string // Cusdis projectID -> base URL
	URLRemapping     map[string]string // Old URL path -> new URL path
	MarkAsImported   bool
}

// Transformer handles conversion from Cusdis to Remark42 format
type Transformer struct {
	cfg           Config
	idMapping     map[string]string // Cusdis ID -> Remark42 ID
	userIDCache   map[string]string // email/nickname -> hashed user ID
}

// NewTransformer creates a new transformer
func NewTransformer(cfg Config) *Transformer {
	return &Transformer{
		cfg:         cfg,
		idMapping:   make(map[string]string),
		userIDCache: make(map[string]string),
	}
}

// Transform converts a slice of Cusdis comments to Remark42 comments
func (t *Transformer) Transform(cusdisComments []cusdis.CusdisComment) ([]remark42.Comment, error) {
	var remark42Comments []remark42.Comment

	// First pass: create ID mappings
	for _, cc := range cusdisComments {
		newID := generateCommentID()
		t.idMapping[cc.ID] = newID
	}

	// Second pass: transform comments
	for _, cc := range cusdisComments {
		rc, err := t.transformComment(cc)
		if err != nil {
			return nil, fmt.Errorf("failed to transform comment %s: %w", cc.ID, err)
		}
		remark42Comments = append(remark42Comments, rc)
	}

	return remark42Comments, nil
}

// transformComment converts a single Cusdis comment to Remark42 format
func (t *Transformer) transformComment(cc cusdis.CusdisComment) (remark42.Comment, error) {
	// Generate or get Remark42 ID
	newID, ok := t.idMapping[cc.ID]
	if !ok {
		return remark42.Comment{}, fmt.Errorf("no ID mapping found for %s", cc.ID)
	}

	// Map parent ID if exists
	var parentID string
	if cc.ParentID.Valid && cc.ParentID.String != "" {
		var found bool
		parentID, found = t.idMapping[cc.ParentID.String]
		if !found {
			// Parent might not be in the dataset (e.g., if filtering by approved)
			// In this case, make it a root comment
			parentID = ""
		}
	}

	// Generate user ID from email or nickname
	userID := t.generateUserID(cc.ByEmail.String, cc.ByNickname)

	// Build Remark42 URL from Cusdis page URL
	pageURL := cc.PageURL.String
	if !cc.PageURL.Valid || pageURL == "" {
		// Use slug as fallback if URL is not set
		pageURL = cc.PageSlug
	}
	locatorURL, err := t.buildLocatorURL(pageURL, cc.ProjectID)
	if err != nil {
		return remark42.Comment{}, err
	}

	// Create Remark42 comment
	rc := remark42.Comment{
		ID:       newID,
		ParentID: parentID,
		Text:     cc.Content,
		Orig:     cc.Content,
		User: remark42.User{
			Name: cc.ByNickname,
			ID:   userID,
			IP:   "", // Not available from Cusdis
		},
		Locator: remark42.Locator{
			SiteID: t.cfg.SiteID,
			URL:    locatorURL,
		},
		Score:       0,
		Votes:       make(map[string]bool),
		VotedIPs:    make(map[string]remark42.VotedIPInfo),
		Controversy: 0,
		Timestamp:   cc.CreatedAt,
		Imported:    t.cfg.MarkAsImported,
		Deleted:     false,
		Pin:         false,
	}

	// Add edit info if comment was updated after creation
	if cc.UpdatedAt.After(cc.CreatedAt.Add(1 * time.Minute)) {
		rc.Edit = &remark42.Edit{
			Timestamp: cc.UpdatedAt,
			Summary:   "Imported from Cusdis",
		}
	}

	return rc, nil
}

// buildLocatorURL constructs the full URL for Remark42
func (t *Transformer) buildLocatorURL(pageURL string, projectID string) (string, error) {
	var fullURL string

	// If pageURL is already a full URL, use it
	if strings.HasPrefix(pageURL, "http://") || strings.HasPrefix(pageURL, "https://") {
		fullURL = pageURL
	} else {
		// Otherwise, use the URL mapping
		baseURL, ok := t.cfg.URLMapping[projectID]
		if !ok {
			return "", fmt.Errorf("no URL mapping found for project %s", projectID)
		}

		// Ensure baseURL doesn't end with /
		baseURL = strings.TrimSuffix(baseURL, "/")

		// Ensure pageURL starts with /
		if !strings.HasPrefix(pageURL, "/") {
			pageURL = "/" + pageURL
		}

		fullURL = baseURL + pageURL
	}

	// Apply URL remapping if configured
	if len(t.cfg.URLRemapping) > 0 {
		fullURL = t.applyURLRemapping(fullURL)
	}

	// Remark42 normalizes URLs with trailing slashes
	// Ensure the URL ends with a trailing slash
	if !strings.HasSuffix(fullURL, "/") {
		fullURL = fullURL + "/"
	}

	return fullURL, nil
}

// applyURLRemapping applies URL remapping rules to the given URL
func (t *Transformer) applyURLRemapping(url string) string {
	// Try to find a direct match first (could be full URL or path)
	if newURL, ok := t.cfg.URLRemapping[url]; ok {
		return newURL
	}

	// If the URL is a full URL (http://... or https://...),
	// try to match just the path part
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		// Extract the path from the full URL
		parts := strings.SplitN(url, "://", 2)
		if len(parts) == 2 {
			// Find the first / after the domain
			domainAndPath := parts[1]
			slashIndex := strings.Index(domainAndPath, "/")
			if slashIndex >= 0 {
				scheme := parts[0]
				domain := domainAndPath[:slashIndex]
				path := domainAndPath[slashIndex+1:] // Remove leading /

				// Try to match the path
				if newPath, ok := t.cfg.URLRemapping[path]; ok {
					// If newPath is a full URL, use it directly
					if strings.HasPrefix(newPath, "http://") || strings.HasPrefix(newPath, "https://") {
						return newPath
					}
					// Otherwise, reconstruct the URL with the new path
					if strings.HasPrefix(newPath, "/") {
						return scheme + "://" + domain + newPath
					}
					return scheme + "://" + domain + "/" + newPath
				}

				// Also try matching without leading slash
				pathWithSlash := "/" + path
				if newPath, ok := t.cfg.URLRemapping[pathWithSlash]; ok {
					if strings.HasPrefix(newPath, "http://") || strings.HasPrefix(newPath, "https://") {
						return newPath
					}
					if strings.HasPrefix(newPath, "/") {
						return scheme + "://" + domain + newPath
					}
					return scheme + "://" + domain + "/" + newPath
				}
			}
		}
	} else {
		// For relative paths, try matching with and without leading slash
		trimmedURL := strings.TrimPrefix(url, "/")
		if newURL, ok := t.cfg.URLRemapping[trimmedURL]; ok {
			return newURL
		}
		if newURL, ok := t.cfg.URLRemapping["/"+trimmedURL]; ok {
			return newURL
		}
	}

	// No mapping found, return original URL
	return url
}

// generateUserID creates a consistent user ID from email or nickname
func (t *Transformer) generateUserID(email, nickname string) string {
	// Use email if available, otherwise nickname
	key := email
	if key == "" {
		key = nickname
	}

	// Check cache
	if cached, ok := t.userIDCache[key]; ok {
		return cached
	}

	// Generate SHA1 hash (consistent with Remark42's approach)
	hash := sha1.Sum([]byte(key))
	userID := fmt.Sprintf("%x", hash)

	t.userIDCache[key] = userID
	return userID
}

// generateCommentID generates a new UUID for Remark42
func generateCommentID() string {
	return uuid.New().String()
}

// GetIDMapping returns the mapping of Cusdis IDs to Remark42 IDs
func (t *Transformer) GetIDMapping() map[string]string {
	return t.idMapping
}
