<template>
  <div class="admin-root">
    <aside class="admin-sidebar">
      <div class="admin-logo">
        <span class="admin-logo-mark">LOL</span>
        <span class="admin-logo-text">管理后台</span>
      </div>
      <nav class="admin-menu">
        <RouterLink
          v-for="item in menuItems"
          :key="item.path"
          :to="item.to"
          class="admin-menu-item"
          active-class="admin-menu-item--active"
        >
          <span class="admin-menu-label">{{ item.label }}</span>
        </RouterLink>
      </nav>
      <RouterLink to="/web" class="admin-back-link">
        返回前台地图
      </RouterLink>
    </aside>

    <section class="admin-main">
      <header class="admin-header">
        <h1 class="admin-header-title">LOL 名/冥场面管理</h1>
        <p class="admin-header-subtitle">
          用于维护赛区 / 战队 / 选手 / 赛事 / 对局 / 名(冥)场面 / 用户等数据，支持后台录入与修改。
        </p>
      </header>
      <main class="admin-content">
        <RouterView />
      </main>
    </section>
  </div>
</template>

<script setup lang="ts">
import { RouterLink, RouterView } from "vue-router";

const menuItems = [
  { path: "regions", to: "/admin/regions", label: "赛区管理" },
  { path: "teams", to: "/admin/teams", label: "战队管理" },
  { path: "players", to: "/admin/players", label: "选手管理" },
  { path: "events", to: "/admin/events", label: "赛事管理" },
  { path: "matches", to: "/admin/matches", label: "对局管理" },
  { path: "highlights", to: "/admin/highlights", label: "名/冥场面管理" },
  { path: "users", to: "/admin/users", label: "用户管理" }
];
</script>


