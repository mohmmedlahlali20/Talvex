<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3'
import { Moon, Sun } from '@lucide/vue'
import Brand from '@/components/shared/Brand.vue'
import { useTheme } from '@/composables/theme'

const form = useForm({email:'',password:''})
const {theme,toggleTheme} = useTheme()
function submit() {
  form.post('/login',{onFinish:()=>form.reset('password')})
}
</script>

<template>
  <Head title="Sign in" />
  <main class="login-layout">
    <div class="login-shell">
      <div class="flex items-start justify-between gap-3">
        <Brand href="/login" />
        <button class="icon-button" :aria-label="theme === 'light' ? 'Switch to dark theme' : 'Switch to light theme'" @click="toggleTheme">
          <Moon v-if="theme === 'light'" aria-hidden="true" /><Sun v-else aria-hidden="true" />
        </button>
      </div>
      <section class="panel">
        <h1>Sign in</h1>
        <p class="muted">Access the Talvex Control Center with your administrator account.</p>
        <form @submit.prevent="submit">
          <label>Email address
            <input v-model="form.email" name="email" class="input" type="email" autocomplete="username" maxlength="255" required
                :aria-invalid="!!form.errors.email" :aria-describedby="form.errors.email ? 'login-email-error' : undefined" />
          </label>
          <p v-if="form.errors.email" id="login-email-error" class="form-error" role="alert">{{ form.errors.email }}</p>
          <label>Password
            <input v-model="form.password" name="password" class="input" type="password" autocomplete="current-password" maxlength="72" required
                :aria-invalid="!!form.errors.password" :aria-describedby="form.errors.password ? 'login-password-error' : undefined" />
          </label>
          <p v-if="form.errors.password" id="login-password-error" class="form-error" role="alert">{{ form.errors.password }}</p>
          <button type="submit" class="button primary" :disabled="form.processing">{{ form.processing ? 'Signing in…' : 'Sign in' }}</button>
        </form>
      </section>
    </div>
  </main>
</template>
