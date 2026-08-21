export type CampaignState = 'draft' | 'review' | 'returned' | 'finalized' | 'withdrawn' | 'archived'

export interface DimensionSpec {
  code: string
  width: number
  height: number
  label: string
}

export interface ChannelSpec {
  channel_code: string
  display_name: string
  required_assets: string[]
  required_copy: string[]
  allowed_formats: string[]
  copy_limits: Record<string, number>
  dimensions: DimensionSpec[]
}

export interface ContentDraft {
  id: string
  campaign_id: string
  channel_code: string
  dimension_code: string
  copy_fields: Record<string, string>
  asset_bindings: Record<string, string>
  overrides: Record<string, boolean>
  revision: number
  updated_at: string
}

export interface Campaign {
  id: string
  code: string
  name: string
  description: string
  state: CampaignState
  window: { starts_at: string; ends_at: string }
  channels: ChannelSpec[]
  variants: Record<string, ContentDraft>
  template_id: string
  parent_version_id?: string
  revision: number
  updated_by: string
  updated_at: string
}

export interface Page<T> {
  items: T[]
  page: number
  page_size: number
  total_items: number
  total_pages: number
}

export interface ExportTask {
  id: string
  campaign_id: string
  campaign_revision: number
  channels: string[]
  format: string
  state: 'queued' | 'validating' | 'packaging' | 'completed' | 'failed' | 'cancelled'
  package_path?: string
  package_sha256?: string
  failure_code?: string
  updated_at: string
}

export interface DashboardMetrics {
  drafts: number
  waiting_review: number
  returned: number
  finalized: number
  export_failures: number
  expiring_assets: number
  upcoming_release: number
}

export interface APIError {
  code: string
  message: string
  field_errors: Array<{ field: string; message: string }>
  request_id: string
}
