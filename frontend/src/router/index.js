import { createRouter, createWebHistory } from 'vue-router';
import LoginView from '../views/LoginView.vue';
import UsersView from '../views/UsersView.vue';
import CreateUserView from '../views/CreateUserView.vue';

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: LoginView,
  },
  {
    path: '/users',
    name: 'Users',
    component: UsersView,
  },
  {
    path: '/create-user',
    name: 'CreateUser',
    component: CreateUserView,
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

export default router;
