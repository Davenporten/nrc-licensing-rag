import { useQuery } from '@tanstack/react-query'
import { getJob } from '@/lib/api'
import type { Job } from '@/lib/types'

const POLL_INTERVAL = 2000 // 2 s

export function useJob(jobId: string | null) {
  return useQuery<Job>({
    queryKey: ['job', jobId],
    queryFn: () => getJob(jobId!),
    enabled: !!jobId,
    refetchInterval: (query) => {
      const status = query.state.data?.status
      if (status === 'DONE' || status === 'FAILED') return false
      return POLL_INTERVAL
    },
  })
}
