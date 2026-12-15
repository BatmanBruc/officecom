<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

type Variant = 'primary' | 'secondary' | 'ghost' | 'success' | 'danger'
type Size = 'sm' | 'md' | 'lg'

const props = withDefaults(
  defineProps<{
    variant?: Variant
    size?: Size
    loading?: boolean
    block?: boolean
    to?: string
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
  }>(),
  {
    variant: 'primary',
    size: 'md',
    loading: false,
    block: false,
    disabled: false,
    type: 'button',
  },
)

const router = useRouter()

const buttonType = computed<'primary' | 'default' | 'text'>(() => {
  if (props.variant === 'ghost') return 'text'
  if (props.variant === 'secondary') return 'default'
  return 'primary'
})

const buttonSize = computed<'small' | 'middle' | 'large'>(() => {
  if (props.size === 'sm') return 'small'
  if (props.size === 'lg') return 'large'
  return 'middle'
})

const isDanger = computed(() => props.variant === 'danger')

function onClick(): void {
  if (props.to) {
    void router.push(props.to)
  }
}
</script>

<template>
  <a-button
    :type="buttonType"
    :size="buttonSize"
    :html-type="props.type"
    :loading="props.loading"
    :disabled="props.disabled"
    :danger="isDanger"
    :block="props.block"
    :class="
      props.variant === 'success'
        ? '!border-emerald-600 !bg-emerald-600 !text-white hover:!bg-emerald-700'
        : undefined
    "
    :aria-busy="props.loading || undefined"
    @click="onClick"
  >
    <template v-if="$slots.icon" #icon>
      <slot name="icon" />
    </template>
    <slot />
  </a-button>
</template>
