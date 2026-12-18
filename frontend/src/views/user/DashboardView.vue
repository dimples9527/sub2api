<template>
  <AppLayout>
    <div class="space-y-6">
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <section class="card relative overflow-hidden p-4 sm:p-5">
          <div class="pointer-events-none absolute -right-10 -top-10 h-32 w-32 rounded-full bg-violet-400/10 blur-2xl"></div>
          <div class="relative flex flex-wrap items-center justify-between gap-4">
            <div class="flex min-w-0 items-center gap-3.5">
              <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-violet-500 to-indigo-500 text-white shadow-sm">
                <Icon name="calendar" size="lg" />
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-sm font-semibold text-gray-900 dark:text-white">
                    {{ t('dashboard.dailyCheckIn') }}
                  </h2>
                  <span
                    v-if="checkinStatus"
                    :class="[
                      'rounded-full px-2 py-0.5 text-[11px] font-medium',
                      checkinStatus.checked_today
                        ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                        : 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
                    ]"
                  >
                    {{ t(checkinStatus.checked_today ? 'checkin.mine.checked' : 'checkin.mine.unchecked') }}
                  </span>
                </div>
                <p v-if="checkinStatus" class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-gray-500 dark:text-dark-400">
                  <span>{{ t('dashboard.checkInStreak', { days: checkinStatus.streak }) }}</span>
                  <span class="tabular-nums">{{ t('dashboard.checkInPoints', { points: checkinStatus.points_balance }) }}</span>
                </p>
                <p v-else class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('dashboard.dailyCheckInDesc') }}
                </p>
              </div>
            </div>
            <div class="flex w-full shrink-0 items-center gap-2 sm:w-auto">
              <button class="btn btn-secondary flex-1 sm:flex-none" @click="router.push('/check-in')">
                {{ t('dashboard.checkInCenter') }}
              </button>
              <button
                class="btn btn-primary flex-1 sm:flex-none"
                :disabled="checkinBusy || checkinStatus?.checked_today"
                @click="handleCheckIn"
              >
                {{
                  checkinBusy
                    ? t('checkin.mine.checking')
                    : checkinStatus?.checked_today
                      ? t('checkin.mine.checkedButton')
                      : t('checkin.mine.checkIn')
                }}
              </button>
            </div>
          </div>
        </section>
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas">
          <template #before-platform-breakdown>
            <LeaderboardPodiumPanel
              v-if="canViewLeaderboards"
              :checked-today="Boolean(checkinStatus?.checked_today)"
              :checkin-busy="checkinBusy"
              @check-in="handleCheckIn"
            />
          </template>
        </UserDashboardStats>
        <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div class="lg:col-span-2"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
          <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useAuthStore } from '@/stores/auth';
import { useAppStore } from '@/stores/app';
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage';
import { checkInNow, getCheckInStatus, type CheckInStatus } from '@/api/checkin';
import { extractApiErrorMessage } from '@/utils/apiError';
import AppLayout from '@/components/layout/AppLayout.vue';
import LoadingSpinner from '@/components/common/LoadingSpinner.vue';
import Icon from '@/components/icons/Icon.vue';
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue';
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue';
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue';
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue';
import LeaderboardPodiumPanel from '@/features/leaderboard/LeaderboardPodiumPanel.vue';
import { useLeaderboardAccess } from '@/features/leaderboard/access';
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types';
import { getMyPlatformQuotas } from '@/api/user';
import { formatDateLocalInput } from '@/utils/format';

const router = useRouter();
const { t } = useI18n();
const authStore = useAuthStore();
const appStore = useAppStore();
const { canViewLeaderboards, ensureLeaderboardAccessLoaded } = useLeaderboardAccess();
const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)
const checkinStatus = ref<CheckInStatus | null>(null)
const checkinBusy = ref(false)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatDateLocalInput(new Date())); const granularity = ref('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
const loadCharts = async () => { loadingCharts.value = true; try { const res = await Promise.all([usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }), usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })]); trendData.value = res[0].trend || []; modelStats.value = res[1].models || [] } catch (error) { console.error('Failed to load charts:', error) } finally { loadingCharts.value = false } }
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const loadPlatformQuotas = async () => { try { const data = await getMyPlatformQuotas(); platformQuotas.value = data.platform_quotas ?? [] } catch (error) { console.warn('Failed to load platform quotas:', error); platformQuotas.value = [] } }
const loadCheckinStatus = async () => { try { checkinStatus.value = await getCheckInStatus() } catch (error) { console.warn('Failed to load check-in status:', error) } }
const handleCheckIn = async () => {
  if (checkinBusy.value || checkinStatus.value?.checked_today) return
  checkinBusy.value = true
  try {
    const status = await checkInNow()
    checkinStatus.value = status
    appStore.showSuccess(t('checkin.mine.success', { points: status.points_awarded ?? 0 }))
  } catch (error) {
    const message = extractApiErrorMessage(error, t('checkin.mine.checkInFailed'))
    if (message.toLowerCase().includes('already')) {
      appStore.showSuccess(t('checkin.mine.alreadyDone'))
      await loadCheckinStatus()
    } else {
      appStore.showError(message)
    }
  } finally {
    checkinBusy.value = false
  }
}
const refreshAll = () => { loadStats(); loadCharts(); loadRecent(); loadPlatformQuotas(); loadCheckinStatus() }

onMounted(() => { refreshAll(); void ensureLeaderboardAccessLoaded() })
</script>
