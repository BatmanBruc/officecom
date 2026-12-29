<script setup lang="ts">
import { ref, watch } from 'vue'

import { message } from 'antdv-next'

import { attachmentsApi } from '@/api/attachments'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useAuthStore } from '@/stores/auth'
import type { Attachment } from '@/types'
import { apiErrorText, showApiError } from '@/utils/errors'

const MAX_FILE_SIZE = 8 * 1024 * 1024

const props = defineProps<{
  ownerType: 'order' | 'task'
  ownerId: string
}>()

const auth = useAuthStore()
const items = ref<Attachment[]>([])
const loading = ref(false)
const uploading = ref(false)
const deletingId = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

function canDelete(item: Attachment): boolean {
  if (auth.role === 'manager' || auth.role === 'admin') return true
  return Boolean(auth.user?.id && item.uploaded_by_id === auth.user.id)
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} Б`
  const kb = bytes / 1024
  if (kb < 1024) return `${kb.toFixed(kb >= 10 ? 0 : 1).replace('.', ',')} КБ`
  return `${(kb / 1024).toFixed(1).replace('.', ',')} МБ`
}

async function load(): Promise<void> {
  if (!props.ownerId) {
    items.value = []
    return
  }
  loading.value = true
  try {
    items.value = await attachmentsApi.list(props.ownerType, props.ownerId)
  } catch (caught) {
    showApiError(caught, 'Не удалось загрузить файлы')
  } finally {
    loading.value = false
  }
}

watch(() => [props.ownerType, props.ownerId], load, { immediate: true })

function openFilePicker(): void {
  fileInput.value?.click()
}

async function onFilesSelected(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  if (files.length === 0) return
  uploading.value = true
  try {
    for (const file of files) {
      if (file.size > MAX_FILE_SIZE) {
        message.error(`Файл «${file.name}» больше 8 МБ`)
        continue
      }
      await attachmentsApi.upload(props.ownerType, props.ownerId, file)
    }
    await load()
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось загрузить файл'))
    await load()
  } finally {
    uploading.value = false
  }
}

async function download(item: Attachment): Promise<void> {
  try {
    const blob = await attachmentsApi.download(item.id)
    const isNativeApp = Boolean(
      (window as unknown as { Capacitor?: { isNativePlatform?: () => boolean } })
        .Capacitor?.isNativePlatform?.(),
    )
    if (isNativeApp && typeof File !== 'undefined') {
      const file = new File([blob], item.file_name, {
        type: blob.type || item.content_type || 'application/octet-stream',
      })
      const shareNavigator = navigator as Navigator & {
        canShare?: (data: { files: File[] }) => boolean
        share?: (data: { files: File[] }) => Promise<void>
      }
      if (shareNavigator.canShare?.({ files: [file] }) && shareNavigator.share) {
        try {
          await shareNavigator.share({ files: [file] })
          return
        } catch (caught) {
          if (caught instanceof DOMException && caught.name === 'AbortError') return
        }
      }
    }
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = item.file_name
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось скачать файл'))
  }
}

async function remove(item: Attachment): Promise<void> {
  if (!window.confirm(`Удалить файл «${item.file_name}»?`)) return
  deletingId.value = item.id
  try {
    await attachmentsApi.remove(item.id)
    await load()
    message.success('Файл удалён')
  } catch (caught) {
    message.error(apiErrorText(caught, 'Не удалось удалить файл'))
  } finally {
    deletingId.value = ''
  }
}
</script>

<template>
  <section class="rounded-2xl border border-slate-200 bg-white p-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-base font-semibold text-slate-900">Файлы</h2>
      <div class="flex items-center gap-2">
        <input
          ref="fileInput"
          type="file"
          multiple
          class="hidden"
          @change="onFilesSelected"
        />
        <AppButton
          size="sm"
          variant="secondary"
          :loading="uploading"
          :disabled="uploading"
          @click="openFilePicker"
        >
          <template #icon><AppIcon name="plus" class="size-4" /></template>
          Прикрепить файл
        </AppButton>
      </div>
    </div>

    <div v-if="loading" class="py-4 text-sm text-slate-500">Загрузка…</div>
    <p v-else-if="items.length === 0" class="mt-3 text-sm text-slate-500">
      Файлов нет.
    </p>
    <div v-else class="mt-2 space-y-1">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex items-center gap-2 py-1"
      >
        <a
          :href="item.url"
          :title="item.file_name"
          class="min-w-0 flex-1 truncate text-xs font-medium !text-[color:var(--ant-color-link,#1677ff)] hover:underline hover:!text-[color:var(--ant-color-link-hover,#4096ff)]"
          @click.prevent="download(item)"
        >
          {{ item.file_name }}
        </a>
        <span class="shrink-0 text-xs text-slate-400">{{ formatFileSize(item.size) }}</span>
        <div class="flex shrink-0 items-center gap-1">
          <a-button
            v-if="canDelete(item)"
            type="text"
            danger
            size="small"
            :loading="deletingId === item.id"
            @click="remove(item)"
          >
            Удалить
          </a-button>
        </div>
      </div>
    </div>
  </section>
</template>
