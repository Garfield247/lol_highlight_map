<template>
  <div class="admin-login-root">
    <div class="admin-login-card">
      <header class="admin-login-header">
        <div class="admin-logo">
          <span class="admin-logo-mark">LOL</span>
          <span class="admin-logo-text">管理后台登录</span>
        </div>
        <p class="admin-header-subtitle">
          仅管理员 / 超管可登录，用于维护名/冥场面地图相关数据。
        </p>
      </header>
      <main class="admin-login-body">
        <form @submit.prevent="onSubmit">
          <div class="form-row">
            <label>用户名</label>
            <input v-model="form.username" required autocomplete="username" />
          </div>
          <div class="form-row">
            <label>密码</label>
            <input
              v-model="form.password"
              type="password"
              required
              autocomplete="current-password"
            />
          </div>
          <p v-if="error" class="admin-login-error">{{ error }}</p>
          <div class="form-actions">
            <button
              class="map-control-button map-control-button--secondary"
              type="button"
              @click="goWeb"
            >
              返回前台
            </button>
            <button class="map-control-button" type="submit" :disabled="loading">
              {{ loading ? "登录中..." : "登录" }}
            </button>
          </div>
        </form>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import { useRouter } from "vue-router";
import axios from "axios";

const router = useRouter();

const form = reactive({
  username: "admin",
  password: "admin"
});

const loading = ref(false);
const error = ref("");

async function onSubmit() {
  if (!form.username || !form.password) return;
  loading.value = true;
  error.value = "";
  try {
    const res = await axios.post("/api/admin/login", {
      username: form.username,
      password: form.password
    });
    const data = res.data?.data || {};
    const token = data.token as string | undefined;
    if (!token) {
      error.value = "登录失败：未获取到 token";
      return;
    }
    localStorage.setItem("admin_token", token);
    localStorage.setItem("admin_username", form.username);
    router.push("/admin/highlights");
  } catch (e: any) {
    error.value = e?.response?.data?.msg || "登录失败，请检查用户名或密码";
  } finally {
    loading.value = false;
  }
}

function goWeb() {
  router.push("/web");
}
</script>














