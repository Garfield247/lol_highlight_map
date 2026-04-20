<template>
  <div class="app-root">
    <header class="app-header">
      <div class="brand">
        <span class="brand-mark">LOL</span>
        <span class="brand-title">名 / 冥 场 面 地 图</span>
      </div>
      <nav class="nav-filters">
        <select v-model="filters.player" class="nav-select">
          <option value="">选手</option>
          <option v-for="p in players" :key="p.id" :value="p.game_name">
            {{ p.game_name }}
          </option>
        </select>
        <select v-model="filters.year" class="nav-select">
          <option value="">年份</option>
          <option v-for="y in years" :key="y" :value="y">
            {{ y }}
          </option>
        </select>
        <select v-model="filters.event" class="nav-select">
          <option value="">赛事</option>
          <option v-for="e in events" :key="e.id" :value="e.id">
            {{ e.name }}
          </option>
        </select>
        <select v-model="filters.type" class="nav-select">
          <option value="">场面类型</option>
          <option value="0">名场面</option>
          <option value="1">冥场面</option>
        </select>
      </nav>
    </header>

    <main class="app-main">
      <section class="map-section">
        <div class="map-card">
          <div class="map-header">符文之地地图</div>
          <div
            class="map-body"
            ref="mapRef"
          >
            <div ref="mapContainerRef" class="leaflet-map-container"></div>

            <div class="map-controls">
              <button class="map-control-button" type="button" @click.stop="zoomOut">-</button>
              <span class="map-zoom-indicator">{{ Math.round((zoomLevel + 2) * 25) }}%</span>
              <button class="map-control-button" type="button" @click.stop="zoomIn">+</button>
              <button class="map-control-button map-control-button--secondary" type="button" @click.stop="resetView">
                重置
              </button>
            </div>
          </div>
        </div>
      </section>

      <section class="detail-section">
        <div class="detail-layout" :class="{ 'detail-layout--timeline-hidden': timelineCollapsed }">
          <!-- 名场面时间轴 -->
          <div class="detail-card timeline-card" v-show="!timelineCollapsed">
            <div class="timeline-header">
              <h3 class="timeline-title">名场面时间轴</h3>
              <div class="timeline-header-actions">
                <el-switch
                  v-model="timelineReverse"
                  active-text="倒序"
                  inactive-text="正序"
                  size="small"
                  @change="handleTimelineReverseChange"
                />
                <button 
                  class="timeline-toggle-btn" 
                  type="button"
                  @click="timelineCollapsed = true"
                  title="折叠"
                >
                  <span>◀</span>
                </button>
              </div>
            </div>
            <div class="timeline-body">
              <el-timeline :reverse="timelineReverse">
                <el-timeline-item
                  v-for="item in sortedHighlights"
                  :key="item.id"
                  :timestamp="formatTimestamp(item)"
                  :type="item.type === 0 ? 'primary' : 'danger'"
                  :class="{ 'timeline-item--active': current?.id === item.id }"
                  @click="selectHighlight(item)"
                >
                  <div class="timeline-content">
                    <div class="timeline-item-header">
                      <span class="timeline-item-name">{{ item.name }}</span>
                      <span class="timeline-item-tag" :class="item.type === 0 ? 'timeline-item-tag--highlight' : 'timeline-item-tag--dark'">
                        {{ item.type === 0 ? "名场面" : "冥场面" }}
                      </span>
                    </div>
                    <div class="timeline-item-meta">
                      {{ item.player_name }} · {{ item.event_name }}
                    </div>
                  </div>
                </el-timeline-item>
              </el-timeline>
            </div>
          </div>

          <!-- 时间轴折叠按钮（当时间轴隐藏时显示） -->
          <button 
            v-if="timelineCollapsed"
            class="timeline-expand-btn" 
            type="button"
            @click="timelineCollapsed = false"
            title="展开时间轴"
          >
            <span>▶</span>
          </button>

          <!-- 详情 -->
          <div class="detail-card detail-content-card" v-if="current">
          <div class="detail-header">
            <div>
              <div class="detail-tag" :class="current.type === 0 ? 'detail-tag--highlight' : 'detail-tag--dark'">
                {{ current.type === 0 ? "名场面" : "冥场面" }}
              </div>
              <h2 class="detail-title">{{ current.name }}</h2>
              <p class="detail-subtitle">
                <img
                  v-if="current.player_avatar"
                  :src="current.player_avatar"
                  class="detail-avatar"
                  :alt="current.player_name"
                />
                {{ current.player_name }} · {{ current.event_name }} · {{ current.year }}
              </p>
            </div>
          </div>
          <div class="detail-body">
            <div class="detail-video">
              <h3>视频回放</h3>
              <div
                v-if="current.video_embed"
                class="video-embed"
                v-html="getBilibiliEmbed(current.video_embed, current.start_second)"
              ></div>
              <div v-else class="video-placeholder">
                <p class="detail-text">暂无视频</p>
              </div>
            </div>
            <div class="detail-info">
              <h3>对局信息</h3>
              <div v-if="current.match_id" class="match-info">
                <!-- 对战信息卡片 -->
                <div v-if="current.red_team_name || current.blue_team_name" class="match-teams-card">
                  <div class="match-team match-team--red">
                    <div class="team-logo-wrapper">
                      <img
                        v-if="current.red_team_logo"
                        :src="current.red_team_logo"
                        class="team-logo-large"
                        :alt="current.red_team_name"
                      />
                      <div class="team-logo-placeholder" v-else></div>
                    </div>
                    <div class="team-info-wrapper">
                      <div class="team-name team-name--red">{{ current.red_team_name || "未知" }}</div>
                      <div class="team-score" v-if="current.red_score !== undefined">{{ current.red_score }}</div>
                    </div>
                  </div>
                  <div class="match-vs">
                    <span class="vs-text">VS</span>
                    <div class="match-score" v-if="current.red_score !== undefined && current.blue_score !== undefined">
                      <span class="score-large score-red">{{ current.red_score }}</span>
                      <span class="score-divider">:</span>
                      <span class="score-large score-blue">{{ current.blue_score }}</span>
                    </div>
                  </div>
                  <div class="match-team match-team--blue">
                    <div class="team-logo-wrapper">
                      <img
                        v-if="current.blue_team_logo"
                        :src="current.blue_team_logo"
                        class="team-logo-large"
                        :alt="current.blue_team_name"
                      />
                      <div class="team-logo-placeholder" v-else></div>
                    </div>
                    <div class="team-info-wrapper">
                      <div class="team-name team-name--blue">{{ current.blue_team_name || "未知" }}</div>
                      <div class="team-score" v-if="current.blue_score !== undefined">{{ current.blue_score }}</div>
                    </div>
                  </div>
                </div>

                <!-- 对局详情 -->
                <div class="match-details">
                  <div class="match-detail-item" v-if="current.match_stage">
                    <span class="match-detail-icon">🏆</span>
                    <div class="match-detail-content">
                      <span class="match-detail-label">阶段</span>
                      <span class="match-detail-value">{{ current.match_stage }}</span>
                    </div>
                  </div>
                  <div class="match-detail-item" v-if="current.match_bo">
                    <span class="match-detail-icon">⚔️</span>
                    <div class="match-detail-content">
                      <span class="match-detail-label">赛制</span>
                      <span class="match-detail-value">BO{{ current.match_bo }}</span>
                    </div>
                  </div>
                  <div class="match-detail-item" v-if="current.match_game_index">
                    <span class="match-detail-icon">🎮</span>
                    <div class="match-detail-content">
                      <span class="match-detail-label">局数</span>
                      <span class="match-detail-value">第 {{ current.match_game_index }} 局</span>
                    </div>
                  </div>
                  <div class="match-detail-item" v-if="current.match_start_at">
                    <span class="match-detail-icon">🕐</span>
                    <div class="match-detail-content">
                      <span class="match-detail-label">时间</span>
                      <span class="match-detail-value">{{ current.match_start_at }}</span>
                    </div>
                  </div>
                </div>
              </div>
              <div v-else class="match-info-empty">
                <p class="detail-text">暂无对局信息</p>
              </div>
            </div>
          </div>
        </div>

          <div class="detail-card detail-content-card detail-card--empty" v-else>
            <p class="detail-empty-text">
              请选择左侧地图或时间轴上的一个名/冥场面，查看详细信息与视频。
            </p>
          </div>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch, nextTick } from "vue";
import axios from "axios";
import L from "leaflet";

interface HighlightItem {
  id: number;
  name: string;
  player_name: string;
  year: number;
  event_name: string;
  type: number; // 0 名场面 / 1 冥场面
  map_x: number;
  map_y: number;
  video_platform?: string;
  video_embed?: string; // B 站 BV 号，如 "BV1xx411c7mD"
  start_second?: number;
  // 对局信息
  match_id?: number;
  match_stage?: string;
  match_bo?: number;
  match_game_index?: number;
  red_team_name?: string;
  blue_team_name?: string;
  red_team_logo?: string;
  blue_team_logo?: string;
  red_score?: number;
  blue_score?: number;
  match_start_at?: string;
  player_avatar?: string;
}

const filters = reactive({
  player: "",
  year: "",
  event: "",
  type: ""
});

const highlights = ref<HighlightItem[]>([]);
const current = ref<HighlightItem | null>(null);
const mapRef = ref<HTMLDivElement | null>(null);
const mapContainerRef = ref<HTMLDivElement | null>(null);
const lastClick = ref<{ x: number; y: number } | null>(null);

// 地图原始尺寸（像素）
const MAP_SIZE = 1000;
let map: L.Map | null = null;
let markersLayer: L.LayerGroup | null = null;
let mapResizeObserver: ResizeObserver | null = null;
// 存储标记引用，用于高亮管理
const markerRefs = new Map<number, L.Marker>();

const players = ref<{ id: number; game_name: string }[]>([]);
const events = ref<{ id: number; name: string; year: number }[]>([]);
const years = ref<number[]>([]);

// Leaflet 地图相关
const zoomLevel = ref(0);

// 时间轴相关
const timelineReverse = ref(false);
const timelineCollapsed = ref(false);

const filteredHighlights = computed(() => {
  return highlights.value.filter((item) => {
    if (filters.player && item.player_name !== filters.player) return false;
    if (filters.year && String(item.year) !== String(filters.year)) return false;
    if (filters.event && String(item.event_name) !== String(filters.event)) {
      // 如果后端返回的是 event_id，可以在这里改成对比 id
      // 目前先允许前端在本地用名称粗略过滤
    }
    if (filters.type !== "" && String(item.type) !== String(filters.type)) return false;
    return true;
  });
});

// 排序后的时间轴数据
const sortedHighlights = computed(() => {
  const sorted = [...filteredHighlights.value];
  // 按年份和 match_start_at 排序
  sorted.sort((a, b) => {
    if (a.year !== b.year) {
      return timelineReverse.value ? b.year - a.year : a.year - b.year;
    }
    // 如果年份相同，按 match_start_at 排序
    if (a.match_start_at && b.match_start_at) {
      return timelineReverse.value
        ? b.match_start_at.localeCompare(a.match_start_at)
        : a.match_start_at.localeCompare(b.match_start_at);
    }
    return 0;
  });
  return sorted;
});

// 格式化时间戳
function formatTimestamp(item: HighlightItem): string {
  if (item.match_start_at) {
    return item.match_start_at;
  }
  return `${item.year}年`;
}

// 处理时间轴正序/倒序切换
function handleTimelineReverseChange() {
  // 切换时会自动触发 sortedHighlights 重新计算
}

// 初始化 Leaflet 地图
function initMap() {
  const container = mapContainerRef.value;
  if (!container || map) return;

  // 创建地图，使用 CRS.Simple 坐标系（像素坐标）
  map = L.map(container, {
    crs: L.CRS.Simple,
    minZoom: -2,
    maxZoom: 2,
    zoomControl: false, // 使用自定义缩放控件
    attributionControl: false
  });

  // 设置地图边界（1000x1000 像素）
  // Leaflet 使用 [lat, lng] 格式，对于 CRS.Simple，就是 [y, x]
  const bounds: L.LatLngBoundsExpression = [
    [0, 0] as L.LatLngTuple,
    [MAP_SIZE, MAP_SIZE] as L.LatLngTuple
  ];
  
  // 使用 ImageOverlay，确保坐标系统一致
  // 注意：ImageOverlay 在 CRS.Simple 中应该能正确工作
  const imageOverlay = L.imageOverlay('/full_1kx1k.jpg', bounds, {
    interactive: true,
    opacity: 1
  });
  imageOverlay.addTo(map);
  
  // 根据容器大小调整初始视图，确保地图完整显示
  function fitMapToContainer() {
    if (!map || !container) return;
    
    // 获取容器实际尺寸
    const containerWidth = container.offsetWidth;
    const containerHeight = container.offsetHeight;
    
    if (containerWidth > 0 && containerHeight > 0) {
      // 计算地图尺寸与容器尺寸的比例
      const scaleX = containerWidth / MAP_SIZE;
      const scaleY = containerHeight / MAP_SIZE;
      // 使用较小的比例，确保地图完整显示（fit to container）
      const scale = Math.min(scaleX, scaleY);
      
      // 计算初始缩放级别
      // Leaflet 的缩放级别是 2 的幂次方，zoom 0 = 1:1
      // 对于 CRS.Simple，缩放级别 0 对应 1:1，负数表示缩小
      // 如果 scale < 1，需要缩小（负数 zoom），如果 scale > 1，可以放大（正数 zoom）
      const initialZoom = Math.log2(scale);
      
      // 限制在允许的缩放范围内
      const clampedZoom = Math.max(-2, Math.min(2, initialZoom));
      
      // 设置视图（居中，根据容器大小计算的缩放级别）
      map.setView([MAP_SIZE / 2, MAP_SIZE / 2], clampedZoom);
      
      // 更新缩放级别显示
      zoomLevel.value = clampedZoom;
    } else {
      // 如果容器尺寸未确定，使用默认视图
      map.setView([MAP_SIZE / 2, MAP_SIZE / 2], 0);
    }
  }
  
  // 等待 DOM 渲染完成后调整视图
  nextTick(() => {
    fitMapToContainer();
  });
  
  // 监听容器大小变化，自动调整视图
  mapResizeObserver = new ResizeObserver(() => {
    fitMapToContainer();
  });
  mapResizeObserver.observe(container);

  // 创建标记图层组
  markersLayer = L.layerGroup().addTo(map);

  // 监听地图点击事件
  map.on('click', (e: L.LeafletMouseEvent) => {
    const latlng = e.latlng;
    // Leaflet 使用 [y, x] 格式，转换为归一化坐标
    const x = latlng.lng / MAP_SIZE;
    const y = latlng.lat / MAP_SIZE;
    
    // 限制在 0-1 范围内，并保留三位小数
    const normalizedX = Math.max(0, Math.min(1, Number(x.toFixed(3))));
    const normalizedY = Math.max(0, Math.min(1, Number(y.toFixed(3))));
    
    lastClick.value = { x: normalizedX, y: normalizedY };
  });

  // 监听缩放变化
  map.on('zoom', () => {
    if (map) {
      zoomLevel.value = map.getZoom();
    }
  });

  // 更新标记
  updateMarkers();
}

// 更新标记
function updateMarkers() {
  if (!map || !markersLayer) return;

  // 清除所有标记
  markersLayer.clearLayers();
  // 清除标记引用
  markerRefs.clear();

  // 添加新标记
  filteredHighlights.value.forEach((item) => {
    // 归一化坐标转换为 Leaflet 坐标（注意：Leaflet 使用 [y, x] 格式）
    // CRS.Simple 中，坐标就是像素坐标
    const lat = item.map_y * MAP_SIZE;
    const lng = item.map_x * MAP_SIZE;

    // 创建自定义图标
    // 关键：iconAnchor 必须精确设置为标记点（圆点）的中心位置
    // 标记点（圆点）在图标的最左侧，圆点半径约 4.5px，所以 iconAnchor 的 x = 4.5
    // 标记点在图标垂直中心，图标高度 30px，所以 iconAnchor 的 y = 15
    const icon = L.divIcon({
      className: 'leaflet-marker-custom',
      html: `
        <div class="marker-wrapper" data-highlight-id="${item.id}">
          <div class="marker-dot ${item.type === 1 ? 'marker-dot--dark' : ''}"></div>
          <div class="marker-label">
            <span class="marker-player">${item.player_name}</span>
            <span class="marker-name">${item.name}</span>
          </div>
        </div>
      `,
      // iconSize 设置为实际内容大小（标签宽度 + 点的大小）
      iconSize: [200, 30],
      // iconAnchor: 标记点（圆点）的中心相对于图标左上角的位置
      // 圆点半径 4.5px，在图标最左侧，所以 x = 4.5
      // 图标高度 30px，圆点在垂直中心，所以 y = 15
      iconAnchor: [4.5, 15],
      popupAnchor: [0, -15]
    });

    // 创建标记，使用 CRS.Simple 坐标
    // 注意：Leaflet 使用 [lat, lng] 格式，对于 CRS.Simple 就是 [y, x]
    const marker = L.marker([lat, lng], { 
      icon,
      interactive: true,
      // 确保标记使用正确的坐标系统
      bubblingMouseEvents: false
    }).addTo(markersLayer!);
    
    // 存储标记引用
    markerRefs.set(item.id, marker);
    
    // 点击标记事件
    marker.on('click', () => {
      selectHighlight(item);
    });
  });

  // 更新高亮状态
  updateMarkerHighlight();
}

// 更新标记高亮状态
function updateMarkerHighlight() {
  markerRefs.forEach((marker, id) => {
    const isActive = current.value?.id === id;
    const iconElement = marker.getElement();
    if (iconElement) {
      const wrapper = iconElement.querySelector('.marker-wrapper') as HTMLElement;
      if (wrapper) {
        if (isActive) {
          wrapper.classList.add('marker-wrapper--active');
        } else {
          wrapper.classList.remove('marker-wrapper--active');
        }
      }
    }
  });
}

function selectHighlight(item: HighlightItem) {
  current.value = item;
  loadHighlightDetail(item);
  // 更新标记高亮
  updateMarkerHighlight();
}

function zoomIn() {
  if (map) {
    map.zoomIn();
  }
}

function zoomOut() {
  if (map) {
    map.zoomOut();
  }
}

function resetView() {
  if (map) {
    map.setView([MAP_SIZE / 2, MAP_SIZE / 2], 0);
  }
}

async function fetchHighlights() {
  try {
    const res = await axios.get("/api/web/highlights", {
      params: {
        playerName: filters.player || undefined,
        year: filters.year || undefined,
        eventId: filters.event || undefined,
        type: filters.type || undefined
      }
    });
    const data = (res.data?.data || {}) as { items?: HighlightItem[] };
    const items = (data.items || []) as HighlightItem[];
    highlights.value = items;
    // 如果有数据，默认选中第一个
    if (items.length > 0) {
      const firstItem = items[0];
      current.value = firstItem;
      loadHighlightDetail(firstItem);
    } else {
      current.value = null;
    }
  } catch (e) {
    const mock: HighlightItem[] = [
      {
        id: 1,
        name: "faker 冰鸟一打三",
        player_name: "Faker",
        year: 2013,
        event_name: "S3 世界总决赛",
        type: 0,
        map_x: 0.58,
        map_y: 0.42
      },
      {
        id: 2,
        name: "某选手送头冥场面示例",
        player_name: "Uzi",
        year: 2018,
        event_name: "S8 世界总决赛",
        type: 1,
        map_x: 0.35,
        map_y: 0.7
      }
    ];
    highlights.value = mock;
    if (mock.length > 0) {
      current.value = mock[0];
      loadHighlightDetail(mock[0]);
    }
  }
}

onMounted(() => {
  Promise.all([fetchFilters(), fetchHighlights()]);
  nextTick(() => {
    initMap();
  });
});

onUnmounted(() => {
  if (mapResizeObserver) {
    mapResizeObserver.disconnect();
    mapResizeObserver = null;
  }
  if (map) {
    map.remove();
    map = null;
  }
});

watch(
  () => ({ ...filters }),
  () => {
    fetchHighlights();
  },
  { deep: true }
);

// 监听 current 变化，更新标记高亮
watch(
  () => current.value?.id,
  () => {
    updateMarkerHighlight();
  }
);

// 监听标记变化，更新标记
watch(
  () => filteredHighlights.value,
  () => {
    updateMarkers();
  },
  { deep: true }
);

async function fetchFilters() {
  try {
    const res = await axios.get("/api/web/filters");
    const data = (res.data?.data || {}) as {
      players?: { id: number; game_name: string }[];
      events?: { id: number; name: string; year: number }[];
      years?: number[];
    };
    players.value = data.players || [];
    events.value = data.events || [];
    years.value = data.years || [];
  } catch (e) {
    console.error("加载筛选项失败", e);
  }
}

/**
 * 根据 BV 号生成 B 站嵌入代码
 * @param bvid - B 站视频 BV 号，如 "BV1xx411c7mD"
 * @param startSecond - 起始秒数（可选），用于精准空降
 * @returns B 站 iframe 嵌入代码
 */
function getBilibiliEmbed(bvid: string | undefined, startSecond?: number): string {
  if (!bvid) return "";
  
  // 清理可能的空格和换行
  const cleanBvid = bvid.trim();
  
  // 如果已经是完整的 HTML 代码（向后兼容），直接返回
  if (cleanBvid.startsWith("<iframe")) {
    return cleanBvid;
  }
  
  // 提取 BV 号（支持 "BV1xx411c7mD" 或完整 URL）
  let bvNumber = cleanBvid;
  const bvMatch = cleanBvid.match(/BV[a-zA-Z0-9]+/);
  if (bvMatch) {
    bvNumber = bvMatch[0];
  }
  
  const t =
    typeof startSecond === "number" && startSecond > 0 ? `&t=${Math.floor(startSecond)}` : "";
  
  // 生成 B 站嵌入 iframe，支持起始秒数
  return `<iframe src="https://player.bilibili.com/player.html?bvid=${bvNumber}&page=1&high_quality=1&danmaku=1&${t}" scrolling="no" border="0" frameborder="no" framespacing="0" allowfullscreen="true" style="width: 100%; height: 500px;"></iframe>`;
}

async function loadHighlightDetail(item: HighlightItem) {
  try {
    const res = await axios.get(`/api/web/highlight/${item.id}`);
    const detail = (res.data?.data || {}) as Partial<HighlightItem> & Record<string, unknown>;

    current.value = {
      ...item,
      ...detail
    } as HighlightItem;
  } catch (e) {
    console.error("加载名场面详情失败", e);
    current.value = item;
  }
}
</script>


