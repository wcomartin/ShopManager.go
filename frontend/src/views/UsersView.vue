<template>
  <div class="users">
    <h1>Users</h1>
    <router-link to="/create-user">
      <button>Create User</button>
    </router-link>
    <ul>
      <li v-for="user in users" :key="user.ID">
        {{ user.FirstName }} {{ user.LastName }} ({{ user.Email }}) - Employee ID: {{ user.EmployeeID }} - Department: {{ user.Department }} - Start Date: {{ new Date(user.StartDate).toLocaleDateString() }} - Created At: {{ new Date(user.CreatedAt).toLocaleString() }} - Updated At: {{ new Date(user.UpdatedAt).toLocaleString() }}
      </li>
    </ul>
  </div>
</template>

<script>
import axios from 'axios';

export default {
  data() {
    return {
      users: [],
    };
  },
  async created() {
    try {
      const token = localStorage.getItem('token');
      if (!token) {
        this.$router.push('/login');
        return;
      }

      const response = await axios.get('/api/users', {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
      this.users = response.data;
    } catch (error) {
      console.error('Failed to fetch users:', error);
      // You can add user-friendly error handling here
      if (error.response && error.response.status === 401) {
        this.$router.push('/login');
      }
    }
  },
};
</script>
