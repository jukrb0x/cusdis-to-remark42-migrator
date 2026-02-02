# Cusdis to Remark42 Migration Tool

A Go-based command-line tool to migrate comments from [Cusdis](https://github.com/djyde/cusdis) (PostgreSQL) to [Remark42](https://github.com/umputun/remark42) (BoltDB).

## Features

- Extracts comments from Cusdis PostgreSQL database
- Transforms comment data to Remark42 format
- Imports comments into Remark42 BoltDB with proper bucket structure
- Preserves comment threading (parent-child relationships)
- Maintains user information and timestamps
- Supports filtering by approval status
- Dry-run mode for testing
- Comprehensive logging

## Prerequisites

- Go 1.21 or higher
- Access to Cusdis PostgreSQL database
- Remark42 BoltDB file (either existing or will be created)

## Installation

1. Clone this repository or download the source code
2. Navigate to the project directory
3. Install dependencies:

```bash
go mod download
```

4. Build the executable:

```bash
go build -o cusdis-to-remark42-migrator
```

## Configuration

1. Copy the example configuration file:

```bash
cp config.yaml.example config.yaml
```

2. Edit `config.yaml` with your database credentials and settings:

```yaml
# Cusdis PostgreSQL connection
cusdis:
  host: localhost
  port: 5432
  database: cusdis
  user: postgres
  password: your_password
  sslmode: disable

# Remark42 BoltDB settings
remark42:
  db_path: /path/to/remark42/data/remark.db
  site_id: remark

# Migration settings
migration:
  # Import only approved comments
  only_approved: true

  # Map Cusdis project IDs to Remark42 site URLs
  url_mapping:
    "your-cusdis-project-uuid": "https://yourdomain.com"

  # Map old page URLs to new URLs (optional)
  # Useful if you've renamed blog posts or changed URL structure
  url_remapping:
    "posts/old-slug": "posts/new-slug"
    "posts/a-look-under-the-hood-at-unreal-engine-landscape-grass": "posts/ue5-landscape-grass"

  # Dry run mode - don't actually write to BoltDB
  dry_run: false

  # Mark all imported comments with Imported flag
  mark_as_imported: true
```

### Configuration Options

#### Cusdis Settings
- `host`: PostgreSQL server hostname
- `port`: PostgreSQL server port (default: 5432)
- `database`: Cusdis database name
- `user`: PostgreSQL username
- `password`: PostgreSQL password
- `sslmode`: SSL mode (disable, require, verify-ca, verify-full)

#### Remark42 Settings
- `db_path`: Path to Remark42 BoltDB file (e.g., `/var/remark42/data/remark.db`)
- `site_id`: Remark42 site ID (must match your Remark42 configuration)

#### Migration Settings
- `only_approved`: If true, only import approved comments from Cusdis
- `url_mapping`: Map Cusdis project IDs to base URLs for your Remark42 site
- `url_remapping`: (Optional) Map old page URLs to new URLs. This is useful if you've renamed blog posts or changed your URL structure. Supports both relative paths and full URLs. The mapping is applied before the trailing slash is added.
- `dry_run`: If true, simulate migration without writing to database
- `mark_as_imported`: If true, mark all imported comments with the `Imported` flag

## Usage

### Dry Run (Recommended First)

Test the migration without making changes:

```bash
./cusdis-to-remark42-migrator --dry-run
```

or set `dry_run: true` in config.yaml:

```bash
./cusdis-to-remark42-migrator
```

### Actual Migration

After verifying the dry run output:

```bash
./cusdis-to-remark42-migrator
```

Or with custom config file:

```bash
./cusdis-to-remark42-migrator --config /path/to/config.yaml
```

### Command-Line Options

- `--config <path>`: Path to configuration file (default: `config.yaml`)
- `--dry-run`: Run in dry-run mode without making database changes

## How It Works

### 1. Extraction Phase
- Connects to Cusdis PostgreSQL database
- Extracts comments with associated page and project information
- Optionally filters for approved comments only

### 2. Transformation Phase
- Maps Cusdis comment structure to Remark42 format
- Generates new UUIDs for Remark42 (maintains mapping)
- Converts user information (nickname, email → hashed user ID)
- Preserves threading via ParentID mapping
- Builds full URLs from Cusdis page URLs and project mapping
- Applies URL remapping if configured (see URL Remapping section)
- Adds trailing slash to URLs (Remark42 convention)
- Handles timestamps in Remark42's ISO 8601 nanosecond format

### 3. Import Phase
- Opens Remark42 BoltDB file
- Creates necessary buckets: `posts`, `last`, `users`, `info`
- Stores comments in nested buckets: `posts/<url>/<commentID>`
- Creates chronological index in `last` bucket
- Creates user-to-comment index in `users` bucket
- Updates post metadata in `info` bucket

## Data Mapping

### Cusdis → Remark42 Field Mapping

| Cusdis Field | Remark42 Field | Notes |
|--------------|----------------|-------|
| id | ID | New UUID generated |
| parentId | ParentID | Mapped to new parent UUID |
| content | Text, Orig | Same content in both fields |
| by_nickname | User.Name | Direct mapping |
| by_email | User.ID | SHA1 hash generated |
| createdAt | Timestamp | Direct mapping |
| updatedAt | Edit.Timestamp | If significantly different from createdAt |
| page.url | Locator.URL | Combined with project URL mapping |
| - | Locator.SiteID | From config |
| - | Imported | From config (mark_as_imported) |

### Generated Fields

- `ID`: New UUID for each comment
- `User.ID`: SHA1 hash of email (or nickname if email unavailable)
- `Locator.URL`: Full URL constructed from page URL and project mapping
- `Score`, `Votes`, `VotedIPs`: Initialized as empty (no voting data in Cusdis)

## Thread Preservation

The tool maintains comment threading:
- Root comments have empty `ParentID`
- Reply comments have `ParentID` set to their parent's new Remark42 ID
- If a parent comment is not in the migration dataset (e.g., filtered out), the reply becomes a root comment

## URL Remapping

The migration tool supports URL remapping, which is useful when you've renamed blog posts or changed your URL structure between Cusdis and Remark42.

### How It Works

URL remapping is applied during the transformation phase, after constructing the full URL but before adding the trailing slash. The tool tries to match URLs in the following order:

1. **Exact match**: Direct match of the full URL or path
2. **Path extraction**: For full URLs, extracts and matches the path component
3. **Flexible matching**: Tries matching with and without leading slashes

### Configuration Examples

```yaml
migration:
  url_remapping:
    # Remap a relative path
    "posts/old-slug": "posts/new-slug"

    # Remap with full path including leading slash
    "/posts/old-slug": "/posts/new-slug"

    # Remap to a completely different URL
    "old-post": "https://newdomain.com/new-post"

    # Real example: rename a long URL slug
    "posts/a-look-under-the-hood-at-unreal-engine-landscape-grass": "posts/ue5-landscape-grass"
```

### Use Cases

**Scenario 1: Shortened post slugs**
```yaml
url_remapping:
  "posts/how-to-install-and-configure-postgresql-database-on-ubuntu-22-04": "posts/postgresql-ubuntu"
```

**Scenario 2: Changed category structure**
```yaml
url_remapping:
  "blog/tutorial/post-name": "tutorials/post-name"
  "blog/news/post-name": "news/post-name"
```

**Scenario 3: Domain migration**
```yaml
url_remapping:
  "https://oldblog.com/post-1": "https://newblog.com/post-1"
```

### How URLs Are Processed

1. **Extract** page URL from Cusdis (or use slug as fallback)
2. **Build** full URL using `url_mapping` (project ID → base URL)
3. **Apply** URL remapping if configured
4. **Add** trailing slash (Remark42 convention)

**Example:**
- Cusdis page URL: `posts/old-slug`
- Base URL (from `url_mapping`): `https://yourdomain.com`
- Constructed: `https://yourdomain.com/posts/old-slug`
- After remapping: `https://yourdomain.com/posts/new-slug`
- Final URL: `https://yourdomain.com/posts/new-slug/`

### Dry Run Testing

Always test URL remapping with `--dry-run` first to verify the mappings:

```bash
./cusdis-to-remark42-migrator --dry-run
```

The output will show:
```
URL remapping enabled with 2 rules:
  posts/old-slug -> posts/new-slug
  posts/a-look-under-the-hood-at-unreal-engine-landscape-grass -> posts/ue5-landscape-grass
```

And for each comment:
```
[DRY RUN] Comment 1: ID=..., User=John, URL=https://yourdomain.com/posts/new-slug/, Text=...
```

## Troubleshooting

### "No comments to migrate"
- Check your `url_mapping` contains the correct Cusdis project ID
- Verify the project ID exists in your Cusdis database
- If using `only_approved: true`, ensure you have approved comments

### "Failed to open BoltDB"
- Ensure the BoltDB file path is correct
- Make sure Remark42 is not running (BoltDB allows only one writer)
- Check file permissions

### "No URL mapping found for project"
- Verify the project UUID in `url_mapping` matches your Cusdis database
- Query your Cusdis database: `SELECT id, title FROM projects;`

### "Failed to connect to PostgreSQL"
- Verify database credentials in config.yaml
- Check PostgreSQL is running and accessible
- Test connection: `psql -h <host> -U <user> -d <database>`

## Finding Your Cusdis Project ID

```sql
-- Connect to your Cusdis PostgreSQL database
psql -h localhost -U postgres -d cusdis

-- List all projects
SELECT id, title FROM projects;
```

Copy the UUID from the `id` column and use it in your `url_mapping`.

## Backup Recommendation

**IMPORTANT**: Before running the migration, backup your Remark42 database:

```bash
# Backup BoltDB file
cp /path/to/remark42/data/remark.db /path/to/remark42/data/remark.db.backup

# Or use Remark42's built-in backup
# (if Remark42 is running)
curl -X POST http://localhost:8080/api/v1/admin/backup
```

## Limitations

- **No vote data**: Cusdis doesn't have voting, so all comments start with 0 score
- **No user avatars**: Cusdis doesn't store avatars, so `User.Picture` is empty
- **No IP addresses**: Cusdis doesn't store IPs, so `User.IP` is empty
- **Comment edits**: Only detected if `updatedAt` differs significantly from `createdAt`
- **User consolidation**: Users identified by email or nickname only

## Example Output

```
2024-01-26 10:00:00 Connecting to Cusdis PostgreSQL database...
2024-01-26 10:00:00 Connected to Cusdis database
2024-01-26 10:00:00 Extracting comments from Cusdis...
2024-01-26 10:00:01 Extracted 42 comments from Cusdis
2024-01-26 10:00:01 Transforming comments to Remark42 format...
2024-01-26 10:00:01 Transformed 42 comments

Sample ID mappings (first 5):
  Cusdis: abc123-... -> Remark42: def456-...
  Cusdis: xyz789-... -> Remark42: uvw012-...
  ...

2024-01-26 10:00:01 Importing comments to Remark42 BoltDB...
Imported comment: ID=def456-..., User=John Doe, URL=https://example.com/post1
Imported comment: ID=uvw012-..., User=Jane Smith, URL=https://example.com/post2
...
Imported 42 comments for URL: https://example.com/post1

Migration completed successfully!

Remark42 database statistics:
  Total posts: 5
  Total comments: 42
  Total users: 12
```

## Development

### Project Structure

```
cusdis-to-remark42-migrator/
├── main.go                    # CLI entry point
├── config.yaml.example        # Example configuration
├── pkg/
│   ├── cusdis/
│   │   └── extractor.go       # PostgreSQL extraction logic
│   ├── remark42/
│   │   └── importer.go        # BoltDB import logic
│   └── transformer/
│       └── mapper.go          # Data transformation logic
├── go.mod                     # Go module definition
├── go.sum                     # Dependency checksums
└── README.md                  # This file
```

### Running Tests

```bash
# Run tests
go test ./...

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...
```

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## Support

For issues, questions, or contributions, please open an issue on GitHub.
