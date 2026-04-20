<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>对局管理</h2>
      <p>维护赛事下的具体 BO 对局信息，包括红蓝方战队、比分、时间、阶段等。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建对局</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>赛事 ID</th>
                <th>阶段</th>
                <th>BO</th>
                <th>局数</th>
                <th>红方</th>
                <th>蓝方</th>
                <th>比分</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ displayEvent(item.event_id) }}</td>
                <td>{{ item.stage }}</td>
                <td>BO{{ item.bo }}</td>
                <td>{{ item.game_index }}</td>
                <td>{{ displayTeam(item.red_team_id) }}</td>
                <td>{{ displayTeam(item.blue_team_id) }}</td>
                <td>{{ item.red_score }} : {{ item.blue_score }}</td>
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

    <div v-if="showDialog" class="admin-modal-backdrop">
      <div class="admin-modal">
        <header class="admin-modal-header">
          <h3>{{ form.id ? "编辑对局" : "新建对局" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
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
            <label>阶段</label>
            <input v-model="form.stage" placeholder="小组赛 / 八强 / 半决赛 / 决赛" />
          </div>
          <div class="form-row">
            <label>BO</label>
            <input v-model.number="form.bo" type="number" min="1" />
          </div>
          <div class="form-row">
            <label>第几局</label>
            <input v-model.number="form.game_index" type="number" min="1" required />
          </div>
          <div class="form-row">
            <label>红方战队</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.red_team_id"
                filterable
                placeholder="请选择战队"
                class="admin-el-select"
              >
                <el-option
                  v-for="t in teamOptions"
                  :key="t.id"
                  :label="`${t.abbr} - ${t.name}`"
                  :value="t.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreateTeam">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>蓝方战队</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.blue_team_id"
                filterable
                placeholder="请选择战队"
                class="admin-el-select"
              >
                <el-option
                  v-for="t in teamOptions"
                  :key="t.id"
                  :label="`${t.abbr} - ${t.name}`"
                  :value="t.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreateTeam">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>红方比分</label>
            <input v-model.number="form.red_score" type="number" min="0" />
          </div>
          <div class="form-row">
            <label>蓝方比分</label>
            <input v-model.number="form.blue_score" type="number" min="0" />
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
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import axios from "axios";
import { ElSelect, ElOption } from "element-plus";

interface MatchItem {
  id: number;
  event_id: number;
  stage?: string;
  bo?: number;
  game_index: number;
  red_team_id: number;
  blue_team_id: number;
  red_score: number;
  blue_score: number;
}

const items = ref<MatchItem[]>([]);
const eventOptions = ref<{ id: number; name: string; year: number }[]>([]);
const teamOptions = ref<{ id: number; abbr: string; name: string }[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const showDialog = ref(false);

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));

const form = reactive<MatchItem>({
  id: 0,
  event_id: 0,
  stage: "",
  bo: 1,
  game_index: 1,
  red_team_id: 0,
  blue_team_id: 0,
  red_score: 0,
  blue_score: 0
});

async function loadList() {
  const res = await axios.get("/api/admin/matches", {
    params: { page: page.value, size: pageSize.value }
  });
  const data = (res.data?.data || {}) as { items?: MatchItem[]; total?: number };
  items.value = data.items || [];
  total.value = data.total ?? total.value;
}

async function loadOptions() {
  const [eventsRes, teamsRes] = await Promise.all([
    axios.get("/api/admin/events", { params: { page: 1, size: 1000 } }),
    axios.get("/api/admin/teams", { params: { page: 1, size: 1000 } })
  ]);

  const eventsData = (eventsRes.data?.data || {}) as { items?: { id: number; name: string; year: number }[] };
  const teamsData = (teamsRes.data?.data || {}) as { items?: { id: number; abbr: string; name: string }[] };

  eventOptions.value = eventsData.items || [];
  teamOptions.value = teamsData.items || [];
}

function displayEvent(id: number) {
  const e = eventOptions.value.find((x) => x.id === id);
  return e ? `${e.name}(${e.year})` : id;
}

function displayTeam(id: number) {
  const t = teamOptions.value.find((x) => x.id === id);
  return t ? t.abbr : id;
}

function changePage(delta: number) {
  const next = page.value + delta;
  if (next < 1 || next > totalPages.value) return;
  page.value = next;
  loadList();
}

function openCreate() {
  resetForm();
  showDialog.value = true;
}

function goCreateEvent() {
  window.open("/admin/events", "_blank");
}

function goCreateTeam() {
  window.open("/admin/teams", "_blank");
}

function edit(item: MatchItem) {
  Object.assign(form, item);
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    event_id: 0,
    stage: "",
    bo: 1,
    game_index: 1,
    red_team_id: 0,
    blue_team_id: 0,
    red_score: 0,
    blue_score: 0
  });
}

async function submit() {
  const payload = { ...form };
  if (!payload.id) {
    await axios.post("/api/admin/matches", payload);
  } else {
    await axios.put("/api/admin/matches", payload);
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除对局 ID=${id} 吗？`)) return;
  await axios.delete(`/api/admin/matches/${id}`);
  await loadList();
}

onMounted(() => {
  Promise.all([loadOptions(), loadList()]);
});
</script>

