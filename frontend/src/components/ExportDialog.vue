<template>
  <div class="modal-backdrop" @click.self="$emit('close')">
    <div class="modal export-modal">
      <h2 class="modal-title">Export Recipe</h2>

      <!-- ── Vessel mode tabs ─────────────────────────────────────── -->
      <div class="form-group">
        <label class="form-label">Vessel size</label>
        <div class="mode-tabs">
          <button class="mode-tab" :class="{ active: mode === 'preset' }"     @click="mode = 'preset'">Preset</button>
          <button class="mode-tab" :class="{ active: mode === 'volume' }"     @click="mode = 'volume'">Volume</button>
          <button class="mode-tab" :class="{ active: mode === 'dimensions' }" @click="mode = 'dimensions'">Dimensions</button>
        </div>
      </div>

      <!-- ── Preset mode ──────────────────────────────────────────── -->
      <div v-if="mode === 'preset'" class="preset-list">
        <div v-for="group in PRESETS" :key="group.group" class="preset-group">
          <div class="preset-group-label">{{ group.group }}</div>
          <button
            v-for="p in group.items"
            :key="p.label"
            class="preset-item"
            :class="{ selected: selectedPreset === p }"
            @click="selectedPreset = p"
          >
            <span class="preset-label">{{ p.label }}</span>
            <span class="preset-weight">{{ p.weight }}g</span>
          </button>
        </div>
      </div>

      <!-- ── Volume mode ──────────────────────────────────────────── -->
      <div v-if="mode === 'volume'" class="vessel-inputs">
        <div class="input-row">
          <input class="form-input" type="number" v-model.number="volAmount" min="0.1" step="any" placeholder="e.g. 1000" />
          <select class="form-select" v-model="volUnit">
            <option value="ml">mL</option>
            <option value="l">L</option>
            <option value="floz">fl oz</option>
            <option value="in3">in³</option>
          </select>
        </div>
      </div>

      <!-- ── Dimensions mode ─────────────────────────────────────── -->
      <div v-if="mode === 'dimensions'" class="vessel-inputs">
        <div class="input-row shape-unit-row">
          <div class="toggle-group">
            <button class="toggle-btn" :class="{ active: shape === 'rect' }"  @click="shape = 'rect'">Rectangular</button>
            <button class="toggle-btn" :class="{ active: shape === 'round' }" @click="shape = 'round'">Round</button>
          </div>
          <div class="toggle-group unit-toggle">
            <button class="toggle-btn" :class="{ active: dimUnit === 'cm' }"  @click="dimUnit = 'cm'">cm</button>
            <button class="toggle-btn" :class="{ active: dimUnit === 'in' }"  @click="dimUnit = 'in'">in</button>
          </div>
        </div>

        <div v-if="shape === 'rect'" class="dim-inputs">
          <div class="dim-field">
            <label>W</label>
            <input class="form-input" type="number" v-model.number="dimW" min="0" step="any" placeholder="0" />
          </div>
          <span class="dim-sep">×</span>
          <div class="dim-field">
            <label>L</label>
            <input class="form-input" type="number" v-model.number="dimL" min="0" step="any" placeholder="0" />
          </div>
          <span class="dim-sep">×</span>
          <div class="dim-field">
            <label>H</label>
            <input class="form-input" type="number" v-model.number="dimH" min="0" step="any" placeholder="0" />
          </div>
          <span class="dim-unit-label">{{ dimUnit }}</span>
        </div>

        <div v-if="shape === 'round'" class="dim-inputs">
          <div class="dim-field">
            <label>Ø</label>
            <input class="form-input" type="number" v-model.number="dimD" min="0" step="any" placeholder="0" />
          </div>
          <span class="dim-sep">×</span>
          <div class="dim-field">
            <label>H</label>
            <input class="form-input" type="number" v-model.number="dimH" min="0" step="any" placeholder="0" />
          </div>
          <span class="dim-unit-label">{{ dimUnit }}</span>
        </div>
      </div>

      <!-- ── Live weight preview ─────────────────────────────────── -->
      <div class="weight-preview">
        <div class="weight-row">
          <span class="weight-label">Vessel fill weight</span>
          <span class="weight-value" :class="{ 'weight-unknown': !computedWeight }">
            {{ computedWeight ? Math.round(computedWeight) + ' g' : '—' }}
          </span>
        </div>
        <div class="weight-row">
          <span class="weight-label">Raw doughball to cut</span>
          <span class="weight-value" :class="{ 'weight-unknown': !doughballWeight }">
            {{ doughballWeight ? Math.round(doughballWeight) + ' g' : (computedWeight ? '— (no % set)' : '—') }}
          </span>
        </div>
      </div>

      <!-- ── Proofing temperature ────────────────────────────────── -->
      <div class="form-group">
        <label class="form-label">Proofing temperature</label>
        <div class="toggle-group">
          <button class="toggle-btn" :class="{ active: temperature === 'warm' }" @click="temperature = 'warm'">Warm Proof</button>
          <button class="toggle-btn" :class="{ active: temperature === 'cold' }" @click="temperature = 'cold'">Cold Proof</button>
        </div>
      </div>

      <p v-if="error"     class="form-error">{{ error }}</p>
      <p v-if="savedPath" class="form-success">Saved to: {{ savedPath }}</p>

      <div class="modal-actions">
        <button class="btn btn-secondary" @click="$emit('close')">Cancel</button>
        <button class="btn btn-primary" :disabled="loading || !computedWeight" @click="doExport">
          {{ loading ? 'Generating…' : 'Export & Save' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GetRecipe, ExportRecipe, SaveExportFile } from '../../wailsjs/go/main/App'

// ── Presets ──────────────────────────────────────────────────────────────────
const PRESETS = [
  {
    group: 'Japanese',
    items: [
      { label: '1 斤 (1 kin)',     weight: 1600 },
      { label: '1.5 斤 (1.5 kin)', weight: 2400 },
      { label: '2 斤 (2 kin)',     weight: 3200 },
    ]
  },
  {
    group: 'American Loaf',
    items: [
      { label: 'Mini Loaf (5.75" × 3" × 2")',           weight: 566  },
      { label: 'Standard Loaf (8.5" × 4.5" × 2.75")',   weight: 1724 },
      { label: 'Large Loaf (9" × 5" × 3")',             weight: 2209 },
      { label: 'Pullman / Pain de Mie (13" × 4" × 4")', weight: 3434 },
    ]
  },
  {
    group: 'Cake Pans',
    items: [
      { label: '8" Round',       weight: 1649 },
      { label: '9" Round',       weight: 2091 },
      { label: '8" × 8" Square', weight: 2105 },
      { label: '9" × 13" Sheet', weight: 3854 },
    ]
  },
  {
    group: 'European',
    items: [
      { label: '500 g Boule',  weight: 500  },
      { label: '750 g Miche',  weight: 750  },
      { label: '1 kg Miche',   weight: 1000 },
    ]
  },
]

// ── Unit conversions to mL ───────────────────────────────────────────────────
const VOL_TO_ML = { ml: 1, l: 1000, floz: 29.5735, in3: 16.3871 }
const CM_PER_IN = 2.54

// ── State ────────────────────────────────────────────────────────────────────
const props = defineProps({ recipeId: { type: Number, required: true } })
const emit  = defineEmits(['close'])

const mode        = ref('preset')
const temperature = ref('cold')
const loading     = ref(false)
const error       = ref('')
const savedPath   = ref('')

// Recipe doughball percentages (loaded on mount)
const doughballWarmPct = ref(0)
const doughballColdPct = ref(0)

// Preset
const selectedPreset = ref(null)

// Volume
const volAmount = ref(null)
const volUnit   = ref('ml')

// Dimensions
const shape   = ref('rect')
const dimUnit = ref('cm')
const dimW    = ref(null)
const dimL    = ref(null)
const dimH    = ref(null)
const dimD    = ref(null)

onMounted(async () => {
  try {
    const r = await GetRecipe(props.recipeId)
    doughballWarmPct.value = r.doughballWarmPct || 0
    doughballColdPct.value = r.doughballColdPct || 0
  } catch (e) {
    // non-fatal — doughball preview just shows '— (no % set)'
  }
})

// ── Vessel fill weight (1 g/mL = 1:1 water density) ─────────────────────────
const computedWeight = computed(() => {
  if (mode.value === 'preset') {
    return selectedPreset.value?.weight ?? null
  }
  if (mode.value === 'volume') {
    if (!volAmount.value || volAmount.value <= 0) return null
    return volAmount.value * (VOL_TO_ML[volUnit.value] ?? 1)
  }
  if (mode.value === 'dimensions') {
    const toCm = dimUnit.value === 'in' ? CM_PER_IN : 1
    if (shape.value === 'rect') {
      const w = dimW.value, l = dimL.value, h = dimH.value
      if (!w || !l || !h || w <= 0 || l <= 0 || h <= 0) return null
      return (w * toCm) * (l * toCm) * (h * toCm)
    } else {
      const d = dimD.value, h = dimH.value
      if (!d || !h || d <= 0 || h <= 0) return null
      const r = (d * toCm) / 2
      return Math.PI * r * r * (h * toCm)
    }
  }
  return null
})

// ── Raw doughball weight (vessel × pct/100) ──────────────────────────────────
const doughballWeight = computed(() => {
  const vessel = computedWeight.value
  if (!vessel) return null
  const pct = temperature.value === 'warm' ? doughballWarmPct.value : doughballColdPct.value
  if (!pct || pct <= 0) return null
  return vessel * (pct / 100)
})

// ── Human-readable vessel description ────────────────────────────────────────
const vesselDescription = computed(() => {
  if (mode.value === 'preset' && selectedPreset.value) {
    return selectedPreset.value.label
  }
  if (mode.value === 'volume' && volAmount.value) {
    return `${volAmount.value} ${volUnit.value} vessel`
  }
  if (mode.value === 'dimensions') {
    const u = dimUnit.value
    if (shape.value === 'rect' && dimW.value && dimL.value && dimH.value) {
      return `${dimW.value}×${dimL.value}×${dimH.value} ${u} rectangular pan`
    }
    if (shape.value === 'round' && dimD.value && dimH.value) {
      return `Ø${dimD.value}×${dimH.value} ${u} round pan`
    }
  }
  return ''
})

// ── Export ───────────────────────────────────────────────────────────────────
async function doExport() {
  const weight = computedWeight.value
  if (!weight || weight <= 0) {
    error.value = 'Please complete the vessel size fields.'
    return
  }
  loading.value = true
  error.value   = ''
  savedPath.value = ''
  try {
    const markdown = await ExportRecipe(props.recipeId, {
      targetWeightGrams:  Math.round(weight),
      temperature:        temperature.value,
      vesselDescription:  vesselDescription.value,
    })
    const path = await SaveExportFile(markdown)
    if (path) {
      savedPath.value = path
      setTimeout(() => emit('close'), 2000)
    }
  } catch (e) {
    error.value = String(e)
  } finally {
    loading.value = false
  }
}
</script>
