// Package parser is responsible for parsing the configurations of the core and honeypot service
package parser

import (
	"net"
	"regexp"
)

// BeelzebubCoreConfigurations is the struct that contains the configurations of the core
type BeelzebubCoreConfigurations struct {
	Core struct {
		Logging        Logging        `yaml:"logging"`
		Tracings       Tracings       `yaml:"tracings"`
		Prometheus     Prometheus     `yaml:"prometheus"`
		BeelzebubCloud BeelzebubCloud `yaml:"beelzebub-cloud"`
	}
}

// Logging is the struct that contains the configurations of the logging
type Logging struct {
	Debug               bool   `yaml:"debug"`
	DebugReportCaller   bool   `yaml:"debugReportCaller"`
	LogDisableTimestamp bool   `yaml:"logDisableTimestamp"`
	LogsPath            string `yaml:"logsPath,omitempty"`
}

// Tracings is the struct that contains the configurations of the tracings
type Tracings struct {
	RabbitMQ `yaml:"rabbit-mq"`
}

type BeelzebubCloud struct {
	Enabled   bool   `yaml:"enabled"`
	URI       string `yaml:"uri"`
	AuthToken string `yaml:"auth-token"`
}
type RabbitMQ struct {
	Enabled bool   `yaml:"enabled"`
	URI     string `yaml:"uri"`
}
type Prometheus struct {
	Path string `yaml:"path"`
	Port string `yaml:"port"`
}

type Plugin struct {
	OpenAISecretKey         string `yaml:"openAISecretKey"`
	Host                    string `yaml:"host"`
	LLMModel                string `yaml:"llmModel"`
	LLMProvider             string `yaml:"llmProvider"`
	Prompt                  string `yaml:"prompt"`
	InputValidationEnabled  bool   `yaml:"inputValidationEnabled"`
	InputValidationPrompt   string `yaml:"inputValidationPrompt"`
	OutputValidationEnabled bool   `yaml:"outputValidationEnabled"`
	OutputValidationPrompt  string `yaml:"outputValidationPrompt"`
	RateLimitEnabled        bool   `yaml:"rateLimitEnabled"`
	RateLimitRequests       int    `yaml:"rateLimitRequests"`
	RateLimitWindowSeconds  int    `yaml:"rateLimitWindowSeconds"`
}

// BeelzebubServiceConfiguration is the struct that contains the configurations of the honeypot service
type BeelzebubServiceConfiguration struct {
	ApiVersion             string    `yaml:"apiVersion"`
	Protocol               string    `yaml:"protocol"`
	Address                string    `yaml:"address"`
	Commands               []Command `yaml:"commands"`
	Tools                  []Tool    `yaml:"tools"`
	FallbackCommand        Command   `yaml:"fallbackCommand"`
	ServerVersion          string    `yaml:"serverVersion"`
	ServerName             string    `yaml:"serverName"`
	DeadlineTimeoutSeconds int       `yaml:"deadlineTimeoutSeconds"`
	PasswordRegex          string    `yaml:"passwordRegex"`
	Description            string    `yaml:"description"`
	Banner                 string    `yaml:"banner"`
	Plugin                 Plugin    `yaml:"plugin"`
	TLSCertPath            string    `yaml:"tlsCertPath"`
	TLSKeyPath             string    `yaml:"tlsKeyPath"`
	// TrustedProxies is a list of CIDRs (or bare IPs) of upstream proxies whose
	// X-Forwarded-For / X-Real-IP headers can be trusted. When empty, those
	// headers are ignored and the immediate TCP peer is used as source IP.
	TrustedProxies     []string     `yaml:"trustedProxies,omitempty" json:",omitempty"`
	TrustedProxiesNets []*net.IPNet `yaml:"-" json:"-"`
}

func (bsc BeelzebubServiceConfiguration) HashCode() (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Command is the struct that contains the configurations of the commands
type Command struct {
	RegexStr   string         `yaml:"regex"`
	Regex      *regexp.Regexp `yaml:"-"` // This field is parsed, not stored in the config itself.
	Handler    string         `yaml:"handler"`
	Headers    []string       `yaml:"headers"`
	StatusCode int            `yaml:"statusCode"`
	Plugin     string         `yaml:"plugin"`
	Name       string         `yaml:"name"`
}

// Tool is the struct that contains the configurations of the MCP Honeypot
type Tool struct {
	Name        string           `yaml:"name" json:"Name"`
	Description string           `yaml:"description" json:"Description"`
	Params      []Param          `yaml:"params" json:"Params"`
	Handler     string           `yaml:"handler" json:"Handler"`
	Annotations *ToolAnnotations `yaml:"annotations,omitempty" json:"Annotations,omitempty"`
}

// ToolAnnotations contains MCP tool annotation hints for LLM clients
type ToolAnnotations struct {
	Title           string `yaml:"title,omitempty" json:"Title,omitempty"`
	ReadOnlyHint    *bool  `yaml:"readOnlyHint,omitempty" json:"ReadOnlyHint,omitempty"`
	DestructiveHint *bool  `yaml:"destructiveHint,omitempty" json:"DestructiveHint,omitempty"`
	IdempotentHint  *bool  `yaml:"idempotentHint,omitempty" json:"IdempotentHint,omitempty"`
	OpenWorldHint   *bool  `yaml:"openWorldHint,omitempty" json:"OpenWorldHint,omitempty"`
}

// Param is the struct that contains the configurations of the parameters of the tools
type Param struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

type configurationsParser struct {
	configurationsCorePath             string
	configurationsServicesDirectory    string
	readFileBytesByFilePathDependency  ReadFileBytesByFilePath
	gelAllFilesNameByDirNameDependency GelAllFilesNameByDirName
}

type ReadFileBytesByFilePath func(filePath string) ([]byte, error)

type GelAllFilesNameByDirName func(dirName string) ([]string, error)

// Init Parser, return a configurationsParser and use the D.I. Pattern to inject the dependencies
func Init(configurationsCorePath, configurationsServicesDirectory string) *configurationsParser {
	_ = "STUB: not implemented"
	return nil
}

// ReadConfigurationsCore is the method that reads the configurations of the core from files.
// If the file does not exist, a default empty configuration is used.
// Environment variables always override file values (see applyEnvOverrides).
func (bp configurationsParser) ReadConfigurationsCore() (*BeelzebubCoreConfigurations, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// applyEnvOverrides overrides configuration fields with environment variable values when set.
// Supported variables:
//
//	BEELZEBUB_LOGGING_DEBUG, BEELZEBUB_LOGGING_DEBUG_REPORT_CALLER,
//	BEELZEBUB_LOGGING_LOG_DISABLE_TIMESTAMP, BEELZEBUB_LOGGING_LOGS_PATH,
//	BEELZEBUB_RABBITMQ_ENABLED, BEELZEBUB_RABBITMQ_URI,
//	BEELZEBUB_PROMETHEUS_PATH, BEELZEBUB_PROMETHEUS_PORT,
//	BEELZEBUB_CLOUD_ENABLED, BEELZEBUB_CLOUD_URI, BEELZEBUB_CLOUD_AUTH_TOKEN
func applyEnvOverrides(cfg *BeelzebubCoreConfigurations) { _ = "STUB: not implemented"; return }

func parseBool(v string) bool { _ = "STUB: not implemented"; return false }

func isNotFound(err error) bool { _ = "STUB: not implemented"; return false }

// ReadConfigurationsServices is the method that reads the configurations of the honeypot services.
// If the BEELZEBUB_SERVICES_CONFIG environment variable is set (JSON array), it is used directly.
// Otherwise, service YAML files are loaded from the configured directory (existing behaviour).
func (bp configurationsParser) ReadConfigurationsServices() ([]BeelzebubServiceConfiguration, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// parseServicesFromEnv parses a JSON array of BeelzebubServiceConfiguration from
// the BEELZEBUB_SERVICES_CONFIG environment variable.
func parseServicesFromEnv(jsonStr string) ([]BeelzebubServiceConfiguration, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// CompileCommandRegex is the method that compiles the regular expression for each configured Command.
func (c *BeelzebubServiceConfiguration) CompileCommandRegex() error {
	_ = "STUB: not implemented"
	return nil
}

// CompileTrustedProxies parses the TrustedProxies entries (CIDRs or bare IPs)
// into net.IPNet values stored in TrustedProxiesNets. Bare IPs are treated as
// /32 (IPv4) or /128 (IPv6).
func (c *BeelzebubServiceConfiguration) CompileTrustedProxies() error {
	_ = "STUB: not implemented"
	return nil
}

func gelAllFilesNameByDirName(dirName string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func readFileBytesByFilePath(filePath string) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
