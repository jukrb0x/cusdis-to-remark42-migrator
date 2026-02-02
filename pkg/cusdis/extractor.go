package cusdis

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// CusdisComment represents a comment from Cusdis PostgreSQL
type CusdisComment struct {
	ID           string
	PageID       string
	Content      string
	ByNickname   string
	ByEmail      sql.NullString
	Approved     bool
	ModeratorID  sql.NullString
	ParentID     sql.NullString
	CreatedAt    time.Time
	UpdatedAt    time.Time

	// Joined data
	PageURL      sql.NullString
	PageSlug     string
	PageTitle    sql.NullString
	ProjectID    string
}

// Config holds PostgreSQL connection configuration
type Config struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
	SSLMode  string
}

// Extractor handles extraction from Cusdis PostgreSQL
type Extractor struct {
	db *sql.DB
}

// NewExtractor creates a new Cusdis extractor
func NewExtractor(cfg Config) (*Extractor, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Extractor{db: db}, nil
}

// ExtractComments retrieves all comments from Cusdis
func (e *Extractor) ExtractComments(onlyApproved bool, projectIDs []string) ([]CusdisComment, error) {
	query := `
		SELECT
			c.id,
			c."pageId",
			c.content,
			c.by_nickname,
			c.by_email,
			c.approved,
			c."moderatorId",
			c."parentId",
			c.created_at,
			c.updated_at,
			p.url,
			p.slug,
			p.title,
			p."projectId"
		FROM comments c
		INNER JOIN pages p ON c."pageId" = p.id
		WHERE 1=1
	`

	args := []interface{}{}
	argPos := 1

	if onlyApproved {
		query += " AND c.approved = true"
	}

	if len(projectIDs) > 0 {
		query += fmt.Sprintf(" AND p.\"projectId\" = ANY($%d)", argPos)
		args = append(args, pq.Array(projectIDs))
		argPos++
	}

	query += " ORDER BY c.created_at ASC"

	rows, err := e.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []CusdisComment
	for rows.Next() {
		var c CusdisComment
		err := rows.Scan(
			&c.ID,
			&c.PageID,
			&c.Content,
			&c.ByNickname,
			&c.ByEmail,
			&c.Approved,
			&c.ModeratorID,
			&c.ParentID,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.PageURL,
			&c.PageSlug,
			&c.PageTitle,
			&c.ProjectID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		comments = append(comments, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating comments: %w", err)
	}

	return comments, nil
}

// Close closes the database connection
func (e *Extractor) Close() error {
	return e.db.Close()
}
