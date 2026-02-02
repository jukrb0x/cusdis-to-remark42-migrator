# Quick Start Guide

This guide will help you migrate your Cusdis comments to Remark42 in just a few steps.

## Prerequisites Check

Before starting, ensure you have:

1. **Go installed** (version 1.21 or higher)
   ```bash
   go version
   ```
   If not installed, download from: https://go.dev/dl/

2. **Access to Cusdis PostgreSQL database**
   - Database host, port, username, password
   - Database name (usually `cusdis`)

3. **Remark42 installation**
   - Path to your Remark42 BoltDB file (e.g., `/var/remark42/data/remark.db`)
   - Your Remark42 site ID

4. **Backup of Remark42 database**
   ```bash
   cp /path/to/remark.db /path/to/remark.db.backup
   ```

## Step 1: Build the Tool

### On Linux/Mac:
```bash
chmod +x build.sh
./build.sh
```

### On Windows:
```cmd
build.bat
```

Or manually:
```bash
go mod download
go build -o cusdis-to-remark42-migrator
```

## Step 2: Get Your Cusdis Project ID

Connect to your Cusdis database and run:

```sql
SELECT id, title, "ownerId", created_at FROM projects;
```

You'll get output like:
```
                  id                  |      title       | ...
--------------------------------------+------------------+----
abc12345-6789-0abc-def0-123456789abc | My Blog Comments | ...
```

Copy the `id` value - you'll need it for the configuration.

**Quick helper script** (save as `get_project_ids.sql`):
```sql
\echo 'Your Cusdis Projects:'
\echo '====================='
SELECT
    id as "Project ID",
    title as "Project Title",
    created_at::date as "Created"
FROM projects
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

\echo ''
\echo 'Sample comment counts:'
SELECT
    p.title as "Project",
    COUNT(c.id) as "Total Comments",
    COUNT(c.id) FILTER (WHERE c.approved = true) as "Approved",
    COUNT(c.id) FILTER (WHERE c.approved = false) as "Pending"
FROM projects p
LEFT JOIN pages pg ON p.id = pg."projectId"
LEFT JOIN comments c ON pg.id = c."pageId" AND c.deleted_at IS NULL
WHERE p.deleted_at IS NULL
GROUP BY p.id, p.title
ORDER BY "Total Comments" DESC;
```

Run it with:
```bash
psql -h localhost -U postgres -d cusdis -f get_project_ids.sql
```

## Step 3: Create Configuration File

Copy the example configuration:
```bash
cp config.yaml.example config.yaml
```

Edit `config.yaml` with your details:

```yaml
cusdis:
  host: localhost          # Your PostgreSQL host
  port: 5432               # Your PostgreSQL port
  database: cusdis         # Your database name
  user: postgres           # Your database user
  password: your_password  # Your database password
  sslmode: disable         # SSL mode

remark42:
  db_path: /path/to/remark42/data/remark.db  # Path to BoltDB file
  site_id: remark                             # Your Remark42 site ID

migration:
  only_approved: true     # Only import approved comments

  # IMPORTANT: Replace with your actual project ID and base URL
  url_mapping:
    "abc12345-6789-0abc-def0-123456789abc": "https://yourblog.com"

  dry_run: true          # Start with dry run
  mark_as_imported: true # Mark comments as imported
```

### Finding Your Remark42 Site ID

Check your Remark42 configuration file or Docker environment:
```bash
# If using Docker
docker exec remark42 env | grep SITE

# Or check your config file
grep SITE /etc/remark42/remark42.conf
```

## Step 4: Test with Dry Run

First, test the migration without making changes:

```bash
./cusdis-to-remark42-migrator --dry-run
```

You should see output like:
```
2024-01-26 10:00:00 Running in DRY RUN mode
2024-01-26 10:00:00 Connecting to Cusdis PostgreSQL database...
2024-01-26 10:00:00 Connected to Cusdis database
2024-01-26 10:00:00 Extracting comments from Cusdis...
2024-01-26 10:00:01 Extracted 42 comments from Cusdis
2024-01-26 10:00:01 Transforming comments to Remark42 format...
2024-01-26 10:00:01 Transformed 42 comments

[DRY RUN] Would import 42 comments
[DRY RUN] Comment 1: ID=..., User=John Doe, URL=https://yourblog.com/post1, Text=Great post!...
...
```

**Review the output carefully:**
- Check that the URLs are correct
- Verify user names are preserved
- Ensure comment text looks good
- Confirm the number of comments matches your expectations

## Step 5: Run the Migration

If the dry run looks good, stop Remark42 and run the actual migration:

```bash
# Stop Remark42 (BoltDB requires exclusive access)
sudo systemctl stop remark42
# or
docker stop remark42

# Run migration (remove --dry-run or set dry_run: false in config)
./cusdis-to-remark42-migrator

# Start Remark42
sudo systemctl start remark42
# or
docker start remark42
```

## Step 6: Verify Migration

1. **Check Remark42 Admin Panel**: Visit your Remark42 admin panel and verify comments appear

2. **Check your blog posts**: Visit pages that had comments and verify they display correctly

3. **Check threading**: Ensure reply comments are properly nested

4. **Verify user names**: Check that commenter names are preserved

## Troubleshooting Quick Fixes

### "No comments to migrate"
```bash
# Check if your project ID is correct
psql -h localhost -U postgres -d cusdis -c "SELECT id, title FROM projects;"

# Check if you have any comments
psql -h localhost -U postgres -d cusdis -c "SELECT COUNT(*) FROM comments;"
```

### "Failed to open BoltDB"
```bash
# Make sure Remark42 is stopped
ps aux | grep remark42
# Kill any running processes

# Check file permissions
ls -la /path/to/remark.db
```

### Connection refused (PostgreSQL)
```bash
# Test connection manually
psql -h localhost -U postgres -d cusdis

# Check PostgreSQL is running
sudo systemctl status postgresql
```

## Migration Checklist

- [ ] Go installed and working
- [ ] Cusdis database credentials ready
- [ ] Cusdis project ID obtained
- [ ] Remark42 database path identified
- [ ] Remark42 site ID confirmed
- [ ] Remark42 database backed up
- [ ] Tool built successfully
- [ ] config.yaml created and configured
- [ ] Dry run completed successfully
- [ ] Dry run output reviewed and verified
- [ ] Remark42 stopped
- [ ] Migration run successfully
- [ ] Remark42 restarted
- [ ] Comments verified on blog
- [ ] Threading verified
- [ ] User names verified

## Need Help?

If you encounter issues:

1. Check the main README.md for detailed documentation
2. Review the troubleshooting section
3. Enable verbose logging by examining the output
4. Check your configuration file carefully
5. Verify database credentials and connectivity
6. Ensure file paths are correct and accessible

## What Gets Migrated?

✅ **Migrated:**
- Comment text
- User names
- User emails (hashed for privacy)
- Timestamps
- Threading (replies)
- Edit timestamps

❌ **Not Migrated (not available in Cusdis):**
- Vote scores
- User avatars
- IP addresses
- Comment pins

## Post-Migration

After successful migration:

1. Keep your Cusdis database as backup (don't delete yet)
2. Monitor Remark42 for a few days
3. Check that new comments work properly
4. Verify email notifications work (if configured)
5. Once satisfied, you can decommission Cusdis

## Migration Time Estimates

Based on typical setups:
- < 100 comments: < 1 minute
- 100-1,000 comments: 1-5 minutes
- 1,000-10,000 comments: 5-30 minutes
- 10,000+ comments: 30+ minutes

*Time varies based on hardware and network speed*
