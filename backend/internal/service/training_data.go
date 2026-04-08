package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ray-clinton/smc-backend/internal/domain"
)

// TrainingDataService loads and indexes historical RAI data for pattern matching
type TrainingDataService struct {
	dataPath     string
	mu           sync.RWMutex
	applications []COLApplication
	raiBySection map[string][]domain.RAIQuestion
	sectionStats map[string]*SectionStats
	loaded       bool
}

// COLApplication represents a parsed COL application from training data
type COLApplication struct {
	PlantName      string        `json:"plant_name"`
	DocketNumbers  []string      `json:"docket_numbers"`
	Applicant      string        `json:"applicant"`
	ReactorType    string        `json:"reactor_type"`
	SubmissionDate string        `json:"submission_date"`
	Status         string        `json:"status"`
	RAILetters     []RAILetter   `json:"rai_letters"`
	RAIResponses   []RAIResponse `json:"rai_responses"`
}

// RAILetter represents an RAI letter from the training data
type RAILetter struct {
	AccessionNumber string            `json:"accession_number"`
	LetterNumber    string            `json:"letter_number"`
	ERAITracking    string            `json:"erai_tracking"`
	DateIssued      string            `json:"date_issued"`
	DocketNumbers   []string          `json:"docket_numbers"`
	SRPSections     []string          `json:"srp_sections"`
	Questions       []RAIQuestionData `json:"questions"`
}

// RAIQuestionData represents a question from training data
type RAIQuestionData struct {
	QuestionID          string   `json:"question_id"`
	SRPSection          string   `json:"srp_section"`
	FSARSection         string   `json:"fsar_section"`
	QuestionText        string   `json:"question_text"`
	RegulatoryCitations []string `json:"regulatory_citations"`
}

// RAIResponse represents an RAI response from training data
type RAIResponse struct {
	AccessionNumber string   `json:"accession_number"`
	Title           string   `json:"title"`
	Date            string   `json:"date"`
	DocketNumbers   []string `json:"docket_numbers"`
}

// SectionStats contains statistics for a specific SRP section
type SectionStats struct {
	SRPSection        string
	TotalRAIs         int
	UniqueQuestions   int
	AvgResolutionDays int
	CommonPatterns    []string
}

func NewTrainingDataService(dataPath string) *TrainingDataService {
	return &TrainingDataService{
		dataPath:     dataPath,
		raiBySection: make(map[string][]domain.RAIQuestion),
		sectionStats: make(map[string]*SectionStats),
	}
}

func (s *TrainingDataService) IsLoaded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loaded
}

func (s *TrainingDataService) Load(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.loaded {
		return nil
	}

	data, err := os.ReadFile(s.dataPath)
	if err != nil {
		return fmt.Errorf("%w: %v", domain.ErrTrainingDataInvalid, err)
	}

	var app COLApplication
	if err := json.Unmarshal(data, &app); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrTrainingDataInvalid, err)
	}

	s.applications = []COLApplication{app}
	s.indexRAIs(app)
	s.computeStats()
	s.loaded = true
	return nil
}

func (s *TrainingDataService) Reload(ctx context.Context) error {
	s.mu.Lock()
	s.loaded = false
	s.raiBySection = make(map[string][]domain.RAIQuestion)
	s.sectionStats = make(map[string]*SectionStats)
	s.mu.Unlock()
	return s.Load(ctx)
}

func (s *TrainingDataService) indexRAIs(app COLApplication) {
	seen := make(map[string]bool)
	for _, letter := range app.RAILetters {
		for _, q := range letter.Questions {
			if seen[q.QuestionID] {
				continue
			}
			seen[q.QuestionID] = true
			key := normalizeSection(q.SRPSection)
			s.raiBySection[key] = append(s.raiBySection[key], domain.RAIQuestion{
				ID:           q.QuestionID,
				SRPSection:   q.SRPSection,
				QuestionText: q.QuestionText,
				Source:       app.PlantName,
				Metadata: map[string]any{
					"fsar_section":         q.FSARSection,
					"regulatory_citations": q.RegulatoryCitations,
					"letter_number":        letter.LetterNumber,
					"date_issued":          letter.DateIssued,
					"accession_number":     letter.AccessionNumber,
				},
			})
		}
	}
}

func (s *TrainingDataService) computeStats() {
	for section, questions := range s.raiBySection {
		s.sectionStats[section] = &SectionStats{
			SRPSection:      section,
			TotalRAIs:       len(questions),
			UniqueQuestions: len(questions),
			CommonPatterns:  extractCommonPatterns(questions),
		}
	}
}

func extractCommonPatterns(questions []domain.RAIQuestion) []string {
	keywords := map[string]int{
		"clarify": 0, "provide": 0, "describe": 0,
		"demonstrate": 0, "justify": 0, "analysis": 0,
		"calculation": 0, "methodology": 0, "design basis": 0, "compliance": 0,
	}
	for _, q := range questions {
		text := strings.ToLower(q.QuestionText)
		for k := range keywords {
			if strings.Contains(text, k) {
				keywords[k]++
			}
		}
	}

	type kv struct{ k string; v int }
	var sorted []kv
	for k, v := range keywords {
		if v > 0 {
			sorted = append(sorted, kv{k, v})
		}
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].v > sorted[j].v })

	var out []string
	for i, item := range sorted {
		if i >= 5 {
			break
		}
		out = append(out, item.k)
	}
	return out
}

func normalizeSection(section string) string {
	parts := strings.Split(section, ".")
	var norm []string
	for _, p := range parts {
		t := strings.TrimLeft(p, "0")
		if t == "" {
			t = "0"
		}
		norm = append(norm, t)
	}
	return strings.Join(norm, ".")
}

func (s *TrainingDataService) GetRAIsBySection(_ context.Context, section string) ([]domain.RAIQuestion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.loaded {
		return nil, domain.ErrTrainingDataInvalid
	}
	return s.raiBySection[normalizeSection(section)], nil
}

func (s *TrainingDataService) GetSectionStats(_ context.Context, section string) (*SectionStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.loaded {
		return nil, domain.ErrTrainingDataInvalid
	}
	if st := s.sectionStats[normalizeSection(section)]; st != nil {
		return st, nil
	}
	return &SectionStats{SRPSection: section}, nil
}

func (s *TrainingDataService) GetAllRAIs(_ context.Context) ([]domain.RAIQuestion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.loaded {
		return nil, domain.ErrTrainingDataInvalid
	}
	var all []domain.RAIQuestion
	for _, qs := range s.raiBySection {
		all = append(all, qs...)
	}
	return all, nil
}

func (s *TrainingDataService) GetFewShotExamples(ctx context.Context, section string, count int) ([]domain.RAIQuestion, error) {
	questions, err := s.GetRAIsBySection(ctx, section)
	if err != nil {
		return nil, err
	}
	if len(questions) <= count {
		return questions, nil
	}
	return questions[:count], nil
}

func (s *TrainingDataService) ExportForFineTuning(_ context.Context) ([]domain.TrainingDataExport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.loaded {
		return nil, domain.ErrTrainingDataInvalid
	}

	var exports []domain.TrainingDataExport
	for section, questions := range s.raiBySection {
		var label string
		switch {
		case len(questions) == 0:
			label = domain.QualityStrong
		case len(questions) <= 2:
			label = domain.QualityAdequate
		default:
			label = domain.QualityWeak
		}
		for _, q := range questions {
			exports = append(exports, domain.TrainingDataExport{
				Input:  q.QuestionText,
				Output: label,
				Metadata: map[string]any{
					"section":     section,
					"question_id": q.ID,
					"source":      q.Source,
					"type":        "rai_question",
				},
			})
		}
	}
	return exports, nil
}

func (s *TrainingDataService) GetApplicationInfo(_ context.Context) ([]map[string]any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.loaded {
		return nil, domain.ErrTrainingDataInvalid
	}

	var info []map[string]any
	for _, app := range s.applications {
		total := 0
		for _, l := range app.RAILetters {
			total += len(l.Questions)
		}
		info = append(info, map[string]any{
			"plant_name":           app.PlantName,
			"applicant":            app.Applicant,
			"reactor_type":         app.ReactorType,
			"status":               app.Status,
			"submission_date":      app.SubmissionDate,
			"total_rai_letters":    len(app.RAILetters),
			"total_rai_questions":  total,
			"loaded_at":            time.Now().Format(time.RFC3339),
		})
	}
	return info, nil
}
