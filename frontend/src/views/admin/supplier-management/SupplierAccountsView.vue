<template>
  <SupplierModuleLayout>
    <AdminSectionTabs
      :tabs="supplierAccountTabs"
      active="/admin/supplier-management/accounts"
      aria-label="账号视图切换"
    />
    <section
      class="sp-account-toolbar"
      :class="{ 'is-filter-collapsed': !mobileFiltersExpanded }"
      aria-label="账号筛选与操作"
    >
      <button
        class="sp-account-mobile-filter-toggle"
        type="button"
        data-test="supplier-account-mobile-filter-toggle"
        :aria-expanded="mobileFiltersExpanded"
        aria-controls="supplier-account-filter-fields"
        @click="mobileFiltersExpanded = !mobileFiltersExpanded"
      >
        <!-- 文案带上「操作」：这一行现在同时控制下方筛选控件与操作按钮两组内容，
             只写「筛选条件」会让展开后多出来的一排按钮显得没来由。 -->
        <span>筛选与操作</span>
        <span class="sp-account-mobile-filter-state">{{ mobileFiltersExpanded ? '收起' : '展开' }}</span>
        <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': mobileFiltersExpanded }" />
      </button>
      <!-- 这里原来有一条卡片头（「筛选条件」眉题 + 「筛选账号」标题 + 一段用法说明 + 计数胶囊）。
           它只做说明、不承载任何操作，却把吸顶的筛选卡片整体撑高约 80px —— 1280 宽的窗口下
           卡片本就占到视口近半，首屏被这块说明挤掉。撤掉后筛选控件直接成为卡片的第一层级。
           其中的「N 个账号」计数一并去掉：下方表格标题里已有「当前筛选共 N 个上游账号」，
           同一个数没必要在一个屏幕里出现两次。 -->
      <div class="sp-account-filter-body">
        <div id="supplier-account-filter-fields" class="sp-account-filter-fields" :class="{ 'is-expanded': mobileFiltersExpanded }">
          <div
            ref="searchFilterControl"
            class="sp-account-filter-control sp-account-search"
            role="group"
            aria-labelledby="supplier-account-search-label"
          >
            <span id="supplier-account-search-label" class="sr-only">账号搜索</span>
            <Input
              v-model="search"
              class="w-full"
              placeholder="搜索账号名称、上游 Key 或本地账号"
            />
          </div>
          <div
            ref="providerFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-provider-label"
          >
            <span id="supplier-account-provider-label" class="sr-only">供应商</span>
            <Select
              v-model="providerID"
              class="w-full"
              :options="providerFilterOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="providerStatusFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-provider-status-label"
          >
            <span id="supplier-account-provider-status-label" class="sr-only">供应商状态</span>
            <Select
              v-model="providerStatusFilter"
              class="w-full"
              :options="providerStatusFilterOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="platformFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-platform-label"
          >
            <span id="supplier-account-platform-label" class="sr-only">平台</span>
            <Select
              v-model="platformFilter"
              class="w-full"
              :options="platformFilterOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="groupFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-group-label"
          >
            <span id="supplier-account-group-label" class="sr-only">本地分组</span>
            <Select
              v-model="groupID"
              class="w-full"
              :options="localGroupOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="activeFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-active-label"
          >
            <span id="supplier-account-active-label" class="sr-only">同步有效性</span>
            <Select
              v-model="activeFilter"
              class="w-full"
              :options="activeFilterOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="upstreamStatusFilterControl"
            class="sp-account-filter-control"
            role="group"
            aria-labelledby="supplier-account-upstream-status-label"
          >
            <span id="supplier-account-upstream-status-label" class="sr-only">上游状态</span>
            <Select
              v-model="upstreamStatusFilter"
              class="w-full"
              :options="upstreamStatusFilterOptions"
              :searchable="false"
            />
          </div>
          <div
            ref="modelFilterControl"
            class="sp-account-filter-control sp-account-model-filter"
            role="group"
            aria-labelledby="supplier-account-model-label"
          >
            <span id="supplier-account-model-label" class="sr-only">模型白名单</span>
            <Input
              v-model="modelFilter"
              class="w-full"
              placeholder="模型，逗号分隔"
              title="按本地账号的模型白名单筛选；填多个模型时要求账号同时支持每一个（全部支持）。未配置模型白名单的账号视为支持所有模型。"
            />
          </div>
        </div>
        <div class="sp-account-filter-actions" data-test="supplier-account-filter-actions">
          <!-- 今日成本合计：与按钮同处一行、作为一组靠右排列，不单独占整行。
               口径与表格成本列一致，范围是全部筛选结果而非当前页。 -->
          <div class="sp-account-cost-summary" data-test="supplier-account-cost-summary">
            <span class="sp-account-cost-summary-item is-local">
              <em>今日总成本</em>
              <b>{{ formatCNY(costTotals.local) }}</b>
            </span>
            <span
              class="sp-account-cost-summary-item is-subscription"
              data-test="supplier-account-subscription-cost"
              title="筛选范围内各账号今日订阅套餐按实付金额 / 套餐额度折算后的真实成本之和（不含余额扣费）"
            >
              <em>今日订阅真实成本</em>
              <b>{{ formatCNY(costTotals.subscription) }}</b>
            </span>
            <button
              class="sp-account-cost-summary-item is-upstream sp-cost-summary-trigger"
              type="button"
              data-test="supplier-account-upstream-cost-trigger"
              title="点击查看今日上游花费去向明细"
              @click="openUpstreamCostDetail"
            >
              <em>今日上游总成本</em>
              <b>{{ formatCNY(costTotals.upstream) }}</b>
            </button>
            <span
              class="sp-account-cost-summary-item"
              :class="costTotals.profit === null ? '' : costTotals.profit > 0 ? 'is-profit' : 'is-loss'"
              title="各账号收益（本地 − 上游）之和，仅统计同时有上游与本地成本的账号；与顶部两个总成本之差可能因部分账号缺一侧数据而不相等"
            >
              <em>今日总收益</em>
              <b>{{ costTotals.profit === null ? '—' : formatSignedCNY(costTotals.profit) }}</b>
            </span>
          </div>
          <!-- 刷新排在首位：这一排里只有它是「就地重取数据、不打开任何弹窗」的动作，
               其余按钮都会开弹窗或跳到别处。放排头后一眼就能找到。 -->
          <button
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-refresh sp-account-refresh"
            type="button"
            data-test="supplier-account-refresh"
            :disabled="loading"
            @click="refreshAccountsWorkbench"
          >
            {{ loading ? '刷新中…' : '刷新' }}
          </button>
          <button
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-test"
            type="button"
            data-test="supplier-account-batch-test"
            :disabled="!batchTesting && (loading || batchTestPreparing || total === 0)"
            @click="handleSupplierBatchTestButton"
          >
            {{ batchTesting ? '查看测试进度' : batchTestPreparing ? '准备测试中…' : '测试当前筛选' }}
          </button>
          <button
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-logs"
            type="button"
            data-test="supplier-account-rate-guard-logs"
            :class="{ 'has-pending': accountRateGuardPendingCount > 0 }"
            @click="openAccountRateGuardLogs"
          >
            倍率守护日志
            <span
              v-if="accountRateGuardPendingCount > 0"
              class="sp-account-rate-guard-pending-count"
              data-test="supplier-account-rate-guard-pending-count"
            >{{ accountRateGuardPendingCount }}</span>
          </button>
          <!-- 「健康守护详情」与上面的「倍率守护日志」同属守护任务的查看入口，刻意紧邻放置、
               并复用同一个琥珀色，让两者在工具栏里表现为一组（页面既有做法同此：
               「绑定分组」「按分组绑定」共用青）。
               注：刷新移到排头后，琥珀与下方「调度切换日志」的橙色之间不再隔着别的按钮。
               若日后觉得这两色贴太近难分辨，把「调度切换日志」再往后挪一格即可。 -->
          <button
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-health-guard"
            type="button"
            data-test="supplier-account-health-guard-detail"
            @click="openHealthGuardDetail"
          >
            健康守护详情
          </button>
          <!-- 与「倍率守护日志」刻意不相邻：两者都属日志族但配色不同（琥珀 / 橙），
               挨在一起会因为两色本身接近而更难分辨。 -->
          <button
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-election-logs"
            type="button"
            data-test="supplier-account-election-change-logs"
            title="查看分组择优调度把哪些账号的调度开关拨动过"
            @click="openElectionChangeLogs()"
          >
            调度切换日志
          </button>
          <!-- 调度账号告警入口。原来它是页面最顶部的一条横幅：占满整行、把下方表格整体推下去，
               而它要表达的只是一个计数 + 一句说明。做成带角标的按钮后信息量不变
               （分类计数改挂 title），且不再挤压首屏。
               角标与按钮配色跟随最高级别：出现 critical 就整体转红，否则保持琥珀。 -->
          <button
            v-if="schedulingAlertSummary.total > 0"
            class="sp-button sp-account-toolbar-btn sp-account-toolbar-alerts"
            :class="{ 'is-critical': schedulingAlertSummary.hasCritical }"
            type="button"
            data-test="supplier-account-scheduling-alerts"
            :title="schedulingAlertButtonHint"
            @click="alertDetailVisible = true"
          >
            调度告警
            <span
              class="sp-account-alert-count"
              :class="{ 'is-critical': schedulingAlertSummary.hasCritical }"
              data-test="supplier-account-scheduling-alert-count"
            >{{ schedulingAlertSummary.total }}</span>
          </button>
          <div ref="toolbarMoreGroup" class="sp-account-toolbar-more-group">
            <button
              class="sp-button sp-account-toolbar-btn sp-account-toolbar-more-trigger"
              type="button"
              data-test="supplier-account-toolbar-more"
              aria-controls="supplier-account-toolbar-more-menu"
              :aria-expanded="toolbarMoreOpen"
              @click="toolbarMoreOpen = !toolbarMoreOpen"
            >
              更多
              <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': toolbarMoreOpen }" />
            </button>
            <div v-show="toolbarMoreOpen" id="supplier-account-toolbar-more-menu" class="sp-account-toolbar-more-menu">
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-create" type="button"
                data-test="supplier-account-create" @click="runToolbarMoreAction(openCreateAccountDialog)">添加账号</button>
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-sync-models" type="button"
                data-test="supplier-account-sync-upstream-models"
                :disabled="syncModelsTargets.length === 0 || syncModelsSubmitting"
                :title="syncModelsButtonHint"
                @click="runToolbarMoreAction(openSyncModelsDialog)">
                同步上游模型
                <span v-if="syncModelsTargets.length > 0" class="sp-account-bind-count" data-test="supplier-account-sync-upstream-models-count">{{ syncModelsTargets.length }}</span>
              </button>
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-sync-remarks" type="button"
                data-test="supplier-account-batch-sync-remarks"
                :disabled="selectedAccounts.length === 0 || remarkBatchSubmitting"
                :title="remarkBatchButtonHint"
                @click="runToolbarMoreAction(runBatchSyncRemark)">
                批量同步备注
                <span v-if="selectedAccounts.length > 0" class="sp-account-bind-count" data-test="supplier-account-batch-sync-remarks-count">{{ selectedAccounts.length }}</span>
              </button>
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-bind-groups" type="button"
                :class="{ 'has-selection': selectedBindableAccounts.length > 0 }"
                data-test="supplier-account-batch-bind-groups"
                :disabled="selectedBindableAccounts.length === 0 || batchBindSubmitting"
                :title="batchBindGroupsButtonHint"
                @click="runToolbarMoreAction(openBatchBindGroupsDialog)">
                绑定分组
                <span v-if="selectedBindableAccounts.length > 0" class="sp-account-bind-count" data-test="supplier-account-batch-bind-count">{{ selectedBindableAccounts.length }}</span>
              </button>
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-bind-by-group" type="button"
                data-test="supplier-account-bind-by-group" :disabled="batchBindSubmitting"
                @click="runToolbarMoreAction(openBindByGroupDialog)">按分组绑定</button>
              <!-- 与自动化页的任务编辑弹窗共用同一份弹窗组件：这里原地打开、直接改那份任务配置。
                   放在「更多」里而不是行内：它们改的是全局任务配置，不属于某一行账号。 -->
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-config-health-guard" type="button"
                data-test="supplier-account-config-health-guard"
                @click="runToolbarMoreAction(() => openAutomationConfigDialog('health-guard'))">配置健康守护账号</button>
              <button class="sp-button sp-account-toolbar-btn sp-account-toolbar-config-election" type="button"
                data-test="supplier-account-config-election-groups"
                @click="runToolbarMoreAction(() => openAutomationConfigDialog('election'))">配置参与择优的分组</button>
            </div>
          </div>
        </div>
      </div>
    </section>
    <div v-if="error" class="sp-alert sp-error-line">{{ error }}</div>

    <section class="sp-panel sp-account-workbench">
      <header class="sp-panel-head sp-account-panel-head">
        <div class="sp-panel-title">
          <span class="sp-section-index">01</span>
          <div>
            <h2>上游账号表</h2>
            <span>当前筛选共 {{ total }} 个上游账号</span>
          </div>
        </div>
        <div class="sp-account-quick-filters" role="group" aria-label="账号快捷过滤">
          <button
            v-for="option in accountQuickFilterOptions"
            :key="option.key"
            :data-test="`supplier-account-quick-filter-${option.key}`"
            :class="['sp-account-quick-filter', { active: accountQuickFilter === option.key }]"
            type="button"
            @click="selectAccountQuickFilter(option.key)"
          >
            <span>{{ option.label }}</span><strong>{{ option.count }}</strong>
          </button>
        </div>
        <div class="sp-account-legend" aria-label="本地账号匹配状态图例">
          <span><i class="matched"></i>已匹配</span>
          <span><i class="unmatched"></i>未匹配</span>
          <span><i class="conflict"></i>匹配冲突</span>
        </div>
        <div class="sp-account-mobile-sort" data-test="supplier-account-mobile-sort">
          <Select
            :model-value="sortBy"
            class="sp-account-mobile-sort-field"
            :options="mobileSortOptions"
            :searchable="false"
            aria-label="排序字段"
            @update:model-value="handleMobileSortKeyChange"
          />
          <button class="sp-button sp-account-mobile-sort-order" type="button"
            data-test="supplier-account-mobile-sort-order" :disabled="!sortBy"
            :aria-label="sortOrder === 'asc' ? '当前升序，切换为降序' : '当前降序，切换为升序'"
            @click="handleAccountSort(sortBy, sortOrder === 'asc' ? 'desc' : 'asc')">
            {{ sortOrder === 'asc' ? '升序 ↑' : '降序 ↓' }}
          </button>
        </div>
      </header>

      <div class="sp-account-table-shell">
        <DataTable
          :key="accountTableSortKey"
          :columns="accountColumns"
          :data="items"
          :loading="loading"
          row-key="id"
          server-side-sort
          :default-sort-key="sortBy"
          :default-sort-order="sortOrder"
          clickable-rows
          selectable
          :selected-keys="selectedAccountKeys"
          :selection-label="accountSelectionLabel"
          @update:selected-keys="selectedAccountKeys = $event"
          @selection-change="selectedAccountKeys = $event"
          @sort="handleAccountSort"
          @row-click="openDrawer"
        >
          <template #cell-provider_name="{ row: account }">
            <div
              :class="[
                'sp-provider-cell',
                'sp-provider-cell-link',
                supplierTone(account.provider_id).chip,
                { 'provider-disabled': isProviderDisabled(account) },
              ]"
              role="link"
              tabindex="0"
              :title="`打开供应商「${account.provider_name || '—'}」的主页`"
              :data-test="`provider-chip-${account.provider_id}`"
              @click.stop="openProviderPage(account)"
              @keydown.enter.prevent.stop="openProviderPage(account)"
              @keydown.space.prevent.stop="openProviderPage(account)"
            >
              <span
                :class="['sp-provider-dot', supplierTone(account.provider_id).dot]"
                aria-hidden="true"
              ></span>
              <div class="sp-account-copy">
                <div class="sp-entity">{{ account.provider_name || '—' }}</div>
                <div class="sp-sub sp-account-meta">
                  <span>供应商 #{{ account.provider_id }}</span>
                </div>
                <div class="sp-account-meta sp-provider-finance">
                  <span class="sp-finance-item">
                    <em>今日</em>
                    <b>{{ formatCNY(account.supplier_today_cost) }}</b>
                  </span>
                  <span class="sp-finance-item">
                    <em>余额</em>
                    <b :class="{ 'is-low': isSupplierBalanceLow(account) }">{{ formatCNY(account.supplier_current_balance) }}</b>
                  </span>
                </div>
              </div>
            </div>
          </template>

          <template #cell-upstream_account_key="{ row: account }">
            <div class="sp-account-identity">
              <span class="sp-account-avatar" aria-hidden="true">{{ accountInitial(account) }}</span>
              <div class="sp-account-copy">
                <div class="sp-entity">{{ account.name || '—' }}</div>
                <div class="sp-sub sp-account-meta">
                  <span
                    v-if="effectivePlatform(account) !== 'unknown'"
                    :class="['sp-platform-badge', platformBadgeClass(effectivePlatform(account))]"
                  >
                    {{ platformLabel(effectivePlatform(account)) }}
                  </span>
                  <span v-else class="sp-account-muted">—</span>
                  <span class="sp-account-key" :title="account.upstream_account_key || '—'">
                    {{ account.upstream_account_key || '—' }}
                  </span>
                </div>
                <!-- 密钥归属的上游分组名。令牌名（account.name）是建密钥时随手起的名字，
                     分组才说明这条上游账号实际挂在哪个池子里；「账号绑定的分组」列展示的是
                     本地账号绑定的本地分组，两者语义不同，所以这里必须带上「上游分组」标签。 -->
                <div
                  v-if="account.group_name || account.group_key"
                  class="sp-sub sp-account-upstream-group"
                  :class="{ 'is-mismatch': upstreamGroupNameMismatch(account) }"
                  :title="account.group_name || account.group_key"
                >
                  <span class="sp-account-upstream-group-label">上游分组</span>
                  <span class="sp-account-upstream-group-name">{{ account.group_name || account.group_key }}</span>
                  <span
                    v-if="upstreamGroupNameMismatch(account)"
                    class="sp-account-upstream-group-warn"
                    :title="UPSTREAM_GROUP_NAME_MISMATCH_HINT"
                  >与账号名不一致</span>
                </div>
              </div>
            </div>
          </template>

          <template #cell-local_account_name="{ row: account }">
            <!-- 整格 hover 浮出完整备注；不修改通用浮层组件，触发区与浮层都在页面层组合。
                 备注同时以单行省略形式常驻在第三行。 -->
            <div
              class="sp-local-account-hover-zone"
              @mouseenter="openRemarkHover($event, account)"
              @mouseleave="scheduleCloseRemarkHover"
            >
              <!-- 上游改了密钥名后本地旧名对不上，行会变成未匹配。后端能唯一确定「疑似就是它」时
                   就把本地账号名显示出来，否则这一列只剩一个「未匹配」徽标，用户无从知道该改哪个账号。 -->
              <div
                v-if="account.local_account_match_status === 'unmatched' && suspectedLocalAccountName(account)"
                class="sp-local-account-cell"
              >
                <span
                  class="sp-match-badge unmatched"
                  :title="SUSPECTED_LOCAL_ACCOUNT_HINT"
                >
                  疑似未匹配
                </span>
                <strong :title="SUSPECTED_LOCAL_ACCOUNT_HINT">{{ suspectedLocalAccountName(account) }}</strong>
              </div>
              <span
                v-else-if="account.local_account_match_status === 'unmatched'"
                class="sp-match-badge unmatched"
                :title="UNBINDABLE_ACCOUNT_HINT"
              >
                未匹配
              </span>
              <span
                v-else-if="account.local_account_match_status === 'conflict'"
                class="sp-match-badge conflict"
                :title="UNBINDABLE_ACCOUNT_HINT"
              >
                匹配冲突（{{ account.local_account_match_count }}）
              </span>
              <div
                v-else-if="account.local_account_match_status === 'matched'"
                class="sp-local-account-cell"
              >
                <div class="sp-local-account-badge-line">
                  <span class="sp-match-badge matched">已匹配</span>
                  <!-- 绑定是持久化的，上游改名不会把这一行打散；这里只提示本地名还是旧的，
                       点「快捷改名」对齐后标记自动消失。 -->
                  <span
                    v-if="account.name_change_pending"
                    class="sp-account-upstream-group-warn"
                    :title="UPSTREAM_NAME_CHANGED_HINT"
                  >上游已改名</span>
                </div>
                <strong>{{ displayValue(account.local_account_name) }}</strong>
                <!-- 第三行直接显示匹配到的本地账号备注（accounts.notes）：单行省略，
                     显示不全的部分鼠标移入整格时由悬浮标签展示完整内容。 -->
                <span
                  v-if="account.local_account_notes"
                  class="sp-account-remark sp-local-account-remark-line"
                >{{ account.local_account_notes }}</span>
              </div>
              <span v-else class="sp-account-muted">—</span>
            </div>
          </template>

          <template #cell-upstream_cost="{ row: account }">
            <div class="sp-account-cost-cell">
              <span class="sp-cost-line" title="当日上游成本，由「供应商账号成本同步」任务写入；尚未同步时显示 —"><em>上游</em>{{ formatCNY(account.upstream_cost) }}</span>
              <span class="sp-cost-line" title="当日本地该账号的本地成本（订阅套餐按实付/额度比例折算）；未匹配本地账号时显示 —"><em>本地</em>{{ formatCNY(account.local_cost) }}</span>
              <span
                v-if="accountProfit(account) !== null"
                class="sp-cost-delta"
                :class="accountProfitTone(account)"
              >收益 {{ formatSignedCNY(accountProfit(account) as number) }}</span>
            </div>
          </template>

          <template #cell-local_account_priority="{ row: account }">
            <div class="sp-priority-schedulable-cell">
              <div v-if="canEditPriority(account)" class="sp-priority-cell" @click.stop>
                <Input
                  v-if="editingPriorityAccountID === account.local_account_id"
                  ref="priorityInput"
                  v-model="priorityDraft"
                  type="number"
                  class="sp-priority-input"
                  :disabled="savingPriorityAccountID === account.local_account_id"
                  @click.stop
                  @enter="savePriority(account)"
                  @keydown.esc="cancelPriorityEdit"
                  @blur="savePriority(account)"
                />
                <button
                  v-else
                  type="button"
                  class="sp-account-number sp-priority-trigger"
                  :disabled="savingPriorityAccountID === account.local_account_id"
                  title="点击编辑账号优先级"
                  @click.stop="startPriorityEdit(account)"
                >
                  {{ displayValue(account.local_account_priority) }}
                </button>
              </div>
              <span v-else class="sp-account-muted">—</span>
              <button
                v-if="canToggleSchedulable(account)"
                type="button"
                class="relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 dark:focus:ring-offset-dark-800"
                :class="account.local_account_schedulable ? 'bg-primary-500 hover:bg-primary-600' : 'bg-gray-200 hover:bg-gray-300 dark:bg-dark-600 dark:hover:bg-dark-500'"
                :disabled="togglingSchedulableID === account.local_account_id"
                :aria-pressed="account.local_account_schedulable"
                aria-label="是否调度"
                :title="schedulableToggleTitle(account)"
                @click.stop="handleToggleSchedulable(account)"
              >
                <span
                  class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                  :class="account.local_account_schedulable ? 'translate-x-4' : 'translate-x-0'"
                />
              </button>
              <span v-else class="sp-account-muted">—</span>
            </div>
          </template>

          <template #cell-rate_multiplier="{ row: account }">
            <div class="sp-status-rate-cell">
              <span
                v-if="account.status || account.raw_status"
                :class="['sp-local-status', upstreamStatusTone(account.status || account.raw_status)]"
                :title="account.raw_status && account.raw_status !== account.status ? ('原始: ' + account.raw_status) : undefined"
              >
                {{ upstreamStatusLabel(account.status || account.raw_status) }}
              </span>
              <span v-else class="sp-account-muted">—</span>
              <span :class="['sp-account-rate', platformTextClass(effectivePlatform(account))]">
                {{ formatRate(account.rate_multiplier) }}
              </span>
            </div>
          </template>

          <template #cell-group_name="{ row: account }">
            <div class="sp-account-group-stack">
              <div v-if="account.binding_groups?.length" class="sp-account-groups">
                <!-- 用 <template v-for> 而不是给徽标套一层 span：本页 spec 断言
                     `.sp-account-groups > span` 恰好等于徽标数，套壳会让它数到包装元素。
                     因此「默认」标记也只能用非 span 标签（small），否则同样会被数进去。 -->
                <template v-for="group in account.binding_groups" :key="group.id">
                  <GroupBadge
                    :name="group.name"
                    :platform="group.platform"
                    :subscription-type="group.subscription_type"
                    :rate-multiplier="group.rate_multiplier"
                    :show-rate="true"
                    :always-show-rate="true"
                  />
                  <small
                    v-if="isGroupDefaultAccount(group.id, account)"
                    class="sp-account-group-default-tag"
                    title="该账号是本分组的默认账号：它健康时本组只开它一个，其余成员让位"
                  >默认</small>
                </template>
              </div>
              <span v-else class="sp-account-muted">—</span>
              <span
                v-if="account.group_status === 'inactive' || account.group_status === 'missing'"
                class="sp-upstream-group-deleted"
                :title="account.group_status === 'inactive' ? '上游分组已失效' : '上游分组已删除'"
              >
                上游分组已{{ account.group_status === 'inactive' ? '失效' : '删除' }}
                <template v-if="account.group_name">（{{ account.group_name }}）</template>
              </span>
            </div>
          </template>

          <template #cell-local_account_status="{ row: account }">
            <div class="sp-local-status-cell">
              <span
                v-if="isMatchedLocalAccount(account)"
                :class="['sp-local-status', localAccountStatusTone(account.local_account_status)]"
              >
                {{ localAccountStatusLabel(account.local_account_status) }}
              </span>
              <span v-else class="sp-account-muted">—</span>
            </div>
          </template>

          <template #cell-local_account_last_test_status="{ row: account }">
            <div class="sp-test-status-cell">
              <div class="sp-test-result-line">
                <button
                  v-if="isFailedTest(account)"
                  type="button"
                  class="sp-test-status failed"
                  title="查看测试失败详情"
                  @click.stop="openTestErrorDialog(account)"
                >
                  {{ accountTestStatusLabel(account.local_account_last_test_status) }}
                </button>
                <span
                  v-else-if="isMatchedLocalAccount(account) && account.local_account_last_test_status"
                  :class="['sp-test-status', accountTestStatusTone(account.local_account_last_test_status)]"
                >
                  {{ accountTestStatusLabel(account.local_account_last_test_status) }}
                </span>
                <span v-else class="sp-account-muted">—</span>
                <span
                  v-if="successLatencyLabel(account)"
                  class="sp-test-latency"
                  :title="'上次测试成功' + successLatencyLabel(account)"
                >用时 <strong>{{ successLatencyValue(account) }}</strong></span>
              </div>
              <div
                v-if="recentHealthRate(account) !== null"
                class="sp-test-recent"
                :title="recentHealthTitle(account)"
              >
                <span class="sp-recent-label">近1h</span>
                <span :class="['sp-recent-rate', recentHealthRateTone(account)]"><strong>{{ recentHealthRate(account) }}%</strong></span>
                <span v-if="recentHealthAvgLabel(account)" class="sp-recent-avg">均<strong>{{ recentHealthAvgLabel(account) }}</strong></span>
              </div>
              <button
                v-if="hasRepeatedGuardFailures(account)"
                type="button"
                class="sp-guard-failure-hint"
                title="查看守护检测失败记录"
                :data-test="'supplier-account-guard-failures-' + account.local_account_id"
                @click.stop="openGuardFailureDialog(account)"
              ><em>守护连续失败</em> <strong>{{ guardFailureCount(account) }}</strong> 次</button>
              <span
                v-if="hasGuardSuccesses(account)"
                class="sp-guard-success-hint"
              ><em>守护连续成功</em> <strong>{{ guardHealthyCount(account) }}</strong> 次</span>
            </div>
          </template>

          <template #cell-local_account_last_tested_at="{ row: account }">
            <div v-if="isMatchedLocalAccount(account)" class="sp-account-test-times">
              <span>
                <em>上次测试</em>
                {{ formatTime(account.local_account_last_tested_at) }}
              </span>
              <span :class="['sp-guard-test-time', { 'is-stale': isGuardCheckStale(account) }]">
                <em>守护检测</em>
                <strong :title="guardCheckStaleTitle(account)">
                  {{ formatTime(account.local_account_health_guard_last_checked_at) }}
                </strong>
                <span v-if="isGuardCheckStale(account)" class="sr-only">守护检测已滞后</span>
              </span>
            </div>
            <span v-else class="sp-account-muted">—</span>
          </template>

          <template #cell-actions="{ row: account }">
            <div class="sp-account-row-actions" @click.stop>
              <!-- 未匹配到本地账号的行没有可管理的本地账号，行内动作整组隐藏。 -->
              <template v-if="canManageLocalAccount(account)">
                <button
                  class="sp-button small sp-account-action-test"
                  type="button"
                  :disabled="testingAccountID === account.local_account_id || accountActionLoadingID === account.local_account_id || duplicatingAccountID === account.local_account_id"
                  :data-test="`supplier-account-test-${account.local_account_id}`"
                  @click.stop="openLocalAccountTest(account)"
                >{{ testingAccountID === account.local_account_id ? '加载中…' : '测试账号' }}</button>
                <button
                  class="sp-button small sp-account-action-binding"
                  type="button"
                  :disabled="accountActionLoadingID === account.local_account_id || testingAccountID === account.local_account_id || duplicatingAccountID === account.local_account_id"
                  @click.stop="openAccountBindingEditor(account)"
                >编辑绑定</button>
                <button
                  class="sp-button small sp-account-action-edit"
                  type="button"
                  :disabled="accountActionLoadingID === account.local_account_id || testingAccountID === account.local_account_id || duplicatingAccountID === account.local_account_id"
                  :data-test="`supplier-account-edit-${account.local_account_id}`"
                  @click.stop="openLocalAccountEditor(account)"
                >编辑</button>
              </template>
              <!--
                其余动作收进「更多」下拉。操作栏原本最多并排 12 个按钮，每一行都把列宽顶到需要横向滚动，
                而「查看」「恢复状态」这类低频动作夹在中间，找起来比按分组展开更慢。
                这里只留测试 / 绑定 / 编辑三个高频动作，其余按需展开。
              -->
              <button
                class="sp-button small ghost sp-account-more"
                type="button"
                title="更多操作"
                :aria-expanded="accountActionMenu.open && accountActionMenu.account?.id === account.id"
                :data-test="`supplier-account-more-${account.id}`"
                @click.stop="openAccountActionMenu(account, $event)"
              >
                <Icon name="more" size="sm" />
                <span>更多</span>
              </button>
            </div>
          </template>

          <template #empty>
            <div class="sp-account-empty">
              <strong>暂无上游账号数据</strong>
              <span>请先同步供应商上游账号，或调整当前筛选条件。</span>
            </div>
          </template>
        </DataTable>
      </div>

      <footer v-if="total > 0" class="sp-account-pagination">
        <div class="sp-account-page-size">
          <span>每页显示</span>
          <Select
            :model-value="pageSize"
            class="sp-account-page-size-select"
            :options="pageSizeOptions"
            :searchable="false"
            @update:model-value="handlePageSizeChange"
          />
          <span>条</span>
        </div>
        <Pagination
          class="sp-data-pagination"
          :page="page"
          :total="total"
          :page-size="pageSize"
          :show-page-size-selector="false"
          @update:page="handlePageChange"
        />
      </footer>
    </section>

    <!--
      回到顶部：账号列表动辄几十页，翻到列表底部后筛选区已在屏幕外，
      这里提供一个常驻视口的返回入口。用 v-if 而不是 v-show，
      避免按钮在顶部时仍占用焦点（键盘 Tab 会落到看不见的按钮上）。
    -->
    <Transition name="sp-scroll-top">
      <button
        v-if="showScrollTop"
        class="sp-scroll-top"
        type="button"
        aria-label="回到顶部"
        title="回到顶部"
        data-test="supplier-account-scroll-top"
        @click="scrollToTop"
      >
        <svg class="sp-scroll-top-ring" viewBox="0 0 44 44" aria-hidden="true">
          <circle class="sp-scroll-top-ring-track" cx="22" cy="22" r="20" />
          <circle
            class="sp-scroll-top-ring-progress"
            cx="22"
            cy="22"
            r="20"
            :stroke-dasharray="scrollTopRingCircumference"
            :stroke-dashoffset="scrollTopRingOffset"
          />
        </svg>
        <svg class="sp-scroll-top-icon" viewBox="0 0 24 24" aria-hidden="true">
          <path d="M12 18.5V5.5" />
          <path d="M6.5 11L12 5.5l5.5 5.5" />
        </svg>
      </button>
    </Transition>

    <SupplierDrawer
      :show="Boolean(selected)"
      :title="selected?.name || selected?.upstream_account_key || '上游账号详情'"
      eyebrow="ACCOUNT DETAIL"
      @close="selected = null"
    >
      <template v-if="selected">
        <div class="sp-detail-grid">
          <div class="sp-detail-cell"><span>供应商</span><b>{{ displayValue(selected.provider_name) }}</b></div>
          <div class="sp-detail-cell"><span>平台</span><b>{{ effectivePlatform(selected) !== 'unknown' ? platformLabel(effectivePlatform(selected)) : '—' }}</b></div>
          <div class="sp-detail-cell"><span>上游账号名称</span><b>{{ displayValue(selected.name) }}</b></div>
          <div class="sp-detail-cell"><span>上游 Key</span><b>{{ displayValue(selected.upstream_account_key) }}</b></div>
          <div class="sp-detail-cell"><span>匹配状态</span><b>{{ localAccountMatchLabel(selected) }}</b></div>
          <div class="sp-detail-cell"><span>本地账号</span><b>{{ localAccountDisplayName(selected) }}</b></div>
          <div class="sp-detail-cell"><span>优先级</span><b>{{ localDetailValue(selected, selected.local_account_priority) }}</b></div>
          <div class="sp-detail-cell"><span>上游倍率</span><b>{{ formatRate(selected.rate_multiplier) }}</b></div>
          <div class="sp-detail-cell">
            <span>上游分组</span>
            <b>
              {{ selected.group_name || selected.group_key || '—' }}
              <template v-if="selected.group_status === 'inactive'">（已失效）</template>
              <template v-else-if="selected.group_status === 'missing'">（已删除）</template>
            </b>
          </div>
          <div class="sp-detail-cell"><span>本地账号状态</span><b>{{ isMatchedLocalAccount(selected) ? localAccountStatusLabel(selected.local_account_status) : '—' }}</b></div>
          <div class="sp-detail-cell"><span>是否调度</span><b>{{ localSchedulableLabel(selected) }}</b></div>
          <div class="sp-detail-cell">
            <span>测试结果</span>
            <b class="sp-detail-test-result">
              {{ isMatchedLocalAccount(selected) ? accountTestStatusLabel(selected.local_account_last_test_status) : '—' }}
              <span
                v-if="successLatencyLabel(selected)"
                class="sp-test-latency"
                :title="'上次测试成功' + successLatencyLabel(selected)"
              >用时 <strong>{{ successLatencyValue(selected) }}</strong></span>
              <button
                v-if="hasRepeatedGuardFailures(selected)"
                type="button"
                class="sp-guard-failure-hint"
                title="查看守护检测失败记录"
                @click.stop="openGuardFailureDialog(selected)"
              ><em>守护连续失败</em> <strong>{{ guardFailureCount(selected) }}</strong> 次</button>
              <span
                v-if="hasGuardSuccesses(selected)"
                class="sp-guard-success-hint"
              ><em>守护连续成功</em> <strong>{{ guardHealthyCount(selected) }}</strong> 次</span>
            </b>
          </div>
          <div class="sp-detail-cell">
            <span>测试时间</span>
            <b v-if="isMatchedLocalAccount(selected)" class="sp-detail-test-times">
              <span><em>上次测试</em>{{ formatTime(selected.local_account_last_tested_at) }}</span>
              <span :class="['sp-guard-test-time', { 'is-stale': isGuardCheckStale(selected) }]">
                <em>守护检测</em>
                <strong :title="guardCheckStaleTitle(selected)">{{ formatTime(selected.local_account_health_guard_last_checked_at) }}</strong>
                <span v-if="isGuardCheckStale(selected)" class="sr-only">守护检测已滞后</span>
              </span>
            </b>
            <b v-else>—</b>
          </div>
          <div class="sp-detail-cell"><span>余额（供应商汇总）</span><b>{{ formatCNY(selected.supplier_current_balance) }}</b></div>
          <div class="sp-detail-cell"><span>今日消费（供应商汇总）</span><b>{{ formatCNY(selected.supplier_today_cost) }}</b></div>
          <div class="sp-detail-cell"><span>上游状态</span><b>{{ upstreamStatusLabel(selected.status || selected.raw_status) }}</b></div>
          <div class="sp-detail-cell"><span>最近同步</span><b>{{ formatTime(selected.last_seen_at) }}</b></div>
          <div class="sp-detail-cell"><span>失效时间</span><b>{{ formatTime(selected.inactive_at) }}</b></div>
        </div>
      </template>
    </SupplierDrawer>

    <BaseDialog
      :show="Boolean(businessPlatformAccount)"
      title="配置业务平台"
      @close="closeBusinessPlatformDialog"
    >
      <div v-if="businessPlatformAccount" class="sp-business-platform-dialog">
        <dl class="sp-business-platform-summary">
          <div>
            <dt>本地账号</dt>
            <dd>{{ businessPlatformAccount.local_account_name || businessPlatformAccount.name || `账号 #${businessPlatformAccount.local_account_id}` }}</dd>
          </div>
          <div>
            <dt>接入平台</dt>
            <dd>{{ platformLabel(normalizePlatform(businessPlatformAccount.local_account_platform) || 'unknown') }}</dd>
          </div>
        </dl>
        <label class="sp-business-platform-field">
          <span>业务平台</span>
          <Select
            v-model="businessPlatformDraft"
            class="w-full"
            :options="businessPlatformOptions"
            :searchable="false"
          />
        </label>
        <p class="sp-business-platform-hint">
          仅影响供应商模块中的平台归类和健康守护模型，不会修改账号接入协议或原始平台。
        </p>
      </div>
      <template #footer>
        <button
          class="sp-business-platform-cancel"
          type="button"
          :disabled="savingBusinessPlatform"
          @click="closeBusinessPlatformDialog"
        >取消</button>
        <button
          class="sp-business-platform-save"
          type="button"
          :disabled="savingBusinessPlatform"
          @click="saveBusinessPlatform"
        >{{ savingBusinessPlatform ? '保存中' : '保存' }}</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="Boolean(remarkAccount)"
      title="维护备注"
      @close="closeAccountRemarkDialog"
    >
      <div v-if="remarkAccount" class="sp-account-remark-dialog">
        <p class="sp-account-remark-target">
          <span>{{ remarkAccount.provider_name }}</span>
          <strong>{{ remarkAccount.name || remarkAccount.upstream_account_key }}</strong>
        </p>
        <TextArea
          v-model="remarkDraft"
          label="备注"
          :rows="4"
          :disabled="savingAccountRemark"
          placeholder="留空即清除备注"
          hint="备注会显示在列表的「本地账号状态」列，最多显示两行。"
        />
      </div>
      <template #footer>
        <button
          class="sp-button"
          type="button"
          :disabled="savingAccountRemark"
          @click="closeAccountRemarkDialog"
        >取消</button>
        <button
          class="sp-button primary"
          type="button"
          :disabled="savingAccountRemark"
          @click="saveAccountRemark"
        >{{ savingAccountRemark ? '保存中' : '保存' }}</button>
      </template>
    </BaseDialog>

    <!-- 一键创建本地账号：平台可不选（走自动推导），也可手动指定并记住到上游分组。 -->
    <BaseDialog
      :show="Boolean(localCreatePlatformAccount)"
      title="一键创建本地账号"
      @close="closeLocalCreatePlatformDialog"
    >
      <div v-if="localCreatePlatformAccount" class="sp-account-remark-dialog">
        <p class="sp-account-remark-target">
          <span>{{ localCreatePlatformAccount.provider_name }}</span>
          <strong>{{ localCreatePlatformAccount.name || localCreatePlatformAccount.upstream_account_key }}</strong>
        </p>
        <p
          class="sp-local-create-platform-hint"
          :class="{ 'is-required': localCreatePlatformRequired }"
        >
          {{ localCreatePlatformRequired
            ? '该账号无法自动推导业务平台，请手动选择业务平台后再创建。'
            : '业务平台可不选，默认按现有规则自动推导；手动选择后会记到该上游分组，下次同分组账号自动复用。' }}
        </p>
        <Select
          v-model="localCreatePlatformDraft"
          class="w-full"
          :options="platformOptions"
          :searchable="true"
          :clearable="true"
          :error="localCreatePlatformRequired"
          placeholder="默认（自动推导平台）"
        />
      </div>
      <template #footer>
        <button
          class="sp-button"
          type="button"
          :disabled="creatingLocalAccountID !== null"
          @click="closeLocalCreatePlatformDialog"
        >取消</button>
        <button
          class="sp-button primary"
          type="button"
          :disabled="creatingLocalAccountID !== null"
          @click="confirmLocalCreateWithPlatform"
        >{{ creatingLocalAccountID !== null ? '创建中' : '创建本地账号' }}</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="Boolean(testErrorAccount)"
      title="测试失败详情"
      width="normal"
      @close="testErrorAccount = null"
    >
      <div v-if="testErrorAccount" class="sp-test-error-dialog">
        <div class="sp-test-error-meta">
          <span>本地账号</span>
          <strong>{{ displayValue(testErrorAccount.local_account_name) }}</strong>
        </div>
        <div class="sp-test-error-meta">
          <span>上次测试时间</span>
          <strong>{{ formatTime(testErrorAccount.local_account_last_tested_at) }}</strong>
        </div>
        <div class="sp-test-error-message">
          {{ testErrorAccount.local_account_last_test_error || '暂无错误详情' }}
        </div>
      </div>
    </BaseDialog>

    <!-- 健康守护任务最近一次运行的完整详情：执行结论 + 结果明细（含健康守护明细表），
         结构与自动化页的「运行详情」弹窗一致 —— 由 SupplierHealthGuardRunDialog 承载。 -->
    <SupplierHealthGuardRunDialog
      :show="healthGuardDetailVisible"
      :run="healthGuardDetailRun"
      :loading="healthGuardDetailLoading"
      @close="closeHealthGuardDetail"
    />

    <BaseDialog
      :show="alertDetailVisible"
      title="调度账号告警明细"
      width="wide"
      @close="closeAlertDetail"
    >
      <div class="sp-alert-detail-dialog">
        <p v-if="!schedulingAlertSummary.affected.length" class="sp-alert-detail-empty">
          当前筛选下没有告警账号
        </p>
        <ul v-else class="sp-alert-list">
          <li
            v-for="entry in schedulingAlertSummary.affected"
            :key="entry.account.id"
            class="sp-alert-list-item"
          >
            <button type="button" class="sp-alert-list-account" @click="openDrawer(entry.account)">
              <span class="sp-alert-list-name">{{ displayValue(entry.account.local_account_name || entry.account.name) }}</span>
              <span class="sp-alert-list-provider">{{ entry.account.provider_name }}</span>
            </button>
            <span class="sp-alert-list-tags">
              <span
                v-for="alert in entry.alerts"
                :key="alert.key"
                :class="['sp-alert-chip', alert.severity === 'critical' ? 'is-critical' : 'is-warning']"
              >{{ SCHEDULING_ALERT_LABELS[alert.key] }}</span>
            </span>
          </li>
        </ul>
      </div>
    </BaseDialog>

    <BaseDialog
      :show="Boolean(guardFailureAccount)"
      title="守护检测失败记录"
      width="wide"
      @close="closeGuardFailureDialog"
    >
      <div
        v-if="guardFailureAccount"
        class="sp-guard-failure-dialog"
        :aria-busy="guardFailureLoading"
      >
        <section class="sp-guard-failure-summary" aria-label="账号状态摘要">
          <div class="sp-guard-failure-identity">
            <span class="sp-guard-failure-kicker">本地账号</span>
            <strong class="sp-guard-failure-name">
              {{ displayValue(guardFailureAccount.local_account_name) }}
            </strong>
          </div>
          <div class="sp-guard-failure-counter" aria-label="当前连续失败次数">
            <strong>
              {{ guardFailureCount(guardFailureAccount) }}
              <small>次</small>
            </strong>
            <span>当前连续失败</span>
          </div>
        </section>
        <div v-if="guardFailureLoading" class="sp-guard-failure-state" aria-live="polite">
          <span class="sp-guard-failure-spinner" aria-hidden="true"></span>
          <span>加载中…</span>
        </div>
        <p v-else-if="guardFailureError" class="sp-guard-failure-state is-error">{{ guardFailureError }}</p>
        <p v-else-if="!guardFailureRecords.length" class="sp-guard-failure-state">最近没有守护检测失败记录</p>
        <div v-else class="sp-guard-failure-table-wrap">
          <div class="sp-guard-failure-table" role="table" aria-label="守护检测失败明细">
            <div class="sp-guard-failure-table-head" role="row">
              <span role="columnheader">检测时间</span>
              <span role="columnheader">模型</span>
              <span role="columnheader" class="is-center">失败次数</span>
              <span role="columnheader">调度动作</span>
              <span role="columnheader">失败原因</span>
            </div>
            <div class="sp-guard-failure-table-body">
              <div
                v-for="(record, index) in guardFailureRecords"
                :key="`${record.checked_at}-${index}`"
                class="sp-guard-failure-row"
                :class="{ 'is-latest': index === 0 }"
                role="row"
              >
                <div role="cell">
                  <div class="sp-guard-failure-time">
                    <span>{{ formatTime(record.checked_at) }}</span>
                    <span v-if="index === 0" class="sp-guard-failure-latest">最新</span>
                  </div>
                </div>
                <div role="cell">
                  <span
                    v-if="record.model_id"
                    class="sp-guard-failure-model"
                    :title="record.model_id"
                  >
                    {{ record.model_id }}
                  </span>
                  <span v-else class="sp-guard-failure-empty">—</span>
                </div>
                <div class="is-center" role="cell">
                  <span class="sp-guard-failure-count">连续失败 {{ record.consecutive_failed }} 次</span>
                </div>
                <div role="cell">
                  <span :class="['sp-guard-failure-action', guardActionTone(record.action)]">
                    {{ guardActionLabel(record.action) }}
                  </span>
                </div>
                <div role="cell">
                  <p class="sp-guard-failure-detail">{{ guardFailureDetail(record) }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
        <p class="sp-guard-failure-hint-text">
          仅展示最近 {{ SUPPLIER_GUARD_FAILURE_RECORD_LIMIT }} 条守护检测失败记录，完整趋势见账号健康趋势页。
        </p>
      </div>
    </BaseDialog>

    <CreateAccountModal
      v-if="showCreateAccountModal"
      :show="showCreateAccountModal"
      :proxies="accountProxies"
      :groups="accountEditGroups"
      @close="closeCreateAccountDialog"
      @created="handleAccountCreated"
    />

    <BaseDialog
      :show="showBatchTestConfigDialog"
      title="供应商账号批量测试"
      width="wide"
      @close="closeBatchTestConfigDialog"
    >
      <div class="sp-batch-test-dialog">
        <div class="sp-batch-test-summary">
          <div class="sp-batch-summary-metric accounts">
            <span>待测试本地账号</span>
            <div><strong>{{ batchTestTargets.length }}</strong><small>个</small></div>
          </div>
          <div class="sp-batch-summary-metric platforms">
            <span>涉及平台</span>
            <div><strong>{{ batchTestPlatformSummaries.length }}</strong><small>个平台</small></div>
          </div>
          <p><span aria-hidden="true"></span>{{ batchTestFilterSummary }}</p>
        </div>

        <section class="sp-batch-test-section model-section">
          <header>
            <span class="sp-batch-section-index">01</span>
            <div>
              <strong>平台测试模型</strong>
              <span>未选择时由账号测试接口自动使用默认模型。</span>
            </div>
          </header>
          <div class="sp-batch-test-platform-list">
            <div
              v-for="summary in batchTestPlatformSummaries"
              :key="summary.platform"
              class="sp-batch-test-platform-row"
            >
              <span :class="['sp-batch-test-platform-accent', platformAccentBarClass(summary.platform)]"></span>
              <div class="sp-batch-test-platform-info">
                <span :class="['sp-platform-badge', platformBadgeClass(summary.platform)]">
                  {{ batchPlatformLabel(summary.platform) }}
                </span>
                <small>{{ summary.count }} 个账号</small>
              </div>
              <div class="sp-batch-test-model-select">
                <span>测试模型</span>
                <Select
                  v-model="batchTestModelByPlatform[summary.platform]"
                  :options="batchTestModelSelectOptions(summary.platform)"
                  :disabled="batchTestModelLoadingByPlatform[summary.platform]"
                  :searchable="true"
                />
              </div>
            </div>
          </div>
        </section>

        <section class="sp-batch-test-section settings-section">
          <header>
            <span class="sp-batch-section-index">02</span>
            <div>
              <strong>执行参数</strong>
              <span>批量任务会在后台执行，可以随时查看进度或取消。</span>
            </div>
          </header>
          <div class="sp-batch-test-settings">
            <label>
              <span>并发数</span>
              <small>同时测试的账号数量</small>
              <Select
                v-model="batchTestConcurrency"
                :options="batchTestConcurrencyOptions"
                :searchable="false"
              />
            </label>
            <label>
              <span>单账号超时</span>
              <small>超过时限后记为超时</small>
              <Select
                v-model="batchTestTimeoutSeconds"
                :options="batchTestTimeoutOptions"
                :searchable="false"
              />
            </label>
          </div>
        </section>
      </div>
      <template #footer>
        <button class="sp-button ghost sp-batch-secondary-button" type="button" :disabled="batchTesting" @click="closeBatchTestConfigDialog">
          取消
        </button>
        <button class="sp-button sp-batch-start-button" type="button" :disabled="batchTesting || batchTestTargets.length === 0" @click="startSupplierBatchTest">
          <span aria-hidden="true">{{ batchTesting ? '◌' : '▶' }}</span>
          {{ batchTesting ? '启动中…' : `开始测试 ${batchTestTargets.length} 个账号` }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showBatchTestResultDialog"
      title="批量测试结果"
      width="full"
      @close="closeBatchTestResultDialog"
    >
      <div class="sp-batch-result-dialog batch-test-result-modal">
        <p class="batch-result-progress-description">
          {{ batchTestProgressDescription }}
        </p>
        <div class="sync-confirm-summary">
          <div class="sync-result-stat total">
            <span>总数</span>
            <strong>{{ batchTestResult?.total || 0 }}</strong>
          </div>
          <div class="sync-result-stat completed">
            <span>已完成</span>
            <strong>{{ batchTestResult?.completed || 0 }}</strong>
          </div>
          <div class="sync-result-stat success">
            <span>成功</span>
            <strong>{{ batchTestResult?.success || 0 }}</strong>
          </div>
          <div class="sync-result-stat failed">
            <span>失败</span>
            <strong>{{ batchTestResult?.failed || 0 }}</strong>
          </div>
        </div>
        <div class="sync-confirm-body">
          <section class="sync-confirm-section">
            <div class="sync-confirm-section-title">
              <span>测试结果</span>
              <strong>{{ batchTestResultItems.length }}</strong>
            </div>
            <div v-if="batchTestResult?.error_message" class="sp-alert sp-error-line">
              {{ batchTestResult.error_message }}
            </div>
            <div v-if="batchTestResultItems.length" class="batch-result-scroll">
              <div class="batch-result-toolbar">
                <div class="batch-result-tabs" aria-label="批量测试结果筛选">
                  <button
                    v-for="option in batchTestResultFilterOptions"
                    :key="option.key"
                    :data-test="`supplier-batch-result-filter-${option.key}`"
                    :class="[
                      'batch-result-tab',
                      `batch-result-tab-${option.key}`,
                      { active: batchTestResultFilter === option.key },
                    ]"
                    type="button"
                    @click="batchTestResultFilter = option.key"
                  >
                    <span>{{ option.label }}</span>
                    <strong>{{ option.count }}</strong>
                  </button>
                </div>
                <div class="batch-result-hint">
                  <span>异常结果优先展示</span>
                  <span class="batch-result-hint-tag">失败优先</span>
                </div>
              </div>
              <div v-if="filteredBatchTestResultItems.length" class="batch-result-list">
                <article
                  v-for="item in filteredBatchTestResultItems"
                  :key="item.account_id"
                  :class="[
                    'batch-result-card',
                    batchTestItemTone(item.status),
                    { 'failed-schedulable': batchTestIsFailedSchedulable(item) },
                  ]"
                >
                  <div class="batch-result-card-head">
                    <div class="batch-result-account">
                      <strong>{{ item.account_name || batchTestTargetName(item.account_id) }}</strong>
                      <span>#{{ item.account_id }}</span>
                    </div>
                    <div class="batch-result-card-status">
                      <span :class="['sp-test-status', batchTestItemTone(item.status)]">
                        {{ batchTestItemStatusLabel(item.status) }}
                      </span>
                      <span v-if="batchTestIsFailedSchedulable(item)" class="batch-result-risk-tag">
                        失败但仍在调度
                      </span>
                    </div>
                  </div>
                  <div class="batch-result-grid">
                    <div class="batch-result-metric">
                      <span>平台</span>
                      <strong>
                        <span
                          :class="['sp-platform-badge', platformBadgeClass(item.platform || batchTestTargetPlatform(item.account_id))]"
                        >{{ batchPlatformLabel(item.platform || batchTestTargetPlatform(item.account_id)) }}</span>
                      </strong>
                    </div>
                    <div class="batch-result-metric">
                      <span>延迟</span>
                      <strong>{{ item.latency_ms > 0 ? `${item.latency_ms} ms` : '—' }}</strong>
                    </div>
                    <div class="batch-result-metric">
                      <span>账号 ID</span>
                      <strong>{{ item.account_id }}</strong>
                    </div>
                    <div class="batch-result-metric">
                      <span>是否调度</span>
                      <strong
                        :class="[
                          'batch-result-schedule-status',
                          batchTestItemSchedulable(item) ? 'enabled' : 'disabled',
                        ]"
                      >
                        {{ batchTestItemSchedulable(item) ? '调度打开' : '调度关闭' }}
                      </strong>
                    </div>
                    <div class="batch-result-metric">
                      <span>完成时间</span>
                      <strong>{{ item.finished_at ? formatTime(item.finished_at) : '—' }}</strong>
                    </div>
                  </div>
                  <div v-if="item.error_message" class="batch-result-error">{{ item.error_message }}</div>
                  <div class="batch-result-card-actions">
                    <button
                      type="button"
                      :class="[
                        'batch-result-schedule-button',
                        batchTestItemSchedulable(item) ? 'disable-action' : 'enable-action',
                      ]"
                      :disabled="togglingSchedulableID !== null"
                      :data-test="`supplier-batch-result-schedulable-toggle-${item.account_id}`"
                      @click="toggleBatchTestItemSchedulable(item)"
                    >
                      {{ togglingSchedulableID === item.account_id
                        ? '处理中…'
                        : batchTestItemSchedulable(item) ? '关闭调度' : '打开调度' }}
                    </button>
                  </div>
                </article>
              </div>
              <div v-else class="batch-result-empty">当前筛选下暂无测试结果</div>
            </div>
            <div v-else class="batch-result-empty">
              {{ batchTesting ? '测试任务正在排队，请稍候…' : '暂无测试结果' }}
            </div>
          </section>
        </div>
      </div>
      <template #footer>
        <button
          v-if="batchTestCanCancel"
          class="batch-result-button"
          type="button"
          :disabled="batchTestCancelling"
          @click="cancelSupplierBatchTest"
        >{{ batchTestCancelling ? '取消中…' : '取消测试' }}</button>
        <button
          class="batch-result-button batch-result-button-primary"
          type="button"
          @click="closeBatchTestResultDialog"
        >关闭</button>
      </template>
    </BaseDialog>

    <EditAccountModal
      v-if="showEditAccountModal"
      :show="showEditAccountModal"
      :account="editingAccount"
      :proxies="accountProxies"
      :groups="accountEditGroups"
      @close="closeLocalAccountEditor"
      @updated="handleLocalAccountUpdated"
    />

    <AccountTestModal
      :show="showAccountTestModal"
      :account="testingAccount"
      @close="closeAccountTestModal"
      @test-result="handleAccountTestResult"
    />

    <BaseDialog
      :show="Boolean(bindingAccount)"
      title="编辑账号绑定"
      width="wide"
      @close="closeAccountBindingEditor"
    >
      <div
        v-if="bindingAccount"
        class="sp-account-binding-dialog"
      >
        <div class="sp-account-binding-summary">
          <span class="sp-account-binding-accent" :class="platformAccentBarClass(bindingPlatform || '')"></span>
          <div class="sp-account-binding-selected-head">
            <span>已选分组</span>
            <strong :class="platformTextClass(bindingPlatform || '')">
              {{ selectedBindingGroupIDs.length }} 个分组
            </strong>
          </div>
          <div
            v-if="selectedBindingGroups.length > 0"
            class="sp-account-binding-selected-groups"
          >
            <GroupBadge
              v-for="group in selectedBindingGroups"
              :key="group.id"
              :name="group.name"
              :platform="group.platform"
              :subscription-type="group.subscription_type"
              :rate-multiplier="group.rate_multiplier"
              show-rate
            />
          </div>
          <div v-else class="sp-account-binding-empty">
            当前未绑定任何分组，保存后该账号将不会参与分组调度。
          </div>
        </div>
        <!-- 分组列表是弹窗里唯一需要纵向空间的部分：包一层容器，让高度沿 flex 链传给它，
             否则 GroupSelector 内部会把列表钉在一个固定的 128px 高度上，分组一多就得在里面滚。 -->
        <div class="sp-account-binding-picker">
          <GroupSelector
            v-model="selectedBindingGroupIDs"
            :groups="accountEditGroups"
            :platform="bindingPlatform"
            searchable
          />
        </div>
      </div>
      <template #footer>
        <button
          class="sp-button ghost"
          type="button"
          :disabled="savingBindingAccountID !== null"
          @click="closeAccountBindingEditor"
        >取消</button>
        <button
          :class="['sp-account-binding-primary', platformButtonClass(bindingPlatform || '')]"
          type="button"
          :disabled="savingBindingAccountID !== null"
          @click="saveAccountBinding"
        >{{ savingBindingAccountID !== null ? '保存中' : '保存绑定' }}</button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showBatchBindGroupsDialog"
      title="批量绑定分组"
      width="wide"
      @close="closeBatchBindGroupsDialog"
    >
      <div class="sp-batch-bind-dialog" data-test="supplier-account-batch-bind-dialog">
        <div class="sp-batch-bind-metrics">
          <div class="sp-batch-bind-metric">
            <span>已选账号</span>
            <strong>{{ selectedAccounts.length }}</strong>
          </div>
          <div class="sp-batch-bind-metric bindable">
            <span>可绑定</span>
            <strong>{{ selectedBindableAccounts.length }}</strong>
          </div>
          <div v-if="selectedUnbindableAccountCount > 0" class="sp-batch-bind-metric skipped">
            <span>将跳过</span>
            <strong>{{ selectedUnbindableAccountCount }}</strong>
          </div>
        </div>
        <div
          v-if="selectedUnbindableAccountCount > 0"
          class="sp-batch-bind-note warn"
          data-test="supplier-account-batch-bind-skip-note"
        >
          <p class="sp-batch-bind-skip-title">
            以下 {{ selectedUnbindableAccountCount }} 个账号没有匹配到唯一的本地账号，保存时会自动跳过：
          </p>
          <ul class="sp-batch-bind-skip-list">
            <li
              v-for="account in selectedUnbindableAccounts"
              :key="account.id"
              :data-test="`supplier-account-batch-bind-skip-${account.id}`"
            >
              <strong>{{ batchBindSkipAccountLabel(account) }}</strong>
              <span>{{ unbindableAccountReason(account) }}</span>
            </li>
          </ul>
        </div>
        <p class="sp-batch-bind-note">
          保存后这 {{ selectedBindableAccounts.length }} 个账号会<strong>新增</strong>所选分组，原有分组保持不变。
        </p>
        <GroupSelector
          v-model="batchBindGroupIDs"
          :groups="accountEditGroups"
          :platform="batchBindGroupPlatform"
          searchable
        />
      </div>
      <template #footer>
        <button
          class="sp-button ghost"
          type="button"
          :disabled="batchBindSubmitting"
          @click="closeBatchBindGroupsDialog"
        >取消</button>
        <button
          class="sp-button primary"
          type="button"
          data-test="supplier-account-batch-bind-submit"
          :disabled="batchBindSubmitting || batchBindGroupIDs.length === 0"
          @click="submitBatchBindGroups"
        >
          {{ batchBindSubmitting ? '保存中' : `为 ${selectedBindableAccounts.length} 个账号绑定分组` }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showSyncModelsDialog"
      title="批量同步上游模型"
      width="wide"
      @close="closeSyncModelsDialog"
    >
      <div class="sp-account-sync-dialog" data-test="supplier-account-sync-upstream-models-dialog">
        <div class="sp-account-sync-metrics">
          <div class="sp-account-sync-metric">
            <span>已选账号</span>
            <strong>{{ selectedAccounts.length }}</strong>
          </div>
          <div class="sp-account-sync-metric syncable">
            <span>可同步</span>
            <strong>{{ syncModelsTargets.length }}</strong>
          </div>
          <div v-if="selectedUnbindableAccountCount > 0" class="sp-account-sync-metric skipped">
            <span>将跳过</span>
            <strong>{{ selectedUnbindableAccountCount }}</strong>
          </div>
        </div>

        <div
          v-if="selectedUnbindableAccountCount > 0"
          class="sp-account-sync-note warn"
          data-test="supplier-account-sync-upstream-models-skip-note"
        >
          <p class="sp-account-sync-skip-title">
            以下 {{ selectedUnbindableAccountCount }} 个账号没有匹配到本地账号，同步时会自动跳过：
          </p>
          <ul class="sp-account-sync-skip-list">
            <li v-for="account in selectedUnbindableAccounts" :key="`sync-${account.id}`">
              <strong>{{ batchBindSkipAccountLabel(account) }}</strong>
              <span>{{ unbindableAccountReason(account) }}</span>
            </li>
          </ul>
        </div>

        <div class="sp-account-sync-field">
          <span id="supplier-account-sync-mode-label" class="sp-account-sync-field-label">写入方式</span>
          <div class="sp-account-sync-mode-tabs" role="tablist" aria-labelledby="supplier-account-sync-mode-label">
            <button
              v-for="option in upstreamSyncModeOptions"
              :key="String(option.value)"
              type="button"
              role="tab"
              :aria-selected="syncModelsMode === option.value"
              :data-test="`supplier-account-sync-mode-${option.value}`"
              :class="['sp-account-sync-mode-tab', { active: syncModelsMode === option.value }]"
              @click="setSyncModelsMode(option.value)"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <p class="sp-account-sync-note">
          <template v-if="syncModelsMode === 'merge'">
            保留现有白名单，只追加上游多出来的模型；现有模型即使上游已下架也不会移除。
          </template>
          <template v-else>
            先去除现有白名单，再把上游返回的模型加进来；因此上游已经下架的模型会被移除。
          </template>
          <strong>手写的别名映射与通配符规则不受影响，两种模式都原样保留。</strong>
          无论选哪种，都会顺带刷新这些账号的模型能力快照。
        </p>

        <div
          v-if="syncModelsResult"
          class="sp-account-sync-result"
          data-test="supplier-account-sync-upstream-models-result"
        >
          <p class="sp-account-sync-result-head">
            {{ syncModelsResult.applied ? '已写入' : '预览' }}：
            共 {{ syncModelsResult.total }} 个账号，已完成 {{ syncModelsResult.completed }} 个，成功 {{ syncModelsResult.success }} 个，失败 {{ syncModelsResult.failed }} 个。
          </p>
          <ul class="sp-account-sync-result-list">
            <li
              v-for="item in syncModelsProgressRows"
              :key="`sync-result-${item.account_id}`"
              :data-test="`supplier-account-sync-upstream-models-item-${item.account_id}`"
              :class="[
                'sp-account-sync-result-item',
                item.status === 'success' ? 'ok' : 'failed',
                { running: item.status === 'running' },
              ]"
            >
              <strong>{{ syncModelsAccountLabel(item) }}</strong>
              <div
                class="sp-account-sync-progress"
                role="progressbar"
                :aria-valuenow="syncModelsItemProgress(item)"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-label="`${syncModelsAccountLabel(item)} 同步进度`"
              >
                <span
                  class="sp-account-sync-progress-bar"
                  :style="{ width: `${syncModelsItemProgress(item)}%` }"
                ></span>
              </div>
              <span v-if="item.status === 'success'" class="sp-account-sync-result-detail">
                上游 {{ item.upstream_total }} 个 · 新增 {{ item.added }} 个{{
                  item.removed > 0 ? ` · 移除 ${item.removed} 个` : ''
                }} · 同步后 {{ item.final_count }} 个{{
                  item.custom_mapping_kept > 0 ? ` · 保留手写映射 ${item.custom_mapping_kept} 条` : ''
                }}
              </span>
              <span v-else class="sp-account-sync-result-detail">
                {{ syncModelsItemPhaseLabel(item) }}
              </span>
            </li>
          </ul>
        </div>
      </div>
      <template #footer>
        <button
          v-if="syncModelsSubmitting"
          class="sp-button ghost"
          type="button"
          data-test="supplier-account-sync-upstream-models-abort"
          :disabled="syncModelsCancelling"
          @click="cancelSyncUpstreamModels"
        >{{ syncModelsCancelling ? '中止中…' : '中止同步' }}</button>
        <button
          v-else
          class="sp-button ghost"
          type="button"
          @click="closeSyncModelsDialog"
        >取消</button>
        <button
          class="sp-button ghost"
          type="button"
          data-test="supplier-account-sync-upstream-models-preview"
          :disabled="syncModelsSubmitting || syncModelsTargets.length === 0"
          @click="runSyncUpstreamModels(false)"
        >
          {{ syncModelsSubmitting ? '同步中…' : '预览' }}
        </button>
        <button
          class="sp-button primary"
          type="button"
          data-test="supplier-account-sync-upstream-models-apply"
          :disabled="syncModelsSubmitting || syncModelsTargets.length === 0"
          @click="runSyncUpstreamModels(true)"
        >
          {{ syncModelsSubmitting
            ? '同步中…'
            : `${syncModelsMode === 'replace' ? '去除并增加' : '保留并增加'}到 ${syncModelsTargets.length} 个账号` }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showRemarkBatchResultDialog"
      :title="remarkBatchSubmitting ? '正在批量同步备注' : '批量同步备注结果'"
      width="wide"
      @close="closeRemarkBatchResultDialog"
    >
      <div
        class="sp-account-remark-batch-dialog"
        :data-test="remarkBatchSubmitting ? 'supplier-account-batch-sync-remarks-progress' : 'supplier-account-batch-sync-remarks-result'"
      >
        <div v-if="remarkBatchSubmitting" class="sp-account-remark-batch-progress">
          <div class="sp-account-remark-batch-progress-head">
            <span>正在同步上游分组备注到本地账号…</span>
            <strong>{{ remarkBatchProgress.done }} / {{ remarkBatchProgress.total }}</strong>
          </div>
          <div
            class="sp-account-remark-batch-progress-track"
            role="progressbar"
            aria-label="批量同步备注进度"
            :aria-valuenow="remarkBatchProgress.done"
            aria-valuemin="0"
            :aria-valuemax="remarkBatchProgress.total"
          >
            <div
              class="sp-account-remark-batch-progress-fill"
              :style="{ width: `${remarkBatchProgress.percent}%` }"
            ></div>
          </div>
          <p class="sp-account-sync-note">
            当前处理：{{ remarkBatchProgress.currentLabel || '—' }}；单条失败或没有备注不会中断整批。
          </p>
        </div>
        <template v-else>
          <div class="sp-account-sync-metrics">
            <div class="sp-account-sync-metric">
              <span>共处理</span>
              <strong>{{ remarkBatchResult?.total ?? 0 }}</strong>
            </div>
            <div class="sp-account-sync-metric syncable">
              <span>已同步</span>
              <strong>{{ remarkBatchResult?.synced ?? 0 }}</strong>
            </div>
            <div class="sp-account-sync-metric skipped">
              <span>没有备注</span>
              <strong>{{ remarkBatchResult?.skipped ?? 0 }}</strong>
            </div>
            <div class="sp-account-sync-metric failed">
              <span>失败</span>
              <strong>{{ remarkBatchResult?.failed ?? 0 }}</strong>
            </div>
          </div>
          <p class="sp-account-sync-note">
            只同步上游分组描述到本地账号备注；未匹配本地账号或上游描述为空归入「没有备注」，单条失败不影响其余账号。
          </p>
          <div class="sp-account-sync-mode-tabs" role="tablist" aria-label="同步结果分组">
            <button
              v-for="tab in remarkBatchTabs"
              :key="tab.key"
              class="sp-account-sync-mode-tab"
              :class="{ active: remarkBatchTab === tab.key }"
              type="button"
              role="tab"
              :aria-selected="remarkBatchTab === tab.key"
              :data-test="`supplier-account-batch-sync-remarks-tab-${tab.key}`"
              @click="remarkBatchTab = tab.key"
            >
              {{ tab.label }} {{ tab.count }}
            </button>
          </div>
          <div v-if="remarkBatchGroups.length" class="sp-account-remark-batch-groups">
            <section
              v-for="group in remarkBatchGroups"
              :key="`remark-batch-group-${group.providerId}`"
              class="sp-account-remark-batch-group"
              :data-test="`supplier-account-batch-sync-remarks-group-${group.providerId}`"
            >
              <header class="sp-account-remark-batch-group-head">
                <strong>{{ group.providerName }}</strong>
                <span>{{ group.items.length }} 个</span>
              </header>
              <ul class="sp-account-remark-batch-list">
                <li
                  v-for="item in group.items"
                  :key="`remark-batch-${item.account_id}`"
                  :class="['sp-account-remark-batch-item', item.status]"
                  :data-test="`supplier-account-batch-sync-remarks-item-${item.account_id}`"
                >
                  <strong>{{ batchRemarkAccountLabel(item) }}</strong>
                  <span>{{ item.message }}</span>
                </li>
              </ul>
            </section>
          </div>
          <p v-else class="sp-account-sync-note">该结果分组下没有账号</p>
        </template>
      </div>
      <template #footer>
        <button
          class="sp-button primary"
          type="button"
          :disabled="remarkBatchSubmitting"
          @click="showRemarkBatchResultDialog = false"
        >
          {{ remarkBatchSubmitting ? '同步中…' : '完成' }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showBindByGroupDialog"
      title="按分组绑定账号"
      width="extra-wide"
      @close="closeBindByGroupDialog"
    >
      <div class="sp-bind-by-group-dialog" data-test="supplier-account-bind-by-group-dialog">
        <section class="sp-bind-by-group-step">
          <header class="sp-bind-by-group-step-head">
            <span class="sp-bind-by-group-step-index">01</span>
            <div>
              <h3>选择要绑定的分组</h3>
              <p>已选 {{ bindByGroupGroupIDs.length }} 个分组；账号原有分组会保留。</p>
            </div>
          </header>
          <Input
            v-model="bindByGroupGroupSearch"
            class="w-full"
            placeholder="搜索分组名称或 ID"
          />
          <div class="sp-bind-by-group-picker" data-test="supplier-account-bind-by-group-group-list">
            <button
              v-for="group in filteredBindByGroupGroups"
              :key="group.id"
              class="sp-bind-by-group-group"
              :class="{ selected: bindByGroupGroupIDs.includes(group.id) }"
              type="button"
              :style="{ '--sp-group-platform-color': platformAccentColor(group.platform) }"
              :data-test="`supplier-account-bind-by-group-group-${group.id}`"
              @click="toggleBindByGroupGroup(group.id)"
            >
              <span class="sp-bind-by-group-account-mark" aria-hidden="true">
                <Icon name="check" size="sm" />
              </span>
              <span class="sp-bind-by-group-group-copy">
                <strong :class="platformTextClass(group.platform)">{{ group.name }}</strong>
                <span class="sp-platform-badge" :class="platformBadgeClass(group.platform)">
                  {{ platformLabel(group.platform) }}
                </span>
                <span class="sp-bind-by-group-group-id">#{{ group.id }}</span>
                <span v-if="group.rate_multiplier != null" class="sp-bind-by-group-group-rate">
                  倍率 {{ group.rate_multiplier }}
                </span>
              </span>
            </button>
            <div v-if="!filteredBindByGroupGroups.length" class="sp-bind-by-group-state">
              没有找到分组，换个关键词再试。
            </div>
          </div>
        </section>
        <section class="sp-bind-by-group-step">
          <header class="sp-bind-by-group-step-head">
            <span class="sp-bind-by-group-step-index">02</span>
            <div>
              <h3>选择要绑定的账号</h3>
              <p>已选 {{ bindByGroupAccountIDs.length }} 个本地账号；共 {{ bindByGroupAccountTotal }} 个可选。</p>
            </div>
          </header>
          <div class="sp-bind-by-group-filters">
            <Input
              v-model="bindByGroupSearch"
              class="w-full"
              placeholder="搜索本地账号名称或 ID"
              @update:model-value="handleBindByGroupSearchInput"
            />
            <Select
              v-model="bindByGroupPlatformFilter"
              class="w-full"
              :options="bindByGroupPlatformOptions"
              :searchable="false"
            />
            <Select
              v-model="bindByGroupProviderFilter"
              class="w-full"
              :options="providerOptions"
              :searchable="false"
            />
          </div>
          <div class="sp-bind-by-group-list" :class="{ loading: bindByGroupAccountsLoading }">
            <button
              v-for="account in bindByGroupAccounts"
              :key="account.id"
              class="sp-bind-by-group-account"
              :class="{ selected: bindByGroupAccountIDs.includes(account.id) }"
              type="button"
              :data-test="`supplier-account-bind-by-group-option-${account.id}`"
              @click="toggleBindByGroupAccount(account.id)"
            >
              <span class="sp-bind-by-group-account-mark" aria-hidden="true">
                <Icon name="check" size="sm" />
              </span>
              <span class="sp-bind-by-group-account-copy">
                <strong>{{ account.name }}</strong>
                <span>
                  {{ account.platform || '未设置平台' }} ·
                  {{ account.provider_name || '未匹配供应商' }}
                </span>
                <span class="sp-bind-by-group-account-groups">
                  <template v-if="account.groups.length">
                    <span
                      v-for="group in account.groups"
                      :key="group.id"
                      class="sp-platform-badge"
                      :class="platformBadgeClass(group.platform)"
                    >
                      {{ group.name }}
                    </span>
                  </template>
                  <span v-else class="sp-bind-by-group-account-nogroup">未加入分组</span>
                </span>
              </span>
            </button>
            <div v-if="bindByGroupAccountsLoading" class="sp-bind-by-group-state">
              正在加载本地账号…
            </div>
            <div v-else-if="!bindByGroupAccounts.length" class="sp-bind-by-group-state">
              没有找到可绑定的本地账号，可换个关键词或平台再试。
            </div>
          </div>
        </section>
      </div>
      <template #footer>
        <button
          class="sp-button ghost"
          type="button"
          :disabled="batchBindSubmitting"
          @click="closeBindByGroupDialog"
        >取消</button>
        <button
          class="sp-button primary"
          type="button"
          data-test="supplier-account-bind-by-group-submit"
          :disabled="batchBindSubmitting || bindByGroupGroupIDs.length === 0 || bindByGroupAccountIDs.length === 0"
          @click="submitBindByGroup"
        >
          {{ batchBindSubmitting ? '保存中' : `为 ${bindByGroupAccountIDs.length} 个账号绑定分组` }}
        </button>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showBatchBindResultDialog"
      title="批量绑定分组结果"
      width="wide"
      @close="closeBatchBindResultDialog"
    >
      <div class="sp-batch-bind-result" data-test="supplier-account-batch-bind-result">
        <div class="sp-batch-bind-metrics">
          <div class="sp-batch-bind-metric bindable">
            <span>已绑定</span>
            <strong>{{ batchBindResult?.bound || 0 }}</strong>
          </div>
          <div class="sp-batch-bind-metric">
            <span>无需变更</span>
            <strong>{{ batchBindResult?.unchanged || 0 }}</strong>
          </div>
          <div class="sp-batch-bind-metric failed">
            <span>失败</span>
            <strong>{{ batchBindResult?.failed || 0 }}</strong>
          </div>
        </div>
        <p class="sp-batch-bind-note">
          已绑定的账号不会出现在下面；需要重试时请重新勾选这些账号。
        </p>
        <div class="sp-batch-bind-failures">
          <div
            v-for="item in batchBindFailures"
            :key="item.account_id"
            class="sp-batch-bind-failure"
            :data-test="`supplier-account-batch-bind-failure-${item.account_id}`"
          >
            <strong>{{ batchBindAccountLabel(item.account_id) }}</strong>
            <span>{{ item.error || '绑定分组失败' }}</span>
          </div>
        </div>
      </div>
      <template #footer>
        <button class="sp-button ghost" type="button" @click="closeBatchBindResultDialog">关闭</button>
      </template>
    </BaseDialog>

    <SupplierAccountRateGuardLogDialog
      :show="accountRateGuardLogsVisible"
      @close="closeAccountRateGuardLogs"
      @pending-count-change="updateAccountRateGuardPendingCount"
    />

    <SupplierGroupElectionChangeLogDialog
      :show="electionChangeLogsVisible"
      :account-id="electionChangeLogAccountID"
      :account-label="electionChangeLogAccountLabel"
      @close="closeElectionChangeLogs"
    />

    <ConfirmDialog
      :show="Boolean(duplicateConfirmAccount)"
      title="确认复制本地账号"
      :message="duplicateConfirmMessage"
      confirm-text="确认复制"
      cancel-text="取消"
      @confirm="confirmDuplicateLocalAccount"
      @cancel="closeDuplicateConfirm"
    />

    <ConfirmDialog
      :show="Boolean(deleteSupplierAccountRecordTarget)"
      title="删除上游账号记录"
      :message="deleteSupplierAccountRecordMessage"
      confirm-text="删除记录"
      cancel-text="取消"
      danger
      @confirm="confirmDeleteSupplierAccountRecord"
      @cancel="deleteSupplierAccountRecordTarget = null"
    />

    <ConfirmDialog
      :show="Boolean(renameConfirmTarget)"
      title="确认快捷改名"
      :message="renameConfirmMessage"
      confirm-text="确认改名"
      cancel-text="取消"
      @confirm="confirmRenameLocalAccount"
      @cancel="closeRenameConfirm"
    />

    <ConfirmDialog
      :show="Boolean(deleteLocalAccountTarget)"
      title="删除本地账号"
      :message="deleteLocalAccountMessage"
      confirm-text="删除账号"
      cancel-text="取消"
      danger
      @confirm="confirmDeleteLocalAccount"
      @cancel="deleteLocalAccountTarget = null"
    />

    <ConfirmDialog
      :show="syncModelsPendingApply !== null"
      title="确认同步上游模型"
      :message="syncModelsConfirmMessage"
      :confirm-text="syncModelsMode === 'replace' ? '去除并增加' : '保留并增加'"
      cancel-text="取消"
      @confirm="confirmSyncUpstreamModels"
      @cancel="closeSyncModelsConfirm"
    />

    <ConfirmDialog
      :show="Boolean(deleteLocalAndUpstreamTarget)"
      title="删除本地和上游记录"
      :message="deleteLocalAndUpstreamMessage"
      confirm-text="全部删除"
      cancel-text="取消"
      danger
      @confirm="confirmDeleteLocalAndUpstream"
      @cancel="deleteLocalAndUpstreamTarget = null"
    />

    <BaseDialog
      :show="Boolean(duplicateResultAccount)"
      title="账号已复制"
      width="normal"
      @close="closeDuplicateResult"
    >
      <div v-if="duplicateResultAccount" class="space-y-3 text-sm text-gray-600 dark:text-gray-300">
        <p>
          已创建本地账号「<strong class="text-gray-900 dark:text-gray-100">{{ duplicateResultAccount.name }}</strong>」，并已暂停调度，请确认凭据后再启用。
        </p>
        <p>
          供应商上游账号页按「上游账号」列出，并通过本地账号名自动匹配；副本名称带有 (Copy) 后缀，不会作为新的上游行出现在本页。
        </p>
        <p>
          可在账号管理中按名称搜索查看，或直接编辑刚复制的账号。
        </p>
      </div>
      <template #footer>
        <button class="sp-button ghost" type="button" @click="closeDuplicateResult">关闭</button>
        <button class="sp-button" type="button" @click="openDuplicatedAccountEditor">编辑新账号</button>
        <button class="sp-button" type="button" @click="goToAccountManagement">去账号管理</button>
      </template>
    </BaseDialog>

    <!--
      分组默认账号的目标分组选择。只在候选分组多于一个时打开 ——
      一个账号可以同属多个分组，而默认账号是按分组配置的，不能替用户猜。
    -->
    <BaseDialog
      :show="groupDefaultAccountDialog.open"
      title="分组默认账号"
      width="normal"
      @close="closeGroupDefaultAccountDialog"
    >
      <div v-if="groupDefaultAccountDialog.account" class="sp-group-default-account-dialog">
        <p class="sp-group-default-account-lead">
          本地账号「<strong>{{ groupDefaultAccountDialog.account.local_account_name || groupDefaultAccountDialog.account.name || `#${groupDefaultAccountDialog.account.local_account_id}` }}</strong>」
        </p>
        <p class="sp-group-default-account-hint">
          默认账号健康时，本分组只开它一个、关闭其它成员；它失败或不可用时回退正常择优。再点一次即取消。
        </p>
        <div class="sp-group-default-account-list">
          <div
            v-for="group in groupDefaultAccountDialogGroups"
            :key="group.id"
            class="sp-group-default-account-row"
            :class="{ 'is-default': dialogGroupIsDefaultAccount(group.id) }"
          >
            <GroupBadge
              :name="group.name"
              :platform="group.platform"
              :subscription-type="group.subscription_type"
              :rate-multiplier="group.rate_multiplier"
              :show-rate="true"
              :always-show-rate="true"
            />
            <button
              type="button"
              class="sp-group-default-account-action"
              :class="{ 'is-default': dialogGroupIsDefaultAccount(group.id) }"
              :disabled="savingGroupDefaultAccount"
              @click="applyDialogGroupDefaultAccount(group.id)"
            >{{ dialogGroupIsDefaultAccount(group.id) ? '取消默认' : '设为默认' }}</button>
          </div>
        </div>
      </div>
      <template #footer>
        <button
          class="sp-button ghost"
          type="button"
          :disabled="savingGroupDefaultAccount"
          @click="closeGroupDefaultAccountDialog"
        >{{ savingGroupDefaultAccount ? '保存中…' : '关闭' }}</button>
      </template>
    </BaseDialog>

    <!--
      「更多」下拉：操作栏只留测试 / 绑定 / 编辑三个高频动作，其余在这里按需展开。
      必须 Teleport 到 body —— 表格容器带 overflow，面板若留在单元格里会被裁掉，
      所以沿用分组管理页的做法：全屏遮罩 + fixed 定位 + 由点击位置换算坐标。
    -->
    <Teleport to="body">
      <div v-if="accountActionMenu.open">
        <div class="fixed inset-0 z-[9998]" @click="closeAccountActionMenu"></div>
        <!--
          面板 Teleport 之后脱离了行插槽作用域，用一个只装当前行账号的数组做 v-for 别名：
          面板里的判断与回调因此能继续沿用行内按钮的 `account` 写法，也避开了可空类型。
        -->
        <div
          v-for="account in accountActionMenuTargets"
          :key="account.id"
          class="sp-account-action-menu fixed z-[9999]"
          :style="{ top: `${accountActionMenu.top}px`, left: `${accountActionMenu.left}px` }"
        >
          <button
            type="button"
            class="sp-account-action-item sp-account-action-view"
            @click="runAccountActionMenuAction(openDrawer)"
          >
            <Icon name="eye" size="sm" />
            <span>查看</span>
          </button>
          <!-- 备注描述的是这一行上游账号本身，未匹配到本地账号的行同样要能维护，
               所以刻意留在 canManageLocalAccount 之外。 -->
          <button
            type="button"
            class="sp-account-action-item sp-account-action-remark"
            :data-test="`supplier-account-remark-${account.id}`"
            title="维护这一行的备注，备注会显示在「本地账号状态」列"
            @click="runAccountActionMenuAction(openAccountRemarkDialog)"
          >
            <Icon name="document" size="sm" />
            <span>备注维护</span>
          </button>
          <!-- 同步备注：仅把上游分组描述写入已匹配本地账号的 notes，不改名、不改分组。 -->
          <button
            v-if="account.local_account_match_status === 'matched' && account.local_account_id"
            type="button"
            class="sp-account-action-item sp-account-action-remark"
            :disabled="syncingRemarkAccountID !== null"
            :data-test="`supplier-account-remark-sync-${account.id}`"
            title="只同步上游分组描述到本地账号备注，不覆盖名称、分组与倍率"
            @click="runAccountActionMenuAction(syncAccountRemarkFromUpstream)"
          >
            <Icon name="refresh" size="sm" />
            <span>{{ syncingRemarkAccountID === account.id ? '同步中' : '同步备注' }}</span>
          </button>
          <button
            v-if="account.local_account_match_status === 'matched' && account.local_account_id"
            type="button"
            class="sp-account-action-item sp-account-action-health"
            :data-test="'supplier-account-health-' + account.local_account_id"
            @click="runAccountActionMenuAction(openHealthTrend)"
          >
            <Icon name="trendingUp" size="sm" />
            <span>查看健康趋势</span>
          </button>
          <template v-if="canManageLocalAccount(account)">
            <!-- 调度切换日志需要本地账号 ID，未匹配行不显示；与工具栏入口同色（橙）。 -->
            <button
              type="button"
              class="sp-account-action-item sp-account-action-election-log"
              :data-test="'supplier-account-election-logs-' + account.local_account_id"
              title="查看本账号的调度切换记录"
              @click="runAccountActionMenuAction(openElectionChangeLogs)"
            >
              <Icon name="clock" size="sm" />
              <span>本账号调度切换</span>
            </button>
            <button
              type="button"
              class="sp-account-action-item sp-account-action-recover"
              :disabled="recoveringAccountID === account.local_account_id || accountActionLoadingID === account.local_account_id || testingAccountID === account.local_account_id || duplicatingAccountID === account.local_account_id"
              title="恢复错误、限流和临时不可调度等可恢复状态"
              :data-test="`supplier-account-recover-${account.local_account_id}`"
              @click="runAccountActionMenuAction(recoverLocalAccountState)"
            >
              <Icon name="refresh" size="sm" />
              <span>{{ recoveringAccountID === account.local_account_id ? '恢复中' : '恢复状态' }}</span>
            </button>
          </template>
          <!-- 快捷改名：一键把本地账号名改成「供应商名称-上游密钥名称」。紧跟「恢复状态」，
               和「手动改」形成「快捷 / 完整」的对照。目标名算不出来（缺供应商名或密钥名）时整条不显示。
               刻意留在 canManageLocalAccount 之外：上游改了密钥名导致断链时行会变成未匹配，
               而改名恰恰是唯一能把名字对齐回去的动作，不能跟着其它本地账号按钮一起消失。 -->
          <button
            v-if="renameTargetLocalAccountID(account) !== null"
            type="button"
            class="sp-account-action-item sp-account-action-rename"
            :disabled="renamingLocalAccountID === renameTargetLocalAccountID(account) || accountActionLoadingID === renameTargetLocalAccountID(account) || testingAccountID === renameTargetLocalAccountID(account) || duplicatingAccountID === renameTargetLocalAccountID(account)"
            :title="renameLocalAccountTitle(account)"
            :data-test="`supplier-account-rename-${renameTargetLocalAccountID(account)}`"
            @click="runAccountActionMenuAction(requestRenameLocalAccount)"
          >
            <Icon name="swap" size="sm" />
            <span>{{ renamingLocalAccountID === renameTargetLocalAccountID(account) ? '改名中' : '快捷改名' }}</span>
          </button>
          <template v-if="canManageLocalAccount(account)">
            <button
              v-if="canDuplicateLocalAccount(account)"
              type="button"
              class="sp-account-action-item sp-account-action-copy"
              :disabled="duplicatingAccountID === account.local_account_id || accountActionLoadingID === account.local_account_id || testingAccountID === account.local_account_id || deletingAccountID === account.local_account_id"
              data-test="supplier-account-duplicate"
              @click="runAccountActionMenuAction(requestDuplicateLocalAccount)"
            >
              <Icon name="copy" size="sm" />
              <span>{{ duplicatingAccountID === account.local_account_id ? '复制中' : '复制账号' }}</span>
            </button>
            <button
              type="button"
              class="sp-account-action-item sp-account-action-platform"
              :disabled="savingBusinessPlatform || accountActionLoadingID === account.local_account_id || testingAccountID === account.local_account_id || duplicatingAccountID === account.local_account_id"
              @click="runAccountActionMenuAction(openBusinessPlatformDialog)"
            >
              <Icon name="cog" size="sm" />
              <span>配置业务平台</span>
            </button>
            <!-- 分组默认账号：与自动化页「配置分组」里的同名下拉写的是同一份配置，
                 只是换到「账号」的视角操作。只在该账号有「已绑定且参与择优」的分组时出现。 -->
            <button
              v-if="groupElectionDefaultAccountCandidateGroups(account).length > 0"
              type="button"
              class="sp-account-action-item sp-account-action-default"
              :disabled="savingGroupDefaultAccount"
              :data-test="`supplier-account-default-account-${account.local_account_id}`"
              title="默认账号健康时，本分组只开它一个、关闭其它成员；它失败或不可用时回退正常择优"
              @click="runAccountActionMenuAction(openGroupDefaultAccountAction)"
            >
              <Icon name="trophy" size="sm" />
              <span>{{ groupDefaultAccountMenuLabel(account) }}</span>
            </button>
          </template>
          <!-- 一键创建本地账号：仅未匹配行出现，实时向上游取密钥并创建可用的本地 API Key 账号。 -->
          <button
            v-if="account.local_account_match_status === 'unmatched' && !account.local_account_id"
            type="button"
            class="sp-account-action-item sp-account-action-recover"
            :disabled="creatingLocalAccountID !== null"
            :data-test="`supplier-account-local-create-${account.id}`"
            title="按上游账号实时取密钥创建对应的本地 API Key 账号并回写绑定"
            @click="runAccountActionMenuAction(createLocalAccountForUpstream)"
          >
            <Icon name="plus" size="sm" />
            <span>{{ creatingLocalAccountID === account.id ? '创建中' : '一键创建本地账号' }}</span>
          </button>
          <!-- 删除类动作统一压在面板底部，避免误点。 -->
          <div class="sp-account-action-divider"></div>
          <button
            type="button"
            class="sp-account-action-item danger sp-account-action-delete"
            :disabled="deletingSupplierAccountRecordID === account.id"
            title="删除上游账号记录"
            @click="runAccountActionMenuAction(requestDeleteSupplierAccountRecord)"
          >
            <Icon name="trash" size="sm" />
            <span>{{ deletingSupplierAccountRecordID === account.id ? '删除中' : '删除上游账号记录' }}</span>
          </button>
          <button
            v-if="canManageLocalAccount(account)"
            type="button"
            class="sp-account-action-item danger sp-account-action-delete"
            :disabled="deletingAccountID === account.local_account_id || testingAccountID === account.local_account_id || duplicatingAccountID === account.local_account_id"
            @click="runAccountActionMenuAction(requestDeleteLocalAccount)"
          >
            <Icon name="trash" size="sm" />
            <span>{{ deletingAccountID === account.local_account_id ? '删除中' : '删除' }}</span>
          </button>
          <!-- 综合删除：一步清掉本地账号 + 它对应的上游账号记录。
               顺序固定为先删本地账号、再删记录行 —— 反过来一旦本地账号删除失败，
               记录行已经消失，残留的本地账号就再也看不见了。 -->
          <button
            v-if="canManageLocalAccount(account)"
            type="button"
            class="sp-account-action-item danger sp-account-action-delete"
            :data-test="`supplier-account-delete-local-and-upstream-${account.id}`"
            :disabled="deletingLocalAndUpstreamID === account.id"
            title="同时删除本地账号和本地保存的上游账号记录（不会删除上游系统数据）"
            @click="runAccountActionMenuAction(requestDeleteLocalAndUpstreamAccount)"
          >
            <Icon name="trash" size="sm" />
            <span>{{ deletingLocalAndUpstreamID === account.id ? '删除中' : '删除本地和上游记录' }}</span>
          </button>
        </div>
      </div>
    </Teleport>

    <!-- 顶部「更多」两个配置入口的落点：与自动化页共用同一份弹窗组件。
         只有「完成」会落库（见 saveAutomationConfigDialog），✕ / 点遮罩 / Esc 一律只关闭。 -->
    <SupplierHealthGuardAccountsDialog
      v-if="automationConfigDialogDraft && automationConfigDialogKind === 'health-guard'"
      v-model:config="automationConfigDialogDraft"
      :show="automationConfigDialogKind === 'health-guard'"
      :accounts="dialogEligibleAccounts"
      :loading-accounts="dialogLoadingAccounts"
      :disabled-provider-ids="dialogDisabledProviderIds"
      @confirm="saveAutomationConfigDialog"
      @close="closeAutomationConfigDialog"
    />
    <SupplierGroupElectionGroupsDialog
      v-if="automationConfigDialogDraft && automationConfigDialogKind === 'election'"
      v-model:config="automationConfigDialogDraft"
      :show="automationConfigDialogKind === 'election'"
      :groups="dialogAllGroups"
      :loading-groups="dialogLoadingGroups"
      :accounts="dialogEligibleAccounts"
      @confirm="saveAutomationConfigDialog"
      @close="closeAutomationConfigDialog"
    />

    <BaseDialog
      :show="upstreamDetailVisible"
      title="今日上游花费明细"
      width="full"
      @close="upstreamDetailVisible = false"
    >
      <div class="upstream-cost-detail" data-test="supplier-account-upstream-cost-dialog">
        <div class="upstream-cost-detail-summary">
          <div class="upstream-cost-detail-stat is-upstream">
            <span>上游成本合计</span>
            <strong>{{ formatCNY(upstreamDetailSummary.upstream_cost) }}</strong>
          </div>
          <div class="upstream-cost-detail-stat">
            <span>用量折算成本</span>
            <strong>{{ formatCNY(upstreamDetailSummary.expected_cost) }}</strong>
          </div>
          <div class="upstream-cost-detail-stat is-extra">
            <span>额外花费合计</span>
            <strong>{{ formatCNY(upstreamDetailSummary.extra_cost) }}</strong>
          </div>
          <div class="upstream-cost-detail-stat">
            <span>健康守护测试</span>
            <strong>{{ upstreamDetailSummary.health_test_count }} 次</strong>
          </div>
          <div class="upstream-cost-detail-stat">
            <span>无本地用量账号</span>
            <strong>{{ upstreamDetailSummary.idle_account_count }} 个</strong>
          </div>
        </div>
        <p class="upstream-cost-detail-note">
          统计范围：当前账号筛选结果{{ upstreamDetailDate ? ` · ${upstreamDetailDate}` : '' }}。口径：上游成本 − 本地用户用量 × 上游账号倍率 = 额外花费；额外花费常见来源为健康守护测试、未绑定本地账号或上游计费偏差。
        </p>
        <DataTable
          :columns="upstreamAttributionColumns"
          :data="upstreamDetailRows"
          :loading="upstreamDetailLoading"
          row-key="account_id"
          :virtualize-threshold="500"
        >
          <template #cell-provider_name="{ row }">{{ row.provider_name }}</template>
          <template #cell-account_name="{ row }">
            <div class="sp-entity">{{ row.account_name || '—' }}</div>
            <div class="sp-sub">本地账号 {{ row.local_account_name || '未绑定' }}<template v-if="row.local_account_id">（{{ row.local_account_schedulable ? '可调度' : '不可调度' }}）</template></div>
          </template>
          <template #cell-upstream_cost="{ row }">{{ formatCNY(row.upstream_cost) }}</template>
          <template #cell-expected_cost="{ row }">{{ formatCNY(row.expected_cost) }}</template>
          <template #cell-extra_cost="{ row }">
            <span :class="row.extra_cost > 0 ? 'upstream-extra-cost is-extra' : 'upstream-extra-cost'">{{ formatSignedCNY(row.extra_cost) }}</span>
          </template>
          <template #cell-health="{ row }">
            <template v-if="row.health_test_count > 0">
              <div>{{ row.health_test_count }} 次</div>
              <div class="sp-sub">{{ row.health_models || '—' }}</div>
            </template>
            <span v-else class="sp-sub">—</span>
          </template>
          <template #cell-reason="{ row }">
            <span class="sp-status" :class="upstreamReasonTone(row.reason_code)">{{ upstreamReasonLabel(row.reason_code) }}</span>
            <div class="sp-sub upstream-reason-detail">{{ upstreamReasonDetail(row) }}</div>
          </template>
          <template #empty>
            <div class="sp-panel-body sp-empty-state">当前筛选下没有上游成本记录</div>
          </template>
        </DataTable>
      </div>
    </BaseDialog>
  </SupplierModuleLayout>
  <!-- 备注悬浮标签挂载到 body，避开表格 overflow 裁切；本地账号列整格 hover 时显示完整备注。 -->
  <Teleport to="body">
    <div
      v-if="remarkHover.visible"
      ref="remarkHoverPopover"
      class="sp-remark-hover-popover"
      role="tooltip"
      :style="{ top: `${remarkHover.top}px`, left: `${remarkHover.left}px` }"
      :data-test="`local-account-remark-hover-${remarkHover.accountId}`"
      @mouseenter="clearRemarkHoverTimer"
      @mouseleave="closeRemarkHoverImmediate"
    >
      {{ remarkHover.text }}
    </div>
  </Teleport>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, useTemplateRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import AccountTestModal from '@/components/admin/account/AccountTestModal.vue'
import AdminSectionTabs from '@/components/admin/AdminSectionTabs.vue'
import { supplierAccountTabs } from '@/components/admin/supplier-management/supplierSectionTabs'
import { SupplierAccountRateGuardLogDialog, SupplierDrawer, SupplierGroupElectionChangeLogDialog, SupplierGroupElectionGroupsDialog, SupplierHealthGuardAccountsDialog, SupplierHealthGuardRunDialog, SupplierModuleLayout } from '@/components/admin/supplier-management'
import { CreateAccountModal, EditAccountModal } from '@/components/account'
import DataTable from '@/components/common/DataTable.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupSelector from '@/components/common/GroupSelector.vue'
import Input from '@/components/common/Input.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import TextArea from '@/components/common/TextArea.vue'
import supplierProvidersAPI, { type SupplierProvider } from '@/api/admin/supplierProviders'
import { customPlatformsAPI, type CustomPlatform } from '@/api/admin/customPlatforms'
import {
  batchBindSupplierAccountGroups,
  cancelSupplierAccountBatchTestJob,
  cancelSyncUpstreamModelsBatchJob,
  createSupplierAccountLocalAccount,
  clearSupplierLocalAccountPlatformOverride,
  deleteSupplierAccount,
  getSupplierAccountBatchTestJob,
  getSyncUpstreamModelsBatchJob,
  listSupplierAccounts,
  listSupplierBindableLocalAccounts,
  setSupplierLocalAccountPlatformOverride,
  startSupplierAccountBatchTest,
  startSyncUpstreamModelsBatchJob,
  syncSupplierAccountRemark,
  updateSupplierAccountRemark,
  type SupplierAccountGroupBindItemResult,
  type SupplierAccountGroupBindResult,
  type SupplierAccountRemarkBatchSyncItem,
  type SupplierAccountRemarkBatchSyncResult,
  type SupplierBindableLocalAccount,
  type SupplierProviderAccount,
  type UpstreamModelBatchSyncItem,
  type UpstreamModelBatchSyncJob,
  type UpstreamModelBatchSyncMode,
} from '@/api/admin/supplierProviderData'
import Icon from '@/components/icons/Icon.vue'
// 成本预警阈值：账号列表的收益标红口径必须与后端预警一致（覆盖优先、全局默认、0 关闭）。
import {
  getAccountCostAlertSettings,
  listAccountCostAlertOverrides,
  listAccountCostAttribution,
  type SupplierAccountCostAttributionRow,
  type SupplierAccountCostAttributionSummary,
} from '@/api/admin/supplierAccountCost'
import { listAccountRateGuardUnbindLogs, listRuns, listTasks as listAutomationTasks } from '@/api/admin/supplierAutomation'
// 「设为分组默认账号」要整份回写任务配置（更新接口是覆盖式的），所以还要拿到 updateTask。
// 单独起一行、不并进上面那行：上面那行的写法被 SupplierLocalDataViews.spec.ts 逐字断言。
import { updateTask as updateSupplierAutomationTask } from '@/api/admin/supplierAutomation'
import type { SupplierAutomationRun, SupplierAutomationTask } from '@/api/admin/supplierAutomation'
import type { SupplierAutomationConfig } from '@/api/admin/supplierAutomation'
// 两个配置弹窗（健康守护账号 / 参与择优的分组）与自动化页共用同一份组件，
// 候选数据（可用账号 / 已关闭的供应商）也走同一份口径，不在本页另写一套。
import {
  fetchDisabledSupplierProviderIds,
  fetchEligibleSupplierAccounts,
} from './supplierAutomationAccountCandidates'
import { getAllIncludingInactive as listAllGroupsIncludingInactive } from '@/api/admin/groups'
import {
  listSupplierAccountHealthRecords,
  type SupplierAccountHealthRecord,
} from '@/api/admin/supplierAccountHealth'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import type { Column } from '@/components/common/types'
import type {
  Account,
  AdminGroup,
  BatchAccountTestItem,
  BatchAccountTestJob,
  BatchAccountTestStatus,
  ClaudeModel,
  GroupPlatform,
  Proxy as AccountProxy,
} from '@/types'
import { ensureCustomPlatformLabels, resolvePlatformDisplayLabel as platformLabel } from '@/utils/customPlatformLabels'
import {
  platformAccentBarClass,
  platformAccentColor,
  platformBadgeClass,
  platformButtonClass,
  platformTextClass,
} from '@/utils/platformColors'
import { buildPlatformOptions } from '@/utils/platformOptions'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import { getTooltipPosition } from '@/utils/floatingPanel'
import {
  costAttributionReasonDetail,
  costAttributionReasonLabel,
  costAttributionReasonTone,
} from './costAttributionPresentation'
import { cronToIntervalSeconds, formatDurationMinutes } from './supplierAutomationCron'
import {
  batchBindResultSummary,
  commonBatchBindPlatform,
  uniqueBatchBindAccountIDs,
} from './supplierAccountBatchBind'

const appStore = useAppStore()
const router = useRouter()

type SupplierBatchTestTarget = {
  accountID: number
  accountName: string
  platform: string
  schedulable: boolean
  providerEnabled: boolean
}

type SupplierBatchTestPlatformSummary = {
  platform: string
  count: number
  representativeAccountID: number
}

type SupplierAccountFilterSnapshot = {
  providerID: number
  groupID: number
  platform: string
  models: string[]
  active?: boolean
  status?: string
  search?: string
  quickFilter: AccountQuickFilterKey
  summary: string
}

type AccountQuickFilterKey = 'all' | 'unmatched' | 'bound' | 'unbound' | 'schedulable' | 'paused' | 'failed' | 'group_deleted' | 'upstream_deleted'

type AccountQuickFilterOption = {
  key: AccountQuickFilterKey
  label: string
  count: number
}

type SupplierBatchResultFilter =
  | 'all'
  | 'failed'
  | 'failed_schedulable'
  | 'failed_unschedulable'
  | 'success'
  | 'success_unschedulable'
  | 'success_upstream_disabled'
  | 'skipped'

const providers = ref<SupplierProvider[]>([])

// 账号级成本预警阈值：全局默认 + 账号覆盖。收益标红必须复用这套口径，
// 否则会出现「列表标红但没真预警」或「真预警了列表却没标红」。
const costAlertDefaultThreshold = ref<number>(0)
const costAlertOverrideThresholds = ref<Map<number, number>>(new Map())

async function loadCostAlertThresholds() {
  try {
    const [settings, overrides] = await Promise.all([
      getAccountCostAlertSettings(),
      listAccountCostAlertOverrides(),
    ])
    costAlertDefaultThreshold.value = Number(settings?.amount) || 0
    costAlertOverrideThresholds.value = new Map(
      (overrides ?? []).map(item => [item.account_id, Number(item.amount) || 0])
    )
  } catch {
    // 阈值是标注用途的旁路数据：取不到就按「无阈值」处理，不阻断账号列表。
    costAlertDefaultThreshold.value = 0
    costAlertOverrideThresholds.value = new Map()
  }
}

// 单个账号的生效阈值：账号覆盖优先，否则全局默认；0 表示关闭（永不标红）。
function effectiveCostAlertThreshold(account: SupplierProviderAccount): number {
  const override = costAlertOverrideThresholds.value.get(account.id)
  if (override !== undefined) return override
  return costAlertDefaultThreshold.value
}
const localGroups = ref<AdminGroup[]>([])
const customPlatforms = ref<CustomPlatform[]>([])
const accountSourceItems = ref<SupplierProviderAccount[]>([])
const items = ref<SupplierProviderAccount[]>([])
const selected = ref<SupplierProviderAccount | null>(null)
const testErrorAccount = ref<SupplierProviderAccount | null>(null)
const guardFailureAccount = ref<SupplierProviderAccount | null>(null)
const guardFailureRecords = ref<SupplierAccountHealthRecord[]>([])
const guardFailureLoading = ref(false)
const guardFailureError = ref('')
const togglingSchedulableID = ref<number | null>(null)
const editingPriorityAccountID = ref<number | null>(null)
const savingPriorityAccountID = ref<number | null>(null)
const accountActionLoadingID = ref<number | null>(null)
const deletingAccountID = ref<number | null>(null)
// 「删除」本地账号的确认目标。与「删除上游账号记录」是两套删除，各用一个 target 免得互相顶掉。
const deleteLocalAccountTarget = ref<SupplierProviderAccount | null>(null)
const deletingSupplierAccountRecordID = ref<number | null>(null)
const recoveringAccountID = ref<number | null>(null)
const renamingLocalAccountID = ref<number | null>(null)
// 「快捷改名」确认弹窗的目标行。改名会改本地账号名，必须走项目通用确认框，不能用 window.confirm
// （原生弹窗会阻塞页面、不跟主题，也无法在本页 Teleport 的弹窗栈里保持一致的层级）。
const renameConfirmTarget = ref<SupplierProviderAccount | null>(null)
const duplicatingAccountID = ref<number | null>(null)
const duplicateConfirmAccount = ref<SupplierProviderAccount | null>(null)
const deleteSupplierAccountRecordTarget = ref<SupplierProviderAccount | null>(null)
const deleteLocalAndUpstreamTarget = ref<SupplierProviderAccount | null>(null)
const deletingLocalAndUpstreamID = ref<number | null>(null)
const duplicateResultAccount = ref<Account | null>(null)
const testingAccountID = ref<number | null>(null)
const testingAccount = ref<Account | null>(null)
const editingAccount = ref<Account | null>(null)
const showEditAccountModal = ref(false)
const showAccountTestModal = ref(false)
const showCreateAccountModal = ref(false)
const showBatchTestConfigDialog = ref(false)
const showBatchTestResultDialog = ref(false)
// 调度切换日志的取数与筛选都在弹窗组件里，这里只持有「开没开、锁定哪个账号」。
const electionChangeLogsVisible = ref(false)
const electionChangeLogAccountID = ref<number | null>(null)
const electionChangeLogAccountLabel = ref('')
const accountRateGuardLogsVisible = ref(false)
const accountRateGuardPendingCount = ref(0)
// 健康守护详情：与「倍率守护日志」不同，这里展示的是任务**最近一次运行**的完整详情，
// 所以除开关外还要持有那一次运行本身（弹窗组件自己从 result_detail 里取健康守护明细）。
const healthGuardDetailVisible = ref(false)
const healthGuardDetailLoading = ref(false)
const healthGuardDetailRun = ref<SupplierAutomationRun | null>(null)
const businessPlatformAccount = ref<SupplierProviderAccount | null>(null)
const businessPlatformDraft = ref('')
const savingBusinessPlatform = ref(false)
const remarkAccount = ref<SupplierProviderAccount | null>(null)
const remarkDraft = ref('')
const savingAccountRemark = ref(false)
const syncingRemarkAccountID = ref<number | null>(null)
const creatingLocalAccountID = ref<number | null>(null)
const localCreatePlatformAccount = ref<SupplierProviderAccount | null>(null)
const localCreatePlatformDraft = ref<string | null>('')
const localCreatePlatformRequired = ref(false)

// 本地账号列整格 hover 时浮出本地账号的完整备注（accounts.notes，列内第三行单行省略）。
const remarkHover = reactive({
  visible: false,
  accountId: 0,
  text: '',
  top: 0,
  left: 0,
})
const remarkHoverPopover = useTemplateRef<HTMLElement>('remarkHoverPopover')
let remarkHoverCloseTimer: ReturnType<typeof setTimeout> | null = null

function clearRemarkHoverTimer() {
  if (remarkHoverCloseTimer !== null) {
    clearTimeout(remarkHoverCloseTimer)
    remarkHoverCloseTimer = null
  }
}

function closeRemarkHoverImmediate() {
  clearRemarkHoverTimer()
  remarkHover.visible = false
}

function openRemarkHover(event: MouseEvent, account: SupplierProviderAccount) {
  clearRemarkHoverTimer()
  const text = (account.local_account_notes || '').trim()
  if (!text) {
    closeRemarkHoverImmediate()
    return
  }
  const anchor = (event.currentTarget as HTMLElement | null)?.getBoundingClientRect()
  if (!anchor) return
  remarkHover.accountId = account.id
  remarkHover.text = text
  remarkHover.visible = true
  void nextTick(() => {
    if (!remarkHover.visible) return
    const el = remarkHoverPopover.value
    const box = el
      ? { width: el.offsetWidth, height: el.offsetHeight }
      : { width: 320, height: 96 }
    const { top, left } = getTooltipPosition(
      anchor,
      box,
      document.documentElement.clientWidth || window.innerWidth,
      window.innerHeight
    )
    remarkHover.top = top
    remarkHover.left = left
  })
}

function scheduleCloseRemarkHover() {
  clearRemarkHoverTimer()
  // 留出指针从单元格移到悬浮卡的空隙时间，避免中途闪断。
  remarkHoverCloseTimer = setTimeout(() => {
    remarkHoverCloseTimer = null
    remarkHover.visible = false
  }, 120)
}
const batchTestPreparing = ref(false)
const batchTesting = ref(false)
const batchTestCancelling = ref(false)
const batchTestTargets = ref<SupplierBatchTestTarget[]>([])
const batchTestResult = ref<BatchAccountTestJob | null>(null)
const batchTestResultFilter = ref<SupplierBatchResultFilter>('all')
const batchTestFilterSummary = ref('')
const batchTestModelByPlatform = ref<Record<string, string>>({})
const batchTestModelOptionsByPlatform = ref<Record<string, ClaudeModel[]>>({})
const batchTestModelLoadingByPlatform = ref<Record<string, boolean>>({})
const batchTestConcurrency = ref(3)
const batchTestTimeoutSeconds = ref(90)
const accountEditGroups = ref<AdminGroup[]>([])
const accountProxies = ref<AccountProxy[]>([])
const bindingAccount = ref<Account | null>(null)
const selectedBindingGroupIDs = ref<number[]>([])
const bindingPlatform = ref<GroupPlatform | undefined>()
const selectedBindingGroups = computed(() => {
  const selectedIDs = new Set(selectedBindingGroupIDs.value)
  return accountEditGroups.value.filter(group => selectedIDs.has(group.id))
})

// ── 批量绑定分组（表格勾选 / 按分组选账号，两个入口共用同一套提交逻辑）────────────
// 上游账号表的每一行是「上游账号」，绑定分组必须落到它匹配到的本地账号上。未匹配或匹配冲突的行
// 没有本地账号，允许勾选但在提交时跳过，并把跳过数量写在弹窗里——否则用户会以为操作没生效。
const selectedAccountKeys = ref<Array<string | number>>([])
const showBatchBindGroupsDialog = ref(false)
const showBindByGroupDialog = ref(false)
const showBatchBindResultDialog = ref(false)
const batchBindGroupIDs = ref<number[]>([])
const batchBindSubmitting = ref(false)
const batchBindResult = ref<SupplierAccountGroupBindResult | null>(null)
const bindByGroupGroupIDs = ref<number[]>([])
const bindByGroupGroupSearch = ref('')
const bindByGroupAccountIDs = ref<number[]>([])
const bindByGroupSearch = ref('')
const bindByGroupPlatformFilter = ref('')
const bindByGroupProviderFilter = ref(0)
const bindByGroupAccounts = ref<SupplierBindableLocalAccount[]>([])
const bindByGroupAccountTotal = ref(0)
const bindByGroupAccountsLoading = ref(false)
let bindByGroupSearchTimer: number | undefined
// 候选账号列表的请求序号：搜索防抖、平台下拉、供应商下拉都能触发重新加载，
// 并发时后返回的旧响应会把新筛选的结果盖掉。与 batchTestPollToken 同一套写法。
let bindByGroupLoadToken = 0

const selectedAccounts = computed(() => {
  const keys = new Set(selectedAccountKeys.value.map(key => String(key)))
  return accountSourceItems.value.filter(account => keys.has(String(account.id)))
})

const selectedBindableAccounts = computed(() =>
  selectedAccounts.value.filter(account => manageableLocalAccountID(account) !== null)
)

// 未匹配 / 匹配冲突的行没有可绑定的本地账号。这句话在两处复用：
// 表格行内匹配状态徽标的 title，以及勾选框的无障碍标签。
const UNBINDABLE_ACCOUNT_HINT = '没有匹配到唯一的本地账号，无法绑定分组'

// 上游改过密钥名时本地旧名会对不上，行会变成未匹配。后端在能唯一确定时给出「疑似」账号，
// 提示里必须说清这是按名字推断的，别让用户把它当成已确认的匹配。
const SUSPECTED_LOCAL_ACCOUNT_HINT = '上游可能改过密钥名，本地账号名还没同步。这是按名字推断出的疑似账号，可点「快捷改名」把名字对齐回去。'

// 行仍绑在原来的本地账号上（绑定已持久化，不会因为上游改名而断），但本地账号名还是旧的上游名。
// 提示用户点「快捷改名」把本地名对齐；对齐后这个标记会自动消失。
const UPSTREAM_NAME_CHANGED_HINT = '上游改过密钥名，本地账号名还是旧的。关联不会断，可点「快捷改名」把本地账号名对齐成「供应商名称-上游密钥名称」。'

const selectedUnbindableAccountCount = computed(
  () => selectedAccounts.value.length - selectedBindableAccounts.value.length
)

// 逐条列出「将被跳过」的账号，而不是只给一个数字 ——
// 用户得知道具体是哪一个，才知道去处理哪条上游账号。
const selectedUnbindableAccounts = computed(() =>
  selectedAccounts.value.filter(account => manageableLocalAccountID(account) === null)
)

const batchBindGroupsButtonHint = computed(() => {
  if (selectedAccounts.value.length === 0) return '先在上游账号表里勾选要绑定分组的账号'
  if (selectedBindableAccounts.value.length === 0) {
    return '勾选的账号都没有匹配到本地账号，无法绑定分组'
  }
  if (selectedUnbindableAccountCount.value > 0) {
    return `为已勾选的 ${selectedBindableAccounts.value.length} 个本地账号追加绑定分组`
      + `（另有 ${selectedUnbindableAccountCount.value} 个未匹配账号会被跳过）`
  }
  return `为已勾选的 ${selectedBindableAccounts.value.length} 个本地账号追加绑定分组`
})

// 只有勾选的账号同属一个平台时才按平台过滤候选分组；跨平台混选时不过滤，
// 混合渠道风险交给后端按账号逐条判定，逐条给出失败原因。
const batchBindGroupPlatform = computed<GroupPlatform | undefined>(() =>
  commonBatchBindPlatform(selectedBindableAccounts.value.map(account => effectivePlatform(account)))
)

const batchBindFailures = computed<SupplierAccountGroupBindItemResult[]>(() =>
  (batchBindResult.value?.results || []).filter(item => item.status === 'failed')
)

const bindByGroupPlatformOptions = computed<SelectOption[]>(() => [
  { value: '', label: '全部平台' },
  ...platformOptions.value,
])

const BINDABLE_ACCOUNT_PAGE_SIZE = 50

function accountSelectionLabel(row: SupplierProviderAccount): string {
  const name = row.local_account_name || row.name || row.upstream_account_key || `账号 #${row.id}`
  // 不可绑定的行依然允许勾选（产品决定：不阻断勾选，改在弹窗里逐条说明会被跳过），
  // 所以无障碍标签必须把这件事讲清楚，否则读屏用户只会听到一句「选择 X」。
  if (manageableLocalAccountID(row) === null) return `选择 ${name}（${UNBINDABLE_ACCOUNT_HINT}）`
  return `选择 ${name}`
}

// 弹窗里「将被跳过」清单的展示名：上游账号名优先，退回本地账号名 / key / ID。
function batchBindSkipAccountLabel(account: SupplierProviderAccount): string {
  return account.name || account.local_account_name || account.upstream_account_key || `账号 #${account.id}`
}

function unbindableAccountReason(account: SupplierProviderAccount): string {
  if (account.local_account_match_status === 'conflict') {
    return `匹配冲突（匹配到 ${account.local_account_match_count} 个本地账号）`
  }
  if (account.local_account_match_status === 'unmatched') return '未匹配到本地账号'
  return '没有可绑定的本地账号'
}

function bindableLocalAccountIDs(accounts: SupplierProviderAccount[]): number[] {
  return uniqueBatchBindAccountIDs(accounts.map(account => manageableLocalAccountID(account)))
}

function batchBindAccountLabel(accountID: number): string {
  const picked = bindByGroupAccounts.value.find(account => account.id === accountID)
  if (picked) return picked.name
  const row = accountSourceItems.value.find(account => manageableLocalAccountID(account) === accountID)
  return row?.local_account_name || `本地账号 #${accountID}`
}

async function ensureAccountGroupsLoaded() {
  if (accountEditGroups.value.length > 0) return
  try {
    accountEditGroups.value = await adminAPI.groups.getAll()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载分组列表失败'))
  }
}

function openBatchBindGroupsDialog() {
  void prepareBatchBindGroupsDialog()
}

async function prepareBatchBindGroupsDialog() {
  if (selectedBindableAccounts.value.length === 0 || batchBindSubmitting.value) return
  await ensureAccountGroupsLoaded()
  batchBindGroupIDs.value = []
  batchBindResult.value = null
  showBatchBindGroupsDialog.value = true
}

function closeBatchBindGroupsDialog() {
  if (batchBindSubmitting.value) return
  showBatchBindGroupsDialog.value = false
  batchBindGroupIDs.value = []
}

const upstreamSyncModeOptions: SelectOption[] = [
  { value: 'merge', label: '保留现有并增加新的' },
  { value: 'replace', label: '去除现有并增加新的' },
]

const showSyncModelsDialog = ref(false)
// 默认去除现有白名单并增加上游模型，避免下架模型长期残留在白名单中。
const syncModelsMode = ref<UpstreamModelBatchSyncMode>('replace')

function setSyncModelsMode(value: SelectOption['value']) {
  if (value === 'merge' || value === 'replace') {
    syncModelsMode.value = value
  }
}
const syncModelsSubmitting = ref(false)
const syncModelsCancelling = ref(false)
// 批量同步的二次确认目标：null = 没有待确认的同步，true/false = 那次要不要真的落库。
const syncModelsPendingApply = ref<boolean | null>(null)
// 进度条需要「进行中」的中间态，所以这里存的是任务快照而不是一次性结果。
// 快照的 total/success/failed/results/applied 与原来的同步结果同名，模板可直接复用。
const syncModelsResult = ref<UpstreamModelBatchSyncJob | null>(null)
// 轮询令牌：关闭弹窗或重新发起时自增，用来丢弃迟到的旧响应（同 batchTestPollToken 的写法）。
let syncModelsPollTimer: ReturnType<typeof setTimeout> | null = null
let syncModelsPollToken = 0

// 只有匹配到本地账号的行才能同步：批量接口要的是本地 account ID。
const syncModelsTargets = computed(() => bindableLocalAccountIDs(selectedBindableAccounts.value))

const syncModelsButtonHint = computed(() => {
  if (selectedAccounts.value.length === 0) return '先在上游账号表里勾选要同步的账号'
  if (syncModelsTargets.value.length === 0) {
    return '勾选的账号都没有匹配到本地账号，无法同步上游模型'
  }
  if (selectedUnbindableAccountCount.value > 0) {
    return `同步已勾选的 ${syncModelsTargets.value.length} 个本地账号的上游模型`
      + `（另有 ${selectedUnbindableAccountCount.value} 个未匹配账号会被跳过）`
  }
  return `同步已勾选的 ${syncModelsTargets.value.length} 个本地账号的上游模型`
})

function openSyncModelsDialog() {
  if (syncModelsTargets.value.length === 0 || syncModelsSubmitting.value) return
  syncModelsMode.value = 'replace'
  syncModelsResult.value = null
  showSyncModelsDialog.value = true
}

function closeSyncModelsDialog() {
  if (syncModelsSubmitting.value) return
  showSyncModelsDialog.value = false
  syncModelsResult.value = null
  // 令牌自增让迟到的轮询响应直接失效，避免关窗后又被写回结果。
  syncModelsPollToken += 1
  clearSyncModelsPollTimer()
}

function syncModelsAccountLabel(item: UpstreamModelBatchSyncItem): string {
  // 后端已回传账号名，优先用它；查不到再用页面里已有的兜底命名。
  return item.account_name || batchBindAccountLabel(item.account_id)
}

/**
 * 弹窗里的进度行：以「本次要同步的账号」为准展开，而不是只渲染后端已回传的项。
 *
 * 任务快照只包含已经出过状态的账号，等待中的账号如果直接不渲染，用户会以为漏掉了；
 * 这里给还没轮到的账号补一条 0% 的等待行，进度条才能做到「每个账号都有一条」。
 */
const syncModelsProgressRows = computed<UpstreamModelBatchSyncItem[]>(() => {
  const result = syncModelsResult.value
  if (!result) return []
  const byAccountID = new Map(result.results.map(item => [item.account_id, item]))
  return syncModelsTargets.value.map(accountID => {
    const item = byAccountID.get(accountID)
    if (item) return item
    return {
      account_id: accountID,
      status: 'running',
      phase: 'queued',
      progress: 0,
      upstream_total: 0,
      added: 0,
      removed: 0,
      final_count: 0,
      current_count: 0,
      custom_mapping_kept: 0,
    }
  })
})

// 阶段文案写「正在做什么」而不是内部阶段名：用户要看的是这个账号卡在哪一步。
function syncModelsItemPhaseLabel(item: UpstreamModelBatchSyncItem): string {
  if (item.status === 'success') return '已完成'
  if (item.status !== 'running') return item.error_message || '同步失败'
  switch (item.phase) {
    case 'fetching':
      return '正在拉取上游模型列表…'
    case 'enriching':
      return '正在补齐模型能力…'
    case 'applying':
      return '正在写入白名单…'
    default:
      return '等待开始…'
  }
}

function syncModelsItemProgress(item: UpstreamModelBatchSyncItem): number {
  if (item.status === 'running') {
    // 未完成时封顶 99：条走满就等于告诉用户「已经结束了」，那是假的。
    return Math.min(99, Math.max(0, item.progress ?? 0))
  }
  // 成功 / 失败 / 不存在 / 中断都已经结束，条走满，不留一个看起来还在跑的进度条。
  return 100
}

// 二次确认文案：就是原来 window.confirm 那一句，只换成页面通用确认弹窗。
const syncModelsConfirmMessage = computed(() => {
  if (syncModelsPendingApply.value === null) return ''
  const verb = syncModelsMode.value === 'replace' ? '去除现有白名单并增加新的' : '保留现有并增加新的'
  const extra = syncModelsMode.value === 'replace'
    ? '；上游已下架的模型会被移除（手写别名映射保留）'
    : ''
  return `将对 ${syncModelsTargets.value.length} 个账号${verb}上游模型${extra}。是否继续？`
})

async function runSyncUpstreamModels(apply: boolean) {
  if (syncModelsSubmitting.value || syncModelsTargets.value.length === 0) return
  // 「去除现有并增加新的」会把白名单里上游已下架的条目删掉（手写映射不受影响），
  // 属于不可逆的写入，所以只在真正落库且账号多于一个时才要求确认。
  if (apply && syncModelsTargets.value.length > 1) {
    syncModelsPendingApply.value = apply
    return
  }
  await startSyncUpstreamModels(apply)
}

function confirmSyncUpstreamModels() {
  const apply = syncModelsPendingApply.value
  if (apply === null) return
  void startSyncUpstreamModels(apply)
}

function closeSyncModelsConfirm() {
  syncModelsPendingApply.value = null
}

async function startSyncUpstreamModels(apply: boolean) {
  syncModelsPendingApply.value = null
  syncModelsSubmitting.value = true
  syncModelsCancelling.value = false
  syncModelsResult.value = null
  clearSyncModelsPollTimer()
  const pollToken = ++syncModelsPollToken

  try {
    // 改成「启动任务 + 轮询」：一次性的同步接口拿不到「某项正在拉上游 / 正在写白名单」
    // 这类中间态，弹窗里的逐账号进度条只能靠轮询任务快照推进。
    const job = await startSyncUpstreamModelsBatchJob({
      account_ids: syncModelsTargets.value,
      mode: syncModelsMode.value,
      apply,
    })
    if (pollToken !== syncModelsPollToken) return
    syncModelsResult.value = job
    if (isSyncModelsJobTerminal(job.status)) {
      finishSyncModelsJob(job, pollToken)
      return
    }
    scheduleSyncModelsPoll(job.job_id, pollToken)
  } catch (err) {
    if (pollToken !== syncModelsPollToken) return
    syncModelsSubmitting.value = false
    appStore.showError(extractApiErrorMessage(err, '同步上游模型失败'))
  }
}

function scheduleSyncModelsPoll(jobID: string, pollToken: number) {
  clearSyncModelsPollTimer()
  syncModelsPollTimer = setTimeout(async () => {
    if (pollToken !== syncModelsPollToken) return
    try {
      const job = await getSyncUpstreamModelsBatchJob(jobID)
      if (pollToken !== syncModelsPollToken) return
      syncModelsResult.value = job
      if (isSyncModelsJobTerminal(job.status)) {
        finishSyncModelsJob(job, pollToken)
      } else {
        scheduleSyncModelsPoll(jobID, pollToken)
      }
    } catch (err) {
      if (pollToken !== syncModelsPollToken) return
      syncModelsSubmitting.value = false
      clearSyncModelsPollTimer()
      appStore.showError(extractApiErrorMessage(err, '查询上游模型同步进度失败'))
    }
  }, SUPPLIER_BATCH_TEST_POLL_INTERVAL_MS)
}

function finishSyncModelsJob(job: UpstreamModelBatchSyncJob, pollToken: number) {
  if (pollToken !== syncModelsPollToken) return
  clearSyncModelsPollTimer()
  syncModelsSubmitting.value = false
  syncModelsCancelling.value = false
  syncModelsResult.value = job

  if (job.status === 'cancelled') {
    appStore.showWarning('上游模型同步已中止')
    return
  }
  if (job.status === 'failed') {
    appStore.showError(job.error_message || '同步上游模型失败')
    return
  }
  if (job.failed > 0) {
    appStore.showError(`同步完成，但有 ${job.failed} 个账号失败，详见列表`)
    return
  }
  appStore.showSuccess(
    job.applied
      ? `已完成 ${job.total} 个账号：${syncModelsMode.value === 'replace' ? '去除现有并增加新的' : '保留现有并增加新的'}`
      : `已预览 ${job.total} 个账号，尚未写入`
  )
}

async function cancelSyncUpstreamModels() {
  const jobID = syncModelsResult.value?.job_id
  if (!jobID || syncModelsCancelling.value) return
  syncModelsCancelling.value = true
  try {
    const job = await cancelSyncUpstreamModelsBatchJob(jobID)
    // 后端可能只推到 cancelling，真正收尾由轮询看到 cancelled 后再统一提示。
    if (isSyncModelsJobTerminal(job.status)) {
      finishSyncModelsJob(job, syncModelsPollToken)
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '中止上游模型同步失败'))
  } finally {
    syncModelsCancelling.value = false
  }
}

function clearSyncModelsPollTimer() {
  if (syncModelsPollTimer) {
    clearTimeout(syncModelsPollTimer)
    syncModelsPollTimer = null
  }
}

function isSyncModelsJobTerminal(status: UpstreamModelBatchSyncJob['status']): boolean {
  return status === 'completed' || status === 'cancelled' || status === 'failed'
}

function openBindByGroupDialog() {
  void prepareBindByGroupDialog()
}

async function prepareBindByGroupDialog() {
  if (batchBindSubmitting.value) return
  await ensureAccountGroupsLoaded()
  bindByGroupGroupIDs.value = []
  bindByGroupGroupSearch.value = ''
  bindByGroupAccountIDs.value = []
  bindByGroupSearch.value = ''
  bindByGroupPlatformFilter.value = ''
  bindByGroupProviderFilter.value = 0
  batchBindResult.value = null
  showBindByGroupDialog.value = true
  await loadBindableLocalAccounts()
}

function closeBindByGroupDialog() {
  if (batchBindSubmitting.value) return
  showBindByGroupDialog.value = false
  bindByGroupAccountIDs.value = []
  // 弹窗已关，在途请求的结果不再需要：让它作废，避免下次打开瞬间闪出上一次筛选的列表。
  bindByGroupLoadToken += 1
}

function closeBatchBindResultDialog() {
  showBatchBindResultDialog.value = false
  batchBindResult.value = null
}

async function loadBindableLocalAccounts() {
  const loadToken = ++bindByGroupLoadToken
  bindByGroupAccountsLoading.value = true
  try {
    const result = await listSupplierBindableLocalAccounts({
      search: bindByGroupSearch.value.trim() || undefined,
      platform: bindByGroupPlatformFilter.value || undefined,
      provider_id: bindByGroupProviderFilter.value || undefined,
      page: 1,
      page_size: BINDABLE_ACCOUNT_PAGE_SIZE,
    })
    // 过期响应直接丢弃，否则会覆盖后发起的筛选结果。
    if (loadToken !== bindByGroupLoadToken) return
    bindByGroupAccounts.value = result.items
    bindByGroupAccountTotal.value = result.total
  } catch (err) {
    if (loadToken !== bindByGroupLoadToken) return
    appStore.showError(extractApiErrorMessage(err, '加载可绑定本地账号失败'))
    bindByGroupAccounts.value = []
    bindByGroupAccountTotal.value = 0
  } finally {
    // 只有最新一次请求才有资格关掉 loading，否则先返回的请求会让列表提前脱离加载态。
    if (loadToken === bindByGroupLoadToken) bindByGroupAccountsLoading.value = false
  }
}

function handleBindByGroupSearchInput() {
  if (bindByGroupSearchTimer !== undefined) window.clearTimeout(bindByGroupSearchTimer)
  bindByGroupSearchTimer = window.setTimeout(() => {
    void loadBindableLocalAccounts()
  }, 300)
}

function toggleBindByGroupAccount(accountID: number) {
  bindByGroupAccountIDs.value = bindByGroupAccountIDs.value.includes(accountID)
    ? bindByGroupAccountIDs.value.filter(id => id !== accountID)
    : [...bindByGroupAccountIDs.value, accountID]
}

// step 01 选分组：与 SupplierAutomationView 的分组弹窗同一套视觉（左侧平台色条 + 行内平台徽标），
// 因此不复用 GroupSelector（它走 GroupBadge 的轻着色，且被批量绑定弹窗共用，不宜按本弹窗需求改造）。
// 关键词同时匹配分组名与 ID：分组一多时按名字找不如按 ID 直接。
const filteredBindByGroupGroups = computed(() => {
  const keyword = bindByGroupGroupSearch.value.trim().toLowerCase()
  if (!keyword) return accountEditGroups.value
  return accountEditGroups.value.filter(group =>
    group.name.toLowerCase().includes(keyword) || String(group.id).includes(keyword)
  )
})

function toggleBindByGroupGroup(groupID: number) {
  bindByGroupGroupIDs.value = bindByGroupGroupIDs.value.includes(groupID)
    ? bindByGroupGroupIDs.value.filter(id => id !== groupID)
    : [...bindByGroupGroupIDs.value, groupID]
}

// 两个入口唯一的差别是「先选账号还是先选分组」，提交这一段完全共用。
async function runBatchBindGroups(accountIDs: number[], groupIDs: number[]): Promise<boolean> {
  if (accountIDs.length === 0 || groupIDs.length === 0) return false
  batchBindSubmitting.value = true
  try {
    const result = await batchBindSupplierAccountGroups({
      account_ids: accountIDs,
      group_ids: groupIDs,
    })
    batchBindResult.value = result
    const summary = batchBindResultSummary(result)
    if (summary.failed) {
      appStore.showError(summary.text)
    } else {
      appStore.showSuccess(summary.text)
    }
    selectedAccountKeys.value = []
    await loadAccounts()
    return true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '批量绑定分组失败'))
    return false
  } finally {
    batchBindSubmitting.value = false
  }
}

async function submitBatchBindGroups() {
  const accountIDs = bindableLocalAccountIDs(selectedBindableAccounts.value)
  const ok = await runBatchBindGroups(accountIDs, batchBindGroupIDs.value)
  if (!ok) return
  showBatchBindGroupsDialog.value = false
  batchBindGroupIDs.value = []
  if (batchBindFailures.value.length > 0) showBatchBindResultDialog.value = true
}

async function submitBindByGroup() {
  const accountIDs = [...bindByGroupAccountIDs.value]
  const ok = await runBatchBindGroups(accountIDs, bindByGroupGroupIDs.value)
  if (!ok) return
  showBindByGroupDialog.value = false
  bindByGroupAccountIDs.value = []
  if (batchBindFailures.value.length > 0) showBatchBindResultDialog.value = true
}

// 默认按上游倍率升序：这是挑账号时最先要比的量，默认排序落在它上面，首屏就不用再点一次表头。
// 方向沿用 sortOrder 的初值 asc；列头能排序的键与这里必须同名（见 accountColumns 的 rate_multiplier）。
const sortBy = ref('rate_multiplier')
const sortOrder = ref<'asc' | 'desc'>('asc')
const mobileFiltersExpanded = ref(false)
const toolbarMoreOpen = ref(false)
const toolbarMoreGroup = ref<HTMLElement | null>(null)

function closeToolbarMore() {
  toolbarMoreOpen.value = false
}

function runToolbarMoreAction(action: () => void | Promise<void>) {
  closeToolbarMore()
  return action()
}

function handleToolbarMorePointerDown(event: PointerEvent) {
  if (toolbarMoreOpen.value && !toolbarMoreGroup.value?.contains(event.target as Node)) closeToolbarMore()
}

function handleToolbarMoreKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') closeToolbarMore()
}

// 仅同步页面已有的排序状态：表格切换卡片/表格视图时，表头仍反映手机端最后一次选择。
const accountTableSortKey = computed(() => `${sortBy.value}:${sortOrder.value}`)
const accountQuickFilter = ref<AccountQuickFilterKey>('all')
const alertDetailVisible = ref(false)
const savingBindingAccountID = ref<number | null>(null)
const priorityDraft = ref('')
const priorityInput = ref<InstanceType<typeof Input> | null>(null)
const total = ref(0)
const loading = ref(false)
const error = ref('')
const page = ref(1)
const pageSize = ref(100)
const providerID = ref(0)
const providerStatusFilter = ref('enabled')
const groupID = ref(0)
const platformFilter = ref('')
const activeFilter = ref('')
// 模型白名单筛选：逗号分隔的自由文本。多模型是「全部支持」（AND），与后端 where 口径一致。
const modelFilter = ref('')
const upstreamStatusFilter = ref('')
const search = ref('')
const searchFilterControl = ref<HTMLElement | null>(null)
const providerFilterControl = ref<HTMLElement | null>(null)
const providerStatusFilterControl = ref<HTMLElement | null>(null)
const groupFilterControl = ref<HTMLElement | null>(null)
const platformFilterControl = ref<HTMLElement | null>(null)
const activeFilterControl = ref<HTMLElement | null>(null)
const upstreamStatusFilterControl = ref<HTMLElement | null>(null)
const modelFilterControl = ref<HTMLElement | null>(null)
let searchTimer: number | undefined
let modelFilterTimer: number | undefined
let batchTestPollTimer: ReturnType<typeof setTimeout> | null = null
let batchTestPollToken = 0

// 守护检测滞后阈值取守护任务 cron 周期的 2 倍，周期本身较长时才不会把正常账号全部标成告警。
const GUARD_CHECK_STALE_CRON_MULTIPLIER = 2
const GUARD_CHECK_STALE_FALLBACK_MINUTES = 10
const GUARD_FAILURE_HINT_THRESHOLD = 2
const SUPPLIER_GUARD_FAILURE_RECORD_LIMIT = 20
// 测试耗时告警阈值:近 1 小时守护平均用时超过该值即作早期预警。取固定值而非守护的 slow
// 阈值,是为了在账号被守护判定为 slow/failed 之前就先提醒,与「失败仍在调度」互补。
const SLOW_LATENCY_ALERT_MS = 8000
// 余额可用天数告警阈值:供应商估算可用天数低于 3 天预警、低于 1 天升级为严重。
// estimated_days 为供应商汇总口径,同一供应商下的多个调度账号会一起命中。
const BALANCE_LOW_ALERT_DAYS = 3
const BALANCE_CRITICAL_ALERT_DAYS = 1
// 会话数告警阈值:活跃会话占满 max_sessions 时严重(新会话会被上游拒绝),
// 达到 80%(且至少留 1 个空位起算)时预警。仅针对配置了 max_sessions 的账号。
const SESSION_NEAR_LIMIT_RATIO = 0.8
const guardFreshnessNow = ref(Date.now())
const guardCronIntervalSeconds = ref(0)
// 分组择优调度里「不参与择优」的本地分组 ID。调度告警只统计参与择优的分组，
// 与任务配置弹窗「勾选 = 参与择优」的口径一致；空列表 = 所有分组都参与。
const electionDisabledGroupIDs = ref<number[]>([])
// 择优任务本体：设置「分组默认账号」要整份回写（更新接口是覆盖式更新），
// 所以除了上面用到的「不参与择优分组」，这里还要留一份完整配置。
const groupElectionTask = ref<SupplierAutomationTask | null>(null)
// 分组默认账号：分组 ID（JSON 里键是字符串）→ 本地账号 ID。菜单项文案、行内标记、弹窗状态都由它派生。
const groupElectionDefaultAccounts = ref<Record<string, number>>({})
const savingGroupDefaultAccount = ref(false)
// 「选择目标分组」弹窗：一个账号可同属多个分组，而默认账号是按分组配置的，多候选时必须让用户选。
const groupDefaultAccountDialog = reactive<{ open: boolean; account: SupplierProviderAccount | null }>({
  open: false,
  account: null,
})

// ── 顶部「更多」里的两个配置入口 ──
//
// 两个弹窗与自动化页共用同一份组件，也都只编辑所属任务的 config：
//   配置健康守护账号   → supplier_account_health_guard
//   配置参与择优的分组 → supplier_group_scheduling_election
// 在自动化页它们嵌在任务编辑弹窗里，由那个弹窗的「保存」整份提交；本页没有父级「保存」兜底，
// 所以「完成」必须自己落库。落库走的是覆盖式更新，因此只在草稿真的变了时才发 PUT ——
// 「打开看一眼就点完成」不该产生一次无谓写入（会把任务的 updated_at 一并刷掉）。
// ✕ / 点遮罩 / Esc 只关闭不落库，否则「点一下遮罩就把配置写进库」。
type AutomationConfigDialogKind = 'health-guard' | 'election'

const AUTOMATION_CONFIG_DIALOG_TASK_CODES: Record<AutomationConfigDialogKind, string> = {
  'health-guard': 'supplier_account_health_guard',
  election: 'supplier_group_scheduling_election',
}

const automationConfigDialogKind = ref<'' | AutomationConfigDialogKind>('')
// 弹窗直接改这份草稿（深拷自任务配置）；「完成」时与原值比对，决定要不要回写。
const automationConfigDialogDraft = ref<SupplierAutomationConfig | null>(null)
const automationConfigDialogBaseline = ref('')
const automationConfigDialogSaving = ref(false)
// 两个弹窗共用的候选数据：只在打开弹窗时拉取，并且每次打开都重新刷新。
const dialogEligibleAccounts = ref<SupplierProviderAccount[]>([])
const dialogDisabledProviderIds = ref<Set<number>>(new Set())
const dialogLoadingAccounts = ref(false)
const dialogAllGroups = ref<AdminGroup[]>([])
const dialogLoadingGroups = ref(false)

// 按需加载：不进弹窗不请求；但每次打开都重新取一份。
// 账号可能在别处被停用、解绑或新增，复用上一次的列表会让弹窗一直展示过期数据。
async function ensureDialogAccountsLoaded() {
  dialogLoadingAccounts.value = true
  // 先清空再拉：请求失败时不能继续展示上一次的旧列表，否则看起来像加载成功。
  dialogEligibleAccounts.value = []
  dialogDisabledProviderIds.value = new Set()
  try {
    // 供应商状态与账号列表并行取，别串行加一轮等待；供应商状态拿不到只影响标灰，不阻断。
    const providersPromise = fetchDisabledSupplierProviderIds()
    dialogEligibleAccounts.value = await fetchEligibleSupplierAccounts()
    dialogDisabledProviderIds.value = await providersPromise
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载账号列表失败'))
  } finally {
    dialogLoadingAccounts.value = false
  }
}

// 与账号候选同理：分组启停状态也可能在弹窗关闭期间变化，不能复用旧列表。
async function ensureDialogGroupsLoaded() {
  dialogLoadingGroups.value = true
  dialogAllGroups.value = []
  try {
    // 含停用分组：已关闭择优的分组若此刻正被停用，仍要能看见它的开关状态。
    dialogAllGroups.value = await listAllGroupsIncludingInactive()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载分组列表失败'))
  } finally {
    dialogLoadingGroups.value = false
  }
}

async function openAutomationConfigDialog(kind: AutomationConfigDialogKind) {
  automationConfigDialogKind.value = kind
  automationConfigDialogDraft.value = null
  automationConfigDialogBaseline.value = ''
  try {
    // 任务、账号候选、（只有择优要的）分组三路并行取。
    const accountsPromise = ensureDialogAccountsLoaded()
    const groupsPromise = kind === 'election' ? ensureDialogGroupsLoaded() : Promise.resolve()
    const tasks = await listAutomationTasks()
    const task = tasks.find(item => item.task_code === AUTOMATION_CONFIG_DIALOG_TASK_CODES[kind]) || null
    if (!task) {
      appStore.showError('没有找到对应的自动化任务，无法配置')
      automationConfigDialogKind.value = ''
      return
    }
    // 深拷一份当草稿：弹窗直接改它，关掉不落库也不会污染列表里那份任务对象。
    const draft = JSON.parse(JSON.stringify(task.config ?? {})) as SupplierAutomationConfig
    automationConfigDialogDraft.value = draft
    automationConfigDialogBaseline.value = JSON.stringify(draft)
    await Promise.all([accountsPromise, groupsPromise])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载任务配置失败'))
    automationConfigDialogKind.value = ''
  }
}

function closeAutomationConfigDialog() {
  automationConfigDialogKind.value = ''
  automationConfigDialogDraft.value = null
}

/** 「完成」= 保存：草稿没变就只关闭，变了才整份回写（更新接口是覆盖式的）。 */
async function saveAutomationConfigDialog() {
  if (automationConfigDialogSaving.value) return
  const kind = automationConfigDialogKind.value
  const draft = automationConfigDialogDraft.value
  if (!kind || !draft) return
  if (JSON.stringify(draft) === automationConfigDialogBaseline.value) {
    closeAutomationConfigDialog()
    return
  }
  automationConfigDialogSaving.value = true
  try {
    const taskCode = AUTOMATION_CONFIG_DIALOG_TASK_CODES[kind]
    // 覆盖式更新：必须拿整份任务回写，只送 config 会把 cron / enabled 一起抹掉。
    const tasks = await listAutomationTasks()
    const task = tasks.find(item => item.task_code === taskCode)
    if (!task) {
      appStore.showError('没有找到对应的自动化任务，无法保存')
      return
    }
    await updateSupplierAutomationTask(taskCode, { ...task, config: draft })
    appStore.showSuccess('配置已保存')
    await loadAutomationTaskHints()
    closeAutomationConfigDialog()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存配置失败'))
  } finally {
    automationConfigDialogSaving.value = false
  }
}

let guardFreshnessTimer: number | undefined

const guardCheckStaleMinutes = computed(() => {
  if (!guardCronIntervalSeconds.value) return GUARD_CHECK_STALE_FALLBACK_MINUTES
  return Math.max(1, Math.ceil(guardCronIntervalSeconds.value * GUARD_CHECK_STALE_CRON_MULTIPLIER / 60))
})

const cnyFormatter = new Intl.NumberFormat('zh-CN', {
  style: 'currency',
  currency: 'CNY',
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

// 弹窗里的供应商筛选仍用全量列表：它不受列表页「供应商状态」筛选影响。
const providerOptions = computed<SelectOption[]>(() => [
  { value: 0, label: '全部供应商' },
  ...providers.value.map(provider => ({ value: provider.id, label: provider.name })),
])

// 顶部供应商下拉跟随「供应商状态」：默认只看已启用时，已关闭供应商不该出现，
// 否则选中后会被相邻的状态筛选整页过滤掉，看起来像该供应商没有账号。
// 要单独查某个已关闭供应商，先把状态切到「已关闭供应商」或「全部供应商状态」。
const providerFilterOptions = computed<SelectOption[]>(() => [
  { value: 0, label: '全部供应商' },
  ...providers.value
    .filter(provider => providerMatchesStatusFilter(provider, providerStatusFilter.value))
    .map(provider => ({ value: provider.id, label: provider.name })),
])

function providerMatchesStatusFilter(provider: SupplierProvider, filter: string): boolean {
  if (filter === 'all') return true
  return filter === 'enabled' ? provider.enabled !== false : provider.enabled === false
}

const providerStatusFilterOptions: SelectOption[] = [
  { value: 'all', label: '全部供应商状态' },
  { value: 'enabled', label: '已启用供应商' },
  { value: 'disabled', label: '已关闭供应商' },
]
const localGroupOptions = computed<SelectOption[]>(() => [
  { value: 0, label: '全部本地分组' },
  ...localGroups.value
    .filter(group => !platformFilter.value || group.platform === platformFilter.value)
    .map(group => ({
      value: group.id,
      label: `${group.name} #${group.id}`,
    })),
])
const accountQuickFilterOptions = computed<AccountQuickFilterOption[]>(() => [
  { key: 'all', label: '全部', count: accountSourceItems.value.length },
  {
    key: 'unmatched',
    label: '未匹配本地账号',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'unmatched')).length,
  },
  {
    key: 'bound',
    label: '已绑定分组',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'bound')).length,
  },
  {
    key: 'unbound',
    label: '未绑定分组',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'unbound')).length,
  },
  {
    key: 'schedulable',
    label: '可参与调度',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'schedulable')).length,
  },
  {
    key: 'paused',
    label: '暂停调度',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'paused')).length,
  },
  {
    key: 'failed',
    label: '测试失败',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'failed')).length,
  },
  {
    key: 'group_deleted',
    label: '上游分组已删除',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'group_deleted')).length,
  },
  {
    key: 'upstream_deleted',
    label: '上游密钥已删除',
    count: accountSourceItems.value.filter(account => accountMatchesQuickFilter(account, 'upstream_deleted')).length,
  },
])
const supplierIDs = computed(() => [...new Set([
  ...providers.value.map(provider => provider.id),
  ...accountSourceItems.value.map(account => account.provider_id),
])].sort((left, right) => left - right))
const activeFilterOptions: SelectOption[] = [
  { value: 'true', label: '仅有效' },
  { value: '', label: '全部有效性' },
  { value: 'false', label: '已失效' },
]
const upstreamStatusFilterOptions: SelectOption[] = [
  { value: '', label: '全部上游状态' },
  { value: 'active', label: '正常' },
  { value: 'disabled', label: '停用' },
  { value: 'expired', label: '已过期' },
  { value: 'quota_exhausted', label: '额度耗尽' },
  { value: 'unknown', label: '未知' },
  { value: 'deleted', label: '已删除' },
]
const platformOptions = computed<SelectOption[]>(() => buildPlatformOptions(customPlatforms.value))
const platformFilterOptions = computed<SelectOption[]>(() => [
  { value: '', label: '全部平台' },
  ...platformOptions.value,
])
const businessPlatformOptions = computed<SelectOption[]>(() => [
  { value: '', label: '业务平台跟随接入平台' },
  ...platformOptions.value,
])
const pageSizeOptions: SelectOption[] = [
  { value: 20, label: '20' },
  { value: 50, label: '50' },
  { value: 100, label: '100' },
]
const batchTestConcurrencyOptions: SelectOption[] = [
  { value: 1, label: '1 个' },
  { value: 3, label: '3 个' },
  { value: 5, label: '5 个' },
  { value: 8, label: '8 个' },
]
const batchTestTimeoutOptions: SelectOption[] = [
  { value: 30, label: '30 秒' },
  { value: 60, label: '60 秒' },
  { value: 90, label: '90 秒' },
  { value: 120, label: '120 秒' },
]
const SUPPLIER_ACCOUNT_FILTER_PAGE_SIZE = 200
const SUPPLIER_BATCH_TEST_PAGE_SIZE = 200
const MAX_SUPPLIER_BATCH_TEST_ACCOUNTS = 200
const SUPPLIER_BATCH_TEST_POLL_INTERVAL_MS = 1000
const SUPPLIER_BATCH_TEST_TOTAL_TIMEOUT_SECONDS = 600
const SUPPLIER_TONES = [
  { chip: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300', dot: 'bg-sky-500' },
  { chip: 'border-orange-500/30 bg-orange-500/10 text-orange-700 dark:text-orange-300', dot: 'bg-orange-500' },
  { chip: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300', dot: 'bg-emerald-500' },
  { chip: 'border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300', dot: 'bg-violet-500' },
  { chip: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300', dot: 'bg-rose-500' },
  { chip: 'border-cyan-500/30 bg-cyan-500/10 text-cyan-700 dark:text-cyan-300', dot: 'bg-cyan-500' },
  { chip: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300', dot: 'bg-amber-500' },
  { chip: 'border-indigo-500/30 bg-indigo-500/10 text-indigo-700 dark:text-indigo-300', dot: 'bg-indigo-500' },
  { chip: 'border-lime-500/30 bg-lime-500/10 text-lime-700 dark:text-lime-300', dot: 'bg-lime-500' },
  { chip: 'border-fuchsia-500/30 bg-fuchsia-500/10 text-fuchsia-700 dark:text-fuchsia-300', dot: 'bg-fuchsia-500' },
  { chip: 'border-teal-500/30 bg-teal-500/10 text-teal-700 dark:text-teal-300', dot: 'bg-teal-500' },
  { chip: 'border-red-500/30 bg-red-500/10 text-red-700 dark:text-red-300', dot: 'bg-red-500' },
]
const batchTestPlatformSummaries = computed<SupplierBatchTestPlatformSummary[]>(() => {
  const summaries = new Map<string, SupplierBatchTestPlatformSummary>()
  for (const target of batchTestTargets.value) {
    const platform = target.platform || 'unknown'
    const current = summaries.get(platform)
    if (current) {
      current.count += 1
      continue
    }
    summaries.set(platform, {
      platform,
      count: 1,
      representativeAccountID: target.accountID,
    })
  }
  return [...summaries.values()].sort((left, right) => left.platform.localeCompare(right.platform))
})

// 逗号分隔的输入 → 模型数组。去空白、丢空项、保序去重，
// 与后端 normalizeSupplierProviderModelFilters 同口径（模型名大小写敏感，不折叠）。
const modelFilterModels = computed<string[]>(() => {
  const seen = new Set<string>()
  const models: string[] = []
  for (const part of modelFilter.value.split(',')) {
    const model = part.trim()
    if (!model || seen.has(model)) continue
    seen.add(model)
    models.push(model)
  }
  return models
})

function buildSupplierFilterSummary(snapshot: Omit<SupplierAccountFilterSnapshot, 'summary'>): string {
  const provider = snapshot.providerID
    ? providers.value.find(item => item.id === snapshot.providerID)?.name || `供应商 #${snapshot.providerID}`
    : '全部供应商'
  const group = snapshot.groupID
    ? localGroups.value.find(item => item.id === snapshot.groupID)?.name || `本地分组 #${snapshot.groupID}`
    : '全部本地分组'
  const platform = snapshot.platform ? platformLabel(snapshot.platform) : '全部平台'
  const models = snapshot.models.length > 0 ? `模型：${snapshot.models.join('、')}` : '全部模型'
  const active = snapshot.active === undefined
    ? '全部有效性'
    : activeFilterOptions.find(option => option.value === String(snapshot.active))?.label || '全部有效性'
  const status = snapshot.status
    ? upstreamStatusFilterOptions.find(option => option.value === snapshot.status)?.label || snapshot.status
    : '全部上游状态'
  const keyword = snapshot.search?.trim() || ''
  const quickFilter = accountQuickFilterOptions.value.find(option => option.key === snapshot.quickFilter)?.label || '全部'
  return [
    provider,
    group,
    platform,
    models,
    active,
    status,
    `快捷过滤：${quickFilter}`,
    keyword ? `关键词：${keyword}` : '无搜索关键词',
  ].join(' · ')
}

function createSupplierAccountFilterSnapshot(): SupplierAccountFilterSnapshot {
  const snapshot = {
    providerID: providerID.value || 0,
    groupID: groupID.value || 0,
    platform: platformFilter.value || '',
    models: modelFilterModels.value,
    active: activeFilter.value === '' ? undefined : activeFilter.value === 'true',
    status: upstreamStatusFilter.value || undefined,
    search: search.value.trim() || undefined,
    quickFilter: accountQuickFilter.value,
  }
  return {
    ...snapshot,
    summary: buildSupplierFilterSummary(snapshot),
  }
}

const batchTestResultItems = computed<BatchAccountTestItem[]>(() => (batchTestResult.value?.results || [])
  .map((item, index) => ({ item, index }))
  .sort((left, right) => {
    const priorityDifference = batchTestResultPriority(left.item) - batchTestResultPriority(right.item)
    return priorityDifference || left.index - right.index
  })
  .map(entry => entry.item))

const batchTestResultCounts = computed(() => {
  const resultItems = batchTestResultItems.value
  return {
    all: resultItems.length,
    failed: resultItems.filter(batchTestIsFailed).length,
    failedSchedulable: resultItems.filter(batchTestIsFailedSchedulable).length,
    failedUnschedulable: resultItems.filter(batchTestIsFailedUnschedulable).length,
    success: resultItems.filter(item => item.status === 'success').length,
    successUnschedulable: resultItems.filter(batchTestIsSuccessUnschedulable).length,
    successUpstreamDisabled: resultItems.filter(batchTestIsSuccessUpstreamDisabled).length,
    skipped: resultItems.filter(batchTestIsSkipped).length,
  }
})

const batchTestResultFilterOptions = computed(() => {
  const counts = batchTestResultCounts.value
  return [
    { key: 'all' as const, label: '全部', count: counts.all },
    { key: 'failed' as const, label: '失败', count: counts.failed },
    { key: 'failed_schedulable' as const, label: '失败且调度打开', count: counts.failedSchedulable },
    { key: 'failed_unschedulable' as const, label: '失败且调度关闭', count: counts.failedUnschedulable },
    { key: 'success' as const, label: '成功', count: counts.success },
    { key: 'success_unschedulable' as const, label: '成功且调度关闭', count: counts.successUnschedulable },
    { key: 'success_upstream_disabled' as const, label: '成功且上游禁用', count: counts.successUpstreamDisabled },
    { key: 'skipped' as const, label: '跳过', count: counts.skipped },
  ]
})

const filteredBatchTestResultItems = computed<BatchAccountTestItem[]>(() => {
  const resultItems = batchTestResultItems.value
  if (batchTestResultFilter.value === 'failed') return resultItems.filter(batchTestIsFailed)
  if (batchTestResultFilter.value === 'failed_schedulable') return resultItems.filter(batchTestIsFailedSchedulable)
  if (batchTestResultFilter.value === 'failed_unschedulable') return resultItems.filter(batchTestIsFailedUnschedulable)
  if (batchTestResultFilter.value === 'success') return resultItems.filter(item => item.status === 'success')
  if (batchTestResultFilter.value === 'success_unschedulable') return resultItems.filter(batchTestIsSuccessUnschedulable)
  if (batchTestResultFilter.value === 'success_upstream_disabled') return resultItems.filter(batchTestIsSuccessUpstreamDisabled)
  if (batchTestResultFilter.value === 'skipped') return resultItems.filter(batchTestIsSkipped)
  return resultItems
})

const batchTestCanCancel = computed(() => {
  const status = batchTestResult.value?.status
  return status === 'queued' || status === 'running'
})

const batchTestProgressDescription = computed(() => {
  const job = batchTestResult.value
  if (!job) return '正在创建批量测试任务…'
  return `已完成 ${job.completed} / ${job.total}，成功 ${job.success}，失败 ${job.failed}`
})

const accountColumns: Column[] = [
  { key: 'provider_name', label: '供应商', sortable: true, class: 'min-w-[190px]' },
  { key: 'upstream_account_key', label: '上游账号', sortable: true, class: 'min-w-[260px]' },
  // 合并列仍可点表头排序，排序字段取这两个 key：上游状态 / 倍率按倍率排，
  // 优先级 / 调度按优先级排。状态与调度是枚举/布尔，排序价值低，只作展示。
  { key: 'rate_multiplier', label: '上游状态 / 倍率', sortable: true, class: 'min-w-[116px]' },
  { key: 'local_account_name', label: '本地账号', sortable: true, class: 'min-w-[190px]' },
  // 成本列不做排序：上游值是列表返回时实时补的，服务端没有对应排序字段。
  { key: 'upstream_cost', label: '成本对比（上游 / 本地 / 收益）', class: 'min-w-[132px]' },
  { key: 'local_account_priority', label: '优先级 / 调度', sortable: true, class: 'min-w-[104px]' },
  { key: 'group_name', label: '账号绑定的分组', class: 'min-w-[260px]' },
  { key: 'local_account_status', label: '本地账号状态', sortable: true, class: 'min-w-[136px]' },
  { key: 'local_account_last_test_status', label: '测试结果', sortable: true, class: 'min-w-[120px]' },
  { key: 'local_account_last_tested_at', label: '上次测试时间', sortable: true, class: 'min-w-[210px]' },
  { key: 'actions', label: '操作', class: 'min-w-[300px]' },
]

// 手机排序与桌面表头使用同一份可排序列，避免字段增加后两边口径不同。
const mobileSortOptions = [
  { value: '', label: '默认排序' },
  ...accountColumns.filter(column => column.sortable).map(column => ({ value: column.key, label: column.label })),
]

function handleMobileSortKeyChange(value: string | number | boolean | null) {
  const key = String(value ?? '')
  if (key && !mobileSortOptions.some(option => option.value === key)) return
  if (key === sortBy.value) return
  handleAccountSort(key, sortOrder.value)
}

// 回到顶部悬浮按钮
// 滚动发生在 window：DataTable 的 .table-wrapper 虽然写了 overflow-y: auto，
// 但它的高度是 auto（.sp-account-table-shell 只设了 min-height），内容不会纵向溢出，
// 所以表格只是把页面撑高，真正的滚动条在 window 上。
const SCROLL_TOP_VISIBLE_OFFSET = 320
const SCROLL_TOP_RING_RADIUS = 20
// 圆环周长用于把滚动进度映射成 stroke-dashoffset，与模板里的 r=20 保持一致
const SCROLL_TOP_RING_CIRCUMFERENCE = 2 * Math.PI * SCROLL_TOP_RING_RADIUS

const showScrollTop = ref(false)
const scrollProgress = ref(0)
const scrollTopRingCircumference = SCROLL_TOP_RING_CIRCUMFERENCE
const scrollTopRingOffset = computed(
  () => SCROLL_TOP_RING_CIRCUMFERENCE * (1 - scrollProgress.value)
)

function handleWindowScroll() {
  closeRemarkHoverImmediate()
  const scrolled = window.scrollY || document.documentElement.scrollTop || 0
  showScrollTop.value = scrolled > SCROLL_TOP_VISIBLE_OFFSET
  const scrollable = document.documentElement.scrollHeight - window.innerHeight
  scrollProgress.value = scrollable > 0 ? Math.min(1, Math.max(0, scrolled / scrollable)) : 0
}

function scrollToTop() {
  // 尊重系统「减少动态效果」设置：该设置下平滑滚动会让前庭敏感用户不适
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  window.scrollTo({ top: 0, behavior: reduceMotion ? 'auto' : 'smooth' })
}

onMounted(async () => {
  applyFilterControlLabels()
  window.addEventListener('scroll', handleWindowScroll, { passive: true })
  window.addEventListener('scroll', closeRemarkHoverImmediate, true)
  window.addEventListener('resize', closeRemarkHoverImmediate)
  document.addEventListener('pointerdown', handleToolbarMorePointerDown)
  window.addEventListener('keydown', handleToolbarMoreKeydown)
  handleWindowScroll()
  guardFreshnessTimer = window.setInterval(() => {
    guardFreshnessNow.value = Date.now()
  }, 30000)
  // 用 finally 而不是紧随其后的一句赋值：分组接口失败时也要恢复筛选监听，否则之后所有筛选都不生效。
  await Promise.all([ensureCustomPlatformLabels(), loadCustomPlatforms(), loadProviders(), loadLocalGroups(), loadAccountRateGuardPendingCount(), loadAutomationTaskHints(), loadCostAlertThresholds()]).finally(() => {
    accountFiltersInitialized = true
  })
  await loadAccounts()
})

onBeforeUnmount(() => {
  window.clearTimeout(searchTimer)
  window.clearTimeout(modelFilterTimer)
  window.clearTimeout(bindByGroupSearchTimer)
  window.clearInterval(guardFreshnessTimer)
  window.removeEventListener('scroll', handleWindowScroll)
  window.removeEventListener('scroll', closeRemarkHoverImmediate, true)
  window.removeEventListener('resize', closeRemarkHoverImmediate)
  closeRemarkHoverImmediate()
  document.removeEventListener('pointerdown', handleToolbarMorePointerDown)
  window.removeEventListener('keydown', handleToolbarMoreKeydown)
  batchTestPollToken += 1
  clearBatchTestPollTimer()
  syncModelsPollToken += 1
  clearSyncModelsPollTimer()
})

// 平台 / 供应商筛选变化时重新拉候选账号；已勾选的账号不在新结果里也保留，用户切回来还能看到选择。
watch([bindByGroupPlatformFilter, bindByGroupProviderFilter], () => {
  void loadBindableLocalAccounts()
})

// 首屏的默认筛选值由初始化流程写入（见 loadLocalGroups），那一次变化不该再触发一轮重复加载：
// 两次并发 loadAccounts 会让 loading 提前结束、列表短暂显示不全。
let accountFiltersInitialized = false

watch([providerID, providerStatusFilter, groupID, activeFilter, upstreamStatusFilter], () => {
  if (!accountFiltersInitialized) return
  // 状态筛选变化后，已选供应商可能不再属于当前状态（如已关闭被切到默认的已启用）。
  // 先清空供应商选择，交给 providerID 的这一次变化去拉数据，避免保留一个看不见的筛选条件。
  if (
    providerID.value !== 0
    && !providerFilterOptions.value.some(option => option.value === providerID.value)
  ) {
    providerID.value = 0
    return
  }
  resetPageAndLoad()
})

watch(platformFilter, platform => {
  if (!accountFiltersInitialized) return
  if (groupID.value && platform) {
    const selectedGroup = localGroups.value.find(group => group.id === groupID.value)
    if (selectedGroup?.platform !== platform) {
      groupID.value = 0
      return
    }
  }
  resetPageAndLoad()
})

watch(search, () => {
  window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(resetPageAndLoad, 350)
})

// 模型是自由文本输入，和搜索一样走防抖：逐字符发请求既浪费也会让列表闪烁。
watch(modelFilter, () => {
  window.clearTimeout(modelFilterTimer)
  modelFilterTimer = window.setTimeout(resetPageAndLoad, 350)
})

async function loadProviders() {
  const result = await supplierProvidersAPI.list({ page: 1, page_size: 200 })
  providers.value = result.items
}

async function loadLocalGroups() {
  localGroups.value = await adminAPI.groups.getAll()
  platformFilter.value = defaultPlatformFilter()
}

// 首屏默认按 OpenAI 平台过滤。按平台 code 认而不是按分组名 —— 分组名随时会改、openai 分组也可能有多个，
// 落到单个分组会随接口返回顺序漂移到用户没预期的分组上；平台过滤才能稳定筛出「全部 OpenAI 账号」。
// 名字匹配只作兜底（平台字段缺失或走自定义平台时的旧数据）。认不出来就保持「全部平台」，
// 不能把不确定的实例默认过滤成空列表，否则用户会以为账号凭空变少了。
function defaultPlatformFilter(): string {
  const groups = localGroups.value
  const hasOpenAIGroup = groups.some(group => group.platform === 'openai')
    || groups.some(group => group.name.trim().toLowerCase() === 'openai')
  return hasOpenAIGroup ? 'openai' : ''
}

async function loadCustomPlatforms() {
  customPlatforms.value = await customPlatformsAPI.list(true)
}

function accountMatchesQuickFilter(
  account: SupplierProviderAccount,
  filter: AccountQuickFilterKey
): boolean {
  if (filter === 'all') return true
  if (filter === 'unmatched') return account.local_account_match_status === 'unmatched'
  if (filter === 'bound') return account.binding_groups.length > 0
  if (filter === 'unbound') return account.binding_groups.length === 0
  if (filter === 'failed') return account.local_account_last_test_status === 'failed'
  if (filter === 'group_deleted') {
    return account.group_status === 'inactive' || account.group_status === 'missing'
  }
  if (filter === 'upstream_deleted') {
    return account.status === 'deleted'
  }
  if (account.local_account_match_status !== 'matched') return false
  if (filter === 'schedulable') return account.local_account_schedulable === true
  return account.local_account_schedulable === false
}

function accountMatchesProviderStatusFilter(
  account: SupplierProviderAccount,
  filter: string,
): boolean {
  if (filter === 'all') return true
  const provider = providers.value.find(item => item.id === account.provider_id)
  // 供应商列表里找不到的账号按已启用处理，与筛选选项的兜底口径一致。
  if (!provider) return filter === 'enabled'
  return providerMatchesStatusFilter(provider, filter)
}

// 当前筛选下真正展示的账号集合：与表格分页共用同一份过滤结果，
// 汇总、快捷筛选计数和分页才不会出现「总数包含被筛掉的行」的口径错位。
const filteredAccounts = computed(() => accountSourceItems.value.filter(account => (
  accountMatchesProviderStatusFilter(account, providerStatusFilter.value)
  && accountMatchesQuickFilter(account, accountQuickFilter.value)
)))

function applyAccountQuickFilterPage() {
  const filtered = filteredAccounts.value
  total.value = filtered.length
  const lastPage = Math.max(1, Math.ceil(total.value / pageSize.value))
  if (page.value > lastPage) page.value = lastPage
  const start = (page.value - 1) * pageSize.value
  items.value = filtered.slice(start, start + pageSize.value)
}

function selectAccountQuickFilter(filter: AccountQuickFilterKey) {
  if (accountQuickFilter.value === filter) return
  accountQuickFilter.value = filter
  page.value = 1
  // 「未匹配」筛的是本地账号匹配状态，而「本地分组 / 平台 / 模型」这三个服务端筛选同样建立在
  // 「已匹配到本地账号」之上 —— 断链的行压根不会被返回，chip 就永远筛不出东西。
  // 所以选中它时先把这三个筛选清掉，重新拉取交给它们各自的 watcher。
  if (
    filter === 'unmatched'
    && (groupID.value !== 0 || platformFilter.value !== '' || modelFilter.value !== '')
  ) {
    groupID.value = 0
    platformFilter.value = ''
    modelFilter.value = ''
    return
  }
  applyAccountQuickFilterPage()
}

async function loadAccounts() {
  loading.value = true
  error.value = ''
  try {
    const loadedAccounts: SupplierProviderAccount[] = []
    let nextPage = 1

    while (true) {
      const result = await listSupplierAccounts({
        provider_id: providerID.value || undefined,
        group_id: groupID.value || undefined,
        platform: platformFilter.value || undefined,
        models: modelFilterModels.value.length > 0 ? modelFilterModels.value : undefined,
        active: activeFilter.value === '' ? undefined : activeFilter.value === 'true',
        status: upstreamStatusFilter.value || undefined,
        search: search.value.trim() || undefined,
        sort_by: sortBy.value || undefined,
        sort_order: sortBy.value ? sortOrder.value : undefined,
        page: nextPage,
        page_size: SUPPLIER_ACCOUNT_FILTER_PAGE_SIZE,
      })
      loadedAccounts.push(...result.items)
      if (loadedAccounts.length >= result.total || result.items.length === 0) break
      nextPage += 1
    }

    accountSourceItems.value = loadedAccounts
    applyAccountQuickFilterPage()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载账号数据失败'
  } finally {
    loading.value = false
  }
}

async function loadFilteredTestAccounts(snapshot: SupplierAccountFilterSnapshot): Promise<SupplierProviderAccount[]> {
  const filteredAccounts: SupplierProviderAccount[] = []
  let nextPage = 1

  while (true) {
    const result = await listSupplierAccounts({
      provider_id: snapshot.providerID || undefined,
      group_id: snapshot.groupID || undefined,
      platform: snapshot.platform || undefined,
      models: snapshot.models.length > 0 ? snapshot.models : undefined,
      active: snapshot.active,
      status: snapshot.status,
      search: snapshot.search,
      page: nextPage,
      page_size: SUPPLIER_BATCH_TEST_PAGE_SIZE,
    })
    filteredAccounts.push(...result.items)
    if (filteredAccounts.length >= result.total || result.items.length === 0) break
    nextPage += 1
  }

  return filteredAccounts.filter(account => accountMatchesQuickFilter(account, snapshot.quickFilter))
}

function handleSupplierBatchTestButton() {
  if (batchTesting.value) {
    showBatchTestResultDialog.value = true
    return
  }
  void openSupplierBatchTestDialog(createSupplierAccountFilterSnapshot())
}

async function openSupplierBatchTestDialog(snapshot: SupplierAccountFilterSnapshot) {
  if (batchTestPreparing.value || batchTesting.value) return
  batchTestPreparing.value = true
  try {
    const filteredAccounts = await loadFilteredTestAccounts(snapshot)
    const uniqueTargets = new Map<number, SupplierBatchTestTarget>()
    for (const account of filteredAccounts) {
      if (account.local_account_match_status !== 'matched') continue
      const localAccountID = Number(account.local_account_id)
      if (!Number.isInteger(localAccountID) || localAccountID <= 0 || uniqueTargets.has(localAccountID)) continue
      uniqueTargets.set(localAccountID, {
        accountID: localAccountID,
        accountName: account.local_account_name || account.name || `账号 #${localAccountID}`,
        platform: effectivePlatform(account),
        schedulable: account.local_account_schedulable === true,
        providerEnabled: providers.value.find(provider => provider.id === account.provider_id)?.enabled !== false,
      })
    }

    const targets = [...uniqueTargets.values()]
    if (targets.length === 0) {
      appStore.showWarning('当前筛选条件下没有唯一匹配的本地账号可测试')
      return
    }
    if (targets.length > MAX_SUPPLIER_BATCH_TEST_ACCOUNTS) {
      appStore.showWarning(`当前筛选匹配账号超过 ${MAX_SUPPLIER_BATCH_TEST_ACCOUNTS} 个，请缩小筛选范围后重试`)
      return
    }

    batchTestTargets.value = targets
    batchTestModelByPlatform.value = {}
    batchTestModelOptionsByPlatform.value = {}
    batchTestModelLoadingByPlatform.value = {}
    batchTestResult.value = null
    batchTestResultFilter.value = 'all'
    batchTestFilterSummary.value = snapshot.summary
    showBatchTestConfigDialog.value = true
    await loadSupplierBatchTestModels()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载当前筛选账号失败'))
  } finally {
    batchTestPreparing.value = false
  }
}

async function loadSupplierBatchTestModels() {
  await Promise.all(batchTestPlatformSummaries.value.map(async summary => {
    batchTestModelByPlatform.value = {
      ...batchTestModelByPlatform.value,
      [summary.platform]: '',
    }
    if (summary.platform === 'unknown') return

    batchTestModelLoadingByPlatform.value = {
      ...batchTestModelLoadingByPlatform.value,
      [summary.platform]: true,
    }
    try {
      const models = await adminAPI.accounts.getAvailableModels(summary.representativeAccountID)
      batchTestModelOptionsByPlatform.value = {
        ...batchTestModelOptionsByPlatform.value,
        [summary.platform]: models,
      }
    } catch {
      batchTestModelOptionsByPlatform.value = {
        ...batchTestModelOptionsByPlatform.value,
        [summary.platform]: [],
      }
    } finally {
      batchTestModelLoadingByPlatform.value = {
        ...batchTestModelLoadingByPlatform.value,
        [summary.platform]: false,
      }
    }
  }))
}

function batchTestModelSelectOptions(platform: string): SelectOption[] {
  const loadingModels = batchTestModelLoadingByPlatform.value[platform]
  const models = batchTestModelOptionsByPlatform.value[platform] || []
  return [
    { value: '', label: loadingModels ? '加载模型中…' : '自动选择默认模型' },
    ...models.map(model => ({
      value: model.id,
      label: model.display_name || model.id,
    })),
  ]
}

function selectedBatchTestModelsByPlatform(): Record<string, string> {
  const result: Record<string, string> = {}
  for (const summary of batchTestPlatformSummaries.value) {
    const modelID = batchTestModelByPlatform.value[summary.platform]?.trim()
    if (modelID) result[summary.platform] = modelID
  }
  return result
}

// 将业务平台选中的模型展开到每个账号，避免本地账号原始 platform 与业务平台不一致时模型丢失。
function selectedBatchTestModelsByAccount(): Record<number, string> {
  const modelsByPlatform = selectedBatchTestModelsByPlatform()
  const result: Record<number, string> = {}
  for (const target of batchTestTargets.value) {
    const modelID = modelsByPlatform[target.platform]?.trim()
    if (modelID) result[target.accountID] = modelID
  }
  return result
}

async function startSupplierBatchTest() {
  if (batchTesting.value || batchTestTargets.value.length === 0) return
  batchTesting.value = true
  batchTestCancelling.value = false
  batchTestResult.value = null
  batchTestResultFilter.value = 'all'
  showBatchTestConfigDialog.value = false
  showBatchTestResultDialog.value = true
  clearBatchTestPollTimer()
  const pollToken = ++batchTestPollToken

  try {
    const modelIDsByPlatform = selectedBatchTestModelsByPlatform()
    const modelIDsByAccount = selectedBatchTestModelsByAccount()
    const job = await startSupplierAccountBatchTest({
      account_ids: batchTestTargets.value.map(target => target.accountID),
      ...(Object.keys(modelIDsByPlatform).length ? { model_ids_by_platform: modelIDsByPlatform } : {}),
      ...(Object.keys(modelIDsByAccount).length ? { model_ids_by_account: modelIDsByAccount } : {}),
      concurrency: batchTestConcurrency.value,
      timeout_per_account_seconds: batchTestTimeoutSeconds.value,
      timeout_seconds: SUPPLIER_BATCH_TEST_TOTAL_TIMEOUT_SECONDS,
    })
    batchTestResult.value = job
    showBatchTestResultDialog.value = true
    if (isSupplierBatchTestTerminal(job.status)) {
      await finishSupplierBatchTest(job, pollToken)
    } else {
      scheduleSupplierBatchTestPoll(job.job_id, pollToken)
    }
  } catch (err) {
    batchTesting.value = false
    showBatchTestResultDialog.value = false
    appStore.showError(extractApiErrorMessage(err, '启动供应商账号批量测试失败'))
  }
}

function scheduleSupplierBatchTestPoll(jobID: string, pollToken: number) {
  clearBatchTestPollTimer()
  batchTestPollTimer = setTimeout(async () => {
    if (pollToken !== batchTestPollToken) return
    try {
      const job = await getSupplierAccountBatchTestJob(jobID)
      if (pollToken !== batchTestPollToken) return
      batchTestResult.value = job
      if (isSupplierBatchTestTerminal(job.status)) {
        await finishSupplierBatchTest(job, pollToken)
      } else {
        scheduleSupplierBatchTestPoll(jobID, pollToken)
      }
    } catch (err) {
      if (pollToken !== batchTestPollToken) return
      batchTesting.value = false
      clearBatchTestPollTimer()
      appStore.showError(extractApiErrorMessage(err, '查询供应商账号批量测试进度失败'))
    }
  }, SUPPLIER_BATCH_TEST_POLL_INTERVAL_MS)
}

async function cancelSupplierBatchTest() {
  const jobID = batchTestResult.value?.job_id
  if (!jobID || !batchTestCanCancel.value || batchTestCancelling.value) return
  batchTestCancelling.value = true
  try {
    const job = await cancelSupplierAccountBatchTestJob(jobID)
    batchTestResult.value = job
    if (isSupplierBatchTestTerminal(job.status)) {
      await finishSupplierBatchTest(job, batchTestPollToken)
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '取消供应商账号批量测试失败'))
  } finally {
    batchTestCancelling.value = false
  }
}

async function finishSupplierBatchTest(job: BatchAccountTestJob, pollToken: number) {
  if (pollToken !== batchTestPollToken) return
  clearBatchTestPollTimer()
  batchTesting.value = false
  batchTestCancelling.value = false
  batchTestResult.value = job
  await loadAccounts()

  if (job.status === 'cancelled') {
    appStore.showWarning('供应商账号批量测试已取消')
  } else if (job.status === 'failed') {
    appStore.showError(job.error_message || '供应商账号批量测试失败')
  } else if (job.failed > 0) {
    appStore.showWarning(`批量测试完成：${job.success} 个成功，${job.failed} 个失败`)
  } else {
    appStore.showSuccess(`批量测试完成：${job.success} 个账号全部成功`)
  }
}

function clearBatchTestPollTimer() {
  if (batchTestPollTimer) {
    clearTimeout(batchTestPollTimer)
    batchTestPollTimer = null
  }
}

function closeBatchTestConfigDialog() {
  if (batchTesting.value) return
  showBatchTestConfigDialog.value = false
}

function closeBatchTestResultDialog() {
  showBatchTestResultDialog.value = false
}

function isSupplierBatchTestTerminal(status: BatchAccountTestJob['status']): boolean {
  return status === 'completed' || status === 'cancelled' || status === 'failed'
}

function batchPlatformLabel(platform?: string): string {
  return !platform || platform === 'unknown' ? '未知平台' : platformLabel(platform)
}

function normalizePlatform(platform?: string): string {
  return platform?.trim().toLowerCase() || ''
}

function effectivePlatform(account: SupplierProviderAccount): string {
  return normalizePlatform(account.effective_platform)
    || normalizePlatform(account.local_account_platform)
    || normalizePlatform(account.platform)
    || 'unknown'
}

function batchTestItemStatusLabel(status: BatchAccountTestStatus): string {
  if (status === 'success') return '成功'
  if (status === 'failed') return '失败'
  if (status === 'timeout') return '超时'
  if (status === 'not_found') return '账号不存在'
  return '已取消'
}

function batchTestIsSkipped(item: BatchAccountTestItem): boolean {
  return item.status === 'cancelled'
}

function batchTestIsFailed(item: BatchAccountTestItem): boolean {
  return item.status !== 'success' && !batchTestIsSkipped(item)
}

function batchTestItemSchedulable(item: BatchAccountTestItem): boolean {
  if (typeof item.schedulable === 'boolean') return item.schedulable
  return batchTestTargets.value.find(target => target.accountID === item.account_id)?.schedulable === true
}

function batchTestIsProviderDisabled(item: BatchAccountTestItem): boolean {
  return batchTestTargets.value.find(target => target.accountID === item.account_id)?.providerEnabled === false
}

function batchTestIsFailedSchedulable(item: BatchAccountTestItem): boolean {
  return batchTestIsFailed(item) && batchTestItemSchedulable(item)
}

function batchTestIsFailedUnschedulable(item: BatchAccountTestItem): boolean {
  return batchTestIsFailed(item) && !batchTestItemSchedulable(item)
}

function batchTestIsSuccessUnschedulable(item: BatchAccountTestItem): boolean {
  return item.status === 'success' && !batchTestItemSchedulable(item) && !batchTestIsProviderDisabled(item)
}

function batchTestIsSuccessUpstreamDisabled(item: BatchAccountTestItem): boolean {
  return item.status === 'success' && batchTestIsProviderDisabled(item)
}


function batchTestResultPriority(item: BatchAccountTestItem): number {
  if (batchTestIsFailedSchedulable(item)) return 0
  if (batchTestIsFailed(item)) return 1
  if (batchTestIsSkipped(item)) return 2
  return 3
}

function batchTestItemTone(status: BatchAccountTestStatus): string {
  if (status === 'success') return 'success'
  if (status === 'cancelled') return 'neutral'
  if (status === 'timeout') return 'warning'
  return 'failed'
}

function batchTestTargetName(accountID: number): string {
  return batchTestTargets.value.find(target => target.accountID === accountID)?.accountName || `账号 #${accountID}`
}

function batchTestTargetPlatform(accountID: number): string {
  return batchTestTargets.value.find(target => target.accountID === accountID)?.platform || 'unknown'
}

async function toggleBatchTestItemSchedulable(item: BatchAccountTestItem) {
  const accountID = item.account_id
  if (!Number.isInteger(accountID) || accountID <= 0 || togglingSchedulableID.value !== null) return

  const nextSchedulable = !batchTestItemSchedulable(item)
  togglingSchedulableID.value = accountID
  try {
    const updated = await adminAPI.accounts.setSchedulable(accountID, nextSchedulable)
    const schedulable = updated?.schedulable ?? nextSchedulable
    if (batchTestResult.value) {
      batchTestResult.value = {
        ...batchTestResult.value,
        results: batchTestResult.value.results.map(resultItem => resultItem.account_id === accountID
          ? { ...resultItem, schedulable }
          : resultItem),
      }
    }
    batchTestTargets.value = batchTestTargets.value.map(target => target.accountID === accountID
      ? { ...target, schedulable }
      : target)
    accountSourceItems.value = accountSourceItems.value.map(account => account.local_account_id === accountID
      ? { ...account, local_account_schedulable: schedulable }
      : account)
    applyAccountQuickFilterPage()
    if (selected.value?.local_account_id === accountID) {
      selected.value = { ...selected.value, local_account_schedulable: schedulable }
    }
    appStore.showSuccess(schedulable ? '账号调度已打开' : '账号调度已关闭')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '修改账号调度状态失败'))
  } finally {
    togglingSchedulableID.value = null
  }
}

function resetPageAndLoad() {
  page.value = 1
  // 筛选口径变了就清空勾选：跨筛选保留勾选时，用户看到的「已选 N 个」里会混进看不见的行。
  selectedAccountKeys.value = []
  void loadAccounts()
}

function handlePageChange(nextPage: number) {
  if (nextPage === page.value) return
  page.value = nextPage
  applyAccountQuickFilterPage()
}

function handlePageSizeChange(value: string | number | boolean | null) {
  if (value === null || typeof value === 'boolean') return
  const nextPageSize = Number(value)
  if (![20, 50, 100].includes(nextPageSize) || nextPageSize === pageSize.value) return
  pageSize.value = nextPageSize
  page.value = 1
  applyAccountQuickFilterPage()
}

function openDrawer(account: SupplierProviderAccount) {
  selected.value = account
}

// 操作栏「更多」下拉。面板 Teleport 到 body，所以位置要在打开时按点击坐标算一次，
// 并夹在视口内，避免贴近窗口边缘的行把面板顶出屏幕。
const accountActionMenu = reactive<{
  open: boolean
  account: SupplierProviderAccount | null
  top: number
  left: number
}>({ open: false, account: null, top: 0, left: 0 })

// 面板脱离行插槽作用域后需要一个非空的 `account`，用只装当前行账号的数组做模板别名。
const accountActionMenuTargets = computed(() =>
  accountActionMenu.account ? [accountActionMenu.account] : []
)

function openAccountActionMenu(account: SupplierProviderAccount, event: MouseEvent) {
  const menuWidth = 200
  // 估算值只用于「贴边时上翻」，多一个菜单项就多一行高度，估小了会让底部被视口裁掉。
  // 当前最多 14 个菜单项（含删除类动作），按每行约 35px 加内边距估算。
  const menuHeight = 515
  const viewportPadding = 8
  accountActionMenu.open = true
  accountActionMenu.account = account
  accountActionMenu.top = Math.max(
    viewportPadding,
    Math.min(event.clientY, window.innerHeight - menuHeight - viewportPadding)
  )
  accountActionMenu.left = Math.max(
    viewportPadding,
    Math.min(event.clientX, window.innerWidth - menuWidth - viewportPadding)
  )
}

function closeAccountActionMenu() {
  accountActionMenu.open = false
  accountActionMenu.account = null
}

// 先收起面板再执行动作：面板里的入口会打开各种弹窗，留着面板会压在弹窗上面。
function runAccountActionMenuAction(action: (account: SupplierProviderAccount) => void) {
  const account = accountActionMenu.account
  closeAccountActionMenu()
  if (account) action(account)
}

function openHealthTrend(account: SupplierProviderAccount) {
  void router.push({
    name: 'SupplierAccountHealth',
    query: { account_id: String(account.local_account_id) },
  })
}

// 供应商胶囊在新标签打开该供应商配置的主页地址（supplier_providers.base_url）。
// 这里直接用已加载的 providers 列表取地址，和供应商管理页「主页」列的口径完全一致。
// 没配地址或列表里找不到时降级回管理页，避免胶囊变成点了没反应的死链。
function openProviderPage(account: SupplierProviderAccount) {
  const providerID = Number(account.provider_id)
  if (!Number.isInteger(providerID) || providerID <= 0) return
  const url = providers.value.find(provider => provider.id === providerID)?.base_url?.trim()
  if (url) {
    window.open(url, '_blank', 'noopener,noreferrer')
    return
  }
  void router.push({
    name: 'AdminSupplierProviders',
    query: { provider_id: String(providerID) },
  })
}

function manageableLocalAccountID(account: SupplierProviderAccount): number | null {
  if (!isMatchedLocalAccount(account)) return null
  const localAccountID = Number(account.local_account_id)
  return Number.isInteger(localAccountID) && localAccountID > 0 ? localAccountID : null
}

function canManageLocalAccount(account: SupplierProviderAccount): boolean {
  return manageableLocalAccountID(account) !== null
}

// 上游改了密钥名后，本地旧名对不上（匹配候选全部由上游「当前名」派生），行会变成未匹配。
// 后端在能唯一确定时给一个「疑似就是它」的本地账号，这里按 id 再兜一道底，两个字段必须同时有值才算数。
function suspectedLocalAccountID(account: SupplierProviderAccount): number | null {
  const suspected = Number(account.suspected_local_account_id)
  return Number.isInteger(suspected) && suspected > 0 ? suspected : null
}

function suspectedLocalAccountName(account: SupplierProviderAccount): string {
  return suspectedLocalAccountID(account) === null ? '' : (account.suspected_local_account_name || '').trim()
}

// 「快捷改名」的目标本地账号：已匹配时就是匹配到的那个；断链时用后端给的「疑似」账号。
// 两者都没有（确实没有对应的本地账号）时返回 null，此时按钮不显示。
// 目标名算不出来（缺供应商名或上游密钥名）也返回 null —— 没有目标名就没有可执行的改名。
function renameTargetLocalAccountID(account: SupplierProviderAccount): number | null {
  if (!conventionalLocalAccountName(account)) return null
  const matched = manageableLocalAccountID(account)
  return matched !== null ? matched : suspectedLocalAccountID(account)
}

function renameLocalAccountTitle(account: SupplierProviderAccount): string {
  const nextName = conventionalLocalAccountName(account)
  if (!nextName) return ''
  if (isMatchedLocalAccount(account)) return `按「供应商名称-上游密钥名称」规范改为：${nextName}`
  return `上游可能改过密钥名，本地账号「${suspectedLocalAccountName(account)}」已对不上。改名为：${nextName}`
}

function canDuplicateLocalAccount(account: SupplierProviderAccount): boolean {
  if (manageableLocalAccountID(account) === null) return false
  return ['apikey', 'upstream', 'bedrock', 'service_account'].includes(
    (account.local_account_type || '').trim().toLowerCase()
  )
}

// 本地账号名的规范写法：`供应商名称-上游密钥名称`。
// 「上游密钥名称」取 account.name（New API 的令牌名 / Sub2API 的 items[].name），
// 不是 upstream_account_key —— 那是 key/ID，拿它拼出来的名字不可读。
// 这个形状和后端自动匹配里 `providerName || '-' || upstreamName` 那一支同构
// （supplier_provider_data_repo.go 的 supplierProviderLocalAccountMatchCondition），
// 所以按规范改名后仍然匹配得上，不会把已匹配的行改散。
function conventionalLocalAccountName(account: SupplierProviderAccount): string {
  const providerName = (account.provider_name || '').trim()
  const upstreamName = (account.name || '').trim()
  if (!providerName || !upstreamName) return ''
  return `${providerName}-${upstreamName}`
}

const duplicateConfirmMessage = computed(() => {
  const account = duplicateConfirmAccount.value
  if (!account) return ''
  const accountName = account.local_account_name || account.name || account.upstream_account_key || `账号 #${account.local_account_id}`
  return `确认复制本地账号「${accountName}」？将创建暂停调度的本地副本，名称通常会追加 (Copy) 后缀。供应商上游账号页按上游账号匹配本地名，副本不会作为新的上游行出现在本页，可在账号管理中查看。`
})

const deleteSupplierAccountRecordMessage = computed(() => {
  const account = deleteSupplierAccountRecordTarget.value
  if (!account) return ''
  const accountName = account.name || account.upstream_account_key || `账号 #${account.id}`
  let reason = '当前上游账号记录'
  if (account.status === 'deleted') {
    reason = '上游账号已删除'
  } else if (account.group_status === 'missing') {
    reason = '该账号引用的上游分组已删除'
  } else if (account.group_status === 'inactive') {
    reason = '该账号引用的上游分组已失效'
  }
  return `确认删除本地保存的上游账号记录“${accountName}”？${reason}。本操作不会删除上游系统数据或本地账号，且删除后无法恢复。`
})

function requestDeleteSupplierAccountRecord(account: SupplierProviderAccount) {
  if (deletingSupplierAccountRecordID.value !== null) return

  deleteSupplierAccountRecordTarget.value = account
}

async function confirmDeleteSupplierAccountRecord() {
  const target = deleteSupplierAccountRecordTarget.value
  if (!target || deletingSupplierAccountRecordID.value !== null) return

  deletingSupplierAccountRecordID.value = target.id
  deleteSupplierAccountRecordTarget.value = null

  try {
    await deleteSupplierAccount(target.id)
    if (selected.value?.id === target.id) selected.value = null
    await loadAccounts()
    appStore.showSuccess('上游账号记录已删除')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除上游账号记录失败'))
  } finally {
    deletingSupplierAccountRecordID.value = null
  }
}

// 「删除本地和上游记录」的确认文案：必须把「不动上游系统数据」写在里面 ——
// 这个按钮名字里的「上游」指的是本地保存的上游账号快照，不是上游供应商系统里的账号，
// 不写清会让人以为它比「删除上游账号记录」多删了上游的东西。
const deleteLocalAndUpstreamMessage = computed(() => {
  const account = deleteLocalAndUpstreamTarget.value
  if (!account) return ''
  const upstreamName = account.name || account.upstream_account_key || `账号 #${account.id}`
  const localName = account.local_account_name || account.name || `#${account.local_account_id}`
  return `确认同时删除本地账号「${localName}」和它对应的上游账号记录「${upstreamName}」？将先删除本地账号，再清理本地保存的上游账号记录。本操作不会删除上游系统数据，且删除后无法恢复。`
})

function requestDeleteLocalAndUpstreamAccount(account: SupplierProviderAccount) {
  if (!canManageLocalAccount(account) || deletingLocalAndUpstreamID.value !== null) return

  deleteLocalAndUpstreamTarget.value = account
}

async function confirmDeleteLocalAndUpstream() {
  const target = deleteLocalAndUpstreamTarget.value
  const localAccountID = target ? manageableLocalAccountID(target) : null
  if (!target || localAccountID === null || deletingLocalAndUpstreamID.value !== null) return

  deletingLocalAndUpstreamID.value = target.id
  deleteLocalAndUpstreamTarget.value = null

  try {
    // 先删本地账号：它失败时记录行还在，用户能看见并重试；
    // 反过来先删记录行，一旦本地账号删除失败，残留的本地账号在列表里就没有对应行了。
    await adminAPI.accounts.delete(localAccountID)
    if (selected.value?.local_account_id === localAccountID) selected.value = null
    try {
      await deleteSupplierAccount(target.id)
      appStore.showSuccess('本地账号和上游账号记录已删除')
    } catch (err) {
      // 本地账号已经删掉了，不能整条报成失败 —— 必须说清哪一半没做完，否则用户会以为白删了。
      appStore.showError(`本地账号已删除，但上游账号记录清理失败：${extractApiErrorMessage(err, '请重新执行删除记录')}`)
    }
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除账号失败'))
  } finally {
    deletingLocalAndUpstreamID.value = null
  }
}

function requestDuplicateLocalAccount(account: SupplierProviderAccount) {
  if (!canDuplicateLocalAccount(account) || duplicatingAccountID.value !== null) return
  duplicateConfirmAccount.value = account
}

function closeDuplicateConfirm() {
  if (duplicatingAccountID.value !== null) return
  duplicateConfirmAccount.value = null
}

function closeDuplicateResult() {
  duplicateResultAccount.value = null
}

async function openDuplicatedAccountEditor() {
  const account = duplicateResultAccount.value
  if (!account) return
  duplicateResultAccount.value = null
  try {
    await loadAccountEditorOptions()
    editingAccount.value = account
    showEditAccountModal.value = true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载账号编辑信息失败'))
  }
}

function goToAccountManagement() {
  const account = duplicateResultAccount.value
  const keyword = account?.name?.trim() || ''
  duplicateResultAccount.value = null
  void router.push({
    path: '/admin/accounts',
    query: keyword ? { search: keyword } : undefined,
  })
}

async function confirmDuplicateLocalAccount() {
  const account = duplicateConfirmAccount.value
  const localAccountID = account ? manageableLocalAccountID(account) : null
  if (localAccountID === null || duplicatingAccountID.value !== null) return

  duplicatingAccountID.value = localAccountID
  try {
    const duplicate = await adminAPI.accounts.duplicate(localAccountID)
    duplicateConfirmAccount.value = null
    duplicateResultAccount.value = duplicate
    appStore.showSuccess(`账号已复制为「${duplicate.name}」，已暂停调度，请确认凭据后再启用`)
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '复制账号失败'))
  } finally {
    duplicatingAccountID.value = null
  }
}

function openBusinessPlatformDialog(account: SupplierProviderAccount) {
  if (manageableLocalAccountID(account) === null || savingBusinessPlatform.value) return
  businessPlatformAccount.value = account
  businessPlatformDraft.value = normalizePlatform(account.platform_override)
}

function closeBusinessPlatformDialog() {
  if (savingBusinessPlatform.value) return
  businessPlatformAccount.value = null
  businessPlatformDraft.value = ''
}

async function saveBusinessPlatform() {
  const account = businessPlatformAccount.value
  const localAccountID = account ? manageableLocalAccountID(account) : null
  if (localAccountID === null || savingBusinessPlatform.value) return

  const platform = normalizePlatform(businessPlatformDraft.value)
  savingBusinessPlatform.value = true
  try {
    if (platform) {
      await setSupplierLocalAccountPlatformOverride(localAccountID, platform)
    } else {
      await clearSupplierLocalAccountPlatformOverride(localAccountID)
    }
    appStore.showSuccess(platform ? '业务平台已保存' : '业务平台已恢复为跟随接入平台')
    businessPlatformAccount.value = null
    businessPlatformDraft.value = ''
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存业务平台失败'))
  } finally {
    savingBusinessPlatform.value = false
  }
}

// 备注维护：改的是上游账号行自己的 remark，与本地账号匹配状态无关。
function openAccountRemarkDialog(account: SupplierProviderAccount) {
  if (savingAccountRemark.value) return
  remarkAccount.value = account
  remarkDraft.value = account.remark || ''
}

function closeAccountRemarkDialog() {
  if (savingAccountRemark.value) return
  remarkAccount.value = null
  remarkDraft.value = ''
}

async function saveAccountRemark() {
  const account = remarkAccount.value
  if (!account || savingAccountRemark.value) return

  const remark = remarkDraft.value.trim()
  savingAccountRemark.value = true
  try {
    await updateSupplierAccountRemark(account.id, remark)
    appStore.showSuccess(remark ? '备注已保存' : '备注已清除')
    remarkAccount.value = null
    remarkDraft.value = ''
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存备注失败'))
  } finally {
    savingAccountRemark.value = false
  }
}

// 同步备注：参考本地账号编辑页的上游分组同步，但只写 notes，不碰名称、分组与倍率。
async function syncAccountRemarkFromUpstream(account: SupplierProviderAccount) {
  if (syncingRemarkAccountID.value !== null || creatingLocalAccountID.value !== null) return
  syncingRemarkAccountID.value = account.id
  try {
    const result = await syncSupplierAccountRemark(account.id)
    appStore.showSuccess(result.message || '备注已同步')
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '同步备注失败'))
  } finally {
    syncingRemarkAccountID.value = null
  }
}

// 批量同步备注：点击即弹窗并逐条调用行级同步，进度条按真实处理条数推进；
// 单条未匹配或上游无描述归入「没有备注」，单条失败不中断整批。
const remarkBatchSubmitting = ref(false)
const showRemarkBatchResultDialog = ref(false)
const remarkBatchResult = ref<SupplierAccountRemarkBatchSyncResult | null>(null)
const remarkBatchTab = ref<'synced' | 'skipped' | 'failed'>('synced')
const remarkBatchProgress = ref({ done: 0, total: 0, percent: 0, currentLabel: '' })

const remarkBatchButtonHint = computed(() => {
  if (selectedAccounts.value.length === 0) return '先在上游账号表里勾选要同步备注的账号'
  return `同步已勾选的 ${selectedAccounts.value.length} 个上游账号的备注（未匹配本地账号的会自动跳过）`
})

const remarkBatchTabs = computed(() => {
  const result = remarkBatchResult.value
  const tabs: Array<{ key: 'synced' | 'skipped' | 'failed'; label: string; count: number }> = [
    { key: 'synced', label: '已同步备注', count: result?.synced ?? 0 },
    { key: 'skipped', label: '没有备注', count: result?.skipped ?? 0 },
  ]
  if ((result?.failed ?? 0) > 0) {
    tabs.push({ key: 'failed', label: '失败', count: result?.failed ?? 0 })
  }
  return tabs
})

const remarkBatchGroups = computed(() => {
  const items = (remarkBatchResult.value?.items || []).filter(item => item.status === remarkBatchTab.value)
  const groups = new Map<number, {
    providerId: number
    providerName: string
    items: SupplierAccountRemarkBatchSyncItem[]
  }>()
  for (const item of items) {
    const account = accountSourceItems.value.find(row => row.id === item.account_id)
    const providerId = account?.provider_id ?? 0
    const providerName = account?.provider_name || '未知供应商'
    if (!groups.has(providerId)) {
      groups.set(providerId, { providerId, providerName, items: [] })
    }
    groups.get(providerId)!.items.push(item)
  }
  return [...groups.values()]
})

function closeRemarkBatchResultDialog() {
  if (remarkBatchSubmitting.value) return
  showRemarkBatchResultDialog.value = false
}

function batchRemarkAccountLabel(item: SupplierAccountRemarkBatchSyncItem): string {
  const account = accountSourceItems.value.find(row => row.id === item.account_id)
  return account ? batchBindSkipAccountLabel(account) : `上游账号 #${item.account_id}`
}

async function runBatchSyncRemark() {
  if (remarkBatchSubmitting.value || selectedAccounts.value.length === 0) return
  const uniqueIDs = [...new Set(selectedAccounts.value.map(account => account.id))].slice(0, 200)
  if (uniqueIDs.length === 0) return

  remarkBatchSubmitting.value = true
  remarkBatchResult.value = null
  remarkBatchTab.value = 'synced'
  remarkBatchProgress.value = { done: 0, total: uniqueIDs.length, percent: 0, currentLabel: '' }
  showRemarkBatchResultDialog.value = true

  const items: SupplierAccountRemarkBatchSyncItem[] = []
  try {
    for (const id of uniqueIDs) {
      const account = accountSourceItems.value.find(row => row.id === id)
      remarkBatchProgress.value.currentLabel = account ? batchBindSkipAccountLabel(account) : `上游账号 #${id}`
      try {
        items.push(await syncSupplierAccountRemark(id))
      } catch (err) {
        items.push({
          account_id: id,
          status: extractApiErrorCode(err) === 'SUPPLIER_ACCOUNT_UNMATCHED' ? 'skipped' : 'failed',
          message: extractApiErrorMessage(err, '同步备注失败'),
        })
      }
      remarkBatchProgress.value.done += 1
      remarkBatchProgress.value.percent = Math.round((remarkBatchProgress.value.done / uniqueIDs.length) * 100)
    }
    const result: SupplierAccountRemarkBatchSyncResult = {
      total: uniqueIDs.length,
      synced: items.filter(item => item.status === 'synced').length,
      skipped: items.filter(item => item.status === 'skipped').length,
      failed: items.filter(item => item.status === 'failed').length,
      items,
    }
    remarkBatchResult.value = result
    remarkBatchTab.value = result.synced > 0 ? 'synced' : result.skipped > 0 ? 'skipped' : 'failed'
    const summary = `批量同步备注完成：成功 ${result.synced} 个，没有备注 ${result.skipped} 个，失败 ${result.failed} 个`
    if (result.failed > 0) {
      appStore.showError(summary)
    } else {
      appStore.showSuccess(summary)
    }
    await loadAccounts()
  } finally {
    remarkBatchSubmitting.value = false
  }
}

// 一键创建本地账号：密钥由后端实时向上游读取，前端不接触也不展示密钥。
// platform 为空时走后端默认平台推导；传入时按指定平台创建并记到上游分组。
async function runLocalAccountCreate(account: SupplierProviderAccount, platform?: string) {
  const requestedPlatform = (platform || '').trim()
  creatingLocalAccountID.value = account.id
  try {
    const result = await createSupplierAccountLocalAccount(account.id, requestedPlatform || undefined)
    localCreatePlatformAccount.value = null
    localCreatePlatformDraft.value = ''
    localCreatePlatformRequired.value = false
    appStore.showSuccess(result.message || '本地账号已创建')
    await loadAccounts()
  } catch (err) {
    if (!requestedPlatform && extractApiErrorCode(err) === 'SUPPLIER_ACCOUNT_PLATFORM_UNRESOLVED') {
      localCreatePlatformAccount.value = account
      localCreatePlatformRequired.value = true
      return
    }
    localCreatePlatformAccount.value = null
    localCreatePlatformDraft.value = ''
    localCreatePlatformRequired.value = false
    appStore.showError(extractApiErrorMessage(err, '一键创建本地账号失败'))
  } finally {
    creatingLocalAccountID.value = null
  }
}

function createLocalAccountForUpstream(account: SupplierProviderAccount) {
  if (creatingLocalAccountID.value !== null || syncingRemarkAccountID.value !== null) return
  localCreatePlatformAccount.value = account
  localCreatePlatformDraft.value = ''
  localCreatePlatformRequired.value = false
}

function closeLocalCreatePlatformDialog() {
  if (creatingLocalAccountID.value !== null) return
  localCreatePlatformAccount.value = null
  localCreatePlatformDraft.value = ''
  localCreatePlatformRequired.value = false
}

async function confirmLocalCreateWithPlatform() {
  const account = localCreatePlatformAccount.value
  if (!account || creatingLocalAccountID.value !== null) return
  const platform = (localCreatePlatformDraft.value || '').trim()
  if (!platform && localCreatePlatformRequired.value) return
  await runLocalAccountCreate(account, platform || undefined)
}

async function openLocalAccountTest(account: SupplierProviderAccount) {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null || testingAccountID.value !== null || accountActionLoadingID.value !== null) return

  testingAccountID.value = localAccountID
  try {
    testingAccount.value = await adminAPI.accounts.getById(localAccountID)
    showAccountTestModal.value = true
  } catch (err) {
    testingAccount.value = null
    appStore.showError(extractApiErrorMessage(err, '加载测试账号失败'))
  } finally {
    testingAccountID.value = null
  }
}

function closeAccountTestModal() {
  showAccountTestModal.value = false
  testingAccount.value = null
}

async function handleAccountTestResult(payload: {
  accountId: number
  status: 'testing' | 'success' | 'failed'
}) {
  if (payload.status === 'success' || payload.status === 'failed') {
    await loadAccounts()
  }
}

async function loadAccountEditorOptions() {
  const [groups, proxies] = await Promise.all([
    adminAPI.groups.getAll(),
    adminAPI.proxies.getAll(),
  ])
  accountEditGroups.value = groups
  accountProxies.value = proxies
}

async function openCreateAccountDialog() {
  try {
    await loadAccountEditorOptions()
    showCreateAccountModal.value = true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载新增账号配置失败'))
  }
}

function closeCreateAccountDialog() {
  showCreateAccountModal.value = false
}

async function handleAccountCreated() {
  showCreateAccountModal.value = false
  await loadAccounts()
}

async function openLocalAccountEditor(account: SupplierProviderAccount) {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null || accountActionLoadingID.value !== null) return
  accountActionLoadingID.value = localAccountID
  try {
    const [localAccount] = await Promise.all([
      adminAPI.accounts.getById(localAccountID),
      loadAccountEditorOptions(),
    ])
    editingAccount.value = localAccount
    showEditAccountModal.value = true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载账号编辑信息失败'))
  } finally {
    accountActionLoadingID.value = null
  }
}

function closeLocalAccountEditor() {
  showEditAccountModal.value = false
  editingAccount.value = null
}

function handleLocalAccountUpdated(updatedAccount: Account) {
  if (editingAccount.value?.id === updatedAccount.id) {
    editingAccount.value = updatedAccount
  }
  void loadAccounts()
}

async function openAccountBindingEditor(account: SupplierProviderAccount) {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null || accountActionLoadingID.value !== null) return
  accountActionLoadingID.value = localAccountID
  try {
    const [localAccount, groups] = await Promise.all([
      adminAPI.accounts.getById(localAccountID),
      adminAPI.groups.getAll(),
    ])
    accountEditGroups.value = groups
    bindingAccount.value = localAccount
    selectedBindingGroupIDs.value = [
      ...(localAccount.group_ids || localAccount.groups?.map(group => group.id) || []),
    ]
    bindingPlatform.value = localAccount.platform
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '加载账号绑定信息失败'))
  } finally {
    accountActionLoadingID.value = null
  }
}

function closeAccountBindingEditor() {
  if (savingBindingAccountID.value !== null) return
  bindingAccount.value = null
  selectedBindingGroupIDs.value = []
  bindingPlatform.value = undefined
}

async function saveAccountBinding() {
  const account = bindingAccount.value
  if (!account || savingBindingAccountID.value !== null) return
  const bindingGroupIDs = [...selectedBindingGroupIDs.value]
  savingBindingAccountID.value = account.id
  try {
    const updated = await adminAPI.accounts.update(account.id, { group_ids: bindingGroupIDs })
    bindingAccount.value = updated
    selectedBindingGroupIDs.value = [...(updated.group_ids || bindingGroupIDs)]
    appStore.showSuccess('账号绑定已保存')
    bindingAccount.value = null
    selectedBindingGroupIDs.value = []
    bindingPlatform.value = undefined
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存账号绑定失败'))
  } finally {
    savingBindingAccountID.value = null
  }
}

// 删除本地账号的确认文案：本地账号名为空时回落到上游账号名 / 上游 key，与按钮那行显示的名字同源。
const deleteLocalAccountMessage = computed(() => {
  const account = deleteLocalAccountTarget.value
  if (!account) return ''
  const accountName = account.local_account_name || account.name || account.upstream_account_key
  return `确认删除本地账号「${accountName}」？`
})

function requestDeleteLocalAccount(account: SupplierProviderAccount) {
  if (manageableLocalAccountID(account) === null || deletingAccountID.value !== null) return
  deleteLocalAccountTarget.value = account
}

async function confirmDeleteLocalAccount() {
  const account = deleteLocalAccountTarget.value
  const localAccountID = account ? manageableLocalAccountID(account) : null
  if (!account || localAccountID === null || deletingAccountID.value !== null) return
  deleteLocalAccountTarget.value = null
  deletingAccountID.value = localAccountID
  try {
    await adminAPI.accounts.delete(localAccountID)
    if (selected.value?.local_account_id === localAccountID) selected.value = null
    appStore.showSuccess('账号已删除')
    await loadAccounts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '删除账号失败'))
  } finally {
    deletingAccountID.value = null
  }
}

function applyFilterControlLabels() {
  setFilterControlLabel(searchFilterControl.value, 'input', 'supplier-account-search-label')
  setFilterControlLabel(providerFilterControl.value, '.select-trigger', 'supplier-account-provider-label')
  setFilterControlLabel(providerStatusFilterControl.value, '.select-trigger', 'supplier-account-provider-status-label')
  setFilterControlLabel(groupFilterControl.value, '.select-trigger', 'supplier-account-group-label')
  setFilterControlLabel(platformFilterControl.value, '.select-trigger', 'supplier-account-platform-label')
  setFilterControlLabel(activeFilterControl.value, '.select-trigger', 'supplier-account-active-label')
  setFilterControlLabel(upstreamStatusFilterControl.value, '.select-trigger', 'supplier-account-upstream-status-label')
  setFilterControlLabel(modelFilterControl.value, 'input', 'supplier-account-model-label')
}

function setFilterControlLabel(container: HTMLElement | null, selector: string, labelID: string) {
  container?.querySelector<HTMLElement>(selector)?.setAttribute('aria-labelledby', labelID)
}

function isMatchedLocalAccount(account: SupplierProviderAccount): boolean {
  return account.local_account_match_status === 'matched'
}

function isProviderDisabled(account: SupplierProviderAccount): boolean {
  return providers.value.find(provider => provider.id === account.provider_id)?.enabled === false
}

function supplierTone(providerID: number) {
  const providerIndex = supplierIDs.value.indexOf(providerID)
  const toneIndex = providerIndex >= 0 ? providerIndex : Math.abs(Math.trunc(providerID || 0))
  return SUPPLIER_TONES[toneIndex % SUPPLIER_TONES.length]
}

function upstreamStatusLabel(status?: string): string {
  if (!status) return '—'
  const s = String(status).trim().toLowerCase()
  if (s === 'active' || s === '1') return '正常'
  if (s === 'disabled' || s === 'inactive' || s === '2') return '停用'
  if (s === 'expired' || s === '3') return '已过期'
  if (s === 'quota_exhausted' || s === '4') return '额度耗尽'
  if (s === 'unknown') return '未知'
  if (s === 'deleted') return '已删除'
  return displayValue(status)
}

function upstreamStatusTone(status?: string): string {
  const s = String(status ?? '').trim().toLowerCase()
  if (s === 'active' || s === '1') return 'good'
  if (s === 'disabled' || s === 'inactive' || s === '2') return 'neutral'
  if (s === 'expired' || s === '3' || s === 'quota_exhausted' || s === '4') return 'bad'
  if (s === 'deleted') return 'bad'
  return 'neutral'
}

function localAccountStatusLabel(status?: string): string {
  if (status === 'active') return '正常'
  if (status === 'inactive' || status === 'disabled') return '停用'
  if (status === 'error') return '异常'
  return displayValue(status)
}

function localAccountStatusTone(status?: string): string {
  if (status === 'active') return 'good'
  if (status === 'error') return 'bad'
  return 'neutral'
}

function canEditPriority(account: SupplierProviderAccount): boolean {
  return isMatchedLocalAccount(account)
    && Number.isInteger(account.local_account_id)
    && Number(account.local_account_id) > 0
    && typeof account.local_account_priority === 'number'
}

function startPriorityEdit(account: SupplierProviderAccount) {
  if (!canEditPriority(account)) return
  const localAccountID = Number(account.local_account_id)
  if (savingPriorityAccountID.value === localAccountID) return

  editingPriorityAccountID.value = localAccountID
  priorityDraft.value = String(account.local_account_priority)
  void nextTick(() => {
    priorityInput.value?.focus()
    priorityInput.value?.select()
  })
}

function cancelPriorityEdit() {
  editingPriorityAccountID.value = null
  priorityDraft.value = ''
}

async function savePriority(account: SupplierProviderAccount) {
  if (!canEditPriority(account)) return
  const localAccountID = Number(account.local_account_id)
  if (editingPriorityAccountID.value !== localAccountID) return
  if (savingPriorityAccountID.value === localAccountID) return

  const draft = priorityDraft.value.trim()
  const nextPriority = Number(draft)
  if (draft === '' || !Number.isInteger(nextPriority) || nextPriority < 0) {
    appStore.showError('请输入有效的整数优先级')
    return
  }
  if (nextPriority === account.local_account_priority) {
    cancelPriorityEdit()
    return
  }

  savingPriorityAccountID.value = localAccountID
  try {
    const updated = await adminAPI.accounts.update(localAccountID, { priority: nextPriority })
    const priority = typeof updated?.priority === 'number' ? updated.priority : nextPriority
    accountSourceItems.value = accountSourceItems.value.map(item => item.local_account_id === localAccountID
      ? { ...item, local_account_priority: priority }
      : item)
    applyAccountQuickFilterPage()
    if (selected.value?.local_account_id === localAccountID) {
      selected.value = { ...selected.value, local_account_priority: priority }
    }
    cancelPriorityEdit()
    appStore.showSuccess('账号优先级已保存')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '修改账号优先级失败'))
  } finally {
    savingPriorityAccountID.value = null
  }
}

function canToggleSchedulable(account: SupplierProviderAccount): boolean {
  return isMatchedLocalAccount(account)
    && Number.isInteger(account.local_account_id)
    && Number(account.local_account_id) > 0
    && typeof account.local_account_schedulable === 'boolean'
}

function schedulableToggleTitle(account: SupplierProviderAccount): string {
  return account.local_account_schedulable
    ? '当前参与调度，点击停用'
    : '当前不参与调度，点击启用'
}

async function handleToggleSchedulable(account: SupplierProviderAccount) {
  if (!canToggleSchedulable(account)) return
  const localAccountID = Number(account.local_account_id)
  if (togglingSchedulableID.value === localAccountID) return

  const nextSchedulable = !account.local_account_schedulable
  togglingSchedulableID.value = localAccountID
  try {
    const updated = await adminAPI.accounts.setSchedulable(localAccountID, nextSchedulable)
    const schedulable = updated?.schedulable ?? nextSchedulable
    accountSourceItems.value = accountSourceItems.value.map(item => item.local_account_id === localAccountID
      ? { ...item, local_account_schedulable: schedulable }
      : item)
    applyAccountQuickFilterPage()
    if (selected.value?.local_account_id === localAccountID) {
      selected.value = { ...selected.value, local_account_schedulable: schedulable }
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '修改账号调度状态失败'))
  } finally {
    togglingSchedulableID.value = null
  }
}

async function recoverLocalAccountState(account: SupplierProviderAccount) {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null || recoveringAccountID.value === localAccountID) return

  recoveringAccountID.value = localAccountID
  try {
    const updated = await adminAPI.accounts.recoverState(localAccountID)
    const status = updated?.status ?? account.local_account_status
    accountSourceItems.value = accountSourceItems.value.map(item => item.local_account_id === localAccountID
      ? { ...item, local_account_status: status }
      : item)
    applyAccountQuickFilterPage()
    if (selected.value?.local_account_id === localAccountID) {
      selected.value = { ...selected.value, local_account_status: status }
    }
    appStore.showSuccess('账号状态已恢复')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '恢复账号状态失败'))
  } finally {
    recoveringAccountID.value = null
  }
}

// 断链时本地账号名是空的（本地列不显示），确认框里退回用「疑似」账号的名字。
const renameConfirmMessage = computed(() => {
  const account = renameConfirmTarget.value
  if (!account) return ''
  const localAccountID = renameTargetLocalAccountID(account)
  const nextName = conventionalLocalAccountName(account)
  const currentName = (account.local_account_name || suspectedLocalAccountName(account)).trim()
  return `确认把本地账号「${currentName || `#${localAccountID}`}」改名为「${nextName}」？`
})

// 快捷改名：把本地账号名改成规范写法（见 conventionalLocalAccountName）。
// 只传 name —— 后端 UpdateAccount 里 `if input.Name != ""` 才落库（admin_account.go），
// 所以不会连带清空其它字段。
function requestRenameLocalAccount(account: SupplierProviderAccount) {
  const localAccountID = renameTargetLocalAccountID(account)
  const nextName = conventionalLocalAccountName(account)
  if (localAccountID === null || !nextName || renamingLocalAccountID.value === localAccountID) return

  // 已经是规范写法就不弹确认框也不发请求，避免一次无意义的写库。
  const currentName = (account.local_account_name || suspectedLocalAccountName(account)).trim()
  if (currentName === nextName) {
    appStore.showSuccess(`本地账号名已是规范写法：${nextName}`)
    return
  }
  renameConfirmTarget.value = account
}

function closeRenameConfirm() {
  renameConfirmTarget.value = null
}

async function confirmRenameLocalAccount() {
  const account = renameConfirmTarget.value
  const localAccountID = account ? renameTargetLocalAccountID(account) : null
  const nextName = account ? conventionalLocalAccountName(account) : ''
  if (!account || localAccountID === null || !nextName || renamingLocalAccountID.value === localAccountID) return

  renameConfirmTarget.value = null
  renamingLocalAccountID.value = localAccountID
  try {
    await adminAPI.accounts.update(localAccountID, { name: nextName })
    if (isMatchedLocalAccount(account)) {
      accountSourceItems.value = accountSourceItems.value.map(item => item.local_account_id === localAccountID
        ? { ...item, local_account_name: nextName }
        : item)
      applyAccountQuickFilterPage()
      if (selected.value?.local_account_id === localAccountID) {
        selected.value = { ...selected.value, local_account_name: nextName }
      }
    } else {
      // 断链行改名后匹配状态会从「未匹配」翻成「已匹配」，本地账号列和整组操作按钮都要跟着变，
      // 只有重新拉一次才算得准（就地改 local_account_name 会让这行一直停在「疑似未匹配」）。
      await loadAccounts()
    }
    appStore.showSuccess(`本地账号已改名为 ${nextName}`)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '修改本地账号名称失败'))
  } finally {
    renamingLocalAccountID.value = null
  }
}

function accountTestStatusLabel(status?: string): string {
  if (status === 'testing') return '测试中'
  if (status === 'success') return '成功'
  if (status === 'failed') return '失败'
  return '—'
}

function accountTestStatusTone(status?: string): string {
  if (status === 'testing') return 'testing'
  if (status === 'success') return 'success'
  if (status === 'failed') return 'failed'
  return 'neutral'
}

function isFailedTest(account: SupplierProviderAccount): boolean {
  return isMatchedLocalAccount(account) && account.local_account_last_test_status === 'failed'
}

function formatTestLatency(ms?: number | null): string {
  const value = Number(ms)
  if (!Number.isFinite(value) || value <= 0) return ''
  if (value < 1000) return `${Math.round(value)}ms`
  if (value < 60000) return `${(value / 1000).toFixed(1)}s`
  const minutes = Math.floor(value / 60000)
  const seconds = Math.round((value % 60000) / 1000)
  return `${minutes}分${seconds}秒`
}

// 耗时只在成功时落库，失败态保留上一次成功的值，所以展示也必须跟着测试结果状态走，
// 否则会出现「失败」配一个成功耗时、用户误以为是本次失败花掉的时间。
function successLatencyLabel(account: SupplierProviderAccount): string {
  if (account.local_account_last_test_status !== 'success') return ''
  const latency = formatTestLatency(account.local_account_last_test_latency_ms)
  return latency ? `用时 ${latency}` : ''
}

// 与 successLatencyLabel 同源，只是不带「用时」前缀：列里要把数字放大，前缀得留在小字号那一档。
function successLatencyValue(account: SupplierProviderAccount): string {
  if (account.local_account_last_test_status !== 'success') return ''
  return formatTestLatency(account.local_account_last_test_latency_ms)
}

// 近 1 小时的成功率与平均用时来自守护检测历史(supplier_account_health_history),
// 与上方「测试结果」的手动/上次测试是两套机制:手动测试只留最新一条,无法算窗口。
function recentHealthRate(account: SupplierProviderAccount): number | null {
  const samples = Number(account.local_account_recent_health_sample_count) || 0
  if (samples <= 0) return null
  const success = Number(account.local_account_recent_health_success_count) || 0
  return Math.round((success / samples) * 100)
}

function recentHealthRateTone(account: SupplierProviderAccount): string {
  const rate = recentHealthRate(account)
  if (rate === null) return ''
  if (rate >= 95) return 'good'
  if (rate >= 80) return 'warn'
  return 'bad'
}

function recentHealthAvgLabel(account: SupplierProviderAccount): string {
  return formatTestLatency(account.local_account_recent_health_avg_latency_ms)
}

function recentHealthTitle(account: SupplierProviderAccount): string | undefined {
  const samples = Number(account.local_account_recent_health_sample_count) || 0
  if (samples <= 0) return undefined
  const success = Number(account.local_account_recent_health_success_count) || 0
  return `最近 1 小时守护检测 ${samples} 次，成功 ${success} 次`
}

function guardCheckLagMinutes(account: SupplierProviderAccount): number | null {
  const checkedAt = new Date(account.local_account_health_guard_last_checked_at || '').getTime()
  if (Number.isNaN(checkedAt)) return null
  return Math.floor((guardFreshnessNow.value - checkedAt) / 60000)
}

function isGuardCheckStale(account: SupplierProviderAccount): boolean {
  const lag = guardCheckLagMinutes(account)
  return lag !== null && lag >= guardCheckStaleMinutes.value
}

function guardCheckStaleTitle(account: SupplierProviderAccount): string | undefined {
  const lag = guardCheckLagMinutes(account)
  if (lag === null || lag < guardCheckStaleMinutes.value) return undefined
  return `守护检测已滞后 ${formatDurationMinutes(lag)}，超过 ${formatDurationMinutes(guardCheckStaleMinutes.value)}阈值`
}

function guardFailureCount(account: SupplierProviderAccount): number {
  return Number(account.local_account_health_guard_failure_count) || 0
}

function guardHealthyCount(account: SupplierProviderAccount): number {
  return Number(account.local_account_health_guard_healthy_count) || 0
}

function hasRepeatedGuardFailures(account: SupplierProviderAccount): boolean {
  return isMatchedLocalAccount(account) && guardFailureCount(account) >= GUARD_FAILURE_HINT_THRESHOLD
}

function hasGuardSuccesses(account: SupplierProviderAccount): boolean {
  return isMatchedLocalAccount(account) && guardHealthyCount(account) > 0
}

type SchedulingAlertKey = 'failing_scheduled' | 'slow_latency' | 'balance_low' | 'session_near_limit'

interface SchedulingAlert {
  key: SchedulingAlertKey
  severity: 'critical' | 'warning'
}

const SCHEDULING_ALERT_LABELS: Record<SchedulingAlertKey, string> = {
  failing_scheduled: '失败仍在调度',
  slow_latency: '耗时偏高',
  balance_low: '余额告急',
  session_near_limit: '会话将满',
}

// 展示顺序按处置紧迫度:直接影响可用性的排前面。
const SCHEDULING_ALERT_ORDER: SchedulingAlertKey[] = ['failing_scheduled', 'session_near_limit', 'balance_low', 'slow_latency']

// 账号只要有一个所属本地分组参与了择优就算——与择优本身的 union 语义一致
// （账号在任一分组里最优就会被开启，判定写在账号上而不是「账号 + 分组」上）。
// 没有本地分组的账号不会被任何分组选到，因此也不进告警。
function accountParticipatesInElection(account: SupplierProviderAccount): boolean {
  const groups = account.binding_groups || []
  return groups.some(group => !electionDisabledGroupIDs.value.includes(group.id))
}

// ---- 分组默认账号 ----
// 与自动化页「配置分组」里的同名配置是同一份数据（task.config.group_scheduling_election_default_account_by_group）。
// 这里只是把它挪到账号页按「账号」的角度操作：本页的每一行是一个上游账号，用户更习惯在行上直接指定主账号。

// 配置形态是「本地分组 ID → 本地账号 ID」。JSON 里键是字符串，统一收敛成字符串键的数字表，
// 脏值（非正整数）直接丢弃 —— 留着会让「已是默认」的判断永远匹配不上，菜单项文案随之漂移。
function normalizeGroupElectionDefaultAccounts(value: unknown): Record<string, number> {
  if (!value || typeof value !== 'object') return {}
  const out: Record<string, number> = {}
  for (const [key, raw] of Object.entries(value as Record<string, unknown>)) {
    const groupID = Number(key)
    const accountID = Number(raw)
    if (Number.isInteger(groupID) && groupID > 0 && Number.isInteger(accountID) && accountID > 0) {
      out[String(groupID)] = accountID
    }
  }
  return out
}

// 可指定为默认账号的分组 = 该账号已绑定、且参与择优的分组。
// 不参与择优的分组设了也不会有任何效果（择优根本不跑），所以不进候选。
function groupElectionDefaultAccountCandidateGroups(
  account: SupplierProviderAccount
): SupplierProviderAccount['binding_groups'] {
  if (!canManageLocalAccount(account)) return []
  return (account.binding_groups || []).filter(group => !electionDisabledGroupIDs.value.includes(group.id))
}

function isGroupDefaultAccount(groupID: number, account: SupplierProviderAccount): boolean {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null) return false
  return Number(groupElectionDefaultAccounts.value[String(groupID)]) === localAccountID
}

// 菜单项文案随状态变：已经是某组默认账号时再写「设为默认」会误导（点下去其实是取消）。
function groupDefaultAccountMenuLabel(account: SupplierProviderAccount): string {
  const isDefaultSomewhere = groupElectionDefaultAccountCandidateGroups(account)
    .some(group => isGroupDefaultAccount(group.id, account))
  return isDefaultSomewhere ? '取消分组默认' : '设为分组默认'
}

const groupDefaultAccountDialogGroups = computed(() =>
  groupDefaultAccountDialog.account
    ? groupElectionDefaultAccountCandidateGroups(groupDefaultAccountDialog.account)
    : []
)

function closeGroupDefaultAccountDialog() {
  groupDefaultAccountDialog.open = false
  groupDefaultAccountDialog.account = null
}

// 弹窗内按分组取状态。写成收 groupID 的闭包而不是在模板里传 account：
// 弹窗内容挂在 v-if 下，模板里对可空 account 的收窄不可靠，这里集中兜一次。
function dialogGroupIsDefaultAccount(groupID: number): boolean {
  const account = groupDefaultAccountDialog.account
  return account ? isGroupDefaultAccount(groupID, account) : false
}

function applyDialogGroupDefaultAccount(groupID: number) {
  const account = groupDefaultAccountDialog.account
  if (!account) return
  void applyGroupDefaultAccountChange(account, groupID)
}

// 候选分组只有一个时不必弹窗 —— 多一步确认反而更慢；多候选才让用户选。
function openGroupDefaultAccountAction(account: SupplierProviderAccount) {
  const candidates = groupElectionDefaultAccountCandidateGroups(account)
  if (candidates.length === 0) return
  if (candidates.length === 1) {
    void applyGroupDefaultAccountChange(account, candidates[0].id)
    return
  }
  groupDefaultAccountDialog.account = account
  groupDefaultAccountDialog.open = true
}

// 设置 / 取消某分组的默认账号。两个动作共用一条路径：该组当前就是这个账号 → 取消，否则设为它。
// 之所以要先取整份 task 再回写：后端更新接口是覆盖式的，只发这一段会把其它配置清空。
async function applyGroupDefaultAccountChange(account: SupplierProviderAccount, groupID: number) {
  const localAccountID = manageableLocalAccountID(account)
  if (localAccountID === null || savingGroupDefaultAccount.value) return
  const task = groupElectionTask.value
  if (!task) {
    appStore.showError('未能读取择优调度配置，请刷新后重试')
    return
  }
  savingGroupDefaultAccount.value = true
  try {
    const nextMap = { ...groupElectionDefaultAccounts.value }
    const key = String(groupID)
    const removing = Number(nextMap[key]) === localAccountID
    if (removing) delete nextMap[key]
    else nextMap[key] = localAccountID
    const saved = await updateSupplierAutomationTask(task.task_code, {
      ...task,
      config: {
        ...task.config,
        group_scheduling_election_default_account_by_group: nextMap as unknown as Record<number, number>,
      },
    })
    groupElectionTask.value = saved
    groupElectionDefaultAccounts.value = normalizeGroupElectionDefaultAccounts(
      saved.config?.group_scheduling_election_default_account_by_group
    )
    closeGroupDefaultAccountDialog()
    appStore.showSuccess(removing ? '已取消该分组的默认账号' : '已设为该分组的默认账号')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, '保存分组默认账号失败'))
  } finally {
    savingGroupDefaultAccount.value = false
  }
}

// 告警只针对已匹配、开启调度、且所属分组参与择优的账号:这些账号正在承接线上流量,异常才需要立即处置。
// 择优里被关掉的分组不参与换人,其账号的调度开关是人工开的,不属于这条告警的处置范围。
function accountSchedulingAlerts(account: SupplierProviderAccount): SchedulingAlert[] {
  if (!isMatchedLocalAccount(account) || account.local_account_schedulable !== true) return []
  if (!accountParticipatesInElection(account)) return []
  const alerts: SchedulingAlert[] = []

  const rate = recentHealthRate(account)
  if (
    account.local_account_last_test_status === 'failed'
    || (rate !== null && rate < 80)
    || guardFailureCount(account) >= GUARD_FAILURE_HINT_THRESHOLD
  ) {
    alerts.push({ key: 'failing_scheduled', severity: 'critical' })
  }

  if ((Number(account.local_account_recent_health_avg_latency_ms) || 0) > SLOW_LATENCY_ALERT_MS) {
    alerts.push({ key: 'slow_latency', severity: 'warning' })
  }

  const estimatedDays = account.supplier_estimated_days
  if (typeof estimatedDays === 'number' && Number.isFinite(estimatedDays) && estimatedDays < BALANCE_LOW_ALERT_DAYS) {
    alerts.push({
      key: 'balance_low',
      severity: estimatedDays < BALANCE_CRITICAL_ALERT_DAYS ? 'critical' : 'warning',
    })
  }

  const maxSessions = Number(account.local_account_max_sessions) || 0
  const activeSessions = account.local_account_active_sessions
  if (maxSessions > 0 && typeof activeSessions === 'number' && Number.isFinite(activeSessions)) {
    if (activeSessions >= maxSessions) {
      alerts.push({ key: 'session_near_limit', severity: 'critical' })
    } else if (activeSessions >= Math.max(1, Math.min(maxSessions - 1, Math.ceil(maxSessions * SESSION_NEAR_LIMIT_RATIO)))) {
      alerts.push({ key: 'session_near_limit', severity: 'warning' })
    }
  }

  return alerts
}

const schedulingAlertSummary = computed(() => {
  const affected: Array<{ account: SupplierProviderAccount; alerts: SchedulingAlert[] }> = []
  const counts: Record<SchedulingAlertKey, number> = {
    failing_scheduled: 0, slow_latency: 0, balance_low: 0, session_near_limit: 0,
  }
  for (const account of accountSourceItems.value) {
    const alerts = accountSchedulingAlerts(account)
    if (!alerts.length) continue
    affected.push({ account, alerts })
    for (const alert of alerts) counts[alert.key] += 1
  }
  return {
    affected,
    counts,
    total: affected.length,
    hasCritical: affected.some(entry => entry.alerts.some(alert => alert.severity === 'critical')),
  }
})

// 点击顶部「今日上游总成本」打开的明细弹窗：展示当前筛选账号的上游花费去向。
const upstreamDetailVisible = ref(false)
const upstreamDetailLoading = ref(false)
const upstreamDetailRows = ref<SupplierAccountCostAttributionRow[]>([])
const upstreamDetailDate = ref('')
const upstreamDetailSummary = ref<SupplierAccountCostAttributionSummary>({
  upstream_cost: 0,
  expected_cost: 0,
  usage_cost: 0,
  extra_cost: 0,
  total_accounts: 0,
  abnormal_account_count: 0,
  idle_account_count: 0,
  health_test_count: 0,
})

const upstreamAttributionColumns: Column[] = [
  { key: 'provider_name', label: '供应商', class: 'min-w-28' },
  { key: 'account_name', label: '上游账号 / 本地账号', class: 'min-w-52' },
  { key: 'upstream_cost', label: '上游成本', class: 'text-right tabular-col cost-col' },
  { key: 'expected_cost', label: '用量折算', class: 'text-right tabular-col cost-col' },
  { key: 'extra_cost', label: '额外花费', class: 'text-right tabular-col cost-col' },
  { key: 'health', label: '健康守护', class: 'min-w-28' },
  { key: 'reason', label: '原因', class: 'min-w-56' },
]

function upstreamReasonTone(code: string): string {
  return costAttributionReasonTone(code)
}

function upstreamReasonLabel(code: string): string {
  return costAttributionReasonLabel(code)
}

function upstreamReasonDetail(row: SupplierAccountCostAttributionRow): string {
  return costAttributionReasonDetail(row, value => formatCNY(value))
}

function summarizeUpstreamDetailRows(rows: SupplierAccountCostAttributionRow[]): SupplierAccountCostAttributionSummary {
  const summary: SupplierAccountCostAttributionSummary = {
    upstream_cost: 0,
    expected_cost: 0,
    usage_cost: 0,
    extra_cost: 0,
    total_accounts: rows.length,
    abnormal_account_count: 0,
    idle_account_count: 0,
    health_test_count: 0,
  }
  for (const row of rows) {
    summary.upstream_cost += row.upstream_cost
    summary.expected_cost += row.expected_cost
    summary.usage_cost += row.usage_cost
    summary.health_test_count += row.health_test_count
    if (row.requests === 0) summary.idle_account_count++
    if (row.extra_cost > 0) {
      summary.abnormal_account_count++
      summary.extra_cost += row.extra_cost
    }
  }
  return summary
}

async function openUpstreamCostDetail() {
  upstreamDetailVisible.value = true
  upstreamDetailLoading.value = true
  try {
    const visibleAccountIDs = new Set(filteredAccounts.value.map(account => account.id))
    const result = await listAccountCostAttribution({ only_abnormal: false })
    const scopedRows = (result.items || []).filter(row => visibleAccountIDs.has(row.account_id))
    upstreamDetailRows.value = scopedRows
    upstreamDetailDate.value = result.date || ''
    upstreamDetailSummary.value = summarizeUpstreamDetailRows(scopedRows)
  } catch (error) {
    upstreamDetailRows.value = []
    upstreamDetailSummary.value = summarizeUpstreamDetailRows([])
    appStore.showError(extractApiErrorMessage(error, '加载上游花费明细失败'))
  } finally {
    upstreamDetailLoading.value = false
  }
}

// 当前筛选下的今日成本合计，口径与表格「成本对比（上游 / 本地 / 收益）」列完全一致：
//   今日总成本 = 各账号本地成本（local_cost，订阅套餐按实付/额度比例折算）之和
//   今日订阅真实成本 = 各账号订阅套餐折算后的真实成本（subscription_real_cost）之和
//   今日上游总成本 = 各账号上游当日成本（upstream_cost）之和
//   今日总收益 = 各账号收益（本地 − 上游）之和，只统计同时有两侧数值的账号（与收益列口径一致）
// 单个字段取不到时是 undefined（不是 0），跳过该账号；一个账号都没有有效值时返回 null，
// 让页面显示「—」而不是「¥0.00」——没数据不能被读成「今天真的一分没花」。
// 基于当前筛选后的全量账号而非当前页，且与表格一样受供应商状态、快捷筛选影响。
const costTotals = computed(() => {
  let local = 0
  let subscription = 0
  let upstream = 0
  let profit = 0
  let localCount = 0
  let subscriptionCount = 0
  let upstreamCount = 0
  let profitCount = 0
  for (const account of filteredAccounts.value) {
    if (typeof account.local_cost === 'number' && Number.isFinite(account.local_cost)) {
      local += account.local_cost
      localCount++
    }
    if (typeof account.subscription_real_cost === 'number' && Number.isFinite(account.subscription_real_cost)) {
      subscription += account.subscription_real_cost
      subscriptionCount++
    }
    if (typeof account.upstream_cost === 'number' && Number.isFinite(account.upstream_cost)) {
      upstream += account.upstream_cost
      upstreamCount++
    }
    const accountProfitValue = accountProfit(account)
    if (accountProfitValue !== null && Number.isFinite(accountProfitValue)) {
      profit += accountProfitValue
      profitCount++
    }
  }
  return {
    local: localCount > 0 ? local : null,
    subscription: subscriptionCount > 0 ? subscription : null,
    upstream: upstreamCount > 0 ? upstream : null,
    profit: profitCount > 0 ? profit : null,
  }
})

// 分类计数原来由横幅里的 chips 展示，横幅撤掉后改挂按钮的 title：
// 信息一条不丢，又不占工具栏宽度（按钮行本来就放不下、会折行，再塞 chips 只会多占一行）。
const schedulingAlertButtonHint = computed(() => {
  const counts = schedulingAlertSummary.value.counts
  const parts = SCHEDULING_ALERT_ORDER
    .filter(key => counts[key] > 0)
    .map(key => `${SCHEDULING_ALERT_LABELS[key]} ${counts[key]}`)
  return `当前筛选下 ${schedulingAlertSummary.value.total} 个参与择优的调度账号存在告警：${parts.join(' · ')}。点击查看明细`
})

function closeAlertDetail() {
  alertDetailVisible.value = false
}

function guardActionLabel(action?: string): string {
  if (action === 'disabled') return '已暂停调度'
  if (action === 'recovered') return '已恢复调度'
  return '未调整调度'
}

// 动作标签跟随调度结果区分语义色，便于快速识别账号是否已被守护处理。
function guardActionTone(action?: string): string {
  if (action === 'disabled') return 'is-disabled'
  if (action === 'recovered') return 'is-recovered'
  return 'is-muted'
}

// 守护检测里 reason 是判定结论、error_message 是上游原文，两者都可能为空。
function guardFailureDetail(record: SupplierAccountHealthRecord): string {
  const detail = [record.reason, record.error_message].filter(Boolean).join(' · ')
  return detail || '暂无失败原因'
}

function closeGuardFailureDialog() {
  guardFailureAccount.value = null
  guardFailureRecords.value = []
  guardFailureError.value = ''
}

async function openGuardFailureDialog(account: SupplierProviderAccount) {
  const accountID = Number(account.local_account_id)
  if (!accountID) return
  guardFailureAccount.value = account
  guardFailureRecords.value = []
  guardFailureError.value = ''
  guardFailureLoading.value = true
  try {
    const result = await listSupplierAccountHealthRecords({
      account_id: accountID,
      status: 'failed',
      limit: SUPPLIER_GUARD_FAILURE_RECORD_LIMIT,
    })
    if (guardFailureAccount.value?.local_account_id !== accountID) return
    guardFailureRecords.value = result.items || []
  } catch (error) {
    if (guardFailureAccount.value?.local_account_id !== accountID) return
    guardFailureError.value = extractApiErrorMessage(error, '加载守护检测失败记录失败')
  } finally {
    guardFailureLoading.value = false
  }
}

function openTestErrorDialog(account: SupplierProviderAccount) {
  if (!isFailedTest(account)) return
  testErrorAccount.value = account
}

function displayValue(value?: string | number | null): string {
  if (value === null || value === undefined || value === '') return '—'
  return String(value)
}

function localAccountMatchLabel(account: SupplierProviderAccount): string {
  if (account.local_account_match_status === 'unmatched') return '未匹配'
  if (account.local_account_match_status === 'conflict') {
    return `匹配冲突（${account.local_account_match_count}）`
  }
  if (account.local_account_match_status === 'matched') return '已匹配'
  return '—'
}

function localAccountDisplayName(account: SupplierProviderAccount): string {
  if (!isMatchedLocalAccount(account)) return localAccountMatchLabel(account)
  return displayValue(account.local_account_name)
}

function localDetailValue(
  account: SupplierProviderAccount,
  value?: string | number | null
): string {
  return isMatchedLocalAccount(account) ? displayValue(value) : '—'
}

function localSchedulableLabel(account: SupplierProviderAccount): string {
  if (!isMatchedLocalAccount(account)) return '—'
  if (account.local_account_schedulable === true) return '是'
  if (account.local_account_schedulable === false) return '否'
  return '—'
}

function accountInitial(account: SupplierProviderAccount): string {
  const value = account.name?.trim() || account.upstream_account_key?.trim() || '?'
  return value.slice(0, 1).toUpperCase()
}

// 上游账号名（建令牌时起的名字）与它所属的上游分组名对不上，通常是上游那边把令牌挪了分组、
// 或者改名时没同步。这种漂移扫列表看不出来，所以在行内标警告色。
// 比对口径（用户指定）：归一化后「完全相等」才算一致。归一化 = NFKC（全角转半角）
// + 忽略大小写 + 剥掉所有非字母非数字字符（空格、连字符、下划线、括号、emoji、
// 变体选择符、零宽连接符都落在这个范围里）。所以 `Claude Pro`、`claude-pro`、`claude_pro`、
// `（claude pro）`、`claude pro 🔥` 互相都算一致。
// ⚠️ 但带编号/后缀的名字仍然会报：`claude-pro-1` 归一化后是 `claudepro1`，与 `claudepro` 不等。
// 这是口径本身的结果（按定义它们确实是两个不同的名字），不是漏归一化。
const UPSTREAM_GROUP_NAME_MISMATCH_HINT = '上游账号名与上游分组名不一致：忽略大小写、空格、符号和图标后仍不相等。通常是上游已把该令牌挪到别的分组，或改名时没同步。'

function normalizeUpstreamGroupCompareName(value?: string | null): string {
  return String(value ?? '')
    .normalize('NFKC')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, '')
}

function upstreamGroupNameMismatch(account: SupplierProviderAccount): boolean {
  // 只比 group_name，不退回 group_key：group_key 常是数字 ID，拿它比令牌名必然全红。
  const accountName = normalizeUpstreamGroupCompareName(account.name)
  const groupName = normalizeUpstreamGroupCompareName(account.group_name)
  // 任一侧为空就没有可比性，不报。
  if (!accountName || !groupName) return false
  return accountName !== groupName
}

function formatRate(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return `× ${String(value)}`
}

function openAccountRateGuardLogs() {
  accountRateGuardLogsVisible.value = true
}

// 不传账号 = 看全部账号的调度切换；传了就锁定到该本地账号。
// 日志里的 account_id 是**本地账号 ID**，上游账号记录本身的 id 对不上。
function openElectionChangeLogs(account?: SupplierProviderAccount) {
  const localAccountID = account ? manageableLocalAccountID(account) : null
  electionChangeLogAccountID.value = localAccountID
  electionChangeLogAccountLabel.value = localAccountID === null
    ? ''
    : (account?.local_account_name || account?.name || account?.upstream_account_key || '')
  electionChangeLogsVisible.value = true
}

function closeElectionChangeLogs() {
  electionChangeLogsVisible.value = false
}

function closeAccountRateGuardLogs() {
  accountRateGuardLogsVisible.value = false
}

// 「健康守护详情」看的是任务最近一次运行，按 task_code 拉一页一条即可 —— 与自动化页
// 「最近结果」入口同源（那里也是 listRuns({ task_code, page: 1, page_size: 1 })）。
// 不复用本页已有的 loadAutomationTaskHints：那只取任务配置（周期），不含运行明细。
// 先开弹窗再拉数据，加载态交给 healthGuardDetailLoading 表达，避免点完按钮界面毫无反馈。
async function openHealthGuardDetail() {
  healthGuardDetailVisible.value = true
  healthGuardDetailLoading.value = true
  try {
    const result = await listRuns({ task_code: 'supplier_account_health_guard', page: 1, page_size: 1 })
    healthGuardDetailRun.value = result.items[0] || null
  } catch (err) {
    healthGuardDetailRun.value = null
    appStore.showError(extractApiErrorMessage(err, '加载健康守护详情失败'))
  } finally {
    healthGuardDetailLoading.value = false
  }
}

function closeHealthGuardDetail() {
  healthGuardDetailVisible.value = false
}

async function loadAccountRateGuardPendingCount() {
  try {
    const result = await listAccountRateGuardUnbindLogs({
      result: 'unbound',
      status: 'pending',
      page: 1,
      page_size: 1,
    })
    accountRateGuardPendingCount.value = Number(result.pending_count) || 0
  } catch {
    // 角标加载失败不阻断页面主流程，保留上一次数量。
  }
}

// 任务 config 是后端透传的 JSONB，字段类型不受前端约束：把未知值收敛成正整数数组，
// 否则字符串 ID 混进来会让 includes 永远匹配不上、分组过滤静默失效。
function normalizeGroupIDs(value: unknown): number[] {
  if (!Array.isArray(value)) return []
  const ids = value.map(item => Number(item)).filter(id => Number.isInteger(id) && id > 0)
  return Array.from(new Set(ids))
}

// 一次性读取本页需要的自动化任务配置：健康守护周期（判定检测是否滞后）与分组择优调度的
// 分组范围（决定调度告警统计哪些账号）。任一失败都退回默认值，不打扰账号列表主流程。
async function loadAutomationTaskHints() {
  try {
    const tasks = await listAutomationTasks()
    const guardTask = tasks.find(task => task.task_code === 'supplier_account_health_guard')
    guardCronIntervalSeconds.value = guardTask ? cronToIntervalSeconds(guardTask.cron_expression) || 0 : 0
    const electionTask = tasks.find(task => task.task_code === 'supplier_group_scheduling_election')
    electionDisabledGroupIDs.value = normalizeGroupIDs(electionTask?.config?.group_scheduling_election_disabled_group_ids)
    groupElectionTask.value = electionTask || null
    groupElectionDefaultAccounts.value = normalizeGroupElectionDefaultAccounts(
      electionTask?.config?.group_scheduling_election_default_account_by_group
    )
  } catch {
    // 拿不到配置时退回固定阈值，且不做分组过滤——宁可多显示告警，也不因一次请求失败漏报。
    guardCronIntervalSeconds.value = 0
    electionDisabledGroupIDs.value = []
    groupElectionTask.value = null
    groupElectionDefaultAccounts.value = {}
  }
}

async function updateAccountRateGuardPendingCount() {
  await loadAccountRateGuardPendingCount()
}

async function refreshAccountsWorkbench() {
  await Promise.all([loadAccounts(), loadAccountRateGuardPendingCount()])
}

function handleAccountSort(key: string, order: 'asc' | 'desc') {
  sortBy.value = key
  sortOrder.value = order
  page.value = 1
  selectedAccountKeys.value = []
  void loadAccounts()
}

function formatCNY(value?: number | null): string {
  if (value === null || value === undefined || !Number.isFinite(Number(value))) return '—'
  return cnyFormatter.format(Number(value))
}

// 余额偏低：与供应商管理页「余额可用」列同阈值（< 10 元），低余额在卡片里用红色警示。
function isSupplierBalanceLow(account: SupplierProviderAccount): boolean {
  const balance = Number(account.supplier_current_balance)
  return Number.isFinite(balance) && balance < 10
}

// 收益口径与账号成本明细页一致：本地花费 − 上游花费。正数＝本地收得比上游多（盈利），
// 负数＝倒亏。任一为空是「取不到」而非「没花钱」，不能当 0 参与相减。
function accountProfit(account: SupplierProviderAccount): number | null {
  const upstream = account.upstream_cost
  const local = account.local_cost
  if (typeof upstream !== 'number' || typeof local !== 'number') return null
  return local - upstream
}

// 亏损是否触发预警：收益为负（倒亏）且亏损额严格大于该账号生效阈值才算，
// 与后端 AccountCostAlertThreshold 的判定（overrun > threshold，0 关闭）完全一致。
// 注意：这里只决定列表里的标色，不产生预警事件；事件仍由后端成本同步负责。
function accountProfitAlert(account: SupplierProviderAccount): boolean {
  const profit = accountProfit(account)
  if (profit === null || profit >= 0) return false
  const threshold = effectiveCostAlertThreshold(account)
  if (!(threshold > 0)) return false
  return Math.abs(profit) > threshold
}

// 盈利绿；亏损仅在超过预警阈值时才标红，未超阈值的轻微亏损用中性色，
// 避免把「还没到预警线」的波动也渲染成告警色。
function accountProfitTone(account: SupplierProviderAccount): string {
  const profit = accountProfit(account)
  if (profit === null || profit === 0) return ''
  if (profit > 0) return 'is-income'
  return accountProfitAlert(account) ? 'is-loss' : ''
}

function formatSignedCNY(value: number): string {
  if (!Number.isFinite(value)) return '—'
  const text = formatCNY(Math.abs(value))
  if (value > 0) return `+${text}`
  if (value < 0) return `-${text}`
  return text
}

function formatTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>
<style scoped>
.sp-account-mobile-filter-toggle,
.sp-account-mobile-sort {
  display: none;
}

.sp-alert-chip {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 0.1rem 0.5rem;
  font-size: 0.7rem;
  font-weight: 750;
  white-space: nowrap;
}

.sp-alert-chip.is-warning {
  background: color-mix(in srgb, var(--sp-amber) 16%, transparent);
  color: var(--sp-amber);
}

.sp-alert-chip.is-critical {
  background: color-mix(in srgb, var(--sp-red) 15%, transparent);
  color: var(--sp-red);
}

/* 明细列表在弹窗里：不设分隔上边线与外边距，交给弹窗 body 的 padding。 */
.sp-alert-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.sp-alert-list-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.55rem 0.1rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 45%, transparent);
}

.sp-alert-list-item:last-child {
  border-bottom: 0;
}

.sp-alert-list-account {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.1rem;
  border: 0;
  background: transparent;
  color: var(--sp-text);
  cursor: pointer;
  text-align: left;
}

.sp-alert-list-account:hover .sp-alert-list-name {
  color: var(--sp-cyan);
  text-decoration: underline;
}

.sp-alert-list-name {
  font-size: 0.8rem;
  font-weight: 700;
}

.sp-alert-list-provider {
  color: var(--sp-muted);
  font-size: 0.7rem;
}

.sp-alert-list-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin-left: auto;
}

/* BaseDialog 会 Teleport 到 body，弹窗内容脱离 .supplier-management-page，
   所以 --sp-* 必须在 .modal-content 上兜底（见文件末尾的变量声明选择器组）。 */
.sp-alert-detail-dialog {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.sp-alert-detail-empty {
  margin: 0;
  padding: 1.25rem 0;
  color: var(--sp-muted);
  font-size: 0.8rem;
  text-align: center;
}

.sp-account-toolbar {
  /*
    吸顶：下方表格区滚动时，筛选区固定在页面顶部。
    · `top: 4rem` 让开 AppHeader（`sticky top-0` + 内层 `h-16`，含 1px 下边框共 4rem+1px）；
      卡片 z-index 更低，多出的 1px 自然藏在 header 底下。
    · `z-index: 20` 夹在页面内容之上、AppHeader(30) / 回顶按钮(40) / 弹窗(50) 之下。
    · 祖先链（.supplier-management-page / main / AppLayout 各层）没有任何 overflow，
      滚动条在 <html> 上，sticky 才成立 —— 给任一层加 overflow 都会静默失效。
  */
  position: sticky;
  top: 4rem;
  z-index: 20;
  margin-bottom: 1rem;
  overflow: visible;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 18%, var(--sp-line));
  border-radius: 0.875rem;
  background: var(--sp-panel);
  box-shadow: var(--sp-shadow);
}

.sp-account-filter-body {
  display: flex;
  /*
    必须允许换行。筛选区是 6 列栅格（各列 minmax 下限合计 922px），
    操作区也可能很宽，两者在窄窗口下需要各自占一行。
    不换行时 flex 会把缺口全部压给可收缩的筛选区，
    筛选区被压到 100 多像素，栅格内容随即溢出、直接压在操作按钮上 ——
    新加的「模型白名单」输入框与「测试当前筛选」重叠就是这个成因。
  */
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.875rem;
  padding: 0.875rem 1rem 1rem;
}

.sp-account-toolbar-more-group {
  position: relative;
  display: block;
  min-width: 0;
}

.sp-account-toolbar-more-trigger {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  border-color: var(--sp-line);
  background: var(--sp-panel-2);
  color: var(--sp-text);
}

.sp-account-toolbar-more-trigger:focus-visible {
  outline: 2px solid var(--sp-cyan);
  outline-offset: 2px;
}

.sp-account-toolbar-more-trigger :deep(svg) { transition: transform 160ms ease; }

.sp-account-toolbar-more-menu {
  position: absolute;
  top: calc(100% + 0.4rem);
  right: 0;
  z-index: 2;
  display: grid;
  width: min(15rem, calc(100vw - 2rem));
  gap: 0.4rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  padding: 0.5rem;
  background: var(--sp-panel);
  box-shadow: var(--sp-shadow);
}

.sp-account-toolbar-more-menu .sp-account-toolbar-btn { width: 100%; }

.sp-account-filter-fields {
  display: grid;
  min-width: 0;
  /*
    flex-basis 取 min-content（即栅格各列下限之和 922px），不取 auto。
    只有「筛选区的最小可用宽度」才该决定操作区要不要换行；用 auto（max-content）会让
    筛选区在窗口还有余量时也被判定放不下，白白多换一行。
  */
  flex: 1 1 min-content;
  grid-template-columns: minmax(14rem, 1fr) minmax(8.5rem, 0.32fr) minmax(9rem, 0.34fr) minmax(7.5rem, 0.26fr) minmax(7.5rem, 0.26fr) minmax(8rem, 0.28fr);
  gap: 0.625rem;
}

/*
  模型白名单是逗号分隔的自由文本，比下拉需要更宽的可视区：让它占满第二行除「上游状态」
  以外的列。占位文案「模型，逗号分隔」需要约 112px，落在 8.5rem 的列里会被截断。
*/
.sp-account-model-filter {
  grid-column: 2 / -1;
}

.sp-account-filter-control {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.3rem;
}


/* 今日成本合计：占满按钮容器的一整行、内容右对齐，与下方按钮形成上下两块；
   底部分隔线把两块分开。grid 布局（窄屏）下跨满所有列，仍独占一行。 */
.sp-account-cost-summary {
  display: flex;
  flex: 0 0 100%;
  grid-column: 1 / -1;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem 1.25rem;
  padding-bottom: 0.5rem;
  border-bottom: 1px solid var(--sp-line);
}

.sp-account-cost-summary-item {
  display: inline-flex;
  align-items: baseline;
  gap: 0.375rem;
  white-space: nowrap;
}

.sp-account-cost-summary-item em {
  color: var(--sp-muted, #94a3b8);
  font-size: 0.8125rem;
  font-style: normal;
}

.sp-account-cost-summary-item b {
  font-size: 1.0625rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

/* 数字配色与成本语义对齐：本地扣费用青、上游成本用琥珀，
   一眼能把「自己花的」和「上游记的」区分开。 */
.sp-account-cost-summary-item.is-local b {
  color: var(--sp-cyan);
}

.sp-account-cost-summary-item.is-subscription b {
  color: var(--sp-violet, #7c3aed);
}

.sp-account-cost-summary-item.is-upstream b {
  color: var(--sp-amber);
}

.sp-cost-summary-trigger {
  padding: 0;
  border: 0;
  background: transparent;
  font: inherit;
  cursor: pointer;
}

.sp-cost-summary-trigger:hover b {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.upstream-cost-detail {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.upstream-cost-detail-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 10px;
}

.upstream-cost-detail-stat {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--sp-line);
  border-radius: 8px;
  background: var(--sp-panel-2, var(--sp-panel));
}

.upstream-cost-detail-stat span {
  font-size: 12px;
  color: var(--sp-muted);
}

.upstream-cost-detail-stat strong {
  font-size: 16px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.upstream-cost-detail-stat.is-upstream strong {
  color: var(--sp-amber);
}

.upstream-cost-detail-stat.is-extra strong {
  color: var(--sp-danger, #dc2626);
}

.upstream-cost-detail-note {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-muted);
}

.upstream-extra-cost.is-extra {
  color: var(--sp-danger, #dc2626);
  font-weight: 600;
}

.upstream-reason-detail {
  margin-top: 4px;
  white-space: normal;
  line-height: 1.45;
}

.sp-account-cost-summary-item.is-profit b {
  color: var(--sp-success, #16a34a);
}

.sp-account-cost-summary-item.is-loss b {
  color: var(--sp-danger, #dc2626);
}

.sp-account-filter-actions {
  display: flex;
  flex: 0 1 auto;
  flex-wrap: wrap;
  align-items: center;
  align-self: center;
  justify-content: flex-end;
  gap: 0.75rem;
  /*
    换行落到第二行时靠右对齐，与它同一行时贴右边缘的位置保持一致。
    原来用 padding-left + border-left 画竖分隔线，但换行后那条线会悬在按钮左侧半空中，
    因此改成只用间距分隔。
  */
  margin-left: auto;
}

.sp-account-toolbar-btn {
  min-height: 2.625rem;
  padding-inline: 0.95rem;
  font-weight: 650;
  white-space: nowrap;
}

.sp-account-toolbar-create {
  border-color: color-mix(in srgb, var(--sp-green) 55%, var(--sp-line));
  background: var(--sp-green);
  color: #fff;
  box-shadow: 0 8px 18px color-mix(in srgb, var(--sp-green) 22%, transparent);
}

.sp-account-toolbar-create:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-green) 70%, #14532d);
  background: color-mix(in srgb, var(--sp-green) 88%, #14532d);
  color: #fff;
}

.sp-account-toolbar-test {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 10%, var(--sp-panel));
  color: var(--sp-blue);
}

.sp-account-toolbar-test:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-blue) 58%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 16%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-blue) 85%, #0f172a);
}

/* 与「测试当前筛选」同族共用蓝色：两者都是拿账号凭证去上游打一次真实请求。 */
.sp-account-toolbar-sync-models {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 10%, var(--sp-panel));
  color: var(--sp-blue);
}

.sp-account-toolbar-sync-models:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-blue) 58%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 16%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-blue) 85%, #0f172a);
}

/* 与「同步上游模型」同为上游同步动作，共用蓝色系，不另造色号。 */
.sp-account-toolbar-sync-remarks {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 10%, var(--sp-panel));
  color: var(--sp-blue);
}

.sp-account-toolbar-sync-remarks:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-blue) 58%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 16%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-blue) 85%, #0f172a);
}

.sp-account-toolbar-logs {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  border-color: color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 12%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-account-toolbar-logs.has-pending {
  border-color: color-mix(in srgb, var(--sp-amber) 68%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 18%, var(--sp-panel));
  font-weight: 700;
}

.sp-account-rate-guard-pending-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 1.25rem;
  height: 1.25rem;
  padding: 0 0.375rem;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 36%, var(--sp-line));
  border-radius: 999px;
  background: color-mix(in srgb, var(--sp-amber) 14%, var(--sp-panel));
  color: var(--sp-amber);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 1;
}

.sp-account-toolbar-logs:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-amber) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-amber) 88%, #7c2d12);
}

/* 与上面的「倍率守护日志」同色同族：两者都是守护任务的查看入口，模板里也刻意紧邻放置，
   让它们在工具栏里表现为一组（页面既有做法同此：「绑定分组」「按分组绑定」共用青）。
   琥珀与下方「调度切换日志」的橙色之间仍隔着「刷新」，那处「邻近色要排开」的约束不受影响。 */
.sp-account-toolbar-health-guard {
  border-color: color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 12%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-account-toolbar-health-guard:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-amber) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-amber) 88%, #7c2d12);
}

.sp-account-toolbar-refresh,
.sp-account-refresh {
  min-width: 5.25rem;
  min-height: 2.625rem;
  border-color: color-mix(in srgb, var(--sp-violet) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-violet) 8%, var(--sp-panel));
  color: var(--sp-violet);
}

.sp-account-toolbar-refresh:hover:not(:disabled),
.sp-account-refresh:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-violet) 48%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-violet) 14%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-violet) 90%, #1e1b4b);
}

/* 调度切换日志用橙：系统色板里「青」已被绑定分组占用，而橙与旁边的琥珀（倍率守护日志）
   本身是邻近色，所以这个按钮在工具栏里的位置刻意排开，见模板里的注释。 */
.sp-account-toolbar-election-logs {
  border-color: color-mix(in srgb, var(--sp-orange) 45%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-orange) 10%, var(--sp-panel));
  color: var(--sp-orange);
}

.sp-account-toolbar-election-logs:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-orange) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-orange) 16%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-orange) 88%, #7c2d12);
}

/* 调度账号告警入口（原页面顶部横幅，见模板里的注释）。
   琥珀 = 有告警待处置；出现 critical 级告警时按钮与角标整体转红。
   与「倍率守护日志」「健康守护详情」同为琥珀，但它们一个在工具栏开头、一个在中段，
   本按钮在末尾，中间隔着「调度切换日志」的橙 —— 那处「琥珀与橙要排开」的约束不受影响。 */
.sp-account-toolbar-alerts {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  border-color: color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 12%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-account-toolbar-alerts:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-amber) 62%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-amber) 88%, #7c2d12);
}

.sp-account-toolbar-alerts.is-critical {
  border-color: color-mix(in srgb, var(--sp-red) 52%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 12%, var(--sp-panel));
  color: var(--sp-red);
}

.sp-account-toolbar-alerts.is-critical:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-red) 68%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 18%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-red) 88%, #7f1d1d);
}

/* 角标不能复用 .sp-account-bind-count：那个是半透明白，只适合实心按钮（.has-selection /
   同步上游模型的计数场景），落到本按钮的浅色描边底上几乎看不见。 */
.sp-account-alert-count {
  display: inline-flex;
  min-width: 1.25rem;
  height: 1.25rem;
  align-items: center;
  justify-content: center;
  padding: 0 0.375rem;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 36%, var(--sp-line));
  border-radius: 999px;
  background: color-mix(in srgb, var(--sp-amber) 16%, var(--sp-panel));
  color: var(--sp-amber);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 1;
}

.sp-account-alert-count.is-critical {
  border-color: color-mix(in srgb, var(--sp-red) 40%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 16%, var(--sp-panel));
  color: var(--sp-red);
}

.sp-account-workbench {
  border-color: color-mix(in srgb, var(--sp-cyan) 14%, var(--sp-line));
}

.sp-account-panel-head {
  display: grid;
  grid-template-columns: minmax(13rem, auto) minmax(28rem, 1fr) auto;
  align-items: center;
  gap: 1rem;
  min-height: 4.5rem;
  background:
    linear-gradient(90deg, color-mix(in srgb, var(--sp-cyan) 5%, transparent), transparent 34%),
    var(--sp-panel);
}

.sp-account-quick-filters {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
}

.sp-account-quick-filter {
  display: inline-flex;
  min-height: 2rem;
  align-items: center;
  justify-content: center;
  gap: 0.38rem;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  padding: 0.3rem 0.62rem;
  background: color-mix(in srgb, var(--sp-panel-2) 88%, transparent);
  color: var(--sp-muted);
  font-size: 0.72rem;
  font-weight: 750;
  white-space: nowrap;
  transition: border-color 150ms ease, background-color 150ms ease, color 150ms ease, transform 150ms ease;
}

.sp-account-quick-filter:hover {
  border-color: color-mix(in srgb, var(--sp-cyan) 42%, var(--sp-line));
  color: var(--sp-text);
  transform: translateY(-1px);
}

.sp-account-quick-filter strong {
  min-width: 1.25rem;
  border-radius: 999px;
  padding: 0.05rem 0.28rem;
  background: color-mix(in srgb, var(--sp-muted) 12%, transparent);
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.68rem;
  line-height: 1.1rem;
  text-align: center;
}

.sp-account-quick-filter.active {
  border-color: color-mix(in srgb, var(--sp-cyan) 55%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 11%, var(--sp-panel));
  color: var(--sp-cyan);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--sp-cyan) 8%, transparent);
}

/* 下面这组 nth-child 是按「快捷筛选按钮的排列位置」上色的，插入 / 删除 chip 时必须同步平移。
   当前顺序：1 全部 / 2 未匹配本地账号 / 3 已绑定分组 / 4 未绑定分组 / 5 可参与调度 /
   6 暂停调度 / 7 测试失败 / 8 上游分组已删除 / 9 上游密钥已删除。 */
.sp-account-quick-filter:nth-child(3).active,
.sp-account-quick-filter:nth-child(5).active {
  border-color: color-mix(in srgb, var(--sp-green) 52%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 9%, var(--sp-panel));
  color: var(--sp-green);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--sp-green) 7%, transparent);
}

.sp-account-quick-filter:nth-child(6).active {
  border-color: color-mix(in srgb, var(--sp-amber) 55%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 9%, var(--sp-panel));
  color: var(--sp-amber);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--sp-amber) 7%, transparent);
}

.sp-account-quick-filter:nth-child(7).active {
  border-color: color-mix(in srgb, var(--sp-red) 52%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
  color: var(--sp-red);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--sp-red) 6%, transparent);
}

.sp-account-quick-filter:nth-child(3) strong,
.sp-account-quick-filter:nth-child(5) strong {
  background: color-mix(in srgb, var(--sp-green) 13%, transparent);
  color: var(--sp-green);
}

.sp-account-quick-filter:nth-child(6) strong {
  background: color-mix(in srgb, var(--sp-amber) 14%, transparent);
  color: var(--sp-amber);
}

.sp-account-quick-filter:nth-child(7) strong {
  background: color-mix(in srgb, var(--sp-red) 12%, transparent);
  color: var(--sp-red);
}

.sp-account-legend {
  display: flex;
  align-items: center;
  gap: 1rem;
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-account-legend span {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
}

.sp-account-legend i,
.sp-provider-dot {
  display: inline-block;
  width: 0.45rem;
  height: 0.45rem;
  flex: 0 0 auto;
  border-radius: 9999px;
}

.sp-account-legend i.matched {
  background: var(--sp-green);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--sp-green) 14%, transparent);
}

.sp-account-legend i.unmatched {
  background: var(--sp-muted);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--sp-muted) 12%, transparent);
}

.sp-account-legend i.conflict {
  background: var(--sp-amber);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--sp-amber) 14%, transparent);
}

.sp-account-table-shell {
  min-height: 23rem;
  overflow: hidden;
  background: var(--sp-panel);
}

.sp-account-table-shell :deep(.table-wrapper) {
  overflow-x: auto;
  border: 0;
  border-radius: 0;
  scrollbar-gutter: stable both-edges;
}

.sp-account-table-shell :deep(table) {
  min-width: 118rem;
}

.sp-account-table-shell :deep(.table-header) {
  background: var(--sp-panel-2);
}

.sp-account-table-shell :deep(th) {
  height: 3.25rem;
  border-bottom-color: var(--sp-line);
  color: var(--sp-muted);
  font-size: 0.6875rem;
  letter-spacing: 0.06em;
}

.sp-account-table-shell :deep(td) {
  height: 4.25rem;
  border-color: var(--sp-soft);
}

.sp-account-table-shell :deep(tbody tr) {
  transition: background-color 140ms ease, box-shadow 140ms ease;
}

.sp-account-table-shell :deep(tbody tr:hover) {
  background: color-mix(in srgb, var(--sp-cyan) 5%, var(--sp-panel));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-cyan) 72%, transparent);
}

.sp-account-table-shell :deep(tbody tr:has(.sp-provider-cell.provider-disabled)),
.sp-account-table-shell :deep(tbody tr:has(.sp-provider-cell.provider-disabled) .sticky-col) {
  filter: grayscale(1);
  background: color-mix(in srgb, var(--sp-muted) 12%, var(--sp-panel));
}

.sp-account-table-shell :deep(tbody tr:has(.sp-provider-cell.provider-disabled):hover),
.sp-account-table-shell :deep(tbody tr:has(.sp-provider-cell.provider-disabled):hover .sticky-col) {
  background: color-mix(in srgb, var(--sp-muted) 18%, var(--sp-panel));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-muted) 52%, transparent);
}

.sp-account-identity,
.sp-provider-cell {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.625rem;
}

.sp-provider-cell {
  width: fit-content;
  border-width: 1px;
  border-radius: 0.55rem;
  padding: 0.35rem 0.5rem;
}

.sp-provider-cell .sp-entity {
  color: inherit;
}

/* 供应商胶囊现在是跳转入口：保留原胶囊外观，只补可交互反馈，
   并且必须自己处理焦点环，否则键盘用户看不出落在哪。 */
.sp-provider-cell-link {
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.sp-provider-cell-link:hover {
  border-color: var(--sp-green, #22c55e);
}

.sp-provider-cell-link:focus-visible {
  outline: 2px solid var(--sp-green, #22c55e);
  outline-offset: 2px;
}

.sp-status-rate-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
}

.sp-priority-schedulable-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
}

/* 成本对比：上游 / 本地两行等宽数字对齐，差额单独一行，避免小数位参差难以扫读。 */
.sp-account-cost-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-variant-numeric: tabular-nums;
}

/* 数字加粗（与工具栏汇总行同字重），前缀标签 em 保持次要，便于扫读金额。 */
.sp-cost-line,
.sp-cost-delta {
  font-weight: 600;
}

.sp-cost-line em {
  font-style: normal;
  font-weight: 400;
  margin-right: 4px;
  font-size: 11px;
  color: var(--sp-muted, #6b7280);
}

.sp-cost-delta {
  font-size: 11px;
  color: var(--sp-muted, #6b7280);
}

.sp-cost-delta.is-income {
  color: var(--sp-success, #16a34a);
}

.sp-cost-delta.is-loss {
  color: var(--sp-danger, #dc2626);
}

.sp-account-avatar {
  display: inline-flex;
  width: 2rem;
  height: 2rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 24%, var(--sp-line));
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--sp-cyan) 8%, var(--sp-panel-2));
  color: var(--sp-cyan);
  font-size: 0.75rem;
  font-weight: 800;
}

.sp-account-copy {
  min-width: 0;
}

.sp-account-meta {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.375rem;
  margin-top: 0.2rem;
}

/* 供应商胶囊内的今日成本/余额：与「供应商 #id」同色阶，单独一行不撑宽胶囊。 */
/* 卡片内今日成本/余额：标签弱化为卡片主色的淡版，数字用卡片主色加粗，
   在彩色淡底上也能和标题同色系、形成「标签 → 数字」的清晰层级。 */
.sp-provider-finance {
  gap: 0.625rem;
  font-variant-numeric: tabular-nums;
}

.sp-finance-item {
  display: inline-flex;
  align-items: baseline;
  gap: 0.2rem;
}

.sp-finance-item em {
  font-style: normal;
  font-size: 0.6875rem;
  color: inherit;
  opacity: 0.7;
}

.sp-finance-item b {
  font-size: 0.75rem;
  font-weight: 700;
  color: inherit;
}

/* 余额告急：红色压过卡片主色，和供应商管理页的低余额警示一致。 */
.sp-finance-item b.is-low {
  color: var(--sp-red);
}

.sp-platform-badge {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  border-width: 1px;
  border-radius: 0.3rem;
  padding: 0.08rem 0.35rem;
  font-size: 0.625rem;
  font-weight: 700;
  line-height: 1rem;
}

.sp-account-key {
  max-width: 14rem;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 上游账号列第三行的「上游分组」。它是辅助信息，字号压到 11px、标签用 --sp-muted，
   分组名保持正文色以便一眼扫到；长分组名交给 name 元素省略号截断，完整值挂在 title 上。 */
.sp-account-upstream-group {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.15rem;
  font-size: 0.6875rem;
  line-height: 1.15rem;
}

.sp-account-upstream-group-label {
  flex: 0 0 auto;
  color: var(--sp-muted);
}

.sp-account-upstream-group-name {
  min-width: 0;
  overflow: hidden;
  color: var(--sp-text);
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 上游账号名与分组名对不上：只把分组名和那句提示染成警告色，标签保持 --sp-muted。
   整行全染会在宽表格里糊成一片色块，反而不容易扫到是哪一行出问题。
   提示文字 flex: 0 0 auto 保证它不被长分组名挤掉（分组名那边才负责省略号）。 */
.sp-account-upstream-group.is-mismatch .sp-account-upstream-group-name,
.sp-account-upstream-group-warn {
  color: var(--sp-amber);
}

.sp-account-upstream-group-warn {
  flex: 0 0 auto;
  font-weight: 700;
  /* CJK 默认允许字间换行，这里必须锁死：否则列一窄就会断成「与账号名不 / 一致」两行。 */
  white-space: nowrap;
}

.sp-provider-dot {
  box-shadow: 0 0 0 4px color-mix(in srgb, currentColor 10%, transparent);
}

.sp-account-code,
.sp-local-status,
.sp-test-status,
.sp-match-badge {
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--sp-soft);
  border-radius: 0.4rem;
  padding: 0.22rem 0.5rem;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.2;
}

.sp-account-groups {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
}

/* 「默认」标记跟在所属分组的徽标后面（同一行、同一换行节奏）。
   刻意用 <small> 而不是 <span>：本页 spec 断言 `.sp-account-groups > span` 恰好等于徽标数。 */
.sp-account-group-default-tag {
  display: inline-flex;
  align-items: center;
  padding: 0.1rem 0.4rem;
  border: 1px solid color-mix(in srgb, var(--sp-green) 38%, var(--sp-line));
  border-radius: 0.375rem;
  background: color-mix(in srgb, var(--sp-green) 12%, var(--sp-panel));
  color: var(--sp-green);
  font-size: 0.68rem;
  font-weight: 700;
  line-height: 1.4;
}

.sp-account-group-stack {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.sp-upstream-group-deleted {
  display: inline-flex;
  align-items: center;
  width: fit-content;
  max-width: 100%;
  color: var(--sp-red);
  font-size: 0.72rem;
  font-weight: 700;
  line-height: 1.2;
  padding: 0.18rem 0.5rem;
  border: 1px solid color-mix(in srgb, var(--sp-red) 28%, var(--sp-line));
  border-radius: 999px;
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
}

.sp-account-code,
.sp-account-number,
.sp-account-rate {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.sp-account-code {
  text-transform: lowercase;
}

.sp-match-badge.matched {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-match-badge.unmatched {
  color: var(--sp-muted);
}

.sp-match-badge.conflict {
  border-color: color-mix(in srgb, var(--sp-amber) 32%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-local-account-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
}

/* 第一行把「已匹配」与「上游已改名」提示放在同一行，第二行账号名，第三行备注。 */
.sp-local-account-badge-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.3rem;
  max-width: 100%;
}

.sp-local-account-cell strong {
  max-width: 11rem;
  overflow: hidden;
  color: var(--sp-text);
  font-size: 0.8125rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-account-number,
.sp-account-rate {
  font-size: 0.8125rem;
  font-weight: 700;
}

.sp-account-number {
  color: var(--sp-text);
}

.sp-priority-cell {
  display: inline-flex;
  min-width: 3.75rem;
  align-items: center;
}

.sp-priority-trigger {
  min-width: 2.75rem;
  border: 1px solid transparent;
  border-radius: 0.4rem;
  padding: 0.25rem 0.45rem;
  background: transparent;
  cursor: pointer;
  text-align: center;
  transition: border-color 140ms ease, background-color 140ms ease, color 140ms ease;
}

.sp-priority-trigger:hover,
.sp-priority-trigger:focus-visible {
  border-color: color-mix(in srgb, var(--sp-green) 32%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
  outline: none;
}

.sp-priority-trigger:disabled {
  cursor: wait;
  opacity: 0.55;
}

.sp-priority-input {
  width: 4.5rem;
}

.sp-priority-input :deep(.input) {
  min-height: 2rem;
  padding: 0.3rem 0.45rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.8125rem;
  font-weight: 700;
  text-align: center;
}

.sp-local-status.good {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-local-status.bad {
  border-color: color-mix(in srgb, var(--sp-red) 24%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
  color: var(--sp-red);
}

.sp-local-status.neutral,
.sp-test-status.neutral {
  color: var(--sp-muted);
}

/* 本地账号状态列只放状态徽标；备注已移到本地账号列第三行。 */
.sp-local-status-cell {
  display: grid;
  justify-items: start;
  gap: 0.3rem;
}

/* 本地账号列第三行的备注印章：方角 + 实边 + 淡底 + 加粗微字距，与悬浮标签同形态。
   色值取比页面主橙（--sp-orange = #ea580c）更深一档的橙，不能直接改 --sp-orange ——
   那是页面级变量，状态徽标和工具栏按钮共用。
   单行显示，超出用省略号收尾，完整内容由整格 hover 的悬浮标签展示，不撑高表格行。 */
.sp-account-remark {
  display: block;
  overflow: hidden;
  max-width: 100%;
  border: 1px solid #c2410c;
  border-radius: 0.125rem;
  padding: 0.18rem 0.45rem;
  background: color-mix(in srgb, #c2410c 14%, var(--sp-panel));
  color: #c2410c;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-local-account-remark-line {
  max-width: min(11rem, 100%);
}

/* 暗色下深橙会糊进深色面板（--sp-panel = #1f2937），换成亮橙才谈得上「明显」。 */
.dark .sp-account-remark {
  border-color: #fb923c;
  background: color-mix(in srgb, #fb923c 20%, var(--sp-panel));
  color: #fb923c;
}

/* 整格 hover 触发区：撑满单元格宽度、上下扩一点命中范围，但不改变行高。
   备注浮层 Teleport 到 body 后拿不到 .supplier-management-page 的 --sp-* 变量，
   因此全部使用明确色值兜底，与列内橙色印章保持一致。 */
.sp-local-account-hover-zone,
.sp-local-status-cell {
  width: 100%;
  padding-block: 0.35rem;
  margin-block: -0.35rem;
}

/* 悬浮框做成与列内印章同形态的标签：方角 + 实边 + 淡底 + 加粗微字距，
   只放完整备注文本、不加标题与卡片分层，长备注照常换行不撑高表格行。 */
.sp-remark-hover-popover {
  position: fixed;
  z-index: 10000;
  width: max-content;
  max-width: min(22rem, calc(100vw - 2rem));
  border: 1px solid #c2410c;
  border-radius: 0.125rem;
  padding: 0.32rem 0.6rem;
  background: color-mix(in srgb, #c2410c 14%, #fff7ed);
  box-shadow: 0 4px 12px -4px rgba(15, 23, 42, 0.16);
  color: #c2410c;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  line-height: 1.45;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.dark .sp-remark-hover-popover {
  border-color: #fb923c;
  background: color-mix(in srgb, #fb923c 20%, #1f2937);
  color: #fb923c;
}

.sp-test-status {
  font-weight: 700;
}

button.sp-test-status.failed {
  cursor: pointer;
  transition: filter 140ms ease, transform 140ms ease;
}

button.sp-test-status.failed:hover {
  filter: brightness(0.96);
  transform: translateY(-1px);
}

.sp-test-status.testing {
  border-color: color-mix(in srgb, #2563eb 28%, var(--sp-line));
  background: color-mix(in srgb, #2563eb 8%, var(--sp-panel));
  color: #2563eb;
}

.sp-test-status.success {
  border-color: color-mix(in srgb, var(--sp-green) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-test-status.failed {
  border-color: color-mix(in srgb, var(--sp-red) 28%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel));
  color: var(--sp-red);
}

.sp-test-error-dialog {
  display: grid;
  gap: 0.875rem;
}

.sp-test-error-meta {
  display: grid;
  grid-template-columns: 6.5rem 1fr;
  gap: 0.5rem;
  align-items: baseline;
  min-width: 0;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-test-error-meta strong {
  overflow: hidden;
  color: var(--sp-text);
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-test-error-message {
  max-height: 20rem;
  overflow: auto;
  border: 1px solid color-mix(in srgb, var(--sp-red) 24%, var(--sp-line));
  border-radius: 0.625rem;
  padding: 0.875rem;
  background: color-mix(in srgb, var(--sp-red) 6%, var(--sp-panel-2));
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.75rem;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
}

.sp-account-test-times,
.sp-detail-test-times {
  display: grid;
  gap: 0.25rem;
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.35;
}

.sp-account-test-times span,
.sp-detail-test-times span {
  display: flex;
  gap: 0.375rem;
  white-space: nowrap;
}

.sp-account-test-times em,
.sp-detail-test-times em {
  min-width: 3.5rem;
  color: color-mix(in srgb, var(--sp-muted) 78%, transparent);
  font-style: normal;
}

.sp-account-test-times .sp-guard-test-time,
.sp-detail-test-times .sp-guard-test-time {
  color: var(--sp-cyan);
}

.sp-account-test-times .sp-guard-test-time em,
.sp-detail-test-times .sp-guard-test-time em {
  color: color-mix(in srgb, var(--sp-cyan) 72%, var(--sp-text));
}

.sp-account-test-times .sp-guard-test-time strong,
.sp-detail-test-times .sp-guard-test-time strong {
  font-weight: 700;
}

.sp-account-test-times .sp-guard-test-time.is-stale,
.sp-account-test-times .sp-guard-test-time.is-stale em,
.sp-detail-test-times .sp-guard-test-time.is-stale,
.sp-detail-test-times .sp-guard-test-time.is-stale em {
  color: var(--sp-amber, #d97706);
}

.sp-account-test-times .sp-guard-test-time.is-stale strong,
.sp-detail-test-times .sp-guard-test-time.is-stale strong {
  padding: 0 0.3125rem;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 38%, var(--sp-line));
  border-radius: 0.375rem;
  background: color-mix(in srgb, var(--sp-amber) 14%, transparent);
  color: var(--sp-amber, #d97706);
}

.sp-test-status-cell {
  display: grid;
  justify-items: start;
  gap: 0.25rem;
}

.sp-test-result-line {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

/* 结果列的耗时与近 1h 统计原来是 0.625rem 通铺，字太小且主次不分：
   「用时 / 近1h / 均」这类说明文字退一档，真正要读的数字（2.2s / 93% / 2.4s）放大一档。
   列宽是 min-w-[120px] 且表格 overflow-x: auto，放大后列会被内容自然撑开，不会被压窄。 */
.sp-test-latency {
  color: var(--sp-cyan);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.sp-test-latency strong {
  font-size: 0.875rem;
  font-weight: 700;
}

.sp-test-recent {
  display: flex;
  align-items: baseline;
  gap: 0.3125rem;
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.sp-recent-label {
  color: var(--sp-muted);
}

.sp-recent-rate strong {
  font-size: 0.875rem;
  font-weight: 700;
}

.sp-recent-rate.good {
  color: var(--sp-green);
}

.sp-recent-rate.warn {
  color: var(--sp-amber);
}

.sp-recent-rate.bad {
  color: var(--sp-red);
}

.sp-recent-avg {
  color: var(--sp-cyan);
}

.sp-recent-avg strong {
  font-size: 0.8125rem;
  font-weight: 700;
}

.sp-detail-test-result {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
}

/* 守护连续成功/失败：连续次数才是第一眼要看的信息，所以让数字当主角、说明文字退到背景。
   只放大数字不放大整句，是因为「测试结果」列只有 min-w-[120px]，整句放大会撑宽列或换行。
   失败与成功必须同款处理，否则只放大成功会让更该被看见的失败反而变弱。 */
.sp-guard-failure-hint,
.sp-guard-success-hint {
  display: inline-flex;
  align-items: baseline;
  gap: 0.25rem;
  padding: 0.0625rem 0.4375rem;
  border-radius: 9999px;
  font-size: 0.625rem;
  line-height: 1.1;
  white-space: nowrap;
}

.sp-guard-failure-hint em,
.sp-guard-success-hint em {
  font-style: normal;
  font-weight: 500;
  opacity: 0.8;
}

.sp-guard-failure-hint strong,
.sp-guard-success-hint strong {
  font-size: 0.875rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sp-guard-failure-hint {
  border: 1px solid color-mix(in srgb, var(--sp-red) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 10%, var(--sp-panel));
  color: var(--sp-red, #dc2626);
}

button.sp-guard-failure-hint {
  cursor: pointer;
  transition: filter 140ms ease, transform 140ms ease;
}

button.sp-guard-failure-hint:hover {
  filter: brightness(0.96);
  transform: translateY(-1px);
}

.sp-guard-success-hint {
  border: 1px solid color-mix(in srgb, var(--sp-green) 40%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 14%, var(--sp-panel));
  color: var(--sp-green, #16a34a);
}

.sp-guard-failure-dialog {
  display: grid;
  gap: 0.875rem;
  padding: 0.1rem 0.05rem 0.25rem;
}

.sp-guard-failure-summary {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  overflow: hidden;
  min-width: 0;
  border: 1px solid color-mix(in srgb, var(--sp-red) 22%, var(--sp-line));
  border-radius: 0.875rem;
  padding: 0.9rem 1rem;
  background:
    radial-gradient(circle at 100% 0%, color-mix(in srgb, var(--sp-red) 13%, transparent), transparent 46%),
    linear-gradient(135deg, color-mix(in srgb, var(--sp-red) 8%, var(--sp-panel-2)), var(--sp-panel));
  box-shadow: var(--sp-shadow);
}

.sp-guard-failure-summary::after {
  content: "";
  position: absolute;
  top: -4rem;
  right: -4rem;
  width: 10rem;
  height: 10rem;
  border-radius: 9999px;
  background: radial-gradient(circle, color-mix(in srgb, var(--sp-red) 18%, transparent), transparent 70%);
  pointer-events: none;
}

.sp-guard-failure-identity,
.sp-guard-failure-counter {
  position: relative;
  z-index: 1;
  display: grid;
  gap: 0.2rem;
  min-width: 0;
}

.sp-guard-failure-identity {
  flex: 1 1 auto;
}

.sp-guard-failure-kicker,
.sp-guard-failure-counter span {
  color: var(--sp-muted);
  font-size: 0.625rem;
  font-weight: 800;
  letter-spacing: 0.1em;
}

.sp-guard-failure-name {
  overflow: hidden;
  color: var(--sp-text);
  font-size: 0.95rem;
  font-weight: 800;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-guard-failure-counter {
  flex: 0 0 auto;
  justify-items: end;
  padding-left: 0.9rem;
  border-left: 1px solid color-mix(in srgb, var(--sp-red) 16%, var(--sp-line));
}

.sp-guard-failure-counter strong {
  display: flex;
  align-items: baseline;
  justify-content: flex-end;
  color: var(--sp-red);
  font-size: 1.55rem;
  font-weight: 800;
  line-height: 1;
}

.sp-guard-failure-counter small {
  margin-left: 0.15rem;
  color: var(--sp-muted);
  font-size: 0.6875rem;
  font-weight: 700;
}

.sp-guard-failure-state {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-height: 9rem;
  border: 1px dashed color-mix(in srgb, var(--sp-muted) 30%, var(--sp-line));
  border-radius: 0.75rem;
  padding: 0.85rem 0.95rem;
  background: color-mix(in srgb, var(--sp-muted) 5%, var(--sp-panel-2));
  color: var(--sp-muted);
  font-size: 0.8125rem;
  line-height: 1.55;
}

.sp-guard-failure-spinner {
  width: 0.875rem;
  height: 0.875rem;
  flex: 0 0 auto;
  border: 2px solid color-mix(in srgb, var(--sp-red) 30%, transparent);
  border-top-color: var(--sp-red);
  border-radius: 9999px;
  animation: sp-guard-failure-spin 700ms linear infinite;
}

.sp-guard-failure-state.is-error {
  border-color: color-mix(in srgb, var(--sp-red) 38%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 7%, var(--sp-panel-2));
  color: var(--sp-red);
}

.sp-guard-failure-table-wrap {
  min-height: clamp(18rem, 52vh, 28rem);
  max-height: clamp(26rem, 70vh, 42rem);
  overflow: auto;
  overscroll-behavior: contain;
  border: 1px solid color-mix(in srgb, var(--sp-line) 88%, var(--sp-red));
  border-radius: 0.8rem;
  background: var(--sp-panel);
  scrollbar-gutter: stable;
}

.sp-guard-failure-table {
  --guard-failure-grid: 9.5rem minmax(9rem, 1fr) 6.8rem 8.5rem minmax(14rem, 2fr);
  width: 100%;
  min-width: 54rem;
  display: block;
  border: 0;
}

.sp-guard-failure-table-head {
  display: grid;
  grid-template-columns: var(--guard-failure-grid);
  align-items: start;
  position: sticky;
  top: 0;
  z-index: 1;
}

.sp-guard-failure-table-head > span {
  display: block;
  padding: 0.7rem 0.8rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 82%, var(--sp-red));
  background: linear-gradient(180deg, var(--sp-panel), var(--sp-panel-2));
  color: var(--sp-muted);
  font-size: 0.6875rem;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-align: left;
  white-space: nowrap;
}

.sp-guard-failure-table-head > span:first-child {
  padding-left: 1rem;
}

.sp-guard-failure-table-head > span:last-child {
  padding-right: 1rem;
}

.sp-guard-failure-table-head > span.is-center,
.sp-guard-failure-row > div.is-center {
  text-align: center;
}

.sp-guard-failure-table-body {
  display: block;
}

.sp-guard-failure-row {
  display: grid;
  grid-template-columns: var(--guard-failure-grid);
  align-items: start;
}

.sp-guard-failure-row > div {
  display: block;
  padding: 0.75rem 0.8rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 78%, transparent);
  vertical-align: top;
}

.sp-guard-failure-row > div:first-child {
  padding-left: 1rem;
}

.sp-guard-failure-row > div:last-child {
  padding-right: 1rem;
}

.sp-guard-failure-row:last-child > div {
  border-bottom: 0;
}

.sp-guard-failure-row:nth-child(2n) {
  background: color-mix(in srgb, var(--sp-red) 2%, transparent);
}

.sp-guard-failure-row:hover {
  background: color-mix(in srgb, var(--sp-red) 6%, var(--sp-panel));
}

.sp-guard-failure-time {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  color: var(--sp-text);
  font-size: 0.8125rem;
  font-weight: 700;
  white-space: nowrap;
}

.sp-guard-failure-latest {
  padding: 0.1rem 0.35rem;
  border: 1px solid color-mix(in srgb, var(--sp-red) 26%, var(--sp-line));
  border-radius: 9999px;
  background: color-mix(in srgb, var(--sp-red) 8%, transparent);
  color: var(--sp-red);
  font-size: 0.625rem;
  font-weight: 800;
  line-height: 1.35;
}

.sp-guard-failure-model {
  display: inline-block;
  max-width: 14rem;
  overflow: hidden;
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.72rem;
  text-overflow: ellipsis;
  vertical-align: top;
  white-space: nowrap;
}

.sp-guard-failure-empty {
  color: var(--sp-dim);
}

.sp-guard-failure-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 3rem;
  border: 1px solid color-mix(in srgb, var(--sp-red) 30%, var(--sp-line));
  border-radius: 9999px;
  padding: 0.14rem 0.45rem;
  background: color-mix(in srgb, var(--sp-red) 9%, transparent);
  color: var(--sp-red);
  font-size: 0.6875rem;
  font-weight: 700;
}

.sp-guard-failure-action {
  display: inline-flex;
  align-items: center;
  border: 1px solid color-mix(in srgb, var(--sp-muted) 26%, var(--sp-line));
  border-radius: 9999px;
  padding: 0.14rem 0.45rem;
  color: var(--sp-muted);
  font-size: 0.6875rem;
  font-weight: 600;
  white-space: nowrap;
}

.sp-guard-failure-action.is-disabled {
  border-color: color-mix(in srgb, var(--sp-amber) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 9%, transparent);
  color: var(--sp-amber);
}

.sp-guard-failure-action.is-recovered {
  border-color: color-mix(in srgb, var(--sp-green) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 9%, transparent);
  color: var(--sp-green);
}

.sp-guard-failure-detail {
  margin: 0;
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.7rem;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.sp-guard-failure-hint-text {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  margin: 0;
  padding: 0.7rem 0.8rem;
  border: 1px dashed color-mix(in srgb, var(--sp-muted) 28%, var(--sp-line));
  border-radius: 0.7rem;
  background: color-mix(in srgb, var(--sp-muted) 4%, var(--sp-panel-2));
  color: var(--sp-muted);
  font-size: 0.6875rem;
  line-height: 1.55;
}

@keyframes sp-guard-failure-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 480px) {
  .sp-guard-failure-summary {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.75rem;
  }

  .sp-guard-failure-counter {
    justify-items: start;
    padding-left: 0;
    border-left: 0;
  }

  .sp-guard-failure-counter strong {
    justify-content: flex-start;
  }
}

.sp-account-muted {
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-account-row-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem;
}

.sp-account-row-actions .sp-button {
  flex: 0 0 auto;
}

.sp-account-row-actions .sp-account-action-test {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 9%, var(--sp-panel));
  color: var(--sp-blue);
}

.sp-account-row-actions .sp-account-action-edit {
  border-color: color-mix(in srgb, var(--sp-amber) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 9%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-account-row-actions .sp-account-action-binding {
  border-color: color-mix(in srgb, var(--sp-green) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 9%, var(--sp-panel));
  color: var(--sp-green);
}

.sp-account-row-actions .sp-account-action-test:hover,
.sp-account-row-actions .sp-account-action-edit:hover,
.sp-account-row-actions .sp-account-action-binding:hover,
.sp-account-row-actions .sp-account-more:hover {
  background: color-mix(in srgb, currentColor 14%, var(--sp-panel));
}

.sp-account-more {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}

/* 展开中给触发器一个持续可见的状态：下拉面板是 fixed 定位、与按钮隔着整个表格，
   没有这条的话用户点完就分不清当前展开的是哪一行。 */
.sp-account-more[aria-expanded='true'] {
  border-color: color-mix(in srgb, var(--sp-blue) 42%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-blue) 9%, var(--sp-panel));
  color: var(--sp-blue);
}

/* 下拉面板 Teleport 到 body，页面根节点上的 --sp-* 在面板里取不到，
   所以在面板自身上声明一套兜底变量（与 .sp-group-action-menu 保持同一套值）。 */
:global(.sp-account-action-menu) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-panel-3: #f3f4f6;
  --sp-line: #e5e7eb;
  --sp-soft: #f1f5f9;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-dim: #94a3b8;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16a34a;
  --sp-amber: #d97706;
  --sp-orange: #ea580c;
  --sp-red: #dc2626;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  color: var(--sp-text);
}

:global(.dark .sp-account-action-menu) {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-panel-3: #374151;
  --sp-line: #374151;
  --sp-soft: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  --sp-dim: #6b7280;
  color: var(--sp-text);
}

.sp-account-action-menu {
  display: flex;
  width: 12.5rem;
  flex-direction: column;
  padding: 0.375rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel);
  box-shadow: 0 0.875rem 2.25rem rgba(15, 23, 42, 0.18);
}

.sp-account-action-item {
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

.sp-account-action-item:hover {
  background: color-mix(in srgb, var(--sp-cyan) 8%, transparent);
  color: var(--sp-text);
}

.sp-account-action-item:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.sp-account-action-item.danger {
  color: var(--sp-red);
}

.sp-account-action-item.danger:hover {
  background: color-mix(in srgb, var(--sp-red) 9%, transparent);
  color: var(--sp-red);
}

.sp-account-action-divider {
  margin: 0.375rem 0;
  border-top: 1px solid var(--sp-line);
}

/* 收进下拉的动作沿用原来的语义色：从描边按钮变成文字项后只保留文字颜色。
   快捷改名用玫红 #db2777 —— 不能用 --sp-cyan：本页里 --sp-cyan 的值是 #3b82f6（蓝），
   与「测试账号」的 --sp-blue #2563eb 几乎同色，而两者在面板里仍然相邻，
   等于让新入口跟一个不相关的入口撞色。该入口在面板里的位置是「恢复状态」与「复制账号」之间，
   取一个跟上下邻居都拉得开的色相；常见色相（蓝/琥珀/紫/橙/绿/红/青/靛）大多已被其它入口占掉，
   玫红是剩下的最优解。硬编码色值与本列 recover(#0d9488)、platform(#4f46e5) 的写法一致。 */
/* 与工具栏、分组管理页、任务中心的同名入口同色（橙）。 */
.sp-account-action-menu .sp-account-action-election-log {
  color: var(--sp-orange);
}

.sp-account-action-menu .sp-account-action-recover {
  color: #0d9488;
}

.sp-account-action-menu .sp-account-action-rename {
  color: #db2777;
}

.sp-account-action-menu .sp-account-action-copy {
  color: var(--sp-violet);
}

.sp-account-action-menu .sp-account-action-platform {
  color: #4f46e5;
}

.sp-account-action-menu .sp-account-action-health {
  color: var(--sp-cyan);
}

/* 「分组默认账号」用绿：面板里已占掉 election(橙)/recover(teal)/rename(玫红)/copy(紫)/
   platform(靛)/health(青)/view(灰)/delete(红)，绿是剩下唯一没被占的色相；
   它落在「配置业务平台」(靛) 与「删除」(红) 之间，与上下邻居都拉得开。 */
.sp-account-action-menu .sp-account-action-default {
  color: var(--sp-green);
}

/* ---- 分组默认账号弹窗 ---- */
/* BaseDialog Teleport 到 body ⇒ 页面根节点上的 --sp-* 在弹窗里取不到。
   这里单独成块、不并进下面那组：那组选择器被多个 spec 逐字断言。
   取值直接对齐 .supplier-management-page 本身，不另起一套色。 */
:global(.modal-content:has(.sp-group-default-account-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-line: #e5e7eb;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-green: #16a34a;
  --sp-red: #dc2626;
}

:global(.dark .modal-content:has(.sp-group-default-account-dialog)) {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-line: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  /* 深色规则不从浅色规则继承（是同一元素的两条规则），语义色必须显式重声明。 */
  --sp-green: #16a34a;
  --sp-red: #dc2626;
}

.sp-group-default-account-dialog {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.sp-group-default-account-lead {
  margin: 0;
  color: var(--sp-text);
  font-size: 0.85rem;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.sp-group-default-account-hint {
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.76rem;
  line-height: 1.5;
}

.sp-group-default-account-list {
  display: flex;
  flex-direction: column;
  gap: 0.375rem;
  margin-top: 0.125rem;
}

.sp-group-default-account-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.5rem 0.625rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.625rem;
  background: var(--sp-panel-2);
}

.sp-group-default-account-row.is-default {
  border-color: color-mix(in srgb, var(--sp-green) 45%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 8%, var(--sp-panel-2));
}

.sp-group-default-account-action {
  flex: none;
  padding: 0.3rem 0.7rem;
  border: 1px solid color-mix(in srgb, var(--sp-green) 45%, var(--sp-line));
  border-radius: 0.5rem;
  background: transparent;
  color: var(--sp-green);
  font-size: 0.75rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 140ms ease, border-color 140ms ease, color 140ms ease;
}

.sp-group-default-account-action:hover:not(:disabled) {
  background: color-mix(in srgb, var(--sp-green) 14%, transparent);
}

/* 已是默认的那一行，按钮语义反转成「取消」—— 用红色提示这是撤销动作，
   而不是继续沿用绿色让人以为还能再设一次。 */
.sp-group-default-account-action.is-default {
  border-color: var(--sp-line);
  color: var(--sp-muted);
}

.sp-group-default-account-action.is-default:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-red) 35%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-red) 10%, transparent);
  color: var(--sp-red);
}

.sp-group-default-account-action:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

/* 备注维护弹窗。BaseDialog 会 Teleport 到 body，取不到 .supplier-management-page 上的
   --sp-* 变量，所以在 modal-content 上显式兜底一份（否则弹窗内的 sp-button 会退回浅色）。 */
:global(.modal-content:has(.sp-account-remark-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f9fafb;
  --sp-line: #e5e7eb;
  --sp-soft: #f1f5f9;
  --sp-text: #111827;
  --sp-muted: #64748b;
  --sp-cyan: rgb(var(--color-primary-500));
}

:global(.dark .modal-content:has(.sp-account-remark-dialog)) {
  --sp-panel: #1f2937;
  --sp-panel-2: #111827;
  --sp-line: #374151;
  --sp-soft: #374151;
  --sp-text: #f9fafb;
  --sp-muted: #9ca3af;
  --sp-cyan: rgb(var(--color-primary-400));
}

.sp-account-remark-dialog {
  display: grid;
  gap: 1rem;
  padding: 0.15rem 0.05rem 0.25rem;
}

.sp-account-remark-target {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.4rem;
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.8rem;
}

.sp-account-remark-target strong {
  color: var(--sp-text);
  font-size: 0.9rem;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.sp-local-create-platform-hint {
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.8rem;
  line-height: 1.5;
}

.sp-local-create-platform-hint.is-required {
  color: var(--sp-danger, #dc2626);
}

:global(.modal-content:has(.sp-guard-failure-dialog)),
:global(.modal-content:has(.sp-alert-detail-dialog)),
:global(.modal-content:has(.sp-business-platform-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f5f8fc;
  --sp-panel-3: #eef3f9;
  --sp-line: #d7e2ef;
  --sp-soft: #e8eef6;
  --sp-text: #152238;
  --sp-muted: #5f7088;
  --sp-dim: #8a99ad;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-blue: #1d4ed8;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  border-color: #c9d7e8;
  background:
    radial-gradient(circle at 12% 0%, color-mix(in srgb, #2563eb 10%, transparent), transparent 36%),
    radial-gradient(circle at 96% 8%, color-mix(in srgb, #0ea5e9 8%, transparent), transparent 30%),
    #ffffff;
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-guard-failure-dialog)),
:global(.dark .modal-content:has(.sp-alert-detail-dialog)),
:global(.dark .modal-content:has(.sp-business-platform-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  --sp-dim: #75849a;
  --sp-cyan: rgb(var(--color-primary-400));
  --sp-blue: #60a5fa;
  /* 语义色必须在这里重声明：弹窗 Teleport 到 body 后取不到 .supplier-management-page 上的值，
     而深色规则不会从浅色规则继承（是同一元素的两条规则，只有显式声明才生效）。
     取值与浅色组一致，保证弹窗内的告警标签与页面内同色。 */
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  border-color: #3b4b64;
  background:
    radial-gradient(circle at 10% 0%, color-mix(in srgb, #3b82f6 16%, transparent), transparent 34%),
    radial-gradient(circle at 94% 10%, color-mix(in srgb, #0ea5e9 12%, transparent), transparent 30%),
    #172033;
  color: var(--sp-text);
}

:global(.modal-content:has(.sp-business-platform-dialog) .modal-footer) {
  gap: 0.75rem;
  border-top-color: color-mix(in srgb, #2563eb 16%, var(--sp-line));
  background: linear-gradient(
    90deg,
    color-mix(in srgb, #2563eb 7%, var(--sp-panel)),
    color-mix(in srgb, #0ea5e9 5%, var(--sp-panel))
  );
}

:global(.dark .modal-content:has(.sp-business-platform-dialog) .modal-footer) {
  border-top-color: color-mix(in srgb, #60a5fa 18%, var(--sp-line));
  background: linear-gradient(
    90deg,
    color-mix(in srgb, #3b82f6 12%, var(--sp-panel)),
    color-mix(in srgb, #0ea5e9 8%, var(--sp-panel))
  );
}

.sp-business-platform-dialog {
  display: grid;
  gap: 1rem;
  padding: 0.15rem 0.05rem 0.25rem;
}

.sp-business-platform-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  margin: 0;
}

.sp-business-platform-summary > div,
.sp-business-platform-field {
  display: grid;
  gap: 0.35rem;
}

.sp-business-platform-summary > div {
  min-width: 0;
  border: 1px solid color-mix(in srgb, #2563eb 14%, var(--sp-line));
  border-radius: 0.75rem;
  padding: 0.8rem 0.9rem;
  background:
    linear-gradient(180deg, color-mix(in srgb, #2563eb 6%, var(--sp-panel)), var(--sp-panel-2));
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.55);
}

.sp-business-platform-summary dt,
.sp-business-platform-field > span {
  color: var(--sp-muted);
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.01em;
}

.sp-business-platform-summary dd {
  overflow: hidden;
  margin: 0;
  color: var(--sp-text);
  font-size: 0.92rem;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-business-platform-hint {
  margin: 0;
  border: 1px solid color-mix(in srgb, #0ea5e9 16%, var(--sp-line));
  border-radius: 0.7rem;
  padding: 0.7rem 0.85rem;
  background: color-mix(in srgb, #0ea5e9 7%, var(--sp-panel));
  color: var(--sp-muted);
  font-size: 0.8rem;
  line-height: 1.55;
}

.sp-business-platform-cancel,
.sp-business-platform-save {
  display: inline-flex;
  min-height: 2.5rem;
  min-width: 5.5rem;
  align-items: center;
  justify-content: center;
  border-radius: 0.55rem;
  padding: 0.5rem 0.95rem;
  font-size: 0.875rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease, box-shadow 0.15s ease, opacity 0.15s ease;
}

.sp-business-platform-cancel {
  border: 1px solid #c5d0de;
  background: #f8fafc;
  color: #334155;
}

.sp-business-platform-cancel:hover:not(:disabled) {
  border-color: #94a3b8;
  background: #eef2f7;
  color: #0f172a;
}

.sp-business-platform-save {
  border: 1px solid #1d4ed8;
  background: linear-gradient(135deg, #2563eb, #1d4ed8 58%, #0f766e);
  color: #ffffff;
  box-shadow: 0 0.4rem 0.9rem rgba(37, 99, 235, 0.28);
}

.sp-business-platform-save:hover:not(:disabled) {
  border-color: #1e40af;
  background: linear-gradient(135deg, #1d4ed8, #1e40af 58%, #0f766e);
  color: #ffffff;
  box-shadow: 0 0.45rem 1rem rgba(29, 78, 216, 0.34);
}

.sp-business-platform-cancel:disabled,
.sp-business-platform-save:disabled {
  cursor: not-allowed;
  opacity: 0.55;
  box-shadow: none;
}

:global(.dark .modal-content:has(.sp-business-platform-dialog) .sp-business-platform-cancel) {
  border-color: #46576f;
  background: #243249;
  color: #dbe7f5;
}

:global(.dark .modal-content:has(.sp-business-platform-dialog) .sp-business-platform-cancel:hover:not(:disabled)) {
  border-color: #64748b;
  background: #2c3a51;
  color: #ffffff;
}

:global(.dark .modal-content:has(.sp-business-platform-dialog) .sp-business-platform-save) {
  border-color: #3b82f6;
  background: linear-gradient(135deg, #3b82f6, #2563eb 58%, #0e7490);
  color: #ffffff;
}

/* ===== 编辑账号绑定：分组区域自适应放大 =====
   GroupSelector 内部把列表固定在 128px 高，分组一多只能在那 128px 里滚。
   这里在页面层把弹窗撑高，再沿 flex 链（.modal-body → 弹窗内容 → 分组容器 → GroupSelector 根节点）
   把剩余高度传给列表，让它自己吃掉可用空间。

   两个必须遵守的约束：
   1) 只给 .modal-content 设 max-height、不设 height —— 分组少时弹窗仍随内容收缩，
      分组多时才撑到上限，不会留一大片空白。
   2) BaseDialog 走 Teleport，祖先链在 body 下；整条选择器都要包进 :global()，
      否则 [data-v] 会被挂到 .modal-content 上（那是 BaseDialog 的 scope，本页面匹配不到）。 */
:global(.modal-content:has(.sp-account-binding-dialog)) {
  /* 这个弹窗此前没有兜底：Teleport 到 body 后 --sp-* 全部拿不到，
     .sp-account-binding-summary 的 border/background 实测直接失效（borderTopWidth=0px、
     background=rgba(0,0,0,0)）。按 AGENTS.md「弹窗必须自行声明兜底变量」补一份。 */
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #eef2f7;
  --sp-line: #d7e0ea;
  --sp-soft: #e8eef5;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-dim: #8a99ad;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
  max-height: min(88dvh, 820px);
}

:global(.dark .modal-content:has(.sp-account-binding-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  --sp-dim: #75849a;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  border-color: #3b4b64;
}

:global(.modal-content:has(.sp-account-binding-dialog) .modal-body) {
  display: flex;
  min-height: 0;
  flex-direction: column;
}

.sp-account-binding-dialog {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
  gap: 1rem;
}

.sp-account-binding-picker {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

/* GroupSelector 的根节点没有类名，用子选择器精确命中第一层，避免波及内部其它 div */
.sp-account-binding-picker :deep(> div) {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

/* GroupSelector 内部的分组列表容器（.grid.grid-cols-2 是它的稳定特征）。
   ⚠️ 别用列表那个 Tailwind 高度上限类名做选择器：SupplierLocalDataViews.spec.ts 有一条
   守卫断言禁止本页源码出现该前缀（产品决策：账号表的分组列不得被截断），
   连注释里写出来都会撞红。改用 grid-cols-2 定位，效果相同。 */
.sp-account-binding-picker :deep(.grid.grid-cols-2) {
  max-height: none;
  min-height: 11rem;
  flex: 1;
}

@media (max-width: 640px) {
  :global(.modal-content:has(.sp-account-binding-dialog)) {
    max-height: 92dvh;
  }

  .sp-account-binding-picker :deep(.grid.grid-cols-2) {
    min-height: 8rem;
  }
}

.sp-account-binding-summary {
  position: relative;
  overflow: hidden;
  display: grid;
  gap: 0.75rem;
  padding: 1rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.65rem;
  background: var(--sp-panel-2);
}

.sp-account-binding-accent {
  position: absolute;
  inset: 0 0 auto;
  height: 0.2rem;
}

.sp-account-binding-selected-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.sp-account-binding-selected-head > span {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-account-binding-selected-groups {
  display: flex;
  min-height: 2rem;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.sp-account-binding-primary {
  display: inline-flex;
  min-width: 7rem;
  min-height: 2.5rem;
  align-items: center;
  justify-content: center;
  border: 1px solid transparent;
  border-radius: 0.5rem;
  padding: 0.5rem 0.875rem;
  font-size: 0.875rem;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.sp-account-binding-primary:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.sp-account-binding-empty {
  border: 1px dashed var(--sp-line);
  border-radius: 0.6rem;
  padding: 0.7rem 0.8rem;
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.5;
}

.sp-account-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.375rem;
}

.sp-account-empty strong {
  color: var(--sp-text);
  font-size: 0.9375rem;
}

.sp-account-empty span {
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-account-pagination {
  display: flex;
  min-height: 4.25rem;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  border-top: 1px solid var(--sp-line);
  background: var(--sp-panel);
}

.sp-account-page-size {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.5rem;
  padding-left: 1rem;
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

.sp-account-page-size-select {
  width: 5.25rem;
}

.sp-account-page-size-select :deep(.select-trigger) {
  min-height: 2.25rem;
  padding-block: 0.375rem;
}

.sp-account-pagination :deep(.sp-data-pagination),
.sp-account-pagination :deep(> div) {
  border-top: 0;
  background: transparent;
}

/*
  回到顶部悬浮按钮
  z-index 取 40：低于 BaseDialog 的 z-50 与 .sp-overlay 的 z-80，
  弹窗 / 抽屉打开时按钮会被盖住，不会浮在遮罩之上抢焦点。
  纵向居中用 top + 半高偏移，而不是 top: 50% + translateY(-50%)：
  这个按钮的 transform 已被 hover 位移、过渡入场、reduced-motion 三处占用
  （见 .sp-scroll-top:hover、.sp-scroll-top-enter-from 与文件末尾的 reduced-motion 块），
  再叠一个 translateY(-50%) 会被它们覆盖，按钮就会掉到中线下方。
  按钮尺寸固定（媒体查询只改 right），所以半高 1.375rem 是常数。
*/
.sp-scroll-top {
  position: fixed;
  right: 1.5rem;
  top: calc(50% - 1.375rem);
  z-index: 40;
  display: flex;
  width: 2.75rem;
  height: 2.75rem;
  align-items: center;
  justify-content: center;
  padding: 0;
  /* 按钮会压在白色表格卡片上，纯白底 + 灰边框几乎看不见，
     所以用主题强调色描边 + 强调色箭头，靠颜色而不是阴影来区分层次 */
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 32%, var(--sp-line));
  border-radius: 999px;
  background: var(--sp-panel);
  color: var(--sp-cyan);
  box-shadow: var(--sp-shadow), 0 6px 18px rgba(15, 23, 42, 0.18);
  cursor: pointer;
  transition: color 0.18s ease, background-color 0.18s ease, border-color 0.18s ease,
    box-shadow 0.18s ease, transform 0.18s ease;
}

.sp-scroll-top:hover {
  border-color: var(--sp-cyan);
  background: var(--sp-cyan);
  color: #fff;
  box-shadow: var(--sp-shadow), 0 10px 24px color-mix(in srgb, var(--sp-cyan) 30%, transparent);
  transform: translateY(-2px);
}

.sp-scroll-top:focus-visible {
  outline: 2px solid var(--sp-cyan);
  outline-offset: 2px;
}

/* 进度环：外圈提示当前滚动位置，配合箭头让按钮不只是个装饰。
   描边统一走 currentColor，这样 hover 换成强调色底时圆环会自己变成白色 */
.sp-scroll-top-ring {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
}

.sp-scroll-top-ring-track,
.sp-scroll-top-ring-progress {
  fill: none;
  stroke-width: 2;
}

.sp-scroll-top-ring-track {
  stroke: color-mix(in srgb, currentColor 16%, transparent);
}

.sp-scroll-top-ring-progress {
  stroke: currentColor;
  stroke-linecap: round;
  transition: stroke-dashoffset 0.2s linear;
}

.sp-scroll-top-icon {
  width: 1.25rem;
  height: 1.25rem;
  fill: none;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
  transition: transform 0.18s ease;
}

.sp-scroll-top:hover .sp-scroll-top-icon {
  transform: translateY(-2px);
}

.sp-scroll-top-enter-active,
.sp-scroll-top-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.sp-scroll-top-enter-from,
.sp-scroll-top-leave-to {
  opacity: 0;
  transform: translateY(0.5rem) scale(0.92);
}

@media (max-width: 760px) {
  .sp-scroll-top {
    right: 1rem;
  }
}

:global(.modal-content:has(.sp-batch-test-dialog)),
:global(.modal-content:has(.sp-batch-result-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #eef2f7;
  --sp-line: #d7e0ea;
  --sp-soft: #e8eef5;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-dim: #8a99ad;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-batch-test-dialog)),
:global(.dark .modal-content:has(.sp-batch-result-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  --sp-dim: #75849a;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  border-color: #3b4b64;
}

.sp-batch-test-dialog,
.sp-batch-result-dialog {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  overflow: hidden;
  border: 0;
  border-radius: 0;
  padding: 0.15rem 0.1rem 0.35rem;
  background: transparent;
  box-shadow: none;
}

.sp-batch-result-dialog {
  min-height: 0;
  flex: 1 1 auto;
  height: 100%;
  overflow: hidden;
}

.sp-batch-test-dialog {
  /* 弹窗外层已有 BaseDialog 边框，这里不再套一层卡片 */
  background: transparent;
}

.sp-batch-result-dialog {
  background: transparent;
}

.sp-batch-test-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  border: 0;
  border-radius: 0;
  padding: 0;
  background: transparent;
  box-shadow: none;
}

.sp-batch-summary-metric {
  position: relative;
  display: flex;
  min-height: 3.75rem;
  align-items: center;
  justify-content: space-between;
  overflow: hidden;
  border: 0;
  border-radius: 0.75rem;
  padding: 0.75rem 0.875rem 0.75rem 1rem;
  background: color-mix(in srgb, var(--sp-panel-2) 88%, transparent);
  box-shadow: none;
}

.sp-batch-summary-metric.accounts {
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel-2));
}

.sp-batch-summary-metric.platforms {
  background: color-mix(in srgb, var(--sp-amber) 10%, var(--sp-panel-2));
}

.sp-batch-summary-metric::before {
  position: absolute;
  inset: 0 auto 0 0;
  width: 0.25rem;
  content: '';
}

.sp-batch-summary-metric.accounts::before {
  background: linear-gradient(180deg, var(--sp-cyan), #2563eb);
}

.sp-batch-summary-metric.platforms::before {
  background: linear-gradient(180deg, var(--sp-amber), #ea580c);
}

.sp-batch-summary-metric > span {
  color: var(--sp-muted);
  font-size: 0.75rem;
  font-weight: 800;
  letter-spacing: 0.02em;
}

.sp-batch-summary-metric > div {
  display: flex;
  align-items: baseline;
  gap: 0.25rem;
}

.sp-batch-summary-metric strong {
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 1.65rem;
  line-height: 1;
}

.sp-batch-summary-metric.accounts strong {
  color: var(--sp-cyan);
}

.sp-batch-summary-metric.platforms strong {
  color: var(--sp-amber);
}

.sp-batch-summary-metric small {
  color: var(--sp-muted);
  font-size: 0.7rem;
}

.sp-batch-test-summary p {
  display: flex;
  grid-column: 1 / -1;
  align-items: flex-start;
  gap: 0.5rem;
  margin: 0;
  border-top: 0;
  padding: 0.15rem 0.1rem 0;
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.55;
}

.sp-batch-test-summary p > span {
  width: 0.45rem;
  height: 0.45rem;
  flex: 0 0 auto;
  margin-top: 0.35rem;
  border-radius: 999px;
  background: var(--sp-cyan);
  box-shadow: 0 0 0 0.2rem color-mix(in srgb, var(--sp-cyan) 12%, transparent);
}

.sp-batch-test-section {
  overflow: hidden;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}

.sp-batch-test-section.settings-section {
  border-color: transparent;
}

.sp-batch-test-section > header {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.15rem 0.1rem 0.7rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 88%, transparent);
  background: transparent;
}

.sp-batch-test-section.settings-section > header {
  background: transparent;
}

.sp-batch-section-index {
  display: inline-flex;
  width: 1.8rem;
  height: 1.8rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 24%, var(--sp-line));
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--sp-cyan) 9%, var(--sp-panel));
  color: var(--sp-cyan);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.7rem;
  font-weight: 900;
}

.settings-section .sp-batch-section-index {
  border-color: color-mix(in srgb, var(--sp-amber) 26%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 9%, var(--sp-panel));
  color: var(--sp-amber);
}

.sp-batch-test-section > header div {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.16rem;
}

.sp-batch-test-section > header strong {
  color: var(--sp-text);
  font-size: 0.875rem;
}

.sp-batch-test-section > header span:not(.sp-batch-section-index),
.sp-batch-test-platform-row small,
.sp-batch-result-empty {
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.sp-batch-test-platform-list {
  display: flex;
  flex-direction: column;
  border: 0;
  background: transparent;
}

.sp-batch-test-platform-row {
  position: relative;
  display: grid;
  grid-template-columns: minmax(10rem, 0.75fr) minmax(15rem, 1.25fr);
  align-items: center;
  gap: 1rem;
  padding: 0.85rem 0.25rem 0.85rem 0.95rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 90%, transparent);
  background: transparent;
  transition: background 150ms ease;
}

.sp-batch-test-platform-row:hover {
  background: color-mix(in srgb, var(--sp-panel-2) 80%, transparent);
  transform: none;
}

.sp-batch-test-platform-row:last-child {
  border-bottom: 0;
}

.sp-batch-test-platform-accent {
  position: absolute;
  inset: 0.65rem auto 0.65rem 0;
  width: 0.22rem;
  border-radius: 0 999px 999px 0;
}

.sp-batch-test-platform-info {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.6rem;
}

.sp-batch-test-model-select {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 0.75rem;
}

.sp-batch-test-model-select > span {
  color: var(--sp-muted);
  font-size: 0.7rem;
  font-weight: 800;
  white-space: nowrap;
}

.sp-batch-test-settings {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  padding: 0.85rem 0.1rem 0.15rem;
}

.sp-batch-test-settings label {
  display: grid;
  grid-template-columns: 1fr auto;
  align-items: center;
  gap: 0.18rem 0.75rem;
  border: 0;
  border-radius: 0.7rem;
  padding: 0.75rem 0.8rem;
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel-2));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-amber) 55%, transparent);
}

.sp-batch-test-settings label > span {
  color: var(--sp-text);
  font-size: 0.78rem;
  font-weight: 800;
}

.sp-batch-test-settings label > small {
  grid-column: 1;
  color: var(--sp-muted);
  font-size: 0.68rem;
}

.sp-batch-test-settings label > :last-child {
  grid-column: 2;
  grid-row: 1 / 3;
  min-width: 9.5rem;
}

.sp-batch-secondary-button {
  border-color: color-mix(in srgb, var(--sp-muted) 32%, var(--sp-line));
}

.sp-batch-start-button,
.sp-batch-close-button {
  border-color: #059669;
  background: linear-gradient(135deg, #059669, #0d9488 58%, #0891b2);
  color: #fff;
  box-shadow: 0 0.45rem 1rem color-mix(in srgb, var(--sp-green) 24%, transparent);
}

.sp-batch-start-button {
  display: inline-flex;
  min-width: 12.5rem;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
}

.sp-batch-start-button:hover,
.sp-batch-close-button:hover {
  border-color: #047857;
  background: linear-gradient(135deg, #047857, #0f766e 58%, #0e7490);
  color: #fff;
}

.sp-batch-start-button:disabled {
  border-color: color-mix(in srgb, var(--sp-cyan) 18%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 12%, var(--sp-panel-2));
  color: color-mix(in srgb, var(--sp-cyan) 55%, var(--sp-muted));
  box-shadow: none;
}

.batch-result-progress-description {
  margin: 0;
  border: 0;
  border-radius: 0;
  padding: 0.15rem 0.1rem 0.35rem;
  background: transparent;
  color: var(--sp-muted);
  font-size: 0.8rem;
  line-height: 1.5;
}

.sync-confirm-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.75rem;
  padding: 0;
  background: transparent;
}

.sync-result-stat {
  display: grid;
  gap: 0.25rem;
  border: 0;
  border-radius: 0.7rem;
  padding: 0.7rem 0.8rem;
  background: color-mix(in srgb, var(--sp-panel-2) 92%, transparent);
  box-shadow: none;
}

.sync-result-stat.total {
  background: color-mix(in srgb, var(--sp-blue) 10%, var(--sp-panel-2));
}

.sync-result-stat.completed {
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel-2));
}

.sync-result-stat.success {
  background: color-mix(in srgb, var(--sp-green) 10%, var(--sp-panel-2));
}

.sync-result-stat.failed {
  background: color-mix(in srgb, var(--sp-red) 10%, var(--sp-panel-2));
}

.sync-result-stat span {
  color: var(--sp-muted);
  font-size: 0.7rem;
  font-weight: 700;
}

.sync-result-stat strong {
  color: var(--sp-text);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 1.25rem;
}

.sync-result-stat.total strong {
  color: var(--sp-blue);
}

.sync-result-stat.completed strong {
  color: var(--sp-cyan);
}

.sync-result-stat.success strong {
  color: var(--sp-green);
}

.sync-result-stat.failed strong {
  color: var(--sp-red);
}

.sync-confirm-body {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  padding: 0;
  background: transparent;
}

.sync-confirm-section {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 0;
  overflow: hidden;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}

.sync-confirm-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 90%, transparent);
  padding: 0.2rem 0.1rem 0.7rem;
  background: transparent;
  color: var(--sp-text);
  font-size: 0.8rem;
  font-weight: 800;
}

.sync-confirm-section-title strong {
  display: inline-flex;
  min-width: 1.5rem;
  min-height: 1.5rem;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: var(--sp-panel-3);
  color: var(--sp-muted);
  font-size: 0.7rem;
}

.batch-result-scroll {
  display: flex;
  min-height: 0;
  max-height: none;
  flex: 1 1 auto;
  flex-direction: column;
  overflow: auto;
  overscroll-behavior: contain;
  scroll-padding-bottom: 1.5rem;
  -webkit-overflow-scrolling: touch;
}

.batch-result-list {
  flex: 0 0 auto;
  padding-bottom: 1.5rem;
}

.batch-result-toolbar {
  position: sticky;
  top: 0;
  z-index: 3;
  display: grid;
  gap: 0.5rem;
  border-bottom: 1px solid color-mix(in srgb, var(--sp-line) 90%, transparent);
  padding: 0.55rem 0.1rem 0.65rem;
  background: color-mix(in srgb, var(--sp-panel) 92%, transparent);
  backdrop-filter: blur(10px);
}

.batch-result-tabs {
  display: flex;
  gap: 0.4rem;
  overflow-x: auto;
  padding-bottom: 1px;
}

.batch-result-tab {
  display: inline-flex;
  min-height: 1.9rem;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.4rem;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  padding: 0 0.65rem;
  background: var(--sp-panel);
  color: var(--sp-muted);
  font-size: 0.72rem;
  font-weight: 800;
  white-space: nowrap;
  transition: border-color 150ms ease, background 150ms ease, color 150ms ease;
}

.batch-result-tab:hover {
  border-color: color-mix(in srgb, var(--sp-blue) 35%, var(--sp-line));
  background: var(--sp-panel-2);
  color: var(--sp-text);
}

.batch-result-tab strong {
  color: var(--sp-text);
  font-size: 0.72rem;
}

.batch-result-tab-all.active {
  border-color: color-mix(in srgb, var(--sp-blue) 55%, var(--sp-line));
  background: var(--sp-blue);
  color: #fff;
}

.batch-result-tab-success.active,
.batch-result-tab-success_unschedulable.active {
  border-color: color-mix(in srgb, var(--sp-green) 55%, var(--sp-line));
  background: var(--sp-green);
  color: #fff;
}

.batch-result-tab-failed.active,
.batch-result-tab-failed_schedulable.active,
.batch-result-tab-failed_unschedulable.active {
  border-color: color-mix(in srgb, var(--sp-red) 55%, var(--sp-line));
  background: var(--sp-red);
  color: #fff;
}

.batch-result-tab-success_upstream_disabled.active {
  border-color: color-mix(in srgb, #7c3aed 58%, var(--sp-line));
  background: #7c3aed;
  color: #fff;
}

.batch-result-tab-skipped.active {
  border-color: color-mix(in srgb, var(--sp-muted) 65%, var(--sp-line));
  background: var(--sp-muted);
  color: #fff;
}

.batch-result-tab.active strong {
  color: inherit;
}

.batch-result-hint {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.batch-result-hint-tag {
  flex: none;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 35%, var(--sp-line));
  border-radius: 999px;
  padding: 0.18rem 0.5rem;
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel));
  color: var(--sp-amber);
  font-size: 0.65rem;
  font-weight: 800;
}

.batch-result-list {
  display: grid;
  gap: 0.55rem;
  padding: 0.55rem 0.1rem 1.5rem;
}

.batch-result-card {
  position: relative;
  display: grid;
  gap: 0.65rem;
  overflow: hidden;
  border: 0;
  border-radius: 0.7rem;
  padding: 0.8rem 0.85rem 0.8rem 0.95rem;
  background: color-mix(in srgb, var(--sp-panel-2) 90%, transparent);
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-line) 90%, transparent);
  transition: background 150ms ease, box-shadow 150ms ease;
}

.batch-result-card:hover {
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-blue) 45%, var(--sp-line));
  transform: none;
  background: color-mix(in srgb, var(--sp-panel-2) 98%, transparent);
}

.batch-result-card.success {
  border-color: transparent;
  background: color-mix(in srgb, var(--sp-green) 9%, var(--sp-panel-2));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-green) 70%, transparent);
}

.batch-result-card.failed {
  border-color: transparent;
  background: color-mix(in srgb, var(--sp-red) 9%, var(--sp-panel-2));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-red) 70%, transparent);
}

.batch-result-card.failed-schedulable {
  border-color: transparent;
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-red) 85%, transparent);
  background: color-mix(in srgb, var(--sp-red) 12%, var(--sp-panel-2));
}

.batch-result-card.warning {
  border-color: transparent;
  background: color-mix(in srgb, var(--sp-amber) 10%, var(--sp-panel-2));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-amber) 70%, transparent);
}

.batch-result-card.neutral {
  background: color-mix(in srgb, var(--sp-muted) 6%, var(--sp-panel-2));
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-muted) 45%, transparent);
}

.batch-result-card::before {
  position: absolute;
  inset: 0 auto 0 0;
  width: 3px;
  background: var(--sp-green);
  content: '';
}

.batch-result-card.failed::before {
  background: var(--sp-red);
}

.batch-result-card.warning::before {
  background: var(--sp-amber);
}

.batch-result-card.neutral::before {
  background: var(--sp-muted);
}

.batch-result-card-head {
  display: flex;
  min-width: 0;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.65rem;
}

.batch-result-account {
  display: grid;
  min-width: 0;
  gap: 0.2rem;
}

.batch-result-account strong {
  overflow-wrap: anywhere;
  color: var(--sp-text);
  font-size: 0.875rem;
  font-weight: 800;
  line-height: 1.3;
}

.batch-result-account span {
  color: var(--sp-muted);
  font-size: 0.72rem;
}

.batch-result-card-status {
  display: flex;
  flex: none;
  align-items: flex-end;
  flex-direction: column;
  gap: 0.35rem;
}

.batch-result-risk-tag {
  display: inline-flex;
  align-items: center;
  border: 1px solid color-mix(in srgb, var(--sp-red) 42%, var(--sp-line));
  border-radius: 999px;
  padding: 0.16rem 0.48rem;
  background: color-mix(in srgb, var(--sp-red) 12%, var(--sp-panel));
  color: var(--sp-red);
  font-size: 0.64rem;
  font-weight: 850;
  white-space: nowrap;
}

.batch-result-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 0.45rem;
}

.batch-result-metric {
  display: grid;
  min-width: 0;
  gap: 0.2rem;
  border: 0;
  border-radius: 0;
  padding: 0.15rem 0.1rem;
  background: transparent;
}

.batch-result-card.success .batch-result-metric,
.batch-result-card.failed .batch-result-metric,
.batch-result-card.warning .batch-result-metric {
  border-color: transparent;
  background: transparent;
}

.batch-result-metric > span {
  color: var(--sp-muted);
  font-size: 0.66rem;
  font-weight: 800;
}

.batch-result-metric > strong {
  min-width: 0;
  overflow-wrap: anywhere;
  color: var(--sp-text);
  font-size: 0.76rem;
  font-weight: 800;
}

.batch-result-schedule-status {
  display: inline-flex;
  width: fit-content;
  align-items: center;
  gap: 0.35rem;
}

.batch-result-schedule-status::before {
  width: 0.42rem;
  height: 0.42rem;
  flex: none;
  border-radius: 999px;
  background: currentColor;
  content: '';
}

.batch-result-schedule-status.enabled {
  color: var(--sp-green);
}

.batch-result-schedule-status.disabled {
  color: var(--sp-amber);
}

.batch-result-error {
  overflow-wrap: anywhere;
  border: 0;
  border-radius: 0.5rem;
  padding: 0.55rem 0.65rem;
  background: color-mix(in srgb, var(--sp-red) 10%, var(--sp-panel-2));
  color: color-mix(in srgb, var(--sp-red) 82%, var(--sp-text));
  font-size: 0.72rem;
  font-weight: 650;
  line-height: 1.45;
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--sp-red) 70%, transparent);
}

.batch-result-empty {
  padding: 2rem 1rem;
  color: var(--sp-muted);
  font-size: 0.8rem;
  text-align: center;
}

.batch-result-card-actions {
  display: flex;
  justify-content: flex-end;
  border-top: 1px solid color-mix(in srgb, var(--sp-line) 78%, transparent);
  padding-top: 0.6rem;
}

.batch-result-schedule-button {
  display: inline-flex;
  min-height: 2rem;
  align-items: center;
  justify-content: center;
  border: 1px solid;
  border-radius: 0.5rem;
  padding: 0 0.7rem;
  font-size: 0.72rem;
  font-weight: 800;
  transition: border-color 150ms ease, background 150ms ease, color 150ms ease, box-shadow 150ms ease;
}

.batch-result-schedule-button.enable-action {
  border-color: color-mix(in srgb, var(--sp-green) 48%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-green) 12%, var(--sp-panel));
  color: var(--sp-green);
}

.batch-result-schedule-button.disable-action {
  border-color: color-mix(in srgb, var(--sp-amber) 48%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-amber) 12%, var(--sp-panel));
  color: var(--sp-amber);
}

.batch-result-schedule-button:hover:not(:disabled) {
  box-shadow: 0 0 0 3px color-mix(in srgb, currentColor 10%, transparent);
}

.batch-result-schedule-button:disabled {
  cursor: not-allowed;
  opacity: 0.58;
}

.batch-result-button {
  display: inline-flex;
  min-height: 2.375rem;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.5rem;
  padding: 0 0.875rem;
  background: var(--sp-panel);
  color: var(--sp-text);
  font-weight: 600;
  transition: border-color 150ms ease, background 150ms ease, color 150ms ease, box-shadow 150ms ease;
}

.batch-result-button:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-green) 45%, var(--sp-line));
  color: var(--sp-green);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--sp-green) 8%, transparent);
}

.batch-result-button:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.batch-result-button-primary {
  border-color: #059669;
  background: #059669;
  color: #fff;
}

.batch-result-button-primary:hover:not(:disabled) {
  border-color: #047857;
  background: #047857;
  color: #fff;
}
:global(.modal-content:has(.sp-batch-test-dialog) .modal-footer) {
  border-top-color: color-mix(in srgb, var(--sp-green) 18%, var(--sp-line));
  background: linear-gradient(90deg, color-mix(in srgb, var(--sp-green) 7%, var(--sp-panel)), color-mix(in srgb, var(--sp-cyan) 4%, var(--sp-panel)));
}

:global(.modal-content:has(.sp-batch-result-dialog) .modal-footer) {
  border-top-color: color-mix(in srgb, var(--sp-green) 22%, var(--sp-line));
  background: linear-gradient(90deg, color-mix(in srgb, var(--sp-green) 9%, var(--sp-panel)), color-mix(in srgb, var(--sp-cyan) 5%, var(--sp-panel)));
}

:global(.modal-content:has(.sp-batch-test-dialog)) {
  width: min(1040px, calc(100vw - 32px));
  max-width: none;
  overflow-x: hidden;
}

:global(.modal-content:has(.sp-batch-result-dialog)) {
  width: min(1600px, calc(100vw - 32px));
  max-width: none;
  max-height: min(92vh, 92dvh);
  overflow-x: hidden;
  overflow-y: hidden;
}

:global(.modal-content:has(.sp-batch-result-dialog) .modal-body) {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  overflow: hidden;
  padding-bottom: 0.75rem;
}

:global(.modal-content:has(.sp-batch-result-dialog) .modal-footer) {
  flex: 0 0 auto;
}

@media (max-width: 1280px) {
  .sp-account-panel-head {
    grid-template-columns: minmax(13rem, 1fr) auto;
  }

  .sp-account-quick-filters {
    grid-column: 1 / -1;
    grid-row: 2;
    justify-content: flex-start;
    flex-wrap: wrap;
  }

  /*
    6 列栅格各列下限合计 922px。窗口收窄到 1280px 以下后，扣掉侧边栏（≥1024px 时 256px）
    与页面内边距，筛选区已经拿不到 922px —— 继续用 6 列会把最后一列挤出卡片、被卡片的
    overflow: hidden 裁掉。这里退成 3 列；搜索框与模型白名单是文本输入，整行独占。
  */
  .sp-account-filter-fields {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .sp-account-search,
  .sp-account-model-filter {
    grid-column: 1 / -1;
  }

}

@media (max-width: 900px) {
  .sp-batch-test-platform-row {
    grid-template-columns: 1fr;
    gap: 0.65rem;
  }

  .sp-batch-test-model-select {
    grid-template-columns: minmax(5rem, auto) minmax(0, 1fr);
  }

  .sync-confirm-summary,
  .batch-result-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .batch-result-list {
    grid-template-columns: 1fr;
  }

  .sp-account-filter-body {
    align-items: stretch;
    flex-direction: column;
  }

  .sp-account-filter-fields {
    grid-template-columns: 1fr 1fr;
  }

  .sp-account-search {
    grid-column: 1 / -1;
  }

  /* 窄屏下栅格退成两列，模型白名单改为整行独占，否则它前面的格子会空出来。 */
  .sp-account-model-filter {
    grid-column: 1 / -1;
  }

  .sp-account-filter-actions {
    width: 100%;
    justify-content: flex-start;
    gap: 0.625rem;
    padding-top: 0.75rem;
    padding-left: 0;
    border-top: 1px solid var(--sp-line);
    border-left: 0;
  }

  .sp-account-toolbar-btn {
    flex: 1 1 calc(50% - 0.625rem);
    justify-content: center;
  }

  .sp-account-pagination {
    align-items: stretch;
    flex-direction: column;
    gap: 0;
  }

  .sp-account-page-size {
    justify-content: center;
    padding: 0.875rem 1rem 0;
  }
}

@media (max-width: 767px) {
  .sp-account-toolbar {
    margin-bottom: 0.75rem;
  }

  .sp-account-filter-body {
    padding-inline: 0.75rem;
  }

  .sp-account-panel-head {
    grid-template-columns: 1fr;
    min-height: auto;
  }

  .sp-account-quick-filters {
    grid-column: auto;
    grid-row: auto;
  }

  .sp-account-legend {
    width: 100%;
  }

  .sp-account-table-shell {
    min-height: 0;
    padding: 0.75rem;
  }

  .sp-account-table-shell :deep(> .space-y-3 > div) {
    border-color: var(--sp-line);
    background: var(--sp-panel-2);
  }
}

@media (max-width: 520px) {
  .sp-batch-test-summary,
  .sp-batch-test-settings {
    grid-template-columns: 1fr;
  }

  .sp-batch-test-model-select {
    grid-template-columns: 1fr;
  }

  .sp-batch-test-settings label {
    grid-template-columns: 1fr;
  }

  .sp-batch-test-settings label > :last-child {
    grid-column: 1;
    grid-row: auto;
    margin-top: 0.35rem;
  }

  .sync-confirm-summary,
  .batch-result-grid {
    grid-template-columns: 1fr;
  }

  .batch-result-hint {
    align-items: flex-start;
    flex-direction: column;
  }

  .sp-batch-start-button,
  .batch-result-button {
    width: 100%;
    min-width: 0;
  }

  /* 手机端筛选区保持紧凑：搜索通栏，下拉与按钮 2 列，避免全部整行占高 */
  .sp-account-filter-fields {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.625rem;
  }

  .sp-account-search {
    grid-column: 1 / -1;
  }

  .sp-account-filter-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }

  .sp-account-toolbar-btn,
  .sp-account-refresh {
    flex: initial;
    width: 100%;
    min-width: 0;
    min-height: 2.5rem;
    padding-inline: 0.55rem;
    font-size: 0.8125rem;
    white-space: normal;
    line-height: 1.25;
    text-align: center;
  }

  .sp-account-binding-selected-head {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.5rem;
  }
}

@media (min-width: 768px) {
  .sp-account-mobile-sort { display: none; }
}

@media (max-width: 767px) {
  .sp-account-mobile-filter-toggle {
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

  .sp-account-mobile-filter-toggle:focus-visible,
  .sp-account-mobile-sort-order:focus-visible {
    outline: 2px solid var(--sp-cyan);
    outline-offset: 2px;
  }

  .sp-account-mobile-filter-state {
    margin-left: auto;
    color: var(--sp-muted);
    font-size: 0.75rem;
    font-weight: 500;
  }

  .sp-account-mobile-filter-toggle :deep(svg) { transition: transform 160ms ease; }

  .sp-account-filter-fields:not(.is-expanded) { display: none; }

  /*
    折叠时把操作按钮一起收起。只收起筛选控件的话，8 个按钮在 2 列栅格下仍占 4 行，
    手机首屏几乎全被这块吃掉；一起收起后整张卡片只剩顶部一行「筛选与操作」。
    注意「调度告警」「倍率守护日志」的角标也在按钮区里，折叠态下看不到，展开即恢复。
  */
  .sp-account-toolbar.is-filter-collapsed .sp-account-filter-actions { display: none; }

  /* 两组内容都收起后不能再留 body 的内边距，否则折叠态下方会空出一段。 */
  .sp-account-toolbar.is-filter-collapsed .sp-account-filter-body { padding: 0; }

  /* 折叠态卡片只剩这一行，保留分隔线会与卡片自身的下边框叠成双线。 */
  .sp-account-toolbar.is-filter-collapsed .sp-account-mobile-filter-toggle { border-bottom: 0; }

  .sp-account-filter-body { padding: 0.65rem 0.75rem; }
  .sp-account-filter-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    width: 100%;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    border: 0;
  }
  .sp-account-filter-fields.is-expanded + .sp-account-filter-actions {
    padding-top: 0.65rem;
    border-top: 1px solid var(--sp-line);
  }
  .sp-account-toolbar-more-group { grid-column: 1 / -1; }
  .sp-account-toolbar-more-trigger {
    width: 100%;
  }

  .sp-account-mobile-sort {
    display: flex;
    grid-column: 1 / -1;
    align-items: center;
    gap: 0.5rem;
    width: 100%;
  }
  .sp-account-mobile-sort-field { min-width: 0; flex: 1; }
  .sp-account-mobile-sort-order {
    min-width: 5.6rem;
    min-height: 2.5rem;
    border-color: var(--sp-line);
    background: var(--sp-panel-2);
    color: var(--sp-text);
    font-size: 0.8rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .sp-account-mobile-filter-toggle :deep(svg),
  .sp-account-toolbar-more-trigger :deep(svg) { transition: none; }
  .sp-account-table-shell :deep(tbody tr) {
    transition: none;
  }

  /* 进度条的宽度过渡同样属于动效，系统要求减少动态效果时直接落位。 */
  .sp-account-sync-progress-bar {
    transition: none;
  }

  /* 悬浮按钮本身也不做位移/淡入，只保留可见性切换 */
  .sp-scroll-top,
  .sp-scroll-top:hover,
  .sp-scroll-top:hover .sp-scroll-top-icon,
  .sp-scroll-top-ring-progress,
  .sp-scroll-top-enter-active,
  .sp-scroll-top-leave-active {
    transition: none;
  }

  .sp-scroll-top:hover {
    transform: none;
  }

  .sp-scroll-top-enter-from,
  .sp-scroll-top-leave-to {
    transform: none;
  }
}


/* 手机端结果弹窗：压缩顶部统计区，列表独立滚动，避免底部账号被裁切 */
@media (max-width: 640px) {
  :global(.modal-overlay:has(.sp-batch-result-dialog)) {
    align-items: stretch;
    justify-content: stretch;
    padding: 0.375rem;
    padding-bottom: max(0.375rem, env(safe-area-inset-bottom, 0px));
  }

  :global(.modal-content:has(.sp-batch-result-dialog)) {
    width: 100%;
    max-width: none;
    max-height: none;
    height: 100%;
    margin: 0;
    border-radius: 1rem;
  }

  :global(.modal-content:has(.sp-batch-result-dialog) .modal-header) {
    flex: 0 0 auto;
    padding: 0.65rem 0.85rem;
  }

  :global(.modal-content:has(.sp-batch-result-dialog) .modal-body) {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
    overflow: hidden;
    padding: 0.55rem 0.7rem 0.35rem;
  }

  :global(.modal-content:has(.sp-batch-result-dialog) .modal-footer) {
    flex: 0 0 auto;
    padding: 0.55rem 0.7rem;
    padding-bottom: max(0.55rem, env(safe-area-inset-bottom, 0px));
  }

  .sp-batch-result-dialog {
    display: flex;
    min-height: 0;
    height: 100%;
    flex: 1 1 auto;
    flex-direction: column;
    gap: 0.55rem;
    overflow: hidden;
    padding: 0.1rem 0;
    border: 0;
    background: transparent;
  }

  .batch-result-progress-description {
    flex: 0 0 auto;
    padding: 0.5rem 0.7rem;
    font-size: 0.72rem;
    line-height: 1.4;
  }

  .sp-batch-result-dialog .sync-confirm-summary {
    flex: 0 0 auto;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.45rem;
  }

  .sp-batch-result-dialog .sync-result-stat {
    gap: 0.1rem;
    padding: 0.45rem 0.55rem;
  }

  .sp-batch-result-dialog .sync-result-stat span {
    font-size: 0.62rem;
  }

  .sp-batch-result-dialog .sync-result-stat strong {
    font-size: 1rem;
  }

  .sp-batch-result-dialog .sync-confirm-body,
  .sp-batch-result-dialog .sync-confirm-section {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
    overflow: hidden;
  }

  .sp-batch-result-dialog .sync-confirm-section-title {
    flex: 0 0 auto;
    padding: 0.2rem 0.1rem 0.55rem;
    font-size: 0.75rem;
  }

  .sp-batch-result-dialog .batch-result-scroll {
    display: flex;
    min-height: 0;
    max-height: none;
    flex: 1 1 auto;
    flex-direction: column;
    overflow: auto;
    overscroll-behavior: contain;
    scroll-padding-bottom: 2rem;
    -webkit-overflow-scrolling: touch;
  }

  .sp-batch-result-dialog .batch-result-toolbar {
    position: sticky;
    top: 0;
    z-index: 2;
    flex: 0 0 auto;
    gap: 0.35rem;
    padding: 0.45rem;
  }

  .sp-batch-result-dialog .batch-result-hint {
    display: none;
  }

  .sp-batch-result-dialog .batch-result-list {
    display: grid;
    min-height: auto;
    flex: 0 0 auto;
    gap: 0.5rem;
    overflow: visible;
    padding: 0.5rem 0.5rem 2rem;
  }

  .sp-batch-result-dialog .batch-result-card {
    gap: 0.45rem;
    padding: 0.6rem;
  }

  .sp-batch-result-dialog .batch-result-card:last-child {
    margin-bottom: 0.25rem;
  }

  .sp-batch-result-dialog .batch-result-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.35rem 0.5rem;
  }

  .sp-batch-result-dialog .batch-result-metric span {
    font-size: 0.62rem;
  }

  .sp-batch-result-dialog .batch-result-metric strong {
    font-size: 0.75rem;
  }

  .sp-batch-result-dialog .batch-result-empty {
    padding-bottom: 1.5rem;
  }
}

/* ===== 批量绑定分组：工具栏入口 + 两个弹窗 =====
   弹窗经 BaseDialog Teleport 到 body，页面根节点 .supplier-management-page 上的 --sp-* 拿不到，
   所以下面先给 .modal-content 声明一份完整兜底变量，再写弹窗内部样式。 */
.sp-account-toolbar-bind-groups {
  display: inline-flex;
  /* 「更多」菜单里每个按钮都被拉成 width:100%，而本按钮是其中唯一用 inline-flex 的
     （要放计数角标）⇒ 不给 justify-content 的话内容会贴左，与相邻按钮的居中文字不齐。 */
  justify-content: center;
  align-items: center;
  gap: 0.375rem;
  border-color: color-mix(in srgb, var(--sp-cyan) 30%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 8%, var(--sp-panel));
  color: var(--sp-cyan);
}

/* 有勾选时按钮转为实心：这是本页唯一「取决于下方表格状态」的动作，需要一眼看出它已经武装好了。 */
.sp-account-toolbar-bind-groups.has-selection {
  border-color: color-mix(in srgb, var(--sp-cyan) 70%, var(--sp-line));
  background: var(--sp-cyan);
  color: #fff;
  box-shadow: 0 8px 18px color-mix(in srgb, var(--sp-cyan) 24%, transparent);
}

.sp-account-toolbar-bind-groups.has-selection:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-cyan) 84%, #0c4a6e);
  background: color-mix(in srgb, var(--sp-cyan) 88%, #0c4a6e);
  color: #fff;
}

.sp-account-toolbar-bind-by-group {
  border-color: color-mix(in srgb, var(--sp-cyan) 24%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 6%, var(--sp-panel));
  color: var(--sp-cyan);
}

.sp-account-toolbar-bind-by-group:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--sp-cyan) 48%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 12%, var(--sp-panel));
  color: color-mix(in srgb, var(--sp-cyan) 88%, #0c4a6e);
}

.sp-account-bind-count {
  display: inline-flex;
  min-width: 1.25rem;
  height: 1.25rem;
  align-items: center;
  justify-content: center;
  padding: 0 0.375rem;
  border-radius: 999px;
  background: color-mix(in srgb, #ffffff 28%, transparent);
  font-size: 0.6875rem;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
  line-height: 1;
}

:global(.modal-content:has(.sp-batch-bind-dialog)),
:global(.modal-content:has(.sp-bind-by-group-dialog)),
:global(.modal-content:has(.sp-batch-bind-result)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #eef2f7;
  --sp-line: #d7e0ea;
  --sp-soft: #e8eef5;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-dim: #8a99ad;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-batch-bind-dialog)),
:global(.dark .modal-content:has(.sp-bind-by-group-dialog)),
:global(.dark .modal-content:has(.sp-batch-bind-result)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  --sp-dim: #75849a;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  border-color: #3b4b64;
}

.sp-batch-bind-dialog,
.sp-bind-by-group-dialog,
.sp-batch-bind-result {
  display: grid;
  gap: 1rem;
}

/* 独立块：不并入上面那条共享选择器组（改既有 :global() 组会打爆相邻断言）。 */
:global(.modal-content:has(.sp-account-sync-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-panel-3: #eef2f7;
  --sp-line: #d7e0ea;
  --sp-soft: #e8eef5;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-dim: #8a99ad;
  --sp-cyan: rgb(var(--color-primary-500));
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-orange: #ea580c;
  --sp-red: #d14343;
  --sp-blue: #2563eb;
  --sp-violet: #7c3aed;
  --sp-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-account-sync-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-panel-3: #243249;
  --sp-line: #35445c;
  --sp-soft: #2c3a51;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  --sp-dim: #75849a;
  --sp-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
  border-color: #3b4b64;
}

/* 批量同步备注结果弹窗同样 Teleport 到 body，独立声明 --sp-* 兜底变量。 */
:global(.modal-content:has(.sp-account-remark-batch-dialog)) {
  --sp-panel: #ffffff;
  --sp-panel-2: #f8fafc;
  --sp-line: #d7e0ea;
  --sp-text: #172033;
  --sp-muted: #607089;
  --sp-blue: #2563eb;
  --sp-green: #16835d;
  --sp-amber: #c56a0a;
  --sp-red: #d14343;
  border-color: #cbd7e5;
  background: var(--sp-panel);
  color: var(--sp-text);
}

:global(.dark .modal-content:has(.sp-account-remark-batch-dialog)) {
  --sp-panel: #172033;
  --sp-panel-2: #1d293d;
  --sp-line: #35445c;
  --sp-text: #edf3fb;
  --sp-muted: #a8b6ca;
  border-color: #3b4b64;
}

.sp-account-sync-dialog {
  display: grid;
  gap: 1rem;
}

.sp-account-sync-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sp-account-sync-metric {
  display: grid;
  min-width: 6.5rem;
  gap: 0.125rem;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.75rem;
  background: var(--sp-panel-2);
}

.sp-account-sync-metric span {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-account-sync-metric strong {
  color: var(--sp-text);
  font-size: 1.125rem;
}

.sp-account-sync-metric.syncable {
  border-color: color-mix(in srgb, var(--sp-blue) 40%, var(--sp-line));
}

.sp-account-sync-metric.skipped {
  border-color: color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
}

.sp-account-sync-metric.failed {
  border-color: color-mix(in srgb, var(--sp-red) 45%, var(--sp-line));
}

.sp-account-sync-note {
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.8125rem;
  line-height: 1.6;
}

.sp-account-sync-note.warn {
  padding: 0.625rem 0.75rem;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 40%, var(--sp-line));
  border-radius: 0.75rem;
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel));
  color: var(--sp-text);
}

.sp-account-sync-skip-title {
  margin: 0 0 0.375rem;
}

.sp-account-sync-skip-list {
  margin: 0;
  padding-left: 1.125rem;
  display: grid;
  gap: 0.25rem;
}

.sp-account-sync-skip-list span {
  color: var(--sp-muted);
}

.sp-account-sync-field {
  display: grid;
  gap: 0.375rem;
}

.sp-account-sync-field-label {
  color: var(--sp-muted);
  font-size: 0.8125rem;
}

/* 写入方式沿用批量结果筛选的胶囊标签形态，页面层组合，不改动通用 Select 组件。 */
.sp-account-sync-mode-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sp-account-sync-mode-tab {
  display: inline-flex;
  align-items: center;
  min-height: 2rem;
  padding: 0 0.875rem;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  background: var(--sp-panel-2);
  color: var(--sp-muted);
  font-size: 0.8125rem;
  font-weight: 700;
  transition: border-color 150ms ease, background 150ms ease, color 150ms ease;
}

.sp-account-sync-mode-tab:hover {
  border-color: color-mix(in srgb, var(--sp-blue) 40%, var(--sp-line));
  color: var(--sp-text);
}

.sp-account-sync-mode-tab.active {
  border-color: var(--sp-blue);
  background: var(--sp-blue);
  color: #fff;
}

.sp-account-remark-batch-dialog {
  display: grid;
  gap: 0.75rem;
}

.sp-account-remark-batch-progress {
  display: grid;
  gap: 0.6rem;
}

.sp-account-remark-batch-progress-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--sp-text);
  font-size: 0.875rem;
}

.sp-account-remark-batch-progress-head strong {
  color: var(--sp-blue);
  font-variant-numeric: tabular-nums;
}

.sp-account-remark-batch-progress-track {
  height: 0.5rem;
  overflow: hidden;
  border: 1px solid var(--sp-line);
  border-radius: 999px;
  background: var(--sp-panel-2);
}

.sp-account-remark-batch-progress-fill {
  height: 100%;
  border-radius: inherit;
  background: var(--sp-blue);
  transition: width 180ms ease;
}

.sp-account-remark-batch-groups {
  display: grid;
  gap: 0.625rem;
  max-height: 18rem;
  overflow-y: auto;
}

.sp-account-remark-batch-group {
  display: grid;
  gap: 0.375rem;
}

.sp-account-remark-batch-group-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding-bottom: 0.25rem;
  border-bottom: 1px solid var(--sp-line);
}

.sp-account-remark-batch-group-head strong {
  color: var(--sp-text);
  font-size: 0.8125rem;
}

.sp-account-remark-batch-group-head span {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-account-remark-batch-list {
  display: grid;
  gap: 0.375rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.sp-account-remark-batch-item {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem;
  padding: 0.5rem 0.625rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.625rem;
  background: var(--sp-panel-2);
  font-size: 0.8125rem;
}

.sp-account-remark-batch-item strong {
  color: var(--sp-text);
}

.sp-account-remark-batch-item span {
  color: var(--sp-muted);
}

.sp-account-remark-batch-item.synced {
  border-color: color-mix(in srgb, var(--sp-green) 45%, var(--sp-line));
}

.sp-account-remark-batch-item.failed {
  border-color: color-mix(in srgb, var(--sp-red) 45%, var(--sp-line));
}

.sp-account-sync-result {
  display: grid;
  gap: 0.5rem;
}

.sp-account-sync-result-head {
  margin: 0;
  color: var(--sp-text);
  font-size: 0.875rem;
}

.sp-account-sync-result-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 0.375rem;
}

.sp-account-sync-result-item {
  display: grid;
  gap: 0.125rem;
  padding: 0.5rem 0.75rem;
  border: 1px solid var(--sp-line);
  border-left: 3px solid var(--sp-line);
  border-radius: 0.625rem;
  background: var(--sp-panel-2);
}

.sp-account-sync-result-item.ok {
  border-left-color: var(--sp-green);
}

.sp-account-sync-result-item.failed {
  border-left-color: var(--sp-red);
}

/* 等待中/进行中的行不该沿用 .failed 的红边，所以必须写在 .failed 之后才压得住它。 */
.sp-account-sync-result-item.running {
  border-left-color: var(--sp-blue);
}

.sp-account-sync-progress {
  height: 0.375rem;
  margin-top: 0.25rem;
  overflow: hidden;
  border-radius: 0.1875rem;
  background: color-mix(in srgb, var(--sp-line) 70%, transparent);
}

.sp-account-sync-progress-bar {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--sp-blue);
  transition: width 0.24s ease-out;
}

.sp-account-sync-result-item.ok .sp-account-sync-progress-bar {
  background: var(--sp-green);
}

.sp-account-sync-result-item.failed .sp-account-sync-progress-bar {
  background: var(--sp-red);
}

/* 进行中的行同时也带着 .failed（class 表达式是产品决策守卫，不能改），
   所以这里用更高权重把进度条颜色压回蓝色。 */
.sp-account-sync-result-item.running .sp-account-sync-progress-bar {
  background: var(--sp-blue);
}

.sp-account-sync-result-item strong {
  color: var(--sp-text);
  font-size: 0.8125rem;
}

.sp-account-sync-result-detail {
  color: var(--sp-muted);
  font-size: 0.75rem;
}

.sp-batch-bind-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sp-batch-bind-metric {
  display: grid;
  min-width: 6.5rem;
  gap: 0.15rem;
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.6rem;
  background: var(--sp-panel-2);
}

.sp-batch-bind-metric > span {
  color: var(--sp-muted);
  font-size: 0.7rem;
}

.sp-batch-bind-metric > strong {
  color: var(--sp-text);
  font-size: 1.1rem;
  font-variant-numeric: tabular-nums;
  font-weight: 700;
}

.sp-batch-bind-metric.bindable {
  border-color: color-mix(in srgb, var(--sp-cyan) 35%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 7%, var(--sp-panel-2));
}

.sp-batch-bind-metric.bindable > strong {
  color: var(--sp-cyan);
}

.sp-batch-bind-metric.skipped > strong {
  color: var(--sp-amber);
}

.sp-batch-bind-metric.failed > strong {
  color: var(--sp-red);
}

.sp-batch-bind-note {
  margin: 0;
  color: var(--sp-muted);
  font-size: 0.78rem;
  line-height: 1.6;
}

.sp-batch-bind-note.warn {
  padding: 0.55rem 0.7rem;
  border: 1px dashed color-mix(in srgb, var(--sp-amber) 45%, var(--sp-line));
  border-radius: 0.55rem;
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel-2));
  color: color-mix(in srgb, var(--sp-amber) 82%, var(--sp-text));
}

/* 「将被跳过」清单：用可换行的标记块，而不是可滚动的内层列表。
   弹窗自身已经在滚，再套一层内部滚动就是本页一直刻意避开的老问题；
   名单长就让弹窗变高，不额外限高。
   圆角/内距/字号都对齐页面既有的 .sp-match-badge，不另起一套视觉语言。 */
.sp-batch-bind-skip-title {
  margin: 0 0 0.4rem;
  font-size: 0.78rem;
}

.sp-batch-bind-skip-list {
  display: flex;
  margin: 0;
  padding: 0;
  flex-wrap: wrap;
  gap: 0.3rem;
  list-style: none;
}

.sp-batch-bind-skip-list > li {
  display: inline-flex;
  align-items: baseline;
  padding: 0.22rem 0.5rem;
  border: 1px solid color-mix(in srgb, var(--sp-amber) 32%, var(--sp-line));
  border-radius: 0.4rem;
  background: color-mix(in srgb, var(--sp-amber) 8%, var(--sp-panel));
  font-size: 0.75rem;
  line-height: 1.2;
  gap: 0.35rem;
}

.sp-batch-bind-skip-list > li strong {
  font-weight: 600;
}

.sp-batch-bind-skip-list > li span {
  color: var(--sp-muted);
}

.sp-batch-bind-failures {
  display: grid;
  max-height: 20rem;
  gap: 0.4rem;
  overflow-y: auto;
}

.sp-batch-bind-failure {
  display: grid;
  gap: 0.15rem;
  padding: 0.55rem 0.7rem;
  border: 1px solid color-mix(in srgb, var(--sp-red) 30%, var(--sp-line));
  border-radius: 0.55rem;
  background: color-mix(in srgb, var(--sp-red) 7%, var(--sp-panel-2));
}

.sp-batch-bind-failure > strong {
  color: var(--sp-text);
  font-size: 0.8rem;
}

.sp-batch-bind-failure > span {
  color: color-mix(in srgb, var(--sp-red) 82%, var(--sp-text));
  font-size: 0.75rem;
  line-height: 1.5;
}

/* 按分组绑定：01 选分组 → 02 选账号，编号是真实的操作顺序，不是装饰 */
.sp-bind-by-group-step {
  display: grid;
  gap: 0.75rem;
  padding: 0.9rem 1rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.7rem;
  background: var(--sp-panel-2);
}

.sp-bind-by-group-step-head {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
}

.sp-bind-by-group-step-index {
  display: inline-flex;
  min-width: 1.6rem;
  height: 1.6rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid color-mix(in srgb, var(--sp-cyan) 35%, var(--sp-line));
  border-radius: 0.45rem;
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel));
  color: var(--sp-cyan);
  font-size: 0.68rem;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
}

.sp-bind-by-group-step-head h3 {
  margin: 0;
  color: var(--sp-text);
  font-size: 0.88rem;
  font-weight: 700;
}

.sp-bind-by-group-step-head p {
  margin: 0.15rem 0 0;
  color: var(--sp-muted);
  font-size: 0.75rem;
  line-height: 1.55;
}

.sp-bind-by-group-filters {
  display: grid;
  /* 搜索 + 平台 + 供应商三列；窄屏由 720px 媒体查询降为单列。
     两个下拉的上限刻意压到 12rem：实测若给到 14rem，在 lg 档弹窗（内容宽约 684px）下
     两个下拉会各吃掉 224px，把搜索框挤到只剩 217px —— 而搜索框要输入账号名或 ID。
     12rem 让搜索框在该档位拿到约 281px，宽屏下（内容宽 1152px）仍有 748px。 */
  grid-template-columns: minmax(0, 1fr) minmax(9rem, 12rem) minmax(9rem, 12rem);
  gap: 0.6rem;
}

.sp-bind-by-group-list {
  display: grid;
  max-height: 17rem;
  gap: 0.35rem;
  overflow-y: auto;
  padding: 0.15rem;
}

.sp-bind-by-group-list.loading {
  opacity: 0.75;
}

.sp-bind-by-group-account {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.5rem 0.65rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.55rem;
  background: var(--sp-panel);
  color: var(--sp-text);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.sp-bind-by-group-account:hover {
  border-color: color-mix(in srgb, var(--sp-cyan) 40%, var(--sp-line));
}

.sp-bind-by-group-account.selected {
  border-color: color-mix(in srgb, var(--sp-cyan) 65%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel));
}

.sp-bind-by-group-account-mark {
  display: inline-flex;
  width: 1.15rem;
  height: 1.15rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--sp-line);
  border-radius: 0.3rem;
  color: transparent;
}

.sp-bind-by-group-account.selected .sp-bind-by-group-account-mark {
  border-color: var(--sp-cyan);
  background: var(--sp-cyan);
  color: #fff;
}

.sp-bind-by-group-account-copy {
  display: grid;
  min-width: 0;
  gap: 0.1rem;
}

.sp-bind-by-group-account-copy > strong,
.sp-bind-by-group-account-copy > span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-bind-by-group-account-copy > strong {
  color: var(--sp-text);
  font-size: 0.82rem;
}

.sp-bind-by-group-account-copy > span {
  color: var(--sp-muted);
  font-size: 0.7rem;
}

/* 已绑定分组改为按平台着色的 chip：多选钩子权重 (0,2,1) 压过上面 (0,1,1) 的省略号规则，
   否则这一排 chip 会被 white-space: nowrap 截断成一行省略号。分组多时向下换行，不横向溢出。 */
.sp-bind-by-group-account-copy > span.sp-bind-by-group-account-groups {
  display: flex;
  flex-wrap: wrap;
  gap: 0.2rem;
  overflow: visible;
  white-space: normal;
}

.sp-bind-by-group-account-nogroup {
  color: var(--sp-dim);
}

.sp-bind-by-group-state {
  padding: 1rem;
  color: var(--sp-muted);
  font-size: 0.78rem;
  text-align: center;
}

/* step 01 选分组列表：与 step 02 账号列表同构（可点击整行 + 勾选标记），
   额外用左侧 3px 平台色条 + 行内平台徽标承载平台信息，风格对齐 SupplierAutomationView 的分组弹窗。 */
.sp-bind-by-group-picker {
  display: grid;
  max-height: 17rem;
  gap: 0.35rem;
  overflow-y: auto;
  padding: 0.15rem;
}

.sp-bind-by-group-group {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.5rem 0.65rem 0.5rem 0.85rem;
  border: 1px solid var(--sp-line);
  border-radius: 0.55rem;
  background: var(--sp-panel);
  color: var(--sp-text);
  text-align: left;
  cursor: pointer;
  overflow: hidden;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

/* 左侧平台色条：色值来自行内 --sp-group-platform-color。 */
.sp-bind-by-group-group::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 3px;
  background: var(--sp-group-platform-color, transparent);
}

.sp-bind-by-group-group:hover {
  border-color: color-mix(in srgb, var(--sp-cyan) 40%, var(--sp-line));
}

.sp-bind-by-group-group.selected {
  border-color: color-mix(in srgb, var(--sp-cyan) 65%, var(--sp-line));
  background: color-mix(in srgb, var(--sp-cyan) 10%, var(--sp-panel));
}

.sp-bind-by-group-group.selected .sp-bind-by-group-account-mark {
  border-color: var(--sp-cyan);
  background: var(--sp-cyan);
  color: #fff;
}

.sp-bind-by-group-group-copy {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
}

.sp-bind-by-group-group-copy > strong {
  overflow: hidden;
  font-size: 0.82rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-bind-by-group-group-id,
.sp-bind-by-group-group-rate {
  color: var(--sp-muted);
  font-size: 0.7rem;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 720px) {
  .sp-bind-by-group-filters {
    grid-template-columns: minmax(0, 1fr);
  }
}

</style>
