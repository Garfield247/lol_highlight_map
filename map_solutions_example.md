# 地图标记方案示例

## 方案 1: Canvas 方案（推荐）

### 核心思路
- 使用 Canvas 绘制地图图片
- 标记坐标直接映射到像素位置
- 缩放和拖拽通过 Canvas transform 实现
- 坐标系统：归一化坐标 (0-1) → 像素坐标 (0-1000)

### 实现示例

```typescript
// CanvasMap.vue
<template>
  <div class="canvas-map-container" ref="containerRef">
    <canvas
      ref="canvasRef"
      @click="handleClick"
      @wheel.prevent="handleWheel"
      @mousedown="startDrag"
      @mousemove="onDrag"
      @mouseup="endDrag"
    ></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue';

interface Marker {
  id: number;
  x: number; // 归一化坐标 0-1
  y: number; // 归一化坐标 0-1
  name: string;
  type: 0 | 1; // 0: 名场面, 1: 冥场面
}

const canvasRef = ref<HTMLCanvasElement | null>(null);
const containerRef = ref<HTMLDivElement | null>(null);
const markers = ref<Marker[]>([]);
const zoom = ref(1);
const offset = ref({ x: 0, y: 0 });
const isDragging = ref(false);
const dragStart = ref({ x: 0, y: 0 });

// 地图原始尺寸（像素）
const MAP_SIZE = 1000;

let mapImage: HTMLImageElement | null = null;

// 加载地图图片
function loadMapImage() {
  const img = new Image();
  img.src = '/full_1kx1k.jpg';
  img.onload = () => {
    mapImage = img;
    draw();
  };
}

// 绘制地图和标记
function draw() {
  const canvas = canvasRef.value;
  if (!canvas || !mapImage) return;

  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  // 清空画布
  ctx.clearRect(0, 0, canvas.width, canvas.height);

  // 保存当前状态
  ctx.save();

  // 应用变换（缩放和偏移）
  ctx.translate(offset.value.x, offset.value.y);
  ctx.scale(zoom.value, zoom.value);

  // 绘制地图
  ctx.drawImage(mapImage, 0, 0, MAP_SIZE, MAP_SIZE);

  // 绘制标记
  markers.value.forEach(marker => {
    // 归一化坐标转换为像素坐标
    const x = marker.x * MAP_SIZE;
    const y = marker.y * MAP_SIZE;

    // 绘制标记点
    ctx.beginPath();
    ctx.arc(x, y, 5, 0, Math.PI * 2);
    ctx.fillStyle = marker.type === 0 ? '#0ac8b9' : '#c43c3c';
    ctx.fill();
    ctx.shadowBlur = 10;
    ctx.shadowColor = marker.type === 0 ? '#0ac8b9' : '#c43c3c';
  });

  // 恢复状态
  ctx.restore();
}

// 处理点击
function handleClick(e: MouseEvent) {
  const canvas = canvasRef.value;
  if (!canvas || !mapImage) return;

  const rect = canvas.getBoundingClientRect();
  const clickX = e.clientX - rect.left;
  const clickY = e.clientY - rect.top;

  // 反变换到地图坐标系
  const mapX = (clickX - offset.value.x) / zoom.value;
  const mapY = (clickY - offset.value.y) / zoom.value;

  // 转换为归一化坐标
  const normalizedX = mapX / MAP_SIZE;
  const normalizedY = mapY / MAP_SIZE;

  // 限制在 0-1 范围内
  const x = Math.max(0, Math.min(1, Number(normalizedX.toFixed(3))));
  const y = Math.max(0, Math.min(1, Number(normalizedY.toFixed(3))));

  console.log('点击坐标:', { x, y });
}

// 处理缩放
function handleWheel(e: WheelEvent) {
  e.preventDefault();
  const delta = e.deltaY > 0 ? 0.9 : 1.1;
  zoom.value = Math.max(0.5, Math.min(3, zoom.value * delta));
  draw();
}

// 拖拽
function startDrag(e: MouseEvent) {
  isDragging.value = true;
  dragStart.value = { x: e.clientX - offset.value.x, y: e.clientY - offset.value.y };
}

function onDrag(e: MouseEvent) {
  if (!isDragging.value) return;
  offset.value = {
    x: e.clientX - dragStart.value.x,
    y: e.clientY - dragStart.value.y
  };
  draw();
}

function endDrag() {
  isDragging.value = false;
}

// 初始化
onMounted(() => {
  const canvas = canvasRef.value;
  const container = containerRef.value;
  if (!canvas || !container) return;

  // 设置画布尺寸
  canvas.width = container.clientWidth;
  canvas.height = container.clientHeight;

  loadMapImage();
});

// 监听标记变化
watch(markers, () => {
  draw();
}, { deep: true });
</script>

<style scoped>
.canvas-map-container {
  width: 100%;
  height: 100%;
  position: relative;
  overflow: hidden;
}

canvas {
  display: block;
  cursor: crosshair;
}
</style>
```

### 优点
- ✅ 坐标精确：直接像素映射，无误差
- ✅ 性能好：Canvas 渲染高效
- ✅ 轻量：无需额外库
- ✅ 灵活：完全控制绘制逻辑

---

## 方案 2: SVG 方案

### 核心思路
- 使用 SVG 作为容器
- 标记作为 SVG 元素（circle/rect）
- 使用 viewBox 实现缩放
- 坐标系统：归一化坐标 (0-1) → SVG 坐标 (0-1000)

### 实现示例

```vue
<template>
  <div class="svg-map-container" ref="containerRef">
    <svg
      ref="svgRef"
      :viewBox="viewBox"
      @click="handleClick"
      @wheel.prevent="handleWheel"
    >
      <!-- 地图图片 -->
      <image
        href="/full_1kx1k.jpg"
        x="0"
        y="0"
        width="1000"
        height="1000"
        preserveAspectRatio="none"
      />
      
      <!-- 标记 -->
      <g v-for="marker in markers" :key="marker.id">
        <circle
          :cx="marker.x * 1000"
          :cy="marker.y * 1000"
          r="5"
          :fill="marker.type === 0 ? '#0ac8b9' : '#c43c3c"
          @click.stop="selectMarker(marker)"
        />
        <text
          :x="marker.x * 1000"
          :y="marker.y * 1000 - 10"
          fill="#f0e6d2"
          font-size="12"
        >
          {{ marker.name }}
        </text>
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

const MAP_SIZE = 1000;
const zoom = ref(1);
const pan = ref({ x: 0, y: 0 });

const viewBox = computed(() => {
  const size = MAP_SIZE / zoom.value;
  const x = -pan.value.x / zoom.value;
  const y = -pan.value.y / zoom.value;
  return `${x} ${y} ${size} ${size}`;
});

function handleClick(e: MouseEvent) {
  const svg = svgRef.value;
  if (!svg) return;
  
  const pt = svg.createSVGPoint();
  pt.x = e.clientX;
  pt.y = e.clientY;
  const svgPt = pt.matrixTransform(svg.getScreenCTM()?.inverse());
  
  const x = svgPt.x / MAP_SIZE;
  const y = svgPt.y / MAP_SIZE;
  
  console.log('点击坐标:', { x, y });
}
</script>
```

### 优点
- ✅ 交互简单：DOM 事件直接可用
- ✅ 易于缩放：viewBox 自动处理
- ✅ 标记可交互：每个标记是独立元素

---

## 方案 3: Leaflet.js + 自定义图片

### 核心思路
- 使用 Leaflet 的 ImageOverlay
- 将图片作为地图图层
- 使用 CRS.Simple 坐标系
- 坐标系统：像素坐标直接使用

### 实现示例

```typescript
import L from 'leaflet';

const map = L.map('map', {
  crs: L.CRS.Simple,
  minZoom: -2,
  maxZoom: 2
});

// 设置地图边界（1000x1000 像素）
const bounds = [[0, 0], [1000, 1000]];
const imageUrl = '/full_1kx1k.jpg';

L.imageOverlay(imageUrl, bounds).addTo(map);
map.setView([500, 500], 0);

// 添加标记
const marker = L.marker([500, 500], {
  icon: L.divIcon({
    className: 'custom-marker',
    html: '<div class="marker-dot"></div>',
    iconSize: [10, 10]
  })
}).addTo(map);
```

### 优点
- ✅ 功能完整：缩放、拖拽、标记等开箱即用
- ✅ 插件丰富：可扩展性强
- ✅ 文档完善

### 缺点
- ❌ 体积较大：~39KB + CSS
- ❌ 需要适配：主要面向地理坐标

---

## 推荐选择

**对于你的需求（1000x1000 像素地图、精确坐标），我推荐：**

1. **首选：Canvas 方案**
   - 最轻量、最精确
   - 完全控制坐标系统
   - 适合固定尺寸地图

2. **备选：SVG 方案**
   - 如果标记数量不多（< 100）
   - 需要标记交互（点击、悬停）

3. **不推荐：Leaflet.js**
   - 对于固定尺寸地图来说太重
   - 需要额外适配工作

---

## 坐标系统设计

无论选择哪个方案，建议使用统一的坐标系统：

```typescript
// 归一化坐标系统（0-1）
interface NormalizedCoordinate {
  x: number; // 0-1
  y: number; // 0-1
}

// 转换为像素坐标
function toPixel(coord: NormalizedCoordinate, mapSize: number) {
  return {
    x: coord.x * mapSize,
    y: coord.y * mapSize
  };
}

// 转换为归一化坐标
function toNormalized(pixel: { x: number; y: number }, mapSize: number) {
  return {
    x: pixel.x / mapSize,
    y: pixel.y / mapSize
  };
}
```

这样可以确保：
- 坐标精度：0.001 = 1 像素（1000 像素地图）
- 跨方案兼容：所有方案使用相同的坐标系统
- 易于存储：归一化坐标便于数据库存储

