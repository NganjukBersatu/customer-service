<script setup lang="ts">
import { onMounted } from 'vue'
import LoginForm from '../domains/auth/LoginForm.vue'
import { authText } from '../domains/auth/auth-text'

onMounted(() => {
  document.title = authText.pageTitle
})
</script>

<template>
  <div class="login-page" role="main">
    <LoginForm />
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px 16px;
  background: var(--surface);
}
</style>