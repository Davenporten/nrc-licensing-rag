// Domain types mirroring the Go backend

export type JobStatus = 'PENDING' | 'PROCESSING' | 'DONE' | 'FAILED'
export type JobType = 'analysis' | 'assessment' | 'holistic_analysis' | 'holistic_assessment' | 'deep_dive'

export interface Job {
  id: string
  type: JobType
  status: JobStatus
  created_at: string
  updated_at: string
  result_id?: string
  error?: string
  result?: AnalysisResult | StrengthAssessmentResult | HolisticAnalysisResult | HolisticStrengthResult
}

export interface JobListResponse {
  jobs: Job[]
  total: number
  limit: number
  offset: number
}

// Gap analysis

export interface AnalyzeRequest {
  srp_sections?: string[]  // omit for holistic auto-detect
  srp_hints?: string[]     // optional forced sections in holistic mode
  content: string
  depth?: 'quick' | 'standard' | 'detailed'
  title?: string
}

export interface AnalyzeResponse {
  job_id: string
  status: string
  created_at: string
}

export interface CoverageItem {
  requirement: string
  status: 'ADDRESSED' | 'PARTIAL' | 'MISSING'
  evidence?: string
}

export interface GapItem {
  requirement: string
  details: string
  severity: 'HIGH' | 'MEDIUM' | 'LOW'
}

export interface Recommendation {
  priority: number
  description: string
  reference: string
}

export interface AnalysisResult {
  id: string
  created_at: string
  overall_score: number
  coverage: CoverageItem[]
  gaps: GapItem[]
  recommendations: Recommendation[]
  sources_cited: string[]
  job_id?: string
  title?: string
}

// Holistic analysis

export interface SectionAnalysis {
  srp_section: string
  relevance_score: number
  overall_score: number
  coverage: CoverageItem[]
  gaps: GapItem[]
  recommendations: Recommendation[]
  sources_cited: string[]
}

export interface HolisticAnalysisResult {
  id: string
  created_at: string
  title?: string
  sections: SectionAnalysis[]
  job_id?: string
}

// Holistic strength assessment

export interface SectionStrengthResult {
  srp_section: string
  relevance_score: number
  strength_score: number
  quality_label: 'STRONG' | 'ADEQUATE' | 'WEAK'
  rai_risk_percent: number
  rai_risk_indicators: RAIRiskIndicator[]
  similar_rais: SimilarRAI[]
  recommendations: Recommendation[]
  metadata?: AssessmentMetadata
}

export interface HolisticStrengthResult {
  id: string
  created_at: string
  title?: string
  sections: SectionStrengthResult[]
  job_id?: string
}

// Strength assessment

export interface AssessRequest {
  srp_section?: string
  content: string
  depth?: 'quick' | 'standard' | 'detailed'
  title?: string
}

export interface AssessResponse {
  job_id: string
  status: string
  created_at: string
}

export interface RAIRiskIndicator {
  pattern: string
  risk: 'HIGH' | 'MEDIUM' | 'LOW'
  similar_rai: string
  details?: string
}

export interface SimilarRAI {
  question_id: string
  question_text: string
  similarity: number
  was_addressed: boolean
  resolution?: string
}

export interface RegulatoryCoverage {
  score: number
  requirements_cited: number
  requirements_total: number
  missing_topics: string[]
  partial_topics: string[]
}

export interface AssessmentMetadata {
  assessor?: string
  regulatory_coverage?: RegulatoryCoverage
  precedent_matches?: number
  processing_time_ms?: number
}

export interface StrengthAssessmentResult {
  id: string
  created_at: string
  srp_section: string
  strength_score: number
  quality_label: 'STRONG' | 'ADEQUATE' | 'WEAK'
  rai_risk_percent: number
  rai_risk_indicators: RAIRiskIndicator[]
  similar_rais: SimilarRAI[]
  recommendations: Recommendation[]
  metadata?: AssessmentMetadata
  job_id?: string
  title?: string
}

// Auth

export interface User {
  id: string
  email: string
  orgId: string
  roles: string[]
}
