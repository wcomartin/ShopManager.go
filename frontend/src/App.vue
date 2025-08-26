<template>
  <div id="app" class="dashboard-layout">
    <aside class="sidebar">
      <div class="logo">ShopManager</div>
      <nav class="main-nav">
        <router-link to="/">Home</router-link>
        <router-link to="/users" v-if="isAdmin">Users</router-link>
        <!-- Add more navigation links here -->
      </nav>
      <div class="user-section">
        <div class="user-info" @click="toggleUserDropdown">
          <span>{{ currentUserEmail }} ({{ currentUserRole }})</span>
          <i class="arrow-icon"></i>
        </div>
        <ul v-if="userDropdownOpen" class="user-dropdown">
          <li><a href="#" @click.prevent="logout">Logout</a></li>
        </ul>
      </div>
    </aside>
    <main class="content-area">
      <router-view/>
    </main>
  </div>
</template>

<script>
export default {
  data() {
    return {
      userDropdownOpen: false,
      currentUserEmail: 'Guest', // Placeholder, will be updated
      currentUserRole: 'guest', // Placeholder, will be updated
    };
  },
  created() {
    this.updateUserInfo();
  },
  watch: {
    $route(to, from) {
      // Watch for route changes and update user info
      this.updateUserInfo();
    },
  },
  computed: {
    isAdmin() {
      return this.currentUserRole === 'admin';
    },
  },
  methods: {
    toggleUserDropdown() {
      this.userDropdownOpen = !this.userDropdownOpen;
    },
    updateUserInfo() {
      if (localStorage.getItem('token')) {
        this.currentUserEmail = localStorage.getItem('userEmail') || 'Logged In User';
        this.currentUserRole = localStorage.getItem('userRole') || 'user';
      } else {
        this.currentUserEmail = 'Guest';
        this.currentUserRole = 'guest';
      }
    },
    logout() {
      localStorage.removeItem('token');
      localStorage.removeItem('userEmail'); // Clear stored email
      localStorage.removeItem('userRole'); // Clear stored role
      this.$router.push('/login');
      this.updateUserInfo(); // Update info immediately after logout
    },
  },
};
</script>

<style scoped>
.dashboard-layout {
  display: flex;
  height: 100vh; /* Full viewport height */
  font-family: Arial, sans-serif;
}

.sidebar {
  width: 250px;
  background-color: #2c3e50;
  color: white;
  display: flex;
  flex-direction: column;
  padding: 20px;
  box-shadow: 2px 0 5px rgba(0,0,0,0.1);
}

.logo {
  font-size: 24px;
  font-weight: bold;
  text-align: center;
  margin-bottom: 30px;
}

.main-nav {
  flex-grow: 1; /* Takes available space */
  display: flex;
  flex-direction: column;
}

.main-nav a {
  color: white;
  text-decoration: none;
  padding: 10px 15px;
  margin-bottom: 10px;
  border-radius: 5px;
  transition: background-color 0.3s ease;
}

.main-nav a:hover,
.main-nav a.router-link-exact-active {
  background-color: #42b983;
}

.user-section {
  margin-top: auto; /* Pushes to the bottom */
  padding-top: 20px;
  border-top: 1px solid rgba(255,255,255,0.1);
  position: relative;
}

.user-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  background-color: #34495e;
  border-radius: 5px;
  cursor: pointer;
}

.user-info span {
  font-weight: bold;
}

.arrow-icon {
  border: solid white;
  border-width: 0 2px 2px 0;
  display: inline-block;
  padding: 3px;
  transform: rotate(45deg);
  -webkit-transform: rotate(45deg);
}

.user-dropdown {
  position: absolute;
  bottom: 100%; /* Position above user-info */
  left: 0;
  right: 0;
  background-color: #34495e;
  list-style: none;
  padding: 0;
  margin: 0;
  border-radius: 5px;
  overflow: hidden;
  z-index: 10;
}

.user-dropdown li a {
  color: white;
  text-decoration: none;
  padding: 10px 15px;
  display: block;
  transition: background-color 0.3s ease;
}

.user-dropdown li a:hover {
  background-color: #42b983;
}

.content-area {
  flex-grow: 1; /* Takes remaining space */
  padding: 20px;
  overflow-y: auto; /* Enable scrolling for content */
}
</style>
