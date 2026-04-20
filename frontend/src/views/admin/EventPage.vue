<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>赛事管理</h2>
      <p>维护赛事名称、年份、赛事类型、赛段、开始/结束时间等信息。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建赛事</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>年份</th>
                <th>名称</th>
                <th>类型</th>
                <th>赛段</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ item.year }}</td>
                <td>{{ item.name }}</td>
                <td>{{ item.event_type }}</td>
                <td>{{ item.stage }}</td>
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
          <h3>{{ form.id ? "编辑赛事" : "新建赛事" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
          <div class="form-row">
            <label>年份</label>
            <input v-model.number="form.year" type="number" required />
          </div>
          <div class="form-row">
            <label>名称</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-row">
            <label>赛事类型</label>
            <input v-model="form.event_type" placeholder="Worlds / MSI 等" />
          </div>
          <div class="form-row">
            <label>赛段</label>
            <input v-model="form.stage" placeholder="淘汰赛 / 小组赛 等" />
          </div>
          <div class="form-row">
            <label>简介</label>
            <textarea v-model="form.intro" rows="3" />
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

interface EventItem {
  id: number;
  year: number;
  name: string;
  event_type?: string;
  stage?: string;
  intro?: string;
}

const items = ref<EventItem[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const showDialog = ref(false);

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));

const form = reactive<EventItem>({
  id: 0,
  year: new Date().getFullYear(),
  name: "",
  event_type: "",
  stage: "",
  intro: ""
});

async function loadList() {
  const res = await axios.get("/api/admin/events", {
    params: { page: page.value, size: pageSize.value }
  });
  const data = (res.data?.data || {}) as { items?: EventItem[]; total?: number };
  items.value = data.items || [];
  total.value = data.total ?? total.value;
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

function edit(item: EventItem) {
  Object.assign(form, item);
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    year: new Date().getFullYear(),
    name: "",
    event_type: "",
    stage: "",
    intro: ""
  });
}

async function submit() {
  const payload = { ...form };
  if (!payload.id) {
    await axios.post("/api/admin/events", payload);
  } else {
    await axios.put("/api/admin/events", payload);
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除赛事 ID=${id} 吗？`)) return;
  await axios.delete(`/api/admin/events/${id}`);
  await loadList();
}

onMounted(() => {
  loadList();
});
</script>

