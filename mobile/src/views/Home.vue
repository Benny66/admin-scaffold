<template>
  <div class="workbench">
    <!-- ① 顶部品牌/欢迎条：问候语按时段变化，比「欢迎使用 XX」更像给人看的 -->
    <div class="hero" :style="heroStyle">
      <div class="hero-row">
        <van-image
          v-if="appStore.logoAvailable"
          round
          width="44"
          height="44"
          fit="contain"
          :src="appStore.logo"
          @error="appStore.markLogoFailed()"
        />
        <div v-else class="avatar-fallback">
          {{ (userInfo?.real_name || userInfo?.username || 'U').charAt(0) }}
        </div>
        <div class="hero-text">
          <div class="greeting">{{ greeting }}，{{ userInfo?.real_name || userInfo?.username || '同事' }}</div>
          <div class="sub">{{ systemName }} · 移动工作台</div>
        </div>
      </div>
    </div>

    <!-- ② 今日统计：数据源 GET /api/dashboard/summary，口径是自然日半开区间 -->
    <div class="section-head">
      <span class="section-title">今日</span>
      <span class="section-date">{{ summary.date || today }}</span>
    </div>
    <StatCards :items="statItems" />
    <div v-if="statsFailed" class="stats-fallback" @click="loadSummary">
      <van-icon name="replay" /> 统计暂时取不到，点此重试
    </div>

    <!-- ③ 快捷操作：开单 / 新增 这类动作的固定入口，登记在 config/workbench.js -->
    <div class="section-head">
      <span class="section-title">快捷操作</span>
    </div>
    <QuickActions :actions="actionItems" @action="handleAction" />
  </div>

  <AppFooter />
</template>

<script setup>
import { computed, onActivated, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { useAppStore } from '@/stores/app'
import { getDashboardSummary } from '@/api'
import { quickActions, workbenchStats } from '@/config/workbench'
import StatCards from '@/components/StatCards.vue'
import QuickActions from '@/components/QuickActions.vue'
import AppFooter from '@/components/AppFooter.vue'

const appStore = useAppStore()
const router = useRouter()

const userInfo = computed(() => appStore.userInfo)
const systemName = computed(() => appStore.systemName || 'Base Admin')

const today = new Date().toISOString().slice(0, 10)

// 问候语：按访客本地时间分四档，不需要后端参与
const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '凌晨好'
  if (h < 12) return '上午好'
  if (h < 18) return '下午好'
  return '晚上好'
})

const heroStyle = computed(() => ({
  backgroundImage: appStore.loginBgMobile ? `url(${appStore.loginBgMobile})` : undefined,
}))

const summary = ref({ date: '', stats: [] })
const statsFailed = ref(false)
const loading = ref(false)

// 后端返回的 stats 按 key 对齐配置：配置决定顺序、图标与权限，后端决定数值。
// 后端多返的不展示（前端没配就不该出现），配置了但后端没返的显示「—」。
const statItems = computed(() =>
  workbenchStats
    .filter((s) => appStore.hasPermission(s.permission))
    .map((s) => {
      const hit = summary.value.stats.find((x) => x.key === s.key)
      return {
        key: s.key,
        title: s.title,
        icon: s.icon,
        unit: hit && hit.unit !== undefined ? hit.unit : s.unit,
        value: hit ? hit.value : null,
      }
    })
)

const actionItems = computed(() => quickActions.filter((a) => appStore.hasPermission(a.permission)))

async function loadSummary() {
  if (loading.value) return
  loading.value = true
  statsFailed.value = false
  try {
    const res = await getDashboardSummary()
    summary.value = { date: res.data?.date || '', stats: res.data?.stats || [] }
  } catch (e) {
    // 统计失败不该挡住业务入口：卡片显示「—」，给一条可点重试的提示
    statsFailed.value = true
    summary.value = { date: '', stats: [] }
  } finally {
    loading.value = false
  }
}

function handleAction(item) {
  if (!item.to) {
    showToast('该操作接入业务后可用')
    return
  }
  router.push(item.to)
}

onMounted(async () => {
  // 品牌信息由 App.vue 统一拉取，这里只管业务统计
  await loadSummary()
})

// 从新增页返回工作台时刷一次统计（页面若被 keep-alive 缓存也会走这里）
onActivated(loadSummary)
</script>

<style scoped>
.workbench {
  min-height: 100%;
  padding-bottom: 8px;
}
.hero {
  padding: 20px 16px 24px;
  /* 与登录页同一套品牌渐变：主色由 logo 提取后注入 --brand-from/--brand-to，
     写死 #1989fa 会让 hero 永远停在 Vant 蓝，和按钮/登录页割裂。 */
  background: linear-gradient(
    135deg,
    var(--brand-from, #1f6feb) 0%,
    var(--brand-to, #0d3b8c) 100%
  );
  background-size: cover;
  background-position: center;
  color: #fff;
  margin-bottom: 16px;
}
.hero-row {
  display: flex;
  align-items: center;
}
.hero-text {
  margin-left: 12px;
}
.greeting {
  font-size: 17px;
  font-weight: 600;
}
.sub {
  font-size: 12px;
  opacity: 0.85;
  margin-top: 4px;
}
.avatar-fallback {
  width: 44px;
  height: 44px;
  line-height: 44px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.25);
  color: #fff;
  font-size: 18px;
  text-align: center;
}
.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  padding: 0 16px 8px;
}
.section-title {
  font-size: 15px;
  font-weight: 600;
  color: #323233;
}
.section-date {
  font-size: 12px;
  color: #969799;
}
.stats-fallback {
  padding: 0 16px 12px;
  font-size: 12px;
  color: #ee0a24;
}
</style>
