import type { TagItem, EditorialValidationRule, EditorialPagination } from '@/types/payloads'

export type { TagItem }
export type TagValidationRules = Record<string, EditorialValidationRule[]>
export type TagPagination = EditorialPagination
