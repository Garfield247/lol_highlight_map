<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>名/冥场面管理</h2>
      <p>基于地图坐标维护名/冥场面数据，可直接影响前台地图打点展示。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建名/冥场面</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>名称</th>
                <th>选手</th>
                <th>赛事</th>
                <th>类型</th>
                <th>坐标 (X,Y)</th>
                <th>可见</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ item.name }}</td>
                <td>{{ displayPlayer(item.player_id) }}</td>
                <td>{{ displayEvent(item.event_id) }}</td>
                <td>{{ item.scene_type === 0 ? "名" : "冥" }}</td>
                <td>{{ item.map_x.toFixed(2) }}, {{ item.map_y.toFixed(2) }}</td>
                <td>{{ item.visible === 1 ? "是" : "否" }}</td>
                <td>
                  <button class="map-control-button map-control-button--secondary" type="button" @click="edit(item)">
                    编辑
                  </button>
                  <button class="map-control-button" type="button" @click="remove(item.id)">删除</button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="admin-pagination">
            <button
              class="map-control-button map-control-button--secondary"
              type="button"
              :disabled="page <= 1"
              @click="changePage(-1)"
            >
              上一页
            </button>
            <span>第 {{ page }} / {{ totalPages }} 页，共 {{ total }} 条</span>
            <button
              class="map-control-button map-control-button--secondary"
              type="button"
              :disabled="page >= totalPages"
              @click="changePage(1)"
            >
              下一页
            </button>
          </div>
        </section>

      </div>
    </div>

    <!-- 高光编辑弹窗 -->
    <div v-if="showDialog" class="admin-modal-backdrop">
      <div class="admin-modal">
        <header class="admin-modal-header">
          <h3>{{ isEdit ? "编辑名/冥场面" : "新建名/冥场面" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
          <div class="form-row">
            <label>名称</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-row">
            <label>类型</label>
            <select v-model.number="form.scene_type">
              <option :value="0">名场面</option>
              <option :value="1">冥场面</option>
            </select>
          </div>
          <div class="form-row">
            <label>选手</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.player_id"
                filterable
                placeholder="请选择选手"
                class="admin-el-select"
              >
                <el-option
                  v-for="p in playerOptions"
                  :key="p.id"
                  :label="`${p.game_name} (ID: ${p.id})`"
                  :value="p.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreatePlayer">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>赛事</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.event_id"
                filterable
                placeholder="请选择赛事"
                class="admin-el-select"
              >
                <el-option
                  v-for="e in eventOptions"
                  :key="e.id"
                  :label="`${e.name} (${e.year})`"
                  :value="e.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreateEvent">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>对局</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.match_id"
                filterable
                placeholder="请选择对局"
                class="admin-el-select"
              >
                <el-option
                  v-for="m in matchOptions"
                  :key="m.id"
                  :label="m.label"
                  :value="m.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreateMatch">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>坐标 (X, Y)</label>
            <div>
              <span>{{ form.map_x.toFixed(3) }}, {{ form.map_y.toFixed(3) }}</span>
              <button class="map-control-button map-control-button--secondary" type="button" @click="showMapPicker = true">
                在地图上拾取
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>可见</label>
            <select v-model.number="form.visible">
              <option :value="1">可见</option>
              <option :value="0">隐藏</option>
            </select>
          </div>
          <div class="form-row">
            <label>描述</label>
            <textarea v-model="form.description" rows="3" />
          </div>
          <div class="form-row">
            <label>视频平台</label>
            <input v-model="form.video_platform" placeholder="bilibili / youtube 等" />
          </div>
          <div class="form-row">
            <label>视频嵌入代码</label>
            <textarea
              v-model="form.video_embed"
              rows="3"
              placeholder="粘贴 B 站 iframe 分享代码，用于前台直接渲染"
            />
          </div>
          <div class="form-row">
            <label>起始秒数</label>
            <input
              v-model.number="form.start_second"
              type="number"
              min="0"
              placeholder="例如 35 表示从第 35 秒开始播放"
            />
          </div>
        </form>
        <footer class="admin-modal-footer">
          <button class="map-control-button map-control-button--secondary" type="button" @click="showDialog = false">
            取消
          </button>
          <button class="map-control-button" type="button" @click="submit">
            {{ form.id ? "保存修改" : "创建" }}
          </button>
        </footer>
      </div>
    </div>

    <!-- 地图拾取弹窗 -->
    <div v-if="showMapPicker" class="admin-modal-backdrop">
      <div class="admin-modal admin-modal--large">
        <header class="admin-modal-header">
          <h3>在地图上拾取坐标</h3>
        </header>
        <div class="admin-modal-body">
          <div class="map-body map-body--picker" ref="pickerMapRef">
            <div ref="pickerMapContainerRef" class="leaflet-map-container"></div>
          </div>
          <p class="detail-text">
            当前坐标：X={{ form.map_x.toFixed(3) }}, Y={{ form.map_y.toFixed(3) }}（点击地图任意位置更新）
          </p>
        </div>
        <footer class="admin-modal-footer">
          <button class="map-control-button map-control-button--secondary" type="button" @click="showMapPicker = false">
            关闭
          </button>
        </footer>
      </div>
    </div>

  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch, nextTick } from "vue";
import axios from "axios";
import { ElSelect, ElOption } from "element-plus";
import L from "leaflet";

interface HighlightAdminItem {
  id: number;
  name: string;
  scene_type: number;
  event_id: number;
  match_id: number;
  player_id: number;
  map_x: number;
  map_y: number;
  start_second?: number;
  description?: string;
  video_platform?: string;
  video_embed?: string;
  visible: number;
}

const items = ref<HighlightAdminItem[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);

const showDialog = ref(false);
const isEdit = ref(false);
const showMapPicker = ref(false);
const pickerMapRef = ref<HTMLDivElement | null>(null);
const pickerMapContainerRef = ref<HTMLDivElement | null>(null);

// 地图原始尺寸（像素）
const MAP_SIZE = 1000;
let pickerMap: L.Map | null = null;
let pickerMarker: L.Marker | null = null;
let pickerMapResizeObserver: ResizeObserver | null = null;

const playerOptions = ref<{ id: number; game_name: string }[]>([]);
const eventOptions = ref<{ id: number; name: string; year: number }[]>([]);
const matchOptions = ref<{ id: number; label: string }[]>([]);

const totalPages = computed(() => {
  return Math.max(1, Math.ceil(total.value / pageSize.value));
});

const form = reactive<HighlightAdminItem>({
  id: 0,
  name: "",
  scene_type: 0,
  event_id: 0,
  match_id: 0,
  player_id: 0,
  map_x: 0.5,
  map_y: 0.5,
  start_second: 0,
  description: "",
  video_platform: "",
  video_embed: "",
  visible: 1
});

async function loadList() {
  const res = await axios.get("/api/admin/highlights", {
    params: {
      page: page.value,
      size: pageSize.value
    }
  });
  const data = (res.data?.data || {}) as { items?: HighlightAdminItem[]; total?: number };
  items.value = data.items || [];
  total.value = data.total ?? total.value;
}

async function loadOptions() {
  const [playersRes, eventsRes, matchesRes] = await Promise.all([
    axios.get("/api/admin/players", { params: { page: 1, size: 1000 } }),
    axios.get("/api/admin/events", { params: { page: 1, size: 1000 } }),
    axios.get("/api/admin/matches", { params: { page: 1, size: 1000 } })
  ]);

  const playersData = (playersRes.data?.data || {}) as { items?: { id: number; game_name: string }[] };
  const eventsData = (eventsRes.data?.data || {}) as { items?: { id: number; name: string; year: number }[] };
  const matchesData = (matchesRes.data?.data || {}) as {
    items?: { id: number; event_id: number; game_index: number }[];
  };

  playerOptions.value = playersData.items || [];
  eventOptions.value = eventsData.items || [];
  matchOptions.value =
    (matchesData.items || []).map((m) => ({
      id: m.id,
      label: `对局 #${m.id} (赛事ID: ${m.event_id}, 第${m.game_index}局)`
    })) || [];
}

function displayPlayer(id: number) {
  const p = playerOptions.value.find((x) => x.id === id);
  return p ? p.game_name : id;
}

function displayEvent(id: number) {
  const e = eventOptions.value.find((x) => x.id === id);
  return e ? `${e.name}(${e.year})` : id;
}

function changePage(delta: number) {
  const next = page.value + delta;
  if (next < 1 || next > totalPages.value) return;
  page.value = next;
  loadList();
}

function openCreate() {
  resetForm();
  isEdit.value = false;
  showDialog.value = true;
}
function goCreatePlayer() {
  window.open("/admin/players", "_blank");
}

function goCreateEvent() {
  window.open("/admin/events", "_blank");
}

function goCreateMatch() {
  window.open("/admin/matches", "_blank");
}

function edit(item: HighlightAdminItem) {
  Object.assign(form, item);
  isEdit.value = true;
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    name: "",
    scene_type: 0,
    event_id: 0,
    match_id: 0,
    player_id: 0,
    map_x: 0.5,
    map_y: 0.5,
    start_second: 0,
    description: "",
    video_platform: "",
    video_embed: "",
    visible: 1
  });
}

async function submit() {
  if (!form.name) return;

  const payload = { ...form };
  if (!payload.id) {
    // 创建
    await axios.post("/api/admin/highlights", payload);
  } else {
    // 更新
    await axios.put("/api/admin/highlights", payload);
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除 ID=${id} 的名/冥场面吗？`)) return;
  await axios.delete(`/api/admin/highlights/${id}`);
  await loadList();
}


// 初始化 Leaflet 地图（Admin）
function initPickerMap() {
  const container = pickerMapContainerRef.value;
  if (!container || pickerMap) return;

  // 创建地图，使用 CRS.Simple 坐标系
  pickerMap = L.map(container, {
    crs: L.CRS.Simple,
    minZoom: -2,
    maxZoom: 2,
    zoomControl: false,
    attributionControl: false
  });

  // 设置地图边界
  const bounds: L.LatLngBoundsExpression = [
    [0, 0] as L.LatLngTuple,
    [MAP_SIZE, MAP_SIZE] as L.LatLngTuple
  ];
  
  // 使用 ImageOverlay，确保坐标系统一致
  const imageOverlay = L.imageOverlay('/full_1kx1k.jpg', bounds, {
    interactive: true,
    opacity: 1
  });
  imageOverlay.addTo(pickerMap);
  
  // 根据容器大小调整初始视图，确保地图完整显示
  function fitPickerMapToContainer() {
    if (!pickerMap) return;
    
    // 获取容器实际尺寸
    const containerWidth = container.offsetWidth;
    const containerHeight = container.offsetHeight;
    
    if (containerWidth > 0 && containerHeight > 0) {
      // 计算地图尺寸与容器尺寸的比例
      const scaleX = containerWidth / MAP_SIZE;
      const scaleY = containerHeight / MAP_SIZE;
      // 使用较小的比例，确保地图完整显示
      const scale = Math.min(scaleX, scaleY);
      
      // 计算初始缩放级别
      const initialZoom = Math.log2(scale);
      
      // 限制在允许的缩放范围内
      const clampedZoom = Math.max(-2, Math.min(2, initialZoom));
      
      // 设置视图（居中，根据容器大小计算的缩放级别）
      pickerMap.setView([MAP_SIZE / 2, MAP_SIZE / 2], clampedZoom);
    } else {
      // 如果容器尺寸未确定，使用默认视图
      pickerMap.setView([MAP_SIZE / 2, MAP_SIZE / 2], 0);
    }
  }
  
  // 等待 DOM 渲染完成后调整视图
  nextTick(() => {
    fitPickerMapToContainer();
  });
  
  // 监听容器大小变化，自动调整视图
  pickerMapResizeObserver = new ResizeObserver(() => {
    fitPickerMapToContainer();
  });
  pickerMapResizeObserver.observe(container);

  // 监听地图点击事件
  pickerMap.on('click', (e: L.LeafletMouseEvent) => {
    const latlng = e.latlng;
    // Leaflet 使用 [y, x] 格式，转换为归一化坐标
    const x = latlng.lng / MAP_SIZE;
    const y = latlng.lat / MAP_SIZE;
    
    // 限制在 0-1 范围内，并保留三位小数
    const normalizedX = Math.max(0, Math.min(1, Number(x.toFixed(3))));
    const normalizedY = Math.max(0, Math.min(1, Number(y.toFixed(3))));
    
    form.map_x = normalizedX;
    form.map_y = normalizedY;
    
    // 更新标记位置
    updatePickerMarker();
  });

  // 初始化标记
  updatePickerMarker();
}

// 更新标记位置（Admin）
function updatePickerMarker() {
  if (!pickerMap) return;

  // 移除旧标记
  if (pickerMarker) {
    pickerMarker.remove();
    pickerMarker = null;
  }

  // 如果有坐标，添加新标记
  if (form.map_x !== undefined && form.map_y !== undefined) {
    // 归一化坐标转换为 Leaflet 坐标
    const lat = form.map_y * MAP_SIZE;
    const lng = form.map_x * MAP_SIZE;

    // 创建自定义图标
    // 标记点（圆点）半径约 4.5px，所以 iconAnchor 应该设置为圆点中心
    const icon = L.divIcon({
      className: 'leaflet-marker-custom',
      html: `
        <div class="marker-wrapper">
          <div class="marker-dot ${form.scene_type === 1 ? 'marker-dot--dark' : ''}"></div>
        </div>
      `,
      iconSize: [10, 10],
      // iconAnchor: 圆点中心相对于图标左上角的位置
      // 圆点半径 4.5px，图标大小 10x10，所以中心在 [5, 5]
      iconAnchor: [5, 5],
      popupAnchor: [0, -5]
    });

    // 创建标记，使用 CRS.Simple 坐标
    pickerMarker = L.marker([lat, lng], { 
      icon,
      interactive: true
    }).addTo(pickerMap);
  }
}

// 监听弹窗显示，初始化地图
watch(showMapPicker, (isVisible) => {
  if (isVisible) {
    nextTick(() => {
      initPickerMap();
    });
  } else {
    // 关闭弹窗时清理地图
    if (pickerMapResizeObserver) {
      pickerMapResizeObserver.disconnect();
      pickerMapResizeObserver = null;
    }
    if (pickerMap) {
      pickerMap.remove();
      pickerMap = null;
      pickerMarker = null;
    }
  }
});

// 监听坐标变化，更新标记
watch(
  () => [form.map_x, form.map_y, form.scene_type],
  () => {
    if (showMapPicker.value && pickerMap) {
      updatePickerMarker();
    }
  }
);

onMounted(() => {
  Promise.all([loadOptions(), loadList()]);
});
</script>

