<template>
  <div class="admin-card">
    <header class="admin-card-header">
      <h2>用户管理</h2>
      <p>维护后台用户账号、身份类型（普通/管理员/超管）、禁用状态等。</p>
    </header>
    <div class="admin-card-body">
      <div class="admin-toolbar">
        <button class="map-control-button" type="button" @click="openCreate">新建用户</button>
      </div>

      <div class="admin-grid">
        <section class="admin-list">
          <table class="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>用户名</th>
                <th>身份</th>
                <th>禁用</th>
                <th>创建时间</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in items" :key="item.id">
                <td>{{ item.id }}</td>
                <td>{{ item.username }}</td>
                <td>{{ labelIdentity(item.identity) }}</td>
                <td>{{ item.disabled ? "是" : "否" }}</td>
                <td>{{ item.created_at }}</td>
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
          <h3>{{ form.id ? "编辑用户" : "新建用户" }}</h3>
        </header>
        <form class="admin-modal-body" @submit.prevent="submit">
          <div class="form-row">
            <label>用户名</label>
            <input v-model="form.username" :disabled="!!form.id" required />
          </div>
          <div class="form-row" v-if="!form.id">
            <label>密码</label>
            <input v-model="form.password" type="password" required />
          </div>
          <div class="form-row">
            <label>身份</label>
            <select v-model.number="form.identity">
              <option :value="0">普通</option>
              <option :value="1">管理员</option>
              <option :value="2">超管</option>
            </select>
          </div>
          <div class="form-row">
            <label>禁用</label>
            <select v-model="disabledStr">
              <option value="false">否</option>
              <option value="true">是</option>
            </select>
          </div>
          <div class="form-row">
            <label>邮箱</label>
            <input v-model="form.email" type="email" />
          </div>
          <div class="form-row">
            <label>手机号</label>
            <input v-model="form.phone" />
          </div>
          <div class="form-row">
            <label>头像</label>
            <ImageUpload v-model="form.avatar" image-type="avatar" label="头像" />
            <div v-if="form.avatar" class="form-hint">或直接输入 URL：</div>
            <input v-if="form.avatar" v-model="form.avatar" style="margin-top: 4px" />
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

interface AdminUserItem {
  id: number;
  username: string;
  identity: number;
  disabled: boolean;
  avatar?: string;
  phone?: string;
  email?: string;
  created_at: string;
}

const items = ref<AdminUserItem[]>([]);
const page = ref(1);
const pageSize = ref(20);
const total = ref(0);
const showDialog = ref(false);

const form = reactive<{
  id: number;
  username: string;
  password: string;
  identity: number;
  avatar?: string;
  phone?: string;
  email?: string;
  disabled?: boolean;
}>({
  id: 0,
  username: "",
  password: "",
  identity: 1,
  avatar: "",
  phone: "",
  email: "",
  disabled: false
});

const disabledStr = computed({
  get() {
    return form.disabled ? "true" : "false";
  },
  set(val: string) {
    form.disabled = val === "true";
  }
});

function labelIdentity(identity: number) {
  if (identity === 2) return "超管";
  if (identity === 1) return "管理员";
  return "普通";
}

async function loadList() {
  const res = await axios.get("/api/admin/users", {
    params: { page: page.value, size: pageSize.value }
  });
  const data = (res.data?.data || {}) as { items?: AdminUserItem[]; total?: number };
  items.value = data.items || [];
  total.value = data.total ?? total.value;
}

function edit(item: AdminUserItem) {
  form.id = item.id;
  form.username = item.username;
  form.password = "";
  form.identity = item.identity;
  form.avatar = item.avatar;
  form.phone = item.phone;
  form.email = item.email;
  form.disabled = item.disabled;
  showDialog.value = true;
}

function resetForm() {
  Object.assign(form, {
    id: 0,
    username: "",
    password: "",
    identity: 1,
    avatar: "",
    phone: "",
    email: "",
    disabled: false
  });
}

async function submit() {
  if (!form.id) {
    // 创建
    await axios.post("/api/admin/users", {
      username: form.username,
      password: form.password,
      identity: form.identity,
      avatar: form.avatar,
      phone: form.phone,
      email: form.email
    });
  } else {
    // 更新
    await axios.put("/api/admin/users", {
      id: form.id,
      avatar: form.avatar,
      phone: form.phone,
      email: form.email,
      identity: form.identity,
      disabled: form.disabled
    });
  }
  await loadList();
  showDialog.value = false;
}

async function remove(id: number) {
  if (!window.confirm(`确定删除用户 ID=${id} 吗？`)) return;
  await axios.delete(`/api/admin/users/${id}`);
  await loadList();
}

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)));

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

onMounted(() => {
  loadList();
});
</script>

