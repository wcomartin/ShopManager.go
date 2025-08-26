<template>
  <div class="create-user">
    <h1>Create User</h1>
    <form @submit.prevent="createUser">
      <input type="text" v-model="name" placeholder="Name" required />
      <input type="text" v-model="firstName" placeholder="First Name" required />
      <input type="text" v-model="lastName" placeholder="Last Name" required />
      <input type="text" v-model="employeeId" placeholder="Employee ID" required />
      <input type="text" v-model="department" placeholder="Department" required />
      <input type="date" v-model="startDate" placeholder="Start Date" required />
      <input type="email" v-model="email" placeholder="Email" required />
      <input type="password" v-model="password" placeholder="Password" required />
      <button type="submit">Create</button>
    </form>
  </div>
</template>

<script>
import axios from 'axios';

export default {
  data() {
    return {
      name: '',
      firstName: '',
      lastName: '',
      employeeId: '',
      department: '',
      startDate: '',
      email: '',
      password: '',
    };
  },
  methods: {
    async createUser() {
      try {
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        await axios.post(
          '/api/users',
          {
            name: this.name,
            first_name: this.firstName,
            last_name: this.lastName,
            employee_id: this.employeeId,
            department: this.department,
            start_date: this.startDate,
            email: this.email,
            password: this.password,
          },
          {
            headers: {
              Authorization: `Bearer ${token}`,
            },
          }
        );
        this.$router.push('/users');
      } catch (error) {
        console.error('Failed to create user:', error);
        // You can add user-friendly error handling here
      }
    },
  },
};
</script>
