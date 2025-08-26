<template>
  <div class="login-container">
    <div class="login-card">
      <h1>Login</h1>
      <form @submit.prevent="login">
        <div class="form-group">
          <label for="email">Email:</label>
          <input type="email" id="email" v-model="email" placeholder="Enter your email" required />
        </div>
        <div class="form-group">
          <label for="password">Password:</label>
          <input type="password" id="password" v-model="password" placeholder="Enter your password" required />
        </div>
        <button type="submit">Login</button>
      </form>
    </div>
  </div>
</template>

<script>
import axios from 'axios';

export default {
  data() {
    return {
      email: '',
      password: '',
    };
  },
  methods: {
    async login() {
      try {
        const response = await axios.post('/api/login', {
          email: this.email,
          password: this.password,
        });
        localStorage.setItem('token', response.data.token);
        localStorage.setItem('userEmail', this.email); // Store user email
        localStorage.setItem('userRole', response.data.role); // Store user role
        this.$router.push('/users');
      } catch (error) {
        console.error('Login failed:', error);
        // You can add user-friendly error handling here
      }
    },
  },
};
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100%;
  background-color: #34495e; /* Darker background to match sidebar */
}

.login-card {
  background-color: #2c3e50; /* Darker card background */
  padding: 40px;
  border-radius: 8px;
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.3); /* Stronger shadow */
  width: 100%;
  max-width: 400px;
  text-align: center;
  color: #ecf0f1; /* Light text color */
}

h1 {
  color: #ecf0f1; /* Light heading color */
  margin-bottom: 30px;
  font-size: 28px;
}

.form-group {
  margin-bottom: 20px;
  text-align: left;
}

label {
  display: block;
  margin-bottom: 8px;
  color: #bdc3c7; /* Slightly lighter label color */
  font-weight: bold;
}

input[type="email"],
input[type="password"] {
  width: calc(100% - 20px);
  padding: 12px 10px;
  border: 1px solid #555; /* Darker border */
  border-radius: 5px;
  font-size: 16px;
  box-sizing: border-box;
  background-color: #3b526b; /* Darker input background */
  color: #ecf0f1; /* Light text color */
}

input[type="email"]:focus,
input[type="password"]:focus {
  border-color: #42b983;
  outline: none;
  box-shadow: 0 0 0 3px rgba(66, 185, 131, 0.4); /* Stronger focus shadow */
}

button {
  background-color: #42b983;
  color: white;
  padding: 12px 20px;
  border: none;
  border-radius: 5px;
  font-size: 18px;
  cursor: pointer;
  transition: background-color 0.3s ease;
  width: 100%;
  margin-top: 20px;
}

button:hover {
  background-color: #369f75;
}
</style>
