<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  Ban,
  ChevronLeft,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  CircleX,
  Clock,
  Inbox,
  LayoutDashboard,
  LayoutGrid,
  Loader,
  LogOut,
  Menu,
  RotateCw,
  Check,
  Copy,
  Link,
  Pencil,
  Plus,
  Unlink,
  History,
  Bell,
  Mail,
  MailOpen,
  CheckCheck,
} from '@lucide/vue'

const props = defineProps<{ name: string }>()

const ICONS: Record<string, Component> = {
  ban: Ban,
  'chevron-left': ChevronLeft,
  'chevron-right': ChevronRight,
  'circle-alert': CircleAlert,
  'circle-check': CircleCheck,
  'circle-x': CircleX,
  clock: Clock,
  inbox: Inbox,
  'layout-dashboard': LayoutDashboard,
  'layout-grid': LayoutGrid,
  loader: Loader,
  'log-out': LogOut,
  menu: Menu,
  'rotate-cw': RotateCw,
  check: Check,
  copy: Copy,
  link: Link,
  pencil: Pencil,
  plus: Plus,
  unlink: Unlink,
  history: History,
  bell: Bell,
  mail: Mail,
  'mail-open': MailOpen,
  'check-check': CheckCheck,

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
