import type {
  AnalyzeRequest, AnalyzeResponse,
  AssessRequest, AssessResponse,
  Job, JobListResponse,
  AnalysisResult, StrengthAssessmentResult,
} from './types'

const BASE_URL = import.meta.env.VITE_API_URL ?? ''

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

function getToken(): string | null {
  return localStorage.getItem('access_token')
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = getToken()
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string>),
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${BASE_URL}${path}`, { ...init, headers })
  if (!res.ok) {
    let message = `HTTP ${res.status}`
    try {
      const body = await res.json()
      message = body.error ?? message
    } catch {
      // ignore parse error
    }
    throw new ApiError(res.status, message)
  }
  return res.json() as Promise<T>
}

// --- Health ---

export function healthCheck() {
  return request<{ status: string }>('/health')
}

// --- Auth (stubs) ---

export function login(email: string, password: string) {
  return request<{ message: string; stub: boolean }>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

// --- Gap analysis ---

export function submitAnalysis(req: AnalyzeRequest): Promise<AnalyzeResponse> {
  return request<AnalyzeResponse>('/api/v1/analyze', {
    method: 'POST',
    body: JSON.stringify(req),
  })
}

export function submitAnalysisForm(form: FormData): Promise<AnalyzeResponse> {
  const token = getToken()
  const headers: Record<string, string> = {}
  if (token) headers['Authorization'] = `Bearer ${token}`
  return fetch(`${BASE_URL}/api/v1/analyze`, { method: 'POST', headers, body: form })
    .then(async res => {
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new ApiError(res.status, body.error ?? `HTTP ${res.status}`)
      }
      return res.json()
    })
}

export function getAnalysisResult(id: string): Promise<AnalysisResult> {
  return request<AnalysisResult>(`/api/v1/analysis/${id}`)
}

// --- FSAR assessment ---

export function submitAssessment(req: AssessRequest): Promise<AssessResponse> {
  return request<AssessResponse>('/api/v1/fsar/assess', {
    method: 'POST',
    body: JSON.stringify(req),
  })
}

export function submitAssessmentForm(form: FormData): Promise<AssessResponse> {
  const token = getToken()
  const headers: Record<string, string> = {}
  if (token) headers['Authorization'] = `Bearer ${token}`
  return fetch(`${BASE_URL}/api/v1/fsar/assess`, { method: 'POST', headers, body: form })
    .then(async res => {
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new ApiError(res.status, body.error ?? `HTTP ${res.status}`)
      }
      return res.json()
    })
}

export function getAssessmentResult(id: string): Promise<StrengthAssessmentResult> {
  return request<StrengthAssessmentResult>(`/api/v1/fsar/assess/${id}`)
}

// --- Deep Dive ---

export function submitDeepDive(holisticJobId: string, srpSection: string, depth = 'detailed'): Promise<AnalyzeResponse> {
  return request<AnalyzeResponse>('/api/v1/deep-dive', {
    method: 'POST',
    body: JSON.stringify({ holistic_job_id: holisticJobId, srp_section: srpSection, depth }),
  })
}

// --- Org ---

export type OrgResponse = {
  needs_org?: boolean
  id?: string
  name?: string
  plan?: string
  members?: { user_id: string; email: string; role: string }[]
}

export function getOrg(): Promise<OrgResponse> {
  return request<OrgResponse>('/api/v1/org')
}

export function createOrg(name: string): Promise<{ id: string; name: string; role: string }> {
  return request('/api/v1/org', { method: 'POST', body: JSON.stringify({ name }) })
}

export function inviteMember(email: string): Promise<{ email: string; status: string }> {
  return request('/api/v1/org/invite', { method: 'POST', body: JSON.stringify({ email }) })
}

// --- Jobs ---

export function getJob(id: string): Promise<Job> {
  return request<Job>(`/api/v1/jobs/${id}`)
}

export function listJobs(params?: { type?: string; limit?: number; offset?: number }): Promise<JobListResponse> {
  const qs = new URLSearchParams()
  if (params?.type) qs.set('type', params.type)
  if (params?.limit) qs.set('limit', String(params.limit))
  if (params?.offset) qs.set('offset', String(params.offset))
  return request<JobListResponse>(`/api/v1/jobs?${qs}`)
}
