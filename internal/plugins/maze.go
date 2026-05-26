package plugins

import (
	"math/rand"
	"net/http"
)

const MazePluginName = "MazeHoneypot"

// MazeHoneypot generates an infinite, deterministic graph of Apache-style
// directory listings. Every path resolves to either a directory (more links)
// or a file (realistic content). The same URL always produces the same page.
type MazeHoneypot struct {
	ServerVersion string // e.g. "Apache/2.4.41 (Ubuntu)"
	ServerName    string // hostname shown in footer
}

// MazeResponse holds the generated HTTP response for a maze request.
type MazeResponse struct {
	StatusCode  int
	ContentType string
	Body        string
	Headers     map[string]string
}

// dirNames are realistic directory names found on web servers.
var dirNames = []string{
	"admin", "backup", "backups", "config", "conf", "data", "database",
	"db", "deploy", "dev", "docs", "downloads", "dump", "export",
	"files", "home", "images", "import", "includes", "internal",
	"legacy", "lib", "log", "logs", "mail", "media", "migration",
	"old", "private", "public", "reports", "resources", "scripts",
	"secret", "server", "shared", "src", "staging", "static",
	"storage", "system", "temp", "test", "tools", "tmp", "upload",
	"uploads", "users", "var", "vendor", "web", "www", "archive",
	"assets", "bin", "build", "cache", "certs", "cgi-bin", "clients",
	"cms", "core", "credentials", "dashboard", "debug", "dist",
	"docker", "env", "etc", "frontend", "gateway", "git", "hooks",
	"infra", "jenkins", "keys", "kubernetes", "lambda", "monitoring",
	"node_modules", "ops", "output", "packages", "patches", "pipeline",
	"production", "provisioning", "recovery", "release", "repo",
	"setup", "snapshots", "sql", "ssl", "swagger", "terraform",
	"tokens", "vault", "workspace",
}

// fileTemplate defines a single file entry with its generator.
type fileTemplate struct {
	name    string
	ext     string
	genFunc func(r *rand.Rand, fullPath string) string
}

// techProfile groups files that would realistically appear together in the
// same project directory, preventing incoherent tech-stack mixing.
type techProfile struct {
	name  string
	files []fileTemplate
}

// techProfiles defines coherent sets of files per technology stack.
// When generating a directory listing, one profile is selected deterministically
// so that all files in a directory belong to the same realistic project.
var techProfiles = []techProfile{
	{
		name: "wordpress-php",
		files: []fileTemplate{
			{"wp-config", ".php", genWPConfig},
			{"index", ".php", genPHPIndex},
			{".htaccess", "", genHtaccess},
			{"database_dump", ".sql", genSQLDump},
			{"backup", ".tar.gz", genBinaryPlaceholder},
			{".env", "", genEnvFile},
			{"error", ".log", genErrorLog},
			{"access", ".log", genAccessLog},
			{"users", ".csv", genUsersCSV},
			{"nginx", ".conf", genNginxConf},
		},
	},
	{
		name: "python-flask",
		files: []fileTemplate{
			{"app", ".py", genPythonApp},
			{"requirements", ".txt", genRequirementsTxt},
			{"config", ".yaml", genYAMLConfig},
			{".env", "", genEnvFile},
			{"Dockerfile", "", genDockerfile},
			{"docker-compose", ".yml", genDockerCompose},
			{"migration", ".sql", genMigrationSQL},
			{"README", ".md", genReadme},
			{".gitignore", "", genGitignore},
			{"deploy", ".sh", genDeployScript},
			{"access", ".log", genAccessLog},
		},
	},
	{
		name: "go-service",
		files: []fileTemplate{
			{"main", ".go", genGoMain},
			{"Makefile", "", genMakefile},
			{"config", ".yaml", genYAMLConfig},
			{".env", "", genEnvFile},
			{"Dockerfile", "", genDockerfile},
			{"docker-compose", ".yml", genDockerCompose},
			{"README", ".md", genReadme},
			{".gitignore", "", genGitignore},
			{"deploy", ".sh", genDeployScript},
			{"terraform", ".tfstate", genTerraformState},
		},
	},
	{
		name: "node-express",
		files: []fileTemplate{
			{"package", ".json", genPackageJSON},
			{"settings", ".json", genJSONConfig},
			{".env", "", genEnvFile},
			{"Dockerfile", "", genDockerfile},
			{"docker-compose", ".yml", genDockerCompose},
			{"README", ".md", genReadme},
			{".gitignore", "", genGitignore},
			{"deploy", ".sh", genDeployScript},
			{"access", ".log", genAccessLog},
			{"nginx", ".conf", genNginxConf},
		},
	},
	{
		name: "infra-ops",
		files: []fileTemplate{
			{"terraform", ".tfstate", genTerraformState},
			{"docker-compose", ".yml", genDockerCompose},
			{"deploy", ".sh", genDeployScript},
			{"nginx", ".conf", genNginxConf},
			{"credentials", ".txt", genCredentialsTxt},
			{"id_rsa", ".pub", genSSHPubKey},
			{"server", ".key", genBinaryPlaceholder},
			{"notes", ".md", genNotesMd},
			{"todo", ".txt", genTodoTxt},
			{"config", ".yaml", genYAMLConfig},
			{"backup", ".tar.gz", genBinaryPlaceholder},
		},
	},
	{
		name: "database-backup",
		files: []fileTemplate{
			{"database_dump", ".sql", genSQLDump},
			{"migration", ".sql", genMigrationSQL},
			{"backup", ".tar.gz", genBinaryPlaceholder},
			{"users", ".csv", genUsersCSV},
			{"config", ".yaml", genYAMLConfig},
			{".env", "", genEnvFile},
			{"README", ".md", genReadme},
			{"restore", ".sh", genDeployScript},
			{"error", ".log", genErrorLog},
			{"credentials", ".txt", genCredentialsTxt},
		},
	},
}

// allFileTemplates is a flat list used only for file-response lookups by extension.
var allFileTemplates = func() []fileTemplate {
	seen := make(map[string]bool)
	var result []fileTemplate
	for _, profile := range techProfiles {
		for _, f := range profile.files {
			key := f.name + f.ext
			if !seen[key] {
				seen[key] = true
				result = append(result, f)
			}
		}
	}
	return result
}()

// seedFromPath returns a deterministic int64 seed derived from the given path.
func seedFromPath(p string) int64 { _ = "STUB: not implemented"; return 0 }

// HandleRequest generates a maze response for the given HTTP request path.
func (m *MazeHoneypot) HandleRequest(request *http.Request) MazeResponse {
	_ = "STUB: not implemented"
	return *new(MazeResponse)
}

// Determine if this looks like a file request (has an extension or is a known dotfile)

// knownNoExtFiles are files with no extension that should be served as files, not directories.
var knownNoExtFiles = map[string]bool{
	"Dockerfile": true,
	"Makefile":   true,
}

// isFilePath returns true if the basename looks like a file (has extension or is a dotfile).
func isFilePath(base string) bool { _ = "STUB: not implemented"; return false }

// dotfiles like .env, .htaccess, .gitignore

func (m *MazeHoneypot) generateDirectoryListing(reqPath string) MazeResponse {
	_ = "STUB: not implemented"
	return *new(MazeResponse)
}

// Generate subdirectories (3-7)

// Generate files (2-6)

// Pick unique directory names

// Add depth-specific prefixes to some dirs to make paths more varied

// Occasionally add a version suffix or date suffix

// Pick a coherent tech profile for this directory so files make sense together

// Compute real content size so the listing matches the actual Content-Length

// Build Apache-style HTML

// Parent directory link

// Base time for modification dates, deterministic per path

// Directories

// Files

func (m *MazeHoneypot) generateFileResponse(reqPath string) MazeResponse {
	_ = "STUB: not implemented"
	return *new(MazeResponse)
}

// Find matching template by extension or name

// Match by name prefix for dotfiles

// Set content type based on extension

// --- File content generators ---

func genSQLDump(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

// Insert some fake rows

func genYAMLConfig(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genJSONConfig(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genEnvFile(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genAccessLog(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genErrorLog(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genCredentialsTxt(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genDeployScript(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genMakefile(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genDockerCompose(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genReadme(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genPHPIndex(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genWPConfig(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genHtaccess(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genGitignore(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genSSHPubKey(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genUsersCSV(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genRequirementsTxt(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genPackageJSON(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genTerraformState(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genDockerfile(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genNginxConf(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genMigrationSQL(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genTodoTxt(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genNotesMd(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genPythonApp(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genGoMain(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

func genBinaryPlaceholder(r *rand.Rand, fullPath string) string {
	_ = "STUB: not implemented"
	// Return a small amount of random-looking binary data header
	return ""
}

func genGenericFile(r *rand.Rand, fullPath string) string { _ = "STUB: not implemented"; return "" }

// --- Utility functions ---

func pickOne(r *rand.Rand, options []string) string { _ = "STUB: not implemented"; return "" }

func randomHex(r *rand.Rand, length int) string { _ = "STUB: not implemented"; return "" }

func randomHash(r *rand.Rand, length int) string { _ = "STUB: not implemented"; return "" }

func randomAlphaNum(r *rand.Rand, length int) string { _ = "STUB: not implemented"; return "" }

func randomAlphaUpper(r *rand.Rand, length int) string { _ = "STUB: not implemented"; return "" }

func randomBase64(r *rand.Rand, length int) string { _ = "STUB: not implemented"; return "" }

func formatSize(bytes int) string { _ = "STUB: not implemented"; return "" }

func iconForFile(name string) string { _ = "STUB: not implemented"; return "" }

func htmlEscape(s string) string { _ = "STUB: not implemented"; return "" }
