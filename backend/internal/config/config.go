package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration loaded from environment variables
type Config struct {
	// Server
	ServerPort string
	ServerHost string

	// LLM
	LLMProvider      string // "claude", "ollama", "finetuned"
	AnthropicAPIKey  string
	AnthropicModel   string
	DeepDiveModel    string // model used for Sonnet deep-dive analysis
	OllamaURL        string
	OllamaModel      string
	FineTunedURL     string
	FineTunedAPIKey  string

	// Vector store
	VectorStoreType string // "chroma", "pinecone"
	ChromaURL       string
	PineconeAPIKey  string
	PineconeIndex   string

	// Embeddings
	EmbeddingProvider string // "openai", "voyage"
	OpenAIAPIKey      string
	VoyageAPIKey      string
	VoyageModel       string

	// Auth
	Auth AuthConfig

	// Storage
	Storage StorageConfig

	// Rate limiting
	RateLimit RateLimitConfig

	// Chunking
	Chunking ChunkingConfig

	// Job processing
	JobWorkers int

	// Holistic analysis
	RelevanceThreshold float64

	// Strength assessment
	StrengthAssessor   string // "prompt", "finetuned"
	TrainingDataPath   string
	PythonPath         string
}

// AuthConfig groups authentication settings
type AuthConfig struct {
	Enabled       bool
	DevMode       bool
	JWKSEndpoint  string
	Auth0Domain   string // e.g. "dev-y2u7rygw4lfn18d3.us.auth0.com"
	Auth0Audience string // e.g. "https://api.smc.com"
}

// StorageConfig groups storage backend settings
type StorageConfig struct {
	Type        string // "file", "postgres"
	DataDir     string
	ResultsDir  string
	JobsDir     string
	StrengthDir string
	HolisticDir         string
	HolisticStrengthDir string
	DSN                 string // postgres connection string
}

// RateLimitConfig groups rate limiting settings
type RateLimitConfig struct {
	Enabled           bool
	RequestsPerMinute int
}

// ChunkingConfig groups chunking settings
type ChunkingConfig struct {
	Strategy     string // "fixed_window", "section_aware", "adaptive"
	ChunkSize    int
	ChunkOverlap int
}

// Load reads configuration from environment variables with sensible defaults
func Load() *Config {
	return &Config{
		// Server
		ServerPort: getEnv("SERVER_PORT", "8080"),
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

		// LLM
		LLMProvider:     getEnv("LLM_PROVIDER", "claude"),
		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		AnthropicModel:  getEnv("ANTHROPIC_MODEL", "claude-haiku-4-5-20251001"),
		DeepDiveModel:   getEnv("DEEP_DIVE_MODEL", "claude-sonnet-4-6"),
		OllamaURL:       getEnv("OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:     getEnv("OLLAMA_MODEL", "llama3:70b"),
		FineTunedURL:    getEnv("FINETUNED_URL", ""),
		FineTunedAPIKey: getEnv("FINETUNED_API_KEY", ""),

		// Vector store
		VectorStoreType: getEnv("VECTOR_STORE_TYPE", "chroma"),
		ChromaURL:       getEnv("CHROMA_URL", "http://localhost:8000"),
		PineconeAPIKey:  getEnv("PINECONE_API_KEY", ""),
		PineconeIndex:   getEnv("PINECONE_INDEX", ""),

		// Embeddings
		EmbeddingProvider: getEnv("EMBEDDING_PROVIDER", "openai"),
		OpenAIAPIKey:      getEnv("OPENAI_API_KEY", ""),
		VoyageAPIKey:      getEnv("VOYAGE_API_KEY", ""),
		VoyageModel:       getEnv("VOYAGE_MODEL", "voyage-2"),

		// Auth
		Auth: AuthConfig{
			Enabled:       getEnvBool("AUTH_ENABLED", false),
			DevMode:       getEnvBool("AUTH_DEV_MODE", true),
			JWKSEndpoint:  getEnv("AUTH_JWKS_ENDPOINT", ""),
			Auth0Domain:   getEnv("AUTH0_DOMAIN", ""),
			Auth0Audience: getEnv("AUTH0_AUDIENCE", ""),
		},

		// Storage
		Storage: StorageConfig{
			Type:        getEnv("STORAGE_TYPE", "file"),
			DataDir:     getEnv("DATA_DIR", "./data"),
			ResultsDir:  getEnv("RESULTS_DIR", "./data/results"),
			JobsDir:     getEnv("JOBS_DIR", "./data/jobs"),
			StrengthDir: getEnv("STRENGTH_RESULTS_DIR", "./data/strength_results"),
			HolisticDir:         getEnv("HOLISTIC_RESULTS_DIR", "./data/holistic_results"),
			HolisticStrengthDir: getEnv("HOLISTIC_STRENGTH_RESULTS_DIR", "./data/holistic_strength_results"),
			DSN:         getEnv("STORAGE_DSN", ""),
		},

		// Rate limiting
		RateLimit: RateLimitConfig{
			Enabled:           getEnvBool("RATE_LIMIT_ENABLED", false),
			RequestsPerMinute: getEnvInt("RATE_LIMIT_RPM", 60),
		},

		// Chunking
		Chunking: ChunkingConfig{
			Strategy:     getEnv("CHUNKING_STRATEGY", "fixed_window"),
			ChunkSize:    getEnvInt("CHUNK_SIZE", 2000),
			ChunkOverlap: getEnvInt("CHUNK_OVERLAP", 200),
		},

		// Job processing
		JobWorkers: getEnvInt("JOB_WORKERS", 4),

		// Holistic analysis
		RelevanceThreshold: getEnvFloat("RELEVANCE_THRESHOLD", 0.70),

		// Strength assessment
		StrengthAssessor: getEnv("STRENGTH_ASSESSOR", "prompt"),
		TrainingDataPath: getEnv("TRAINING_DATA_PATH", "./data/training/vogtle_units_3_4.json"),
		PythonPath:       getEnv("PYTHON_PATH", "python3"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return def
		}
		return b
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return def
		}
		return n
	}
	return def
}

func getEnvFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return def
		}
		return f
	}
	return def
}
