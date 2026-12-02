<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'

import {
  installBarcodeScanner,
  onBarcode,
  uninstallBarcodeScanner,
} from '@/composables/barcodeScanner'
import AppLayout from '@/layouts/AppLayout.vue'
import AuthLayout from '@/layouts/AuthLayout.vue'
import BlankLayout from '@/layouts/BlankLayout.vue'

const layouts = {
  app: AppLayout,
  auth: AuthLayout,
  blank: BlankLayout,
}

const route = useRoute()
const layout = computed(() => layouts[route.meta.layout ?? 'app'])

const antdTheme = {
  token: {
    fontSize: 16,
    fontSizeSM: 14,
    fontSizeLG: 18,
    controlHeight: 38,
    controlHeightSM: 30,
    controlHeightLG: 44,
  },
}

let unsubscribeBarcode: (() => void) | null = null

onMounted(() => {
  installBarcodeScanner()
  unsubscribeBarcode = onBarcode((code) => {
    console.info('[barcode]', code)
  })
})

onUnmounted(() => {
  unsubscribeBarcode?.()
  uninstallBarcodeScanner()
})
</script>

<template>
  <a-config-provider :theme="antdTheme">
    <component :is="layout">
      <RouterView />
    </component>
  </a-config-provider>
</template>
