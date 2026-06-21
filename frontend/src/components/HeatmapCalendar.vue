<template>
  <div class="heatmap">
    <div class="heatmap-head">
      <div class="heatmap-title">📊 最近 {{ days }} 天打卡</div>
      <div class="heatmap-summary">
        <span>{{ activeDays }} 天有记录</span>
        <span class="dot">·</span>
        <span>共 {{ totalCount }} 条</span>
      </div>
    </div>

    <div class="heatmap-grid-wrap">
      <div
        class="heatmap-grid"
        :style="{ gridTemplateColumns: `repeat(${weeks}, 12px)` }"
      >
        <div
          v-for="cell in cells"
          :key="cell.date"
          class="heatmap-cell"
          :class="'lv-' + cell.level"
          :title="`${cell.date} · ${cell.count} 条`"
        ></div>
      </div>
    </div>

    <div class="heatmap-legend">
      <span class="legend-text">少</span>
      <span class="heatmap-cell lv-0"></span>
      <span class="heatmap-cell lv-1"></span>
      <span class="heatmap-cell lv-2"></span>
      <span class="heatmap-cell lv-3"></span>
      <span class="heatmap-cell lv-4"></span>
      <span class="legend-text">多</span>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import api from '../api'

const props = defineProps({
  days: { type: Number, default: 84 },
})

const items = ref([])

const weeks = computed(() => Math.ceil(props.days / 7))

// 把每天的打卡数转成 0-4 的色阶。
function levelOf(count) {
  if (count === 0) return 0
  if (count === 1) return 1
  if (count <= 2) return 2
  if (count <= 4) return 3
  return 4
}

const cells = computed(() => {
  // grid 列优先（每列是一周，从周日到周六），首列用空 cell 补齐。
  if (items.value.length === 0) return []
  const first = new Date(items.value[0].date + 'T00:00:00')
  const padTop = first.getDay() // 0=Sunday
  const cells = []
  for (let i = 0; i < padTop; i++) {
    cells.push({ date: '__pad_' + i, count: 0, level: -1 })
  }
  for (const it of items.value) {
    cells.push({ date: it.date, count: it.count, level: levelOf(it.count) })
  }
  return cells
})

const activeDays = computed(() => items.value.filter((i) => i.count > 0).length)
const totalCount = computed(() => items.value.reduce((s, i) => s + i.count, 0))

async function load() {
  const res = await api.get('/heatmap', { params: { days: props.days } })
  items.value = res.items
}

onMounted(load)
</script>

<style scoped>
.heatmap {
  background: #fff;
  margin: 12px;
  padding: 14px;
  border-radius: 12px;
}
.heatmap-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 10px;
}
.heatmap-title {
  font-size: 14px;
  font-weight: 600;
  color: #111827;
}
.heatmap-summary {
  font-size: 12px;
  color: #6b7280;
}
.heatmap-summary .dot { margin: 0 4px; color: #d1d5db; }

.heatmap-grid-wrap {
  overflow-x: auto;
}
.heatmap-grid {
  display: grid;
  grid-auto-flow: column;
  grid-template-rows: repeat(7, 12px);
  gap: 3px;
}
.heatmap-cell {
  width: 12px;
  height: 12px;
  border-radius: 2px;
  background: #ebedf0;
  display: inline-block;
}
.heatmap-cell.lv--1 { background: transparent; }
.heatmap-cell.lv-0 { background: #ebedf0; }
.heatmap-cell.lv-1 { background: #c6e6ff; }
.heatmap-cell.lv-2 { background: #7cc4ff; }
.heatmap-cell.lv-3 { background: #1989fa; }
.heatmap-cell.lv-4 { background: #0d6efd; }

.heatmap-legend {
  display: flex;
  align-items: center;
  gap: 3px;
  margin-top: 10px;
  justify-content: flex-end;
  font-size: 11px;
  color: #9ca3af;
}
.legend-text { padding: 0 4px; }
</style>
