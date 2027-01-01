<script setup lang="ts">
import AppButton from '@/components/ui/AppButton.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import AppInput from '@/components/ui/AppInput.vue'
import AppSelect from '@/components/ui/AppSelect.vue'
import {
  SERVICE_OPTION_TYPE_OPTIONS,
  emptyServiceOptionChoiceDraft,
  emptyServiceOptionDraft,
  type ServiceOptionDraft,
} from '@/utils/serviceOptionSchema'

const model = defineModel<ServiceOptionDraft[]>({ required: true })

function addOption(): void {
  model.value = [...model.value, emptyServiceOptionDraft()]
}

function removeOption(index: number): void {
  model.value = model.value.filter((_, optionIndex) => optionIndex !== index)
}

function addChoice(option: ServiceOptionDraft): void {
  option.choices.push(emptyServiceOptionChoiceDraft())
}

function removeChoice(option: ServiceOptionDraft, index: number): void {
  option.choices.splice(index, 1)
}
</script>

<template>
  <section class="space-y-3">
    <div class="flex items-center justify-between gap-2">
      <h3 class="text-sm font-semibold text-slate-900">Параметры услуги</h3>
      <AppButton size="sm" variant="secondary" @click="addOption">
        Добавить параметр
      </AppButton>
    </div>

    <div class="space-y-4">
      <div
        v-for="(option, index) in model"
        :key="option.id"
        class="space-y-4 rounded-xl border border-slate-200 p-4"
      >
        <div class="flex items-center justify-between gap-2">
          <p class="text-sm font-semibold text-slate-900">Параметр {{ index + 1 }}</p>
          <AppButton size="sm" variant="ghost" @click="removeOption(index)">
            Удалить
          </AppButton>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <AppInput v-model="option.key" label="Ключ" required />
          <AppInput v-model="option.label" label="Название" required />
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <AppSelect
            v-model="option.type"
            label="Тип"
            :options="SERVICE_OPTION_TYPE_OPTIONS"
          />
          <div class="flex items-end pb-3">
            <AppCheckbox v-model="option.required" label="Обязательный" />
          </div>
        </div>

        <AppInput v-model="option.placeholder" label="Подсказка" />

        <div v-if="option.type === 'select'" class="space-y-3">
          <div class="flex items-center justify-between gap-2">
            <p class="text-sm font-medium text-slate-800">Варианты</p>
            <AppButton size="sm" variant="secondary" @click="addChoice(option)">
              Добавить вариант
            </AppButton>
          </div>
          <div
            v-for="(choice, choiceIndex) in option.choices"
            :key="choice.id"
            class="grid items-end gap-3 sm:grid-cols-[1fr_1fr_140px_auto]"
          >
            <AppInput v-model="choice.value" label="Значение" />
            <AppInput v-model="choice.label" label="Название" />
            <AppInput
              v-model="choice.price_delta"
              label="Надбавка, ₽"
              type="number"
            />
            <AppButton
              size="sm"
              variant="ghost"
              @click="removeChoice(option, choiceIndex)"
            >
              Удалить
            </AppButton>
          </div>
        </div>

        <div v-else-if="option.type === 'quantity'" class="grid gap-4 sm:grid-cols-4">
          <AppInput v-model="option.unit" label="Единица" required />
          <AppInput v-model="option.min" label="Минимум" type="number" />
          <AppInput v-model="option.max" label="Максимум" type="number" />
          <AppInput v-model="option.step" label="Шаг" type="number" />
        </div>
      </div>
    </div>
  </section>
</template>
