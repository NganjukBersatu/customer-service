<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  ArrowLeft,
  Ban,
  Bell,
  Check,
  CheckCheck,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  CircleX,
  Clock,
  Copy,
  Eye,
  EyeOff,
  History,
  Image as ImageIcon,
  Inbox,
  LayoutDashboard,
  LayoutGrid,
  Link,
  Loader,
  Lock,
  LogOut,
  Mail,
  MailOpen,
  Menu,
  Package,
  Pencil,
  Plus,
  Settings,
  RotateCw,
  SquarePen,
  Unlink,
  Upload,
  User,
  X,
} from '@lucide/vue'

const props = defineProps<{ name: string }>()

const ICONS: Record<string, Component> = {
  'arrow-left': ArrowLeft,
  ban: Ban,
  bell: Bell,
  check: Check,
  'check-check': CheckCheck,
  'chevron-left': ChevronLeft,
  'chevron-right': ChevronRight,
  'circle-alert': CircleAlert,
  'circle-check': CircleCheck,
  'circle-x': CircleX,
  clock: Clock,
  copy: Copy,
  eye: Eye,
  'eye-off': EyeOff,
  history: History,
  image: ImageIcon,
  inbox: Inbox,
  'layout-dashboard': LayoutDashboard,
  'layout-grid': LayoutGrid,
  link: Link,
  loader: Loader,
  lock: Lock,
  'log-out': LogOut,
  mail: Mail,
  'mail-open': MailOpen,
  menu: Menu,
  package: Package,
  pencil: Pencil,
  plus: Plus,
  settings: Settings,
  'rotate-cw': RotateCw,
  'square-pen': SquarePen,
  unlink: Unlink,
  upload: Upload,
  user: User,
  x: X,
}

const icon = computed(() => ICONS[props.name])
</script>

<template>
  <component :is="icon" class="icon" aria-hidden="true" />
</template>

<style scoped>
.icon {
  width: 16px;
  height: 16px;
  flex: none;
}
</style>