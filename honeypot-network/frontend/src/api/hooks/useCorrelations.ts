import { useQuery } from '@tanstack/react-query'
import type {
  ApiResponse,
  CorrelationDetail,
  CorrelationGroup,
  PaginatedResponse,
} from '@/api/types'
import { API_ENDPOINTS, QUERY_KEYS } from '@/config'
import { apiClient, QUERY_STRATEGIES } from '@/core/api'

export const useCorrelations = (limit = 50, offset = 0) =>
  useQuery({
    queryKey: QUERY_KEYS.CORRELATIONS.LIST(limit, offset),
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<CorrelationGroup[]>>(
        API_ENDPOINTS.CORRELATIONS.LIST,
        { params: { limit, offset } }
      )
      return response.data
    },
    ...QUERY_STRATEGIES.live,
  })

export const useCorrelation = (id: number) =>
  useQuery({
    queryKey: QUERY_KEYS.CORRELATIONS.BY_ID(id),
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<CorrelationDetail>>(
        API_ENDPOINTS.CORRELATIONS.BY_ID(id)
      )
      return response.data.data
    },
    ...QUERY_STRATEGIES.live,
    enabled: Number.isFinite(id) && id > 0,
  })
