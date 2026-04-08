package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/ray-clinton/smc-backend/internal/auth"
	"github.com/ray-clinton/smc-backend/internal/adapter/embedding"
	"github.com/ray-clinton/smc-backend/internal/adapter/llm"
	"github.com/ray-clinton/smc-backend/internal/adapter/storage"
	"github.com/ray-clinton/smc-backend/internal/adapter/vectorstore"
	"github.com/ray-clinton/smc-backend/internal/api"
	"github.com/ray-clinton/smc-backend/internal/config"
	"github.com/ray-clinton/smc-backend/internal/service"
	"github.com/ray-clinton/smc-backend/pkg/chunking"
	"github.com/ray-clinton/smc-backend/pkg/pdfextract"
)

func main() {
	// Load .env if present
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	if err := run(cfg, logger); err != nil {
		logger.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(cfg *config.Config, logger *slog.Logger) error {
	// Validate required config
	if cfg.LLMProvider == "claude" && cfg.AnthropicAPIKey == "" {
		return fmt.Errorf("ANTHROPIC_API_KEY is required when LLM_PROVIDER=claude")
	}
	if cfg.EmbeddingProvider == "openai" && cfg.OpenAIAPIKey == "" {
		return fmt.Errorf("OPENAI_API_KEY is required when EMBEDDING_PROVIDER=openai")
	}

	// --- Infrastructure ---
	llmClient := initLLM(cfg, logger)
	deepDiveClient := initDeepDiveLLM(cfg, logger)
	vectorStore := initVectorStore(cfg, logger)
	embedder := initEmbedder(cfg, logger)
	chunker := initChunker(cfg, logger)
	extractor := pdfextract.New()

	// --- Repositories ---
	var (
		analysisRepo         storage.AnalysisRepository
		strengthRepo         storage.StrengthRepository
		holisticRepo         storage.HolisticRepository
		holisticStrengthRepo storage.HolisticStrengthRepository
		jobRepo              storage.JobRepository
		orgRepo              auth.OrgRepository
	)

	switch cfg.Storage.Type {
	case "postgres":
		if cfg.Storage.DSN == "" {
			return fmt.Errorf("STORAGE_DSN is required when STORAGE_TYPE=postgres")
		}
		db, err := storage.NewDB(context.Background(), cfg.Storage.DSN)
		if err != nil {
			return fmt.Errorf("postgres: %w", err)
		}
		defer db.Close()
		logger.Info("storage: postgres")
		analysisRepo = storage.NewPostgresAnalysisRepository(db)
		strengthRepo = storage.NewPostgresStrengthRepository(db)
		holisticRepo = storage.NewPostgresHolisticRepository(db)
		holisticStrengthRepo = storage.NewPostgresHolisticStrengthRepository(db)
		jobRepo = storage.NewPostgresJobRepository(db)
		orgRepo = storage.NewPostgresOrgRepository(db)
	default:
		logger.Info("storage: file", "dir", cfg.Storage.DataDir)
		ar, err := storage.NewFileAnalysisRepository(cfg.Storage.ResultsDir)
		if err != nil {
			return fmt.Errorf("analysis repo: %w", err)
		}
		sr, err := storage.NewFileStrengthRepository(cfg.Storage.StrengthDir)
		if err != nil {
			return fmt.Errorf("strength repo: %w", err)
		}
		hr, err := storage.NewFileHolisticRepository(cfg.Storage.HolisticDir)
		if err != nil {
			return fmt.Errorf("holistic repo: %w", err)
		}
		hsr, err := storage.NewFileHolisticStrengthRepository(cfg.Storage.HolisticStrengthDir)
		if err != nil {
			return fmt.Errorf("holistic strength repo: %w", err)
		}
		jr, err := storage.NewFileJobRepository(cfg.Storage.JobsDir)
		if err != nil {
			return fmt.Errorf("job repo: %w", err)
		}
		analysisRepo = ar
		strengthRepo = sr
		holisticRepo = hr
		holisticStrengthRepo = hsr
		jobRepo = jr
	}

	// --- Services ---
	ingestionSvc := service.NewIngestionService(vectorStore, embedder, chunker, extractor)
	retrievalSvc := service.NewRetrievalService(vectorStore, embedder)
	analysisSvc := service.NewAnalysisService(llmClient, deepDiveClient, retrievalSvc, ingestionSvc, cfg.RelevanceThreshold)

	trainingDataSvc := service.NewTrainingDataService(cfg.TrainingDataPath)
	if err := trainingDataSvc.Load(context.Background()); err != nil {
		logger.Warn("training data unavailable", "error", err)
	} else {
		logger.Info("training data loaded", "path", cfg.TrainingDataPath)
	}

	raiPatternSvc := service.NewRAIPatternService(vectorStore, embedder, trainingDataSvc)
	assessor := initAssessor(cfg, logger, llmClient, trainingDataSvc)
	strengthSvc := service.NewStrengthAssessmentService(assessor, retrievalSvc, raiPatternSvc, trainingDataSvc, ingestionSvc, cfg.RelevanceThreshold)

	// --- Job processor ---
	processor := service.NewJobProcessor(
		cfg.JobWorkers,
		jobRepo, analysisRepo, strengthRepo, holisticRepo, holisticStrengthRepo,
		analysisSvc, strengthSvc,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	processor.Start(ctx)
	logger.Info("job processor started", "workers", cfg.JobWorkers)

	jobSvc := service.NewJobService(jobRepo, processor)

	// --- Auth provider ---
	var authProvider auth.AuthProvider = auth.DevAuthProvider{}
	if !cfg.Auth.DevMode {
		if cfg.Auth.Auth0Domain == "" || cfg.Auth.Auth0Audience == "" {
			return fmt.Errorf("AUTH0_DOMAIN and AUTH0_AUDIENCE required when AUTH_DEV_MODE=false")
		}
		p, err := auth.NewAuth0Provider(context.Background(), cfg.Auth.Auth0Domain, cfg.Auth.Auth0Audience)
		if err != nil {
			return fmt.Errorf("init Auth0: %w", err)
		}
		authProvider = p
		logger.Info("auth: Auth0", "domain", cfg.Auth.Auth0Domain)
	} else {
		logger.Info("auth: dev mode (no token required)")
	}

	// --- HTTP handler & router ---
	handler := api.NewHandler(
		ingestionSvc, retrievalSvc, analysisSvc, strengthSvc,
		jobSvc, analysisRepo, strengthRepo, holisticRepo, holisticStrengthRepo,
		orgRepo,
	)
	router := api.NewRouter(handler, cfg, logger, authProvider, orgRepo)

	addr := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 180 * time.Second, // LLM calls can be slow
		IdleTimeout:  60 * time.Second,
	}

	// Start HTTP server
	go func() {
		logger.Info("server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			cancel()
		}
	}()

	// Wait for signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		logger.Info("shutdown signal received")
	case <-ctx.Done():
	}

	// Graceful shutdown
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutCancel()

	cancel() // signal workers to stop
	processor.Wait()

	if err := srv.Shutdown(shutCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	logger.Info("server stopped")
	return nil
}

func initDeepDiveLLM(cfg *config.Config, logger *slog.Logger) llm.Client {
	if cfg.LLMProvider == "claude" {
		logger.Info("deep-dive LLM: Claude", "model", cfg.DeepDiveModel)
		return llm.NewClaudeClient(cfg.AnthropicAPIKey, cfg.DeepDiveModel)
	}
	// For non-Claude providers, deep dive uses the same client as primary
	return initLLM(cfg, logger)
}

func initLLM(cfg *config.Config, logger *slog.Logger) llm.Client {
	switch cfg.LLMProvider {
	case "claude":
		logger.Info("LLM: Claude", "model", cfg.AnthropicModel)
		return llm.NewClaudeClient(cfg.AnthropicAPIKey, cfg.AnthropicModel)
	case "ollama":
		logger.Info("LLM: Ollama", "url", cfg.OllamaURL, "model", cfg.OllamaModel)
		return llm.NewOllamaClient(cfg.OllamaURL, cfg.OllamaModel)
	case "finetuned":
		logger.Info("LLM: fine-tuned (stub)", "url", cfg.FineTunedURL)
		return llm.NewFineTunedClient(cfg.FineTunedURL, cfg.FineTunedAPIKey)
	default:
		logger.Error("unknown LLM provider", "provider", cfg.LLMProvider)
		os.Exit(1)
		return nil
	}
}

func initVectorStore(cfg *config.Config, logger *slog.Logger) vectorstore.Store {
	switch cfg.VectorStoreType {
	case "chroma":
		logger.Info("vector store: ChromaDB", "url", cfg.ChromaURL)
		return vectorstore.NewChromaStore(cfg.ChromaURL)
	case "pinecone":
		logger.Info("vector store: Pinecone (stub)")
		return vectorstore.NewPineconeStore(cfg.PineconeAPIKey, cfg.PineconeIndex)
	default:
		logger.Error("unknown vector store type", "type", cfg.VectorStoreType)
		os.Exit(1)
		return nil
	}
}

func initEmbedder(cfg *config.Config, logger *slog.Logger) embedding.Client {
	switch cfg.EmbeddingProvider {
	case "openai":
		logger.Info("embeddings: OpenAI")
		return embedding.NewOpenAIClient(cfg.OpenAIAPIKey)
	case "voyage":
		logger.Info("embeddings: Voyage (stub)")
		return embedding.NewVoyageClient(cfg.VoyageAPIKey, cfg.VoyageModel)
	default:
		logger.Error("unknown embedding provider", "provider", cfg.EmbeddingProvider)
		os.Exit(1)
		return nil
	}
}

func initChunker(cfg *config.Config, logger *slog.Logger) chunking.Strategy {
	opts := chunking.Options{
		ChunkSize:    cfg.Chunking.ChunkSize,
		ChunkOverlap: cfg.Chunking.ChunkOverlap,
		SplitOnWords: true,
	}
	c, err := chunking.New(cfg.Chunking.Strategy, opts)
	if err != nil {
		logger.Warn("invalid chunking strategy, falling back to fixed_window", "error", err)
		c, _ = chunking.New("fixed_window", opts)
	}
	logger.Info("chunking strategy", "name", c.Name())
	return c
}

func initAssessor(cfg *config.Config, logger *slog.Logger, llmClient llm.Client, td *service.TrainingDataService) service.StrengthAssessor {
	switch cfg.StrengthAssessor {
	case "finetuned":
		logger.Info("strength assessor: fine-tuned (stub)")
		return service.NewFineTunedAssessor(llmClient)
	default:
		logger.Info("strength assessor: prompt-based")
		return service.NewPromptBasedAssessor(llmClient, td)
	}
}
