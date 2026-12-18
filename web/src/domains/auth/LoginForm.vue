<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '../../components/AppIcon.vue'
import { useAuthStore } from './auth-store'
import { authText, loginErrorMessage } from './auth-text'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const username = ref('')
const password = ref('')
const showPassword = ref(false)
const submitting = ref(false)
const usernameError = ref('')
const passwordError = ref('')
const formError = ref('')
const usernameEl = ref<HTMLInputElement | null>(null)
const passwordEl = ref<HTMLInputElement | null>(null)

function clearErrors() {
  usernameError.value = ''
  passwordError.value = ''
  formError.value = ''
}

// Hanya tujuan di dalam /cs yang diterima, supaya tautan login tidak bisa dipakai mengalihkan ke situs lain.
function nextPath(): string {
  const next = route.query.next
  return typeof next === 'string' && next.startsWith('/cs') ? next : '/cs/dashboard'
}

async function submit() {
  if (submitting.value) return
  clearErrors()

  if (!username.value.trim()) usernameError.value = authText.usernameRequired
  if (!password.value) passwordError.value = authText.passwordRequired
  if (usernameError.value) {
    usernameEl.value?.focus()
    return
  }
  if (passwordError.value) {
    passwordEl.value?.focus()
    return
  }

  submitting.value = true
  try {
    await auth.signIn(username.value.trim(), password.value)
    await router.replace(nextPath())
  } catch (e) {
    formError.value = loginErrorMessage(e)
    await nextTick()
    passwordEl.value?.focus()
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="card">
    <p class="hint">{{ authText.hint }}</p>
    <h1>{{ authText.heading }}</h1>

    <form class="login-form" novalidate @submit.prevent="submit">
      <div class="field">
        <label for="username">{{ authText.username }}</label>
        <input
          id="username"
          ref="usernameEl"
          v-model="username"
          type="text"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
          maxlength="50"
          :aria-invalid="usernameError ? 'true' : undefined"
          :aria-describedby="usernameError ? 'username-error' : undefined"
          @input="clearErrors"
        />
        <p v-if="usernameError" id="username-error" class="err">
          <AppIcon name="circle-alert" /><span>{{ usernameError }}</span>
        </p>
      </div>

      <div class="field">
        <label for="password">{{ authText.password }}</label>
        <div class="pw">
          <input
            id="password"
            ref="passwordEl"
            v-model="password"
            :type="showPassword ? 'text' : 'password'"
            autocomplete="current-password"
            maxlength="128"
            :aria-invalid="passwordError ? 'true' : undefined"
            :aria-describedby="passwordError ? 'password-error' : undefined"
            @input="clearErrors"
          />
          <button
            type="button"
            class="pw-toggle"
            :aria-label="showPassword ? authText.hidePassword : authText.showPassword"
            :aria-pressed="showPassword"
            @click="showPassword = !showPassword"
          >
            <AppIcon :name="showPassword ? 'eye-off' : 'eye'" />
          </button>
        </div>
        <p v-if="passwordError" id="password-error" class="err">
          <AppIcon name="circle-alert" /><span>{{ passwordError }}</span>
        </p>
      </div>

      <p class="err form-msg" role="alert">
        <template v-if="formError">
          <AppIcon name="circle-alert" /><span>{{ formError }}</span>
        </template>
      </p>

      <button class="submit" type="submit" :disabled="submitting">
        {{ submitting ? authText.submitting : authText.submit }}
      </button>
    </form>
  </div>
</template>

<style scoped>
.card {
  width: 100%;
  max-width: 400px;
  border: 2px solid var(--action);
  border-radius: 16px;
  padding: 40px 32px;
  background: var(--surface);
}

.hint {
  margin: 0 0 8px;
  color: var(--muted);
  font-size: 12px;
}

h1 {
  margin: 0 0 24px;
  font-size: 24px;
  line-height: 32px;
}

.login-form {
  display: block;
}

.field {
  margin-bottom: 16px;
}

label {
  display: block;
  margin-bottom: 4px;
  font-weight: 500;
}

input {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: inherit;
}

input[aria-invalid='true'] {
  border: 2px solid var(--danger);
}

input:focus-visible,
.pw-toggle:focus-visible,
.submit:focus-visible {
  outline: 2px solid var(--action);
  outline-offset: 2px;
}

.pw {
  position: relative;
}

.pw input {
  padding-right: 48px;
}

.pw-toggle {
  position: absolute;
  top: 0;
  right: 0;
  width: 44px;
  height: 40px;
  border: 0;
  background: none;
  color: var(--action);
  cursor: pointer;
  display: grid;
  place-items: center;
}

.err {
  display: flex;
  gap: 4px;
  margin: 4px 0 0;
  color: var(--danger);
  font-size: 12px;
}

.form-msg {
  min-height: 20px;
  margin: 0 0 12px;
}

.err :deep(svg),
.pw-toggle :deep(svg) {
  width: 16px;
  height: 16px;
  flex: none;
}

.submit {
  width: 100%;
  min-height: 44px;
  border: 1px solid var(--action);
  border-radius: 6px;
  background: var(--action);
  color: var(--surface);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
}

.submit:hover:not(:disabled) {
  background: var(--action-hover, var(--action));
}

.submit:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>