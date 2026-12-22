<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import { useAuthStore } from '../domains/auth/auth-store'
import {
  isWrongCurrentPassword,
  passwordErrorMessage,
  profileText as text,
  usernameErrorMessage,
} from '../domains/auth/auth-text'

type Key = 'current' | 'next' | 'confirm'

const auth = useAuthStore()
const initial = computed(() => (auth.user?.username.charAt(0) || '?').toUpperCase())

// Username
const username = ref(auth.user?.username ?? '')
const usernameInput = ref<HTMLInputElement | null>(null)
const usernameError = ref('')
const usernameSaved = ref(false)
const savingUsername = ref(false)

async function submitUsername() {
  usernameError.value = ''
  usernameSaved.value = false
  const value = username.value.trim()
  if (!value) {
    usernameError.value = text.usernameRequired
    usernameInput.value?.focus()
    return
  }
  if (value.length > 50) {
    usernameError.value = text.usernameTooLong
    usernameInput.value?.focus()
    return
  }
  savingUsername.value = true
  try {
    await auth.saveUsername(value)
    username.value = auth.user?.username ?? value
    usernameSaved.value = true
  } catch (e) {
    usernameError.value = usernameErrorMessage(e)
    usernameInput.value?.focus()
  } finally {
    savingUsername.value = false
  }
}

// Password
const fields: { key: Key; label: string; autocomplete: string }[] = [
  { key: 'current', label: text.currentPassword, autocomplete: 'current-password' },
  { key: 'next', label: text.newPassword, autocomplete: 'new-password' },
  { key: 'confirm', label: text.confirmPassword, autocomplete: 'new-password' },
]
const values = reactive<Record<Key, string>>({ current: '', next: '', confirm: '' })
const shown = reactive<Record<Key, boolean>>({ current: false, next: false, confirm: false })
const errors = reactive<Record<Key, string>>({ current: '', next: '', confirm: '' })
const inputs: Partial<Record<Key, HTMLInputElement | null>> = {}
const formError = ref('')
const passwordSaved = ref(false)
const savingPassword = ref(false)

function focusFirstError() {
  const first = fields.find((f) => errors[f.key])
  if (first) inputs[first.key]?.focus()
}

async function submitPassword() {
  formError.value = ''
  passwordSaved.value = false
  errors.current = values.current ? '' : text.currentRequired
  errors.next = values.next.length >= 8 && values.next.length <= 128 ? '' : text.newLength
  errors.confirm = values.confirm === values.next ? '' : text.confirmMismatch
  if (errors.current || errors.next || errors.confirm) {
    focusFirstError()
    return
  }

  savingPassword.value = true
  try {
    await auth.savePassword(values.current, values.next)
    values.current = ''
    values.next = ''
    values.confirm = ''
    shown.current = shown.next = shown.confirm = false
    passwordSaved.value = true
  } catch (e) {
    if (isWrongCurrentPassword(e)) {
      errors.current = text.currentWrong
      focusFirstError()
    } else {
      formError.value = passwordErrorMessage(e)
    }
  } finally {
    savingPassword.value = false
  }
}
</script>

<template>
  <h1>{{ text.title }}</h1>
  <p class="muted">{{ text.subtitle }}</p>

  <div class="card head">
    <div class="av" aria-hidden="true">{{ initial }}</div>
    <div class="pi">
      <b>{{ auth.user?.username }}</b>
      <span class="muted">{{ text.role }}</span>
    </div>
  </div>

  <div class="two">
    <form class="card" novalidate @submit.prevent="submitUsername">
      <h2>{{ text.accountTitle }}</h2>
      <p class="muted">{{ text.accountHint }}</p>

      <div class="field">
        <label for="profile-username">{{ text.username }}</label>
        <input
          id="profile-username"
          ref="usernameInput"
          v-model="username"
          type="text"
          autocomplete="username"
          maxlength="50"
          :aria-invalid="usernameError ? 'true' : undefined"
          :aria-describedby="usernameError ? 'profile-username-error' : undefined"
        />
        <p v-if="usernameError" id="profile-username-error" class="err" role="alert">
          {{ usernameError }}
        </p>
      </div>

      <p class="msg" role="status">{{ usernameSaved ? text.accountSaved : '' }}</p>
      <div class="row">
        <button class="btn primary" type="submit" :disabled="savingUsername">
          {{ savingUsername ? text.saving : text.saveAccount }}
        </button>
      </div>
    </form>

    <form class="card" novalidate @submit.prevent="submitPassword">
      <h2>{{ text.passwordTitle }}</h2>
      <p class="muted">{{ text.passwordHint }}</p>

      <div v-for="f in fields" :key="f.key" class="field">
        <label :for="`profile-${f.key}`">{{ f.label }}</label>
        <div class="pw">
          <input
            :id="`profile-${f.key}`"
            :ref="(el) => (inputs[f.key] = el as HTMLInputElement | null)"
            v-model="values[f.key]"
            :type="shown[f.key] ? 'text' : 'password'"
            :autocomplete="f.autocomplete"
            maxlength="128"
            :aria-invalid="errors[f.key] ? 'true' : undefined"
            :aria-describedby="errors[f.key] ? `profile-${f.key}-error` : undefined"
          />
          <button
            type="button"
            :aria-label="shown[f.key] ? 'Sembunyikan password' : 'Tampilkan password'"
            :aria-pressed="shown[f.key]"
            @click="shown[f.key] = !shown[f.key]"
          >
            <AppIcon :name="shown[f.key] ? 'eye-off' : 'eye'" />
          </button>
        </div>
        <p v-if="errors[f.key]" :id="`profile-${f.key}-error`" class="err" role="alert">
          {{ errors[f.key] }}
        </p>
      </div>

      <p v-if="formError" class="err form-err" role="alert">{{ formError }}</p>
      <p class="msg" role="status">{{ passwordSaved ? text.passwordSaved : '' }}</p>
      <div class="row">
        <button class="btn primary" type="submit" :disabled="savingPassword">
          {{ savingPassword ? text.saving : text.savePassword }}
        </button>
      </div>
    </form>
  </div>
</template>

<style scoped>
.card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 20px;
  margin-top: 20px;
}

h2 {
  font-size: 16px;
  margin: 0 0 12px;
}

.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.head {
  display: flex;
  align-items: center;
  gap: 20px;
}

.av {
  width: 64px;
  height: 64px;
  flex: none;
  border-radius: 50%;
  background: var(--action);
  color: var(--on-action, var(--surface));
  display: grid;
  place-items: center;
  font-weight: 600;
  font-size: 22px;
}

.pi {
  flex: 1;
  min-width: 180px;
}

.pi b {
  display: block;
  font-size: 20px;
  line-height: 28px;
}

.two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-top: 20px;
  align-items: start;
}

.two .card {
  margin: 0;
}

.field {
  margin-bottom: 16px;
  border: 0;
  padding: 0;
}

label {
  display: block;
  font-weight: 500;
  margin-bottom: 4px;
}

input {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border: 1px solid var(--control, var(--muted));
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font:
    14px system-ui,
    'Segoe UI',
    sans-serif;
}

input[aria-invalid='true'] {
  border: 2px solid var(--danger, #b3261e);
}

.pw {
  position: relative;
}

.pw input {
  padding-right: 48px;
}

.pw button {
  position: absolute;
  right: 0;
  top: 0;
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
  color: var(--danger, #b3261e);
  font-size: 12px;
  margin: 4px 0 0;
}

.form-err {
  margin-bottom: 8px;
}

.msg {
  color: var(--success, var(--action));
  font-weight: 500;
  min-height: 20px;
  margin: 0 0 8px;
}

.btn.primary {
  background: var(--action);
  color: var(--on-action, var(--surface));
}

.btn.primary:hover:not(:disabled) {
  background: var(--action-hover, var(--action));
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

@media (max-width: 1000px) {
  .two {
    grid-template-columns: 1fr;
  }
}
</style>
