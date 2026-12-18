<template>
  <div v-if="entries.length" class="podium-stage" role="list">
    <template v-for="slot in podiumSlots" :key="slot.rank">
      <div
        v-if="slot.entry"
        class="podium-col"
        :class="[`podium-place-${slot.rank}`, { 'is-me': slot.entry.isMe }]"
        role="listitem"
        :aria-label="`${t('leaderboard.columns.rank')} ${slot.rank}`"
      >
        <div class="podium-winner">
          <svg
            v-if="slot.rank === 1"
            class="podium-crown-svg"
            viewBox="0 0 48 32"
            aria-hidden="true"
          >
            <path
              d="M5 25 9 11l8 7 7-12 7 12 8-7 4 14Z"
              fill="#f1b63d"
              stroke="#c98618"
              stroke-width="1.4"
              stroke-linejoin="round"
            />
            <path
              d="M7 23.5h34l1 4H6Z"
              fill="#ffd977"
              stroke="#d99a24"
              stroke-width="1"
              stroke-linejoin="round"
            />
            <circle cx="9" cy="9.5" r="2.4" fill="#ffe8a3" stroke="#d99a24" stroke-width="1" />
            <circle cx="24" cy="4.5" r="2.8" fill="#ffe8a3" stroke="#d99a24" stroke-width="1" />
            <circle cx="39" cy="9.5" r="2.4" fill="#ffe8a3" stroke="#d99a24" stroke-width="1" />
          </svg>
          <div class="podium-avatar">
            <span class="podium-ribbon" :class="`podium-ribbon-${slot.rank}`">{{ slot.rank }}</span>
            <div class="podium-medallion" :class="`podium-medallion-${slot.rank}`">
              <span class="podium-monogram">{{ slot.rank }}</span>
            </div>
          </div>
          <p class="podium-name-row">
            <span class="podium-name" :title="slot.entry.name">{{ slot.entry.name }}</span>
            <span v-if="slot.entry.isMe" class="me-badge">{{ t('leaderboard.me') }}</span>
          </p>
          <p
            class="podium-points tabular-nums"
            :class="{ 'is-amount': isAmount }"
            :title="`${formatValue(slot.entry.points)} ${valueLabel}`"
          >
            <span class="podium-points-value">{{ formatValue(slot.entry.points) }}</span>
            <span class="podium-label">{{ valueLabel }}</span>
          </p>
        </div>
        <div class="podium-block" :class="`podium-block-${slot.rank}`">
          <span class="podium-block-top"></span>
          <span class="podium-block-side"></span>
          <span class="podium-block-num">{{ slot.rank }}</span>
        </div>
      </div>
      <div v-else class="podium-col podium-empty" aria-hidden="true"></div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { LeaderboardEntry } from './useLeaderboards'

interface Props {
  entries: LeaderboardEntry[]
  valueLabel: string
  isAmount?: boolean
  formatValue: (value: number) => string
}

const props = withDefaults(defineProps<Props>(), {
  isAmount: false
})

const { t } = useI18n()

const podiumSlots = computed(() =>
  [2, 1, 3].map((rank) => ({
    rank,
    entry: props.entries.find((entry) => entry.rank === rank) ?? null
  }))
)
</script>

<style scoped>
.podium-stage {
  --lb-ink: #302c42;
  --lb-accent: var(--board-accent, rgb(var(--color-primary-600)));
  --lb-amber: var(--board-amount, #c9761c);
  position: relative;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: end;
  gap: 2px;
  width: 100%;
  max-width: 340px;
  margin-inline: auto;
  padding: 18px 2px 0;
  border-radius: 16px;
  color: var(--lb-ink);
  background:
    radial-gradient(ellipse 62% 42% at 50% 100%, rgba(165, 136, 240, 0.18), transparent 72%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.24), rgba(255, 255, 255, 0));
}

.dark .podium-stage {
  --lb-ink: #eeebf7;
  --lb-accent: var(--board-accent, rgb(var(--color-primary-400)));
  --lb-amber: var(--board-amount, #ffd977);
  background:
    radial-gradient(ellipse 62% 42% at 50% 100%, rgba(154, 124, 235, 0.2), transparent 72%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0));
}

.podium-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  min-width: 0;
}

.podium-winner {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  min-width: 0;
  margin-bottom: 6px;
}

.podium-crown-svg {
  width: 34px;
  height: 23px;
  margin-bottom: -1px;
  filter: drop-shadow(0 4px 6px rgba(196, 126, 16, 0.35));
}

.podium-avatar {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 8px;
}

.podium-place-1 .podium-avatar::before {
  content: '';
  position: absolute;
  width: 84px;
  height: 84px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 224, 146, 0.55), transparent 66%);
  filter: blur(4px);
  pointer-events: none;
}

.podium-ribbon {
  position: absolute;
  top: -8px;
  left: 50%;
  z-index: 3;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 27px;
  height: 17px;
  padding: 0 8px;
  transform: translateX(-50%);
  border-radius: 4px 4px 3px 3px;
  background: var(--ribbon);
  color: #fff;
  font-size: 10px;
  font-weight: 800;
  line-height: 1;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.25);
  box-shadow:
    0 2px 5px rgba(60, 40, 110, 0.22),
    inset 0 1px 0 rgba(255, 255, 255, 0.45);
}

.podium-ribbon::before,
.podium-ribbon::after {
  content: '';
  position: absolute;
  top: 5px;
  width: 12px;
  height: 12px;
  background: var(--ribbon-tail);
  z-index: -1;
}

.podium-ribbon::before {
  left: -8px;
  clip-path: polygon(0 0, 100% 0, 100% 100%, 0 100%, 34% 50%);
}

.podium-ribbon::after {
  right: -8px;
  clip-path: polygon(0 0, 100% 0, 66% 50%, 100% 100%, 0 100%);
}

.podium-ribbon-1 {
  --ribbon: linear-gradient(180deg, #ffe089, #e39a26);
  --ribbon-tail: #c47d12;
}

.podium-ribbon-2 {
  --ribbon: linear-gradient(180deg, #edf1f7, #aab4c5);
  --ribbon-tail: #7b8598;
}

.podium-ribbon-3 {
  --ribbon: linear-gradient(180deg, #efbe97, #bd7448);
  --ribbon-tail: #8d5433;
}

.podium-medallion {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 50%;
  border: 2px solid rgba(255, 255, 255, 0.88);
  background: radial-gradient(circle at 32% 24%, #d9cdff 0%, #a98ff5 55%, #8668de 100%);
  box-shadow:
    0 0 0 2px rgba(255, 255, 255, 0.55),
    0 6px 14px -5px rgba(78, 50, 155, 0.42),
    inset 0 2px 7px rgba(255, 255, 255, 0.55),
    inset 0 -4px 8px rgba(90, 58, 180, 0.2);
}

.podium-medallion-1 {
  width: 58px;
  height: 58px;
  border-color: #f3c85c;
  background: radial-gradient(circle at 32% 24%, #fff4c8 0%, #f5c858 46%, #dd9b23 74%, #b5730d 100%);
  box-shadow:
    0 0 0 2px rgba(255, 247, 218, 0.85),
    0 0 0 4px rgba(231, 173, 60, 0.42),
    0 9px 18px -6px rgba(199, 130, 20, 0.62),
    inset 0 2px 8px rgba(255, 255, 255, 0.6),
    inset 0 -5px 10px rgba(120, 74, 8, 0.26);
}

.podium-place-1 .podium-medallion::after {
  content: '';
  position: absolute;
  inset: -8px -17px;
  z-index: 0;
  border: 1px solid rgba(255, 215, 130, 0.62);
  border-radius: 50%;
  transform: rotate(-24deg);
  pointer-events: none;
}

.podium-medallion-2 {
  border-color: #d6ddeb;
  background: radial-gradient(circle at 32% 24%, #ffffff 0%, #e2e9f3 44%, #b0bdd2 74%, #8796ae 100%);
  box-shadow:
    0 0 0 2px rgba(255, 255, 255, 0.72),
    0 0 0 4px rgba(160, 174, 198, 0.3),
    0 7px 15px -5px rgba(82, 95, 125, 0.45),
    inset 0 2px 7px rgba(255, 255, 255, 0.55),
    inset 0 -4px 8px rgba(55, 72, 98, 0.2);
}

.podium-medallion-3 {
  width: 46px;
  height: 46px;
  border-color: #e0a57b;
  background: radial-gradient(circle at 32% 24%, #ffe8d2 0%, #eab186 46%, #c47c4d 74%, #99562d 100%);
  box-shadow:
    0 0 0 2px rgba(255, 245, 235, 0.75),
    0 0 0 4px rgba(190, 120, 74, 0.28),
    0 7px 15px -5px rgba(145, 84, 44, 0.48),
    inset 0 2px 7px rgba(255, 255, 255, 0.5),
    inset 0 -4px 8px rgba(110, 58, 28, 0.24);
}

.podium-monogram {
  position: relative;
  z-index: 1;
  font-family: ui-serif, Georgia, 'Times New Roman', serif;
  font-size: 21px;
  font-weight: 700;
  line-height: 1;
  color: #fff;
  text-shadow: 0 2px 4px rgba(70, 45, 130, 0.32);
}

.podium-place-1 .podium-monogram {
  font-size: 27px;
  color: #5c3604;
  text-shadow: 0 1px 0 rgba(255, 248, 222, 0.55);
}

.podium-place-2 .podium-monogram {
  color: #334155;
  text-shadow: 0 1px 0 rgba(255, 255, 255, 0.55);
}

.podium-place-3 .podium-monogram {
  font-size: 19px;
  color: #5a2a12;
  text-shadow: 0 1px 0 rgba(255, 238, 224, 0.5);
}

.podium-name-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  margin-top: 7px;
  padding: 0 2px;
  overflow: hidden;
}

.podium-name {
  min-width: 0;
  max-width: 100%;
  font-size: 11px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.me-badge {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 1px 5px;
  border-radius: 999px;
  background: var(--lb-accent);
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  line-height: 1.3;
  white-space: nowrap;
}

.podium-points {
  display: flex;
  flex-direction: column;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: center;
  gap: 1px;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  margin-top: 2px;
  padding: 0 2px;
}

.podium-points-value {
  display: block;
  max-width: 100%;
  font-size: 16px;
  font-weight: 800;
  line-height: 1.15;
  color: var(--lb-accent);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.podium-place-1 .podium-points-value {
  font-size: 18px;
}

.podium-points.is-amount .podium-points-value {
  font-size: 13px;
  color: var(--lb-amber);
}

.podium-label {
  max-width: 100%;
  font-size: 10px;
  line-height: 1.2;
  opacity: 0.55;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.podium-block {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: calc(100% - 12px);
  border-radius: 7px 7px 4px 4px;
  box-shadow:
    0 14px 20px -14px rgba(70, 44, 130, 0.58),
    inset 0 2px 0 rgba(255, 255, 255, 0.5),
    inset 0 -12px 18px rgba(0, 0, 0, 0.08);
}

.podium-block-top {
  position: absolute;
  left: 2px;
  top: -7px;
  width: calc(100% - 2px);
  height: 14px;
  transform: skewX(-36deg);
  transform-origin: left bottom;
  border-radius: 5px 5px 0 0;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.55);
}

.podium-block-side {
  position: absolute;
  right: -10px;
  top: -7px;
  width: 10px;
  transform: skewY(-36deg);
  transform-origin: left top;
  border-radius: 0 4px 0 0;
}

.podium-block-num {
  position: relative;
  z-index: 1;
  font-size: 24px;
  font-weight: 800;
  line-height: 1;
  color: rgba(255, 255, 255, 0.78);
  text-shadow:
    0 1px 0 rgba(255, 255, 255, 0.45),
    0 3px 6px rgba(55, 35, 12, 0.24);
}

.podium-place-1 .podium-block { height: 84px; }
.podium-place-1 .podium-block .podium-block-side { height: 84px; }
.podium-place-1 .podium-block-num { font-size: 32px; }
.podium-place-2 .podium-block { height: 64px; }
.podium-place-2 .podium-block .podium-block-side { height: 64px; }
.podium-place-3 .podium-block { height: 50px; }
.podium-place-3 .podium-block .podium-block-side { height: 50px; }
.podium-place-3 .podium-block-num { font-size: 21px; }

.podium-block-1 { background: linear-gradient(180deg, #ffe08a 0%, #edb443 48%, #d49122 100%); }
.podium-block-1 .podium-block-top { background: linear-gradient(180deg, #fff3c6, #ffe08a); }
.podium-block-1 .podium-block-side { background: linear-gradient(180deg, #d99b2c, #a9650f); }
.podium-block-2 { background: linear-gradient(180deg, #f1f4f9 0%, #c6cedc 50%, #a4aec0 100%); }
.podium-block-2 .podium-block-top { background: linear-gradient(180deg, #ffffff, #edf0f6); }
.podium-block-2 .podium-block-side { background: linear-gradient(180deg, #a8b2c4, #747f93); }
.podium-block-3 { background: linear-gradient(180deg, #f1c5a2 0%, #d4956b 52%, #b6754c 100%); }
.podium-block-3 .podium-block-top { background: linear-gradient(180deg, #fbe3ce, #f1c5a2); }
.podium-block-3 .podium-block-side { background: linear-gradient(180deg, #b97850, #854e2e); }

.podium-col.is-me .podium-name {
  color: var(--lb-accent);
  text-decoration: underline;
}

.podium-empty {
  min-height: 1px;
}
</style>
