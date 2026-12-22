import { useQuery } from '@tanstack/react-query'
import type { ApiResponse, RiskRecord } from '@/api/types'
import { API_ENDPOINTS, QUERY_KEYS } from '@/config'
import { apiClient, QUERY_STRATEGIES } from '@/core/api'

export const useRiskHistory = (attackerId: number) =>
  useQuery({
    queryKey: QUERY_KEYS.ATTACKERS.RISK_HISTORY(attackerId),
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RiskRecord[]>>(
        API_ENDPOINTS.ATTACKERS.RISK_HISTORY(attackerId),
        { params: { limit: 50 } }
      )
      return response.data.data
    },
    ...QUERY_STRATEGIES.live,
    enabled: Number.isFinite(attackerId) && attackerId > 0,
  })
