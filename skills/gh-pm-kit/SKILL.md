---
name: gh-pm-kit
description: gh-pm-kit GitHub CLI extension for managing and migrating GitHub Projects (v2 and classic) and Discussions — including cross-host migration, project diff, item listing, and discussion search.
---

# gh pm-kit

Project management extensions for the [GitHub CLI](https://cli.github.com/).

## Installation

```sh
gh extension install srz-zumix/gh-pm-kit
```

## Prerequisites

gh CLI must be installed and authenticated before using gh pm-kit.

```sh
# Verify gh CLI is installed
gh --version

# Authenticate with GitHub
gh auth login
```

## CLI Structure

```
gh pm-kit
├── completion              # Shell completion script generation
├── skills                  # AI agent skills management
├── discussions             # GitHub Discussions management
│   ├── list                # List discussions in a repository
│   ├── repos                # List repositories with Discussions enabled
│   ├── search [query...]   # Search discussions by query
│   └── migrate             # Migrate discussions to another repository
└── projects                # GitHub Projects management
    ├── list                # List GitHub Projects v2
    ├── field               # Project field management
    │   └── list <number|URL>
    ├── item                # Project item management
    │   └── list <number|URL>
    ├── status              # Project status update management
    │   └── list <number|URL>
    ├── view                # Project view management
    │   └── list <number|URL>
    ├── diff <src> <dst>    # Show diff between two projects
    ├── lint <number|URL>    # Check a project against operational rules
    ├── migrate <number|URL> [dst-number|dst-URL]
    ├── stats <number|URL>   # Show aggregated project statistics
    └── v1                  # GitHub Projects classic management
        ├── list            # List classic projects
        ├── columns         # Column management
        │   └── list <number|URL>
        ├── cards           # Card management
        │   └── list (<column-id> | <project-url|number> <column-name>)
        └── migrate <number|URL>
```

## Global Flags

The following flags are available on all commands:

| Flag | Default | Description |
| --- | --- | --- |
| `-L, --log-level string` | `info` | Set log level: `debug\|info\|warn\|error` |
| `--read-only` | `false` | Run in read-only mode (prevent write operations) |

## Output Flags

The following flags are available on commands that produce output:

| Flag | Default | Description |
| --- | --- | --- |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

## discussions

### discussions list

List discussions in a repository.

```sh
gh pm-kit discussions list [flags]
```

```sh
# List discussions in the current repository
gh pm-kit discussions list

# List discussions in a specific repository
gh pm-kit discussions list --repo owner/repo

# List discussions on GitHub Enterprise Server
gh pm-kit discussions list --repo HOST/owner/repo

# Output as JSON
gh pm-kit discussions list --format json

# Filter with jq
gh pm-kit discussions list --format json --jq '.[].title'
```

| Flag | Default | Description |
| --- | --- | --- |
| `--color string` | `auto` | Use color in output: `always\|never\|auto` |
| `-R, --repo string` | current repo | Repository in the format `[HOST/]OWNER/REPO` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### discussions repos

List repositories owned by an owner that have Discussions enabled.

```sh
gh pm-kit discussions repos [flags]
```

```sh
# List repositories with Discussions enabled owned by an org
gh pm-kit discussions repos --owner my-org

# List every repository, including those without Discussions enabled
gh pm-kit discussions repos --owner my-org --all

# Output as JSON
gh pm-kit discussions repos --owner my-org --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `--all` | `false` | List all repositories, including those without Discussions enabled |
| `--color string` | `auto` | Use color in output: `always\|never\|auto` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |
| `--owner string` | current owner | Owner in the format `[HOST/]OWNER` |

---

### discussions search

Search discussions in a repository using a search query.
When `--owner` is set without `--repo`, discussions are searched across all repositories owned by the owner instead.

```sh
gh pm-kit discussions search [query...] [flags]
```

```sh
# Search discussions by keyword
gh pm-kit discussions search "bug report"

# Search with label filter
gh pm-kit discussions search --label bug --label enhancement

# Search in a specific repository
gh pm-kit discussions search "feature request" --repo owner/repo

# Search across all repositories owned by an org or user
gh pm-kit discussions search "help" --owner my-org

# Output as JSON
gh pm-kit discussions search "question" --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `-R, --repo string` | current repo | Repository in the format `[HOST/]OWNER/REPO` |
| `--owner string` | current owner | Owner in the format `[HOST/]OWNER`; searches across all repositories owned by the owner when `--repo` is not set |
| `-l, --label strings` | | Filter discussions by labels (repeatable) |
| `--color string` | `auto` | Use color in output: `always\|never\|auto` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### discussions migrate

Migrate discussions from one repository to another (supports cross-host migration).
When `--number` is specified, only that discussion is migrated.
When `--number` is omitted, all discussions are migrated.

Already-migrated discussions are identified by a hidden marker and skipped by default;
use `--overwrite` to re-migrate them.

```sh
gh pm-kit discussions migrate --dst OWNER/REPO [flags]
```

```sh
# Migrate all discussions to another repository
gh pm-kit discussions migrate --dst dest-owner/dest-repo

# Migrate a single discussion by number
gh pm-kit discussions migrate --dst dest-owner/dest-repo --number 42

# Migrate a single discussion by URL
gh pm-kit discussions migrate --dst dest-owner/dest-repo --number https://github.com/owner/repo/discussions/42

# Migrate from a specific source repository
gh pm-kit discussions migrate --repo src-owner/src-repo --dst dest-owner/dest-repo

# Cross-host migration (GitHub Enterprise Server to github.com)
gh pm-kit discussions migrate --repo HOST/owner/repo --dst dest-owner/dest-repo

# Override the destination category
gh pm-kit discussions migrate --dst dest-owner/dest-repo --category general

# Enable Discussions on the destination repository if not already enabled
gh pm-kit discussions migrate --dst dest-owner/dest-repo --enable-discussions

# Overwrite previously migrated discussions
gh pm-kit discussions migrate --dst dest-owner/dest-repo --overwrite

# Migrate without embedding reaction summaries
gh pm-kit discussions migrate --dst dest-owner/dest-repo --no-reactions

# Throttle content creation to avoid secondary rate limit (wait 2s before each create)
gh pm-kit discussions migrate --dst dest-owner/dest-repo --interval 2s

# Preview what would be migrated (read-only mode)
gh pm-kit discussions migrate --dst dest-owner/dest-repo --read-only
```

| Flag | Default | Description |
| --- | --- | --- |
| `-R, --repo string` | current repo | Source repository in the format `[HOST/]OWNER/REPO` |
| `-d, --dst string` | **(required)** | Destination repository in the format `[HOST/]OWNER/REPO` |
| `-n, --number string` | | Discussion number or URL to migrate (migrates all if omitted) |
| `--category string` | | Override destination category slug (uses source category slug if omitted) |
| `--enable-discussions` | `false` | Enable Discussions on the destination repository if not already enabled |
| `--overwrite` | `false` | Overwrite a previously migrated discussion identified by its migration marker |
| `--no-reactions` | `false` | Do not embed reaction summaries into migrated discussion and comment bodies |
| `--interval duration` | `1s` | Wait time before each content-creating request (discussion, comment, reply) to avoid GitHub's secondary rate limit; set to `0` to disable |
| `--color string` | `auto` | Use color in output: `always\|never\|auto` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

## projects

### projects list

List GitHub Projects v2 for an owner.

```sh
gh pm-kit projects list [flags]
```

```sh
# List projects for the current owner
gh pm-kit projects list

# List projects for a specific owner (organization or user)
gh pm-kit projects list --owner my-org

# List projects on GitHub Enterprise Server
gh pm-kit projects list --owner HOST/my-org

# Output as JSON
gh pm-kit projects list --format json

# Get project numbers with jq
gh pm-kit projects list --format json --jq '.[].number'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects field list

List the field definitions of a GitHub Project v2, including built-in fields.
By default each field is shown on a single row with its select options or iteration count summarized.
Use `--show-options` to expand every select option and iteration (including completed ones) onto its own row.
The project can be specified by its number or by its URL
(e.g. `https://github.com/orgs/my-org/projects/1`).

```sh
gh pm-kit projects field list <number|URL> [flags]
```

```sh
# List field definitions of project #1
gh pm-kit projects field list 1 --owner my-org

# Expand every select option and iteration onto its own row
gh pm-kit projects field list 1 --owner my-org --show-options

# List the option names of the Status field
gh pm-kit projects field list 1 --owner my-org --format json \
  --jq '.[] | select(.Name == "Status") | .Options[].Name'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--show-options` | `false` | Expand select options and iterations onto individual rows |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects item list

List items in a GitHub Project v2.
The project can be specified by its number or by its URL
(e.g. `https://github.com/orgs/my-org/projects/1`).
Archived items are included when the host supports them (GitHub.com and recent GitHub Enterprise Server);
older hosts return only non-archived items.

```sh
gh pm-kit projects item list <number|URL> [flags]
```

```sh
# List items in project #1 for the current owner
gh pm-kit projects item list 1

# List items for a specific owner's project
gh pm-kit projects item list 1 --owner my-org

# List items by project URL
gh pm-kit projects item list https://github.com/orgs/my-org/projects/1

# Show additional built-in fields
gh pm-kit projects item list 1 --field ID,TYPE,NUMBER,TITLE,AUTHOR,URL,ARCHIVED

# Show issue/pull request metadata
gh pm-kit projects item list 1 --field NUMBER,TITLE,STATE,ASSIGNEES,LABELS,MILESTONE,CLOSED_AT

# Show custom fields
gh pm-kit projects item list 1 --custom-field "Status" --custom-field "Priority"

# Output as JSON
gh pm-kit projects item list 1 --format json

# Get item titles with jq
gh pm-kit projects item list 1 --format json --jq '.[].title'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--field strings` | `TYPE,NUMBER,TITLE,URL` | Built-in fields to display: `ID\|TYPE\|NUMBER\|TITLE\|AUTHOR\|URL\|ARCHIVED\|STATE\|REPOSITORY\|ASSIGNEES\|LABELS\|MILESTONE\|CREATED_AT\|UPDATED_AT\|CLOSED_AT` |
| `--custom-field strings` | | Custom field names to display (any ProjectV2 custom field name) |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects status list

List the status updates posted on a GitHub Project v2, newest first.
Each update shows its posted date, status (`INACTIVE`, `ON_TRACK`, `AT_RISK`, `OFF_TRACK`, `COMPLETE`),
start and target dates, creator, and the first line of its body.
Use `--format json` to retrieve full bodies.

```sh
gh pm-kit projects status list <number|URL> [flags]
```

```sh
# List status updates of project #1
gh pm-kit projects status list 1 --owner my-org

# Get the most recent status
gh pm-kit projects status list 1 --owner my-org --format json \
  --jq 'sort_by(.CreatedAt) | last | .Status'

# Retrieve full bodies of every status update
gh pm-kit projects status list 1 --owner my-org --format json --jq '.[].Body'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects view list

List the views configured in a GitHub Project v2, including their layout, filter,
grouping and sort criteria. Useful for auditing how a project is presented to its users.

```sh
gh pm-kit projects view list <number|URL> [flags]
```

```sh
# List views of project #1
gh pm-kit projects view list 1 --owner my-org

# List views by project URL
gh pm-kit projects view list https://github.com/orgs/my-org/projects/1

# Show the visible fields of each view
gh pm-kit projects view list 1 --owner my-org --field NUMBER,NAME,VISIBLEFIELDS

# Find views that have a filter configured
gh pm-kit projects view list 1 --owner my-org --format json \
  --jq '.[] | select(.Filter != "") | {Name, Filter}'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--field strings` | `NUMBER,NAME,LAYOUT,FILTER,GROUPBY,SORTBY` | Fields to display: `ID\|NUMBER\|NAME\|LAYOUT\|FILTER\|GROUPBY\|VERTICALGROUPBY\|SORTBY\|VISIBLEFIELDS` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects diff

Show the differences between a source and destination GitHub Project v2.
Items are matched using migration markers embedded during `projects migrate`,
so this command is most useful after migration.
Archived items are included when the host supports them (GitHub.com and recent GitHub Enterprise Server).

> **Tip**: After migration, the destination project number is assigned automatically.
> Run `gh pm-kit projects list --owner <dst-owner>` first to find the destination project number.

Diff legend:
- `-` present only in the source (not yet migrated)
- `+` present only in the destination (not matched by a migration marker)
- `~` present in both but with differences (title, archived state, or field values)

Custom fields are compared by name and type (single-select fields also compare option names).

```sh
gh pm-kit projects diff <src-number|src-URL> <dst-number|dst-URL> [flags]
```

```sh
# Diff between projects of different owners
gh pm-kit projects diff 1 2 --src src-owner --dst dst-owner

# Diff using project URLs
gh pm-kit projects diff \
  https://github.com/orgs/src-org/projects/1 \
  https://github.com/orgs/dst-org/projects/2

# Cross-host diff (GitHub Enterprise Server to github.com)
gh pm-kit projects diff \
  https://HOST/orgs/src-org/projects/1 \
  https://github.com/orgs/dst-org/projects/2

# Always show colors
gh pm-kit projects diff 1 2 --src src-owner --dst dst-owner --color always

# Output as JSON
gh pm-kit projects diff 1 2 --src src-owner --dst dst-owner --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `-s, --src string` | current owner | Source owner in the format `[HOST/]OWNER` |
| `-d, --dst string` | | Destination owner in the format `[HOST/]OWNER` (required unless a destination URL is given) |
| `--color string` | `auto` | Colorize output: `always\|never\|auto` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects lint

Check a GitHub Project v2 against operational rules and report every violation.

Findings whose severity is at or above `--fail-on` make the command exit non-zero,
which makes the command suitable for scheduled CI runs.

```sh
gh pm-kit projects lint <number|URL> [flags]
```

| Rule | Name | Default severity | Description |
| --- | --- | --- | --- |
| `PM001` | `no-status` | warning | Item has no value in the status field |
| `PM002` | `missing-required-field` | warning | Item has no value in a field listed in `--require` |
| `PM003` | `draft-issue-remaining` | info | Item is still a draft issue and is not tracked in a repository |
| `PM004` | `stale-status-update` | warning | No status update has been posted within `--status-update-days` |
| `PM005` | `unused-select-option` | info | A select option is not used by any item |
| `PM006` | `broken-view-filter` | info | A view filter references an unknown qualifier or field |
| `PM007` | `duplicate-draft` | warning | Multiple draft issues share the same title |
| `PM010` | `closed-issue-not-done` | error | Linked issue or pull request is closed but the status is not a done status |
| `PM011` | `done-but-open` | error | Status is a done status but the linked issue or pull request is still open |
| `PM012` | `stale-item` | warning | Unfinished item has not been updated within `--stale-days` |
| `PM013` | `unassigned-in-progress` | warning | Item is in an in-progress status but has no assignee |
| `PM014` | `archived-but-open` | warning | Item is archived but the linked issue or pull request is still open |
| `PM015` | `past-iteration-incomplete` | warning | Item is still assigned to a completed iteration but is not finished |
| `PM016` | `orphaned-item` | error | Linked issue or pull request is no longer accessible |

`PM006` compares filter qualifiers with the project field names, so views that use
qualifiers this version does not know about are reported as findings.
Archived items are only checked when `--include-archived` is given, except for
`PM014` which always inspects archived items.

```sh
# Lint project #1 of the current owner
gh pm-kit projects lint 1

# Lint a specific owner's project
gh pm-kit projects lint 1 --owner my-org

# Run only the consistency rules
gh pm-kit projects lint 1 --rule PM010,PM011,PM014

# Skip the informational rules
gh pm-kit projects lint 1 --ignore PM003,PM005,PM006

# Use a different status field and done statuses
gh pm-kit projects lint 1 --status-field Stage --done-status Shipped,Cancelled

# Require a field to be filled in on every item
gh pm-kit projects lint 1 --require Priority

# Fail the run on warnings as well
gh pm-kit projects lint 1 --fail-on warning

# Report findings without failing the run
gh pm-kit projects lint 1 --exit-zero

# Annotate the findings on GitHub Actions and append a Markdown report to the job summary
gh pm-kit projects lint 1 --annotate --summary-markdown "$GITHUB_STEP_SUMMARY"

# Output as JSON
gh pm-kit projects lint 1 --format json

# List the error findings with jq
gh pm-kit projects lint 1 --exit-zero --format json \
  --jq '.findings[] | select(.severity == "error") | "\(.ruleId) \(.itemTitle)"'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--config string` | `.github/pm-kit.yml`, `.github/pm-kit.yaml` | Configuration file to read lint defaults from |
| `--rule strings` | all rules | Rule IDs to run |
| `--ignore strings` | | Rule IDs to skip |
| `--status-field string` | `Status` | Name of the single-select field that holds the item status |
| `--done-status strings` | `Done,Closed,Complete,Completed` | Status values that mean the work is finished |
| `--in-progress-status strings` | `In Progress,In Review,Doing` | Status values that mean the work is ongoing |
| `--require strings` | | Field names that every item must have a value for (`PM002`) |
| `--stale-days int` | `30` | Days after which an unfinished item is reported as stale (`PM012`) |
| `--status-update-days int` | `14` | Days after which the latest status update is reported as stale (`PM004`) |
| `--include-archived` | `false` | Check archived items as well |
| `--fail-on string` | `error` | Lowest severity that makes the command exit non-zero: `error\|warning\|info` |
| `--exit-zero` | `false` | Always exit with code 0, even when findings are reported |
| `--annotate` | `false` | Report every finding as a GitHub Actions workflow annotation |
| `--summary-markdown string` | | Append a Markdown report to the given file (`-` for stdout, or stderr when `--format` is set), e.g. `"$GITHUB_STEP_SUMMARY"` |
| `--color string` | `auto` | Colorize output: `always\|never\|auto` |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

#### Lint configuration file

Lint defaults can be stored in `.github/pm-kit.yml` (or `.github/pm-kit.yaml`), which is
loaded automatically from the current directory.
Every key is optional, unknown keys are rejected, and flags always take precedence over
the file. The `severity` map is the only way to change the severity of a rule.

```yaml
lint:
  status-field: Status
  done-statuses: [Done, Shipped]
  in-progress-statuses: [In Progress, In Review]
  required-fields: [Priority]
  stale-days: 30
  status-update-days: 14
  include-archived: false
  fail-on: error
  rules: []          # empty means every rule
  ignore: [PM003, PM005]
  severity:
    PM012: error
```

---

### projects migrate

Migrate a GitHub Project v2 from one owner to another.
Copies project metadata, the open/closed state, custom fields (TEXT, NUMBER, DATE, SINGLE_SELECT,
MULTI_SELECT, ITERATION), views, items, item order, item archive state, and status updates.
Options of an existing destination SINGLE_SELECT or MULTI_SELECT field are aligned with the source:
missing options are added, the color/description of matching options are refreshed, and source options
are reordered to match the source so board layout columns keep the same order. Destination-only options
are appended at the end.
MULTI_SELECT fields are skipped with a warning if their creation fails (for example, when the destination GitHub version does not support them).
ITERATION fields are recreated with both their past and current iterations, so sprints already completed
in the source project are reproduced.
Views are recreated with their layout, filter, visible fields, sorting, and grouping; destination views
with the same name are left untouched because the API has no view update endpoint, and destination views
that do not exist in the source (such as the default view of a newly created project) are deleted.
Built-in workflows (automations) are not migrated: the API exposes only their name and enabled flag and
offers no way to create or enable one. Enabled source workflows that are disabled in the destination are
reported as a warning so they can be enabled manually.

The destination content of each item is resolved in the following order:

1. A destination item that already carries the migration marker.
2. An issue carrying the migration marker in the `--repo` repository.
3. The issue or pull request with the same repository name and number under the destination owner.
   Only the owner may differ between hosts, so the repository name and number must match, and the
   content type (issue or pull request) is verified before linking.
4. A new issue created in the `--repo` repository when `--create-issue` is set.
5. A draft issue.

Items linked to existing issues or pull requests are never deleted, even with `--overwrite`; only their
field values are re-applied.
Archived items are migrated and archived again in the destination. Older GitHub Enterprise Server versions
do not expose archived items through the API, so archived items of such a source project cannot be migrated.

If a destination project number or URL is given as the second argument, that project is used as the target.
Without a destination project, a new destination project is created when needed.

Already-migrated items and status updates are identified by a hidden marker and skipped by default.

```sh
gh pm-kit projects migrate <number|URL> [dst-number|dst-URL] --dst OWNER [flags]
```

```sh
# Migrate project #1 to another owner
gh pm-kit projects migrate 1 --dst dst-owner

# Migrate by project URL
gh pm-kit projects migrate https://github.com/orgs/my-org/projects/1 --dst dst-owner

# Cross-host migration (GitHub Enterprise Server to github.com)
gh pm-kit projects migrate 1 --src HOST/src-owner --dst dst-owner

# Migrate into an existing destination project
gh pm-kit projects migrate 1 2 --src src-owner --dst dst-owner

# Migrate into an existing destination project by URL
gh pm-kit projects migrate \
  https://HOST/orgs/src-org/projects/1 \
  https://github.com/orgs/dst-org/projects/2

# Migrate items as real issues (search for existing issues by marker)
gh pm-kit projects migrate 1 --dst dst-owner --repo dst-owner/dst-repo

# Migrate items as new issues when no existing issue or pull request matches
gh pm-kit projects migrate 1 --dst dst-owner --repo dst-owner/dst-repo --create-issue

# Overwrite previously migrated items and status updates
gh pm-kit projects migrate 1 --dst dst-owner --overwrite

# Preview migration without making changes
gh pm-kit projects migrate 1 --dst dst-owner --read-only
```

| Flag | Default | Description |
| --- | --- | --- |
| `-s, --src string` | current owner | Source owner in the format `[HOST/]OWNER` |
| `-d, --dst string` | **(required)** | Destination owner in the format `[HOST/]OWNER` (required unless a destination URL is given as the second argument) |
| `-r, --repo string` | | Repository in `[HOST/]OWNER/REPO` format; items are linked to matching issues (by migration marker) in this repository |
| `--create-issue` | `false` | When `--repo` is set and no existing issue or pull request matches, create a new issue instead of a draft issue |
| `--overwrite` | `false` | Overwrite previously migrated content identified by the migration marker. Items linked to existing issues or pull requests are kept and only their field values are re-applied |

---

### projects stats

Show aggregated statistics for a GitHub Project v2.

The report covers item totals by type and state, custom field completeness,
select/iteration value distribution (including options no item uses),
repository, assignee and label distribution, view layouts, and an approximated
lead time based on the issue `createdAt`/`closedAt` timestamps.

Archived items are excluded unless `--include-archived` is given; the archived
count itself is always reported.

```sh
gh pm-kit projects stats <number|URL> [flags]
```

```sh
# Statistics for project #1 of the current owner
gh pm-kit projects stats 1

# Statistics for a specific owner's project
gh pm-kit projects stats 1 --owner my-org

# Include archived items in every section
gh pm-kit projects stats 1 --include-archived

# Break items down by a custom field
gh pm-kit projects stats 1 --group-by Status

# Output as JSON
gh pm-kit projects stats 1 --format json

# Get the completeness of every custom field with jq
gh pm-kit projects stats 1 --format json --jq '.fields[] | "\(.name): \(.completeness)%"'
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `--include-archived` | `false` | Include archived items in the statistics |
| `--group-by string` | | Custom field name to break items down by |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

## projects v1

### projects v1 list

List GitHub Projects (classic) for an owner or repository.
If `--repo` is specified, repository projects are listed.
If `--owner` is specified, projects for that organization or user are listed.
If neither is specified, the current repository's owner projects are listed.

```sh
gh pm-kit projects v1 list [flags]
```

```sh
# List classic projects for the current owner
gh pm-kit projects v1 list

# List classic projects for a specific owner
gh pm-kit projects v1 list --owner my-org

# List classic projects for a specific repository
gh pm-kit projects v1 list --repo owner/repo

# Output as JSON
gh pm-kit projects v1 list --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Source owner in the format `[HOST/]OWNER` |
| `-R, --repo string` | | Repository in the format `[HOST/]OWNER/REPO`; lists repository-scoped classic projects |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects v1 columns list

List columns of a GitHub Project (classic).
The project can be specified by its number or by its URL
(e.g. `https://github.com/orgs/my-org/projects/1` or `https://github.com/owner/repo/projects/1`).
When a repository-scoped project URL is provided, `--owner` and `--repo` are inferred automatically.

```sh
gh pm-kit projects v1 columns list <number|URL> [flags]
```

```sh
# List columns of classic project #1 for the current owner
gh pm-kit projects v1 columns list 1

# List columns for a specific owner's project
gh pm-kit projects v1 columns list 1 --owner my-org

# List columns by project URL
gh pm-kit projects v1 columns list https://github.com/orgs/my-org/projects/1

# List columns for a repository-scoped project
gh pm-kit projects v1 columns list https://github.com/owner/repo/projects/1

# Output as JSON to get column IDs
gh pm-kit projects v1 columns list 1 --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER` |
| `-R, --repo string` | | Repository in the format `[HOST/]OWNER/REPO`; for repository-scoped projects |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects v1 cards list

List cards in a GitHub Project (classic) column.
Accepts two forms:

- `list <column-id>` — list by numeric column ID (obtained from `projects v1 columns list`)
- `list <project-url|number> <column-name>` — list by project URL (or number) and column name (case-insensitive)

```sh
gh pm-kit projects v1 cards list <column-id> [flags]
gh pm-kit projects v1 cards list <project-url|number> <column-name> [flags]
```

```sh
# List cards by column ID
gh pm-kit projects v1 cards list 12345678

# List cards by project number and column name
gh pm-kit projects v1 cards list 1 "In Progress"

# List cards by project URL and column name (case-insensitive)
gh pm-kit projects v1 cards list https://github.com/orgs/my-org/projects/1 "To Do"

# List cards for a repository-scoped project
gh pm-kit projects v1 cards list https://github.com/owner/repo/projects/1 "Done"

# Output as JSON
gh pm-kit projects v1 cards list 1 "Backlog" --format json
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Owner in the format `[HOST/]OWNER`; used with the two-argument form |
| `-R, --repo string` | | Repository in the format `[HOST/]OWNER/REPO`; for repository-scoped projects |
| `--format string` | text | Output format: `json`, `markdown`, or `md` |
| `-q, --jq expression` | | Filter JSON output using a jq expression |
| `-t, --template string` | | Format JSON output using a Go template |

---

### projects v1 migrate

Migrate a GitHub Project (classic) to a new GitHub Projects v2 project.
A new Projects v2 project is created under the destination owner with the source name, body, and open/closed state.
Each column becomes an option in a `Column` single-select field, and a board view grouped by that field is created to mirror the classic layout.
Every card is migrated in its source order with the `Column` field set, and archived cards are migrated and archived again.
Note cards keep their note as the title and body; issue and pull-request cards are resolved on the source host so that their title and body are reproduced with a link back to the original.
Cards are migrated as draft issues by default. With `--repo`, an existing issue carrying the migration marker is linked instead, and `--create-issue` creates one when none is found.
Already-migrated items are identified by a hidden marker and skipped unless `--overwrite` is specified.

```sh
gh pm-kit projects v1 migrate <number|URL> --dst OWNER [flags]
```

```sh
# Migrate classic project #1 to a v2 project under another owner
gh pm-kit projects v1 migrate 1 --dst dst-owner

# Migrate by project URL (org-level)
gh pm-kit projects v1 migrate https://github.com/orgs/my-org/projects/1 --dst dst-owner

# Migrate by repository-scoped project URL
gh pm-kit projects v1 migrate https://github.com/owner/repo/projects/1 --dst dst-owner

# Migrate for a specific source owner
gh pm-kit projects v1 migrate 1 --owner src-owner --dst dst-owner

# Cross-host migration (GitHub Enterprise Server to github.com)
gh pm-kit projects v1 migrate 1 --owner ghes.example.com/src-owner --dst dst-owner

# Migrate a repository-scoped classic project
gh pm-kit projects v1 migrate 1 --src-repo src-owner/src-repo --dst dst-owner

# Link cards to matching issues in a destination repository, creating them when missing
gh pm-kit projects v1 migrate 1 --dst dst-owner --repo dst-owner/dst-repo --create-issue

# Overwrite previously migrated items
gh pm-kit projects v1 migrate 1 --dst dst-owner --overwrite

# Preview migration without making changes
gh pm-kit projects v1 migrate 1 --dst dst-owner --read-only
```

| Flag | Default | Description |
| --- | --- | --- |
| `-o, --owner string` | current owner | Source owner in the format `[HOST/]OWNER`; inferred from URL if a project URL is given |
| `-R, --src-repo string` | | Source repository in the format `[HOST/]OWNER/REPO`; for repository-scoped classic projects; inferred from URL if a repo-scoped project URL is given |
| `-d, --dst string` | **(required)** | Destination owner in the format `[HOST/]OWNER` |
| `-r, --repo string` | | Repository in `[HOST/]OWNER/REPO` format; cards are linked to matching issues (by migration marker) in this repository |
| `--create-issue` | `false` | When `--repo` is set and no matching issue is found, create a new issue instead of a draft issue |
| `--overwrite` | `false` | Re-migrate already-migrated items instead of skipping them |

---

## Common Workflows

### Migrate all GitHub Projects v2 items to another organization

```sh
# Step 1: List source projects to find project numbers
gh pm-kit projects list --owner src-org

# Step 2: Migrate a project
gh pm-kit projects migrate 1 --src src-org --dst dst-org

# Step 3: Find the destination project number
gh pm-kit projects list --owner dst-org

# Step 4: Verify migration with diff
gh pm-kit projects diff \
  https://github.com/orgs/src-org/projects/1 \
  https://github.com/orgs/dst-org/projects/<dst-number>
```

### Cross-host migration (GitHub Enterprise Server → github.com)

```sh
# Migrate a project from GHES to github.com
gh pm-kit projects migrate 1 \
  --src ghes.example.com/src-org \
  --dst dst-org

# Migrate all discussions from GHES to github.com
gh pm-kit discussions migrate \
  --repo ghes.example.com/src-owner/src-repo \
  --dst dst-owner/dst-repo
```

### Migrate classic projects (v1) to Projects v2

```sh
# Step 1: List classic projects
gh pm-kit projects v1 list --owner my-org

# Step 2: Preview columns before migration
gh pm-kit projects v1 columns list 1 --owner my-org

# Step 3: Migrate classic project to v2
gh pm-kit projects v1 migrate 1 --owner my-org --dst my-org

# Step 4: List migrated items in the new v2 project
gh pm-kit projects list --owner my-org --format json \
  --jq '.[] | select(.title == "My Project") | .number'
```

### Migrate discussions with reaction summaries disabled

```sh
# Migrate all discussions without embedding reaction counts
gh pm-kit discussions migrate \
  --repo src-owner/src-repo \
  --dst dst-owner/dst-repo \
  --no-reactions
```

### Idempotent re-migration

```sh
# Re-run migration overwriting previously migrated items
gh pm-kit projects migrate 1 --dst dst-owner --overwrite

# Re-run discussion migration overwriting previously migrated discussions
gh pm-kit discussions migrate --dst dst-owner/dst-repo --overwrite
```

### Migrate project items as real issues

```sh
# Items are linked to existing issues (by migration marker) in the target repo,
# or new issues are created when none is found
gh pm-kit projects migrate 1 \
  --dst dst-owner \
  --repo dst-owner/dst-repo \
  --create-issue
```

### Inspect items in a project

```sh
# List all items with default fields
gh pm-kit projects item list 1 --owner my-org

# List all items including custom fields
gh pm-kit projects item list 1 --owner my-org \
  --custom-field "Status" --custom-field "Priority"

# Export items to JSON
gh pm-kit projects item list 1 --owner my-org --format json > items.json
```

### Search for discussions by label

```sh
# Search discussions tagged with a specific label
gh pm-kit discussions search --label bug --repo owner/repo

# Search across an owner with multiple labels
gh pm-kit discussions search --label bug --label "needs-triage" --owner my-org

# Combine keyword and label filter
gh pm-kit discussions search "login error" --label bug --repo owner/repo
```

### Weekly project lint on GitHub Actions

Run `projects lint` on a schedule so board hygiene problems surface as annotations and as a job
summary. The token needs the `read:project` scope (a classic PAT or a GitHub App token with
`Projects: read`).

```yaml
name: project-lint
on:
  schedule:
    - cron: "0 0 * * 1"
  workflow_dispatch:

permissions:
  contents: read

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - run: gh extension install srz-zumix/gh-pm-kit
        env:
          GH_TOKEN: ${{ secrets.PROJECT_TOKEN }}
      - run: |
          gh pm-kit projects lint 1 --owner my-org \
            --annotate \
            --summary-markdown "$GITHUB_STEP_SUMMARY" \
            --fail-on warning
        env:
          GH_TOKEN: ${{ secrets.PROJECT_TOKEN }}
```

Annotations are written to stdout, or to stderr when `--format` is used, so the formatted output
stays parsable.

### Post the lint report to a pull request

[gh-comment-kit](https://github.com/srz-zumix/gh-comment-kit) replaces the previous comment of the
same group, so repeated runs update one comment instead of piling up new ones.

```sh
gh pm-kit projects lint 1 --owner my-org --exit-zero --summary-markdown lint.md
gh comment-kit review comment "$PR_NUMBER" --group project-lint --update --body-file lint.md
```

### Monthly project statistics snapshot

```sh
# Human readable snapshot grouped by status
gh pm-kit projects stats 1 --owner my-org --group-by Status

# Archive the raw numbers so trends can be compared later
gh pm-kit projects stats 1 --owner my-org --format json > "stats-$(date +%Y-%m).json"

# Track only the open / closed counts
gh pm-kit projects stats 1 --owner my-org --format json \
  --jq '.summary | "\(.closedItems)/\(.countedItems) closed"'
```

---

## Migration Markers

gh pm-kit embeds hidden HTML comments into migrated items to enable idempotent re-runs:

- **Project marker** — embedded in the project readme to identify the migration source
- **Item marker** — embedded in draft issue / issue bodies to identify the original item

These markers are SHA-256 hashed from the source host, owner, and project number to prevent
information leakage and cross-host collisions. They are not visible in the rendered UI.

When a marker is found in the destination:
- The item / project is **skipped** by default
- Use `--overwrite` to delete and recreate it

---

## Output Formatting

### Markdown Output

Use `--format markdown` or `--format md` to output Markdown without terminal colors.
Omit `--format` for the default text output. `--jq` and `--template` require `--format json`.

```sh
gh pm-kit projects item list 1 --format markdown
gh pm-kit projects diff 1 2 --src src-owner --dst dst-owner --format md
```

### JSON Output

```sh
# List all projects as JSON
gh pm-kit projects list --format json

# Extract project titles with jq
gh pm-kit projects list --format json --jq '.[].title'

# Get all open discussion titles
gh pm-kit discussions list --format json --jq '.[].title'

# Get column IDs from a classic project
gh pm-kit projects v1 columns list 1 --format json --jq '.[] | {id: .id, name: .name}'
```

### Go Template Output

```sh
# Custom template for project list
gh pm-kit projects list --format json \
  --template '{{range .}}{{.number}}: {{.title}}{{"\n"}}{{end}}'
```

---

## References

- Repository: <https://github.com/srz-zumix/gh-pm-kit>
- GitHub CLI: <https://cli.github.com/>
- GitHub Projects v2 docs: <https://docs.github.com/en/issues/planning-and-tracking-with-projects>
- GitHub Discussions docs: <https://docs.github.com/en/discussions>
