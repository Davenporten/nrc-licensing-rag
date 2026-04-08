import { useMutation } from '@tanstack/react-query'
import { submitAssessment, submitAssessmentForm } from '@/lib/api'
import type { AssessRequest, AssessResponse } from '@/lib/types'

export function useAssessmentMutation() {
  return useMutation<AssessResponse, Error, AssessRequest>({
    mutationFn: submitAssessment,
  })
}

export function useAssessmentFormMutation() {
  return useMutation<AssessResponse, Error, FormData>({
    mutationFn: submitAssessmentForm,
  })
}
