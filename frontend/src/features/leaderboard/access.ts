import { computed, reactive } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { getLeaderboardAccess } from './api'

const state = reactive({
  userId: null as number | null,
  loaded: false,
  allowed: false
})

let inFlight: Promise<boolean> | null = null
let inFlightUserId: number | null = null
let requestSeq = 0

function currentUserId(authStore: ReturnType<typeof useAuthStore>): number | null {
  const id = authStore.user?.id
  return typeof id === 'number' && id > 0 ? id : null
}

export async function ensureLeaderboardAccessLoaded(force = false): Promise<boolean> {
  const authStore = useAuthStore()
  if (!authStore.isAuthenticated) {
    return false
  }
  if (authStore.isAdmin) {
    return true
  }
  const userId = currentUserId(authStore)
  if (userId === null) {
    return false
  }
  if (!force && state.loaded && state.userId === userId) {
    return state.allowed
  }
  if (!force && inFlight && inFlightUserId === userId) {
    return inFlight
  }

  const seq = ++requestSeq
  const promise = (async () => {
    let allowed = false
    try {
      const result = await getLeaderboardAccess()
      allowed = Boolean(result.allowed)
    } catch {
      allowed = false
    }
    if (seq !== requestSeq) {
      return false
    }
    const latest = useAuthStore()
    if (!latest.isAuthenticated || latest.isAdmin || currentUserId(latest) !== userId) {
      return false
    }
    state.userId = userId
    state.allowed = allowed
    state.loaded = true
    return allowed
  })()

  inFlight = promise
  inFlightUserId = userId
  try {
    return await promise
  } finally {
    if (inFlight === promise) {
      inFlight = null
      inFlightUserId = null
    }
  }
}

export function resetLeaderboardAccess(): void {
  requestSeq += 1
  state.userId = null
  state.loaded = false
  state.allowed = false
  inFlight = null
  inFlightUserId = null
}

export function useLeaderboardAccess() {
  const authStore = useAuthStore()
  const canViewLeaderboards = computed(() => {
    if (!authStore.isAuthenticated) {
      return false
    }
    if (authStore.isAdmin) {
      return true
    }
    const userId = currentUserId(authStore)
    if (userId === null || state.userId !== userId) {
      return false
    }
    return state.loaded && state.allowed
  })

  return {
    canViewLeaderboards,
    ensureLeaderboardAccessLoaded,
    resetLeaderboardAccess
  }
}
