package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"cusdis-to-remark42-migrator/pkg/cusdis"
	"cusdis-to-remark42-migrator/pkg/remark42"
	"cusdis-to-remark42-migrator/pkg/transformer"

	"gopkg.in/yaml.v3"
)

// Config represents the YAML configuration
type Config struct {
	Cusdis struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Database string `yaml:"database"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"cusdis"`

	Remark42 struct {
		DBPath string `yaml:"db_path"`
		SiteID string `yaml:"site_id"`
	} `yaml:"remark42"`

	Migration struct {
		OnlyApproved    bool              `yaml:"only_approved"`
		URLMapping      map[string]string `yaml:"url_mapping"`
		URLRemapping    map[string]string `yaml:"url_remapping"`
		DryRun          bool              `yaml:"dry_run"`
		MarkAsImported  bool              `yaml:"mark_as_imported"`
	} `yaml:"migration"`
}

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	dryRun := flag.Bool("dry-run", false, "Run in dry-run mode (don't write to database)")
	flag.Parse()

	// Load configuration
	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override dry-run from command line
	if *dryRun {
		cfg.Migration.DryRun = true
	}

	if cfg.Migration.DryRun {
		log.Println("Running in DRY RUN mode - no changes will be made to Remark42 database")
	}

	// Initialize Cusdis extractor
	log.Println("Connecting to Cusdis PostgreSQL database...")
	extractor, err := cusdis.NewExtractor(cusdis.Config{
		Host:     cfg.Cusdis.Host,
		Port:     cfg.Cusdis.Port,
		Database: cfg.Cusdis.Database,
		User:     cfg.Cusdis.User,
		Password: cfg.Cusdis.Password,
		SSLMode:  cfg.Cusdis.SSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to initialize Cusdis extractor: %v", err)
	}
	defer extractor.Close()
	log.Println("Connected to Cusdis database")

	// Extract comments
	log.Println("Extracting comments from Cusdis...")
	var projectIDs []string
	for projectID := range cfg.Migration.URLMapping {
		projectIDs = append(projectIDs, projectID)
	}

	cusdisComments, err := extractor.ExtractComments(cfg.Migration.OnlyApproved, projectIDs)
	if err != nil {
		log.Fatalf("Failed to extract comments: %v", err)
	}
	log.Printf("Extracted %d comments from Cusdis", len(cusdisComments))

	if len(cusdisComments) == 0 {
		log.Println("No comments to migrate. Exiting.")
		return
	}

	// Transform comments
	log.Println("Transforming comments to Remark42 format...")
	if len(cfg.Migration.URLRemapping) > 0 {
		log.Printf("URL remapping enabled with %d rules:", len(cfg.Migration.URLRemapping))
		for oldURL, newURL := range cfg.Migration.URLRemapping {
			log.Printf("  %s -> %s", oldURL, newURL)
		}
	}
	transformerCfg := transformer.Config{
		SiteID:         cfg.Remark42.SiteID,
		URLMapping:     cfg.Migration.URLMapping,
		URLRemapping:   cfg.Migration.URLRemapping,
		MarkAsImported: cfg.Migration.MarkAsImported,
	}
	t := transformer.NewTransformer(transformerCfg)
	remark42Comments, err := t.Transform(cusdisComments)
	if err != nil {
		log.Fatalf("Failed to transform comments: %v", err)
	}
	log.Printf("Transformed %d comments", len(remark42Comments))

	// Print sample mapping
	log.Println("\nSample ID mappings (first 5):")
	count := 0
	for cusdisID, remark42ID := range t.GetIDMapping() {
		if count >= 5 {
			break
		}
		log.Printf("  Cusdis: %s -> Remark42: %s", cusdisID, remark42ID)
		count++
	}

	// Import to Remark42
	log.Println("\nImporting comments to Remark42 BoltDB...")
	importer, err := remark42.NewImporter(remark42.Config{
		DBPath: cfg.Remark42.DBPath,
		SiteID: cfg.Remark42.SiteID,
	}, cfg.Migration.DryRun)
	if err != nil {
		log.Fatalf("Failed to initialize Remark42 importer: %v", err)
	}
	defer importer.Close()

	if err := importer.ImportComments(remark42Comments); err != nil {
		log.Fatalf("Failed to import comments: %v", err)
	}

	if !cfg.Migration.DryRun {
		// Get and print stats
		log.Println("\nMigration completed successfully!")
		stats, err := importer.GetStats()
		if err != nil {
			log.Printf("Warning: Failed to get stats: %v", err)
		} else {
			log.Println("\nRemark42 database statistics:")
			log.Printf("  Total posts: %d", stats["posts"])
			log.Printf("  Total comments: %d", stats["comments"])
			log.Printf("  Total users: %d", stats["users"])
		}
	} else {
		log.Println("\nDRY RUN completed. No changes were made to the database.")
		log.Println("Remove --dry-run flag or set dry_run: false in config to perform actual migration.")
	}
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate required fields
	if cfg.Cusdis.Host == "" {
		return nil, fmt.Errorf("cusdis.host is required")
	}
	if cfg.Cusdis.Database == "" {
		return nil, fmt.Errorf("cusdis.database is required")
	}
	if cfg.Remark42.DBPath == "" {
		return nil, fmt.Errorf("remark42.db_path is required")
	}
	if cfg.Remark42.SiteID == "" {
		return nil, fmt.Errorf("remark42.site_id is required")
	}
	if len(cfg.Migration.URLMapping) == 0 {
		return nil, fmt.Errorf("migration.url_mapping is required")
	}

	return &cfg, nil
}
