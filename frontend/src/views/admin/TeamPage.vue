<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>战队管理</h2>
      <p>维护战队缩写、全称、LOGO、简介、赛区归属、历史沿革等。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建战队</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>缩写</th>
                <th>名称</th>
                <th>赛区 ID</th>
                <th>简介</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ item.abbr }}</td>
                <td>{{ item.name }}</td>
                <td>{{ item.region_id }}</td>
                <td>{{ item.intro }}</td>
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
          <h3>{{ form.id ? "编辑战队" : "新建战队" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
          <div class="form-row">
            <label>缩写</label>
            <input v-model="form.abbr" required />
          </div>
          <div class="form-row">
            <label>名称</label>
            <input v-model="form.name" required />
          </div>
          <div class="form-row">
            <label>赛区</label>
            <div style="display: flex; gap: 6px; align-items: center;">
              <el-select
                v-model="form.region_id"
                filterable
                placeholder="请选择赛区"
                class="admin-el-select"
              >
                <el-option
                  v-for="r in regionOptions"
                  :key="r.id"
                  :label="`${r.abbr} - ${r.name}`"
                  :value="r.id"
                />
              </el-select>
              <button class="map-control-button map-control-button--secondary" type="button" @click="goCreateRegion">
                添加
              </button>
            </div>
          </div>
          <div class="form-row">
            <label>LOGO</label>
            <ImageUpload v-model="form.logo" image-type="logo" label="LOGO" />
            <div v-if="form.logo" class="form-hint">或直接输入 URL：</div>
            <input v-if="form.logo" v-model="form.logo" style="margin-top: 4px" />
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
import { ElSelect, ElOption } from "element-plus";
import ImageUpload from "../../components/ImageUpload.vue";

interface TeamItem {
  id: number;
  abbr: string;
  name: string;
  logo?: string;
  intro?: string;
  region_id: number;
}

const items = ref<TeamItem[]>([]);
const regionOptions = ref<{ id: number; abbr: string; name: string }[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const showDialog = ref(false);

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));

const form = reactive<TeamItem>({
  id: 0,
  abbr: "",
  name: "",
  logo: "",
  intro: "",
  region_id: 0
});

async function loadList() {
  const res = await axios.get("/api/admin/teams", {
    params: { page: page.value, size: pageSize.value }
  });
  const data = (res.data?.data || {}) as { items?: TeamItem[]; total?: number };
  items.value = data.items || [];
  total.value = data.total ?? total.value;
}

async function loadRegions() {
  const res = await axios.get("/api/admin/regions", { params: { page: 1, size: 1000 } });
  const data = (res.data?.data || {}) as { items?: { id: number; abbr: string; name: string }[] };
  regionOptions.value = data.items || [];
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

function goCreateRegion() {
  window.open("/admin/regions", "_blank");
}

function edit(item: TeamItem) {
  Object.assign(form, item);
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    abbr: "",
    name: "",
    logo: "",
    intro: "",
    region_id: 0
  });
}

async function submit() {
  const payload = { ...form };
  if (!payload.id) {
    await axios.post("/api/admin/teams", payload);
  } else {
    await axios.put("/api/admin/teams", payload);
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除战队 ID=${id} 吗？`)) return;
  await axios.delete(`/api/admin/teams/${id}`);
  await loadList();
}

onMounted(() => {
  Promise.all([loadRegions(), loadList()]);
});
</script>

