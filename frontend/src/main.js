import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import axios from 'axios' // Import axios

axios.defaults.baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'; // Set base URL from env or default

const app = createApp(App)

app.use(router)

app.mount('#app')
