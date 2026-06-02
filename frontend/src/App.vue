<script lang="ts" setup>
import { ref, onMounted, computed, onUnmounted } from 'vue'
import { GetItems, Calculate } from '../wailsjs/go/main/App';
import { main } from '../wailsjs/go/models';
import { react } from '@babel/types';

const items = ref<main.Item[]>([])
const selectedItem = ref<string>('')
const qty = ref<number>(1)
const result = ref<main.CalculationResult | null>(null)
const search = ref<string>('')
const hoveredNode = ref<number | null>(null)

const filteredItems = computed(() => 
  items.value.filter(i => i.Name.toLowerCase().includes(search.value.toLowerCase()))
)

onMounted(async () => {
  items.value = await GetItems()
  window.addEventListener('mouseup', onMouseUp)
})

onUnmounted(() => {
  window.removeEventListener('mouseup', onMouseUp)
})

async function calculate() {
  if (!selectedItem.value) return
  result.value = await Calculate(selectedItem.value, qty.value)
}


const NODE_WIDTH = 100
const NODE_HEIGHT = 50
const COL_WIDTH = 150
const ROW_HEIGHT = 80
const CURVE_OFFSET = 5
const HOVER_EXTRA = 50

function nodeX(node: any) {
  return node.X * COL_WIDTH
}

function nodeY(node: any) {
  return node.Y * ROW_HEIGHT
}

function edgePath(from: any, to: any) {
  const sx = nodeX(from) + NODE_WIDTH
  const sy = nodeY(from) + NODE_HEIGHT / 2
  const ex = nodeX(to)
  const ey = nodeY(to) + NODE_HEIGHT / 2
  const bendX = ex - (COL_WIDTH - NODE_WIDTH) / 2

  if (Math.abs(sy - ey) < 1) {
    return `M ${sx} ${sy} L ${ex} ${ey}`
  }

  const dir = ey > sy ? 1 : -1
  const r = CURVE_OFFSET

  return `M ${sx} ${sy}
          L ${bendX - r} ${sy} 
          Q ${bendX} ${sy} ${bendX} ${sy + dir * r}
          L ${bendX} ${ey - dir * r}
          Q ${bendX} ${ey} ${bendX + r} ${ey}
          L ${ex} ${ey}`
}

const zoom = ref(1)
const panX = ref(0)
const panY = ref(0)

function onWheel(e: WheelEvent) {
  const delta = e.deltaY > 0 ? 0.9 : 1.1
  const newZoom = Math.max(0.2, Math.min(3, zoom.value * delta))

  const rect = (e.currentTarget as SVGElement).getBoundingClientRect()
  const mouseX = e.clientX - rect.left
  const mouseY = e.clientY - rect.top

  panX.value = mouseX - (mouseX - panX.value) * (newZoom / zoom.value)
  panY.value = mouseY - (mouseY - panY.value) * (newZoom / zoom.value)
  
  zoom.value = newZoom
}

const isDragging = ref(false)
const dragStart = ref({ x: 0, y: 0 })

function onMouseDown(e: MouseEvent) {
  isDragging.value = true
  dragStart.value = { x: e.clientX - panX.value, y: e.clientY - panY.value }
}

function onMouseMove(e: MouseEvent) {
  if (!isDragging.value) return
  const newPanY = e.clientY - dragStart.value.y
  console.log('panY', panY.value, '→', newPanY, 'dragStart.y', dragStart.value.y)
  panX.value = e.clientX - dragStart.value.x
  panY.value = newPanY
}

function onMouseUp() {
  isDragging.value = false
}
</script>

<template>
  <div class="app">
    <div class="controls">
      <div class="selector">
        <label>SEARCH PRODUCT</label>
        <input v-model="search" placeholder="filter items..."/>
        <div class="item-buttons">
          <button
            v-for="item in filteredItems"
            :key="item.ID"
            :class="{ active: selectedItem === item.ID }"
            @click="selectedItem = item.ID; calculate()"
          >
            {{ item.Name }}
          </button>
        </div>
      </div>

      <div class="quantity">
        <label>QUANTITY</label>
        <input v-model.number="qty" type="number" min="1" max="10000">
        <div class="qty-presets">
          <button v-for="n in [1, 10, 50, 100]" :key="n" @click="qty = n; calculate()">
            x{{ n }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="result" class="graph-container">
      <svg
        width="100%"
        height="600"
        @wheel.prevent="onWheel"
        @mousedown="onMouseDown"
        @mousemove="onMouseMove"
      >
        <rect width="100%" height="100%" fill="transparent" />
        <g :transform="`translate(${panX}, ${panY}) scale(${zoom})`">
          <path
            v-for="(edge, i) in result.Graph?.Edges"
            :key="i"
            :d="edgePath(
              result.Graph?.Nodes[edge.From],
              result.Graph?.Nodes[edge.To]
            )"
            style="fill: none; stroke: var(--border); stroke-width: 2"
          />

          <g
            v-for="(node, i) in result.Graph?.Nodes"
            :key="node.ID + node.X + node.Y"
            :transform="`translate(${nodeX(node)}, ${nodeY(node)})`"
            @mouseenter="!isDragging && (hoveredNode = i)"
            @mouseleave="!isDragging && (hoveredNode = null)"
          >
            <rect
              :width="hoveredNode === i ? NODE_WIDTH + 20 : NODE_WIDTH"
              :height="hoveredNode === i ? NODE_HEIGHT + HOVER_EXTRA : NODE_HEIGHT"
              :x="hoveredNode === i ? -10 : 0"
              :y="hoveredNode === i ? -HOVER_EXTRA / 2 : 0"
              style="fill: var(--bg-surface); stroke: var(--border)"
              rx="4"
            />
            <text
              :x="NODE_WIDTH / 2"
              :y="NODE_HEIGHT / 2 - 6"
              text-anchor="middle"
              style="fill: var(--text-secondary)"
            >
              {{ node.Name }}
            </text>
            <text
              :x="NODE_WIDTH / 2"
              :y="NODE_HEIGHT / 2 + 10"
              text-anchor="middle"
              style="fill: var(--accent-green)"
            >
              × {{ node.Quantity }}
            </text>
            <text v-show="hoveredNode == i"
              :x="NODE_WIDTH / 2" 
              :y="NODE_HEIGHT / 2 + 24"
              style="fill: var(--accent-blue)"
              text-anchor="middle" 
            >
              {{ node.Machine }}
            </text>
            <text v-show="hoveredNode == i"
              :x="NODE_WIDTH / 2" 
              :y="NODE_HEIGHT / 2 + 38"
              style="fill: var(--accent-yellow)"
              text-anchor="middle"
            >
              {{ node.SellPrice.toLocaleString() }}
            </text>
          </g>
        </g>
      </svg>
      <button @click="zoom = 1; panX = 0; panY = 0" class="reset-zoom">
        Reset View
      </button>
    </div>

    <div v-if="result" class="result">
      <div class="result-header">
        <span class="result-title">{{ result.Item.ID }}</span>
        <span class="result-qty">x {{ result.Item.Quantity }}</span>
      </div>
      <div
        v-for="(entries, tier) in result.ByTier"
        :key="tier"
        class="tier-group"
      >
        <div class="tier-label">TIER {{ tier }}</div>
        <div class="tier-entries">
          <div
            v-for="entry in entries"
            :key="entry.ID"
            class="entry"
          >
            <span class="entry-name">{{ entry.ID }}</span>
            <span class="entry-qty">{{ entry.Quantity }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style>
:root {
  --bg-base: #0d0f14;
  --bg-surface: #141820;
  --bg-elevated: #1a1f2e;
  --bg-active: #1e3a5f;

  --border: #2a3040;
  --border-active: #5b8dd9;

  --text-primary: #e8edf5;
  --text-secondary: #c8d0dc;
  --text-muted: #7a8599;
  --text-dim: #4a5568;

  --accent-blue: #5b8dd9;
  --accent-green: #7ec86b;
  --accent-yellow: #f5c842;
  --accent-orange: #e09d3d;
  --accent-purple: #b45dff;

  --font: 'Courier New', monospace;
}

body {
  background: var(--bg-base);
  color: var(--text-secondary);
  font-family: var(--font);
  min-height: 100vh;
}

.app {
  padding: 24px;
  max-width: 1000px;
  margin: 0 auto;
}

.controls {
  display: grid;
  grid-template-columns: 1fr 200px;
  gap: 16px;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  padding: 20px;
  margin-bottom: 24px;
}

label {
  font-size: 10px;
  letter-spacing: 2px;
  color: var(--accent-blue);
  display: block;
  margin-bottom: 8px;
}

input {
  width: 100%;
  background: var(--bg-base);
  border: 1px solid var(--border);
  color: var(--text-secondary);
  padding: 8px 12px;
  font-size: 13px;
  font-family: inherit;
  outline: none;
  margin-bottom: 10px;
}

.item-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 200px;
  overflow-y: auto;
}

.item-buttons button {
  padding: 5px 12px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  color: var(--text-muted);
  cursor: pointer;
  font-size: 12px;
  font-family: inherit;
  transition: all 0.1s;
}

.item-buttons button.active {
  background: var(--bg-active);
  border-color: var(--border-active);
  color: var(--text-primary);
}

.item-buttons button:hover {
  border-color: var(--accent-blue);
  color: var(--text-secondary);
}

.qty-presets {
  display: flex;
  gap: 6px;
  margin-top: 8px;
}

.qty-presets button {
  flex: 1;
  padding: 5px 0;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  color: var(--text-dim);
  cursor: pointer;
  font-size: 11px;
  font-family: inherit;
}

.qty-presets button:hover {
  border-color: var(--accent-blue);
  color: var(--accent-blue);
}

input[type="number"] {
  color: var(--accent-yellow);
  font-size: 22px;
  font-weight: bold;
  text-align: center;
}

.result {
  background: var(--bg-surface);
  border: 1px solid var(--border);
  padding: 20px;
}

.result-header {
  font-size: 18px;
  font-weight: bold;
  color: var(--text-primary);
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border);
}

.result-qty {
  color: var(--accent-yellow);
  margin-left: 8px;
}

.tier-group {
  margin-bottom: 16px;
}

.tier-label {
  font-size: 10px;
  letter-spacing: 3px;
  color: var(--accent-blue);
  margin-bottom: 8px;
}

.tier-entries {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.entry {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  border-bottom: 1px solid var(--bg-elevated);
}

.entry-name {
  color: var(--text-muted);
  font-size: 13px;
}

.entry-qty {
  color: var(--accent-green);
  font-size: 14px;
  font-weight: bold;
}

.graph-container {
  width: 100%;
  height: 600px;
  border: 1px solid var(--border);
  overflow: hidden;
}

.graph-container text {
  font-family: var(--font);
  font-size: 12px;
}

.graph-container svg {
  cursor: grab;
}

.graph-container svg:active {
  cursor: grabbing;
}

.graph-container g {
  will-change: transform;
}

.graph-container rect {
  transition: x 0.15s ease, y 0.15s ease, width 0.15s ease, height 0.15s ease;
}

.graph-container text {
  transition: opacity 0.4s ease;
}
</style>