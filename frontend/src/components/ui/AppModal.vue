<script setup lang="ts">
import BaseModal from './BaseModal.vue'

const props = withDefaults(
  defineProps<{
    title: string
    wide?: boolean
    width?: string
    priority?: number
    maskClosable?: boolean
    keyboard?: boolean
    mobileFullscreen?: boolean
  }>(),
  {
    wide: false,
    priority: 0,
    maskClosable: true,
    keyboard: true,
    mobileFullscreen: false,
  },
)

const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <BaseModal
    :title="props.title"
    :wide="props.wide"
    :width="props.width"
    :priority="props.priority"
    :mask-closable="props.maskClosable"
    :keyboard="props.keyboard"
    :mobile-fullscreen="props.mobileFullscreen"
    @close="emit('close')"
  >
    <slot />
    <template v-if="$slots.footer" #footer>
      <slot name="footer" />
    </template>
  </BaseModal>
</template>
