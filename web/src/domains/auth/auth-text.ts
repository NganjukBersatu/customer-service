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

export const profileText = {
  title: 'Profil',
  subtitle: 'Kelola username dan password akun Anda.',
  role: 'Mentor',
  accountTitle: 'Informasi akun',
  accountHint: 'Username dipakai untuk masuk ke panel ini.',
  username: 'Username',
  usernameRequired: 'Isi username Anda.',
  usernameTooLong: 'Username paling banyak 50 karakter.',
  usernameTaken: 'Username ini sudah dipakai. Pilih yang lain.',
  saveAccount: 'Simpan perubahan',
  saving: 'Menyimpan...',
  accountSaved: 'Username berhasil diperbarui.',
  passwordTitle: 'Ubah password',
  passwordHint: 'Perangkat lain yang sedang masuk akan keluar otomatis setelah password diubah.',
  currentPassword: 'Password saat ini',
  newPassword: 'Password baru',
  confirmPassword: 'Ulangi password baru',
  currentRequired: 'Isi password saat ini.',
  currentWrong: 'Password saat ini tidak cocok.',
  newLength: 'Password baru harus 8 sampai 128 karakter.',
  confirmMismatch: 'Password baru dan pengulangannya tidak sama.',
  savePassword: 'Perbarui password',
  passwordSaved: 'Password berhasil diperbarui.',
}

function formatWait(seconds: number): string {
  return seconds < 60 ? `${seconds} detik` : `${Math.ceil(seconds / 60)} menit`
}

function rateLimited(e: unknown): string | null {
  if (e instanceof ApiError && e.code === 'rate_limited' && e.retryAfter > 0) {
    return `Terlalu banyak percobaan. Coba lagi dalam ${formatWait(e.retryAfter)}.`
  }
  return null
}

// Pesan gagal login selalu sama untuk username salah maupun password salah.
export function loginErrorMessage(e: unknown): string {
  if (e instanceof ApiError && e.code === 'invalid_credentials') return authText.invalidCredentials
  return rateLimited(e) ?? errorMessage(e)
}

export function usernameErrorMessage(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.code === 'username_taken') return profileText.usernameTaken
    if (e.status === 422) return profileText.usernameTooLong
  }
  return rateLimited(e) ?? errorMessage(e)
}

export function isWrongCurrentPassword(e: unknown): boolean {
  return e instanceof ApiError && e.code === 'invalid_current_password'
}

export function passwordErrorMessage(e: unknown): string {
  if (e instanceof ApiError && e.status === 422) return profileText.newLength
  return rateLimited(e) ?? errorMessage(e)
}
