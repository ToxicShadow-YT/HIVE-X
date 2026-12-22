import { z } from 'zod'
import { honeypotEventSchema } from './event.types'

export const correlationGroupSchema = z.object({
  id: z.number(),
  source_ip: z.string(),
  window_start: z.string(),
  window_seconds: z.number(),
  first_seen: z.string(),
  last_seen: z.string(),
  event_count: z.number(),
  services: z.array(z.string()),
  correlation_basis: z.string(),
  evidence: z.array(z.string()),
})

export const correlationDetailSchema = z.object({
  group: correlationGroupSchema,
  events: z.array(honeypotEventSchema),
})

export type CorrelationGroup = z.infer<typeof correlationGroupSchema>
export type CorrelationDetail = z.infer<typeof correlationDetailSchema>
