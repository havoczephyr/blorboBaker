<template>
  <div class="ingredient-table">
    <table>
      <thead>
        <tr>
          <th style="width:32px"></th>
          <th>Ingredient</th>
          <th>Amount</th>
          <th>Type</th>
          <th>Flour base</th>
          <th style="width:40px"></th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(ing, idx) in rows"
          :key="ing._key"
          draggable="true"
          @dragstart="onDragStart(idx)"
          @dragover.prevent="onDragOver(idx)"
          @drop="onDrop(idx)"
          :class="{ 'drag-over': dragOverIdx === idx }"
        >
          <!-- drag handle -->
          <td class="drag-handle">⠿</td>

          <!-- name -->
          <td>
            <input
              class="form-input"
              type="text"
              v-model="ing.name"
              placeholder="e.g. Bread Flour"
              @change="emit('update:modelValue', rows)"
            />
          </td>

          <!-- amount (raw string for parsing) -->
          <td>
            <input
              class="form-input amount-input"
              type="text"
              v-model="ing.rawValue"
              placeholder="e.g. 100% or 500g or 2 eggs"
              @blur="parseValue(idx)"
              @keyup.enter="parseValue(idx)"
            />
          </td>

          <!-- detected type badge -->
          <td>
            <span v-if="ing.inputType" class="badge" :class="badgeClass(ing.inputType)">
              {{ ing.inputType === 'percentage' ? '%' : ing.inputType === 'weight' ? ing.unit || 'wt' : 'part' }}
            </span>
            <span v-if="ing.parseError" class="badge badge-error" :title="ing.parseError">?</span>
          </td>

          <!-- flour radio -->
          <td class="flour-cell">
            <input
              type="radio"
              name="flour-base"
              :value="idx"
              :checked="ing.isFlour"
              @change="setFlour(idx)"
              title="Mark as flour base"
            />
          </td>

          <!-- remove -->
          <td>
            <button class="btn-icon btn-remove" @click="removeRow(idx)" title="Remove">×</button>
          </td>
        </tr>
      </tbody>
    </table>

    <button class="btn btn-secondary btn-sm add-row" @click="addRow">+ Add Ingredient</button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { ParseIngredientInput } from '../../wailsjs/go/main/App'

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
})
const emit = defineEmits(['update:modelValue'])

// Internal rows add a _key for :key and rawValue for the text input.
let keyCounter = 0
const rows = ref(hydrate(props.modelValue))

watch(() => props.modelValue, (v) => {
  rows.value = hydrate(v)
}, { deep: false })

function hydrate(ingredients) {
  return (ingredients || []).map(ing => ({
    ...ing,
    _key: ing._key ?? ++keyCounter,
    rawValue: ing.rawValue ?? buildRawValue(ing),
    parseError: '',
  }))
}

function buildRawValue(ing) {
  if (!ing.value && !ing.unit) return ''
  if (ing.inputType === 'percentage') return `${ing.value}%`
  if (ing.inputType === 'perpart') return `${ing.value} ${ing.unit || 'whole'}`
  return `${ing.value}${ing.unit || 'g'}`
}

async function parseValue(idx) {
  const ing = rows.value[idx]
  if (!ing.rawValue.trim()) return
  try {
    const result = await ParseIngredientInput(ing.rawValue.trim())
    ing.value = result.value
    ing.unit = result.unit
    ing.inputType = result.inputType
    ing.parseError = ''
  } catch (e) {
    ing.parseError = String(e)
  }
  emit('update:modelValue', toPayload())
}

function setFlour(idx) {
  rows.value.forEach((r, i) => { r.isFlour = i === idx })
  emit('update:modelValue', toPayload())
}

function addRow() {
  rows.value.push({ _key: ++keyCounter, name: '', rawValue: '', value: 0, unit: '', inputType: '', isFlour: false, sortOrder: rows.value.length, parseError: '' })
}

function removeRow(idx) {
  rows.value.splice(idx, 1)
  emit('update:modelValue', toPayload())
}

// Drag-to-reorder
const dragSrcIdx = ref(null)
const dragOverIdx = ref(null)

function onDragStart(idx) { dragSrcIdx.value = idx }
function onDragOver(idx) { dragOverIdx.value = idx }
function onDrop(idx) {
  if (dragSrcIdx.value === null || dragSrcIdx.value === idx) { dragOverIdx.value = null; return }
  const moved = rows.value.splice(dragSrcIdx.value, 1)[0]
  rows.value.splice(idx, 0, moved)
  rows.value.forEach((r, i) => { r.sortOrder = i })
  dragSrcIdx.value = null
  dragOverIdx.value = null
  emit('update:modelValue', toPayload())
}

function toPayload() {
  return rows.value.map(({ _key, rawValue, parseError, ...rest }) => rest)
}

function badgeClass(inputType) {
  return {
    'badge-pct': inputType === 'percentage',
    'badge-weight': inputType === 'weight',
    'badge-part': inputType === 'perpart',
  }
}
</script>
