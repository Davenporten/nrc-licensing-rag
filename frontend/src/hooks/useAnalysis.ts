import { useMutation } from '@tanstack/react-query'
import { submitAnalysis, submitAnalysisForm } from '@/lib/api'
import type { AnalyzeRequest, AnalyzeResponse } from '@/lib/types'

export function useAnalysisMutation() {
  return useMutation<AnalyzeResponse, Error, AnalyzeRequest>({
    mutationFn: submitAnalysis,
  })
}

export function useAnalysisFormMutation() {
  return useMutation<AnalyzeResponse, Error, FormData>({
    mutationFn: submitAnalysisForm,
  })
}
