import { ApiError, errorMessage } from '../../lib/api'

export const authText = {
  pageTitle: 'Masuk, Customer Service',
  hint: 'Masukkan data Anda',
  heading: 'Selamat datang kembali',
  username: 'Username',
  password: 'Password',
  submit: 'Masuk',
  submitting: 'Memproses...',
  showPassword: 'Tampilkan password',
  hidePassword: 'Sembunyikan password',
  usernameRequired: 'Isi username Anda.',
  passwordRequired: 'Isi password Anda.',
  invalidCredentials: 'Username atau password tidak cocok.',
  logoutTitle: 'Keluar dari akun',
  logoutMessage: 'Anda perlu masuk lagi untuk membuka Customer Service.',
  logoutConfirm: 'Ya, keluar',
  cancel: 'Batal',
}

function formatWait(seconds: number): string {
  return seconds < 60 ? `${seconds} detik` : `${Math.ceil(seconds / 60)} menit`
}

// Pesan gagal login selalu sama untuk username salah maupun password salah.
export function loginErrorMessage(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.code === 'invalid_credentials') return authText.invalidCredentials
    if (e.code === 'rate_limited' && e.retryAfter > 0) {
      return `Terlalu banyak percobaan. Coba lagi dalam ${formatWait(e.retryAfter)}.`
    }
  }
  return errorMessage(e)
}