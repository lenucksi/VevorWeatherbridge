Now I have all the information needed. Here is the comprehensive technical reference:

---

# `about attrib` — Comprehensive Technical Reference

## 1. Full CLI Syntax

```
about attrib [OPTIONS] INPUT OUTPUT
```

### Arguments

| Arg | Description |
|-----|-------------|
| `INPUT` | Path to a file (`.ABOUT`/`.csv`/`.json`/`.xlsx`), directory containing `.ABOUT` files, or `.zip` archive containing `.ABOUT` files |
| `OUTPUT` | Path where to write the attribution document |

### Options

| Option | Type | Description |
|--------|------|-------------|
| `--api_url URL` | string | URL to DejaCode License Library |
| `--api_key KEY` | string | API Key for DejaCode License Library |
| `--min-license-score INTEGER` | int | Filter: only attribute components with license score >= this value (**requires `--scancode`**) |
| `--scancode` | flag | Indicate input JSON is from ScanCode toolkit output |
| `--reference DIR` | path | Directory containing `license_file` and/or `notice_file` references |
| `--template FILE` | path | Custom Jinja2 template for attribution output (validates syntax on load) |
| `--vartext <key>=<value>` | multiple | Key=value pairs for use in custom templates (accessible as `{{ vartext['key'] }}`). Can be specified multiple times |
| `--worksheet NAME` | string | Worksheet name from XLSX input (default: the "active" worksheet) |
| `-q, --quiet` | flag | Suppress error/warning messages |
| `--verbose` | flag | Show all error and warning messages |
| `-h, --help` | flag | Show help and exit |

### Usage Examples

```bash
# From a directory of .ABOUT files
about attrib /path/to/about_files/ output.html

# From a CSV inventory with license/notice reference directory
about attrib inventory.csv output.html --reference /path/to/licenses/

# From a scancode-toolkit JSON with minimum license score filter
about attrib --scancode scancode-output.json output.html --min-license-score 85

# With DejaCode license lookup
about attrib --api_url https://djc.url --api_key KEY inventory.json output.html

# With custom template and variable text
about attrib --template custom.template --vartext "title=My NOTICE" --vartext "subtitle=Version 2.0" inventory.json output.html

# From an Excel file with specific worksheet
about attrib --worksheet BOM components.xlsx output.html

# From a ZIP of ABOUT files
about attrib /path/to/abouts.zip output.html
```

---

## 2. Input JSON Inventory Format

The input JSON is an **array of objects** (or a single top-level object). All field names are **case-insensitive** (lowered on read). Only `name` is **required**.

### Complete Example with All Standard Fields

```json
[
  {
    "about_resource": ".",
    "name": "Apache HTTP Server",
    "version": "2.4.3",
    "download_url": "https://archive.apache.org/dist/httpd/httpd-2.4.3.tar.gz",
    "description": "Apache HTTP Server is a powerful and flexible HTTP/1.1 compliant web server.",
    "homepage_url": "https://httpd.apache.org/",
    "package_url": "pkg:generic/apache-httpd@2.4.3",
    "notes": "Distributed under the Apache License 2.0",
    "license_expression": "apache-2.0 AND mit",
    "license_key": "apache-2.0",
    "license_name": "Apache 2.0",
    "license_file": "apache-2.0.LICENSE",
    "license_url": "https://scancode-licensedb.aboutcode.org/apache-2.0.LICENSE",
    "spdx_license_expression": "Apache-2.0",
    "spdx_license_key": "Apache-2.0",
    "declared_license_expression": "Apache-2.0 AND MIT",
    "other_license_expression": "bsd-new",
    "copyright": "Copyright 2023 The Apache Software Foundation",
    "notice_file": "apache.NOTICE",
    "notice_url": "https://httpd.apache.org/NOTICE",
    "redistribute": "True",
    "attribute": "True",
    "track_changes": "False",
    "modified": "False",
    "internal_use_only": "False",
    "changelog_file": "CHANGES.txt",
    "owner": "Apache Software Foundation",
    "owner_url": "https://www.apache.org/",
    "contact": "apache@apache.org",
    "author": "Apache Software Foundation",
    "author_file": "AUTHORS",
    "vcs_tool": "git",
    "vcs_repository": "https://gitbox.apache.org/repos/asf/httpd.git",
    "vcs_path": "/trunk",
    "vcs_tag": "2.4.3",
    "vcs_branch": "trunk",
    "vcs_revision": "abc123def456",
    "checksum_md5": "d41d8cd98f00b204e9800998ecf8427e",
    "checksum_sha1": "da39a3ee5e6b4b0d3255bfef95601890afd80709",
    "checksum_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
    "spec_version": "4.0"
  }
]
```

### Multi-License Format (for CSV)

For CSV, multiple values per field use **line breaks within the cell**:

```csv
about_resource, name, license_expression, license_key, license_name, license_file
test.tar.xz, test, apache-2.0 AND mit, "apache-2.0
mit", "Apache 2.0
MIT License", "apache-2.0.LICENSE
mit.LICENSE"
```

### Multi-License Format (for ABOUT files)

```yaml
about_resource: test.tar.xz
name: test
license_expression: apache-2.0 AND mit
licenses:
  - key: apache-2.0
    name: Apache 2.0
    file: apache-2.0.LICENSE
  - key: mit
    name: MIT License
    file: mit.LICENSE
```

### Single Object (also accepted)

```json
{
  "about_file_path": "/load/this.ABOUT",
  "about_resource": ".",
  "name": "AboutCode",
  "version": "0.11.0"
}
```

### ScanCode JSON Input (via `--scancode`)

A standard scancode-toolkit JSON output. The `files` array is read; `path` is renamed to `about_resource`, and `name` is derived from the basename of `path`:

```json
{
  "headers": [ ... ],
  "files": [
    {
      "path": "path/to/file.c",
      "type": "file",
      "licenses": [
        {
          "key": "mit",
          "score": 100.0,
          "short_name": "MIT License",
          "category": "Permissive",
          "owner": "MIT",
          "spdx_license_key": "MIT",
          "spdx_url": "https://spdx.org/licenses/MIT.html",
          "start_line": 1,
          "end_line": 20
        }
      ],
      "license_expression": "mit",
      "holders": [ ... ],
      "copyrights": [ ... ]
    }
  ]
}
```

---

## 3. Customization Options for NOTICE Output

### Built-in Templates

Located in `src/attributecode/templates/`:

| Template | Purpose |
|----------|---------|
| `default_html.template` | Default HTML attribution page (used when `--scancode` is NOT specified) |
| `scancode_html.template` | HTML page for scancode input (used when `--scancode` IS specified) |
| `default_json.template` | JSON attribution output (name, version, license_expression) |
| `list.csv` | CSV output (Name, Version, License, Homepage) |

### Template Context Variables

Available in all Jinja2 templates:

| Variable | Type | Description |
|----------|------|-------------|
| `abouts` | list of `About` objects | All components with their fields |
| `licenses_list` | list of `License` objects | Deduplicated licenses (has `key`, `name`, `filename`, `url`, `text` attributes) |
| `common_licenses` | tuple of strings | License keys deemed "common" (listed in `licenses.py`) — common licenses have their full text placed at end of document |
| `utcnow` | datetime | Current UTC timestamp |
| `tkversion` | string | Toolkit version (e.g. `"11.1.1"`) |
| `vartext` | dict | Custom key-value pairs from `--vartext` option |

### About Object Available Fields (in templates)

Each `about` object in `abouts` has these attributes, accessible as `{{ about.name.value }}`, `{{ about.version.value }}`, etc.:

| Template Access | Field |
|----------------|-------|
| `about.about_resource.value` | OrderedDict of resources |
| `about.name.value` | Component name |
| `about.version.value` | Version string |
| `about.license_expression.value` | License expression string |
| `about.license_key.value` | List of license keys |
| `about.license_name.value` | List of license names |
| `about.license_file.value` | OrderedDict {filename: text} |
| `about.license_url.value` | List of license URLs |
| `about.copyright.value` | Copyright string |
| `about.notice_file.value` | OrderedDict {filename: text} |
| `about.homepage_url.value` | Homepage URL |
| `about.download_url.value` | Download URL |
| `about.owner.value` | Owner name |
| `about.contact.value` | Contact info |
| `about.license_name_expression.value` | (Generated) License expression with names instead of keys |
| `about.spdx_license_key.value` | List of SPDX license keys |

For scancode input specifically:
| `about.license_key_expression.value` | License key expression |
| `about.license_score.value` | License detection scores |
| `about.copyrights.value` | List of dicts with `copyright` key |

### Custom Jinja2 Filters

Available in templates:

- `|multi_sort(attributes=['field1', 'field2'])` — Sort by multiple attributes
- `|unique_together(attributes=['field1'])` — Deduplicate by attributes

### Creating a Custom Template

```html
<!doctype html>
<html>
<body>
  <h1>{{ vartext['title'] }}</h1>
  {% for about in abouts %}
    <h2>{{ about.name.value }} {{ about.version.value }}</h2>
    <p>License: {{ about.license_expression.value }}</p>
    <pre>{{ about.copyright.value }}</pre>
  {% endfor %}
</body>
</html>
```

### `--vartext` Usage

```bash
about attrib --vartext "title=My NOTICE" --vartext "subtitle=Product v2" inventory.json output.html
```

Then in template: `{{ vartext['title'] }}`, `{{ vartext['subtitle'] }}`

---

## 4. Output Formats

### HTML (default)

The default `default_html.template` produces a complete HTML document with:
- Table of contents (linked anchors)
- Per-component sections with name, version, license expression, copyright, notice text
- Full license texts inline (or linked to "Common Licenses" section at bottom)
- Generation timestamp and toolkit version

### JSON output

Using `--template path/to/json.template` with `default_json.template` content:

```json
{
  "ossAttribution": {
    "title": "Open Source Software Information",
    "entries": [
      { "name": "Component", "version": "1.0", "license_expression": "mit" }
    ]
  }
}
```

### CSV output

Using `--template path/to/csv.template` with `list.csv` content:

```csv
Name,Version,DejaCode License,Homepage
"Component","1.0","MIT License","https://example.com"
```

**AboutCode Toolkit does NOT generate plain-text NOTICE files natively. The output format is entirely determined by the Jinja2 template you provide. All built-in templates produce HTML, JSON, or CSV. To get a plain-text NOTICE, you must write a custom template.**

---

## 5. License Expression Syntax

AboutCode Toolkit uses the [`license_expression`](https://pypi.org/project/license-expression/) library (v0.94+) from ScanCode.

### Supported Syntax

- **Single license**: `mit`, `apache-2.0`, `gpl-3.0-plus`
- **AND conjunction**: `mit AND apache-2.0` — component is licensed under both
- **OR conjunction**: `mit OR gpl-2.0` — component can be used under either
- **Parenthesized grouping**: `(mit OR apache-2.0) AND bsd-new`
- **License key format**: License keys are from ScanCode LicenseDB (e.g. `apache-2.0`, `gpl-2.0-plus`, `bsd-new`)

### Unsupported Characters

The following characters in license expressions are **rejected**:

```
! @ # $ ^ & * = { } | [ ] \ : ; < > ? , /
```

These trigger an `ERROR` severity message and the expression is flagged as invalid.

### Expression Parsing

In `model.py`:
```python
def parse_license_expression(lic_expression):
    licensing = Licensing()
    lic_list = licensing.license_keys(lic_expression)
    return special_char, lic_list, invalid_lic_exp
```

The `Licensing().license_keys()` method extracts individual license keys from the expression, stripping away AND/OR/parentheses operators.

---

## 6. Multiple Licenses (AND/OR) Handling

When `license_expression` contains multiple licenses (e.g., `apache-2.0 AND mit`):

1. The expression is parsed to extract individual license keys
2. Each unique license key is resolved to its full text (from LicenseDB, DejaCode, or reference directory)
3. The **`license_name_expression`** custom field is generated — replaces license keys with human-readable names (e.g., `Apache 2.0 AND MIT License`)
4. In templates, `{{ about.license_expression.value }}` shows the raw expression with keys
5. License texts are deduplicated by key and collected into `licenses_list`
6. Common licenses (from `COMMON_LICENSES` tuple in `licenses.py`) get their full text placed at the end of the document instead of inline

For **scancode input** with `--min-license-score`:
- Duplicate license keys across files are consolidated, keeping the highest score
- Licenses below the score threshold are removed from both the about object and the licenses list
- The `license_key_expression` tracks which expressions pass the filter

---

## 7. Configuration Files

### .ABOUT Files

The primary configuration format. These are small YAML files that document component provenance. Example:

```yaml
about_resource: httpd-2.4.3.tar.gz
name: Apache HTTP Server
version: 2.4.3
license_expression: apache-2.0
copyright: Copyright 2023 The Apache Software Foundation
notice_file: apache.NOTICE
```

The `about attrib` command accepts:
- A **directory** of `.ABOUT` files
- A **single** `.ABOUT` file
- A **zip archive** of `.ABOUT` files

### Transform Configuration (YAML)

Used with `about transform` (NOT `about attrib`), but noteworthy for pipeline usage:

```yaml
field_renamings:
  about_resource: 'Directory / Filename'
  name: Component
required_fields:
  - name
  - version
field_filters:
  - name
  - version
  - license_expression
exclude_fields:
  - type
  - temp
```

### `--reference` Directory

Not a config file per se, but a directory containing actual `*.LICENSE` and `*.NOTICE` files referenced by `license_file` / `notice_file` fields in the inventory.

### No "about.config" File

The `about attrib` command itself has **no implicit config file**. It relies entirely on CLI arguments, the input inventory/ABOUT files, and optional custom templates.

---

## 8. SPDX / CycloneDX Support

### SPDX

- **No direct SPDX input support**. The toolkit does not ingest SPDX tag-value or JSON-LD files.
- `spdx_license_expression` and `spdx_license_key` are standard inventory fields — but they are outputs of the data model, not inputs the tool processes.
- When `--fetch-license` is used with `about gen`, the toolkit fetches `spdx_license_key` from ScanCode LicenseDB and stores it in generated `.ABOUT` files.

### CycloneDX

- **No CycloneDX support at all**. The toolkit has no code to read or write CycloneDX BOM format.

### Supported Input Formats Summary

| Format | Supported | Notes |
|--------|-----------|-------|
| `.ABOUT` files | **Yes** | Native format (YAML) |
| JSON inventory | **Yes** | Array of objects with standard fields |
| CSV inventory | **Yes** | Column names mapped to standard fields |
| XLSX inventory | **Yes** | Via `--worksheet` option |
| ScanCode JSON | **Yes** | Via `--scancode` flag (reads `files` array) |
| ZIP of ABOUT files | **Yes** | Auto-extracted to temp directory |
| SPDX (any format) | **No** | Must be converted to AboutCode inventory first |
| CycloneDX (any format) | **No** | Must be converted to AboutCode inventory first |

---

## 9. Commands Comparison

| Command | `about attrib` | `about inventory` | `about gen` | `about check` | `about transform` | `about gen_license` | `about collect_redist_src` |
|---------|---------------|-------------------|-------------|---------------|-------------------|--------------------|---------------------------|
| **Purpose** | Generate NOTICE/attribution doc | Collect ABOUT files to inventory CSV/JSON/XLSX | Generate ABOUT files from inventory | Validate ABOUT files | Transform/rename/filter inventory fields | Fetch license texts | Copy redistributable sources |
| **Input** | ABOUT files, JSON, CSV, XLSX, scancode JSON | ABOUT files (dir, file, zip) | CSV, JSON, XLSX inventory | ABOUT files (dir, file) | CSV, JSON, XLSX | CSV, JSON, XLSX, ABOUT files | ABOUT files + source directory |
| **Output** | HTML (by default), any Jinja2 template | CSV (default), JSON, XLSX | ABOUT files (directory) | Console errors | CSV, JSON, XLSX | .LICENSE files | Copied files or ZIP |
| **Key feature** | Renders via Jinja2 template; fetches license texts | Collects metadata from existing ABOUT files | Writes .ABOUT files from spreadsheet | Validates syntax + license expressions | Field mapping without ABOUT files | Downloads license texts from LicenseDB/DejaCode | Copies files with `redistribute: True` |

### Pipeline Flow

```
.ABOUT files  --->  about inventory  --->  CSV/JSON/XLSX inventory
                                                      |
                                                      v
CSV/JSON/XLSX inventory  --->  about gen  --->  MORE .ABOUT files (round-trip)
                           |
                           +-->  about transform  --->  Cleaned inventory
                           |
                           +-->  about attrib  --->  NOTICE.html (attribution doc)
                           |
                           +-->  about gen_license  --->  *.LICENSE files
```

### Key Behavioral Differences for `about attrib`

- `about attrib` is the **only** command that fetches license texts and renders them via Jinja2 templates
- It is the **only** command that supports `--template`, `--vartext`, and `--min-license-score`
- When given `.ABOUT` files as input, it reads them directly (via `collect_inventory`) and displays license info inline without fetching from LicenseDB
- When given JSON/CSV/XLSX input, it resolves `license_expression` to fetch actual license texts from ScanCode LicenseDB (or DejaCode via `--api_url`/`--api_key`)
- The `--scancode` flag changes the template (uses `scancode_html.template`) and enables `--min-license-score` filtering
- Output is always a single file (the rendered template), unlike other commands that produce directories or spreadsheets
