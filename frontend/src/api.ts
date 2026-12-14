import { ref, shallowRef, watch, computed } from 'vue'

export interface Actor { email: string; tenant_code: string; timezone: string }
export interface Course {
  id: number; title: string; enrolled_count: number; completed_count: number; eligible_count: number
}
export interface Learner { id: number; name: string; courses: string[]; completed_count: number }
export interface StudentPage extends Page<Learner> {
  summary: { learners: number; enrollments: number; completed: number }
}
export interface Enrollment {
  course_id: number; course_title: string; completed_at: string | null
  certificate_id: number | null; serial_number: string | null; certificate_status: Certificate['status'] | null
}
export interface Certificate {
  id: number; serial_number: string; learner_name: string; course_title: string
  issued_at: string; status: 'ACTIVE' | 'REVOKED'
}
export interface Detail extends Certificate { timezone: string; revoked_at: string | null }
export interface Audit {
  id: number; event: 'ISSUED' | 'REVOKED'; occurred_at: string; admin_email: string
  learner_name: string; course_title: string; certificate_id: number; serial_number: string
}
export interface Page<T> { items: T[]; page: number; page_size: number; total: number }
export interface Batch {
  summary: { issued: number; skipped: number; failed: number }
  results: {
    learner_id: number; learner_name: string; outcome: 'issued' | 'failed' | 'skipped'
    serial_number?: string; reason?: string
  }[]
}

export function query(path: string, args: Record<string, string | number>) {
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(args)) if (v !== '') params.set(k, String(v))
  return path + '?' + params
}

export async function request(path: string, actor?: Actor, options: RequestInit = {}) {
  const headers = new Headers(options.headers)
  if (actor) headers.set('X-Actor', actor.email)
  const response = await fetch('/api/v1/' + path, { ...options, headers })
  if (!response.ok) {
    const data = await response.json().catch(() => null)
    throw new Error(data?.error?.message || '请求失败，请稍后重试')
  }
  return response
}

export function errorMessage(error: unknown) {
  return error instanceof Error && !(error instanceof TypeError) ? error.message : '网络连接失败，请重试'
}

// Discard stale results on query changes, navigation and actor switches.
export function useQuery<T>(path: () => string, actor?: Actor) {
  const data = shallowRef<T>()
  const error = ref('')
  const loading = ref(true)
  const revision = ref(0)
  const reload = () => { revision.value++ }
  watch([path, revision], async ([url], _, cleanup) => {
    const abort = new AbortController()
    cleanup(() => abort.abort())
    loading.value = true
    error.value = ''
    try {
      const result = await (await request(url, actor, { signal: abort.signal })).json()
      if (!abort.signal.aborted) data.value = result
    } catch (e) {
      if (!abort.signal.aborted) error.value = errorMessage(e)
    } finally {
      if (!abort.signal.aborted) loading.value = false
    }
  }, { immediate: true })
  return { data, error, loading, reload }
}

export function usePage<T extends Page<unknown>>(actor: Actor, path: string, filters: () => Record<string,string>) {
  const page = ref(1)
  const size = ref(20)
  const params = computed(filters)
  watch([params, size], () => { page.value = 1 }, { flush: 'sync' })
  const result = useQuery<T>(() => query(path, { ...params.value, page: page.value, page_size: size.value }), actor)
  return { ...result, page, size }
}

export function localTime(utc: string, actor: Actor) {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: actor.timezone, year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).format(new Date(utc))
}
