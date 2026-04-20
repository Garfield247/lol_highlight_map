import { createRouter, createWebHistory, RouteRecordRaw } from "vue-router";
import WebPage from "./views/WebPage.vue";
import AdminLayout from "./views/admin/AdminLayout.vue";
import LoginPage from "./views/admin/LoginPage.vue";

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    redirect: "/web"
  },
  {
    path: "/web",
    component: WebPage
  },
  {
    path: "/admin/login",
    component: LoginPage
  },
  {
    path: "/admin",
    component: AdminLayout,
    children: [
      {
        path: "",
        redirect: "/admin/highlights"
      },
      {
        path: "regions",
        component: () => import("./views/admin/RegionPage.vue")
      },
      {
        path: "teams",
        component: () => import("./views/admin/TeamPage.vue")
      },
      {
        path: "players",
        component: () => import("./views/admin/PlayerPage.vue")
      },
      {
        path: "events",
        component: () => import("./views/admin/EventPage.vue")
      },
      {
        path: "matches",
        component: () => import("./views/admin/MatchPage.vue")
      },
      {
        path: "highlights",
        component: () => import("./views/admin/HighlightPage.vue")
      },
      {
        path: "users",
        component: () => import("./views/admin/UserPage.vue")
      }
    ]
  }
];

export const router = createRouter({
  history: createWebHistory(),
  routes
});

router.beforeEach((to, _from, next) => {
  if (to.path.startsWith("/admin") && to.path !== "/admin/login") {
    const token = localStorage.getItem("admin_token");
    if (!token) {
      next({ path: "/admin/login", query: { redirect: to.fullPath } });
      return;
    }
  }
  next();
});

