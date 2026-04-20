<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>选手管理</h2>
      <p>维护选手简称、真实姓名、头像、出道时间、退役时间等信息。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建选手</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>简称</th>
                <th>真实姓名</th>
                <th>编号</th>
                <th>出道</th>
                <th>退役</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ item.game_name }}</td>
                <td>{{ item.real_name }}</td>
                <td>{{ item.number }}</td>
                <td>{{ item.debut_at }}</td>
                <td>{{ item.retire_at }}</td>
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
          <h3>{{ form.id ? "编辑选手" : "新建选手" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
          <div class="form-row">
            <label>选手简称</label>
            <input v-model="form.game_name" required />
          </div>
          <div class="form-row">
            <label>真实姓名</label>
            <input v-model="form.real_name" />
          </div>
          <div class="form-row">
            <label>头像</label>
            <ImageUpload v-model="form.avatar" image-type="avatar" label="头像" />
            <div v-if="form.avatar" class="form-hint">或直接输入 URL：</div>
            <input v-if="form.avatar" v-model="form.avatar" style="margin-top: 4px" />
          </div>
          <div class="form-row">
            <label>恶搞头像</label>
            <ImageUpload v-model="form.funny_avatar" image-type="avatar" label="恶搞头像" />
            <div v-if="form.funny_avatar" class="form-hint">或直接输入 URL：</div>
            <input v-if="form.funny_avatar" v-model="form.funny_avatar" style="margin-top: 4px" />
          </div>
          <div class="form-row">
            <label>编号</label>
            <input v-model="form.number" />
          </div>
          <div class="form-row">
            <label>出道时间</label>
            <input v-model="form.debut_at" type="date" />
          </div>
          <div class="form-row">
            <label>退役时间</label>
            <input v-model="form.retire_at" type="date" />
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
import ImageUpload from "../../components/ImageUpload.vue";

interface PlayerItem {
  id: number;
  game_name: string;
  real_name?: string;
  avatar?: string;
  funny_avatar?: string;
  number?: string;
  debut_at?: string;
  retire_at?: string;
}

const items = ref<PlayerItem[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const showDialog = ref(false);

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));

const form = reactive<PlayerItem>({
  id: 0,
  game_name: "",
  real_name: "",
  avatar: "",
  funny_avatar: "",
  number: "",
  debut_at: "",
  retire_at: ""
});

async function loadList() {
  const res = await axios.get("/api/admin/players", {
    params: { page: page.value, size: pageSize.value }
  });
  const data = (res.data?.data || {}) as { items?: PlayerItem[]; total?: number };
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

function edit(item: PlayerItem) {
  Object.assign(form, item);
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    game_name: "",
    real_name: "",
    avatar: "",
    funny_avatar: "",
    number: "",
    debut_at: "",
    retire_at: ""
  });
}

async function submit() {
  const payload = { ...form };
  if (!payload.id) {
    await axios.post("/api/admin/players", payload);
  } else {
    await axios.put("/api/admin/players", payload);
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除选手 ID=${id} 吗？`)) return;
  await axios.delete(`/api/admin/players/${id}`);
  await loadList();
}

onMounted(() => {
  loadList();
});
</script>

