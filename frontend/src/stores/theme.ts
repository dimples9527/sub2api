/**
 * Theme Store
 * ---------------------------------------------------------------------------
 * 主题自定义切换的单一状态源：预设主题色 / 自定义主色 / 明暗模式 / 字号档位。
 * 通过改写 <html> 上的 CSS 变量驱动全站配色（变量定义见 styles/theme.css）。
 *
 * 与旧版明暗切换共存：
 * - 旧逻辑操作 localStorage('theme') 与 <html>.dark，本 store 读写同一份 key 与 class，
 *   因此两边天然同步；本 store 额外用 'theme-mode' 记录 跟随系统/浅色/深色 三态。
 */

import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

const STORAGE = {
  preset: 'theme-preset',
  customColor: 'theme-custom-color',
  mode: 'theme-mode',
  fontSize: 'theme-font-size',
  intensity: 'theme-intensity',
  legacyTheme: 'theme'
} as const

const SCALE_STEPS = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950] as const
type ScaleStep = (typeof SCALE_STEPS)[number]
type Palette = Record<ScaleStep, string> // 每级为空格分隔的 RGB 通道，如 "20 184 166"

export type ThemeMode = 'system' | 'light' | 'dark'

/** 表面染色强度：standard=仅点缀色 / tint=表面淡染 / vivid=侧边栏整条主题渐变 */
export type ThemeIntensity = 'standard' | 'tint' | 'vivid'

export interface ThemePreset {
  id: string
  nameKey: string
  base: string
  /** 渐变末端撞色：设置后 50~500 用 base、600~950 用 to，按钮天然呈现双色渐变 */
  to?: string
  /** 主题分组 */
  group?: 'classic' | 'bold'
  palette?: Palette // 缺省时用算法从 base 生成
}

/** 默认 teal 精确色板：保证升级前后视觉零差异 */
const DEFAULT_PALETTE: Palette = {
  50: '240 253 250',
  100: '204 251 241',
  200: '153 246 228',
  300: '94 234 212',
  400: '45 212 191',
  500: '20 184 166',
  600: '13 148 136',
  700: '15 118 110',
  800: '17 94 89',
  900: '19 78 74',
  950: '4 47 46'
}

/**
 * 预设主题：base 为主色锚点（500 级），nameKey 对应 i18n theme.presets.*
 * - classic 经典纯色：单色系明暗色阶，稳妥耐看
 * - bold 大胆渐变：base→to 双色撞色，按钮/焦点呈现渐变冲击力
 * 深浅取值参考 2026 UI 配色趋势（多巴胺撞色 / ClickUp 粉紫青渐变 / 电光蓝），
 * 并避开白字对比度不足的浅紫 #8B5CF6（改用更深的 #7C3AED 等）。
 */
export const PRESETS: ThemePreset[] = [
  // ---- 经典纯色 ----
  { id: 'default', nameKey: 'default', base: '#14b8a6', palette: DEFAULT_PALETTE, group: 'classic' },
  { id: 'dawn', nameKey: 'dawn', base: '#f97316', group: 'classic' },
  { id: 'ocean', nameKey: 'ocean', base: '#0891b2', group: 'classic' },
  { id: 'starblue', nameKey: 'starblue', base: '#3b82f6', group: 'classic' },
  { id: 'violet', nameKey: 'violet', base: '#8b5cf6', group: 'classic' },
  { id: 'rose', nameKey: 'rose', base: '#ec4899', group: 'classic' },
  { id: 'rouge', nameKey: 'rouge', base: '#e0218a', group: 'classic' },
  { id: 'orange', nameKey: 'orange', base: '#f97316', group: 'classic' },
  { id: 'lemon', nameKey: 'lemon', base: '#a3b009', group: 'classic' },
  { id: 'emerald', nameKey: 'emerald', base: '#10a35a', group: 'classic' },
  // ---- 大胆渐变（双色撞色）----
  { id: 'neonsunset', nameKey: 'neonsunset', base: '#f43f5e', to: '#8b5cf6', group: 'bold' },
  { id: 'electric', nameKey: 'electric', base: '#2563eb', to: '#06b6d4', group: 'bold' },
  { id: 'candy', nameKey: 'candy', base: '#ec4899', to: '#8338ec', group: 'bold' },
  { id: 'aurora', nameKey: 'aurora', base: '#059669', to: '#0891b2', group: 'bold' },
  { id: 'lava', nameKey: 'lava', base: '#ea580c', to: '#dc2626', group: 'bold' },
  { id: 'twilight', nameKey: 'twilight', base: '#7612fa', to: '#fa24ce', group: 'bold' },
  { id: 'mint', nameKey: 'mint', base: '#0d9488', to: '#3b82f6', group: 'bold' },
  { id: 'gold', nameKey: 'gold', base: '#d97706', to: '#e11d48', group: 'bold' },
  // 猛男粉：亮粉浅阶 + 芭比粉深阶，色调粉嫩明快，按钮白字对比度充足
  { id: 'machopink', nameKey: 'machopink', base: '#ff5cb5', to: '#e0218a', group: 'bold' }
]

/** 字号档位（px） */
export const FONT_SIZES = [13, 14, 15, 16] as const
export type FontSizeLevel = 0 | 1 | 2 | 3

// ---------------------------------------------------------------------------
// 颜色工具：hex -> HSL -> 按明度梯度生成 11 级色板
// 明度梯度参照 Tailwind teal 的各级 lightness，保证观感一致。
// ---------------------------------------------------------------------------
const LIGHTNESS_CURVE = [96.5, 89.4, 78.2, 64.5, 50.4, 40.2, 32.2, 26.3, 21.8, 19.2, 10]

function hexToRgb(hex: string): [number, number, number] {
  const clean = hex.replace('#', '')
  const full =
    clean.length === 3
      ? clean
          .split('')
          .map((c) => c + c)
          .join('')
      : clean
  const num = parseInt(full, 16)
  return [(num >> 16) & 255, (num >> 8) & 255, num & 255]
}

function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
  const rn = r / 255
  const gn = g / 255
  const bn = b / 255
  const max = Math.max(rn, gn, bn)
  const min = Math.min(rn, gn, bn)
  const l = (max + min) / 2
  const d = max - min
  let h = 0
  let s = 0
  if (d !== 0) {
    s = d / (1 - Math.abs(2 * l - 1))
    switch (max) {
      case rn:
        h = ((gn - bn) / d) % 6
        break
      case gn:
        h = (bn - rn) / d + 2
        break
      default:
        h = (rn - gn) / d + 4
    }
    h *= 60
    if (h < 0) h += 360
  }
  return [h, s * 100, l * 100]
}

function hslToRgb(h: number, s: number, l: number): [number, number, number] {
  const sn = s / 100
  const ln = l / 100
  const c = (1 - Math.abs(2 * ln - 1)) * sn
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1))
  const m = ln - c / 2
  let r = 0
  let g = 0
  let b = 0
  if (h < 60) [r, g, b] = [c, x, 0]
  else if (h < 120) [r, g, b] = [x, c, 0]
  else if (h < 180) [r, g, b] = [0, c, x]
  else if (h < 240) [r, g, b] = [0, x, c]
  else if (h < 300) [r, g, b] = [x, 0, c]
  else [r, g, b] = [c, 0, x]
  return [
    Math.round((r + m) * 255),
    Math.round((g + m) * 255),
    Math.round((b + m) * 255)
  ]
}

/** 由一个基准色生成 11 级色板（空格分隔的 RGB 通道） */
export function generatePalette(baseHex: string): Palette {
  const [r, g, b] = hexToRgb(baseHex)
  const [h, s] = rgbToHsl(r, g, b)
  // 极高/极低饱和在浅色端会失真，收敛到合理区间
  const sat = Math.min(90, Math.max(35, s))
  const palette = {} as Palette
  SCALE_STEPS.forEach((step, i) => {
    const [rr, gg, bb] = hslToRgb(h, sat, LIGHTNESS_CURVE[i])
    palette[step] = `${rr} ${gg} ${bb}`
  })
  return palette
}

/**
 * 双色撞色色板：50~400 用 base，500 起过渡到 to 色系。
 * 这样 from-primary-500 → to-primary-600 的按钮会呈现自然的双色渐变，
 * 同时浅色背景/边框（50~200）保持 base 色系的稳定观感。
 */
export function generateDualPalette(baseHex: string, toHex: string): Palette {
  const [br, bg, bb] = hexToRgb(baseHex)
  const [bh, bs] = rgbToHsl(br, bg, bb)
  const [tr, tg, tb] = hexToRgb(toHex)
  const [th, ts] = rgbToHsl(tr, tg, tb)
  const bSat = Math.min(90, Math.max(35, bs))
  const tSat = Math.min(90, Math.max(35, ts))
  const palette = {} as Palette
  SCALE_STEPS.forEach((step, i) => {
    // 索引 0~3（50~400）用 base；4~10（500~950）用 to
    const useBase = i <= 3
    const h = useBase ? bh : th
    const sat = useBase ? bSat : tSat
    const [rr, gg, bb] = hslToRgb(h, sat, LIGHTNESS_CURVE[i])
    palette[step] = `${rr} ${gg} ${bb}`
  })
  return palette
}

/** 解析预设最终色板（精确色板 > 双色生成 > 单色生成） */
export function resolvePalette(preset: ThemePreset): Palette {
  if (preset.palette) return preset.palette
  if (preset.to) return generateDualPalette(preset.base, preset.to)
  return generatePalette(preset.base)
}

function isValidHex(value: string): boolean {
  return /^#?([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(value)
}

// ---------------------------------------------------------------------------
// 表面色：让大面积表面跟随主题。所有返回值均为空格分隔的 RGB 通道。
// 对比度策略：
// - vivid 侧边栏用色板的深阶（800→950），白字在其上对比度充足；
// - 浅色模式的页面/卡片用极浅阶（50）与白/浅灰混合，深字阅读不受影响；
// - 深色模式用极深阶（950/900）与深灰混合，浅字阅读不受影响。
// ---------------------------------------------------------------------------

type Rgb = [number, number, number]

function tripletToRgb(triplet: string): Rgb {
  const [r, g, b] = triplet.trim().split(/\s+/).map(Number)
  return [r, g, b]
}

function rgbToTriplet(rgb: Rgb): string {
  return rgb.map((n) => Math.round(Math.min(255, Math.max(0, n)))).join(' ')
}

/** 按比例混合两个 RGB 通道值，weight 为 b 的占比（0~1） */
function mixTriplets(a: string, b: string, weight: number): string {
  const [r1, g1, b1] = tripletToRgb(a)
  const [r2, g2, b2] = tripletToRgb(b)
  return rgbToTriplet([
    r1 + (r2 - r1) * weight,
    g1 + (g2 - g1) * weight,
    b1 + (b2 - b1) * weight
  ])
}

/** 中性色锚点（取自 tailwind 配置，避免硬编码相位偏差） */
const NEUTRAL = {
  white: '255 255 255',
  gray50: '249 250 251',
  gray100: '243 244 246',
  dark950: '2 6 23',
  dark900: '15 23 42',
  dark700: '30 41 59'
} as const

export interface SurfaceColors {
  page: string
  card: string
  cardBorder: string
  header: string
  sidebar: string
  sidebarFrom: string
  sidebarTo: string
  sidebarFg: string
}

/**
 * 按强度与明暗生成表面色。standard 返回 null，表示不启用任何覆盖（升级零变化）。
 */
export function generateSurfaces(
  palette: Palette,
  dark: boolean,
  intensity: ThemeIntensity
): SurfaceColors | null {
  if (intensity === 'standard') return null

  const p = palette
  const n = NEUTRAL

  if (dark) {
    return {
      page: mixTriplets(n.dark950, p[950], 0.55),
      card: mixTriplets(n.dark900, p[900], 0.28),
      cardBorder: mixTriplets(n.dark700, p[800], 0.35),
      header: mixTriplets(n.dark900, p[950], 0.4),
      sidebar: mixTriplets(n.dark900, p[950], 0.5),
      // 深阶渐变 + 白字：vivid 侧边栏在深色下同样清晰
      sidebarFrom: mixTriplets(p[800], n.dark950, 0.25),
      sidebarTo: mixTriplets(p[950], n.dark950, 0.35),
      sidebarFg: n.white
    }
  }

  if (intensity === 'tint') {
    // 柔和：用浅阶（100）透出明确的主题色，但仍保持浅底深字；
    // 卡片比页面/侧边栏更淡一档，维持层次感。深字对比度不受影响。
    return {
      page: mixTriplets(n.gray50, p[100], 0.55),
      card: mixTriplets(n.white, p[50], 0.72),
      cardBorder: mixTriplets(n.gray100, p[200], 0.5),
      header: mixTriplets(n.white, p[100], 0.45),
      sidebar: mixTriplets(n.white, p[100], 0.55),
      sidebarFrom: n.white,
      sidebarTo: n.white,
      sidebarFg: '55 65 81'
    }
  }

  // vivid 浅色：页面/卡片带浅主题色，侧边栏用深阶渐变 + 白字
  return {
    page: mixTriplets(n.white, p[50], 0.7),
    card: mixTriplets(n.white, p[50], 0.32),
    cardBorder: mixTriplets(n.gray100, p[200], 0.5),
    header: mixTriplets(n.white, p[50], 0.55),
    sidebar: mixTriplets(n.white, p[50], 0.5),
    sidebarFrom: mixTriplets(p[700], p[800], 0.5),
    sidebarTo: mixTriplets(p[900], p[950], 0.5),
    sidebarFg: n.white
  }
}

function readStored(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

function writeStored(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* 隐私模式或存储不可用时静默降级 */
  }
}

function removeStored(key: string): void {
  try {
    localStorage.removeItem(key)
  } catch {
    /* 忽略 */
  }
}

export const useThemeStore = defineStore('theme', () => {
  const presetId = ref<string>('default')
  const customColor = ref<string>('')
  const mode = ref<ThemeMode>('system')
  const fontSizeLevel = ref<FontSizeLevel>(0)
  // 默认 vivid：让主题切换效果明显；用户可在主题工坊切回 standard/tint
  const intensity = ref<ThemeIntensity>('vivid')
  const initialized = ref(false)

  // 避免 MutationObserver 把 store 自己触发的 class 变化误判为外部切换
  let applying = false

  const currentPreset = computed(
    () => PRESETS.find((p) => p.id === presetId.value) ?? PRESETS[0]
  )

  const palette = computed<Palette>(() => {
    if (presetId.value === 'custom' && isValidHex(customColor.value)) {
      return generatePalette(customColor.value)
    }
    return resolvePalette(currentPreset.value)
  })

  const fontSize = computed(() => FONT_SIZES[fontSizeLevel.value])

  const surfaces = computed(() => generateSurfaces(palette.value, resolveDark(), intensity.value))

  function systemPrefersDark(): boolean {
    return (
      typeof window !== 'undefined' &&
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-color-scheme: dark)').matches
    )
  }

  function resolveDark(): boolean {
    if (mode.value === 'dark') return true
    if (mode.value === 'light') return false
    return systemPrefersDark()
  }

  /** 把当前状态写入 DOM（CSS 变量 + dark class + 字号 + 表面色） */
  function applyToDom(): void {
    if (typeof document === 'undefined') return
    applying = true
    const root = document.documentElement
    const p = palette.value
    SCALE_STEPS.forEach((step) => {
      root.style.setProperty(`--color-primary-${step}`, p[step])
    })
    root.style.setProperty('--app-font-size', `${fontSize.value}px`)

    const dark = resolveDark()
    root.classList.toggle('dark', dark)

    // 表面染色：standard 移除属性使覆盖规则完全不生效；tint/vivid 写入对应变量
    const surface = generateSurfaces(p, dark, intensity.value)
    if (surface) {
      root.setAttribute('data-surface', intensity.value)
      root.style.setProperty('--surface-page', surface.page)
      root.style.setProperty('--surface-card', surface.card)
      root.style.setProperty('--surface-card-border', surface.cardBorder)
      root.style.setProperty('--surface-header', surface.header)
      root.style.setProperty('--surface-sidebar', surface.sidebar)
      root.style.setProperty('--surface-sidebar-from', surface.sidebarFrom)
      root.style.setProperty('--surface-sidebar-to', surface.sidebarTo)
      root.style.setProperty('--surface-sidebar-fg', surface.sidebarFg)
    } else {
      root.removeAttribute('data-surface')
    }

    // 与旧逻辑共用同一个 key，保证散落在各页面的旧切换读到一致状态
    writeStored(STORAGE.legacyTheme, dark ? 'dark' : 'light')
    // 下一帧释放标记，避免覆盖同步触发的 MutationObserver
    requestAnimationFrame(() => {
      applying = false
    })
  }

  function persist(): void {
    writeStored(STORAGE.preset, presetId.value)
    if (presetId.value === 'custom') {
      writeStored(STORAGE.customColor, customColor.value)
    } else {
      removeStored(STORAGE.customColor)
    }
    writeStored(STORAGE.mode, mode.value)
    writeStored(STORAGE.fontSize, String(fontSizeLevel.value))
    writeStored(STORAGE.intensity, intensity.value)
  }

  function applyAndPersist(): void {
    applyToDom()
    persist()
  }

  function setPreset(id: string): void {
    if (id === 'custom') return
    if (!PRESETS.some((p) => p.id === id)) return
    presetId.value = id
    applyAndPersist()
  }

  function setCustomColor(hex: string): void {
    if (!isValidHex(hex)) return
    presetId.value = 'custom'
    customColor.value = hex.startsWith('#') ? hex : `#${hex}`
    applyAndPersist()
  }

  function setMode(next: ThemeMode): void {
    mode.value = next
    applyAndPersist()
  }

  function toggleDark(): void {
    // 供统一入口使用：在浅色/深色间切换，写入明确模式
    setMode(resolveDark() ? 'light' : 'dark')
  }

  function setFontSize(level: FontSizeLevel): void {
    fontSizeLevel.value = Math.min(FONT_SIZES.length - 1, Math.max(0, level)) as FontSizeLevel
    applyAndPersist()
  }

  function setIntensity(next: ThemeIntensity): void {
    intensity.value = next
    applyAndPersist()
  }

  function reset(): void {
    presetId.value = 'default'
    customColor.value = ''
    mode.value = 'system'
    fontSizeLevel.value = 0
    intensity.value = 'vivid'
    applyAndPersist()
  }

  /** 从 localStorage 恢复状态并应用；应在挂载前调用 */
  function initTheme(): void {
    if (initialized.value) return

    const storedPreset = readStored(STORAGE.preset)
    if (storedPreset === 'custom') {
      const storedColor = readStored(STORAGE.customColor)
      if (storedColor && isValidHex(storedColor)) {
        presetId.value = 'custom'
        customColor.value = storedColor
      }
    } else if (storedPreset && PRESETS.some((p) => p.id === storedPreset)) {
      presetId.value = storedPreset
    }

    const storedMode = readStored(STORAGE.mode)
    if (storedMode === 'light' || storedMode === 'dark' || storedMode === 'system') {
      mode.value = storedMode
    } else {
      // 兼容旧版：没有 theme-mode 时，沿用旧 localStorage('theme') 的明暗选择
      const legacy = readStored(STORAGE.legacyTheme)
      mode.value = legacy === 'dark' || legacy === 'light' ? legacy : 'system'
    }

    const storedSize = Number(readStored(STORAGE.fontSize))
    if (Number.isInteger(storedSize) && storedSize >= 0 && storedSize < FONT_SIZES.length) {
      fontSizeLevel.value = storedSize as FontSizeLevel
    }

    const storedIntensity = readStored(STORAGE.intensity)
    if (
      storedIntensity === 'standard' ||
      storedIntensity === 'tint' ||
      storedIntensity === 'vivid'
    ) {
      intensity.value = storedIntensity
    }

    applyToDom()
    initialized.value = true
    watchSystemChanges()
    watchLegacyToggle()
  }

  /** 跟随系统时，监听系统明暗变化 */
  function watchSystemChanges(): void {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const handler = () => {
      if (mode.value === 'system') applyToDom()
    }
    if (typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', handler)
    } else if (typeof (mq as MediaQueryList & { addListener?: (cb: () => void) => void }).addListener === 'function') {
      ;(mq as MediaQueryList & { addListener: (cb: () => void) => void }).addListener(handler)
    }
  }

  /**
   * 兼容旧版明暗切换：HomeView / KeyUsageView / AppSidebar 里的旧按钮直接改
   * <html>.dark 与 localStorage('theme')。这里监听 class 变化并反推 mode，
   * 使 store 状态始终与页面实际明暗保持一致（双向同步）。
   */
  function watchLegacyToggle(): void {
    if (typeof document === 'undefined' || typeof MutationObserver === 'undefined') return
    const observer = new MutationObserver(() => {
      if (applying) return
      const nowDark = document.documentElement.classList.contains('dark')
      const expected = resolveDark()
      if (nowDark !== expected) {
        mode.value = nowDark ? 'dark' : 'light'
        writeStored(STORAGE.mode, mode.value)
        writeStored(STORAGE.legacyTheme, nowDark ? 'dark' : 'light')
      }
    })
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
  }

  return {
    presetId,
    customColor,
    mode,
    fontSizeLevel,
    intensity,
    initialized,
    currentPreset,
    palette,
    fontSize,
    surfaces,
    presets: PRESETS,
    fontSizes: FONT_SIZES,
    setPreset,
    setCustomColor,
    setMode,
    toggleDark,
    setFontSize,
    setIntensity,
    reset,
    initTheme
  }
})
