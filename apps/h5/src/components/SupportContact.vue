<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import avatar from '../assets/images/reference/support-avatar.webp'
import ContactMeBadge from './ContactMeBadge.vue'

const route = useRoute()
const router = useRouter()
const visible = computed(() => ['home', 'offers', 'vip', 'share', 'profile'].includes(String(route.name)))
</script>

<template>
  <ContactMeBadge
    v-if="visible"
    class="support-contact"
    :image="avatar"
    hide-on-scroll
    @click="router.push('/support')"
  />
</template>

<style scoped>
.support-contact { position: fixed; z-index: 45; right: max(12px, calc((100vw - 430px) / 2 + 12px)); bottom: calc(224px + env(safe-area-inset-bottom)); width: 60px; }
.support-contact :deep(img) { width: 55px; }
.support-contact :deep(span) { font-size: 9px; }
</style>
