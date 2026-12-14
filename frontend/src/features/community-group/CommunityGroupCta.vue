<template>
  <a
    :href="COMMUNITY_GROUP_URL"
    target="_blank"
    rel="noopener noreferrer"
    class="community-cta"
    :class="{ 'community-cta-collapsed': collapsed }"
    :aria-label="`${text.title} · ${text.subtitle}`"
    :title="collapsed ? `${text.title} · ${text.subtitle}` : undefined"
  >
    <span class="community-cta-sweep" aria-hidden="true"></span>
    <UsersIcon class="community-cta-icon" />
    <span class="community-cta-text" :aria-hidden="collapsed ? 'true' : 'false'">
      <span class="community-cta-title">{{ text.title }}</span>
      <span class="community-cta-sub">{{ text.subtitle }}</span>
    </span>
  </a>
</template>

<script setup lang="ts">
/**
 * 侧边栏底部「加入交流群」入口（非框架业务组件）。
 *
 * 只负责渲染一个外链按钮，文案与链接都在本文件内自持，
 * 避免为了接入一个入口去改框架 i18n 文案库；框架侧只需在 AppSidebar 里挂一行。
 */
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'

defineProps<{
  /** 侧边栏折叠时只显示图标 */
  collapsed?: boolean
}>()

const COMMUNITY_GROUP_URL = 'https://qm.qq.com/q/OcDy9wcViY'

const TEXTS = {
  zh: { title: '加入交流群', subtitle: 'codex · gpt · claude' },
  en: { title: 'Join Community', subtitle: 'codex · gpt · claude' }
} as const

const { locale } = useI18n()

const text = computed(() => {
  // locale 可能缺失（如精简的测试环境未注入 i18n），此时回退中文
  const current = String(locale?.value ?? 'zh').toLowerCase()
  return current.startsWith('zh') ? TEXTS.zh : TEXTS.en
})

const UsersIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z'
        })
      ]
    )
}
</script>

<style scoped>
.community-cta {
  position: relative;
  display: flex;
  align-items: center;
  box-sizing: border-box;
  gap: 0.625rem;
  width: 100%;
  margin-bottom: 0.5rem;
  overflow: hidden;
  border-radius: 0.75rem;
  padding: 0.5rem 0.75rem;
  color: #fff;
  background-image: linear-gradient(135deg, #14b8a6 0%, #0d9488 55%, #0891b2 100%);
  box-shadow: 0 6px 18px rgba(13, 148, 136, 0.28);
  animation: community-cta-glow 2.6s ease-in-out infinite;
  transition:
    transform 0.2s ease,
    filter 0.2s ease;
}

.community-cta:hover {
  transform: translateY(-1px);
  filter: brightness(1.05);
  animation-play-state: paused;
  box-shadow: 0 8px 26px rgba(13, 148, 136, 0.45);
}

.community-cta:focus-visible {
  outline: 2px solid #5eead4;
  outline-offset: 2px;
}

/* 循环扫过的高光 */
.community-cta-sweep {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background-image: linear-gradient(
    100deg,
    transparent 30%,
    rgba(255, 255, 255, 0.45) 50%,
    transparent 70%
  );
  background-size: 220% 100%;
  background-repeat: no-repeat;
  animation: community-cta-sweep 3.2s ease-in-out infinite;
}

.community-cta-icon {
  position: relative;
  z-index: 1;
  flex-shrink: 0;
  width: 1.25rem;
  height: 1.25rem;
}

.community-cta-text {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.2;
}

.community-cta-title {
  font-size: 0.8125rem;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.community-cta-sub {
  margin-top: 0.125rem;
  font-size: 0.6875rem;
  color: rgba(255, 255, 255, 0.88);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.community-cta-collapsed {
  justify-content: center;
  padding-left: 0;
  padding-right: 0;
}

.community-cta-collapsed .community-cta-text {
  display: none;
}

@keyframes community-cta-glow {
  0%,
  100% {
    box-shadow: 0 4px 14px rgba(13, 148, 136, 0.24);
  }
  50% {
    box-shadow: 0 6px 24px rgba(20, 184, 166, 0.55);
  }
}

@keyframes community-cta-sweep {
  0% {
    background-position: -120% 0;
  }
  55%,
  100% {
    background-position: 220% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .community-cta,
  .community-cta-sweep {
    animation: none;
  }
}
</style>
