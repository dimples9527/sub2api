<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierProviderTabs"
      active="/admin/supplier-management/providers"
      aria-label="供应商视图切换"
    />
    <section
      class="sp-provider-filter-card"
      :class="{ 'is-filter-collapsed': !mobileFiltersExpanded }"
      aria-label="供应商筛选与操作"
    >
      <!-- 手机端把整张筛选卡片折成这一行：卡片头、筛选控件、操作按钮一起收起。
           结果数必须留在这里 —— 卡片头在手机端整体隐藏，不挪过来就等于手机上再也看不到
           「筛出了多少个供应商」。桌面端这一行不显示（.sp-provider-mobile-filter-toggle 默认
           display: none），卡片头照旧，两边各自完整。 -->
      <button
        class="sp-provider-mobile-filter-toggle"
        type="button"
        data-test="supplier-provider-mobile-filter-toggle"
        :aria-expanded="mobileFiltersExpanded"
        aria-controls="supplier-provider-filter-body"
        @click="mobileFiltersExpanded = !mobileFiltersExpanded"
      >
        <span>筛选供应商</span>
        <span class="sp-provider-mobile-filter-count">{{ sortedProviders.length }} 个结果</span>
        <span class="sp-provider-mobile-filter-state">{{ mobileFiltersExpanded ? '收起' : '展开' }}</span>
        <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': mobileFiltersExpanded }" />
      </button>
      <!-- 桌面端筛选区压缩为单行：标题/说明/眉题仅保留读屏可见，结果数并入同一行。 -->
      <header class="sp-filter-card-head sr-only">
        <h2>筛选供应商</h2>
      </header>

      <div
        id="supplier-provider-filter-body"
        class="sp-provider-filter-body"
        :class="{ 'is-expanded': mobileFiltersExpanded }"
      >
        <div class="sp-provider-filter-fields">
          <div
            class="sp-provider-filter-control"
            role="group"
            aria-labelledby="supplier-provider-search-label"
          >
            <span id="supplier-provider-search-label" class="sr-only">供应商搜索</span>
            <Input v-model="search" class="w-full" placeholder="搜索供应商" @enter="loadProviders" />
          </div>
          <div class="sp-provider-quick-filters" role="group" aria-label="供应商快捷筛选">
            <button
              v-for="quickFilter in providerQuickFilters"
              :key="quickFilter.key"
              class="sp-button small ghost"
              :class="{ active: providerQuickFilter === quickFilter.key }"
              :data-test="`supplier-provider-filter-${quickFilter.key}`"
              type="button"
              @click="applyProviderQuickFilter(quickFilter.key)"
            >
              {{ quickFilter.label }}
            </button>
          </div>
          <span class="sp-filter-card-count sp-provider-filter-count" data-test="supplier-provider-filter-count">{{ sortedProviders.length }} 个结果</span>
        </div>
        <div class="sp-provider-filter-actions">
          <button class="sp-button sp-filter-action-refresh" type="button" :disabled="loading || costTrendLoading" @click="refreshProvidersView">刷新数据</button>
          <button class="sp-button sp-filter-action-recharge" type="button" @click="openAllRechargeHistory">充值记录</button>
          <button class="sp-button sp-filter-action-maintain" type="button" @click="openTypeManager">类型维护</button>
          <button class="sp-button sp-filter-action-type" type="button" @click="openCreateProviderType">新增供应商类型</button>
          <button class="sp-button primary sp-filter-action-create" type="button" @click="openCreate">新增供应商</button>
          <button
            class="sp-button sp-filter-action-cost"
            type="button"
            data-test="supplier-cost-dialog-open"
            title="查看成本对比与按供应商拆分成本"
            @click="openCostDialog"
          >成本分析</button>
        </div>
      </div>
    </section>
    <div v-if="error" class="sp-alert sp-error-line">{{ error }}</div>

    <section class="sp-panel sp-balance-summary-panel" data-test="supplier-balance-summary">
      <header class="sp-panel-head sp-balance-summary-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">◈</span>
          <div>
            <h2>余额与成本汇总</h2>
          </div>
        </div>
        <div class="sp-summary-panel-actions">
          <router-link class="sp-cost-attribution-link" to="/admin/supplier-management/cost-attribution">上游花费诊断明细 →</router-link>
        </div>
      </header>
      <div class="sp-panel-body sp-balance-summary-body">
        <div v-if="balanceSummaryLoading" class="sp-balance-summary-loading">余额汇总加载中…</div>
        <div v-else-if="balanceSummary" class="sp-balance-summary-grid" data-test="supplier-balance-summary-grid">
          <button
              class="sp-balance-summary-card balance sp-summary-card-clickable"
              type="button"
              data-test="supplier-balance-today"
              title="查看今日总余额按供应商明细"
              @click="openSummaryDetail('balance-today')"
            >
            <span class="sp-balance-summary-label">今日总余额</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.today.balance) }}</strong>
            <small class="sp-balance-summary-foot">最近统计日 {{ balanceSummary.today.date || '—' }}</small>
          </button>
          <button
              class="sp-balance-summary-card cost sp-summary-card-clickable"
              type="button"
              data-test="supplier-cost-today"
              title="查看今日总成本按供应商明细"
              @click="openSummaryDetail('cost-today')"
            >
            <span class="sp-balance-summary-label">今日总成本</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.today.local_cost) }}</strong>
            <small class="sp-balance-summary-foot">最近统计日 {{ balanceSummary.today.date || '—' }} · 本地成本（用户扣费口径，订阅套餐按实付/额度比例折算，同成本分析弹窗）</small>
          </button>
          <div
              class="sp-balance-summary-card subscription-cost"
              data-test="supplier-subscription-cost-today"
              title="仅统计订阅套餐扣费，按实付金额 ÷ 套餐额度折算后的真实成本；不含余额扣费"
            >
            <span class="sp-balance-summary-label">今日订阅真实成本</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.today.subscription_real_cost) }}</strong>
            <small class="sp-balance-summary-foot">最近统计日 {{ balanceSummary.today.date || '—' }} · 仅订阅套餐，按实付/额度比例折算</small>
          </div>
          <!-- 与「今日总成本」并列而不是替代：前者是本地用户扣费口径的成本，
               这张是上游自己记的原始成本，两者不等时说明上游口径偏差或本地定价差异。 -->
          <button
              class="sp-balance-summary-card upstream-cost sp-summary-card-clickable"
              type="button"
              data-test="supplier-cost-upstream-today"
              title="查看今日上游总成本按供应商明细"
              @click="openSummaryDetail('upstream-today')"
            >
            <span class="sp-balance-summary-label">今日上游总成本</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.today.upstream_cost) }}</strong>
            <small class="sp-balance-summary-foot">最近统计日 {{ balanceSummary.today.date || '—' }} · 上游原始上报，缺失回退生效成本</small>
          </button>
          <!-- 今日收益与账号成本页同一口径：本地成本（用户扣费）− 上游成本，正数为盈利、负数为倒亏。 -->
          <button
              class="sp-balance-summary-card profit sp-summary-card-clickable"
              :class="{ 'is-profit': todayProfit > 0, 'is-loss': todayProfit < 0 }"
              type="button"
              data-test="supplier-profit-today"
              title="查看今日收益按供应商明细"
              @click="openSummaryDetail('profit-today')"
            >
            <span class="sp-balance-summary-label">今日收益</span>
            <strong class="sp-balance-summary-value">{{ signedCurrency(todayProfit) }}</strong>
            <small class="sp-balance-summary-foot">最近统计日 {{ balanceSummary.today.date || '—' }} · 本地成本 − 上游总成本</small>
          </button>
          <button
              class="sp-balance-summary-card history-balance sp-summary-card-clickable"
              type="button"
              data-test="supplier-balance-previous"
              title="查看历史总余额明细"
              @click="openSummaryDetail('balance-previous')"
            >
            <span class="sp-balance-summary-label">历史总余额</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.previous?.balance) }}</strong>
            <small class="sp-balance-summary-foot">上一统计日 {{ balanceSummary.previous?.date || '暂无' }}（与今日对比）</small>
          </button>
          <button
              class="sp-balance-summary-card history-cost sp-summary-card-clickable"
              type="button"
              data-test="supplier-cost-history"
              title="查看历史总成本按供应商明细"
              @click="openSummaryDetail('cost-previous')"
            >
            <span class="sp-balance-summary-label">历史总成本</span>
            <strong class="sp-balance-summary-value">{{ currency(balanceSummary.previous?.local_cost) }}</strong>
            <small class="sp-balance-summary-foot">上一统计日 {{ balanceSummary.previous?.date || '暂无' }}（与今日对比） · 自 {{ balanceSummary.history.first_date || '—' }} 起累计 {{ currency(balanceSummary.history.total_cost) }}</small>
          </button>
          <div
            v-if="!costAttributionLoading && costAttributionSummary"
            class="sp-attribution-summary-contents"
            data-test="supplier-attribution-summary-grid"
          >
            <button
              class="sp-balance-summary-card attribution-upstream sp-summary-card-clickable"
              type="button"
              data-test="supplier-attribution-upstream"
              title="查看上游成本合计明细"
              @click="openSummaryDetail('attribution-upstream')"
            >
              <span class="sp-balance-summary-label">上游成本合计</span>
              <strong class="sp-balance-summary-value">{{ currency(costAttributionSummary.upstream_cost) }}</strong>
              <small class="sp-balance-summary-foot">{{ costAttributionSummary.total_accounts }} 个有上游扣费账号</small>
            </button>
            <button
              class="sp-balance-summary-card attribution-expected sp-summary-card-clickable"
              type="button"
              data-test="supplier-attribution-expected"
              title="查看用量折算成本明细"
              @click="openSummaryDetail('attribution-expected')"
            >
              <span class="sp-balance-summary-label">用量折算成本</span>
              <strong class="sp-balance-summary-value">{{ currency(costAttributionSummary.expected_cost) }}</strong>
              <small class="sp-balance-summary-foot">本地用量 × 上游账号倍率</small>
            </button>
            <button
              class="sp-balance-summary-card attribution-extra sp-summary-card-clickable"
              type="button"
              data-test="supplier-attribution-extra"
              title="查看额外花费合计明细"
              @click="openSummaryDetail('attribution-extra')"
            >
              <span class="sp-balance-summary-label">额外花费合计</span>
              <strong class="sp-balance-summary-value">{{ currency(costAttributionSummary.extra_cost) }}</strong>
              <small class="sp-balance-summary-foot">正差额账号 {{ costAttributionSummary.abnormal_account_count }} 个</small>
            </button>
            <button
              class="sp-balance-summary-card attribution-health sp-summary-card-clickable"
              type="button"
              data-test="supplier-attribution-health"
              title="查看健康守护测试明细"
              @click="openSummaryDetail('attribution-health')"
            >
              <span class="sp-balance-summary-label">健康守护测试</span>
              <strong class="sp-balance-summary-value">{{ formatSummaryCount(costAttributionSummary.health_test_count) }} 次</strong>
              <small class="sp-balance-summary-foot">当日账号守护测试调用</small>
            </button>
            <button
              class="sp-balance-summary-card attribution-idle sp-summary-card-clickable"
              type="button"
              data-test="supplier-attribution-idle"
              title="查看无本地用量账号明细"
              @click="openSummaryDetail('attribution-idle')"
            >
              <span class="sp-balance-summary-label">无本地用量账号</span>
              <strong class="sp-balance-summary-value">{{ costAttributionSummary.idle_account_count }} 个</strong>
              <small class="sp-balance-summary-foot">有上游成本但无用户请求</small>
            </button>
          </div>
        </div>
        <div v-else class="sp-balance-summary-loading">暂无每日同步快照数据，待供应商同步任务写入后展示</div>
      </div>
    </section>

    <section class="sp-grid-2">
      <div class="sp-panel">
        <header class="sp-panel-head sp-provider-list-head">
          <div class="sp-panel-title">
            <span class="sp-section-index">01</span>
            <div>
              <h2>供应商运行列表</h2>
              <span>默认按余额从少到多排序</span>
            </div>
          </div>
    <section class="sp-metric-grid sp-metric-grid-inline" aria-label="供应商指标筛选">
      <article
        v-for="metric in metrics"
        :key="metric.key"
        class="sp-metric-card"
        :class="[`sp-${metric.tone}`, { selected: filter === metric.key }]"
        role="button"
        tabindex="0"
        :aria-pressed="filter === metric.key"
        :data-test="`supplier-provider-metric-${metric.key}`"
        :title="metric.foot"
        @click="toggleMetricFilter(metric.key)"
        @keydown.enter.prevent="toggleMetricFilter(metric.key)"
        @keydown.space.prevent="toggleMetricFilter(metric.key)"
      >
        <div class="sp-metric-label">{{ metric.label }}</div>
        <div class="sp-metric-value">{{ metric.value }}</div>
        <div class="sp-metric-foot">{{ metric.foot }}</div>
      </article>
    </section>

          <!-- 手机端列表渲染成卡片、没有表头可点，排序只能靠这一组控件；
               桌面端隐藏它，继续点表头，两处不重复。 -->
          <div class="sp-provider-mobile-sort" data-test="supplier-provider-mobile-sort">
            <Select
              :model-value="providerSortKey"
              class="sp-provider-mobile-sort-field"
              :options="providerSortOptions"
              :searchable="false"
              aria-label="排序字段"
              @update:model-value="handleProviderMobileSortKeyChange"
            />
            <button
              class="sp-button sp-provider-mobile-sort-order"
              type="button"
              data-test="supplier-provider-mobile-sort-order"
              :disabled="!providerSortKey"
              :aria-label="providerSortOrder === 'asc' ? '当前升序，切换为降序' : '当前降序，切换为升序'"
              @click="handleProviderSort(providerSortKey, providerSortOrder === 'asc' ? 'desc' : 'asc')"
            >
              {{ providerSortOrder === 'asc' ? '升序 ↑' : '降序 ↓' }}
            </button>
          </div>
        </header>

        <!-- 真正的排序由页面 sortedProviders 做（server-side-sort 下 DataTable 不排序）；
             这里传 default-sort-key 只为让表头指示器与页面初值一致 —— 不传的话页面按余额升序
             而表头不亮，且第一次点「余额可用」会被当成新列而给出 asc，表现为「点了没反应」。 -->
        <DataTable
          :columns="providerColumns"
          :data="sortedProviders"
          :loading="loading"
          row-key="id"
          server-side-sort
          default-sort-key="current_balance"
          clickable-rows
          @sort="handleProviderSort"
          @row-click="selectProviderForDetail"
        >
          <template #cell-name="{ row: provider }">
            <div class="sp-provider-name-line">
              <button
                class="sp-provider-home-button"
                type="button"
                :disabled="!provider.base_url?.trim()"
                :title="`打开${provider.name}主页`"
                :aria-label="`打开${provider.name}主页`"
                :data-test="`supplier-provider-home-${provider.id}`"
                @click.stop="openProviderHomepage(provider)"
              >
                <Icon name="home" size="sm" />
              </button>
              <div
                class="sp-entity sp-provider-name"
                :class="providerNameTypeClass(provider.provider_type)"
                :style="providerNameTypeStyle(provider.provider_type)"
              >{{ provider.name }}</div>
            </div>
            <div class="sp-sub">{{ provider.code }} · {{ provider.provider_type }} · {{ provider.base_url }}</div>
          </template>
          <template #cell-status="{ row: provider }">
            <!-- data-provider-enabled 是「未启用整行灰化」的样式钩子：DataTable 属通用组件且不消费
                 rowClass，页面层只能靠行内状态标记反选整行，不要删除或改名。 -->
            <div class="sp-provider-status-toggle" :data-provider-enabled="provider.enabled ? '1' : '0'">
              <Toggle
                :model-value="provider.enabled"
                :disabled="updatingProviderIDs.has(provider.id)"
                :aria-label="`${provider.name}运行状态：${provider.enabled ? '已启用' : '已停用'}`"
                :data-test="`supplier-provider-enabled-${provider.id}`"
                @click.stop
                @update:model-value="updateProviderEnabled(provider, $event)"
              />
              <span class="sp-status" :class="statusTone(provider)" :title="statusReasonText(provider) || undefined">{{ statusText(provider) }}</span>
            </div>
          </template>
          <template #cell-account_counts="{ row: provider }">
            <span class="sp-num">{{ provider.valid_account_count }} / {{ provider.schedulable_account_count }}</span>
          </template>
          <template #cell-today_cost="{ row: provider }">
            <span class="sp-provider-today-cost">{{ currency(provider.today_cost) }}</span>
          </template>
          <template #cell-current_balance="{ row: provider }">
            <span :class="isBalanceWarning(provider) ? 'sp-provider-balance-warning' : 'sp-provider-balance-normal'">
              {{ balanceText(provider) }}
            </span>
          </template>
          <template #cell-last_sync_at="{ row: provider }">
            <span :title="provider.sync_status === 'failed' ? (failureDetail(provider) || provider.sync_message || undefined) : undefined">{{ syncText(provider) }}</span>
          </template>
          <template #cell-actions="{ row: provider }">
            <div class="sp-inline sp-provider-row-actions" @click.stop>
              <button
                v-if="supportsAuthActions(provider)"
                class="sp-button small"
                type="button"
                :data-test="`supplier-provider-refresh-token-${provider.id}`"
                :disabled="!provider.enabled || isRefreshingToken(provider)"
                @click="refreshProviderToken(provider)"
              >{{ isRefreshingToken(provider) ? newAPIAuthActionLoadingLabel(provider) : newAPIAuthActionLabel(provider) }}</button>
              <button class="sp-button small" type="button" @click="openEdit(provider)">编辑</button>
              <button
                class="sp-button small"
                type="button"
                :data-test="`supplier-provider-sync-all-${provider.id}`"
                :disabled="!provider.enabled || isProviderSyncing(provider)"
                :title="provider.enabled ? '同步全部数据' : supplierProviderDisabledSyncMessage"
                @click="syncProviderData(provider, 'all')"
              >{{ isProviderSyncing(provider) ? '同步中' : '同步全部' }}</button>
              <!-- 低频操作收进「更多」下拉：充值记录、登录记录、设为默认、删除。 -->
              <button
                class="sp-button small ghost sp-provider-more"
                type="button"
                title="更多操作"
                :aria-expanded="providerActionMenu.open && providerActionMenu.provider?.id === provider.id"
                :data-test="`supplier-provider-more-${provider.id}`"
                @click="openProviderActionMenu(provider, $event)"
              >
                <Icon name="more" size="sm" />
                <span>更多</span>
              </button>
            </div>
          </template>
          <template #empty>
            没有符合条件的供应商
          </template>
        </DataTable>
      </div>

            <aside class="sp-panel sp-session-panel" data-test="supplier-upstream-session-panel">
        <header class="sp-panel-head">
          <div class="sp-panel-title">
            <span class="sp-section-index">02</span>
            <div>
              <h2>上游登录会话</h2>
              <span>共 {{ upstreamSessionProviders.length }} 个 New API 供应商</span>
            </div>
          </div>
          <div class="sp-session-head-right">
            <span class="sp-status" :class="upstreamSessionTone" data-test="supplier-upstream-session-tone">{{ upstreamSessionLabel }}</span>
            <button
              class="sp-button small"
              type="button"
              data-test="supplier-upstream-session-refresh"
              :disabled="upstreamSessionLoading"
              @click="loadUpstreamSessions"
            >{{ upstreamSessionLoading ? '检查中' : '重新检查' }}</button>
          </div>
        </header>
        <div class="sp-panel-body sp-session-body">
          <div class="sp-session-threshold" data-test="supplier-upstream-session-threshold">
            <span>会话数超过</span>
            <Input
              v-model="upstreamSessionThresholdDraft"
              type="number"
              class="sp-session-threshold-input"
              data-test="supplier-upstream-session-threshold-input"
              aria-label="上游登录会话提醒阈值"
              @keyup.enter="saveUpstreamSessionThreshold"
            />
            <span>个时提醒</span>
            <button
              class="sp-button small"
              type="button"
              :disabled="upstreamSessionThresholdSaving"
              data-test="supplier-upstream-session-threshold-save"
              @click="saveUpstreamSessionThreshold"
            >{{ upstreamSessionThresholdSaving ? '保存中' : '保存' }}</button>
          </div>
          <!-- 正常状态不再重复展示状态卡（表头徽章已表达）；仅异常/无法检查时显示精简提示。 -->
          <div
            v-if="upstreamSessionTone !== 'good'"
            class="sp-session-summary"
            :class="upstreamSessionTone"
            data-test="supplier-upstream-session-summary"
          >
            <strong>{{ upstreamSessionLabel }}</strong>
            <p>{{ upstreamSessionMessage }}</p>
          </div>

          <div v-if="upstreamSessionLoading && !upstreamSessionEntries.length" class="sp-session-empty">正在读取上游登录会话…</div>
          <div v-else-if="!upstreamSessionEntries.length" class="sp-session-empty">当前没有 New API 类型供应商，无需检查上游会话。</div>
          <ul v-else class="sp-session-list">
            <li
              v-for="entry in upstreamSessionEntries"
              :key="entry.providerId"
              class="sp-session-item"
              :class="upstreamSessionItemTone(entry)"
              :data-test="`supplier-upstream-session-item-${entry.providerId}`"
            >
              <div class="sp-session-item-main">
                <strong>{{ entry.providerName }}</strong>
                <small>{{ upstreamSessionItemDetail(entry) }}</small>
              </div>
              <div class="sp-session-item-actions">
                <span class="sp-session-count" :class="upstreamSessionItemTone(entry)">{{ upstreamSessionItemValue(entry) }}</span>
                <button
                  v-if="entry.supported && !entry.error"
                  class="sp-button small ghost"
                  type="button"
                  :data-test="`supplier-upstream-session-detail-${entry.providerId}`"
                  title="查看该供应商上游的登录会话明细"
                  @click="openUpstreamSessionDetail(entry)"
                >明细</button>
                <button
                  v-if="entry.supported && entry.credentialAvailable && !entry.error && entry.count > 1"
                  class="sp-button small danger-ghost"
                  type="button"
                  :data-test="`supplier-upstream-session-revoke-${entry.providerId}`"
                  :disabled="revokingProviderIDs.has(entry.providerId)"
                  @click="revokeProviderUpstreamSessions(entry)"
                >{{ revokingProviderIDs.has(entry.providerId) ? '清理中' : '清理' }}</button>
              </div>
            </li>
          </ul>
        </div>
      </aside>
    </section>

    <SupplierDrawer
      :show="Boolean(selectedProvider)"
      :title="selectedProvider?.name || ''"
      eyebrow="PROVIDER DETAIL"
      @close="selectedProvider = null"
    >
      <template v-if="selectedProvider">
        <div class="sp-alert">{{ selectedProvider.name }} 当前运行统计来自独立供应商数据表，后续同步任务写入后会自动更新。</div>
        <div class="sp-detail-grid">
          <div class="sp-detail-cell"><span>供应商编码</span><b>{{ selectedProvider.code }}</b></div>
          <div class="sp-detail-cell"><span>供应商类型</span><b>{{ selectedProvider.provider_type }}</b></div>
          <div class="sp-detail-cell"><span>有效 / 可调度账号</span><b>{{ selectedProvider.valid_account_count }} / {{ selectedProvider.schedulable_account_count }}</b></div>
          <div class="sp-detail-cell"><span>成功率</span><b>{{ percent(selectedProvider.success_rate) }}</b></div>
          <div class="sp-detail-cell"><span>今日成本</span><b>{{ currency(selectedProvider.today_cost) }}</b></div>
          <div class="sp-detail-cell"><span>当前余额</span><b>{{ currency(selectedProvider.current_balance) }}</b></div>
          <div class="sp-detail-cell"><span>预计可用</span><b :class="{ 'sp-up': isLowBalance(selectedProvider) }">{{ balanceText(selectedProvider) }}</b></div>
          <div class="sp-detail-cell"><span>最近同步</span><b>{{ syncText(selectedProvider) }}</b></div>
        </div>
        <div
          v-if="selectedProvider.disabled_reason || selectedProvider.reauth_required || (selectedProvider.sync_status === 'failed' && selectedProvider.sync_message)"
          class="sp-alert"
          data-test="supplier-provider-detail-reason"
        >
          <div v-if="selectedProvider.disabled_reason">停用原因：{{ autoDisableDetail(selectedProvider) || selectedProvider.disabled_reason }}</div>
          <div v-if="selectedProvider.reauth_required" data-test="supplier-provider-detail-reauth">
            需重新登录：{{ reauthReasonText(selectedProvider) }}
          </div>
          <div
            v-if="selectedProvider.sync_status === 'failed' && selectedProvider.sync_message && (!selectedProvider.disabled_reason || syncFailureDetail(selectedProvider) !== autoDisableDetail(selectedProvider))"
          >最近同步失败原因：{{ syncFailureDetail(selectedProvider) || selectedProvider.sync_message }}</div>
        </div>
        <div class="sp-drawer-actions">
          <button class="sp-button primary" type="button" @click="openEdit(selectedProvider)">编辑配置</button>
          <button class="sp-button" type="button" @click="openProviderRechargeHistory(selectedProvider)">充值记录</button>
          <button class="sp-button" type="button" @click="openAuthHistory(selectedProvider)">登录与 Token</button>
          <button
            v-if="supportsAuthActions(selectedProvider)"
            class="sp-button"
            type="button"
            data-test="supplier-provider-detail-refresh-token"
            :disabled="!selectedProvider.enabled || isRefreshingToken(selectedProvider)"
            @click="refreshProviderToken(selectedProvider)"
          >{{ isRefreshingToken(selectedProvider) ? newAPIAuthActionLoadingLabel(selectedProvider) : newAPIAuthActionLabel(selectedProvider) }}</button>
          <button class="sp-button primary" type="button" :disabled="!selectedProvider.enabled || isProviderSyncing(selectedProvider)" :title="selectedProvider.enabled ? '同步全部数据' : supplierProviderDisabledSyncMessage" @click="syncProviderData(selectedProvider, 'all')">同步全部</button>
          <button class="sp-button" type="button" :disabled="!selectedProvider.enabled || isProviderSyncing(selectedProvider)" :title="selectedProvider.enabled ? '同步 API Key' : supplierProviderDisabledSyncMessage" @click="syncProviderData(selectedProvider, 'accounts')">同步 API Key</button>
          <button class="sp-button" type="button" :disabled="!selectedProvider.enabled || isProviderSyncing(selectedProvider)" :title="selectedProvider.enabled ? '同步分组' : supplierProviderDisabledSyncMessage" @click="syncProviderData(selectedProvider, 'groups')">同步分组</button>
          <button class="sp-button" type="button" :disabled="!selectedProvider.enabled || isProviderSyncing(selectedProvider)" :title="selectedProvider.enabled ? '刷新余额' : supplierProviderDisabledSyncMessage" @click="syncProviderData(selectedProvider, 'balance')">刷新余额</button>
          <button class="sp-button" type="button" :disabled="!selectedProvider.enabled || isProviderSyncing(selectedProvider)" :title="selectedProvider.enabled ? '刷新成本' : supplierProviderDisabledSyncMessage" @click="syncProviderData(selectedProvider, 'cost')">刷新成本</button>
          <button class="sp-button" type="button" :disabled="isTesting(selectedProvider, 'accounts')" @click="testProviderEndpointData(selectedProvider, 'accounts')">{{ isTesting(selectedProvider, 'accounts') ? '测试中' : '测试 API Key' }}</button>
          <button class="sp-button" type="button" :disabled="isTesting(selectedProvider, 'groups')" @click="testProviderEndpointData(selectedProvider, 'groups')">{{ isTesting(selectedProvider, 'groups') ? '测试中' : '测试分组' }}</button>
          <button class="sp-button" type="button" :disabled="isTesting(selectedProvider, 'balance')" @click="testProviderEndpointData(selectedProvider, 'balance')">{{ isTesting(selectedProvider, 'balance') ? '测试中' : '测试余额' }}</button>
          <button class="sp-button" type="button" :disabled="isTesting(selectedProvider, 'cost')" @click="testProviderEndpointData(selectedProvider, 'cost')">{{ isTesting(selectedProvider, 'cost') ? '测试中' : '测试成本' }}</button>
          <button class="sp-button" type="button" :disabled="isTesting(selectedProvider, 'monitor')" @click="testProviderEndpointData(selectedProvider, 'monitor')">{{ isTesting(selectedProvider, 'monitor') ? '测试中' : '测试监控' }}</button>
          <button class="sp-button" type="button" :disabled="selectedProvider.is_default" @click="makeDefault(selectedProvider)">设为默认</button>
        </div>
        <section v-if="syncProgressEntries(selectedProvider).length > 0" class="sp-sync-progress" data-test="supplier-sync-progress">
          <div class="sp-sync-progress-heading">
            <div>
              <span class="sp-sync-progress-kicker">实时同步诊断</span>
              <h4>同步进度</h4>
            </div>
            <span class="sp-sync-progress-note">关闭抽屉后仍会保留本次记录</span>
          </div>
          <article
            v-for="progress in syncProgressEntries(selectedProvider)"
            :key="`${progress.scope}`"
            class="sp-sync-progress-card"
            :data-test="`supplier-sync-progress-${progress.scope}`"
          >
            <header class="sp-sync-progress-card-head">
              <div>
                <strong>{{ scopeLabel(progress.scope) }}同步</strong>
                <span>{{ syncProgressStatusDetail(progress) }}</span>
              </div>
              <span class="sp-sync-progress-status" :class="syncProgressStatusClass(progress)">{{ syncProgressStatusLabel(progress) }}</span>
            </header>
            <div v-if="progress.events.length === 0" class="sp-sync-progress-empty">正在建立实时进度连接…</div>
            <ol v-else class="sp-sync-progress-list">
              <li
                v-for="event in syncProgressSteps(progress.events)"
                :key="`${progress.scope}:${event.stage}`"
                class="sp-sync-progress-item"
                :class="syncProgressEventClass(event)"
              >
                <span class="sp-sync-progress-icon" aria-hidden="true">{{ syncProgressEventGlyph(event) }}</span>
                <span class="sp-sync-progress-stage">{{ syncStageLabel(event.stage) }}</span>
                <span class="sp-sync-progress-message">{{ event.message }}</span>
              </li>
            </ol>
          </article>
        </section>
        <div class="sp-timeline">
          <h4>接口配置</h4>
          <div class="sp-event"><b>基础地址</b><p>{{ selectedProvider.base_url }}</p></div>
          <div class="sp-event"><b>登录接口</b><p>{{ selectedProvider.login_url || '未配置' }}</p></div>
          <div class="sp-event"><b>API Key 接口</b><p>{{ selectedProvider.api_keys_url || '未配置' }}</p></div>
          <div class="sp-event"><b>同步状态</b><p>{{ syncFailureDetail(selectedProvider) || selectedProvider.sync_message || syncText(selectedProvider) }}</p></div>
        </div>
      </template>
    </SupplierDrawer>

    <BaseDialog
      :show="costDialogVisible"
      title="成本分析"
      width="full"
      @close="closeCostDialog"
    >
      <section class="sp-panel sp-cost-trend-panel sp-cost-dialog supplier-management-page" data-test="supplier-cost-trend">
        <header class="sp-panel-head">
          <div class="sp-cost-trend-head-left" data-test="supplier-cost-trend-head-left">
            <div class="sp-health-date-range-control" data-test="supplier-cost-controls">
              <span class="sp-health-control-label">日期范围</span>
              <div class="sp-health-date-range" data-test="supplier-cost-date-range">
                <DateRangePicker
                  v-model:start-date="costTrendStartDate"
                  v-model:end-date="costTrendEndDate"
                  @change="onCostTrendDateRangeChange"
                />
              </div>
            </div>
            <div class="sp-panel-title">
              <div>
                <h2>成本对比</h2>
                <span>{{ costTrendRangeLabel }} · {{ costTrendScopeLabel }} · 上游成本 / 计算成本 / 本地成本</span>
              </div>
            </div>
          </div>
          <div class="sp-cost-trend-head-actions">
            <div class="sp-single-day-fetch" data-test="supplier-cost-single-day-fetch">
              <Input
                v-model="costSingleDay"
                type="date"
                class="input sp-single-day-input"
                aria-label="获取指定日期成本"
                title="获取指定供应商在指定日期的成本"
              />
              <button
                class="sp-button small"
                type="button"
                :disabled="costSingleDayLoading || costTrendProviderId === ''"
                data-test="supplier-cost-single-day"
                title="获取指定供应商指定日期的成本并刷新曲线"
                @click="fetchSingleDayCost"
              >{{ costSingleDayLoading ? '获取中…' : '获取指定日期成本' }}</button>
            </div>
            <button
              class="sp-button small ghost"
              type="button"
              :disabled="costTrendLoading"
              data-test="supplier-cost-refresh"
              title="按当前时间范围向上游回补成本并刷新曲线（NewAPI 支持历史，Sub2API 仅当天）"
              @click="refreshCostTrends"
            >{{ costTrendLoading ? '回补中…' : '重新获取' }}</button>
          </div>
        </header>
        <div class="sp-panel-body sp-cost-trend-body" data-test="supplier-cost-trend-body">
          <div class="sp-health-chart-controls">
            <div class="sp-health-provider-filter w-full sm:w-44">
              <Select
                v-model="costTrendProviderId"
                class="w-full"
                :options="costTrendProviderOptions"
                aria-label="成本对比供应商"
                data-test="supplier-cost-provider"
                @update:model-value="onCostTrendProviderChange"
              />
            </div>
            <div class="sp-cost-threshold-control" data-test="supplier-cost-deviation-control">
              <span class="sp-health-control-label">偏差阈值</span>
              <div class="sp-cost-threshold-editor">
                <Input
                  :model-value="deviationThresholdPercent"
                  class="sp-cost-threshold-input"
                  type="number"
                  aria-label="成本偏差阈值"
                  data-test="supplier-cost-deviation-threshold"
                  @update:model-value="onDeviationThresholdInput"
                />
                <span class="sp-cost-threshold-unit">%</span>
              </div>
              <button
                class="sp-button small primary"
                type="button"
                data-test="supplier-cost-deviation-save"
                :disabled="deviationThresholdSaveLoading || !deviationThresholdDirty"
                @click="saveCostDeviationThreshold"
              >{{ deviationThresholdSaveLoading ? '保存中…' : '保存' }}</button>
              <span class="sp-cost-threshold-current" data-test="supplier-cost-deviation-current" aria-live="polite">
                当前配置：<strong>{{ formatDeviationThresholdPercent(savedDeviationThresholdPercent) }}%</strong>
              </span>
            </div>
          </div>

          <div class="sp-health-chart-meta">
            <div class="sp-health-chart-legend">
              <span class="sp-health-legend-item upstream"><i></i>上游成本</span>
              <span class="sp-health-legend-item calculated"><i></i>计算成本</span>
              <span class="sp-health-legend-item local"><i></i>本地成本</span>
              <span class="sp-health-legend-item effective"><i></i>生效成本</span>
            </div>
            <div class="sp-health-chart-totals">
              <span>上游合计 <b>{{ currency(costTrendTotals.upstream) }}</b></span>
              <span>计算合计 <b>{{ currency(costTrendTotals.calculated) }}</b></span>
              <span>本地合计 <b>{{ currency(costTrendTotals.local) }}</b></span>
              <span>生效合计 <b>{{ currency(costTrendTotals.effective) }}</b></span>
              <span
                v-if="costTrendChartData"
                class="sp-deviation-summary"
                :class="costTrendDeviationCount ? 'warn' : 'ok'"
                data-test="supplier-cost-deviation-summary"
              >{{ deviationSummaryLabel }}</span>
            </div>
          </div>
          <div class="sp-health-chart-canvas sp-cost-trend-canvas">
            <Line
              v-if="costTrendChartData"
              :data="costTrendChartData"
              :options="costTrendChartOptions"
            />
            <div v-else-if="costTrendLoading" class="sp-health-chart-empty">成本曲线加载中…</div>
            <div v-else class="sp-health-chart-empty">暂无按天成本数据，可调整时间范围或供应商后点「重新获取」向上游回补</div>
          </div>
          <div v-if="costTrendWarnings.length" class="sp-cost-warnings" data-test="supplier-cost-warnings">
            <div v-for="warn in costTrendWarnings" :key="warn.date" class="sp-cost-warning-item" data-test="supplier-cost-warning-item">
              <span class="sp-cost-warning-date">{{ formatCostTrendLabel(warn.date) }}</span>
              <span>{{ warn.warning }}</span>
            </div>
          </div>
        </div>
      </section>

      <section class="sp-panel sp-cost-breakdown-panel sp-cost-dialog supplier-management-page" data-test="supplier-cost-breakdown-panel">
        <header class="sp-panel-head">
          <div class="sp-cost-breakdown-head-left" data-test="supplier-cost-breakdown-head-left">
            <div class="sp-health-date-range-control" data-test="supplier-cost-breakdown-controls">
              <span class="sp-health-control-label">日期范围</span>
              <div class="sp-health-date-range" data-test="supplier-cost-breakdown-date-range">
                <DateRangePicker
                  v-model:start-date="costBreakdownStartDate"
                  v-model:end-date="costBreakdownEndDate"
                  @change="onCostBreakdownDateRangeChange"
                />
              </div>
            </div>
            <div class="sp-panel-title">
              <div>
                <h2>按供应商拆分成本</h2>
                <span>{{ costBreakdownRangeLabel }} · 每个供应商并排比较上游成本、计算成本、本地成本和生效成本</span>
              </div>
            </div>
          </div>
          <span class="sp-cost-breakdown-count">供应商 <b>{{ costBreakdown.length }}</b> 个</span>
        </header>
        <div class="sp-panel-body sp-cost-breakdown-body" data-test="supplier-cost-breakdown">
          <div class="sp-health-chart-meta">
            <div class="sp-health-chart-legend">
              <span class="sp-health-legend-item upstream"><i></i>上游成本</span>
              <span class="sp-health-legend-item calculated"><i></i>计算成本</span>
              <span class="sp-health-legend-item local"><i></i>本地成本</span>
              <span class="sp-health-legend-item effective"><i></i>生效成本</span>
            </div>
          </div>
          <div class="sp-health-breakdown-chart" data-test="supplier-cost-breakdown-chart-container">
            <Bar
              v-if="costBreakdownChartData"
              :data="costBreakdownChartData"
              :options="costBreakdownChartOptions"
              data-test="supplier-cost-breakdown-chart"
            />
            <div v-else-if="costBreakdownLoading" class="sp-health-chart-empty">供应商成本加载中…</div>
            <div v-else class="sp-health-chart-empty">暂无供应商成本数据，可调整时间范围后重试</div>
          </div>
          <div v-if="costBreakdownWarnings.length" class="sp-cost-warnings" data-test="supplier-cost-breakdown-warnings">
            <div v-for="item in costBreakdownWarnings" :key="item.provider_id" class="sp-cost-warning-item" data-test="supplier-cost-breakdown-warning-item">
              <span class="sp-cost-warning-date">{{ item.provider_name }}</span>
              <span>{{ item.cost_warning }}</span>
            </div>
          </div>
        </div>
      </section>
    </BaseDialog>

    <BaseDialog
      :show="authDialogVisible"
      :title="authProvider ? `${authProvider.name} · 登录与 Token` : '登录与 Token'"
      width="wide"
      @close="closeAuthHistory"
    >
      <div v-if="authLoading && !authStatus" class="sp-alert">正在读取认证缓存与历史记录…</div>
      <template v-else-if="authStatus">
        <div class="sp-auth-dialog sp-auth-panel">
          <div class="sp-auth-kpi-grid" role="group" aria-label="认证状态摘要">
            <article class="sp-auth-kpi tone-blue">
              <div class="sp-auth-kpi-top">
                <span>登录总次数</span>
                <i class="sp-auth-signal" aria-hidden="true"></i>
              </div>
              <b>{{ authStatus.summary.login_count }}</b>
              <small>累计认证尝试</small>
            </article>
            <article class="sp-auth-kpi" :class="authLoginToneClass(authStatus.summary)">
              <div class="sp-auth-kpi-top">
                <span>成功 / 失败</span>
                <i class="sp-auth-signal" aria-hidden="true"></i>
              </div>
              <b>{{ authStatus.summary.login_success_count }} / {{ authStatus.summary.login_failure_count }}</b>
              <small>成功率 {{ authRateText(authStatus.summary.login_success_count, authStatus.summary.login_count) }}</small>
            </article>
            <article class="sp-auth-kpi" :class="authRefreshToneClass(authStatus.summary)">
              <div class="sp-auth-kpi-top">
                <span>Token 刷新</span>
                <i class="sp-auth-signal" aria-hidden="true"></i>
              </div>
              <b>{{ authStatus.summary.refresh_success_count }} / {{ authStatus.summary.refresh_failure_count }}</b>
              <small>共 {{ authStatus.summary.refresh_count }} 次 · 成功率 {{ authRateText(authStatus.summary.refresh_success_count, authStatus.summary.refresh_count) }}</small>
            </article>
            <article class="sp-auth-kpi tone-violet">
              <div class="sp-auth-kpi-top">
                <span>缓存命中 / 未命中</span>
                <i class="sp-auth-signal" aria-hidden="true"></i>
              </div>
              <b>{{ authStatus.summary.cache_hit_count }} / {{ authStatus.summary.cache_miss_count }}</b>
              <small>命中率 {{ authRateText(authStatus.summary.cache_hit_count, authStatus.summary.cache_hit_count + authStatus.summary.cache_miss_count) }}</small>
            </article>
            <article class="sp-auth-kpi" :class="authCacheToneClass(authStatus.cache.status)">
              <div class="sp-auth-kpi-top">
                <span>Token 缓存</span>
                <i class="sp-auth-signal" aria-hidden="true"></i>
              </div>
              <b>{{ authCacheLabel(authStatus.cache.status) }}</b>
              <small>{{ authStatus.cache.cookie_present ? 'Cookie 会话存在' : 'Cookie 会话不存在' }}</small>
            </article>
          </div>

          <div class="sp-auth-meta-grid">
            <div class="sp-auth-meta" :class="authEventToneClass(authStatus.summary.last_login_status)">
              <span>最近登录</span>
              <b>{{ formatAuthTime(authStatus.summary.last_login_at) }}</b>
              <em class="sp-status" :class="authEventTone(authStatus.summary.last_login_status)">{{ authEventLabel(authStatus.summary.last_login_status) }}</em>
            </div>
            <div class="sp-auth-meta tone-cyan">
              <span>最近缓存命中</span>
              <b>{{ formatAuthTime(authStatus.summary.last_cache_hit_at) }}</b>
              <em class="sp-status info">长期缓存，鉴权失败后重登</em>
            </div>
            <div class="sp-auth-meta" :class="authStatus.login_lock.held ? 'tone-amber' : 'tone-green'">
              <span>登录锁</span>
              <b>{{ authStatus.login_lock.held ? `持有（${formatDuration(authStatus.login_lock.remaining_seconds)}）` : '未持有' }}</b>
              <em class="sp-status" :class="authStatus.login_lock.held ? 'warn' : 'good'">{{ authStatus.login_lock.held ? '互斥中' : '空闲' }}</em>
            </div>
            <div class="sp-auth-meta tone-slate">
              <span>检查时间</span>
              <b>{{ formatAuthTime(authStatus.checked_at) }}</b>
              <em class="sp-status">实时快照</em>
            </div>
          </div>

          <div class="sp-auth-token-card">
            <div class="sp-auth-token-main">
              <span>Token 摘要</span>
              <b class="sp-auth-token-summary">{{ authStatus.cache.token_summary || '—' }}</b>
            </div>
            <div class="sp-auth-token-side">
              <div>
                <span>Token 长度</span>
                <b>{{ authStatus.cache.token_length || 0 }}</b>
              </div>
              <div>
                <span>Cookie 会话</span>
                <b>
                  <span class="sp-status" :class="authStatus.cache.cookie_present ? 'good' : 'warn'">
                    {{ authStatus.cache.cookie_present ? '存在' : '不存在' }}
                  </span>
                </b>
              </div>
            </div>
          </div>

          <div v-if="authStatus.cache.token_fingerprint" class="sp-alert sp-auth-fingerprint">Token 指纹：{{ authStatus.cache.token_fingerprint }}</div>
          <div v-if="authStatus.summary.last_login_error || authStatus.summary.last_cache_error || authStatus.cache.error" class="sp-alert sp-error-line">
            {{ authStatus.summary.last_login_error || authStatus.summary.last_cache_error || authStatus.cache.error }}
          </div>

          <div class="sp-auth-history-toolbar">
            <div class="sp-auth-history-title">
              <span class="sp-auth-history-dot" aria-hidden="true"></span>
              <strong>认证历史</strong>
              <span>共 {{ authHistory.total }} 条</span>
            </div>
            <div class="sp-inline sp-auth-history-actions">
              <Select v-model="authEventFilter" class="w-40" :options="authEventOptions" data-test="supplier-auth-event-filter" @update:model-value="reloadAuthHistory" />
              <button class="sp-button" type="button" data-test="supplier-auth-refresh" :disabled="authLoading" @click="reloadAuthData">{{ authLoading ? '刷新中' : '刷新状态' }}</button>
            </div>
          </div>

          <DataTable :columns="authHistoryColumns" :data="authHistory.items" :loading="authLoading" row-key="id">
            <template #cell-created_at="{ row }">
              <span class="sp-auth-time">{{ formatAuthTime(row.created_at) }}</span>
            </template>
            <template #cell-event_type="{ row }">
              <span class="sp-status" :class="authEventTone(row.event_type)">{{ authEventLabel(row.event_type) }}</span>
            </template>
            <template #cell-source="{ row }">
              <span class="sp-status" :class="authSourceTone(row.source)">{{ authSourceLabel(row.source) }}</span>
            </template>
            <template #cell-status="{ row }">
              <span class="sp-status" :class="authEventTone(row.status)">{{ authEventLabel(row.status) }}</span>
            </template>
            <template #cell-duration_ms="{ row }">
              <span class="sp-auth-duration" :class="authDurationTone(row.duration_ms)">{{ row.duration_ms }} ms</span>
            </template>
            <template #cell-http_status="{ row }">
              <span class="sp-status" :class="authHttpTone(row.http_status)">{{ row.http_status || '—' }}</span>
            </template>
            <template #cell-error_message="{ row }">
              <span class="sp-auth-error" :class="{ 'has-error': !!row.error_message }">{{ row.error_message || '—' }}</span>
            </template>
            <template #empty>暂无认证历史</template>
          </DataTable>

          <div class="sp-inline sp-auth-pager">
            <button class="sp-button small" type="button" data-test="supplier-auth-prev" :disabled="authHistory.page <= 1 || authLoading" @click="changeAuthPage(-1)">上一页</button>
            <span>第 {{ authHistory.page }} 页 · 共 {{ authHistory.total }} 条</span>
            <button class="sp-button small" type="button" data-test="supplier-auth-next" :disabled="authHistory.page * authHistory.page_size >= authHistory.total || authLoading" @click="changeAuthPage(1)">下一页</button>
          </div>
        </div>
      </template>
      <template #footer><button class="sp-button primary" type="button" @click="closeAuthHistory">关闭</button></template>
    </BaseDialog>

    <BaseDialog
      :show="syncRunsDialog.visible"
      :title="`同步记录 · ${syncRunsDialog.providerName || ''}`"
      width="wide"
      @close="closeSyncRunsDialog"
    >
      <div class="sp-auth-panel">
        <div v-if="syncRunsDialog.loading" class="sp-alert">正在读取同步记录…</div>
        <template v-else>
          <DataTable :columns="syncRunColumns" :data="syncRunsDialog.items" :loading="syncRunsDialog.loading" row-key="id">
            <template #cell-started_at="{ row }">
              <span class="sp-auth-time">{{ formatAuthTime(row.started_at) }}</span>
            </template>
            <template #cell-status="{ row }">
              <span class="sp-status" :class="syncRunTone(row.status)">{{ syncRunStatusLabel(row.status) }}</span>
            </template>
            <template #cell-error_message="{ row }">
              <span class="sp-auth-error" :class="{ 'has-error': !!row.error_message }">{{ row.error_message || '—' }}</span>
            </template>
            <template #empty>暂无同步记录</template>
          </DataTable>
          <div class="sp-inline sp-auth-pager">
            <button class="sp-button small" type="button" data-test="supplier-sync-runs-prev" :disabled="syncRunsDialog.page <= 1 || syncRunsDialog.loading" @click="changeSyncRunsPage(-1)">上一页</button>
            <span>第 {{ syncRunsDialog.page }} 页 · 共 {{ syncRunsDialog.total }} 条</span>
            <button class="sp-button small" type="button" data-test="supplier-sync-runs-next" :disabled="syncRunsDialog.page * syncRunsDialog.pageSize >= syncRunsDialog.total || syncRunsDialog.loading" @click="changeSyncRunsPage(1)">下一页</button>
          </div>
        </template>
      </div>
      <template #footer><button class="sp-button primary" type="button" @click="closeSyncRunsDialog">关闭</button></template>
    </BaseDialog>

    <BaseDialog
      :show="authProgressDialog.visible"
      :title="`${authProgressDialog.title} · ${authProgressDialog.providerName}`"
      width="wide"
      @close="closeAuthProgressDialog"
    >
      <div class="sp-auth-panel sp-auth-progress" data-test="supplier-auth-progress">
        <section class="sp-auth-progress-card">
          <header class="sp-sync-progress-card-head">
            <div>
              <span class="sp-sync-progress-kicker">实时登录诊断</span>
              <strong>{{ authProgressDialog.title }}进度</strong>
              <span>{{ authProgressDialog.summary }}</span>
            </div>
            <span
              class="sp-sync-progress-status"
              :class="`sp-sync-progress-${authProgressDialog.status}`"
              data-test="supplier-auth-progress-status"
            >{{ authProgressStatusLabel(authProgressDialog.status) }}</span>
          </header>
          <div v-if="authProgressDialog.events.length === 0" class="sp-sync-progress-empty">正在建立实时进度连接…</div>
          <ol v-else class="sp-sync-progress-list">
            <li
              v-for="event in syncProgressSteps(authProgressDialog.events)"
              :key="`auth:${event.stage}`"
              class="sp-sync-progress-item"
              :class="syncProgressEventClass(event)"
            >
              <span class="sp-sync-progress-icon" aria-hidden="true">{{ syncProgressEventGlyph(event) }}</span>
              <span class="sp-sync-progress-stage">{{ syncStageLabel(event.stage) }}</span>
              <span class="sp-sync-progress-message">{{ event.message }}</span>
            </li>
          </ol>
        </section>
      </div>
      <template #footer>
        <button
          class="sp-button primary"
          type="button"
          :disabled="authProgressDialog.status === 'running'"
          @click="closeAuthProgressDialog"
        >{{ authProgressDialog.status === 'running' ? '进行中…' : '关闭' }}</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="modalVisible"
      :title="editingProvider ? '编辑供应商' : '新增供应商'"
      width="wide"
      @close="closeModal"
    >
      <form class="sp-provider-dialog" @submit.prevent="submitProvider">
        <div class="sp-dialog-summary" aria-label="供应商配置摘要">
          <div><span>操作类型</span><strong>{{ editingProvider ? '编辑配置' : '新增配置' }}</strong></div>
          <div><span>供应商类型</span><strong>{{ form.provider_type || '待选择' }}</strong></div>
          <div><span>运行状态</span><strong>{{ form.enabled ? '已启用' : '已停用' }}</strong></div>
        </div>

        <section class="sp-dialog-section">
          <div class="sp-dialog-section-head">
            <span>01</span>
            <div><h4>基础身份</h4><p>定义供应商名称、唯一编码和接口模板类型。</p></div>
          </div>
          <div class="sp-dialog-grid sp-dialog-grid-3">
            <Input v-model="form.name" label="供应商名称" required />
            <Input v-model="form.code" label="供应商编码" required :disabled="Boolean(editingProvider)" />
            <label class="sp-select-field">
              <span>供应商类型</span>
              <Select
                v-model="form.provider_type"
                :options="providerTypeOptions"
                placeholder="请选择供应商类型"
                :searchable="false"
                @change="applySelectedTypeTemplate(true)"
              />
            </label>
          </div>
        </section>

        <section class="sp-dialog-section">
          <div class="sp-dialog-section-head">
            <span>02</span>
            <div><h4>接口模板</h4><p>配置登录、账号、分组、余额和成本数据的访问地址。</p></div>
          </div>
          <div class="sp-dialog-grid sp-dialog-grid-2">
            <Input v-model="form.base_url" label="基础地址" required placeholder="https://supplier.example.com" />
            <Input v-model="form.login_url" label="登录接口" placeholder="https://supplier.example.com/api/v1/auth/login" />
            <Input v-model="form.api_keys_url" label="API Key 接口" placeholder="https://supplier.example.com/api/admin/keys" />
            <Input v-model="form.groups_url" label="分组接口" />
            <Input v-model="form.balance_url" label="余额接口" />
            <Input v-model="form.usage_cost_url" label="成本接口" />
            <Input v-model="form.group_cost_url" label="分组花费接口" placeholder="留空：sub2api 用默认分组花费地址" />
            <Input v-model="form.monitor_url" label="监控接口" placeholder="/api/v1/channel-monitors?timezone=Asia%2FShanghai" />
          </div>
          <div class="sp-dialog-note">切换类型会用类型模板覆盖接口字段；覆盖后仍可继续手动编辑。</div>
        </section>

        <section class="sp-dialog-section">
          <div class="sp-dialog-section-head">
            <span>03</span>
            <div><h4>认证与运行策略</h4><p>补充登录凭据、账号命名和调度保护参数。</p></div>
          </div>
          <div class="sp-dialog-grid sp-dialog-grid-3">
            <Input v-if="form.provider_type === 'sub2api'" v-model="form.email" label="登录邮箱" />
            <Input v-else v-model="form.username" label="登录用户名" />
            <Input v-model="form.password" type="password" label="登录密码" :placeholder="editingProvider ? '留空则保留原密码' : ''" />
            <label v-if="form.provider_type === 'newapi'" class="sp-select-field">
              <span>NewAPI 认证模式</span>
              <Select
                v-model="form.newapi_auth_mode"
                :options="newAPIAuthModeOptions"
                placeholder="请选择认证模式"
                :searchable="false"
              />
            </label>
            <Input v-model="form.account_name_prefix" label="账号名前缀" />
            <Input :model-value="form.temp_disable_minutes" type="number" label="临时禁用分钟" @update:model-value="form.temp_disable_minutes = toNumber($event, form.temp_disable_minutes ?? 0)" />
            <Input :model-value="form.account_rate_multiplier_scale" type="number" label="倍率缩放" @update:model-value="form.account_rate_multiplier_scale = toNumber($event, form.account_rate_multiplier_scale)" />
            <Input :model-value="form.sort_order" type="number" label="排序" @update:model-value="form.sort_order = toNumber($event, form.sort_order ?? 0)" />
            <label class="sp-toggle-field sp-dialog-toggle-card">
              <span>启用供应商</span>
              <div class="sp-toggle-row">
                <Toggle v-model="form.enabled" />
                <em>{{ form.enabled ? '已启用' : '已停用' }}</em>
              </div>
            </label>
            <label class="sp-toggle-field sp-dialog-toggle-card">
              <span>启用 Turnstile 人机校验</span>
              <div class="sp-toggle-row">
                <Toggle v-model="form.turnstile_enabled" />
                <em>{{ form.turnstile_enabled ? '开启' : '关闭' }}</em>
              </div>
              <p class="sp-toggle-hint">开启后，登录该上游前会调用当前配置的打码平台自动求解验证码；失败将导致登录失败</p>
            </label>
            <label class="sp-toggle-field sp-dialog-toggle-card">
              <span>设为默认供应商</span>
              <div class="sp-toggle-row">
                <Toggle :model-value="Boolean(form.is_default)" @update:model-value="form.is_default = $event" />
                <em>{{ form.is_default ? '默认' : '非默认' }}</em>
              </div>
            </label>
          </div>
        </section>
      </form>
      <template #footer>
        <button class="sp-button ghost" type="button" @click="closeModal">取消</button>
        <button class="sp-button primary" type="button" @click="submitProvider">保存供应商</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="createTypeVisible"
      title="新增供应商类型"
      width="wide"
      @close="closeCreateProviderType"
    >
      <form class="sp-type-create-dialog" @submit.prevent="submitNewProviderType">
        <div class="sp-dialog-summary" aria-label="新增供应商类型摘要">
          <div><span>配置用途</span><strong>接口模板</strong></div>
          <div><span>类型编码</span><strong>{{ typeForm.code || '待填写' }}</strong></div>
          <div><span>默认状态</span><strong>{{ typeForm.enabled ? '启用' : '停用' }}</strong></div>
        </div>

        <section class="sp-dialog-section">
          <div class="sp-dialog-section-head">
            <span>01</span>
            <div><h4>类型信息</h4><p>名称用于界面识别，编码用于供应商配置关联。</p></div>
          </div>
          <div class="sp-dialog-grid sp-dialog-grid-3">
            <Input v-model="typeForm.name" label="供应商类型" required placeholder="Sub2API" />
            <Input v-model="typeForm.code" label="类型编码" required placeholder="sub2api" />
            <Input :model-value="typeForm.sort_order" type="number" label="排序" @update:model-value="typeForm.sort_order = toNumber($event, typeForm.sort_order ?? 0)" />
          </div>
        </section>

        <section class="sp-dialog-section">
          <div class="sp-dialog-section-head">
            <span>02</span>
            <div><h4>接口模板</h4><p>新增供应商选择该类型时，可自动带入这些接口地址。</p></div>
          </div>
          <div class="sp-dialog-grid sp-dialog-grid-2">
            <Input v-model="typeForm.login_url" label="登录接口" placeholder="https://supplier.example.com/api/v1/auth/login" />
            <Input v-model="typeForm.api_keys_url" label="API Key 接口" />
            <Input v-model="typeForm.groups_url" label="分组接口" />
            <Input v-model="typeForm.balance_url" label="余额接口" />
            <Input v-model="typeForm.usage_cost_url" label="成本接口" />
            <Input v-model="typeForm.group_cost_url" label="分组花费接口" placeholder="留空：sub2api 用默认分组花费地址" />
            <Input v-model="typeForm.monitor_url" label="监控接口" placeholder="/api/v1/channel-monitors?timezone=Asia%2FShanghai" />
            <label class="sp-toggle-field sp-dialog-toggle-card">
              <span>启用类型</span>
              <div class="sp-toggle-row">
                <Toggle v-model="typeForm.enabled" />
                <em>{{ typeForm.enabled ? '启用' : '停用' }}</em>
              </div>
            </label>
          </div>
          <div class="sp-dialog-note">供应商自身接口字段为空时，后台会使用这里的类型模板。</div>
        </section>
      </form>
      <template #footer>
        <button class="sp-button ghost" type="button" @click="closeCreateProviderType">取消</button>
        <button class="sp-button primary" type="button" @click="submitNewProviderType">创建类型</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="typeManagerVisible"
      title="供应商类型维护"
      width="wide"
      @close="closeTypeManager"
    >
      <div class="sp-type-manager-dialog">
        <aside class="sp-type-list" aria-label="供应商类型列表">
          <div class="sp-type-list-head">
            <div><span>Type Index</span><strong>已有类型</strong></div>
            <em>{{ providerTypes.length }} 项</em>
          </div>
          <button
            v-for="type in providerTypes"
            :key="type.id"
            class="sp-type-row"
            :class="{ active: editingProviderType?.id === type.id }"
            type="button"
            :aria-pressed="editingProviderType?.id === type.id"
            @click="editProviderType(type)"
          >
            <span><b>{{ type.name }}</b><small>{{ type.code }}</small></span>
            <em :class="type.enabled ? 'good' : 'warn'">{{ type.enabled ? '启用' : '停用' }}</em>
          </button>
          <div v-if="!providerTypes.length" class="sp-type-empty">暂无供应商类型，请从页面顶部新增。</div>
        </aside>

        <form class="sp-type-editor" @submit.prevent="submitProviderType">
          <div class="sp-dialog-summary" aria-label="当前类型摘要">
            <div><span>当前类型</span><strong>{{ editingProviderType?.name || '新类型' }}</strong></div>
            <div><span>类型编码</span><strong>{{ typeForm.code || '待填写' }}</strong></div>
            <div><span>当前状态</span><strong>{{ typeForm.enabled ? '启用' : '停用' }}</strong></div>
          </div>
          <section class="sp-dialog-section">
            <div class="sp-dialog-section-head">
              <span>01</span>
              <div><h4>基础配置</h4><p>维护类型名称、编码、排序和启用状态。</p></div>
            </div>
            <div class="sp-dialog-grid sp-dialog-grid-3">
              <Input v-model="typeForm.name" label="供应商类型" required placeholder="Sub2API" />
              <Input v-model="typeForm.code" label="类型编码" required placeholder="sub2api" :disabled="Boolean(editingProviderType)" />
              <Input :model-value="typeForm.sort_order" type="number" label="排序" @update:model-value="typeForm.sort_order = toNumber($event, typeForm.sort_order ?? 0)" />
            </div>
          </section>
          <section class="sp-dialog-section">
            <div class="sp-dialog-section-head">
              <span>02</span>
              <div><h4>接口模板</h4><p>供应商未单独配置接口时使用该模板。</p></div>
            </div>
            <div class="sp-dialog-grid sp-dialog-grid-2">
              <Input v-model="typeForm.login_url" label="登录接口" placeholder="https://supplier.example.com/api/v1/auth/login" />
              <Input v-model="typeForm.api_keys_url" label="API Key 接口" />
              <Input v-model="typeForm.groups_url" label="分组接口" />
              <Input v-model="typeForm.balance_url" label="余额接口" />
              <Input v-model="typeForm.usage_cost_url" label="成本接口" />
              <Input v-model="typeForm.group_cost_url" label="分组花费接口" placeholder="留空：sub2api 用默认分组花费地址" />
              <Input v-model="typeForm.monitor_url" label="监控接口" placeholder="/api/v1/channel-monitors?timezone=Asia%2FShanghai" />
              <label class="sp-toggle-field sp-dialog-toggle-card">
                <span>启用类型</span>
                <div class="sp-toggle-row">
                  <Toggle v-model="typeForm.enabled" />
                  <em>{{ typeForm.enabled ? '启用' : '停用' }}</em>
                </div>
              </label>
            </div>
            <div class="sp-dialog-note">这些接口作为供应商模板使用；供应商自身字段为空时后台会使用这里的配置。</div>
          </section>
          <div class="sp-dialog-danger-zone">
            <div><strong>删除供应商类型</strong><span>删除前请确认没有供应商继续引用该类型。</span></div>
            <button v-if="editingProviderType" class="sp-button danger" type="button" @click="removeProviderType(editingProviderType)">删除当前类型</button>
          </div>
        </form>
      </div>
      <template #footer>
        <button class="sp-button ghost" type="button" @click="closeTypeManager">关闭</button>
        <button class="sp-button primary" type="button" :disabled="!editingProviderType" @click="submitProviderType">保存修改</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="testResultVisible"
      title="接口测试结果"
      width="extra-wide"
      @close="closeTestResult"
    >
      <div class="sp-test-dialog">
        <div v-if="testResult" class="sp-test-result" :class="{ bad: Boolean(testResult.error || testResult.parse_error) }">
          <div class="sp-dialog-summary" aria-label="接口测试摘要">
            <div><span>测试接口</span><strong>{{ scopeLabel(testResult.scope) }}</strong></div>
            <div><span>HTTP 状态</span><strong>{{ testResult.http_status || '无' }}</strong></div>
            <div><span>响应耗时</span><strong>{{ testResult.duration_ms }} ms</strong></div>
            <div><span>响应大小</span><strong>{{ testResult.response_bytes }} bytes</strong></div>
          </div>
          <div v-if="testResult.error" class="sp-alert sp-error-line">请求错误：{{ testResult.error }}</div>
          <div v-if="testResult.parse_error" class="sp-alert sp-error-line">解析错误：{{ testResult.parse_error }}</div>

          <section class="sp-dialog-section">
            <div class="sp-dialog-section-head">
              <span>01</span>
              <div><h4>调用尝试</h4><p>按照实际请求顺序展示端点、状态和耗时。</p></div>
            </div>
            <div class="sp-test-attempts">
              <article v-for="(attempt, index) in testResult.attempts" :key="`${attempt.endpoint}:${index}`" class="sp-test-attempt">
                <div><span>{{ String(index + 1).padStart(2, '0') }}</span><strong>{{ attempt.endpoint }}</strong></div>
                <p>HTTP {{ attempt.http_status || '无' }} · {{ attempt.duration_ms }} ms · {{ attempt.response_bytes }} bytes</p>
                <p v-if="attempt.error" class="bad">请求错误：{{ attempt.error }}</p>
                <p v-if="attempt.parse_error" class="bad">解析错误：{{ attempt.parse_error }}</p>
              </article>
            </div>
          </section>

          <section class="sp-dialog-section">
            <div class="sp-dialog-section-head">
              <span>02</span>
              <div><h4>响应内容</h4><p>对照脱敏原始返回与前端解析结果。</p></div>
            </div>
            <div class="sp-test-response-grid">
              <div class="sp-response-panel">
                <div class="sp-response-panel-head"><strong>脱敏原始返回</strong><span>Raw Response</span></div>
                <pre class="sp-message-detail">{{ testResult.response_summary || '无返回内容' }}</pre>
              </div>
              <div class="sp-response-panel">
                <div class="sp-response-panel-head"><strong>解析结果</strong><span>Parsed Data</span></div>
                <pre class="sp-message-detail">{{ formatDiagnosticJSON(testResult.parsed_data) }}</pre>
              </div>
            </div>
          </section>
          <div class="sp-dialog-note">敏感字段已脱敏；该测试只调用接口，不会写入同步记录或本地数据表。</div>
        </div>
      </div>
      <template #footer>
        <button class="sp-button primary" type="button" @click="closeTestResult">关闭</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="sessionDetailVisible"
      title="上游登录会话明细"
      width="full"
      @close="closeUpstreamSessionDetail"
    >
      <section class="sp-panel sp-session-detail-dialog supplier-management-page" data-test="supplier-upstream-session-detail-dialog">
        <div class="sp-panel-body sp-session-detail-body">
          <div class="sp-session-detail-summary" :class="sessionDetailTone" data-test="supplier-upstream-session-detail-summary">
            <strong>{{ sessionDetailProviderName }}</strong>
            <p>{{ sessionDetailSummary }}</p>
          </div>

          <div class="sp-session-detail-toolbar">
            <span>{{ sessionDetailCountLabel }}</span>
            <button
              class="sp-button small ghost"
              type="button"
              :disabled="sessionDetailLoading"
              data-test="supplier-upstream-session-detail-refresh"
              @click="loadUpstreamSessionDetail()"
            >{{ sessionDetailLoading ? '读取中…' : '重新读取' }}</button>
          </div>

          <div
            v-if="sessionDetailError"
            class="sp-session-detail-empty bad"
            data-test="supplier-upstream-session-detail-error"
          >{{ sessionDetailError }}</div>
          <div v-else-if="sessionDetailLoading && !sessionDetailSessions.length" class="sp-session-detail-empty">正在读取上游登录会话…</div>
          <div
            v-else-if="!sessionDetailSupported"
            class="sp-session-detail-empty warn"
            data-test="supplier-upstream-session-detail-unsupported"
          >上游未提供会话管理接口，无法读取登录会话明细。</div>
          <div
            v-else-if="!sessionDetailCredentialAvailable"
            class="sp-session-detail-empty warn actionable"
            data-test="supplier-upstream-session-detail-no-credential"
          >
            <p>{{ sessionDetailSummary }}</p>
            <p class="sp-session-detail-hint">
              登录会在上游新增一条会话，因此这里不会自动执行；如确认需要，可点下方按钮用该供应商已保存的密码登录一次后重新读取。
            </p>
            <button
              class="sp-button small"
              type="button"
              :disabled="sessionDetailLoading"
              data-test="supplier-upstream-session-detail-login"
              @click="loginAndLoadUpstreamSessionDetail"
            >{{ sessionDetailLoading ? '登录读取中…' : '登录并读取' }}</button>
          </div>
          <div
            v-else-if="!sessionDetailSessions.length"
            class="sp-session-detail-empty"
            data-test="supplier-upstream-session-detail-empty"
          >该供应商当前没有上游登录会话。</div>
          <ul v-else class="sp-session-detail-list" data-test="supplier-upstream-session-detail-list">
            <li
              v-for="item in sessionDetailSessions"
              :key="item.sid"
              class="sp-session-detail-item"
              :class="item.current ? 'good' : 'bad'"
              :data-test="`supplier-upstream-session-detail-item-${item.sid}`"
            >
              <div class="sp-session-detail-title">
                <strong>{{ item.sid }}</strong>
                <span class="sp-session-detail-tag" :class="item.current ? 'good' : 'bad'">{{ item.current ? '当前会话' : '残留会话' }}</span>
                <span v-if="item.status" class="sp-session-detail-tag">{{ item.status }}</span>
                <span v-if="item.login_method" class="sp-session-detail-tag">{{ item.login_method }}</span>
              </div>
              <div class="sp-session-detail-meta">
                <div class="sp-session-detail-meta-item">
                  <span class="sp-session-detail-meta-label">IP</span>
                  <span class="sp-session-detail-meta-value">{{ item.ip || '—' }}</span>
                </div>
                <div class="sp-session-detail-meta-item">
                  <span class="sp-session-detail-meta-label">创建时间</span>
                  <span class="sp-session-detail-meta-value">{{ sessionDetailTime(item.created_at) }}</span>
                </div>
                <div class="sp-session-detail-meta-item">
                  <span class="sp-session-detail-meta-label">最近活跃</span>
                  <span class="sp-session-detail-meta-value">{{ sessionDetailTime(item.last_active_at) }}</span>
                </div>
                <div class="sp-session-detail-meta-item">
                  <span class="sp-session-detail-meta-label">过期时间</span>
                  <span class="sp-session-detail-meta-value">{{ sessionDetailTime(item.expires_at) }}</span>
                </div>
              </div>
              <p v-if="item.user_agent" class="sp-session-detail-agent" :title="item.user_agent">{{ item.user_agent }}</p>
            </li>
          </ul>
        </div>
      </section>
      <template #footer>
        <button
          v-if="sessionDetailSupported && sessionDetailCredentialAvailable && !sessionDetailError && sessionDetailResidualCount > 0"
          class="sp-button"
          type="button"
          :disabled="sessionDetailRevoking"
          data-test="supplier-upstream-session-detail-revoke"
          @click="revokeSessionsFromDetail"
        >{{ sessionDetailRevoking ? '清理中…' : `清理 ${sessionDetailResidualCount} 个残留会话` }}</button>
        <button class="sp-button primary" type="button" @click="closeUpstreamSessionDetail">关闭</button>
      </template>
    </BaseDialog>

    <SupplierRechargeHistoryDialog
      :show="rechargeDialogVisible"
      :provider-id="rechargeDialogProviderId"
      :provider-name="rechargeDialogProviderName"
      :providers="providers"
      @close="rechargeDialogVisible = false"
    />

    <!-- 供应商行操作「更多」下拉：Teleport 到 body，避免被表格 overflow 裁掉；由点击位置固定定位。 -->
    <Teleport to="body">
      <div v-if="providerActionMenu.open">
        <div class="fixed inset-0 z-[9998]" @click="closeProviderActionMenu"></div>
        <div
          v-for="provider in providerActionMenuTargets"
          :key="provider.id"
          class="sp-provider-action-menu fixed z-[9999]"
          :style="{ top: `${providerActionMenu.top}px`, left: `${providerActionMenu.left}px` }"
        >
          <button
            type="button"
            class="sp-provider-action-item"
            :data-test="`supplier-provider-recharges-${provider.id}`"
            @click="runProviderActionMenuAction(openProviderRechargeHistory)"
          >
            <Icon name="dollar" size="sm" />
            <span>充值记录</span>
          </button>
          <button
            type="button"
            class="sp-provider-action-item"
            :data-test="`supplier-provider-auth-history-${provider.id}`"
            @click="runProviderActionMenuAction(provider => { void openAuthHistory(provider) })"
          >
            <Icon name="login" size="sm" />
            <span>登录记录</span>
          </button>
          <button
            type="button"
            class="sp-provider-action-item"
            :data-test="`supplier-provider-sync-runs-${provider.id}`"
            @click="runProviderActionMenuAction(provider => { void openSyncRuns(provider) })"
          >
            <Icon name="refresh" size="sm" />
            <span>同步记录</span>
          </button>
          <button
            v-if="supportsAuthActions(provider)"
            type="button"
            class="sp-provider-action-item"
            :data-test="`supplier-provider-relogin-${provider.id}`"
            :disabled="!provider.enabled || isRefreshingToken(provider)"
            title="用密码重新登录并刷新会话，不同步数据"
            @click="runProviderActionMenuAction(reloginProvider)"
          >
            <Icon name="login" size="sm" />
            <span>{{ isRefreshingToken(provider) ? '登录中' : '重新登录' }}</span>
          </button>
          <button
            type="button"
            class="sp-provider-action-item"
            :data-test="`supplier-provider-default-${provider.id}`"
            :disabled="provider.is_default"
            @click="runProviderActionMenuAction(provider => { void makeDefault(provider) })"
          >
            <Icon name="trophy" size="sm" />
            <span>{{ provider.is_default ? '已是默认供应商' : '设为默认' }}</span>
          </button>
          <div class="sp-provider-action-divider"></div>
          <button
            type="button"
            class="sp-provider-action-item danger"
            :data-test="`supplier-provider-delete-${provider.id}`"
            @click="runProviderActionMenuAction(provider => { void removeProvider(provider) })"
          >
            <Icon name="trash" size="sm" />
            <span>删除</span>
          </button>
        </div>
      </div>
    </Teleport>

    <SupplierSummaryDetailDialog
      :show="summaryDetail.visible"
      :title="summaryDetail.title"
      :subtitle="summaryDetail.subtitle"
      :stats="summaryDetail.stats"
      :columns="summaryDetail.columns"
      :rows="summaryDetail.rows"
      :loading="summaryDetail.loading"
      :empty-text="summaryDetail.emptyText"
      :note="summaryDetail.note"
      @close="summaryDetail.visible = false"
    />

    <SupplierProfitDetailDialog
      :show="profitDetail.visible"
      :title="profitDetail.title"
      :subtitle="profitDetail.subtitle"
      :stats="profitDetail.stats"
      :columns="profitDetail.columns"
      :rows="profitDetail.rows"
      :loading="profitDetail.loading"
      :empty-text="profitDetail.emptyText"
      :note="profitDetail.note"
      :history-points="profitDetail.historyPoints"
      :history-loading="profitDetail.historyLoading"
      @close="profitDetail.visible = false"
    />
  </SupplierModuleLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Filler,
  Tooltip,
  Legend,
  type ChartOptions,
  type TooltipLabelStyle,
  type TooltipItem,
} from 'chart.js'
import { Bar, Line } from 'vue-chartjs'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { SupplierDrawer, SupplierModuleLayout, SupplierProfitDetailDialog, SupplierRechargeHistoryDialog, SupplierSummaryDetailDialog } from '@/components/admin/supplier-management'
import { supplierProviderTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Icon from '@/components/icons/Icon.vue'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import supplierProvidersAPI, { type SupplierProvider, type SupplierProviderSummary, type SupplierProviderUpsertPayload, type SupplierProviderCostTrendPoint, type SupplierProviderCostBreakdown, type SupplierProviderCostBackfillResult, type SupplierProviderAuthStatusResult, type SupplierProviderAuthHistoryResult, type SupplierProviderAuthEventType, type SupplierProviderBalanceSummary, type SupplierProviderUpstreamSession, type SupplierProviderSyncRunItem } from '@/api/admin/supplierProviders'
import supplierProviderTypesAPI, { type SupplierProviderType, type SupplierProviderTypeUpsertPayload } from '@/api/admin/supplierProviderTypes'
import { streamSupplierProviderAuth, streamSupplierProviderSync, testProviderEndpoint, type SupplierAuthStreamAction, type SupplierProviderEndpointTestResult, type SupplierSyncProgressEvent, type SupplierSyncProgressStage, type SupplierSyncScope } from '@/api/admin/supplierProviderData'
import { listAccountCostAttribution, type SupplierAccountCostAttributionRow, type SupplierAccountCostAttributionSummary } from '@/api/admin/supplierAccountCost'
import {
  costAttributionReasonDetail,
  costAttributionReasonLabel,
  costAttributionReasonTone,
} from '@/views/admin/supplier-management/costAttributionPresentation'
import type { SummaryDetailRow, SummaryDetailStat } from '@/components/admin/supplier-management/SupplierSummaryDetailDialog.vue'
import type { ProfitHistoryPoint } from '@/components/admin/supplier-management/SupplierProfitDetailDialog.vue'
import { useAppStore } from '@/stores/app'
import type { Column } from '@/components/common/types'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, BarElement, Filler, Tooltip, Legend)

type Tone = 'good' | 'warn' | 'bad' | 'info' | ''
type ProviderQuickFilter = 'all' | 'enabled' | 'disabled' | 'default'


const providerQuickFilters: Array<{ key: ProviderQuickFilter; label: string }> = [
  { key: 'all', label: '全部' },
  { key: 'enabled', label: '已启用' },
  { key: 'disabled', label: '已停用' },
  { key: 'default', label: '默认' },
]
type SupplierDiagnosticScope = Exclude<SupplierSyncScope, 'all'>

type SupplierSyncProgressState = {
  scope: SupplierSyncScope
  running: boolean
  events: SupplierSyncProgressEvent[]
  finalOk: boolean | null
}

const supplierProviderDisabledSyncMessage = '供应商已停用，请先启用后再同步'
const syncProgressScopes: SupplierSyncScope[] = ['all', 'accounts', 'groups', 'balance', 'cost']
const syncStageLabels: Record<SupplierSyncProgressStage, string> = {
  prepare: '准备',
  captcha: '打码',
  session: '会话',
  login: '登录',
  accounts: 'API Key',
  groups: '分组',
  balance: '余额',
  cost: '成本',
  persist: '写入',
  done: '完成',
  error: '失败',
}
const syncStageOrder: Record<SupplierSyncProgressStage, number> = {
  prepare: 1,
  captcha: 2,
  session: 3,
  login: 4,
  accounts: 5,
  groups: 6,
  balance: 7,
  cost: 8,
  persist: 9,
  done: 10,
  error: 10,
}

const emptySummary = (): SupplierProviderSummary => ({
  total_count: 0,
  enabled_count: 0,
  high_risk_count: 0,
  low_balance_count: 0,
  sync_failure_count: 0,
  reauth_count: 0,
  rate_risk_count: 0,
})

const emptyForm = (): SupplierProviderUpsertPayload => ({
  code: '',
  name: '',
  provider_type: 'sub2api',
  newapi_auth_mode: 'auto',
  base_url: '',
  login_url: '',
  api_keys_url: '',
  groups_url: '',
  available_groups_url: '',
  balance_url: '',
  usage_cost_url: '',
  group_cost_url: '',
  monitor_url: '',
  email: '',
  username: '',
  password: '',
  account_name_prefix: '',
  temp_disable_minutes: 0,
  account_rate_multiplier_scale: 1,
  sort_order: 0,
  enabled: true,
  turnstile_enabled: false,
  is_default: false,
})

const emptyTypeForm = (): SupplierProviderTypeUpsertPayload => ({
  code: '',
  name: '',
  login_url: '',
  api_keys_url: '',
  groups_url: '',
  available_groups_url: '',
  balance_url: '',
  usage_cost_url: '',
  group_cost_url: '',
  monitor_url: '',
  enabled: true,
  sort_order: 0,
})


function formatLocalDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function createDefaultCostTrendRange() {
  const end = new Date()
  const start = new Date()
  // 默认近 14 天（含今天）
  start.setDate(end.getDate() - 13)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end),
  }
}

// 以指定统计日为终点向前取 days 天（含终点），用于让收益历史曲线与汇总卡的最近统计日对齐。
function costTrendRangeEndingAt(endDate: string, days: number) {
  const [year, month, day] = endDate.split('-').map(Number)
  const end = new Date(year, (month || 1) - 1, day || 1)
  const start = new Date(end)
  start.setDate(end.getDate() - (days - 1))
  return {
    start_date: formatLocalDate(start),
    end_date: formatLocalDate(end),
  }
}

const providers = ref<SupplierProvider[]>([])
const route = useRoute()
const providerTypes = ref<SupplierProviderType[]>([])
const summary = ref<SupplierProviderSummary>(emptySummary())
const costTrendDefaultRange = createDefaultCostTrendRange()
const costTrendStartDate = ref(costTrendDefaultRange.start)
const costTrendEndDate = ref(costTrendDefaultRange.end)
const costBreakdownDefaultRange = createDefaultCostTrendRange()
const costBreakdownStartDate = ref(costBreakdownDefaultRange.start)
const costBreakdownEndDate = ref(costBreakdownDefaultRange.end)
const costTrendProviderId = ref<number | ''>('')
const costTrendLoading = ref(false)
const costBreakdownLoading = ref(false)
const costDialogVisible = ref(false)
const balanceSummary = ref<SupplierProviderBalanceSummary | null>(null)
const balanceSummaryLoading = ref(false)
// 今日收益 = 今日总成本（本地成本）− 今日上游总成本，与账号成本页的收益口径一致。
const todayProfit = computed(() => {
  const today = balanceSummary.value?.today
  if (!today) return 0
  return numericValue(today.local_cost) - numericValue(today.upstream_cost)
})
const costAttributionSummary = ref<SupplierAccountCostAttributionSummary | null>(null)
const costAttributionDate = ref('')
const costAttributionLoading = ref(false)

type SummaryDetailKey =
  | 'balance-today'
  | 'cost-today'
  | 'upstream-today'
  | 'profit-today'
  | 'balance-previous'
  | 'cost-previous'
  | 'attribution-upstream'
  | 'attribution-expected'
  | 'attribution-extra'
  | 'attribution-health'
  | 'attribution-idle'

// 供应商行「更多」下拉：Teleport 到 body，位置在打开时按点击坐标计算并夹在视口内。
const providerActionMenu = reactive<{
  open: boolean
  provider: SupplierProvider | null
  top: number
  left: number
}>({ open: false, provider: null, top: 0, left: 0 })

const providerActionMenuTargets = computed(() =>
  providerActionMenu.provider ? [providerActionMenu.provider] : []
)

function openProviderActionMenu(provider: SupplierProvider, event: MouseEvent) {
  const menuWidth = 200
  const menuHeight = 300
  const viewportPadding = 8
  providerActionMenu.open = true
  providerActionMenu.provider = provider
  providerActionMenu.top = Math.max(
    viewportPadding,
    Math.min(event.clientY, window.innerHeight - menuHeight - viewportPadding)
  )
  providerActionMenu.left = Math.max(
    viewportPadding,
    Math.min(event.clientX, window.innerWidth - menuWidth - viewportPadding)
  )
}

function closeProviderActionMenu() {
  providerActionMenu.open = false
  providerActionMenu.provider = null
}

function runProviderActionMenuAction(action: (provider: SupplierProvider) => void) {
  const provider = providerActionMenu.provider
  closeProviderActionMenu()
  if (provider) action(provider)
}

const summaryDetail = reactive({
  visible: false,
  loading: false,
  title: '',
  subtitle: '',
  stats: [] as SummaryDetailStat[],
  columns: [] as Column[],
  rows: [] as SummaryDetailRow[],
  emptyText: '',
  note: '',
})

const profitDetail = reactive({
  visible: false,
  loading: false,
  title: '今日收益明细',
  subtitle: '',
  stats: [] as SummaryDetailStat[],
  columns: [] as Column[],
  rows: [] as SummaryDetailRow[],
  emptyText: '',
  note: '',
  historyPoints: [] as ProfitHistoryPoint[],
  historyLoading: false,
})

function formatMultiplier(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return Number(value).toFixed(3).replace(/\.?0+$/, '') || '0'
}

function formatDateTimeText(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

function todayDateText(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
}

function reasonCell(row: SupplierAccountCostAttributionRow): SummaryDetailRow['cells'][string] {
  const tone = costAttributionReasonTone(row.reason_code)
  return {
    text: costAttributionReasonLabel(row.reason_code),
    sub: costAttributionReasonDetail(row, value => currency(numericValue(value))),
    tone: tone === 'good' ? 'ok' : 'warn',
  }
}

function accountCell(row: SupplierAccountCostAttributionRow): SummaryDetailRow['cells'][string] {
  const localText = row.local_account_name
    ? `本地账号 ${row.local_account_name}（${row.local_account_schedulable ? '可调度' : '不可调度'}）`
    : '未绑定本地账号'
  return {
    text: row.account_name || '—',
    sub: row.local_account_id > 0 ? localText : '未绑定本地账号',
  }
}

async function buildBalanceDetail(previous: boolean) {
  const summary = balanceSummary.value
  if (!summary) return
  const today = summary.today
  const prev = summary.previous
  const rows = [...providers.value]
    .sort((a, b) => numericValue(a.current_balance) - numericValue(b.current_balance))
    .map<SummaryDetailRow>(provider => ({
      key: `provider-${provider.id}`,
      cells: {
        provider: {
          text: provider.name,
          sub: `${provider.provider_type} · ${provider.enabled ? '已启用' : '已停用'}${provider.risk_level ? ` · 风险 ${provider.risk_level}` : ''}`,
        },
        balance: {
          text: currency(numericValue(provider.current_balance)),
          tone: numericValue(provider.current_balance) <= 0 ? 'danger' : undefined,
        },
        estimated_days: {
          text: provider.estimated_days !== undefined && provider.estimated_days !== null
            ? `${Number(provider.estimated_days).toFixed(1)} 天`
            : '—',
          tone: provider.estimated_days !== undefined && provider.estimated_days !== null && provider.estimated_days < 3 ? 'warn' : undefined,
        },
        cost: { text: currency(numericValue(provider.today_cost)) },
      },
    }))
  summaryDetail.title = previous ? '历史总余额明细' : '今日总余额明细'
  summaryDetail.subtitle = previous
    ? `上一统计日 ${prev?.date || '—'}，与今日（${today.date || '—'}）对比；下表为各供应商当前余额快照，按余额从少到多排列`
    : `最近统计日 ${today.date || '—'}；下表为各供应商当前余额快照，按余额从少到多排列`
  summaryDetail.stats = previous
    ? [
        { label: '历史总余额', value: currency(numericValue(prev?.balance)) },
        { label: '今日总余额', value: currency(numericValue(today.balance)) },
        { label: '较上一日变化', value: currency(numericValue(today.balance) - numericValue(prev?.balance)), tone: numericValue(today.balance) >= numericValue(prev?.balance) ? 'ok' : 'danger' },
        { label: '历史累计余额', value: currency(numericValue(summary.history.total_balance)) },
      ]
    : [
        { label: '今日总余额', value: currency(numericValue(today.balance)) },
        { label: '上一统计日余额', value: currency(numericValue(prev?.balance)) },
        { label: '较上一日变化', value: currency(numericValue(today.balance) - numericValue(prev?.balance)), tone: numericValue(today.balance) >= numericValue(prev?.balance) ? 'ok' : 'danger' },
        { label: '供应商数量', value: `${providers.value.length} 家` },
      ]
  summaryDetail.columns = [
    { key: 'provider', label: '供应商', class: 'min-w-44' },
    { key: 'balance', label: '当前余额', class: 'text-right tabular-col' },
    { key: 'estimated_days', label: '预计可用', class: 'text-right tabular-col' },
    { key: 'cost', label: '今日成本', class: 'text-right tabular-col' },
  ]
  summaryDetail.rows = rows
  summaryDetail.emptyText = '暂无供应商余额数据'
  summaryDetail.note = '上游接口只提供各供应商当前余额快照；历史总余额、今日总余额为每日汇总快照口径，与下表当前快照可能因同步时刻不同略有差异。'
}

async function fetchDayBreakdown(date: string): Promise<SupplierProviderCostBreakdown[]> {
  const result = await supplierProvidersAPI.listCostTrends({ start_date: date, end_date: date })
  return Array.isArray(result?.breakdown) ? result.breakdown : []
}

async function buildCostDetail(previous: boolean, upstreamOnly: boolean) {
  const summary = balanceSummary.value
  const day = previous ? summary?.previous : summary?.today
  const date = day?.date || todayDateText()
  const breakdown = await fetchDayBreakdown(date)
  const rows = [...breakdown]
    .sort((a, b) => upstreamOnly
      ? numericValue(b.upstream_cost) - numericValue(a.upstream_cost)
      : numericValue(b.local_cost) - numericValue(a.local_cost))
    .map<SummaryDetailRow>(item => ({
      key: `provider-${item.provider_id}`,
      cells: {
        provider: { text: item.provider_name, sub: item.provider_type },
        local_cost: { text: currency(numericValue(item.local_cost)) },
        upstream_cost: {
          text: currency(numericValue(item.upstream_cost)),
          tone: item.cost_warning ? 'warn' : undefined,
          sub: item.cost_warning || undefined,
        },
        effective_cost: { text: currency(numericValue(item.effective_cost)) },
        calculated_cost: { text: currency(numericValue(item.calculated_cost)) },
      },
    }))
  const total = (field: keyof SupplierProviderCostBreakdown) =>
    breakdown.reduce((sum, item) => sum + numericValue(item[field] as unknown), 0)

  if (upstreamOnly) {
    summaryDetail.title = '今日上游总成本明细'
    summaryDetail.subtitle = `统计日期 ${date}，按供应商上游原始上报成本从高到低排列`
    summaryDetail.stats = [
      { label: '上游成本合计', value: currency(total('upstream_cost')) },
      { label: '生效成本合计', value: currency(total('effective_cost')) },
      { label: '本地上报成本合计', value: currency(total('local_cost')) },
      { label: '涉及供应商', value: `${breakdown.length} 家` },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-44' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-36' },
      { key: 'effective_cost', label: '生效成本', class: 'text-right tabular-col' },
      { key: 'local_cost', label: '本地成本', class: 'text-right tabular-col' },
      { key: 'calculated_cost', label: '计算成本', class: 'text-right tabular-col' },
    ]
    summaryDetail.emptyText = '当前日期没有供应商上游成本数据'
    summaryDetail.note = '上游成本来自各供应商成本接口上报值；存在上游与计算成本偏差时会显示提示。'
  } else {
    const titlePrefix = previous ? '历史总成本' : '今日总成本'
    summaryDetail.title = `${titlePrefix}明细`
    summaryDetail.subtitle = `统计日期 ${date}，按供应商本地成本（用户扣费口径，订阅套餐按实付/额度比例折算）从高到低排列`
    summaryDetail.stats = [
      { label: previous ? '历史总成本' : '今日总成本', value: currency(previous ? numericValue(summary?.previous?.local_cost) : numericValue(summary?.today?.local_cost)) },
      { label: '上游成本合计', value: currency(total('upstream_cost')) },
      { label: '生效成本合计', value: currency(total('effective_cost')) },
      { label: '计算成本合计', value: currency(total('calculated_cost')) },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-44' },
      { key: 'local_cost', label: '本地成本', class: 'text-right tabular-col min-w-28' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-36' },
      { key: 'effective_cost', label: '生效成本', class: 'text-right tabular-col' },
      { key: 'calculated_cost', label: '计算成本', class: 'text-right tabular-col' },
    ]
    summaryDetail.emptyText = '当前日期没有供应商成本数据'
    summaryDetail.note = '本地成本取用户扣费口径（订阅套餐按实付/额度比例折算，与成本分析弹窗一致）；上游成本与生效成本为供应商成本核算结果。'
  }
  summaryDetail.rows = rows
}

async function openProfitDetail() {
  const summary = balanceSummary.value
  const today = summary?.today
  const date = today?.date || todayDateText()
  profitDetail.visible = true
  profitDetail.loading = true
  profitDetail.historyLoading = true
  profitDetail.title = '今日收益明细'
  profitDetail.subtitle = `统计日期 ${date}，按供应商收益（本地成本 − 上游成本）从高到低排列`
  profitDetail.stats = []
  profitDetail.columns = []
  profitDetail.rows = []
  profitDetail.emptyText = ''
  profitDetail.note = ''
  profitDetail.historyPoints = []
  try {
    // 当日明细取单日拆分；历史曲线取以最近统计日为终点的近 30 天按天汇总，口径均为本地成本 − 上游成本。
    const historyRange = costTrendRangeEndingAt(date, 30)
    const [breakdown, trend] = await Promise.all([
      fetchDayBreakdown(date),
      supplierProvidersAPI.listCostTrends(historyRange),
    ])
    const providerProfit = (item: SupplierProviderCostBreakdown) =>
      numericValue(item.local_cost) - numericValue(item.upstream_cost)
    const totalLocal = breakdown.reduce((sum, item) => sum + numericValue(item.local_cost), 0)
    const totalUpstream = breakdown.reduce((sum, item) => sum + numericValue(item.upstream_cost), 0)
    const dayLocal = today ? numericValue(today.local_cost) : totalLocal
    const dayUpstream = today ? numericValue(today.upstream_cost) : totalUpstream
    const dayProfit = dayLocal - dayUpstream
    profitDetail.stats = [
      { label: '今日收益', value: signedCurrency(dayProfit), tone: dayProfit > 0 ? 'ok' : dayProfit < 0 ? 'danger' : undefined },
      { label: '本地成本合计', value: currency(dayLocal) },
      { label: '上游成本合计', value: currency(dayUpstream) },
      { label: '涉及供应商', value: `${breakdown.length} 家` },
    ]
    profitDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-44' },
      { key: 'local_cost', label: '本地成本', class: 'text-right tabular-col min-w-28' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-36' },
      { key: 'profit', label: '收益', class: 'text-right tabular-col min-w-28' },
    ]
    profitDetail.rows = [...breakdown]
      .sort((a, b) => providerProfit(b) - providerProfit(a))
      .map<SummaryDetailRow>(item => {
        const profit = providerProfit(item)
        return {
          key: `provider-${item.provider_id}`,
          cells: {
            provider: { text: item.provider_name, sub: item.provider_type },
            local_cost: { text: currency(numericValue(item.local_cost)) },
            upstream_cost: {
              text: currency(numericValue(item.upstream_cost)),
              tone: item.cost_warning ? 'warn' : undefined,
              sub: item.cost_warning || undefined,
            },
            profit: {
              text: signedCurrency(profit),
              tone: profit > 0 ? 'ok' : profit < 0 ? 'danger' : undefined,
            },
          },
        }
      })
    profitDetail.emptyText = '当前日期没有供应商收益数据'
    profitDetail.note = '收益 = 本地成本（用户扣费口径，订阅套餐按实付/额度比例折算）− 上游成本；正数为盈利，负数为倒亏。'
    const trendPoints = Array.isArray(trend?.points) ? trend.points : []
    const hasHistoryData = trendPoints.some(point =>
      numericValue(point.local_cost) > 0 || numericValue(point.upstream_cost) > 0)
    profitDetail.historyPoints = hasHistoryData
      ? trendPoints.map<ProfitHistoryPoint>(point => {
          const localCost = numericValue(point.local_cost)
          const upstreamCost = numericValue(point.upstream_cost)
          return {
            date: point.date,
            profit: localCost - upstreamCost,
            local_cost: localCost,
            upstream_cost: upstreamCost,
          }
        })
      : []
  } catch (err) {
    profitDetail.rows = []
    profitDetail.emptyText = '加载明细失败'
    profitDetail.historyPoints = []
    appStore.showError(errorMessage(err, '加载明细失败'))
  } finally {
    profitDetail.loading = false
    profitDetail.historyLoading = false
  }
}

async function buildAttributionDetail(key: SummaryDetailKey) {
  const result = await listAccountCostAttribution({ only_abnormal: false })
  const items = Array.isArray(result?.items) ? result.items : []
  const date = result?.date || todayDateText()
  const sum = (list: SupplierAccountCostAttributionRow[], pick: (row: SupplierAccountCostAttributionRow) => number) =>
    list.reduce((total, row) => total + pick(row), 0)

  if (key === 'attribution-upstream') {
    const rows = [...items].sort((a, b) => b.upstream_cost - a.upstream_cost)
    summaryDetail.title = '上游成本合计明细'
    summaryDetail.subtitle = `统计日期 ${date}，共 ${rows.length} 个有上游成本的账号，按上游成本从高到低排列`
    summaryDetail.stats = [
      { label: '上游成本合计', value: currency(sum(items, row => row.upstream_cost)) },
      { label: '用量折算成本', value: currency(sum(items, row => row.expected_cost)) },
      { label: '额外花费', value: currency(sum(items.filter(row => row.extra_cost > 0), row => row.extra_cost)), tone: 'danger' },
      { label: '账号数', value: `${items.length} 个` },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-28' },
      { key: 'account', label: '上游账号 / 本地账号', class: 'min-w-52' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-28' },
      { key: 'expected_cost', label: '用量折算', class: 'text-right tabular-col min-w-28' },
      { key: 'extra_cost', label: '额外花费', class: 'text-right tabular-col min-w-28' },
      { key: 'health', label: '健康守护', class: 'min-w-28' },
    ]
    summaryDetail.rows = rows.map(row => ({
      key: `account-${row.account_id}`,
      cells: {
        provider: { text: row.provider_name },
        account: accountCell(row),
        upstream_cost: { text: currency(row.upstream_cost) },
        expected_cost: { text: currency(row.expected_cost), sub: `本地用量 ${currency(row.usage_cost)} × 倍率 ${formatMultiplier(row.upstream_rate)}` },
        extra_cost: { text: currency(row.extra_cost), tone: row.extra_cost > 0 ? 'danger' : undefined },
        health: row.health_test_count > 0
          ? { text: `${row.health_test_count} 次`, sub: row.health_models || undefined }
          : { text: '—', tone: 'muted' },
      },
    }))
    summaryDetail.emptyText = '今日没有上游成本记录'
  } else if (key === 'attribution-expected') {
    const rows = [...items].sort((a, b) => b.expected_cost - a.expected_cost)
    summaryDetail.title = '用量折算成本明细'
    summaryDetail.subtitle = `统计日期 ${date}；折算成本 = 本地用户用量账号口径费用 × 上游账号倍率`
    summaryDetail.stats = [
      { label: '用量折算成本', value: currency(sum(items, row => row.expected_cost)) },
      { label: '本地用量账号口径费用', value: currency(sum(items, row => row.usage_cost)) },
      { label: '有本地用量账号', value: `${items.filter(row => row.requests > 0).length} 个` },
      { label: '上游成本合计', value: currency(sum(items, row => row.upstream_cost)) },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-28' },
      { key: 'account', label: '上游账号 / 本地账号', class: 'min-w-52' },
      { key: 'expected_cost', label: '用量折算', class: 'text-right tabular-col min-w-28' },
      { key: 'usage_cost', label: '本地用量费用', class: 'text-right tabular-col min-w-32' },
      { key: 'rate', label: '上游账号倍率', class: 'text-right tabular-col min-w-24' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-28' },
    ]
    summaryDetail.rows = rows.map(row => ({
      key: `account-${row.account_id}`,
      cells: {
        provider: { text: row.provider_name },
        account: accountCell(row),
        expected_cost: { text: currency(row.expected_cost) },
        usage_cost: { text: currency(row.usage_cost), sub: `${row.requests} 次请求` },
        rate: { text: formatMultiplier(row.upstream_rate) },
        upstream_cost: { text: currency(row.upstream_cost), tone: row.extra_cost > 0 ? 'warn' : undefined },
      },
    }))
    summaryDetail.emptyText = '今日没有可折算的账号用量数据'
  } else if (key === 'attribution-extra') {
    const abnormal = items.filter(row => row.extra_cost > 0).sort((a, b) => b.extra_cost - a.extra_cost)
    summaryDetail.title = '额外花费合计明细'
    summaryDetail.subtitle = `统计日期 ${date}；仅展示上游成本高于用量折算的账号（额外花费 = 上游成本 − 用量折算）`
    summaryDetail.stats = [
      { label: '额外花费合计', value: currency(sum(abnormal, row => row.extra_cost)), tone: 'danger' },
      { label: '正差额账号', value: `${abnormal.length} 个` },
      { label: '这些账号上游成本', value: currency(sum(abnormal, row => row.upstream_cost)) },
      { label: '其中无本地用量', value: `${abnormal.filter(row => row.requests === 0).length} 个`, tone: 'warn' },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-28' },
      { key: 'account', label: '上游账号 / 本地账号', class: 'min-w-52' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-28' },
      { key: 'expected_cost', label: '用量折算', class: 'text-right tabular-col min-w-28' },
      { key: 'extra_cost', label: '额外花费', class: 'text-right tabular-col min-w-28' },
      { key: 'health', label: '健康守护', class: 'min-w-28' },
      { key: 'reason', label: '原因', class: 'min-w-56' },
    ]
    summaryDetail.rows = abnormal.map(row => ({
      key: `account-${row.account_id}`,
      cells: {
        provider: { text: row.provider_name },
        account: accountCell(row),
        upstream_cost: { text: currency(row.upstream_cost) },
        expected_cost: { text: currency(row.expected_cost) },
        extra_cost: { text: currency(row.extra_cost), tone: 'danger' },
        health: row.health_test_count > 0
          ? { text: `${row.health_test_count} 次`, sub: row.health_models || undefined }
          : { text: '—', tone: 'muted' },
        reason: reasonCell(row),
      },
    }))
    summaryDetail.emptyText = '今日没有额外花费账号'
  } else if (key === 'attribution-health') {
    const withTests = items.filter(row => row.health_test_count > 0).sort((a, b) => b.health_test_count - a.health_test_count)
    const failedTotal = withTests.reduce((total, row) => total + row.health_failed_count, 0)
    summaryDetail.title = '健康守护测试明细'
    summaryDetail.subtitle = `统计日期 ${date}；按账号当天健康守护测试调用次数从高到低排列`
    summaryDetail.stats = [
      { label: '健康守护测试总次数', value: summaryLatestCount(withTests.reduce((total, row) => total + row.health_test_count, 0)) },
      { label: '被测试账号', value: `${withTests.length} 个` },
      { label: '失败次数', value: summaryLatestCount(failedTotal), tone: failedTotal > 0 ? 'danger' : undefined },
      { label: '无本地用量账号', value: `${withTests.filter(row => row.requests === 0).length} 个`, tone: 'warn' },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-28' },
      { key: 'account', label: '上游账号 / 本地账号', class: 'min-w-52' },
      { key: 'health', label: '测试次数 / 模型', class: 'min-w-40' },
      { key: 'last_checked', label: '最近检查', class: 'min-w-36' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-28' },
      { key: 'requests', label: '本地请求', class: 'text-right tabular-col min-w-24' },
    ]
    summaryDetail.rows = withTests.map(row => ({
      key: `account-${row.account_id}`,
      cells: {
        provider: { text: row.provider_name },
        account: accountCell(row),
        health: {
          text: `${summaryLatestCount(row.health_test_count)} 次`,
          sub: `${row.health_failed_count > 0 ? `失败 ${row.health_failed_count} 次 · ` : ''}${row.health_models || '未记录模型'}`,
        },
        last_checked: { text: formatDateTimeText(row.last_health_checked_at) },
        upstream_cost: { text: currency(row.upstream_cost) },
        requests: { text: `${row.requests} 次`, tone: row.requests === 0 ? 'warn' : undefined },
      },
    }))
    summaryDetail.emptyText = '当日没有健康守护测试记录'
  } else if (key === 'attribution-idle') {
    const idle = items.filter(row => row.requests === 0).sort((a, b) => b.upstream_cost - a.upstream_cost)
    summaryDetail.title = '无本地用量账号明细'
    summaryDetail.subtitle = `统计日期 ${date}；当天有上游成本但没有任何本地用户请求的账号，按上游成本从高到低排列`
    summaryDetail.stats = [
      { label: '无本地用量账号', value: `${idle.length} 个`, tone: 'warn' },
      { label: '上游成本合计', value: currency(sum(idle, row => row.upstream_cost)), tone: 'danger' },
      { label: '健康守护测试次数', value: summaryLatestCount(sum(idle, row => row.health_test_count)) },
      { label: '未绑定本地账号', value: `${idle.filter(row => row.local_account_id <= 0).length} 个` },
    ]
    summaryDetail.columns = [
      { key: 'provider', label: '供应商', class: 'min-w-28' },
      { key: 'account', label: '上游账号 / 本地账号', class: 'min-w-52' },
      { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col min-w-28' },
      { key: 'health', label: '健康守护', class: 'min-w-28' },
      { key: 'reason', label: '原因', class: 'min-w-56' },
    ]
    summaryDetail.rows = idle.map(row => ({
      key: `account-${row.account_id}`,
      cells: {
        provider: { text: row.provider_name },
        account: accountCell(row),
        upstream_cost: { text: currency(row.upstream_cost), tone: row.upstream_cost > 0.05 ? 'danger' : undefined },
        health: row.health_test_count > 0
          ? { text: `${summaryLatestCount(row.health_test_count)} 次`, sub: row.health_models || undefined }
          : { text: '—', tone: 'muted' },
        reason: reasonCell(row),
      },
    }))
    summaryDetail.emptyText = '当日没有无本地用量的上游成本账号'
  }
}

function summaryLatestCount(value: number): string {
  return formatSummaryCount(value)
}

function resetSummaryDetailState() {
  summaryDetail.title = ''
  summaryDetail.subtitle = ''
  summaryDetail.stats = []
  summaryDetail.columns = []
  summaryDetail.rows = []
  summaryDetail.emptyText = ''
  summaryDetail.note = ''
}

async function openSummaryDetail(key: SummaryDetailKey) {
  if (key === 'profit-today') {
    summaryDetail.visible = false
    await openProfitDetail()
    return
  }
  profitDetail.visible = false
  summaryDetail.visible = true
  summaryDetail.loading = true
  resetSummaryDetailState()
  try {
    if (key === 'balance-today' || key === 'balance-previous') {
      await buildBalanceDetail(key === 'balance-previous')
    } else if (key === 'cost-today' || key === 'upstream-today' || key === 'cost-previous') {
      await buildCostDetail(key === 'cost-previous', key === 'upstream-today')
    } else {
      await buildAttributionDetail(key)
    }
  } catch (err) {
    summaryDetail.rows = []
    summaryDetail.emptyText = '加载明细失败'
    appStore.showError(errorMessage(err, '加载明细失败'))
  } finally {
    summaryDetail.loading = false
  }
}
const costTrendPoints = ref<SupplierProviderCostTrendPoint[]>([])
const costTrendBreakdown = ref<SupplierProviderCostBreakdown[]>([])
const deviationThreshold = ref(0.5) // 当前已应用并持久化的阈值
const deviationThresholdPercent = ref<number | string>(50) // 输入框中的待保存值
const savedDeviationThresholdPercent = ref(50)
const deviationThresholdSaveLoading = ref(false)
const costSingleDay = ref(formatLocalDate(new Date()))
const costSingleDayLoading = ref(false)
const search = ref('')
const providerQuickFilter = ref<ProviderQuickFilter>('all')
// 默认选中「启用供应商」指标卡：停用供应商不承载流量，进页面先只看启用中的，
// 免得它们混进列表抢占视线。清除入口仍是「全部」与再点一次该卡。
const filter = ref('enabled')
// 列表默认按余额升序：余额直接决定这个供应商还能跑多久，最少的排最前面，
// 一进页面先看到的就是最可能断供的那几个。原来的「风险优先」排序保留在手机端下拉的
// 「默认排序」项里（value 为空串 ⇒ sortedProviders 走 riskWeight 分支），没被删掉。
const providerSortKey = ref('current_balance')
const providerSortOrder = ref<'asc' | 'desc'>('asc')
// 手机端筛选卡片默认收起：与账号页同一套交互（那边也是 ref(false)）。
const mobileFiltersExpanded = ref(false)
const loading = ref(false)
const error = ref('')
const selectedProvider = ref<SupplierProvider | null>(null)
const rechargeDialogVisible = ref(false)
const rechargeDialogProviderId = ref<number | undefined>(undefined)
const rechargeDialogProviderName = ref('')
const authDialogVisible = ref(false)
const authProvider = ref<SupplierProvider | null>(null)
const authStatus = ref<SupplierProviderAuthStatusResult | null>(null)
const authHistory = ref<SupplierProviderAuthHistoryResult>({ items: [], total: 0, page: 1, page_size: 20 })
const authEventFilter = ref<SupplierProviderAuthEventType | ''>('')
const authLoading = ref(false)
const syncRunsDialog = reactive({
  visible: false,
  providerID: 0,
  providerName: '',
  page: 1,
  pageSize: 10,
  total: 0,
  loading: false,
  items: [] as SupplierProviderSyncRunItem[],
})
const editingProvider = ref<SupplierProvider | null>(null)
const editingProviderType = ref<SupplierProviderType | null>(null)
const modalVisible = ref(false)
const typeManagerVisible = ref(false)
const createTypeVisible = ref(false)
const form = reactive<SupplierProviderUpsertPayload>(emptyForm())
const typeForm = reactive<SupplierProviderTypeUpsertPayload>(emptyTypeForm())
const syncingKeys = ref<Set<string>>(new Set())
const syncProgressStates = ref<Record<string, SupplierSyncProgressState>>({})
const testingKeys = ref<Set<string>>(new Set())
const updatingProviderIDs = ref<Set<number>>(new Set())
const refreshingTokenIDs = ref<Set<number>>(new Set())
const authProgressDialog = reactive({
  visible: false,
  title: '',
  providerName: '',
  summary: '正在建立实时进度连接…',
  status: 'running' as 'running' | 'success' | 'failed',
  events: [] as SupplierSyncProgressEvent[],
})
const testResultVisible = ref(false)
const testResult = ref<SupplierProviderEndpointTestResult | null>(null)
let searchTimer: number | undefined
const appStore = useAppStore()

const enabledProviderTypes = computed(() => providerTypes.value.filter(type => type.enabled))
const providerTypeOptions = computed<SelectOption[]>(() =>
  enabledProviderTypes.value.map(type => ({ value: type.code, label: `${type.name}（${type.code}）` }))
)
const newAPIAuthModeOptions: SelectOption[] = [
  { value: 'auto', label: '自动识别' },
  { value: 'cookie_session', label: 'Cookie 会话' },
  { value: 'access_token_refresh', label: 'Access Token + Refresh Token' },
]
// 「主页」入口已并入供应商名称单元格；「凭据」「登录认证」低频且明细可在登录记录弹窗查看，不再占表格列。
const providerColumns: Column[] = [
  { key: 'name', label: '供应商', sortable: true, class: 'min-w-[240px]' },
  { key: 'status', label: '运行状态', sortable: true },
  { key: 'account_counts', label: '有效 / 可调度账号', sortable: true, class: 'min-w-[150px]' },
  { key: 'today_cost', label: '今日成本', sortable: true },
  { key: 'current_balance', label: '余额可用', sortable: true },
  { key: 'last_sync_at', label: '最近同步', sortable: true, class: 'min-w-[110px]' },
  { key: 'actions', label: '操作', class: 'min-w-[230px]' },
]

// 手机排序与桌面表头使用同一份可排序列，字段增加后两边口径不会各走各的。
// 首项「默认排序」（value 为空串）是「风险优先」的回退分支：页面初值已是余额升序，
// 这一项留给用户从列排序切回风险优先；没有它就没有回到非列排序视图的入口。
const providerSortOptions: SelectOption[] = [
  { value: '', label: '默认排序' },
  ...providerColumns.filter(column => column.sortable).map(column => ({ value: column.key, label: column.label })),
]

function handleProviderMobileSortKeyChange(value: string | number | boolean | null) {
  const key = String(value ?? '')
  if (key && !providerSortOptions.some(option => option.value === key)) return
  if (key === providerSortKey.value) return
  handleProviderSort(key, providerSortOrder.value)
}

const authHistoryColumns: Column[] = [
  { key: 'created_at', label: '时间', class: 'min-w-[150px]' },
  { key: 'event_type', label: '事件' },
  { key: 'source', label: '来源' },
  { key: 'status', label: '结果' },
  { key: 'duration_ms', label: '耗时' },
  { key: 'http_status', label: 'HTTP' },
  { key: 'error_message', label: '错误摘要', class: 'min-w-[220px]' },
]

const syncRunColumns: Column[] = [
  { key: 'started_at', label: '开始时间', class: 'min-w-[150px]' },
  { key: 'sync_scope', label: '同步阶段' },
  { key: 'trigger_source', label: '触发方式' },
  { key: 'status', label: '结果' },
  { key: 'error_message', label: '失败原因', class: 'min-w-[240px]' },
]

const authEventOptions: SelectOption[] = [
  { value: '', label: '全部事件' },
  { value: 'login_success', label: '登录成功' },
  { value: 'login_failed', label: '登录失败' },
  { value: 'refresh_success', label: '刷新成功' },
  { value: 'refresh_failed', label: '刷新失败' },
  { value: 'cache_hit', label: '缓存命中' },
  { value: 'cache_miss', label: '缓存未命中' },
  { value: 'cache_invalidated', label: '缓存失效' },
  { value: 'cache_error', label: '缓存异常' },
]

// 每张指标卡的 key 都必须对应 filteredProviders 里的一个筛选分支，卡片才「点得动」。
// 为什么强调：key 写错（例如第一张卡曾写成 'all'）不会报错 —— 卡片照样能点、能高亮，
// 但 filteredProviders 没有该分支，列表一行不少，表现为「点了没过滤」。
const metrics = computed(() => [
  { key: 'enabled', tone: 'green', label: '启用供应商', value: String(summary.value.enabled_count), foot: `共管理 ${summary.value.total_count} 个供应商` },
  { key: 'risk', tone: 'red', label: '高风险供应商', value: String(summary.value.high_risk_count), foot: '风险等级为 high 或 critical' },
  { key: 'balance', tone: 'orange', label: '余额不足 3 天', value: String(summary.value.low_balance_count), foot: '按预计可用天数判断' },
  { key: 'sync', tone: 'blue', label: '同步异常', value: String(summary.value.sync_failure_count), foot: '最近同步状态失败' },
  { key: 'reauth', tone: 'orange', label: '需重新登录', value: String(summary.value.reauth_count || 0), foot: '会话失效，需手动刷新 Token 或重新登录' },
])

/**
 * 再点一次已选中的卡片即取消筛选。
 * 为什么取这个语义：同模块的 `SupplierAccountHealthView.selectHealthStatus` 与
 * `SupplierAutomationView` 的 `healthGuardStatusFilter` 都是「再点取消」（后者 title 直接写「取消筛选」）。
 * 卡片自带 selected + aria-pressed，状态可见 ⇒ 「再点一下取消」可发现，用户不必去找别处的「全部」。
 */
function toggleMetricFilter(key: string): void {
  filter.value = filter.value === key ? 'all' : key
}

/**
 * 「全部」按字面意思清除全部筛选。
 * 为什么需要它：filter（指标卡）与 providerQuickFilter（启用状态快捷筛选）是两个独立维度，
 * 只清后者的话，用户点了「全部」仍看到被指标卡过滤后的行数，会当成又一处「点击无效」。
 */
function applyProviderQuickFilter(next: ProviderQuickFilter): void {
  providerQuickFilter.value = next
  if (next === 'all') filter.value = 'all'
}

const filteredProviders = computed(() => providers.value.filter(provider => {
  if (providerQuickFilter.value === 'enabled' && !provider.enabled) return false
  if (providerQuickFilter.value === 'disabled' && provider.enabled) return false
  if (providerQuickFilter.value === 'default' && !provider.is_default) return false
  if (filter.value === 'enabled' && !provider.enabled) return false
  if (filter.value === 'risk' && !['high', 'critical'].includes(provider.risk_level)) return false
  if (filter.value === 'balance' && !isLowBalance(provider)) return false
  if (filter.value === 'sync' && provider.sync_status !== 'failed') return false
  if (filter.value === 'reauth' && !provider.reauth_required) return false
  return true
}))

const sortedProviders = computed(() => {
  const rows = [...filteredProviders.value]
  if (!providerSortKey.value) {
    return rows.sort((left, right) => riskWeight(right) - riskWeight(left) || left.sort_order - right.sort_order || left.id - right.id)
  }

  return rows.sort((left, right) => compareProviders(left, right, providerSortKey.value, providerSortOrder.value))
})

type UpstreamSessionEntry = {
  providerId: number
  providerName: string
  supported: boolean
  /** 本地是否有可用凭据；为 false 时 count 的 0 只代表「查不了」。 */
  credentialAvailable: boolean
  count: number
  message: string
  error: string
}

const upstreamSessionEntries = ref<UpstreamSessionEntry[]>([])
const upstreamSessionLoading = ref(false)
const upstreamSessionAlertThreshold = ref(5)
const upstreamSessionThresholdDraft = ref('5')
const upstreamSessionThresholdSaving = ref(false)
const revokingProviderIDs = ref<Set<number>>(new Set())

// 会话明细弹窗：与面板的「数量概览」分离，只有用户主动打开时才按需拉取明细，
// 避免页面加载时为所有供应商拉全量会话对象。
const sessionDetailVisible = ref(false)
const sessionDetailLoading = ref(false)
const sessionDetailProviderId = ref<number | null>(null)
const sessionDetailProviderName = ref('')
const sessionDetailSupported = ref(true)
// 本地是否有可用凭据。为 false 时列表为空只代表「查不了」，不是「上游没有会话」。
const sessionDetailCredentialAvailable = ref(true)
const sessionDetailMessage = ref('')
const sessionDetailSessions = ref<SupplierProviderUpstreamSession[]>([])
const sessionDetailError = ref('')

// 上游列表包含当前会话，因此「非当前」的即为残留会话。
const sessionDetailResidualCount = computed(() => sessionDetailSessions.value.filter(item => !item.current).length)

const sessionDetailRevoking = computed(() => {
  const providerId = sessionDetailProviderId.value
  return providerId !== null && revokingProviderIDs.value.has(providerId)
})

const sessionDetailTone = computed<Tone>(() => {
  if (sessionDetailError.value || !sessionDetailSupported.value || !sessionDetailCredentialAvailable.value) return 'warn'
  if (sessionDetailResidualCount.value > 0) return 'bad'
  return 'good'
})

const sessionDetailCountLabel = computed(() => {
  if (!sessionDetailSupported.value) return '上游不支持会话管理'
  // 没有凭据时上游根本没被访问，任何「共 N 个」的说法都是误导。
  if (!sessionDetailCredentialAvailable.value) return '本地无可用凭据，未真正查询上游'
  return `共 ${sessionDetailSessions.value.length} 个会话，其中残留 ${sessionDetailResidualCount.value} 个`
})

const sessionDetailSummary = computed(() => {
  if (sessionDetailError.value) return sessionDetailError.value
  if (!sessionDetailSupported.value) return '上游未提供会话管理接口，无法读取登录会话明细。'
  if (!sessionDetailCredentialAvailable.value) {
    return sessionDetailMessage.value || '本地没有该供应商的可用登录凭据，本次没有真正查询上游；请先完成一次登录或同步后再读取。'
  }
  if (!sessionDetailSessions.value.length) return '该供应商当前没有上游登录会话。'
  if (sessionDetailResidualCount.value > 0) return `存在 ${sessionDetailResidualCount.value} 个残留会话，可在下方直接清理；当前会话会被保留，不影响正在进行的同步。`
  return '只有当前同步正在使用的会话，没有残留。'
})

// 上游会话管理是 New API 特有的能力，因此只统计 newapi 类型供应商。
const upstreamSessionProviders = computed(() => providers.value.filter(provider => provider.provider_type === 'newapi'))

// 上游返回的会话列表包含当前会话，所以数量大于 1 即表示存在残留会话。
// 没有凭据的条目其 count 固定为 0，不能算作「正常」，否则会把「读不到」当成「很干净」。
const upstreamSessionResidualCount = computed(() => upstreamSessionEntries.value.filter(entry => entry.supported && entry.credentialAvailable && !entry.error && entry.count > upstreamSessionAlertThreshold.value).length)

const upstreamSessionUnavailableCount = computed(() => upstreamSessionEntries.value.filter(entry => entry.supported && !entry.credentialAvailable && !entry.error).length)

const upstreamSessionTone = computed<Tone>(() => {
  if (upstreamSessionLoading.value && !upstreamSessionEntries.value.length) return 'warn'
  if (upstreamSessionResidualCount.value > 0) return 'bad'
  if (upstreamSessionUnavailableCount.value > 0) return 'warn'
  return 'good'
})

const upstreamSessionLabel = computed(() => {
  if (upstreamSessionLoading.value && !upstreamSessionEntries.value.length) return '检查中'
  if (upstreamSessionResidualCount.value > 0) return '需清理'
  if (upstreamSessionUnavailableCount.value > 0) return '部分无法检查'
  return '正常'
})

const upstreamSessionMessage = computed(() => {
  if (upstreamSessionLoading.value && !upstreamSessionEntries.value.length) return '正在读取上游登录会话…'
  if (!upstreamSessionProviders.value.length) return '当前没有 New API 类型供应商，无需检查上游会话。'
  if (upstreamSessionResidualCount.value > 0) return `有 ${upstreamSessionResidualCount.value} 个供应商的上游登录会话数超过提醒阈值（${upstreamSessionAlertThreshold.value} 个），会持续占用上游会话额度，建议及时清理。`
  if (upstreamSessionUnavailableCount.value > 0) return `有 ${upstreamSessionUnavailableCount.value} 个供应商本地没有可用凭据，本次没能真正查询上游；它们的会话数为未知，不代表没有残留。`
  return '各供应商上游登录会话数量正常，没有残留会话。'
})

function upstreamSessionItemValue(entry: UpstreamSessionEntry): string {
  if (entry.error) return '—'
  if (!entry.supported) return '不支持'
  // 关键：不要把「查不了」显示成「0 个」。
  if (!entry.credentialAvailable) return '无法查询'
  return `${entry.count} 个`
}

function upstreamSessionItemDetail(entry: UpstreamSessionEntry): string {
  if (entry.error) return entry.error
  if (!entry.supported) return entry.message || '上游未提供会话管理接口'
  if (!entry.credentialAvailable) return entry.message || '本地没有该供应商的登录凭据，未能查询上游'
  if (entry.count > upstreamSessionAlertThreshold.value) return `存在 ${entry.count - 1} 个残留会话（超过提醒阈值 ${upstreamSessionAlertThreshold.value}）`
  if (entry.count > 1) return `会话数 ${entry.count} 个，未超过提醒阈值 ${upstreamSessionAlertThreshold.value}`
  return '无残留会话'
}

function upstreamSessionItemTone(entry: UpstreamSessionEntry): Tone {
  if (entry.error || !entry.supported || !entry.credentialAvailable) return 'warn'
  if (entry.count > upstreamSessionAlertThreshold.value) return 'bad'
  return 'good'
}

async function loadUpstreamSessionSettings() {
  try {
    const settings = await supplierProvidersAPI.getUpstreamSessionSettings()
    const threshold = Number(settings?.threshold)
    if (Number.isInteger(threshold) && threshold >= 1 && threshold <= 1000) {
      upstreamSessionAlertThreshold.value = threshold
      upstreamSessionThresholdDraft.value = String(threshold)
    }
  } catch {
    // 读取失败时沿用默认阈值 5，不打断页面加载。
  }
}

async function saveUpstreamSessionThreshold() {
  const threshold = Number(upstreamSessionThresholdDraft.value)
  if (!Number.isInteger(threshold) || threshold < 1 || threshold > 1000) {
    appStore.showError('会话提醒阈值需为 1 到 1000 之间的整数')
    return
  }
  upstreamSessionThresholdSaving.value = true
  try {
    const updated = await supplierProvidersAPI.updateUpstreamSessionSettings(threshold)
    const next = Number(updated?.threshold || threshold)
    upstreamSessionAlertThreshold.value = next
    upstreamSessionThresholdDraft.value = String(next)
    appStore.showSuccess('会话提醒阈值已更新')
  } catch (err) {
    appStore.showError(errorMessage(err, '保存会话提醒阈值失败'))
  } finally {
    upstreamSessionThresholdSaving.value = false
  }
}

// loadUpstreamSessions 逐个查询上游会话数量；单个供应商失败不影响其余结果。
async function loadUpstreamSessions() {
  const targets = upstreamSessionProviders.value
  if (!targets.length) {
    upstreamSessionEntries.value = []
    return
  }
  upstreamSessionLoading.value = true
  const results = await Promise.allSettled(
    targets.map(async (provider): Promise<UpstreamSessionEntry> => {
      const result = await supplierProvidersAPI.getUpstreamSessions(provider.id)
      return {
        providerId: provider.id,
        providerName: provider.name,
        supported: Boolean(result?.supported),
        // 后端未返回该字段时按「可查询」处理，避免老接口把正常结果误标成无法查询。
        credentialAvailable: result?.credential_available !== false,
        count: Number(result?.count || 0),
        message: result?.message || '',
        error: '',
      }
    })
  )
  upstreamSessionEntries.value = results.map((result, index) => {
    if (result.status === 'fulfilled') return result.value
    const provider = targets[index]
    return {
      providerId: provider.id,
      providerName: provider.name,
      supported: false,
      credentialAvailable: false,
      count: 0,
      message: '',
      error: errorMessage(result.reason, '读取上游会话失败'),
    }
  })
  upstreamSessionLoading.value = false
}

// revokeUpstreamSessionsFor 调用清理接口并返回被吊销的会话数；面板与明细弹窗共用。
async function revokeUpstreamSessionsFor(providerId: number): Promise<number> {
  const result = await supplierProvidersAPI.revokeUpstreamSessions(providerId)
  return Number(result?.revoked_count || 0)
}

// revokeProviderUpstreamSessions 清理指定供应商上游的残留会话，保留当前会话。
async function revokeProviderUpstreamSessions(entry: UpstreamSessionEntry) {
  if (revokingProviderIDs.value.has(entry.providerId)) return
  revokingProviderIDs.value = new Set(revokingProviderIDs.value).add(entry.providerId)
  try {
    const revoked = await revokeUpstreamSessionsFor(entry.providerId)
    appStore.showSuccess(`已清理 ${revoked} 个残留会话`)
    await loadUpstreamSessions()
  } catch (err) {
    appStore.showError(errorMessage(err, '清理上游会话失败'))
  } finally {
    const next = new Set(revokingProviderIDs.value)
    next.delete(entry.providerId)
    revokingProviderIDs.value = next
  }
}

// openUpstreamSessionDetail 打开会话明细弹窗并立即按需拉取。
async function openUpstreamSessionDetail(entry: UpstreamSessionEntry) {
  sessionDetailVisible.value = true
  sessionDetailProviderId.value = entry.providerId
  sessionDetailProviderName.value = entry.providerName
  sessionDetailSupported.value = true
  // 先用面板已知的状态打底，避免「无法查询」的供应商在弹窗里先闪一下「没有会话」。
  sessionDetailCredentialAvailable.value = entry.credentialAvailable
  sessionDetailMessage.value = entry.message
  sessionDetailSessions.value = []
  sessionDetailError.value = ''
  await loadUpstreamSessionDetail()
}

function closeUpstreamSessionDetail() {
  sessionDetailVisible.value = false
}

// loadUpstreamSessionDetail 读取当前弹窗对应供应商的上游会话明细。
// allowLogin 只在用户显式点按「登录并读取」时为 true：该动作会在上游新增一条会话，
// 因此绝不能放在打开弹窗或自动刷新这类路径上。
async function loadUpstreamSessionDetail(options: { allowLogin?: boolean } = {}) {
  const providerId = sessionDetailProviderId.value
  if (providerId === null) return
  sessionDetailLoading.value = true
  sessionDetailError.value = ''
  try {
    const result = await supplierProvidersAPI.getUpstreamSessionDetails(providerId, {
      allowLogin: Boolean(options.allowLogin),
    })
    // 请求返回前弹窗可能已关闭或切到其它供应商，此时丢弃过期结果。
    if (sessionDetailProviderId.value !== providerId) return
    sessionDetailSupported.value = Boolean(result?.supported)
    sessionDetailCredentialAvailable.value = result?.credential_available !== false
    sessionDetailMessage.value = result?.message || ''
    sessionDetailSessions.value = Array.isArray(result?.sessions) ? result.sessions : []
  } catch (err) {
    if (sessionDetailProviderId.value !== providerId) return
    sessionDetailSupported.value = true
    sessionDetailSessions.value = []
    sessionDetailError.value = errorMessage(err, '读取上游会话明细失败')
  } finally {
    if (sessionDetailProviderId.value === providerId) sessionDetailLoading.value = false
  }
}

// loginAndLoadUpstreamSessionDetail 由用户显式触发：本地无凭据时先登录一次再读取。
// 完成后同步刷新面板，让概览的「无法查询」也随之更新。
async function loginAndLoadUpstreamSessionDetail() {
  await loadUpstreamSessionDetail({ allowLogin: true })
  if (!sessionDetailError.value) await loadUpstreamSessions()
}

// revokeSessionsFromDetail 在明细弹窗内清理残留会话，并同步刷新面板与会话数。
async function revokeSessionsFromDetail() {
  const providerId = sessionDetailProviderId.value
  if (providerId === null || revokingProviderIDs.value.has(providerId)) return
  revokingProviderIDs.value = new Set(revokingProviderIDs.value).add(providerId)
  try {
    const revoked = await revokeUpstreamSessionsFor(providerId)
    appStore.showSuccess(`已清理 ${revoked} 个残留会话`)
    await Promise.all([loadUpstreamSessionDetail(), loadUpstreamSessions()])
  } catch (err) {
    appStore.showError(errorMessage(err, '清理上游会话失败'))
  } finally {
    const next = new Set(revokingProviderIDs.value)
    next.delete(providerId)
    revokingProviderIDs.value = next
  }
}

const costTrendProviderOptions = computed<SelectOption[]>(() => [
  { value: '', label: '全部供应商' },
  ...providers.value.map(provider => ({
    value: provider.id,
    label: provider.name,
  })),
])

const costTrendScopeLabel = computed(() => {
  if (!costTrendProviderId.value) return '全部供应商'
  const matched = providers.value.find(provider => provider.id === costTrendProviderId.value)
  return matched ? matched.name : '指定供应商'
})

const costTrendRangeLabel = computed(() => {
  const start = costTrendStartDate.value
  const end = costTrendEndDate.value
  if (!start || !end) return '未选择时间'
  if (start === end) return start
  return `${start} ~ ${end}`
})

const costBreakdownRangeLabel = computed(() => {
  const start = costBreakdownStartDate.value
  const end = costBreakdownEndDate.value
  if (!start || !end) return '未选择时间'
  if (start === end) return start
  return `${start} ~ ${end}`
})

const costTrendTotals = computed(() =>
  costTrendPoints.value.reduce((acc, point) => {
    acc.upstream += Number(point.upstream_cost || 0)
    acc.calculated += Number(point.calculated_cost || 0)
    acc.local += Number(point.local_cost || 0)
    acc.effective += Number(point.effective_cost || 0)
    return acc
  }, { upstream: 0, calculated: 0, local: 0, effective: 0 }),
)

// 每日上游/计算成本偏差率，用于成本对比图按阈值高亮异常点。
// 基准是计算成本而非本地成本：智能模式下正是它超阈值时顶替上游成本成为生效成本。
// 与后端一致，任一侧缺值就不算偏差——成本核对记录早于上线的日期没有计算成本，否则整段历史都会误报 100%。
const costTrendDeviation = computed(() =>
  costTrendPoints.value.map(point => {
    const upstream = Number(point.upstream_cost || 0)
    const calculated = Number(point.calculated_cost || 0)
    if (upstream <= 0 || calculated <= 0) return 0
    return Math.abs(upstream - calculated) / Math.max(upstream, calculated)
  }),
)

const costTrendDeviationCount = computed(
  () => costTrendDeviation.value.filter(value => value > deviationThreshold.value).length,
)

// 成本曲线与悬浮提示色标使用同一组颜色，避免点色和线色语义混淆。
const costTrendSeriesColors = ['#3b82f6', '#7c3aed', '#d97706', '#059669'] as const

function getCostTrendTooltipLabelColor({ datasetIndex }: TooltipItem<'line'>): TooltipLabelStyle {
  const color = costTrendSeriesColors[datasetIndex] || costTrendSeriesColors[0]
  return { borderColor: color, backgroundColor: color }
}

const deviationSummaryLabel = computed(() => {
  const total = costTrendPoints.value.length
  const count = costTrendDeviationCount.value
  if (!total) return '暂无偏差数据'
  return count ? `偏差超阈值 ${count}/${total} 天` : `偏差均未超 ${(deviationThreshold.value * 100).toFixed(0)}%`
})

const costBreakdown = computed(() =>
  costTrendBreakdown.value.map(provider => ({
    id: provider.provider_id,
    name: provider.provider_name,
    upstreamCost: Number(provider.upstream_cost || 0),
    calculatedCost: Number(provider.calculated_cost || 0),
    localCost: Number(provider.local_cost || 0),
    effectiveCost: Number(provider.effective_cost || 0),
  })),
)

// 上游与计算成本偏差过大的日期提示。
const costTrendWarnings = computed(() =>
  costTrendPoints.value.filter(point => point.warning).map(point => ({
    date: point.date,
    warning: point.warning as string,
  })),
)

// 按供应商拆分中上游与计算成本偏差过大的供应商提示。
const costBreakdownWarnings = computed(() =>
  costTrendBreakdown.value.filter(item => item.cost_warning).map(item => ({
    provider_id: item.provider_id,
    provider_name: item.provider_name,
    cost_warning: item.cost_warning as string,
  })),
)

const costTrendChartData = computed(() => {
  if (!costTrendPoints.value.length) return null
  // 只有余额快照兜底的日期只有生效成本，漏掉它整张图会误判为无数据。
  const hasValue = costTrendPoints.value.some(point =>
    Number(point.upstream_cost || 0) > 0
    || Number(point.calculated_cost || 0) > 0
    || Number(point.local_cost || 0) > 0
    || Number(point.effective_cost || 0) > 0)
  if (!hasValue) return null
  const threshold = deviationThreshold.value
  // 只有参与偏差判定的上游与计算成本才标红点，本地成本是旁证，不跟着变色。
  const deviated = costTrendDeviation.value.map(value => value > threshold)
  const pointRadius = deviated.map(flag => (flag ? 4.5 : 2.75))
  const pointColorsFor = (base: string) => deviated.map(flag => (flag ? '#dc2626' : base))
  return {
    labels: costTrendPoints.value.map(point => formatCostTrendLabel(point.date)),
    datasets: [
      {
        label: '上游成本',
        data: costTrendPoints.value.map(point => Number(point.upstream_cost || 0)),
        borderColor: costTrendSeriesColors[0],
        backgroundColor: 'rgba(59, 130, 246, 0.12)',
        borderWidth: 2,
        fill: true,
        tension: 0.35,
        pointRadius,
        pointHoverRadius: 5,
        pointBackgroundColor: pointColorsFor(costTrendSeriesColors[0]),
        pointBorderColor: 'rgba(255, 255, 255, 0.9)',
        pointBorderWidth: 1,
      },
      {
        label: '计算成本',
        data: costTrendPoints.value.map(point => Number(point.calculated_cost || 0)),
        borderColor: costTrendSeriesColors[1],
        backgroundColor: 'rgba(124, 58, 237, 0.10)',
        borderWidth: 2,
        fill: true,
        tension: 0.35,
        pointRadius,
        pointHoverRadius: 5,
        pointBackgroundColor: pointColorsFor(costTrendSeriesColors[1]),
        pointBorderColor: 'rgba(255, 255, 255, 0.9)',
        pointBorderWidth: 1,
      },
      {
        label: '本地成本',
        data: costTrendPoints.value.map(point => Number(point.local_cost || 0)),
        borderColor: costTrendSeriesColors[2],
        backgroundColor: 'rgba(217, 119, 6, 0.10)',
        borderWidth: 2,
        fill: true,
        tension: 0.35,
        pointRadius: 2.75,
        pointHoverRadius: 5,
        pointBackgroundColor: costTrendSeriesColors[2],
        pointBorderColor: 'rgba(255, 255, 255, 0.9)',
        pointBorderWidth: 1,
      },
      {
        label: '生效成本',
        data: costTrendPoints.value.map(point => Number(point.effective_cost || 0)),
        borderColor: costTrendSeriesColors[3],
        backgroundColor: 'rgba(5, 150, 105, 0.10)',
        borderWidth: 2,
        borderDash: [5, 3],
        fill: false,
        tension: 0.35,
        pointRadius: 2,
        pointHoverRadius: 5,
        pointBackgroundColor: '#059669',
        pointBorderColor: 'rgba(255, 255, 255, 0.9)',
        pointBorderWidth: 1,
      },
    ],
  }
})

const costTrendChartOptions = computed<ChartOptions<'line'>>(() => {
  const isDark = typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: { mode: 'index' as const, intersect: false },
    plugins: {
      legend: { display: false },
      tooltip: {
        backgroundColor: isDark ? '#1f2937' : '#ffffff',
        titleColor: isDark ? '#f9fafb' : '#111827',
        bodyColor: isDark ? '#d1d5db' : '#334155',
        borderColor: isDark ? '#374151' : '#e2e8f0',
        borderWidth: 1,
        callbacks: {
          labelColor: getCostTrendTooltipLabelColor,
          label(context: TooltipItem<'line'>) {
            const label = context.dataset.label || ''
            const value = Number(context.parsed.y ?? 0)
            return `${label}: ${currency(value)}`
          },
          afterBody(items: TooltipItem<'line'>[]) {
            const upstream = Number(items.find(item => item.dataset.label === '上游成本')?.parsed.y ?? 0)
            const calculated = Number(items.find(item => item.dataset.label === '计算成本')?.parsed.y ?? 0)
            if (upstream <= 0 || calculated <= 0) return []
            const deviation = Math.abs(upstream - calculated) / Math.max(upstream, calculated)
            const over = deviation > deviationThreshold.value
            return [`偏差率 ${(deviation * 100).toFixed(1)}%${over ? ' · 超阈值' : ''}`]
          },
        },
      },
    },
    scales: {
      x: {
        ticks: { color: isDark ? '#9ca3af' : '#64748b' },
        grid: { display: false },
      },
      y: {
        beginAtZero: true,
        ticks: {
          color: isDark ? '#9ca3af' : '#64748b',
          callback(value: string | number) {
            const num = Number(value)
            if (Math.abs(num) >= 1000) return `¥${(num / 1000).toFixed(1)}k`
            return `¥${num}`
          },
        },
        grid: { display: false },
      },
    },
  }
})

// 柱体与 X 轴刻度必须共用同一份排序结果，否则轴上的供应商名会和柱子对不上。
const costBreakdownSortedItems = computed(() =>
  [...costBreakdown.value].sort((a, b) => b.effectiveCost - a.effectiveCost),
)

const costBreakdownChartData = computed(() => {
  if (!costBreakdown.value.length) return null
  // 上游成本可能拿不到（只有余额兜底），排序和空态都以实际记账的生效成本为准。
  const hasValue = costBreakdown.value.some(item => item.upstreamCost > 0 || item.calculatedCost > 0 || item.localCost > 0 || item.effectiveCost > 0)
  if (!hasValue) return null
  const items = costBreakdownSortedItems.value

  return {
    labels: items.map(item => item.name),
    datasets: [
      {
        label: '上游成本',
        data: items.map(item => item.upstreamCost),
        backgroundColor: '#3b82f6',
        borderColor: '#2563eb',
        borderWidth: 1,
        borderRadius: 4,
        borderSkipped: false,
        barPercentage: 0.35,
        categoryPercentage: 0.76,
        maxBarThickness: 24,
      },
      {
        label: '计算成本',
        data: items.map(item => item.calculatedCost),
        backgroundColor: '#7c3aed',
        borderColor: '#6d28d9',
        borderWidth: 1,
        borderRadius: 4,
        borderSkipped: false,
        barPercentage: 0.35,
        categoryPercentage: 0.76,
        maxBarThickness: 24,
      },
      {
        label: '本地成本',
        data: items.map(item => item.localCost),
        backgroundColor: '#d97706',
        borderColor: '#b45309',
        borderWidth: 1,
        borderRadius: 4,
        borderSkipped: false,
        barPercentage: 0.35,
        categoryPercentage: 0.76,
        maxBarThickness: 24,
      },
      {
        label: '生效成本',
        data: items.map(item => item.effectiveCost),
        backgroundColor: '#059669',
        borderColor: '#047857',
        borderWidth: 1,
        borderRadius: 4,
        borderSkipped: false,
        barPercentage: 0.35,
        categoryPercentage: 0.76,
        maxBarThickness: 24,
      },
    ],
  }
})

const costBreakdownChartOptions = computed<ChartOptions<'bar'>>(() => {
  const isDark = typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
  return {
    responsive: true,
    maintainAspectRatio: false,
    interaction: { mode: 'index' as const, intersect: false },
    plugins: {
      legend: { display: false },
      tooltip: {
        backgroundColor: isDark ? '#1f2937' : '#ffffff',
        titleColor: isDark ? '#f9fafb' : '#111827',
        bodyColor: isDark ? '#d1d5db' : '#334155',
        borderColor: isDark ? '#374151' : '#e2e8f0',
        borderWidth: 1,
        callbacks: {
          label(context: TooltipItem<'bar'>) {
            const label = context.dataset.label || ''
            const value = Number(context.parsed.y ?? 0)
            return `${label}: ${currency(value)}`
          },
          afterBody(items: TooltipItem<'bar'>[]) {
            const upstream = Number(items.find(item => item.dataset.label === '上游成本')?.parsed.y ?? 0)
            const calculated = Number(items.find(item => item.dataset.label === '计算成本')?.parsed.y ?? 0)
            if (upstream <= 0 || calculated <= 0) return []
            return [`偏差率 ${((Math.abs(upstream - calculated) / Math.max(upstream, calculated)) * 100).toFixed(1)}%`]
          },
        },
      },
    },
    scales: {
      x: {
        ticks: {
          color: isDark ? '#9ca3af' : '#64748b',
          maxRotation: 45,
          minRotation: 0,
          autoSkip: false,
          callback(value: string | number) {
            const label = costBreakdownSortedItems.value[Number(value)]?.name || ''
            return label.length > 12 ? `${label.slice(0, 12)}…` : label
          },
        },
        grid: { display: false },
      },
      y: {
        beginAtZero: true,
        ticks: {
          color: isDark ? '#9ca3af' : '#64748b',
          callback(value: string | number) {
            const num = Number(value)
            if (Math.abs(num) >= 1000) return `¥${(num / 1000).toFixed(1)}k`
            return `¥${num}`
          },
        },
        grid: { color: isDark ? 'rgba(148, 163, 184, 0.16)' : 'rgba(148, 163, 184, 0.22)' },
      },
    },
  }
})

watch(search, () => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(loadProviders, 350)
})

onMounted(async () => {
  await loadProviderTypes()
  await loadCostDeviationSettings()
  await Promise.all([loadProviders(), loadCostTrendData(), loadCostBreakdownData(), refreshSummaryPanel()])
  // 会话检查需要逐个请求上游，放到列表渲染之后异步执行，避免拖慢首屏。
  void loadUpstreamSessionSettings().then(() => loadUpstreamSessions())
  await openProviderFromQuery()
})

// 从「供应商上游账号」页点击供应商胶囊跳过来时会带 provider_id：
// 列表最多取 100 条，目标可能不在其中，因此回落到单条查询，避免出现「点了没反应」。
async function openProviderFromQuery() {
  // useRoute() 在未挂载路由的单元测试环境里可能是 undefined，这里按「没有入参」处理。
  const rawProviderID = route?.query?.provider_id
  const providerID = Number(Array.isArray(rawProviderID) ? rawProviderID[0] : rawProviderID)
  if (!Number.isInteger(providerID) || providerID <= 0) return
  const cached = providers.value.find(provider => provider.id === providerID)
  if (cached) {
    openEdit(cached)
    return
  }
  try {
    const provider = await supplierProvidersAPI.get(providerID)
    if (provider) openEdit(provider)
  } catch {
    // 供应商已被删除或无权访问时不打断页面，留在列表页即可。
  }
}

async function loadProviderTypes() {
  try {
    providerTypes.value = await supplierProviderTypesAPI.list()
  } catch (err) {
    error.value = errorMessage(err, '加载供应商类型失败')
  }
}

async function loadProviders() {
  loading.value = true
  error.value = ''
  try {
    const result = await supplierProvidersAPI.list({ search: search.value.trim(), page: 1, page_size: 100 })
    providers.value = result.items
    summary.value = result.summary
    if (selectedProvider.value) {
      selectedProvider.value = result.items.find(provider => provider.id === selectedProvider.value?.id) || null
    }
  } catch (err) {
    error.value = errorMessage(err, '加载供应商失败')
  } finally {
    loading.value = false
  }
}

async function loadCostTrendData() {
  const providerId = typeof costTrendProviderId.value === 'number' ? costTrendProviderId.value : 0
  costTrendLoading.value = true
  try {
    const result = await supplierProvidersAPI.listCostTrends({
      start_date: costTrendStartDate.value,
      end_date: costTrendEndDate.value,
      provider_id: providerId || undefined,
    })
    costTrendPoints.value = Array.isArray(result?.points) ? result.points : []
  } catch {
    costTrendPoints.value = []
  } finally {
    costTrendLoading.value = false
  }
}

async function loadCostBreakdownData() {
  costBreakdownLoading.value = true
  try {
    const result = await supplierProvidersAPI.listCostTrends({
      start_date: costBreakdownStartDate.value,
      end_date: costBreakdownEndDate.value,
    })
    costTrendBreakdown.value = Array.isArray(result?.breakdown) ? result.breakdown : []
  } catch {
    costTrendBreakdown.value = []
  } finally {
    costBreakdownLoading.value = false
  }
}

function openCostDialog() {
  costDialogVisible.value = true
}

function closeCostDialog() {
  costDialogVisible.value = false
}

async function onCostTrendDateRangeChange(range: { startDate: string; endDate: string; preset: string | null }) {
  costTrendStartDate.value = range.startDate
  costTrendEndDate.value = range.endDate
  await loadCostTrendData()
}

async function onCostBreakdownDateRangeChange(range: { startDate: string; endDate: string; preset: string | null }) {
  costBreakdownStartDate.value = range.startDate
  costBreakdownEndDate.value = range.endDate
  await loadCostBreakdownData()
}

async function onCostTrendProviderChange() {
  // 供应商筛选只影响成本对比曲线，拆分图无需重拉，减少一次请求。
  await loadCostTrendData()
}

async function refreshCostTrends() {
  if (costTrendLoading.value || costBreakdownLoading.value) return
  costTrendLoading.value = true
  try {
    const providerId = typeof costTrendProviderId.value === 'number' ? costTrendProviderId.value : 0
    const backfill = await supplierProvidersAPI.backfillCostTrends({
      start_date: costTrendStartDate.value,
      end_date: costTrendEndDate.value,
      provider_id: providerId || undefined,
    })
    notifyCostBackfillResult(backfill)
  } catch (err) {
    appStore.showError(errorMessage(err, '回补上游成本失败'))
  } finally {
    costTrendLoading.value = false
  }
  await loadCostTrendData()
}

async function loadCostDeviationSettings() {
  try {
    const settings = await supplierProvidersAPI.getCostDeviationSettings()
    const value = Number(settings?.threshold ?? 0.5)
    if (Number.isFinite(value) && value >= 0) {
      const percent = value * 100
      deviationThreshold.value = value
      deviationThresholdPercent.value = percent
      savedDeviationThresholdPercent.value = percent
    }
  } catch {
    // 设置读取失败时静默回退到默认 0.5。
    deviationThreshold.value = 0.5
    deviationThresholdPercent.value = 50
    savedDeviationThresholdPercent.value = 50
  }
}

const deviationThresholdDirty = computed(() => {
  const raw = String(deviationThresholdPercent.value).trim()
  const percent = Number(raw)
  return Boolean(raw) && Number.isFinite(percent) && percent >= 0 && percent !== savedDeviationThresholdPercent.value
})

function formatDeviationThresholdPercent(value: number) {
  return Number.isInteger(value) ? String(value) : String(Number(value.toFixed(4)))
}

function onDeviationThresholdInput(value: string | number) {
  const raw = String(value).trim()
  const percent = Number(raw)
  if (!raw || !Number.isFinite(percent) || percent < 0) {
    appStore.showError('偏差阈值必须是大于等于 0 的数字')
    deviationThresholdPercent.value = savedDeviationThresholdPercent.value
    return
  }
  deviationThresholdPercent.value = percent
}

async function saveCostDeviationThreshold() {
  const raw = String(deviationThresholdPercent.value).trim()
  const percent = Number(raw)
  if (!raw || !Number.isFinite(percent) || percent < 0) {
    appStore.showError('偏差阈值必须是大于等于 0 的数字')
    deviationThresholdPercent.value = savedDeviationThresholdPercent.value
    return
  }

  deviationThresholdSaveLoading.value = true
  try {
    const value = percent / 100
    await supplierProvidersAPI.updateCostDeviationSettings(value)
    deviationThreshold.value = value
    savedDeviationThresholdPercent.value = percent
    deviationThresholdPercent.value = percent
    appStore.showSuccess(`偏差阈值已保存为 ${formatDeviationThresholdPercent(percent)}%`)
  } catch (err) {
    appStore.showError(errorMessage(err, '保存成本偏差阈值失败'))
  } finally {
    deviationThresholdSaveLoading.value = false
  }
}

async function fetchSingleDayCost() {
  const providerId = typeof costTrendProviderId.value === 'number' ? costTrendProviderId.value : 0
  if (!providerId) {
    appStore.showWarning('请先在上方选择供应商')
    return
  }
  costSingleDayLoading.value = true
  let terminalOk: boolean | null = null
  let terminalMessage = ''
  try {
    // 使用流式接口避免 axios 30s 超时导致前端先断连：
    // 上游成本接口不稳定时由后端继续走余额差保底估算，页面只跟随进度事件。
    await streamSupplierProviderSync(providerId, 'cost', {
      params: { date: costSingleDay.value },
      onEvent: event => {
        if (event.stage === 'done' || event.stage === 'error') {
          terminalOk = event.ok !== false
          terminalMessage = event.message || ''
        }
      },
    })
    if (terminalOk === false || terminalOk === null) {
      appStore.showError(terminalMessage || '获取指定日期成本失败')
    } else {
      const message = terminalMessage ? `：${terminalMessage}` : ''
      appStore.showSuccess(`已获取 ${costSingleDay.value} 成本${message}`)
    }
  } catch (err) {
    appStore.showError(errorMessage(err, '获取指定日期成本失败'))
  } finally {
    costSingleDayLoading.value = false
  }
  await loadCostTrendData()
}

async function loadBalanceSummary() {
  balanceSummaryLoading.value = true
  try {
    balanceSummary.value = await supplierProvidersAPI.getBalanceSummary()
  } catch (err) {
    appStore.showError(errorMessage(err, '加载余额汇总失败'))
  } finally {
    balanceSummaryLoading.value = false
  }
}

async function loadCostAttributionSummary() {
  costAttributionLoading.value = true
  try {
    const result = await listAccountCostAttribution({ only_abnormal: false })
    costAttributionSummary.value = result.summary || null
    costAttributionDate.value = result.date || ''
  } catch {
    costAttributionSummary.value = null
  } finally {
    costAttributionLoading.value = false
  }
}

async function refreshSummaryPanel() {
  await Promise.all([loadBalanceSummary(), loadCostAttributionSummary()])
}

function notifyCostBackfillResult(result: SupplierProviderCostBackfillResult) {
  const success = Number(result?.success_count || 0)
  const failed = Number(result?.failed_count || 0)
  const skipped = Number(result?.skipped_count || 0)
  const providers = Number(result?.provider_count || 0)
  const days = Number(result?.day_count || 0)
  const rangeText = `${result?.start_date || costTrendStartDate.value} ~ ${result?.end_date || costTrendEndDate.value}`
  const message = `上游成本回补完成（${rangeText}，${providers} 个供应商 × ${days} 天）：成功 ${success}，跳过 ${skipped}，失败 ${failed}`
  if (failed > 0 && success === 0) {
    appStore.showError(message)
    return
  }
  if (failed > 0 || skipped > 0) {
    appStore.showWarning(message)
    return
  }
  appStore.showSuccess(message)
}


function selectProviderForDetail(provider: SupplierProvider) {
  selectedProvider.value = provider
  // 点击列表行时同步成本对比范围，便于按供应商查看
  if (costTrendProviderId.value !== provider.id) {
    costTrendProviderId.value = provider.id
    void loadCostTrendData()
  }
}

function openAllRechargeHistory() {
  rechargeDialogProviderId.value = undefined
  rechargeDialogProviderName.value = ''
  rechargeDialogVisible.value = true
}

function openProviderRechargeHistory(provider: SupplierProvider) {
  rechargeDialogProviderId.value = provider.id
  rechargeDialogProviderName.value = provider.name
  rechargeDialogVisible.value = true
}

async function openAuthHistory(provider: SupplierProvider) {
  authProvider.value = provider
  authDialogVisible.value = true
  authEventFilter.value = ''
  authHistory.value = { items: [], total: 0, page: 1, page_size: 20 }
  authStatus.value = null
  await reloadAuthData()
}

function closeAuthHistory() {
  authDialogVisible.value = false
  authProvider.value = null
  authStatus.value = null
  authHistory.value = { items: [], total: 0, page: 1, page_size: 20 }
}

async function openSyncRuns(provider: SupplierProvider) {
  syncRunsDialog.providerID = provider.id
  syncRunsDialog.providerName = provider.name
  syncRunsDialog.page = 1
  syncRunsDialog.total = 0
  syncRunsDialog.items = []
  syncRunsDialog.visible = true
  await loadSyncRuns()
}

function closeSyncRunsDialog() {
  syncRunsDialog.visible = false
  syncRunsDialog.providerID = 0
  syncRunsDialog.providerName = ''
  syncRunsDialog.items = []
}

async function loadSyncRuns() {
  if (!syncRunsDialog.providerID) return
  syncRunsDialog.loading = true
  try {
    const result = await supplierProvidersAPI.listSyncRuns(syncRunsDialog.providerID, {
      page: syncRunsDialog.page,
      page_size: syncRunsDialog.pageSize,
    })
    syncRunsDialog.items = result.items || []
    syncRunsDialog.total = result.total || 0
  } catch (err) {
    appStore.showError(errorMessage(err, '加载供应商同步记录失败'))
  } finally {
    syncRunsDialog.loading = false
  }
}

function changeSyncRunsPage(delta: number) {
  const next = syncRunsDialog.page + delta
  if (next < 1 || next * syncRunsDialog.pageSize > syncRunsDialog.total) return
  syncRunsDialog.page = next
  void loadSyncRuns()
}

function syncRunStatusLabel(value: string): string {
  return ({ success: '成功', failed: '失败', partial: '部分成功', running: '进行中', skipped: '已跳过' } as Record<string, string>)[value] || value || '—'
}

function syncRunTone(value: string): Tone {
  if (value === 'success') return 'good'
  if (value === 'failed') return 'bad'
  if (value === 'partial') return 'warn'
  return 'info'
}

async function reloadAuthData() {
  if (!authProvider.value) return
  authLoading.value = true
  try {
    // 先读状态（可能回补 cache_hit），再读历史，避免并行时历史漏掉刚写入的事件
    const status = await supplierProvidersAPI.getAuthStatus(authProvider.value.id)
    authStatus.value = status
    const history = await supplierProvidersAPI.listAuthHistory(authProvider.value.id, {
      page: authHistory.value.page,
      page_size: authHistory.value.page_size,
      event_type: authEventFilter.value || '',
    })
    authHistory.value = history
  } catch (err) {
    error.value = errorMessage(err, '加载供应商登录记录失败')
  } finally {
    authLoading.value = false
  }
}

async function reloadAuthHistory() {
  authHistory.value.page = 1
  await reloadAuthData()
}

async function changeAuthPage(offset: number) {
  authHistory.value.page = Math.max(1, authHistory.value.page + offset)
  await reloadAuthData()
}

function formatAuthTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN', { hour12: false })
}

// sessionDetailTime 渲染上游会话时间。Go 的零值时间会序列化成 0001-01-01，
// 直接格式化会显示成公元 1 年，因此这里统一当作「上游未提供」处理。
function sessionDetailTime(value?: string): string {
  if (!value || value.startsWith('0001-01-01')) return '—'
  return formatAuthTime(value)
}

function formatDuration(seconds: number): string {
  const value = Math.max(0, Number(seconds || 0))
  if (value <= 0) return '0 秒'
  if (value < 60) return `${Math.floor(value)} 秒`
  if (value < 3600) return `${Math.floor(value / 60)} 分 ${Math.floor(value % 60)} 秒`
  return `${Math.floor(value / 3600)} 小时 ${Math.floor((value % 3600) / 60)} 分`
}

function authCacheLabel(status: string): string {
  return ({ cached: '已缓存', missing: '未缓存', expired: '已失效', error: '缓存异常' } as Record<string, string>)[status] || status || '未知'
}

function authEventLabel(value: string): string {
  return ({
    cache_hit: '缓存命中', cache_miss: '缓存未命中', login_success: '登录成功', login_failed: '登录失败',
    refresh_success: '刷新成功', refresh_failed: '刷新失败',
    cache_invalidated: '缓存失效', cache_error: '缓存异常', success: '成功', failed: '失败', miss: '未命中',
    invalidated: '已失效', unavailable: '不可用',
  } as Record<string, string>)[value] || value || '—'
}

function authSourceLabel(value: string): string {
  return ({ sync: '同步任务', endpoint_test: '接口测试', manual: '手动操作', unknown: '未知来源' } as Record<string, string>)[value] || value
}

function authRateText(part: number, total: number): string {
  const safeTotal = Number(total || 0)
  if (safeTotal <= 0) return '—'
  return `${((Number(part || 0) / safeTotal) * 100).toFixed(0)}%`
}

function authLoginToneClass(summary: { login_count: number; login_success_count: number; login_failure_count: number }): string {
  if (!summary.login_count) return 'tone-slate'
  if (summary.login_failure_count <= 0) return 'tone-green'
  const rate = summary.login_success_count / summary.login_count
  if (rate >= 0.8) return 'tone-green'
  if (rate >= 0.5) return 'tone-amber'
  return 'tone-red'
}

function authRefreshToneClass(summary: { refresh_count: number; refresh_success_count: number; refresh_failure_count: number }): string {
  if (!summary.refresh_count) return 'tone-slate'
  if (summary.refresh_failure_count <= 0) return 'tone-green'
  const rate = summary.refresh_success_count / summary.refresh_count
  if (rate >= 0.8) return 'tone-green'
  if (rate >= 0.5) return 'tone-amber'
  return 'tone-red'
}

function authCacheToneClass(status: string): string {
  return ({
    cached: 'tone-green',
    missing: 'tone-amber',
    expired: 'tone-amber',
    error: 'tone-red',
  } as Record<string, string>)[status] || 'tone-slate'
}

function authEventTone(value: string): string {
  return ({
    login_success: 'good',
    refresh_success: 'good',
    success: 'good',
    cache_hit: 'info',
    login_failed: 'bad',
    refresh_failed: 'bad',
    failed: 'bad',
    cache_error: 'bad',
    unavailable: 'bad',
    cache_miss: 'warn',
    miss: 'warn',
    cache_invalidated: 'warn',
    invalidated: 'warn',
  } as Record<string, string>)[value] || ''
}

function authEventToneClass(value: string): string {
  const tone = authEventTone(value)
  if (tone === 'good') return 'tone-green'
  if (tone === 'bad') return 'tone-red'
  if (tone === 'warn') return 'tone-amber'
  if (tone === 'info') return 'tone-cyan'
  return 'tone-slate'
}

function authSourceTone(value: string): string {
  return ({
    sync: 'info',
    endpoint_test: 'warn',
    manual: 'good',
    unknown: '',
  } as Record<string, string>)[value] || ''
}

function authHttpTone(status?: number | string): string {
  const code = Number(status || 0)
  if (!code) return ''
  if (code >= 200 && code < 300) return 'good'
  if (code >= 400) return 'bad'
  return 'warn'
}

function authDurationTone(durationMs?: number): string {
  const value = Number(durationMs || 0)
  if (value <= 0) return ''
  if (value <= 800) return 'fast'
  if (value <= 3000) return 'normal'
  return 'slow'
}

async function refreshProvidersView() {
  await Promise.all([loadProviders(), loadCostTrendData(), loadCostBreakdownData(), refreshSummaryPanel()])
}

function formatCostTrendLabel(date: string) {
  const parts = String(date || '').split('-')
  if (parts.length >= 3) return `${Number(parts[1])}/${Number(parts[2])}`
  return date
}

function openCreate() {
  editingProvider.value = null
  Object.assign(form, emptyForm())
  if (!form.provider_type && enabledProviderTypes.value[0]) form.provider_type = enabledProviderTypes.value[0].code
  applySelectedTypeTemplate(false)
  modalVisible.value = true
}

function openEdit(provider: SupplierProvider) {
  editingProvider.value = provider
  Object.assign(form, {
    code: provider.code,
    name: provider.name,
    provider_type: provider.provider_type,
    newapi_auth_mode: provider.newapi_auth_mode || 'auto',
    base_url: provider.base_url,
    login_url: provider.login_url,
    api_keys_url: provider.api_keys_url,
    groups_url: provider.groups_url,
    available_groups_url: provider.available_groups_url,
    balance_url: provider.balance_url,
    usage_cost_url: provider.usage_cost_url,
    group_cost_url: provider.group_cost_url,
    monitor_url: provider.monitor_url,
    email: provider.email,
    username: provider.username,
    password: '',
    account_name_prefix: provider.account_name_prefix,
    temp_disable_minutes: provider.temp_disable_minutes,
    account_rate_multiplier_scale: provider.account_rate_multiplier_scale || 1,
    sort_order: provider.sort_order,
    enabled: provider.enabled,
    turnstile_enabled: Boolean(provider.turnstile_enabled),
    is_default: provider.is_default,
  })
  modalVisible.value = true
}

function closeModal() {
  modalVisible.value = false
}

function openCreateProviderType() {
  newProviderType()
  createTypeVisible.value = true
}

function closeCreateProviderType() {
  createTypeVisible.value = false
}

function openTypeManager() {
  typeManagerVisible.value = true
  if (providerTypes.value.length) editProviderType(providerTypes.value[0])
  else newProviderType()
}

function closeTypeManager() {
  typeManagerVisible.value = false
}

function newProviderType() {
  editingProviderType.value = null
  Object.assign(typeForm, emptyTypeForm())
}

function editProviderType(providerType: SupplierProviderType) {
  editingProviderType.value = providerType
  Object.assign(typeForm, {
    code: providerType.code,
    name: providerType.name,
    login_url: providerType.login_url,
    api_keys_url: providerType.api_keys_url,
    groups_url: providerType.groups_url,
    available_groups_url: providerType.available_groups_url,
    balance_url: providerType.balance_url,
    usage_cost_url: providerType.usage_cost_url,
    group_cost_url: providerType.group_cost_url,
    monitor_url: providerType.monitor_url,
    enabled: providerType.enabled,
    sort_order: providerType.sort_order,
  })
}

async function submitNewProviderType() {
  const payload = normalizeTypePayload(typeForm)
  try {
    await supplierProviderTypesAPI.create(payload)
    appStore.showSuccess('供应商类型已创建')
    await loadProviderTypes()
    createTypeVisible.value = false
  } catch (err) {
    appStore.showError(errorMessage(err, '创建供应商类型失败'))
  }
}

async function submitProviderType() {
  const payload = normalizeTypePayload(typeForm)
  try {
    if (editingProviderType.value) {
      await supplierProviderTypesAPI.update(editingProviderType.value.id, payload)
      appStore.showSuccess('供应商类型已更新')
    } else {
      await supplierProviderTypesAPI.create(payload)
      appStore.showSuccess('供应商类型已创建')
    }
    await loadProviderTypes()
    const refreshed = providerTypes.value.find(type => type.code === payload.code) || null
    if (refreshed) editProviderType(refreshed)
  } catch (err) {
    appStore.showError(errorMessage(err, '保存供应商类型失败'))
  }
}

async function removeProviderType(providerType: SupplierProviderType) {
  if (!window.confirm(`确认删除供应商类型「${providerType.name}」？`)) return
  try {
    await supplierProviderTypesAPI.delete(providerType.id)
    appStore.showSuccess('供应商类型已删除')
    await loadProviderTypes()
    if (providerTypes.value.length) editProviderType(providerTypes.value[0])
    else newProviderType()
  } catch (err) {
    appStore.showError(errorMessage(err, '删除供应商类型失败'))
  }
}

function providerUpdatePayload(provider: SupplierProvider, enabled: boolean): SupplierProviderUpsertPayload {
  return normalizePayload({
    code: provider.code,
    name: provider.name,
    provider_type: provider.provider_type,
    newapi_auth_mode: provider.newapi_auth_mode || 'auto',
    base_url: provider.base_url,
    login_url: provider.login_url,
    api_keys_url: provider.api_keys_url,
    groups_url: provider.groups_url,
    available_groups_url: provider.available_groups_url,
    balance_url: provider.balance_url,
    usage_cost_url: provider.usage_cost_url,
    group_cost_url: provider.group_cost_url,
    monitor_url: provider.monitor_url,
    email: provider.email,
    username: provider.username,
    password: '',
    account_name_prefix: provider.account_name_prefix,
    temp_disable_minutes: provider.temp_disable_minutes,
    account_rate_multiplier_scale: provider.account_rate_multiplier_scale || 1,
    sort_order: provider.sort_order,
    enabled,
    turnstile_enabled: Boolean(provider.turnstile_enabled),
    is_default: provider.is_default,
  })
}

async function updateProviderEnabled(provider: SupplierProvider, enabled: boolean) {
  if (updatingProviderIDs.value.has(provider.id) || provider.enabled === enabled) return

  const previousEnabled = provider.enabled
  provider.enabled = enabled
  updatingProviderIDs.value = new Set(updatingProviderIDs.value).add(provider.id)
  try {
    await supplierProvidersAPI.update(provider.id, providerUpdatePayload(provider, enabled))
    appStore.showSuccess(enabled ? '供应商已启用' : '供应商已停用')
    await loadProviders()
  } catch (err) {
    provider.enabled = previousEnabled
    appStore.showError(errorMessage(err, '更新供应商运行状态失败'))
  } finally {
    const next = new Set(updatingProviderIDs.value)
    next.delete(provider.id)
    updatingProviderIDs.value = next
  }
}

async function submitProvider() {
  const payload = normalizePayload(form)
  try {
    if (editingProvider.value) {
      await supplierProvidersAPI.update(editingProvider.value.id, payload)
      appStore.showSuccess('供应商已更新')
    } else {
      await supplierProvidersAPI.create(payload)
      appStore.showSuccess('供应商已创建')
    }
    modalVisible.value = false
    await loadProviders()
  } catch (err) {
    appStore.showError(errorMessage(err, '保存供应商失败'))
  }
}

async function makeDefault(provider: SupplierProvider) {
  try {
    await supplierProvidersAPI.setDefault(provider.id)
    appStore.showSuccess('默认供应商已更新')
    await loadProviders()
  } catch (err) {
    appStore.showError(errorMessage(err, '设置默认供应商失败'))
  }
}

async function removeProvider(provider: SupplierProvider) {
  if (!window.confirm(`确认删除供应商「${provider.name}」？`)) return
  try {
    await supplierProvidersAPI.delete(provider.id)
    appStore.showSuccess('供应商已删除')
    if (selectedProvider.value?.id === provider.id) selectedProvider.value = null
    await loadProviders()
  } catch (err) {
    appStore.showError(errorMessage(err, '删除供应商失败'))
  }
}

function syncProgressKey(providerID: number, scope: SupplierSyncScope): string {
  return `${providerID}:${scope}`
}

function resetSyncProgress(provider: SupplierProvider, scope: SupplierSyncScope): void {
  const key = syncProgressKey(provider.id, scope)
  syncProgressStates.value = {
    ...syncProgressStates.value,
    [key]: { scope, running: true, events: [], finalOk: null },
  }
}

function appendSyncProgress(provider: SupplierProvider, scope: SupplierSyncScope, event: SupplierSyncProgressEvent): void {
  const key = syncProgressKey(provider.id, scope)
  const previous = syncProgressStates.value[key] || { scope, running: true, events: [], finalOk: null }
  const failed = event.stage === 'error' || event.ok === false
  const terminal = event.stage === 'done' || event.stage === 'error'
  syncProgressStates.value = {
    ...syncProgressStates.value,
    [key]: {
      ...previous,
      scope,
      running: terminal ? false : previous.running,
      events: [...previous.events, event],
      finalOk: terminal ? !failed : failed ? false : previous.finalOk,
    },
  }
}

function appendLocalSyncProgressError(provider: SupplierProvider, scope: SupplierSyncScope, message: string): void {
  appendSyncProgress(provider, scope, {
    stage: 'error',
    message,
    ok: false,
    time: new Date().toISOString(),
  })
}

function syncProgressEntries(provider: SupplierProvider): SupplierSyncProgressState[] {
  return syncProgressScopes
    .map(scope => syncProgressStates.value[syncProgressKey(provider.id, scope)])
    .filter((state): state is SupplierSyncProgressState => Boolean(state))
}

function syncProgressSteps(events: SupplierSyncProgressEvent[]): SupplierSyncProgressEvent[] {
  const latestByStage = new Map<SupplierSyncProgressStage, SupplierSyncProgressEvent>()
  for (const event of events) latestByStage.set(event.stage, event)
  return [...latestByStage.values()].sort((left, right) => syncStageOrder[left.stage] - syncStageOrder[right.stage])
}

function syncStageLabel(stage: SupplierSyncProgressStage): string {
  return syncStageLabels[stage]
}

function syncProgressEventStatus(event: SupplierSyncProgressEvent): 'running' | 'success' | 'failed' {
  if (event.stage === 'error' || event.ok === false) return 'failed'
  if (event.stage === 'done' || event.ok === true) return 'success'
  return 'running'
}

function syncProgressEventClass(event: SupplierSyncProgressEvent): string {
  return `sp-sync-progress-${syncProgressEventStatus(event)}`
}

function syncProgressEventGlyph(event: SupplierSyncProgressEvent): string {
  const status = syncProgressEventStatus(event)
  if (status === 'failed') return '×'
  if (status === 'success') return '✓'
  return '…'
}

function syncProgressStatus(state: SupplierSyncProgressState): 'running' | 'success' | 'failed' {
  if (state.running || state.finalOk === null) return 'running'
  return state.finalOk ? 'success' : 'failed'
}

function syncProgressStatusClass(state: SupplierSyncProgressState): string {
  return `sp-sync-progress-${syncProgressStatus(state)}`
}

function syncProgressStatusLabel(state: SupplierSyncProgressState): string {
  const status = syncProgressStatus(state)
  if (status === 'failed') return '失败'
  if (status === 'success') return '已完成'
  return '进行中'
}

function syncProgressFailureMessage(state: SupplierSyncProgressState): string {
  const event = [...state.events].reverse().find(item => syncProgressEventStatus(item) === 'failed')
  return event?.message || ''
}

function syncProgressStatusDetail(state: SupplierSyncProgressState): string {
  if (state.running) return state.events.at(-1)?.message || '正在建立实时进度连接…'
  if (state.finalOk === false) return syncProgressFailureMessage(state) || '同步未完成，请查看失败阶段'
  return state.events.at(-1)?.message || '同步已完成'
}

async function syncProviderData(provider: SupplierProvider, scope: SupplierSyncScope) {
  if (scope === 'all') selectedProvider.value = provider
  if (!provider.enabled) {
    appStore.showWarning(supplierProviderDisabledSyncMessage)
    return
  }
  if (isProviderSyncing(provider)) return

  const key = syncProgressKey(provider.id, scope)
  syncingKeys.value = new Set(syncingKeys.value).add(key)
  resetSyncProgress(provider, scope)
  let sawTerminalEvent = false

  try {
    await streamSupplierProviderSync(provider.id, scope, {
      onEvent: event => {
        if (event.stage === 'done' || event.stage === 'error') sawTerminalEvent = true
        appendSyncProgress(provider, scope, event)
      },
    })

    if (!sawTerminalEvent) {
      const message = '同步进度流在完成前断开'
      appendLocalSyncProgressError(provider, scope, message)
      appStore.showError(message)
    } else {
      const progress = syncProgressStates.value[key]
      if (progress?.finalOk === false) {
        appStore.showError(syncProgressFailureMessage(progress) || syncResultText('failed', scope))
      } else {
        appStore.showSuccess(syncResultText('success', scope))
      }
    }
  } catch (err) {
    const message = errorMessage(err, '同步供应商失败')
    appendLocalSyncProgressError(provider, scope, message)
    appStore.showError(message)
  } finally {
    const next = new Set(syncingKeys.value)
    next.delete(key)
    syncingKeys.value = next
  }

  try {
    await loadProviders()
  } catch (err) {
    appStore.showError(errorMessage(err, '刷新供应商列表失败'))
  }
}

function isSyncing(provider: SupplierProvider, scope: SupplierSyncScope): boolean {
  return syncingKeys.value.has(syncProgressKey(provider.id, scope))
}

function isProviderSyncing(provider: SupplierProvider): boolean {
  return syncProgressScopes.some(scope => isSyncing(provider, scope))
}

async function testProviderEndpointData(provider: SupplierProvider, scope: SupplierDiagnosticScope) {
  const key = `${provider.id}:${scope}`
  if (testingKeys.value.has(key)) return
  testingKeys.value = new Set(testingKeys.value).add(key)
  try {
    testResult.value = await testProviderEndpoint(provider.id, scope)
    testResultVisible.value = true
  } catch (err) {
    appStore.showError(errorMessage(err, '测试供应商接口失败'))
  } finally {
    const next = new Set(testingKeys.value)
    next.delete(key)
    testingKeys.value = next
  }
}

function isRefreshingToken(provider: SupplierProvider): boolean {
  return refreshingTokenIDs.value.has(provider.id)
}

function usesCookieSession(provider: SupplierProvider): boolean {
  return provider.provider_type === 'newapi' && provider.newapi_auth_mode === 'cookie_session'
}

function newAPIAuthActionLabel(provider: SupplierProvider): string {
  return usesCookieSession(provider) ? '重新登录' : '刷新 Token'
}

function newAPIAuthActionLoadingLabel(provider: SupplierProvider): string {
  return usesCookieSession(provider) ? '登录中' : '刷新中'
}

function authProgressStatusLabel(status: 'running' | 'success' | 'failed'): string {
  if (status === 'success') return '已完成'
  if (status === 'failed') return '失败'
  return '进行中'
}

function closeAuthProgressDialog() {
  if (authProgressDialog.status === 'running') return
  authProgressDialog.visible = false
}

// runSupplierAuthAction 通过 SSE 展示手动刷新 Token / 强制重新登录的真实阶段，只刷新凭据、不执行同步。
async function runSupplierAuthAction(provider: SupplierProvider, action: SupplierAuthStreamAction) {
  if (!supportsAuthActions(provider) || refreshingTokenIDs.value.has(provider.id)) return
  refreshingTokenIDs.value = new Set(refreshingTokenIDs.value).add(provider.id)
  const cookieSession = usesCookieSession(provider)
  const title = action === 'relogin' ? '重新登录' : cookieSession ? '刷新登录会话' : '刷新 Token'
  const fallbackError = action === 'relogin' || cookieSession ? '重新登录失败' : '刷新 Token 失败'
  authProgressDialog.title = title
  authProgressDialog.providerName = provider.name
  authProgressDialog.summary = '正在建立实时进度连接…'
  authProgressDialog.status = 'running'
  authProgressDialog.events = []
  authProgressDialog.visible = true

  let terminalMessage = ''
  let sawTerminalEvent = false
  let terminalFailed = false
  try {
    await streamSupplierProviderAuth(provider.id, action, {
      onEvent: event => {
        authProgressDialog.events = [...authProgressDialog.events, event]
        authProgressDialog.summary = event.message
        if (event.stage === 'done') {
          sawTerminalEvent = true
          authProgressDialog.status = 'success'
          terminalMessage = event.message
        } else if (event.stage === 'error') {
          sawTerminalEvent = true
          terminalFailed = true
          authProgressDialog.status = 'failed'
          terminalMessage = event.message
        }
      },
    })
    if (!sawTerminalEvent) {
      const message = '登录进度流在完成前断开'
      authProgressDialog.events = [...authProgressDialog.events, {
        stage: 'error', message, ok: false, time: new Date().toISOString(),
      }]
      authProgressDialog.status = 'failed'
      authProgressDialog.summary = message
      appStore.showError(message)
      return
    }
    if (terminalFailed) {
      appStore.showError(terminalMessage || fallbackError)
    } else {
      appStore.showSuccess(terminalMessage || (action === 'relogin' ? '重新登录成功' : 'Token 刷新成功'))
      await loadProviders()
    }
  } catch (err) {
    const message = errorMessage(err, fallbackError)
    authProgressDialog.events = [...authProgressDialog.events, {
      stage: 'error', message, ok: false, time: new Date().toISOString(),
    }]
    authProgressDialog.status = 'failed'
    authProgressDialog.summary = message
    appStore.showError(message)
  } finally {
    const next = new Set(refreshingTokenIDs.value)
    next.delete(provider.id)
    refreshingTokenIDs.value = next
  }
}

async function refreshProviderToken(provider: SupplierProvider) {
  await runSupplierAuthAction(provider, 'refresh-token')
}

// reloginProvider 强制用密码重新登录 New API 供应商，只刷新本地会话凭据，不执行同步。
async function reloginProvider(provider: SupplierProvider) {
  await runSupplierAuthAction(provider, 'relogin')
}

function isTesting(provider: SupplierProvider, scope: SupplierDiagnosticScope): boolean {
  return testingKeys.value.has(`${provider.id}:${scope}`)
}

function closeTestResult() {
  testResultVisible.value = false
}

function syncResultText(status: string, scope: SupplierSyncScope): string {
  const label: Record<SupplierSyncScope, string> = {
    accounts: 'API Key',
    groups: '分组',
    balance: '余额',
    cost: '成本',
    monitor: '监控',
    all: '全部数据',
  }
  if (status === 'partial') return `${label[scope]}部分同步失败`
  if (status === 'failed') return `${label[scope]}同步失败`
  return `${label[scope]}同步完成`
}

function scopeLabel(scope: string): string {
  const label: Record<string, string> = {
    accounts: 'API Key',
    groups: '分组',
    balance: '余额',
    cost: '成本',
    monitor: '监控',
    all: '全部数据',
  }
  return label[scope] || scope
}

function formatDiagnosticJSON(value: unknown): string {
  if (value === undefined || value === null || value === '') return '无解析结果'
  try {
    return JSON.stringify(value, null, 2)
  } catch {
    return String(value)
  }
}

function toNumber(value: string | number, fallback: number): number {
  const next = Number(value)
  return Number.isFinite(next) ? next : fallback
}

function normalizePayload(payload: SupplierProviderUpsertPayload): SupplierProviderUpsertPayload {
  const normalizedProviderType = payload.provider_type.trim()
  return {
    ...payload,
    code: payload.code.trim(),
    name: payload.name.trim(),
    provider_type: normalizedProviderType,
    newapi_auth_mode: normalizedProviderType === 'newapi' ? payload.newapi_auth_mode || 'auto' : 'auto',
    base_url: payload.base_url.trim(),
    login_url: payload.login_url?.trim() || '',
    api_keys_url: payload.api_keys_url?.trim() || '',
    groups_url: payload.groups_url?.trim() || '',
    available_groups_url: payload.groups_url?.trim() || '',
    balance_url: payload.balance_url?.trim() || '',
    usage_cost_url: payload.usage_cost_url?.trim() || '',
    group_cost_url: payload.group_cost_url?.trim() || '',
    monitor_url: payload.monitor_url?.trim() || '',
    email: normalizedProviderType === 'sub2api' ? payload.email?.trim() || '' : '',
    username: normalizedProviderType === 'sub2api' ? '' : payload.username?.trim() || '',
    password: payload.password?.trim() || '',
    account_name_prefix: payload.account_name_prefix?.trim() || '',
    temp_disable_minutes: Number(payload.temp_disable_minutes || 0),
    account_rate_multiplier_scale: Number(payload.account_rate_multiplier_scale || 1),
    sort_order: Number(payload.sort_order || 0),
    enabled: Boolean(payload.enabled),
    turnstile_enabled: Boolean(payload.turnstile_enabled),
    is_default: Boolean(payload.is_default),
  }
}

function normalizeTypePayload(payload: SupplierProviderTypeUpsertPayload): SupplierProviderTypeUpsertPayload {
  return {
    code: payload.code.trim(),
    name: payload.name.trim(),
    login_url: payload.login_url?.trim() || '',
    api_keys_url: payload.api_keys_url?.trim() || '',
    groups_url: payload.groups_url?.trim() || '',
    available_groups_url: payload.groups_url?.trim() || '',
    balance_url: payload.balance_url?.trim() || '',
    usage_cost_url: payload.usage_cost_url?.trim() || '',
    group_cost_url: payload.group_cost_url?.trim() || '',
    monitor_url: payload.monitor_url?.trim() || '',
    enabled: Boolean(payload.enabled),
    sort_order: Number(payload.sort_order || 0),
  }
}

function applySelectedTypeTemplate(overwrite: boolean) {
  const providerType = providerTypes.value.find(type => type.code === form.provider_type)
  if (!providerType) return
  applyTemplateField('login_url', providerType.login_url, overwrite)
  applyTemplateField('api_keys_url', providerType.api_keys_url, overwrite)
  applyTemplateField('groups_url', providerType.groups_url, overwrite)
  applyTemplateField('balance_url', providerType.balance_url, overwrite)
  applyTemplateField('usage_cost_url', providerType.usage_cost_url, overwrite)
  applyTemplateField('group_cost_url', providerType.group_cost_url, overwrite)
  applyTemplateField('monitor_url', providerType.monitor_url, overwrite)
}

function applyTemplateField(field: keyof Pick<SupplierProviderUpsertPayload, 'login_url' | 'api_keys_url' | 'groups_url' | 'balance_url' | 'usage_cost_url' | 'group_cost_url' | 'monitor_url'>, value: string, overwrite: boolean) {
  if (!value) return
  if (overwrite || !String(form[field] || '').trim()) form[field] = value
}

function riskWeight(provider: SupplierProvider): number {
  const risk = provider.risk_level === 'critical' ? 400 : provider.risk_level === 'high' ? 300 : provider.risk_level === 'medium' ? 150 : 0
  const balance = isLowBalance(provider) ? 80 : 0
  const sync = provider.sync_status === 'failed' ? 60 : 0
  return risk + balance + sync + provider.rate_risk_count
}

function handleProviderSort(key: string, order: 'asc' | 'desc') {
  providerSortKey.value = key
  providerSortOrder.value = order
}

function compareProviders(left: SupplierProvider, right: SupplierProvider, key: string, order: 'asc' | 'desc'): number {
  if (key === 'last_sync_at') {
    const leftTimestamp = timestampValue(left.last_sync_at)
    const rightTimestamp = timestampValue(right.last_sync_at)
    if (leftTimestamp === null && rightTimestamp === null) return left.id - right.id
    if (leftTimestamp === null) return 1
    if (rightTimestamp === null) return -1
    const comparison = leftTimestamp - rightTimestamp
    return comparison === 0 ? left.id - right.id : comparison * sortDirection(order)
  }

  let comparison = 0
  switch (key) {
    case 'name':
      comparison = left.name.localeCompare(right.name, 'zh-CN')
      break
    case 'status':
      comparison = riskWeight(left) - riskWeight(right)
      break
    case 'account_counts':
      comparison = numericValue(left.valid_account_count) - numericValue(right.valid_account_count)
        || numericValue(left.schedulable_account_count) - numericValue(right.schedulable_account_count)
      break
    case 'today_cost':
      comparison = numericValue(left.today_cost) - numericValue(right.today_cost)
      break
    case 'current_balance':
      comparison = numericValue(left.current_balance) - numericValue(right.current_balance)
      break
  }
  return comparison === 0 ? left.id - right.id : comparison * sortDirection(order)
}

function sortDirection(order: 'asc' | 'desc'): number {
  return order === 'asc' ? 1 : -1
}

function timestampValue(value?: string): number | null {
  if (!value) return null
  const timestamp = new Date(value).getTime()
  return Number.isNaN(timestamp) ? null : timestamp
}

function openProviderHomepage(provider: SupplierProvider) {
  const url = provider.base_url?.trim()
  if (!url) return
  window.open(url, '_blank', 'noopener,noreferrer')
}

const PROVIDER_NAME_TYPE_CLASSES: Record<string, string> = {
  sub2api: 'type-sub2api',
  newapi: 'type-newapi',
}

function providerNameTypeClass(providerType?: string): string {
  const normalized = providerType?.trim().toLowerCase() || ''
  if (PROVIDER_NAME_TYPE_CLASSES[normalized]) {
    return PROVIDER_NAME_TYPE_CLASSES[normalized]
  }
  // 未知类型使用随机色类，具体颜色由 providerNameTypeStyle 按类型稳定哈希生成
  return normalized ? 'type-random' : 'type-default'
}

function providerNameTypeStyle(providerType?: string): Record<string, string> | undefined {
  const normalized = providerType?.trim().toLowerCase() || ''
  if (!normalized || PROVIDER_NAME_TYPE_CLASSES[normalized]) return undefined
  let hash = 0
  for (let i = 0; i < normalized.length; i += 1) {
    hash = ((hash << 5) - hash + normalized.charCodeAt(i)) | 0
  }
  const hue = Math.abs(hash) % 360
  return { color: `hsl(${hue} 62% 42%)` }
}

function statusTone(provider: SupplierProvider): Tone {
  if (!provider.enabled) return ''
  if (provider.reauth_required) return 'bad'
  if (['critical', 'high'].includes(provider.risk_level)) return 'bad'
  if (provider.risk_level === 'medium' || isLowBalance(provider)) return 'warn'
  if (provider.sync_status === 'failed') return 'info'
  return 'good'
}

function statusText(provider: SupplierProvider): string {
  if (!provider.enabled) return provider.disabled_reason ? '已停用（登录失败）' : '已停用'
  if (provider.reauth_required) return '需重新登录'
  if (provider.risk_level === 'critical') return '严重风险'
  if (provider.risk_level === 'high') return '高风险'
  if (provider.risk_level === 'medium') return '需关注'
  if (provider.status && provider.status !== 'unknown') return provider.status
  return provider.is_default ? '默认启用' : '启用'
}

function supportsAuthActions(provider: SupplierProvider): boolean {
  return ['newapi', 'sub2api'].includes(provider.provider_type)
}

function reauthReasonText(provider: SupplierProvider): string {
  const reason = (provider.reauth_reason || '').replace(/\s+/g, ' ').trim()
  return reason || '上游登录会话已失效；请手动刷新 Token 或重新登录'
}


function balanceText(provider: SupplierProvider): string {
  return currency(provider.current_balance)
}

function isLowBalance(provider: SupplierProvider): boolean {
  return typeof provider.estimated_days === 'number' && provider.estimated_days < 3
}

function isBalanceWarning(provider: SupplierProvider): boolean {
  return numericValue(provider.current_balance) < 10
}

const AUTO_DISABLE_GUIDANCE = '供应商登录失败，已自动停用。请检查账号、密码和打码配置，处理完成后手动重新启用。'

// 从同步/停用原因中提取具体失败点，兼容「具体原因；引导文案」与旧版「引导文案；具体原因」两种格式。
function extractFailureDetail(value: string): string {
  const message = (value || '').replace(/\s+/g, ' ').trim()
  if (!message) return ''
  const index = message.indexOf(AUTO_DISABLE_GUIDANCE)
  if (index < 0) return message
  const before = message.slice(0, index).replace(/[；;。\s]+$/, '').trim()
  const after = message.slice(index + AUTO_DISABLE_GUIDANCE.length).replace(/^[；;。\s]+/, '').trim()
  return before || after
}

// 历史自动停用记录的 sync_message / disabled_reason 可能只有笼统引导文案，
// 此时回退到列表接口已返回的最后一次登录错误，无需额外请求即可看到具体原因。
function fallbackLoginError(provider: SupplierProvider): string {
  const hasAutoDisable = (provider.sync_message || '').includes(AUTO_DISABLE_GUIDANCE)
    || (provider.disabled_reason || '').includes(AUTO_DISABLE_GUIDANCE)
  if (!hasAutoDisable) return ''
  return (provider.auth_summary?.last_login_error || '').replace(/\s+/g, ' ').trim()
}

function syncFailureDetail(provider: SupplierProvider): string {
  return extractFailureDetail(provider.sync_message) || fallbackLoginError(provider)
}

function autoDisableDetail(provider: SupplierProvider): string {
  return extractFailureDetail(provider.disabled_reason) || fallbackLoginError(provider)
}

function failureDetail(provider: SupplierProvider): string {
  return syncFailureDetail(provider) || autoDisableDetail(provider)
}

function statusReasonText(provider: SupplierProvider): string {
  if (!provider.enabled) {
    const detail = autoDisableDetail(provider)
    return detail ? `${detail}（供应商已自动停用）` : (provider.disabled_at ? '手动停用' : provider.disabled_reason)
  }
  if (provider.reauth_required) return reauthReasonText(provider)
  if (provider.sync_status === 'failed' && provider.sync_message) return failureDetail(provider) || provider.sync_message
  return ''
}

function truncateText(value: string, limit: number): string {
  return value.length > limit ? `${value.slice(0, limit)}…` : value
}

function syncText(provider: SupplierProvider): string {
  if (provider.sync_status === 'failed') {
    const message = (provider.sync_message || '').replace(/\s+/g, ' ').trim()
    if (!message) return '同步失败'
    const detail = failureDetail(provider)
    return `同步失败：${truncateText(detail || message, 80)}`
  }
  if (!provider.last_sync_at) return '未同步'
  const timestamp = new Date(provider.last_sync_at).getTime()
  if (Number.isNaN(timestamp)) return '时间异常'
  const minutes = Math.max(0, Math.floor((Date.now() - timestamp) / 60000))
  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes} 分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} 小时前`
  return `${Math.floor(hours / 24)} 天前`
}

function percent(value: number): string {
  if (!value) return '0%'
  return `${value.toFixed(1)}%`
}

function currency(value: number): string {
  return `¥ ${numericValue(value).toLocaleString('zh-CN', { maximumFractionDigits: 2 })}`
}

function signedCurrency(value: number): string {
  const amount = numericValue(value)
  const text = currency(Math.abs(amount))
  if (amount > 0) return `+${text}`
  if (amount < 0) return `-${text}`
  return text
}

function formatSummaryCount(value: number): string {
  return numericValue(value).toLocaleString('zh-CN')
}

function numericValue(value: unknown): number {
  const number = Number(value)
  return Number.isFinite(number) ? number : 0
}

function errorMessage(err: unknown, fallback: string): string {
  if (typeof err === 'object' && err && 'message' in err) {
    const apiErr = err as { message?: unknown; reason?: unknown; code?: unknown }
    const reason = String(apiErr.reason || '')
    const message = String(apiErr.message || '')
    if (reason === 'SUPPLIER_PROVIDER_DISABLED' || message === 'supplier provider is disabled') {
      return supplierProviderDisabledSyncMessage
    }
    if (reason === 'SUPPLIER_PROVIDER_INVALID' || message === 'invalid supplier provider configuration') {
      return '供应商配置无效：请检查基础地址是否为完整 http/https 地址，接口路径是否以 / 开头，排序和倍率等数值是否有效。'
    }
    return message || fallback
  }
  return fallback
}

</script>

<style scoped>
.sp-provider-name-line {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  min-width: 0;
}

.sp-provider-home-button {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 1.65rem;
  height: 1.65rem;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 30%, var(--sp-line));
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--sp-cyan) 8%, var(--sp-panel));
  color: var(--sp-cyan);
  transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
}

.sp-provider-home-button:hover:not(:disabled) {
  border-color: var(--sp-cyan);
  background: var(--sp-cyan);
  color: #fff;
}

.sp-provider-home-button:disabled {
  cursor: not-allowed;
  opacity: 0.4;
}

.sp-provider-today-cost {
  color: var(--sp-amber);
  font-weight: 700;
}


.sp-provider-balance-normal {
  color: var(--sp-cyan);
  font-weight: 700;
}

.sp-provider-balance-warning {
  color: var(--sp-red);
  font-weight: 800;
}

.sp-provider-filter-card {
  margin-bottom: 1rem;
  overflow: hidden;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 18%, var(--sp-line));
  border-radius: 0.875rem;
  background: var(--sp-panel);
  box-shadow: var(--sp-shadow);
}

/* 手机端专用的折叠行与排序控件：默认（桌面）隐藏，只在下面的手机媒体查询里显示。 */
.sp-provider-mobile-filter-toggle,
.sp-provider-mobile-sort {
  display: none;
}

.sp-filter-card-head {
  display: none;
}

.sp-filter-card-head > div {
  min-width: 0;
}

.sp-filter-card-kicker {
  display: block;
  margin-bottom: 0.2rem;
  color: var(--sp-cyan);
  font-size: 0.625rem;
  font-weight: 800;
  letter-spacing: 0.11em;
}

.sp-filter-card-head h2 {
  margin: 0;
  color: var(--sp-text);
  font-size: 0.9375rem;
  font-weight: 800;
  line-height: 1.35;
}

.sp-filter-card-head p {
  margin: 0.2rem 0 0;
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.45;
}

.sp-filter-card-count {
  flex: 0 0 auto;
  padding: 0.35rem 0.6rem;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 20%, var(--sp-line));
  border-radius: 999px;
  background: color-mix(in srgb, var(--sp-cyan) 6%, var(--sp-panel));
  color: var(--sp-cyan);
  font-size: 0.6875rem;
  font-weight: 700;
}

/* 筛选区：搜索与操作同一行紧挨排列，快捷筛选单独通栏，消除中间大块留白 */
/* 桌面端筛选区单行排布：搜索 + 快捷筛选 + 结果数 + 维护操作，压缩卡片高度。 */
.sp-provider-filter-body {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.7rem;
}

.sp-provider-filter-fields {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: nowrap;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.sp-provider-filter-control {
  display: flex;
  flex: 1 1 10rem;
  min-width: 8rem;
  max-width: 17rem;
  flex-direction: column;
  gap: 0.3rem;
}

.sp-provider-quick-filters {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: nowrap;
  gap: 0.35rem;
  margin-top: 0;
}

.sp-provider-filter-count {
  flex: 0 0 auto;
  white-space: nowrap;
}

.sp-provider-quick-filters .sp-button.active {
  border-color: var(--sp-cyan);
  background: color-mix(in srgb, var(--sp-cyan) 14%, var(--sp-panel));
  color: var(--sp-cyan);
}

.sp-provider-status-toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
}

/* --- 未启用供应商整行灰化 ---
   为什么用 :has() 反选而不是 rowClass：DataTable 是通用组件且不消费 rowClass，
   按仓库约定不改通用组件，改由 #cell-status 输出 data-provider-enabled 标记。
   灰化分两层，缺任一层都会露馅：
   ① 行底色 —— 必须连 .sticky-col 一起覆盖，DataTable 给固定列写了自带底色
      （浅色 white / 深色 rgb(17 24 39)），不覆盖则首列与操作列保持原色，"整行"是断的；
   ② 单元格内容 —— grayscale 去掉行内彩色状态徽章 + 降透明，否则灰底上彩色标签依然跳脱。
   深色主题的中性灰底会把停用行衬得比正常行更亮，故反向压暗一档，主要靠内容褪色表达。 */
.sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0'])),
.sp-panel :deep(div.rounded-lg:has(.sp-provider-status-toggle[data-provider-enabled='0'])) {
  background-color: color-mix(in srgb, var(--sp-panel) 86%, var(--sp-muted));
}

.sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0']) .sticky-col) {
  background-color: inherit;
}

.sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0']) > td),
.sp-panel :deep(div.rounded-lg:has(.sp-provider-status-toggle[data-provider-enabled='0']) > div) {
  filter: grayscale(1);
  opacity: 0.65;
}

/* 停用行仍可点击查看详情，保留 hover 反馈，避免看起来像不可交互 */
.sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0']):hover) {
  background-color: color-mix(in srgb, var(--sp-panel) 78%, var(--sp-muted));
}

/* 深色主题：中性灰底会把停用行衬得比正常行更亮，反过来压暗一档，主要靠内容褪色表达。
   ⚠️ 这里必须写普通 `.dark`，不能用 `:global(.dark)`。
   `@vue/compiler-sfc` 在 scoped 样式里遇到 `:global` 会把整个复杂选择器替换成括号内那部分
   并中止遍历 ⇒ `:global(.dark) X` **恒等于裸 `.dark`**，X 与 data-v 属性一起丢。
   这与是否混用 `:deep()` 无关（无 :deep() 时同样丢），且编译和运行都不报错，
   规则落到 <html> 上后被元素自身声明压掉 ⇒ 表现为「深色下规则静默失效」。 */
.dark .sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0'])),
.dark .sp-panel :deep(div.rounded-lg:has(.sp-provider-status-toggle[data-provider-enabled='0'])) {
  background-color: color-mix(in srgb, var(--sp-panel) 62%, #000);
}

.dark .sp-panel :deep(tbody tr:has(.sp-provider-status-toggle[data-provider-enabled='0']):hover) {
  background-color: color-mix(in srgb, var(--sp-panel) 48%, #000);
}

.sp-provider-filter-actions {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.4rem;
}

.sp-provider-filter-actions .sp-button {
  padding: 0.3rem 0.55rem;
  font-size: 0.75rem;
  line-height: 1.25;
  white-space: nowrap;
}

/* 顶部筛选区四个操作按钮：按语义区分配色，与账号管理工具栏“绿=新增、蓝=类型/测试、琥珀=维护、紫=刷新”的语言保持一致 */
.sp-provider-filter-actions .sp-filter-action-refresh {
  border-color: color-mix(in srgb, var(--sp-violet, #7c3aed) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-violet, #7c3aed) 8%, var(--sp-panel));
  color: var(--sp-violet, #7c3aed);
}

.sp-provider-filter-actions .sp-filter-action-refresh:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-violet, #7c3aed) 52%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-violet, #7c3aed) 15%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-violet, #7c3aed) 90%, #1e1b4b);
}

.sp-provider-filter-actions .sp-filter-action-recharge {
  border-color: color-mix(in srgb, var(--sp-cyan, #0891b2) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan, #0891b2) 10%, var(--sp-panel));
  color: var(--sp-cyan, #0891b2);
}

.sp-provider-filter-actions .sp-filter-action-recharge:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-cyan, #0891b2) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan, #0891b2) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-cyan, #0891b2) 88%, #164e63);
}

.sp-provider-filter-actions .sp-filter-action-maintain {
  border-color: color-mix(in srgb, var(--sp-amber, #d97706) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber, #d97706) 10%, var(--sp-panel));
  color: var(--sp-amber, #d97706);
}

.sp-provider-filter-actions .sp-filter-action-maintain:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-amber, #d97706) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber, #d97706) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-amber, #d97706) 88%, #7c2d12);
}

.sp-provider-filter-actions .sp-filter-action-type {
  border-color: color-mix(in srgb, var(--sp-blue, #2563eb) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue, #2563eb) 10%, var(--sp-panel));
  color: var(--sp-blue, #2563eb);
}

.sp-provider-filter-actions .sp-filter-action-type:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-blue, #2563eb) 58%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue, #2563eb) 16%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-blue, #2563eb) 85%, #0f172a);
}

.sp-provider-filter-actions .sp-button.primary.sp-filter-action-create {
  border-color: var(--sp-green, #16a34a);
  background: var(--sp-green, #16a34a);
  color: #fff;
  box-shadow: 0 6px 16px color-mix(in srgb, var(--sp-green, #16a34a) 24%, transparent);
}

.sp-provider-filter-actions .sp-button.primary.sp-filter-action-create:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-green, #16a34a) 70%, #14532d);
  background: color-mix(in srgb, var(--sp-green, #16a34a) 88%, #14532d);
  color: #fff;
}

.sp-provider-filter-actions .sp-filter-action-cost {
  border-color: color-mix(in srgb, var(--sp-orange, #ea580c) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-orange, #ea580c) 10%, var(--sp-panel));
  color: var(--sp-orange, #ea580c);
}

.sp-provider-filter-actions .sp-filter-action-cost:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-orange, #ea580c) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-orange, #ea580c) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-orange, #ea580c) 88%, #7c2d12);
}

/* 统计卡：页面层压缩卡片宽度与高度，卡片按内容紧凑排布，不再整行拉满留白。 */
.sp-metric-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
}

.sp-metric-grid > .sp-metric-card {
  flex: 1 1 150px;
  max-width: 210px;
  min-height: 0;
  padding: 0.55rem 0.65rem;
  border-radius: 0.55rem;
}

.sp-metric-grid .sp-metric-label {
  font-size: 0.68rem;
}

.sp-metric-grid .sp-metric-value {
  margin-top: 0.2rem;
  font-size: 1.25rem;
  line-height: 1.25;
}

.sp-metric-grid .sp-metric-foot {
  margin-top: 0.2rem;
  font-size: 0.64rem;
  line-height: 1.3;
}

/* 供应商统计指标内嵌到「供应商运行列表」表头：紧凑行内条目，点击仍按指标筛选列表。 */
.sp-provider-list-head {
  min-height: 0;
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
}

.sp-provider-list-head .sp-panel-title {
  flex: 0 0 auto;
}

.sp-provider-list-head .sp-metric-grid-inline {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 0.35rem;
  margin: 0;
}

.sp-provider-list-head .sp-metric-grid-inline > .sp-metric-card {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: baseline;
  gap: 0.3rem;
  width: auto;
  max-width: none;
  min-height: 0;
  padding: 0.24rem 0.48rem;
  border: 1px solid var(--sp-line);
  border-left: 2px solid color-mix(in srgb, currentColor 55%, transparent);
  border-radius: 0.45rem;
  background: var(--sp-panel-2);
  box-shadow: none;
}

.sp-provider-list-head .sp-metric-grid-inline > .sp-metric-card.selected {
  border-color: var(--sp-cyan);
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel));
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--sp-cyan) 40%, transparent);
}

.sp-provider-list-head .sp-metric-grid-inline .sp-metric-label {
  font-size: 0.68rem;
  font-weight: 600;
  line-height: 1.2;
  white-space: nowrap;
}

.sp-provider-list-head .sp-metric-grid-inline .sp-metric-value {
  margin: 0;
  color: inherit;
  font-size: 0.82rem;
  font-weight: 800;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}

.sp-provider-list-head .sp-metric-grid-inline .sp-metric-foot {
  display: none;
}

/* 余额与成本汇总卡 */
.sp-balance-summary-panel {
  margin-top: 0.75rem;
}

.sp-balance-summary-head {
  min-height: 0;
  padding: 0.5rem 0.75rem;
}

.sp-balance-summary-body {
  padding: 0.65rem 0.8rem 0.75rem;
}

.sp-balance-summary-loading {
  padding: 1rem 0.25rem;
  color: var(--sp-muted);
  font-size: 0.8rem;
  text-align: center;
}

.sp-summary-panel-actions {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.sp-cost-attribution-link {
  color: var(--sp-blue, #3b82f6);
  font-size: 0.72rem;
  white-space: nowrap;
}

.sp-balance-summary-grid {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 0.45rem;
}

/* display: contents 让 5 张花费诊断卡直接参与上面 10 列网格，和余额卡同一行排满，
   避免两张网格各自拉伸导致卡片特别宽、右侧大片留白。 */
.sp-attribution-summary-contents {
  display: contents;
}

.sp-balance-summary-card {
  --sp-card-accent: var(--sp-blue, #3b82f6);
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  overflow: hidden;
  padding: 0.5rem 0.6rem 0.5rem 0.75rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.6rem;
  background: var(--sp-panel-2, var(--sp-panel));
}

.sp-summary-card-clickable {
  width: 100%;
  min-width: 0;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease;
}

.sp-summary-card-clickable:hover,
.sp-summary-card-clickable:focus-visible {
  border-color: var(--sp-card-accent);
  box-shadow: 0 2px 8px color-mix(in srgb, var(--sp-card-accent) 18%, transparent);
  outline: none;
}

.sp-summary-card-clickable:active {
  transform: translateY(1px);
}

.sp-balance-summary-card::before {
  content: '';
  position: absolute;
  inset: 0 auto 0 0;
  width: 3px;
  background: var(--sp-card-accent);
}

.sp-balance-summary-card.balance { --sp-card-accent: var(--sp-green, #16a34a); }
.sp-balance-summary-card.cost { --sp-card-accent: var(--sp-amber, #d97706); }
.sp-balance-summary-card.subscription-cost { --sp-card-accent: var(--sp-violet, #7c3aed); }
.sp-balance-summary-card.upstream-cost { --sp-card-accent: var(--sp-orange, #ea580c); }
.sp-balance-summary-card.profit { --sp-card-accent: var(--sp-blue, #3b82f6); }
.sp-balance-summary-card.profit.is-profit { --sp-card-accent: var(--sp-green, #16a34a); }
.sp-balance-summary-card.profit.is-loss { --sp-card-accent: var(--sp-red, #dc2626); }
.sp-balance-summary-card.history-balance { --sp-card-accent: var(--sp-cyan, #3b82f6); }
.sp-balance-summary-card.history-cost { --sp-card-accent: var(--sp-violet, #7c3aed); }
.sp-balance-summary-card.attribution-upstream { --sp-card-accent: var(--sp-orange, #ea580c); }
.sp-balance-summary-card.attribution-expected { --sp-card-accent: var(--sp-blue, #3b82f6); }
.sp-balance-summary-card.attribution-extra { --sp-card-accent: var(--sp-red, #dc2626); }
.sp-balance-summary-card.attribution-extra .sp-balance-summary-value { color: var(--sp-red, #dc2626); }
.sp-balance-summary-card.attribution-health { --sp-card-accent: var(--sp-violet, #7c3aed); }
.sp-balance-summary-card.attribution-idle { --sp-card-accent: var(--sp-muted, #6b7280); }

.sp-balance-summary-label {
  color: var(--sp-muted);
  font-size: 0.66rem;
  font-weight: 700;
}

.sp-balance-summary-value {
  color: var(--sp-card-accent, var(--sp-text));
  font-size: 1.02rem;
  font-weight: 800;
  letter-spacing: -0.01em;
  line-height: 1.25;
}

.sp-balance-summary-foot {
  color: var(--sp-muted);
  font-size: 0.6rem;
  line-height: 1.3;
}

/* 详情抽屉：上游充值记录 */
.sp-recharge-section {
  margin-top: 1rem;
  padding: 0.9rem 1rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.85rem;
  background: var(--sp-panel-2, var(--sp-panel));
}

.sp-recharge-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.6rem;
}

.sp-recharge-kicker {
  display: block;
  color: var(--sp-cyan, #3b82f6);
  font-size: 0.65rem;
  font-weight: 800;
  letter-spacing: 0.08em;
}

.sp-recharge-head h4 {
  margin: 0.15rem 0 0;
  color: var(--sp-text);
  font-size: 0.9rem;
}

.sp-recharge-total {
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.sp-recharge-total b {
  color: var(--sp-green, #16a34a);
  font-weight: 800;
}

.sp-recharge-list {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  max-height: 13rem;
  overflow-y: auto;
}

.sp-recharge-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.45rem 0.6rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.55rem;
  background: var(--sp-panel);
}

.sp-recharge-main {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
}

.sp-recharge-main strong {
  color: var(--sp-text);
  font-size: 0.85rem;
  font-weight: 800;
}

.sp-recharge-main small {
  color: var(--sp-muted);
  font-size: 0.65rem;
}

.sp-recharge-note {
  max-width: 45%;
  overflow: hidden;
  color: var(--sp-muted);
  font-size: 0.7rem;
  text-align: right;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-recharge-empty {
  padding: 0.6rem 0.25rem;
  color: var(--sp-muted);
  font-size: 0.75rem;
}

@media (max-width: 1360px) {
  .sp-balance-summary-grid {
    grid-template-columns: repeat(6, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .sp-balance-summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

/*
  手机端余额卡按 3 列排布（5 张 ⇒ 3 + 2 两行）。列宽不足以读出卡内说明小字
  （sp-balance-summary-foot，如「上一统计日 2026-09-20（与今日对比）」），隐藏，只留标题 + 金额。
  金额带千分位（¥ 1,712.4），窄格里允许在货币符号后的空格处折行 ——
  卡片本身是 overflow: hidden，不给折行的话超宽金额会被直接裁掉、看不到数。
*/
@media (max-width: 560px) {
  .sp-balance-summary-grid {
    gap: 0.35rem;
  }

  .sp-summary-panel-actions {
    width: 100%;
    justify-content: space-between;
  }

  .sp-balance-summary-body { padding: 0.65rem 0.5rem 0.7rem; }

  .sp-balance-summary-card {
    gap: 0.1rem;
    padding: 0.45rem 0.4rem 0.45rem 0.55rem;
    border-radius: 0.5rem;
  }

  .sp-balance-summary-label {
    font-size: 0.6rem;
    line-height: 1.25;
  }

  .sp-balance-summary-value {
    font-size: 0.72rem;
    line-height: 1.2;
    overflow-wrap: break-word;
  }

  .sp-balance-summary-foot { display: none; }
}

@media (max-width: 1180px) {
  .sp-provider-filter-body {
    flex-wrap: wrap;
  }

  .sp-provider-filter-fields {
    flex: 1 1 100%;
    flex-wrap: wrap;
  }
}

@media (max-width: 900px) {
  .sp-provider-filter-control {
    flex: 1 1 100%;
    max-width: none;
  }

  .sp-provider-filter-actions {
    width: 100%;
    flex-wrap: wrap;
    justify-content: stretch;
    padding-top: 0.75rem;
    border-top: 1px solid var(--sp-line);
  }

  .sp-provider-filter-actions .sp-button {
    flex: 1 1 calc(50% - 0.5rem);
    min-width: 0;
  }
}

/*
  手机端：整张筛选卡片折成一行。
  卡片头（眉题 + 标题 + 说明 + 结果数）整体隐藏，结果数挪进折叠行；筛选控件与操作按钮
  都在 .sp-provider-filter-body 里，收起后一并不可见 —— 只收起控件、留着 6 个按钮的话，
  这排按钮在 2 列栅格下仍占 3 行，首屏照样被吃掉。
  断点取 767px 与账号页对齐，两页的手机端交互保持一致。
*/
@media (max-width: 767px) {
  .sp-provider-filter-count { display: none; }

  .sp-provider-mobile-filter-toggle {
    display: flex;
    width: 100%;
    align-items: center;
    gap: 0.45rem;
    border: 0;
    border-bottom: 1px solid var(--sp-line);
    padding: 0.7rem 0.85rem;
    background: transparent;
    color: var(--sp-text);
    font-size: 0.84rem;
    font-weight: 700;
    text-align: left;
    cursor: pointer;
  }

  .sp-provider-mobile-filter-toggle:focus-visible,
  .sp-provider-mobile-sort-order:focus-visible {
    outline: 2px solid var(--sp-cyan);
    outline-offset: 2px;
  }

  .sp-provider-mobile-filter-toggle :deep(svg) { transition: transform 160ms ease; }

  /* margin-left: auto 把结果数与「展开」一起推到右侧，标题留在左边。 */
  .sp-provider-mobile-filter-count {
    margin-left: auto;
    color: var(--sp-muted);
    font-size: 0.7rem;
    font-weight: 600;
  }

  .sp-provider-mobile-filter-state {
    color: var(--sp-muted);
    font-size: 0.75rem;
    font-weight: 500;
  }

  /* 收起时整张卡片只剩这一行，保留分隔线会与卡片自身的下边框叠成双线。 */
  .sp-provider-filter-card.is-filter-collapsed .sp-provider-mobile-filter-toggle { border-bottom: 0; }

  .sp-provider-filter-body:not(.is-expanded) { display: none; }

  /* 排序控件：面板头在 760px 以下已是竖排，这里只要占满一行即可。 */
  .sp-provider-mobile-sort {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    width: 100%;
  }

  .sp-provider-mobile-sort-field { min-width: 0; flex: 1; }

  .sp-provider-mobile-sort-order {
    min-width: 5.6rem;
    min-height: 2.5rem;
    border-color: var(--sp-line);
    background: var(--sp-panel-2);
    color: var(--sp-text);
    font-size: 0.8rem;
  }
}

@media (max-width: 760px) {
  .sp-metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
    margin-bottom: 0.75rem;
  }

  .sp-metric-card {
    min-height: 0;
    padding: 0.65rem 0.75rem;
    border-radius: 0.65rem;
  }

  .sp-metric-label {
    font-size: 0.6875rem;
  }

  .sp-metric-value {
    margin-top: 0.3rem;
    font-size: 1.35rem;
    line-height: 1.2;
  }

  .sp-metric-foot {
    margin-top: 0.35rem;
    font-size: 0.6875rem;
    line-height: 1.35;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
}

@media (max-width: 520px) {
  .sp-filter-card-head {
    align-items: flex-start;
    flex-direction: column;
    padding: 0.75rem;
  }

  .sp-provider-filter-body {
    padding: 0.75rem;
  }

  /* 手机端筛选区保持紧凑：搜索通栏，快捷筛选与操作按钮 2 列 */
  .sp-provider-quick-filters {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }

  .sp-provider-quick-filters .sp-button {
    width: 100%;
    min-width: 0;
    justify-content: center;
  }

  .sp-provider-filter-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }

  .sp-provider-filter-actions .sp-button {
    width: 100%;
    flex: initial;
    min-width: 0;
    min-height: 2.5rem;
    padding-inline: 0.55rem;
    font-size: 0.8125rem;
    white-space: normal;
    line-height: 1.25;
    text-align: center;
  }

  /*
    手机端 5 张指标卡并成一行。一行里每张只剩 ~65px，卡内说明小字（sp-metric-foot，
    如「风险等级为 high 或 critical」）隐藏，只留标签 + 数值；
    标签最长「余额不足 3 天」，在这个宽度下会折成两行，属预期。
  */
  .sp-metric-grid {
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 0.3rem;
  }

  .sp-metric-card {
    padding: 0.45rem 0.35rem;
    border-radius: 0.5rem;
  }

  .sp-metric-label {
    font-size: 0.6rem;
    line-height: 1.2;
  }

  .sp-metric-value {
    margin-top: 0.2rem;
    font-size: 1rem;
    line-height: 1.15;
  }

  .sp-metric-foot { display: none; }
}

@media (max-width: 460px) {
  /* 覆盖共享样式把统计卡打成单列的行为；与上面 520px 同值，保持 5 列一行。 */
  .sp-metric-grid {
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }
}

.sp-provider-dialog,
.sp-type-create-dialog,
.sp-type-editor,
.sp-test-dialog {
  display: grid;
  gap: 16px;
  min-width: 0;
  color: var(--sp-text);
}

.sp-provider-dialog,
.sp-type-create-dialog,
.sp-type-editor {
  max-height: min(70vh, 720px);
  overflow: auto;
  padding: 2px 4px 12px 2px;
}

.sp-dialog-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  overflow: hidden;
  border: 1px solid var(--sp-line);
  border-radius: 12px;
  background: var(--sp-panel-2);
}

.sp-test-dialog .sp-dialog-summary {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.sp-dialog-summary > div {
  min-width: 0;
  padding: 13px 15px;
  border-right: 1px solid var(--sp-line);
}

.sp-dialog-summary > div:last-child {
  border-right: 0;
}

.sp-dialog-summary span,
.sp-dialog-summary strong {
  display: block;
}

.sp-dialog-summary span {
  color: var(--sp-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.sp-dialog-summary strong {
  margin-top: 6px;
  overflow: hidden;
  color: var(--sp-text);
  font-size: 14px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-dialog-section {
  display: grid;
  gap: 14px;
  padding: 16px;
  border: 1px solid var(--sp-line);
  border-radius: 12px;
  background: var(--sp-panel);
}

.sp-dialog-section-head {
  display: flex;
  align-items: flex-start;
  gap: 11px;
}

.sp-dialog-section-head > span {
  display: inline-grid;
  flex: 0 0 auto;
  width: 28px;
  height: 28px;
  place-items: center;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 30%, var(--sp-line));
  border-radius: 8px;
  background: color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel));
  color: var(--sp-cyan);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.sp-dialog-section-head h4 {
  margin: 0;
  color: var(--sp-text);
  font-size: 14px;
  font-weight: 700;
  line-height: 1.35;
}

.sp-dialog-section-head p {
  margin: 3px 0 0;
  color: var(--sp-muted);
  font-size: 12px;
  line-height: 1.5;
}

.sp-dialog-grid {
  display: grid;
  gap: 14px;
  min-width: 0;
}

.sp-dialog-grid-2 {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.sp-dialog-grid-3 {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.sp-select-field,
.sp-toggle-field {
  display: grid;
  align-content: start;
  gap: 0.375rem;
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 500;
}

.sp-dialog-toggle-card {
  min-height: 70px;
  padding: 10px 12px;
  border: 1px solid var(--sp-line);
  border-radius: 9px;
  background: var(--sp-panel-2);
}

.sp-toggle-row {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  color: var(--sp-muted);
}

.sp-toggle-row em {
  font-style: normal;
  font-size: 13px;
  font-weight: 600;
}

.sp-toggle-hint {
  margin: 0;
  color: var(--sp-muted);
  font-size: 12px;
  font-weight: 400;
  line-height: 1.5;
}

.sp-dialog-note {
  padding: 10px 12px;
  border-left: 3px solid var(--sp-cyan);
  border-radius: 4px 8px 8px 4px;
  background: color-mix(in srgb, var(--sp-cyan) 6%, var(--sp-panel-2));
  color: var(--sp-muted);
  font-size: 12px;
  line-height: 1.6;
}

.sp-type-manager-dialog {
  display: grid;
  grid-template-columns: minmax(190px, 0.65fr) minmax(0, 2fr);
  gap: 16px;
  min-width: 0;
  max-height: min(70vh, 720px);
  color: var(--sp-text);
}

.sp-type-list {
  display: grid;
  align-content: start;
  gap: 8px;
  min-width: 0;
  overflow: auto;
  padding: 12px;
  border: 1px solid var(--sp-line);
  border-radius: 12px;
  background: var(--sp-panel-2);
}

.sp-type-list-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  padding: 2px 2px 8px;
  border-bottom: 1px solid var(--sp-line);
}

.sp-type-list-head span,
.sp-type-list-head strong {
  display: block;
}

.sp-type-list-head span {
  color: var(--sp-cyan);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

.sp-type-list-head strong {
  margin-top: 3px;
  color: var(--sp-text);
  font-size: 13px;
}

.sp-type-list-head em {
  color: var(--sp-muted);
  font-size: 11px;
  font-style: normal;
}

.sp-type-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--sp-line);
  border-left: 3px solid transparent;
  border-radius: 9px;
  background: var(--sp-panel);
  color: var(--sp-text);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease, transform 0.15s ease;
}

.sp-type-row:hover {
  border-color: color-mix(in srgb, var(--sp-cyan) 36%, var(--sp-line));
  transform: translateY(-1px);
}

.sp-type-row.active {
  border-color: color-mix(in srgb, var(--sp-cyan) 36%, var(--sp-line));
  border-left-color: var(--sp-cyan);
  background: color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel));
}

.sp-type-row b,
.sp-type-row small {
  display: block;
}

.sp-type-row b {
  font-size: 13px;
}

.sp-type-row small {
  margin-top: 4px;
  color: var(--sp-muted);
  font-size: 11px;
}

.sp-type-row em {
  flex: 0 0 auto;
  padding: 3px 7px;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  color: var(--sp-muted);
  font-size: 10px;
  font-style: normal;
  font-weight: 700;
}

.sp-type-row em.good {
  border-color: color-mix(in srgb, var(--sp-green) 32%, var(--sp-line));
  color: var(--sp-green);
}

.sp-type-row em.warn {
  border-color: color-mix(in srgb, var(--sp-amber) 32%, var(--sp-line));
  color: var(--sp-amber);
}

.sp-type-empty {
  padding: 18px 10px;
  color: var(--sp-muted);
  font-size: 12px;
  line-height: 1.6;
  text-align: center;
}

.sp-type-editor {
  min-height: 0;
}

.sp-dialog-danger-zone {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 13px 14px;
  border: 1px solid color-mix(in srgb, var(--sp-red) 25%, var(--sp-line));
  border-radius: 10px;
  background: color-mix(in srgb, var(--sp-red) 4%, var(--sp-panel));
}

.sp-dialog-danger-zone strong,
.sp-dialog-danger-zone span {
  display: block;
}

.sp-dialog-danger-zone strong {
  color: var(--sp-text);
  font-size: 12px;
}

.sp-dialog-danger-zone span {
  margin-top: 3px;
  color: var(--sp-muted);
  font-size: 11px;
}

.sp-test-dialog {
  max-height: 72vh;
  overflow: auto;
  padding: 2px 4px 12px 2px;
}

.sp-test-result {
  --sp-test-accent: var(--sp-green);
  display: grid;
  gap: 16px;
}

.sp-test-result.bad {
  --sp-test-accent: var(--sp-red);
}

.sp-test-result .sp-dialog-summary {
  border-top: 3px solid var(--sp-test-accent);
}

.sp-test-attempts {
  display: grid;
  gap: 8px;
}

.sp-test-attempt {
  padding: 12px 14px;
  border: 1px solid var(--sp-line);
  border-radius: 9px;
  background: var(--sp-panel-2);
}

.sp-test-attempt > div {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sp-test-attempt > div > span {
  display: inline-grid;
  flex: 0 0 auto;
  width: 24px;
  height: 24px;
  place-items: center;
  border-radius: 7px;
  background: var(--sp-panel-3);
  color: var(--sp-muted);
  font-size: 9px;
  font-weight: 800;
}

.sp-test-attempt strong {
  overflow: hidden;
  color: var(--sp-text);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-test-attempt p {
  margin: 7px 0 0 34px;
  color: var(--sp-muted);
  font-size: 11px;
  line-height: 1.5;
}

.sp-test-attempt p.bad {
  color: var(--sp-red);
}

.sp-test-response-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.sp-response-panel {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--sp-line);
  border-radius: 10px;
  background: var(--sp-panel-2);
}

.sp-response-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--sp-line);
}

.sp-response-panel-head strong {
  color: var(--sp-text);
  font-size: 12px;
}

.sp-response-panel-head span {
  color: var(--sp-muted);
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.sp-response-panel .sp-message-detail {
  max-height: 300px;
  margin: 0;
  overflow: auto;
  border: 0;
  border-radius: 0;
  background: transparent;
  white-space: pre-wrap;
  word-break: break-word;
}

:global(.modal-content:has(.sp-auth-dialog)) {
  /* 登录记录内容较多：固定约 80% 视口宽度 */
  width: min(1440px, 80vw);
  max-width: min(1440px, 80vw);
}

:global(.modal-content:has(.sp-auth-dialog) .modal-body) {
  min-height: 0;
}

:global(.modal-content:has(.sp-provider-dialog)),
:global(.modal-content:has(.sp-type-create-dialog)),
:global(.modal-content:has(.sp-type-manager-dialog)),
:global(.modal-content:has(.sp-test-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #eef2f7;
  --sp-line: #d7e0ea;
  --sp-soft: #e8eef5;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-red: #d14343;
  overflow: hidden;
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-provider-dialog)),
:global(.dark .modal-content:has(.sp-type-create-dialog)),
:global(.dark .modal-content:has(.sp-type-manager-dialog)),
:global(.dark .modal-content:has(.sp-test-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  border-color: #3b4b64;
}

:global(.modal-content:has(.sp-provider-dialog) .modal-header),
:global(.modal-content:has(.sp-type-create-dialog) .modal-header),
:global(.modal-content:has(.sp-type-manager-dialog) .modal-header),
:global(.modal-content:has(.sp-test-dialog) .modal-header),
:global(.modal-content:has(.sp-provider-dialog) .modal-footer),
:global(.modal-content:has(.sp-type-create-dialog) .modal-footer),
:global(.modal-content:has(.sp-type-manager-dialog) .modal-footer),
:global(.modal-content:has(.sp-test-dialog) .modal-footer) {
  border-color: var(--sp-line);
  background: var(--sp-panel);
}

:global(.modal-content:has(.sp-provider-dialog) .modal-title),
:global(.modal-content:has(.sp-type-create-dialog) .modal-title),
:global(.modal-content:has(.sp-type-manager-dialog) .modal-title),
:global(.modal-content:has(.sp-test-dialog) .modal-title) {
  color: var(--sp-text);
}

:global(.modal-content:has(.sp-provider-dialog) .modal-body),
:global(.modal-content:has(.sp-type-create-dialog) .modal-body),
:global(.modal-content:has(.sp-type-manager-dialog) .modal-body),
:global(.modal-content:has(.sp-test-dialog) .modal-body) {
  min-height: 0;
  overflow: hidden;
  background: var(--sp-panel);
}

@media (max-width: 920px) {
  .sp-dialog-grid-3,
  .sp-test-dialog .sp-dialog-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .sp-type-manager-dialog {
    grid-template-columns: minmax(170px, 0.55fr) minmax(0, 1.45fr);
  }
}

@media (max-width: 760px) {
  .sp-provider-dialog,
  .sp-type-create-dialog,
  .sp-type-editor,
  .sp-test-dialog,
  .sp-type-manager-dialog {
    max-height: 68vh;
  }

  .sp-dialog-summary,
  .sp-test-dialog .sp-dialog-summary,
  .sp-dialog-grid-2,
  .sp-dialog-grid-3,
  .sp-test-response-grid,
  .sp-type-manager-dialog {
    grid-template-columns: 1fr;
  }

  .sp-dialog-summary > div {
    border-right: 0;
    border-bottom: 1px solid var(--sp-line);
  }

  .sp-dialog-summary > div:last-child {
    border-bottom: 0;
  }

  .sp-dialog-section {
    padding: 14px;
  }

  .sp-type-list {
    max-height: 210px;
  }

  .sp-dialog-danger-zone,
  .sp-response-panel-head {
    align-items: stretch;
    flex-direction: column;
  }

  .sp-dialog-danger-zone .sp-button {
    width: 100%;
    min-height: 40px;
  }

  .sp-test-attempt strong {
    white-space: normal;
    word-break: break-all;
  }
}

.sp-session-panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.sp-session-head-right {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.5rem;
}

.sp-session-panel .sp-panel-head {
  min-height: 0;
  padding: 0.55rem 0.75rem;
  gap: 0.5rem;
}

.sp-session-body {
  padding: 0.65rem 0.75rem 0.75rem;
  gap: 0.55rem;
}

.sp-session-threshold {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.35rem;
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.sp-session-threshold-input {
  width: 4.2rem;
}

.sp-session-threshold .sp-button {
  margin-left: auto;
  padding: 0.22rem 0.55rem;
  font-size: 0.72rem;
}

.sp-session-item {
  padding: 0.55rem 0.7rem;
}

.sp-session-summary {
  padding: 0.55rem 0.7rem;
}

.sp-session-summary strong {
  font-size: 0.82rem;
}

.sp-session-summary p {
  margin-top: 0.2rem;
  font-size: 0.75rem;
}

.sp-session-item-actions .sp-button.danger-ghost {
  border-color: color-mix(in srgb, var(--sp-red) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
  color: var(--sp-red);
}

.sp-session-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-height: 0;
}

.sp-session-summary {
  padding: 0.75rem 0.875rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: color-mix(in srgb, var(--sp-panel) 92%, var(--sp-cyan));
}

.sp-session-summary.good {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
}

.sp-session-summary.warn {
  border-color: color-mix(in srgb, var(--sp-amber) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel));
}

.sp-session-summary.bad {
  border-color: color-mix(in srgb, var(--sp-red) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
}

.sp-session-summary strong {
  display: block;
  color: var(--sp-text);
  font-size: 0.9375rem;
  font-weight: 800;
}

.sp-session-summary p {
  margin: 0.35rem 0 0;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  line-height: 1.5;
}

.sp-session-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-session-empty {
  padding: 1.25rem 0.875rem;
  border: 1px dashed var(--sp-line);
  border-radius: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  text-align: center;
}

.sp-session-list {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.sp-session-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.7rem 0.8rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
}

.sp-session-item.good {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
}

.sp-session-item.warn {
  border-color: color-mix(in srgb, var(--sp-amber) 28%, var(--sp-line));
}

.sp-session-item.bad {
  border-color: color-mix(in srgb, var(--sp-red) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 6%, var(--sp-panel));
}

.sp-session-item-main {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  min-width: 0;
}

.sp-session-item-main strong {
  overflow: hidden;
  color: var(--sp-text);
  font-size: 0.875rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-session-item-main small {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-session-item-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.5rem;
}

.sp-session-count {
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 700;
}

.sp-session-count.good {
  color: var(--sp-green);
}

.sp-session-count.warn {
  color: var(--sp-amber);
}

.sp-session-count.bad {
  color: var(--sp-red);
}

/* 会话明细弹窗：BaseDialog Teleport 到 body 后会脱离页面根节点，
   因此根节点复用 supplier-management-page 提供 --sp-* 变量，并抵消其 min-height 副作用。 */
.sp-session-detail-dialog {
  min-height: 0;
}

.sp-session-detail-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.sp-session-detail-summary {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0.75rem 0.9rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel-2);
}

.sp-session-detail-summary strong {
  color: var(--sp-text);
  font-size: 0.9375rem;
}

.sp-session-detail-summary p {
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  line-height: 1.55;
}

.sp-session-detail-summary.good {
  border-color: color-mix(in srgb, var(--sp-green) 40%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel-2));
}

.sp-session-detail-summary.warn {
  border-color: color-mix(in srgb, var(--sp-amber) 40%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel-2));
}

.sp-session-detail-summary.bad {
  border-color: color-mix(in srgb, var(--sp-red) 40%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel-2));
}

.sp-session-detail-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-session-detail-empty {
  padding: 1.25rem;
  border: 1px dashed var(--sp-line);
  border-radius: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  text-align: center;
}

.sp-session-detail-empty.warn {
  border-color: color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
  color: var(--sp-amber);
}

/* 无凭据空态不止要说明原因，还要给出可执行的下一步，因此改为纵向排布并容纳按钮。 */
.sp-session-detail-empty.actionable {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.6rem;
  text-align: left;
}

.sp-session-detail-empty.actionable p {
  margin: 0;
  line-height: 1.6;
}

.sp-session-detail-hint {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-session-detail-empty.bad {
  border-color: color-mix(in srgb, var(--sp-red) 45%, var(--sp-line));
  color: var(--sp-red);
}

.sp-session-detail-list {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.sp-session-detail-item {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.75rem 0.9rem;
  border: 1px solid var(--sp-line);
  border-left-width: 3px;
  border-radius: 0.75rem;
  background: var(--sp-panel-2);
}

.sp-session-detail-item.good {
  border-left-color: var(--sp-green);
}

.sp-session-detail-item.bad {
  border-left-color: var(--sp-red);
}

.sp-session-detail-title {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.sp-session-detail-title strong {
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.8125rem;
  word-break: break-all;
}

.sp-session-detail-tag {
  padding: 0.1rem 0.45rem;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  color: var(--sp-muted);
  font-size: 0.6875rem;
  line-height: 1.5;
  white-space: nowrap;
}

.sp-session-detail-tag.good {
  border-color: color-mix(in srgb, var(--sp-green) 45%, var(--sp-line));
  color: var(--sp-green);
}

.sp-session-detail-tag.bad {
  border-color: color-mix(in srgb, var(--sp-red) 45%, var(--sp-line));
  color: var(--sp-red);
}

.sp-session-detail-meta {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr));
  gap: 0.25rem 1rem;
}

.sp-session-detail-meta-item {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  min-width: 0;
  font-size: 0.75rem;
}

.sp-session-detail-meta-label {
  flex-shrink: 0;
  color: var(--sp-dim);
}

.sp-session-detail-meta-value {
  overflow: hidden;
  color: var(--sp-text);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-session-detail-agent {
  margin: 0;
  overflow: hidden;
  color: var(--sp-dim);
  font-size: 0.6875rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* BaseDialog teleport 到 body，通过 :has 匹配弹层并放大到超过 full 档位默认宽度 */
:global(.modal-content:has(.sp-session-detail-dialog)) {
  width: 100%;
  max-width: min(72rem, calc(100vw - 2rem));
}

:global(.modal-content:has(.sp-session-detail-dialog) .modal-body) {
  min-height: 0;
}


.sp-health-chart-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.sp-health-chart-legend {
  display: inline-flex;
  align-items: center;
  gap: 0.75rem;
}

.sp-health-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  color: var(--sp-muted);
  font-size: 0.72rem;
  font-weight: 700;
}

.sp-health-legend-item i {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 999px;
}

.sp-health-legend-item.upstream i {
  background: #3b82f6;
}

.sp-health-legend-item.calculated i {
  background: #7c3aed;
}

.sp-health-legend-item.local i {
  background: #d97706;
}

.sp-health-legend-item.effective i {
  background: #059669;
}

.sp-health-chart-totals {
  display: inline-flex;
  align-items: center;
  gap: 0.75rem;
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.sp-health-chart-totals b {
  color: var(--sp-text);
  font-weight: 800;
}

.sp-deviation-summary {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.1rem 0.45rem;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 700;
  white-space: nowrap;
}

.sp-deviation-summary.ok {
  color: #16a34a;
  background: rgba(22, 163, 74, 0.1);
}

.sp-deviation-summary.warn {
  color: #dc2626;
  background: rgba(220, 38, 38, 0.1);
}

.sp-health-chart-canvas {
  height: 180px;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  padding: 0.5rem 0.35rem 0.25rem;
  background: color-mix(in srgb, var(--sp-panel) 94%, #94a3b8);
}

.sp-health-chart-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  text-align: center;
  padding: 0.75rem;
}

/* 弹窗根节点复用 supplier-management-page 提供 --sp-* 变量，并抵消其 min-height 副作用 */
.sp-cost-dialog {
  min-height: 0;
}

.sp-cost-dialog + .sp-cost-dialog {
  margin-top: 1rem;
}

.sp-cost-dialog .sp-cost-trend-canvas {
  height: 320px;
}

.sp-cost-dialog .sp-health-breakdown-chart {
  height: 360px;
}

/* BaseDialog teleport 到 body，通过 :has 匹配弹层并放大到超过 full 档位默认宽度 */
:global(.modal-content:has(.sp-cost-dialog)) {
  width: 100%;
  max-width: min(112rem, calc(100vw - 2rem));
}

:global(.modal-content:has(.sp-cost-dialog) .modal-body) {
  min-height: 0;
}

.sp-cost-trend-head-left {
  display: flex;
  min-width: 0;
  align-items: center;
  flex: 1 1 auto;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.sp-cost-trend-head-left .sp-health-date-range-control {
  flex: 0 1 auto;
  justify-content: flex-start;
}

.sp-cost-trend-head-left .sp-panel-title {
  min-width: 12rem;
  flex: 1 1 18rem;
}

.sp-cost-trend-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.sp-cost-trend-canvas {
  height: 240px;
}

.sp-cost-breakdown-head-left {
  display: flex;
  min-width: 0;
  align-items: center;
  flex: 1 1 auto;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.sp-cost-breakdown-head-left .sp-health-date-range-control {
  flex: 0 1 auto;
  justify-content: flex-start;
}

.sp-cost-breakdown-head-left .sp-panel-title {
  min-width: 12rem;
  flex: 1 1 18rem;
}

.sp-cost-breakdown-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.sp-cost-breakdown-count {
  flex-shrink: 0;
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.sp-cost-breakdown-count b {
  color: var(--sp-text);
  font-weight: 800;
}

.sp-health-breakdown-chart {
  position: relative;
  width: 100%;
  min-width: 0;
  height: 300px;
  padding: 0.75rem 0.5rem 0.5rem;
  overflow: hidden;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: color-mix(in srgb, var(--sp-panel) 94%, #94a3b8);
}

.sp-health-breakdown-chart :deep(canvas) {
  display: block;
  max-width: 100%;
}


.sp-health-chart-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.625rem;
  flex-wrap: wrap;
}

.sp-cost-trend-head-actions {
  display: flex;
  align-items: center;
  gap: 0.625rem;
  flex-wrap: wrap;
}

.sp-single-day-fetch {
  display: flex;
  align-items: center;
  gap: 0.375rem;
}

.sp-single-day-input {
  width: 11rem;
}

.sp-cost-warnings {
  margin-top: 0.625rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.sp-cost-warning-item {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  padding: 0.375rem 0.625rem;
  border-radius: 0.375rem;
  background: rgba(220, 38, 38, 0.08);
  border: 1px solid rgba(220, 38, 38, 0.22);
  color: #b91c1c;
  font-size: 0.75rem;
  line-height: 1.4;
}

.sp-cost-warning-date {
  flex-shrink: 0;
  font-weight: 700;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.sp-health-cost-section-head {
  align-items: center;
  flex-wrap: wrap;
}

.sp-health-cost-section-head .sp-health-date-range-control {
  flex: 0 1 auto;
}

.sp-health-date-range-control {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex: 1 1 18rem;
  justify-content: flex-end;
}

.sp-health-control-label {
  flex-shrink: 0;
  color: var(--sp-muted);
  font-size: 0.72rem;
  font-weight: 700;
}

.sp-health-date-range {
  min-width: 12rem;
  max-width: 18rem;
  flex: 1 1 12rem;
}

.sp-health-date-range :deep(.date-picker-root) {
  width: 100%;
}

.sp-health-date-range :deep(.date-picker-trigger) {
  width: 100%;
  min-height: 2rem;
  border-color: var(--sp-line);
  background: color-mix(in srgb, var(--sp-panel) 88%, #000);
  color: var(--sp-text);
  box-shadow: none;
}

.sp-health-date-range :deep(.date-picker-trigger-open),
.sp-health-date-range :deep(.date-picker-trigger:hover) {
  border-color: color-mix(in srgb, var(--sp-cyan) 42%, var(--sp-line));
}

.sp-health-date-range :deep(.date-picker-dropdown) {
  z-index: 40;
  border-color: var(--sp-line);
  background: var(--sp-panel);
}

.sp-health-provider-filter {
  min-width: 10rem;
  max-width: 14rem;
}

.sp-cost-threshold-control {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-width: min(100%, 30rem);
  flex: 1 1 auto;
  flex-wrap: wrap;
}

.sp-cost-threshold-editor {
  display: flex;
  align-items: center;
  gap: 0.3rem;
  width: 11rem;
  flex-shrink: 0;
}

.sp-cost-threshold-input {
  width: 10rem;
}

.sp-cost-threshold-unit {
  color: var(--sp-blue);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.8rem;
  font-weight: 700;
}

.sp-cost-threshold-current {
  margin-left: auto;
  color: var(--sp-muted);
  font-size: 0.75rem;
  white-space: nowrap;
}

.sp-cost-threshold-current strong {
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

@media (max-width: 48rem) {
  .sp-cost-threshold-control {
    min-width: 100%;
  }

  .sp-cost-threshold-current {
    width: 100%;
    margin-left: 0;
  }
}

.sp-auth-progress {
  gap: 0;
}

.sp-auth-progress-card {
  min-width: 0;
  padding: 0.875rem;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 25%, var(--sp-line));
  border-radius: 0.75rem;
  background: linear-gradient(135deg, color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel)), var(--sp-panel-2));
}

.sp-sync-progress {
  display: grid;
  gap: 0.75rem;
  margin-top: 1rem;
  padding: 0.875rem;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 25%, var(--sp-line));
  border-radius: 0.75rem;
  background: linear-gradient(135deg, color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel)), var(--sp-panel-2));
}

.sp-sync-progress-heading,
.sp-sync-progress-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.75rem;
}

.sp-sync-progress-kicker {
  display: block;
  margin-bottom: 0.2rem;
  color: var(--sp-cyan);
  font-size: 0.625rem;
  font-weight: 800;
  letter-spacing: 0.1em;
}

.sp-sync-progress-heading h4 {
  margin: 0;
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 800;
}

.sp-sync-progress-note,
.sp-sync-progress-card-head span,
.sp-sync-progress-empty {
  color: var(--sp-muted);
  font-size: 0.6875rem;
  line-height: 1.5;
}

.sp-sync-progress-note {
  flex: 0 1 auto;
  text-align: right;
}

.sp-sync-progress-card {
  min-width: 0;
  padding: 0.75rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.625rem;
  background: color-mix(in srgb, var(--sp-panel) 88%, var(--sp-soft));
}

.sp-sync-progress-card-head strong {
  display: block;
  color: var(--sp-text);
  font-size: 0.75rem;
  font-weight: 800;
}

.sp-sync-progress-card-head div > span {
  display: block;
  max-width: 36rem;
  margin-top: 0.2rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-sync-progress-status {
  flex-shrink: 0;
  padding: 0.2rem 0.45rem;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  font-size: 0.625rem !important;
  font-weight: 800;
}

.sp-sync-progress-list {
  display: grid;
  gap: 0.45rem;
  margin: 0.75rem 0 0;
  padding: 0;
  list-style: none;
}

.sp-sync-progress-item {
  display: grid;
  grid-template-columns: 1rem 3.2rem minmax(0, 1fr);
  align-items: start;
  gap: 0.45rem;
  min-width: 0;
  color: var(--sp-text);
  font-size: 0.75rem;
  line-height: 1.5;
}

.sp-sync-progress-icon {
  display: inline-flex;
  width: 1rem;
  height: 1rem;
  align-items: center;
  justify-content: center;
  border: 1px solid currentColor;
  border-radius: 50%;
  font-size: 0.625rem;
  font-weight: 900;
}

.sp-sync-progress-stage {
  color: var(--sp-muted);
  font-size: 0.6875rem;
  font-weight: 800;
}

.sp-sync-progress-message {
  min-width: 0;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.sp-sync-progress-running {
  color: var(--sp-cyan);
}

.sp-sync-progress-running .sp-sync-progress-icon {
  animation: sp-sync-progress-pulse 1.25s ease-in-out infinite;
}

.sp-sync-progress-success {
  color: var(--sp-green);
}

.sp-sync-progress-failed {
  color: var(--sp-red);
}

.sp-sync-progress-failed .sp-sync-progress-message {
  font-weight: 700;
}

@keyframes sp-sync-progress-pulse {
  0%,
  100% { opacity: 0.5; transform: scale(0.9); }
  50% { opacity: 1; transform: scale(1); }
}

@media (max-width: 640px) {
  .sp-session-item {
    align-items: flex-start;
    flex-direction: column;
  }

  .sp-session-item-actions {
    width: 100%;
    justify-content: space-between;
  }

  .sp-health-cost-section-head .sp-health-date-range-control {
    width: 100%;
    flex-basis: 100%;
    justify-content: flex-start;
  }

  .sp-health-date-range {
    max-width: none;
  }

  .sp-sync-progress-heading,
  .sp-sync-progress-card-head {
    flex-direction: column;
  }

  .sp-sync-progress-note {
    text-align: left;
  }

  .sp-sync-progress-card-head div > span {
    max-width: none;
    white-space: normal;
  }
}

@media (max-width: 760px) {
  .sp-cost-breakdown-head-left {
    width: 100%;
    align-items: flex-start;
  }

  .sp-cost-breakdown-head-left .sp-health-date-range-control {
    flex: 1 1 100%;
    justify-content: flex-start;
  }

  .sp-cost-breakdown-head-left .sp-health-date-range {
    max-width: none;
  }
}


/* 登录记录弹窗：Teleport 后仍自带主题变量，并提高状态色对比 */
.sp-auth-panel {
  /* 兜底变量：即使未挂到页面根节点也能出颜色 */
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #f1f5f9;
  --sp-line: #e2e8f0;
  --sp-soft: #eef2f7;
  --sp-text: #0f172a;
  --sp-muted: #64748b;
  --sp-dim: #94a3b8;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16a34a;
  --sp-amber: #d97706;
  --sp-orange: #ea580c;
  --sp-red: #dc2626;
  --sp-blue: #1d4ed8;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  display: grid;
  gap: 0.9rem;
  color: var(--sp-text);
}

.dark .sp-auth-panel,
.dark .sp-auth-panel {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-panel-3: #374151;
  --sp-line: #374151;
  --sp-soft: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  --sp-dim: #6b7280;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.18);
}

.sp-auth-kpi-grid,
.sp-auth-meta-grid {
  display: grid;
  gap: 0.75rem;
}

.sp-auth-kpi-grid {
  grid-template-columns: repeat(5, minmax(0, 1fr));
}

.sp-auth-meta-grid {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.sp-auth-kpi,
.sp-auth-meta,
.sp-auth-token-card {
  --sp-auth-accent: #2563eb;
  position: relative;
  overflow: hidden;
  border: 1px solid color-mix(in srgb, var(--sp-auth-accent) 34%, var(--sp-line));
  border-left: 4px solid var(--sp-auth-accent);
  border-radius: 0.75rem;
  background:
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--sp-auth-accent) 16%, var(--sp-panel)) 0%,
      color-mix(in srgb, var(--sp-auth-accent) 5%, var(--sp-panel)) 48%,
      var(--sp-panel) 100%
    );
  box-shadow:
    var(--sp-shadow),
    0 10px 24px color-mix(in srgb, var(--sp-auth-accent) 10%, transparent);
}

.sp-auth-kpi::before,
.sp-auth-meta::before {
  position: absolute;
  top: 0;
  right: 0;
  width: 4.5rem;
  height: 4.5rem;
  border-radius: 999px;
  background: radial-gradient(circle, color-mix(in srgb, var(--sp-auth-accent) 28%, transparent) 0%, transparent 70%);
  transform: translate(30%, -30%);
  content: '';
  pointer-events: none;
}

.sp-auth-kpi {
  min-height: 6.6rem;
  padding: 0.95rem 1rem 0.9rem;
}

.sp-auth-kpi-top {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.sp-auth-kpi span,
.sp-auth-meta span,
.sp-auth-token-card span {
  color: var(--sp-muted);
  font-size: 0.75rem;
  font-weight: 700;
}

.sp-auth-kpi b {
  position: relative;
  z-index: 1;
  display: block;
  margin-top: 0.55rem;
  color: var(--sp-auth-accent);
  font-size: 1.55rem;
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.02em;
}

.sp-auth-kpi small {
  position: relative;
  z-index: 1;
  display: block;
  margin-top: 0.45rem;
  color: color-mix(in srgb, var(--sp-auth-accent) 78%, var(--sp-muted));
  font-size: 0.72rem;
  font-weight: 600;
  line-height: 1.4;
}

.sp-auth-signal {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 999px;
  background: var(--sp-auth-accent);
  box-shadow:
    0 0 0 4px color-mix(in srgb, var(--sp-auth-accent) 18%, transparent),
    0 0 12px color-mix(in srgb, var(--sp-auth-accent) 45%, transparent);
}

.sp-auth-meta {
  min-height: 6.2rem;
  padding: 0.95rem 1rem 0.9rem;
  display: grid;
  align-content: start;
  gap: 0.45rem;
}

.sp-auth-meta b {
  position: relative;
  z-index: 1;
  color: var(--sp-text);
  font-size: 0.92rem;
  font-weight: 700;
  line-height: 1.35;
  word-break: break-word;
}

.sp-auth-meta em {
  position: relative;
  z-index: 1;
  justify-self: start;
  font-style: normal;
}

.sp-auth-token-card {
  --sp-auth-accent: #7c3aed;
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(12rem, 0.8fr);
  gap: 0.9rem;
  padding: 1rem 1.05rem;
}

.sp-auth-token-main,
.sp-auth-token-side,
.sp-auth-token-side > div {
  display: grid;
  gap: 0.35rem;
}

.sp-auth-token-side {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}

.sp-auth-token-summary {
  color: #6d28d9;
  font-family: ui-monospace, SFMono-Regular, Consolas, "Liberation Mono", monospace;
  font-size: 1.05rem;
  font-weight: 800;
  letter-spacing: 0.01em;
}

.dark .sp-auth-token-summary,
.dark .sp-auth-token-summary {
  color: #c4b5fd;
}

.sp-auth-token-side b {
  color: var(--sp-text);
  font-size: 0.95rem;
  font-weight: 700;
}

.sp-auth-fingerprint {
  border-color: color-mix(in srgb, #7c3aed 34%, var(--sp-line));
  background: color-mix(in srgb, #7c3aed 12%, var(--sp-panel));
  color: #6d28d9;
}

.dark .sp-auth-fingerprint,
.dark .sp-auth-fingerprint {
  color: #c4b5fd;
}

.sp-auth-history-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 0.9rem;
  border: 1px solid color-mix(in srgb, #2563eb 26%, var(--sp-line));
  border-radius: 0.75rem;
  background:
    linear-gradient(90deg, color-mix(in srgb, #2563eb 12%, var(--sp-panel)), var(--sp-panel) 70%);
}

.sp-auth-history-title {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.sp-auth-history-title strong {
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 760;
}

.sp-auth-history-title > span:last-child {
  color: #2563eb;
  font-size: 0.75rem;
  font-weight: 700;
}

.sp-auth-history-dot {
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 999px;
  background: #2563eb;
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.16);
}

.sp-auth-history-actions {
  flex-wrap: wrap;
  justify-content: flex-end;
}

.sp-auth-pager {
  justify-content: flex-end;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-auth-time {
  color: var(--sp-text);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.sp-auth-duration {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.5rem;
  border-radius: 999px;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.sp-auth-duration.fast {
  background: #dcfce7;
  color: #15803d;
}

.sp-auth-duration.normal {
  background: #ffedd5;
  color: #c2410c;
}

.sp-auth-duration.slow {
  background: #fee2e2;
  color: #b91c1c;
}

.sp-auth-error {
  color: var(--sp-muted);
}

.sp-auth-error.has-error {
  color: #dc2626;
  font-weight: 600;
}

/* 表格状态色兜底：Teleport 场景下共享变量可能缺失 */
.sp-auth-panel :deep(.sp-status.good),
.sp-auth-panel .sp-status.good {
  border-color: #86efac;
  background: #dcfce7;
  color: #15803d;
}

.sp-auth-panel :deep(.sp-status.warn),
.sp-auth-panel .sp-status.warn {
  border-color: #fdba74;
  background: #ffedd5;
  color: #c2410c;
}

.sp-auth-panel :deep(.sp-status.bad),
.sp-auth-panel .sp-status.bad {
  border-color: #fca5a5;
  background: #fee2e2;
  color: #b91c1c;
}

.sp-auth-panel :deep(.sp-status.info),
.sp-auth-panel .sp-status.info {
  border-color: #93c5fd;
  background: #dbeafe;
  color: #1d4ed8;
}

.sp-auth-kpi.tone-blue,
.sp-auth-meta.tone-blue { --sp-auth-accent: #1d4ed8; }
.sp-auth-kpi.tone-cyan,
.sp-auth-meta.tone-cyan { --sp-auth-accent: #0284c7; }
.sp-auth-kpi.tone-green,
.sp-auth-meta.tone-green { --sp-auth-accent: #16a34a; }
.sp-auth-kpi.tone-amber,
.sp-auth-meta.tone-amber { --sp-auth-accent: #d97706; }
.sp-auth-kpi.tone-red,
.sp-auth-meta.tone-red { --sp-auth-accent: #dc2626; }
.sp-auth-kpi.tone-violet,
.sp-auth-meta.tone-violet { --sp-auth-accent: #7c3aed; }
.sp-auth-kpi.tone-slate,
.sp-auth-meta.tone-slate { --sp-auth-accent: #64748b; }

@media (max-width: 1100px) {
  .sp-auth-kpi-grid,
  .sp-auth-meta-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .sp-provider-list-head {
    flex-wrap: wrap;
    align-items: flex-start;
    row-gap: 0.4rem;
  }

  .sp-provider-list-head .sp-metric-grid-inline {
    flex: 1 1 100%;
    justify-content: flex-start;
  }

  .sp-auth-kpi-grid,
  .sp-auth-meta-grid,
  .sp-auth-token-card,
  .sp-auth-token-side {
    grid-template-columns: 1fr;
  }

  .sp-auth-history-toolbar {
    align-items: stretch;
    flex-direction: column;
  }

  .sp-auth-history-actions,
  .sp-auth-pager {
    justify-content: flex-start;
  }
}

/* 供应商行操作栏与「更多」下拉：面板 Teleport 到 body，需自带 --sp-* 兜底变量。 */
.sp-provider-row-actions {
  flex-wrap: nowrap;
  align-items: center;
  gap: 0.35rem;
}

.sp-provider-more {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}

.sp-provider-more[aria-expanded='true'] {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 9%, var(--sp-panel));
  color: var(--sp-blue);
}

:global(.sp-provider-action-menu) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-line: #e5e7eb;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-blue: #2563eb;
  --sp-amber: #d97706;
  --sp-green: #16a34a;
  --sp-red: #dc2626;
  color: var(--sp-text);
}

:global(.dark .sp-provider-action-menu) {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-line: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
}

.sp-provider-action-menu {
  display: flex;
  width: 12.5rem;
  flex-direction: column;
  padding: 0.375rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
  box-shadow: 0 0.875rem 2.25rem rgba(15, 23, 42, 0.18);
}

.sp-provider-action-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 0.625rem;
  border: 0;
  border-radius: 0.5rem;
  background: transparent;
  color: var(--sp-muted);
  font-size: 0.78rem;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
  transition: background 140ms ease, color 140ms ease;
}

.sp-provider-action-item:hover {
  background: color-mix(in srgb, var(--sp-cyan) 8%, transparent);
  color: var(--sp-text);
}

.sp-provider-action-item:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.sp-provider-action-item.danger {
  color: var(--sp-red);
}

.sp-provider-action-item.danger:hover {
  background: color-mix(in srgb, var(--sp-red) 9%, transparent);
  color: var(--sp-red);
}

.sp-provider-action-divider {
  margin: 0.375rem 0;
  border-top: 1px solid var(--sp-line);
}
</style>
