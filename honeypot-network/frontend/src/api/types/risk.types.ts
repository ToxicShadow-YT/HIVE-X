import { z } from 'zod'

export const riskRecordSchema = z.object({
  id: z.number(),
  event_id: z.string(),
  session_id: z.string(),
  source_ip: z.string(),
  event_timestamp: z.string(),
  score: z.number(),
  severity: z.enum(['low', 'medium', 'high', 'critical']),
  reasons: z.array(z.string()),
})

export type RiskRecord = z.infer<typeof riskRecordSchema>
